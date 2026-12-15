// Command migrate-pg copies a Mathua SQLite database into Postgres in a single
// foreign-key-ordered, idempotent transaction and verifies row-count parity for
// every migrated table.
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/storage"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/mattn/go-sqlite3"
)

type Options struct {
	SQLitePath  string
	PostgresDSN string
	DryRun      bool
	BatchSize   int
}

type TableReport struct {
	Table        string
	SQLiteRows   int64
	PostgresRows int64
	CopiedRows   int64
}

type Summary struct {
	Tables          []TableReport
	SequencesReset  int
	TotalSQLiteRows int64
	TotalCopiedRows int64
	SkippedTables   []string
	Duration        time.Duration
}

type pgColumn struct {
	Name       string
	DataType   string
	HasNextVal bool
}

func main() {
	var opts Options
	flag.StringVar(&opts.SQLitePath, "sqlite", "", "path to the source Mathua SQLite database")
	flag.StringVar(&opts.PostgresDSN, "postgres", "", "target Postgres DSN (defaults to DATABASE_URL)")
	flag.BoolVar(&opts.DryRun, "dry-run", false, "inspect schema and source row counts without writing rows")
	flag.IntVar(&opts.BatchSize, "batch-size", 250, "rows per multi-row INSERT batch")
	flag.Parse()

	if opts.PostgresDSN == "" {
		opts.PostgresDSN = strings.TrimSpace(os.Getenv("DATABASE_URL"))
	}
	if opts.SQLitePath == "" || opts.PostgresDSN == "" {
		fmt.Fprintln(os.Stderr, "Usage: migrate-pg --sqlite <path> [--postgres <dsn>] [--dry-run] [--batch-size 250]")
		fmt.Fprintln(os.Stderr, "If --postgres is omitted, DATABASE_URL must be set.")
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	summary, err := Migrate(ctx, opts)
	if err != nil {
		log.Fatalf("migrate-pg failed: %v", err)
	}

	mode := "migrated"
	if opts.DryRun {
		mode = "dry-run"
	}
	fmt.Printf("migrate-pg (%s) completed in %s\n", mode, summary.Duration.Round(time.Millisecond))
	for _, r := range summary.Tables {
		if r.SQLiteRows == 0 && r.PostgresRows == 0 {
			continue
		}
		fmt.Printf("  %-36s sqlite=%-8d copied=%-8d postgres=%-8d\n", r.Table, r.SQLiteRows, r.CopiedRows, r.PostgresRows)
	}
	if len(summary.SkippedTables) > 0 {
		fmt.Printf("  skipped SQLite-only tables: %s\n", strings.Join(summary.SkippedTables, ", "))
	}
	fmt.Printf("Total: %d tables checked, %d source rows, %d rows processed, %d sequences reset.\n",
		len(summary.Tables), summary.TotalSQLiteRows, summary.TotalCopiedRows, summary.SequencesReset)
}

func Migrate(ctx context.Context, opts Options) (*Summary, error) {
	start := time.Now()
	if opts.BatchSize <= 0 {
		opts.BatchSize = 250
	}

	absSQLite, err := filepath.Abs(opts.SQLitePath)
	if err != nil {
		return nil, fmt.Errorf("resolve sqlite path: %w", err)
	}
	if _, err := os.Stat(absSQLite); err != nil {
		return nil, fmt.Errorf("stat sqlite file %s: %w", absSQLite, err)
	}

	// Ensure the target Postgres database has the complete, up-to-date Mathua schema.
	pgStore, err := storage.NewPostgresStore(opts.PostgresDSN)
	if err != nil {
		return nil, fmt.Errorf("initialize target postgres schema: %w", err)
	}
	_ = pgStore.Close()

	sqliteDSN := fmt.Sprintf("file:%s?mode=ro&_busy_timeout=5000", absSQLite)
	srcDB, err := sql.Open("sqlite3", sqliteDSN)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	defer srcDB.Close()
	if err := srcDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	dstDB, err := sql.Open("pgx", opts.PostgresDSN)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	defer dstDB.Close()
	if err := dstDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	sqliteTables, err := listSQLiteTables(ctx, srcDB)
	if err != nil {
		return nil, err
	}
	pgColsByTable, err := loadPostgresColumns(ctx, dstDB)
	if err != nil {
		return nil, err
	}
	fkDeps, err := loadPostgresFKDeps(ctx, dstDB)
	if err != nil {
		return nil, err
	}

	common := make([]string, 0, len(sqliteTables))
	skipped := make([]string, 0)
	for _, tbl := range sqliteTables {
		if _, ok := pgColsByTable[tbl]; ok {
			common = append(common, tbl)
		} else {
			skipped = append(skipped, tbl)
		}
	}
	ordered, err := topoSortTables(common, fkDeps)
	if err != nil {
		return nil, err
	}

	summary := &Summary{
		Tables:        make([]TableReport, 0, len(ordered)),
		SkippedTables: skipped,
	}

	if opts.DryRun {
		for _, tbl := range ordered {
			srcCount, err := countRows(ctx, srcDB, tbl)
			if err != nil {
				return nil, fmt.Errorf("count sqlite %s: %w", tbl, err)
			}
			dstCount, err := countRows(ctx, dstDB, tbl)
			if err != nil {
				return nil, fmt.Errorf("count postgres %s: %w", tbl, err)
			}
			summary.Tables = append(summary.Tables, TableReport{
				Table:        tbl,
				SQLiteRows:   srcCount,
				PostgresRows: dstCount,
			})
			summary.TotalSQLiteRows += srcCount
		}
		summary.Duration = time.Since(start)
		return summary, nil
	}

	tx, err := dstDB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin postgres transaction: %w", err)
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()

	copiedByTable := make(map[string]int64, len(ordered))
	for _, tbl := range ordered {
		srcCols, err := listSQLiteColumns(ctx, srcDB, tbl)
		if err != nil {
			return nil, fmt.Errorf("inspect sqlite columns for %s: %w", tbl, err)
		}
		pgCols := pgColsByTable[tbl]
		sharedCols := intersectColumns(srcCols, pgCols)
		if len(sharedCols) == 0 {
			continue
		}
		copied, err := copyTable(ctx, srcDB, tx, tbl, sharedCols, opts.BatchSize)
		if err != nil {
			return nil, fmt.Errorf("copy table %s: %w", tbl, err)
		}
		copiedByTable[tbl] = copied
		summary.TotalCopiedRows += copied
	}

	seqReset, err := resetSequences(ctx, tx, pgColsByTable)
	if err != nil {
		return nil, err
	}
	summary.SequencesReset = seqReset

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit postgres transaction: %w", err)
	}
	tx = nil

	var mismatches []string
	for _, tbl := range ordered {
		srcCount, err := countRows(ctx, srcDB, tbl)
		if err != nil {
			return nil, fmt.Errorf("verify sqlite count for %s: %w", tbl, err)
		}
		dstCount, err := countRows(ctx, dstDB, tbl)
		if err != nil {
			return nil, fmt.Errorf("verify postgres count for %s: %w", tbl, err)
		}
		summary.Tables = append(summary.Tables, TableReport{
			Table:        tbl,
			SQLiteRows:   srcCount,
			PostgresRows: dstCount,
			CopiedRows:   copiedByTable[tbl],
		})
		summary.TotalSQLiteRows += srcCount
		if dstCount < srcCount {
			mismatches = append(mismatches, fmt.Sprintf("%s (sqlite=%d postgres=%d)", tbl, srcCount, dstCount))
		}
	}
	summary.Duration = time.Since(start)
	if len(mismatches) > 0 {
		return summary, fmt.Errorf("row-count verification failed for %d table(s): %s", len(mismatches), strings.Join(mismatches, ", "))
	}
	return summary, nil
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func listSQLiteTables(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT name FROM sqlite_master
		WHERE type = 'table'
		  AND name NOT LIKE 'sqlite_%'
		  AND name != 'schema_migrations'
		ORDER BY name
	`)
	if err != nil {
		return nil, fmt.Errorf("list sqlite tables: %w", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		tables = append(tables, name)
	}
	return tables, rows.Err()
}

func listSQLiteColumns(ctx context.Context, db *sql.DB, table string) ([]string, error) {
	rows, err := db.QueryContext(ctx, fmt.Sprintf(`PRAGMA table_info(%s)`, quoteIdent(table)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cols []string
	for rows.Next() {
		var (
			cid        int
			name       string
			colType    string
			notNull    int
			defaultVal sql.NullString
			pk         int
		)
		if err := rows.Scan(&cid, &name, &colType, &notNull, &defaultVal, &pk); err != nil {
			return nil, err
		}
		cols = append(cols, name)
	}
	return cols, rows.Err()
}

func loadPostgresColumns(ctx context.Context, db *sql.DB) (map[string]map[string]pgColumn, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT table_name, column_name, data_type, COALESCE(column_default, '')
		FROM information_schema.columns
		WHERE table_schema = 'public'
		ORDER BY table_name, ordinal_position
	`)
	if err != nil {
		return nil, fmt.Errorf("query postgres columns: %w", err)
	}
	defer rows.Close()

	result := make(map[string]map[string]pgColumn)
	for rows.Next() {
		var tableName, colName, dataType, colDefault string
		if err := rows.Scan(&tableName, &colName, &dataType, &colDefault); err != nil {
			return nil, err
		}
		if result[tableName] == nil {
			result[tableName] = make(map[string]pgColumn)
		}
		result[tableName][colName] = pgColumn{
			Name:       colName,
			DataType:   strings.ToLower(dataType),
			HasNextVal: strings.Contains(colDefault, "nextval("),
		}
	}
	return result, rows.Err()
}

// loadPostgresFKDeps returns child -> set of parent tables referenced by FKs.
func loadPostgresFKDeps(ctx context.Context, db *sql.DB) (map[string][]string, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT DISTINCT
			child.relname AS child_table,
			parent.relname AS parent_table
		FROM pg_constraint con
		JOIN pg_class child ON child.oid = con.conrelid
		JOIN pg_namespace child_ns ON child_ns.oid = child.relnamespace
		JOIN pg_class parent ON parent.oid = con.confrelid
		JOIN pg_namespace parent_ns ON parent_ns.oid = parent.relnamespace
		WHERE con.contype = 'f'
		  AND child_ns.nspname = 'public'
		  AND parent_ns.nspname = 'public'
		  AND child.relname != parent.relname
	`)
	if err != nil {
		return nil, fmt.Errorf("query postgres foreign keys: %w", err)
	}
	defer rows.Close()

	deps := make(map[string][]string)
	for rows.Next() {
		var child, parent string
		if err := rows.Scan(&child, &parent); err != nil {
			return nil, err
		}
		deps[child] = append(deps[child], parent)
	}
	return deps, rows.Err()
}

func topoSortTables(tables []string, deps map[string][]string) ([]string, error) {
	present := make(map[string]bool, len(tables))
	for _, t := range tables {
		present[t] = true
	}

	inDegree := make(map[string]int, len(tables))
	children := make(map[string][]string, len(tables))
	for _, t := range tables {
		inDegree[t] = 0
	}
	for _, child := range tables {
		seen := make(map[string]bool)
		for _, parent := range deps[child] {
			if !present[parent] || seen[parent] {
				continue
			}
			seen[parent] = true
			inDegree[child]++
			children[parent] = append(children[parent], child)
		}
	}

	var ready []string
	for _, t := range tables {
		if inDegree[t] == 0 {
			ready = append(ready, t)
		}
	}
	sort.Strings(ready)

	ordered := make([]string, 0, len(tables))
	for len(ready) > 0 {
		curr := ready[0]
		ready = ready[1:]
		ordered = append(ordered, curr)

		for _, ch := range children[curr] {
			inDegree[ch]--
			if inDegree[ch] == 0 {
				ready = append(ready, ch)
			}
		}
		sort.Strings(ready)
	}

	if len(ordered) != len(tables) {
		return nil, errors.New("cycle detected in postgres foreign key graph")
	}
	return ordered, nil
}

func intersectColumns(srcCols []string, pgCols map[string]pgColumn) []pgColumn {
	out := make([]pgColumn, 0, len(srcCols))
	for _, name := range srcCols {
		if col, ok := pgCols[name]; ok {
			out = append(out, col)
		}
	}
	return out
}

func copyTable(ctx context.Context, srcDB *sql.DB, dstTx *sql.Tx, table string, cols []pgColumn, batchSize int) (int64, error) {
	colNames := make([]string, len(cols))
	for i, c := range cols {
		colNames[i] = quoteIdent(c.Name)
	}
	selectQuery := fmt.Sprintf("SELECT %s FROM %s", strings.Join(colNames, ", "), quoteIdent(table))
	idIdx, userIdx := -1, -1
	hasXP, hasCreated := false, false
	if table == "students" {
		for i, c := range cols {
			switch c.Name {
			case "id":
				idIdx = i
			case "username":
				userIdx = i
			case "xp_total":
				hasXP = true
			case "created_at":
				hasCreated = true
			}
		}
		// Order canonical students first (highest XP, earliest created_at) so any
		// legacy SQLite duplicate username disambiguation preserves the primary account.
		if idIdx >= 0 && userIdx >= 0 {
			orderParts := make([]string, 0, 3)
			if hasXP {
				orderParts = append(orderParts, `"xp_total" DESC`)
			}
			if hasCreated {
				orderParts = append(orderParts, `"created_at" ASC`)
			}
			orderParts = append(orderParts, `"id" ASC`)
			selectQuery += " ORDER BY " + strings.Join(orderParts, ", ")
		}
	}
	rows, err := srcDB.QueryContext(ctx, selectQuery)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	// Postgres caps bind parameters at 65535 per statement.
	maxRowsPerBatch := 60000 / len(cols)
	if maxRowsPerBatch < 1 {
		maxRowsPerBatch = 1
	}
	if batchSize > maxRowsPerBatch {
		batchSize = maxRowsPerBatch
	}

	var (
		totalCopied   int64
		batch         = make([][]any, 0, batchSize)
		seenUsernames map[string]bool
	)
	if table == "students" && idIdx >= 0 && userIdx >= 0 {
		seenUsernames = make(map[string]bool)
	}

	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		var sb strings.Builder
		sb.WriteString("INSERT INTO ")
		sb.WriteString(quoteIdent(table))
		sb.WriteString(" (")
		sb.WriteString(strings.Join(colNames, ", "))
		sb.WriteString(") VALUES ")

		args := make([]any, 0, len(batch)*len(cols))
		paramIdx := 1
		for rIdx, row := range batch {
			if rIdx > 0 {
				sb.WriteString(", ")
			}
			sb.WriteByte('(')
			for cIdx, val := range row {
				if cIdx > 0 {
					sb.WriteString(", ")
				}
				sb.WriteByte('$')
				sb.WriteString(strconv.Itoa(paramIdx))
				paramIdx++
				args = append(args, val)
			}
			sb.WriteByte(')')
		}
		sb.WriteString(" ON CONFLICT DO NOTHING")

		if _, err := dstTx.ExecContext(ctx, sb.String(), args...); err != nil {
			return err
		}
		totalCopied += int64(len(batch))
		batch = batch[:0]
		return nil
	}

	for rows.Next() {
		raw := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range raw {
			ptrs[i] = &raw[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return totalCopied, err
		}
		converted := make([]any, len(cols))
		for i, c := range cols {
			val, err := convertValue(raw[i], c.DataType)
			if err != nil {
				return totalCopied, fmt.Errorf("column %s (%s): %w", c.Name, c.DataType, err)
			}
			converted[i] = val
		}
		if seenUsernames != nil {
			if uname, ok := converted[userIdx].(string); ok && uname != "" {
				sid, _ := converted[idIdx].(string)
				converted[userIdx] = disambiguateUsername(uname, sid, seenUsernames)
			}
		}
		batch = append(batch, converted)
		if len(batch) >= batchSize {
			if err := flush(); err != nil {
				return totalCopied, err
			}
		}
	}
	if err := rows.Err(); err != nil {
		return totalCopied, err
	}
	if err := flush(); err != nil {
		return totalCopied, err
	}
	return totalCopied, nil
}

// disambiguateUsername guarantees case-insensitive uniqueness for Postgres's
// uidx_students_username index when legacy SQLite rows contain duplicates.
func disambiguateUsername(username, studentID string, seen map[string]bool) string {
	key := strings.ToLower(username)
	if !seen[key] {
		seen[key] = true
		return username
	}
	var suffix strings.Builder
	for _, r := range strings.ToLower(studentID) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			suffix.WriteRune(r)
			if suffix.Len() == 6 {
				break
			}
		}
	}
	base := suffix.String()
	if base == "" {
		base = "dup"
	}
	candidate := username + "_" + base
	for n := 2; seen[strings.ToLower(candidate)]; n++ {
		candidate = fmt.Sprintf("%s_%s_%d", username, base, n)
	}
	seen[strings.ToLower(candidate)] = true
	return candidate
}

func convertValue(v any, pgType string) (any, error) {
	if v == nil {
		return nil, nil
	}
	switch pgType {
	case "boolean":
		switch x := v.(type) {
		case bool:
			return x, nil
		case int64:
			return x != 0, nil
		case float64:
			return x != 0, nil
		case []byte:
			s := strings.ToLower(strings.TrimSpace(string(x)))
			return s == "1" || s == "true" || s == "t", nil
		case string:
			s := strings.ToLower(strings.TrimSpace(x))
			return s == "1" || s == "true" || s == "t", nil
		default:
			return nil, fmt.Errorf("cannot coerce %T to boolean", v)
		}
	case "bytea":
		switch x := v.(type) {
		case []byte:
			cp := make([]byte, len(x))
			copy(cp, x)
			return cp, nil
		case string:
			return []byte(x), nil
		default:
			return nil, fmt.Errorf("cannot coerce %T to bytea", v)
		}
	case "text", "character varying", "character":
		switch x := v.(type) {
		case []byte:
			return string(x), nil
		case time.Time:
			return x.UTC().Format(time.RFC3339), nil
		default:
			return x, nil
		}
	default:
		if b, ok := v.([]byte); ok {
			return string(b), nil
		}
		return v, nil
	}
}

func resetSequences(ctx context.Context, tx *sql.Tx, pgColsByTable map[string]map[string]pgColumn) (int, error) {
	tables := make([]string, 0, len(pgColsByTable))
	for tbl := range pgColsByTable {
		tables = append(tables, tbl)
	}
	sort.Strings(tables)

	count := 0
	for _, tbl := range tables {
		for _, col := range pgColsByTable[tbl] {
			if !col.HasNextVal {
				continue
			}
			var seqName sql.NullString
			if err := tx.QueryRowContext(ctx, `SELECT pg_get_serial_sequence($1, $2)`, tbl, col.Name).Scan(&seqName); err != nil {
				return count, fmt.Errorf("lookup sequence for %s.%s: %w", tbl, col.Name, err)
			}
			if !seqName.Valid || seqName.String == "" {
				continue
			}
			q := fmt.Sprintf(`
				SELECT setval(
					$1,
					COALESCE((SELECT MAX(%s) FROM %s), 1),
					(SELECT MAX(%s) IS NOT NULL FROM %s)
				)
			`, quoteIdent(col.Name), quoteIdent(tbl), quoteIdent(col.Name), quoteIdent(tbl))
			if _, err := tx.ExecContext(ctx, q, seqName.String); err != nil {
				return count, fmt.Errorf("reset sequence %s for %s.%s: %w", seqName.String, tbl, col.Name, err)
			}
			count++
		}
	}
	return count, nil
}

func countRows(ctx context.Context, db *sql.DB, table string) (int64, error) {
	var n int64
	err := db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s", quoteIdent(table))).Scan(&n)
	return n, err
}

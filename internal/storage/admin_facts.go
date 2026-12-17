package storage

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// AdminUserListFact is the batch of storage facts the admin user list needs per account.
//
// The list previously read these one account at a time: role, registration status,
// contributor status, entitlement and student profile were each a separate query, so a page
// of fifty accounts cost hundreds of round trips. Reading them in four batched queries keeps
// the same answers without the N+1.
type AdminUserListFact struct {
	Student     *Student
	Contributor bool
	Entitlement *EntitlementRecord
	HasIdentity bool
}

// AdminUserListFactsStore is the optional batch read behind the admin user list. It is a
// narrow interface like LeagueTierLookup and EntitlementStore so wrappers that do not
// implement it fall back to the per-row path.
type AdminUserListFactsStore interface {
	AdminUserListFacts(ids []string) (map[string]AdminUserListFact, error)
}

var (
	_ AdminUserListFactsStore = (*SQLiteStore)(nil)
	_ AdminUserListFactsStore = (*PostgresStore)(nil)
)

func (s *SQLiteStore) AdminUserListFacts(ids []string) (map[string]AdminUserListFact, error) {
	return queryAdminUserListFacts(s.db, func(q string) string { return q }, ids)
}

func (s *PostgresStore) AdminUserListFacts(ids []string) (map[string]AdminUserListFact, error) {
	return queryAdminUserListFacts(s.db, rebindDollars, ids)
}

func queryAdminUserListFacts(db *sql.DB, rebind func(string) string, ids []string) (map[string]AdminUserListFact, error) {
	out := make(map[string]AdminUserListFact, len(ids))
	clean := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		clean = append(clean, id)
	}
	if len(clean) == 0 {
		return out, nil
	}

	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(clean)), ",")
	args := make([]interface{}, len(clean))
	for i, id := range clean {
		args[i] = id
	}

	rows, err := db.Query(rebind("SELECT id, name, username, password_hash, course_id, xp_total, xp_today, xp_date, diagnostic_completed, daily_xp_goal, settings, created_at, league, league_week, league_moved, share_token, email, google_id, avatar_url, email_verified FROM students WHERE id IN ("+placeholders+")"), args...)
	if err != nil {
		return nil, fmt.Errorf("admin user facts students: %w", err)
	}
	for rows.Next() {
		st, err := scanStudent(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("admin user facts student scan: %w", err)
		}
		if st == nil {
			continue
		}
		f := out[st.ID]
		f.Student = st
		out[st.ID] = f
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("admin user facts students: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("admin user facts students: %w", err)
	}

	rows, err = db.Query(rebind("SELECT student_id, plan, status, source, valid_until, grace_until, updated_at, revision FROM entitlements WHERE student_id IN ("+placeholders+")"), args...)
	if err != nil {
		return nil, fmt.Errorf("admin user facts entitlements: %w", err)
	}
	for rows.Next() {
		rec := new(EntitlementRecord)
		var validUntil, graceUntil, updatedAt int64
		if err := rows.Scan(
			&rec.StudentID, &rec.Plan, &rec.Status, &rec.Source,
			&validUntil, &graceUntil, &updatedAt, &rec.Revision,
		); err != nil {
			rows.Close()
			return nil, fmt.Errorf("admin user facts entitlement scan: %w", err)
		}
		if validUntil != 0 {
			rec.ValidUntil = time.Unix(0, validUntil).UTC()
		}
		if graceUntil != 0 {
			rec.GraceUntil = time.Unix(0, graceUntil).UTC()
		}
		if updatedAt != 0 {
			rec.UpdatedAt = time.Unix(0, updatedAt).UTC()
		}
		f := out[rec.StudentID]
		f.Entitlement = rec
		out[rec.StudentID] = f
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("admin user facts entitlements: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("admin user facts entitlements: %w", err)
	}

	rows, err = db.Query(rebind("SELECT student_id FROM contributors WHERE status = 'approved' AND student_id IN ("+placeholders+")"), args...)
	if err != nil {
		return nil, fmt.Errorf("admin user facts contributors: %w", err)
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, fmt.Errorf("admin user facts contributor scan: %w", err)
		}
		f := out[id]
		f.Contributor = true
		out[id] = f
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("admin user facts contributors: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("admin user facts contributors: %w", err)
	}

	rows, err = db.Query(rebind("SELECT DISTINCT student_id FROM identities WHERE student_id IN ("+placeholders+")"), args...)
	if err != nil {
		return nil, fmt.Errorf("admin user facts identities: %w", err)
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, fmt.Errorf("admin user facts identity scan: %w", err)
		}
		f := out[id]
		f.HasIdentity = true
		out[id] = f
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("admin user facts identities: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("admin user facts identities: %w", err)
	}

	return out, nil
}

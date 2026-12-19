package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/chuma-beep/mathua/internal/ai"
	"github.com/chuma-beep/mathua/internal/approvals"
	"github.com/chuma-beep/mathua/internal/audit"
	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/blobs"
	"github.com/chuma-beep/mathua/internal/cache"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/credentials"
	"github.com/chuma-beep/mathua/internal/documents"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/extractions"
	"github.com/chuma-beep/mathua/internal/generator/all"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/integrations"
	"github.com/chuma-beep/mathua/internal/integrations/oauth"
	"github.com/chuma-beep/mathua/internal/jobs"
	"github.com/chuma-beep/mathua/internal/lessons"
	"github.com/chuma-beep/mathua/internal/mailer"
	"github.com/chuma-beep/mathua/internal/metering"
	"github.com/chuma-beep/mathua/internal/notifications"
	"github.com/chuma-beep/mathua/internal/planning"
	"github.com/chuma-beep/mathua/internal/repair"
	"github.com/chuma-beep/mathua/internal/server"
	"github.com/chuma-beep/mathua/internal/solutions"
	"github.com/chuma-beep/mathua/internal/storage"
	xppolicy "github.com/chuma-beep/mathua/internal/xp"
)

// dataPath resolves a file inside the data directory.
//
// Every data path used to be a bare relative string, which made the server depend on its
// working directory: started anywhere but the repo root, `data/courses.json` was missing,
// the planner came back nil, and, because that error was discarded, nothing said so.
// Resolution order is $MATHUA_DATA_DIR, then the executable's own directory, then the
// working directory, so an installed binary works without configuration and the repo-root
// case keeps working unchanged.
func dataPath(name string) string {
	dirs := []string{}
	if d := os.Getenv("MATHUA_DATA_DIR"); d != "" {
		dirs = append(dirs, d)
	}
	if exe, err := os.Executable(); err == nil {
		if exe, err = filepath.EvalSymlinks(exe); err == nil {
			dirs = append(dirs, filepath.Dir(exe))
		}
	}
	dirs = append(dirs, "data")
	for _, d := range dirs {
		p := filepath.Join(d, name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	// Nothing found: return the historical cwd-relative path so the caller's error message
	// names the location it looked in.
	return filepath.Join("data", name)
}

// openRepo opens the configured store and reports which path it used.
//
// Extracted because `mathua admin …` needs a store and does not need a generator registry, a
// lesson loader or a concept graph. Loading the whole corpus to change one column meant the
// command printed "loaded 657 concepts" on its way to a two-line operation, and made a typo
// in the corpus fail a maintenance task it had no business touching.
//
// The store's own Migrate has already run by the time this returns, which is what makes the
// admin command work against a database created before the role column existed.
func openRepo() (storage.Repository, string, error) {
	dsn := os.Getenv("DATABASE_URL")
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		fmt.Println("connecting to PostgreSQL...")
		r, err := storage.NewPostgresStore(dsn)
		return r, dsn, err
	}
	path := dsn
	if path == "" {
		path = "mathua.db"
	}
	r, err := storage.NewSQLiteStore(path)
	return r, path, err
}

// adminCommand is the operator's bootstrap. It is the only way the first administrator comes
// into existence, and it is a shell command on purpose.
//
// Every alternative was worse. An HTTP endpoint means anyone who can reach the server can ask
// to become an administrator, which is not a bootstrap, it is an open door. A role in the
// signup body means a client chooses its own privilege. An env var naming the first admin
// needs a database row to point at and silently stops working once it does. Shell access to
// the box is the one credential that already implies full control of the deployment, so it is
// the right place for the decision that someone should have it.
// adminActorCLI is the actor recorded for a shell-initiated promotion. See the call site for
// why it is not the operator's email.
const adminActorCLI = "cli"

func adminCommand(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: mathua admin promote <email> | backfill-leagues [week] | resolve-reports <ids> <resolution> | reconcile-paddle-transactions [--apply]")
	}
	switch args[0] {
	case "promote":
		if len(args) != 2 {
			return errors.New("usage: mathua admin promote <email> | backfill-leagues [week] | resolve-reports <ids> <resolution>")
		}
		email := strings.TrimSpace(args[1])
		if email == "" {
			return errors.New("email is required")
		}
		repo, _, err := openRepo()
		if err != nil {
			return err
		}
		defer repo.Close()

		st, err := repo.FindByEmail(email)
		if err != nil {
			return err
		}
		if st == nil {
			// Refusing to create the account is the important half. A bootstrap that can sign
			// someone up would be reachable by anyone who can guess an address, and an
			// administrator with no password is an administrator nobody can attribute.
			return fmt.Errorf("no account with email %q, sign up through the app first, then promote", email)
		}

		// The bootstrap grants owner, not admin. V1 had only `admin`; V2 has owner at the top
		// because owner is the role that can hand out every other role, and the first promotion
		// is the one that must be able to create the rest. Granting admin here would leave the
		// deployment with no one able to invite an owner, which is a lockout reached by trying to
		// be cautious.
		res, err := repo.SetRoleAudited(adminActorCLI, st.ID, storage.RoleOwner)
		switch {
		case errors.Is(err, storage.ErrRoleUnchanged):
			fmt.Printf("%s (%s) is already an owner; nothing to do\n", email, st.ID)
			return nil
		case err != nil:
			return err
		}
		fmt.Printf("promoted %s (%s) to owner, audit %s by %s\n",
			email, st.ID, res.Action, adminActorCLI)
		return nil
	case "resolve-reports":
		if len(args) != 3 {
			return errors.New("usage: mathua admin resolve-reports <id,id,...> <resolution>")
		}
		resolution := strings.TrimSpace(args[2])
		if resolution == "" {
			return errors.New("resolution is required")
		}
		repo, _, err := openRepo()
		if err != nil {
			return err
		}
		defer repo.Close()
		for _, raw := range strings.Split(args[1], ",") {
			id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
			if err != nil {
				return fmt.Errorf("invalid report id %q", raw)
			}
			rep, err := repo.UpdateReportStatusAudited(adminActorCLI, id, "resolved", resolution)
			if err != nil {
				return fmt.Errorf("resolve report %d: %w", id, err)
			}
			fmt.Printf("resolved report %d (%s)\n", rep.ID, rep.Status)
		}
		return nil
	case "backfill-leagues":
		if len(args) > 2 {
			return errors.New("usage: mathua admin backfill-leagues [week]")
		}
		week := storage.LeagueWeekKey(time.Now())
		if len(args) == 2 {
			week = strings.TrimSpace(args[1])
		}
		repo, _, err := openRepo()
		if err != nil {
			return err
		}
		defer repo.Close()
		backfiller, ok := repo.(interface {
			BackfillLeagueMemberships(string) (int, error)
		})
		if !ok {
			return errors.New("this store cannot backfill leagues")
		}
		seated, err := backfiller.BackfillLeagueMemberships(week)
		if err != nil {
			return err
		}
		if movement, ok := repo.(interface {
			BackfillLeagueMovement() (int, error)
		}); ok {
			n, err := movement.BackfillLeagueMovement()
			if err != nil {
				return err
			}
			fmt.Printf("backfilled movement for %d seats\n", n)
		}
		fmt.Printf("seated %d learners in leagues for week %s\n", seated, week)
		return nil
	case "reconcile-paddle-transactions":
		if len(args) > 2 || (len(args) == 2 && strings.TrimSpace(args[1]) != "--apply") {
			return errors.New("usage: mathua admin reconcile-paddle-transactions [--apply]")
		}
		return reconcilePaddleTransactions(len(args) == 2 && strings.TrimSpace(args[1]) == "--apply")
	default:
		return fmt.Errorf("unknown admin command %q. Available: promote <email>, backfill-leagues [week], resolve-reports <ids> <resolution>, reconcile-paddle-transactions [--apply]", args[0])
	}
}

// resolveAccountabilityConfig is the production kill switch. The thresholds
// themselves are code so there is no second configuration language to drift,
// but an operator can turn either dimension off without a rebuild.
func resolveAccountabilityConfig() xppolicy.Config {
	cfg := xppolicy.DefaultConfig()
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MATHUA_XP_ACCOUNTABILITY"))) {
	case "off", "disabled", "false", "0":
		cfg.Disabled = true
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MATHUA_XP_PERFORMANCE"))) {
	case "off", "disabled", "false", "0":
		cfg.Performance.Disabled = true
	}
	return xppolicy.NormalizeConfig(cfg)
}

// integrationOption builds the optional integration manager. The feature is
// dark unless MATHUA_INTEGRATIONS_ENABLED is truthy; enabling it without a
// readable key directory, key version or storage adapter is a startup error,
// not a silent half-on state.
func integrationOption(repo storage.Repository) (server.Option, bool, error) {
	enabled := strings.EqualFold(strings.TrimSpace(os.Getenv("MATHUA_INTEGRATIONS_ENABLED")), "1") ||
		strings.EqualFold(strings.TrimSpace(os.Getenv("MATHUA_INTEGRATIONS_ENABLED")), "true") ||
		strings.EqualFold(strings.TrimSpace(os.Getenv("MATHUA_INTEGRATIONS_ENABLED")), "on")
	if !enabled {
		return nil, false, nil
	}
	keyDir := strings.TrimSpace(os.Getenv("MATHUA_CREDENTIAL_KEY_DIR"))
	envKeys := strings.TrimSpace(os.Getenv("MATHUA_CREDENTIAL_KEYS"))
	if keyDir == "" && envKeys == "" {
		return nil, false, errors.New("set MATHUA_CREDENTIAL_KEYS or MATHUA_CREDENTIAL_KEY_DIR when integrations are enabled")
	}
	if keyDir != "" && envKeys != "" {
		return nil, false, errors.New("set MATHUA_CREDENTIAL_KEYS or MATHUA_CREDENTIAL_KEY_DIR, not both")
	}
	version, err := strconv.Atoi(strings.TrimSpace(os.Getenv("MATHUA_CREDENTIAL_KEY_VERSION")))
	if err != nil || version <= 0 {
		return nil, false, errors.New("MATHUA_CREDENTIAL_KEY_VERSION must be a positive integer")
	}
	var ring *credentials.FileKeyring
	if envKeys != "" {
		ring, err = credentials.NewEnvKeyring(envKeys, version)
	} else {
		ring, err = credentials.NewFileKeyring(keyDir, version)
	}
	if err != nil {
		return nil, false, fmt.Errorf("credential keyring: %w", err)
	}
	creditStore, ok := repo.(interface{ Credentials() credentials.Store })
	if !ok {
		return nil, false, errors.New("storage does not provide credential storage")
	}
	stateStore, ok := repo.(interface{ OAuthStates() oauth.StateStore })
	if !ok {
		return nil, false, errors.New("storage does not provide OAuth state storage")
	}
	auditStore, ok := repo.(interface{ AuditEvents() audit.Store })
	if !ok {
		return nil, false, errors.New("storage does not provide audit storage")
	}
	recorder, err := audit.NewRecorder(auditStore.AuditEvents())
	if err != nil {
		return nil, false, fmt.Errorf("audit recorder: %w", err)
	}
	vault, err := credentials.NewVault(ring, creditStore.Credentials())
	if err != nil {
		return nil, false, fmt.Errorf("credential vault: %w", err)
	}
	var providers []integrations.Provider
	googleID := strings.TrimSpace(os.Getenv("INTEGRATIONS_GOOGLE_CLIENT_ID"))
	googleSecret := strings.TrimSpace(os.Getenv("INTEGRATIONS_GOOGLE_CLIENT_SECRET"))
	googleRedirect := strings.TrimSpace(os.Getenv("INTEGRATIONS_GOOGLE_REDIRECT_URL"))
	if googleID != "" || googleSecret != "" || googleRedirect != "" {
		if googleID == "" || googleSecret == "" || googleRedirect == "" {
			return nil, false, errors.New("Google integration needs INTEGRATIONS_GOOGLE_CLIENT_ID, INTEGRATIONS_GOOGLE_CLIENT_SECRET and INTEGRATIONS_GOOGLE_REDIRECT_URL")
		}
		google, err := integrations.NewGoogleProvider(integrations.GoogleConfig{
			ClientID:     googleID,
			ClientSecret: googleSecret,
			RedirectURL:  googleRedirect,
		})
		if err != nil {
			return nil, false, fmt.Errorf("Google integration: %w", err)
		}
		providers = append(providers, google)
	}
	oneDriveID := strings.TrimSpace(os.Getenv("INTEGRATIONS_ONEDRIVE_CLIENT_ID"))
	oneDriveSecret := strings.TrimSpace(os.Getenv("INTEGRATIONS_ONEDRIVE_CLIENT_SECRET"))
	oneDriveRedirect := strings.TrimSpace(os.Getenv("INTEGRATIONS_ONEDRIVE_REDIRECT_URL"))
	if oneDriveID != "" || oneDriveSecret != "" || oneDriveRedirect != "" {
		if oneDriveID == "" || oneDriveSecret == "" || oneDriveRedirect == "" {
			return nil, false, errors.New("OneDrive integration needs INTEGRATIONS_ONEDRIVE_CLIENT_ID, INTEGRATIONS_ONEDRIVE_CLIENT_SECRET and INTEGRATIONS_ONEDRIVE_REDIRECT_URL")
		}
		oneDrive, err := integrations.NewOneDriveProvider(integrations.OneDriveConfig{
			ClientID:     oneDriveID,
			ClientSecret: oneDriveSecret,
			RedirectURL:  oneDriveRedirect,
		})
		if err != nil {
			return nil, false, fmt.Errorf("OneDrive integration: %w", err)
		}
		providers = append(providers, oneDrive)
	}
	classroomID := strings.TrimSpace(os.Getenv("INTEGRATIONS_CLASSROOM_CLIENT_ID"))
	classroomSecret := strings.TrimSpace(os.Getenv("INTEGRATIONS_CLASSROOM_CLIENT_SECRET"))
	classroomRedirect := strings.TrimSpace(os.Getenv("INTEGRATIONS_CLASSROOM_REDIRECT_URL"))
	if classroomID != "" || classroomSecret != "" || classroomRedirect != "" {
		if classroomID == "" || classroomSecret == "" || classroomRedirect == "" {
			return nil, false, errors.New("Classroom integration needs INTEGRATIONS_CLASSROOM_CLIENT_ID, INTEGRATIONS_CLASSROOM_CLIENT_SECRET and INTEGRATIONS_CLASSROOM_REDIRECT_URL")
		}
		classroom, err := integrations.NewClassroomProvider(integrations.ClassroomConfig{
			ClientID:     classroomID,
			ClientSecret: classroomSecret,
			RedirectURL:  classroomRedirect,
		})
		if err != nil {
			return nil, false, fmt.Errorf("Classroom integration: %w", err)
		}
		providers = append(providers, classroom)
	}
	canvasBase := strings.TrimSpace(os.Getenv("INTEGRATIONS_CANVAS_BASE_URL"))
	canvasID := strings.TrimSpace(os.Getenv("INTEGRATIONS_CANVAS_CLIENT_ID"))
	canvasSecret := strings.TrimSpace(os.Getenv("INTEGRATIONS_CANVAS_CLIENT_SECRET"))
	canvasRedirect := strings.TrimSpace(os.Getenv("INTEGRATIONS_CANVAS_REDIRECT_URL"))
	if canvasBase != "" || canvasID != "" || canvasSecret != "" || canvasRedirect != "" {
		if canvasBase == "" || canvasID == "" || canvasSecret == "" || canvasRedirect == "" {
			return nil, false, errors.New("Canvas integration needs INTEGRATIONS_CANVAS_BASE_URL, INTEGRATIONS_CANVAS_CLIENT_ID, INTEGRATIONS_CANVAS_CLIENT_SECRET and INTEGRATIONS_CANVAS_REDIRECT_URL")
		}
		canvas, err := integrations.NewCanvasProvider(integrations.CanvasConfig{
			BaseURL:      canvasBase,
			ClientID:     canvasID,
			ClientSecret: canvasSecret,
			RedirectURL:  canvasRedirect,
		})
		if err != nil {
			return nil, false, fmt.Errorf("Canvas integration: %w", err)
		}
		providers = append(providers, canvas)
	}
	manager, err := integrations.NewManager(providers, stateStore.OAuthStates(), vault)
	if err != nil {
		return nil, false, fmt.Errorf("integration manager: %w", err)
	}
	// A renewal is security-relevant whether it succeeds or not: a failed one is
	// how a revoked grant surfaces, and a successful one proves the stored
	// refresh path still works. Neither the token nor the provider response is
	// recorded, only the provider and a reason.
	manager.SetRefreshObserver(func(ctx context.Context, provider, studentID, _ string, refreshErr error) {
		event := audit.Event{
			StudentID:  studentID,
			Action:     "integration.refresh",
			TargetType: "integration",
			TargetID:   provider,
			Outcome:    "ok",
		}
		if refreshErr != nil {
			event.Outcome = "failed"
			reason := "provider_failed"
			if errors.Is(refreshErr, integrations.ErrReconnectRequired) {
				reason = "reconnect_required"
			}
			event.Metadata = map[string]string{"reason": reason}
		}
		if err := recorder.Record(ctx, event); err != nil {
			log.Printf("audit: integration.refresh: %v", err)
		}
	})
	// The kill switch is a file, not a flag: an operator pauses provider access
	// on a running process by creating the file and resumes by removing it. A
	// stat failure counts as engaged, because a switch that cannot be read is
	// not evidence that egress is safe.
	killSwitch := integrations.NewKillSwitch(strings.TrimSpace(os.Getenv("MATHUA_INTEGRATIONS_KILL_SWITCH_FILE")))
	if strings.EqualFold(strings.TrimSpace(os.Getenv("MATHUA_INTEGRATIONS_KILL")), "1") ||
		strings.EqualFold(strings.TrimSpace(os.Getenv("MATHUA_INTEGRATIONS_KILL")), "true") {
		if killSwitch == nil {
			killSwitch = integrations.NewKillSwitch(os.DevNull)
		}
		killSwitch.Force(true)
		fmt.Println("integrations paused: MATHUA_INTEGRATIONS_KILL is set")
	}
	if engaged, _ := killSwitch.Engaged(); engaged {
		fmt.Println("integrations paused: the kill switch is engaged")
	}
	integrationsOption := server.WithIntegrations(manager, true)
	killSwitchOption := server.WithIntegrationKillSwitch(killSwitch)
	vaultOption := server.WithCredentialVault(vault)
	return func(s *server.Server) {
		integrationsOption(s)
		killSwitchOption(s)
		vaultOption(s)
		server.WithAudit(recorder)(s)
	}, true, nil
}

// documentsOption builds the optional imported-document library. The bytes live
// behind the blobs boundary: a local directory for development or an
// S3-compatible bucket for production. Both being configured, or neither of the
// required S3 values being present, is a startup error rather than a silent
// choice, because an import written to the wrong store is not recoverable by
// configuration.
func documentsOption(repo storage.Repository) (server.Option, bool, error) {
	dir := strings.TrimSpace(os.Getenv("MATHUA_BLOB_DIR"))
	s3Endpoint := strings.TrimSpace(os.Getenv("MATHUA_BLOB_S3_ENDPOINT"))
	s3Bucket := strings.TrimSpace(os.Getenv("MATHUA_BLOB_S3_BUCKET"))
	s3Region := strings.TrimSpace(os.Getenv("MATHUA_BLOB_S3_REGION"))
	s3Access := strings.TrimSpace(os.Getenv("MATHUA_BLOB_S3_ACCESS_KEY"))
	s3Secret := strings.TrimSpace(os.Getenv("MATHUA_BLOB_S3_SECRET_KEY"))
	s3Configured := s3Endpoint != "" || s3Bucket != "" || s3Region != "" || s3Access != "" || s3Secret != ""
	if dir == "" && !s3Configured {
		return nil, false, nil
	}
	if dir != "" && s3Configured {
		return nil, false, errors.New("set MATHUA_BLOB_DIR or the MATHUA_BLOB_S3_* values, not both")
	}
	var store blobs.Store
	var err error
	maxSize := int64(0)
	if raw := strings.TrimSpace(os.Getenv("MATHUA_BLOB_MAX_MB")); raw != "" {
		mb, convErr := strconv.Atoi(raw)
		if convErr != nil || mb <= 0 || mb > 512 {
			return nil, false, errors.New("MATHUA_BLOB_MAX_MB must be between 1 and 512")
		}
		maxSize = int64(mb) << 20
	}
	limits := blobs.Limits{MaxSize: maxSize}
	if dir != "" {
		store, err = blobs.NewLocalStore(dir, limits)
		if err != nil {
			return nil, false, fmt.Errorf("local blob store: %w", err)
		}
	} else {
		if s3Endpoint == "" || s3Bucket == "" || s3Region == "" || s3Access == "" || s3Secret == "" {
			return nil, false, errors.New("MATHUA_BLOB_S3_ENDPOINT, _BUCKET, _REGION, _ACCESS_KEY and _SECRET_KEY are all required")
		}
		pathStyle := strings.EqualFold(strings.TrimSpace(os.Getenv("MATHUA_BLOB_S3_PATH_STYLE")), "1") ||
			strings.EqualFold(strings.TrimSpace(os.Getenv("MATHUA_BLOB_S3_PATH_STYLE")), "true")
		store, err = blobs.NewS3Store(blobs.S3Config{
			Endpoint:  s3Endpoint,
			Region:    s3Region,
			Bucket:    s3Bucket,
			AccessKey: s3Access,
			SecretKey: s3Secret,
			Prefix:    strings.TrimSpace(os.Getenv("MATHUA_BLOB_S3_PREFIX")),
			PathStyle: pathStyle,
		}, limits)
		if err != nil {
			return nil, false, fmt.Errorf("s3 blob store: %w", err)
		}
	}
	documentStore, ok := repo.(interface{ Documents() documents.Store })
	if !ok {
		return nil, false, errors.New("storage does not provide document storage")
	}
	service, err := documents.NewService(store, documentStore.Documents(), documents.Limits{MaxSize: maxSize})
	if err != nil {
		return nil, false, fmt.Errorf("document library: %w", err)
	}
	// Extraction is attached with the library: a document whose bytes cannot be
	// turned into citable text is still a stored record, but the route that
	// reads it is dark unless both halves are present.
	extractionStore, ok := repo.(interface{ Extractions() extractions.Store })
	if !ok {
		return nil, false, errors.New("storage does not provide extraction storage")
	}
	extractionService, err := extractions.NewService(service, extractionStore.Extractions())
	if err != nil {
		return nil, false, fmt.Errorf("extraction service: %w", err)
	}
	documentsOption := server.WithDocuments(service)
	return func(s *server.Server) {
		documentsOption(s)
		server.WithExtractions(extractionService)(s)
	}, true, nil
}

// approvalsOption builds the approved-writes service. It is attached only when
// integrations are enabled, and every write it can run has a deterministic
// executor registered here; no model path can reach those executors.
func approvalsOption(repo storage.Repository) (server.Option, error) {
	storeProvider, ok := repo.(interface{ Approvals() approvals.Store })
	if !ok {
		return nil, errors.New("storage does not provide approval storage")
	}
	courseProvider, ok := repo.(interface {
		CourseMapper() storage.CourseMapperStore
	})
	if !ok {
		return nil, errors.New("storage does not provide course mapper storage")
	}
	service, err := approvals.NewService(storeProvider.Approvals(), server.CourseTopicExecutors(courseProvider.CourseMapper()))
	if err != nil {
		return nil, fmt.Errorf("approval service: %w", err)
	}
	return server.WithApprovals(service), nil
}

func main() {
	// Accepted and ignored: the server always starts, and it did before this flag meant
	// anything, both arms of the branch it used to select opened the same store. The Dockerfile
	// passes it, so removing it would break a deployment for no gain. Kept because deleting it
	// silently would be the only real change, and it is not one worth making at the same time
	// as adding administration.
	flag.Bool("serve", false, "run web server (accepted for compatibility; the server always starts)")
	port := flag.Int("port", 8080, "web server port")
	roleFlag := flag.String("role", "", "process role: all, web or worker (defaults to MATHUA_ROLE or all)")
	noAuth := flag.Bool("no-auth", false, "disable authentication (dev mode)")
	repairGrading := flag.Bool("repair-grading", false, "re-grade persisted attempts, repair grader false negatives, then exit")
	repairDryRun := flag.Bool("repair-grading-dry-run", false, "report grading repairs without writing, then exit")
	flag.Parse()

	role := strings.ToLower(strings.TrimSpace(*roleFlag))
	if role == "" {
		role = strings.ToLower(strings.TrimSpace(os.Getenv("MATHUA_ROLE")))
	}
	if role == "" {
		role = "all"
	}
	if role != "all" && role != "web" && role != "worker" {
		fmt.Fprintf(os.Stderr, "error: invalid --role %q (expected all, web or worker)\n", role)
		os.Exit(2)
	}
	runWeb := role == "all" || role == "web"
	runWorker := role == "all" || role == "worker"

	// Subcommands run before anything else is loaded. They are operator tools: someone with
	// shell access to the box, not someone with a token. That distinction is the whole reason
	// the first administrator is created here and not through an endpoint, there is no
	// /register-admin route, no ?role=admin, and no request a browser can make that reaches
	// this code.
	if len(flag.Args()) > 0 {
		switch flag.Arg(0) {
		case "admin":
			if err := adminCommand(flag.Args()[1:]); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				os.Exit(1)
			}
			return
		case "issues":
			if err := issuesCommand(flag.Args()[1:]); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				os.Exit(1)
			}
			return
		case "fire":
			if err := fireCommand(flag.Args()[1:]); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				os.Exit(1)
			}
			return
		default:
			fmt.Fprintf(os.Stderr, "unknown command %q. Available: admin, issues, fire\n", flag.Arg(0))
			os.Exit(2)
		}
	}

	dag, err := concepts.LoadDir(dataPath("concepts"))
	if err != nil {
		log.Fatalf("load concepts: %v", err)
	}
	fmt.Printf("loaded %d concepts across %d domains\n", dag.Count(), len(dag.Domains()))

	repo, dsn, err := openRepo()
	if err != nil {
		log.Fatalf("storage: %v", err)
	}
	defer repo.Close()

	// Persist an auto-generated JWT secret next to the SQLite file so logins
	// survive restarts without a JWT_SECRET env (single-machine volumes).
	// Postgres deployments must set JWT_SECRET (no shared file to use).
	dbPath := strings.TrimPrefix(dsn, "sqlite:")
	if dbPath == "" {
		dbPath = "mathua.db"
	}
	if dbPath != ":memory:" && !strings.HasPrefix(dbPath, "postgres") {
		auth.SetSecretFile(filepath.Join(filepath.Dir(dbPath), ".jwt_secret"))
	}

	reg := all.Registry()

	ll, err := lessons.Load("data/lessons")
	if err != nil {
		fmt.Printf("lessons not loaded: %v (continuing without lessons)\n", err)
	}

	// Corpus solution schemas: authored prose per concept, interpolated with
	// the facts each generator publishes. Optional, without them every problem
	// keeps the generator's own explanation.
	if sol, err := solutions.Load("data/lessons/solutions"); err != nil {
		fmt.Printf("solution schemas not loaded: %v (using generator explanations)\n", err)
	} else {
		reg.SetSolutions(sol)
	}

	// Purge stored questions for concepts that have live generators: rows
	// seeded by older generator versions would otherwise be served forever
	// (INSERT OR IGNORE makes them immortal). Live generation is cheap and
	// always current, so reproducible content never needs a DB copy.
	if purger, ok := repo.(interface {
		PurgeGeneratedQuestions(map[string]bool) (int64, error)
	}); ok {
		idSet := make(map[string]bool)
		for _, id := range reg.Concepts() {
			idSet[id] = true
		}
		if n, err := purger.PurgeGeneratedQuestions(idSet); err != nil {
			log.Printf("warning: question purge failed: %v", err)
		} else if n > 0 {
			fmt.Printf("purged %d stale generated questions\n", n)
		}
	}

	// The learning planner is optional in the sense that the rest of the server runs without
	// it, but it was loaded with `_`, so a missing or unreadable catalog left `planner` nil
	// with nothing logged, and every /api/destinations/{id}/estimate then answered 404
	// "planner unavailable". From the learner's side that was a planner page with an empty
	// dropdown and no message. Fail loudly instead.
	planner, err := planning.Load(dataPath("courses.json"), dag)
	if err != nil {
		log.Printf("WARNING: course catalog unavailable (%v), the learning planner and every "+
			"destination estimate will be unavailable. Set MATHUA_DATA_DIR if the data "+
			"directory is not next to the binary or the working directory", err)
	}
	if planner != nil {
		if ds, err := planning.LoadDestinations(dataPath("destinations.json")); err != nil {
			log.Printf("WARNING: destinations unavailable (%v), destination estimates will "+
				"return 404 until this is fixed", err)
		} else {
			planner.SetDestinations(ds)
		}
	}
	fireConfig := resolveFIReConfig(repo)
	log.Printf("FIRe mode: %s (MATHUA_FIRE_MODE=shadow|active|off)", fireConfig.Describe())
	accountabilityConfig := resolveAccountabilityConfig()
	log.Printf("XP accountability: disabled=%t performance_disabled=%t min_attempts=%d good_ratio=%.2f negative_ratio=%.2f negative_penalty=%d (MATHUA_XP_ACCOUNTABILITY=on|off, MATHUA_XP_PERFORMANCE=on|off)",
		accountabilityConfig.Disabled, accountabilityConfig.Performance.Disabled,
		accountabilityConfig.Performance.MinAttempts, accountabilityConfig.Performance.GoodRatio,
		accountabilityConfig.Performance.NegativeRatio, accountabilityConfig.Performance.NegativePenalty)
	eng := engine.New(repo, dag, reg, ll, planner, engine.WithFIReConfig(fireConfig), engine.WithEffortPolicy(accountabilityConfig))
	// The ledger began mid-week; replay the week so the first board does not
	// erase effort earned before it existed. Idempotent by attempt key.
	if replayed, err := eng.BackfillWeeklyXP(time.Now().UTC()); err != nil {
		log.Printf("warning: weekly xp replay failed: %v", err)
	} else if replayed > 0 {
		log.Printf("weekly xp replay: %d attempts restored", replayed)
	}

	// Data repair: re-grade persisted attempts and fix grader false negatives
	// (streak/weakness corruption). Exit without starting the server.
	if *repairGrading || *repairDryRun {
		if _, err := repair.Run(eng, repo, dag, *repairDryRun, os.Stdout); err != nil {
			eng.Close()
			log.Fatalf("repair-grading: %v", err)
		}
		eng.Close()
		return
	}
	if ll != nil {
		fmt.Printf("%d lessons loaded\n", ll.Count())
	}
	rev := "dev"
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			if s.Key == "vcs.revision" && len(s.Value) >= 7 {
				rev = s.Value[:7]
			}
		}
	}
	lessonCount := 0
	if ll != nil {
		lessonCount = ll.Count()
	}
	fmt.Printf("mathua build %s, role=%s, %d generators, %d lessons ingested\n", rev, role, reg.Count(), lessonCount)

	if runWeb {
		fmt.Printf("starting web server on :%d", *port)
	} else {
		fmt.Printf("starting background worker (no HTTP listener)")
	}
	var authSvc *auth.AuthService
	if !*noAuth {
		authSvc = auth.New(repo)
		fmt.Print(" (auth enabled)")
		if n, err := authSvc.BackfillUsernames(); err != nil {
			log.Printf("username backfill failed: %v", err)
		} else if n > 0 {
			fmt.Printf(" (assigned %d usernames)", n)
		}
	} else {
		fmt.Print(" (no auth)")
	}
	fmt.Println()
	aiSettings, err := ai.FromEnv()
	if err != nil {
		log.Fatalf("ai configuration: %v", err)
	}
	var aiChain *ai.Chain
	var aiQuota *ai.Quota
	if aiSettings.Registry.Enabled() {
		aiChain = ai.NewChain(aiSettings.Registry)
		aiQuota = ai.NewQuota(repo, aiSettings.DailyUserCap, aiSettings.GlobalDailyCap)
		fmt.Printf("ai enabled: %d provider(s), daily cap %d per identity, global cap %d\n",
			len(aiSettings.Registry.IDs()), aiSettings.DailyUserCap, aiSettings.GlobalDailyCap)
	} else if aiSettings.Registry != nil {
		fmt.Println("ai enabled but no provider is configured")
	} else if aiSettings.DisabledReason != "" {
		fmt.Printf("ai disabled: %s\n", aiSettings.DisabledReason)
	} else {
		fmt.Println("ai disabled")
	}
	friendsEnabled := strings.EqualFold(strings.TrimSpace(os.Getenv("MATHUA_FRIENDS")), "on")
	if friendsEnabled {
		fmt.Println("friends enabled: /api/friends is live")
	}
	// Browser push is optional and configured from the same VAPID pair the
	// delivery worker signs with. Without a key pair the API reports push as
	// unavailable and the settings toggle stays hidden.
	pushOpts, pushConfigured := notifications.WebPushFromEnv()
	if pushConfigured {
		fmt.Println("browser push enabled: VAPID key pair loaded")
	}
	if tr, ok := http.DefaultTransport.(*http.Transport); ok {
		tr.MaxIdleConns = 500
		tr.MaxIdleConnsPerHost = 100
		tr.IdleConnTimeout = 90 * time.Second
	}

	var cacheStore cache.Store
	if redisURL := strings.TrimSpace(os.Getenv("REDIS_URL")); redisURL != "" {
		rc, rerr := cache.NewRedisClient(redisURL)
		if rerr != nil {
			log.Printf("warning: REDIS_URL connect failed (%v); falling back to bounded in-memory cache", rerr)
			cacheStore = cache.NewMemoryStore(8192)
		} else {
			cacheStore = cache.NewRedisStore(rc, cache.RedisPrefix())
			fmt.Println("cache enabled: Redis connected via REDIS_URL (shared cache and distributed rate limits)")
		}
	} else {
		cacheStore = cache.NewMemoryStore(8192)
	}
	defer cacheStore.Close()

	var usageMeter *metering.Meter
	var usageQuota *metering.Quota
	meteringDisabled := strings.EqualFold(strings.TrimSpace(os.Getenv("MATHUA_METERING_ENABLED")), "0") ||
		strings.EqualFold(strings.TrimSpace(os.Getenv("MATHUA_METERING_ENABLED")), "false")
	if usageStore, ok := repo.(storage.UsageStore); ok && !meteringDisabled {
		usageMeter = metering.New(usageStore, metering.Options{})
		usageMeter.Start(context.Background())
		defer func() { _ = usageMeter.Close() }()
		usageQuota = metering.NewQuota(usageStore)
		storage.SetDBQueryObserver(func(d time.Duration) {
			usageMeter.RecordSystem(metering.MetricDBQueries, 1)
			if us := d.Microseconds(); us > 0 {
				usageMeter.RecordSystem(metering.MetricDBQueryUS, us)
			}
		})
		grader.SetSymPyObserver(func(d time.Duration) {
			usageMeter.RecordSystem(metering.MetricSympyGrades, 1)
			if us := d.Microseconds(); us > 0 {
				usageMeter.RecordSystem(metering.MetricSympyUS, us)
			}
		})
		fmt.Println("usage metering enabled: buffered daily and monthly aggregation")
	}

	opts := []server.Option{server.WithAI(aiChain, aiQuota, server.AILimits{
		AssistantMaxTokens: aiSettings.AssistantMaxTokens,
		GoalMaxTokens:      aiSettings.GoalMaxTokens,
	}), server.WithFriends(friendsEnabled), server.WithPushPublicKey(pushOpts.PublicKey), server.WithCache(cacheStore),
		server.WithMetering(usageMeter, usageQuota)}
	integrationOpt, integrationsEnabled, err := integrationOption(repo)
	if err != nil {
		log.Fatalf("integrations configuration: %v", err)
	}
	if integrationsEnabled {
		opts = append(opts, integrationOpt)
		fmt.Println("integrations enabled: encrypted credentials and OAuth state are live")
	}
	documentsOpt, documentsEnabled, err := documentsOption(repo)
	if err != nil {
		log.Fatalf("document library configuration: %v", err)
	}
	if documentsEnabled {
		opts = append(opts, documentsOpt)
		fmt.Println("document library enabled: imported files live outside the database")
	}
	if integrationsEnabled {
		approvalOpt, err := approvalsOption(repo)
		if err != nil {
			log.Fatalf("approval configuration: %v", err)
		}
		opts = append(opts, approvalOpt)
		fmt.Println("approvals enabled: a learner decision is the only way a proposed change is applied")
	}
	// Background extraction is optional. The worker shares the durable queue
	// with any other replica, so a web-only process can opt out with
	// MATHUA_JOBS_DISABLED=1 and the inline extraction route still works. When
	// no queue is attached the browser is told background work is unavailable
	// rather than waiting on a job that nothing drains.
	var jobQueue jobs.Store
	jobsDisabled := strings.EqualFold(strings.TrimSpace(os.Getenv("MATHUA_JOBS_DISABLED")), "1") ||
		strings.EqualFold(strings.TrimSpace(os.Getenv("MATHUA_JOBS_DISABLED")), "true")
	if documentsEnabled && !jobsDisabled {
		if adapter, ok := repo.(interface{ Jobs() jobs.Store }); ok {
			jobQueue = adapter.Jobs()
			opts = append(opts, server.WithJobQueue(jobQueue, true))
			fmt.Println("background jobs enabled: extraction runs outside the request")
		} else {
			fmt.Println("background jobs unavailable: storage has no queue adapter")
		}
	}
	srv := server.New(eng, repo, authSvc, opts...)
	mux := http.NewServeMux()
	srv.Register(mux)
	if info, err := os.Stat("web/next-app/out"); err == nil && info.IsDir() {
		mux.Handle("/", nextStaticFS("web/next-app/out"))
		fmt.Println("serving static frontend from web/next-app/out")
	}
	var jobWorkerCancel context.CancelFunc
	var jobWorkerWG sync.WaitGroup
	if runWorker && jobQueue != nil {
		if handlers := srv.JobHandlers(); len(handlers) > 0 {
			hostname, _ := os.Hostname()
			if hostname == "" {
				hostname = "mathua"
			}
			worker, err := jobs.NewWorker(jobQueue, jobs.WorkerOptions{
				WorkerID:   fmt.Sprintf("%s-%d", hostname, os.Getpid()),
				Handlers:   handlers,
				Lease:      2 * time.Minute,
				JobTimeout: 90 * time.Second,
				Observer: func(kind string, d time.Duration) {
					if usageMeter == nil {
						return
					}
					usageMeter.RecordSystem(metering.MetricBackgroundJobs, 1)
					if us := d.Microseconds(); us > 0 {
						usageMeter.RecordSystem(metering.MetricBackgroundJobMS, us)
					}
				},
			})
			if err != nil {
				log.Fatalf("job worker: %v", err)
			}
			var workerCtx context.Context
			workerCtx, jobWorkerCancel = context.WithCancel(context.Background())
			jobWorkerWG.Add(1)
			go func() {
				defer jobWorkerWG.Done()
				if err := worker.Run(workerCtx); err != nil && workerCtx.Err() == nil {
					log.Printf("jobs: worker stopped: %v", err)
				}
			}()
			fmt.Printf("job worker started: %s\n", fmt.Sprintf("%s-%d", hostname, os.Getpid()))
		}
	}
	var httpSrv *http.Server
	if runWeb {
		httpSrv = &http.Server{
			Addr:              fmt.Sprintf(":%d", *port),
			Handler:           server.LoadShedMiddleware(0, server.GzipMiddleware(securityHeaders(server.EdgeGuard(mux)))),
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       60 * time.Second,
			WriteTimeout:      150 * time.Second,
			IdleTimeout:       60 * time.Second,
		}
		go func() {
			if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("server: %v", err)
			}
		}()
	}

	var workerLoopCancel context.CancelFunc
	if runWorker {
		var workerLoopCtx context.Context
		workerLoopCtx, workerLoopCancel = context.WithCancel(context.Background())
		go func() {
			recordBackgroundJob(usageMeter, func() { srv.WarmLeaderboardCache(workerLoopCtx) })
			ticker := time.NewTicker(25 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-workerLoopCtx.Done():
					return
				case <-ticker.C:
					recordBackgroundJob(usageMeter, func() { srv.WarmLeaderboardCache(workerLoopCtx) })
				}
			}
		}()
		go func() {
			for {
				select {
				case <-workerLoopCtx.Done():
					return
				default:
				}
				started := time.Now()
				var drainErr error
				recordBackgroundJob(usageMeter, func() { drainErr = eng.ProcessStudyEffects("", 500) })
				if drainErr != nil {
					log.Printf("outbox: drain: %v", drainErr)
					select {
					case <-workerLoopCtx.Done():
						return
					case <-time.After(time.Second):
					}
					continue
				}
				if time.Since(started) < 100*time.Millisecond {
					select {
					case <-workerLoopCtx.Done():
						return
					case <-time.After(250 * time.Millisecond):
					}
				}
			}
		}()
		go func() {
			prune := func() {
				var (
					n   int64
					err error
				)
				recordBackgroundJob(usageMeter, func() {
					n, err = eng.PruneStudyEffects(time.Now().Add(-7*24*time.Hour), 1000)
				})
				if err != nil {
					log.Printf("outbox: prune: %v", err)
				} else if n > 0 {
					log.Printf("outbox: pruned %d completed effects", n)
				}
			}
			prune()
			ticker := time.NewTicker(time.Hour)
			defer ticker.Stop()
			for range ticker.C {
				prune()
			}
		}()
	}
	// Notification generation and email delivery. Generation only calls the
	// read-only review counter; delivery is a separate loop so a slow mail
	// provider cannot delay the in-app feed.
	var notifyCancel context.CancelFunc
	var notifyWG sync.WaitGroup
	if runWorker {
		if notifyStore, ok := repo.(storage.NotificationStore); ok {
			notifyCtx, cancel := context.WithCancel(context.Background())
			notifyCancel = cancel
			mail := mailer.New()
			generator := notifications.NewGenerator(notifications.GeneratorOptions{
				Store:          notifyStore,
				Due:            eng,
				EmailAvailable: mailer.Configured(),
				PushAvailable:  pushConfigured,
			})
			notifyWG.Add(1)
			go func() {
				defer notifyWG.Done()
				run := func() {
					var (
						result notifications.GenerationResult
						err    error
					)
					recordBackgroundJob(usageMeter, func() { result, err = generator.RunOnce() })
					if err != nil {
						log.Printf("notifications: generate: %v", err)
						return
					}
					if result.Notifications > 0 || result.EmailPending > 0 || result.PushPending > 0 || result.Failed > 0 || result.Capped > 0 {
						log.Printf("notifications: generated %d, email pending %d, push pending %d, suppressed %d, capped %d, failed %d",
							result.Notifications, result.EmailPending, result.PushPending,
							result.EmailSuppressed+result.PushSuppressed, result.Capped, result.Failed)
					}
				}
				run()
				ticker := time.NewTicker(15 * time.Minute)
				defer ticker.Stop()
				for {
					select {
					case <-notifyCtx.Done():
						return
					case <-ticker.C:
						run()
					}
				}
			}()

			var pushSender notifications.PushSender
			if pushConfigured {
				built, err := notifications.NewWebPushSender(pushOpts)
				if err != nil {
					log.Printf("notifications: browser push disabled: %v", err)
				} else {
					pushSender = built
				}
			}
			if mailer.Configured() || pushSender != nil {
				delivery := notifications.NewDelivery(notifications.DeliveryOptions{
					Store:            notifyStore,
					Sender:           mail,
					Push:             pushSender,
					FrontendURL:      os.Getenv("FRONTEND_URL"),
					UnsubscribeToken: auth.NotificationUnsubscribeToken,
				})
				notifyWG.Add(1)
				go func() {
					defer notifyWG.Done()
					ticker := time.NewTicker(30 * time.Second)
					defer ticker.Stop()
					for {
						select {
						case <-notifyCtx.Done():
							return
						case <-ticker.C:
							var (
								result notifications.DeliveryResult
								err    error
							)
							recordBackgroundJob(usageMeter, func() { result, err = delivery.RunOnce() })
							if err != nil {
								log.Printf("notifications: deliver: %v", err)
								continue
							}
							if result.Sent > 0 || result.Failed > 0 {
								log.Printf("notifications: delivered %d, retried %d, suppressed %d, failed %d",
									result.Sent, result.Retried, result.Suppressed, result.Failed)
							}
						}
					}
				}()
			}
			// Retention runs once a day. A notification feed is a reminder surface,
			// not an archive, and a push endpoint that has failed ten times is gone.
			notifyWG.Add(1)
			go func() {
				defer notifyWG.Done()
				run := func() {
					var (
						result notifications.RetentionResult
						err    error
					)
					recordBackgroundJob(usageMeter, func() { result, err = notifications.RunRetention(notifyStore, time.Now().UTC()) })
					if err != nil {
						log.Printf("notifications: retention: %v", err)
						return
					}
					if result.Notifications > 0 || result.Deliveries > 0 || result.PushSubscriptions > 0 {
						log.Printf("notifications: pruned %d notifications, %d deliveries, %d push devices",
							result.Notifications, result.Deliveries, result.PushSubscriptions)
					}
				}
				run()
				ticker := time.NewTicker(24 * time.Hour)
				defer ticker.Stop()
				for {
					select {
					case <-notifyCtx.Done():
						return
					case <-ticker.C:
						run()
					}
				}
			}()
		}
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	fmt.Println("\nshutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if httpSrv != nil {
		if err := httpSrv.Shutdown(ctx); err != nil {
			log.Fatalf("forced shutdown: %v", err)
		}
	}
	if workerLoopCancel != nil {
		workerLoopCancel()
	}
	if notifyCancel != nil {
		notifyCancel()
		notifyWG.Wait()
	}
	if jobWorkerCancel != nil {
		jobWorkerCancel()
		jobWorkerWG.Wait()
	}
	eng.Close()
	fmt.Println("server stopped")
}

// nextStaticFS wraps http.FileServer to support Next.js static exports
// where routes like /session map to session.html files.
// contentSecurityPolicy is the same policy Cloudflare sends in _headers. It is
// report-only for now: the export still contains inline bootstrap script, so an
// enforcing header would break the app before the report window has shown what
// else needs an allowance. The Go binary served without these headers at all,
// so a single-binary deployment had no CSP, HSTS or permissions policy.
func recordBackgroundJob(m *metering.Meter, fn func()) {
	if fn == nil {
		return
	}
	started := time.Now()
	fn()
	if m == nil {
		return
	}
	m.RecordSystem(metering.MetricBackgroundJobs, 1)
	if us := time.Since(started).Microseconds(); us > 0 {
		m.RecordSystem(metering.MetricBackgroundJobMS, us)
	}
}

const contentSecurityPolicy = "default-src 'self'; script-src 'self' 'unsafe-inline' https://cdn.paddle.com https://accounts.google.com https://apis.google.com https://static.cloudflareinsights.com https://challenges.cloudflare.com; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob: https:; font-src 'self' data:; connect-src 'self' https://*.paddle.com https://accounts.google.com https://apis.google.com https://www.googleapis.com https://static.cloudflareinsights.com https://challenges.cloudflare.com; frame-src https://*.paddle.com https://accounts.google.com https://docs.google.com https://challenges.cloudflare.com; worker-src 'self' blob:; manifest-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self' https://accounts.google.com; frame-ancestors 'none'"

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-XSS-Protection", "0")
		w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin-allow-popups")
		server.ReportOnlyCSP(w, r, contentSecurityPolicy)
		next.ServeHTTP(w, r)
	})
}

func nextStaticFS(root string) http.Handler {
	fs := http.FileServer(http.Dir(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleaned := path.Clean(r.URL.Path)
		if strings.Contains(cleaned, "..") {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/" {
			fs.ServeHTTP(w, r)
			return
		}
		localPath := filepath.Join(root, filepath.FromSlash(cleaned))
		// Regular files only. `os.Stat` succeeds for a directory too, and a Next.js export
		// creates one for any route that has child routes, `/admin` because of /admin/users,
		// `/docs` because of /docs/architecture. Handing a directory to http.FileServer makes
		// it redirect to the trailing-slash form and then render a directory listing, so
		// `/admin` answered 301 and its target answered 200 with a list of files instead of the
		// administration page. The page exists at `out/admin.html`; only the `.html` fallback
		// below finds it, and this branch was shadowing it.
		if st, err := os.Stat(localPath); err == nil && !st.IsDir() {
			if strings.HasPrefix(cleaned, "/_next/static/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			fs.ServeHTTP(w, r)
			return
		}
		if path.Ext(cleaned) == "" {
			htmlPath := cleaned + ".html"
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(htmlPath))); err == nil {
				r.URL.Path = htmlPath
				fs.ServeHTTP(w, r)
				return
			}
		}
		fs.ServeHTTP(w, r)
	})
}

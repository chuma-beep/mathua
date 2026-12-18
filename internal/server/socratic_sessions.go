package server

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/ai"
	"github.com/chuma-beep/mathua/internal/entitlements"
	"github.com/chuma-beep/mathua/internal/reasoning"
	"github.com/chuma-beep/mathua/internal/socratic"
	"github.com/chuma-beep/mathua/internal/storage"
)

func (s *Server) socraticStore() storage.SocraticStore {
	if provider, ok := s.repo.(interface {
		Socratic() storage.SocraticStore
	}); ok {
		return provider.Socratic()
	}
	return nil
}

func newSocraticSessionID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err == nil {
		return "soc_" + hex.EncodeToString(b[:])
	}
	return fmt.Sprintf("soc_%d", time.Now().UTC().UnixNano())
}

type createSocraticSessionRequest struct {
	Surface     string `json:"surface"` // reasoning | course_topic | concept | custom
	ExerciseID  string `json:"exercise_id,omitempty"`
	ConceptID   string `json:"concept_id,omitempty"`
	MapID       string `json:"map_id,omitempty"`
	TopicID     string `json:"topic_id,omitempty"`
	UnitName    string `json:"unit_name,omitempty"`
	CustomTopic string `json:"custom_topic,omitempty"`
	TargetLevel int    `json:"target_level,omitempty"` // 4 or 5
	ResumeState string `json:"resume_state,omitempty"`
}

type socraticSessionTurnRequest struct {
	Message       string `json:"message,omitempty"`
	Command       string `json:"command,omitempty"` // harder | easier | just_tell_me | focus | set_target_level | start_teaching | show_progress
	FocusSubskill string `json:"focus_subskill,omitempty"`
	TargetLevel   int    `json:"target_level,omitempty"`
}

type socraticSessionSummary struct {
	ID             string             `json:"id"`
	Surface        string             `json:"surface"`
	TopicTitle     string             `json:"topic_title"`
	Phase          string             `json:"phase"`
	TargetLevel    int                `json:"target_level"`
	OverallPercent int                `json:"overall_percent"`
	SubskillCount  int                `json:"subskill_count"`
	TurnCount      int                `json:"turn_count"`
	SourceRef      socratic.SourceRef `json:"source_ref"`
	UpdatedAt      string             `json:"updated_at"`
}

type socraticSessionView struct {
	ID               string                    `json:"id"`
	Surface          string                    `json:"surface"`
	TopicTitle       string                    `json:"topic_title"`
	SourceRef        socratic.SourceRef        `json:"source_ref"`
	Phase            string                    `json:"phase"`
	TargetLevel      int                       `json:"target_level"`
	DifficultyBias   int                       `json:"difficulty_bias"`
	ActiveSubskillID string                    `json:"active_subskill_id"`
	OverallPercent   int                       `json:"overall_percent"`
	Subskills        []socratic.Subskill       `json:"subskills"`
	Turns            []socratic.SessionTurn    `json:"turns"`
	DiagnosticAsked  int                       `json:"diagnostic_asked"`
	DiagnosticTarget int                       `json:"diagnostic_target"`
	ReviewSubskillID string                    `json:"review_subskill_id,omitempty"`
	WeakestAreas     []string                  `json:"weakest_areas,omitempty"`
	StateBlock       string                    `json:"state_block"`
	UsedAI           bool                      `json:"used_ai"`
	UsingUserModel   bool                      `json:"using_user_model,omitempty"`
	Provider         string                    `json:"provider,omitempty"`
	SuggestedAction  *socratic.SuggestedAction `json:"suggested_action,omitempty"`
	UpdatedAt        string                    `json:"updated_at"`
}

func (s *Server) handleSocraticSessions(w http.ResponseWriter, r *http.Request) {
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	if strings.HasPrefix(studentID, "guest_") {
		writeError(w, "create an account to use the Socratic Tutor", http.StatusForbidden)
		return
	}
	store := s.socraticStore()
	if store == nil {
		writeError(w, "Socratic Tutor storage is unavailable", http.StatusServiceUnavailable)
		return
	}

	switch r.Method {
	case http.MethodGet:
		recs, err := store.ListSocraticSessions(studentID, 30)
		if err != nil {
			writeError(w, "could not list Socratic sessions", http.StatusInternalServerError)
			return
		}
		items := make([]socraticSessionSummary, 0, len(recs))
		for _, rec := range recs {
			var state socratic.SessionState
			var turns []socratic.SessionTurn
			var ref socratic.SourceRef
			_ = json.Unmarshal([]byte(rec.StateJSON), &state)
			_ = json.Unmarshal([]byte(rec.TurnsJSON), &turns)
			_ = json.Unmarshal([]byte(rec.SourceRefJSON), &ref)
			items = append(items, socraticSessionSummary{
				ID:             rec.ID,
				Surface:        rec.Surface,
				TopicTitle:     rec.TopicTitle,
				Phase:          rec.Phase,
				TargetLevel:    rec.TargetLevel,
				OverallPercent: socratic.OverallPercent(state.Subskills, rec.TargetLevel),
				SubskillCount:  len(state.Subskills),
				TurnCount:      len(turns),
				SourceRef:      ref,
				UpdatedAt:      rec.UpdatedAt.UTC().Format(time.RFC3339),
			})
		}
		writeJSON(w, map[string]any{"sessions": items})
	case http.MethodPost:
		s.createSocraticSession(w, r, studentID, store)
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleSocraticSessionItem(w http.ResponseWriter, r *http.Request) {
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	if strings.HasPrefix(studentID, "guest_") {
		writeError(w, "create an account to use the Socratic Tutor", http.StatusForbidden)
		return
	}
	store := s.socraticStore()
	if store == nil {
		writeError(w, "Socratic Tutor storage is unavailable", http.StatusServiceUnavailable)
		return
	}

	rest := strings.TrimPrefix(r.URL.Path, "/api/socratic/sessions/")
	rest = strings.Trim(rest, "/")
	if rest == "" {
		writeError(w, "session id is required", http.StatusBadRequest)
		return
	}
	parts := strings.Split(rest, "/")
	sessionID := parts[0]

	if len(parts) == 2 && parts[1] == "turn" {
		if r.Method != http.MethodPost {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s.handleSocraticSessionTurn(w, r, studentID, sessionID, store)
		return
	}
	if len(parts) != 1 {
		writeError(w, "not found", http.StatusNotFound)
		return
	}

	switch r.Method {
	case http.MethodGet:
		rec, err := store.GetSocraticSession(studentID, sessionID)
		if err != nil {
			writeError(w, "could not load session", http.StatusInternalServerError)
			return
		}
		if rec == nil {
			writeError(w, "session not found", http.StatusNotFound)
			return
		}
		chain, isBYOK := s.aiChainForStudent(r.Context(), studentID)
		hasAI := chain != nil && chain.Enabled()
		writeJSON(w, s.buildSocraticSessionView(*rec, hasAI, isBYOK, ""))
	case http.MethodDelete:
		deleted, err := store.DeleteSocraticSession(studentID, sessionID)
		if err != nil {
			writeError(w, "could not delete session", http.StatusInternalServerError)
			return
		}
		if !deleted {
			writeError(w, "session not found", http.StatusNotFound)
			return
		}
		writeJSON(w, map[string]any{"deleted": true, "id": sessionID})
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) createSocraticSession(w http.ResponseWriter, r *http.Request, studentID string, store storage.SocraticStore) {
	ent := s.entitlementForStudent(studentID)
	if !ent.Allows(entitlements.CapabilityReasoningLab) && !ent.Allows(entitlements.CapabilityCourseMapper) {
		writeError(w, "Mathua Plus is required for the Socratic Tutor", http.StatusForbidden)
		return
	}

	var req createSocraticSessionRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSocraticBody)).Decode(&req); err != nil {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	targetLevel := req.TargetLevel
	if targetLevel != 4 && targetLevel != 5 {
		targetLevel = 4
	}

	surface := strings.TrimSpace(req.Surface)
	ref := socratic.SourceRef{
		ConceptID:  strings.TrimSpace(req.ConceptID),
		ExerciseID: strings.TrimSpace(req.ExerciseID),
		MapID:      strings.TrimSpace(req.MapID),
		TopicID:    strings.TrimSpace(req.TopicID),
	}

	var (
		topicTitle     string
		kpTitles       []string
		missingPrereqs []string
		extraTopics    []string
		syllabusNotes  string
		examDate       string
		initialPhase   = socratic.PhaseDiagnostic
		subskills      []socratic.Subskill
	)

	// Resume from a pasted state block if supplied.
	if resume := strings.TrimSpace(req.ResumeState); resume != "" {
		parsedTitle, parsedTarget, parsedSubs := socratic.ParseStateBlock(resume)
		topicTitle = parsedTitle
		if req.TargetLevel != 4 && req.TargetLevel != 5 {
			targetLevel = parsedTarget
		}
		if len(parsedSubs) > 0 {
			subskills = parsedSubs
			initialPhase = socratic.PhaseTeaching
		}
		if surface == "" {
			surface = socratic.SurfaceCustom
		}
	}

	// Ground in Reasoning Lab exercise when provided.
	if ref.ExerciseID != "" {
		if ex, ok := reasoning.Lookup(ref.ExerciseID); ok {
			if ref.ConceptID == "" {
				ref.ConceptID = ex.ConceptID
			}
			if topicTitle == "" {
				topicTitle = ex.ConceptLabel
				if topicTitle == "" {
					topicTitle = ex.Title
				}
			}
			if surface == "" {
				surface = socratic.SurfaceReasoning
			}
		}
	}

	// Ground in Course Mapper map / topic / unit when provided.
	if ref.MapID != "" {
		cmStore := s.courseMapperStore()
		if cmStore == nil {
			writeError(w, "Course Mapper storage is unavailable", http.StatusServiceUnavailable)
			return
		}
		mRec, topicRecs, err := cmStore.GetCourseMap(studentID, ref.MapID)
		if err != nil || mRec == nil {
			writeError(w, "course map not found", http.StatusNotFound)
			return
		}
		cm := mapFromRecords(mRec, topicRecs)
		examDate = strings.TrimSpace(cm.Meta.ExamDate.Value)
		unitFilter := strings.TrimSpace(req.UnitName)
		for _, t := range cm.Topics {
			if t.Status == "rejected" {
				continue
			}
			if ref.TopicID != "" && t.ID == ref.TopicID {
				topicTitle = t.Name
				if ref.ConceptID == "" {
					ref.ConceptID = t.ConceptID
				}
				syllabusNotes = t.Evidence
				break
			}
			if ref.TopicID == "" && unitFilter != "" && strings.EqualFold(strings.TrimSpace(t.Parent), unitFilter) {
				extraTopics = append(extraTopics, t.Name)
				if ref.ConceptID == "" && t.ConceptID != "" {
					ref.ConceptID = t.ConceptID
				}
			}
		}
		if topicTitle == "" && unitFilter != "" {
			topicTitle = unitFilter
		}
		if topicTitle == "" {
			topicTitle = strings.TrimSpace(cm.Meta.Title.Value)
		}
		if len(syllabusNotes) > 400 {
			syllabusNotes = strings.TrimSpace(syllabusNotes[:397]) + "..."
		}
		if surface == "" {
			surface = socratic.SurfaceCourseTopic
		}
	}

	// Enrich from Mathua's real DAG (Knowledge Points + unmastered prerequisites).
	if ref.ConceptID != "" {
		dag := s.eng.GetDAG()
		if c := dag.Concept(ref.ConceptID); c != nil {
			if topicTitle == "" {
				topicTitle = c.Label
			}
			for _, kp := range c.KnowledgePoints {
				if strings.TrimSpace(kp.Title) != "" {
					kpTitles = append(kpTitles, kp.Title)
				}
			}
			snapshots, _ := s.eng.LearnerSnapshots(studentID)
			for _, pid := range c.Prerequisites {
				if snapshotIsMastered(snapshots[pid]) {
					continue
				}
				label := pid
				if pc := dag.Concept(pid); pc != nil && pc.Label != "" {
					label = pc.Label
				}
				missingPrereqs = append(missingPrereqs, label)
			}
			if surface == "" {
				surface = socratic.SurfaceConcept
			}
		}
	}

	if custom := strings.TrimSpace(req.CustomTopic); custom != "" && topicTitle == "" {
		if len([]rune(custom)) > 160 {
			custom = strings.TrimSpace(string([]rune(custom)[:160]))
		}
		topicTitle = custom
		if surface == "" {
			surface = socratic.SurfaceCustom
		}
	}

	if topicTitle == "" {
		writeError(w, "provide concept_id, exercise_id, map_id, custom_topic or resume_state", http.StatusBadRequest)
		return
	}
	if surface == "" {
		surface = socratic.SurfaceCustom
	}

	if len(subskills) == 0 {
		subskills = socratic.BuildDefaultSubskills(topicTitle, ref.ConceptID, kpTitles, missingPrereqs, extraTopics)
	}
	activeID := ""
	if len(subskills) > 0 {
		activeID = subskills[0].ID
	}
	diagTarget := 3
	if len(subskills) >= 5 {
		diagTarget = 4
	}
	state := socratic.SessionState{
		Subskills:        subskills,
		DiagnosticAsked:  0,
		DiagnosticTarget: diagTarget,
		SyllabusNotes:    syllabusNotes,
		MissingPrereqs:   missingPrereqs,
		ExamDate:         examDate,
	}

	// Generate the opening turn (diagnostic Q1 or resumed focus question).
	dir := socratic.NextDirective(initialPhase, activeID, targetLevel, 0, &state, false)
	msgs := socratic.BuildTutorMessages(topicTitle, dir, state, nil, "")
	out, usedAI, isBYOK, provider, rateLimited := s.completeSocraticModel(w, r, studentID, msgs, topicTitle, dir)
	if rateLimited {
		return
	}

	move := out.Move
	if initialPhase == socratic.PhaseDiagnostic {
		move = "diagnostic"
	}
	turns := []socratic.SessionTurn{
		{
			Role:       "assistant",
			Content:    out.Reply,
			Phase:      initialPhase,
			Move:       move,
			SubskillID: activeID,
			CreatedAt:  time.Now().UTC().Format(time.RFC3339),
		},
	}

	refBytes, _ := json.Marshal(ref)
	stateBytes, _ := json.Marshal(state)
	turnsBytes, _ := json.Marshal(turns)
	rec, err := store.CreateSocraticSession(storage.SocraticSessionRecord{
		ID:               newSocraticSessionID(),
		StudentID:        studentID,
		Surface:          surface,
		TopicTitle:       topicTitle,
		SourceRefJSON:    string(refBytes),
		Phase:            initialPhase,
		TargetLevel:      targetLevel,
		DifficultyBias:   0,
		ActiveSubskillID: activeID,
		StateJSON:        string(stateBytes),
		TurnsJSON:        string(turnsBytes),
	})
	if err != nil {
		writeError(w, "could not create Socratic session", http.StatusInternalServerError)
		return
	}
	writeJSON(w, s.buildSocraticSessionView(rec, usedAI, isBYOK, provider))
}

func (s *Server) handleSocraticSessionTurn(w http.ResponseWriter, r *http.Request, studentID, sessionID string, store storage.SocraticStore) {
	ent := s.entitlementForStudent(studentID)
	if !ent.Allows(entitlements.CapabilityReasoningLab) && !ent.Allows(entitlements.CapabilityCourseMapper) {
		writeError(w, "Mathua Plus is required for the Socratic Tutor", http.StatusForbidden)
		return
	}
	rec, err := store.GetSocraticSession(studentID, sessionID)
	if err != nil {
		writeError(w, "could not load session", http.StatusInternalServerError)
		return
	}
	if rec == nil {
		writeError(w, "session not found", http.StatusNotFound)
		return
	}

	var req socraticSessionTurnRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSocraticBody)).Decode(&req); err != nil {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	var state socratic.SessionState
	var turns []socratic.SessionTurn
	_ = json.Unmarshal([]byte(rec.StateJSON), &state)
	_ = json.Unmarshal([]byte(rec.TurnsJSON), &turns)

	if len(turns)/2 >= socratic.MaxSessionTurns {
		writeError(w, "session turn limit reached; copy your state block to continue in a fresh session", http.StatusBadRequest)
		return
	}

	msg := strings.TrimSpace(req.Message)
	if len([]rune(msg)) > socratic.MaxMessageLen {
		writeError(w, "message is too long", http.StatusBadRequest)
		return
	}
	cmd := strings.ToLower(strings.TrimSpace(req.Command))

	// Recognize Jane Street typed commands seamlessly as well as UI button commands.
	if cmd == "" {
		switch strings.ToLower(msg) {
		case "harder":
			cmd = "harder"
		case "easier":
			cmd = "easier"
		case "just tell me":
			cmd = "just_tell_me"
		case "show progress":
			cmd = "show_progress"
		case "save state":
			cmd = "show_progress"
		}
	}

	justTellMe := false
	nowStr := time.Now().UTC().Format(time.RFC3339)

	switch cmd {
	case "set_target_level":
		if req.TargetLevel == 4 || req.TargetLevel == 5 {
			rec.TargetLevel = req.TargetLevel
		}
		if err := s.persistSocraticSession(store, rec, state, turns); err != nil {
			writeError(w, "could not save session", http.StatusInternalServerError)
			return
		}
		chain, isBYOK := s.aiChainForStudent(r.Context(), studentID)
		writeJSON(w, s.buildSocraticSessionView(*rec, chain != nil && chain.Enabled(), isBYOK, ""))
		return

	case "focus":
		target := strings.TrimSpace(req.FocusSubskill)
		for _, sub := range state.Subskills {
			if sub.ID == target {
				rec.ActiveSubskillID = target
				if rec.Phase == socratic.PhaseSkillMap {
					rec.Phase = socratic.PhaseTeaching
				}
				break
			}
		}
		if msg == "" {
			msg = "Let us switch focus to the selected subskill and ask me the next question."
		}

	case "start_teaching":
		if rec.Phase == socratic.PhaseSkillMap {
			rec.Phase = socratic.PhaseTeaching
		}
		if msg == "" {
			msg = "I am ready to begin teaching on the active subskill."
		}

	case "harder":
		if rec.DifficultyBias < 2 {
			rec.DifficultyBias++
		}
		if msg == "" {
			msg = "Make the next question harder."
		}

	case "easier":
		if rec.DifficultyBias > -2 {
			rec.DifficultyBias--
		}
		if msg == "" {
			msg = "Make the next question simpler and more concrete."
		}

	case "just_tell_me":
		justTellMe = true
		if msg == "" {
			msg = "Just tell me for this question, then re-test me from a different angle."
		}

	case "show_progress":
		block := socratic.FormatStateBlock(rec.TopicTitle, rec.Phase, rec.TargetLevel, rec.ActiveSubskillID, state)
		turns = append(turns,
			socratic.SessionTurn{Role: "user", Content: "Show progress", Phase: rec.Phase, Move: "command", CreatedAt: nowStr},
			socratic.SessionTurn{Role: "assistant", Content: block, Phase: rec.Phase, Move: "skill_map", CreatedAt: nowStr},
		)
		if err := s.persistSocraticSession(store, rec, state, turns); err != nil {
			writeError(w, "could not save session", http.StatusInternalServerError)
			return
		}
		chain, isBYOK := s.aiChainForStudent(r.Context(), studentID)
		writeJSON(w, s.buildSocraticSessionView(*rec, chain != nil && chain.Enabled(), isBYOK, ""))
		return
	}

	if msg == "" {
		writeError(w, "message or command is required", http.StatusBadRequest)
		return
	}

	// Build strict directive for this turn BEFORE calling the model.
	dir := socratic.NextDirective(rec.Phase, rec.ActiveSubskillID, rec.TargetLevel, rec.DifficultyBias, &state, justTellMe)
	msgs := socratic.BuildTutorMessages(rec.TopicTitle, dir, state, turns, msg)
	out, usedAI, isBYOK, provider, rateLimited := s.completeSocraticModel(w, r, studentID, msgs, rec.TopicTitle, dir)
	if rateLimited {
		return
	}

	// Server-enforced strict evaluation and phase transition.
	prevPhase := rec.Phase
	nextPhase, nextActive := socratic.ApplyTurnEvaluation(rec.Phase, rec.ActiveSubskillID, rec.TargetLevel, &state, out, justTellMe)
	rec.Phase = nextPhase
	rec.ActiveSubskillID = nextActive

	// If we just completed the final assessment, append a crisp summary note.
	replyText := out.Reply
	if nextPhase == socratic.PhaseCompleted && prevPhase != socratic.PhaseCompleted {
		if len(state.WeakestAreas) > 0 && !strings.Contains(strings.ToLower(replyText), "weakest") {
			replyText = replyText + "\n\nFinal assessment passed. Areas to keep sharp: " + strings.Join(state.WeakestAreas, "; ")
		}
	}

	turns = append(turns,
		socratic.SessionTurn{
			Role:       "user",
			Content:    msg,
			Phase:      prevPhase,
			SubskillID: rec.ActiveSubskillID,
			CreatedAt:  nowStr,
		},
		socratic.SessionTurn{
			Role:       "assistant",
			Content:    replyText,
			Phase:      nextPhase,
			Move:       out.Move,
			Assessment: out.Assessment,
			SubskillID: rec.ActiveSubskillID,
			CreatedAt:  nowStr,
		},
	)

	if err := s.persistSocraticSession(store, rec, state, turns); err != nil {
		writeError(w, "could not save session", http.StatusInternalServerError)
		return
	}
	writeJSON(w, s.buildSocraticSessionView(*rec, usedAI, isBYOK, provider))
}

func (s *Server) completeSocraticModel(
	w http.ResponseWriter,
	r *http.Request,
	studentID string,
	msgs []ai.Message,
	topicTitle string,
	dir socratic.TurnDirective,
) (out socratic.ModelTurnOutput, usedAI bool, isBYOK bool, provider string, rateLimited bool) {
	// Route through the learner's explicit AI provider preferences first.
	routed := s.routeAIForStudent(r.Context(), studentID, "socratic_tutor", ai.Request{
		Messages:  msgs,
		MaxTokens: socratic.SessionMaxOutputTokens,
	})
	if routed.Attempted {
		if routed.Err != nil || strings.TrimSpace(routed.Response.Text) == "" {
			return socratic.DeterministicTutorFallback(topicTitle, dir), false, true, "", false
		}
		label := routed.ProviderName
		if routed.UnderlyingProvider != "" {
			label = fmt.Sprintf("%s via %s", routed.UnderlyingProvider, routed.ProviderName)
		}
		if routed.ModelID != "" {
			label = fmt.Sprintf("%s · %s", label, routed.ModelID)
		}
		return socratic.ParseModelTurnOutput(routed.Response.Text), true, true, label, false
	}

	chain, byok := s.aiChainForStudent(r.Context(), studentID)
	if chain == nil || !chain.Enabled() {
		return socratic.DeterministicTutorFallback(topicTitle, dir), false, false, "", false
	}
	if !byok && !s.reserveAIUsage(w, r) {
		return socratic.ModelTurnOutput{}, false, false, "", true
	}
	res, err, handled := s.completeAI(w, r, chain, byok, ai.Request{
		Messages:  msgs,
		MaxTokens: socratic.SessionMaxOutputTokens,
	})
	if handled {
		return socratic.ModelTurnOutput{}, false, false, "", true
	}
	if err != nil || strings.TrimSpace(res.Response.Text) == "" {
		return socratic.DeterministicTutorFallback(topicTitle, dir), false, byok, "", false
	}
	return socratic.ParseModelTurnOutput(res.Response.Text), true, byok, res.Provider, false
}

func (s *Server) persistSocraticSession(store storage.SocraticStore, rec *storage.SocraticSessionRecord, state socratic.SessionState, turns []socratic.SessionTurn) error {
	stateBytes, _ := json.Marshal(state)
	turnsBytes, _ := json.Marshal(turns)
	rec.StateJSON = string(stateBytes)
	rec.TurnsJSON = string(turnsBytes)
	rec.UpdatedAt = time.Now().UTC()
	return store.UpdateSocraticSession(*rec)
}

func (s *Server) buildSocraticSessionView(rec storage.SocraticSessionRecord, usedAI bool, usingUserModel bool, provider string) socraticSessionView {
	var state socratic.SessionState
	var turns []socratic.SessionTurn
	var ref socratic.SourceRef
	_ = json.Unmarshal([]byte(rec.StateJSON), &state)
	_ = json.Unmarshal([]byte(rec.TurnsJSON), &turns)
	_ = json.Unmarshal([]byte(rec.SourceRefJSON), &ref)
	if state.Subskills == nil {
		state.Subskills = []socratic.Subskill{}
	}
	if turns == nil {
		turns = []socratic.SessionTurn{}
	}

	var action *socratic.SuggestedAction
	if ref.ConceptID != "" {
		label := rec.TopicTitle
		if c := s.eng.GetDAG().Concept(ref.ConceptID); c != nil && c.Label != "" {
			label = c.Label
		}
		action = &socratic.SuggestedAction{
			Label: "Practice in Learn: " + label,
			Href:  "/learn?concept=" + url.QueryEscape(ref.ConceptID),
		}
	}

	return socraticSessionView{
		ID:               rec.ID,
		Surface:          rec.Surface,
		TopicTitle:       rec.TopicTitle,
		SourceRef:        ref,
		Phase:            rec.Phase,
		TargetLevel:      rec.TargetLevel,
		DifficultyBias:   rec.DifficultyBias,
		ActiveSubskillID: rec.ActiveSubskillID,
		OverallPercent:   socratic.OverallPercent(state.Subskills, rec.TargetLevel),
		Subskills:        state.Subskills,
		Turns:            turns,
		DiagnosticAsked:  state.DiagnosticAsked,
		DiagnosticTarget: state.DiagnosticTarget,
		ReviewSubskillID: state.ReviewSubskillID,
		WeakestAreas:     state.WeakestAreas,
		StateBlock:       socratic.FormatStateBlock(rec.TopicTitle, rec.Phase, rec.TargetLevel, rec.ActiveSubskillID, state),
		UsedAI:           usedAI,
		UsingUserModel:   usingUserModel,
		Provider:         provider,
		SuggestedAction:  action,
		UpdatedAt:        rec.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

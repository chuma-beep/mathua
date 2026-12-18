package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/chuma-beep/mathua/internal/ai"
	"github.com/chuma-beep/mathua/internal/entitlements"
	"github.com/chuma-beep/mathua/internal/reasoning"
	"github.com/chuma-beep/mathua/internal/socratic"
)

const maxSocraticBody = 16 << 10

type socraticTurnRequest struct {
	Surface        string                `json:"surface"`
	ExerciseID     string                `json:"exercise_id,omitempty"`
	LastSubmission *reasoning.Submission `json:"last_submission,omitempty"`
	MapID          string                `json:"map_id,omitempty"`
	TopicID        string                `json:"topic_id,omitempty"`
	ConceptID      string                `json:"concept_id,omitempty"`
	Message        string                `json:"message,omitempty"`
	History        []socratic.Turn       `json:"history,omitempty"`
}

type socraticTurnResponse struct {
	Reply              string                    `json:"reply"`
	Turn               int                       `json:"turn"`
	MaxTurns           int                       `json:"max_turns"`
	UsedAI             bool                      `json:"used_ai"`
	UsingUserModel     bool                      `json:"using_user_model,omitempty"`
	Provider           string                    `json:"provider,omitempty"`
	UnderlyingProvider string                    `json:"underlying_provider,omitempty"`
	Model              string                    `json:"model,omitempty"`
	SuggestedAction    *socratic.SuggestedAction `json:"suggested_action,omitempty"`
}

// POST /api/socratic/turn runs one bounded, answer-safe Socratic reasoning turn
// for either the Reasoning Lab or a Course Mapper topic. It never writes XP,
// mastery, attempts or FSRS state, and always degrades cleanly to a
// deterministic guiding question when no AI provider is available.
func (s *Server) handleSocraticTurn(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	if !s.registeredAccount(studentID) {
		writeError(w, "create an account to use Socratic reasoning", http.StatusForbidden)
		return
	}

	var req socraticTurnRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSocraticBody)).Decode(&req); err != nil {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	req.Surface = strings.TrimSpace(req.Surface)
	req.Message = strings.TrimSpace(req.Message)
	if len([]rune(req.Message)) > socratic.MaxMessageLen {
		writeError(w, "message is too long", http.StatusBadRequest)
		return
	}

	history := socratic.SanitizeHistory(req.History)
	turn := socratic.UserTurnCount(history) + 1
	if turn > socratic.MaxTurns {
		writeError(w, "turn limit reached for this exercise; submit an answer or reset the conversation", http.StatusBadRequest)
		return
	}

	ent := s.entitlementForStudent(studentID)

	var (
		messages        []ai.Message
		fallbackReply   string
		suggestedAction *socratic.SuggestedAction
	)

	switch req.Surface {
	case socratic.SurfaceReasoning:
		if !ent.Allows(entitlements.CapabilityReasoningLab) {
			writeError(w, "Mathua Plus is required for Socratic reasoning in the Reasoning Lab", http.StatusForbidden)
			return
		}
		exID := strings.TrimSpace(req.ExerciseID)
		if exID == "" {
			writeError(w, "exercise_id is required", http.StatusBadRequest)
			return
		}
		ex, ok := reasoning.Lookup(exID)
		if !ok {
			writeError(w, "exercise not found", http.StatusNotFound)
			return
		}
		var sub reasoning.Submission
		if req.LastSubmission != nil {
			sub = *req.LastSubmission
		}
		diag := reasoning.Diagnose(ex, sub)
		fallbackReply = diag.SocraticHint
		if fallbackReply == "" {
			fallbackReply = "What exact hypothesis in the claim would fail first if you test a simple boundary case?"
		}
		if ex.ConceptID != "" {
			label := ex.ConceptLabel
			if label == "" {
				label = ex.ConceptID
			}
			suggestedAction = &socratic.SuggestedAction{
				Label: "Review concept: " + label,
				Href:  "/learn?concept=" + url.QueryEscape(ex.ConceptID),
			}
		}
		messages = socratic.BuildReasoningMessages(socratic.ReasoningContext{
			ExerciseTitle:    ex.Title,
			ExerciseKind:     string(ex.Kind),
			ConceptLabel:     ex.ConceptLabel,
			Prompt:           ex.Prompt,
			DiagnosisClass:   diag.ErrorClass,
			DiagnosisSummary: diag.Summary,
			DeterministicCue: fallbackReply,
		}, history, req.Message)

	case socratic.SurfaceCourseTopic:
		if !ent.Allows(entitlements.CapabilityCourseMapper) {
			writeError(w, "Mathua Plus is required for Socratic reasoning in Course Mapper", http.StatusForbidden)
			return
		}
		mapID := strings.TrimSpace(req.MapID)
		if mapID == "" {
			writeError(w, "map_id is required", http.StatusBadRequest)
			return
		}
		cmStore := s.courseMapperStore()
		if cmStore == nil {
			writeError(w, "Course Mapper storage is unavailable", http.StatusServiceUnavailable)
			return
		}
		mRec, topicRecs, err := cmStore.GetCourseMap(studentID, mapID)
		if err != nil || mRec == nil {
			writeError(w, "course map not found", http.StatusNotFound)
			return
		}
		cm := mapFromRecords(mRec, topicRecs)

		topicID := strings.TrimSpace(req.TopicID)
		conceptID := strings.TrimSpace(req.ConceptID)
		var topicName, unitName, snippet string
		for _, t := range cm.Topics {
			if topicID != "" && t.ID == topicID {
				topicName = t.Name
				unitName = t.Parent
				snippet = t.Evidence
				if conceptID == "" {
					conceptID = t.ConceptID
				}
				break
			}
			if topicID == "" && conceptID != "" && t.ConceptID == conceptID && t.Status != "rejected" {
				topicName = t.Name
				unitName = t.Parent
				snippet = t.Evidence
				break
			}
		}
		if len(snippet) > 400 {
			snippet = strings.TrimSpace(snippet[:397]) + "..."
		}

		dag := s.eng.GetDAG()
		snapshots, _ := s.eng.LearnerSnapshots(studentID)

		var (
			conceptLabel   string
			kpLabels       []string
			missingPrereqs []string
			firstPrereqID  string
			firstPrereqLbl string
		)
		if conceptID != "" {
			if c := dag.Concept(conceptID); c != nil {
				conceptLabel = c.Label
				for _, kp := range c.KnowledgePoints {
					if strings.TrimSpace(kp.Title) != "" {
						kpLabels = append(kpLabels, kp.Title)
					}
				}
				for _, pid := range c.Prerequisites {
					if snapshotIsMastered(snapshots[pid]) {
						continue
					}
					pLabel := pid
					if pc := dag.Concept(pid); pc != nil && pc.Label != "" {
						pLabel = pc.Label
					}
					missingPrereqs = append(missingPrereqs, pLabel)
					if firstPrereqID == "" {
						firstPrereqID = pid
						firstPrereqLbl = pLabel
					}
				}
			}
		}
		if topicName == "" {
			topicName = conceptLabel
		}
		if topicName == "" {
			writeError(w, "topic_id or concept_id is required", http.StatusBadRequest)
			return
		}
		if firstPrereqID != "" {
			suggestedAction = &socratic.SuggestedAction{
				Label: "Start prerequisite: " + firstPrereqLbl,
				Href:  "/learn?concept=" + url.QueryEscape(firstPrereqID),
			}
		} else if conceptID != "" && conceptLabel != "" {
			suggestedAction = &socratic.SuggestedAction{
				Label: "Start lesson: " + conceptLabel,
				Href:  "/learn?concept=" + url.QueryEscape(conceptID),
			}
		}

		courseTitle := strings.TrimSpace(cm.Meta.Title.Value)
		if courseTitle == "" {
			courseTitle = "Your course"
		}
		ctx := socratic.CourseTopicContext{
			CourseTitle:     courseTitle,
			TopicName:       topicName,
			UnitName:        unitName,
			SyllabusSnippet: snippet,
			ConceptLabel:    conceptLabel,
			KnowledgePoints: kpLabels,
			MissingPrereqs:  missingPrereqs,
			ExamDate:        strings.TrimSpace(cm.Meta.ExamDate.Value),
		}
		fallbackReply = socratic.DeterministicCourseTopicFallback(ctx)
		messages = socratic.BuildCourseTopicMessages(ctx, history, req.Message)

	default:
		writeError(w, "surface must be reasoning or course_topic", http.StatusBadRequest)
		return
	}

	// Try learner's explicitly routed AI connection first (zero silent substitution).
	routed := s.routeAIForStudent(r.Context(), studentID, "reasoning_coach", ai.Request{
		Messages:  messages,
		MaxTokens: socratic.MaxOutputTokens,
	})
	if routed.Attempted {
		if routed.Err != nil || strings.TrimSpace(routed.Response.Text) == "" {
			writeJSON(w, socraticTurnResponse{
				Reply:           fallbackReply,
				Turn:            turn,
				MaxTurns:        socratic.MaxTurns,
				UsedAI:          false,
				UsingUserModel:  true,
				SuggestedAction: suggestedAction,
			})
			return
		}
		writeJSON(w, socraticTurnResponse{
			Reply:              strings.TrimSpace(routed.Response.Text),
			Turn:               turn,
			MaxTurns:           socratic.MaxTurns,
			UsedAI:             true,
			UsingUserModel:     true,
			Provider:           routed.ProviderName,
			UnderlyingProvider: routed.UnderlyingProvider,
			Model:              routed.ModelID,
			SuggestedAction:    suggestedAction,
		})
		return
	}

	chain, isBYOK := s.aiChainForStudent(r.Context(), studentID)
	if chain == nil || !chain.Enabled() {
		writeJSON(w, socraticTurnResponse{
			Reply:           fallbackReply,
			Turn:            turn,
			MaxTurns:        socratic.MaxTurns,
			UsedAI:          false,
			SuggestedAction: suggestedAction,
		})
		return
	}

	if !isBYOK && !s.reserveAIUsage(w, r) {
		return
	}

	res, err, handled := s.completeAI(w, r, chain, isBYOK, ai.Request{
		Messages:  messages,
		MaxTokens: socratic.MaxOutputTokens,
	})
	if handled {
		return
	}
	if err != nil || strings.TrimSpace(res.Response.Text) == "" {
		writeJSON(w, socraticTurnResponse{
			Reply:           fallbackReply,
			Turn:            turn,
			MaxTurns:        socratic.MaxTurns,
			UsedAI:          false,
			SuggestedAction: suggestedAction,
		})
		return
	}

	writeJSON(w, socraticTurnResponse{
		Reply:           strings.TrimSpace(res.Response.Text),
		Turn:            turn,
		MaxTurns:        socratic.MaxTurns,
		UsedAI:          true,
		UsingUserModel:  isBYOK,
		Provider:        res.Provider,
		SuggestedAction: suggestedAction,
	})
}

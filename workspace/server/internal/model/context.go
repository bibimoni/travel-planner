package model

// RequestRunContext is the immutable context snapshot of one run. In particular, a retry
// uses the summary and fold selected by its original run, not a newer checkpoint.
type RequestRunContext struct {
	Summary                string         `json:"summary"`
	SummaryRevision        int64          `json:"summary_revision"`
	Recent                 []InputMessage `json:"recent"`
	NewTurn                []InputMessage `json:"new_turn"`
	Fold                   []InputMessage `json:"fold,omitempty"`
	LastFoldedRequestID    string         `json:"last_folded_request_id,omitempty"`
	PlanParametersAnswered bool           `json:"plan_parameters_answered,omitempty"`
	// PlanShortlist are the places the sender left in the shortlist of that form; nil when it showed none.
	PlanShortlist []string `json:"plan_shortlist"`
	// PlanPart is the part that form spoke of; nil when it was about the whole chuyến đi.
	PlanPart *PlanPartRef `json:"plan_part,omitempty"`
	// PlanLimits are the limits the sender left in that form; nil when it showed none.
	PlanLimits *PlanLimits `json:"plan_limits,omitempty"`
	// Outline is the khung as the sender left it in the form this run answers; nil without such a form.
	Outline *Outline `json:"outline,omitempty"`
}

// ContextSummary is the latest iterative checkpoint for one sender in one hội thoại.
type ContextSummary struct {
	Text                string
	Revision            int64
	LastFoldedRequestID string
}

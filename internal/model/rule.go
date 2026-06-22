package model

import "time"

type ReviewLog struct {
	ID        int       `json:"id"`
	ClaimID   int       `json:"claim_id"`
	RuleCode  string    `json:"rule_code"`
	RuleName  string    `json:"rule_name"`
	Passed    bool      `json:"passed"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}

type RuleResult struct {
	RuleCode   string
	RuleName   string
	Passed     bool
	Detail     string
	Action     RuleAction
}

type RuleAction string

const (
	ActionPass   RuleAction = "pass"
	ActionReject RuleAction = "reject"
	ActionManual RuleAction = "manual"
)

type RuleEngineResult struct {
	OverallPassed bool
	FinalAction   RuleAction
	Results       []RuleResult
	Remark        string
}

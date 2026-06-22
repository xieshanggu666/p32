package model

import "time"

type ClaimStatus string

const (
	ClaimStatusPending      ClaimStatus = "pending"
	ClaimStatusAutoApproved ClaimStatus = "auto_approved"
	ClaimStatusAutoRejected ClaimStatus = "auto_rejected"
	ClaimStatusManualReview ClaimStatus = "manual_review"
	ClaimStatusApproved     ClaimStatus = "approved"
	ClaimStatusRejected     ClaimStatus = "rejected"
)

type ClaimReviewResult string

const (
	ReviewPass     ClaimReviewResult = "pass"
	ReviewReject   ClaimReviewResult = "reject"
	ReviewManual   ClaimReviewResult = "manual"
)

type Claim struct {
	ID             int             `json:"id"`
	ClaimNo        string          `json:"claim_no"`
	PolicyID       int             `json:"policy_id"`
	PolicyNo       string          `json:"policy_no"`
	CustomerID     string          `json:"customer_id"`
	CustomerName   string          `json:"customer_name"`
	AccidentType   string          `json:"accident_type"`
	AccidentDate   string          `json:"accident_date"`
	ClaimAmount    float64         `json:"claim_amount"`
	Description    string          `json:"description"`
	SubmitterID    string          `json:"submitter_id"`
	SubmitterName  string          `json:"submitter_name"`
	Status         ClaimStatus     `json:"status"`
	ReviewResult   ClaimReviewResult `json:"review_result,omitempty"`
	ReviewRemark   string          `json:"review_remark,omitempty"`
	ReviewedAt     *time.Time      `json:"reviewed_at,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type CreateClaimRequest struct {
	PolicyNo      string  `json:"policy_no" binding:"required"`
	AccidentType  string  `json:"accident_type" binding:"required"`
	AccidentDate  string  `json:"accident_date" binding:"required"`
	ClaimAmount   float64 `json:"claim_amount" binding:"required,gt=0"`
	Description   string  `json:"description"`
	SubmitterID   string  `json:"submitter_id" binding:"required"`
	SubmitterName string  `json:"submitter_name" binding:"required"`
}

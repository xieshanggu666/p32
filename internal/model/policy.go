package model

import "time"

type PolicyStatus string

const (
	PolicyActive  PolicyStatus = "active"
	PolicyExpired PolicyStatus = "expired"
	PolicySuspend PolicyStatus = "suspend"
)

type Policy struct {
	ID             int         `json:"id"`
	PolicyNo       string      `json:"policy_no"`
	CustomerID     string      `json:"customer_id"`
	CustomerName   string      `json:"customer_name"`
	ProductType    string      `json:"product_type"`
	CoverageAmount float64     `json:"coverage_amount"`
	EffectiveDate  string      `json:"effective_date"`
	ExpiryDate     string      `json:"expiry_date"`
	Status         PolicyStatus `json:"status"`
	CoveredRisks   []string    `json:"covered_risks"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

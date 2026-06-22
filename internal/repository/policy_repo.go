package repository

import (
	"context"
	"insurance-claim-service/internal/database"
	"insurance-claim-service/internal/model"
)

type PolicyRepository interface {
	GetByPolicyNo(ctx context.Context, policyNo string) (*model.Policy, error)
	GetByID(ctx context.Context, id int) (*model.Policy, error)
}

type policyRepository struct{}

func NewPolicyRepository() PolicyRepository {
	return &policyRepository{}
}

func (r *policyRepository) GetByPolicyNo(ctx context.Context, policyNo string) (*model.Policy, error) {
	var policy model.Policy
	var coveredRisks []string

	query := `
		SELECT id, policy_no, customer_id, customer_name, product_type, 
		       coverage_amount, effective_date, expiry_date, status, 
		       covered_risks, created_at, updated_at
		FROM policies
		WHERE policy_no = $1
	`

	err := database.Pool.QueryRow(ctx, query, policyNo).Scan(
		&policy.ID,
		&policy.PolicyNo,
		&policy.CustomerID,
		&policy.CustomerName,
		&policy.ProductType,
		&policy.CoverageAmount,
		&policy.EffectiveDate,
		&policy.ExpiryDate,
		&policy.Status,
		&coveredRisks,
		&policy.CreatedAt,
		&policy.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	policy.CoveredRisks = coveredRisks
	return &policy, nil
}

func (r *policyRepository) GetByID(ctx context.Context, id int) (*model.Policy, error) {
	var policy model.Policy
	var coveredRisks []string

	query := `
		SELECT id, policy_no, customer_id, customer_name, product_type, 
		       coverage_amount, effective_date, expiry_date, status, 
		       covered_risks, created_at, updated_at
		FROM policies
		WHERE id = $1
	`

	err := database.Pool.QueryRow(ctx, query, id).Scan(
		&policy.ID,
		&policy.PolicyNo,
		&policy.CustomerID,
		&policy.CustomerName,
		&policy.ProductType,
		&policy.CoverageAmount,
		&policy.EffectiveDate,
		&policy.ExpiryDate,
		&policy.Status,
		&coveredRisks,
		&policy.CreatedAt,
		&policy.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	policy.CoveredRisks = coveredRisks
	return &policy, nil
}

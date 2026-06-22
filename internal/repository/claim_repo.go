package repository

import (
	"context"
	"fmt"
	"insurance-claim-service/internal/database"
	"insurance-claim-service/internal/model"
	"time"
)

type ClaimRepository interface {
	Create(ctx context.Context, claim *model.Claim) (*model.Claim, error)
	GetByID(ctx context.Context, id int) (*model.Claim, error)
	GetByClaimNo(ctx context.Context, claimNo string) (*model.Claim, error)
	List(ctx context.Context, status string, page, pageSize int) ([]*model.Claim, int64, error)
	UpdateStatus(ctx context.Context, id int, status model.ClaimStatus, result model.ClaimReviewResult, remark string) error
}

type claimRepository struct{}

func NewClaimRepository() ClaimRepository {
	return &claimRepository{}
}

func (r *claimRepository) Create(ctx context.Context, claim *model.Claim) (*model.Claim, error) {
	query := `
		INSERT INTO claims (
			claim_no, policy_id, policy_no, customer_id, customer_name,
			accident_type, accident_date, claim_amount, description,
			submitter_id, submitter_name, status
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
		) RETURNING id, created_at, updated_at
	`

	var id int
	var createdAt, updatedAt time.Time

	err := database.Pool.QueryRow(ctx, query,
		claim.ClaimNo,
		claim.PolicyID,
		claim.PolicyNo,
		claim.CustomerID,
		claim.CustomerName,
		claim.AccidentType,
		claim.AccidentDate,
		claim.ClaimAmount,
		claim.Description,
		claim.SubmitterID,
		claim.SubmitterName,
		claim.Status,
	).Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	claim.ID = id
	claim.CreatedAt = createdAt
	claim.UpdatedAt = updatedAt
	return claim, nil
}

func (r *claimRepository) GetByID(ctx context.Context, id int) (*model.Claim, error) {
	query := `
		SELECT id, claim_no, policy_id, policy_no, customer_id, customer_name,
		       accident_type, accident_date, claim_amount, description,
		       submitter_id, submitter_name, status, review_result, review_remark,
		       reviewed_at, created_at, updated_at
		FROM claims
		WHERE id = $1
	`

	var claim model.Claim
	var reviewResult *string
	var reviewRemark *string
	var reviewedAt *time.Time

	err := database.Pool.QueryRow(ctx, query, id).Scan(
		&claim.ID,
		&claim.ClaimNo,
		&claim.PolicyID,
		&claim.PolicyNo,
		&claim.CustomerID,
		&claim.CustomerName,
		&claim.AccidentType,
		&claim.AccidentDate,
		&claim.ClaimAmount,
		&claim.Description,
		&claim.SubmitterID,
		&claim.SubmitterName,
		&claim.Status,
		&reviewResult,
		&reviewRemark,
		&reviewedAt,
		&claim.CreatedAt,
		&claim.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if reviewResult != nil {
		claim.ReviewResult = model.ClaimReviewResult(*reviewResult)
	}
	if reviewRemark != nil {
		claim.ReviewRemark = *reviewRemark
	}
	claim.ReviewedAt = reviewedAt
	return &claim, nil
}

func (r *claimRepository) GetByClaimNo(ctx context.Context, claimNo string) (*model.Claim, error) {
	query := `
		SELECT id, claim_no, policy_id, policy_no, customer_id, customer_name,
		       accident_type, accident_date, claim_amount, description,
		       submitter_id, submitter_name, status, review_result, review_remark,
		       reviewed_at, created_at, updated_at
		FROM claims
		WHERE claim_no = $1
	`

	var claim model.Claim
	var reviewResult *string
	var reviewRemark *string
	var reviewedAt *time.Time

	err := database.Pool.QueryRow(ctx, query, claimNo).Scan(
		&claim.ID,
		&claim.ClaimNo,
		&claim.PolicyID,
		&claim.PolicyNo,
		&claim.CustomerID,
		&claim.CustomerName,
		&claim.AccidentType,
		&claim.AccidentDate,
		&claim.ClaimAmount,
		&claim.Description,
		&claim.SubmitterID,
		&claim.SubmitterName,
		&claim.Status,
		&reviewResult,
		&reviewRemark,
		&reviewedAt,
		&claim.CreatedAt,
		&claim.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if reviewResult != nil {
		claim.ReviewResult = model.ClaimReviewResult(*reviewResult)
	}
	if reviewRemark != nil {
		claim.ReviewRemark = *reviewRemark
	}
	claim.ReviewedAt = reviewedAt
	return &claim, nil
}

func (r *claimRepository) List(ctx context.Context, status string, page, pageSize int) ([]*model.Claim, int64, error) {
	offset := (page - 1) * pageSize

	whereClause := ""
	args := []interface{}{}
	argIdx := 1

	if status != "" && status != "all" {
		whereClause = fmt.Sprintf(" WHERE status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}

	countQuery := `SELECT COUNT(*) FROM claims` + whereClause
	listQuery := fmt.Sprintf(`
		SELECT id, claim_no, policy_no, customer_name, accident_type,
		       claim_amount, status, created_at
		FROM claims
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, pageSize, offset)

	var total int64
	countArgs := args
	if len(args) > 2 {
		countArgs = args[:len(args)-2]
	}
	err := database.Pool.QueryRow(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := database.Pool.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	claims := make([]*model.Claim, 0, pageSize)
	for rows.Next() {
		var claim model.Claim
		err := rows.Scan(
			&claim.ID,
			&claim.ClaimNo,
			&claim.PolicyNo,
			&claim.CustomerName,
			&claim.AccidentType,
			&claim.ClaimAmount,
			&claim.Status,
			&claim.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		claims = append(claims, &claim)
	}

	return claims, total, nil
}

func (r *claimRepository) UpdateStatus(ctx context.Context, id int, status model.ClaimStatus, result model.ClaimReviewResult, remark string) error {
	now := time.Now()
	query := `
		UPDATE claims 
		SET status = $1, review_result = $2, review_remark = $3, reviewed_at = $4, updated_at = $5
		WHERE id = $6
	`
	_, err := database.Pool.Exec(ctx, query, status, result, remark, now, now, id)
	return err
}

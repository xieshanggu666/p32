package repository

import (
	"context"
	"insurance-claim-service/internal/database"
	"insurance-claim-service/internal/model"
)

type ReviewLogRepository interface {
	BatchCreate(ctx context.Context, claimID int, results []model.RuleResult) error
	GetByClaimID(ctx context.Context, claimID int) ([]*model.ReviewLog, error)
}

type reviewLogRepository struct{}

func NewReviewLogRepository() ReviewLogRepository {
	return &reviewLogRepository{}
}

func (r *reviewLogRepository) BatchCreate(ctx context.Context, claimID int, results []model.RuleResult) error {
	if len(results) == 0 {
		return nil
	}

	tx, err := database.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO claim_review_logs (claim_id, rule_code, rule_name, passed, detail)
		VALUES ($1, $2, $3, $4, $5)
	`

	for _, result := range results {
		_, err := tx.Exec(ctx, query, claimID, result.RuleCode, result.RuleName, result.Passed, result.Detail)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *reviewLogRepository) GetByClaimID(ctx context.Context, claimID int) ([]*model.ReviewLog, error) {
	query := `
		SELECT id, claim_id, rule_code, rule_name, passed, detail, created_at
		FROM claim_review_logs
		WHERE claim_id = $1
		ORDER BY id ASC
	`

	rows, err := database.Pool.Query(ctx, query, claimID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]*model.ReviewLog, 0)
	for rows.Next() {
		var log model.ReviewLog
		err := rows.Scan(
			&log.ID,
			&log.ClaimID,
			&log.RuleCode,
			&log.RuleName,
			&log.Passed,
			&log.Detail,
			&log.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		logs = append(logs, &log)
	}

	return logs, nil
}

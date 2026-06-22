package service

import (
	"context"
	"fmt"
	"insurance-claim-service/internal/config"
	"insurance-claim-service/internal/model"
	"insurance-claim-service/internal/repository"
	"insurance-claim-service/internal/rules"
	"strings"
	"time"

	"github.com/google/uuid"
)

type ClaimService interface {
	SubmitClaim(ctx context.Context, req *model.CreateClaimRequest) (*model.Claim, *model.RuleEngineResult, error)
	GetClaim(ctx context.Context, id int) (*model.Claim, error)
	GetClaimByNo(ctx context.Context, claimNo string) (*model.Claim, error)
	ListClaims(ctx context.Context, status string, page, pageSize int) ([]*model.Claim, int64, error)
	GetReviewLogs(ctx context.Context, claimID int) ([]*model.ReviewLog, error)
	ManualReview(ctx context.Context, id int, approved bool, remark string) (*model.Claim, error)
}

type claimService struct {
	claimRepo     repository.ClaimRepository
	policyRepo    repository.PolicyRepository
	reviewLogRepo repository.ReviewLogRepository
	cfg           *config.RulesConfig
}

func NewClaimService(
	claimRepo repository.ClaimRepository,
	policyRepo repository.PolicyRepository,
	reviewLogRepo repository.ReviewLogRepository,
	cfg *config.RulesConfig,
) ClaimService {
	return &claimService{
		claimRepo:     claimRepo,
		policyRepo:    policyRepo,
		reviewLogRepo: reviewLogRepo,
		cfg:           cfg,
	}
}

func (s *claimService) SubmitClaim(ctx context.Context, req *model.CreateClaimRequest) (*model.Claim, *model.RuleEngineResult, error) {
	policy, err := s.policyRepo.GetByPolicyNo(ctx, req.PolicyNo)
	if err != nil {
		return nil, nil, fmt.Errorf("查询保单失败: %w", err)
	}

	claim := &model.Claim{
		ClaimNo:       generateClaimNo(),
		PolicyID:      policy.ID,
		PolicyNo:      policy.PolicyNo,
		CustomerID:    policy.CustomerID,
		CustomerName:  policy.CustomerName,
		AccidentType:  req.AccidentType,
		AccidentDate:  req.AccidentDate,
		ClaimAmount:   req.ClaimAmount,
		Description:   req.Description,
		SubmitterID:   req.SubmitterID,
		SubmitterName: req.SubmitterName,
		Status:        model.ClaimStatusPending,
	}

	ruleCtx := &rules.RuleContext{
		Claim:  claim,
		Policy: policy,
		Config: &rules.RuleConfig{
			HighRiskAmountThreshold: s.cfg.HighRiskAmountThreshold,
			MaxClaimRatio:           s.cfg.MaxClaimRatio,
		},
	}

	engineResult := rules.RunEngine(ruleCtx)

	switch engineResult.FinalAction {
	case model.ActionPass:
		claim.Status = model.ClaimStatusAutoApproved
		claim.ReviewResult = model.ReviewPass
	case model.ActionReject:
		claim.Status = model.ClaimStatusAutoRejected
		claim.ReviewResult = model.ReviewReject
	case model.ActionManual:
		claim.Status = model.ClaimStatusManualReview
		claim.ReviewResult = model.ReviewManual
	}
	claim.ReviewRemark = engineResult.Remark

	createdClaim, err := s.claimRepo.Create(ctx, claim)
	if err != nil {
		return nil, nil, fmt.Errorf("创建理赔单失败: %w", err)
	}

	if err := s.reviewLogRepo.BatchCreate(ctx, createdClaim.ID, engineResult.Results); err != nil {
		return nil, nil, fmt.Errorf("保存审核日志失败: %w", err)
	}

	return createdClaim, engineResult, nil
}

func (s *claimService) GetClaim(ctx context.Context, id int) (*model.Claim, error) {
	return s.claimRepo.GetByID(ctx, id)
}

func (s *claimService) GetClaimByNo(ctx context.Context, claimNo string) (*model.Claim, error) {
	return s.claimRepo.GetByClaimNo(ctx, claimNo)
}

func (s *claimService) ListClaims(ctx context.Context, status string, page, pageSize int) ([]*model.Claim, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return s.claimRepo.List(ctx, status, page, pageSize)
}

func (s *claimService) GetReviewLogs(ctx context.Context, claimID int) ([]*model.ReviewLog, error) {
	return s.reviewLogRepo.GetByClaimID(ctx, claimID)
}

func (s *claimService) ManualReview(ctx context.Context, id int, approved bool, remark string) (*model.Claim, error) {
	claim, err := s.claimRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("查询理赔单失败: %w", err)
	}

	if claim.Status != model.ClaimStatusManualReview {
		return nil, fmt.Errorf("当前状态不支持人工复核")
	}

	var status model.ClaimStatus
	var result model.ClaimReviewResult
	if approved {
		status = model.ClaimStatusApproved
		result = model.ReviewPass
	} else {
		status = model.ClaimStatusRejected
		result = model.ReviewReject
	}

	if err := s.claimRepo.UpdateStatus(ctx, id, status, result, remark); err != nil {
		return nil, fmt.Errorf("更新理赔单状态失败: %w", err)
	}

	return s.claimRepo.GetByID(ctx, id)
}

func generateClaimNo() string {
	now := time.Now()
	prefix := fmt.Sprintf("CLM%s", now.Format("20060102"))
	uuidStr := uuid.New().String()
	return prefix + strings.ToUpper(uuidStr[:8])
}

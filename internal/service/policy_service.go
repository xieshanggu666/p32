package service

import (
	"context"
	"insurance-claim-service/internal/model"
	"insurance-claim-service/internal/repository"
)

type PolicyService interface {
	GetPolicyByNo(ctx context.Context, policyNo string) (*model.Policy, error)
	GetPolicyByID(ctx context.Context, id int) (*model.Policy, error)
}

type policyService struct {
	policyRepo repository.PolicyRepository
}

func NewPolicyService(policyRepo repository.PolicyRepository) PolicyService {
	return &policyService{
		policyRepo: policyRepo,
	}
}

func (s *policyService) GetPolicyByNo(ctx context.Context, policyNo string) (*model.Policy, error) {
	return s.policyRepo.GetByPolicyNo(ctx, policyNo)
}

func (s *policyService) GetPolicyByID(ctx context.Context, id int) (*model.Policy, error) {
	return s.policyRepo.GetByID(ctx, id)
}

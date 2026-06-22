package rules

import (
	"insurance-claim-service/internal/model"
)

type Rule interface {
	Code() string
	Name() string
	Evaluate(ctx *RuleContext) model.RuleResult
}

type RuleContext struct {
	Claim       *model.Claim
	Policy      *model.Policy
	Config      *RuleConfig
}

type RuleConfig struct {
	HighRiskAmountThreshold float64
	MaxClaimRatio           float64
}

var defaultRules = []Rule{
	&PolicyValidityRule{},
	&AccidentTypeRule{},
	&ClaimAmountLimitRule{},
	&HighRiskAmountRule{},
	&ClaimDateRule{},
}

func RegisterRule(rule Rule) {
	defaultRules = append(defaultRules, rule)
}

func GetRules() []Rule {
	return defaultRules
}

func RunEngine(ctx *RuleContext) *model.RuleEngineResult {
	results := make([]model.RuleResult, 0, len(defaultRules))
	finalAction := model.ActionPass
	allPassed := true

	for _, rule := range defaultRules {
		result := rule.Evaluate(ctx)
		results = append(results, result)

		if !result.Passed {
			allPassed = false
			switch result.Action {
			case model.ActionReject:
				finalAction = model.ActionReject
			case model.ActionManual:
				if finalAction != model.ActionReject {
					finalAction = model.ActionManual
				}
			}
		}
	}

	var remark string
	switch finalAction {
	case model.ActionPass:
		remark = "所有规则校验通过，自动初审通过"
	case model.ActionReject:
		remark = "触发强制驳回规则，自动打回"
	case model.ActionManual:
		remark = "存在待确认风险，转人工复核"
	}

	return &model.RuleEngineResult{
		OverallPassed: allPassed,
		FinalAction:   finalAction,
		Results:       results,
		Remark:        remark,
	}
}

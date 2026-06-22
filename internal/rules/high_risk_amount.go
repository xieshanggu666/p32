package rules

import (
	"fmt"
	"insurance-claim-service/internal/model"
)

type HighRiskAmountRule struct{}

func (r *HighRiskAmountRule) Code() string {
	return "HIGH_RISK_AMOUNT"
}

func (r *HighRiskAmountRule) Name() string {
	return "高风险金额风控校验"
}

func (r *HighRiskAmountRule) Evaluate(ctx *RuleContext) model.RuleResult {
	if ctx.Claim.ClaimAmount >= ctx.Config.HighRiskAmountThreshold {
		return model.RuleResult{
			RuleCode: r.Code(),
			RuleName: r.Name(),
			Passed:   false,
			Detail:   fmt.Sprintf("理赔金额 %.2f 达到高风险阈值 %.2f，需人工复核", ctx.Claim.ClaimAmount, ctx.Config.HighRiskAmountThreshold),
			Action:   model.ActionManual,
		}
	}

	return model.RuleResult{
		RuleCode: r.Code(),
		RuleName: r.Name(),
		Passed:   true,
		Detail:   fmt.Sprintf("理赔金额 %.2f 低于高风险阈值", ctx.Claim.ClaimAmount),
		Action:   model.ActionPass,
	}
}

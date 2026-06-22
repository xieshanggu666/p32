package rules

import (
	"fmt"
	"insurance-claim-service/internal/model"
)

type ClaimAmountLimitRule struct{}

func (r *ClaimAmountLimitRule) Code() string {
	return "CLAIM_AMOUNT_LIMIT"
}

func (r *ClaimAmountLimitRule) Name() string {
	return "理赔金额上限校验"
}

func (r *ClaimAmountLimitRule) Evaluate(ctx *RuleContext) model.RuleResult {
	if ctx.Policy == nil {
		return model.RuleResult{
			RuleCode: r.Code(),
			RuleName: r.Name(),
			Passed:   false,
			Detail:   "保单不存在，无法校验金额上限",
			Action:   model.ActionReject,
		}
	}

	if ctx.Claim.ClaimAmount > ctx.Policy.CoverageAmount {
		return model.RuleResult{
			RuleCode: r.Code(),
			RuleName: r.Name(),
			Passed:   false,
			Detail:   fmt.Sprintf("理赔金额 %.2f 超过保单保额 %.2f", ctx.Claim.ClaimAmount, ctx.Policy.CoverageAmount),
			Action:   model.ActionReject,
		}
	}

	ratio := ctx.Claim.ClaimAmount / ctx.Policy.CoverageAmount
	if ratio > ctx.Config.MaxClaimRatio {
		return model.RuleResult{
			RuleCode: r.Code(),
			RuleName: r.Name(),
			Passed:   false,
			Detail:   fmt.Sprintf("理赔金额占保额比例 %.2f%% 超过阈值 %.2f%%", ratio*100, ctx.Config.MaxClaimRatio*100),
			Action:   model.ActionManual,
		}
	}

	return model.RuleResult{
		RuleCode: r.Code(),
		RuleName: r.Name(),
		Passed:   true,
		Detail:   fmt.Sprintf("理赔金额 %.2f 在保额范围内", ctx.Claim.ClaimAmount),
		Action:   model.ActionPass,
	}
}

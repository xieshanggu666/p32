package rules

import (
	"fmt"
	"insurance-claim-service/internal/model"
	"time"
)

type PolicyValidityRule struct{}

func (r *PolicyValidityRule) Code() string {
	return "POLICY_VALIDITY"
}

func (r *PolicyValidityRule) Name() string {
	return "保单有效性校验"
}

func (r *PolicyValidityRule) Evaluate(ctx *RuleContext) model.RuleResult {
	if ctx.Policy == nil {
		return model.RuleResult{
			RuleCode: r.Code(),
			RuleName: r.Name(),
			Passed:   false,
			Detail:   "保单不存在",
			Action:   model.ActionReject,
		}
	}

	if ctx.Policy.Status != model.PolicyActive {
		return model.RuleResult{
			RuleCode: r.Code(),
			RuleName: r.Name(),
			Passed:   false,
			Detail:   fmt.Sprintf("保单状态异常: %s", ctx.Policy.Status),
			Action:   model.ActionReject,
		}
	}

	now := time.Now()
	effDate, _ := time.Parse("2006-01-02", ctx.Policy.EffectiveDate)
	expDate, _ := time.Parse("2006-01-02", ctx.Policy.ExpiryDate)

	if now.Before(effDate) {
		return model.RuleResult{
			RuleCode: r.Code(),
			RuleName: r.Name(),
			Passed:   false,
			Detail:   "保单尚未生效",
			Action:   model.ActionReject,
		}
	}

	if now.After(expDate) {
		return model.RuleResult{
			RuleCode: r.Code(),
			RuleName: r.Name(),
			Passed:   false,
			Detail:   "保单已过期",
			Action:   model.ActionReject,
		}
	}

	return model.RuleResult{
		RuleCode: r.Code(),
		RuleName: r.Name(),
		Passed:   true,
		Detail:   "保单有效",
		Action:   model.ActionPass,
	}
}

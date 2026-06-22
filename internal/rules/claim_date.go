package rules

import (
	"fmt"
	"insurance-claim-service/internal/model"
	"time"
)

type ClaimDateRule struct{}

func (r *ClaimDateRule) Code() string {
	return "CLAIM_DATE_VALIDITY"
}

func (r *ClaimDateRule) Name() string {
	return "事故日期有效性校验"
}

func (r *ClaimDateRule) Evaluate(ctx *RuleContext) model.RuleResult {
	if ctx.Policy == nil {
		return model.RuleResult{
			RuleCode: r.Code(),
			RuleName: r.Name(),
			Passed:   false,
			Detail:   "保单不存在，无法校验事故日期",
			Action:   model.ActionReject,
		}
	}

	accidentDate, err := time.Parse("2006-01-02", ctx.Claim.AccidentDate)
	if err != nil {
		return model.RuleResult{
			RuleCode: r.Code(),
			RuleName: r.Name(),
			Passed:   false,
			Detail:   fmt.Sprintf("事故日期格式错误: %s", ctx.Claim.AccidentDate),
			Action:   model.ActionReject,
		}
	}

	effDate, _ := time.Parse("2006-01-02", ctx.Policy.EffectiveDate)
	expDate, _ := time.Parse("2006-01-02", ctx.Policy.ExpiryDate)

	if accidentDate.Before(effDate) {
		return model.RuleResult{
			RuleCode: r.Code(),
			RuleName: r.Name(),
			Passed:   false,
			Detail:   "事故发生日期早于保单生效日期",
			Action:   model.ActionReject,
		}
	}

	if accidentDate.After(expDate) {
		return model.RuleResult{
			RuleCode: r.Code(),
			RuleName: r.Name(),
			Passed:   false,
			Detail:   "事故发生日期晚于保单到期日期",
			Action:   model.ActionReject,
		}
	}

	now := time.Now()
	if accidentDate.After(now) {
		return model.RuleResult{
			RuleCode: r.Code(),
			RuleName: r.Name(),
			Passed:   false,
			Detail:   "事故发生日期晚于当前日期",
			Action:   model.ActionManual,
		}
	}

	return model.RuleResult{
		RuleCode: r.Code(),
		RuleName: r.Name(),
		Passed:   true,
		Detail:   "事故日期在保单有效期内",
		Action:   model.ActionPass,
	}
}

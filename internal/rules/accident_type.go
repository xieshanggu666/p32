package rules

import (
	"fmt"
	"insurance-claim-service/internal/model"
	"strings"
)

type AccidentTypeRule struct{}

func (r *AccidentTypeRule) Code() string {
	return "ACCIDENT_TYPE_COVERAGE"
}

func (r *AccidentTypeRule) Name() string {
	return "事故类型承保范围校验"
}

func (r *AccidentTypeRule) Evaluate(ctx *RuleContext) model.RuleResult {
	if ctx.Policy == nil {
		return model.RuleResult{
			RuleCode: r.Code(),
			RuleName: r.Name(),
			Passed:   false,
			Detail:   "保单不存在，无法校验承保范围",
			Action:   model.ActionReject,
		}
	}

	accidentType := strings.ToLower(ctx.Claim.AccidentType)

	for _, risk := range ctx.Policy.CoveredRisks {
		if strings.ToLower(risk) == accidentType {
			return model.RuleResult{
				RuleCode: r.Code(),
				RuleName: r.Name(),
				Passed:   true,
				Detail:   fmt.Sprintf("事故类型 %s 在承保范围内", ctx.Claim.AccidentType),
				Action:   model.ActionPass,
			}
		}
	}

	return model.RuleResult{
		RuleCode: r.Code(),
		RuleName: r.Name(),
		Passed:   false,
		Detail:   fmt.Sprintf("事故类型 %s 不在承保范围内，承保风险: %v", ctx.Claim.AccidentType, ctx.Policy.CoveredRisks),
		Action:   model.ActionReject,
	}
}

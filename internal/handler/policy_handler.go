package handler

import (
	"insurance-claim-service/internal/service"

	"github.com/gin-gonic/gin"
)

type PolicyHandler struct {
	policyService service.PolicyService
}

func NewPolicyHandler(policyService service.PolicyService) *PolicyHandler {
	return &PolicyHandler{
		policyService: policyService,
	}
}

func (h *PolicyHandler) GetPolicyByNo(c *gin.Context) {
	policyNo := c.Param("policyNo")
	if policyNo == "" {
		BadRequest(c, "保单号不能为空")
		return
	}

	policy, err := h.policyService.GetPolicyByNo(c.Request.Context(), policyNo)
	if err != nil {
		InternalError(c, err.Error())
		return
	}
	if policy == nil {
		NotFound(c, "保单不存在")
		return
	}

	Success(c, policy)
}

func (h *PolicyHandler) GetPolicyByID(c *gin.Context) {
	id, err := GetParamInt(c, "id")
	if err != nil {
		BadRequest(c, "无效的ID")
		return
	}

	policy, err := h.policyService.GetPolicyByID(c.Request.Context(), id)
	if err != nil {
		InternalError(c, err.Error())
		return
	}
	if policy == nil {
		NotFound(c, "保单不存在")
		return
	}

	Success(c, policy)
}

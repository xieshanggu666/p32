package handler

import (
	"insurance-claim-service/internal/model"
	"insurance-claim-service/internal/service"

	"github.com/gin-gonic/gin"
)

type ClaimHandler struct {
	claimService service.ClaimService
}

func NewClaimHandler(claimService service.ClaimService) *ClaimHandler {
	return &ClaimHandler{
		claimService: claimService,
	}
}

type SubmitClaimResponse struct {
	Claim   *model.Claim              `json:"claim"`
	Results *model.RuleEngineResult `json:"review_results"`
}

func (h *ClaimHandler) SubmitClaim(c *gin.Context) {
	var req model.CreateClaimRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "参数错误: "+err.Error())
		return
	}

	claim, results, err := h.claimService.SubmitClaim(c.Request.Context(), &req)
	if err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, SubmitClaimResponse{
		Claim:   claim,
		Results: results,
	})
}

func (h *ClaimHandler) GetClaim(c *gin.Context) {
	id, err := GetParamInt(c, "id")
	if err != nil {
		BadRequest(c, "无效的ID")
		return
	}

	claim, err := h.claimService.GetClaim(c.Request.Context(), id)
	if err != nil {
		InternalError(c, err.Error())
		return
	}
	if claim == nil {
		NotFound(c, "理赔单不存在")
		return
	}

	Success(c, claim)
}

func (h *ClaimHandler) GetClaimByNo(c *gin.Context) {
	claimNo := c.Param("claimNo")
	if claimNo == "" {
		BadRequest(c, "理赔单号不能为空")
		return
	}

	claim, err := h.claimService.GetClaimByNo(c.Request.Context(), claimNo)
	if err != nil {
		InternalError(c, err.Error())
		return
	}
	if claim == nil {
		NotFound(c, "理赔单不存在")
		return
	}

	Success(c, claim)
}

func (h *ClaimHandler) ListClaims(c *gin.Context) {
	status := c.Query("status")
	page := GetQueryInt(c, "page", 1)
	pageSize := GetQueryInt(c, "page_size", 20)

	claims, total, err := h.claimService.ListClaims(c.Request.Context(), status, page, pageSize)
	if err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, PageData{
		List:     claims,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *ClaimHandler) GetReviewLogs(c *gin.Context) {
	id, err := GetParamInt(c, "id")
	if err != nil {
		BadRequest(c, "无效的ID")
		return
	}

	logs, err := h.claimService.GetReviewLogs(c.Request.Context(), id)
	if err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, logs)
}

type ManualReviewRequest struct {
	Approved bool   `json:"approved" binding:"required"`
	Remark   string `json:"remark"`
}

func (h *ClaimHandler) ManualReview(c *gin.Context) {
	id, err := GetParamInt(c, "id")
	if err != nil {
		BadRequest(c, "无效的ID")
		return
	}

	var req ManualReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "参数错误: "+err.Error())
		return
	}

	claim, err := h.claimService.ManualReview(c.Request.Context(), id, req.Approved, req.Remark)
	if err != nil {
		InternalError(c, err.Error())
		return
	}

	Success(c, claim)
}

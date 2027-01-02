package handler

import (
	"context"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/enterprise"
	"github.com/Wei-Shaw/sub2api/internal/enterpriseidentity"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
)

type enterpriseBalanceAllocationStore interface {
	ListBalanceAllocations(context.Context, int64, int64) (*enterprise.BalanceAllocationList, error)
	SetBalanceAllocation(context.Context, enterprise.SetBalanceAllocationParams) (*enterprise.BalanceAllocation, error)
}

func (h *EnterpriseAllocationHandler) ListBalance(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	enterpriseID, err := strconv.ParseInt(c.Query("enterprise_id"), 10, 64)
	if err != nil || enterpriseID <= 0 {
		response.BadRequest(c, "Invalid enterprise ID")
		return
	}
	if claims, exists := enterpriseidentity.ClaimsFromContext(c); exists && claims.EnterpriseID != enterpriseID {
		writeEnterpriseAllocationError(c, enterprise.ErrEnterpriseAccessDenied)
		return
	}
	store, ok := h.store.(enterpriseBalanceAllocationStore)
	if !ok {
		response.Error(c, 503, "Enterprise balance allocations are unavailable")
		return
	}
	result, err := store.ListBalanceAllocations(c.Request.Context(), subject.UserID, enterpriseID)
	if err != nil {
		writeEnterpriseAllocationError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *EnterpriseAllocationHandler) SetBalance(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	employeeID, err := strconv.ParseInt(c.Param("employee_id"), 10, 64)
	var req struct {
		EnterpriseID    int64  `json:"enterprise_id" binding:"required"`
		Credit          string `json:"credit" binding:"required"`
		ExpectedVersion *int64 `json:"expected_version" binding:"required"`
		Reason          string `json:"reason" binding:"required"`
	}
	if err != nil || employeeID <= 0 || c.ShouldBindJSON(&req) != nil || req.EnterpriseID <= 0 || *req.ExpectedVersion < 0 {
		response.BadRequest(c, "Invalid balance allocation request")
		return
	}
	if claims, exists := enterpriseidentity.ClaimsFromContext(c); exists && claims.EnterpriseID != req.EnterpriseID {
		writeEnterpriseAllocationError(c, enterprise.ErrEnterpriseAccessDenied)
		return
	}
	store, ok := h.store.(enterpriseBalanceAllocationStore)
	if !ok {
		response.Error(c, 503, "Enterprise balance allocations are unavailable")
		return
	}
	result, err := store.SetBalanceAllocation(c.Request.Context(), enterprise.SetBalanceAllocationParams{EnterpriseID: req.EnterpriseID, EmployeeID: employeeID, RequesterUserID: subject.UserID, Credit: req.Credit, Reason: req.Reason, ExpectedVersion: *req.ExpectedVersion})
	if err != nil {
		writeEnterpriseAllocationError(c, err)
		return
	}
	response.Success(c, result)
}

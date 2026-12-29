package enterpriseidentity

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type restoreBrandDefaultsRequest struct {
	Slot string `json:"slot"`
}

func (h *Handler) ListPlatformBrandPresets(c *gin.Context) {
	includeDisabled := strings.EqualFold(strings.TrimSpace(c.Query("include_disabled")), "true")
	items, err := h.service.ListBrandPresets(c.Request.Context(), includeDisabled)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, items)
}

func (h *Handler) GetPlatformBrandPreset(c *gin.Context) {
	item, err := h.service.GetBrandPreset(c.Request.Context(), c.Param("id"))
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, item)
}

func (h *Handler) CreatePlatformBrandPreset(c *gin.Context) {
	var req BrandPresetInput
	if !bind(c, &req) {
		return
	}
	item, err := h.service.CreateBrandPreset(c.Request.Context(), req)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Created(c, item)
}

func (h *Handler) UpdatePlatformBrandPreset(c *gin.Context) {
	var req BrandPresetInput
	if !bind(c, &req) {
		return
	}
	item, err := h.service.UpdateBrandPreset(c.Request.Context(), c.Param("id"), req)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, item)
}

func (h *Handler) DisablePlatformBrandPreset(c *gin.Context) {
	item, err := h.service.SetBrandPresetStatus(c.Request.Context(), c.Param("id"), BrandPresetStatusDisabled)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, item)
}

func (h *Handler) EnablePlatformBrandPreset(c *gin.Context) {
	item, err := h.service.SetBrandPresetStatus(c.Request.Context(), c.Param("id"), BrandPresetStatusActive)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, item)
}

func readMultipartBrandImage(c *gin.Context) ([]byte, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBrandBackgroundBytes+(1<<20))
	fileHeader, err := c.FormFile("file")
	if err != nil || fileHeader.Size <= 0 || fileHeader.Size > maxBrandBackgroundBytes {
		return nil, errInvalidBrand
	}
	file, err := fileHeader.Open()
	if err != nil {
		return nil, errInvalidBrand
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, maxBrandBackgroundBytes+1))
	if err != nil || int64(len(data)) > maxBrandBackgroundBytes {
		return nil, errInvalidBrand
	}
	return data, nil
}

func (h *Handler) UploadPlatformBrandAsset(c *gin.Context) {
	slot := strings.TrimSpace(c.PostForm("slot"))
	if slot == "" {
		slot = strings.TrimSpace(c.Query("slot"))
	}
	if !isValidBrandSlot(slot) {
		response.ErrorFrom(c, errInvalidBrand)
		return
	}
	data, err := readMultipartBrandImage(c)
	if response.ErrorFrom(c, err) {
		return
	}
	asset, err := h.service.UploadPlatformBrandAsset(c.Request.Context(), slot, c.PostForm("sha256"), data)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Created(c, asset)
}

func (h *Handler) GetPlatformBrandAsset(c *gin.Context) {
	data, contentType, err := h.service.ReadBrandAssetByID(c.Request.Context(), c.Param("assetId"))
	if response.ErrorFrom(c, err) {
		return
	}
	c.Header("Cache-Control", "public, max-age=300")
	c.Data(http.StatusOK, contentType, data)
}

func (h *Handler) getPublicBrandAsset(c *gin.Context) {
	c.Header("Vary", "Host")
	slot := strings.TrimSpace(c.Param("slot"))
	if !isValidBrandSlot(slot) {
		response.ErrorFrom(c, errNotFound)
		return
	}
	e, err := h.service.enterpriseByHost(c.Request.Context(), requestHost(c.Request))
	if response.ErrorFrom(c, err) {
		return
	}
	data, contentType, err := h.service.ReadBrandAsset(c.Request.Context(), e.ID, slot)
	if response.ErrorFrom(c, err) {
		return
	}
	c.Header("Cache-Control", "public, max-age=300")
	c.Data(http.StatusOK, contentType, data)
}

func (h *Handler) uploadBrandAsset(c *gin.Context) {
	claims := mustClaims(c)
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	slot := strings.TrimSpace(c.Param("slot"))
	if !isValidBrandSlot(slot) {
		response.ErrorFrom(c, errInvalidBrand)
		h.recordRejectedAudit(ctx, claims.EnterpriseID, "brand.asset.upload", "enterprise_branding", &claims.EnterpriseID, "invalid_request")
		return
	}
	data, err := readMultipartBrandImage(c)
	if response.ErrorFrom(c, err) {
		h.recordRejectedAudit(ctx, claims.EnterpriseID, "brand.asset.upload", "enterprise_branding", &claims.EnterpriseID, "invalid_request")
		return
	}
	asset, err := h.service.UploadBrandAsset(ctx, claims.EnterpriseID, slot, c.PostForm("sha256"), data)
	if response.ErrorFrom(c, err) {
		h.recordRejectedAudit(ctx, claims.EnterpriseID, "brand.asset.upload", "enterprise_branding", &claims.EnterpriseID, "rejected")
		return
	}
	response.Success(c, asset)
}

func (h *Handler) restoreBrandDefaults(c *gin.Context) {
	claims := mustClaims(c)
	ctx := WithAuditActor(c.Request.Context(), fmt.Sprintf("enterprise_%s:%d", claims.PrincipalType, claims.PrincipalID))
	var req restoreBrandDefaultsRequest
	if c.Request.ContentLength > 0 {
		if !bind(c, &req) {
			_ = h.service.RecordRejectedAuditEvent(ctx, claims.EnterpriseID, "brand.restore", "enterprise_branding", &claims.EnterpriseID, "invalid_request")
			return
		}
	}
	brand, err := h.service.RestoreBrandDefaults(ctx, claims.EnterpriseID, req.Slot)
	if response.ErrorFrom(c, err) {
		_ = h.service.RecordRejectedAuditEvent(ctx, claims.EnterpriseID, "brand.restore", "enterprise_branding", &claims.EnterpriseID, "rejected")
		return
	}
	response.Success(c, brand)
}

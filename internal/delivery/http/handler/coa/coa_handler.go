package coa

import (
	"net/http"
	"strconv"
	"strings"

	"BE-FINANCE/internal/delivery/http/responses"
	"BE-FINANCE/internal/domain"
	"BE-FINANCE/internal/infrastructure/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type COAHandler struct {
	coaUC domain.COAUsecase
}

func NewCOAHandler(uc domain.COAUsecase) *COAHandler {
	return &COAHandler{coaUC: uc}
}

func (h *COAHandler) GetLabels(c *fiber.Ctx) error {
	accountGroup, _ := strconv.Atoi(c.Query("account_group", "0"))
	subGroup1 := c.Query("sub_group_1", "")
	reportPosition := c.Query("report_position", "")

	filter := domain.COALabelFilter{
		AccountGroup:   accountGroup,
		SubGroup1:      subGroup1,
		ReportPosition: reportPosition,
	}

	labels := h.coaUC.GetLabels(filter)
	return responses.SuccessResponse(c, http.StatusOK, "Berhasil mengambil label COA", labels)
}

func (h *COAHandler) GetList(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	search := c.Query("search", "")
	accountGroup, _ := strconv.Atoi(c.Query("account_group", "0"))
	reportPosition := c.Query("report_position", "")
	sortBy := c.Query("sort_by", "account_code")
	sortOrder := c.Query("sort_order", "asc")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	params := domain.COAListParams{
		CompanyID:      companyID,
		Page:           page,
		Limit:          limit,
		Search:         search,
		AccountGroup:   accountGroup,
		ReportPosition: reportPosition,
		SortBy:         sortBy,
		SortOrder:      sortOrder,
	}

	// Parse is_locked filter
	if isLockedStr := c.Query("is_locked"); isLockedStr != "" {
		isLocked := isLockedStr == "true"
		params.IsLocked = &isLocked
	}

	items, pagination, err := h.coaUC.GetList(c.UserContext(), params)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data COA", nil)
	}

	resp := make([]COAResponse, 0, len(items))
	for _, item := range items {
		resp = append(resp, COAResponse{
			ID:             item.ID,
			AccountCode:    item.AccountCode,
			AccountName:    item.AccountName,
			AccountGroup:   item.AccountGroup,
			ReportPosition: item.ReportPosition,
			IsLocked:       item.IsLocked,
			Notes:          item.Notes,
			CreatedBy:      item.CreatedBy,
			CreatorName:    item.CreatorName,
			UpdatedBy:      item.UpdatedBy,
			UpdaterName:    item.UpdaterName,
			CreatedAt:      item.CreatedAt,
			UpdatedAt:      item.UpdatedAt,
		})
	}

	return responses.SuccessResponseWithPagination(c, http.StatusOK, "Berhasil mengambil data COA", resp, pagination)
}

func (h *COAHandler) GetByID(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	coaID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "COA ID bukan UUID yang valid")
	}

	coa, err := h.coaUC.GetByID(c.UserContext(), companyID, coaID)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "COA tidak ditemukan", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "COA bukan bagian dari company Anda")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data COA", nil)
	}

	resp := COAResponse{
		ID:             coa.ID,
		AccountCode:    coa.AccountCode,
		AccountName:    coa.AccountName,
		AccountGroup:   coa.AccountGroup,
		ReportPosition: coa.ReportPosition,
		IsLocked:       coa.IsLocked,
		Notes:          coa.Notes,
		CreatedBy:      coa.CreatedBy,
		UpdatedBy:      coa.UpdatedBy,
		CreatedAt:      coa.CreatedAt,
		UpdatedAt:      coa.UpdatedAt,
	}

	return responses.SuccessResponse(c, http.StatusOK, "Berhasil mengambil data COA", resp)
}

func (h *COAHandler) Create(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	userIDStr, ok := c.Locals("user_id").(string)
	if !ok || userIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "User ID tidak valid")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "User ID bukan UUID yang valid")
	}

	var req CreateCOAReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Format input tidak valid", nil)
	}

	req.SubGroup2 = strings.TrimSpace(req.SubGroup2)
	if req.SubGroup2 == "" {
		req.SubGroup2 = "00"
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	input := domain.CreateCOAInput{
		AccountGroup: req.AccountGroup,
		SubGroup1:    req.SubGroup1,
		SubGroup2:    req.SubGroup2,
		AccountName:  req.AccountName,
		Notes:        req.Notes,
	}

	if err := h.coaUC.Create(c.UserContext(), companyID, userID, input); err != nil {
		if err == domain.ErrConflict {
			return responses.ErrorResponse(c, http.StatusConflict, "Kode akun sudah digunakan", nil)
		}
		if err == domain.ErrBadRequest {
			return responses.ErrorResponse(c, http.StatusBadRequest, "Input tidak valid, pastikan account_group (1-8) dan sub_group format (2 digit)", nil)
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal membuat data COA", nil)
	}

	return responses.SuccessResponse(c, http.StatusCreated, "COA berhasil dibuat", nil)
}

func (h *COAHandler) Update(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	userIDStr, ok := c.Locals("user_id").(string)
	if !ok || userIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "User ID tidak valid")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "User ID bukan UUID yang valid")
	}

	coaID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "COA ID bukan UUID yang valid")
	}

	var req UpdateCOAReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Format input tidak valid", nil)
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	input := domain.UpdateCOAInput{
		AccountName: req.AccountName,
		Notes:       req.Notes,
		IsLocked:    req.IsLocked,
	}

	coa, err := h.coaUC.Update(c.UserContext(), companyID, coaID, userID, input)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "COA tidak ditemukan", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "COA bukan bagian dari company Anda")
		}
		if err == domain.ErrLocked {
			return responses.ErrorResponse(c, http.StatusForbidden, "COA terkunci, tidak bisa diubah", nil)
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengubah data COA", nil)
	}

	resp := COAResponse{
		ID:             coa.ID,
		AccountCode:    coa.AccountCode,
		AccountName:    coa.AccountName,
		AccountGroup:   coa.AccountGroup,
		ReportPosition: coa.ReportPosition,
		IsLocked:       coa.IsLocked,
		Notes:          coa.Notes,
		CreatedBy:      coa.CreatedBy,
		UpdatedBy:      coa.UpdatedBy,
		CreatedAt:      coa.CreatedAt,
		UpdatedAt:      coa.UpdatedAt,
	}

	return responses.SuccessResponse(c, http.StatusOK, "COA berhasil diubah", resp)
}

func (h *COAHandler) Delete(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	coaID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "COA ID bukan UUID yang valid")
	}

	if err := h.coaUC.Delete(c.UserContext(), companyID, coaID); err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "COA tidak ditemukan", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "COA bukan bagian dari company Anda")
		}
		if err == domain.ErrLocked {
			return responses.ErrorResponse(c, http.StatusForbidden, "COA terkunci, tidak bisa dihapus", nil)
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal menghapus data COA", nil)
	}

	return responses.SuccessResponse(c, http.StatusOK, "COA berhasil dihapus", nil)
}

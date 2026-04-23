package vendor

import (
	"net/http"
	"strconv"

	"BE-FINANCE/internal/delivery/http/responses"
	"BE-FINANCE/internal/domain"
	"BE-FINANCE/internal/infrastructure/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type VendorHandler struct {
	vendorUC domain.VendorUsecase
}

func NewVendorHandler(uc domain.VendorUsecase) *VendorHandler {
	return &VendorHandler{vendorUC: uc}
}

func (h *VendorHandler) GetList(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	search := c.Query("search", "")
	status := c.Query("status", "")
	city := c.Query("city", "")
	sortBy := c.Query("sort_by", "created_at")
	sortOrder := c.Query("sort_order", "desc")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	params := domain.VendorListParams{
		CompanyID: companyID,
		Page:      page,
		Limit:     limit,
		Search:    search,
		Status:    status,
		City:      city,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}

	items, pagination, err := h.vendorUC.GetList(c.UserContext(), params)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data vendor", nil)
	}

	resp := make([]VendorResponse, 0, len(items))
	for _, v := range items {
		resp = append(resp, VendorResponse{
			ID:                 v.ID,
			CodeVendor:         v.CodeVendor,
			Name:               v.Name,
			Npwp:               v.Npwp,
			City:               v.City,
			Address:            v.Address,
			ContactPerson:      v.ContactPerson,
			ContactPersonPhone: v.ContactPersonPhone,
			Status:             v.Status,
			CreatedBy:          v.CreatedBy,
			CreatorName:        v.CreatorName,
			UpdatedBy:          v.UpdatedBy,
			UpdaterName:        v.UpdaterName,
			CreatedAt:          v.CreatedAt,
			UpdatedAt:          v.UpdatedAt,
		})
	}

	return responses.SuccessResponseWithPagination(c, http.StatusOK, "Berhasil mengambil data vendor", resp, pagination)
}

func (h *VendorHandler) GetByID(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	vendorID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Vendor ID bukan UUID yang valid")
	}

	vendor, err := h.vendorUC.GetByID(c.UserContext(), companyID, vendorID)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Vendor tidak ditemukan", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "Vendor bukan bagian dari company Anda")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data vendor", nil)
	}

	resp := VendorResponse{
		ID:                 vendor.ID,
		CodeVendor:         vendor.CodeVendor,
		Name:               vendor.Name,
		Npwp:               vendor.Npwp,
		City:               vendor.City,
		Address:            vendor.Address,
		ContactPerson:      vendor.ContactPerson,
		ContactPersonPhone: vendor.ContactPersonPhone,
		Status:             vendor.Status,
		CreatedBy:          vendor.CreatedBy,
		UpdatedBy:          vendor.UpdatedBy,
		CreatedAt:          vendor.CreatedAt,
		UpdatedAt:          vendor.UpdatedAt,
	}

	return responses.SuccessResponse(c, http.StatusOK, "Berhasil mengambil data vendor", resp)
}

func (h *VendorHandler) Create(c *fiber.Ctx) error {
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

	var req CreateVendorReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Format input tidak valid", nil)
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	input := domain.CreateVendorInput{
		Name:               req.Name,
		Npwp:               req.Npwp,
		City:               req.City,
		Address:            req.Address,
		ContactPerson:      req.ContactPerson,
		ContactPersonPhone: req.ContactPersonPhone,
	}

	if err := h.vendorUC.Create(c.UserContext(), companyID, userID, input); err != nil {
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal membuat data vendor", nil)
	}

	return responses.SuccessResponse(c, http.StatusCreated, "Vendor berhasil dibuat", nil)
}

func (h *VendorHandler) Update(c *fiber.Ctx) error {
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

	vendorID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Vendor ID bukan UUID yang valid")
	}

	var req UpdateVendorReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Format input tidak valid", nil)
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	input := domain.UpdateVendorInput{
		Name:               req.Name,
		Npwp:               req.Npwp,
		City:               req.City,
		Address:            req.Address,
		ContactPerson:      req.ContactPerson,
		ContactPersonPhone: req.ContactPersonPhone,
		Status:             req.Status,
	}

	vendor, err := h.vendorUC.Update(c.UserContext(), companyID, vendorID, userID, input)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Vendor tidak ditemukan", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "Vendor bukan bagian dari company Anda")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengubah data vendor", nil)
	}

	resp := VendorResponse{
		ID:                 vendor.ID,
		CodeVendor:         vendor.CodeVendor,
		Name:               vendor.Name,
		Npwp:               vendor.Npwp,
		City:               vendor.City,
		Address:            vendor.Address,
		ContactPerson:      vendor.ContactPerson,
		ContactPersonPhone: vendor.ContactPersonPhone,
		Status:             vendor.Status,
		CreatedBy:          vendor.CreatedBy,
		UpdatedBy:          vendor.UpdatedBy,
		CreatedAt:          vendor.CreatedAt,
		UpdatedAt:          vendor.UpdatedAt,
	}

	return responses.SuccessResponse(c, http.StatusOK, "Vendor berhasil diubah", resp)
}

func (h *VendorHandler) Delete(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	vendorID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Vendor ID bukan UUID yang valid")
	}

	if err := h.vendorUC.Delete(c.UserContext(), companyID, vendorID); err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Vendor tidak ditemukan", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "Vendor bukan bagian dari company Anda")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal menghapus data vendor", nil)
	}

	return responses.SuccessResponse(c, http.StatusOK, "Vendor berhasil dihapus", nil)
}

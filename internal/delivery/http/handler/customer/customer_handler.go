package customer

import (
	"net/http"
	"strconv"

	"BE-FINANCE/internal/delivery/http/responses"
	"BE-FINANCE/internal/domain"
	"BE-FINANCE/internal/infrastructure/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CustomerHandler struct {
	customerUC domain.CustomerUsecase
}

func NewCustomerHandler(uc domain.CustomerUsecase) *CustomerHandler {
	return &CustomerHandler{customerUC: uc}
}

func (h *CustomerHandler) GetList(c *fiber.Ctx) error {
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
	customerType := c.Query("type", "")
	sortBy := c.Query("sort_by", "created_at")
	sortOrder := c.Query("sort_order", "desc")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	params := domain.CustomerListParams{
		CompanyID: companyID,
		Page:      page,
		Limit:     limit,
		Search:    search,
		Status:    status,
		City:      city,
		Type:      customerType,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}

	items, pagination, err := h.customerUC.GetList(c.UserContext(), params)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data customer", nil)
	}

	resp := make([]CustomerResponse, 0, len(items))
	for _, v := range items {
		resp = append(resp, CustomerResponse{
			ID:                 v.ID,
			CodeCustomer:       v.CodeCustomer,
			Name:               v.Name,
			Type:               v.Type,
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

	return responses.SuccessResponseWithPagination(c, http.StatusOK, "Berhasil mengambil data customer", resp, pagination)
}

func (h *CustomerHandler) GetByID(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	customerID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Customer ID bukan UUID yang valid")
	}

	customer, err := h.customerUC.GetByID(c.UserContext(), companyID, customerID)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Customer tidak ditemukan", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "Customer bukan bagian dari company Anda")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data customer", nil)
	}

	resp := CustomerResponse{
		ID:                 customer.ID,
		CodeCustomer:       customer.CodeCustomer,
		Name:               customer.Name,
		Type:               customer.Type,
		Npwp:               customer.Npwp,
		City:               customer.City,
		Address:            customer.Address,
		ContactPerson:      customer.ContactPerson,
		ContactPersonPhone: customer.ContactPersonPhone,
		Status:             customer.Status,
		CreatedBy:          customer.CreatedBy,
		UpdatedBy:          customer.UpdatedBy,
		CreatedAt:          customer.CreatedAt,
		UpdatedAt:          customer.UpdatedAt,
	}

	return responses.SuccessResponse(c, http.StatusOK, "Berhasil mengambil data customer", resp)
}

func (h *CustomerHandler) Create(c *fiber.Ctx) error {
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

	var req CreateCustomerReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Format input tidak valid", nil)
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	input := domain.CreateCustomerInput{
		Name:               req.Name,
		Type:               req.Type,
		Npwp:               req.Npwp,
		City:               req.City,
		Address:            req.Address,
		ContactPerson:      req.ContactPerson,
		ContactPersonPhone: req.ContactPersonPhone,
	}

	if err := h.customerUC.Create(c.UserContext(), companyID, userID, input); err != nil {
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal membuat data customer", nil)
	}

	return responses.SuccessResponse(c, http.StatusCreated, "Customer berhasil dibuat", nil)
}

func (h *CustomerHandler) Update(c *fiber.Ctx) error {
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

	customerID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Customer ID bukan UUID yang valid")
	}

	var req UpdateCustomerReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Format input tidak valid", nil)
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	input := domain.UpdateCustomerInput{
		Name:               req.Name,
		Type:               req.Type,
		Npwp:               req.Npwp,
		City:               req.City,
		Address:            req.Address,
		ContactPerson:      req.ContactPerson,
		ContactPersonPhone: req.ContactPersonPhone,
		Status:             req.Status,
	}

	customer, err := h.customerUC.Update(c.UserContext(), companyID, customerID, userID, input)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Customer tidak ditemukan", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "Customer bukan bagian dari company Anda")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengubah data customer", nil)
	}

	resp := CustomerResponse{
		ID:                 customer.ID,
		CodeCustomer:       customer.CodeCustomer,
		Name:               customer.Name,
		Type:               customer.Type,
		Npwp:               customer.Npwp,
		City:               customer.City,
		Address:            customer.Address,
		ContactPerson:      customer.ContactPerson,
		ContactPersonPhone: customer.ContactPersonPhone,
		Status:             customer.Status,
		CreatedBy:          customer.CreatedBy,
		UpdatedBy:          customer.UpdatedBy,
		CreatedAt:          customer.CreatedAt,
		UpdatedAt:          customer.UpdatedAt,
	}

	return responses.SuccessResponse(c, http.StatusOK, "Customer berhasil diubah", resp)
}

func (h *CustomerHandler) Delete(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	customerID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Customer ID bukan UUID yang valid")
	}

	if err := h.customerUC.Delete(c.UserContext(), companyID, customerID); err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Customer tidak ditemukan", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "Customer bukan bagian dari company Anda")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal menghapus data customer", nil)
	}

	return responses.SuccessResponse(c, http.StatusOK, "Customer berhasil dihapus", nil)
}

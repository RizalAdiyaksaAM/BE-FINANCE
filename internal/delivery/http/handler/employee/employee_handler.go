package employee

import (
	"net/http"
	"strconv"

	"BE-FINANCE/internal/delivery/http/responses"
	"BE-FINANCE/internal/domain"
	"BE-FINANCE/internal/infrastructure/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type EmployeeHandler struct {
	employeeUC domain.EmployeeUsecase
}

func NewEmployeeHandler(uc domain.EmployeeUsecase) *EmployeeHandler {
	return &EmployeeHandler{employeeUC: uc}
}

func (h *EmployeeHandler) GetList(c *fiber.Ctx) error {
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
	sortBy := c.Query("sort_by", "created_at")
	sortOrder := c.Query("sort_order", "desc")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	params := domain.EmployeeListParams{
		CompanyID: companyID,
		Page:      page,
		Limit:     limit,
		Search:    search,
		Status:    status,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}

	employees, pagination, err := h.employeeUC.GetList(c.UserContext(), params)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data karyawan", nil)
	}

	resp := make([]EmployeeResponse, 0, len(employees))
	for _, e := range employees {
		resp = append(resp, EmployeeResponse{
			ID:           e.ID,
			NoEmployee:   e.NoEmployee,
			FullName:     e.FullName,
			Phone:        e.Phone,
			FamilyCardNo: e.FamilyCardNo,
			NationalIDNo: e.NationalIDNo,
			NpwpNo:       e.NpwpNo,
			SpouseName:   e.SpouseName,
			SpousePhone:  e.SpousePhone,
			TaxStatus:    e.TaxStatus,
			Address:      e.Address,
			Status:       e.Status,
			Description:  e.Description,
			CreatedBy:    e.CreatedBy,
			CreatorName:  e.CreatorName,
			CreatedAt:    e.CreatedAt,
			UpdatedAt:    e.UpdatedAt,
		})
	}

	return responses.SuccessResponseWithPagination(c, http.StatusOK, "Berhasil mengambil data karyawan", resp, pagination)
}

func (h *EmployeeHandler) GetByID(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	employeeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Employee ID bukan UUID yang valid")
	}

	emp, err := h.employeeUC.GetByID(c.UserContext(), companyID, employeeID)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Karyawan tidak ditemukan", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "Karyawan bukan bagian dari company Anda")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data karyawan", nil)
	}

	resp := EmployeeResponse{
		ID:           emp.ID,
		NoEmployee:   emp.NoEmployee,
		FullName:     emp.FullName,
		Phone:        emp.Phone,
		FamilyCardNo: emp.FamilyCardNo,
		NationalIDNo: emp.NationalIDNo,
		NpwpNo:       emp.NpwpNo,
		SpouseName:   emp.SpouseName,
		SpousePhone:  emp.SpousePhone,
		TaxStatus:    emp.TaxStatus,
		Address:      emp.Address,
		Status:       emp.Status,
		Description:  emp.Description,
		CreatedBy:    emp.CreatedBy,
		CreatedAt:    emp.CreatedAt,
		UpdatedAt:    emp.UpdatedAt,
	}

	return responses.SuccessResponse(c, http.StatusOK, "Berhasil mengambil data karyawan", resp)
}

func (h *EmployeeHandler) Create(c *fiber.Ctx) error {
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

	var req CreateEmployeeReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Format input tidak valid", nil)
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	input := domain.CreateEmployeeInput{
		FullName:     req.FullName,
		Phone:        req.Phone,
		FamilyCardNo: req.FamilyCardNo,
		NationalIDNo: req.NationalIDNo,
		NpwpNo:       req.NpwpNo,
		SpouseName:   req.SpouseName,
		SpousePhone:  req.SpousePhone,
		TaxStatus:    req.TaxStatus,
		Address:      req.Address,
		Description:  req.Description,
	}

	if err := h.employeeUC.Create(c.UserContext(), companyID, userID, input); err != nil {
		if err == domain.ErrConflict {
			return responses.ErrorResponse(c, http.StatusConflict, "Nomor karyawan sudah digunakan", nil)
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal membuat data karyawan", nil)
	}

	return responses.SuccessResponse(c, http.StatusCreated, "Karyawan berhasil dibuat", nil)
}

func (h *EmployeeHandler) Update(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	employeeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Employee ID bukan UUID yang valid")
	}

	var req UpdateEmployeeReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Format input tidak valid", nil)
	}

	input := domain.UpdateEmployeeInput{
		FullName:     req.FullName,
		Phone:        req.Phone,
		FamilyCardNo: req.FamilyCardNo,
		NationalIDNo: req.NationalIDNo,
		NpwpNo:       req.NpwpNo,
		SpouseName:   req.SpouseName,
		SpousePhone:  req.SpousePhone,
		TaxStatus:    req.TaxStatus,
		Address:      req.Address,
		Description:  req.Description,
	}

	emp, err := h.employeeUC.Update(c.UserContext(), companyID, employeeID, input)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Karyawan tidak ditemukan", nil)
		}
		if err == domain.ErrConflict {
			return responses.ErrorResponse(c, http.StatusConflict, "Nomor karyawan sudah digunakan", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "Karyawan bukan bagian dari company Anda")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengubah data karyawan", nil)
	}

	resp := EmployeeResponse{
		ID:           emp.ID,
		NoEmployee:   emp.NoEmployee,
		FullName:     emp.FullName,
		Phone:        emp.Phone,
		FamilyCardNo: emp.FamilyCardNo,
		NationalIDNo: emp.NationalIDNo,
		NpwpNo:       emp.NpwpNo,
		SpouseName:   emp.SpouseName,
		SpousePhone:  emp.SpousePhone,
		TaxStatus:    emp.TaxStatus,
		Address:      emp.Address,
		Status:       emp.Status,
		Description:  emp.Description,
		CreatedBy:    emp.CreatedBy,
		CreatedAt:    emp.CreatedAt,
		UpdatedAt:    emp.UpdatedAt,
	}

	return responses.SuccessResponse(c, http.StatusOK, "Karyawan berhasil diupdate", resp)
}

func (h *EmployeeHandler) Delete(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	employeeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Employee ID bukan UUID yang valid")
	}

	if err := h.employeeUC.Delete(c.UserContext(), companyID, employeeID); err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Karyawan tidak ditemukan", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "Karyawan bukan bagian dari company Anda")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal menghapus karyawan", nil)
	}

	return responses.SuccessResponse(c, http.StatusOK, "Karyawan berhasil dihapus", nil)
}

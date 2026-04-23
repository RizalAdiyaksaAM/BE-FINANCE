package user

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"BE-FINANCE/internal/delivery/http/responses"
	"BE-FINANCE/internal/domain"
	"BE-FINANCE/internal/infrastructure/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UserHandler struct {
	userUC domain.UserManagementUsecase
}

func NewUserHandler(uc domain.UserManagementUsecase) *UserHandler {
	return &UserHandler{userUC: uc}
}

func (h *UserHandler) GetByID(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "User ID bukan UUID yang valid")
	}

	user, err := h.userUC.GetByID(c.UserContext(), companyID, userID)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "User tidak ditemukan", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "User bukan bagian dari company Anda")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil detail user", nil)
	}

	resp := UserResponse{
		ID:         user.ID,
		FullName:   user.FullName,
		Username:   user.Username,
		Email:      user.Email,
		Phone:      user.Phone,
		Address:    user.Address,
		Division:   user.Division,
		Department: user.Department,
		Role:       user.Role,
		Status:     user.Status,
		CreatedAt:  user.CreatedAt,
		UpdatedAt:  user.UpdatedAt,
	}

	return responses.SuccessResponse(c, http.StatusOK, "Berhasil mengambil detail user", resp)
}

func (h *UserHandler) GetListUser(c *fiber.Ctx) error {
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
	division := c.Query("division", "")
	department := c.Query("department", "")
	sortBy := c.Query("sort_by", "created_at")
	sortOrder := c.Query("sort_order", "desc")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	params := domain.UserListParams{
		CompanyID:  companyID,
		Page:       page,
		Limit:      limit,
		Search:     search,
		Division:   division,
		Department: department,
		SortBy:     sortBy,
		SortOrder:  sortOrder,
	}

	users, pagination, err := h.userUC.GetListUser(c.UserContext(), params)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data user", nil)
	}

	resp := make([]UserResponse, 0, len(users))
	for _, u := range users {
		resp = append(resp, UserResponse{
			ID:         u.ID,
			FullName:   u.FullName,
			Username:   u.Username,
			Email:      u.Email,
			Phone:      u.Phone,
			Address:    u.Address,
			Division:   u.Division,
			Department: u.Department,
			Role:       u.Role,
			Status:     u.Status,
			CreatedAt:  u.CreatedAt,
			UpdatedAt:  u.UpdatedAt,
		})
	}

	return responses.SuccessResponseWithPagination(c, http.StatusOK, "Berhasil mengambil data user", resp, pagination)
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	var req CreateUserReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Format input tidak valid", nil)
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	input := domain.CreateUserInput{
		FullName:   req.FullName,
		Username:   req.Username,
		Email:      req.Email,
		Password:   req.Password,
		Phone:      req.Phone,
		Address:    req.Address,
		Division:   req.Division,
		Department: req.Department,
	}

	if err := h.userUC.CreateUser(c.UserContext(), companyID, input); err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return responses.ErrorResponse(c, http.StatusConflict, "Email sudah digunakan", nil)
		}
		if errors.Is(err, domain.ErrNotFound) {
			return responses.ErrorResponse(c, http.StatusNotFound, "Company tidak ditemukan", nil)
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, fmt.Sprintf("Gagal membuat user: %v", err), nil)
	}

	return responses.SuccessResponse(c, http.StatusCreated, "User berhasil dibuat", nil)
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "User ID bukan UUID yang valid")
	}

	var req UpdateUserReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Format input tidak valid", nil)
	}

	input := domain.UpdateUserInput{
		FullName:   req.FullName,
		Username:   req.Username,
		Email:      req.Email,
		Password:   req.Password,
		Phone:      req.Phone,
		Address:    req.Address,
		Division:   req.Division,
		Department: req.Department,
	}

	user, err := h.userUC.UpdateUser(c.UserContext(), companyID, userID, input)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "User tidak ditemukan", nil)
		}
		if err == domain.ErrConflict {
			return responses.ErrorResponse(c, http.StatusConflict, "Email sudah digunakan", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "User bukan bagian dari company Anda")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengubah user", nil)
	}

	resp := UserResponse{
		ID:         user.ID,
		FullName:   user.FullName,
		Username:   user.Username,
		Email:      user.Email,
		Phone:      user.Phone,
		Address:    user.Address,
		Division:   user.Division,
		Department: user.Department,
		CreatedAt:  user.CreatedAt,
		UpdatedAt:  user.UpdatedAt,
	}

	return responses.SuccessResponse(c, http.StatusOK, "User berhasil diupdate", resp)
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "User ID bukan UUID yang valid")
	}

	if err := h.userUC.DeleteUser(c.UserContext(), companyID, userID); err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "User tidak ditemukan", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Akses ditolak", "User bukan bagian dari company Anda")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal menghapus user", nil)
	}

	return responses.SuccessResponse(c, http.StatusOK, "User berhasil dihapus", nil)
}

package bank

import (
	"net/http"
	"strconv"
	"time"

	"BE-FINANCE/internal/delivery/http/responses"
	"BE-FINANCE/internal/domain"
	"BE-FINANCE/internal/infrastructure/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type BankHandler struct {
	bankUC domain.BankUsecase
}

func NewBankHandler(uc domain.BankUsecase) *BankHandler {
	return &BankHandler{bankUC: uc}
}

func (h *BankHandler) GetList(c *fiber.Ctx) error {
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

	params := domain.BankListParams{
		CompanyID: companyID,
		Page:      page,
		Limit:     limit,
		Search:    search,
		Status:    status,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}

	items, pagination, err := h.bankUC.GetList(c.UserContext(), params)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve banks", nil)
	}

	resp := make([]BankResponse, 0, len(items))
	for _, v := range items {
		resp = append(resp, BankResponse{
			ID:             v.ID,
			CodeBank:       v.CodeBank,
			AccountNumber:  v.AccountNumber,
			Name:           v.Name,
			Branch:         v.Branch,
			OpenedDate:     v.OpenedDate,
			Status:         v.Status,
			RejectionNotes: v.RejectionNotes,
			CreatedBy:      v.CreatedBy,
			CreatorName:    v.CreatorName,
			ApprovedBy:     v.ApprovedBy,
			ApproverName:   v.ApproverName,
			ApprovedAt:     v.ApprovedAt,
			UpdatedBy:      v.UpdatedBy,
			UpdaterName:    v.UpdaterName,
			CreatedAt:      v.CreatedAt,
			UpdatedAt:      v.UpdatedAt,
		})
	}

	return responses.SuccessResponseWithPagination(c, http.StatusOK, "Successfully retrieved banks", resp, pagination)
}

func (h *BankHandler) GetByID(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	bankID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Bank ID bukan UUID yang valid")
	}

	bank, err := h.bankUC.GetByID(c.UserContext(), companyID, bankID)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Bank not found", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Access denied", "Bank does not belong to your company")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve bank", nil)
	}

	resp := BankResponse{
		ID:             bank.ID,
		CodeBank:       bank.CodeBank,
		AccountNumber:  bank.AccountNumber,
		Name:           bank.Name,
		Branch:         bank.Branch,
		OpenedDate:     bank.OpenedDate,
		Status:         bank.Status,
		RejectionNotes: bank.RejectionNotes,
		CreatedBy:      bank.CreatedBy,
		ApprovedBy:     bank.ApprovedBy,
		ApprovedAt:     bank.ApprovedAt,
		UpdatedBy:      bank.UpdatedBy,
		CreatedAt:      bank.CreatedAt,
		UpdatedAt:      bank.UpdatedAt,
	}

	return responses.SuccessResponse(c, http.StatusOK, "Successfully retrieved bank", resp)
}

func (h *BankHandler) Create(c *fiber.Ctx) error {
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

	var req CreateBankReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Invalid input format", nil)
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	input := domain.CreateBankInput{
		AccountNumber: req.AccountNumber,
		Name:          req.Name,
		Branch:        req.Branch,
	}

	if req.OpenedDate != nil && *req.OpenedDate != "" {
		t, err := time.Parse("2006-01-02", *req.OpenedDate)
		if err != nil {
			return responses.ErrorResponse(c, http.StatusBadRequest, "Invalid date format, use YYYY-MM-DD", nil)
		}
		input.OpenedDate = &t
	}

	if err := h.bankUC.Create(c.UserContext(), companyID, userID, input); err != nil {
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Failed to create bank", nil)
	}

	return responses.SuccessResponse(c, http.StatusCreated, "Bank created successfully (pending approval)", nil)
}

func (h *BankHandler) Update(c *fiber.Ctx) error {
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

	bankID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Bank ID bukan UUID yang valid")
	}

	var req UpdateBankReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Invalid input format", nil)
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	input := domain.UpdateBankInput{
		AccountNumber: req.AccountNumber,
		Name:          req.Name,
		Branch:        req.Branch,
	}

	if req.OpenedDate != nil && *req.OpenedDate != "" {
		t, err := time.Parse("2006-01-02", *req.OpenedDate)
		if err != nil {
			return responses.ErrorResponse(c, http.StatusBadRequest, "Invalid date format, use YYYY-MM-DD", nil)
		}
		input.OpenedDate = &t
	}

	bank, err := h.bankUC.Update(c.UserContext(), companyID, bankID, userID, input)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Bank not found", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Access denied", "Bank does not belong to your company")
		}
		if err == domain.ErrBadRequest {
			return responses.ErrorResponse(c, http.StatusBadRequest, "Bank can only be updated while in pending status", nil)
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Failed to update bank", nil)
	}

	resp := toBankResponse(bank)
	return responses.SuccessResponse(c, http.StatusOK, "Bank updated successfully", resp)
}

func (h *BankHandler) Approve(c *fiber.Ctx) error {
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

	bankID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Bank ID bukan UUID yang valid")
	}

	bank, err := h.bankUC.Approve(c.UserContext(), companyID, bankID, userID)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Bank not found", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Access denied", "Bank does not belong to your company")
		}
		if err == domain.ErrBadRequest {
			return responses.ErrorResponse(c, http.StatusBadRequest, "Only pending banks can be approved", nil)
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Failed to approve bank", nil)
	}

	resp := toBankResponse(bank)
	return responses.SuccessResponse(c, http.StatusOK, "Bank approved successfully", resp)
}

func (h *BankHandler) Reject(c *fiber.Ctx) error {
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

	bankID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Bank ID bukan UUID yang valid")
	}

	var req RejectBankReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Invalid input format", nil)
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	input := domain.RejectBankInput{
		RejectionNotes: req.RejectionNotes,
	}

	bank, err := h.bankUC.Reject(c.UserContext(), companyID, bankID, userID, input)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Bank not found", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Access denied", "Bank does not belong to your company")
		}
		if err == domain.ErrBadRequest {
			return responses.ErrorResponse(c, http.StatusBadRequest, "Only pending banks can be rejected", nil)
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Failed to reject bank", nil)
	}

	resp := toBankResponse(bank)
	return responses.SuccessResponse(c, http.StatusOK, "Bank rejected", resp)
}

func (h *BankHandler) SetActive(c *fiber.Ctx) error {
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

	bankID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Bank ID bukan UUID yang valid")
	}

	var req SetActiveBankReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Invalid input format", nil)
	}

	bank, err := h.bankUC.SetActive(c.UserContext(), companyID, bankID, userID, req.Active)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Bank not found", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Access denied", "Bank does not belong to your company")
		}
		if err == domain.ErrBadRequest {
			return responses.ErrorResponse(c, http.StatusBadRequest, "Invalid status transition", nil)
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Failed to update bank status", nil)
	}

	resp := toBankResponse(bank)
	msg := "Bank deactivated successfully"
	if req.Active {
		msg = "Bank activated successfully"
	}
	return responses.SuccessResponse(c, http.StatusOK, msg, resp)
}

func (h *BankHandler) Delete(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	bankID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Bank ID bukan UUID yang valid")
	}

	if err := h.bankUC.Delete(c.UserContext(), companyID, bankID); err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Bank not found", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Access denied", "Bank does not belong to your company")
		}
		if err == domain.ErrBadRequest {
			return responses.ErrorResponse(c, http.StatusBadRequest, "Only pending or rejected banks can be deleted", nil)
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete bank", nil)
	}

	return responses.SuccessResponse(c, http.StatusOK, "Bank deleted successfully", nil)
}

func toBankResponse(bank *domain.Bank) BankResponse {
	return BankResponse{
		ID:             bank.ID,
		CodeBank:       bank.CodeBank,
		AccountNumber:  bank.AccountNumber,
		Name:           bank.Name,
		Branch:         bank.Branch,
		OpenedDate:     bank.OpenedDate,
		Status:         bank.Status,
		RejectionNotes: bank.RejectionNotes,
		CreatedBy:      bank.CreatedBy,
		ApprovedBy:     bank.ApprovedBy,
		ApprovedAt:     bank.ApprovedAt,
		UpdatedBy:      bank.UpdatedBy,
		CreatedAt:      bank.CreatedAt,
		UpdatedAt:      bank.UpdatedAt,
	}
}

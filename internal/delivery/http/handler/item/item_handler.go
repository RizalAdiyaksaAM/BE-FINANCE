package item

import (
	"net/http"
	"strconv"

	"BE-FINANCE/internal/delivery/http/responses"
	"BE-FINANCE/internal/domain"
	"BE-FINANCE/internal/infrastructure/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ItemHandler struct {
	itemUC domain.ItemUsecase
}

func NewItemHandler(uc domain.ItemUsecase) *ItemHandler {
	return &ItemHandler{itemUC: uc}
}

func (h *ItemHandler) GetList(c *fiber.Ctx) error {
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
	itemType := c.Query("type", "")
	sortBy := c.Query("sort_by", "created_at")
	sortOrder := c.Query("sort_order", "desc")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	params := domain.ItemListParams{
		CompanyID: companyID,
		Page:      page,
		Limit:     limit,
		Search:    search,
		Status:    status,
		Type:      itemType,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}

	items, pagination, err := h.itemUC.GetList(c.UserContext(), params)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve items", nil)
	}

	resp := make([]ItemResponse, 0, len(items))
	for _, v := range items {
		resp = append(resp, ItemResponse{
			ID:          v.ID,
			CodeItem:    v.CodeItem,
			Name:        v.Name,
			Type:        v.Type,
			Description: v.Description,
			Status:      v.Status,
			CreatedBy:   v.CreatedBy,
			CreatorName: v.CreatorName,
			UpdatedBy:   v.UpdatedBy,
			UpdaterName: v.UpdaterName,
			CreatedAt:   v.CreatedAt,
			UpdatedAt:   v.UpdatedAt,
		})
	}

	return responses.SuccessResponseWithPagination(c, http.StatusOK, "Successfully retrieved items", resp, pagination)
}

func (h *ItemHandler) GetByID(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	itemID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Item ID bukan UUID yang valid")
	}

	item, err := h.itemUC.GetByID(c.UserContext(), companyID, itemID)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Item not found", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Access denied", "Item does not belong to your company")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve item", nil)
	}

	resp := ItemResponse{
		ID:          item.ID,
		CodeItem:    item.CodeItem,
		Name:        item.Name,
		Type:        item.Type,
		Description: item.Description,
		Status:      item.Status,
		CreatedBy:   item.CreatedBy,
		UpdatedBy:   item.UpdatedBy,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}

	return responses.SuccessResponse(c, http.StatusOK, "Successfully retrieved item", resp)
}

func (h *ItemHandler) Create(c *fiber.Ctx) error {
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

	var req CreateItemReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Invalid input format", nil)
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	input := domain.CreateItemInput{
		Name:        req.Name,
		Type:        req.Type,
		Description: req.Description,
	}

	if err := h.itemUC.Create(c.UserContext(), companyID, userID, input); err != nil {
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Failed to create item", nil)
	}

	return responses.SuccessResponse(c, http.StatusCreated, "Item created successfully", nil)
}

func (h *ItemHandler) Update(c *fiber.Ctx) error {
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

	itemID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Item ID bukan UUID yang valid")
	}

	var req UpdateItemReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Invalid input format", nil)
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	input := domain.UpdateItemInput{
		Name:        req.Name,
		Type:        req.Type,
		Description: req.Description,
		Status:      req.Status,
	}

	item, err := h.itemUC.Update(c.UserContext(), companyID, itemID, userID, input)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Item not found", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Access denied", "Item does not belong to your company")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Failed to update item", nil)
	}

	resp := ItemResponse{
		ID:          item.ID,
		CodeItem:    item.CodeItem,
		Name:        item.Name,
		Type:        item.Type,
		Description: item.Description,
		Status:      item.Status,
		CreatedBy:   item.CreatedBy,
		UpdatedBy:   item.UpdatedBy,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}

	return responses.SuccessResponse(c, http.StatusOK, "Item updated successfully", resp)
}

func (h *ItemHandler) Delete(c *fiber.Ctx) error {
	companyIDStr, ok := c.Locals("company_id").(string)
	if !ok || companyIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Company ID tidak valid")
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Company ID bukan UUID yang valid")
	}

	itemID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "Item ID bukan UUID yang valid")
	}

	if err := h.itemUC.Delete(c.UserContext(), companyID, itemID); err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Item not found", nil)
		}
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusForbidden, "Access denied", "Item does not belong to your company")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete item", nil)
	}

	return responses.SuccessResponse(c, http.StatusOK, "Item deleted successfully", nil)
}

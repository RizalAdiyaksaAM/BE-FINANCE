package item

import (
	"context"
	"fmt"
	"time"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
)

type itemUsecase struct {
	itemRepo domain.ItemRepository
	timeout  time.Duration
}

func NewItemUsecase(
	ir domain.ItemRepository,
	timeout time.Duration,
) domain.ItemUsecase {
	return &itemUsecase{
		itemRepo: ir,
		timeout:  timeout,
	}
}

func (u *itemUsecase) Create(ctx context.Context, companyID, userID uuid.UUID, input domain.CreateItemInput) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	count, err := u.itemRepo.CountByCompany(ctx, companyID)
	if err != nil {
		return domain.ErrInternalServer
	}

	codeItem := fmt.Sprintf("ITM%03d", count+1)

	item := &domain.Item{
		CompanyID:   companyID,
		CodeItem:    codeItem,
		Name:        input.Name,
		Type:        input.Type,
		Description: input.Description,
		Status:      domain.StatusActive,
		CreatedBy:   userID,
	}

	return u.itemRepo.Create(ctx, item)
}

func (u *itemUsecase) GetByID(ctx context.Context, companyID, itemID uuid.UUID) (*domain.Item, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	item, err := u.itemRepo.GetByID(ctx, itemID)
	if err != nil {
		return nil, err
	}

	if item.CompanyID != companyID {
		return nil, domain.ErrUnauthorized
	}

	return item, nil
}

func (u *itemUsecase) GetList(ctx context.Context, params domain.ItemListParams) ([]domain.ItemListItem, *domain.PaginationMeta, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	items, total, err := u.itemRepo.GetList(ctx, params)
	if err != nil {
		return nil, nil, err
	}

	totalPages := int(total) / params.Limit
	if int(total)%params.Limit > 0 {
		totalPages++
	}

	pagination := &domain.PaginationMeta{
		TotalPages:  totalPages,
		TotalRows:   total,
		CurrentPage: params.Page,
		PerPage:     params.Limit,
	}

	return items, pagination, nil
}

func (u *itemUsecase) Update(ctx context.Context, companyID, itemID, userID uuid.UUID, input domain.UpdateItemInput) (*domain.Item, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	item, err := u.itemRepo.GetByID(ctx, itemID)
	if err != nil {
		return nil, err
	}

	if item.CompanyID != companyID {
		return nil, domain.ErrUnauthorized
	}

	if input.Name != nil {
		item.Name = *input.Name
	}
	if input.Type != nil {
		item.Type = *input.Type
	}
	if input.Description != nil {
		item.Description = *input.Description
	}
	if input.Status != nil {
		item.Status = *input.Status
	}

	item.UpdatedBy = &userID

	if err := u.itemRepo.Update(ctx, item); err != nil {
		return nil, err
	}

	return item, nil
}

func (u *itemUsecase) Delete(ctx context.Context, companyID, itemID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	item, err := u.itemRepo.GetByID(ctx, itemID)
	if err != nil {
		return err
	}

	if item.CompanyID != companyID {
		return domain.ErrUnauthorized
	}

	return u.itemRepo.Delete(ctx, itemID)
}

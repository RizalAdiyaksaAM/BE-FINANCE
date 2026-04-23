package coa

import (
	"context"
	"fmt"
	"time"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
)

type coaUsecase struct {
	coaRepo domain.COARepository
	timeout time.Duration
}

func NewCOAUsecase(
	cr domain.COARepository,
	timeout time.Duration,
) domain.COAUsecase {
	return &coaUsecase{
		coaRepo: cr,
		timeout: timeout,
	}
}

func (u *coaUsecase) Create(ctx context.Context, companyID, userID uuid.UUID, input domain.CreateCOAInput) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	if input.SubGroup2 == "" {
		input.SubGroup2 = "00"
	}

	// Validate account_group (1-8)
	if input.AccountGroup < 1 || input.AccountGroup > 8 {
		return domain.ErrBadRequest
	}

	// Validate sub_group format (2 digits each)
	if len(input.SubGroup1) != 2 || len(input.SubGroup2) != 2 {
		return domain.ErrBadRequest
	}

	// Derive report_position and position_code from account_group
	reportPosition := domain.AccountGroupReport[input.AccountGroup]
	positionCode := "1"
	if reportPosition == domain.ReportIncomeStatement {
		positionCode = "2"
	}

	// Build prefix: group(1) + sub1(2) + sub2(2) = 5 digits
	prefix := fmt.Sprintf("%d%s%s", input.AccountGroup, input.SubGroup1, input.SubGroup2)

	// Auto-increment sub_group_3 (3 digits)
	count, err := u.coaRepo.CountByPrefix(ctx, companyID, prefix)
	if err != nil {
		return domain.ErrInternalServer
	}
	subGroup3 := fmt.Sprintf("%03d", count+1)

	// Compose full 9-digit account_code
	accountCode := prefix + subGroup3 + positionCode

	// Check duplicate (safety)
	existing, err := u.coaRepo.GetByAccountCode(ctx, companyID, accountCode)
	if err != nil && err != domain.ErrNotFound {
		return domain.ErrInternalServer
	}
	if existing != nil {
		return domain.ErrConflict
	}

	coa := &domain.COA{
		CompanyID:      companyID,
		AccountCode:    accountCode,
		AccountName:    input.AccountName,
		AccountGroup:   input.AccountGroup,
		ReportPosition: reportPosition,
		IsLocked:       false,
		Notes:          input.Notes,
		CreatedBy:      userID,
	}

	return u.coaRepo.Create(ctx, coa)
}

func (u *coaUsecase) GetLabels(filter domain.COALabelFilter) *domain.COALabelsResponse {
	all := domain.BuildCOALabels()

	// No filter — return all
	if filter.AccountGroup == 0 && filter.ReportPosition == "" {
		return all
	}

	filtered := make([]domain.COAAccountGroupItem, 0)
	for _, g := range all.AccountGroups {
		// Filter by report_position
		if filter.ReportPosition != "" && g.ReportPosition != filter.ReportPosition {
			continue
		}

		// Filter by account_group
		if filter.AccountGroup > 0 && g.Code != filter.AccountGroup {
			continue
		}

		// Filter sub_groups by sub_group_1
		if filter.SubGroup1 != "" {
			filteredSubs := make([]domain.COASubGroup1Item, 0)
			for _, s := range g.SubGroups {
				if s.Code == filter.SubGroup1 {
					filteredSubs = append(filteredSubs, s)
				}
			}
			g.SubGroups = filteredSubs
		}

		filtered = append(filtered, g)
	}

	all.AccountGroups = filtered
	return all
}

func (u *coaUsecase) GetByID(ctx context.Context, companyID, coaID uuid.UUID) (*domain.COA, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	coa, err := u.coaRepo.GetByID(ctx, coaID)
	if err != nil {
		return nil, err
	}

	if coa.CompanyID != companyID {
		return nil, domain.ErrUnauthorized
	}

	return coa, nil
}

func (u *coaUsecase) GetList(ctx context.Context, params domain.COAListParams) ([]domain.COAListItem, *domain.PaginationMeta, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	items, total, err := u.coaRepo.GetList(ctx, params)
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

func (u *coaUsecase) Update(ctx context.Context, companyID, coaID, userID uuid.UUID, input domain.UpdateCOAInput) (*domain.COA, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	coa, err := u.coaRepo.GetByID(ctx, coaID)
	if err != nil {
		return nil, err
	}

	if coa.CompanyID != companyID {
		return nil, domain.ErrUnauthorized
	}

	if coa.IsLocked {
		return nil, domain.ErrLocked
	}

	if input.AccountName != nil {
		coa.AccountName = *input.AccountName
	}
	if input.Notes != nil {
		coa.Notes = *input.Notes
	}
	if input.IsLocked != nil {
		coa.IsLocked = *input.IsLocked
	}

	coa.UpdatedBy = &userID

	if err := u.coaRepo.Update(ctx, coa); err != nil {
		return nil, err
	}

	return coa, nil
}

func (u *coaUsecase) Delete(ctx context.Context, companyID, coaID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	coa, err := u.coaRepo.GetByID(ctx, coaID)
	if err != nil {
		return err
	}

	if coa.CompanyID != companyID {
		return domain.ErrUnauthorized
	}

	if coa.IsLocked {
		return domain.ErrLocked
	}

	return u.coaRepo.Delete(ctx, coaID)
}

package vendor

import (
	"context"
	"fmt"
	"time"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
)

type vendorUsecase struct {
	vendorRepo domain.VendorRepository
	timeout    time.Duration
}

func NewVendorUsecase(
	vr domain.VendorRepository,
	timeout time.Duration,
) domain.VendorUsecase {
	return &vendorUsecase{
		vendorRepo: vr,
		timeout:    timeout,
	}
}

func (u *vendorUsecase) Create(ctx context.Context, companyID, userID uuid.UUID, input domain.CreateVendorInput) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	count, err := u.vendorRepo.CountByCompany(ctx, companyID)
	if err != nil {
		return domain.ErrInternalServer
	}

	codeVendor := fmt.Sprintf("VND%03d", count+1)

	vendor := &domain.Vendor{
		CompanyID:          companyID,
		CodeVendor:         codeVendor,
		Name:               input.Name,
		Npwp:               input.Npwp,
		City:               input.City,
		Address:            input.Address,
		ContactPerson:      input.ContactPerson,
		ContactPersonPhone: input.ContactPersonPhone,
		Status:             domain.StatusActive,
		CreatedBy:          userID,
	}

	return u.vendorRepo.Create(ctx, vendor)
}

func (u *vendorUsecase) GetByID(ctx context.Context, companyID, vendorID uuid.UUID) (*domain.Vendor, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	vendor, err := u.vendorRepo.GetByID(ctx, vendorID)
	if err != nil {
		return nil, err
	}

	if vendor.CompanyID != companyID {
		return nil, domain.ErrUnauthorized
	}

	return vendor, nil
}

func (u *vendorUsecase) GetList(ctx context.Context, params domain.VendorListParams) ([]domain.VendorListItem, *domain.PaginationMeta, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	items, total, err := u.vendorRepo.GetList(ctx, params)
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

func (u *vendorUsecase) Update(ctx context.Context, companyID, vendorID, userID uuid.UUID, input domain.UpdateVendorInput) (*domain.Vendor, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	vendor, err := u.vendorRepo.GetByID(ctx, vendorID)
	if err != nil {
		return nil, err
	}

	if vendor.CompanyID != companyID {
		return nil, domain.ErrUnauthorized
	}

	if input.Name != nil {
		vendor.Name = *input.Name
	}
	if input.Npwp != nil {
		vendor.Npwp = *input.Npwp
	}
	if input.City != nil {
		vendor.City = *input.City
	}
	if input.Address != nil {
		vendor.Address = *input.Address
	}
	if input.ContactPerson != nil {
		vendor.ContactPerson = *input.ContactPerson
	}
	if input.ContactPersonPhone != nil {
		vendor.ContactPersonPhone = *input.ContactPersonPhone
	}
	if input.Status != nil {
		vendor.Status = *input.Status
	}

	vendor.UpdatedBy = &userID

	if err := u.vendorRepo.Update(ctx, vendor); err != nil {
		return nil, err
	}

	return vendor, nil
}

func (u *vendorUsecase) Delete(ctx context.Context, companyID, vendorID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	vendor, err := u.vendorRepo.GetByID(ctx, vendorID)
	if err != nil {
		return err
	}

	if vendor.CompanyID != companyID {
		return domain.ErrUnauthorized
	}

	return u.vendorRepo.Delete(ctx, vendorID)
}

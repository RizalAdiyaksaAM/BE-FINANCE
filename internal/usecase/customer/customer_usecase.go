package customer

import (
	"context"
	"fmt"
	"time"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
)

type customerUsecase struct {
	customerRepo domain.CustomerRepository
	timeout      time.Duration
}

func NewCustomerUsecase(
	cr domain.CustomerRepository,
	timeout time.Duration,
) domain.CustomerUsecase {
	return &customerUsecase{
		customerRepo: cr,
		timeout:      timeout,
	}
}

func (u *customerUsecase) Create(ctx context.Context, companyID, userID uuid.UUID, input domain.CreateCustomerInput) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	count, err := u.customerRepo.CountByCompany(ctx, companyID)
	if err != nil {
		return domain.ErrInternalServer
	}

	codeCustomer := fmt.Sprintf("CST%03d", count+1)

	customer := &domain.Customer{
		CompanyID:          companyID,
		CodeCustomer:       codeCustomer,
		Name:               input.Name,
		Type:               input.Type,
		Npwp:               input.Npwp,
		City:               input.City,
		Address:            input.Address,
		ContactPerson:      input.ContactPerson,
		ContactPersonPhone: input.ContactPersonPhone,
		Status:             domain.StatusActive,
		CreatedBy:          userID,
	}

	return u.customerRepo.Create(ctx, customer)
}

func (u *customerUsecase) GetByID(ctx context.Context, companyID, customerID uuid.UUID) (*domain.Customer, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	customer, err := u.customerRepo.GetByID(ctx, customerID)
	if err != nil {
		return nil, err
	}

	if customer.CompanyID != companyID {
		return nil, domain.ErrUnauthorized
	}

	return customer, nil
}

func (u *customerUsecase) GetList(ctx context.Context, params domain.CustomerListParams) ([]domain.CustomerListItem, *domain.PaginationMeta, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	items, total, err := u.customerRepo.GetList(ctx, params)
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

func (u *customerUsecase) Update(ctx context.Context, companyID, customerID, userID uuid.UUID, input domain.UpdateCustomerInput) (*domain.Customer, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	customer, err := u.customerRepo.GetByID(ctx, customerID)
	if err != nil {
		return nil, err
	}

	if customer.CompanyID != companyID {
		return nil, domain.ErrUnauthorized
	}

	if input.Name != nil {
		customer.Name = *input.Name
	}
	if input.Type != nil {
		customer.Type = *input.Type
	}
	if input.Npwp != nil {
		customer.Npwp = *input.Npwp
	}
	if input.City != nil {
		customer.City = *input.City
	}
	if input.Address != nil {
		customer.Address = *input.Address
	}
	if input.ContactPerson != nil {
		customer.ContactPerson = *input.ContactPerson
	}
	if input.ContactPersonPhone != nil {
		customer.ContactPersonPhone = *input.ContactPersonPhone
	}
	if input.Status != nil {
		customer.Status = *input.Status
	}

	customer.UpdatedBy = &userID

	if err := u.customerRepo.Update(ctx, customer); err != nil {
		return nil, err
	}

	return customer, nil
}

func (u *customerUsecase) Delete(ctx context.Context, companyID, customerID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	customer, err := u.customerRepo.GetByID(ctx, customerID)
	if err != nil {
		return err
	}

	if customer.CompanyID != companyID {
		return domain.ErrUnauthorized
	}

	return u.customerRepo.Delete(ctx, customerID)
}

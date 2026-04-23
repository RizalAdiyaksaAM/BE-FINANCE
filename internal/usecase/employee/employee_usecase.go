package employee

import (
	"context"
	"fmt"
	"time"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
)

type employeeUsecase struct {
	employeeRepo domain.EmployeeRepository
	timeout      time.Duration
}

func NewEmployeeUsecase(
	er domain.EmployeeRepository,
	timeout time.Duration,
) domain.EmployeeUsecase {
	return &employeeUsecase{
		employeeRepo: er,
		timeout:      timeout,
	}
}

func (u *employeeUsecase) GetList(ctx context.Context, params domain.EmployeeListParams) ([]domain.EmployeeListItem, *domain.PaginationMeta, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	employees, total, err := u.employeeRepo.GetList(ctx, params)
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

	return employees, pagination, nil
}

func (u *employeeUsecase) GetByID(ctx context.Context, companyID, employeeID uuid.UUID) (*domain.Employee, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	emp, err := u.employeeRepo.GetByID(ctx, employeeID)
	if err != nil {
		return nil, err
	}

	if emp.CompanyID != companyID {
		return nil, domain.ErrUnauthorized
	}

	return emp, nil
}

func (u *employeeUsecase) Create(ctx context.Context, companyID, userID uuid.UUID, input domain.CreateEmployeeInput) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	count, err := u.employeeRepo.CountByCompany(ctx, companyID)
	if err != nil {
		return domain.ErrInternalServer
	}

	noEmployee := fmt.Sprintf("EMP%03d", count+1)

	employee := &domain.Employee{
		CompanyID:    companyID,
		NoEmployee:   noEmployee,
		FullName:     input.FullName,
		Phone:        input.Phone,
		FamilyCardNo: input.FamilyCardNo,
		NationalIDNo: input.NationalIDNo,
		NpwpNo:       input.NpwpNo,
		SpouseName:   input.SpouseName,
		SpousePhone:  input.SpousePhone,
		TaxStatus:    input.TaxStatus,
		Address:      input.Address,
		Status:       domain.StatusActive,
		Description:  input.Description,
		CreatedBy:    userID,
	}

	return u.employeeRepo.Create(ctx, employee)
}

func (u *employeeUsecase) Update(ctx context.Context, companyID, employeeID uuid.UUID, input domain.UpdateEmployeeInput) (*domain.Employee, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	emp, err := u.employeeRepo.GetByID(ctx, employeeID)
	if err != nil {
		return nil, err
	}

	if emp.CompanyID != companyID {
		return nil, domain.ErrUnauthorized
	}

	if input.FullName != nil {
		emp.FullName = *input.FullName
	}
	if input.Phone != nil {
		emp.Phone = *input.Phone
	}
	if input.FamilyCardNo != nil {
		emp.FamilyCardNo = *input.FamilyCardNo
	}
	if input.NationalIDNo != nil {
		emp.NationalIDNo = *input.NationalIDNo
	}
	if input.NpwpNo != nil {
		emp.NpwpNo = *input.NpwpNo
	}
	if input.SpouseName != nil {
		emp.SpouseName = *input.SpouseName
	}
	if input.SpousePhone != nil {
		emp.SpousePhone = *input.SpousePhone
	}
	if input.TaxStatus != nil {
		emp.TaxStatus = *input.TaxStatus
	}
	if input.Address != nil {
		emp.Address = *input.Address
	}
	if input.Description != nil {
		emp.Description = *input.Description
	}

	if err := u.employeeRepo.Update(ctx, emp); err != nil {
		return nil, err
	}

	return emp, nil
}

func (u *employeeUsecase) Delete(ctx context.Context, companyID, employeeID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	emp, err := u.employeeRepo.GetByID(ctx, employeeID)
	if err != nil {
		return err
	}

	if emp.CompanyID != companyID {
		return domain.ErrUnauthorized
	}

	return u.employeeRepo.Delete(ctx, employeeID)
}

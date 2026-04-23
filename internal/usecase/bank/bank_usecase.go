package bank

import (
	"context"
	"fmt"
	"time"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
)

type bankUsecase struct {
	bankRepo domain.BankRepository
	timeout  time.Duration
}

func NewBankUsecase(
	br domain.BankRepository,
	timeout time.Duration,
) domain.BankUsecase {
	return &bankUsecase{
		bankRepo: br,
		timeout:  timeout,
	}
}

func (u *bankUsecase) Create(ctx context.Context, companyID, userID uuid.UUID, input domain.CreateBankInput) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	count, err := u.bankRepo.CountByCompany(ctx, companyID)
	if err != nil {
		return domain.ErrInternalServer
	}

	codeBank := fmt.Sprintf("BNK%03d", count+1)

	bank := &domain.Bank{
		CompanyID:     companyID,
		CodeBank:      codeBank,
		AccountNumber: input.AccountNumber,
		Name:          input.Name,
		Branch:        input.Branch,
		OpenedDate:    input.OpenedDate,
		Status:        domain.BankStatusPending,
		CreatedBy:     userID,
	}

	return u.bankRepo.Create(ctx, bank)
}

func (u *bankUsecase) GetByID(ctx context.Context, companyID, bankID uuid.UUID) (*domain.Bank, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	bank, err := u.bankRepo.GetByID(ctx, bankID)
	if err != nil {
		return nil, err
	}

	if bank.CompanyID != companyID {
		return nil, domain.ErrUnauthorized
	}

	return bank, nil
}

func (u *bankUsecase) GetList(ctx context.Context, params domain.BankListParams) ([]domain.BankListItem, *domain.PaginationMeta, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	items, total, err := u.bankRepo.GetList(ctx, params)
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

func (u *bankUsecase) Update(ctx context.Context, companyID, bankID, userID uuid.UUID, input domain.UpdateBankInput) (*domain.Bank, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	bank, err := u.bankRepo.GetByID(ctx, bankID)
	if err != nil {
		return nil, err
	}

	if bank.CompanyID != companyID {
		return nil, domain.ErrUnauthorized
	}

	// Only allow update when status is pending
	if bank.Status != domain.BankStatusPending {
		return nil, domain.ErrBadRequest
	}

	if input.AccountNumber != nil {
		bank.AccountNumber = *input.AccountNumber
	}
	if input.Name != nil {
		bank.Name = *input.Name
	}
	if input.Branch != nil {
		bank.Branch = *input.Branch
	}
	if input.OpenedDate != nil {
		bank.OpenedDate = input.OpenedDate
	}

	bank.UpdatedBy = &userID

	if err := u.bankRepo.Update(ctx, bank); err != nil {
		return nil, err
	}

	return bank, nil
}

func (u *bankUsecase) Approve(ctx context.Context, companyID, bankID, userID uuid.UUID) (*domain.Bank, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	bank, err := u.bankRepo.GetByID(ctx, bankID)
	if err != nil {
		return nil, err
	}

	if bank.CompanyID != companyID {
		return nil, domain.ErrUnauthorized
	}

	if bank.Status != domain.BankStatusPending {
		return nil, domain.ErrBadRequest
	}

	now := time.Now()
	bank.Status = domain.BankStatusApproved
	bank.ApprovedBy = &userID
	bank.ApprovedAt = &now
	bank.RejectionNotes = ""
	bank.UpdatedBy = &userID

	if err := u.bankRepo.Update(ctx, bank); err != nil {
		return nil, err
	}

	return bank, nil
}

func (u *bankUsecase) Reject(ctx context.Context, companyID, bankID, userID uuid.UUID, input domain.RejectBankInput) (*domain.Bank, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	bank, err := u.bankRepo.GetByID(ctx, bankID)
	if err != nil {
		return nil, err
	}

	if bank.CompanyID != companyID {
		return nil, domain.ErrUnauthorized
	}

	if bank.Status != domain.BankStatusPending {
		return nil, domain.ErrBadRequest
	}

	bank.Status = domain.BankStatusRejected
	bank.RejectionNotes = input.RejectionNotes
	bank.UpdatedBy = &userID

	if err := u.bankRepo.Update(ctx, bank); err != nil {
		return nil, err
	}

	return bank, nil
}

func (u *bankUsecase) SetActive(ctx context.Context, companyID, bankID, userID uuid.UUID, active bool) (*domain.Bank, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	bank, err := u.bankRepo.GetByID(ctx, bankID)
	if err != nil {
		return nil, err
	}

	if bank.CompanyID != companyID {
		return nil, domain.ErrUnauthorized
	}

	// Can only toggle between approved and inactive
	if active && bank.Status != domain.BankStatusInactive {
		return nil, domain.ErrBadRequest
	}
	if !active && bank.Status != domain.BankStatusApproved {
		return nil, domain.ErrBadRequest
	}

	if active {
		bank.Status = domain.BankStatusApproved
	} else {
		bank.Status = domain.BankStatusInactive
	}

	bank.UpdatedBy = &userID

	if err := u.bankRepo.Update(ctx, bank); err != nil {
		return nil, err
	}

	return bank, nil
}

func (u *bankUsecase) Delete(ctx context.Context, companyID, bankID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	bank, err := u.bankRepo.GetByID(ctx, bankID)
	if err != nil {
		return err
	}

	if bank.CompanyID != companyID {
		return domain.ErrUnauthorized
	}

	// Only allow delete when pending or rejected
	if bank.Status != domain.BankStatusPending && bank.Status != domain.BankStatusRejected {
		return domain.ErrBadRequest
	}

	return u.bankRepo.Delete(ctx, bankID)
}

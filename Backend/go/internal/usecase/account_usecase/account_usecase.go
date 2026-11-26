package account_usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

var (
	ErrAccountNotFound = errors.New("account not found")
	ErrUsernameExists  = errors.New("username already exists")
	ErrEmailExists     = errors.New("email already exists")
)

type AccountUseCase interface {
	GetProfile(ctx context.Context, accountID uuid.UUID) (*entity.AccountWithRoles, error)
	UpdateProfile(ctx context.Context, accountID uuid.UUID, input UpdateProfileInput) (*entity.Account, error)
	ChangePassword(ctx context.Context, accountID uuid.UUID, currentPassword, newPassword string) error
}

type UpdateProfileInput struct {
	DisplayName *string `json:"display_name,omitempty"`
	Phone       *string `json:"phone,omitempty"`
	Email       *string `json:"email,omitempty"`
}

type accountUseCase struct {
	accountRepo repository.AccountRepository
	authUC      AuthUseCase // for password hashing
}

type AuthUseCase interface {
	HashPassword(password string) (string, error)
	VerifyPassword(password, hash string) bool
}

func NewAccountUseCase(accountRepo repository.AccountRepository) AccountUseCase {
	return &accountUseCase{accountRepo: accountRepo}
}

func (u *accountUseCase) GetProfile(ctx context.Context, accountID uuid.UUID) (*entity.AccountWithRoles, error) {
	account, err := u.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}

	roles, err := u.accountRepo.GetRoles(ctx, accountID)
	if err != nil {
		return nil, err
	}

	return &entity.AccountWithRoles{
		Account: *account,
		Roles:   roles,
	}, nil
}

func (u *accountUseCase) UpdateProfile(ctx context.Context, accountID uuid.UUID, input UpdateProfileInput) (*entity.Account, error) {
	account, err := u.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}

	if input.DisplayName != nil {
		account.DisplayName = *input.DisplayName
	}
	if input.Phone != nil {
		account.Phone = input.Phone
	}
	if input.Email != nil {
		// Check if email already exists for another account
		if *input.Email != "" {
			existing, err := u.accountRepo.GetByEmail(ctx, *input.Email)
			if err == nil && existing.ID != accountID {
				return nil, ErrEmailExists
			}
		}
		account.Email = input.Email
	}

	if err := u.accountRepo.Update(ctx, account); err != nil {
		return nil, err
	}

	return account, nil
}

func (u *accountUseCase) ChangePassword(ctx context.Context, accountID uuid.UUID, currentPassword, newPassword string) error {
	_, err := u.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return err
	}

	// Verify current password - we need access to auth use case for this
	// This would typically be handled by the auth use case
	// For now, we'll return an error indicating this needs auth use case
	return errors.New("change password requires auth use case - implement via auth handler")
}
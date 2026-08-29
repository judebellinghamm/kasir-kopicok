package services

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"kopicok/backend/internal/models"
	"kopicok/backend/internal/repository"
)

type CashierService struct{ cashiers repository.CashierRepository }

func NewCashierService(cashiers repository.CashierRepository) *CashierService {
	return &CashierService{cashiers: cashiers}
}

func (s *CashierService) List(ctx context.Context) ([]models.User, error) {
	return s.cashiers.List(ctx)
}

func (s *CashierService) FindByID(ctx context.Context, id int64) (models.User, error) {
	return s.cashiers.FindByID(ctx, id)
}

func (s *CashierService) Create(ctx context.Context, input models.CashierCreateInput) (models.User, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.LoginIdentifier = strings.TrimSpace(input.LoginIdentifier)
	if input.Status == "" {
		input.Status = models.UserStatusActive
	}
	if err := validateCashierFields(input.Name, input.LoginIdentifier, input.Password, input.Status, true); err != nil {
		return models.User{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, fmt.Errorf("hash cashier password: %w", err)
	}
	return s.cashiers.Create(ctx, input, string(hash))
}

func (s *CashierService) Update(ctx context.Context, id int64, input models.CashierUpdateInput) (models.User, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.LoginIdentifier = strings.TrimSpace(input.LoginIdentifier)
	if err := validateCashierFields(input.Name, input.LoginIdentifier, input.Password, input.Status, false); err != nil {
		return models.User{}, err
	}
	var passwordHash *string
	if input.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			return models.User{}, fmt.Errorf("hash cashier password: %w", err)
		}
		encoded := string(hash)
		passwordHash = &encoded
	}
	return s.cashiers.Update(ctx, id, input, passwordHash)
}

func (s *CashierService) Deactivate(ctx context.Context, id int64) error {
	return s.cashiers.Deactivate(ctx, id)
}

func validateCashierFields(name, loginIdentifier, password string, status models.UserStatus, passwordRequired bool) error {
	if name == "" {
		return &ValidationError{Message: "nama kasir wajib diisi"}
	}
	if utf8.RuneCountInString(name) > 100 {
		return &ValidationError{Message: "nama kasir maksimal 100 karakter"}
	}
	if loginIdentifier == "" {
		return &ValidationError{Message: "login_identifier wajib diisi"}
	}
	if utf8.RuneCountInString(loginIdentifier) > 50 {
		return &ValidationError{Message: "login_identifier maksimal 50 karakter"}
	}
	if passwordRequired || password != "" {
		if len(password) < 8 {
			return &ValidationError{Message: "password minimal 8 karakter"}
		}
		if len([]byte(password)) > 72 {
			return &ValidationError{Message: "password maksimal 72 byte"}
		}
	}
	if status != models.UserStatusActive && status != models.UserStatusInactive {
		return &ValidationError{Message: "status harus active atau inactive"}
	}
	return nil
}

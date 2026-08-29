package services

import (
	"context"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"kopicok/backend/internal/models"
)

func TestCashierServiceCreateHashesPasswordAndForcesRole(t *testing.T) {
	repository := &cashierRepositoryFake{}
	service := NewCashierService(repository)
	cashier, err := service.Create(context.Background(), models.CashierCreateInput{
		Name:            "  Kasir Pagi  ",
		LoginIdentifier: "  kasir.pagi  ",
		Password:        "password-aman",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if cashier.Role != models.UserRoleCashier || cashier.Status != models.UserStatusActive {
		t.Fatalf("unexpected cashier role/status: %+v", cashier)
	}
	if repository.passwordHash == "password-aman" ||
		bcrypt.CompareHashAndPassword([]byte(repository.passwordHash), []byte("password-aman")) != nil {
		t.Fatal("cashier password was not stored as a valid bcrypt hash")
	}
	if repository.created.Name != "Kasir Pagi" || repository.created.LoginIdentifier != "kasir.pagi" {
		t.Fatalf("cashier input was not normalized: %+v", repository.created)
	}
}

func TestCashierServiceValidation(t *testing.T) {
	service := NewCashierService(&cashierRepositoryFake{})
	tests := []models.CashierCreateInput{
		{LoginIdentifier: "cashier", Password: "password-aman"},
		{Name: "Cashier", Password: "password-aman"},
		{Name: "Cashier", LoginIdentifier: "cashier", Password: "short"},
		{Name: "Cashier", LoginIdentifier: "cashier", Password: "password-aman", Status: "blocked"},
	}
	for _, input := range tests {
		if _, err := service.Create(context.Background(), input); err == nil {
			t.Fatalf("Create(%+v) expected validation error", input)
		}
	}
}

func TestCashierUpdateKeepsPasswordWhenEmpty(t *testing.T) {
	repository := &cashierRepositoryFake{}
	service := NewCashierService(repository)
	_, err := service.Update(context.Background(), 10, models.CashierUpdateInput{
		Name:            "Cashier",
		LoginIdentifier: "cashier",
		Status:          models.UserStatusInactive,
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if repository.updatedPasswordHash != nil {
		t.Fatal("empty update password should preserve the existing hash")
	}
}

func TestCashierUpdateHashesNewPassword(t *testing.T) {
	repository := &cashierRepositoryFake{}
	service := NewCashierService(repository)
	_, err := service.Update(context.Background(), 10, models.CashierUpdateInput{
		Name:            "Cashier",
		LoginIdentifier: "cashier",
		Password:        "password-baru",
		Status:          models.UserStatusActive,
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if repository.updatedPasswordHash == nil {
		t.Fatal("non-empty update password should produce a new hash")
	}
	if *repository.updatedPasswordHash == "password-baru" ||
		bcrypt.CompareHashAndPassword([]byte(*repository.updatedPasswordHash), []byte("password-baru")) != nil {
		t.Fatal("updated password was not stored as a valid bcrypt hash")
	}
}

type cashierRepositoryFake struct {
	created             models.CashierCreateInput
	passwordHash        string
	updatedPasswordHash *string
}

func (r *cashierRepositoryFake) List(context.Context) ([]models.User, error) { return nil, nil }
func (r *cashierRepositoryFake) FindByID(context.Context, int64) (models.User, error) {
	return models.User{}, nil
}
func (r *cashierRepositoryFake) Create(
	_ context.Context,
	input models.CashierCreateInput,
	passwordHash string,
) (models.User, error) {
	r.created = input
	r.passwordHash = passwordHash
	return models.User{
		ID:              1,
		Name:            input.Name,
		LoginIdentifier: input.LoginIdentifier,
		Role:            models.UserRoleCashier,
		Status:          input.Status,
	}, nil
}
func (r *cashierRepositoryFake) Update(
	_ context.Context,
	id int64,
	input models.CashierUpdateInput,
	passwordHash *string,
) (models.User, error) {
	r.updatedPasswordHash = passwordHash
	return models.User{ID: id, Role: models.UserRoleCashier, Status: input.Status}, nil
}
func (r *cashierRepositoryFake) Deactivate(context.Context, int64) error { return nil }

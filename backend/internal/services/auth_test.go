package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"kopicok/backend/internal/models"
	"kopicok/backend/internal/repository"
)

func TestAuthServiceLogin(t *testing.T) {
	t.Parallel()

	passwordHash, err := bcrypt.GenerateFromPassword([]byte("kopi-rahasia"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	activeUser := models.User{
		ID:              1,
		Username:        "owner",
		LoginIdentifier: "owner",
		PasswordHash:    string(passwordHash),
		Role:            models.UserRoleOwner,
		Status:          models.UserStatusActive,
	}
	inactiveUser := activeUser
	inactiveUser.ID = 2
	inactiveUser.Username = "inactive"
	inactiveUser.LoginIdentifier = "inactive"
	inactiveUser.Status = models.UserStatusInactive

	manager, err := NewJWTManager(strings.Repeat("d", 32), time.Hour)
	if err != nil {
		t.Fatalf("create JWT manager: %v", err)
	}
	service := NewAuthService(&serviceUserRepository{users: []models.User{activeUser, inactiveUser}}, manager)

	t.Run("accepts valid credentials", func(t *testing.T) {
		result, err := service.Login(context.Background(), " owner ", "kopi-rahasia")
		if err != nil {
			t.Fatalf("login: %v", err)
		}
		if result.Token == "" || result.User.ID != activeUser.ID {
			t.Fatalf("unexpected login result: %+v", result)
		}
	})

	for _, test := range []struct {
		name       string
		identifier string
		password   string
	}{
		{name: "wrong password", identifier: "owner", password: "salah"},
		{name: "unknown user", identifier: "unknown", password: "kopi-rahasia"},
		{name: "inactive user", identifier: "inactive", password: "kopi-rahasia"},
		{name: "empty input", identifier: "", password: ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := service.Login(context.Background(), test.identifier, test.password)
			if !errors.Is(err, ErrInvalidCredentials) {
				t.Fatalf("expected ErrInvalidCredentials, got %v", err)
			}
		})
	}
}

type serviceUserRepository struct {
	users []models.User
}

func (r *serviceUserRepository) FindByUsername(_ context.Context, username string) (models.User, error) {
	for _, user := range r.users {
		if user.EffectiveUsername() == username {
			return user, nil
		}
	}

	return models.User{}, repository.ErrUserNotFound
}

func (r *serviceUserRepository) FindByID(_ context.Context, id int64) (models.User, error) {
	for _, user := range r.users {
		if user.ID == id {
			return user, nil
		}
	}

	return models.User{}, repository.ErrUserNotFound
}

package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"kopicok/backend/internal/httpjson"
	"kopicok/backend/internal/middleware"
	"kopicok/backend/internal/models"
	"kopicok/backend/internal/services"
)

const maxRequestBodyBytes = 64 * 1024

type LoginService interface {
	Login(ctx context.Context, username, password string) (services.LoginResult, error)
}

type AuthHandler struct {
	auth LoginService
}

func NewAuthHandler(auth LoginService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var request models.LoginRequest
	if err := decodeJSON(w, r, &request); err != nil {
		httpjson.WriteError(w, http.StatusBadRequest, "format request login tidak valid")
		return
	}
	username, validUsername := request.ResolveUsername()
	if !validUsername || request.Password == "" {
		httpjson.WriteError(w, http.StatusBadRequest, "username dan password wajib diisi")
		return
	}
	if len(username) > 50 || len([]byte(request.Password)) > 72 {
		httpjson.WriteError(w, http.StatusBadRequest, "username atau password melebihi batas karakter")
		return
	}

	result, err := h.auth.Login(r.Context(), username, request.Password)
	if errors.Is(err, services.ErrInvalidCredentials) {
		httpjson.WriteError(w, http.StatusUnauthorized, "username atau password salah")
		return
	}
	if err != nil {
		httpjson.WriteError(w, http.StatusInternalServerError, "login gagal diproses")
		return
	}

	httpjson.Write(w, http.StatusOK, models.LoginResponse{
		Token:     result.Token,
		TokenType: "Bearer",
		ExpiresAt: result.ExpiresAt,
		User:      models.NewAuthUser(result.User),
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		httpjson.WriteError(w, http.StatusUnauthorized, "token autentikasi diperlukan")
		return
	}

	httpjson.Write(w, http.StatusOK, models.NewAuthUser(user))
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain exactly one JSON object")
	}

	return nil
}

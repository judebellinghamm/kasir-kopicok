package middleware

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"kopicok/backend/internal/httpjson"
	"kopicok/backend/internal/models"
	"kopicok/backend/internal/repository"
	"kopicok/backend/internal/services"
)

type TokenVerifier interface {
	Parse(rawToken string) (*services.TokenClaims, error)
}

type AuthMiddleware struct {
	tokens TokenVerifier
	users  repository.UserRepository
}

const WebSocketAuthProtocol = "kopicok-auth"

type userContextKey struct{}

func NewAuthMiddleware(tokens TokenVerifier, users repository.UserRepository) *AuthMiddleware {
	return &AuthMiddleware{tokens: tokens, users: users}
}

func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawToken, ok := bearerToken(r.Header.Get("Authorization"))
		if !ok {
			httpjson.WriteError(w, http.StatusUnauthorized, "token autentikasi diperlukan")
			return
		}

		claims, err := m.tokens.Parse(rawToken)
		if err != nil {
			httpjson.WriteError(w, http.StatusUnauthorized, "token autentikasi tidak valid atau kedaluwarsa")
			return
		}

		userID, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil || userID <= 0 {
			httpjson.WriteError(w, http.StatusUnauthorized, "token autentikasi tidak valid")
			return
		}

		user, err := m.users.FindByID(r.Context(), userID)
		if errors.Is(err, repository.ErrUserNotFound) {
			httpjson.WriteError(w, http.StatusUnauthorized, "akun tidak ditemukan")
			return
		}
		if err != nil {
			httpjson.WriteError(w, http.StatusInternalServerError, "gagal memverifikasi akun")
			return
		}
		if user.Status != models.UserStatusActive {
			httpjson.WriteError(w, http.StatusUnauthorized, "akun tidak aktif")
			return
		}
		if user.Role != claims.Role {
			httpjson.WriteError(w, http.StatusUnauthorized, "role akun sudah berubah, silakan login kembali")
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey{}, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// AuthenticateWebSocket lets browser clients carry the JWT as the second
// Sec-WebSocket-Protocol value. The fixed first protocol is echoed during the
// upgrade; the credential itself is never placed in the URL or echoed back.
func (m *AuthMiddleware) AuthenticateWebSocket(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := bearerToken(r.Header.Get("Authorization")); ok {
			m.Authenticate(next).ServeHTTP(w, r)
			return
		}
		rawToken, ok := webSocketBearerToken(r.Header.Get("Sec-WebSocket-Protocol"))
		if !ok {
			httpjson.WriteError(w, http.StatusUnauthorized, "token autentikasi WebSocket diperlukan")
			return
		}
		request := r.Clone(r.Context())
		request.Header = r.Header.Clone()
		request.Header.Set("Authorization", "Bearer "+rawToken)
		m.Authenticate(next).ServeHTTP(w, request)
	})
}

func (m *AuthMiddleware) RequireRoles(allowedRoles ...models.UserRole) func(http.Handler) http.Handler {
	allowed := make(map[models.UserRole]struct{}, len(allowedRoles))
	for _, role := range allowedRoles {
		allowed[role] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := UserFromContext(r.Context())
			if !ok {
				httpjson.WriteError(w, http.StatusUnauthorized, "token autentikasi diperlukan")
				return
			}
			if _, ok := allowed[user.Role]; !ok {
				httpjson.WriteError(w, http.StatusForbidden, "akses tidak diizinkan untuk role ini")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func UserFromContext(ctx context.Context) (models.User, bool) {
	user, ok := ctx.Value(userContextKey{}).(models.User)
	return user, ok
}

func bearerToken(header string) (string, bool) {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", false
	}

	return parts[1], true
}

func webSocketBearerToken(header string) (string, bool) {
	protocols := strings.Split(header, ",")
	for index, protocol := range protocols {
		if !strings.EqualFold(strings.TrimSpace(protocol), WebSocketAuthProtocol) || index+1 >= len(protocols) {
			continue
		}
		token := strings.TrimSpace(protocols[index+1])
		if token == "" || strings.ContainsAny(token, " \t\r\n,") {
			return "", false
		}
		return token, true
	}
	return "", false
}

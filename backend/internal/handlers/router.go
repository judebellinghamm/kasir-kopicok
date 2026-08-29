package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"kopicok/backend/internal/httpjson"
	"kopicok/backend/internal/middleware"
	"kopicok/backend/internal/models"
)

type RouterDependencies struct {
	AuthHandler               *AuthHandler
	AuthMiddleware            *middleware.AuthMiddleware
	CategoryHandler           *CategoryHandler
	ProductHandler            *ProductHandler
	CashierHandler            *CashierHandler
	CheckoutHandler           *CheckoutHandler
	PaymentHandler            *PaymentHandler
	AnalyticsHandler          *AnalyticsHandler
	TransactionHistoryHandler *TransactionHistoryHandler
}

// NewRouter registers the API contract defined in ARCHITECTURE.md.
func NewRouter(dependencies RouterDependencies) http.Handler {
	mux := http.NewServeMux()

	adminOnly := func(handler http.Handler) http.Handler {
		return dependencies.AuthMiddleware.Authenticate(
			dependencies.AuthMiddleware.RequireRoles(models.UserRoleAdmin, models.UserRoleOwner)(handler),
		)
	}
	posRoles := func(handler http.Handler) http.Handler {
		return dependencies.AuthMiddleware.Authenticate(
			dependencies.AuthMiddleware.RequireRoles(models.UserRoleAdmin, models.UserRoleOwner, models.UserRoleCashier)(handler),
		)
	}
	posRolesWebSocket := func(handler http.Handler) http.Handler {
		return dependencies.AuthMiddleware.AuthenticateWebSocket(
			dependencies.AuthMiddleware.RequireRoles(models.UserRoleAdmin, models.UserRoleOwner, models.UserRoleCashier)(handler),
		)
	}
	readRoles := posRoles

	registerEndpoint(mux, "/api/v1/auth/login",
		methodHandler{method: http.MethodPost, handler: http.HandlerFunc(dependencies.AuthHandler.Login)},
	)
	registerEndpoint(mux, "/api/v1/auth/me",
		methodHandler{method: http.MethodGet, handler: dependencies.AuthMiddleware.Authenticate(http.HandlerFunc(dependencies.AuthHandler.Me))},
	)
	midtransWebhook := methodHandler{
		method:  http.MethodPost,
		handler: http.HandlerFunc(dependencies.PaymentHandler.MidtransWebhook),
	}
	registerEndpoint(mux, "/api/v1/payments/midtrans/webhook", midtransWebhook)
	// Midtrans/ngrok configurations may preserve a trailing slash. The {$}
	// wildcard keeps this alias exact so deeper, unintended paths still return
	// 404 instead of reaching the webhook handler.
	registerEndpoint(mux, "/api/v1/payments/midtrans/webhook/{$}", midtransWebhook)

	registerEndpoint(mux, "/api/v1/categories",
		methodHandler{method: http.MethodGet, handler: readRoles(http.HandlerFunc(dependencies.CategoryHandler.List))},
	)
	registerEndpoint(mux, "/api/v1/categories/{id}",
		methodHandler{method: http.MethodGet, handler: readRoles(http.HandlerFunc(dependencies.CategoryHandler.Get))},
	)
	registerEndpoint(mux, "/api/v1/admin/categories",
		methodHandler{method: http.MethodPost, handler: adminOnly(http.HandlerFunc(dependencies.CategoryHandler.Create))},
	)
	registerEndpoint(mux, "/api/v1/admin/categories/{id}",
		methodHandler{method: http.MethodPut, handler: adminOnly(http.HandlerFunc(dependencies.CategoryHandler.Update))},
		methodHandler{method: http.MethodDelete, handler: adminOnly(http.HandlerFunc(dependencies.CategoryHandler.Delete))},
	)
	registerEndpoint(mux, "/api/v1/products",
		methodHandler{method: http.MethodGet, handler: readRoles(http.HandlerFunc(dependencies.ProductHandler.List))},
		methodHandler{method: http.MethodPost, handler: adminOnly(http.HandlerFunc(dependencies.ProductHandler.Create))},
	)
	registerEndpoint(mux, "/api/v1/products/{id}",
		methodHandler{method: http.MethodGet, handler: readRoles(http.HandlerFunc(dependencies.ProductHandler.Get))},
		methodHandler{method: http.MethodPut, handler: adminOnly(http.HandlerFunc(dependencies.ProductHandler.Update))},
		methodHandler{method: http.MethodDelete, handler: adminOnly(http.HandlerFunc(dependencies.ProductHandler.Delete))},
	)
	// The back-office resource mirrors the complete product CRUD contract under
	// an Admin/Owner-only prefix. The shared /products resource remains available
	// for POS reads and backward-compatible privileged writes.
	registerEndpoint(mux, "/api/v1/admin/products",
		methodHandler{method: http.MethodGet, handler: adminOnly(http.HandlerFunc(dependencies.ProductHandler.List))},
		methodHandler{method: http.MethodPost, handler: adminOnly(http.HandlerFunc(dependencies.ProductHandler.Create))},
	)
	registerEndpoint(mux, "/api/v1/admin/products/{id}",
		methodHandler{method: http.MethodGet, handler: adminOnly(http.HandlerFunc(dependencies.ProductHandler.Get))},
		methodHandler{method: http.MethodPut, handler: adminOnly(http.HandlerFunc(dependencies.ProductHandler.Update))},
		methodHandler{method: http.MethodDelete, handler: adminOnly(http.HandlerFunc(dependencies.ProductHandler.Delete))},
	)
	registerEndpoint(mux, "/api/v1/admin/products/{id}/status",
		methodHandler{method: http.MethodPatch, handler: adminOnly(http.HandlerFunc(dependencies.ProductHandler.UpdateStatus))},
	)

	registerEndpoint(mux, "/api/v1/pos/checkout",
		methodHandler{method: http.MethodPost, handler: posRoles(http.HandlerFunc(dependencies.CheckoutHandler.Create))},
	)
	registerEndpoint(mux, "/api/v1/ws/payments/{order_id}",
		methodHandler{method: http.MethodGet, handler: posRolesWebSocket(http.HandlerFunc(dependencies.PaymentHandler.PaymentStatusSocket))},
	)

	registerEndpoint(mux, "/api/v1/admin/dashboard/summary",
		methodHandler{method: http.MethodGet, handler: adminOnly(stubHandler())},
	)
	registerEndpoint(mux, "/api/v1/admin/analytics",
		methodHandler{method: http.MethodGet, handler: adminOnly(http.HandlerFunc(dependencies.AnalyticsHandler.Get))},
	)
	registerEndpoint(mux, "/api/v1/admin/dashboard/best-sellers",
		methodHandler{method: http.MethodGet, handler: adminOnly(stubHandler())},
	)
	registerEndpoint(mux, "/api/v1/admin/transactions",
		methodHandler{method: http.MethodGet, handler: adminOnly(http.HandlerFunc(dependencies.TransactionHistoryHandler.List))},
	)
	registerEndpoint(mux, "/api/v1/admin/transactions/{id}",
		methodHandler{method: http.MethodGet, handler: adminOnly(http.HandlerFunc(dependencies.TransactionHistoryHandler.Get))},
	)
	// User management is deliberately scoped to cashier accounts inside the
	// repository. This prevents an admin from changing or deactivating another
	// admin/owner through this resource.
	registerEndpoint(mux, "/api/v1/admin/users",
		methodHandler{method: http.MethodGet, handler: adminOnly(http.HandlerFunc(dependencies.CashierHandler.List))},
		methodHandler{method: http.MethodPost, handler: adminOnly(http.HandlerFunc(dependencies.CashierHandler.Create))},
	)
	registerEndpoint(mux, "/api/v1/admin/users/{id}",
		methodHandler{method: http.MethodGet, handler: adminOnly(http.HandlerFunc(dependencies.CashierHandler.Get))},
		methodHandler{method: http.MethodPut, handler: adminOnly(http.HandlerFunc(dependencies.CashierHandler.Update))},
		methodHandler{method: http.MethodDelete, handler: adminOnly(http.HandlerFunc(dependencies.CashierHandler.Delete))},
	)
	// Keep the original cashier-specific paths as compatibility aliases for
	// clients released before /admin/users became the canonical resource.
	registerEndpoint(mux, "/api/v1/admin/cashiers",
		methodHandler{method: http.MethodGet, handler: adminOnly(http.HandlerFunc(dependencies.CashierHandler.List))},
		methodHandler{method: http.MethodPost, handler: adminOnly(http.HandlerFunc(dependencies.CashierHandler.Create))},
	)
	registerEndpoint(mux, "/api/v1/admin/cashiers/{id}",
		methodHandler{method: http.MethodGet, handler: adminOnly(http.HandlerFunc(dependencies.CashierHandler.Get))},
		methodHandler{method: http.MethodPut, handler: adminOnly(http.HandlerFunc(dependencies.CashierHandler.Update))},
		methodHandler{method: http.MethodDelete, handler: adminOnly(http.HandlerFunc(dependencies.CashierHandler.Delete))},
	)

	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		httpjson.WriteError(w, http.StatusNotFound, "endpoint tidak ditemukan")
	})

	return mux
}

type methodHandler struct {
	method  string
	handler http.Handler
}

func registerEndpoint(mux *http.ServeMux, pattern string, handlers ...methodHandler) {
	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		allowedMethods := make([]string, 0, len(handlers))
		for _, candidate := range handlers {
			allowedMethods = append(allowedMethods, candidate.method)
			if r.Method == candidate.method {
				candidate.handler.ServeHTTP(w, r)
				return
			}
		}

		w.Header().Set("Allow", strings.Join(allowedMethods, ", "))
		httpjson.WriteError(w, http.StatusMethodNotAllowed, fmt.Sprintf("method %s tidak diizinkan", r.Method))
	})
}

func stubHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		httpjson.WriteError(w, http.StatusNotImplemented, "endpoint belum diimplementasikan")
	})
}

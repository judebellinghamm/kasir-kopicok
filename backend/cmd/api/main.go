package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"kopicok/backend/internal/config"
	"kopicok/backend/internal/handlers"
	"kopicok/backend/internal/middleware"
	"kopicok/backend/internal/payments"
	"kopicok/backend/internal/realtime"
	"kopicok/backend/internal/repository"
	"kopicok/backend/internal/services"
	"kopicok/backend/internal/uploads"
)

const (
	defaultServerAddress  = ":8080"
	serverShutdownTimeout = 15 * time.Second
)

func main() {
	environmentFile, err := loadEnvironmentFile()
	if err != nil {
		log.Fatalf("load .env: %v", err)
	}
	if environmentFile != "" {
		log.Printf("Environment variables loaded from %s", environmentFile)
	}

	authConfig, err := config.LoadAuthConfig()
	if err != nil {
		log.Fatal(err)
	}
	midtransConfig, err := config.LoadMidtransConfig()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf(
		"Midtrans configured environment=%s server_key_loaded=true",
		config.MidtransEnvironmentName(midtransConfig.Environment),
	)

	databaseURL, err := config.LoadDatabaseURL()
	if err != nil {
		log.Fatal(err)
	}

	db, err := config.OpenDatabase(context.Background(), databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	databaseClosed := false
	closeDatabase := func() {
		if databaseClosed {
			return
		}
		databaseClosed = true
		if err := db.Close(); err != nil {
			log.Printf("PostgreSQL connection pool close failed: %v", err)
		}
	}
	defer closeDatabase()

	tokenManager, err := services.NewJWTManager(authConfig.JWTSecret, authConfig.JWTTTL)
	if err != nil {
		log.Fatal(err)
	}
	userRepository := repository.NewPostgresUserRepository(db)
	categoryRepository := repository.NewPostgresCategoryRepository(db)
	productRepository := repository.NewPostgresProductRepository(db)
	cashierRepository := repository.NewPostgresCashierRepository(db)
	transactionRepository := repository.NewPostgresTransactionRepository(db)
	analyticsRepository := repository.NewPostgresAnalyticsRepository(db)
	midtransGateway := payments.NewMidtransGateway(midtransConfig.ServerKey, midtransConfig.Environment)
	authService := services.NewAuthService(userRepository, tokenManager)
	categoryService := services.NewCategoryService(categoryRepository)
	productService := services.NewProductService(productRepository)
	cashierService := services.NewCashierService(cashierRepository)
	checkoutService := services.NewCheckoutService(transactionRepository, midtransGateway)
	paymentService := services.NewPaymentService(transactionRepository, midtransGateway)
	analyticsService := services.NewAnalyticsService(analyticsRepository)
	transactionHistoryService := services.NewTransactionHistoryService(transactionRepository)
	paymentEvents := realtime.NewPaymentHub()
	authHandler := handlers.NewAuthHandler(authService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	uploadDirectory := resolveUploadDirectory()
	imageStore, err := uploads.NewLocalImageStore(uploadDirectory)
	if err != nil {
		log.Fatal(err)
	}
	productHandler := handlers.NewProductHandler(productService, imageStore)
	cashierHandler := handlers.NewCashierHandler(cashierService)
	checkoutHandler := handlers.NewCheckoutHandler(checkoutService)
	paymentHandler := handlers.NewPaymentHandler(paymentService, paymentEvents)
	analyticsHandler := handlers.NewAnalyticsHandler(analyticsService)
	transactionHistoryHandler := handlers.NewTransactionHistoryHandler(transactionHistoryService)
	authMiddleware := middleware.NewAuthMiddleware(tokenManager, userRepository)

	serverAddress := os.Getenv("SERVER_ADDR")
	if serverAddress == "" {
		serverAddress = defaultServerAddress
	}

	apiHandler := handlers.NewRouter(handlers.RouterDependencies{
		AuthHandler:               authHandler,
		AuthMiddleware:            authMiddleware,
		CategoryHandler:           categoryHandler,
		ProductHandler:            productHandler,
		CashierHandler:            cashierHandler,
		CheckoutHandler:           checkoutHandler,
		PaymentHandler:            paymentHandler,
		AnalyticsHandler:          analyticsHandler,
		TransactionHistoryHandler: transactionHistoryHandler,
	})

	server := &http.Server{
		Addr:              serverAddress,
		Handler:           newApplicationHandler(apiHandler, imageStore.Root()),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownSignal, stopShutdownSignal := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stopShutdownSignal()

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("KopiCok API listening on %s", serverAddress)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		closeDatabase()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
		return
	case <-shutdownSignal.Done():
		// Restore the default signal behavior so a second interrupt can force
		// termination if graceful shutdown cannot finish promptly.
		stopShutdownSignal()
		log.Printf("KopiCok API shutdown signal received; allowing up to %s for active requests", serverShutdownTimeout)
	}

	shutdownContext, cancelShutdown := context.WithTimeout(context.Background(), serverShutdownTimeout)
	defer cancelShutdown()
	if err := server.Shutdown(shutdownContext); err != nil {
		log.Printf("KopiCok API graceful HTTP shutdown failed: %v", err)
		if closeErr := server.Close(); closeErr != nil {
			log.Printf("KopiCok API forced HTTP close failed: %v", closeErr)
		}
	}

	if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
		closeDatabase()
		log.Fatal(err)
	}
	closeDatabase()
	log.Print("KopiCok API shutdown complete")
}

func resolveUploadDirectory() string {
	if configured := strings.TrimSpace(os.Getenv("UPLOAD_DIR")); configured != "" {
		return configured
	}
	if _, err := os.Stat("go.mod"); err == nil {
		return filepath.Join("public", "uploads")
	}
	return filepath.Join("backend", "public", "uploads")
}

func newApplicationHandler(apiHandler http.Handler, uploadDirectory string) http.Handler {
	mux := http.NewServeMux()
	fileServer := http.StripPrefix("/uploads/", http.FileServer(http.Dir(uploadDirectory)))
	mux.HandleFunc("/uploads/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/uploads/" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		fileServer.ServeHTTP(w, r)
	})
	mux.Handle("/", apiHandler)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, ngrok-skip-browser-warning")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		mux.ServeHTTP(w, r)
	})
}

func loadEnvironmentFile() (string, error) {
	return loadFirstEnvironmentFile(
		".env",
		filepath.Join("backend", ".env"),
	)
}

func loadFirstEnvironmentFile(paths ...string) (string, error) {
	for _, path := range paths {
		_, err := os.Stat(path)
		switch {
		case err == nil:
			if err := godotenv.Load(path); err != nil {
				return "", err
			}
			return path, nil
		case errors.Is(err, os.ErrNotExist):
			continue
		default:
			return "", err
		}
	}
	return "", nil
}

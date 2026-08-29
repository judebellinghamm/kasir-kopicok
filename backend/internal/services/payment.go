package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"kopicok/backend/internal/models"
	"kopicok/backend/internal/payments"
	"kopicok/backend/internal/repository"
)

var (
	ErrMidtransOrderMismatch   = errors.New("Midtrans order ID mismatch")
	ErrMidtransAmountMismatch  = errors.New("Midtrans gross amount mismatch")
	ErrUnsupportedPaymentState = errors.New("unsupported Midtrans payment state")
	ErrPaymentWatchForbidden   = errors.New("payment status subscription is not allowed")
)

type PaymentService struct {
	transactions repository.PaymentRepository
	gateway      payments.Gateway
}

type MidtransNotificationResult struct {
	PaymentStatus     models.PaymentStatus
	TransactionStatus string
}

type PaymentStatusSnapshot struct {
	OrderID           string
	TransactionStatus string
	PaymentStatus     models.PaymentStatus
}

func NewPaymentService(transactions repository.PaymentRepository, gateway payments.Gateway) *PaymentService {
	return &PaymentService{transactions: transactions, gateway: gateway}
}

func (s *PaymentService) HandleMidtransNotification(
	ctx context.Context,
	orderID string,
) (MidtransNotificationResult, error) {
	orderID = strings.TrimSpace(orderID)
	if !isValidMidtransOrderID(orderID) {
		return MidtransNotificationResult{}, &ValidationError{Message: "order_id Midtrans tidak valid"}
	}

	transaction, err := s.transactions.FindByMidtransOrderID(ctx, orderID)
	if err != nil {
		return MidtransNotificationResult{}, err
	}
	if s.gateway == nil {
		return MidtransNotificationResult{}, ErrPaymentGatewayUnavailable
	}
	verified, err := s.gateway.CheckStatus(ctx, orderID)
	if err != nil {
		return MidtransNotificationResult{}, fmt.Errorf("%w: %w", ErrPaymentGatewayUnavailable, err)
	}
	if verified.OrderID != orderID {
		return MidtransNotificationResult{}, ErrMidtransOrderMismatch
	}
	if verified.GrossAmount != transaction.Total {
		return MidtransNotificationResult{}, ErrMidtransAmountMismatch
	}

	transactionStatus := strings.ToLower(strings.TrimSpace(verified.TransactionStatus))
	status, err := mapMidtransPaymentStatus(
		transactionStatus,
		verified.FraudStatus,
		transaction.PaymentStatus,
	)
	if err != nil {
		return MidtransNotificationResult{}, err
	}
	if err := s.transactions.UpdatePaymentStatus(ctx, orderID, status); err != nil {
		return MidtransNotificationResult{}, err
	}
	return MidtransNotificationResult{
		PaymentStatus:     status,
		TransactionStatus: transactionStatus,
	}, nil
}

func (s *PaymentService) GetPaymentStatus(
	ctx context.Context,
	orderID string,
	user models.User,
) (PaymentStatusSnapshot, error) {
	orderID = strings.TrimSpace(orderID)
	if !isValidMidtransOrderID(orderID) {
		return PaymentStatusSnapshot{}, &ValidationError{Message: "order_id Midtrans tidak valid"}
	}
	transaction, err := s.transactions.FindByMidtransOrderID(ctx, orderID)
	if err != nil {
		return PaymentStatusSnapshot{}, err
	}
	if user.Role == models.UserRoleCashier &&
		(transaction.CashierID == nil || *transaction.CashierID != user.ID) {
		return PaymentStatusSnapshot{}, ErrPaymentWatchForbidden
	}
	return PaymentStatusSnapshot{
		OrderID:           orderID,
		TransactionStatus: transactionStatusFromPaymentStatus(transaction.PaymentStatus),
		PaymentStatus:     transaction.PaymentStatus,
	}, nil
}

func transactionStatusFromPaymentStatus(status models.PaymentStatus) string {
	switch status {
	case models.PaymentStatusPaid:
		return "settlement"
	case models.PaymentStatusCancelled:
		return "cancel"
	case models.PaymentStatusExpired:
		return "expire"
	case models.PaymentStatusFailed:
		return "failure"
	case models.PaymentStatusRefunded:
		return "refund"
	default:
		return "pending"
	}
}

func isValidMidtransOrderID(orderID string) bool {
	if orderID == "" || len(orderID) > 50 {
		return false
	}
	for _, character := range orderID {
		if (character >= 'a' && character <= 'z') ||
			(character >= 'A' && character <= 'Z') ||
			(character >= '0' && character <= '9') ||
			character == '-' || character == '_' || character == '~' || character == '.' {
			continue
		}
		return false
	}
	return true
}

func mapMidtransPaymentStatus(
	transactionStatus string,
	fraudStatus string,
	current models.PaymentStatus,
) (models.PaymentStatus, error) {
	switch strings.ToLower(transactionStatus) {
	case "capture":
		if strings.EqualFold(fraudStatus, "accept") {
			return models.PaymentStatusPaid, nil
		}
		return models.PaymentStatusPending, nil
	case "settlement":
		return models.PaymentStatusPaid, nil
	case "pending":
		return models.PaymentStatusPending, nil
	case "deny":
		// Snap can send several denied attempts before a later successful one.
		return current, nil
	case "cancel":
		return models.PaymentStatusCancelled, nil
	case "expire":
		return models.PaymentStatusExpired, nil
	case "failure":
		return models.PaymentStatusFailed, nil
	case "refund", "partial_refund":
		return models.PaymentStatusRefunded, nil
	default:
		return "", ErrUnsupportedPaymentState
	}
}

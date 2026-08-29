package realtime

import (
	"testing"
	"time"

	"kopicok/backend/internal/models"
)

func TestPaymentHubPublishesOnlyToMatchingOrder(t *testing.T) {
	hub := NewPaymentHub()
	first := hub.Subscribe("ORDER-1")
	second := hub.Subscribe("ORDER-2")
	defer first.Close()
	defer second.Close()

	event := PaymentEvent{
		Type:              "payment_status",
		OrderID:           "ORDER-1",
		TransactionStatus: "settlement",
		PaymentStatus:     models.PaymentStatusPaid,
	}
	if listeners := hub.Publish(event); listeners != 1 {
		t.Fatalf("published listener count = %d; want 1", listeners)
	}

	select {
	case received := <-first.Events:
		if received != event {
			t.Fatalf("received event = %+v; want %+v", received, event)
		}
	case <-time.After(time.Second):
		t.Fatal("matching subscriber did not receive payment event")
	}
	select {
	case received := <-second.Events:
		t.Fatalf("other order received event %+v", received)
	default:
	}
}

func TestPaymentSubscriptionCloseIsIdempotent(t *testing.T) {
	hub := NewPaymentHub()
	subscription := hub.Subscribe("ORDER-1")
	subscription.Close()
	subscription.Close()
	if listeners := hub.Publish(PaymentEvent{OrderID: "ORDER-1"}); listeners != 0 {
		t.Fatalf("published listener count after close = %d; want 0", listeners)
	}
}

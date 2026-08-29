package realtime

import (
	"sync"

	"kopicok/backend/internal/models"
)

const PaymentEventTypeStatus = "payment_status"

type PaymentEvent struct {
	Type              string               `json:"type"`
	OrderID           string               `json:"order_id"`
	TransactionStatus string               `json:"transaction_status"`
	PaymentStatus     models.PaymentStatus `json:"payment_status"`
}

type PaymentHub struct {
	mu          sync.RWMutex
	subscribers map[string]map[chan PaymentEvent]struct{}
}

type PaymentSubscription struct {
	Events <-chan PaymentEvent
	cancel func()
	once   sync.Once
}

func NewPaymentHub() *PaymentHub {
	return &PaymentHub{subscribers: make(map[string]map[chan PaymentEvent]struct{})}
}

func (h *PaymentHub) Subscribe(orderID string) *PaymentSubscription {
	events := make(chan PaymentEvent, 4)
	h.mu.Lock()
	if h.subscribers[orderID] == nil {
		h.subscribers[orderID] = make(map[chan PaymentEvent]struct{})
	}
	h.subscribers[orderID][events] = struct{}{}
	h.mu.Unlock()

	return &PaymentSubscription{
		Events: events,
		cancel: func() {
			h.mu.Lock()
			defer h.mu.Unlock()
			listeners := h.subscribers[orderID]
			if _, ok := listeners[events]; !ok {
				return
			}
			delete(listeners, events)
			close(events)
			if len(listeners) == 0 {
				delete(h.subscribers, orderID)
			}
		},
	}
}

func (subscription *PaymentSubscription) Close() {
	if subscription == nil || subscription.cancel == nil {
		return
	}
	subscription.once.Do(subscription.cancel)
}

func (h *PaymentHub) Publish(event PaymentEvent) int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	listeners := h.subscribers[event.OrderID]
	for listener := range listeners {
		// Payment events are state snapshots. If a slow client fills its small
		// buffer, discard the oldest snapshot and retain the newest one.
		select {
		case listener <- event:
		default:
			select {
			case <-listener:
			default:
			}
			select {
			case listener <- event:
			default:
			}
		}
	}
	return len(listeners)
}

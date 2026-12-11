// Паритет с Laravel ContractLogicTest и NestJS contract-logic.spec.ts:
// одинаковые правила из контракта (промокоды, переходы статусов заказа).
package domain

import (
	"strings"
	"testing"
	"time"
)

func promo(t *testing.T, mutate func(*Promo)) Promo {
	t.Helper()
	p := Promo{
		Type:        PromoPercent,
		Value:       10,
		MinSubtotal: 0,
		UsedCount:   0,
		Active:      true,
		ExpiresAt:   nil,
		MaxUses:     nil,
	}
	if mutate != nil {
		mutate(&p)
	}
	return p
}

func intPtr(v int) *int { return &v }

// describe("PromoCode")
func TestPromoPercentDiscount(t *testing.T) {
	if got := promo(t, nil).DiscountFor(100); got != 10 {
		t.Fatalf("percent discount: ожидались 10, получены %v", got)
	}
}

func TestPromoFixedDiscountCappedAtSubtotal(t *testing.T) {
	p := promo(t, func(p *Promo) { p.Type = PromoFixed; p.Value = 20 })
	if got := p.DiscountFor(100); got != 20 {
		t.Fatalf("fixed discount: ожидались 20, получены %v", got)
	}
	if got := p.DiscountFor(5); got != 5 {
		t.Fatalf("fixed discount capped: ожидались 5, получены %v", got)
	}
}

func TestPromoExpiredRejected(t *testing.T) {
	p := promo(t, func(p *Promo) {
		past := time.Now().Add(-24 * time.Hour)
		p.ExpiresAt = &past
	})
	reason := p.RejectionReason(100)
	if reason == nil || *reason != "Promo code has expired." {
		t.Fatalf("expired: ожидалось \"Promo code has expired.\", получено %v", reason)
	}
}

func TestPromoUsageLimitRejected(t *testing.T) {
	p := promo(t, func(p *Promo) { p.MaxUses = intPtr(5); p.UsedCount = 5 })
	reason := p.RejectionReason(100)
	if reason == nil || *reason != "Promo code usage limit reached." {
		t.Fatalf("usage limit: ожидалось \"Promo code usage limit reached.\", получено %v", reason)
	}
}

func TestPromoMinSubtotalEnforced(t *testing.T) {
	p := promo(t, func(p *Promo) { p.Type = PromoFixed; p.Value = 20; p.MinSubtotal = 50 })
	reason := p.RejectionReason(30)
	if reason == nil || !strings.Contains(*reason, "minimum subtotal") {
		t.Fatalf("min subtotal: ожидалось сообщение про minimum subtotal, получено %v", reason)
	}
	if reason := p.RejectionReason(50); reason != nil {
		t.Fatalf("min subtotal: на границе промокод должен применяться, получено %v", reason)
	}
}

// describe("Order transitions (контракт PUT /admin/orders/{id}/status)")
func TestOrderTransitionsMatchContractMap(t *testing.T) {
	want := map[string][]string{
		OrderNew:       {OrderPaid, OrderCancelled},
		OrderPaid:      {OrderShipped, OrderCancelled},
		OrderShipped:   {OrderDone},
		OrderDone:      {},
		OrderCancelled: {},
	}
	for from, to := range want {
		got := OrderTransitions[from]
		if len(got) != len(to) {
			t.Fatalf("переходы из %s: ожидались %v, получены %v", from, to, got)
		}
		for i, s := range to {
			if got[i] != s {
				t.Fatalf("переходы из %s: ожидались %v, получены %v", from, to, got)
			}
		}
	}
}

func TestOrderCancelledIsTerminal(t *testing.T) {
	if len(OrderTransitions[OrderCancelled]) != 0 {
		t.Fatalf("cancelled должен быть терминальным, получены переходы %v", OrderTransitions[OrderCancelled])
	}
}

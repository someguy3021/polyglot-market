package domain

import (
	"fmt"
	"math"
	"time"
)

// Типы промокодов (enum promo_type).
const (
	PromoPercent = "percent"
	PromoFixed   = "fixed"
)

// Promo — строка promo_codes.
type Promo struct {
	ID          string
	Code        string
	Type        string
	Value       float64
	MinSubtotal float64
	MaxUses     *int
	UsedCount   int
	ExpiresAt   *time.Time
	Active      bool
}

// RejectionReason — почему промокод не применим к subtotal; nil — применим.
// Сообщения — дословный паритет spring4/NestJS (их проверяют юниты и conformance).
func (p Promo) RejectionReason(subtotal float64) *string {
	if !p.Active {
		return strPtr("Promo code is inactive.")
	}
	if p.ExpiresAt != nil && p.ExpiresAt.UnixMilli() < time.Now().UnixMilli() {
		return strPtr("Promo code has expired.")
	}
	if p.MaxUses != nil && p.UsedCount >= *p.MaxUses {
		return strPtr("Promo code usage limit reached.")
	}
	if subtotal < p.MinSubtotal {
		return strPtr(fmt.Sprintf("Promo code requires a minimum subtotal of %s.", trimZeros(p.MinSubtotal)))
	}
	return nil
}

// DiscountFor — скидка промокода на subtotal:
// percent → subtotal*value/100 (округление до 4 знаков, как BigDecimal scale-4),
// fixed → value; результат не выше subtotal, квантован до копеек (scale-2 HALF_UP).
func (p Promo) DiscountFor(subtotal float64) float64 {
	raw := p.Value
	if p.Type == PromoPercent {
		raw = subtotal * p.Value / 100
		raw = math.Round(raw*10000) / 10000
	}
	if raw > subtotal {
		raw = subtotal
	}
	return Round2(raw)
}

func strPtr(s string) *string { return &s }

// trimZeros — паритет BigDecimal.stripTrailingZeros().toPlainString(): "50.00" → "50".
func trimZeros(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	if s[len(s)-1] == '0' {
		s = trimRightChar(s)
	}
	if s[len(s)-1] == '.' {
		s = trimRightChar(s)
	}
	return s
}

func trimRightChar(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '0' || s[len(s)-1] == '.') {
		s = s[:len(s)-1]
	}
	return s
}

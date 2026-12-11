package domain

import "time"

// Статусы заказа (enum order_status) и карта допустимых переходов
// (контракт PUT /admin/orders/{id}/status) — паритет spring4 TRANSITIONS.
const (
	OrderNew       = "new"
	OrderPaid      = "paid"
	OrderShipped   = "shipped"
	OrderDone      = "done"
	OrderCancelled = "cancelled"
)

// OrderTransitions — карта переходов; done/cancelled терминальные.
var OrderTransitions = map[string][]string{
	OrderNew:     {OrderPaid, OrderCancelled},
	OrderPaid:    {OrderShipped, OrderCancelled},
	OrderShipped: {OrderDone},
	OrderDone:    {},
	OrderCancelled: {},
}

// CanTransition — разрешён ли переход old → next.
func CanTransition(old, next string) bool {
	for _, s := range OrderTransitions[old] {
		if s == next {
			return true
		}
	}
	return false
}

// ShippingMethod — строка shipping_methods.
type ShippingMethod struct {
	ID      string
	Code    string
	Name    string
	Price   float64
	EtaDays int
}

// ShippingMethodView — форма метода доставки контракта.
type ShippingMethodView struct {
	Code    string  `json:"code"`
	Name    string  `json:"name"`
	Price   float64 `json:"price"`
	EtaDays int     `json:"etaDays"`
}

// Order — строка orders (shippingAddress — jsonb-сырьё).
type Order struct {
	ID                 string
	UserID             string
	Status             string
	Subtotal           float64
	Discount           float64
	ShippingPrice      float64
	Total              float64
	PromoCodeID        *string
	ShippingMethodID   string
	ShippingAddressRaw string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// OrderItem — снапшот позиции (цена и название фиксируются на момент заказа).
type OrderItem struct {
	ID        string
	OrderID   string
	ProductID string
	SellerID  string
	Title     string
	Price     float64
	Quantity  int
}

// OrderItemView — форма позиции заказа контракта.
type OrderItemView struct {
	ID        string  `json:"id"`
	ProductID string  `json:"productId"`
	Title     string  `json:"title"`
	Price     float64 `json:"price"`
	Quantity  int     `json:"quantity"`
}

// OrderView — форма заказа контракта (schema Order).
type OrderView struct {
	ID              string             `json:"id"`
	UserID          string             `json:"userId"`
	Status          string             `json:"status"`
	Subtotal        float64            `json:"subtotal"`
	Discount        float64            `json:"discount"`
	ShippingPrice   float64            `json:"shippingPrice"`
	Total           float64            `json:"total"`
	PromoCode       *string            `json:"promoCode"`
	ShippingMethod  ShippingMethodView `json:"shippingMethod"`
	ShippingAddress map[string]any     `json:"shippingAddress"`
	Items           []OrderItemView    `json:"items"`
	CreatedAt       time.Time          `json:"createdAt"`
	UpdatedAt       time.Time          `json:"updatedAt"`
}

// PromoValidation — ответ POST /promo/validate.
type PromoValidation struct {
	Code     string   `json:"code"`
	Valid    bool     `json:"valid"`
	Discount float64  `json:"discount"`
	Reason   *string  `json:"reason"`
}

// SellerOrderItemView — продажа продавца (GET /seller/order-items).
type SellerOrderItemView struct {
	ID           string    `json:"id"`
	OrderID      string    `json:"orderId"`
	OrderStatus  string    `json:"orderStatus"`
	ProductTitle string    `json:"productTitle"`
	Title        string    `json:"title"`
	Price        float64   `json:"price"`
	Quantity     int       `json:"quantity"`
	CreatedAt    time.Time `json:"createdAt"`
}

// PromoCodeView — форма промокода админки (schema PromoCode).
type PromoCodeView struct {
	ID          string     `json:"id"`
	Code        string     `json:"code"`
	Type        string     `json:"type"`
	Value       float64    `json:"value"`
	MinSubtotal float64    `json:"minSubtotal"`
	MaxUses     *int       `json:"maxUses"`
	UsedCount   int        `json:"usedCount"`
	ExpiresAt   *time.Time `json:"expiresAt"`
	Active      bool       `json:"active"`
}

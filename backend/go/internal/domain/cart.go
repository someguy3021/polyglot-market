package domain

// Cart — строка carts: гостевая по token, аккаунтная по user_id; одна активная на владельца.
type Cart struct {
	ID        string
	UserID    *string
	Token     string
	Converted bool
}

// CartItem — строка cart_items.
type CartItem struct {
	ID        string
	CartID    string
	ProductID string
	Quantity  int
}

// CartProductView — товар в позиции корзины.
type CartProductView struct {
	ID     string      `json:"id"`
	Title  string      `json:"title"`
	Price  float64     `json:"price"`
	Images []ImageView `json:"images"`
}

// CartItemView — позиция корзины контракта.
type CartItemView struct {
	ID        string          `json:"id"`
	Quantity  int             `json:"quantity"`
	Product   CartProductView `json:"product"`
	LineTotal float64         `json:"lineTotal"`
}

// CartView — корзина контракта (schema Cart).
type CartView struct {
	ID       string         `json:"id"`
	Items    []CartItemView `json:"items"`
	Subtotal float64        `json:"subtotal"`
}

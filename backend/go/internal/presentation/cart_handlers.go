package presentation

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"polyglot-market/backend/go/internal/application"
	"polyglot-market/backend/go/internal/domain"
)

type cartItemInput struct {
	ProductID string `json:"productId" binding:"required,uuid"`
	Quantity  int    `json:"quantity" binding:"required,min=1,max=99"`
}

type quantityInput struct {
	Quantity int `json:"quantity" binding:"required,min=1,max=99"`
}

type mergeCartInput struct {
	Token string `json:"token" binding:"required,uuid"`
}

// cartActor — паритет OptionalJwtAuthGuard: пользователь сильнее гостевого токена.
func cartActor(c *gin.Context) application.Actor {
	u := OptionalUser(c)
	a := application.Actor{}
	if u != nil {
		id := u.ID
		a.UserID = &id
		return a
	}
	a.CartToken = CartToken(c)
	return a
}

// GetCart — GET /cart.
func (h *Handlers) GetCart(c *gin.Context) {
	actor := cartActor(c)
	cart, _, err := h.Cart.Resolve(c.Request.Context(), h.Pool, actor)
	if err != nil {
		HandleError(c, err)
		return
	}
	view, err := h.Cart.View(c.Request.Context(), h.Pool, cart.ID)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

// AddItem — POST /cart/items: гостю создаётся токен → заголовок X-Cart-Token.
func (h *Handlers) AddItem(c *gin.Context) {
	var body cartItemInput
	if !BindJSON(c, &body) {
		return
	}
	actor := cartActor(c)
	added, err := h.Cart.AddItem(c.Request.Context(), h.Pool, actor, body.ProductID, body.Quantity)
	if err != nil {
		HandleError(c, err)
		return
	}
	view, err := h.Cart.View(c.Request.Context(), h.Pool, added.CartID)
	if err != nil {
		HandleError(c, err)
		return
	}
	if actor.UserID == nil {
		token := added.CreatedToken
		if token == "" {
			token = actor.CartToken
		}
		if token != "" {
			c.Header("X-Cart-Token", token)
		}
	}
	c.JSON(http.StatusCreated, view)
}

// UpdateItem — PATCH /cart/items/{id}.
func (h *Handlers) UpdateItem(c *gin.Context) {
	var body quantityInput
	if !BindJSON(c, &body) {
		return
	}
	cartID, err := h.Cart.SetQuantity(c.Request.Context(), h.Pool, cartActor(c), c.Param("id"), body.Quantity)
	if err != nil {
		HandleError(c, err)
		return
	}
	view, err := h.Cart.View(c.Request.Context(), h.Pool, cartID)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

// DeleteItem — DELETE /cart/items/{id}: 200 + обновлённая корзина (паритет spring4).
func (h *Handlers) DeleteItem(c *gin.Context) {
	cartID, err := h.Cart.RemoveItem(c.Request.Context(), h.Pool, cartActor(c), c.Param("id"))
	if err != nil {
		HandleError(c, err)
		return
	}
	view, err := h.Cart.View(c.Request.Context(), h.Pool, cartID)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

// MergeCart — POST /cart/merge: гостевая корзина → аккаунтная.
func (h *Handlers) MergeCart(c *gin.Context) {
	user, err := CurrentUser(c)
	if err != nil {
		FailWithContract(c, err.(*domain.ContractError))
		return
	}
	var body mergeCartInput
	if !BindJSON(c, &body) {
		return
	}
	cartID, err := h.Cart.Merge(c.Request.Context(), h.Pool, user.ID, body.Token)
	if err != nil {
		HandleError(c, err)
		return
	}
	view, err := h.Cart.View(c.Request.Context(), h.Pool, cartID)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

// ValidatePromo — POST /promo/validate.
func (h *Handlers) ValidatePromo(c *gin.Context) {
	var body struct {
		Code     string  `json:"code" binding:"required"`
		Subtotal float64 `json:"subtotal" binding:"required"`
	}
	if !BindJSON(c, &body) {
		return
	}
	v, err := h.Orders.ValidatePromo(c.Request.Context(), h.Pool, body.Code, body.Subtotal)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

// ShippingMethods — GET /shipping-methods.
func (h *Handlers) ShippingMethods(c *gin.Context) {
	methods, err := h.Orders.ShippingMethods(c.Request.Context(), h.Pool)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": methods})
}

type addressInput struct {
	Line1   string  `json:"line1" binding:"required,max=200"`
	Line2   *string `json:"line2" binding:"omitempty,max=200"`
	City    string  `json:"city" binding:"required,max=100"`
	Zip     string  `json:"zip" binding:"required,max=20"`
	Country string  `json:"country" binding:"required,min=2,max=2"`
}

type orderBody struct {
	ShippingMethodCode string        `json:"shippingMethodCode" binding:"required"`
	PromoCode          *string       `json:"promoCode"`
	ShippingAddress    addressInput  `json:"shippingAddress" binding:"required"`
}

// CreateOrder — POST /orders: Idempotency-Key обязателен (ADR-011); 201 новый, 200 повтор.
func (h *Handlers) CreateOrder(c *gin.Context) {
	user, err := CurrentUser(c)
	if err != nil {
		FailWithContract(c, err.(*domain.ContractError))
		return
	}
	var body orderBody
	if !BindJSON(c, &body) {
		return
	}
	created, err := h.Orders.Create(c.Request.Context(), user.ID, c.GetHeader("Idempotency-Key"),
		application.OrderInput{
			ShippingMethodCode: body.ShippingMethodCode,
			PromoCode:          body.PromoCode,
			ShippingAddress:    application.AddressInput(body.ShippingAddress),
		})
	if err != nil {
		HandleError(c, err)
		return
	}
	status := http.StatusOK
	if created.Created {
		status = http.StatusCreated
	}
	c.JSON(status, created.View)
}

// ListMyOrders — GET /orders.
func (h *Handlers) ListMyOrders(c *gin.Context) {
	user, err := CurrentUser(c)
	if err != nil {
		FailWithContract(c, err.(*domain.ContractError))
		return
	}
	page, ok := QueryInt(c, "page", 1, 1, 1_000_000)
	if !ok {
		return
	}
	perPage, ok := QueryInt(c, "perPage", 20, 1, 100)
	if !ok {
		return
	}
	pageResp, err := h.Orders.ListMine(c.Request.Context(), h.Pool, user.ID, page, perPage)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, pageResp)
}

// GetOrder — GET /orders/{id}: свой либо staff.
func (h *Handlers) GetOrder(c *gin.Context) {
	user, err := CurrentUser(c)
	if err != nil {
		FailWithContract(c, err.(*domain.ContractError))
		return
	}
	view, err := h.Orders.OneFor(c.Request.Context(), h.Pool, user, c.Param("id"))
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

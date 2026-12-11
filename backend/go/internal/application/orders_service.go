package application

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"polyglot-market/backend/go/internal/domain"
	"polyglot-market/backend/go/internal/infrastructure"
)

// OrdersService — заказы: идемпотентный чекаут (ADR-011), промокоды, переходы статусов.
type OrdersService struct {
	orders   infrastructure.OrdersRepository
	carts    infrastructure.CartRepository
	products infrastructure.ProductsRepository
	pool     *infrastructure.PgxPool
	urlBase  string
}

func NewOrdersService(orders infrastructure.OrdersRepository, carts infrastructure.CartRepository,
	products infrastructure.ProductsRepository, pool *infrastructure.PgxPool, urlBase string,
) *OrdersService {
	return &OrdersService{orders: orders, carts: carts, products: products, pool: pool, urlBase: urlBase}
}

// ShippingMethods — активные методы доставки (дешёвые первыми).
func (s *OrdersService) ShippingMethods(ctx context.Context, q infrastructure.Querier) ([]domain.ShippingMethodView, error) {
	methods, err := s.orders.ShippingMethods(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]domain.ShippingMethodView, len(methods))
	for i, m := range methods {
		out[i] = shippingView(m)
	}
	return out, nil
}

// ValidatePromo — POST /promo/validate; причина отказа → 422 unprocessable.
// Неизвестный код → 422 "Promo code not found." (сознательно: spring4 тут падает NPE→500,
// поведение берём от NestJS-интенции — сообщение "Promo code not found." есть в его коде).
func (s *OrdersService) ValidatePromo(ctx context.Context, q infrastructure.Querier, code string, subtotal float64) (domain.PromoValidation, error) {
	promo, err := s.orders.PromoByCode(ctx, q, code)
	if infrastructure.NotFoundRow(err) {
		return domain.PromoValidation{}, domain.Unprocessable("Promo code not found.")
	}
	if err != nil {
		return domain.PromoValidation{}, err
	}
	if reason := promo.RejectionReason(subtotal); reason != nil {
		return domain.PromoValidation{}, domain.Unprocessable(*reason)
	}
	return domain.PromoValidation{Code: promo.Code, Valid: true, Discount: promo.DiscountFor(subtotal)}, nil
}

// OrderInput — тело POST /orders.
type OrderInput struct {
	ShippingMethodCode string
	PromoCode          *string
	ShippingAddress    AddressInput
}

// AddressInput — адрес доставки (line2 опционален).
type AddressInput struct {
	Line1   string  `json:"line1"`
	Line2   *string `json:"line2"`
	City    string  `json:"city"`
	Zip     string  `json:"zip"`
	Country string  `json:"country"`
}

// Created — created=false значит «идемпотентный повтор» (ответ 200, не 201).
type Created struct {
	Created bool
	View    domain.OrderView
}

// Create — оформление: идемпотентно по (key, userId); транзакция с FOR UPDATE на корзину и товары.
func (s *OrdersService) Create(ctx context.Context, userID, idempotencyKey string, in OrderInput) (Created, error) {
	if _, err := uuid.Parse(idempotencyKey); err != nil {
		return Created{}, domain.ValidationErr("The given data was invalid.",
			domain.Details{"Idempotency-Key": {"A valid UUID Idempotency-Key header is required."}})
	}
	tx, err := infrastructure.BeginTx(ctx, s.pool)
	if err != nil {
		return Created{}, err
	}
	defer tx.Rollback(ctx)
	q := infrastructure.Querier(tx)

	if existingID, err := s.orders.IdempotentOrder(ctx, q, idempotencyKey, userID); err == nil {
		existing, err := s.orders.FindOrder(ctx, q, existingID)
		if err != nil {
			return Created{}, err
		}
		view, err := s.toView(ctx, q, existing)
		if err != nil {
			return Created{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return Created{}, err
		}
		return Created{Created: false, View: view}, nil
	} else if !infrastructure.NotFoundRow(err) {
		return Created{}, err
	}

	cart, err := s.carts.LockByUserAndNotConverted(ctx, q, userID)
	if err != nil && !infrastructure.NotFoundRow(err) {
		return Created{}, err
	}
	var cartItems []domain.CartItem
	if err == nil {
		if cartItems, err = s.carts.ItemsByCart(ctx, q, cart.ID); err != nil {
			return Created{}, err
		}
	}
	if err != nil || len(cartItems) == 0 {
		return Created{}, domain.Conflict("Cart is empty.")
	}

	subtotal := 0.0
	productRows := make([]domain.Product, len(cartItems))
	for i, item := range cartItems {
		p, err := s.products.LockByID(ctx, q, item.ProductID)
		if infrastructure.NotFoundRow(err) {
			return Created{}, domain.Conflict("Product is not available for purchase.")
		}
		if err != nil {
			return Created{}, err
		}
		if p.Status != domain.ProductApproved {
			return Created{}, domain.Conflict("Product is not available for purchase.")
		}
		if p.Stock < item.Quantity {
			return Created{}, domain.Conflict("Insufficient stock for " + p.Title + ".")
		}
		subtotal += p.Price * float64(item.Quantity)
		productRows[i] = p
	}
	subtotal = domain.Round2(subtotal)

	promoID := ""
	var promo domain.Promo
	discount := 0.0
	if in.PromoCode != nil && *in.PromoCode != "" {
		promo, err = s.orders.PromoByCode(ctx, q, *in.PromoCode)
		if infrastructure.NotFoundRow(err) {
			return Created{}, domain.Unprocessable("Promo code not found.")
		}
		if err != nil {
			return Created{}, err
		}
		if reason := promo.RejectionReason(subtotal); reason != nil {
			return Created{}, domain.Unprocessable(*reason)
		}
		discount = promo.DiscountFor(subtotal)
		promoID = promo.ID
	}

	method, err := s.orders.ActiveShippingByCode(ctx, q, in.ShippingMethodCode)
	if infrastructure.NotFoundRow(err) {
		return Created{}, domain.Unprocessable("Unknown shipping method.")
	}
	if err != nil {
		return Created{}, err
	}

	total := domain.Round2(subtotal - discount + method.Price)
	order := domain.Order{
		ID:                 uuid.NewString(),
		UserID:             userID,
		Subtotal:           subtotal,
		Discount:           discount,
		ShippingPrice:      method.Price,
		Total:              total,
		ShippingMethodID:   method.ID,
		ShippingAddressRaw: addressJSON(in.ShippingAddress),
	}
	if promoID != "" {
		order.PromoCodeID = &promoID
	}
	if err := s.orders.InsertOrder(ctx, q, order); err != nil {
		return Created{}, err
	}
	for i, item := range cartItems {
		p := productRows[i]
		if err := s.orders.InsertOrderItem(ctx, q, domain.OrderItem{
			ID:        uuid.NewString(),
			OrderID:   order.ID,
			ProductID: p.ID,
			SellerID:  p.SellerID,
			Title:     p.Title,
			Price:     p.Price,
			Quantity:  item.Quantity,
		}); err != nil {
			return Created{}, err
		}
		if err := s.products.DecrementStock(ctx, q, p.ID, item.Quantity); err != nil {
			return Created{}, err
		}
	}
	if promoID != "" {
		if err := s.orders.IncrementPromoUsed(ctx, q, promoID); err != nil {
			return Created{}, err
		}
	}
	// корзина после оформления пуста: позиции списаны в заказ
	if err := s.carts.DeleteItemsOfCart(ctx, q, cart.ID); err != nil {
		return Created{}, err
	}
	if err := s.carts.SetConverted(ctx, q, cart.ID, true); err != nil {
		return Created{}, err
	}
	if err := s.orders.InsertIdempotency(ctx, q, idempotencyKey, userID, order.ID); err != nil {
		return Created{}, err
	}

	fresh, err := s.orders.FindOrder(ctx, q, order.ID)
	if err != nil {
		return Created{}, err
	}
	view, err := s.toView(ctx, q, fresh)
	if err != nil {
		return Created{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Created{}, err
	}
	return Created{Created: true, View: view}, nil
}

func (s *OrdersService) ListMine(ctx context.Context, q infrastructure.Querier, userID string, page, perPage int) (domain.PageResponse[domain.OrderView], error) {
	rows, total, err := s.orders.OrdersByUser(ctx, q, userID, perPage, (page-1)*perPage)
	if err != nil {
		return domain.PageResponse[domain.OrderView]{}, err
	}
	return s.viewsPage(ctx, q, rows, total, page, perPage)
}

// OneFor — свой заказ либо staff (moderator/admin); иначе 403 "Forbidden.".
func (s *OrdersService) OneFor(ctx context.Context, q infrastructure.Querier, requester domain.User, id string) (domain.OrderView, error) {
	uuid, err := domain.ParseUuid(id)
	if err != nil {
		return domain.OrderView{}, err
	}
	order, err := s.orders.FindOrder(ctx, q, uuid)
	if infrastructure.NotFoundRow(err) {
		return domain.OrderView{}, domain.NotFound("Order not found.")
	}
	if err != nil {
		return domain.OrderView{}, err
	}
	if order.UserID != requester.ID && !requester.IsStaff() {
		return domain.OrderView{}, domain.Forbidden("Forbidden.")
	}
	return s.toView(ctx, q, order)
}

// AllForAdmin — страница всех заказов (опционально по статусу).
func (s *OrdersService) AllForAdmin(ctx context.Context, q infrastructure.Querier, page, perPage int, status *string) (domain.PageResponse[domain.OrderView], error) {
	rows, total, err := s.orders.OrdersPage(ctx, q, perPage, (page-1)*perPage, status)
	if err != nil {
		return domain.PageResponse[domain.OrderView]{}, err
	}
	return s.viewsPage(ctx, q, rows, total, page, perPage)
}

// ChangeStatus — переход по карте TRANSITIONS; невалидный → 409.
func (s *OrdersService) ChangeStatus(ctx context.Context, q infrastructure.Querier, id, status string) (domain.OrderView, error) {
	uuid, err := domain.ParseUuid(id)
	if err != nil {
		return domain.OrderView{}, err
	}
	order, err := s.orders.FindOrder(ctx, q, uuid)
	if infrastructure.NotFoundRow(err) {
		return domain.OrderView{}, domain.NotFound("Order not found.")
	}
	if err != nil {
		return domain.OrderView{}, err
	}
	if !domain.CanTransition(order.Status, status) {
		return domain.OrderView{}, domain.Conflict("Invalid transition " + order.Status + " → " + status + ".")
	}
	if err := s.orders.UpdateStatus(ctx, q, order.ID, status); err != nil {
		return domain.OrderView{}, err
	}
	fresh, err := s.orders.FindOrder(ctx, q, order.ID)
	if err != nil {
		return domain.OrderView{}, err
	}
	return s.toView(ctx, q, fresh)
}

// ---------- сериализация ----------

func (s *OrdersService) toView(ctx context.Context, q infrastructure.Querier, o domain.Order) (domain.OrderView, error) {
	items, err := s.orders.ItemsByOrder(ctx, q, o.ID)
	if err != nil {
		return domain.OrderView{}, err
	}
	method, err := s.orders.ShippingByID(ctx, q, o.ShippingMethodID)
	if err != nil {
		return domain.OrderView{}, err
	}
	promoCode := (*string)(nil)
	if o.PromoCodeID != nil {
		promo, err := s.orders.PromoByID(ctx, q, *o.PromoCodeID)
		if err != nil && !infrastructure.NotFoundRow(err) {
			return domain.OrderView{}, err
		}
		if err == nil {
			promoCode = &promo.Code
		}
	}
	var address map[string]any
	if err := json.Unmarshal([]byte(o.ShippingAddressRaw), &address); err != nil {
		return domain.OrderView{}, err
	}
	itemViews := make([]domain.OrderItemView, len(items))
	for i, it := range items {
		itemViews[i] = domain.OrderItemView{ID: it.ID, ProductID: it.ProductID, Title: it.Title, Price: it.Price, Quantity: it.Quantity}
	}
	return domain.OrderView{
		ID: o.ID, UserID: o.UserID, Status: o.Status,
		Subtotal: o.Subtotal, Discount: o.Discount, ShippingPrice: o.ShippingPrice, Total: o.Total,
		PromoCode: promoCode, ShippingMethod: shippingView(method),
		ShippingAddress: address, Items: itemViews,
		CreatedAt: o.CreatedAt, UpdatedAt: o.UpdatedAt,
	}, nil
}

func (s *OrdersService) viewsPage(ctx context.Context, q infrastructure.Querier,
	rows []domain.Order, total, page, perPage int,
) (domain.PageResponse[domain.OrderView], error) {
	data := make([]domain.OrderView, len(rows))
	for i, o := range rows {
		v, err := s.toView(ctx, q, o)
		if err != nil {
			return domain.PageResponse[domain.OrderView]{}, err
		}
		data[i] = v
	}
	return domain.PageResponse[domain.OrderView]{Data: data, Meta: domain.MetaOf(total, page, perPage)}, nil
}

func shippingView(m domain.ShippingMethod) domain.ShippingMethodView {
	return domain.ShippingMethodView{Code: m.Code, Name: m.Name, Price: m.Price, EtaDays: m.EtaDays}
}

func addressJSON(a AddressInput) string {
	m := map[string]any{"line1": a.Line1, "city": a.City, "zip": a.Zip, "country": a.Country}
	if a.Line2 != nil {
		m["line2"] = *a.Line2
	}
	b, _ := json.Marshal(m)
	return string(b)
}

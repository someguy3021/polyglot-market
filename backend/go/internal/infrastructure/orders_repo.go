package infrastructure

import (
	"context"
	"fmt"

	"polyglot-market/backend/go/internal/domain"
)

// OrdersRepository — SQL-доступ к orders/order_items/idempotency_keys/promo_codes/shipping_methods.
type OrdersRepository struct{}

func NewOrdersRepository() OrdersRepository { return OrdersRepository{} }

const orderColumns = `id, user_id, status::text, subtotal::float8, discount::float8,
	shipping_price::float8, total::float8, promo_code_id, shipping_method_id, shipping_address, created_at, updated_at`

func scanOrder(row pgxRow) (domain.Order, error) {
	var o domain.Order
	err := row.Scan(&o.ID, &o.UserID, &o.Status, &o.Subtotal, &o.Discount, &o.ShippingPrice, &o.Total,
		&o.PromoCodeID, &o.ShippingMethodID, &o.ShippingAddressRaw, &o.CreatedAt, &o.UpdatedAt)
	return o, err
}

func scanOrderItem(row pgxRow) (domain.OrderItem, error) {
	var i domain.OrderItem
	err := row.Scan(&i.ID, &i.OrderID, &i.ProductID, &i.SellerID, &i.Title, &i.Price, &i.Quantity)
	return i, err
}

func scanShipping(row pgxRow) (domain.ShippingMethod, error) {
	var m domain.ShippingMethod
	err := row.Scan(&m.ID, &m.Code, &m.Name, &m.Price, &m.EtaDays)
	return m, err
}

func scanPromo(row pgxRow) (domain.Promo, error) {
	var p domain.Promo
	err := row.Scan(&p.ID, &p.Code, &p.Type, &p.Value, &p.MinSubtotal, &p.MaxUses, &p.UsedCount, &p.ExpiresAt, &p.Active)
	return p, err
}

// ---------- справочники ----------

func (OrdersRepository) ShippingMethods(ctx context.Context, q Querier) ([]domain.ShippingMethod, error) {
	rows, err := q.Query(ctx, `SELECT id, code, name, price::float8, eta_days FROM shipping_methods WHERE active = true ORDER BY price ASC`)
	if err != nil {
		return nil, err
	}
	return scanList(rows, scanShipping)
}

func (OrdersRepository) ActiveShippingByCode(ctx context.Context, q Querier, code string) (domain.ShippingMethod, error) {
	return scanShipping(q.QueryRow(ctx,
		`SELECT id, code, name, price::float8, eta_days FROM shipping_methods WHERE code = $1 AND active = true`, code))
}

func (OrdersRepository) ShippingByID(ctx context.Context, q Querier, id string) (domain.ShippingMethod, error) {
	return scanShipping(q.QueryRow(ctx,
		`SELECT id, code, name, price::float8, eta_days FROM shipping_methods WHERE id = $1::uuid`, id))
}

func (OrdersRepository) PromoByCode(ctx context.Context, q Querier, code string) (domain.Promo, error) {
	return scanPromo(q.QueryRow(ctx, `SELECT id, code, type::text, value::float8, min_subtotal::float8,
		max_uses, used_count, expires_at, active FROM promo_codes WHERE code = $1`, code))
}

func (OrdersRepository) PromoByID(ctx context.Context, q Querier, id string) (domain.Promo, error) {
	return scanPromo(q.QueryRow(ctx, `SELECT id, code, type::text, value::float8, min_subtotal::float8,
		max_uses, used_count, expires_at, active FROM promo_codes WHERE id = $1::uuid`, id))
}

func (OrdersRepository) PromoCodes(ctx context.Context, q Querier) ([]domain.Promo, error) {
	rows, err := q.Query(ctx, `SELECT id, code, type::text, value::float8, min_subtotal::float8,
		max_uses, used_count, expires_at, active FROM promo_codes ORDER BY code ASC`)
	if err != nil {
		return nil, err
	}
	return scanList(rows, scanPromo)
}

func (OrdersRepository) IncrementPromoUsed(ctx context.Context, q Querier, promoID string) error {
	_, err := q.Exec(ctx, `UPDATE promo_codes SET used_count = used_count + 1 WHERE id = $1::uuid`, promoID)
	return err
}

func (OrdersRepository) InsertPromo(ctx context.Context, q Querier, p domain.Promo) error {
	_, err := q.Exec(ctx, `INSERT INTO promo_codes (id, code, type, value, min_subtotal, max_uses, used_count, expires_at, active)
		VALUES ($1::uuid, $2, $3::promo_type, $4, $5, $6, $7, $8, $9)`,
		p.ID, p.Code, p.Type, p.Value, p.MinSubtotal, p.MaxUses, p.UsedCount, p.ExpiresAt, p.Active)
	return err
}

// ---------- заказы ----------

func (OrdersRepository) InsertOrder(ctx context.Context, q Querier, o domain.Order) error {
	_, err := q.Exec(ctx, `INSERT INTO orders (id, user_id, status, subtotal, discount, shipping_price, total,
			promo_code_id, shipping_method_id, shipping_address)
		VALUES ($1::uuid, $2::uuid, 'new', $3, $4, $5, $6, $7::uuid, $8::uuid, $9::jsonb)`,
		o.ID, o.UserID, o.Subtotal, o.Discount, o.ShippingPrice, o.Total, o.PromoCodeID, o.ShippingMethodID, o.ShippingAddressRaw)
	return err
}

func (OrdersRepository) InsertOrderItem(ctx context.Context, q Querier, i domain.OrderItem) error {
	_, err := q.Exec(ctx, `INSERT INTO order_items (id, order_id, product_id, seller_id, title, price, quantity)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, $6, $7)`,
		i.ID, i.OrderID, i.ProductID, i.SellerID, i.Title, i.Price, i.Quantity)
	return err
}

func (OrdersRepository) InsertIdempotency(ctx context.Context, q Querier, key, userID, orderID string) error {
	_, err := q.Exec(ctx, `INSERT INTO idempotency_keys (key, user_id, order_id) VALUES ($1::uuid, $2::uuid, $3::uuid)`,
		key, userID, orderID)
	return err
}

// IdempotentOrder — заказ, уже оформленный с этим ключом этим пользователем.
func (OrdersRepository) IdempotentOrder(ctx context.Context, q Querier, key, userID string) (string, error) {
	var orderID string
	err := q.QueryRow(ctx, `SELECT order_id FROM idempotency_keys WHERE key = $1::uuid AND user_id = $2::uuid`,
		key, userID).Scan(&orderID)
	return orderID, err
}

func (OrdersRepository) FindOrder(ctx context.Context, q Querier, id string) (domain.Order, error) {
	return scanOrder(q.QueryRow(ctx, `SELECT `+orderColumns+` FROM orders WHERE id = $1::uuid`, id))
}

func (OrdersRepository) OrdersByUser(ctx context.Context, q Querier, userID string, limit, offset int) ([]domain.Order, int, error) {
	rows, err := q.Query(ctx, `SELECT `+orderColumns+` FROM orders WHERE user_id = $1::uuid
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	out, err := collectOrders(rows)
	if err != nil {
		return nil, 0, err
	}
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM orders WHERE user_id = $1::uuid`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (OrdersRepository) OrdersPage(ctx context.Context, q Querier, limit, offset int, status *string) ([]domain.Order, int, error) {
	var sql string
	args := []any{}
	if status != nil {
		sql = `SELECT ` + orderColumns + ` FROM orders WHERE status = $1::order_status ORDER BY created_at DESC LIMIT $2 OFFSET $3`
		args = append(args, *status, limit, offset)
	} else {
		sql = `SELECT ` + orderColumns + ` FROM orders ORDER BY created_at DESC LIMIT $1 OFFSET $2`
		args = append(args, limit, offset)
	}
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	out, err := collectOrders(rows)
	if err != nil {
		return nil, 0, err
	}
	var total int
	var csql string
	cargs := []any{}
	if status != nil {
		csql = `SELECT count(*) FROM orders WHERE status = $1::order_status`
		cargs = append(cargs, *status)
	} else {
		csql = `SELECT count(*) FROM orders`
	}
	if err := q.QueryRow(ctx, csql, cargs...).Scan(&total); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (OrdersRepository) UpdateStatus(ctx context.Context, q Querier, id, status string) error {
	_, err := q.Exec(ctx, `UPDATE orders SET status = $1::order_status, updated_at = now() WHERE id = $2::uuid`, status, id)
	return err
}

func (OrdersRepository) ItemsByOrder(ctx context.Context, q Querier, orderID string) ([]domain.OrderItem, error) {
	// в order_items нет created_at — порядок вставки детерминируем id
	rows, err := q.Query(ctx, `SELECT id, order_id, product_id, seller_id, title, price::float8, quantity
		FROM order_items WHERE order_id = $1::uuid ORDER BY id ASC`, orderID)
	if err != nil {
		return nil, err
	}
	return scanList(rows, scanOrderItem)
}

// OrderItemsBySeller — продажи продавца: позиции чужих заказов по своим товарам.
func (OrdersRepository) OrderItemsBySeller(ctx context.Context, q Querier, sellerID string, limit, offset int) ([]domain.OrderItem, int, error) {
	rows, err := q.Query(ctx, `SELECT id, order_id, product_id, seller_id, title, price::float8, quantity
		FROM order_items WHERE seller_id = $1::uuid ORDER BY id ASC LIMIT $2 OFFSET $3`, sellerID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	items, err := scanList(rows, scanOrderItem)
	if err != nil {
		return nil, 0, err
	}
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM order_items WHERE seller_id = $1::uuid`, sellerID).Scan(&total); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

var _ = fmt.Sprintf

// ---------- утилиты сканирования ----------

func collectOrders(rows pgxRows) ([]domain.Order, error) {
	defer rows.Close()
	out := []domain.Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// pgxRows — минимальный интерфейс Query-результата.
type pgxRows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
	Close()
}

func scanList[T any](rows pgxRows, scan func(pgxRow) (T, error)) ([]T, error) {
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

package infrastructure

import (
	"context"

	"polyglot-market/backend/go/internal/domain"
)

// CartRepository — SQL-доступ к carts/cart_items общей схемы.
type CartRepository struct{}

func NewCartRepository() CartRepository { return CartRepository{} }

func scanCart(row pgxRow) (domain.Cart, error) {
	var c domain.Cart
	err := row.Scan(&c.ID, &c.UserID, &c.Token, &c.Converted)
	return c, err
}

func scanCartItem(row pgxRow) (domain.CartItem, error) {
	var i domain.CartItem
	err := row.Scan(&i.ID, &i.CartID, &i.ProductID, &i.Quantity)
	return i, err
}

func (CartRepository) FindByID(ctx context.Context, q Querier, id string) (domain.Cart, error) {
	return scanCart(q.QueryRow(ctx, `SELECT id, user_id, token, converted FROM carts WHERE id = $1::uuid`, id))
}

func (CartRepository) FindByUserID(ctx context.Context, q Querier, userID string) (domain.Cart, error) {
	return scanCart(q.QueryRow(ctx, `SELECT id, user_id, token, converted FROM carts WHERE user_id = $1::uuid`, userID))
}

func (CartRepository) FindByToken(ctx context.Context, q Querier, token string) (domain.Cart, error) {
	return scanCart(q.QueryRow(ctx, `SELECT id, user_id, token, converted FROM carts WHERE token = $1::uuid`, token))
}

// LockByUserAndNotConverted — блокирующее чтение корзины для чекаута (FOR UPDATE).
func (CartRepository) LockByUserAndNotConverted(ctx context.Context, q Querier, userID string) (domain.Cart, error) {
	return scanCart(q.QueryRow(ctx,
		`SELECT id, user_id, token, converted FROM carts WHERE user_id = $1::uuid AND converted = false FOR UPDATE`, userID))
}

// Insert — token обязателен по схеме (NOT NULL UNIQUE); для аккаунтных корзин он не публикуется.
func (CartRepository) Insert(ctx context.Context, q Querier, id string, userID *string, token string) error {
	_, err := q.Exec(ctx, `INSERT INTO carts (id, user_id, token, converted) VALUES ($1::uuid, $2::uuid, $3::uuid, false)`,
		id, userID, token)
	return err
}

func (CartRepository) SetConverted(ctx context.Context, q Querier, id string, converted bool) error {
	_, err := q.Exec(ctx, `UPDATE carts SET converted = $1, updated_at = now() WHERE id = $2::uuid`, converted, id)
	return err
}

func (CartRepository) FindItem(ctx context.Context, q Querier, cartID, itemID string) (domain.CartItem, error) {
	return scanCartItem(q.QueryRow(ctx,
		`SELECT id, cart_id, product_id, quantity FROM cart_items WHERE id = $1::uuid AND cart_id = $2::uuid`, itemID, cartID))
}

func (CartRepository) FindItemByProduct(ctx context.Context, q Querier, cartID, productID string) (domain.CartItem, error) {
	return scanCartItem(q.QueryRow(ctx,
		`SELECT id, cart_id, product_id, quantity FROM cart_items WHERE cart_id = $1::uuid AND product_id = $2::uuid`,
		cartID, productID))
}

func (CartRepository) ItemsByCart(ctx context.Context, q Querier, cartID string) ([]domain.CartItem, error) {
	rows, err := q.Query(ctx,
		`SELECT id, cart_id, product_id, quantity FROM cart_items WHERE cart_id = $1::uuid ORDER BY created_at ASC`, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.CartItem{}
	for rows.Next() {
		i, err := scanCartItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func (CartRepository) InsertItem(ctx context.Context, q Querier, id, cartID, productID string, quantity int) error {
	_, err := q.Exec(ctx, `INSERT INTO cart_items (id, cart_id, product_id, quantity) VALUES ($1::uuid, $2::uuid, $3::uuid, $4)`,
		id, cartID, productID, quantity)
	return err
}

func (CartRepository) UpdateItemQuantity(ctx context.Context, q Querier, id string, quantity int) error {
	_, err := q.Exec(ctx, `UPDATE cart_items SET quantity = $1 WHERE id = $2::uuid`, quantity, id)
	return err
}

func (CartRepository) DeleteItem(ctx context.Context, q Querier, id string) error {
	_, err := q.Exec(ctx, `DELETE FROM cart_items WHERE id = $1::uuid`, id)
	return err
}

func (CartRepository) DeleteItemsOfCart(ctx context.Context, q Querier, cartID string) error {
	_, err := q.Exec(ctx, `DELETE FROM cart_items WHERE cart_id = $1::uuid`, cartID)
	return err
}

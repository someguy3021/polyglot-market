package infrastructure

import (
	"context"
	"fmt"

	"polyglot-market/backend/go/internal/domain"
)

// ProductsRepository — единый SQL-репозиторий товаров и картинок для каталога,
// корзины, заказов, кабинета продавца, модерации и админки (одна общая схема, ADR-002).
type ProductsRepository struct{}

func NewProductsRepository() ProductsRepository { return ProductsRepository{} }

const productColumns = `id, seller_id, category_id, title, slug, description,
	price::float8, stock, status::text, rejection_reason, created_at, updated_at`

func scanProduct(row pgxRow) (domain.Product, error) {
	var p domain.Product
	err := row.Scan(&p.ID, &p.SellerID, &p.CategoryID, &p.Title, &p.Slug, &p.Description,
		&p.Price, &p.Stock, &p.Status, &p.RejectionReason, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

// RawImage — картинка с сырыми ключами S3 (URL строит сервис от PublicURLBase).
type RawImage struct {
	ID        string
	ProductID string
	Key       string
	ThumbKey  *string
	IsPrimary bool
}

func scanRawImage(row pgxRow) (RawImage, error) {
	var im RawImage
	err := row.Scan(&im.ID, &im.ProductID, &im.Key, &im.ThumbKey, &im.IsPrimary)
	return im, err
}

// Relations — связи товара для сериализации.
type Relations struct {
	Category domain.CategoryView
	Seller   domain.SellerBrief
	Images   []RawImage
}

// CatalogPage — только approved-товары: фильтры category/seller/q/price + сортировка.
func (ProductsRepository) CatalogPage(ctx context.Context, q Querier,
	limit, offset int, category, seller, search *string, priceMin, priceMax *float64, sort string,
) ([]domain.Product, int, error) {
	where := " WHERE p.status = 'approved'"
	args := []any{}
	add := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
	if category != nil {
		where += " AND p.category_id IN (SELECT id FROM categories WHERE slug = " + add(*category) + ")"
	}
	if seller != nil {
		where += " AND p.seller_id IN (SELECT user_id FROM seller_profiles WHERE shop_name = " + add(*seller) + ")"
	}
	if search != nil {
		where += " AND p.title ILIKE " + add("%" + *search + "%")
	}
	if priceMin != nil {
		where += " AND p.price >= " + add(*priceMin)
	}
	if priceMax != nil {
		where += " AND p.price <= " + add(*priceMax)
	}
	var order string
	switch sort {
	case "oldest":
		order = " ORDER BY p.created_at ASC"
	case "price_asc":
		order = " ORDER BY p.price ASC"
	case "price_desc":
		order = " ORDER BY p.price DESC"
	default:
		order = " ORDER BY p.created_at DESC" // newest
	}
	rows, err := q.Query(ctx, "SELECT "+productColumns+" FROM products p"+where+order+
		fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2), append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	total, err := countProducts(ctx, q, where, args)
	return out, total, err
}

func countProducts(ctx context.Context, q Querier, where string, args []any) (int, error) {
	var n int
	if err := q.QueryRow(ctx, "SELECT count(*) FROM products p"+where, args...).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

func (ProductsRepository) FindApprovedByID(ctx context.Context, q Querier, id string) (domain.Product, error) {
	p, err := scanProduct(q.QueryRow(ctx,
		`SELECT `+productColumns+` FROM products WHERE id = $1::uuid AND status = 'approved'`, id))
	return p, err
}

func (ProductsRepository) FindByID(ctx context.Context, q Querier, id string) (domain.Product, error) {
	p, err := scanProduct(q.QueryRow(ctx, `SELECT `+productColumns+` FROM products WHERE id = $1::uuid`, id))
	return p, err
}

func (ProductsRepository) FindByIDs(ctx context.Context, q Querier, ids []string) ([]domain.Product, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := q.Query(ctx,
		`SELECT `+productColumns+` FROM products WHERE id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// LockByID — блокирующее чтение для чекаута (FOR UPDATE, паритет pessimistic_write).
func (ProductsRepository) LockByID(ctx context.Context, q Querier, id string) (domain.Product, error) {
	p, err := scanProduct(q.QueryRow(ctx,
		`SELECT `+productColumns+` FROM products WHERE id = $1::uuid FOR UPDATE`, id))
	return p, err
}

// PageBySeller — кабинет продавца: свои товары в любом статусе.
func (ProductsRepository) PageBySeller(ctx context.Context, q Querier, sellerID string, limit, offset int) ([]domain.Product, int, error) {
	rows, err := q.Query(ctx, `SELECT `+productColumns+` FROM products WHERE seller_id = $1::uuid
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, sellerID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM products WHERE seller_id = $1::uuid`, sellerID).Scan(&total); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (ProductsRepository) SlugExists(ctx context.Context, q Querier, slug string) (bool, error) {
	var n int
	err := q.QueryRow(ctx, `SELECT count(*) FROM products WHERE slug = $1`, slug).Scan(&n)
	return n > 0, err
}

func (ProductsRepository) Insert(ctx context.Context, q Querier, p domain.Product) error {
	_, err := q.Exec(ctx, `INSERT INTO products (id, seller_id, category_id, title, slug, description, price, stock, status)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7, $8, $9::product_status)`,
		p.ID, p.SellerID, p.CategoryID, p.Title, p.Slug, p.Description, p.Price, p.Stock, p.Status)
	return err
}

// UpdateBySeller — правка продавца: одобренный товар возвращается в draft (контракт).
func (ProductsRepository) UpdateBySeller(ctx context.Context, q Querier, p domain.Product) error {
	_, err := q.Exec(ctx, `UPDATE products
		SET title = $1, description = $2, price = $3, stock = $4, category_id = $5::uuid,
		    status = CASE WHEN status = 'approved' THEN 'draft' ELSE status END, updated_at = now()
		WHERE id = $6::uuid`,
		p.Title, p.Description, p.Price, p.Stock, p.CategoryID, p.ID)
	return err
}

func (ProductsRepository) SetStatus(ctx context.Context, q Querier, id, status string, rejectionReason *string) error {
	_, err := q.Exec(ctx,
		`UPDATE products SET status = $1::product_status, rejection_reason = $2, updated_at = now() WHERE id = $3::uuid`,
		status, rejectionReason, id)
	return err
}

// PagePending — очередь модерации: pending_moderation, старые первыми.
func (ProductsRepository) PagePending(ctx context.Context, q Querier, limit, offset int) ([]domain.Product, int, error) {
	rows, err := q.Query(ctx, `SELECT `+productColumns+` FROM products WHERE status = 'pending_moderation'
		ORDER BY created_at ASC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM products WHERE status = 'pending_moderation'`).Scan(&total); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (ProductsRepository) DecrementStock(ctx context.Context, q Querier, id string, quantity int) error {
	_, err := q.Exec(ctx, `UPDATE products SET stock = stock - $1, updated_at = now() WHERE id = $2::uuid`, quantity, id)
	return err
}

func (ProductsRepository) Delete(ctx context.Context, q Querier, id string) error {
	_, err := q.Exec(ctx, `DELETE FROM products WHERE id = $1::uuid`, id)
	return err
}

// RelationsFor — категории, продавцы и картинки для страницы товаров.
func (ProductsRepository) RelationsFor(ctx context.Context, q Querier, products []domain.Product) (map[string]Relations, error) {
	out := map[string]Relations{}
	if len(products) == 0 {
		return out, nil
	}
	categoryIDs := distinctOf(products, func(p domain.Product) string { return p.CategoryID })
	sellerIDs := distinctOf(products, func(p domain.Product) string { return p.SellerID })
	productIDs := make([]string, len(products))
	for i, p := range products {
		productIDs[i] = p.ID
	}

	cats := map[string]domain.CategoryView{}
	{
		rows, err := q.Query(ctx, `SELECT id, slug, name, parent_id FROM categories WHERE id = ANY($1::uuid[])`, categoryIDs)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var c domain.CategoryView
			if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.ParentID); err != nil {
				return nil, err
			}
			cats[c.ID] = c
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	sellers := map[string]domain.SellerBrief{}
	{
		rows, err := q.Query(ctx, `SELECT u.id, COALESCE(sp.shop_name, u.name) AS shop_name
			FROM users u LEFT JOIN seller_profiles sp ON sp.user_id = u.id WHERE u.id = ANY($1::uuid[])`, sellerIDs)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var s domain.SellerBrief
			if err := rows.Scan(&s.ID, &s.ShopName); err != nil {
				return nil, err
			}
			sellers[s.ID] = s
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	images := map[string][]RawImage{}
	{
		rows, err := q.Query(ctx, `SELECT id, product_id, key, thumb_key, is_primary
			FROM product_images WHERE product_id = ANY($1::uuid[]) ORDER BY sort ASC`, productIDs)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			im, err := scanRawImage(rows)
			if err != nil {
				return nil, err
			}
			images[im.ProductID] = append(images[im.ProductID], im)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	for _, p := range products {
		cat, ok := cats[p.CategoryID]
		sel, ok2 := sellers[p.SellerID]
		if !ok || !ok2 {
			return nil, fmt.Errorf("product %s has broken relations", p.ID)
		}
		out[p.ID] = Relations{Category: cat, Seller: sel, Images: images[p.ID]}
	}
	return out, nil
}

func distinctOf(products []domain.Product, get func(domain.Product) string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, p := range products {
		v := get(p)
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// ---------- картинки ----------

func (ProductsRepository) ImagesByProduct(ctx context.Context, q Querier, productID string) ([]RawImage, error) {
	rows, err := q.Query(ctx, `SELECT id, product_id, key, thumb_key, is_primary
		FROM product_images WHERE product_id = $1::uuid ORDER BY sort ASC`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RawImage{}
	for rows.Next() {
		im, err := scanRawImage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, im)
	}
	return out, rows.Err()
}

func (ProductsRepository) ImagesByProducts(ctx context.Context, q Querier, productIDs []string) ([]RawImage, error) {
	if len(productIDs) == 0 {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT id, product_id, key, thumb_key, is_primary
		FROM product_images WHERE product_id = ANY($1::uuid[]) ORDER BY sort ASC`, productIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RawImage{}
	for rows.Next() {
		im, err := scanRawImage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, im)
	}
	return out, rows.Err()
}

func (ProductsRepository) CountImages(ctx context.Context, q Querier, productID string) (int, error) {
	var n int
	err := q.QueryRow(ctx, `SELECT count(*) FROM product_images WHERE product_id = $1::uuid`, productID).Scan(&n)
	return n, err
}

func (ProductsRepository) InsertImage(ctx context.Context, q Querier,
	id, productID, key string, thumbKey *string, isPrimary bool, sort int,
) error {
	_, err := q.Exec(ctx, `INSERT INTO product_images (id, product_id, key, thumb_key, is_primary, sort)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6)`, id, productID, key, thumbKey, isPrimary, sort)
	return err
}

func (ProductsRepository) FindImage(ctx context.Context, q Querier, imageID, productID string) (RawImage, error) {
	im, err := scanRawImage(q.QueryRow(ctx,
		`SELECT id, product_id, key, thumb_key, is_primary FROM product_images WHERE id = $1::uuid AND product_id = $2::uuid`,
		imageID, productID))
	return im, err
}

func (ProductsRepository) DeleteImage(ctx context.Context, q Querier, imageID string) error {
	_, err := q.Exec(ctx, `DELETE FROM product_images WHERE id = $1::uuid`, imageID)
	return err
}

// ---------- категории ----------

func (ProductsRepository) Categories(ctx context.Context, q Querier) ([]domain.CategoryView, error) {
	rows, err := q.Query(ctx, `SELECT id, slug, name, parent_id FROM categories ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.CategoryView{}
	for rows.Next() {
		var c domain.CategoryView
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.ParentID); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (ProductsRepository) CategoryExists(ctx context.Context, q Querier, id string) (bool, error) {
	var n int
	err := q.QueryRow(ctx, `SELECT count(*) FROM categories WHERE id = $1::uuid`, id).Scan(&n)
	return n > 0, err
}

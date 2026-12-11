package application

import (
	"context"

	"github.com/google/uuid"

	"polyglot-market/backend/go/internal/domain"
	"polyglot-market/backend/go/internal/infrastructure"
)

// CartService — корзина: гостевая по X-Cart-Token, аккаунтная по user_id
// (паритет NestJS cart.service / spring4 CartService).
type CartService struct {
	carts    infrastructure.CartRepository
	products infrastructure.ProductsRepository
	urlBase  string
}

func NewCartService(carts infrastructure.CartRepository, products infrastructure.ProductsRepository, urlBase string) *CartService {
	return &CartService{carts: carts, products: products, urlBase: urlBase}
}

// Actor — кто действует с корзиной: пользователь или гость с токеном.
type Actor struct {
	UserID    *string
	CartToken string
}

// Resolve — гостевая (по X-Cart-Token) или аккаунтная корзина; новому гостю — новый токен.
// Схема: unique(user_id) — одна корзина на пользователя; после заказа переиспользуем строку,
// сбрасывая converted (паритет Laravel firstOrCreate).
func (s *CartService) Resolve(ctx context.Context, q infrastructure.Querier, a Actor) (domain.Cart, string, error) {
	if a.UserID != nil {
		existing, err := s.carts.FindByUserID(ctx, q, *a.UserID)
		switch {
		case err == nil:
			if existing.Converted {
				if err := s.carts.SetConverted(ctx, q, existing.ID, false); err != nil {
					return domain.Cart{}, "", err
				}
				existing.Converted = false
			}
			return existing, "", nil
		case infrastructure.NotFoundRow(err):
			// токен обязателен по схеме, но для аккаунтной корзины никогда не отдаётся
			created := domain.Cart{ID: uuid.NewString(), UserID: a.UserID, Token: uuid.NewString()}
			return created, "", s.carts.Insert(ctx, q, created.ID, created.UserID, created.Token)
		default:
			return domain.Cart{}, "", err
		}
	}
	if a.CartToken != "" {
		guest, err := s.carts.FindByToken(ctx, q, a.CartToken)
		if err == nil && guest.UserID == nil {
			if guest.Converted {
				if err := s.carts.SetConverted(ctx, q, guest.ID, false); err != nil {
					return domain.Cart{}, "", err
				}
				guest.Converted = false
			}
			return guest, "", nil
		}
		if err != nil && !infrastructure.NotFoundRow(err) {
			return domain.Cart{}, "", err
		}
	}
	token := uuid.NewString()
	created := domain.Cart{ID: uuid.NewString(), Token: token}
	return created, token, s.carts.Insert(ctx, q, created.ID, nil, token)
}

// View — форма корзины контракта: позиции с товарами, картинки и subtotal.
func (s *CartService) View(ctx context.Context, q infrastructure.Querier, cartID string) (domain.CartView, error) {
	items, err := s.carts.ItemsByCart(ctx, q, cartID)
	if err != nil {
		return domain.CartView{}, err
	}
	productIDs := make([]string, 0, len(items))
	seen := map[string]bool{}
	for _, i := range items {
		if !seen[i.ProductID] {
			seen[i.ProductID] = true
			productIDs = append(productIDs, i.ProductID)
		}
	}
	prods, err := s.products.FindByIDs(ctx, q, productIDs)
	if err != nil {
		return domain.CartView{}, err
	}
	prodByID := map[string]domain.Product{}
	for _, p := range prods {
		prodByID[p.ID] = p
	}
	rawImages, err := s.products.ImagesByProducts(ctx, q, productIDs)
	if err != nil {
		return domain.CartView{}, err
	}
	imagesByProduct := map[string][]domain.ImageView{}
	for _, im := range rawImages {
		v := domain.ImageView{ID: im.ID, URL: s.urlBase + "/" + im.Key, IsPrimary: im.IsPrimary}
		if im.ThumbKey != nil {
			thumb := s.urlBase + "/" + *im.ThumbKey
			v.ThumbURL = &thumb
		}
		imagesByProduct[im.ProductID] = append(imagesByProduct[im.ProductID], v)
	}

	subtotal := 0.0
	views := make([]domain.CartItemView, len(items))
	for i, item := range items {
		p, ok := prodByID[item.ProductID]
		if !ok {
			return domain.CartView{}, &brokenRelationError{itemID: item.ID}
		}
		lineTotal := domain.Round2(p.Price * float64(item.Quantity))
		prodImages := imagesByProduct[p.ID]
		if prodImages == nil {
			prodImages = []domain.ImageView{}
		}
		views[i] = domain.CartItemView{
			ID:       item.ID,
			Quantity: item.Quantity,
			Product: domain.CartProductView{
				ID:     p.ID,
				Title:  p.Title,
				Price:  p.Price,
				Images: prodImages,
			},
			LineTotal: lineTotal,
		}
		subtotal += lineTotal
	}
	return domain.CartView{ID: cartID, Items: views, Subtotal: domain.Round2(subtotal)}, nil
}

// Added — результат добавления позиции: id корзины и (для нового гостя) созданный токен.
type Added struct {
	CartID       string
	CreatedToken string
}

// AddItem — товар должен существовать (404), быть approved и в наличии (409).
func (s *CartService) AddItem(ctx context.Context, q infrastructure.Querier, a Actor, productID string, quantity int) (Added, error) {
	cart, createdToken, err := s.Resolve(ctx, q, a)
	if err != nil {
		return Added{}, err
	}
	p, err := s.products.FindByID(ctx, q, productID)
	if infrastructure.NotFoundRow(err) {
		return Added{}, domain.NotFound("Product not found.")
	}
	if err != nil {
		return Added{}, err
	}
	if p.Status != domain.ProductApproved {
		return Added{}, domain.Conflict("Product is not available for purchase.")
	}
	if p.Stock <= 0 {
		return Added{}, domain.Conflict("Product is out of stock.")
	}
	existing, err := s.carts.FindItemByProduct(ctx, q, cart.ID, productID)
	newQty := quantity
	exists := err == nil
	if !exists && !infrastructure.NotFoundRow(err) {
		return Added{}, err
	}
	if exists {
		newQty = existing.Quantity + quantity
	}
	if newQty > p.Stock {
		return Added{}, domain.Conflict("Requested quantity exceeds stock.")
	}
	if exists {
		if err := s.carts.UpdateItemQuantity(ctx, q, existing.ID, newQty); err != nil {
			return Added{}, err
		}
	} else {
		if err := s.carts.InsertItem(ctx, q, uuid.NewString(), cart.ID, productID, quantity); err != nil {
			return Added{}, err
		}
	}
	return Added{CartID: cart.ID, CreatedToken: createdToken}, nil
}

func (s *CartService) SetQuantity(ctx context.Context, q infrastructure.Querier, a Actor, itemID string, quantity int) (string, error) {
	cart, item, err := s.ownedItem(ctx, q, a, itemID)
	if err != nil {
		return "", err
	}
	p, err := s.products.FindByID(ctx, q, item.ProductID)
	if err != nil {
		return "", err
	}
	if p.Stock < quantity {
		return "", domain.Conflict("Requested quantity exceeds stock.")
	}
	if err := s.carts.UpdateItemQuantity(ctx, q, item.ID, quantity); err != nil {
		return "", err
	}
	return cart.ID, nil
}

func (s *CartService) RemoveItem(ctx context.Context, q infrastructure.Querier, a Actor, itemID string) (string, error) {
	cart, item, err := s.ownedItem(ctx, q, a, itemID)
	if err != nil {
		return "", err
	}
	if err := s.carts.DeleteItem(ctx, q, item.ID); err != nil {
		return "", err
	}
	return cart.ID, nil
}

// Merge — мердж гостевой корзины в аккаунтную (позиции по товару суммируются до 99).
func (s *CartService) Merge(ctx context.Context, pool *infrastructure.PgxPool, userID, guestToken string) (string, error) {
	tx, err := infrastructure.BeginTx(ctx, pool)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	q := infrastructure.Querier(tx)

	accountCart, err := s.carts.FindByUserID(ctx, q, userID)
	createAccount := infrastructure.NotFoundRow(err)
	if err != nil && !infrastructure.NotFoundRow(err) {
		return "", err
	}
	if err == nil && accountCart.Converted {
		createAccount = true
	}
	if createAccount {
		accountCart = domain.Cart{ID: uuid.NewString(), UserID: &userID, Token: uuid.NewString()}
		if err := s.carts.Insert(ctx, q, accountCart.ID, accountCart.UserID, accountCart.Token); err != nil {
			return "", err
		}
	}
	guestCart, err := s.carts.FindByToken(ctx, q, guestToken)
	if infrastructure.NotFoundRow(err) || (err == nil && (guestCart.Converted || guestCart.ID == accountCart.ID)) {
		if err := tx.Commit(ctx); err != nil {
			return "", err
		}
		return accountCart.ID, nil
	}
	if err != nil {
		return "", err
	}
	items, err := s.carts.ItemsByCart(ctx, q, guestCart.ID)
	if err != nil {
		return "", err
	}
	for _, item := range items {
		target, err := s.carts.FindItemByProduct(ctx, q, accountCart.ID, item.ProductID)
		switch {
		case err == nil:
			newQty := target.Quantity + item.Quantity
			if newQty > 99 {
				newQty = 99
			}
			if err := s.carts.UpdateItemQuantity(ctx, q, target.ID, newQty); err != nil {
				return "", err
			}
		case infrastructure.NotFoundRow(err):
			if err := s.carts.InsertItem(ctx, q, uuid.NewString(), accountCart.ID, item.ProductID, item.Quantity); err != nil {
				return "", err
			}
		default:
			return "", err
		}
	}
	if err := s.carts.SetConverted(ctx, q, guestCart.ID, true); err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return accountCart.ID, nil
}

func (s *CartService) ownedItem(ctx context.Context, q infrastructure.Querier, a Actor, itemID string) (domain.Cart, domain.CartItem, error) {
	cart, _, err := s.Resolve(ctx, q, a)
	if err != nil {
		return domain.Cart{}, domain.CartItem{}, err
	}
	item, err := s.carts.FindItem(ctx, q, cart.ID, itemID)
	if infrastructure.NotFoundRow(err) {
		return domain.Cart{}, domain.CartItem{}, domain.NotFound("Cart item not found.")
	}
	if err != nil {
		return domain.Cart{}, domain.CartItem{}, err
	}
	return cart, item, nil
}

// brokenRelationError — нарушенная связь корзины (данные повреждены) → 500.
type brokenRelationError struct{ itemID string }

func (e *brokenRelationError) Error() string {
	return "cart item " + e.itemID + " has broken product relation"
}

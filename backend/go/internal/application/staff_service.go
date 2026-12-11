package application

import (
	"context"
	"time"

	"github.com/google/uuid"

	"polyglot-market/backend/go/internal/domain"
	"polyglot-market/backend/go/internal/infrastructure"
)

// StaffService — модерация и админка: очередь, вердикты, роли, промокоды, заказы.
type StaffService struct {
	products infrastructure.ProductsRepository
	users    infrastructure.UsersRepository
	orders   infrastructure.OrdersRepository
	ordersS  *OrdersService
	catalog  *CatalogService
}

func NewStaffService(products infrastructure.ProductsRepository, users infrastructure.UsersRepository,
	orders infrastructure.OrdersRepository, ordersS *OrdersService, catalog *CatalogService,
) *StaffService {
	return &StaffService{products: products, users: users, orders: orders, ordersS: ordersS, catalog: catalog}
}

// Queue — очередь модерации: pending_moderation, старые первыми.
func (s *StaffService) Queue(ctx context.Context, q infrastructure.Querier, page, perPage int) (domain.PageResponse[domain.ProductView], error) {
	rows, total, err := s.products.PagePending(ctx, q, perPage, (page-1)*perPage)
	if err != nil {
		return domain.PageResponse[domain.ProductView]{}, err
	}
	return s.catalog.SerializeProducts(ctx, q, rows, total, page, perPage)
}

// Approve — только из очереди, иначе 409.
func (s *StaffService) Approve(ctx context.Context, q infrastructure.Querier, id string) (domain.ProductView, error) {
	p, err := s.mustExist(ctx, q, id)
	if err != nil {
		return domain.ProductView{}, err
	}
	if p.Status != domain.ProductPendingModeration {
		return domain.ProductView{}, domain.Conflict("Product is not in the moderation queue.")
	}
	if err := s.products.SetStatus(ctx, q, p.ID, domain.ProductApproved, nil); err != nil {
		return domain.ProductView{}, err
	}
	return s.catalog.ProductViewByID(ctx, q, p.ID)
}

// Reject — вердикт с причиной (контракт: rejected требует rejection_reason).
func (s *StaffService) Reject(ctx context.Context, q infrastructure.Querier, id, reason string) (domain.ProductView, error) {
	p, err := s.mustExist(ctx, q, id)
	if err != nil {
		return domain.ProductView{}, err
	}
	if p.Status != domain.ProductPendingModeration {
		return domain.ProductView{}, domain.Conflict("Product is not in the moderation queue.")
	}
	if err := s.products.SetStatus(ctx, q, p.ID, domain.ProductRejected, &reason); err != nil {
		return domain.ProductView{}, err
	}
	return s.catalog.ProductViewByID(ctx, q, p.ID)
}

// Users — страница пользователей (фильтр по роли).
func (s *StaffService) Users(ctx context.Context, q infrastructure.Querier, page, perPage int, role *string) (domain.PageResponse[domain.UserView], error) {
	rows, err := s.users.Page(ctx, q, perPage, (page-1)*perPage, role)
	if err != nil {
		return domain.PageResponse[domain.UserView]{}, err
	}
	total, err := s.users.Count(ctx, q, role)
	if err != nil {
		return domain.PageResponse[domain.UserView]{}, err
	}
	data := make([]domain.UserView, len(rows))
	for i, u := range rows {
		data[i] = domain.NewUserView(u)
	}
	return domain.PageResponse[domain.UserView]{Data: data, Meta: domain.MetaOf(total, page, perPage)}, nil
}

func (s *StaffService) UpdateRole(ctx context.Context, q infrastructure.Querier, id, role string) (domain.UserView, error) {
	uuid, err := domain.ParseUuid(id)
	if err != nil {
		return domain.UserView{}, err
	}
	user, err := s.users.FindByID(ctx, q, uuid)
	if infrastructure.NotFoundRow(err) {
		return domain.UserView{}, domain.NotFound("User not found.")
	}
	if err != nil {
		return domain.UserView{}, err
	}
	if err := s.users.UpdateRole(ctx, q, user.ID, role); err != nil {
		return domain.UserView{}, err
	}
	fresh, err := s.users.FindByID(ctx, q, user.ID)
	if err != nil {
		return domain.UserView{}, err
	}
	return domain.NewUserView(fresh), nil
}

// PromoCodes — все промокоды (список, не страница).
func (s *StaffService) PromoCodes(ctx context.Context, q infrastructure.Querier) ([]domain.PromoCodeView, error) {
	rows, err := s.orders.PromoCodes(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]domain.PromoCodeView, len(rows))
	for i, p := range rows {
		out[i] = promoView(p)
	}
	return out, nil
}

// CreatePromoCode — percent > 100 → 422 unprocessable; дубль кода → 422 validation.
func (s *StaffService) CreatePromoCode(ctx context.Context, q infrastructure.Querier, in PromoCodeInput) (domain.PromoCodeView, error) {
	if in.Type == domain.PromoPercent && in.Value > 100 {
		return domain.PromoCodeView{}, domain.Unprocessable("Percent discount cannot exceed 100.")
	}
	if _, err := s.orders.PromoByCode(ctx, q, in.Code); err == nil {
		return domain.PromoCodeView{}, domain.ValidationErr("The given data was invalid.",
			domain.Details{"code": {"The code has already been taken."}})
	} else if !infrastructure.NotFoundRow(err) {
		return domain.PromoCodeView{}, err
	}
	p := domain.Promo{
		ID:          uuid.NewString(),
		Code:        in.Code,
		Type:        in.Type,
		Value:       in.Value,
		MinSubtotal: floatOrZero(in.MinSubtotal),
		MaxUses:     in.MaxUses,
		UsedCount:   0,
		ExpiresAt:   in.ExpiresAt,
		Active:      true,
	}
	if err := s.orders.InsertPromo(ctx, q, p); err != nil {
		return domain.PromoCodeView{}, err
	}
	fresh, err := s.orders.PromoByCode(ctx, q, p.Code)
	if err != nil {
		return domain.PromoCodeView{}, err
	}
	return promoView(fresh), nil
}

func (s *StaffService) Orders(ctx context.Context, q infrastructure.Querier, page, perPage int, status *string) (domain.PageResponse[domain.OrderView], error) {
	return s.ordersS.AllForAdmin(ctx, q, page, perPage, status)
}

func (s *StaffService) ChangeStatus(ctx context.Context, q infrastructure.Querier, id, status string) (domain.OrderView, error) {
	return s.ordersS.ChangeStatus(ctx, q, id, status)
}

// DeleteProduct — FK RESTRICT от order_items → 409 «товар участвует в заказах».
func (s *StaffService) DeleteProduct(ctx context.Context, q infrastructure.Querier, id string) error {
	p, err := s.mustExist(ctx, q, id)
	if err != nil {
		return err
	}
	if err := s.products.Delete(ctx, q, p.ID); err != nil {
		if infrastructure.IsForeignKeyViolation(err) {
			return domain.Conflict("Product is referenced by existing orders.")
		}
		return err
	}
	return nil
}

func (s *StaffService) mustExist(ctx context.Context, q infrastructure.Querier, id string) (domain.Product, error) {
	uuid, err := domain.ParseUuid(id)
	if err != nil {
		return domain.Product{}, err
	}
	p, err := s.products.FindByID(ctx, q, uuid)
	if infrastructure.NotFoundRow(err) {
		return domain.Product{}, domain.NotFound("Product not found.")
	}
	if err != nil {
		return domain.Product{}, err
	}
	return p, nil
}

func promoView(p domain.Promo) domain.PromoCodeView {
	return domain.PromoCodeView{
		ID: p.ID, Code: p.Code, Type: p.Type, Value: p.Value, MinSubtotal: p.MinSubtotal,
		MaxUses: p.MaxUses, UsedCount: p.UsedCount, ExpiresAt: p.ExpiresAt, Active: p.Active,
	}
}

// PromoCodeInput — тело POST /admin/promo-codes.
type PromoCodeInput struct {
	Code        string     `json:"code"`
	Type        string     `json:"type"`
	Value       float64    `json:"value"`
	MinSubtotal *float64   `json:"minSubtotal"`
	MaxUses     *int       `json:"maxUses"`
	ExpiresAt   *time.Time `json:"expiresAt"`
}

func floatOrZero(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}

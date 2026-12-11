package application

import (
	"context"

	"polyglot-market/backend/go/internal/domain"
	"polyglot-market/backend/go/internal/infrastructure"
)

// CatalogService — публичный каталог: только approved-товары со связями.
type CatalogService struct {
	products infrastructure.ProductsRepository
	urlBase  string
}

func NewCatalogService(products infrastructure.ProductsRepository, urlBase string) *CatalogService {
	return &CatalogService{products: products, urlBase: urlBase}
}

// List — товары с картинками (страница каталога).
func (s *CatalogService) List(ctx context.Context, q infrastructure.Querier,
	page, perPage int, category, seller, search *string, priceMin, priceMax *float64, sort string,
) (domain.PageResponse[domain.ProductView], error) {
	rows, total, err := s.products.CatalogPage(ctx, q, perPage, (page-1)*perPage,
		category, seller, search, priceMin, priceMax, sort)
	if err != nil {
		return domain.PageResponse[domain.ProductView]{}, err
	}
	data, err := s.serialize(ctx, q, rows, total, page, perPage)
	if err != nil {
		return domain.PageResponse[domain.ProductView]{}, err
	}
	return data, nil
}

// One — карточка из публичного каталога; чужие uuid → 404 "Not found." (паритет parseUuid).
func (s *CatalogService) One(ctx context.Context, q infrastructure.Querier, id string) (domain.ProductView, error) {
	uuid, err := domain.ParseUuid(id)
	if err != nil {
		return domain.ProductView{}, err
	}
	p, err := s.products.FindApprovedByID(ctx, q, uuid)
	if infrastructure.NotFoundRow(err) {
		return domain.ProductView{}, domain.NotFound("Product not found.")
	}
	if err != nil {
		return domain.ProductView{}, err
	}
	rels, err := s.products.RelationsFor(ctx, q, []domain.Product{p})
	if err != nil {
		return domain.ProductView{}, err
	}
	return s.ToView(p, rels[p.ID]), nil
}

func (s *CatalogService) Categories(ctx context.Context, q infrastructure.Querier) ([]domain.CategoryView, error) {
	return s.products.Categories(ctx, q)
}

// ToView — форма контракта из строки + связей (URL картинок от urlBase).
func (s *CatalogService) ToView(p domain.Product, rel infrastructure.Relations) domain.ProductView {
	return domain.ProductView{
		ID:              p.ID,
		Title:           p.Title,
		Slug:            p.Slug,
		Description:     p.Description,
		Price:           p.Price,
		Stock:           p.Stock,
		Status:          p.Status,
		RejectionReason: p.RejectionReason,
		CategoryID:      p.CategoryID,
		Category:        rel.Category,
		Seller:          rel.Seller,
		Images:          ImagesToViews(rel.Images, s.urlBase),
		CreatedAt:       p.CreatedAt,
		UpdatedAt:       p.UpdatedAt,
	}
}

// SerializeProducts — страница товаров (кабинет продавца, очередь модерации): связи + формы.
func (s *CatalogService) SerializeProducts(ctx context.Context, q infrastructure.Querier,
	rows []domain.Product, total, page, perPage int,
) (domain.PageResponse[domain.ProductView], error) {
	return s.serialize(ctx, q, rows, total, page, perPage)
}

func (s *CatalogService) serialize(ctx context.Context, q infrastructure.Querier,
	rows []domain.Product, total, page, perPage int,
) (domain.PageResponse[domain.ProductView], error) {
	rels, err := s.products.RelationsFor(ctx, q, rows)
	if err != nil {
		return domain.PageResponse[domain.ProductView]{}, err
	}
	data := make([]domain.ProductView, len(rows))
	for i, p := range rows {
		data[i] = s.ToView(p, rels[p.ID])
	}
	return domain.PageResponse[domain.ProductView]{Data: data, Meta: domain.MetaOf(total, page, perPage)}, nil
}

// ProductViewByID — одна карточка для seller/staff (после мутаций, с картинками).
func (s *CatalogService) ProductViewByID(ctx context.Context, q infrastructure.Querier, id string) (domain.ProductView, error) {
	p, err := s.products.FindByID(ctx, q, id)
	if err != nil {
		return domain.ProductView{}, err
	}
	rels, err := s.products.RelationsFor(ctx, q, []domain.Product{p})
	if err != nil {
		return domain.ProductView{}, err
	}
	return s.ToView(p, rels[p.ID]), nil
}

// ImagesToViews — сырые ключи S3 → формы картинок контракта.
func ImagesToViews(images []infrastructure.RawImage, urlBase string) []domain.ImageView {
	out := make([]domain.ImageView, len(images))
	for i, im := range images {
		v := domain.ImageView{ID: im.ID, URL: urlBase + "/" + im.Key, IsPrimary: im.IsPrimary}
		if im.ThumbKey != nil {
			thumb := urlBase + "/" + *im.ThumbKey
			v.ThumbURL = &thumb
		}
		out[i] = v
	}
	return out
}

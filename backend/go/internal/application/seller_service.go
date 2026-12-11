package application

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"polyglot-market/backend/go/internal/domain"
	"polyglot-market/backend/go/internal/infrastructure"
)

// SellerService — кабинет продавца: товары, картинки в S3, продажи.
type SellerService struct {
	products infrastructure.ProductsRepository
	orders   infrastructure.OrdersRepository
	catalog  *CatalogService
	storage  *infrastructure.S3Storage
	thumbs   infrastructure.ImageThumbs
	urlBase  string
}

func NewSellerService(products infrastructure.ProductsRepository, orders infrastructure.OrdersRepository,
	catalog *CatalogService, storage *infrastructure.S3Storage, thumbs infrastructure.ImageThumbs, urlBase string,
) *SellerService {
	return &SellerService{products: products, orders: orders, catalog: catalog, storage: storage, thumbs: thumbs, urlBase: urlBase}
}

// ProductInput — тело POST/PUT /seller/products (паритет SellerService.ProductInput).
type ProductInput struct {
	Title       string
	Description *string
	Price       float64
	Stock       *int
	CategoryID  string
}

// ListMine — свои товары в любом статусе.
func (s *SellerService) ListMine(ctx context.Context, q infrastructure.Querier, sellerID string, page, perPage int) (domain.PageResponse[domain.ProductView], error) {
	rows, total, err := s.products.PageBySeller(ctx, q, sellerID, perPage, (page-1)*perPage)
	if err != nil {
		return domain.PageResponse[domain.ProductView]{}, err
	}
	return s.catalog.SerializeProducts(ctx, q, rows, total, page, perPage)
}

// Create — новый товар в draft; чужая категория → 422 с полевой ошибкой.
func (s *SellerService) Create(ctx context.Context, q infrastructure.Querier, sellerID string, in ProductInput) (domain.ProductView, error) {
	ok, err := s.products.CategoryExists(ctx, q, in.CategoryID)
	if err != nil {
		return domain.ProductView{}, err
	}
	if !ok {
		return domain.ProductView{}, domain.ValidationErr("The given data was invalid.",
			domain.Details{"categoryId": {"The selected category is invalid."}})
	}
	p := domain.Product{
		ID:          uuid.NewString(),
		SellerID:    sellerID,
		CategoryID:  in.CategoryID,
		Title:       in.Title,
		Slug:        "",
		Description: strOrEmpty(in.Description),
		Price:       in.Price,
		Stock:       intOrZero(in.Stock),
		Status:      domain.ProductDraft,
	}
	slug, err := s.uniqueSlug(ctx, q, in.Title)
	if err != nil {
		return domain.ProductView{}, err
	}
	p.Slug = slug
	if err := s.products.Insert(ctx, q, p); err != nil {
		return domain.ProductView{}, err
	}
	return s.catalog.ProductViewByID(ctx, q, p.ID)
}

// Update — правка продавца; одобренный возвращается в draft (в SQL CASE).
func (s *SellerService) Update(ctx context.Context, q infrastructure.Querier, sellerID, id string, in ProductInput) (domain.ProductView, error) {
	p, err := s.own(ctx, q, sellerID, id)
	if err != nil {
		return domain.ProductView{}, err
	}
	p.CategoryID = in.CategoryID
	p.Title = in.Title
	p.Description = strOrEmpty(in.Description)
	p.Price = in.Price
	p.Stock = intOrZero(in.Stock)
	if err := s.products.UpdateBySeller(ctx, q, p); err != nil {
		return domain.ProductView{}, err
	}
	return s.catalog.ProductViewByID(ctx, q, p.ID)
}

// Submit — на модерацию: только draft|rejected, иначе 409.
func (s *SellerService) Submit(ctx context.Context, q infrastructure.Querier, sellerID, id string) (domain.ProductView, error) {
	p, err := s.own(ctx, q, sellerID, id)
	if err != nil {
		return domain.ProductView{}, err
	}
	if p.Status != domain.ProductDraft && p.Status != domain.ProductRejected {
		return domain.ProductView{}, domain.Conflict("Only draft or rejected products can be submitted.")
	}
	if err := s.products.SetStatus(ctx, q, p.ID, domain.ProductPendingModeration, nil); err != nil {
		return domain.ProductView{}, err
	}
	return s.catalog.ProductViewByID(ctx, q, p.ID)
}

// UploadImage — картинка в S3 + превью 320×240 PNG; первая — primary.
func (s *SellerService) UploadImage(ctx context.Context, q infrastructure.Querier, sellerID, id, contentType string, data []byte) (domain.ImageView, error) {
	p, err := s.own(ctx, q, sellerID, id)
	if err != nil {
		return domain.ImageView{}, err
	}
	if len(data) == 0 {
		return domain.ImageView{}, domain.ValidationErr("The given data was invalid.",
			domain.Details{"file": {"file is required"}})
	}
	allowed := map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}
	if !allowed[contentType] {
		return domain.ImageView{}, domain.ValidationErr("The given data was invalid.",
			domain.Details{"file": {"Only jpeg/png/webp images are allowed."}})
	}
	if len(data) > 5*1024*1024 {
		return domain.ImageView{}, domain.ValidationErr("The given data was invalid.",
			domain.Details{"file": {"Image exceeds 5 MB."}})
	}
	thumb, err := s.thumbs.Thumbnail(data)
	if err != nil {
		return domain.ImageView{}, domain.ValidationErr("The given data was invalid.",
			domain.Details{"file": {"Unsupported image data."}})
	}
	imageID := uuid.NewString()
	ext := "jpg"
	switch contentType {
	case "image/png":
		ext = "png"
	case "image/webp":
		ext = "webp"
	}
	key := p.ID + "/" + imageID + "." + ext
	thumbKey := p.ID + "/" + imageID + "-thumb.png"
	if err := s.storage.Put(ctx, key, data, contentType); err != nil {
		return domain.ImageView{}, err
	}
	if err := s.storage.Put(ctx, thumbKey, thumb, "image/png"); err != nil {
		return domain.ImageView{}, err
	}
	count, err := s.products.CountImages(ctx, q, p.ID)
	if err != nil {
		return domain.ImageView{}, err
	}
	isPrimary := count == 0
	if err := s.products.InsertImage(ctx, q, imageID, p.ID, key, &thumbKey, isPrimary, count); err != nil {
		return domain.ImageView{}, err
	}
	v := domain.ImageView{ID: imageID, URL: s.urlBase + "/" + key, IsPrimary: isPrimary}
	thumbURL := s.urlBase + "/" + thumbKey
	v.ThumbURL = &thumbURL
	return v, nil
}

// DeleteImage — картинка и превью уходят из S3, запись — из БД; чужое → 404.
func (s *SellerService) DeleteImage(ctx context.Context, q infrastructure.Querier, sellerID, id, imageID string) error {
	p, err := s.own(ctx, q, sellerID, id)
	if err != nil {
		return err
	}
	imageUUID, err := domain.ParseUuid(imageID)
	if err != nil {
		return err
	}
	im, err := s.products.FindImage(ctx, q, imageUUID, p.ID)
	if infrastructure.NotFoundRow(err) {
		return domain.NotFound("Image not found.")
	}
	if err != nil {
		return err
	}
	if err := s.storage.Remove(ctx, im.Key); err != nil {
		return err
	}
	if im.ThumbKey != nil {
		if err := s.storage.Remove(ctx, *im.ThumbKey); err != nil {
			return err
		}
	}
	return s.products.DeleteImage(ctx, q, im.ID)
}

// OrderItems — продажи: позиции чужих заказов по своим товарам.
func (s *SellerService) OrderItems(ctx context.Context, q infrastructure.Querier, sellerID string, page, perPage int) (domain.PageResponse[domain.SellerOrderItemView], error) {
	items, total, err := s.orders.OrderItemsBySeller(ctx, q, sellerID, perPage, (page-1)*perPage)
	if err != nil {
		return domain.PageResponse[domain.SellerOrderItemView]{}, err
	}
	data := make([]domain.SellerOrderItemView, len(items))
	for i, it := range items {
		order, err := s.orders.FindOrder(ctx, q, it.OrderID)
		if err != nil {
			return domain.PageResponse[domain.SellerOrderItemView]{}, err
		}
		data[i] = domain.SellerOrderItemView{
			ID: it.ID, OrderID: it.OrderID, OrderStatus: order.Status,
			ProductTitle: it.Title, Title: it.Title, Price: it.Price, Quantity: it.Quantity,
			CreatedAt: order.CreatedAt,
		}
	}
	return domain.PageResponse[domain.SellerOrderItemView]{Data: data, Meta: domain.MetaOf(total, page, perPage)}, nil
}

// own — чужой товар не раскрываем: как не найденный (паритет с Laravel).
func (s *SellerService) own(ctx context.Context, q infrastructure.Querier, sellerID, id string) (domain.Product, error) {
	uuid, err := domain.ParseUuid(id)
	if err != nil {
		return domain.Product{}, err
	}
	p, err := s.products.FindByID(ctx, q, uuid)
	if infrastructure.NotFoundRow(err) || (err == nil && p.SellerID != sellerID) {
		return domain.Product{}, domain.NotFound("Product not found.")
	}
	if err != nil {
		return domain.Product{}, err
	}
	return p, nil
}

// slugRe — паритет uniqueSlug: [^a-z0-9]+ → '-', до 60 символов, суффикс -2/-3 при коллизии.
var slugRe = regexp.MustCompile(`[^a-z0-9]+`)
var slugEdgesRe = regexp.MustCompile(`^-+|-+$`)
var slugTailRe = regexp.MustCompile(`-+$`)

func (s *SellerService) uniqueSlug(ctx context.Context, q infrastructure.Querier, title string) (string, error) {
	base := slugEdgesRe.ReplaceAllString(slugRe.ReplaceAllString(strings.ToLower(title), "-"), "")
	if len(base) > 60 {
		base = slugTailRe.ReplaceAllString(base[:60], "")
	}
	slug := base
	for i := 2; ; i++ {
		exists, err := s.products.SlugExists(ctx, q, slug)
		if err != nil {
			return "", err
		}
		if !exists {
			return slug, nil
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
}

func strOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func intOrZero(i *int) int {
	if i == nil {
		return 0
	}
	return *i
}

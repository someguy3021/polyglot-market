package domain

import "time"

// Статусы товара (enum product_status).
const (
	ProductDraft             = "draft"
	ProductPendingModeration = "pending_moderation"
	ProductApproved          = "approved"
	ProductRejected          = "rejected"
)

// CategoryView — форма категории контракта.
type CategoryView struct {
	ID        string  `json:"id"`
	Slug      string  `json:"slug"`
	Name      string  `json:"name"`
	ParentID  *string `json:"parentId"`
}

// ImageView — картинка товара; URL строит сервис от базы публичных URL (S3_URL_BASE или endpoint/bucket).
type ImageView struct {
	ID        string  `json:"id"`
	URL       string  `json:"url"`
	ThumbURL  *string `json:"thumbUrl"`
	IsPrimary bool    `json:"isPrimary"`
}

// SellerBrief — бриф продавца в карточке товара.
type SellerBrief struct {
	ID       string `json:"id"`
	ShopName string `json:"shopName"`
}

// Product — строка products (паритет spring4 ProductRow).
type Product struct {
	ID              string
	SellerID        string
	CategoryID      string
	Title           string
	Slug            string
	Description     string
	Price           float64
	Stock           int
	Status          string
	RejectionReason *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// ProductView — форма товара контракта (schema Product).
type ProductView struct {
	ID              string        `json:"id"`
	Title           string        `json:"title"`
	Slug            string        `json:"slug"`
	Description     string        `json:"description"`
	Price           float64       `json:"price"`
	Stock           int           `json:"stock"`
	Status          string        `json:"status"`
	RejectionReason *string       `json:"rejectionReason"`
	CategoryID      string        `json:"categoryId"`
	Category        CategoryView  `json:"category"`
	Seller          SellerBrief   `json:"seller"`
	Images          []ImageView   `json:"images"`
	CreatedAt       time.Time     `json:"createdAt"`
	UpdatedAt       time.Time     `json:"updatedAt"`
}

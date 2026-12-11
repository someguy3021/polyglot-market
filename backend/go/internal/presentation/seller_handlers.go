package presentation

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"polyglot-market/backend/go/internal/application"
	"polyglot-market/backend/go/internal/domain"
)

type productInput struct {
	Title       string   `json:"title" binding:"required,min=2,max=200"`
	Description *string  `json:"description" binding:"max=5000"`
	Price       float64  `json:"price" binding:"required,gt=0"`
	Stock       *int     `json:"stock" binding:"min=0"`
	CategoryID  string   `json:"categoryId" binding:"required,uuid"`
}

// SellerProducts — GET /seller/products.
func (h *Handlers) SellerProducts(c *gin.Context) {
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
	pageResp, err := h.Seller.ListMine(c.Request.Context(), h.Pool, user.ID, page, perPage)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, pageResp)
}

// CreateSellerProduct — POST /seller/products: новый товар в draft (201).
func (h *Handlers) CreateSellerProduct(c *gin.Context) {
	user, err := CurrentUser(c)
	if err != nil {
		FailWithContract(c, err.(*domain.ContractError))
		return
	}
	var body productInput
	if !BindJSON(c, &body) {
		return
	}
	view, err := h.Seller.Create(c.Request.Context(), h.Pool, user.ID, toProductInput(body))
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, view)
}

// UpdateSellerProduct — PUT /seller/products/{id}: одобренный возвращается в draft.
func (h *Handlers) UpdateSellerProduct(c *gin.Context) {
	user, err := CurrentUser(c)
	if err != nil {
		FailWithContract(c, err.(*domain.ContractError))
		return
	}
	var body productInput
	if !BindJSON(c, &body) {
		return
	}
	view, err := h.Seller.Update(c.Request.Context(), h.Pool, user.ID, c.Param("id"), toProductInput(body))
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

// SubmitSellerProduct — POST /seller/products/{id}/submit: на модерацию.
func (h *Handlers) SubmitSellerProduct(c *gin.Context) {
	user, err := CurrentUser(c)
	if err != nil {
		FailWithContract(c, err.(*domain.ContractError))
		return
	}
	view, err := h.Seller.Submit(c.Request.Context(), h.Pool, user.ID, c.Param("id"))
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

// UploadProductImage — POST /seller/products/{id}/images: multipart file → S3 + превью.
func (h *Handlers) UploadProductImage(c *gin.Context) {
	user, err := CurrentUser(c)
	if err != nil {
		FailWithContract(c, err.(*domain.ContractError))
		return
	}
	fileHeader, err := c.FormFile("file")
	if err != nil {
		FailWithContract(c, &domain.ContractError{
			Status: 422, ErrText: "validation_error", Message: "The given data was invalid.",
		})
		return
	}
	f, err := fileHeader.Open()
	if err != nil {
		HandleError(c, err)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		HandleError(c, err)
		return
	}
	view, err := h.Seller.UploadImage(c.Request.Context(), h.Pool, user.ID, c.Param("id"), fileHeader.Header.Get("Content-Type"), data)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, view)
}

// DeleteProductImage — DELETE /seller/products/{id}/images/{imageId}: 204.
func (h *Handlers) DeleteProductImage(c *gin.Context) {
	user, err := CurrentUser(c)
	if err != nil {
		FailWithContract(c, err.(*domain.ContractError))
		return
	}
	if err := h.Seller.DeleteImage(c.Request.Context(), h.Pool, user.ID, c.Param("id"), c.Param("imageId")); err != nil {
		HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// SellerOrderItems — GET /seller/order-items: продажи продавца.
func (h *Handlers) SellerOrderItems(c *gin.Context) {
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
	pageResp, err := h.Seller.OrderItems(c.Request.Context(), h.Pool, user.ID, page, perPage)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, pageResp)
}

func toProductInput(b productInput) application.ProductInput {
	return application.ProductInput{
		Title:       b.Title,
		Description: b.Description,
		Price:       b.Price,
		Stock:       b.Stock,
		CategoryID:  b.CategoryID,
	}
}

package presentation

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"polyglot-market/backend/go/internal/application"
	"polyglot-market/backend/go/internal/domain"
	"polyglot-market/backend/go/internal/infrastructure"
)

// Handlers — все HTTP-хендлеры витрины (один пул, сервисы по фичам).
type Handlers struct {
	Pool    *infrastructure.PgxPool
	Auth    *application.AuthService
	Catalog *application.CatalogService
	Cart    *application.CartService
	Orders  *application.OrdersService
	Seller  *application.SellerService
	Staff   *application.StaffService
}

// Health — GET /health: живость сервиса (контракт: status ok + имя сервиса + время).
func (h *Handlers) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "go",
		"time":    time.Now().UTC().Format("2006-01-02T15:04:05.000Z07:00"),
	})
}

type registerRequest struct {
	Name     string `json:"name" binding:"required,min=1,max=100"`
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Register — POST /auth/register: покупатель + JWT (201).
func (h *Handlers) Register(c *gin.Context) {
	var body registerRequest
	if !BindJSON(c, &body) {
		return
	}
	payload, err := h.Auth.Register(c.Request.Context(), h.Pool, body.Name, body.Email, body.Password)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, payload)
}

// Login — POST /auth/login.
func (h *Handlers) Login(c *gin.Context) {
	var body loginRequest
	if !BindJSON(c, &body) {
		return
	}
	payload, err := h.Auth.Login(c.Request.Context(), h.Pool, body.Email, body.Password)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, payload)
}

// Me — GET /auth/me: без токена → 401 из CurrentUser.
func (h *Handlers) Me(c *gin.Context) {
	user, err := CurrentUser(c)
	if err != nil {
		FailWithContract(c, err.(*domain.ContractError))
		return
	}
	c.JSON(http.StatusOK, domain.NewUserView(user))
}

type productQuery struct {
	Page    int
	PerPage int
}

// ListProducts — GET /products: пагинация, фильтры, сортировка.
func (h *Handlers) ListProducts(c *gin.Context) {
	page, ok := QueryInt(c, "page", 1, 1, 1_000_000)
	if !ok {
		return
	}
	perPage, ok := QueryInt(c, "perPage", 20, 1, 100)
	if !ok {
		return
	}
	priceMin, ok := QueryFloat(c, "price_min")
	if !ok {
		return
	}
	priceMax, ok := QueryFloat(c, "price_max")
	if !ok {
		return
	}
	sort, ok := QueryOneOf(c, "sort", "newest", "oldest", "price_asc", "price_desc")
	if !ok {
		return
	}
	pageResp, err := h.Catalog.List(c.Request.Context(), h.Pool,
		page, perPage,
		QueryStr(c, "category"), QueryStr(c, "seller"), QueryStr(c, "q"),
		priceMin, priceMax, derefOr(sort, "newest"))
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, pageResp)
}

// GetProduct — GET /products/{id}: карточка; 404 в формате Error.
func (h *Handlers) GetProduct(c *gin.Context) {
	view, err := h.Catalog.One(c.Request.Context(), h.Pool, c.Param("id"))
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

// Categories — GET /categories.
func (h *Handlers) Categories(c *gin.Context) {
	cats, err := h.Catalog.Categories(c.Request.Context(), h.Pool)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": cats})
}

func derefOr(s *string, def string) string {
	if s == nil {
		return def
	}
	return *s
}

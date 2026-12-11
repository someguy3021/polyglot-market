package presentation

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"polyglot-market/backend/go/internal/domain"
	"polyglot-market/backend/go/internal/infrastructure"
)

// NewRouter — сборка gin-движка: CORS, recovery в формате контракта, auth, маршруты.
func NewRouter(h *Handlers, jwt *infrastructure.JwtService, users infrastructure.UsersRepository, pool *infrastructure.PgxPool) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), NewCORSMiddleware(), contractRecovery(), NewAuthMiddleware(jwt, users, pool))

	r.GET("/health", h.Health)

	// auth
	r.POST("/auth/register", h.Register)
	r.POST("/auth/login", h.Login)
	r.GET("/auth/me", h.Me)

	// catalog (публичный)
	r.GET("/products", h.ListProducts)
	r.GET("/products/:id", h.GetProduct)
	r.GET("/categories", h.Categories)

	// cart (гость по X-Cart-Token, аккаунт по Bearer)
	r.GET("/cart", h.GetCart)
	r.POST("/cart/items", h.AddItem)
	r.PATCH("/cart/items/:id", h.UpdateItem)
	r.DELETE("/cart/items/:id", h.DeleteItem)
	r.POST("/cart/merge", h.MergeCart)

	// orders
	r.POST("/promo/validate", h.ValidatePromo)
	r.GET("/shipping-methods", h.ShippingMethods)
	r.POST("/orders", h.CreateOrder)
	r.GET("/orders", h.ListMyOrders)
	r.GET("/orders/:id", h.GetOrder)

	// seller
	r.GET("/seller/products", RequireRoles("seller"), h.SellerProducts)
	r.POST("/seller/products", RequireRoles("seller"), h.CreateSellerProduct)
	r.PUT("/seller/products/:id", RequireRoles("seller"), h.UpdateSellerProduct)
	r.POST("/seller/products/:id/submit", RequireRoles("seller"), h.SubmitSellerProduct)
	r.POST("/seller/products/:id/images", RequireRoles("seller"), h.UploadProductImage)
	r.DELETE("/seller/products/:id/images/:imageId", RequireRoles("seller"), h.DeleteProductImage)
	r.GET("/seller/order-items", RequireRoles("seller"), h.SellerOrderItems)

	// moderator
	r.GET("/moderator/queue", RequireRoles("moderator"), h.ModerationQueue)
	r.POST("/moderator/products/:id/approve", RequireRoles("moderator"), h.ApproveProduct)
	r.POST("/moderator/products/:id/reject", RequireRoles("moderator"), h.RejectProduct)

	// admin
	r.GET("/admin/orders", RequireRoles("admin"), h.AdminOrders)
	r.PUT("/admin/orders/:id/status", RequireRoles("admin"), h.UpdateOrderStatus)
	r.GET("/admin/users", RequireRoles("admin"), h.AdminUsers)
	r.PUT("/admin/users/:id/role", RequireRoles("admin"), h.UpdateUserRole)
	r.GET("/admin/promo-codes", RequireRoles("admin"), h.AdminPromoCodes)
	r.POST("/admin/promo-codes", RequireRoles("admin"), h.CreatePromoCode)
	r.DELETE("/admin/products/:id", RequireRoles("admin"), h.DeleteProductAdmin)

	// нет маршрута → 404 в формате контракта (паритет NoResourceFoundException)
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, &domain.ContractError{
			Status: 404, ErrText: "not_found", Message: "Not found.",
		})
	})
	return r
}

// contractRecovery — паника → 500 internal в формате контракта (паритет ApiExceptionHandler).
func contractRecovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("internal error", "panic", rec, "path", c.Request.URL.Path)
				c.AbortWithStatusJSON(http.StatusInternalServerError, &domain.ContractError{
					Status: 500, ErrText: "internal", Message: "Internal server error.",
				})
			}
		}()
		c.Next()
	}
}

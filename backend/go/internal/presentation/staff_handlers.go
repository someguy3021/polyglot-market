package presentation

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"polyglot-market/backend/go/internal/application"
	"polyglot-market/backend/go/internal/domain"
)

// ---------- модератор ----------

// ModerationQueue — GET /moderator/queue.
func (h *Handlers) ModerationQueue(c *gin.Context) {
	page, ok := QueryInt(c, "page", 1, 1, 1_000_000)
	if !ok {
		return
	}
	perPage, ok := QueryInt(c, "perPage", 20, 1, 100)
	if !ok {
		return
	}
	pageResp, err := h.Staff.Queue(c.Request.Context(), h.Pool, page, perPage)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, pageResp)
}

// ApproveProduct — POST /moderator/products/{id}/approve.
func (h *Handlers) ApproveProduct(c *gin.Context) {
	view, err := h.Staff.Approve(c.Request.Context(), h.Pool, c.Param("id"))
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

// RejectProduct — POST /moderator/products/{id}/reject: reason 4..500.
func (h *Handlers) RejectProduct(c *gin.Context) {
	var body struct {
		Reason string `json:"reason" binding:"required,min=4,max=500"`
	}
	if !BindJSON(c, &body) {
		return
	}
	view, err := h.Staff.Reject(c.Request.Context(), h.Pool, c.Param("id"), body.Reason)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

// ---------- админ ----------

// AdminOrders — GET /admin/orders.
func (h *Handlers) AdminOrders(c *gin.Context) {
	page, ok := QueryInt(c, "page", 1, 1, 1_000_000)
	if !ok {
		return
	}
	perPage, ok := QueryInt(c, "perPage", 20, 1, 100)
	if !ok {
		return
	}
	status, ok := QueryOneOf(c, "status", "new", "paid", "shipped", "done", "cancelled")
	if !ok {
		return
	}
	pageResp, err := h.Staff.Orders(c.Request.Context(), h.Pool, page, perPage, status)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, pageResp)
}

// UpdateOrderStatus — PUT /admin/orders/{id}/status: карта переходов.
func (h *Handlers) UpdateOrderStatus(c *gin.Context) {
	var body struct {
		Status string `json:"status" binding:"required,oneof=new paid shipped done cancelled"`
	}
	if !BindJSON(c, &body) {
		return
	}
	view, err := h.Staff.ChangeStatus(c.Request.Context(), h.Pool, c.Param("id"), body.Status)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

// AdminUsers — GET /admin/users.
func (h *Handlers) AdminUsers(c *gin.Context) {
	page, ok := QueryInt(c, "page", 1, 1, 1_000_000)
	if !ok {
		return
	}
	perPage, ok := QueryInt(c, "perPage", 20, 1, 100)
	if !ok {
		return
	}
	role, ok := QueryOneOf(c, "role", "buyer", "seller", "moderator", "admin")
	if !ok {
		return
	}
	pageResp, err := h.Staff.Users(c.Request.Context(), h.Pool, page, perPage, role)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, pageResp)
}

// UpdateUserRole — PUT /admin/users/{id}/role.
func (h *Handlers) UpdateUserRole(c *gin.Context) {
	var body struct {
		Role string `json:"role" binding:"required,oneof=buyer seller moderator admin"`
	}
	if !BindJSON(c, &body) {
		return
	}
	view, err := h.Staff.UpdateRole(c.Request.Context(), h.Pool, c.Param("id"), body.Role)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

// AdminPromoCodes — GET /admin/promo-codes.
func (h *Handlers) AdminPromoCodes(c *gin.Context) {
	codes, err := h.Staff.PromoCodes(c.Request.Context(), h.Pool)
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, codes)
}

// CreatePromoCode — POST /admin/promo-codes.
func (h *Handlers) CreatePromoCode(c *gin.Context) {
	var body struct {
		Code        string     `json:"code" binding:"required"`
		Type        string     `json:"type" binding:"required,oneof=percent fixed"`
		Value       float64    `json:"value" binding:"required,gt=0"`
		MinSubtotal *float64   `json:"minSubtotal"`
		MaxUses     *int       `json:"maxUses" binding:"omitempty,min=1"`
		ExpiresAt   *time.Time `json:"expiresAt"`
	}
	if !BindJSON(c, &body) {
		return
	}
	// паттерн кода ^[A-Z0-9_-]{3,40}$ — вручную (в валидаторе нет regex)
	if len(body.Code) < 3 || len(body.Code) > 40 {
		FailWithContract(c, domain.ValidationErr("The given data was invalid.",
			domain.Details{"code": {"size must be between 3 and 40"}}))
		return
	}
	for _, r := range body.Code {
		if !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			FailWithContract(c, domain.ValidationErr("The given data was invalid.",
				domain.Details{"code": {"must match \"^[A-Z0-9_-]{3,40}$\""}}))
			return
		}
	}
	view, err := h.Staff.CreatePromoCode(c.Request.Context(), h.Pool, application.PromoCodeInput{
		Code:        body.Code,
		Type:        body.Type,
		Value:       body.Value,
		MinSubtotal: body.MinSubtotal,
		MaxUses:     body.MaxUses,
		ExpiresAt:   body.ExpiresAt,
	})
	if err != nil {
		HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, view)
}

// DeleteProductAdmin — DELETE /admin/products/{id}: 204; FK → 409.
func (h *Handlers) DeleteProductAdmin(c *gin.Context) {
	if err := h.Staff.DeleteProduct(c.Request.Context(), h.Pool, c.Param("id")); err != nil {
		HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

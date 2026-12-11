package domain

import "time"

// Роли пользователей (enum user_role в общей схеме).
const (
	RoleBuyer     = "buyer"
	RoleSeller    = "seller"
	RoleModerator = "moderator"
	RoleAdmin     = "admin"
)

// User — строка users (паритет spring4 UserRow).
type User struct {
	ID           string    `json:"-"`
	Email        string    `json:"-"`
	PasswordHash string    `json:"-"`
	Name         string    `json:"-"`
	Role         string    `json:"-"`
	Blocked      bool      `json:"-"`
	CreatedAt    time.Time `json:"-"`
}

// UserView — публичный профиль пользователя контракта
// (shopName — всегда null, паритет spring4/NestJS).
type UserView struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Blocked   bool      `json:"blocked"`
	ShopName  *string   `json:"shopName"`
	CreatedAt time.Time `json:"createdAt"`
}

// NewUserView — паритет UserView.of.
func NewUserView(u User) UserView {
	return UserView{
		ID:        u.ID,
		Email:     u.Email,
		Name:      u.Name,
		Role:      u.Role,
		Blocked:   u.Blocked,
		CreatedAt: u.CreatedAt,
	}
}

// IsStaff — moderator/admin (доступ к чужим заказам).
func (u User) IsStaff() bool { return u.Role == RoleModerator || u.Role == RoleAdmin }

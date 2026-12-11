// Package application — сценарии использования (Clean-слой): сервисы по фичам контракта.
// Зависимости: domain + infrastructure (прагматичный Clean — репозитории инжектятся
// напрямую, паритет spring4; ADR-014/ADR-015).
package application

import (
	"context"
	"polyglot-market/backend/go/internal/domain"
	"polyglot-market/backend/go/internal/infrastructure"
)

// AuthService — регистрация/логин/я: JWT HS256 (sub, 24ч), bcrypt с $2y$-хэшами.
type AuthService struct {
	users  infrastructure.UsersRepository
	jwt    *infrastructure.JwtService
	bcrypt infrastructure.Bcrypt
}

func NewAuthService(users infrastructure.UsersRepository, jwt *infrastructure.JwtService) *AuthService {
	return &AuthService{users: users, jwt: jwt, bcrypt: infrastructure.Bcrypt{}}
}

// AuthPayload — { token, user } контракта (schema AuthToken).
type AuthPayload struct {
	Token string          `json:"token"`
	User  domain.UserView `json:"user"`
}

func (s *AuthService) Register(ctx context.Context, q infrastructure.Querier, name, email, password string) (AuthPayload, error) {
	if _, err := s.users.FindByEmail(ctx, q, email); err == nil {
		return AuthPayload{}, domain.ValidationErr("The given data was invalid.",
			domain.Details{"email": {"The email has already been taken."}})
	}
	// $2y-префикс: паритет с Laravel-хэшами в общей таблице
	hash, err := s.bcrypt.Hash(password)
	if err != nil {
		return AuthPayload{}, err
	}
	if err := s.users.Insert(ctx, q, email, hash, name, domain.RoleBuyer); err != nil {
		return AuthPayload{}, err
	}
	user, err := s.users.FindByEmail(ctx, q, email)
	if err != nil {
		return AuthPayload{}, err
	}
	return s.payload(user)
}

func (s *AuthService) Login(ctx context.Context, q infrastructure.Querier, email, password string) (AuthPayload, error) {
	user, err := s.users.FindByEmail(ctx, q, email)
	if err != nil || !s.bcrypt.Verify(password, user.PasswordHash) {
		return AuthPayload{}, domain.Unauthorized("Invalid credentials.")
	}
	return s.payload(user)
}

func (s *AuthService) payload(user domain.User) (AuthPayload, error) {
	token, err := s.jwt.Issue(user.ID)
	if err != nil {
		return AuthPayload{}, err
	}
	return AuthPayload{Token: token, User: domain.NewUserView(user)}, nil
}

package infrastructure

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JwtService — JWT HS256, claim sub, 24ч — общий секрет со всеми бекендами
// (JWT_SECRET): токены взаимозаменяемы (паритет spring4 JwtService).
type JwtService struct {
	key []byte
}

// JWT TTL — 24 часа (паритет всех бекендов).
const jwtTTL = 24 * time.Hour

func NewJwtService(secret string) *JwtService {
	return &JwtService{key: []byte(secret)}
}

// Issue — подписанный токен с sub=userId, iat, exp(+24ч).
func (s *JwtService) Issue(userID string) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": userID,
		"iat": now.Unix(),
		"exp": now.Add(jwtTTL).Unix(),
	})
	return token.SignedString(s.key)
}

// VerifySubject — подпись/срок проверяются сразу; "" — токен невалиден.
func (s *JwtService) VerifySubject(tokenString string) string {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		return s.key, nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !token.Valid {
		return ""
	}
	sub, err := token.Claims.GetSubject()
	if err != nil {
		return ""
	}
	return sub
}

var _ = errors.New // резерв для будущих обёрток

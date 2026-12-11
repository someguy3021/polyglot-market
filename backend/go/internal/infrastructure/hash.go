package infrastructure

import "golang.org/x/crypto/bcrypt"

// Bcrypt — cost 10, как у всех бекендов. Хэши в общей таблице хранятся с
// префиксом $2y$ (формат Laravel; сиды пишут именно его) — при записи
// нормализуем $2a$ → $2y$, при проверке наоборот.
type Bcrypt struct{}

const bcryptCost = 10

// Hash — bcrypt cost 10 с $2y$-префиксом (паритет spring4 AuthService.register).
func (Bcrypt) Hash(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	out := string(h)
	if len(out) > 4 && out[:4] == "$2a$" {
		out = "$2y$" + out[4:]
	}
	return out, nil
}

// Verify — читает $2a/$2b/$2y (хэши из любой из трёх реализаций):
// Go x/crypto не знает $2y$ — подменяем на $2a$ перед сверкой.
func (Bcrypt) Verify(password, hash string) bool {
	if len(hash) > 4 && hash[:4] == "$2y$" {
		hash = "$2a$" + hash[4:]
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

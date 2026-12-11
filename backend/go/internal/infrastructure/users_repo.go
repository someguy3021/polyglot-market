package infrastructure

import (
	"context"

	"polyglot-market/backend/go/internal/domain"
)

// UsersRepository — SQL-доступ к users общей схемы.
type UsersRepository struct{}

func NewUsersRepository() UsersRepository { return UsersRepository{} }

const userColumns = `id, email, password_hash, name, role::text, blocked, created_at`

func scanUser(row pgxRow) (domain.User, error) {
	var u domain.User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.Role, &u.Blocked, &u.CreatedAt)
	return u, err
}

// pgxRow — минимальный интерфейс QueryRow-результата (для хелпера сканирования).
type pgxRow interface{ Scan(dest ...any) error }

func (UsersRepository) FindByID(ctx context.Context, q Querier, id string) (domain.User, error) {
	u, err := scanUser(q.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1::uuid`, id))
	return u, err
}

func (UsersRepository) FindByEmail(ctx context.Context, q Querier, email string) (domain.User, error) {
	u, err := scanUser(q.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE email = $1`, email))
	return u, err
}

// Insert — роль уходит с явным кастом enum (паритет ?::user_role в spring4).
func (UsersRepository) Insert(ctx context.Context, q Querier, email, passwordHash, name, role string) error {
	_, err := q.Exec(ctx,
		`INSERT INTO users (email, password_hash, name, role) VALUES ($1, $2, $3, $4::user_role)`,
		email, passwordHash, name, role)
	return err
}

func (UsersRepository) UpdateRole(ctx context.Context, q Querier, id, role string) error {
	_, err := q.Exec(ctx, `UPDATE users SET role = $1::user_role, updated_at = now() WHERE id = $2::uuid`, role, id)
	return err
}

// Page — страница пользователей; role — опциональный фильтр (админ, GET /admin/users).
func (UsersRepository) Page(ctx context.Context, q Querier, limit, offset int, role *string) ([]domain.User, error) {
	sql := `SELECT ` + userColumns + ` FROM users`
	args := []any{}
	if role != nil {
		sql += ` WHERE role = $1::user_role ORDER BY created_at ASC LIMIT $2 OFFSET $3`
		args = append(args, *role, limit, offset)
	} else {
		sql += ` ORDER BY created_at ASC LIMIT $1 OFFSET $2`
		args = append(args, limit, offset)
	}
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (UsersRepository) Count(ctx context.Context, q Querier, role *string) (int, error) {
	sql := `SELECT count(*) FROM users`
	args := []any{}
	if role != nil {
		sql += ` WHERE role = $1::user_role`
		args = append(args, *role)
	}
	var n int
	if err := q.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

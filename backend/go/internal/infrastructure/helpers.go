package infrastructure

import (
	"errors"

	"github.com/jackc/pgx/v5"
)

// NotFoundRow — строки нет (pgx.ErrNoRows); сервисы решают, какой 404 отдать.
func NotFoundRow(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

// ErrNoRows — наружу, чтобы сервисы могли `errors.Is` без импорта pgx.
var ErrNoRows = pgx.ErrNoRows

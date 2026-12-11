// Package domain — сущности и правила предметной области (слой Clean, ADR-014):
// строки БД, формы контракта, контрактная ошибка, пагинация — ни от кого не зависят.
//
// Ошибка в формате контракта: { status, error, message, details? } — паритет
// spring4 ContractException (и NestJS/Laravel до него).
package domain

import (
	"math"
	"net/http"

	"github.com/google/uuid"
)

// Details — полевые ошибки валидации: поле → список сообщений.
type Details map[string][]string

// ContractError — единственный тип ошибки, который уходит клиенту в формате контракта.
// Поле ErrText с тегом "error": имя Error занято методом error-интерфейса.
type ContractError struct {
	Status  int     `json:"status"`
	ErrText string  `json:"error"`
	Message string  `json:"message"`
	Details Details `json:"details"`
}

func (e *ContractError) Error() string { return e.Message }

// Конструкторы — паритет фабрикам ContractException из spring4.
func ValidationErr(message string, details Details) *ContractError {
	return &ContractError{Status: http.StatusUnprocessableEntity, ErrText: "validation_error", Message: message, Details: details}
}

func Unprocessable(message string) *ContractError {
	return &ContractError{Status: http.StatusUnprocessableEntity, ErrText: "unprocessable", Message: message}
}

func Unauthorized(message string) *ContractError {
	return &ContractError{Status: http.StatusUnauthorized, ErrText: "unauthorized", Message: message}
}

func Forbidden(message string) *ContractError {
	return &ContractError{Status: http.StatusForbidden, ErrText: "forbidden", Message: message}
}

func NotFound(message string) *ContractError {
	return &ContractError{Status: http.StatusNotFound, ErrText: "not_found", Message: message}
}

func Conflict(message string) *ContractError {
	return &ContractError{Status: http.StatusConflict, ErrText: "conflict", Message: message}
}

// PageMeta — мета-блок пагинации контракта: { currentPage, lastPage, perPage, total }.
type PageMeta struct {
	CurrentPage int `json:"currentPage"`
	LastPage    int `json:"lastPage"`
	PerPage     int `json:"perPage"`
	Total       int `json:"total"`
}

// MetaOf — lastPage = max(1, ceil(total/perPage)), паритет PageMeta.of.
func MetaOf(total, page, perPage int) PageMeta {
	last := (total + perPage - 1) / perPage
	if last < 1 {
		last = 1
	}
	return PageMeta{CurrentPage: page, LastPage: last, PerPage: perPage, Total: total}
}

// PageResponse — конверт списка контракта: { data, meta }.
type PageResponse[T any] struct {
	Data []T      `json:"data"`
	Meta PageMeta `json:"meta"`
}

// Round2 — деньги numeric(10,2): квантование до копеек
// (паритет BigDecimal.setScale(2, HALF_UP) из spring4 на демо-диапазонах цен).
func Round2(v float64) float64 { return math.Round(v*100) / 100 }

// ParseUuid — паритет CatalogService.parseUuid: невалидный → 404 "Not found.".
func ParseUuid(raw string) (string, error) {
	if _, err := uuid.Parse(raw); err != nil {
		return "", NotFound("Not found.")
	}
	return raw, nil
}

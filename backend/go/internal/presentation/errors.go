package presentation

import (
	"errors"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"polyglot-market/backend/go/internal/domain"
)

// AbortWithContract — ошибка контракта → JSON { status, error, message, details? }.
func AbortWithContract(c *gin.Context, e *domain.ContractError) {
	c.AbortWithStatusJSON(e.Status, e)
}

// FailWithContract — то же, но без abort (в теле хендлера).
func FailWithContract(c *gin.Context, e *domain.ContractError) {
	c.JSON(e.Status, e)
}

// HandleError — единственный выход ошибок из хендлеров: *ContractError → её код,
// остальное → 500 internal (паритет ApiExceptionHandler).
func HandleError(c *gin.Context, err error) {
	var ce *domain.ContractError
	if errors.As(err, &ce) {
		FailWithContract(c, ce)
		return
	}
	c.JSON(http.StatusInternalServerError, &domain.ContractError{
		Status: 500, ErrText: "internal", Message: "Internal server error.",
	})
}

// BindJSON — тело запроса; ошибки валидации → 422 validation_error с details
// по json-тегам (паритет MethodArgumentNotValidException), битое тело → 422 без details.
func BindJSON(c *gin.Context, obj any) bool {
	if err := c.ShouldBindJSON(obj); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			c.JSON(http.StatusUnprocessableEntity, &domain.ContractError{
				Status:  422,
				ErrText: "validation_error",
				Message: "The given data was invalid.",
				Details: validationDetails(ve, obj),
			})
			return false
		}
		c.JSON(http.StatusUnprocessableEntity, &domain.ContractError{
			Status: 422, ErrText: "validation_error", Message: "The given data was invalid.",
		})
		return false
	}
	return true
}

// validationDetails — имена полей берём из json-тегов (паритет camelCase-полям spring);
// вложенные структуры обходим рекурсивно (адрес в POST /orders и т.п.).
func validationDetails(ve validator.ValidationErrors, obj any) domain.Details {
	out := domain.Details{}
	jsonNames := collectJSONNames(reflect.TypeOf(obj), map[string]string{})
	for _, fe := range ve {
		field := fe.Field()
		if name, ok := jsonNames[field]; ok {
			field = name
		}
		out[field] = append(out[field], fieldMessage(fe))
	}
	return out
}

// fieldMessage — человекочитаемое сообщение по тегу (паритет смыслу jakarta.validation).
func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "must not be blank"
	case "email":
		return "must be a well-formed email address"
	case "min":
		if fe.Param() != "" {
			return "size must be greater or equal to " + fe.Param()
		}
		return "must be greater or equal to 0"
	case "max":
		return "size must be less or equal to " + fe.Param()
	case "oneof":
		return "must be one of " + fe.Param()
	case "uuid":
		return "must be a valid UUID"
	default:
		return "is invalid"
	}
}

func collectJSONNames(t reflect.Type, seen map[string]string) map[string]string {
	out := seen
	if t == nil {
		return out
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return out
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if tag := f.Tag.Get("json"); tag != "" {
			name := strings.Split(tag, ",")[0]
			if name != "" && name != "-" {
				out[f.Name] = name
			}
		}
		// рекурсия в вложенные структуры (но не в map/slice примитивов)
		ft := f.Type
		if ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
		if ft.Kind() == reflect.Struct && !isTime(ft) {
			out = collectJSONNames(ft, out)
		}
	}
	return out
}

// isTime — time.Time не разворачиваем (у него нет json-полей контракта).
func isTime(t reflect.Type) bool {
	return t.PkgPath() == "time" && t.Name() == "Time"
}

// ---------- query-параметры ----------

// QueryInt — page/perPage: нечисловое или вне диапазона → 422 без details
// (паритет MethodArgumentTypeMismatch/HandlerMethodValidation).
func QueryInt(c *gin.Context, name string, def, min, max int) (int, bool) {
	raw := c.Query(name)
	if raw == "" {
		return def, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < min || n > max {
		FailWithContract(c, &domain.ContractError{
			Status: 422, ErrText: "validation_error", Message: "The given data was invalid.",
		})
		return 0, false
	}
	return n, true
}

// QueryFloat — price_min/price_max.
func QueryFloat(c *gin.Context, name string) (*float64, bool) {
	raw := c.Query(name)
	if raw == "" {
		return nil, true
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		FailWithContract(c, &domain.ContractError{
			Status: 422, ErrText: "validation_error", Message: "The given data was invalid.",
		})
		return nil, false
	}
	return &v, true
}

// QueryOneOf — строковый параметр из белого списка; пустой → nil (не задан).
func QueryOneOf(c *gin.Context, name string, allowed ...string) (*string, bool) {
	raw := c.Query(name)
	if raw == "" {
		return nil, true
	}
	for _, a := range allowed {
		if raw == a {
			v := raw
			return &v, true
		}
	}
	FailWithContract(c, &domain.ContractError{
		Status: 422, ErrText: "validation_error", Message: "The given data was invalid.",
	})
	return nil, false
}

// QueryStr — опциональная строка (category/seller/q).
func QueryStr(c *gin.Context, name string) *string {
	raw := c.Query(name)
	if raw == "" {
		return nil
	}
	return &raw
}

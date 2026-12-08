package apperr

import "net/http"

// AppError — ошибка приложения с HTTP-кодом и публичным сообщением.
type AppError struct {
	Code    int    // HTTP статус
	Message string // сообщение для клиента
	Err     error  // внутренняя ошибка (для логов)
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error { return e.Err }

func New(code int, msg string, err error) *AppError {
	return &AppError{Code: code, Message: msg, Err: err}
}

func BadRequest(msg string, err error) *AppError {
	return New(http.StatusBadRequest, msg, err)
}
func NotFound(msg string) *AppError {
	return New(http.StatusNotFound, msg, nil)
}
func Conflict(msg string, err error) *AppError {
	return New(http.StatusConflict, msg, err)
}
func Internal(err error) *AppError {
	return New(http.StatusInternalServerError, "internal server error", err)
}
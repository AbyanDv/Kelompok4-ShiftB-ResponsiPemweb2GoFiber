package apperror

import "fmt"

// AppError adalah error aplikasi yang membawa status HTTP dan pesan untuk klien.
type AppError struct {
	Status  int
	Message string
	Errors  map[string]string
	cause   error
}

func (e *AppError) Error() string {
	return e.Message
}

// Unwrap mengembalikan penyebab internal agar bisa di-log.
func (e *AppError) Unwrap() error {
	return e.cause
}

func BadRequest(msg string) *AppError {
	return &AppError{Status: 400, Message: msg}
}

func Unauthorized(msg string) *AppError {
	return &AppError{Status: 401, Message: msg}
}

func Forbidden(msg string) *AppError {
	return &AppError{Status: 403, Message: msg}
}

func NotFound(msg string) *AppError {
	return &AppError{Status: 404, Message: msg}
}

func Conflict(msg string) *AppError {
	return &AppError{Status: 409, Message: msg}
}

func Validation(errs map[string]string) *AppError {
	return &AppError{Status: 422, Message: "Validasi gagal", Errors: errs}
}

// Internal menyembunyikan detail error dari klien; cause hanya dipakai untuk logging.
func Internal(err error) *AppError {
	return &AppError{
		Status:  500,
		Message: "Terjadi kesalahan pada server",
		cause:   err,
	}
}

// DetailCause memudahkan error handler mencatat penyebab tanpa membocorkannya ke klien.
func (e *AppError) DetailCause() string {
	if e.cause == nil {
		return ""
	}
	return fmt.Sprintf("%v", e.cause)
}

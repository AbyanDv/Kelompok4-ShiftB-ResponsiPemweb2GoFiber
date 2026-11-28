package response

import (
	"reflect"

	"github.com/gofiber/fiber/v3"
)

// Body adalah format respons konsisten seluruh API.
type Body struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Data    any               `json:"data,omitempty"`
	Errors  map[string]string `json:"errors,omitempty"`
	Meta    *Meta             `json:"meta,omitempty"`
}

type Meta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

func OK(c fiber.Ctx, message string, data any) error {
	return c.Status(fiber.StatusOK).JSON(Body{Success: true, Message: message, Data: data})
}

func Created(c fiber.Ctx, message string, data any) error {
	return c.Status(fiber.StatusCreated).JSON(Body{Success: true, Message: message, Data: data})
}

// List memastikan slice nil tetap terkirim sebagai [] pada respons daftar.
func List(c fiber.Ctx, message string, data any, meta Meta) error {
	if data == nil || (reflect.ValueOf(data).Kind() == reflect.Slice && reflect.ValueOf(data).IsNil()) {
		data = []any{}
	}
	return c.Status(fiber.StatusOK).JSON(Body{Success: true, Message: message, Data: data, Meta: &meta})
}

func Fail(c fiber.Ctx, status int, message string, errs map[string]string) error {
	return c.Status(status).JSON(Body{Success: false, Message: message, Errors: errs})
}

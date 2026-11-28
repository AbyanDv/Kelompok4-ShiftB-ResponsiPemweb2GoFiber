package validation

import (
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"

	"simorg/internal/apperror"
)

var v = newValidator()

func newValidator() *validator.Validate {
	val := validator.New()
	// Nama field pada pesan mengikuti tag json, bukan nama field Go.
	val.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return fld.Name
		}
		return name
	})
	return val
}

// Struct mengembalikan nil bila valid, atau AppError 422 berisi pesan per field.
func Struct(s any) error {
	err := v.Struct(s)
	if err == nil {
		return nil
	}

	errs := map[string]string{}
	if invalid, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range invalid {
			errs[fe.Field()] = message(fe)
		}
	} else {
		errs["body"] = "tidak valid"
	}
	return apperror.Validation(errs)
}

func message(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "wajib diisi"
	case "email":
		return "format email tidak valid"
	case "min":
		if isStringKind(fe.Kind()) {
			return "minimal " + fe.Param() + " karakter"
		}
		return "minimal " + fe.Param()
	case "max":
		if isStringKind(fe.Kind()) {
			return "maksimal " + fe.Param() + " karakter"
		}
		return "maksimal " + fe.Param()
	case "oneof":
		return "harus salah satu dari: " + fe.Param()
	case "gt":
		return "harus lebih dari " + fe.Param()
	case "numeric":
		return "harus berupa angka"
	case "datetime":
		return "format tanggal harus YYYY-MM-DD"
	default:
		return "tidak valid"
	}
}

func isStringKind(k reflect.Kind) bool {
	return k == reflect.String
}

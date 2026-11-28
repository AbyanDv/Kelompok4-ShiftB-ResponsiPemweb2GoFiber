package validation

import (
	"testing"

	"simorg/internal/apperror"
)

type contohRequest struct {
	Nama  string `json:"nama" validate:"required,min=3"`
	Email string `json:"email" validate:"required,email"`
	Umur  uint   `json:"umur" validate:"gt=0"`
	Jenis string `json:"jenis" validate:"oneof=a b"`
}

func TestStructValid(t *testing.T) {
	if err := Struct(contohRequest{Nama: "Budi", Email: "budi@x.com", Umur: 1, Jenis: "a"}); err != nil {
		t.Fatalf("harus valid, dapat %v", err)
	}
}

func TestStructPesanIndonesia(t *testing.T) {
	err := Struct(contohRequest{Nama: "B", Email: "salah", Jenis: "c"})
	appErr, ok := err.(*apperror.AppError)
	if !ok {
		t.Fatalf("harus *apperror.AppError, dapat %T", err)
	}
	if appErr.Status != 422 {
		t.Fatalf("status harus 422, dapat %d", appErr.Status)
	}

	want := map[string]string{
		"nama":  "minimal 3 karakter",
		"email": "format email tidak valid",
		"umur":  "harus lebih dari 0",
		"jenis": "harus salah satu dari: a b",
	}
	for field, msg := range want {
		if appErr.Errors[field] != msg {
			t.Errorf("%s: mau %q, dapat %q", field, msg, appErr.Errors[field])
		}
	}
}

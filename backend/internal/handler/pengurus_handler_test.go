package handler_test

import (
	"fmt"
	"testing"

	"simorg/internal/model"
	"simorg/internal/testutil"
)

func buatDivisi(t *testing.T, env *testutil.Env, nama string) model.Divisi {
	t.Helper()
	divisi := model.Divisi{Nama: nama}
	if err := env.DB.Create(&divisi).Error; err != nil {
		t.Fatalf("gagal membuat divisi uji: %v", err)
	}
	return divisi
}

func payloadPengurus(nama, nim, jabatan, noHP string, divisiID uint) map[string]any {
	return map[string]any{
		"nama":      nama,
		"nim":       nim,
		"jabatan":   jabatan,
		"no_hp":     noHP,
		"divisi_id": divisiID,
	}
}

func buatPengurus(t *testing.T, env *testutil.Env, token, nama, nim, jabatan string, divisiID uint) uint {
	t.Helper()
	status, resp := env.Do(t, "POST", "/api/pengurus", token, payloadPengurus(nama, nim, jabatan, "", divisiID))
	harusStatus(t, status, 201, resp)
	data := dataObj(t, resp)
	id, ok := data["id"].(float64)
	if !ok {
		t.Fatalf("id tidak berupa angka: %v", data["id"])
	}
	return uint(id)
}

func harusStatus(t *testing.T, got, want int, resp map[string]any) {
	t.Helper()
	if got != want {
		t.Fatalf("status = %d, ingin %d; respons = %v", got, want, resp)
	}
}

func dataObj(t *testing.T, resp map[string]any) map[string]any {
	t.Helper()
	data, ok := resp["data"].(map[string]any)
	if !ok {
		t.Fatalf("data bukan objek: %v", resp["data"])
	}
	return data
}

func dataList(t *testing.T, resp map[string]any) []any {
	t.Helper()
	data, ok := resp["data"].([]any)
	if !ok {
		t.Fatalf("data bukan array: %v", resp["data"])
	}
	return data
}

func errorsObj(t *testing.T, resp map[string]any) map[string]any {
	t.Helper()
	errs, ok := resp["errors"].(map[string]any)
	if !ok {
		t.Fatalf("errors bukan objek: %v", resp["errors"])
	}
	return errs
}

func stringField(obj map[string]any, key string) string {
	value, _ := obj[key].(string)
	return value
}

func TestPengurusCRUDAdmin(t *testing.T) {
	env := testutil.NewEnv(t)
	admin := env.Token(t, model.RoleAdmin)
	divisi := buatDivisi(t, env, "Humas")

	status, resp := env.Do(t, "POST", "/api/pengurus", admin,
		payloadPengurus("Siti Aminah", "H1H024001", "Ketua", "", divisi.ID))
	harusStatus(t, status, 201, resp)
	data := dataObj(t, resp)
	if stringField(data, "nama") != "Siti Aminah" {
		t.Fatalf("nama create salah: %v", data["nama"])
	}
	relasi, ok := data["divisi"].(map[string]any)
	if !ok || stringField(relasi, "nama") != divisi.Nama {
		t.Fatalf("create tidak memuat divisi yang di-preload: %v", data["divisi"])
	}
	id := uint(data["id"].(float64))

	status, resp = env.Do(t, "GET", "/api/pengurus?page=1&limit=5", admin, nil)
	harusStatus(t, status, 200, resp)
	if items := dataList(t, resp); len(items) != 1 {
		t.Fatalf("jumlah list = %d, ingin 1", len(items))
	}
	meta, ok := resp["meta"].(map[string]any)
	if !ok || meta["total"].(float64) != 1 || meta["page"].(float64) != 1 || meta["limit"].(float64) != 5 {
		t.Fatalf("meta list salah: %v", resp["meta"])
	}

	status, resp = env.Do(t, "GET", fmt.Sprintf("/api/pengurus/%d", id), admin, nil)
	harusStatus(t, status, 200, resp)
	if stringField(dataObj(t, resp), "nim") != "H1H024001" {
		t.Fatalf("detail NIM salah: %v", resp["data"])
	}

	status, resp = env.Do(t, "PUT", fmt.Sprintf("/api/pengurus/%d", id), admin,
		payloadPengurus("Siti Aminah Update", "H1H024001", "Wakil Ketua", "", divisi.ID))
	harusStatus(t, status, 200, resp)
	data = dataObj(t, resp)
	if stringField(data, "nama") != "Siti Aminah Update" || stringField(data, "jabatan") != "Wakil Ketua" {
		t.Fatalf("update tidak tersimpan: %v", data)
	}
	if relasi, ok = data["divisi"].(map[string]any); !ok || stringField(relasi, "nama") != divisi.Nama {
		t.Fatalf("update tidak memuat divisi: %v", data["divisi"])
	}

	status, resp = env.Do(t, "DELETE", fmt.Sprintf("/api/pengurus/%d", id), admin, nil)
	harusStatus(t, status, 200, resp)

	status, resp = env.Do(t, "GET", fmt.Sprintf("/api/pengurus/%d", id), admin, nil)
	harusStatus(t, status, 404, resp)
}

func TestPengurusHakAkses(t *testing.T) {
	env := testutil.NewEnv(t)
	admin := env.Token(t, model.RoleAdmin)
	user := env.Token(t, model.RoleUser)
	divisi := buatDivisi(t, env, "Humas")
	id := buatPengurus(t, env, admin, "Siti Aminah", "H1H024001", "Ketua", divisi.ID)

	status, resp := env.Do(t, "POST", "/api/pengurus", user,
		payloadPengurus("Budi Santoso", "H1H024002", "Staf", "", divisi.ID))
	harusStatus(t, status, 403, resp)

	status, resp = env.Do(t, "PUT", fmt.Sprintf("/api/pengurus/%d", id), user,
		payloadPengurus("Budi Santoso", "H1H024002", "Staf", "", divisi.ID))
	harusStatus(t, status, 403, resp)

	status, resp = env.Do(t, "DELETE", fmt.Sprintf("/api/pengurus/%d", id), user, nil)
	harusStatus(t, status, 403, resp)

	status, resp = env.Do(t, "GET", "/api/pengurus", user, nil)
	harusStatus(t, status, 200, resp)
	status, resp = env.Do(t, "GET", fmt.Sprintf("/api/pengurus/%d", id), user, nil)
	harusStatus(t, status, 200, resp)

	status, resp = env.Do(t, "GET", "/api/pengurus", "", nil)
	harusStatus(t, status, 401, resp)
	status, resp = env.Do(t, "GET", fmt.Sprintf("/api/pengurus/%d", id), "", nil)
	harusStatus(t, status, 401, resp)
	status, resp = env.Do(t, "POST", "/api/pengurus", "", payloadPengurus("Budi", "H1H024003", "Staf", "", divisi.ID))
	harusStatus(t, status, 401, resp)
}

func TestPengurusValidasiDanKonflik(t *testing.T) {
	env := testutil.NewEnv(t)
	admin := env.Token(t, model.RoleAdmin)
	divisi := buatDivisi(t, env, "Humas")

	status, resp := env.Do(t, "POST", "/api/pengurus", admin, map[string]any{})
	harusStatus(t, status, 422, resp)
	errs := errorsObj(t, resp)
	for _, field := range []string{"nama", "nim", "jabatan", "divisi_id"} {
		if _, ok := errs[field]; !ok {
			t.Fatalf("errors tidak memuat %s: %v", field, errs)
		}
	}

	id := buatPengurus(t, env, admin, "Siti Aminah", "H1H024001", "Ketua", divisi.ID)

	status, resp = env.Do(t, "POST", "/api/pengurus", admin,
		payloadPengurus("Budi Santoso", "H1H024001", "Staf", "", divisi.ID))
	harusStatus(t, status, 409, resp)

	status, resp = env.Do(t, "POST", "/api/pengurus", admin,
		payloadPengurus("Budi Santoso", "H1H024002", "Staf", "", 9999))
	harusStatus(t, status, 422, resp)
	if stringField(errorsObj(t, resp), "divisi_id") != "divisi tidak ditemukan" {
		t.Fatalf("pesan divisi_id salah: %v", resp["errors"])
	}

	status, resp = env.Do(t, "GET", "/api/pengurus/abc", admin, nil)
	harusStatus(t, status, 400, resp)

	status, resp = env.Do(t, "GET", fmt.Sprintf("/api/pengurus/%d", id+999), admin, nil)
	harusStatus(t, status, 404, resp)
}

func TestPengurusFilterDanPencarian(t *testing.T) {
	env := testutil.NewEnv(t)
	admin := env.Token(t, model.RoleAdmin)
	humas := buatDivisi(t, env, "Humas")
	it := buatDivisi(t, env, "IT")

	buatPengurus(t, env, admin, "Siti Aminah", "A00111", "Ketua", humas.ID)
	buatPengurus(t, env, admin, "Siti Nurhaliza", "A00222", "Staf", it.ID)
	buatPengurus(t, env, admin, "Budi Santoso", "A00333", "Staf", humas.ID)

	status, resp := env.Do(t, "GET", "/api/pengurus?search=siti", admin, nil)
	harusStatus(t, status, 200, resp)
	if items := dataList(t, resp); len(items) != 2 {
		t.Fatalf("pencarian siti = %d data, ingin 2", len(items))
	}

	status, resp = env.Do(t, "GET", fmt.Sprintf("/api/pengurus?divisi_id=%d", humas.ID), admin, nil)
	harusStatus(t, status, 200, resp)
	if items := dataList(t, resp); len(items) != 2 {
		t.Fatalf("filter divisi = %d data, ingin 2", len(items))
	}

	status, resp = env.Do(t, "GET", fmt.Sprintf("/api/pengurus?search=siti&divisi_id=%d", humas.ID), admin, nil)
	harusStatus(t, status, 200, resp)
	items := dataList(t, resp)
	if len(items) != 1 {
		t.Fatalf("search + filter = %d data, ingin 1", len(items))
	}
	item, ok := items[0].(map[string]any)
	if !ok || stringField(item, "nama") != "Siti Aminah" {
		t.Fatalf("hasil search + filter salah: %v", items[0])
	}
}

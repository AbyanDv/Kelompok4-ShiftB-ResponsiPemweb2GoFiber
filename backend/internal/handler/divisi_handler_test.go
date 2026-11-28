package handler_test

import (
	"testing"

	"simorg/internal/model"
	"simorg/internal/testutil"
)

func TestDivisiCRUDSebagaiAdmin(t *testing.T) {
	env := testutil.NewEnv(t)
	admin := env.Token(t, model.RoleAdmin)

	// Create.
	status, resp := env.Do(t, "POST", "/api/divisi", admin, map[string]any{
		"nama": "Humas", "deskripsi": "Hubungan masyarakat",
	})
	if status != 201 {
		t.Fatalf("create mau 201, dapat %d: %#v", status, resp)
	}
	// List + meta.
	status, resp = env.Do(t, "GET", "/api/divisi?page=1&limit=5&search=hum", admin, nil)
	if status != 200 {
		t.Fatalf("list mau 200, dapat %d", status)
	}
	meta := resp["meta"].(map[string]any)
	if meta["total"].(float64) != 1 || meta["total_pages"].(float64) != 1 {
		t.Errorf("meta tidak sesuai: %#v", meta)
	}

	// Detail.
	status, resp = env.Do(t, "GET", "/api/divisi/1", admin, nil)
	if status != 200 || dataMap(t, resp)["nama"] != "Humas" {
		t.Errorf("detail tidak sesuai, status %d: %#v", status, resp)
	}

	// Update.
	status, resp = env.Do(t, "PUT", "/api/divisi/1", admin, map[string]any{
		"nama": "Humas", "deskripsi": "Diperbarui",
	})
	if status != 200 || dataMap(t, resp)["deskripsi"] != "Diperbarui" {
		t.Errorf("update tidak sesuai, status %d: %#v", status, resp)
	}

	// Delete.
	status, _ = env.Do(t, "DELETE", "/api/divisi/1", admin, nil)
	if status != 200 {
		t.Errorf("delete mau 200, dapat %d", status)
	}
	status, _ = env.Do(t, "GET", "/api/divisi/1", admin, nil)
	if status != 404 {
		t.Errorf("detail setelah hapus mau 404, dapat %d", status)
	}
}

func TestDivisiUserTidakBolehUbah(t *testing.T) {
	env := testutil.NewEnv(t)
	admin := env.Token(t, model.RoleAdmin)
	user := env.Token(t, model.RoleUser)

	status, _ := env.Do(t, "POST", "/api/divisi", admin, map[string]any{"nama": "Humas"})
	if status != 201 {
		t.Fatalf("create admin mau 201, dapat %d", status)
	}

	status, _ = env.Do(t, "POST", "/api/divisi", user, map[string]any{"nama": "Baru"})
	if status != 403 {
		t.Errorf("create user mau 403, dapat %d", status)
	}
	status, _ = env.Do(t, "PUT", "/api/divisi/1", user, map[string]any{"nama": "Ubah"})
	if status != 403 {
		t.Errorf("update user mau 403, dapat %d", status)
	}
	status, _ = env.Do(t, "DELETE", "/api/divisi/1", user, nil)
	if status != 403 {
		t.Errorf("delete user mau 403, dapat %d", status)
	}

	// Data tidak berubah dan tetap ada.
	status, resp := env.Do(t, "GET", "/api/divisi/1", user, nil)
	if status != 200 || dataMap(t, resp)["nama"] != "Humas" {
		t.Errorf("data divisi berubah setelah aksi user: status %d %#v", status, resp)
	}
}

func TestDivisiValidasiDanPagination(t *testing.T) {
	env := testutil.NewEnv(t)
	admin := env.Token(t, model.RoleAdmin)

	status, resp := env.Do(t, "POST", "/api/divisi", admin, map[string]any{"nama": "H"})
	if status != 422 {
		t.Fatalf("validasi mau 422, dapat %d: %#v", status, resp)
	}
	errs := resp["errors"].(map[string]any)
	if errs["nama"] != "minimal 3 karakter" {
		t.Errorf("pesan validasi nama tidak sesuai: %#v", errs)
	}

	for _, nama := range []string{"Satu", "Dua", "Tiga"} {
		if status, _ := env.Do(t, "POST", "/api/divisi", admin, map[string]any{"nama": nama}); status != 201 {
			t.Fatalf("create %s mau 201, dapat %d", nama, status)
		}
	}

	status, resp = env.Do(t, "GET", "/api/divisi?page=2&limit=2", admin, nil)
	if status != 200 {
		t.Fatalf("list mau 200, dapat %d", status)
	}
	meta := resp["meta"].(map[string]any)
	if meta["total"].(float64) != 3 || meta["total_pages"].(float64) != 2 || meta["page"].(float64) != 2 {
		t.Errorf("meta pagination tidak sesuai: %#v", meta)
	}
	items := resp["data"].([]any)
	if len(items) != 1 {
		t.Errorf("halaman 2 limit 2 harus 1 item, dapat %d", len(items))
	}
}

package handler_test

import (
	"fmt"
	"testing"

	"simorg/internal/model"
	"simorg/internal/testutil"
)

// Helper khusus test kegiatan diberi prefix keg agar tidak bentrok dengan test pengurus.

func kegLogin(t *testing.T, env *testutil.Env, email, password string) (string, uint) {
	t.Helper()
	status, resp := env.Do(t, "POST", "/api/auth/login", "", map[string]any{
		"email": email, "password": password,
	})
	kegHarusStatus(t, status, 200, resp)
	data := kegData(t, resp)
	token, _ := data["token"].(string)
	user, ok := data["user"].(map[string]any)
	if !ok || token == "" {
		t.Fatalf("data login tidak lengkap: %v", data)
	}
	id, ok := user["id"].(float64)
	if !ok {
		t.Fatalf("id user login bukan angka: %v", user["id"])
	}
	return token, uint(id)
}

func kegDivisi(t *testing.T, env *testutil.Env, nama string) model.Divisi {
	t.Helper()
	divisi := model.Divisi{Nama: nama}
	if err := env.DB.Create(&divisi).Error; err != nil {
		t.Fatalf("gagal membuat divisi uji: %v", err)
	}
	return divisi
}

func kegPayload(judul, lokasi, tanggal, status string, divisiID uint) map[string]any {
	return map[string]any{
		"judul":     judul,
		"deskripsi": "Deskripsi " + judul,
		"lokasi":    lokasi,
		"tanggal":   tanggal,
		"status":    status,
		"divisi_id": divisiID,
	}
}

func kegBuat(t *testing.T, env *testutil.Env, token, judul, lokasi, tanggal, status string, divisiID uint) uint {
	t.Helper()
	statusCode, resp := env.Do(t, "POST", "/api/kegiatan", token,
		kegPayload(judul, lokasi, tanggal, status, divisiID))
	kegHarusStatus(t, statusCode, 201, resp)
	id, ok := kegData(t, resp)["id"].(float64)
	if !ok {
		t.Fatalf("id kegiatan bukan angka: %v", resp["data"])
	}
	return uint(id)
}

func kegHarusStatus(t *testing.T, got, want int, resp map[string]any) {
	t.Helper()
	if got != want {
		t.Fatalf("status = %d, ingin %d; respons = %v", got, want, resp)
	}
}

func kegData(t *testing.T, resp map[string]any) map[string]any {
	t.Helper()
	data, ok := resp["data"].(map[string]any)
	if !ok {
		t.Fatalf("data bukan objek: %v", resp["data"])
	}
	return data
}

func kegList(t *testing.T, resp map[string]any) []any {
	t.Helper()
	data, ok := resp["data"].([]any)
	if !ok {
		t.Fatalf("data bukan array: %v", resp["data"])
	}
	return data
}

func kegErrors(t *testing.T, resp map[string]any) map[string]any {
	t.Helper()
	errs, ok := resp["errors"].(map[string]any)
	if !ok {
		t.Fatalf("errors bukan objek: %v", resp["errors"])
	}
	return errs
}

func kegString(obj map[string]any, key string) string {
	value, _ := obj[key].(string)
	return value
}

func TestKegiatanCRUDUserDanAdmin(t *testing.T) {
	env := testutil.NewEnv(t)
	admin, _ := kegLogin(t, env, "admin@simorg.test", "Admin12345!")
	user, userID := kegLogin(t, env, "user@simorg.test", "User12345!")
	divisi := kegDivisi(t, env, "Humas")

	status, resp := env.Do(t, "POST", "/api/kegiatan", user,
		kegPayload("Rapat Pleno", "Aula", "2026-12-05", model.StatusRencana, divisi.ID))
	kegHarusStatus(t, status, 201, resp)
	data := kegData(t, resp)
	if got := uint(data["dibuat_oleh"].(float64)); got != userID {
		t.Fatalf("dibuat_oleh = %d, ingin %d", got, userID)
	}
	if relasi, ok := data["divisi"].(map[string]any); !ok || kegString(relasi, "nama") != divisi.Nama {
		t.Fatalf("create tidak memuat divisi ter-preload: %v", data["divisi"])
	}
	id := uint(data["id"].(float64))

	status, resp = env.Do(t, "GET", "/api/kegiatan?page=1&limit=10", user, nil)
	kegHarusStatus(t, status, 200, resp)
	if items := kegList(t, resp); len(items) != 1 {
		t.Fatalf("jumlah list = %d, ingin 1", len(items))
	}
	meta, ok := resp["meta"].(map[string]any)
	if !ok || meta["total"].(float64) != 1 || meta["page"].(float64) != 1 || meta["limit"].(float64) != 10 {
		t.Fatalf("meta list salah: %v", resp["meta"])
	}

	status, resp = env.Do(t, "GET", fmt.Sprintf("/api/kegiatan/%d", id), user, nil)
	kegHarusStatus(t, status, 200, resp)
	if kegString(kegData(t, resp), "judul") != "Rapat Pleno" {
		t.Fatalf("detail judul salah: %v", resp["data"])
	}

	status, resp = env.Do(t, "PUT", fmt.Sprintf("/api/kegiatan/%d", id), user,
		kegPayload("Rapat Pleno 1", "Aula", "2026-12-06", model.StatusBerjalan, divisi.ID))
	kegHarusStatus(t, status, 200, resp)
	data = kegData(t, resp)
	if kegString(data, "judul") != "Rapat Pleno 1" || kegString(data, "status") != model.StatusBerjalan {
		t.Fatalf("update tidak tersimpan: %v", data)
	}
	if got := uint(data["dibuat_oleh"].(float64)); got != userID {
		t.Fatalf("dibuat_oleh berubah saat update: %d, ingin %d", got, userID)
	}
	if relasi, ok := data["divisi"].(map[string]any); !ok || kegString(relasi, "nama") != divisi.Nama {
		t.Fatalf("update tidak memuat divisi: %v", data["divisi"])
	}

	status, resp = env.Do(t, "DELETE", fmt.Sprintf("/api/kegiatan/%d", id), user, nil)
	kegHarusStatus(t, status, 403, resp)
	status, resp = env.Do(t, "GET", fmt.Sprintf("/api/kegiatan/%d", id), user, nil)
	kegHarusStatus(t, status, 200, resp)

	status, resp = env.Do(t, "DELETE", fmt.Sprintf("/api/kegiatan/%d", id), admin, nil)
	kegHarusStatus(t, status, 200, resp)
	status, resp = env.Do(t, "GET", fmt.Sprintf("/api/kegiatan/%d", id), admin, nil)
	kegHarusStatus(t, status, 404, resp)
}

func TestKegiatanTanpaToken(t *testing.T) {
	env := testutil.NewEnv(t)
	admin, _ := kegLogin(t, env, "admin@simorg.test", "Admin12345!")
	divisi := kegDivisi(t, env, "Humas")
	id := kegBuat(t, env, admin, "Rapat Pleno", "Aula", "2026-12-05", model.StatusRencana, divisi.ID)

	status, resp := env.Do(t, "GET", "/api/kegiatan", "", nil)
	kegHarusStatus(t, status, 401, resp)
	status, resp = env.Do(t, "GET", fmt.Sprintf("/api/kegiatan/%d", id), "", nil)
	kegHarusStatus(t, status, 401, resp)
	status, resp = env.Do(t, "POST", "/api/kegiatan", "",
		kegPayload("Rapat Pleno 2", "Aula", "2026-12-06", model.StatusRencana, divisi.ID))
	kegHarusStatus(t, status, 401, resp)
	status, resp = env.Do(t, "PUT", fmt.Sprintf("/api/kegiatan/%d", id), "",
		kegPayload("Rapat Pleno 3", "Aula", "2026-12-07", model.StatusRencana, divisi.ID))
	kegHarusStatus(t, status, 401, resp)
	status, resp = env.Do(t, "DELETE", fmt.Sprintf("/api/kegiatan/%d", id), "", nil)
	kegHarusStatus(t, status, 401, resp)
}

func TestKegiatanValidasi(t *testing.T) {
	env := testutil.NewEnv(t)
	admin, _ := kegLogin(t, env, "admin@simorg.test", "Admin12345!")
	divisi := kegDivisi(t, env, "Humas")

	status, resp := env.Do(t, "POST", "/api/kegiatan", admin, map[string]any{})
	kegHarusStatus(t, status, 422, resp)
	errs := kegErrors(t, resp)
	for _, field := range []string{"judul", "lokasi", "tanggal", "status", "divisi_id"} {
		if _, ok := errs[field]; !ok {
			t.Fatalf("errors tidak memuat %s: %v", field, errs)
		}
	}

	status, resp = env.Do(t, "POST", "/api/kegiatan", admin,
		kegPayload("Rapat Pleno", "Aula", "5-12-2026", model.StatusRencana, divisi.ID))
	kegHarusStatus(t, status, 422, resp)
	if kegString(kegErrors(t, resp), "tanggal") != "format tanggal harus YYYY-MM-DD" {
		t.Fatalf("pesan tanggal salah: %v", resp["errors"])
	}

	status, resp = env.Do(t, "POST", "/api/kegiatan", admin,
		kegPayload("Rapat Pleno", "Aula", "2026-12-05", "dibatalkan", divisi.ID))
	kegHarusStatus(t, status, 422, resp)
	if _, ok := kegErrors(t, resp)["status"]; !ok {
		t.Fatalf("status di luar enum tidak divalidasi: %v", resp["errors"])
	}

	status, resp = env.Do(t, "POST", "/api/kegiatan", admin,
		kegPayload("Rapat Pleno", "Aula", "2026-12-05", model.StatusRencana, 9999))
	kegHarusStatus(t, status, 422, resp)
	if kegString(kegErrors(t, resp), "divisi_id") != "divisi tidak ditemukan" {
		t.Fatalf("pesan divisi_id salah: %v", resp["errors"])
	}

	status, resp = env.Do(t, "GET", "/api/kegiatan/abc", admin, nil)
	kegHarusStatus(t, status, 400, resp)

	status, resp = env.Do(t, "GET", "/api/kegiatan/9999", admin, nil)
	kegHarusStatus(t, status, 404, resp)

	status, resp = env.Do(t, "GET", "/api/kegiatan?divisi_id=abc", admin, nil)
	kegHarusStatus(t, status, 400, resp)

	status, resp = env.Do(t, "GET", "/api/kegiatan?status=ngawur", admin, nil)
	kegHarusStatus(t, status, 422, resp)
	if _, ok := kegErrors(t, resp)["status"]; !ok {
		t.Fatalf("filter status tidak valid tidak divalidasi: %v", resp["errors"])
	}
}

func TestKegiatanFilterDanPencarian(t *testing.T) {
	env := testutil.NewEnv(t)
	admin, _ := kegLogin(t, env, "admin@simorg.test", "Admin12345!")
	humas := kegDivisi(t, env, "Humas")
	it := kegDivisi(t, env, "IT")

	kegBuat(t, env, admin, "Rapat Pleno", "Aula", "2026-12-01", model.StatusRencana, humas.ID)
	kegBuat(t, env, admin, "Rapat Evaluasi", "Ruang Rapat", "2026-12-02", model.StatusSelesai, it.ID)
	kegBuat(t, env, admin, "Kerja Bakti", "Aula", "2026-12-03", model.StatusBerjalan, humas.ID)
	kegBuat(t, env, admin, "Seminar Teknologi", "Gedung B", "2026-12-04", model.StatusSelesai, it.ID)

	status, resp := env.Do(t, "GET", "/api/kegiatan?search=rapat", admin, nil)
	kegHarusStatus(t, status, 200, resp)
	if items := kegList(t, resp); len(items) != 2 {
		t.Fatalf("pencarian rapat = %d data, ingin 2", len(items))
	}

	status, resp = env.Do(t, "GET", "/api/kegiatan?search=aula", admin, nil)
	kegHarusStatus(t, status, 200, resp)
	if items := kegList(t, resp); len(items) != 2 {
		t.Fatalf("pencarian lokasi aula = %d data, ingin 2", len(items))
	}

	status, resp = env.Do(t, "GET", "/api/kegiatan?status=selesai", admin, nil)
	kegHarusStatus(t, status, 200, resp)
	if items := kegList(t, resp); len(items) != 2 {
		t.Fatalf("filter status selesai = %d data, ingin 2", len(items))
	}

	status, resp = env.Do(t, "GET", fmt.Sprintf("/api/kegiatan?divisi_id=%d", humas.ID), admin, nil)
	kegHarusStatus(t, status, 200, resp)
	if items := kegList(t, resp); len(items) != 2 {
		t.Fatalf("filter divisi humas = %d data, ingin 2", len(items))
	}

	status, resp = env.Do(t, "GET",
		fmt.Sprintf("/api/kegiatan?search=rapat&status=selesai&divisi_id=%d", it.ID), admin, nil)
	kegHarusStatus(t, status, 200, resp)
	items := kegList(t, resp)
	if len(items) != 1 {
		t.Fatalf("search + status + divisi = %d data, ingin 1", len(items))
	}
	item, ok := items[0].(map[string]any)
	if !ok || kegString(item, "judul") != "Rapat Evaluasi" {
		t.Fatalf("hasil filter gabungan salah: %v", items[0])
	}

	status, resp = env.Do(t, "GET", "/api/kegiatan?page=1&limit=2", admin, nil)
	kegHarusStatus(t, status, 200, resp)
	meta, ok := resp["meta"].(map[string]any)
	if !ok || meta["total"].(float64) != 4 || meta["total_pages"].(float64) != 2 {
		t.Fatalf("meta pagination salah: %v", resp["meta"])
	}
	// Urutan default tanggal DESC, id DESC.
	first, ok := kegList(t, resp)[0].(map[string]any)
	if !ok || kegString(first, "judul") != "Seminar Teknologi" {
		t.Fatalf("urutan default salah, data pertama: %v", first)
	}
}

package handler_test

import (
	"testing"

	"simorg/internal/model"
	"simorg/internal/testutil"
)

func dataMap(t *testing.T, resp map[string]any) map[string]any {
	t.Helper()
	data, ok := resp["data"].(map[string]any)
	if !ok {
		t.Fatalf("respons tidak memiliki objek data: %#v", resp)
	}
	return data
}

func TestAuthRegisterLoginProfile(t *testing.T) {
	env := testutil.NewEnv(t)

	// Register sukses, role selalu user walau klien mengirim role admin.
	status, resp := env.Do(t, "POST", "/api/auth/register", "", map[string]any{
		"nama":     "Budi",
		"email":    "budi@x.com",
		"password": "rahasia123",
		"role":     "admin",
	})
	if status != 201 {
		t.Fatalf("register mau 201, dapat %d: %#v", status, resp)
	}
	data := dataMap(t, resp)
	if data["role"] != model.RoleUser {
		t.Errorf("role register harus user, dapat %v", data["role"])
	}
	if _, ada := data["password"]; ada {
		t.Error("password tidak boleh ada di respons")
	}

	// Email duplikat.
	status, _ = env.Do(t, "POST", "/api/auth/register", "", map[string]any{
		"nama": "Budi Lain", "email": "budi@x.com", "password": "rahasia123",
	})
	if status != 409 {
		t.Errorf("register duplikat mau 409, dapat %d", status)
	}

	// Login salah.
	status, _ = env.Do(t, "POST", "/api/auth/login", "", map[string]any{
		"email": "budi@x.com", "password": "salah",
	})
	if status != 401 {
		t.Errorf("login salah mau 401, dapat %d", status)
	}

	// Login benar.
	status, resp = env.Do(t, "POST", "/api/auth/login", "", map[string]any{
		"email": "budi@x.com", "password": "rahasia123",
	})
	if status != 200 {
		t.Fatalf("login mau 200, dapat %d: %#v", status, resp)
	}
	login := dataMap(t, resp)
	token, _ := login["token"].(string)
	if token == "" {
		t.Fatal("token login kosong")
	}
	user := login["user"].(map[string]any)
	if _, ada := user["password"]; ada {
		t.Error("password tidak boleh ada di respons login")
	}

	// Profil tanpa token & dengan token.
	status, _ = env.Do(t, "GET", "/api/auth/profile", "", nil)
	if status != 401 {
		t.Errorf("profil tanpa token mau 401, dapat %d", status)
	}

	status, resp = env.Do(t, "GET", "/api/auth/profile", token, nil)
	if status != 200 {
		t.Fatalf("profil mau 200, dapat %d: %#v", status, resp)
	}
	if dataMap(t, resp)["email"] != "budi@x.com" {
		t.Error("email profil tidak sesuai")
	}
}

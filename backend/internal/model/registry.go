package model

// Role yang tersedia pada aplikasi.
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

var registry []any

// Register mendaftarkan model agar ikut AutoMigrate. Dipanggil di init() tiap file model.
func Register(models ...any) {
	registry = append(registry, models...)
}

func Registered() []any {
	return registry
}

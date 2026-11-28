//go:build tools

package tools

import (
	_ "github.com/glebarez/sqlite"
	_ "github.com/go-playground/validator/v10"
	_ "github.com/golang-jwt/jwt/v5"
	_ "github.com/gofiber/fiber/v3"
	_ "github.com/joho/godotenv"
	_ "golang.org/x/crypto/bcrypt"
	_ "gorm.io/driver/mysql"
	_ "gorm.io/driver/postgres"
	_ "gorm.io/gorm"
)

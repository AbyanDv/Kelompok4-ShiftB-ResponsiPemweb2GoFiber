package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims adalah isi token JWT aplikasi.
type Claims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken membuat token HS256 beserta masa berlakunya dalam detik.
func GenerateToken(userID uint, role, secret string, expireHours int) (token string, expiresIn int64, err error) {
	now := time.Now()
	exp := now.Add(time.Duration(expireHours) * time.Hour)

	claims := &Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		return "", 0, err
	}

	return signed, int64(exp.Sub(now).Seconds()), nil
}

// ParseToken memvalidasi tanda tangan HS256 dan masa berlaku token.
func ParseToken(token, secret string) (*Claims, error) {
	claims := &Claims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return nil, err
	}
	if !parsed.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}

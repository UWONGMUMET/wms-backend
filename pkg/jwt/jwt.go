package jwt

import (
	"fmt"
	"time"

	"wms-backend/internal/entity"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   entity.Role `json:"role"`
	jwt.RegisteredClaims
}

type JWTHelper struct {
	secretKey []byte
	accessExpiryHrs int
	refreshExpiryDays int
}

func NewJWTHelper(secret string, accessHrs, refreshDays int) *JWTHelper {
	return &JWTHelper{
		secretKey: []byte(secret),
		accessExpiryHrs: accessHrs,
		refreshExpiryDays: refreshDays,
	}
}

func (j *JWTHelper) GenerateAccessToken(user *entity.User) (string, error) {
	claims := &Claims{
		UserID: user.ID,
		Email: user.Email,
		Role: user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(j.accessExpiryHrs) *time.Hour)),
			IssuedAt: jwt.NewNumericDate(time.Now()),
			Issuer: "wms-backend",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secretKey)
}

func (j *JWTHelper) GenerateRefreshToken(user *entity.User) (string, error) {
	claims := &Claims{
		UserID: user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().AddDate(0, 0, j.refreshExpiryDays)),
			IssuedAt: jwt.NewNumericDate(time.Now()),
			Issuer: "wms-backend",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secretKey)
}

func (j *JWTHelper) ValidateAccessToken(tokenStr string) (*Claims, error) {
	return j.parseToken(tokenStr)
}

func (j *JWTHelper) ValidateRefreshToken(tokenStr string) (*Claims, error) {
	return j.parseToken(tokenStr)
}

func (j *JWTHelper) parseToken(tokenStr string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(
        tokenStr,
        &Claims{},
        func(token *jwt.Token) (interface{}, error) {
            // Validasi signing method
            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
            }
            return j.secretKey, nil
        },
    )
    if err != nil {
        return nil, fmt.Errorf("parse token: %w", err)
    }

    claims, ok := token.Claims.(*Claims)
    if !ok || !token.Valid {
        return nil, entity.ErrTokenInvalid
    }

    return claims, nil
}
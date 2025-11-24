package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/ubah-ebuka/go_project_boilerplate/config"
)

type UserClaims struct {
	UserId string `json:"user_id"`
	jwt.RegisteredClaims
}

func GenerateJwtToken(userId string) (string, error) {
	expirationTime := time.Now().Add(config.Env.JwtExpiration * time.Hour)
	claims := &UserClaims{
		UserId: userId,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   userId,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	tokenString, err := token.SignedString(config.Env.JwtSecret)

	if err != nil {
		config.Log.Error("Failed to create JWT Token")
		return "", err
	}

	return tokenString, nil
}

func ValidateJwtToken(tokenString string) (string, error) {
	token, err := jwt.ParseWithClaims(tokenString, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected jwt signing method, %v", token.Header["alg"])
		}

		return config.Env.JwtSecret, nil
	})

	if err != nil || !token.Valid {
		return "", fmt.Errorf("unauthorized or invalid token")
	}

	claims, ok := token.Claims.(*UserClaims)

	if !ok {
		return "", fmt.Errorf("unable to retrieve jwt User")
	}

	return claims.UserId, nil
}

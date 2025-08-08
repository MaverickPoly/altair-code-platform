package utils

import (
	"github.com/golang-jwt/jwt/v4"
	"os"
	"time"
)

var JWT_SECRET = os.Getenv("JWT_SECRET")

func GenerateToken(userID uint) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 24 * 7).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JWT_SECRET)
}

func ValidateJWT(tokenString string) (*jwt.Token, jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		return JWT_SECRET, nil
	})

	if err != nil || !token.Valid {
		return nil, nil, err
	}

	claims := token.Claims.(jwt.MapClaims)
	return token, claims, nil
}

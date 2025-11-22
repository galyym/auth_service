package jwt

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt"
)

func GenerateJwt(email, userId, role string) (string, error) {
	secret := os.Getenv("TOKEN_SECRET")
	jwtExpireSeconds, _ := strconv.Atoi(os.Getenv("JWT_EXPIRE"))

	claims := jwt.MapClaims{
		"email":   email,
		"user_id": userId,
		"role":    role,
		"exp":     time.Now().Add(time.Second * time.Duration(jwtExpireSeconds)).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	fmt.Println("Generating token with secret:", secret)
	return token.SignedString([]byte(secret))
}

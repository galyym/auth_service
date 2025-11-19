package jwt

import (
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt"
)

var (
	JwtSecret           = os.Getenv("JWT_SECRET")
	JwtExpireSeconds, _ = strconv.Atoi(os.Getenv("JWT_EXPIRE"))
)

func GenerateJwt(email, userId, role string) (string, error) {
	claims := jwt.MapClaims{
		"email": email,
		//"userId":    userId,
		"role": role,
		"exp":  time.Now().Add(time.Second * time.Duration(JwtExpireSeconds)).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(JwtSecret))
}

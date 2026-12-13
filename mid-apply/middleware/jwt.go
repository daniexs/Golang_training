package customMiddleware

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type CustomClaim struct {
	Username string `json:"username"`
	UserID   int64  `json:"user_id"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func GenerateToken(usn string, usrID int64, role string) (string, error) {
	claims := CustomClaim{
		Username: usn,
		UserID:   usrID,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

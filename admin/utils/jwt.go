package util

import (
	"fmt"
	"sui-admin/pkg/setting"
	"time"

	jwt "github.com/dgrijalva/jwt-go"
)

var jwtSecret = []byte(setting.JwtSecret)

type Claims struct {
	Username           string `json:"username"`
	Id                 int    `json:"id"`
	RoleCodes          string `json:"rolecodes"`
	Nickname           string `json:"nickname"`
	MustChangePassword bool   `json:"must_change_password,omitempty"`
	SessionVersion     string `json:"sv"`
	//Password string `json:"password"`
	jwt.StandardClaims
}

func GenerateToken(username string, id int, roleCodes string, nickname string, mustChangePassword bool, sessionVersion string) (string, error) {
	nowTime := time.Now()
	expireTime := nowTime.Add(3 * time.Hour)

	claims := Claims{
		username,
		id,
		roleCodes,
		nickname,
		mustChangePassword,
		sessionVersion,
		//password,
		jwt.StandardClaims{
			ExpiresAt: expireTime.Unix(),
			Issuer:    "gin-emdia",
		},
	}

	tokenClaims := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err := tokenClaims.SignedString(jwtSecret)

	return token, err
}

func ParseToken(token string) (*Claims, error) {
	tokenClaims, err := jwt.ParseWithClaims(token, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if token.Method == nil || token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return jwtSecret, nil
	})

	if tokenClaims != nil {
		if claims, ok := tokenClaims.Claims.(*Claims); ok && tokenClaims.Valid {
			return claims, nil
		}
	}

	return nil, err
}

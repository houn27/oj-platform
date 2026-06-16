package helper

import (
	"crypto/md5"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

type UserClaim struct {
	Id       uint64
	UserName string
	Isadmin  int
	jwt.RegisteredClaims
}

var MYKEY = []byte("abc123")

func GetMD5(s string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(s)))

}

func CreteToken(id uint64, userName string, isAdmin int) (string, error) {
	UserClaim := &UserClaim{
		Id:               id,
		UserName:         userName,
		Isadmin:          isAdmin,
		RegisteredClaims: jwt.RegisteredClaims{},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, UserClaim)
	tokenString, err := token.SignedString(MYKEY)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func AnalyseToken(token string) (*UserClaim, error) {
	userClaim := new(UserClaim)
	claim, err := jwt.ParseWithClaims(token, userClaim, func(t *jwt.Token) (any, error) {
		return MYKEY, nil
	})

	if err != nil {
		return nil, err
	}
	if !claim.Valid {
		return nil, fmt.Errorf("analyse token error: %v", err)
	}

	return userClaim, nil
}

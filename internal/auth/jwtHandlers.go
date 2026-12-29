package auth

import (
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sapiderman/seed-go/internal/config"
)

// newUUID returns a random RFC 4122 version 4 UUID.
func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)         // crypto/rand.Read never fails
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// GenerateTokenPair generates access and refresh tokens
func GenerateTokenPair(subject string) (string, string, error) {

	//Creating Access Token
	atKey := config.C.JWT.AccessKey
	atC := jwt.MapClaims{}

	now := time.Now()
	atExpires := now.Add(time.Minute * 15).Unix()
	atjti := newUUID()

	atC["authorized"] = true
	atC["sub"] = subject
	atC["exp"] = atExpires
	atC["iss"] = "github.com/sapiderman/seed-go"
	atC["nbf"] = now.Unix()
	atC["iat"] = now.Unix()
	atC["jti"] = atjti

	at := jwt.NewWithClaims(jwt.SigningMethodHS256, atC)
	accessToken, err := at.SignedString([]byte(atKey))
	if err != nil {
		return "", "", err
	}

	//Creating Refresh Token
	rtKey := config.C.JWT.RefreshKey
	rtExpires := now.Add(time.Hour * 24 * 7).Unix()

	rtC := jwt.MapClaims{}
	rtC["jti"] = atjti
	rtC["sub"] = subject
	rtC["exp"] = rtExpires
	rt := jwt.NewWithClaims(jwt.SigningMethodHS256, rtC)

	refreshToken, err := rt.SignedString([]byte(rtKey))
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// ExtractToken gets
func ExtractToken(r *http.Request) string {
	bearToken := r.Header.Get("Authorization")
	//normally Authorization the_token_xxx
	strArr := strings.Split(bearToken, " ")
	if len(strArr) == 2 {
		return strArr[1]
	}
	return ""
}

// VerifyAccessToken ..
func VerifyAccessToken(r *http.Request) (*jwt.Token, error) {
	tokenString := ExtractToken(r)
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		//Make sure that the token method conform to "SigningMethodHMAC"
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(config.C.JWT.AccessKey), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return nil, err
	}
	return token, nil
}

// TokenValid ...
func TokenValid(r *http.Request) error {
	token, err := VerifyAccessToken(r)
	if err != nil {
		return err
	}
	if !token.Valid {
		return errors.New("token is not valid")
	}
	return nil
}

// RefreshTokens ...
func RefreshTokens(refreshToken string) (string, string, error) {
	logf := slog.With("go", "jwtModule", "fn", "RefreshTokens")

	//verify the token
	rtKey := config.C.JWT.RefreshKey
	token, err := jwt.Parse(refreshToken, func(token *jwt.Token) (interface{}, error) {
		//Make sure that the token method conform to "SigningMethodHMAC"
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			logf.Error("unexpected signing key")
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(rtKey), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	//if there is an error, the token must have expired
	if err != nil {
		logf.Error("refresh token rejected", "err", err)
		return "", "", err
	}
	//is token valid?
	if !token.Valid {
		logf.Error("refresh token is not valid")
		return "", "", errors.New("refresh token is not valid")
	}
	//Since token is valid, get the uuid:
	claims, ok := token.Claims.(jwt.MapClaims) //the token claims should conform to MapClaims
	if !ok {
		logf.Error("unexpected refresh token claims")
		return "", "", errors.New("unexpected refresh token claims")
	}
	subject, ok := claims["sub"].(string) //convert the interface to string
	if !ok {
		logf.Error("refresh token missing subject")
		return "", "", errors.New("refresh token missing subject")
	}

	//Create new pairs of refresh and access tokens
	at, _, createErr := GenerateTokenPair(subject)
	if createErr != nil {
		logf.Error("generate token pair failed", "err", createErr)
		return "", "", createErr
	}

	return at, refreshToken, nil
}

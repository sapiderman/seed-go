package auth

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sapiderman/seed-go/internal/config"
)

func TestTokenPairRoundTrip(t *testing.T) {
	config.C.JWT.AccessKey = "test-access"
	config.C.JWT.RefreshKey = "test-refresh"

	accessToken, refreshToken, err := GenerateTokenPair("user-1")
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	if err := TokenValid(req); err != nil {
		t.Fatalf("fresh access token should be valid: %v", err)
	}

	newAccess, _, err := RefreshTokens(refreshToken)
	if err != nil {
		t.Fatalf("refresh should succeed: %v", err)
	}
	if newAccess == "" {
		t.Fatal("refresh returned an empty access token")
	}

	tampered := accessToken[:len(accessToken)-1] + "x"
	req = httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+tampered)
	if err := TokenValid(req); err == nil {
		t.Fatal("tampered access token should be rejected")
	}

	expired := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "user-1",
		"exp": time.Now().Add(-time.Minute).Unix(),
	})
	expiredStr, err := expired.SignedString([]byte(config.C.JWT.AccessKey))
	if err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+expiredStr)
	if err := TokenValid(req); err == nil {
		t.Fatal("expired access token should be rejected")
	}
}

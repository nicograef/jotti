package jwt

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateJWTTokenForUser(t *testing.T) {
	token, err := GenerateJWTTokenForUser(1, "admin", "test_secret")
	if err != nil {
		t.Fatalf("Failed to generate JWT token: %v", err)
	}

	claims := jwt.MapClaims{}
	_, err = jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (any, error) {
		return []byte("test_secret"), nil
	})
	if err != nil {
		t.Fatalf("Failed to parse JWT token: %v", err)
	}

	if int(claims["sub"].(float64)) != 1 {
		t.Errorf("Expected subject '1', got '%v'", int(claims["sub"].(float64)))
	}
	if claims["role"].(string) != "admin" {
		t.Errorf("Expected role '%s', got '%v'", "admin", claims["role"])
	}
	if _, ok := claims["alg"]; ok {
		t.Error("Expected no alg claim in token payload")
	}
}

func TestParseAndValidateJWTToken(t *testing.T) {
	token, err := GenerateJWTTokenForUser(2, "service", "test_secret")
	if err != nil {
		t.Fatalf("Failed to generate JWT token: %v", err)
	}

	claims, err := ParseAndValidateJWTToken(token, "test_secret")
	if err != nil {
		t.Fatalf("Failed to parse and validate JWT token: %v", err)
	}

	if claims.UserID != 2 {
		t.Errorf("Expected UserID '%d', got '%d'", 2, claims.UserID)
	}
	if claims.Role != "service" {
		t.Errorf("Expected Role '%s', got '%s'", "service", claims.Role)
	}
}

func TestTokenGiltEinenFesttag(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		token, err := GenerateJWTTokenForUser(2, "service", "test_secret")
		if err != nil {
			t.Fatalf("Failed to generate JWT token: %v", err)
		}

		time.Sleep(23 * time.Hour)
		if _, err := ParseAndValidateJWTToken(token, "test_secret"); err != nil {
			t.Errorf("after 23 hours: expected a valid token, got %v", err)
		}

		time.Sleep(2 * time.Hour)
		if _, err := ParseAndValidateJWTToken(token, "test_secret"); !errors.Is(err, jwt.ErrTokenExpired) {
			t.Errorf("after 25 hours: expected ErrTokenExpired, got %v", err)
		}
	})
}

func makeTokenWithClaims(claims jwt.MapClaims) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, _ := token.SignedString([]byte("test_secret"))
	return s
}

func baseClaims() jwt.MapClaims {
	return jwt.MapClaims{
		"iss":  issuer,
		"iat":  jwt.NewNumericDate(time.Now().UTC()),
		"exp":  jwt.NewNumericDate(time.Now().UTC().Add(1 * time.Hour)),
		"sub":  float64(1),
		"role": "admin",
	}
}

func TestParseAndValidateJWTToken_MalformedClaims(t *testing.T) {
	t.Run("sub missing", func(t *testing.T) {
		c := baseClaims()
		delete(c, "sub")
		_, err := ParseAndValidateJWTToken(makeTokenWithClaims(c), "test_secret")
		if err == nil {
			t.Error("expected error for missing sub, got nil")
		}
	})

	t.Run("sub wrong type", func(t *testing.T) {
		c := baseClaims()
		c["sub"] = "not-a-number"
		_, err := ParseAndValidateJWTToken(makeTokenWithClaims(c), "test_secret")
		if err == nil {
			t.Error("expected error for string sub, got nil")
		}
	})

	t.Run("sub negative", func(t *testing.T) {
		c := baseClaims()
		c["sub"] = float64(-1)
		_, err := ParseAndValidateJWTToken(makeTokenWithClaims(c), "test_secret")
		if err == nil {
			t.Error("expected error for negative sub, got nil")
		}
	})

	t.Run("role missing", func(t *testing.T) {
		c := baseClaims()
		delete(c, "role")
		_, err := ParseAndValidateJWTToken(makeTokenWithClaims(c), "test_secret")
		if err == nil {
			t.Error("expected error for missing role, got nil")
		}
	})

	t.Run("iat missing", func(t *testing.T) {
		c := baseClaims()
		delete(c, "iat")
		_, err := ParseAndValidateJWTToken(makeTokenWithClaims(c), "test_secret")
		if err == nil {
			t.Error("expected error for missing iat, got nil")
		}
	})

	t.Run("role wrong type", func(t *testing.T) {
		c := baseClaims()
		c["role"] = float64(42)
		_, err := ParseAndValidateJWTToken(makeTokenWithClaims(c), "test_secret")
		if err == nil {
			t.Error("expected error for numeric role, got nil")
		}
	})
}

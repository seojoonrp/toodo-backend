// utils/apple.go

package utils

import (
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/seojoonrp/toodo-backend/internal/api/httputil"
	"github.com/seojoonrp/toodo-backend/internal/config"
)

var (
	appleJWKS keyfunc.Keyfunc
	jwksOnce  sync.Once
	jwksErr   error
)

func getAppleJWKS() (keyfunc.Keyfunc, error) {
	jwksOnce.Do(func() {
		appleJWKSURL := "https://appleid.apple.com/auth/keys"
		appleJWKS, jwksErr = keyfunc.NewDefault([]string{appleJWKSURL})
	})
	return appleJWKS, jwksErr
}

func VerifyAppleToken(identityToken string, clientID string) (jwt.MapClaims, error) {
	k, err := getAppleJWKS()
	if err != nil {
		return nil, httputil.Internal(err, "FAILED_TO_FETCH_APPLE_JWKS")
	}

	token, err := jwt.Parse(identityToken, k.Keyfunc)
	if err != nil {
		return nil, httputil.Internal(err, "INVALID_APPLE_TOKEN")
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if claims["iss"] != "https://appleid.apple.com" {
			return nil, httputil.Unauthorized(nil, "INVALID_ISSUER")
		}

		if claims["aud"] != clientID {
			return nil, httputil.Unauthorized(nil, "INVALID_AUDIENCE")
		}

		return claims, nil
	}

	return nil, httputil.Unauthorized(nil, "INVALID_TOKEN_CLAIMS")
}

func GenerateAppleClientSecret() (string, error) {
	block, _ := pem.Decode([]byte(config.AppConfig.AppleP8Key))
	if block == nil {
		return "", fmt.Errorf("failed to decode PEM block containing apple private key")
	}

	privKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", fmt.Errorf("failed to parse private key: %v", err)
	}

	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"iss": config.AppConfig.AppleTeamID,
		"iat": now.Unix(),
		"exp": now.Add(time.Hour * 24 * 30 * 6).Unix(),
		"aud": "https://appleid.apple.com",
		"sub": config.AppConfig.AppleBundleID,
	})

	token.Header["kid"] = config.AppConfig.AppleKeyID

	return token.SignedString(privKey)
}

func GetAppleRefreshToken(code string) (string, error) {
	clientSecret, err := GenerateAppleClientSecret()
	if err != nil {
		return "", err
	}

	data := url.Values{}
	data.Set("client_id", config.AppConfig.AppleBundleID)
	data.Set("client_secret", clientSecret)
	data.Set("code", code)
	data.Set("grant_type", "authorization_code")

	resp, err := http.PostForm("https://appleid.apple.com/auth/token", data)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		RefreshToken string `json:"refresh_token"`
		Error        string `json:"error"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if result.Error != "" {
		return "", fmt.Errorf("apple token error: %s", result.Error)
	}

	return result.RefreshToken, nil
}

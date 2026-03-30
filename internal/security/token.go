package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const AccessTokenTTL = 900

type TokenManager interface {
	NewAccessToken(userId string) (string, error)
	GenerateRefreshToken() (string, error)
	HashRefreshToken(token string) string
}

type JWTManager struct {
	secret    string
	accessTTL time.Duration
}

func NewJWTManager(secret string, accessTTL time.Duration) *JWTManager {
	return &JWTManager{secret: secret, accessTTL: accessTTL}
}

func (m *JWTManager) NewAccessToken(userId string) (string, error) { // создает новый JWT токен
	now := time.Now()
	claims := jwt.MapClaims{
		"sub": userId,
		"exp": now.Add(m.accessTTL).Unix(),
		"iat": now.Unix(),
	}

	tokenWithoutSign := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := tokenWithoutSign.SignedString([]byte(m.secret)) // внутрянка
	if err != nil {
		return "", err
	}
	return signed, nil
}

func (m *JWTManager) GenerateRefreshToken() (string, error) {
	refreshSlice := make([]byte, 32)
	_, err := rand.Read(refreshSlice)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(refreshSlice), nil
}

func (m *JWTManager) HashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (m *JWTManager) checkTokenMethod(token *jwt.Token) (interface{}, error) { // проверяет, может ли расшифровать токены
	if token.Method != jwt.SigningMethodHS256 {
		return nil, jwt.ErrTokenSignatureInvalid
	}
	return []byte(m.secret), nil
}

func (m *JWTManager) ParseToken(tokenStr string) (userId string, err error) { // расшифровывает токен
	token, err := jwt.Parse(tokenStr, m.checkTokenMethod, jwt.WithValidMethods([]string{"HS256"}))

	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", jwt.ErrTokenInvalidClaims
	}

	sub, ok := claims["sub"].(string)

	if !ok {
		return "", jwt.ErrTokenInvalidId
	}

	return sub, nil
}

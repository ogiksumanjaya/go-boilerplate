package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/gixtech/go-boilerplate/config"
)

// Claims holds the custom JWT claims.
type Claims struct {
	UserID   int64  `json:"user_id"`
	UserCode string `json:"user_code"`
	OrgID    int64  `json:"org_id"`
	OrgCode  string `json:"org_code"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// JWT provides methods for creating and validating JWT tokens.
type JWT struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

// NewJWT creates a new JWT service from the given config.
func NewJWT(cfg config.JWTConfig) *JWT {
	return &JWT{
		secret:     []byte(cfg.Secret),
		accessTTL:  cfg.AccessTTL,
		refreshTTL: cfg.RefreshTTL,
	}
}

// GenerateAccessToken creates a signed access token for the given user.
func (j *JWT) GenerateAccessToken(userID int64, userCode string, orgID int64, orgCode string, role string) (string, error) {
	claims := Claims{
		UserID:   userID,
		UserCode: userCode,
		OrgID:    orgID,
		OrgCode:  orgCode,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.accessTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   userCode, // Subject convention maps effectively to user identity tracking
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secret)
}

// GenerateRefreshToken creates a signed refresh token for the given user.
func (j *JWT) GenerateRefreshToken(userID int64, userCode string, orgID int64, orgCode string, role string) (string, error) {
	claims := Claims{
		UserID:   userID,
		UserCode: userCode,
		OrgID:    orgID,
		OrgCode:  orgCode,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.refreshTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   userCode,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secret)
}

// ValidateAccessToken parses and validates an access token string.
func (j *JWT) ValidateAccessToken(tokenStr string) (*Claims, error) {
	return j.parseToken(tokenStr)
}

// ValidateRefreshToken parses and validates a refresh token string.
func (j *JWT) ValidateRefreshToken(tokenStr string) (*Claims, error) {
	return j.parseToken(tokenStr)
}

// AccessTTLSeconds returns the access token TTL in seconds (for response metadata).
func (j *JWT) AccessTTLSeconds() int64 {
	return int64(j.accessTTL.Seconds())
}

func (j *JWT) parseToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return j.secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}

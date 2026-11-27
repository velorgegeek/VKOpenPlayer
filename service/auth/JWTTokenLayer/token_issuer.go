package jwttokenlayer

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	issuer   = "Auth"
	audience = "VKOpenPlayer"
)

type AccessTokenIssuer interface {
	Issue(userID string) (*AccessToken, error)
}
type RefreshTokenIssuer interface {
	Generate() (string, error)
}

type AccessToken struct {
	Token     string
	ExpiresAt time.Time
}
type RefreshTokenIssue struct {
}
type TokenService struct {
	AccessIssuer     AccessTokenIssuer
	RefreshGenerator RefreshTokenIssue
}

func (r *RefreshTokenIssue) Generate() (string, error) {
	tokenBytes := make([]byte, 32)
	_, err := rand.Read(tokenBytes)

	if err != nil {
		return "", err
	}

	tokenString := base64.RawURLEncoding.EncodeToString(tokenBytes)
	return tokenString, nil

}

type AccessTokenGenerate struct {
	key *rsa.PrivateKey
	ttl time.Duration
}

type AccessTokenConfig struct {
	Key *rsa.PrivateKey
	TTL time.Duration
}

func (a *AccessTokenConfig) validate() error {

	if a.Key == nil {
		return errors.New("RSA256 key not created")
	}

	if err := a.Key.Validate(); err != nil {
		return errors.New("Invalid RSA256 Key ")
	}

	if a.TTL <= 0 {
		return errors.New("Invalid TTL")
	}

	return nil
}

func NewAccessTokenGenerate(config AccessTokenConfig) (*AccessTokenGenerate, error) {
	if err := config.validate(); err != nil {
		return nil, err
	}

	result := AccessTokenGenerate{
		key: config.Key,
		ttl: config.TTL,
	}

	return &result, nil
}

func (a *AccessTokenGenerate) Issue(userID string) (*AccessToken, error) {
	now := time.Now()

	claims := jwt.RegisteredClaims{
		Issuer:    issuer,
		Subject:   userID,
		Audience:  jwt.ClaimStrings{audience},
		ExpiresAt: jwt.NewNumericDate(now.Add(a.ttl)),
		IssuedAt:  jwt.NewNumericDate(now),
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(a.key)
	if err != nil {
		return nil, err
	}

	tokens := AccessToken{Token: token, ExpiresAt: claims.ExpiresAt.Time}
	return &tokens, nil
}

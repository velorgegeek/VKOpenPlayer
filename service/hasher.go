package service

import (
	"crypto/sha256"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type Hasher interface {
	CompareHashAndPassword(hashedPassword string, password string) (bool,error)
	HashPassword(password string) ([]byte, error)
	HashRefreshToken(token string) ([]byte, error)
}

type HasherPassword struct {
	cost int
}

func NewHasherPassword(cost int) *HasherPassword {
	return &HasherPassword{cost: cost}
}
func (h *HasherPassword) HashRefreshToken(token string) ([]byte, error) {
	sha := sha256.Sum256([]byte(token))
	if len(sha) == 0 {
		return nil, errors.New("Sha invalid")
	}
	return sha[:], nil
}
func (h *HasherPassword) CompareHashAndPassword(hashedPassword string, password string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		return false, err
	}
	return true, nil
}
func (h *HasherPassword) HashPassword(password string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(password), h.cost)

}

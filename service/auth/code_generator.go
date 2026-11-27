package service

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

type Generator interface {
	Generate() (string, error)
}

type VerifyCodeGenerator struct {
	Generator Generator
}

func (v *VerifyCodeGenerator) Generate() (string, error) {
	number, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("generate verification code: %w", err)
	}

	return fmt.Sprintf("%06d", number.Int64()), nil
}
func NewVerifyGenerator() *VerifyCodeGenerator {
	return &VerifyCodeGenerator{}
}

package service

import "golang.org/x/crypto/bcrypt"

type Hasher interface {
	CompareHashAndPassword(hashedPassword string, password string) bool
	HashPassword(password string) ([]byte, error)
}

type HasherPassword struct {
	cost int
}

func NewHasherPassword(cost int) *HasherPassword {
	return &HasherPassword{cost: cost}
}
func (h *HasherPassword) CompareHashAndPassword(hashedPassword string, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		return false
	}
	return true
}
func (h *HasherPassword) HashPassword(password string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(password), h.cost)

}

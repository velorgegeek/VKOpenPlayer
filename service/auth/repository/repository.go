package service

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRequest struct {
	id       *string
	Email    string
	Password string
	Code     string
}

type VerifyDatabase interface {
	CreateUser(ctx context.Context, r UserRequest) (*string, error)
	GetUser(ctx context.Context, id string) (*UserDTO, error)
	GetRegistration(ctx context.Context, email string) (*UserDTO, error)
}

type VerifiRepository struct {
	pool *pgxpool.Pool
}

func NewVerifyRepository(pool *pgxpool.Pool) *VerifiRepository {
	return &VerifiRepository{pool: pool}
}
func (v *VerifiRepository) CreateUser(ctx context.Context, r UserRequest) (*string, error) {
	var id string
	result := v.pool.QueryRow(ctx, `INSERT INTO pending_registrations (email,hash_password,code,expired_at) VALUES ($1,$2,$3, now() + (30 * INTERVAL '1 minute')) RETURNING id;`, r.Email, r.Password, r.Code)
	err := result.Scan(&id)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

type UserDTO struct {
	Id        string
	Email     string
	Password  string
	Code      string
	ExpiredAt time.Time
}

func (v *VerifiRepository) GetRegistration(ctx context.Context, email string) (*UserDTO, error) {
	result := v.pool.QueryRow(ctx, `SELECT id, code, expired_at FROM pending_registrations WHERE email = $1`, email)
	var user UserDTO
	err := result.Scan(&user.Id, &user.Code, &user.ExpiredAt)
	if err != nil {
		return nil, err
	}
	return &user, nil

}
func (v *VerifiRepository) GetUser(ctx context.Context, id string) (*UserDTO, error) {
	result := v.pool.QueryRow(ctx, `SELECT id, email, hash_password, code,expired_at FROM pending_registrations WHERE id = $1 `, id)
	var user UserDTO
	err := result.Scan(&user.Id, &user.Email, &user.Password, &user.Code, &user.ExpiredAt)

	if err != nil {
		return nil, err
	}
	return &user, nil
}

type Repository struct {
	VerifyDatabase
}

// func RepositoryTest() {
// 	connString := "postgres://postgres:12345@localhost:5433/Auth?sslmode=disable"
// 	pool, err := pgxpool.New(context.Background(), connString)
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}
// 	verif := NewVerifyRepository(pool)
// 	repo := Repository{VerifyDatabase: verif}
// 	result, err := repo.CreateUser(context.Background(), UserRequest{Email: "babalbalbla", password: "afafpalf", code: "666666"})
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}
// 	fmt.Println(result)
// 	user, err := repo.GetUser(context.Background(), result)
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// 	fmt.Println(user)

// }

package service

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RegistrationRequest struct {
	Id       *string
	Email    string
	Password string
	Code     string
}
type SessionDTO struct {
	UserId       string
	RefreshToken string
}

type UserDTO struct {
	Id            string
	Email         string
	Hash_password string
}

type RegistrationDTO struct {
	Id        string
	Email     string
	Password  string
	Code      string
	ExpiredAt time.Time
}

type SessionDatabase interface {
	CreateSession(ctx context.Context, session SessionDTO) error
}

type UserDatabase interface {
	CreateUser(ctx context.Context, user UserDTO) (*string, error)
	GetUserByEmail(ctx context.Context, email string) (*UserDTO, error)
	UserExist(ctx context.Context, email string) (bool, error)
}
type RegistrationDatabase interface {
	CreateRegistartion(ctx context.Context, r RegistrationRequest) (*string, error)
	GetRegistrationById(ctx context.Context, id string) (*RegistrationDTO, error)
	GetRegistrationByEmail(ctx context.Context, email string) (*RegistrationDTO, error)
}

type AuthRepository struct {
	pool *pgxpool.Pool
}

func NewVerifyRepository(pool *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{pool: pool}
}

func (a *AuthRepository) CreateSession(ctx context.Context, session SessionDTO) error {
	_, err := a.pool.Exec(ctx, `INSERT INTO sessions (user_id, refresh_token_hash)
	VALUES ($1,$2) `, session.UserId, session.RefreshToken)
	return err
}
func (a *AuthRepository) UserExist(ctx context.Context, email string) (bool, error) {
	var UserExist bool
	result := a.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE login = $1)`, email)
	if err := result.Scan(&UserExist); err != nil {
		return false, err
	}
	return UserExist, nil

}
func (a *AuthRepository) GetUserByEmail(ctx context.Context, email string) (*UserDTO, error) {
	user := UserDTO{}
	result := a.pool.QueryRow(ctx, `SELECT id, login, hash_password FROM users WHERE login = $1`, email)
	if err := result.Scan(&user.Id, &user.Email, &user.Hash_password); err != nil {
		return nil, err
	}
	return &user, nil
}
func (a *AuthRepository) CreateUser(ctx context.Context, user UserDTO) (*string, error) {
	var id string
	result := a.pool.QueryRow(ctx, `INSERT INTO users (login,hash_password)
	VALUES ($1,$2) RETURNING id;`, user.Email, user.Hash_password)
	err := result.Scan(&id)

	if err != nil {
		return nil, err
	}
	return &id, nil
}

func (a *AuthRepository) CreateRegistartion(ctx context.Context, r RegistrationRequest) (*string, error) {
	var id string
	result := a.pool.QueryRow(ctx, `INSERT INTO pending_registrations (email,hash_password,code,expired_at)
	VALUES ($1,$2,$3, now() + (30 * INTERVAL '1 minute')) RETURNING id;`, r.Email, r.Password, r.Code)
	err := result.Scan(&id)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func (a *AuthRepository) GetRegistrationByEmail(ctx context.Context, email string) (*RegistrationDTO, error) {
	result := a.pool.QueryRow(ctx, `SELECT id, code, expired_at FROM pending_registrations WHERE email = $1`, email)
	var user RegistrationDTO
	err := result.Scan(&user.Id, &user.Code, &user.ExpiredAt)
	if err != nil {
		return nil, err
	}
	return &user, nil

}

func (a *AuthRepository) GetRegistrationById(ctx context.Context, id string) (*RegistrationDTO, error) {
	result := a.pool.QueryRow(ctx, `SELECT id, email, hash_password, code,expired_at FROM pending_registrations WHERE id = $1 `, id)
	var user RegistrationDTO
	err := result.Scan(&user.Id, &user.Email, &user.Password, &user.Code, &user.ExpiredAt)

	if err != nil {
		return nil, err
	}
	return &user, nil
}

type Repository struct {
	*AuthRepository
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

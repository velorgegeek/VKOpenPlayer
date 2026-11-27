package service

import (
	Hasher "VKOpenPlayer/service"
	JWT "VKOpenPlayer/service/auth/JWTTokenLayer"
	repo "VKOpenPlayer/service/auth/repository"
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type StartRequestError error

var (
	NotifyServiceError = errors.New("Notify service errror")
)

type VerofyRequestError error

var (
	CodeExpired  = errors.New("Code is expired")
	CodeNotEqual = errors.New("Code is not equal")
)

type StartRequest struct {
	Login    string `json:"email"`
	Password string `json:"password"`
}
type VerifyRequest struct {
	RegistrationId string `json:"id"`
	Code           string `json:"code"`
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

type CodeNotifier interface {
	SendVerificationCode(ctx context.Context, email, code string) error
}

type AuthService struct {
	repository   repo.Repository
	generator    Generator
	hasher       Hasher.Hasher
	notifier     CodeNotifier
	tokenService JWT.TokenService
}

func NewAuthService(notifier CodeNotifier, generator Generator, repo repo.Repository, hasher Hasher.Hasher, tokenService JWT.TokenService) *AuthService {
	return &AuthService{notifier: notifier, generator: generator, repository: repo, hasher: hasher, tokenService: tokenService}
}

type StartResult struct {
	RegistrationID string
}
type LoginRequest struct {
	Login    string `json:"email"`
	Password string `json:"password"`
}

func (s *AuthService) Login(ctx context.Context, request LoginRequest) (TokenPair, error) {

	select {
	case <-ctx.Done():
	default:
	}
	//go

	return TokenPair{}, nil
}

func (s *AuthService) Start(ctx context.Context, r StartRequest) (StartResult, error) {
	user, err := s.repository.GetRegistration(ctx, r.Login)

	if !errors.Is(err, pgx.ErrNoRows) {
		if user != nil && !time.Now().Before(user.ExpiredAt) {
			return StartResult{user.Id}, nil
		}
	}

	password, err := s.hasher.HashPassword(r.Password)
	if err != nil {
		return StartResult{}, err
	}
	code, err := s.generator.Generate()
	if err != nil {
		return StartResult{}, err
	}
	uuid, err := s.repository.CreateUser(ctx, repo.UserRequest{Email: r.Login, Password: string(password), Code: code})

	if err != nil {
		return StartResult{}, err
	}

	err = s.notifier.SendVerificationCode(ctx, r.Login, code)
	if err != nil {
		return StartResult{}, NotifyServiceError
	}
	return StartResult{RegistrationID: *uuid}, nil
}

func (s *AuthService) Verify(ctx context.Context, request VerifyRequest) (TokenPair, error) {
	user, err := s.repository.GetUser(ctx, request.RegistrationId)
	if err != nil {
		return TokenPair{}, err
	}

	if user.Code != request.Code {
		return TokenPair{}, CodeNotEqual
	}
	if !time.Now().Before(user.ExpiredAt) {
		return TokenPair{}, CodeExpired
	}
	accessToken, err := s.tokenService.AccessIssuer.Issue(user.Id)
	if err != nil {
		return TokenPair{}, err
	}
	refreshToken, err := s.tokenService.RefreshGenerator.Generate()
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{AccessToken: accessToken.Token, RefreshToken: refreshToken}, nil
}

package service

import (
	Hasher "VKOpenPlayer/service"
	JWT "VKOpenPlayer/service/auth/JWTTokenLayer"
	repo "VKOpenPlayer/service/auth/repository"
	"context"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type LoginRequestError error

var (
	UserNotExist  = errors.New("UserNotExist")
	PasswordError = errors.New("PasswordError")
)

type StartRequestError error

var (
	UserIsExist        = errors.New("User is exist")
	NotifyServiceError = errors.New("Notify service errror")
)

type VerifyRequestError error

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

func (s *AuthService) Login(ctx context.Context, r LoginRequest) (TokenPair, error) {
	user, err := s.repository.GetUserByEmail(ctx, r.Login)
	if err != nil {
		//
	}

	if user == nil {
		return TokenPair{}, UserNotExist
	}

	isCompare, err := s.hasher.CompareHashAndPassword(user.Hash_password, r.Password)
	if err != nil {
		return TokenPair{}, nil
	}
	if isCompare != true {
		return TokenPair{}, PasswordError
	}
	accessToken, err := s.tokenService.AccessIssuer.Issue(user.Id)

	if err != nil {
		return TokenPair{}, err
	}
	refreshToken, err := s.tokenService.RefreshGenerator.Generate()
	if err != nil {
		return TokenPair{}, err
	}
	//go

	return TokenPair{AccessToken: accessToken.Token, RefreshToken: refreshToken}, nil
}

func (s *AuthService) Start(ctx context.Context, r StartRequest) (StartResult, error) {

	userIsExist, err := s.repository.UserExist(ctx, r.Login)
	if err != nil {
		//fmt.Println(err)
	}
	if userIsExist == true {
		return StartResult{}, UserIsExist
	}
	registrationUser, err := s.repository.GetRegistrationByEmail(ctx, r.Login)

	if !errors.Is(err, pgx.ErrNoRows) {
		if registrationUser != nil {

			if time.Now().Before(registrationUser.ExpiredAt) {
				return StartResult{registrationUser.Id}, nil
			}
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
	uuid, err := s.repository.CreateRegistartion(ctx, repo.RegistrationRequest{Email: r.Login, Password: string(password), Code: code})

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
	user, err := s.repository.GetRegistrationById(ctx, request.RegistrationId)
	if err != nil {
		return TokenPair{}, err
	}

	if user.Code != request.Code {
		return TokenPair{}, CodeNotEqual
	}
	if time.Now().After(user.ExpiredAt) {
		return TokenPair{}, CodeExpired
	}
	userId, err := s.repository.CreateUser(ctx, repo.UserDTO{Email: user.Email, Hash_password: user.Password})
	if err != nil {
		return TokenPair{}, err
	}

	accessToken, err := s.tokenService.AccessIssuer.Issue(*userId)
	if err != nil {
		return TokenPair{}, err
	}
	refreshToken, err := s.tokenService.RefreshGenerator.Generate()
	if err != nil {
		return TokenPair{}, err
	}
	refreshTokenHash, err := s.hasher.HashRefreshToken(refreshToken)
	if err != nil {
		return TokenPair{}, err
	}
	err = s.repository.CreateSession(ctx, repo.SessionDTO{UserId: *userId, RefreshToken: hex.EncodeToString(refreshTokenHash)})
	if err != nil {
		return TokenPair{}, err
	}

	return TokenPair{AccessToken: accessToken.Token, RefreshToken: refreshToken}, nil
}

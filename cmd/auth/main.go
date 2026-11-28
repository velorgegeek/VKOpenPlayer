package main

import (
	pb "VKOpenPlayer/gen/auth/v1"
	service "VKOpenPlayer/service"
	auth "VKOpenPlayer/service/auth"
	JWT "VKOpenPlayer/service/auth/JWTTokenLayer"
	repository "VKOpenPlayer/service/auth/repository"
	grpctransport "VKOpenPlayer/service/auth/transport/grpc"
	notifications "VKOpenPlayer/service/notifications"
	"context"
	"crypto/rsa"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func NewAccessTokenConfig() (*rsa.PublicKey, *rsa.PrivateKey, time.Duration) {
	privateKeyPath := os.Getenv("JWT_PRIVATE_KEY_PATH")
	if privateKeyPath == "" {
		log.Fatalf("JWT_PRIVATE_KEY_PATH dont exist in env")
	}
	keyPEM, err := os.ReadFile(privateKeyPath)

	if err != nil {
		log.Fatalf("read JWT private key: %v", err)
	}

	publicKeyPath := os.Getenv("JWT_PUBLIC_KEY_PATH")
	if publicKeyPath == "" {
		log.Fatalf("JWT_PUBLIC_KEY_PATH dont exist in env")
	}

	publicKeyPEM, err := os.ReadFile(publicKeyPath)

	if err != nil {
		log.Fatalf("read JWT public key: %v", err)

	}
	publicKey, err := jwt.ParseRSAPublicKeyFromPEM(publicKeyPEM)
	if err != nil {
		log.Fatalf("parse JWT public key: %v", err)
	}

	privatKey, err := jwt.ParseRSAPrivateKeyFromPEM(keyPEM)
	if err != nil {
		log.Fatalf("parse JWT private Key: %v", err)
	}

	ttlString := os.Getenv("JWT_KEY_TTL")
	TTL, err := time.ParseDuration(ttlString)
	if err != nil {
		TTL = time.Hour * 24
	}
	return publicKey, privatKey, TTL

}

func main() {

	if err := godotenv.Load(".env"); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Fatalf("load .env: %v", err)
		}
	}

	notifier := &notifications.MockEmailSender{}
	hash := service.NewHasherPassword(10)
	connString := os.Getenv("AUTH_DATABASE_CONNECTION_STRING")

	if connString == "" {
		fmt.Println("Error connection string to Database is Empty")
	}

	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		fmt.Println(err)
		return
	}
	repo := repository.Repository{AuthRepository: repository.NewVerifyRepository(pool)}
	publicKey, privateKey, TTL := NewAccessTokenConfig()
	fmt.Println(publicKey)
	config := JWT.AccessTokenConfig{Key: privateKey, TTL: TTL}
	AccessTokenGenerate, err := JWT.NewAccessTokenGenerate(config)
	if err != nil {
		log.Fatalf("create AccessTokenGenerate")
	}
	TokenSerive := JWT.TokenService{AccessIssuer: AccessTokenGenerate, RefreshGenerator: JWT.RefreshTokenIssue{}}
	authService := auth.NewAuthService(notifier, auth.NewVerifyGenerator(), repo, hash, TokenSerive)

	handler := grpctransport.NewServer(authService)

	server := grpc.NewServer()
	pb.RegisterAuthServer(server, handler)

	listener, err := net.Listen("tcp", "127.0.0.1:50052")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	log.Println("Auth gRPC listening on 127.0.0.1:50052")
	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}

}

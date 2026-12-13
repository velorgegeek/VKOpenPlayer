package main

import (
	pb "VKOpenPlayer/gen/track/v1"
	musicService "VKOpenPlayer/service/musicService"
	"VKOpenPlayer/service/musicService/repository"
	grpctransport "VKOpenPlayer/service/musicService/transport/grpc"
	"crypto/rsa"
	"net"

	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func NewPublicKey() *rsa.PublicKey {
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

	return publicKey

}

func main() {
	if err := godotenv.Load(".env"); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Fatalf("load .env: %v", err)
		}
	}
	connString := os.Getenv("MUSIC_SERVICE_CONNECTION_STRING")
	if connString == "" {
		log.Fatalf("Load connection string to database music service")
	}
	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		fmt.Println(err)
		return
	}
	elasticConnString := os.Getenv("ELASTIC_CONNTECTION_STRING")
	if elasticConnString == "" {
		log.Fatal("Load connection string to elastic search")
	}
	elasticLogin := os.Getenv("ELASTIC_LOGIN")

	if elasticLogin == "" {
		log.Fatal("Load Elastic login")
	}
	elasticPassword := os.Getenv("ELASTIC_PASSWORD")
	if elasticPassword == "" {
		log.Fatalf("Load Elastic password")
	}

	config := repository.ElasticConfig{Addres: elasticConnString, Login: elasticLogin, Password: elasticPassword, CaCert: "certs/http_ca.crt"}

	es, err := repository.NewElasticSearch(config)
	if err != nil {
		log.Fatalf("Error connect to elastic search ", err)
	}

	repo := repository.Repository{MusicRepository: repository.NewMusicRepository(pool), Searcher: es}
	MusicService := musicService.NewMusicService(&repo)
	publicKey := NewPublicKey()
	handler := grpctransport.NewServer(MusicService)
	server := grpc.NewServer(
		grpc.UnaryInterceptor(
			grpctransport.MusicServiceJWTToken(publicKey),
		),
	)
	pb.RegisterMusicServiceServer(server, handler)

	listener, err := net.Listen("tcp", "127.0.0.1:50053")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	log.Println("Music Service gRPC listening on 127.0.0.1:50053")
	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}

}

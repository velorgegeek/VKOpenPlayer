package main

import (
	"context"
	"log"
	"net/http"
	"time"

	pb "VKOpenPlayer/gen/auth/v1"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("127.0.0.1:50052",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	mux := runtime.NewServeMux()
	if err := pb.RegisterAuthHandler(context.Background(), mux, conn); err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("Gateway HTTP listening on http://127.0.0.1:8080")
	log.Fatal(server.ListenAndServe())
}

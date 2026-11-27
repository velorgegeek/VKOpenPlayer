package main

import (
	"errors"
	"log"
	"net"
	"os"

	pb "VKOpenPlayer/gen/notifications/v1"
	notifications "VKOpenPlayer/service/notifications"
	grpctransport "VKOpenPlayer/service/notifications/transport/grpc"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {

	if err := godotenv.Load(".env"); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Fatalf("load .env: %v", err)
		}
	}
	// 1. Сначала читаем конфигурацию.
	apiKey := os.Getenv("RESEND_API_KEY")
	from := os.Getenv("EMAIL_FROM")

	if apiKey == "" || from == "" {
		log.Fatal("RESEND_API_KEY and EMAIL_FROM are required")
	}

	// 2. Создаём конкретного отправщика.
	emailSender := notifications.NewEmailSenderService(apiKey, from)

	// 3. Собираем общий сервис. SMS пока отсутствует.
	sender := notifications.NewSender(*emailSender, notifications.SmsSenderService{})

	// 4. Передаём сервис в transport.
	handler := grpctransport.NewServer(sender)

	// 5. Создаём gRPC-сервер и регистрируем transport.
	server := grpc.NewServer()
	pb.RegisterSenderServiceServer(server, handler)

	// 6. Начинаем принимать соединения.
	listener, err := net.Listen("tcp", "127.0.0.1:50051")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	log.Println("Notifications gRPC listening on 127.0.0.1:50051")

	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}

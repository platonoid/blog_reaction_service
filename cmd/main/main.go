package main

import (
	"blogreactionservice/internal/repositories"
	"blogreactionservice/internal/services"
	"blogreactionservice/internal/transport"
	postspb "blogreactionservice/protos/posts"
	"blogreactionservice/protos/reactions"
	userspb "blogreactionservice/protos/users"
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	dbDSN := mustEnv("DB_DSN")
	grpcPort := mustEnv("GRPC_PORT")
	postServiceAddr := mustEnv("POST_SERVICE_ADDR")
	userServiceAddr := mustEnv("USER_SERVICE_ADDR")

	db, err := sql.Open("postgres", dbDSN)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	postConn, err := grpc.NewClient(postServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("connect to post-service: %v", err)
	}
	defer postConn.Close()

	userConn, err := grpc.NewClient(userServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("connect to user-service: %v", err)
	}
	defer userConn.Close()

	postClient := postspb.NewPostServiceClient(postConn)
	userClient := userspb.NewUserServiceClient(userConn)

	repo := repositories.NewPostReactionDataRepository(db)
	svc := services.NewReactionService(postClient, userClient, repo)
	handler := transport.NewHandler(svc)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	reactions.RegisterReactionServiceServer(grpcServer, handler)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("gRPC server listening on :%s", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("serve: %v", err)
		}
	}()

	<-quit
	grpcServer.GracefulStop()
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("env %s is required", key)
	}
	return v
}

package main

import (
	"log"
	"net"
	"net/http"

	grpcAdapter "hexagonal-books/adapter/grpc"
	pb "hexagonal-books/adapter/grpc/proto"
	httpAdapter "hexagonal-books/adapter/http"
	"hexagonal-books/adapter/repository"
	"hexagonal-books/service"

	"google.golang.org/grpc"
)

func main() {

	repo := repository.NewMemoryBookRepository()
	service := service.NewBookService(repo)

	httpHandler := httpAdapter.NewBookHandler(service)
	mux := http.NewServeMux()
	httpHandler.RegisterRoutes(mux)

	grpcHandler := grpcAdapter.NewBookHandler(service)
	grpcServer := grpc.NewServer()
	pb.RegisterBookServiceServer(grpcServer, grpcHandler)

	lis, err := net.Listen("tcp", ":10022")
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		log.Println("gRPC listening on :10022")
		log.Fatal(grpcServer.Serve(lis))
	}()

	log.Println("HTTP listening on :10021")
	log.Fatal(http.ListenAndServe(":10021", mux))
}

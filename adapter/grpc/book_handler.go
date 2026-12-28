package grpc

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "hexagonal-books/adapter/grpc/proto"
	"hexagonal-books/domain"
	"hexagonal-books/port"
)

type BookHandler struct {
	pb.UnimplementedBookServiceServer
	svc port.BookService
}

func NewBookHandler(svc port.BookService) *BookHandler {
	return &BookHandler{svc: svc}
}

func (h *BookHandler) CreateBook(ctx context.Context, req *pb.CreateBookRequest) (*pb.Book, error) {
	b, err := h.svc.Register(ctx, uint(req.Count), req.Title, req.Author)
	if err != nil {
		return nil, toGRPCError(err)
	}
	return toProto(b), nil
}

func (h *BookHandler) GetBook(ctx context.Context, req *pb.GetBookRequest) (*pb.Book, error) {
	b, err := h.svc.GetBook(ctx, uint16(req.Id))
	if err != nil {
		return nil, toGRPCError(err)
	}
	return toProto(b), nil
}

func (h *BookHandler) ListBooks(ctx context.Context, _ *pb.Empty) (*pb.ListBooksResponse, error) {
	books, err := h.svc.ListBooks(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*pb.Book, 0, len(books))
	for _, b := range books {
		out = append(out, toProto(b))
	}
	return &pb.ListBooksResponse{Books: out}, nil
}

func toProto(b domain.Book) *pb.Book {
	return &pb.Book{Id: uint32(b.Id), Count: uint32(b.Count), Title: b.Title, Author: b.Author}
}

func toGRPCError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidTitle),
		errors.Is(err, domain.ErrInvalidAuthor),
		errors.Is(err, domain.ErrInvalidCount):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrBookNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

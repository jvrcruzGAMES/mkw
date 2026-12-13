// Package gamesync implements nn.npln.gamesync.v1.Gamesync for Mario Kart World.
package gamesync

import (
	"context"
	"sync"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	gamesyncv1 "github.com/jvrcruzGAMES/mkw/gen/npln/gamesync/v1"
	"github.com/jvrcruzGAMES/mkw/npln/names"
)

// Service implements gamesyncv1.GamesyncServer.
type Service struct {
	gamesyncv1.UnimplementedGamesyncServer
	names names.Builder
	mu    sync.RWMutex
	docs  map[string]*gamesyncv1.Document
}

// New creates a new Gamesync service.
func New(nb names.Builder) *Service {
	return &Service{
		names: nb,
		docs:  make(map[string]*gamesyncv1.Document),
	}
}

func (s *Service) GetDocument(ctx context.Context, req *gamesyncv1.GetDocumentRequest) (*gamesyncv1.Document, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	doc, ok := s.docs[req.GetName()]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "document %q not found", req.GetName())
	}
	return doc, nil
}

func (s *Service) ListDocuments(ctx context.Context, req *gamesyncv1.ListDocumentsRequest) (*gamesyncv1.ListDocumentsResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*gamesyncv1.Document
	for _, d := range s.docs {
		out = append(out, d)
	}
	return &gamesyncv1.ListDocumentsResponse{Documents: out}, nil
}

func (s *Service) WriteDocuments(ctx context.Context, req *gamesyncv1.WriteDocumentsRequest) (*gamesyncv1.WriteDocumentsResponse, error) {
	return &gamesyncv1.WriteDocumentsResponse{
		CommitTime: timestamppb.Now(),
	}, nil
}

func (s *Service) LazyWriteDocuments(ctx context.Context, req *gamesyncv1.LazyWriteDocumentsRequest) (*gamesyncv1.LazyWriteDocumentsResponse, error) {
	return &gamesyncv1.LazyWriteDocumentsResponse{
		CommitTime: timestamppb.Now(),
	}, nil
}

func (s *Service) RollbackTransaction(ctx context.Context, req *gamesyncv1.RollbackTransactionRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// Package datastore implements nn.npln.hydro.v1.Datastore for Mario Kart World.
package datastore

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	hydrov1 "github.com/jvrcruzGAMES/mkw/gen/npln/hydro/v1"
	"github.com/jvrcruzGAMES/mkw/npln/names"
	"github.com/jvrcruzGAMES/mkw/npln/store"
)

// ContentRecord is the persisted JSON representation of a hydro Content object.
type ContentRecord struct {
	Name       string          `json:"name"`
	User       string          `json:"user"`
	Payload    []byte          `json:"payload"`
	Attributes map[int32]int32 `json:"attributes,omitempty"`
	Etag       string          `json:"etag"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

// Service implements hydrov1.DatastoreServer.
type Service struct {
	hydrov1.UnimplementedDatastoreServer
	names names.Builder
	store *store.JSONMap[ContentRecord]
}

// New creates a new Datastore service.
func New(nb names.Builder, s *store.JSONMap[ContentRecord]) *Service {
	return &Service{names: nb, store: s}
}

func (s *Service) CreateContent(ctx context.Context, req *hydrov1.CreateContentRequest) (*hydrov1.Content, error) {
	if req.GetContent() == nil {
		return nil, status.Error(codes.InvalidArgument, "content is required")
	}
	now := time.Now().UTC()
	name := req.GetContent().GetName()
	if name == "" {
		parent := req.GetParent()
		if parent == "" {
			parent = s.names.Tenant()
		}
		name = parent + "/contents/" + randomHex(8)
	}
	rec := ContentRecord{
		Name:       name,
		User:       req.GetContent().GetUser(),
		Payload:    append([]byte(nil), req.GetContent().GetPayload()...),
		Attributes: req.GetContent().GetAttributes(),
		Etag:       randomHex(8),
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	s.store.Put(name, rec)
	return toProto(rec), nil
}

func (s *Service) GetContent(ctx context.Context, req *hydrov1.GetContentRequest) (*hydrov1.Content, error) {
	rec, ok := s.store.Get(req.GetName())
	if !ok {
		return nil, status.Errorf(codes.NotFound, "content %q not found", req.GetName())
	}
	return toProto(rec), nil
}

func (s *Service) DeleteContent(ctx context.Context, req *hydrov1.DeleteContentRequest) (*emptypb.Empty, error) {
	s.store.Delete(req.GetName())
	return &emptypb.Empty{}, nil
}

func (s *Service) SearchContent(ctx context.Context, req *hydrov1.SearchContentRequest) (*hydrov1.SearchContentResponse, error) {
	userFilter := req.GetUser()
	var out []*hydrov1.Content
	limit := int(req.GetPageSize())
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	s.store.Range(func(_ string, rec ContentRecord) bool {
		if userFilter != "" && !strings.EqualFold(rec.User, userFilter) {
			return true
		}
		out = append(out, toProto(rec))
		return len(out) < limit
	})
	return &hydrov1.SearchContentResponse{Contents: out}, nil
}

func (s *Service) BatchCreateContent(ctx context.Context, req *hydrov1.BatchCreateContentRequest) (*hydrov1.BatchCreateContentResponse, error) {
	var created []*hydrov1.Content
	for _, r := range req.GetRequests() {
		c, err := s.CreateContent(ctx, r)
		if err != nil {
			return nil, err
		}
		created = append(created, c)
	}
	return &hydrov1.BatchCreateContentResponse{Contents: created}, nil
}

func (s *Service) BatchDeleteContent(ctx context.Context, req *hydrov1.BatchDeleteContentRequest) (*emptypb.Empty, error) {
	for _, r := range req.GetRequests() {
		s.store.Delete(r.GetName())
	}
	return &emptypb.Empty{}, nil
}

func toProto(r ContentRecord) *hydrov1.Content {
	return &hydrov1.Content{
		Name:       r.Name,
		User:       r.User,
		Payload:    r.Payload,
		Attributes: r.Attributes,
		Etag:       r.Etag,
		CreateTime: timestamppb.New(r.CreatedAt),
		UpdateTime: timestamppb.New(r.UpdatedAt),
	}
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

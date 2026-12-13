// Package leaderboard implements nn.npln.leaderboard.v1.LeaderboardService for Mario Kart World.
package leaderboard

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sort"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	lbv1 "github.com/jvrcruzGAMES/mkw/gen/npln/leaderboard/v1"
	"github.com/jvrcruzGAMES/mkw/npln/names"
	"github.com/jvrcruzGAMES/mkw/npln/store"
)

// HolderRecord persists a leaderboard holder.
type HolderRecord struct {
	Name         string    `json:"name"`
	Type         int64     `json:"type"`
	DisplayName  string    `json:"display_name"`
	Owner        string    `json:"owner"`
	ResourceLink string    `json:"resource_link"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ScoreRecord persists a leaderboard score.
type ScoreRecord struct {
	Name         string    `json:"name"`
	Holder       string    `json:"holder"`
	Score        int64     `json:"score"`
	ResourceLink string    `json:"resource_link"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Service implements lbv1.LeaderboardServiceServer.
type Service struct {
	lbv1.UnimplementedLeaderboardServiceServer
	names   names.Builder
	holders *store.JSONMap[HolderRecord]
	scores  *store.JSONMap[ScoreRecord]
}

// New creates a new LeaderboardService.
func New(nb names.Builder, holders *store.JSONMap[HolderRecord], scores *store.JSONMap[ScoreRecord]) *Service {
	return &Service{names: nb, holders: holders, scores: scores}
}

func (s *Service) CreateHolder(ctx context.Context, req *lbv1.CreateHolderRequest) (*lbv1.Holder, error) {
	h := req.GetHolder()
	if h == nil {
		return nil, status.Error(codes.InvalidArgument, "holder is required")
	}
	now := time.Now().UTC()
	name := h.GetName()
	if name == "" {
		parent := req.GetParent()
		if parent == "" {
			parent = s.names.Tenant()
		}
		name = parent + "/holders/" + randomHex(8)
	}
	rec := HolderRecord{
		Name:         name,
		Type:         h.GetType(),
		DisplayName:  h.GetDisplayName(),
		Owner:        h.GetOwner(),
		ResourceLink: h.GetResourceLink(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	s.holders.Put(name, rec)
	return holderToProto(rec), nil
}

func (s *Service) UpdateHolder(ctx context.Context, req *lbv1.UpdateHolderRequest) (*lbv1.Holder, error) {
	h := req.GetHolder()
	if h == nil || h.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "holder.name is required")
	}
	rec, ok := s.holders.Get(h.GetName())
	if !ok {
		rec = HolderRecord{Name: h.GetName(), CreatedAt: time.Now().UTC()}
	}
	if h.GetDisplayName() != "" {
		rec.DisplayName = h.GetDisplayName()
	}
	if h.GetResourceLink() != "" {
		rec.ResourceLink = h.GetResourceLink()
	}
	rec.UpdatedAt = time.Now().UTC()
	s.holders.Put(rec.Name, rec)
	return holderToProto(rec), nil
}

func (s *Service) GetHolder(ctx context.Context, req *lbv1.GetHolderRequest) (*lbv1.Holder, error) {
	rec, ok := s.holders.Get(req.GetName())
	if !ok {
		return nil, status.Errorf(codes.NotFound, "holder %q not found", req.GetName())
	}
	return holderToProto(rec), nil
}

func (s *Service) DeleteHolder(ctx context.Context, req *lbv1.DeleteHolderRequest) (*emptypb.Empty, error) {
	s.holders.Delete(req.GetName())
	return &emptypb.Empty{}, nil
}

func (s *Service) RegisterScore(ctx context.Context, req *lbv1.RegisterScoreRequest) (*lbv1.Score, error) {
	sc := req.GetScore()
	if sc == nil {
		return nil, status.Error(codes.InvalidArgument, "score is required")
	}
	name := sc.GetName()
	if name == "" {
		name = s.names.Tenant() + "/scores/" + randomHex(8)
	}
	rec := ScoreRecord{
		Name:         name,
		Holder:       sc.GetHolder(),
		Score:        sc.GetScore(),
		ResourceLink: sc.GetResourceLink(),
		UpdatedAt:    time.Now().UTC(),
	}
	s.scores.Put(name, rec)
	return scoreToProto(rec), nil
}

func (s *Service) GetScore(ctx context.Context, req *lbv1.GetScoreRequest) (*lbv1.Score, error) {
	rec, ok := s.scores.Get(req.GetName())
	if !ok {
		return nil, status.Errorf(codes.NotFound, "score %q not found", req.GetName())
	}
	return scoreToProto(rec), nil
}

func (s *Service) DeleteScore(ctx context.Context, req *lbv1.DeleteScoreRequest) (*emptypb.Empty, error) {
	s.scores.Delete(req.GetName())
	return &emptypb.Empty{}, nil
}

func (s *Service) BrowseLeaderboard(ctx context.Context, req *lbv1.BrowseLeaderboardRequest) (*lbv1.BrowseLeaderboardResponse, error) {
	recs := make([]ScoreRecord, 0, s.scores.Len())
	s.scores.Range(func(_ string, r ScoreRecord) bool {
		recs = append(recs, r)
		return true
	})
	sort.Slice(recs, func(i, j int) bool {
		return recs[i].Score > recs[j].Score
	})
	if len(recs) > 100 {
		recs = recs[:100]
	}
	scores := make([]*lbv1.Score, 0, len(recs))
	for _, r := range recs {
		scores = append(scores, scoreToProto(r))
	}
	return &lbv1.BrowseLeaderboardResponse{
		Leaderboard: &lbv1.Leaderboard{
			Scores: scores,
		},
	}, nil
}

func holderToProto(r HolderRecord) *lbv1.Holder {
	return &lbv1.Holder{
		Name:         r.Name,
		Type:         r.Type,
		DisplayName:  r.DisplayName,
		Owner:        r.Owner,
		ResourceLink: r.ResourceLink,
		CreateTime:   timestamppb.New(r.CreatedAt),
		UpdateTime:   timestamppb.New(r.UpdatedAt),
	}
}

func scoreToProto(r ScoreRecord) *lbv1.Score {
	return &lbv1.Score{
		Name:         r.Name,
		Holder:       r.Holder,
		Score:        r.Score,
		ResourceLink: r.ResourceLink,
		UpdateTime:   timestamppb.New(r.UpdatedAt),
	}
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

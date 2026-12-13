// Package wire registers the NPLN service implementations on a gRPC server.
package wire

import (
	"context"

	"google.golang.org/grpc"

	appconfigv1 "github.com/jvrcruzGAMES/mkw/gen/npln/appconfig/v1"
	authv1 "github.com/jvrcruzGAMES/mkw/gen/npln/auth/v1"
	friendsv1 "github.com/jvrcruzGAMES/mkw/gen/npln/friends/v1"
	gamesyncv1 "github.com/jvrcruzGAMES/mkw/gen/npln/gamesync/v1"
	gcv1 "github.com/jvrcruzGAMES/mkw/gen/npln/globalcounter/v1"
	hydrov1 "github.com/jvrcruzGAMES/mkw/gen/npln/hydro/v1"
	lbv1 "github.com/jvrcruzGAMES/mkw/gen/npln/leaderboard/v1"
	maintenancev1 "github.com/jvrcruzGAMES/mkw/gen/npln/maintenance/v1"
	matchmakingv1 "github.com/jvrcruzGAMES/mkw/gen/npln/matchmaking/v1"
	messagingv1 "github.com/jvrcruzGAMES/mkw/gen/npln/messaging/v1"
	ugcstorev1 "github.com/jvrcruzGAMES/mkw/gen/npln/ugcstore/v1"

	appconfigsvc "github.com/jvrcruzGAMES/mkw/npln/services/appconfig"
	authsvc "github.com/jvrcruzGAMES/mkw/npln/services/auth"
	datastoresvc "github.com/jvrcruzGAMES/mkw/npln/services/datastore"
	friendssvc "github.com/jvrcruzGAMES/mkw/npln/services/friends"
	gamesyncsvc "github.com/jvrcruzGAMES/mkw/npln/services/gamesync"
	gcsvc "github.com/jvrcruzGAMES/mkw/npln/services/globalcounter"
	lbsvc "github.com/jvrcruzGAMES/mkw/npln/services/leaderboard"
	maintenancesvc "github.com/jvrcruzGAMES/mkw/npln/services/maintenance"
	mmsvc "github.com/jvrcruzGAMES/mkw/npln/services/matchmaking"
	msgsvc "github.com/jvrcruzGAMES/mkw/npln/services/messaging"
	ugcsvc "github.com/jvrcruzGAMES/mkw/npln/services/ugc"
)

// Services bundles every NPLN service implementation for Mario Kart World.
type Services struct {
	Auth          *authsvc.Service
	Friends       *friendssvc.Service
	Presence      *friendssvc.PresenceService
	GameSession   *mmsvc.GameSessionService
	Matchmaker    *mmsvc.MatchmakerService
	Messaging     *msgsvc.Service
	Maintenance   *maintenancesvc.Service
	UGC           *ugcsvc.Service
	Datastore     *datastoresvc.Service
	Leaderboard   *lbsvc.Service
	Gamesync      *gamesyncsvc.Service
	GlobalCounter *gcsvc.Service
	Appconfig     *appconfigsvc.Service
}

// Register installs every service on the gRPC server.
func Register(srv *grpc.Server, s Services) {
	authv1.RegisterAuthServer(srv, s.Auth)
	authv1.RegisterUserServiceServer(srv, s.Auth)
	friendsv1.RegisterFriendsServer(srv, s.Friends)
	friendsv1.RegisterPresenceServiceServer(srv, s.Presence)
	matchmakingv1.RegisterGameSessionServiceServer(srv, s.GameSession)
	matchmakingv1.RegisterMatchmakerServer(srv, s.Matchmaker)
	messagingv1.RegisterMessagingServer(srv, s.Messaging)
	maintenancev1.RegisterMaintenanceScheduleServiceServer(srv, s.Maintenance)
	ugcstorev1.RegisterUgcstoreServer(srv, s.UGC)
	ugcstorev1.RegisterScreeningServer(srv, screeningAdapter{s: s.UGC})
	hydrov1.RegisterDatastoreServer(srv, s.Datastore)
	lbv1.RegisterLeaderboardServiceServer(srv, s.Leaderboard)
	gamesyncv1.RegisterGamesyncServer(srv, s.Gamesync)
	gcv1.RegisterGlobalCounterServiceServer(srv, s.GlobalCounter)
	appconfigv1.RegisterAppconfigServer(srv, s.Appconfig)
}

type screeningAdapter struct {
	ugcstorev1.UnimplementedScreeningServer
	s *ugcsvc.Service
}

func (a screeningAdapter) CreateReport(ctx context.Context, req *ugcstorev1.CreateReportRequest) (*ugcstorev1.Report, error) {
	return a.s.CreateReport(ctx, req)
}

func (a screeningAdapter) IssueUploadUri(ctx context.Context, req *ugcstorev1.IssueUploadUriRequest) (*ugcstorev1.IssueUploadUriResponse, error) {
	return a.s.IssueUploadUri(ctx, req)
}

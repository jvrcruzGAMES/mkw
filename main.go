// Command mkw runs the Nextendo Network online server for Mario Kart World.
//
// Mario Kart World uses Nintendo's NPLN platform — gRPC over HTTP/2 and TLS,
// protobuf payloads, tenant t-e96531c6-lp1 — and plugs into the Nextendo stack:
//
//	nextendo-account   accounts, the ONE friend graph, presence, the online gates
//	sni-router         shares :443 with the other games' auth endpoints
//	nextendo-dashboard polls /api/stats here like it polls the NEX/NPLN servers
//	STUN/TURN          ICE NAT traversal for P2P races
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/jvrcruzGAMES/mkw/npln/account"
	"github.com/jvrcruzGAMES/mkw/npln/config"
	"github.com/jvrcruzGAMES/mkw/npln/dashboard"
	"github.com/jvrcruzGAMES/mkw/npln/identity"
	"github.com/jvrcruzGAMES/mkw/npln/names"
	"github.com/jvrcruzGAMES/mkw/npln/presence"
	"github.com/jvrcruzGAMES/mkw/npln/server"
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
	"github.com/jvrcruzGAMES/mkw/npln/store"
	"github.com/jvrcruzGAMES/mkw/npln/token"
	"github.com/jvrcruzGAMES/mkw/npln/wire"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	loadEnvFile()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[npln] configuration: %v", err)
	}
	loadRevokedPayloads()
	log.Printf("[npln] Mario Kart World (NPLN) server starting: tenant=%s app=%s", cfg.TenantID, cfg.AppID)

	nb := names.Builder{TenantID: cfg.TenantID}
	accounts := account.New(cfg.AccountBaseURL, cfg.InternalKey, 3*time.Second)

	resolver, err := identity.NewResolver(identity.Options{
		Secret:          cfg.Secret,
		AppID:           cfg.AppID,
		RequireProof:    cfg.RequireSignedToken,
		VerifySignature: cfg.VerifyIDTokenSignature,
		SigningKeyFile:  cfg.BaasPublicKeyFile,
		LookupNSA:       lookupNSAHex,
		Revoked:         nexPayloadRevoked,
	})
	if err != nil {
		log.Fatalf("[npln] identity: %v", err)
	}

	tokens, err := token.NewIssuer(token.Options{
		KeyFile:  filepath.Join(cfg.DataDir, "npln_signing_key.pem"),
		Issuer:   "nextendo-npln/" + cfg.TenantID,
		TenantID: cfg.TenantID,
		AppID:    cfg.AppID,
	})
	if err != nil {
		log.Fatalf("[npln] token issuer: %v", err)
	}

	stop := make(chan struct{})
	users := openStore[authsvc.UserRecord](cfg.DataDir, "users.json", stop)
	documents := openStore[ugcsvc.DocumentRecord](cfg.DataDir, "documents.json", stop)
	aliases := openStore[ugcsvc.AliasRecord](cfg.DataDir, "document_codes.json", stop)
	contents := openStore[datastoresvc.ContentRecord](cfg.DataDir, "datastore_contents.json", stop)
	holders := openStore[lbsvc.HolderRecord](cfg.DataDir, "leaderboard_holders.json", stop)
	scores := openStore[lbsvc.ScoreRecord](cfg.DataDir, "leaderboard_scores.json", stop)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	hub := presence.New(presence.Options{Names: nb, Accounts: accounts, AppID: cfg.AppID, TTL: cfg.PresenceTTL})
	hub.StartReporter(ctx, cfg.PresenceReportInterval)
	hub.StartReaper(ctx)

	registry := mmsvc.NewRegistry(nb, cfg.SessionTTL)
	registry.StartReaper(stop)

	configs := mmsvc.NewConfigSet(cfg.DefaultMinPlayers, cfg.DefaultMaxPlayers)
	if err := configs.LoadFile(filepath.Join(cfg.DataDir, "matchmaking.json")); err != nil {
		log.Printf("[npln] matchmaking config: %v (using defaults)", err)
	}

	ice := mmsvc.NewIceAllocator(mmsvc.IceOptions{
		Names:          nb,
		StunHost:       cfg.StunHost,
		StunPort:       cfg.StunPort,
		TurnHost:       cfg.TurnHost,
		TurnPort:       cfg.TurnPort,
		TurnSecret:     cfg.TurnSecret,
		TurnUser:       os.Getenv("NPLN_TURN_USER"),
		TurnPassword:   os.Getenv("NPLN_TURN_PASSWORD"),
		TurnCredTTL:    cfg.TurnCredTTL,
		TTL:            cfg.IceTTL,
		LatencyServers: latencyServers(cfg),
	})

	tickets := mmsvc.NewTicketStore()
	gameSessions := mmsvc.NewGameSessionService(mmsvc.GameSessionOptions{
		Names: nb, Registry: registry, Tokens: tokens, Ice: ice, Tickets: tickets,
	})
	matchmaker := mmsvc.NewMatchmakerService(mmsvc.MatchmakerOptions{
		Names: nb, Registry: registry, Tickets: tickets, Sessions: gameSessions,
		Configs: configs, Window: cfg.MatchWindow, Timeout: cfg.MatchTimeout,
	})
	matchmaker.StartMatcher(ctx)

	ugcStore, err := ugcsvc.NewStore(ugcsvc.StoreOptions{
		Names:     nb,
		Documents: documents,
		Aliases:   aliases,
		BlobDir:   filepath.Join(cfg.DataDir, "attachments"),
		BaseURL:   cfg.AttachmentBaseURL,
	})
	if err != nil {
		log.Fatalf("[npln] UGC store: %v", err)
	}

	services := wire.Services{
		Auth: authsvc.New(authsvc.Options{
			Names: nb, Tokens: tokens, Resolver: resolver, Accounts: accounts,
			Users: users, RequireAccount: cfg.RequireAccount,
		}),
		Friends: friendssvc.New(friendssvc.Options{
			Names: nb, Accounts: accounts, Hub: hub, PollInterval: cfg.FriendsPollInterval,
		}),
		Presence: friendssvc.NewPresence(friendssvc.PresenceOptions{
			Names: nb, Hub: hub, Accounts: accounts, PollInterval: cfg.FriendsPollInterval,
		}),
		GameSession:   gameSessions,
		Matchmaker:    matchmaker,
		Messaging:     msgsvc.New(msgsvc.Options{Names: nb, Registry: registry}),
		Maintenance:   maintenancesvc.New(nb),
		UGC:           ugcsvc.NewService(ugcStore),
		Datastore:     datastoresvc.New(nb, contents),
		Leaderboard:   lbsvc.New(nb, holders, scores),
		Gamesync:      gamesyncsvc.New(nb),
		GlobalCounter: gcsvc.New(nb),
		Appconfig:     appconfigsvc.New(nb),
	}

	dash := dashboard.New(dashboard.Options{
		Game:      "mkw",
		Token:     cfg.DashToken,
		GhostIdle: cfg.GhostIdle,
		Registry:  registry,
		Presence:  hub,
		UGC:       ugcStore,
	})
	go func() {
		if err := dash.Serve(cfg.HTTPAddr); err != nil {
			log.Printf("[dashboard] stopped: %v", err)
		}
	}()

	interceptors := &server.Interceptors{
		TenantID:    cfg.TenantID,
		Tokens:      tokens,
		Observer:    dash,
		LogBodies:   cfg.LogBodies,
		Maintenance: maintenancesvc.ActiveReason,
	}
	grpcServer, err := server.New(server.Options{
		ListenAddr:   cfg.ListenAddr,
		CertFile:     cfg.CertFile,
		KeyFile:      cfg.KeyFile,
		DisableTLS:   cfg.DisableTLS,
		Interceptors: interceptors,
		LogUnknown:   cfg.LogUnknown,
	})
	if err != nil {
		log.Fatalf("[npln] gRPC server: %v", err)
	}
	wire.Register(grpcServer, services)

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		s := <-sig
		log.Printf("[npln] %s received, shutting down", s)
		close(stop)
		cancel()
		grpcServer.GracefulStop()
	}()

	if err := server.Listen(grpcServer, cfg.ListenAddr, !cfg.DisableTLS); err != nil {
		log.Fatalf("[npln] gRPC stopped: %v", err)
	}
	log.Printf("[npln] stopped")
}

func openStore[T any](dir, file string, stop <-chan struct{}) *store.JSONMap[T] {
	path := filepath.Join(dir, file)
	m, err := store.OpenJSONMap[T](path)
	if err != nil {
		log.Printf("[store] %v", err)
	}
	if m == nil {
		log.Fatalf("[store] cannot open %s", path)
	}
	m.StartFlusher(5*time.Second, stop, func(err error) {
		log.Printf("[store] cannot persist %s: %v", path, err)
	})
	return m
}

func latencyServers(cfg *config.Config) []mmsvc.LatencyServerConfig {
	out := make([]mmsvc.LatencyServerConfig, 0, len(cfg.LatencyServers))
	for _, ls := range cfg.LatencyServers {
		out = append(out, mmsvc.LatencyServerConfig{
			Name: ls.Name, Region: ls.Region, Host: ls.Host, Port: ls.Port, Protocol: ls.Protocol,
		})
	}
	return out
}

func loadEnvFile() {
	for _, name := range []string{".env", "game.env"} {
		b, err := os.ReadFile(name)
		if err != nil {
			continue
		}
		for _, line := range splitLines(string(b)) {
			if line == "" || line[0] == '#' {
				continue
			}
			for i := 0; i < len(line); i++ {
				if line[i] == '=' {
					k, v := line[:i], line[i+1:]
					if os.Getenv(k) == "" {
						_ = os.Setenv(k, v)
					}
					break
				}
			}
		}
	}
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			line := s[start:i]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			out = append(out, line)
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

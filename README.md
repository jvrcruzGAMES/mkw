<h1 align="center">mkw</h1>

<p align="center">
  <b>Nextendo Network NPLN game server for Mario Kart World.</b>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/license-PolyForm%20Shield%201.0.0-orange" alt="License: PolyForm Shield 1.0.0">
  <img src="https://img.shields.io/badge/go-1.23%2B-00ADD8" alt="Go 1.23+">
</p>

---

## Overview

`mkw` is a Nextendo-compatible **NPLN** (gRPC over HTTP/2 + TLS) game server for **Mario Kart World** (`0400C3F00006E000`, NPLN tenant `t-e96531c6-lp1`).

It is designed to drop directly into the **Nextendo Network** stack (`nextendo-account`, `nextendo-sni-router`, `nextendo-dashboard`, and `nextendo-docs` automated setup) as well as support custom/recompiled clients (such as `mkw-recomp` / `MKWRecomp-MP` multiplayer plugins).

### NPLN & Nextendo Integration

| Component | Role |
| --- | --- |
| Tenant Endpoint | `https://t-e96531c6-lp1.lp1.t.npln.srv.nintendo.net` |
| Tenant ID / SNI Prefix | `t-e96531c6-lp1` |
| Application ID | `0400c3f00006e000` |
| Internal gRPC Port (behind `sni-router`) | `9415/tcp` |
| Dashboard / Health Port | `9515/tcp` (`/api/stats`, `/healthz`) |
| NAT Traversal | ICE (STUN / TURN via `AllocateIceServerSet`) |

### Implemented NPLN Services

* `nn.npln.auth.v1.Auth` & `UserService` (Nextendo `nx2.` + BAAS `id_token` resolution)
* `nn.npln.friends.v1.Friends` & `PresenceService` (backed by `nextendo-account`)
* `nn.npln.matchmaking.v1.GameSessionService` & `Matchmaker` (up to 24-player rooms, ICE STUN/TURN allocation)
* `nn.npln.messaging.v1.Messaging`
* `nn.npln.maintenance.v1.MaintenanceScheduleService`
* `nn.npln.ugcstore.v1.Ugcstore` & `Screening`
* `nn.npln.hydro.v1.Datastore` (persisted JSON store)
* `nn.npln.leaderboard.v1.LeaderboardService` (persisted JSON store)
* `nn.npln.gamesync.v1.Gamesync`
* `nn.npln.globalcounter.v1.GlobalCounterService`
* `nn.npln.appconfig.v1.Appconfig`

## Running

```sh
cp example.env .env    # edit secrets & hosts
go run .
```

Or via `nextendo-docs` automated setup (`ENABLED_GAMES="... mkw"` in `nextendo.conf`).

## License

Released under the **[PolyForm Shield License 1.0.0](LICENSE.md)** — source-available for private self-hosting; commercial/competing public services are prohibited.

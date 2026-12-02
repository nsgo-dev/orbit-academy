# Deploying the online backend

The game's online leaderboard talks to one small server, `cmd/orbit-server`, at `https://api.orbit-academy.nsgo.games`. This guide runs it on a single small Linux VM, behind Caddy for TLS, under systemd, with its SQLite databases on a persistent disk. Nothing here creates cloud resources: provision the VM, its disk and the DNS record yourself, then follow the steps on it.

## What runs

`orbit-server serve` composes the game layer's services in one HTTP handler (`pkg/online/backend`):

| Path | Service |
| --- | --- |
| `/accounts/...` | Guest accounts (`pkg/online/accounts`). The game creates a guest on its first launch and keeps the session on the device. |
| `/leaderboard/...` | Two boards (`pkg/online/leaderboard/selfhost`): `v2-all-time` and `v2-weekly` (resets Monday 00:00 UTC, the last 4 weeks stay readable), each ranking an account's best run. The `v2-` prefix is the sim's `DataVersion`: runs of 15 minutes (data version 1) went to `all-time` and `weekly`, which the configuration no longer lists, so ten-minute runs start on fresh boards; the old boards' rows stay in the SQLite file untouched. |
| `POST /v1/rpc/profile.setName`, `profile.me`, `profile.names` | The usernames shown in the rankings: 3 to 20 lowercase letters, digits, `_` or `-`, unique, at most one change an hour. |

It keeps three SQLite files in its data directory: `accounts.db`, `leaderboard.db` and `profiles.db` (usernames). It caps each client address at 10 requests a second (bursts of 40) and 20 new guest accounts an hour, reading the address Caddy adds to `X-Forwarded-For`. Web pages may call it only from `https://orbit-academy.nsgo.games` (`allowedOrigins` in both configuration files).

The configuration is checked in under `deploy/`: `accounts.yaml`, `leaderboard.yaml`, `orbit-server.service` and `Caddyfile`. It holds no secret. The token signing key is generated on the server and never leaves it.

### Score bounds

Each board accepts scores from `min: 0` to `max: 24000` and refuses anything else. A run scores `pointsPerSecond` (10) for each whole second it lasts, counting at most the run's `lengthSeconds` (600), times the multiplier of the furthest danger tier it reached (at most 4, tier 6), all from `sim/data.yaml`, so no run can score more than 600 × 10 × 4 = 24000 or less than 0. `TestBoardBoundsFollowTheSim` in `internal/server` fails when `sim/data.yaml` changes the range without the configuration following. Each submission also carries the run's seed, ticks, furthest tier, kills, knockouts, whether it was cleared, the game version and when it ended, as metadata operators can read when judging an entry.

The sim takes different paths on amd64 and arm64, so the server cannot replay a web player's run to check it yet. Until it can, operators hide cheating accounts (below).

## 1. The VM

Any small VM works: 1 vCPU, 1 GB of memory, a current Debian or Ubuntu. Attach a persistent disk of a few GB for `/var/lib/orbit-server`, so the databases outlive the VM. Open TCP 80 and 443 to the world and nothing else besides SSH.

Point an `A` (and, with IPv6, `AAAA`) record for `api.orbit-academy.nsgo.games` at the VM's address before starting Caddy, which needs it to get a certificate.

## 2. Build and copy the binary

The server is pure Go (SQLite through `modernc.org/sqlite`, no cgo), so build it anywhere:

```sh
GOOS=linux GOARCH=amd64 go build -trimpath -o orbit-server ./cmd/orbit-server   # GOARCH=arm64 for an Arm VM
scp orbit-server deploy/accounts.yaml deploy/leaderboard.yaml deploy/orbit-server.service deploy/Caddyfile <vm>:
```

## 3. Install it

On the VM:

```sh
sudo useradd --system --home-dir /var/lib/orbit-server --shell /usr/sbin/nologin orbit
sudo install -m 755 orbit-server /usr/local/bin/orbit-server
sudo install -d -m 755 /etc/orbit-server
sudo install -m 644 accounts.yaml leaderboard.yaml /etc/orbit-server/
# The persistent disk, mounted here (add it to /etc/fstab), owned by the service's user.
sudo install -d -o orbit -g orbit -m 700 /var/lib/orbit-server
```

Generate the signing key on the server, as the service's user:

```sh
sudo -u orbit /usr/local/bin/orbit-server genkey \
  -accounts /etc/orbit-server/accounts.yaml \
  -key /var/lib/orbit-server/key.pem -keyset /var/lib/orbit-server/keys.yaml
```

`key.pem` is readable by `orbit` only. Back it up with the databases (below), never into the repository.

Then the service:

```sh
sudo install -m 644 orbit-server.service /etc/systemd/system/orbit-server.service
sudo systemctl daemon-reload
sudo systemctl enable --now orbit-server
journalctl -u orbit-server -f        # "orbit-server: serving" with the key's ID
curl -s http://127.0.0.1:9101/readyz  # 200 while every database answers
```

## 4. Caddy

Install Caddy from its package repository (https://caddyserver.com/docs/install), then:

```sh
sudo install -m 644 Caddyfile /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

Caddy gets and renews the certificate for `api.orbit-academy.nsgo.games` itself. Check from anywhere:

```sh
curl -s https://api.orbit-academy.nsgo.games/leaderboard/v1/openapi.yaml | head -3
curl -s -X POST https://api.orbit-academy.nsgo.games/accounts/v1/guest   # a guest's credentials, status 201
```

## Operating it

- **Health and metrics**: `127.0.0.1:9101` answers `/healthz`, `/readyz` and `/metrics` (requests by route and status, `orbit_leaderboard_entries{board}`); it is loopback only, so scrape it on the VM or through SSH.
- **Hiding a cheater**: add an `admin:` block to `/etc/orbit-server/leaderboard.yaml`, with the operators file and the audit log on the state directory, which the service may write:

  ```yaml
  admin:
    addr: 127.0.0.1:9091
    operators: /var/lib/orbit-server/admin/operators.yaml
    audit: /var/lib/orbit-server/admin/audit
  ```

  Create the operators with the game layer's tool (`go tool game admin operator add -role moderator <id>` from this repository, then copy the file, owned by `orbit`, into `/var/lib/orbit-server/admin/`), restart the service, and reach the console through an SSH tunnel: `ssh -L 9091:127.0.0.1:9091 <vm>`, then http://127.0.0.1:9091/admin/. A moderator's `Hide` leaves the account out of every other player's pages, on both boards; see the game layer's admin guide (https://nsgo.games) for roles, TOTP and the audit log. An `admin:` block in `accounts.yaml` adds the account service's listener (suspend, revoke sessions) on an address of its own.
- **Backups**: the databases use write-ahead logging, so copy each `.db` with its `-wal` and `-shm` files while the service is stopped, or online with `sqlite3 /var/lib/orbit-server/leaderboard.db ".backup /backup/leaderboard.db"` (likewise `accounts.db` and `profiles.db`). Keep `key.pem` and `keys.yaml` with them: without the key every device's session still works, but every token signed with it until then stops being accepted.
- **Rotating the key**: `orbit-server genkey` with a new `-key` file adds its public half to `keys.yaml`; point the unit's `-key` at the new file and restart. Tokens signed with the old key stay valid while it is in `keys.yaml`; remove it after `tokenTTL` (15 minutes).
- **Upgrading**: build, copy and install the new binary, then `sudo systemctl restart orbit-server`. Each service migrates its schema as it opens its database and refuses one newer than it knows, so roll forward rather than back.
- **Pointing the game elsewhere**: a build uses `https://api.orbit-academy.nsgo.games` unless built with `-ldflags "-X main.serverURL=https://..."` (empty for no leaderboard). On a desktop or a phone, `ORBIT_ACADEMY_SERVER=http://127.0.0.1:8080` (or `off`) overrides it at launch, as for a server run locally:

  ```sh
  mkdir -p /tmp/orbit
  go run ./cmd/orbit-server genkey -key /tmp/orbit/key.pem -keyset /tmp/orbit/keys.yaml
  go run ./cmd/orbit-server serve -key /tmp/orbit/key.pem -data /tmp/orbit
  ORBIT_ACADEMY_SERVER=http://127.0.0.1:8080 go tool nsgo dev
  ```

  A web build served from another origin, such as `go tool nsgo dev -target web` on localhost, needs that origin added to `allowedOrigins` in both configuration files.

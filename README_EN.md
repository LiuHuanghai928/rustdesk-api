# RustDesk API · Self-hosted server & admin console

This repository provides the **API service and admin console** for a self-hosted RustDesk server. It adds two capabilities that are otherwise paid-only, without buying a license and without patching the client:

- **Policy sync** — the console pushes `config_options`; the client applies them within 15s and keeps getting re-applied.
- **Per-device access control** — allow-lists per account / device, enforced at connection time, denials recorded as alarms.

Both are configured from the admin console under **System settings → Policy sync**; no curl needed.

---

## Versions

| Component | Version | Notes |
| --- | --- | --- |
| `apimain` (this repo) | master | Go 1.22 / gin 1.9.0 / gorm 1.25.7, static single binary |
| Admin frontend | baseline v1.2.0 + patch in this repo | built with Node 22 |
| RustDesk server (hbbs/hbbr) | 1.1.16 | the version this API is tested against |
| RustDesk client | 1.5.x | required for the `strategy` field in heartbeat responses |
| Database | SQLite | MySQL supported by switching `gorm` |
| Release | 1.1.16-strategy9 | 11 assets, see below |

---

## Packages

Release page: <https://github.com/LiuHuanghai928/rustdesk-api/releases/tag/v1.1.16-strategy9>

| Asset | Purpose |
| --- | --- |
| `rustdesk-api-strategy-1.1.16-strategy9-linux-amd64.tar.gz` | **recommended**: `apimain` + install/rollback scripts + `strategy.html` + docs |
| `rustdesk-api_1.1.16_amd64.deb`, `rustdesk-api-1.1.16-1.x86_64.rpm` | system packages, install to `/opt/rustdesk-api` |
| `linux-amd64/arm64/armv7l.tar.gz`, `windows-amd64.zip` | plain layout, **frontend is the base build without the policy menu** |
| `rustdesk-api-server_1.1.16-strategy9_{amd64,arm64,armhf}.deb` | same as above, Debian naming |
| `SHA256SUMS` | checksums for the three full packages |

```bash
curl -LO https://github.com/LiuHuanghai928/rustdesk-api/releases/download/v1.1.16-strategy9/rustdesk-api-strategy-1.1.16-strategy9-linux-amd64.tar.gz
curl -LO https://github.com/LiuHuanghai928/rustdesk-api/releases/download/v1.1.16-strategy9/SHA256SUMS
sha256sum -c SHA256SUMS --ignore-missing
```

Expected: `47847fb6bd87f05dba84d42b5f78f478afe1390e6ebb00fb9eced5e4e55c8b94`

---

## Install / upgrade

Two mutually exclusive paths:

- **Fresh install** — create `/opt/rustdesk-api/{conf,data,resources}`, write `conf/config.yaml`, start once to capture the initial admin password, register a systemd unit, then drop in `apimain` and `strategy.html`. Full steps: `README.md` section 4.2.
- **Upgrade an existing deployment** — back up, then:

```bash
cd /root && tar xzf rustdesk-api-strategy-1.1.16-strategy9-linux-amd64.tar.gz
cd rustdesk-api-strategy
DEST_DIR=/opt/rustdesk-api SERVICE=rustdesk-api ./install.sh ./apimain
```

`install.sh` backs up the old `apimain` and database, replaces the binary, installs `strategy.html`, restarts and self-checks. It never touches `conf/config.yaml` or `data/`.

The frontend bundle `admin-frontend.tgz` is **not shipped in any release package**; build it from `deploy/admin-frontend/` (Node 22) or repack it from a deployed host, then run `./install-admin-frontend.sh /root/admin-frontend.tgz`.

Verify:

```bash
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:21114/_admin/
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:21114/_admin/strategy.html
curl -s http://127.0.0.1:21114/api/version
```

---

## Build

```bash
go mod download && go mod tidy
go build -trimpath -ldflags "-s -w" -o release/apimain cmd/apimain.go

# static linux/amd64, same as the release artifact
CGO_ENABLED=1 CC=musl-gcc CGO_LDFLAGS="-static" GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags "-s -w" -o release/apimain cmd/apimain.go
```

Frontend (Node 22):

```bash
git clone https://github.com/lejianwen/rustdesk-api-web.git    # baseline v1.2.0
cd rustdesk-api-web
git apply /path/to/deploy/admin-frontend/web.patch
mkdir -p src/views/strategy
cp /path/to/deploy/admin-frontend/views/strategy/index.vue src/views/strategy/index.vue
npm i && NODE_ENV=production npm run build
cd dist && tar czf admin-frontend.tgz .
```

---

## CI and releases

| Workflow | Trigger | Output |
| --- | --- | --- |
| `build-deb-rpm.yml` | tag `v*` / manual | full tar.gz, `.deb`, `.rpm`, `SHA256SUMS` (4) |
| `build.yml` | tag `v*.*.*` / manual | `linux-*` / `windows-*` archives + 3 debs (7) |

Both fire on the same tag, so one release carries 11 assets.

- Repository setting **Settings → Actions → General → Workflow permissions** must be **Read and write**, otherwise the release upload step fails with `Resource not accessible by integration`.
- `build.yml` declares `permissions: contents: write` and only uploads to releases on tag refs.
- Docker publishing is gated by the repository variable `ENABLE_DOCKER=true`; without Docker secrets the three docker jobs are skipped by design.

---

## Limitations

- Policies do not lock the client settings UI; enforcement relies on continuous re-push.
- `id-whitelist` is capped at 200 IDs per round.
- Server address, `key`, `ice-servers`, TLS/WS switches, `2fa`, `bot`, `preset-*`, `enable-trusted-devices` are blocked client-side and cannot be pushed.
- Archives and `rustdesk-api-server_*.deb` contain the base frontend without the policy menu.
- Paid edition still has: native group policy UI, alarm push, lockdown-level enforcement.

---

## License

MIT.

中文说明见 [`README.md`](README.md)，方案细节见 [`docs/strategy-sync.md`](docs/strategy-sync.md)。

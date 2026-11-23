# Running Connect locally

Connect has three moving parts: a **PostgreSQL** database, the **Go API**
(`backend/`) and the **Flutter app** (`frontend/`). Matching uses an
embedding model that runs locally in **Ollama**; no text leaves your machine.

```
Flutter app ──HTTP──► Go API :8080 ──► PostgreSQL :5432
                          └──────────► Ollama :11434 (embeddings)
```

## 1. Prerequisites

| Tool | Version | Needed for |
|---|---|---|
| [Go](https://go.dev/dl/) | 1.25+ | API |
| [Docker](https://www.docker.com/products/docker-desktop/) | any | PostgreSQL |
| [Ollama](https://ollama.com/download) | 0.40+ | semantic matching (optional, see below) |
| [Flutter](https://docs.flutter.dev/get-started/install) | 3.47+ (Dart 3.13.7+) | app |
| Android SDK + JDK 21 | API 36 | only for Android builds |

## 2. Start the database

```bash
docker run -d --name connect-postgres -e POSTGRES_USER=connect -e POSTGRES_PASSWORD=connect -e POSTGRES_DB=connect -p 5432:5432 postgres:16
```

Later sessions only need `docker start connect-postgres`.

If a native PostgreSQL already uses 5432 (or 5433), publish the container on
a free port such as `-p 127.0.0.1:15432:5432` and use that port in
`DATABASE_URL`. Use `127.0.0.1` rather than `localhost`: a native server
listening on `::1` would otherwise answer instead of the container. On
Windows, check that the port is not in a reserved range with
`netsh interface ipv4 show excludedportrange protocol=tcp`.

## 3. Start Ollama (embedding model)

```bash
ollama pull paraphrase-multilingual
```

Make sure Ollama is running (the desktop app, or `ollama serve`). The API
loads the model on startup and logs `embedding model ready`.

Without Ollama the API still works: it logs a warning and falls back to the
older keyword matcher, which only finds skills named literally in a request.
To switch embeddings off on purpose, set `EMBEDDING_ENABLED=false`.

Each match embeds the request, every candidate's profile fields and every
skill in one batch. Without a fast GPU that first batch can take longer than
the default `EMBEDDING_TIMEOUT` of 5 s; the API then logs
*embedding unavailable, using keyword matcher* on every request, because a
failed batch is never cached. Set `EMBEDDING_TIMEOUT=60s` when starting the
API to avoid this.

## 4. Start the API

The API reads its configuration from environment variables only
(see [`backend/internal/config/config.go`](../backend/internal/config/config.go)).
Two are required; `DEV_MODE=true` returns e-mail verification and
password-reset tokens in API responses, because there is no mail provider.

Bash:

```bash
cd backend
export DATABASE_URL='postgres://connect:connect@localhost:5432/connect?sslmode=disable'
export JWT_SECRET='local-dev-secret-at-least-32-characters-long'
export DEV_MODE=true
go run ./cmd/api
```

PowerShell:

```powershell
cd backend
$env:DATABASE_URL='postgres://connect:connect@localhost:5432/connect?sslmode=disable'
$env:JWT_SECRET='local-dev-secret-at-least-32-characters-long'
$env:DEV_MODE='true'
go run ./cmd/api
```

The API migrates the database on startup and listens on
`http://localhost:8080`. Check it with:

```bash
curl http://localhost:8080/healthz
```

Never use this `JWT_SECRET` outside your machine; real secrets belong in an
uncommitted `.env` or your deployment's secret store.

## 5. Load the demo data (optional)

Run this **after** the API has started once (it creates the tables).
It **deletes all existing data** and loads 30 users in 3 communities:

```bash
docker exec -i connect-postgres psql -U connect -d connect < backend/seed/demo.sql
```

All demo accounts use the password `ConnectDemo2026!`:

| Login | Role in the demo |
|---|---|
| `alex@demo.connect` | asks for help (requester) |
| `mia@demo.connect` | mutual contact, has pending intros |
| `sam@demo.connect` | designer Alex gets matched with |
| `jo@demo.connect` | already in an active chat |

Community invite codes: `CONNECT-DEMO`, `ALUMNI-TECH`, `DESIGN-CIRCLE`.

Try it: log in as Alex, pick *Connect Alumni* and ask *"Wer kann mir helfen,
die Oberfläche meiner App schöner und benutzerfreundlicher zu gestalten?"*.
The request never says "UI-Design", yet the matcher proposes a designer with
Mia as the mutual contact; log in as Mia to approve the intro.

### Variant: three users only

For a demo on three phones, load this seed instead of `demo.sql`. It also
deletes all existing data and creates one community (`CONNECT-DEMO`) with
`user1@demo.connect` (requester), `user2@demo.connect` (mutual contact and
community admin) and `user3@demo.connect` (UI designer), all with the password
`ConnectDemo2026!`:

```bash
docker exec -i connect-postgres psql -U connect -d connect < backend/seed/demo_three_users.sql
```

Start the API with `MATCH_MIN_COMMUNITY_SIZE=3`; with the default of 10 the
community is too small for matching. user1 asks the same question as above,
the matcher proposes user3 via user2, and user2 approves the intro.
`deal_scenario.sql` does not apply to this variant.

### Scenario: agree on a price in a chat

After `demo.sql`, this adds a freshly opened chat between Alex (requester)
and Sam (target) with no offer yet; both start with 100 points. Run it again
to reset the scenario:

```bash
docker exec -i connect-postgres psql -U connect -d connect < backend/seed/deal_scenario.sql
```

Log in as `alex@demo.connect` and `sam@demo.connect` in two separate browser
sessions (e.g. a normal and a private window, or the web build served on two
ports) to play both sides.

## 6. Start the app

### In the browser (quickest)

```bash
cd frontend
flutter pub get
flutter run -d chrome
```

The app calls `http://localhost:8080/api/v1` by default.

### On an Android emulator

The emulator reaches your PC as `10.0.2.2`, so build the API address into
the app:

```bash
cd frontend
flutter build apk --debug --dart-define=CONNECT_API_URL=http://10.0.2.2:8080/api/v1 --dart-define=CONNECT_WS_URL=ws://10.0.2.2:8080/api/v1
```

Start an emulator, then install and launch the APK:

```bash
adb install -r build/app/outputs/flutter-apk/app-debug.apk
```

Or run it directly with `flutter run` and the same `--dart-define` flags.
On a **physical phone**, use your PC's LAN IP instead of `10.0.2.2` and
allow port 8080 through the Windows firewall.

Debug builds may use plain HTTP; release builds require HTTPS.

## 7. Open the admin panel (optional)

The admin panel is served by the same API under
`http://localhost:8080/admin`. It is deliberately small: invite rotation and
community-scoped reports only. There is no dashboard, member management,
community settings or audit UI.

Log in with an existing Connect account that has an active `admin` membership.
In the demo data:

| Login | Admin of |
|---|---|
| `mia@demo.connect` | Connect Alumni |
| `jo@demo.connect` | Alumni Tech |
| `sam@demo.connect` | Design Circle |

All demo accounts use `ConnectDemo2026!`.

The production cookie defaults are `__Host-admin_session`, `Path=/`,
`Secure`, `HttpOnly` and `SameSite=Lax`. A `__Host-` cookie cannot be sent over
plain HTTP or use `Path=/admin`, so for local development start the API with:

```bash
export ADMIN_COOKIE_NAME=admin_session
export ADMIN_COOKIE_PATH=/admin
export ADMIN_COOKIE_SECURE=false
```

The invite code is displayed exactly once, in the response to the rotate
action. Only its SHA-256 hash is stored. Reports are scoped to one community;
a community admin gets 404 for another community's report or invite.

Every admin read and write writes an `audit_events` row with the community ID:
`admin.invite_viewed`, `admin.invite_rotated`, `admin.reports_listed`,
`admin.report_viewed` and `admin.report_resolved`. Report reasons and
resolution notes are not copied into audit metadata.

## 8. Run the tests

```bash
cd backend && go test ./... -race
cd frontend && flutter test && flutter analyze
```

Unit tests need neither the database nor Ollama.

## Configuration reference

The most useful settings (all optional except the first two):

| Variable | Default | Meaning |
|---|---|---|
| `DATABASE_URL` | – (required) | PostgreSQL connection string |
| `JWT_SECRET` | – (required) | at least 32 characters |
| `API_PORT` | `8080` | API port |
| `DEV_MODE` | `false` | expose verification/reset tokens in responses |
| `REQUIRE_EMAIL_VERIFICATION` | `true` | new accounts must verify before login |
| `EMBEDDING_ENABLED` | `true` | use Ollama embeddings for matching |
| `EMBEDDING_TIMEOUT` | `5s` | per-match embedding call; raise to `60s` on CPU-only or slow machines |
| `OLLAMA_URL` | `http://localhost:11434` | must be localhost or a private host |
| `EMBEDDING_MODEL` | `paraphrase-multilingual` | Ollama model name |
| `MATCH_MIN_SIMILARITY` | `0.45` | minimum request/profile similarity for a match |
| `MATCH_MIN_COMMUNITY_SIZE` | `10` | communities smaller than this get no matches |
| `ADMIN_SESSION_TTL` | `8h` | lifetime of an admin login session |
| `ADMIN_COOKIE_NAME` | `__Host-admin_session` | session cookie name; `__Host-` requires `Secure` and `Path=/` |
| `ADMIN_COOKIE_PATH` | `/` | session cookie path; use `/admin` with a non-prefixed dev cookie |
| `ADMIN_COOKIE_SECURE` | `true` | set to `false` only for local HTTP development |

App-side (`--dart-define`): `CONNECT_API_URL`, `CONNECT_WS_URL`,
`CONNECT_DEMO_INVITE`.

## Troubleshooting

| Symptom | Fix |
|---|---|
| `go`: *cannot find package …* | Go modules are switched off: `export GO111MODULE=on` (PowerShell: `$env:GO111MODULE='on'`). |
| API exits: *DATABASE_URL is required* / *JWT_SECRET must contain…* | Set the variables from step 4 in the same terminal. |
| API log: *embedding unavailable, using keyword matcher* | Ollama isn't running or the model isn't pulled (step 3). If the error says *context deadline exceeded*, set `EMBEDDING_TIMEOUT=60s`. |
| API starts but never logs *api listening* | `DATABASE_URL` reaches a different PostgreSQL (e.g. a native one on the same port). Use `127.0.0.1` and a free port (step 2). |
| Every request ends with *"Wir haben noch keine passende Person mit gemeinsamem Kontakt gefunden."* | A match needs a mutual contact, so the requester needs confirmed connections. Use the demo data or connect users first. |
| New account can't log in: *"Bitte bestätige zuerst deine E-Mail-Adresse."* | Verify with the token shown in dev mode, or set `REQUIRE_EMAIL_VERIFICATION=false`. |
| Android build: *Cannot execute …\java* | `JAVA_HOME` points to a missing JDK; set it to your JDK 21 folder. |
| Android app can't reach the API | Use `10.0.2.2` (emulator) or your LAN IP (phone), not `localhost`. |

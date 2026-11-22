# Admin panel runbook

Commands and steps to run the reduced community admin MVP
(invite rotation + community-scoped report inbox/detail/resolve) locally.

## 1. Start PostgreSQL

```bash
docker run -d --name connect-postgres \
  -e POSTGRES_USER=connect -e POSTGRES_PASSWORD=connect -e POSTGRES_DB=connect \
  -p 5432:5432 postgres:16
```

## 2. Start Ollama (optional, for embeddings)

```bash
ollama pull paraphrase-multilingual
```

## 3. Start the API (admin env vars)

```bash
cd backend
export DATABASE_URL='postgres://connect:connect@localhost:5432/connect?sslmode=disable'
export JWT_SECRET='local-dev-secret-at-least-32-characters-long'
export DEV_MODE=true
export ADMIN_COOKIE_NAME=admin_session
export ADMIN_COOKIE_PATH=/admin
export ADMIN_COOKIE_SECURE=false
go run ./cmd/api
```

The API listens on `http://localhost:8080`, migrates the database on start and
exposes health at `http://localhost:8080/healthz`.

## 4. Load demo data (optional)

```bash
docker exec -i connect-postgres psql -U connect -d connect < backend/seed/demo.sql
```

## 5. Log into the admin panel

Open `http://localhost:8080/admin`.

Demo accounts with an `admin` membership in a demo community:

| Login | Admin of |
|---|---|
| `mia@demo.connect` | Connect Alumni |
| `jo@demo.connect` | Alumni Tech |
| `sam@demo.connect` | Design Circle |

Password: `ConnectDemo2026!` (all demo accounts share it). Because `DEV_MODE=true`
e-mail verification is bypassed for new accounts; for existing demo users make
sure the stored account is verified.

## 6. Admin flows

- Invite rotation:

  ```bash
  curl -i -X POST 'http://localhost:8080/admin/communities/<COMMUNITY_ID>/invite/rotate' \
    -H 'Content-Type: application/x-www-form-urlencoded' \
    -d 'csrf_token=<TOKEN>&' \
    --cookie '__Host-admin_session=<SESSION_TOKEN>'
  ```

  The raw invite code is returned exactly once in the response body; only the
  SHA-256 hash is stored in `communities.invite_code_hash`.

- Reports list:

  ```bash
  curl -i 'http://localhost:8080/admin/communities/<COMMUNITY_ID>/reports?status=open&limit=50'
  ```

- Report detail:

  ```bash
  curl -i 'http://localhost:8080/admin/reports/<REPORT_ID>'
  ```

- Resolve (dismiss):

  ```bash
  curl -i -X POST 'http://localhost:8080/admin/reports/<REPORT_ID>/resolve' \
    -H 'Content-Type: application/x-www-form-urlencoded' \
    -d 'csrf_token=<TOKEN>&note=<OPTIONAL_NOTE>'
  ```

## 7. Production-style admin cookie (optional)

For HTTPS deployments use the defaults:

```bash
export ADMIN_COOKIE_NAME=__Host-admin_session
export ADMIN_COOKIE_PATH=/
export ADMIN_COOKIE_SECURE=true
```

A `__Host-` cookie requires `Secure` and `Path=/`.

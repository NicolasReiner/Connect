# CLAUDE.md — [PlatformName]

Single source of truth for AI‑assisted development. Global `~/.claude/` rules still apply.

## 1. Stack & Layout

| Layer | Tech |
|-------|------|
| Frontend | Flutter 3.24+, Dart, Riverpod, Dio |
| Backend | Go 1.21+, Chi, GORM/sqlx |
| DB | PostgreSQL 15+ |
| Tests | `flutter_test` + `mockito`, `go test` + `testify` |

frontend/lib/{core/config,data,features,routes,shared}
backend/{cmd/api,internal/{domain,handler,service,repository,config},migrations}
.github/workflows/ci.yml
text


Clean Architecture on both sides: **domain → service → repository → handler** (Go) and **domain → data → presentation** (Flutter). Inner layers know nothing about outer layers.

## 2. Config — ONE File Per Stack (Hard Rule)

No hard‑coded colors, spacing, strings, URLs, or flags outside these files.

**`frontend/lib/core/config/app_config.dart`** — platform name, API URL, feature flags, colors, spacing, radius, typography, animations, `buildTheme()`:

```dart
abstract final class AppConfig {
  static const platformName = '[PlatformName]';
  static const apiBaseUrl   = 'https://api.example.com';
  static const enablePayments = false;

  static const primary   = Color(0xFF1E88E5);
  static const surface   = Color(0xFFFFFFFF);
  static const error     = Color(0xFFD32F2F);

  static const spaceSm = 8.0, spaceMd = 16.0, spaceLg = 24.0;
  static const radiusMd = 8.0, elevationCard = 2.0;
  static const fontFamily = 'Inter';

  static ThemeData buildTheme(Brightness b) => ThemeData(
    useMaterial3: true,
    colorScheme: ColorScheme.fromSeed(
      seedColor: primary, brightness: b, error: error, surface: surface),
    fontFamily: fontFamily,
  );
}
```
backend/internal/config/config.go — typed, validated, injected:



backend/internal/config/config.go — typed, validated, injected:
```go
type Config struct {
    PlatformName   string
    Port           int
    DatabaseDSN    string
    JWTSecret      string
    EnablePayments bool
}
func Load() (*Config, error) { /* read env, validate, return */ }

```
Never os.Getenv outside config.go. Secrets live in .env (never committed).
3. OOP & Readability

    Go: small interfaces (1–3 methods); structs implement implicitly; inject dependencies — never construct inside functions.

    Dart: constructor injection via Riverpod; immutable models (Freezed / @immutable); dumb widgets, logic in controllers.

    Readability > cleverness: explicit names, function ≤ 40 lines, file ≤ 300 lines, early returns, no magic numbers.

4. Testing (Mandatory Gate)

    Pyramid: 50–60 % unit, 20–25 % widget/integration, 5–10 % E2E.

    Coverage: ≥ 80 % overall, ≥ 95 % critical paths (auth/payments), 100 % of new code per PR.

    Every exported Go service method, repository contract, and handler is tested (table‑driven). Every Flutter use case, controller, and non‑trivial widget is tested.

    Mock via interfaces (mockito / testify/mock). No real DB in unit tests.

5. CI Gate — No Merge to main Without All Passing
Check	Command
Go lint	golangci-lint run
Dart lint	flutter analyze
Go tests	go test ./... -race -coverprofile=coverage.out
Flutter tests	flutter test --coverage
Coverage	fail if < 80 %
Build	go build ./... · flutter build apk --debug

Enforce via GitHub branch protection → Require status checks.
<<<<<<< HEAD
```yaml
# .github/workflows/ci.yml (sketch)
on: [pull_request]
jobs:
  backend:  { runs-on: ubuntu-latest, steps: [checkout, setup-go, go-test, lint] }
  frontend: { runs-on: ubuntu-latest, steps: [checkout, flutter-action, flutter-test, analyze] }

```
=======

6. Conventions

    Naming: Go snake_case.go / PascalCase; Dart snake_case.dart / camelCase; DB snake_case plural.

    Format: gofmt, dart format (via pre‑commit). Never enforce by hand what a formatter does.

    Comments: explain why, not what. Doc‑comment every exported Go symbol.

    Commits: Conventional (feat:, fix:, test:, refactor:, chore:). Branch feat/…, fix/…. PRs < 400 LOC.

    Never commit secrets; never comment out code in main.

7. Commands
```text
cd frontend && flutter run | flutter test --coverage | flutter analyze
cd backend  && go run ./cmd/api | go test ./... -race | golangci-lint run
make test   # both stacks
make lint
```
=======

8. Rules for AI Agents

    One config file per stack. Do not add colors.dart, constants.dart, theme/ dirs — extend AppConfig / Config instead.

    Ask before architectural changes; do not introduce patterns unprompted.

    Run the full test suite before proposing a merge.

    Do not modify config files without updating their tests.

    Composition over inheritance (Dart); interfaces over structs (Go). No any/interface{} when a typed alternative exists.

    Keep this file concise; it loads into every AI conversation.

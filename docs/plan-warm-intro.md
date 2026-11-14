# Plan: Warm-Intro-Vermittlung für geschlossene Netzwerke

**Projekt:** Connect — Software Praktikum WS 2026/27
**Status:** Entwurf zur Review
**Branch:** `feat/warm-intro-plan`
**Grundlage:** [`Claude.md`](../Claude.md) (Stack, Clean Architecture, Test- und CI-Regeln)

---

## 1. Zielbild

Connect hilft Mitgliedern geschlossener Netzwerke, in **einem Satz** die passende Person zu finden — ohne Kaltakquise. Jede Kontaktaufnahme läuft über einen **gemeinsamen Kontakt**, der die Einführung bestätigt.

**Kernversprechen**

- **Requester:** „Ein Satz genügt — und du bekommst eine empfohlene, warme Einführung.“
- **Zielperson:** „Nur relevante, vorab geprüfte Anfragen über Menschen, denen du vertraust.“
- **Mutual Contact:** „Du behältst die Kontrolle darüber, wen du wem vorstellst.“

**Pilot-Erfolgskriterien** (erste Community, Auswertung nach vier Wochen)

| Metrik | Zielwert |
|---|---|
| Anfragen mit gefundenem Match | ≥ 60 % |
| Zustimmungsrate der Mutual Contacts | ≥ 50 % |
| Antwortrate der Zielperson innerhalb von 72 h | ≥ 60 % |
| Median Zeit von Anfrage bis Intro-Entscheidung | < 24 h |
| p95 Latenz der Match-Berechnung | < 2 s |
| Direkte Kontaktaufnahme im Produkt | technisch nicht möglich |
| Schwere Datenschutzvorfälle | 0 |

Die Werte sind Produkthypothesen und werden nach dem Pilot angepasst.

---

## 2. Problem und Lösungsansatz

In geschlossenen Netzwerken ist bekannt, **wer** helfen könnte, aber nicht ohne Weiteres **wie** man legitim an diese Person herantritt. LinkedIn & Co. erzeugen stattdessen kalte, ignorierte Anfragen.

Connect dreht das Modell um:

1. Der Requester beschreibt sein Anliegen in einem Satz.
2. Das System findet eine passende Zielperson **und** einen gemeinsamen Kontakt.
3. Der gemeinsame Kontakt entscheidet, ob er die beiden vorstellt.
4. Erst nach Zustimmung entsteht ein Chat zwischen Requester und Zielperson. Der Mutual Contact öffnet nur die Tür und ist nicht Teil des Chats.

Dadurch ist jeder Kontakt mit einer Empfehlung verbunden. Die Zielperson wird nicht mit fremden Anfragen überhäuft, und der Mutual Contact behält die Kontrolle über sein Netzwerk.

---

## 3. Scope

### 3.1 MVP (Must-have)

| Bereich | Umfang |
|---|---|
| Community | Beitritt über Einladungscode / Community-Link; geschlossene Mitgliedschaft |
| Onboarding | Profil, Skills, Interessen, Verfügbarkeit, explizite DSGVO-Opt-ins |
| Netzwerk | Explizite, beidseitig bestätigte Verbindungen; Blockieren |
| Anfrage | Ein Satz (max. 280 Zeichen), Community-Auswahl, Statusverfolgung |
| Matching | Skill-/Interessen-Matching innerhalb der Community; genau ein bester Mutual Contact |
| Warm Intro | Inbox für Mutual Contacts, Zustimmen/Ablehnen, 72-h-Ablauf |
| Benachrichtigung | In-App-Benachrichtigungen; E-Mail optional |
| Chat | Automatischer Chat zwischen Requester und Zielperson nach Zustimmung, Textnachrichten |
| Vertrauen | Melden, Blockieren, Kontingente gegen Spam |
| Datenschutz | Einwilligungen widerrufen, Datenexport, Account-Löschung |
| Betrieb | Audit-Log, Rate Limits, Migrations, Seed-Daten für Demo |

### 3.2 Bewusst nicht im MVP

- Import von LinkedIn-/Universitäts-Kontakten oder Scraping externer Netze
- KI-/LLM-Matching über Drittanbieter (Datenschutz- und Kostenrisiko)
- Direktnachrichten ohne Mutual Contact
- Gruppenchats (mehr als zwei Personen), Dateianhänge, Video-/Terminplanung
- Native Push-Nachrichten (FCM/APNs), Mehrsprachigkeit
- Skill-Zertifizierung, Endorsements, Reputationsscores
- Community-Administration mit umfangreichen Moderationsrechten
- Bezahlfunktionen (virtuelle Punkte im Chat sind kein Geld, siehe [`plan-auftrag-punkte.md`](plan-auftrag-punkte.md))

### 3.3 Spätere Ausbaustufen

- E-Mail- und Push-Benachrichtigungen
- Mehrere Kandidaten pro Anfrage und intelligente Rematch-Strategie
- Optionale Embedding-basierte Semantik **hinter derselben Matcher-Schnittstelle**
- SSO für Universitäten, Community-Admin-Dashboard
- Feedback nach dem Intro („Hat es geholfen?“) und Qualitätsmetriken
- Direktkontakt für bereits verbundene Personen

---

## 4. Begriffe und Rollen

| Begriff | Bedeutung |
|---|---|
| **Requester** | Person, die ein Anliegen einreicht |
| **Target / Zielperson** | Person, die laut Profil helfen kann |
| **Mutual Contact / Türöffner** | Bestätigte Verbindung zu Requester **und** Target; entscheidet über die Einführung |
| **Intro Request** | Konkrete Einführungsanfrage für eine Anfrage, eine Zielperson und einen Mutual Contact |
| **Connection** | Beidseitig bestätigte Verbindung zwischen zwei Nutzern |
| **Community** | Geschlossener Kreis, in dem Matching stattfindet |
| **Match** | Vorschlag aus Zielperson + Mutual Contact inkl. Begründung |

### 4.1 Berechtigungsmatrix

| Aktion | Requester | Target | Mutual Contact | Community-Admin |
|---|---:|---:|---:|---:|
| Anfrage erstellen | ✅ | ✅ | ✅ | ✅ |
| Eigenes Profil/Skills bearbeiten | ✅ | ✅ | ✅ | ✅ |
| Einwilligungen verwalten | ✅ | ✅ | ✅ | — |
| Zielperson vor Zustimmung sehen | ❌ | — | ✅ | ❌ |
| Intro-Inbox sehen | — | — | ✅ | ❌ |
| Intro zustimmen/ablehnen | — | — | ✅ | ❌ |
| Chat lesen/schreiben | ✅ | ✅ | ❌ | ❌ |
| Chat verlassen | ✅ | ✅ | — | — |
| Nutzer melden/blockieren | ✅ | ✅ | ✅ | — |
| Community einladen | — | — | — | ✅ |
| Gemeldete Inhalte prüfen | — | — | — | ✅ (auditiert) |

---

## 5. Nutzerflüsse

### 5.1 Onboarding

1. **Beitritt:** Nutzer öffnet Einladungslink oder gibt Community-Code ein.
2. **Konto:** Registrierung mit E-Mail und Passwort (oder später SSO).
3. **Profil:** Anzeigename, Headline, Kurzbio, Sprachen, Zeitzone, Verfügbarkeit.
4. **Skills & Interessen:** Mindestens ein Skill; Vorschläge aus kontrolliertem Skill-Katalog, Freitext wird normalisiert. Interessen als freie Tags.
5. **Datenschutz:** Getrennte, **nicht vorangehakte** Checkboxen:
   - Profil- und Skill-Daten für Matching verarbeiten (erforderlich)
   - Bestätigte Verbindungen für Mutual-Contact-Ermittlung nutzen (erforderlich)
   - Optionale E-Mail-Benachrichtigungen
   - Jeweils Link zur Datenschutzerklärung und klare Erklärung, was passiert.
6. **Netzwerk:** Nutzer kann Community-Mitglieder suchen und eine Verbindung anfragen; die andere Seite muss bestätigen. Kein Import externer Kontakte im MVP.
7. **Abschluss:** Profil ist sichtbar; Hinweis, dass ohne bestätigte Verbindungen keine Warm Intros möglich sind.

**Akzeptanzkriterien**

- Ohne die beiden erforderlichen Einwilligungen kann keine Anfrage gestellt werden.
- Einwilligungen sind granular, versioniert und in den Einstellungen widerrufbar.
- Es werden keine sensiblen Daten (Art. 9 DSGVO) abgefragt; Freitextfelder enthalten einen Hinweis darauf.
- Ein Nutzer kann das Onboarding abschließen, auch wenn er noch keine Verbindung hat.

### 5.2 Anfrage → Warm Intro → Chat (Happy Path)

1. Requester wählt eine Community und formuliert sein Anliegen in **einem Satz** (max. 280 Zeichen).
2. System prüft Einwilligungen, Kontingente, Mindestlänge und Moderation.
3. Matching ermittelt Zielkandidaten, gemeinsame Kontakte und den besten Pfad.
4. Es wird **genau ein** Intro Request mit Status `PENDING` erzeugt. Der Mutual Contact erhält eine Benachrichtigung.
5. Der Requester sieht: „Wir haben einen gemeinsamen Kontakt gefunden: Mia K. Sie entscheidet, ob sie dich vorstellt.“ Die **Zielperson bleibt bis zur Zustimmung verborgen**.
6. Der Mutual Contact öffnet die Intro-Inbox und sieht:
   - Anliegen des Requesters
   - Kurzprofil des Requesters
   - Kurzprofil der Zielperson
   - passende Skills und eine kurze Begründung
   - Aktionen „Ja, vorstellen“ / „Nein, nicht jetzt“ (Ablehnungsgrund optional; wird nicht an den Requester weitergegeben)
7. Bei Zustimmung werden in einer Transaktion angelegt:
   - Chat mit genau zwei Mitgliedern: Requester und Target (der Mutual Contact ist kein Mitglied)
   - Systemnachricht mit Anliegen und Einführungskontext
   - Benachrichtigungen an Requester und Target; der Mutual Contact sieht die Bestätigung in seiner Inbox
8. Die Zielperson erhält die Info erst mit dem Chat. Sie kann den Chat **verlassen** („Kein Interesse“); damit endet die Vermittlung.
9. Der Requester kann die Anfrage als „erledigt“ markieren. Ohne Aktivität wird sie nach 14 Tagen automatisch geschlossen.

**Sichtbarkeitsregeln**

| Information | Vor Zustimmung | Nach Zustimmung |
|---|---|---|
| Name der Zielperson | ❌ | ✅ |
| Skills der Zielperson | nur aggregiert als Match-Begründung | ✅ |
| Name des Mutual Contact | ✅ | ✅ |
| Anliegen-Text | ✅ (eigene Anfrage) | ✅ |
| Chat | ❌ | ✅ (nur Mitglieder) |

### 5.3 Alternativpfade

| Fall | Verhalten |
|---|---|
| Kein Skill-Match | Status `NO_MATCH`, Tipps zum Formulieren/Erweitern des Profils; kein Kaltkontakt |
| Zielperson gefunden, aber kein gemeinsamer Kontakt | Kein Intro; Hinweis, dass eine Verbindung fehlt |
| Mutual Contact lehnt ab | Status `INTRO_DECLINED`; Requester kann neu suchen |
| Intro läuft nach 72 h ab | Status `EXPIRED`; Requester kann neu suchen |
| Zielperson verlässt Chat | Status `CLOSED_BY_TARGET`; keine weiteren Nachrichten |
| Einwilligung widerrufen | Keine neuen Matches; laufende Intros werden abgebrochen, Chat bleibt lesbar |
| Blockierung | Blockierte Person wird nie als Target/Contact vorgeschlagen; bestehender Chat wird geschlossen |

### 5.4 Ablaufdiagramm

```mermaid
sequenceDiagram
    actor R as Requester
    participant API as Backend
    participant M as Matching
    actor MC as Mutual Contact
    actor T as Target

    R->>API: POST /requests (Satz + Community)
    API->>API: Consent, Quota, Moderation prüfen
    API->>M: Match(text, community)
    M-->>API: Target + Mutual Contact + Begründung
    API->>MC: Benachrichtigung "Alex sucht UI-Design, Sam kann helfen"
    Note over R: Zielperson bleibt verborgen
    MC->>API: Intro annehmen
    API->>API: Chat (Requester + Target) + Systemnachricht anlegen
    API-->>R: Chat freigeschaltet
    API-->>T: Chat freigeschaltet
    API-->>MC: Einführung bestätigt (kein Chat-Zugang)
    R->>API: Nachricht
    API-->>T: Nachricht
    T->>API: Antwort
    API-->>R: Antwort
```

### 5.5 Zustandsmodell der Anfrage

```mermaid
stateDiagram-v2
    [*] --> SUBMITTED
    SUBMITTED --> MATCHING
    MATCHING --> WAITING_FOR_INTRO: Treffer
    MATCHING --> NO_MATCH: kein Treffer
    WAITING_FOR_INTRO --> CHAT_ACTIVE: MC stimmt zu
    WAITING_FOR_INTRO --> INTRO_DECLINED: MC lehnt ab
    WAITING_FOR_INTRO --> EXPIRED: 72 h ohne Entscheidung
    INTRO_DECLINED --> MATCHING: Rematch
    INTRO_DECLINED --> NO_MATCH: Versuchslimit erreicht
    EXPIRED --> MATCHING: Rematch
    EXPIRED --> NO_MATCH: Versuchslimit erreicht
    NO_MATCH --> MATCHING: erneut suchen
    CHAT_ACTIVE --> COMPLETED: erledigt / 14 Tage inaktiv
    CHAT_ACTIVE --> CLOSED_BY_TARGET: Target verlässt Chat
    SUBMITTED --> CANCELLED: Requester bricht ab
    MATCHING --> CANCELLED: Requester bricht ab
    WAITING_FOR_INTRO --> CANCELLED: Requester bricht ab
    CHAT_ACTIVE --> CANCELLED: Requester bricht ab
```

**Übergangsregeln**

| Übergang | Auslöser | Guard | Nebenwirkung |
|---|---|---|---|
| `MATCHING → WAITING_FOR_INTRO` | System | Kandidat + Contact gefunden | Intro `PENDING`, Notification |
| `WAITING_FOR_INTRO → CHAT_ACTIVE` | Mutual Contact | Status `PENDING`, Actor = Contact | Chat + Systemnachricht + Notifications |
| `WAITING_FOR_INTRO → INTRO_DECLINED` | Mutual Contact | Status `PENDING`, Actor = Contact | Notification an Requester |
| `WAITING_FOR_INTRO → EXPIRED` | Worker | `expires_at < now` | Notification, Rematch erlaubt |
| `CHAT_ACTIVE → COMPLETED` | Requester / Worker | Mitglied des Chats; Worker nur ohne offenes/angenommenes Angebot | Chat schreibgeschützt; angenommener Auftrag zahlt Punkte an Target |
| `CHAT_ACTIVE → CLOSED_BY_TARGET` | Target (verlassen oder „Auftrag ablehnen“) | Mitglied des Chats | Chat schreibgeschützt; reservierte Punkte zurück an Requester |

Zustandsübergänge werden **atomar** mit `UPDATE ... WHERE status = :expected` ausgeführt, damit Doppelklicks und parallele Requests keinen zweiten Chat erzeugen.

---

## 6. Funktionale Anforderungen

| ID | Anforderung | Akzeptanzkriterium |
|---|---|---|
| FR-01 | Registrierung/Login | E-Mail + Passwort; E-Mail-Verifikation; Passwort-Reset; sichere Session; Logout möglich |
| FR-02 | Community-Beitritt | Nur mit gültigem Einladungscode/Link; Mitgliedschaft aktiv |
| FR-03 | Profil & Skills | Profil speicherbar; mind. 1 Skill; Skills normalisiert |
| FR-04 | Einwilligungen | Zwei erforderliche Opt-ins; separat widerrufbar; versioniert |
| FR-05 | Verbindungen | Anfrage + Bestätigung; keine einseitigen Edges |
| FR-06 | Blockieren | Blockierte Person wird nicht gematcht; Chat geschlossen |
| FR-07 | Anfrage | Ein Satz, 1–280 Zeichen; Status einsehbar |
| FR-08 | Matching | Nur aktive Mitglieder derselben Community; genau ein Contact |
| FR-09 | Datenschutz im Match | Zielperson vor Zustimmung nicht identifizierbar |
| FR-10 | Intro-Inbox | Nur designierter Contact sieht und entscheidet |
| FR-11 | Benachrichtigung | In-App bei Intro, Entscheidung, Chat-Start |
| FR-12 | Intro-Chat | Automatisch bei Zustimmung; genau zwei Mitglieder (Requester, Target), Mutual Contact ausgeschlossen |
| FR-13 | Target-Ausstieg | Target kann Chat verlassen; Status wird geschlossen |
| FR-14 | Rematch | Max. 3 Versuche; abgelehnte Ziele 30 Tage ausgeschlossen |
| FR-15 | Melden | Meldegrund + Referenz; Admin-Zugriff auditiert |
| FR-16 | DSGVO-Self-Service | Export als JSON; Löschung mit Anonymisierung |
| FR-17 | Audit | Sicherheitsrelevante Aktionen ohne Klartext-Anliegen protokolliert |
| FR-18 | Benachrichtigungszentrum | Gelesen/ungelesen; Deep Link zum Objekt |

---

## 7. UI/UX (Flutter)

### 7.1 Screens

| Screen | Route | Zweck | Wichtige Zustände |
|---|---|---|---|
| Onboarding Profil | `/onboarding/profile` | Basisdaten | laden, Fehler, Pflichtfelder |
| Onboarding Skills | `/onboarding/skills` | Skills/Interessen | Suche, Vorschläge, leer |
| Onboarding Datenschutz | `/onboarding/consent` | Opt-ins | nicht bestätigt, bestätigt, Widerruf |
| Onboarding Netzwerk | `/onboarding/network` | Verbindungen | keine Verbindungen, Anfrage gesendet |
| Home / Anfrage | `/` | Ein-Satz-Suche | leer, Fokus, Laden, Fehler |
| Anfrage-Status | `/requests/:id` | Fortschritt | matching, waiting, declined, expired, chat |
| Intro-Inbox | `/intros` | Entscheidungen für Contacts | leer, neu, überfällig |
| Intro-Detail | `/intros/:id` | Profile + Entscheidung | pending, approved, declined |
| Chat-Liste | `/chats` | Intro-Chats | leer, ungelesen |
| Chat | `/chats/:id` | Einführung + Austausch | laden, senden, geschlossen, verlassen |
| Profil | `/profile` | eigenes Profil | Ansicht/Bearbeitung |
| Einstellungen | `/settings` | Datenschutz, Konto | Consent-Status, Export, Löschen |
| Benachrichtigungen | `/notifications` | Aktivitäten | leer, ungelesen |

### 7.2 UX-Regeln

- **Ein Eingabefeld** auf dem Home-Screen, kein Personen-Autocomplete. Beispielsätze als Chips, z. B. „Ich suche jemanden für UI-Design-Feedback.“
- **Transparenz:** Jeder Status erklärt, wer als Nächstes handelt und wer was sehen kann.
- **Keine Dark Patterns:** Ablehnen ist genauso einfach wie Zustimmen; kein vorausgewähltes Opt-in; keine künstliche Verknappung.
- **Zielperson schützen:** Vor Zustimmung nur „gemeinsamer Kontakt gefunden“, keine Namens-, Foto- oder Skill-Details, die eine Identifikation ermöglichen.
- **Barrierefreiheit:** WCAG 2.1 AA, ausreichende Kontraste, Screenreader-Labels, Touch-Ziele ≥ 44 px.
- **Sprache:** Deutsch zuerst; Texte zentral in `AppConfig` bzw. Lokalisierungsdateien, keine verstreuten Strings.
- **Fehlerzustände:** verständliche deutsche Meldungen, Retry, keine technischen Details.
- **Ladezustände:** Skeleton für Listen, Button-Spinner bei Entscheidungen, optimistische Chat-Nachrichten mit Fehler-Retry.

### 7.3 Wichtige Texte

| Kontext | Text |
|---|---|
| Intro-Benachrichtigung an Contact | „Alex sucht Unterstützung bei UI-Design. Sam kann helfen. Möchtest du die beiden vorstellen?“ |
| Buttons | „Ja, vorstellen“ / „Nein, nicht jetzt“ |
| Requester nach Einreichung | „Wir haben einen gemeinsamen Kontakt gefunden. Mia entscheidet, ob sie euch vorstellt.“ |
| Requester bei Ablehnung | „Mia konnte die Einführung gerade nicht übernehmen. Du kannst es mit einer anderen Person versuchen.“ |
| Target beim Chat-Start | „Mia hat dich mit Alex bekannt gemacht. Alex sucht Unterstützung bei UI-Design.“ |
| Target-Ausstieg | „Kein Interesse — Chat verlassen“ |
| Kein Match | „Wir haben noch keine passende Person mit gemeinsamem Kontakt gefunden. Formuliere dein Anliegen konkreter oder erweitere dein Netzwerk.“ |

---

## 8. Architektur

### 8.1 Leitplanken aus `Claude.md`

- **Backend:** Go 1.21+, Chi, GORM/sqlx, PostgreSQL 15+.
- **Frontend:** Flutter 3.24+, Dart, Riverpod, Dio.
- **Clean Architecture:** `domain → service → repository → handler` (Go), `domain → data → presentation` (Flutter).
- **Konfiguration:** nur `backend/internal/config/config.go` und `frontend/lib/core/config/app_config.dart`; keine verstreuten Farben, URLs, Flags.
- **Tests:** `go test` + testify, `flutter_test` + mockito; Coverage-Gates gemäß `Claude.md`.
- **Keine Architekturänderung ohne ADR** (siehe Abschnitt 16.3).

### 8.2 Backend-Struktur

```text
backend/
  cmd/api/main.go
  internal/
    config/config.go
    domain/            # Entities, Value Objects, Repository-Interfaces
      user.go
      profile.go
      skill.go
      community.go
      connection.go
      consent.go
      request.go
      intro.go
      chat.go
      notification.go
    service/
      auth/
      profile/
      network/
      request/
      matching/
      intro/
      chat/
      consent/
      notification/
    repository/postgres/   # sqlx-Implementierungen
    handler/               # HTTP-Handler, DTOs, Validierung
    middleware/            # Auth, Rate Limit, Request ID, Recover
    worker/                # Expiry, Outbox, Rematch
  migrations/
```

**Entscheidung:** `sqlx` + `pgx` statt GORM. Begründung: explizite SQL-Queries für Graph-Traversierung, Full-Text-Search und nachvollziehbare Performance. Wird als ADR dokumentiert.

**Zentrale Interfaces (Beispiele)**

```go
type Matcher interface {
    Match(ctx context.Context, input MatchInput) (MatchResult, error)
}

type IntroRepository interface {
    Create(ctx context.Context, intro *domain.IntroRequest) error
    GetForUpdate(ctx context.Context, id uuid.UUID) (*domain.IntroRequest, error)
    UpdateStatus(ctx context.Context, id uuid.UUID, from, to domain.IntroStatus) error
    ListInbox(ctx context.Context, contactID uuid.UUID, page Page) ([]domain.IntroRequest, error)
}

type NotificationPublisher interface {
    Publish(ctx context.Context, tx pgx.Tx, event domain.NotificationEvent) error
}
```

- Services konstruieren keine Abhängigkeiten selbst; Injektion über `main.go`.
- Transaktionen werden im Service über eine schmale `TxManager`-Schnittstelle gesteuert.
- Handler enthalten keine Business-Logik, nur Mapping, Validierung und AuthZ-Eingang.

### 8.3 Frontend-Struktur

```text
frontend/lib/
  core/config/app_config.dart
  data/
    api/               # Dio-Client, API-Clients
    dto/               # JSON-DTOs
    repositories/      # Implementierungen der Feature-Repository-Interfaces
  features/
    onboarding/
      domain/
      application/     # Riverpod-Controller/Provider
      presentation/
    requests/
    intros/
    chat/
    network/
    profile/
    notifications/
    settings/
  routes/
  shared/              # wiederverwendbare Widgets, Formatierung
```

- **Riverpod** für Zustand und Dependency Injection; **Dio** für HTTP; **`go_router`** für Navigation.
- DTOs bleiben in `data`, Domain-Entities in den Features; Mapping an der Datenschichtgrenze.
- Widgets bleiben dumm; Logik in Controllern/Use-Cases.
- Tokens in `flutter_secure_storage`, nicht in SharedPreferences.
- Chat: REST für Historie/Senden, WebSocket für Live-Updates; Polling als Fallback.

**Neue Dependencies (in M0 festzulegen und zu begründen)**

`flutter_riverpod`, `dio`, `go_router`, `freezed_annotation`, `json_annotation`, `flutter_secure_storage`, `web_socket_channel`, `intl`, `flutter_localizations`; dev: `build_runner`, `freezed`, `json_serializable`, `mockito`.

### 8.4 Komponentenübersicht

```mermaid
flowchart LR
    App[Flutter App] -->|HTTPS/JSON| API[Chi HTTP API]
    App <-->|WebSocket| WS[Chat Hub]
    API --> Auth[Auth & Consent]
    API --> SVC[Domain Services]
    WS --> Chat[Chat Service]
    SVC --> Repo[Repositories / sqlx]
    Chat --> Repo
    Repo --> DB[(PostgreSQL 15+)]
    SVC --> Outbox[(Notification Outbox)]
    Worker[Worker] --> Outbox
    Worker --> Mail[E-Mail optional]
    Worker --> DB
```

### 8.5 Transaktionsgrenzen und Nebenläufigkeit

- **Anfrage anlegen:** Consent + Quota prüfen, Request insert, Matching lesend ausführen, Match/Intro/Notification insert — in einer Transaktion. Bei p95 > 2 s wird das Matching in einen Worker ausgelagert; Status bleibt `MATCHING`.
- **Intro entscheiden:** `SELECT ... FOR UPDATE` auf den Intro-Datensatz, Status prüfen, atomar aktualisieren, Chat + Mitglieder + Systemnachricht + Outbox insert. Idempotenz: erneute Zustimmung durch denselben Contact liefert den aktuellen Zustand (200), abweichende Entscheidung 409.
- **Chat senden:** Mitgliedschaft prüfen, Nachricht insert, WebSocket-Broadcast nach Commit.
- **Benachrichtigungen:** Transactional Outbox; Worker mit Retry und Dead-Letter. E-Mail enthält keine vertraulichen Details, nur einen Link in die App.
- **Expiry:** Cron/Worker prüft `PENDING`-Intros mit `expires_at < now()` und setzt sie auf `EXPIRED`.

---

## 9. Datenmodell

### 9.1 ERD (vereinfacht)

```mermaid
erDiagram
    USERS ||--|| PROFILES : has
    USERS ||--o{ USER_SKILLS : has
    SKILLS ||--o{ USER_SKILLS : tagged
    USERS ||--o{ MEMBERSHIPS : joins
    COMMUNITIES ||--o{ MEMBERSHIPS : contains
    USERS ||--o{ CONNECTIONS : connects
    USERS ||--o{ REQUESTS : creates
    REQUESTS ||--o{ MATCH_CANDIDATES : produces
    MATCH_CANDIDATES ||--|| INTRO_REQUESTS : becomes
    INTRO_REQUESTS ||--|| CHATS : opens
    CHATS ||--o{ CHAT_MEMBERS : has
    CHATS ||--o{ MESSAGES : contains
    USERS ||--o{ CONSENTS : grants
    USERS ||--o{ NOTIFICATIONS : receives
```

### 9.2 Tabellen und Constraints

| Tabelle | Wichtige Felder | Constraints / Indizes |
|---|---|---|
| `users` | `id uuid`, `email citext`, `password_hash`, `display_name`, `status`, `locale`, `email_verified_at`, `created_at` | unique `email`; Status `active/suspended/deleted` |
| `profiles` | `user_id`, `headline`, `bio`, `timezone`, `availability`, `avatar_url`, `open_to_intros` | PK/FK `user_id`; `open_to_intros` default true |
| `sessions` | `id`, `user_id`, `refresh_token_hash`, `expires_at`, `revoked_at`, `user_agent`, `created_at` | Index `(user_id, revoked_at)`; Token nur gehasht |
| `skills` | `id`, `canonical_name`, `aliases text[]` | unique `canonical_name`; GIN auf `aliases` |
| `user_skills` | `user_id`, `skill_id`, `level`, `years` | PK `(user_id, skill_id)`; Index `skill_id` |
| `user_interests` | `user_id`, `label` | PK `(user_id, label)` |
| `communities` | `id`, `name`, `slug`, `invite_code_hash`, `invite_policy`, `status` | unique `slug`; Einladungscode gehasht |
| `memberships` | `community_id`, `user_id`, `role`, `status`, `joined_at` | PK `(community_id, user_id)`; Index `(user_id, status)` |
| `connections` | `id`, `user_low_id`, `user_high_id`, `status`, `requested_by`, `is_trusted`, `created_at`, `accepted_at` | unique `(user_low_id, user_high_id)`; Check `user_low_id < user_high_id`; Index beide Spalten |
| `blocks` | `blocker_id`, `blocked_id`, `created_at` | PK `(blocker_id, blocked_id)` |
| `consents` | `id`, `user_id`, `type`, `policy_version`, `granted_at`, `revoked_at`, `source` | Index `(user_id, type, granted_at desc)`; historisierte Datensätze, kein Hard-Delete |
| `requests` | `id`, `requester_id`, `community_id`, `text`, `status`, `created_at`, `expires_at`, `completed_at` | Check `char_length(text) between 1 and 280`; Index `(requester_id, created_at desc)` |
| `match_candidates` | `id`, `request_id`, `target_id`, `mutual_contact_id`, `score`, `score_version`, `reasons jsonb`, `status` | unique `(request_id, target_id)`; Index `(request_id, score desc)` |
| `intro_requests` | `id`, `request_id`, `candidate_id`, `mutual_contact_id`, `status`, `message`, `created_at`, `expires_at`, `decided_at`, `decline_reason` | unique `candidate_id`; Index `(mutual_contact_id, status, created_at desc)` |
| `chats` | `id`, `intro_request_id`, `status`, `created_at`, `closed_at` | unique `intro_request_id` |
| `chat_members` | `chat_id`, `user_id`, `role`, `joined_at`, `left_at` | PK `(chat_id, user_id)`; max. 3 aktive Mitglieder per Service-Guard |
| `messages` | `id`, `chat_id`, `sender_id nullable`, `type`, `body`, `created_at` | Index `(chat_id, created_at)`; `sender_id` null = Systemnachricht |
| `notifications` | `id`, `user_id`, `type`, `entity_type`, `entity_id`, `payload jsonb`, `read_at`, `created_at` | Index `(user_id, read_at, created_at desc)` |
| `reports` | `id`, `reporter_id`, `target_type`, `target_id`, `reason`, `status`, `created_at` | Index `(status, created_at)` |
| `outbox_events` | `id`, `topic`, `payload jsonb`, `available_at`, `attempts`, `processed_at` | Index `(processed_at, available_at)`; Retry/Dead-Letter |
| `audit_events` | `id`, `actor_id nullable`, `action`, `entity_type`, `entity_id`, `metadata jsonb`, `created_at` | append-only; **keine Anliegen-/Chat-Inhalte** |

### 9.3 Wichtige Invarianten

- Eine `connection` ist immer beidseitig bestätigt; es gibt keine halben Kanten.
- Ein Intro Request hat genau einen designierten Mutual Contact, der zu Requester **und** Target bestätigt verbunden ist.
- Ein Chat gehört zu genau einem Intro Request und hat bei der Erstellung genau zwei aktive Mitglieder (Requester und Target). Der Mutual Contact ist nie Mitglied.
- Pro Anfrage und Zielperson existiert höchstens ein Intro Request.
- Ein Nutzer kann nicht Target und Mutual Contact derselben Anfrage sein.
- Blockierte Nutzer werden weder als Target noch als Contact vorgeschlagen.
- Alle Teilnehmer eines Matches sind aktive Mitglieder derselben Community.

### 9.4 Lösch- und Aufbewahrungskonzept

| Daten | Aufbewahrung | Bei Account-Löschung |
|---|---|---|
| Profil, Skills, Interessen | bis Löschung | löschen |
| Verbindungen, Blocks | bis Löschung | löschen |
| Einwilligungen | 3 Jahre (Nachweis) | pseudonymisiert aufbewahren, wenn rechtlich nötig |
| Anfragen | 90 Tage nach Abschluss | Anliegen-Text löschen/anonymisieren |
| Intros | 90 Tage nach Abschluss | pseudonymisieren |
| Chats/Nachrichten | 180 Tage nach letzter Aktivität | eigene Nachrichten anonymisieren; Chat für andere lesbar |
| Benachrichtigungen | 30 Tage | löschen |
| Audit-Events | 1 Jahr | `actor_id` auf null setzen |
| Reports | 1 Jahr | Reporter pseudonymisieren |

Die konkreten Fristen sind ein **Entwurf** und müssen vor dem Launch rechtlich geprüft werden. Löschung erfolgt als Hintergrundjob mit Audit-Eintrag; Backups werden gemäß Backup-Retention überschrieben.

---

## 10. Matching und Mutual-Contact-Auswahl

### 10.1 Pipeline

1. **Validierung:** Text trimmen, Länge 1–280, Consent vorhanden, aktive Community-Mitgliedschaft, Kontingent (z. B. max. 3 offene Anfragen), Moderation.
2. **Anfrage verstehen:** Normalisierung (Unicode, Kleinschreibung, Umlaute), Skill-Aliase erkennen, deutsche Volltextsuche über Skill-Namen und Profil-Headline. Keine externen LLM-Aufrufe im MVP.
3. **Zielkandidaten:** Aktive Mitglieder derselben Community, `open_to_intros = true`, nicht Requester, nicht blockiert, nicht bereits direkt verbunden, nicht in den letzten 30 Tagen abgelehnt.
4. **Mutual Contacts:** Gemeinsame bestätigte Verbindungen zu Requester und Target. Ausschluss von Requester/Target, blockierten Personen und Contacts ohne erforderliche Einwilligung.
5. **Ranking:** Skill-Übereinstimmung, Kontaktstärke, Aktivität, Profilvollständigkeit. Ein Kandidat pro Zielperson; pro Anfrage genau ein Target + ein Contact.
6. **Erklärung speichern:** passende Skills, Score-Version, grobe Begründung (ohne sensible Daten).
7. **Intro erzeugen:** `PENDING`, Ablauf in 72 h, Benachrichtigung an Contact.

### 10.2 Score (MVP)

```text
score = 0.60 * skillScore
      + 0.25 * trustScore
      + 0.10 * freshnessScore
      + 0.05 * completenessScore
```

| Komponente | Berechnung |
|---|---|
| `skillScore` | IDF-gewichtetete Übereinstimmung zwischen erkannten Anfrage-Skills und `user_skills`; Level (Anfänger/Intermediate/Experte) als Multiplikator |
| `trustScore` | Normalisierte Kontaktstärke des Mutual Contact zu beiden Seiten; im MVP aus explizitem `is_trusted`-Flag und Alter der Verbindung, nicht aus heimlich inferierten Interaktionen |
| `freshnessScore` | Exponentieller Abfall seit letzter Aktivität (Halbwertszeit 30 Tage) |
| `completenessScore` | Anteil ausgefüllter Profilfelder, gedeckelt |

- Gewichte liegen zentral in einer `MatchingPolicy` und sind über `config.Config` überschreibbar; keine Magic Numbers in Services.
- Bei Gleichstand deterministisch sortieren: `score desc`, `trustScore desc`, `target.created_at asc`, `target.id`.
- Die Formel ist erklärbar und testbar. Embeddings können später hinter `Matcher` ergänzt werden, ohne API/DB zu ändern.

### 10.3 Mutual Contact ermitteln

Normalisierte, ungerichtete Sicht auf bestätigte Verbindungen:

```sql
CREATE VIEW connection_edges AS
SELECT user_low_id  AS user_id, user_high_id AS peer_id
FROM connections WHERE status = 'accepted'
UNION ALL
SELECT user_high_id AS user_id, user_low_id  AS peer_id
FROM connections WHERE status = 'accepted';
```

Gemeinsame Kontakte:

```sql
SELECT e1.peer_id AS mutual_contact_id
FROM connection_edges e1
JOIN connection_edges e2 ON e1.peer_id = e2.peer_id
WHERE e1.user_id = :requester_id
  AND e2.user_id = :target_id
  AND e1.peer_id NOT IN (:requester_id, :target_id);
```

Anschließend werden Kandidaten gefiltert (Einwilligung, Blocklist, `open_to_intros`, Kontingent) und nach `trustScore` sortiert. Der Contact mit dem höchsten Score erhält die Anfrage.

### 10.4 Kontingente und Missbrauchsschutz

| Regel | Wert (Start) |
|---|---|
| Offene Anfragen pro Requester | 3 |
| Intro-Versuche pro Anfrage | 3 |
| Ablauf eines Intro Requests | 72 h |
| Cooldown für abgelehnte Zielperson | 30 Tage |
| Max. offene Intro-Anfragen pro Mutual Contact | 5 |
| Max. Anfragen pro Nutzer pro Tag | 5 |
| Nachricht pro Chat pro Minute | 30 |

Bei Überschreitung: `429 RATE_LIMITED` bzw. verständlicher Hinweis. Keine automatische Benachrichtigung aller möglichen Contacts — immer nur der beste Kandidat.

### 10.5 Sonderfälle

- **Kein gemeinsamer Kontakt:** Kein Intro. Der Requester erhält eine Erklärung und kann sein Netzwerk erweitern.
- **Mehrere Kontakte:** Nur der bestbewertete wird gefragt. Lehnt er ab, wird die Zielperson für diese Anfrage nicht erneut angefragt; ein Rematch wählt die nächste Zielperson. So wird niemand überrumpelt.
- **Contact reagiert nicht:** Nach 72 h `EXPIRED`; Rematch kann einen anderen Contact wählen.
- **Zielperson nicht verfügbar:** `open_to_intros = false` oder Kontingent erreicht → als Kandidat überspringen.
- **Bereits direkt verbunden:** Im MVP nicht matchen; Hinweis „Ihr seid bereits verbunden“ (direkte Kontaktaufnahme ist eine spätere Ausbaustufe).
- **Einwilligung widerrufen:** Laufende Intros werden abgebrochen; keine neuen Matches.
- **Kleine Communities:** Identifikation über Ausschluss kann theoretisch möglich sein. Vor Zustimmung keine Ziel-Details anzeigen; bei sehr kleinen Community-Größen (< 10 aktive Mitglieder) Matching deaktivieren oder warnen.

---

## 11. API-Design

Basis: `/api/v1`, JSON, Bearer-JWT, UUIDs, UTC-Zeitstempel. Fehlerformat:

```json
{
  "error": {
    "code": "CONSENT_REQUIRED",
    "message": "Für Matching sind beide erforderlichen Einwilligungen nötig.",
    "request_id": "..."
  }
}
```

### 11.1 Endpunkte

| Methode | Pfad | Zweck | Berechtigung |
|---|---|---|---|
| POST | `/auth/register` | Konto anlegen | öffentlich |
| POST | `/auth/login` | Login | öffentlich |
| POST | `/auth/verify-email` | E-Mail bestätigen | Token |
| POST | `/auth/password-reset/request` | Reset anfordern | öffentlich |
| POST | `/auth/password-reset/confirm` | Reset abschließen | Token |
| POST | `/auth/refresh` | Token erneuern | Refresh-Token |
| POST | `/auth/logout` | Session beenden | authentifiziert |
| GET/PATCH | `/me` | Eigenes Konto | self |
| GET/PUT | `/me/profile` | Profil lesen/ersetzen | self |
| GET/PUT | `/me/skills` | Skills lesen/ersetzen | self |
| GET | `/skills?q=` | Skill-Katalog durchsuchen | authentifiziert |
| GET | `/me/consents` | Consent-Status | self |
| POST | `/me/consents` | Einwilligung erteilen | self |
| DELETE | `/me/consents/{type}` | Einwilligung widerrufen | self |
| GET | `/communities` | Eigene Communities | authentifiziert |
| POST | `/communities/join` | Beitritt per Code | authentifiziert |
| GET | `/communities/{id}/members?q=` | Mitglieder suchen | Mitglied |
| GET | `/connections` | Eigene Verbindungen | self |
| POST | `/connections/invitations` | Verbindung anfragen | Mitglied |
| POST | `/connections/{id}/accept` | Anfrage bestätigen | Eingeladener |
| POST | `/connections/{id}/decline` | Anfrage ablehnen | Eingeladener |
| DELETE | `/connections/{id}` | Verbindung löschen | beteiligt |
| POST | `/blocks` | Nutzer blockieren | authentifiziert |
| DELETE | `/blocks/{userId}` | Block aufheben | self |
| POST | `/requests` | Anliegen einreichen | Consent + Mitglied |
| GET | `/requests` | Eigene Anfragen | self |
| GET | `/requests/{id}` | Status/Details | Requester |
| POST | `/requests/{id}/cancel` | Anfrage abbrechen | Requester |
| POST | `/requests/{id}/rematch` | Nächsten Versuch starten | Requester |
| POST | `/requests/{id}/complete` | Als erledigt markieren | Requester |
| GET | `/intro-requests?box=incoming` | Intro-Inbox | designierter Contact |
| GET | `/intro-requests/{id}` | Intro-Details | Contact/Requester (reduziert) |
| POST | `/intro-requests/{id}/approve` | Einführung bestätigen | designierter Contact |
| POST | `/intro-requests/{id}/decline` | Einführung ablehnen | designierter Contact |
| GET | `/chats` | Eigene Chats | Mitglied |
| GET | `/chats/{id}` | Chat-Metadaten | Mitglied |
| GET | `/chats/{id}/messages?cursor=` | Nachrichten | Mitglied |
| POST | `/chats/{id}/messages` | Nachricht senden | Mitglied |
| POST | `/chats/{id}/leave` | Chat verlassen | Target/Requester |
| POST | `/chats/{id}/offers` | Preis in Punkten vorschlagen | Mitglied, Chat aktiv |
| POST | `/deals/{id}/accept` | Angebot annehmen (Punkte reservieren) | Gegenseite |
| POST | `/deals/{id}/decline` | Angebot ablehnen, Chat bleibt offen | Gegenseite |
| POST | `/deals/{id}/withdraw` | Angebot zurückziehen | Anbieter |
| POST | `/chats/{id}/complete` | Auftrag abschließen, Chat schließen | Requester |
| POST | `/chats/{id}/decline-job` | Auftrag ablehnen, Chat schließen | Target |
| GET | `/me/points` | Punktestand und letzte Buchungen | self |
| WS | `/chats/{id}/ws?ticket=` | Live-Updates | Mitglied + Ticket |
| GET | `/notifications` | Benachrichtigungen | self |
| POST | `/notifications/{id}/read` | Als gelesen markieren | self |
| GET | `/me/export` | DSGVO-Export (JSON) | self |
| DELETE | `/me` | Konto löschen | self |

Optionale Admin-Endpunkte (nicht MVP): Community-Einladungen, Member-Suspendierung, Report-Übersicht.

### 11.2 DTO-Sichtbarkeit

**Requester-Ansicht vor Zustimmung**

```json
{
  "id": "req_123",
  "status": "WAITING_FOR_INTRO",
  "text": "Ich suche Feedback zu UI-Design für eine App.",
  "matched_skills": ["UI Design"],
  "mutual_contact": { "id": "usr_1", "display_name": "Mia K." },
  "target": null,
  "expires_at": "2026-11-09T12:00:00Z"
}
```

**Mutual-Contact-Ansicht**

```json
{
  "id": "intro_123",
  "status": "PENDING",
  "request": {
    "text": "Ich suche Feedback zu UI-Design für eine App.",
    "matched_skills": ["UI Design"]
  },
  "requester": { "id": "usr_2", "display_name": "Alex R.", "headline": "Gründer:in" },
  "target": { "id": "usr_3", "display_name": "Sam L.", "headline": "Product Designer:in" },
  "reason": "Sam hat UI Design und Figma als Skills.",
  "expires_at": "2026-11-09T12:00:00Z"
}
```

**Grundsätze**

- DTOs werden pro Rolle zusammengestellt; kein generisches User-Objekt mit allen Feldern.
- E-Mail, Zeitzone und Verbindungsliste werden nie an Dritte ausgeliefert.
- Vor Zustimmung enthält die Requester-Ansicht **keine** Target-ID, keinen Namen, kein Foto.
- Fehlercodes: `VALIDATION_ERROR`, `CONSENT_REQUIRED`, `QUOTA_EXCEEDED`, `NO_MATCH`, `FORBIDDEN`, `INTRO_ALREADY_DECIDED`, `INTRO_EXPIRED`, `RATE_LIMITED`, `NOT_FOUND`.
- `approve`/`decline` und `POST /chats/{id}/messages` akzeptieren einen `Idempotency-Key`.
- Pagination cursor-basiert (`?cursor=&limit=`, max. 100).

### 11.3 OpenAPI

`docs/openapi.yaml` wird in M0 als Vertrag angelegt. Frontend und Backend entwickeln parallel gegen den Vertrag; UI-Tests nutzen Fixtures, kein laufendes Backend.

---

## 12. DSGVO, Sicherheit und Trust & Safety

### 12.1 Einwilligungen

| Typ | Zweck | Erforderlich | Widerruf |
|---|---|---|---|
| `profile_processing` | Profil/Skills für Matching verarbeiten | ja | Matching stoppt |
| `network_processing` | Bestätigte Verbindungen für Mutual Contacts nutzen | ja | Matching stoppt |
| `email_notifications` | E-Mail-Benachrichtigungen | nein | jederzeit |
| `profile_discoverability` | Auffindbarkeit im Community-Verzeichnis | nein | jederzeit |

- Einwilligungen sind **granular**, nicht vorangehakt, versioniert (`policy_version`) und mit Zeitstempel dokumentiert.
- Der Widerruf ist genauso einfach wie die Erteilung (Art. 7 Abs. 3 DSGVO).
- Ohne die beiden erforderlichen Einwilligungen ist die Kernfunktion nicht nutzbar; das wird vor dem Opt-in klar erklärt.
- Rechtsgrundlagen: Art. 6 Abs. 1 lit. a DSGVO für Matching/Netzwerkdaten, Art. 6 Abs. 1 lit. b für Vertragserfüllung (Konto, Chat), Art. 6 Abs. 1 lit. c für gesetzliche Aufbewahrung.
- Keine besonderen Kategorien personenbezogener Daten (Art. 9) erheben; Nutzer werden explizit gebeten, keine sensiblen Informationen in Freitextfelder zu schreiben.
- **Keine automatisierte Entscheidung mit rechtlicher Wirkung** (Art. 22): Das Matching ist eine Vorauswahl; die Einführung entscheidet ein Mensch (Mutual Contact). Das wird in der Datenschutzerklärung erklärt.
- Datenschutz-Folgenabschätzung (DSFA) prüfen, da systematisches Matching und Netzwerkanalyse vorliegen; Ergebnis vor Launch dokumentieren.
- Auftragsverarbeitungsverträge (AVV) mit Hosting-/E-Mail-Anbietern; Hosting in der EU bevorzugt.

### 12.2 Datenminimierung und Sichtbarkeit

| Daten | Zweck | Sichtbar für |
|---|---|---|
| Anzeigename, Headline, Skills | Matching/Intro | Community (nur bei aktiver Discoverability), designierter Contact; nach Zustimmung die jeweils andere Partei |
| E-Mail | Login, optional Benachrichtigung | nur Nutzer selbst / System |
| Verbindungsgraph | Mutual-Contact-Ermittlung | System; einzelne Kanten nur Beteiligte |
| Anliegen-Text | Intro-Kontext | Requester, Contact, nach Zustimmung Target |
| Chat-Nachrichten | Austausch | genau zwei Chat-Mitglieder (Requester, Target) |
| Audit-Metadaten | Sicherheit/Nachweis | Admin/Support, auditiert |

- Kein Profil-Enumeration-Endpunkt; Mitgliedersuche ist auf die eigene Community beschränkt und rate-limitiert.
- Keine Weitergabe von Anliegen/Profilen an Dritte oder LLM-Anbieter im MVP.
- Logs enthalten keine Anliegen-/Chat-Inhalte, keine E-Mail-Adressen, keine Tokens.
- Analytics nur aggregiert; Mindestkohortengröße 10, keine personenbezogene Auswertung.

### 12.3 Betroffenenrechte

- **Auskunft/Export:** `GET /me/export` liefert Profil, Skills, Einwilligungen, Verbindungen, Anfragen, Intros und eigene Nachrichten als JSON.
- **Berichtigung:** Profil und Skills self-service.
- **Löschung:** `DELETE /me` mit Bestätigung; Anonymisierung gemäß Abschnitt 9.4.
- **Widerspruch/Widerruf:** Consent-Einstellungen; laufende Intros werden abgebrochen.
- **Beschwerde:** Link zur zuständigen Aufsichtsbehörde in der Datenschutzerklärung.
- Bearbeitungsfrist: innerhalb eines Monats; Self-Service sofort, manuelle Fälle dokumentiert.

### 12.4 Security

| Bereich | Maßnahme |
|---|---|
| Transport | TLS 1.2+, HSTS in Produktion |
| Passwörter | Argon2id mit Salt, Mindestlänge 12 |
| Tokens | Kurzlebige Access-Tokens (15 min), rotierende Refresh-Tokens, sichere Speicherung |
| Autorisierung | Objekt-level Checks in jedem Handler/Service; keine IDOR-Lücken |
| Eingaben | Validierung, Längenlimits, SQL nur parametrisiert |
| Rate Limits | Login, Requests, Intros, Nachrichten, Suche |
| Missbrauch | Blockieren, Melden, Kontingente, Moderation von Anliegen |
| Infrastruktur | EU-Hosting, Verschlüsselung at rest, getrennte Dev/Prod-Secrets, Backups |
| Logging | strukturiert, Request-ID, keine PII; Audit append-only |
| Dependencies | `govulncheck`, `flutter pub outdated`/Dependabot im CI |

**Threat-Model (Auszug)**

| Bedrohung | Mitigation |
|---|---|
| Profil-Enumeration/Stalking | Community-Scope, Rate Limits, keine öffentliche Suche |
| Umgehung des Warm Intro | Keine Kontaktdaten vor Zustimmung; Target-ID erst im Chat |
| Spam über Anliegen-Text | Längenlimit, Rate Limit, Moderation, Melden |
| Fake-Accounts | Einladungscode, E-Mail-Verifikation, Community-Admin |
| Überlastung von Contacts | Max. 5 offene Intros, nur ein Kandidat, Expiry |
| Chat-Missbrauch | Melden/Blockieren, Chat schließen, Audit |
| IDOR auf Chats/Intros | Membership-/Rollenprüfung, Tests pro Endpoint |
| Datenabfluss über Logs | PII-freie Logs, Review im Code-Review |

### 12.5 Trust & Safety

- Melden mit Grund; Report erzeugt einen Datensatz, Admin sieht nur das Nötigste (auditiert).
- Blockieren ist sofort wirksam und für die andere Person nicht sichtbar.
- Wiederholte Verstöße: Warnung, Suspension, Ausschluss aus Community.
- Kein öffentliches Ranking von Nutzern; keine Scores für Endnutzer sichtbar.
- Beschwerdeweg und moderation@-Postfach (oder Community-Admin) dokumentieren.

---

## 13. Nicht-funktionale Anforderungen

| Kategorie | Anforderung |
|---|---|
| Performance | API p95 < 300 ms (ohne Matching), Matching p95 < 2 s, Chat-Zustellung < 2 s |
| Skalierung (Pilot) | 1.000 Nutzer, 10.000 Verbindungen, 100 Anfragen/Tag pro Community |
| Verfügbarkeit | 99,5 % während des Pilots; geplante Wartung angekündigt |
| Konsistenz | Keine doppelten Chats/Intros; idempotente Entscheidungen |
| Sicherheit | OWASP-ASVS-Basis, jährlicher Dependency-Scan |
| Barrierefreiheit | WCAG 2.1 AA, Tastatur-/Screenreader-Nutzung |
| Internationalisierung | Deutsch zuerst; alle Strings lokalisierbar |
| Beobachtbarkeit | strukturierte Logs, Request-IDs, Metriken für Funnel und Fehler |
| Backup | RPO 24 h, RTO 4 h; Restore einmal getestet |
| Datenschutz | Privacy by Design/Default; keine PII in Logs/Analytics |

**Metriken (aggregiert, datenschutzfreundlich)**

- Funnel: Anfrage → Match → Intro pending → approved/declined → Chat-Nachricht → Antwort → abgeschlossen.
- Guardrails: Ablehnungsquote, Report-Quote, offene Intros pro Contact, Zeit bis Entscheidung.
- Technisch: Match-Latenz, Fehlerrate, Outbox-Rückstand, Expiry-Job-Erfolg.

---

## 14. Teststrategie

Gemäß `Claude.md`: ≥ 80 % Gesamt-Coverage, ≥ 95 % kritische Pfade, 100 % neuer Code pro PR.

| Ebene | Fokus | Werkzeuge |
|---|---|---|
| Go Unit | Matching-Score, Contact-Auswahl, State Machine, Consent-Guards, AuthZ | `go test`, testify |
| Go Repository/Integration | SQL, Constraints, Graph-Query, Transaktionen | Testcontainers/PostgreSQL, `go test -race` |
| Go Handler | DTO-Sichtbarkeit, Statuscodes, Validierung, Idempotenz | `httptest`, testify |
| Flutter Unit | Controller, Use-Cases, DTO-Mapping | `flutter_test`, mockito |
| Flutter Widget | Consent-Screen, Intro-Dialog, verborgene Zielperson, Chat | `flutter_test` |
| E2E | Happy Path, Decline/Rematch, No-Match, Consent-Widerruf, Löschung | Integrationstest gegen Compose-Stack |
| Security | IDOR, Rollen, Rate Limits, Enumeration | gezielte Tests + Review |

**Pflichttests für kritische Pfade**

1. Ohne erforderliche Consents: Anfrage wird mit `CONSENT_REQUIRED` abgelehnt.
2. Requester sieht vor Zustimmung keine Target-ID/Name/Foto.
3. Nur der designierte Mutual Contact kann zustimmen/ablehnen.
4. Doppelte Zustimmung erzeugt genau einen Chat (Idempotenz).
5. Ablehnung nach Zustimmung liefert 409.
6. Abgelaufenes Intro kann nicht mehr angenommen werden.
7. Rematch überschreitet nicht drei Versuche und schließt abgelehnte Ziele aus.
8. Blockierte Personen werden nie vorgeschlagen; bestehender Chat wird geschlossen.
9. Nicht-Mitglieder können fremde Chats/Intros nicht lesen (IDOR).
10. Account-Löschung anonymisiert Profil und eigene Nachrichten; Export enthält die erwarteten Daten.
11. Consent-Widerruf stoppt neue Matches und bricht laufende Intros ab.
12. Matching liefert bei leerem Ergebnis sauber `NO_MATCH` und keine direct-contact-Empfehlung.

**Testdaten**

- Seed-Skript mit 3 Communities, ~30 Nutzern, Skill-Katalog, Verbindungsgraph inkl. Dreiecken, Blöcken und Opt-outs.
- Deterministische Fixtures für Matching-Scores; keine echten personenbezogenen Daten.
- Demo-Szenario für die Präsentation: Alex → Sam über Mia; plus Decline- und No-Match-Fall.

---

## 15. Meilensteine

Annahme: 2 Backend-, 2 Frontend-Entwickler:innen, Design/QA geteilt. Aufwände sind Richtwerte in Personentagen (PT), inkl. Tests, ohne Puffer/Review.

| Meilenstein | Inhalt | Ergebnis | Größe |
|---|---|---|---|
| **M0 — Entscheidungen & Vertrag** | ADRs, OpenAPI, Datenmodell, Dependencies, CI-Skeleton | Team kann parallel entwickeln | 3–4 PT |
| **M1 — Auth & Onboarding** | Registrierung/Login, E-Mail-Verifikation, Passwort-Reset, Profil, Skills, Consents, Community-Beitritt | Nutzer kann Profil + Einwilligungen anlegen | 9–12 PT |
| **M2 — Netzwerk** | Verbindungen, Einladungen, Blockieren, Graph-Query, Seed-Daten | Belastbarer Verbindungsgraph | 7–9 PT |
| **M3 — Anfrage & Matching** | Ein-Satz-Formular, Validierung, Matcher, Contact-Auswahl, Status, Rematch | Anfrage liefert verborgenen Kandidaten + Contact | 11–14 PT |
| **M4 — Warm Intro** | Inbox, Approve/Decline, Benachrichtigungen, Expiry-Worker, Audit | Vollständiger Approval-Flow | 7–9 PT |
| **M5 — Intro-Chat** | Chat, Systemnachricht, WebSocket, Verlassen, Melden | Einführung findet im Chat statt | 9–12 PT |
| **M6 — DSGVO & Launch** | Export/Löschung, Retention-Jobs, Security-Review, E2E, Demo, Doku | Pilotfähige Version | 9–12 PT |

**Summe:** ca. 55–72 PT. Kritischer Pfad: M2 → M3 → M4 → M5. Frontend kann ab M0 gegen OpenAPI-Fixtures parallel arbeiten; M6 beginnt bereits während M5 mit Export/Löschung. Die Sprintaufteilung ist ein Vorschlag und wird an den Semesterkalender angepasst.

**Empfohlene Sprints (2 Wochen)**

1. Sprint: M0 + Start M1
2. Sprint: M1 + Start M2
3. Sprint: M2 + Start M3
4. Sprint: M3 + Start M4
5. Sprint: M4 + Start M5
6. Sprint: M5 + M6
7. Sprint: M6, Bugfixing, Demo

### 15.1 Exit-Kriterien pro Meilenstein

- **M1:** Onboarding-Flow mit beiden Consents end-to-end; Widget-Tests; keine Pflichtfeld-Lücken.
- **M2:** Verbindung nur nach beidseitiger Bestätigung; Graph-Query getestet; Blocks wirksam.
- **M3:** Anfrage mit Beispielsatz liefert genau ein Target + Contact; Target vor Approval nicht im DTO; Limits greifen.
- **M4:** Approve erzeugt atomar einen Chat; Decline/Expiry ermöglichen Rematch; Inbox nur für Contact.
- **M5:** Drei Mitglieder, Systemnachricht, Live-Zustellung, Target-Ausstieg, Report/Block.
- **M6:** Export/Löschung getestet; Security-Check ohne kritische Findings; CI grün; Demo-Skript funktioniert.

---

## 16. Risiken und offene Entscheidungen

### 16.1 Risiken

| Risiko | Wahrscheinlichkeit | Auswirkung | Mitigation |
|---|---|---|---|
| Kaltstart: zu wenige Verbindungen → keine Warm Intros | hoch | hoch | Community-Pilot mit bestehendem Netzwerk; Onboarding aktiviert Verbindungen; Seed/Invite-Kampagne |
| Datenschutz-/Rechtsverstoß bei Netzwerkanalyse | mittel | sehr hoch | DSFA, granulare Consents, Rechtsreview vor Launch, Datenminimierung |
| Re-Identifikation in kleinen Communities | mittel | hoch | Keine Target-Details vor Approval, Mindestgröße, Warnung |
| Matching-Qualität (deutsche Synonyme) | mittel | mittel | Skill-Katalog + Aliase, FTS, Feedback, manuelle Curated Skills |
| Mutual Contacts werden zum Flaschenhals | mittel | mittel | Max. 5 offene Intros, Expiry, Rematch, Benachrichtigungsbündelung |
| Zielperson fühlt sich überrumpelt | mittel | mittel | Info + Austrittsmöglichkeit, Contact als Vertrauensinstanz, Feedback |
| Scope Creep (Push, KI, Import) | hoch | mittel | MVP-Scope strikt halten; Ausbaustufen explizit |
| Chat-/Missbrauchsfälle | mittel | mittel | Report/Block, Limits, Moderation, Audit |
| Benachrichtigungen gehen unter | mittel | hoch | In-App + optional E-Mail; Reminder nach 24 h; Expiry |
| WebSocket-Komplexität | mittel | niedrig | REST-Fallback/Polling, kleiner Hub, Lasttest |

### 16.2 Offene Entscheidungen mit Empfehlung

| Frage | Empfehlung | Zu klären bis |
|---|---|---|
| Wie entstehen Verbindungen? | Explizite Einladung + beidseitige Bestätigung; **kein** LinkedIn-Import im MVP | M0 |
| Darf der Requester die Zielperson vor Zustimmung sehen? | Nein, nur den Mutual Contact; Identität erst im Chat | M1 |
| Muss die Zielperson der Einführung separat zustimmen? | Nein, Contact-Approval ist der Gate; Target wird informiert und kann den Chat verlassen | M4 (UX-Review) |
| Matching-Technik | Deutschsprachige FTS + Skill-Aliase; Embeddings erst später hinter `Matcher` | M0 |
| E-Mail/Push im MVP? | In-App Pflicht, E-Mail optional in M4, Push später | M0 |
| Kandidatenanzahl | Genau 1 Target + 1 Contact; max. 3 Versuche pro Anfrage | M3 |
| Chat-Technik | REST + WebSocket, Polling als Fallback | M0 |
| Aufbewahrungsfristen | 90/180 Tage, Einwilligungen 3 Jahre; Rechtsreview | M6 |
| Community-Administration | MVP: Einladungscode, Admin nur für Reports; kein großes Dashboard | M2 |
| Moderation | Community-Admin + Meldeweg; keine automatische Inhaltszensur | M5 |

### 16.3 ADRs (anzulegen in M0)

1. `ADR-001`: sqlx/pgx statt GORM.
2. `ADR-002`: Matching per FTS + Skill-Aliase, keine externen LLM-Calls.
3. `ADR-003`: Explizite, beidseitige Connections; kein Import.
4. `ADR-004`: Sichtbarkeitsmodell (Target erst nach Approval).
5. `ADR-005`: Consent-Modell und Widerruf.
6. `ADR-006`: Benachrichtigungen via Transactional Outbox.
7. `ADR-007`: Chat über REST + WebSocket.
8. `ADR-008`: Lösch-/Anonymisierungskonzept.

---

## 17. Definition of Done / Launch-Checkliste

**Produkt**

- [ ] Onboarding mit Skills, Interessen und zwei erforderlichen Consents funktioniert.
- [ ] Community-Beitritt nur per Einladung; Verbindungen nur beidseitig bestätigt.
- [ ] Anfrage in einem Satz; Status jederzeit nachvollziehbar.
- [ ] Matching findet Target + Mutual Contact oder erklärt sauber, warum nicht.
- [ ] Target ist vor Zustimmung nicht identifizierbar.
- [ ] Mutual Contact kann zustimmen/ablehnen; Entscheidung ist idempotent und auditierbar.
- [ ] Zustimmung erzeugt genau einen Chat zwischen Requester und Target mit Systemnachricht; der Mutual Contact ist kein Mitglied.
- [ ] Target kann den Chat verlassen; Blockieren/Melden funktionieren.
- [ ] Rematch-Limits und Expiry greifen.

**Datenschutz & Sicherheit**

- [ ] Datenschutzerklärung, Consent-Texte und Löschkonzept rechtlich geprüft.
- [ ] DSFA durchgeführt/dokumentiert; AVV mit Dienstleistern geschlossen.
- [ ] Export und Löschung end-to-end getestet.
- [ ] Keine PII in Logs/Analytics; Audit-Log ohne Inhalte.
- [ ] Security-Review ohne kritische Findings; Rate Limits aktiv.
- [ ] Backups und Restore getestet.

**Qualität & Betrieb**

- [ ] CI grün: `go test ./... -race`, `go test` mit Coverage, `flutter test`, `flutter analyze`, Lints.
- [ ] Coverage ≥ 80 % gesamt, ≥ 95 % kritische Pfade, 100 % neuer Code.
- [ ] OpenAPI aktuell; API-Fixtures für Frontend.
- [ ] Seed-Skript und Demo-Szenario funktionieren.
- [ ] Monitoring/Metriken und Runbook vorhanden.
- [ ] Accessibility-Check (WCAG 2.1 AA) für Kernflüsse.

---

## 18. Anhang

### 18.1 Glossar

| Begriff | Erklärung |
|---|---|
| Warm Intro | Einführung durch eine beiden Seiten vertraute Person |
| Cold Outreach | Direkte, unvermittelte Kontaktaufnahme |
| Mutual Contact | Gemeinsamer, bestätigter Kontakt von Requester und Target |
| Consent | Dokumentierte, widerrufbare Einwilligung |
| Rematch | Erneuter Matching-Versuch nach Ablehnung/Ablauf |
| Outbox | Transaktionale Tabelle für zuverlässige Benachrichtigungen |

### 18.2 Benachrichtigungstexte (Entwurf)

| Empfänger | Auslöser | Text |
|---|---|---|
| Mutual Contact | Intro erstellt | „Alex sucht Unterstützung bei UI-Design. Sam kann helfen. Möchtest du die beiden vorstellen?“ |
| Requester | Intro erstellt | „Wir haben einen gemeinsamen Kontakt gefunden: Mia K. Sie entscheidet, ob sie euch vorstellt.“ |
| Requester | Zustimmung | „Mia hat dich mit Sam bekannt gemacht. Der Chat ist jetzt offen.“ |
| Target | Zustimmung | „Mia hat dich mit Alex bekannt gemacht. Alex sucht Unterstützung bei UI-Design.“ |
| Requester | Ablehnung | „Mia konnte die Einführung gerade nicht übernehmen. Du kannst es mit einer anderen Person versuchen.“ |
| Requester | Ablauf | „Die Anfrage ist abgelaufen. Du kannst einen neuen Versuch starten.“ |
| Contact | Erinnerung | „Erinnerung: Alex wartet auf deine Entscheidung zur Einführung mit Sam.“ |

### 18.3 Beispielhafter Match-Score

Anfrage: „Ich suche jemanden, der mir bei UI-Design für eine App helfen kann.“

| Kandidat | Skills | skillScore | trustScore | freshness | completeness | Gesamt |
|---|---|---:|---:|---:|---:|---:|
| Sam | UI Design, Figma | 0,92 | 0,80 | 0,90 | 0,85 | **0,88** |
| Jo | UX Research | 0,55 | 0,95 | 0,70 | 0,90 | 0,68 |

Sam gewinnt trotz etwas geringerem Trust, weil die Skill-Übereinstimmung dominiert. Der Contact für Sam ist Mia; Jo wird nicht benachrichtigt. Die Begründung für Mia: „Sam hat UI Design und Figma als Skills; Alex sucht genau dort Unterstützung.“

### 18.4 Referenzen

- [`Claude.md`](../Claude.md) — Stack, Architektur, Tests, CI
- [`README.md`](../README.md) — Projektüberblick
- OpenAPI-Vertrag: `docs/openapi.yaml` (in M0 anzulegen)
- ADRs: `docs/adr/` (in M0 anzulegen)

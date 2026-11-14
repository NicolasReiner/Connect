# Plan: Auftrag im Chat — Preis in Punkten, Annahme, Abschluss

**Projekt:** Connect — Software Praktikum WS 2026/27
**Status:** Umgesetzt auf `feat/chat-deal` (ein Feature-Branch)
**Branch:** `feat/chat-deal`
**Grundlage:** [`plan-warm-intro.md`](plan-warm-intro.md), [`Claude.md`](../Claude.md)

---

## 1. Zielbild

Sobald der Intro-Chat zwischen **Requester** und **Target** offen ist, können beide im Chat einen **Auftrag** vereinbaren:

1. **Preis ausmachen** — Angebot und Gegenangebot in **virtuellen Punkten**.
2. **Auftrag annehmen / ablehnen** — die Gegenseite nimmt das aktuelle Angebot an oder lehnt es ab.
3. **Auftrag abschließen** — der Requester bestätigt die Erledigung; die Punkte gehen an das Target, der Chat wird geschlossen (schreibgeschützt) und die Anfrage ist `COMPLETED`.

Punkte sind **kein Geld**: keine Auszahlung, kein Kauf, kein Umtausch. Damit bleibt der Ausschluss „Bezahlfunktionen“ (Warm-Intro-Plan §3.2) gültig; `EnablePayments` bleibt unberührt. Punkte bekommen einen eigenen Flag (`EnablePoints`).

---

## 2. Ist-Stand (relevant)

| Bereich | Heute |
|---|---|
| Chat | `chats.status`: `active` / `completed` / `closed`; Mitglieder `requester`, `target` |
| Abschluss | `POST /requests/{id}/complete` (Requester) setzt Anfrage `COMPLETED`; Worker schließt nach 14 Tagen Inaktivität |
| Verlassen | `POST /chats/{id}/leave`; Target verlässt → Chat `closed`, Anfrage `CLOSED_BY_TARGET` |
| Nachrichten | Typen `text`, `system`; Live-Updates per WebSocket (`handler/ws.go`) |
| Punkte | **existieren noch nicht** |
| Frontend | `chat_screen.dart` hat bereits 340 Zeilen (> 300-Zeilen-Regel) → Auftragsteil muss in eigene Widgets |

---

## 3. Begriffe

| Begriff | Bedeutung |
|---|---|
| **Punktekonto** | Ein Konto pro Nutzer mit `balance` (verfügbar) und `reserved` (in laufenden Aufträgen gebunden) |
| **Buchung** | Unveränderlicher Ledger-Eintrag (Startguthaben, Reservierung, Freigabe, Rückerstattung) |
| **Angebot (Offer)** | Preisvorschlag einer Seite in einem Chat; höchstens **ein offenes** Angebot pro Chat |
| **Auftrag (Deal)** | Angenommenes Angebot; Punkte des Requesters sind reserviert (Treuhand) |

**Wer zahlt?** Der **Requester** zahlt, das **Target** erhält Punkte (es hilft). Beide Seiten dürfen Preise vorschlagen.

---

## 4. Ablauf

### 4.1 Zustandsmodell Angebot / Auftrag

```mermaid
stateDiagram-v2
    [*] --> OFFERED: Requester oder Target schlägt Preis vor
    OFFERED --> OFFERED: Gegenangebot (altes wird SUPERSEDED)
    OFFERED --> DECLINED: Gegenseite lehnt ab
    OFFERED --> WITHDRAWN: Anbieter zieht zurück
    OFFERED --> ACCEPTED: Gegenseite nimmt an (Punkte reserviert)
    ACCEPTED --> COMPLETED: Requester bestätigt Erledigung (Punkte → Target, Chat completed)
    ACCEPTED --> CANCELLED: Target tritt zurück / beide brechen ab (Rückerstattung)
```

Nach `DECLINED` / `WITHDRAWN` bleibt der Chat offen; ein neues Angebot ist möglich.

### 4.2 Übergangsregeln

| Übergang | Auslöser | Guard | Nebenwirkung |
|---|---|---|---|
| `→ OFFERED` | Requester/Target | Chat `active`, kein `ACCEPTED`-Auftrag, `1 ≤ Preis ≤ MaxOffer` | Vorheriges offenes Angebot → `SUPERSEDED`; Systemnachricht; WS-Event; Notification |
| `OFFERED → ACCEPTED` | **Gegenseite** des Anbieters | Status `OFFERED`, Requester hat `balance ≥ Preis` | `balance -= Preis`, `reserved += Preis`; Buchung `RESERVE`; Systemnachricht |
| `OFFERED → DECLINED` | Gegenseite | Status `OFFERED` | Systemnachricht, Notification |
| `OFFERED → WITHDRAWN` | Anbieter | Status `OFFERED` | Systemnachricht |
| `ACCEPTED → COMPLETED` | **Requester** | Status `ACCEPTED` | Requester `reserved -= Preis`, Target `balance += Preis`; Buchungen `RELEASE`; Chat `completed` + `closed_at`; Anfrage `COMPLETED`; Systemnachricht; Notifications |
| `ACCEPTED → CANCELLED` | Target (oder Chat verlassen) | Status `ACCEPTED` | Rückerstattung an Requester (`REFUND`); Systemnachricht |
| Chat abschließen **ohne** Auftrag | Requester | Chat `active`, kein `ACCEPTED`-Auftrag | Wie heute `requests/{id}/complete` + Chat `completed` (Punkte unberührt) |

Alle Übergänge laufen **in einer Transaktion** mit `UPDATE … WHERE status = :expected` und `SELECT … FOR UPDATE` auf den beteiligten Punktekonten (feste Sperrreihenfolge nach `user_id`, um Deadlocks zu vermeiden). Doppelklicks liefern `409 CONFLICT` bzw. idempotent den bestehenden Zustand.

### 4.3 Zusammenspiel mit bestehenden Regeln

| Ereignis | Verhalten mit offenem/angenommenem Auftrag |
|---|---|
| Target verlässt Chat | Offenes Angebot → `WITHDRAWN`; `ACCEPTED` → `CANCELLED` + Rückerstattung; danach wie heute `CLOSED_BY_TARGET` |
| Requester verlässt / bricht Anfrage ab | Nur erlaubt, wenn kein `ACCEPTED`-Auftrag besteht (sonst `409 DEAL_IN_PROGRESS`) — siehe offene Entscheidung E3 |
| 14-Tage-Inaktivität (Worker) | Chats mit `ACCEPTED`-Auftrag werden **nicht** automatisch geschlossen — siehe E2 |
| Konto-Löschung | Reservierte Punkte werden vorher zurückerstattet bzw. Auftrag storniert |
| Chat `completed`/`closed` | Senden von Nachrichten und Angeboten → `409 CHAT_CLOSED` (bestehender Pfad) |

---

## 5. Datenmodell (Migration `0002_deals_points`)

```sql
CREATE TABLE point_accounts (
    user_id   uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    balance   integer NOT NULL DEFAULT 0 CHECK (balance >= 0),
    reserved  integer NOT NULL DEFAULT 0 CHECK (reserved >= 0),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE point_transactions (            -- append-only Ledger
    id         uuid PRIMARY KEY,
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    deal_id    uuid REFERENCES chat_deals(id) ON DELETE SET NULL,
    kind       text NOT NULL CHECK (kind IN ('GRANT','RESERVE','RELEASE_OUT','RELEASE_IN','REFUND')),
    amount     integer NOT NULL,             -- vorzeichenbehaftet aus Sicht des Kontos
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX point_tx_user_idx ON point_transactions (user_id, created_at DESC);

CREATE TABLE chat_deals (
    id           uuid PRIMARY KEY,
    chat_id      uuid NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
    offered_by   uuid NOT NULL REFERENCES users(id),
    amount       integer NOT NULL CHECK (amount > 0),
    note         text,                        -- optional, max. 280 Zeichen
    status       text NOT NULL CHECK (status IN
                 ('OFFERED','SUPERSEDED','DECLINED','WITHDRAWN','ACCEPTED','COMPLETED','CANCELLED')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    decided_at   timestamptz,
    completed_at timestamptz
);
-- höchstens ein offenes bzw. laufendes Angebot pro Chat
CREATE UNIQUE INDEX chat_deals_one_live_idx ON chat_deals (chat_id)
    WHERE status IN ('OFFERED','ACCEPTED');
```

(Reihenfolge in der Migration: `chat_deals` vor `point_transactions`.)

**Invarianten**

- `point_accounts.balance + reserved` ändert sich nur durch Ledger-Buchungen; Summe der Buchungen = Kontostand (Test).
- Punkte werden nie erzeugt außer durch `GRANT` (Startguthaben).
- Startguthaben wird beim ersten Zugriff bzw. bei Registrierung **einmal** gebucht (idempotent über `INSERT … ON CONFLICT DO NOTHING`).
- Message-Typ: Systemnachrichten reichen (kein neuer `messages.type`); der Auftrag selbst wird im Chat-Detail mitgeliefert.

---

## 6. Backend (Go, Clean Architecture)

### 6.1 Config (`internal/config/config.go` + Test)

```go
type PointsConfig struct {
    Enabled      bool // ENABLE_POINTS, default true
    StartBalance int  // POINTS_START_BALANCE, default 100
    MaxOffer     int  // POINTS_MAX_OFFER, default 1000
}
```

Validierung: `StartBalance ≥ 0`, `MaxOffer ≥ 1`. `config_test.go` erweitern.

### 6.2 Domain (`internal/domain/deal.go`)

- `DealStatus` + Konstanten, `Deal`, `PointAccount`, `PointTransaction`.
- Reine Methoden: `Deal.CanAccept(actorID, requesterID)`, `Deal.CanComplete(actorID, requesterID)`, `ValidateAmount(amount, max)`.
- Neue Fehlercodes in `errors.go`: `INSUFFICIENT_POINTS`, `DEAL_IN_PROGRESS`, `OFFER_NOT_OPEN`, `NOT_ALLOWED_FOR_ROLE`.
- Neue `NotificationType`s: `deal_offered`, `deal_accepted`, `deal_declined`, `deal_completed`.
- `ChatDetail` bekommt `Deal *Deal` und `ChatListItem` optional `DealStatus`.

### 6.3 Service (`internal/service/deal/`)

Kleines `Store`-Interface (Methoden nur für diesen Use Case), injiziert:

| Methode | Zweck |
|---|---|
| `Offer(ctx, userID, chatID, amount, note)` | Angebot / Gegenangebot |
| `Accept(ctx, userID, dealID)` | Annahme + Reservierung |
| `Decline(ctx, userID, dealID)` | Ablehnung |
| `Withdraw(ctx, userID, dealID)` | Zurückziehen |
| `Complete(ctx, userID, chatID)` | Auftrag (oder Chat ohne Auftrag) abschließen, Chat schließen |
| `Cancel(ctx, userID, dealID)` | Rücktritt nach Annahme (Target) |
| `Balance(ctx, userID)` | Kontostand + letzte Buchungen |

Jede Methode ≤ 40 Zeilen, Audit-Event **ohne Inhalt** (nur IDs, Betrag, Status), Notification über bestehendes Outbox-Muster, WS-Broadcast über den bestehenden `chatHub`.

### 6.4 Repository (`repository/postgres/deals.go`, `points.go`)

- Transaktionen über vorhandenes `withTx`.
- `LeaveChat` und `CompleteInactiveChats` in `chats.go` um Auftragslogik erweitern (§4.3).
- `CompleteRequest` intern mitnutzen, damit Chat und Anfrage gemeinsam geschlossen werden.

### 6.5 API

| Methode | Pfad | Zweck | Berechtigung |
|---|---|---|---|
| GET | `/me/points` | Kontostand + letzte Buchungen | self |
| POST | `/chats/{id}/offers` | Preis vorschlagen `{amount, note?}` | Chat-Mitglied, Chat `active` |
| POST | `/deals/{id}/accept` | Angebot annehmen | Gegenseite |
| POST | `/deals/{id}/decline` | Angebot ablehnen | Gegenseite |
| POST | `/deals/{id}/withdraw` | Angebot zurückziehen | Anbieter |
| POST | `/deals/{id}/cancel` | Vom angenommenen Auftrag zurücktreten | Target |
| POST | `/chats/{id}/complete` | Auftrag abschließen + Chat schließen | Requester |

Rate Limit wie Intro-Entscheidungen (30/min). Alle Routen gibt es nur bei `ENABLE_POINTS=true`. `GET /chats/{id}` liefert das neueste Angebot (`deal`) mit. Jede Aktion schreibt eine Systemnachricht und sendet per WebSocket `message.created` und `deal.updated`. `POST /requests/{id}/complete` und `/requests/{id}/cancel` ziehen ein offenes Angebot zurück, verweigern aber mit `409 DEAL_IN_PROGRESS`, solange ein Auftrag angenommen ist — der wird nur im Chat abgeschlossen oder vom Target abgelehnt.

---

## 7. Frontend (Flutter)

| Datei | Inhalt |
|---|---|
| `data/dto/deal_models.dart` | `Deal`, `DealStatus`, `PointBalance` (immutable) |
| `data/repositories/deal_repository.dart` | API-Aufrufe aus §6.5 |
| `application/providers.dart` | `dealControllerProvider(chatId)`, `pointBalanceProvider` |
| `features/chat/application/deal_controller.dart` | Logik (Offer/Accept/Decline/Complete), Fehler-Mapping |
| `features/chat/presentation/widgets/deal_banner.dart` | Leiste oben im Chat: aktueller Status + passende Buttons je Rolle |
| `features/chat/presentation/widgets/offer_sheet.dart` | Bottom-Sheet: Punkte eingeben, optionale Notiz, eigener Kontostand |
| `features/chat/presentation/widgets/deal_actions.dart` | Führt eine Aktion aus; „Auftrag abschließen“ und „Auftrag ablehnen“ werden vorher über den bestehenden `showConfirmDialog` bestätigt |
| `features/chat/presentation/widgets/chat_widgets.dart` | Aus `chat_screen.dart` ausgelagerte Header-, Nachrichten- und Eingabe-Widgets |
| `chat_screen.dart` | Nur einbinden; vorhandene Teile auslagern, damit die Datei < 300 Zeilen bleibt |
| `features/profile/presentation/points_card.dart` | Punktestand (verfügbar/reserviert) im Profil |
| `core/config/app_config.dart` | `enablePoints`, Texte, Abstände — **keine** eigenen Konstantendateien |

**UI-Regeln**

- Banner zeigt je Zustand genau die erlaubten Aktionen (z. B. Gegenseite: *Annehmen · Ablehnen · Gegenangebot*; Anbieter: *Zurückziehen*; Requester bei `ACCEPTED`: *Auftrag abschließen*).
- Annehmen ohne genügend Punkte: Button deaktiviert mit Hinweis „Du hast nur X Punkte.“
- Nach Abschluss: Eingabefeld ausgeblendet, Hinweis „Auftrag abgeschlossen — Chat ist schreibgeschützt.“
- Live-Aktualisierung über bestehenden WebSocket; optimistic UI nur für Buttons-Disable, Status kommt vom Server.

---

## 8. Tests (Gate laut `Claude.md`)

| Ebene | Inhalt |
|---|---|
| Domain (unit) | Rollen-Guards, Betragsvalidierung, Zustandsübergänge table-driven |
| Service (unit, testify/mock) | Jeder Use Case inkl. Fehlerpfade: fremder Nutzer, falsche Rolle, doppeltes Annehmen, zu wenig Punkte, geschlossener Chat |
| Repository (Integration, eigene Test-DB) | Atomare Übergänge, paralleles Annehmen (nur einer gewinnt), Ledger-Summe = Kontostand, Rückerstattung beim Verlassen |
| Handler | Statuscodes + DTO-Sichtbarkeit (kein fremder Kontostand) |
| Config | Defaults + Validierung neuer Felder |
| Flutter unit | `DealController`, DTO-Parsing |
| Flutter widget | `DealBanner` je Rolle/Status, `OfferSheet`-Validierung, Abschluss-Dialog |
| E2E | Requester bietet 50 → Target gegenangebot 60 → Requester nimmt an → Requester schließt ab → Target +60, Chat read-only |

Punkte-Flows zählen als **kritischer Pfad (≥ 95 % Coverage)**.

---

## 9. Umsetzung

Alles liegt auf **einem** Feature-Branch `feat/chat-deal`. Die Migration `0002_points_deals` enthält Punktekonten, Ledger und `chat_deals` zusammen.

| Bereich | Stand |
|---|---|
| Backend: Punkte, Angebote, Annahme/Ablehnung, Abschluss, „Auftrag ablehnen“ | umgesetzt |
| Bestehende Pfade (Chat verlassen, Anfrage abbrechen/erledigen, Inaktivität, Konto-Löschung) | an Auftragsregeln angepasst |
| Frontend: Banner, Angebots-Sheet, Bestätigungen, Punkte im Profil, `chat_screen.dart` aufgeteilt | umgesetzt |
| Unit- und Widget-Tests Backend und Flutter | grün |
| Repository-Tests gegen Postgres 16 (`CONNECT_TEST_DATABASE_URL`) | 14 Tests grün, Nebenläufigkeitstests 10× wiederholt |

## 10. Offene Entscheidungen (mit Empfehlung)

| # | Frage | Empfehlung |
|---|---|---|
| E1 | Wer zahlt? | Requester zahlt Target. Beide dürfen Preise vorschlagen. |
| E2 | Was passiert bei 14 Tagen Inaktivität mit angenommenem Auftrag? | Kein Auto-Schließen; Erinnerung an Requester nach 7 Tagen. Alternative: Auto-Freigabe an Target nach 14 Tagen. |
| E3 | Darf der Requester bei laufendem Auftrag abbrechen? | Nein, nur abschließen; Streitfälle über „Melden“. |
| E4 | Soll das Target „erledigt“ melden, bevor der Requester bestätigt? | Optional in Ausbaustufe 2; im MVP bestätigt nur der Requester. |
| E5 | Punktekonto global oder pro Community? | Global pro Nutzer (einfacher). |
| E6 | Startguthaben / Nachfüllen? | 100 Punkte einmalig; kein Nachfüllen im MVP. |
| E7 | „Auftrag ablehnen“ durch Target = nur Angebot ablehnen oder ganzer Chat? | Nur das Angebot; den Chat beendet das Target weiterhin über „Chat verlassen“. |
| E8 | Bewertung nach Abschluss? | Nicht im MVP (siehe Warm-Intro-Plan §3.3 „Feedback nach dem Intro“). |

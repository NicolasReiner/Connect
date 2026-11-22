package postgres

import (
	"context"
	"encoding/json"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/jackc/pgx/v5/pgconn"
)

// auditExecer is implemented by both the pool and a transaction so audit rows
// can be written atomically with the state change they describe.
type auditExecer interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

// insertAudit writes one append-only audit event. Metadata must never contain
// request text, chat messages, report reasons or other user content.
func insertAudit(ctx context.Context, exec auditExecer, event domain.AuditEvent) error {
	payload, err := json.Marshal(event.Metadata)
	if err != nil {
		return err
	}
	_, err = exec.Exec(ctx, `INSERT INTO audit_events
		(id, actor_id, community_id, action, entity_type, entity_id, metadata, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		event.ID, event.ActorID, event.CommunityID, event.Action, event.EntityType,
		event.EntityID, payload, event.CreatedAt)
	return mapError(err)
}

package events

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"
)

var ErrEventNotFound = errors.New(MsgEventNotFound)

type Repository struct {
	logger *slog.Logger
	db     *sql.DB
}

func NewRepository(db *sql.DB, logger *slog.Logger) *Repository {
	return &Repository{db: db, logger: logger}
}

// GetAll returns every event, soonest first.
func (er *Repository) GetAll(ctx context.Context) ([]Event, error) {
	query := `
		SELECT id, name, description, thumbnail, venue, starts_at, ends_at, created_at, updated_at
		FROM events
		ORDER BY starts_at`

	start := time.Now()

	rows, err := er.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	events := []Event{}

	for rows.Next() {
		var e Event
		err := rows.Scan(&e.ID, &e.Name, &e.Description, &e.Thumbnail, &e.Venue,
			&e.StartsAt, &e.EndsAt, &e.CreatedAt, &e.UpdatedAt)

		if err != nil {
			return nil, err
		}

		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	er.logger.DebugContext(ctx, LogFetchedAllEvents,
		"count", len(events),
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return events, nil
}

// GetByID returns one event, or ErrEventNotFound if it doesn't exist.
func (r *Repository) GetByID(ctx context.Context, id string) (Event, error) {
	query := `
		SELECT id, name, description, thumbnail, venue, starts_at, ends_at, created_at, updated_at
		FROM events
		WHERE id = $1`

	start := time.Now()

	var e Event
	err := r.db.QueryRowContext(ctx, query, id).Scan(&e.ID, &e.Name, &e.Description, &e.Thumbnail, &e.Venue,
		&e.StartsAt, &e.EndsAt, &e.CreatedAt, &e.UpdatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return Event{}, ErrEventNotFound
	}
	if err != nil {
		return Event{}, err
	}

	r.logger.DebugContext(ctx, LogFetchedEventByID,
		"event_id", id,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return e, nil
}

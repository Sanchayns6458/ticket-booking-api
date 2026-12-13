package seeders

import (
	"context"
	"database/sql"
	"fmt"
)

// tier is one ticket tier every sample event gets.
type tier struct {
	Name       string
	PriceCents int64
	Quantity   int
}

// sampleTiers are the three tiers from the assignment, with prices in US cents.
var sampleTiers = []tier{
	{"VIP", 10000, 50},
	{"FRONT_ROW", 5000, 100},
	{"GA", 1000, 500},
}

// SeedTicketTiers adds the sample tiers to every sample event and returns how
// many new rows were added. It is safe to run more than once.
func SeedTicketTiers(ctx context.Context, db *sql.DB) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	const query = `
		INSERT INTO ticket_tiers (event_id, name, price_cents, total_quantity, available_quantity)
		VALUES ($1, $2, $3, $4, $4)
		ON CONFLICT (event_id, name) DO NOTHING`

	var inserted int64
	for _, e := range sampleEvents {
		for _, t := range sampleTiers {
			res, err := tx.ExecContext(ctx, query, e.ID, t.Name, t.PriceCents, t.Quantity)
			if err != nil {
				return 0, fmt.Errorf("insert tier %s for event %q: %w", t.Name, e.Name, err)
			}
			n, err := res.RowsAffected()
			if err != nil {
				return 0, fmt.Errorf("rows affected for tier %s: %w", t.Name, err)
			}
			inserted += n
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit transaction: %w", err)
	}
	return inserted, nil
}

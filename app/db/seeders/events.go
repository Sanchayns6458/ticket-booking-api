// Package seeders fills the database with sample data for local development.
package seeders

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// event is one row to insert into the events table.
type event struct {
	ID          string
	Name        string
	Description string
	Thumbnail   string
	Venue       string
	StartsAt    time.Time
	Duration    time.Duration
}

// sampleEvents are the 10 concerts the seeder inserts. Each has a fixed ID so
// the seeder can run any number of times without creating duplicates.
// Times are in UTC; the frontend converts them to each user's local time.
var sampleEvents = []event{
	{"0b6f3c1e-5d2a-4f8b-9c01-000000000001", "Midnight Echoes Live", "An evening of synth-pop under the city lights.", "https://picsum.photos/seed/midnight-echoes-live/640/360", "Madison Square Garden, New York", utc(2027, time.January, 15, 1, 0), 3 * time.Hour},
	{"0b6f3c1e-5d2a-4f8b-9c01-000000000002", "Himalayan Rock Fest", "Nepal's biggest rock bands on one stage.", "https://picsum.photos/seed/himalayan-rock-fest/640/360", "Dasharath Stadium, Kathmandu", utc(2027, time.February, 6, 11, 15), 6 * time.Hour},
	{"0b6f3c1e-5d2a-4f8b-9c01-000000000003", "Jazz by the Thames", "Smooth jazz with a riverside view.", "https://picsum.photos/seed/jazz-by-the-thames/640/360", "Royal Albert Hall, London", utc(2027, time.February, 20, 19, 30), 2*time.Hour + 30*time.Minute},
	{"0b6f3c1e-5d2a-4f8b-9c01-000000000004", "Neon Pulse EDM Night", "Non-stop electronic dance music until late.", "https://picsum.photos/seed/neon-pulse-edm-night/640/360", "Ushuaia, Ibiza", utc(2027, time.March, 13, 21, 0), 5 * time.Hour},
	{"0b6f3c1e-5d2a-4f8b-9c01-000000000005", "Symphony of the Stars", "A full orchestra plays classic film scores.", "https://picsum.photos/seed/symphony-of-the-stars/640/360", "Sydney Opera House, Sydney", utc(2027, time.April, 3, 9, 0), 2 * time.Hour},
	{"0b6f3c1e-5d2a-4f8b-9c01-000000000006", "Tokyo Indie Showcase", "Rising indie artists from across Asia.", "https://picsum.photos/seed/tokyo-indie-showcase/640/360", "Budokan, Tokyo", utc(2027, time.April, 24, 10, 0), 4 * time.Hour},
	{"0b6f3c1e-5d2a-4f8b-9c01-000000000007", "Bollywood Beats", "Live performances of chart-topping Hindi hits.", "https://picsum.photos/seed/bollywood-beats/640/360", "DY Patil Stadium, Mumbai", utc(2027, time.May, 15, 13, 30), 4 * time.Hour},
	{"0b6f3c1e-5d2a-4f8b-9c01-000000000008", "Acoustic Sunset Sessions", "Unplugged sets as the sun goes down.", "https://picsum.photos/seed/acoustic-sunset-sessions/640/360", "Red Rocks Amphitheatre, Colorado", utc(2027, time.June, 5, 1, 30), 3 * time.Hour},
	{"0b6f3c1e-5d2a-4f8b-9c01-000000000009", "Berlin Techno Marathon", "Twelve hours of techno from world-class DJs.", "https://picsum.photos/seed/berlin-techno-marathon/640/360", "Tempodrom, Berlin", utc(2027, time.June, 26, 18, 0), 12 * time.Hour},
	{"0b6f3c1e-5d2a-4f8b-9c01-000000000010", "Samba & Soul Festival", "Brazilian rhythms meet classic soul.", "https://picsum.photos/seed/samba-soul-festival/640/360", "Maracanã Stadium, Rio de Janeiro", utc(2027, time.July, 17, 22, 0), 5 * time.Hour},
}

// SeedEvents inserts the sample events and returns how many new rows were added.
//
// All inserts run in one transaction, so either every event is added or none is.
// ON CONFLICT (id) DO NOTHING skips events that already exist, which makes the
// seeder safe to run more than once.
func SeedEvents(ctx context.Context, db *sql.DB) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin transaction: %w", err)
	}
	// Rollback does nothing once Commit has succeeded.
	defer tx.Rollback()

	const query = `
		INSERT INTO events (id, name, description, thumbnail, venue, starts_at, ends_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO NOTHING`

	var inserted int64
	for _, e := range sampleEvents {
		res, err := tx.ExecContext(ctx, query,
			e.ID, e.Name, e.Description, e.Thumbnail, e.Venue, e.StartsAt, e.StartsAt.Add(e.Duration))
		if err != nil {
			return 0, fmt.Errorf("insert event %q: %w", e.Name, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return 0, fmt.Errorf("rows affected for event %q: %w", e.Name, err)
		}
		inserted += n
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit transaction: %w", err)
	}
	return inserted, nil
}

// utc builds a time in UTC.
func utc(year int, month time.Month, day, hour, min int) time.Time {
	return time.Date(year, month, day, hour, min, 0, 0, time.UTC)
}

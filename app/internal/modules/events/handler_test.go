package events

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Sanchayns6458/ticket-booking-api/internal/testdb"
)

func TestFindEvent_ReturnsAllTiersIncludingSoldOut(t *testing.T) {
	db := testdb.Open(t)
	eventID := testdb.NewEvent(t, db)
	ga := testdb.NewTier(t, db, eventID, "GA", 1000, 500)
	testdb.NewTier(t, db, eventID, "VIP", 10000, 50)
	frontRow := testdb.NewTier(t, db, eventID, "FRONT_ROW", 5000, 100)

	if _, err := db.Exec(`UPDATE ticket_tiers SET available_quantity = 0 WHERE id = $1`, frontRow); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	NewEventHandler(mux, db, slog.New(slog.NewTextHandler(io.Discard, nil))).RegisterEventRoutes()

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/events/"+eventID, nil))

	var resp struct {
		Data EventDetail `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}

	tiers := resp.Data.Tiers
	if len(tiers) != 3 {
		t.Fatalf("got %d tiers, want 3", len(tiers))
	}

	// Most expensive first, sold-out tiers included.
	want := []struct {
		name      string
		price     int64
		total     int
		available int
	}{
		{"VIP", 10000, 50, 50},
		{"FRONT_ROW", 5000, 100, 0},
		{"GA", 1000, 500, 500},
	}
	for i, w := range want {
		got := tiers[i]
		if got.Name != w.name || got.PriceCents != w.price || got.TotalQuantity != w.total || got.AvailableQuantity != w.available {
			t.Errorf("tier %d = %+v, want %+v", i, got, w)
		}
	}
	if tiers[2].ID != ga {
		t.Errorf("GA tier id = %s, want %s", tiers[2].ID, ga)
	}
	if resp.Data.ID != eventID {
		t.Errorf("event id = %s, want %s", resp.Data.ID, eventID)
	}
}

func TestFindEvent_NoTiersReturnsEmptyList(t *testing.T) {
	db := testdb.Open(t)
	eventID := testdb.NewEvent(t, db)

	mux := http.NewServeMux()
	NewEventHandler(mux, db, slog.New(slog.NewTextHandler(io.Discard, nil))).RegisterEventRoutes()

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/events/"+eventID, nil))

	var resp struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if string(resp.Data["tiers"]) != "[]" {
		t.Errorf("tiers = %s, want []", resp.Data["tiers"])
	}
}

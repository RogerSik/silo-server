package activitylog

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

type execRecorder struct {
	consumerDB
	args [][]any
}

func (r *execRecorder) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	r.args = append(r.args, args)
	return pgconn.CommandTag{}, nil
}

// A sync service polls with each linked account's session around the clock.
// Counting that would show every linked account as active now.
func TestLastActivityIgnoresSyncClients(t *testing.T) {
	const syncAgent = "CrossWatch/v0.17.5 (SiloAuth)"
	viewer, linked := 1, 2
	seen := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	db := &execRecorder{}

	if err := recordLastActivity(context.Background(), db, []LogEntry{
		{UserID: &viewer, Timestamp: seen, UserAgent: "Mozilla/5.0"},
		{UserID: &viewer, Timestamp: seen.Add(time.Minute), UserAgent: syncAgent},
		{UserID: &linked, Timestamp: seen, UserAgent: syncAgent},
	}); err != nil {
		t.Fatal(err)
	}
	if want := [][]any{{[]int{viewer}, []time.Time{seen}}}; !reflect.DeepEqual(db.args, want) {
		t.Errorf("recorded %v, want %v", db.args, want)
	}
}

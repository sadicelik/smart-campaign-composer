package store_test

import (
	"context"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/sadicelik/smart-campaign-composer/internal/audience"
	"github.com/sadicelik/smart-campaign-composer/internal/store"
	"github.com/sadicelik/smart-campaign-composer/internal/testutil"
)

func TestDeleteCampaignsOnlyDraftsAndDone(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	if err := store.Seed(ctx, db, 10, rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatal(err)
	}
	ids := map[string]int64{}
	for _, status := range []string{"draft", "done", "scheduled", "sending", "approved"} {
		id, _, err := store.CreateCampaign(ctx, db, status+" brief", audience.Rule{Channels: []string{"sms"}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, `UPDATE campaigns SET status=$2 WHERE id=$1`, id, status); err != nil {
			t.Fatal(err)
		}
		if status != "draft" {
			if _, err := db.Exec(ctx, `INSERT INTO messages (campaign_id, user_id, channel, language, recipient, body, status)
				VALUES ($1, 1, 'sms', 'tr', '+905550000001', 'hi', 'sent')`, id); err != nil {
				t.Fatal(err)
			}
		}
		ids[status] = id
	}

	all := []int64{ids["draft"], ids["done"], ids["scheduled"], ids["sending"], ids["approved"], 99999}
	deleted, err := store.DeleteCampaigns(ctx, db, all)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(deleted)
	if want := []int64{ids["draft"], ids["done"]}; !slices.Equal(deleted, want) {
		t.Fatalf("deleted %v, want %v", deleted, want)
	}

	var left []string
	rows, _ := db.Query(ctx, `SELECT status FROM campaigns ORDER BY id`)
	for rows.Next() {
		var s string
		rows.Scan(&s)
		left = append(left, s)
	}
	if want := []string{"scheduled", "sending", "approved"}; !slices.Equal(left, want) {
		t.Fatalf("campaigns left %v, want %v", left, want)
	}
	var msgs int
	db.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id=$1`, ids["done"]).Scan(&msgs)
	if msgs != 0 {
		t.Fatalf("done campaign kept %d messages", msgs)
	}
	db.QueryRow(ctx, `SELECT count(*) FROM messages`).Scan(&msgs)
	if msgs != 3 {
		t.Fatalf("messages of live campaigns = %d, want 3", msgs)
	}
}

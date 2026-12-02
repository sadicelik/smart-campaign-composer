package store_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/sadicelik/smart-campaign-composer/internal/audience"
	"github.com/sadicelik/smart-campaign-composer/internal/store"
	"github.com/sadicelik/smart-campaign-composer/internal/testutil"
)

func cityRule(city string) audience.Rule {
	v, _ := json.Marshal(city)
	return audience.Rule{Conditions: []audience.Condition{{Field: "city", Op: "eq", Value: v}}, Channels: []string{"sms"}}
}

func TestSegmentCRUD(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	s, err := store.CreateSegment(ctx, db, "VIP", cityRule("İzmir"))
	if err != nil {
		t.Fatal(err)
	}
	list, err := store.ListSegments(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if !hasSegment(list, "VIP") {
		t.Fatalf("list %v lacks VIP", list)
	}
	up, err := store.UpdateSegment(ctx, db, s.ID, "VIP 2", cityRule("Bursa"))
	if err != nil || up.Name != "VIP 2" || string(up.Rule.Conditions[0].Value) != `"Bursa"` {
		t.Fatalf("update = %+v, %v", up, err)
	}
	if err := store.DeleteSegment(ctx, db, s.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteSegment(ctx, db, s.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("second delete err = %v, want ErrNotFound", err)
	}
	list, _ = store.ListSegments(ctx, db)
	if hasSegment(list, "VIP 2") {
		t.Fatal("deleted segment still listed")
	}
}

func hasSegment(list []store.Segment, name string) bool {
	for _, s := range list {
		if s.Name == name {
			return true
		}
	}
	return false
}

func TestSegmentNameUniqueIgnoringCase(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	if _, err := store.CreateSegment(ctx, db, "Sepet", cityRule("İzmir")); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateSegment(ctx, db, "sepet", cityRule("İzmir")); !errors.Is(err, store.ErrNameTaken) {
		t.Fatalf("err = %v, want ErrNameTaken", err)
	}
}

func TestTemplateCRUD(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	tp, err := store.CreateTemplate(ctx, db, "Welcome", "Send a welcome note to new users.")
	if err != nil {
		t.Fatal(err)
	}
	up, err := store.UpdateTemplate(ctx, db, tp.ID, "Welcome 2", "Updated brief.")
	if err != nil || up.Name != "Welcome 2" || up.Brief != "Updated brief." {
		t.Fatalf("update = %+v, %v", up, err)
	}
	list, _ := store.ListTemplates(ctx, db)
	found := false
	for _, x := range list {
		found = found || x.ID == tp.ID
	}
	if !found {
		t.Fatal("template not listed")
	}
	if err := store.DeleteTemplate(ctx, db, tp.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.UpdateTemplate(ctx, db, tp.ID, "x", "y"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("update deleted err = %v", err)
	}
}

func TestSettingsSingleRow(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	s, err := store.GetSettings(ctx, db)
	if err != nil || s.SMSSender != "SHOP" {
		t.Fatalf("seeded settings = %+v, %v", s, err)
	}
	s.SMSSender = "MARKA"
	if _, err := store.PutSettings(ctx, db, s); err != nil {
		t.Fatal(err)
	}
	s, _ = store.GetSettings(ctx, db)
	if s.SMSSender != "MARKA" {
		t.Fatalf("sms_sender = %q", s.SMSSender)
	}
	var n int
	db.QueryRow(ctx, `SELECT count(*) FROM settings`).Scan(&n)
	if n != 1 {
		t.Fatalf("settings rows = %d", n)
	}
}

func TestDuplicateCampaign(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, _, err := store.CreateCampaign(ctx, db, "", "the brief", cityRule("İzmir"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `UPDATE campaigns SET status='done',
		content='{"tr":{"sms":{"body":"Merhaba"}}}', content_b='{"varies":"sms_body","content":{"tr":{"sms":{"body":"Selam"}}}}' WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	nid, err := store.DuplicateCampaign(ctx, db, id)
	if err != nil || nid == id {
		t.Fatalf("duplicate = %d, %v", nid, err)
	}
	a, _ := store.GetCampaign(ctx, db, id)
	b, _ := store.GetCampaign(ctx, db, nid)
	if b.Status != "draft" || b.Brief != a.Brief || b.ContentB == nil {
		t.Fatalf("copy = %+v", b)
	}
	ja, _ := json.Marshal([]any{a.Rule, a.Content, a.ContentB})
	jb, _ := json.Marshal([]any{b.Rule, b.Content, b.ContentB})
	if string(ja) != string(jb) {
		t.Fatalf("copy differs:\n%s\n%s", ja, jb)
	}
	if _, err := store.DuplicateCampaign(ctx, db, 999999); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("missing err = %v", err)
	}
}

// A campaign approved before migration 005 has no sender; the migration fills it from the defaults.
func TestMigrationBackfillsSender(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, _, _ := store.CreateCampaign(ctx, db, "", "old", cityRule("İzmir"))
	db.Exec(ctx, `UPDATE campaigns SET status='done', sender=NULL WHERE id=$1`, id)
	if _, err := db.Exec(ctx, store.BackfillSenderSQL); err != nil {
		t.Fatal(err)
	}
	var sms string
	db.QueryRow(ctx, `SELECT sender->>'sms_sender' FROM campaigns WHERE id=$1`, id).Scan(&sms)
	if sms != "SHOP" {
		t.Fatalf("backfilled sms_sender = %q", sms)
	}
	mig, err := os.ReadFile("migrations/005_workspace.sql")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mig), store.BackfillSenderSQL) {
		t.Fatal("migration 005 must run store.BackfillSenderSQL verbatim")
	}
}

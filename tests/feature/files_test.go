package feature_test

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func buildZipBytes(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, body); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestFullOrderExportImportPublishAndCorrectionWorkflow(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	gmUser := client.Create(factories.User)
	p1User := client.Create(factories.User)
	p2User := client.Create(factories.User)
	game := client.Create(factories.Game)

	client.Create(factories.Membership.State(factories.Gamemaster), func(m *models.Membership) {
		m.GameID = game.ID
		m.UserID = gmUser.ID
	})
	m1 := client.Create(factories.Membership, func(m *models.Membership) {
		m.GameID = game.ID
		m.UserID = p1User.ID
	})
	m2 := client.Create(factories.Membership, func(m *models.Membership) {
		m.GameID = game.ID
		m.UserID = p2User.ID
	})

	pos1 := client.Create(factories.Position, func(p *models.Position) {
		p.GameID = game.ID
		p.Identifier = "104"
	})
	pos2 := client.Create(factories.Position, func(p *models.Position) {
		p.GameID = game.ID
		p.Identifier = "205"
	})

	now := date.Now(client.Context())
	for _, pa := range []models.PositionAssignment{
		{GameID: game.ID, PositionID: pos1.ID, MembershipID: m1.ID, AssignedAt: now},
		{GameID: game.ID, PositionID: pos2.ID, MembershipID: m2.ID, AssignedAt: now},
	} {
		if err := model.Create(client.Context(), &pa); err != nil {
			t.Fatal(err)
		}
	}

	turn := client.Create(factories.Turn.State(factories.OpenTurn), func(tu *models.Turn) {
		tu.GameID = game.ID
		tu.Sequence = 1
		tu.Label = "1"
	})

	// Player 1 uploads v1 and replaces with v2.
	client.ActingAs(&p1User).
		Upload(fmt.Sprintf("/games/%d/orders", game.ID),
			url.Values{"position_id": {strconv.FormatInt(pos1.ID, 10)}},
			webtest.File{Field: "files", Name: "orders.txt", Content: []byte("MOVE NORTH\n")},
		).AssertRedirect(fmt.Sprintf("/games/%d", game.ID))

	client.ActingAs(&p1User).
		Upload(fmt.Sprintf("/games/%d/orders", game.ID),
			url.Values{"position_id": {strconv.FormatInt(pos1.ID, 10)}},
			webtest.File{Field: "files", Name: "orders.txt", Content: []byte("MOVE SOUTH\n")},
		).AssertRedirect(fmt.Sprintf("/games/%d", game.ID))

	v2Order, err := model.Query[models.GameFile]().
		WhereEq("game_id", game.ID).
		WhereEq("category", models.FileCategoryOrder).
		WhereNull("deleted_at").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if v2Order.Version != 2 {
		t.Fatalf("expected version 2, got %d", v2Order.Version)
	}

	// GM locks turn: marks active order present_at_lock.
	client.ActingAs(&gmUser).
		Post(fmt.Sprintf("/gm/%d/turns/%d/lock", game.ID, turn.ID), nil).
		AssertRedirect(fmt.Sprintf("/gm/%d/turns/%d", game.ID, turn.ID))

	client.Refresh(&v2Order)
	if !v2Order.PresentAtLock {
		t.Fatal("expected order to be marked present_at_lock")
	}

	// GM exports orders ZIP and inspects contents.
	exportResp := client.ActingAs(&gmUser).
		Get(fmt.Sprintf("/gm/%d/turns/%d/export/download", game.ID, turn.ID)).
		AssertOK()

	zr, err := zip.NewReader(bytes.NewReader([]byte(exportResp.Body)), int64(len(exportResp.Body)))
	if err != nil {
		t.Fatalf("invalid exported zip: %v", err)
	}
	foundManifest, foundOrder := false, false
	for _, zf := range zr.File {
		if zf.Name == "manifest.json" {
			foundManifest = true
		}
		if zf.Name == "104/orders.txt" {
			foundOrder = true
		}
	}
	if !foundManifest || !foundOrder {
		t.Fatalf("expected manifest.json and 104/orders.txt in export ZIP, got manifest=%v order=%v", foundManifest, foundOrder)
	}

	// GM imports reports ZIP while locked.
	reportZip := buildZipBytes(t, map[string]string{
		"private/104/turn1.txt": "Secret report for 104",
		"shared/news.txt":       "Public turn 1 news",
	})
	client.ActingAs(&gmUser).
		Upload(fmt.Sprintf("/gm/%d/turns/%d/import/zip", game.ID, turn.ID), nil,
			webtest.File{Field: "archive", Name: "reports.zip", Content: reportZip},
		).AssertRedirect(fmt.Sprintf("/gm/%d/turns/%d", game.ID, turn.ID))

	privRep, err := model.Query[models.GameFile]().
		WhereEq("category", models.FileCategoryPrivateReport).
		WhereNull("deleted_at").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	sharedRep, err := model.Query[models.GameFile]().
		WhereEq("category", models.FileCategorySharedReport).
		WhereNull("deleted_at").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Staged reports are hidden before publish.
	client.ActingAs(&p1User).
		Get(fmt.Sprintf("/games/%d/reports/%d", game.ID, privRep.ID)).
		AssertNotFound()

	// GM publishes turn.
	client.ActingAs(&gmUser).
		Post(fmt.Sprintf("/gm/%d/turns/%d/publish", game.ID, turn.ID), nil).
		AssertRedirect(fmt.Sprintf("/gm/%d/turns/%d", game.ID, turn.ID))

	// Player 1 can download private + shared; Player 2 gets 403 on Player 1's private report.
	client.ActingAs(&p1User).
		Get(fmt.Sprintf("/games/%d/reports/%d", game.ID, privRep.ID)).
		AssertOK().
		AssertSee("Secret report for 104")

	client.ActingAs(&p2User).
		Get(fmt.Sprintf("/games/%d/reports/%d", game.ID, privRep.ID)).
		AssertForbidden()

	client.ActingAs(&p2User).
		Get(fmt.Sprintf("/games/%d/reports/%d", game.ID, sharedRep.ID)).
		AssertOK().
		AssertSee("Public turn 1 news")

	// GM publishes a versioned correction to private report.
	client.ActingAs(&gmUser).
		Upload(fmt.Sprintf("/gm/%d/turns/%d/reports/%d/correct", game.ID, turn.ID, privRep.ID),
			url.Values{"reason": {"Fixed typo in gold total"}},
			webtest.File{Field: "file", Name: "turn1.txt", Content: []byte("Corrected report for 104")},
		).AssertRedirect(fmt.Sprintf("/gm/%d/turns/%d", game.ID, turn.ID))

	corrected, err := model.Query[models.GameFile]().
		WhereEq("category", models.FileCategoryPrivateReport).
		WhereNull("deleted_at").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if corrected.Version != 2 {
		t.Fatalf("expected corrected report version 2, got %d", corrected.Version)
	}

	client.ActingAs(&p1User).
		Get(fmt.Sprintf("/games/%d/reports/%d", game.ID, corrected.ID)).
		AssertOK().
		AssertSee("Corrected report for 104")

	// Player 1 can hide, unhide, and download turn history ZIP.
	client.ActingAs(&p1User).
		Post(fmt.Sprintf("/games/%d/history/%d/files/%d/hide", game.ID, turn.ID, corrected.ID), nil).
		AssertRedirect(fmt.Sprintf("/games/%d/history/%d", game.ID, turn.ID))

	client.ActingAs(&p1User).
		Delete(fmt.Sprintf("/games/%d/history/%d/hidden", game.ID, turn.ID)).
		AssertRedirect(fmt.Sprintf("/games/%d/history/%d", game.ID, turn.ID))

	client.ActingAs(&p1User).
		Get(fmt.Sprintf("/games/%d/history/%d/archive", game.ID, turn.ID)).
		AssertOK()
}

func TestStorageQuotasAndRetentionPurgeProtectLockedAndPublishedFiles(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	admin := client.Create(factories.User.State(factories.Admin))
	game := client.Create(factories.Game)
	turn := client.Create(factories.Turn.State(factories.PublishedTurn), func(tu *models.Turn) {
		tu.GameID = game.ID
		tu.Sequence = 1
		tu.Label = "1"
	})
	pos := client.Create(factories.Position, func(p *models.Position) {
		p.GameID = game.ID
		p.Identifier = "104"
	})

	old := date.Now(client.Context()).Add(-45 * 24 * time.Hour)
	k1, d1, _ := models.StoreBlob(client.Context(), game.ID, []byte("old draft order"))
	k2, d2, _ := models.StoreBlob(client.Context(), game.ID, []byte("locked order"))

	purgeable := models.GameFile{
		GameID:       game.ID,
		TurnID:       &turn.ID,
		PositionID:   &pos.ID,
		Category:     models.FileCategoryOrder,
		UploadedBy:   admin.ID,
		StorageKey:   k1,
		OriginalName: "old.txt",
		ContentType:  "text/plain",
		SizeBytes:    15,
		SHA256:       d1,
		Version:      1,
		DeletedAt:    &old,
	}
	protected := models.GameFile{
		GameID:        game.ID,
		TurnID:        &turn.ID,
		PositionID:    &pos.ID,
		Category:      models.FileCategoryOrder,
		UploadedBy:    admin.ID,
		StorageKey:    k2,
		OriginalName:  "locked.txt",
		ContentType:   "text/plain",
		SizeBytes:     12,
		SHA256:        d2,
		Version:       1,
		PresentAtLock: true,
		DeletedAt:     &old,
	}
	if err := model.Create(client.Context(), &purgeable); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &protected); err != nil {
		t.Fatal(err)
	}

	// Admin updates game quota and runs purge.
	client.ActingAs(&admin).
		Patch(fmt.Sprintf("/admin/storage/games/%d/quota", game.ID), url.Values{"quota_mb": {"512"}}).
		AssertRedirect("/admin/storage")

	client.ActingAs(&admin).
		Post("/admin/storage/purge", nil).
		AssertRedirect("/admin/storage")

	client.Refresh(&purgeable)
	client.Refresh(&protected)
	if purgeable.PurgedAt == nil {
		t.Fatal("expected expired non-locked soft-deleted file to be purged")
	}
	if protected.PurgedAt != nil {
		t.Fatal("expected present_at_lock order to NEVER be purged")
	}
}

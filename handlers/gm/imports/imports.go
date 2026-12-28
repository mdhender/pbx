package imports

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

const (
	maxArchiveFiles             = 1000
	maxArchiveUncompressedBytes = 200 << 20
)

type StageFileForm struct {
	Category   string        `json:"category"`
	PositionID int64         `json:"position_id"`
	Files      []*web.Upload `json:"files"`
}

type ImportZipForm struct {
	Archive *web.Upload `json:"archive"`
}

func StoreFile(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}
	if !instance.Active() {
		return web.Invalid("files", "This game instance is archived and cannot be changed.")
	}

	turn, err := model.FromRoute[models.Turn](r)
	if err != nil {
		return web.Fail(err)
	}
	if turn.GameInstanceID != instance.ID {
		return web.Abort(http.StatusNotFound)
	}
	if turn.State != models.TurnStateLocked {
		return web.Invalid("files", "Reports can only be staged while the turn is locked.")
	}

	form, err := r.Bind[StageFileForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Category != models.FileCategoryPrivateReport && form.Category != models.FileCategorySharedReport {
		return web.Invalid("category", "Choose either a private report or a shared report.")
	}
	if len(form.Files) == 0 {
		return web.Invalid("files", "Choose at least one report file to stage.")
	}

	var posID *int64
	if form.Category == models.FileCategoryPrivateReport {
		exists, err := model.Query[models.Position]().
			WhereEq("id", form.PositionID).
			WhereEq("game_instance_id", instance.ID).
			WhereEq("status", models.PositionStatusActive).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !exists {
			return web.Invalid("position_id", "Select an active position in this game.")
		}
		id := form.PositionID
		posID = &id
	}

	settings, _ := models.CurrentSiteSettings(r)
	type pending struct {
		name        string
		contentType string
		data        []byte
	}
	items := make([]pending, 0, len(form.Files))
	var totalBytes int64
	for _, u := range form.Files {
		name, err := models.SanitizeFilename(u.Name)
		if err != nil {
			return web.Invalid("files", err.Error())
		}
		if u.Size > settings.MaxUploadBytes {
			return web.Invalid("files", models.ErrFileTooLarge.Error())
		}
		totalBytes += u.Size
		f, err := u.Open()
		if err != nil {
			return web.Fail(err)
		}
		data, readErr := io.ReadAll(f)
		_ = f.Close()
		if readErr != nil {
			return web.Fail(readErr)
		}
		items = append(items, pending{name: name, contentType: u.ContentType(), data: data})
	}

	if err := models.CheckInstanceQuota(r, &instance, totalBytes); err != nil {
		return web.Invalid("files", err.Error())
	}

	actor := models.CurrentUser(r)
	now := date.Now(r)
	var notFound *db.NotFoundError

	err = db.Transaction(r, func(ctx context.Context) error {
		for _, item := range items {
			key, digest, err := models.StoreBlob(ctx, instance.ID, item.data)
			if err != nil {
				return err
			}

			q := model.Query[models.GameFile]().
				WhereEq("game_instance_id", instance.ID).
				WhereEq("turn_id", turn.ID).
				WhereEq("category", form.Category).
				WhereEq("original_name", item.name).
				WhereNull("deleted_at").
				WhereNull("published_at")
			if posID != nil {
				q = q.WhereEq("position_id", *posID)
			} else {
				q = q.WhereNull("position_id")
			}
			existing, err := q.First(ctx)
			if err != nil && !errors.As(err, &notFound) {
				return err
			}
			version := 1
			var replacesID *int64
			if err == nil {
				version = existing.Version + 1
				eid := existing.ID
				replacesID = &eid
				existing.DeletedAt = &now
				if err := model.Save(ctx, &existing); err != nil {
					return err
				}
			}

			gf := models.GameFile{
				GameInstanceID: instance.ID,
				TurnID:         &turn.ID,
				PositionID:     posID,
				Category:       form.Category,
				UploadedBy:     actor.ID,
				StorageKey:     key,
				OriginalName:   item.name,
				ContentType:    item.contentType,
				SizeBytes:      int64(len(item.data)),
				SHA256:         digest,
				Version:        version,
				ReplacesFileID: replacesID,
			}
			if err := model.Create(ctx, &gf); err != nil {
				return err
			}
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "report.stage", "turn", &turn.ID, map[string]int{
			"count": len(items),
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Report files have been staged. Players cannot see them until you publish the turn.")
	return web.RedirectRoute("gm.turns.show", &instance, &turn)
}

// StoreZip validates and stages a report ZIP archive with entries under
// "private/<position_identifier>/<filename>" and/or "shared/<filename>".
func StoreZip(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}
	if !instance.Active() {
		return web.Invalid("archive", "This game instance is archived and cannot be changed.")
	}

	turn, err := model.FromRoute[models.Turn](r)
	if err != nil {
		return web.Fail(err)
	}
	if turn.GameInstanceID != instance.ID {
		return web.Abort(http.StatusNotFound)
	}
	if turn.State != models.TurnStateLocked {
		return web.Invalid("archive", "Reports can only be imported while the turn is locked.")
	}

	form, err := r.Bind[ImportZipForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Archive == nil {
		return web.Invalid("archive", "Choose a ZIP archive to import.")
	}

	f, err := form.Archive.Open()
	if err != nil {
		return web.Fail(err)
	}
	zipBytes, readErr := io.ReadAll(f)
	_ = f.Close()
	if readErr != nil {
		return web.Fail(readErr)
	}

	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return web.Invalid("archive", "The uploaded file is not a valid ZIP archive.")
	}
	if len(zr.File) > maxArchiveFiles {
		return web.Invalid("archive", "The ZIP archive contains too many entries.")
	}

	positions, err := model.Query[models.Position]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("status", models.PositionStatusActive).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	posByIdent := make(map[string]int64, len(positions))
	for _, p := range positions {
		posByIdent[p.Identifier] = p.ID
	}

	type stagedEntry struct {
		category    string
		positionID  *int64
		name        string
		contentType string
		data        []byte
	}
	entries := make([]stagedEntry, 0, len(zr.File))
	var totalUncompressed int64

	for _, zf := range zr.File {
		if zf.FileInfo().IsDir() {
			continue
		}
		clean := strings.TrimPrefix(strings.ReplaceAll(zf.Name, "\\", "/"), "./")
		if strings.HasPrefix(clean, "__MACOSX/") || strings.HasSuffix(clean, "/.DS_Store") || clean == "manifest.json" {
			continue
		}

		parts := strings.Split(clean, "/")
		var category string
		var posID *int64
		var rawName string

		switch {
		case len(parts) == 2 && parts[0] == "shared":
			category = models.FileCategorySharedReport
			rawName = parts[1]
		case len(parts) == 3 && parts[0] == "private":
			pid, ok := posByIdent[parts[1]]
			if !ok {
				return web.Invalid("archive", fmt.Sprintf("Unknown or inactive position identifier %q in archive.", parts[1]))
			}
			category = models.FileCategoryPrivateReport
			posID = &pid
			rawName = parts[2]
		default:
			return web.Invalid("archive", fmt.Sprintf("Unexpected archive path %q. Use private/<position>/<file> or shared/<file>.", clean))
		}

		name, err := models.SanitizeFilename(rawName)
		if err != nil {
			return web.Invalid("archive", fmt.Sprintf("Invalid filename %q in archive.", rawName))
		}

		rc, err := zf.Open()
		if err != nil {
			return web.Invalid("archive", "Could not read an entry from the ZIP archive.")
		}
		limited := io.LimitReader(rc, maxArchiveUncompressedBytes-totalUncompressed+1)
		data, err := io.ReadAll(limited)
		_ = rc.Close()
		if err != nil {
			return web.Invalid("archive", "Could not read an entry from the ZIP archive.")
		}
		totalUncompressed += int64(len(data))
		if totalUncompressed > maxArchiveUncompressedBytes {
			return web.Invalid("archive", "The uncompressed archive contents exceed the maximum allowed size.")
		}

		entries = append(entries, stagedEntry{
			category:    category,
			positionID:  posID,
			name:        name,
			contentType: http.DetectContentType(data),
			data:        data,
		})
	}

	if len(entries) == 0 {
		return web.Invalid("archive", "The ZIP archive contained no report files to import.")
	}
	if err := models.CheckInstanceQuota(r, &instance, totalUncompressed); err != nil {
		return web.Invalid("archive", err.Error())
	}

	actor := models.CurrentUser(r)
	now := date.Now(r)
	var notFound *db.NotFoundError

	err = db.Transaction(r, func(ctx context.Context) error {
		for _, e := range entries {
			key, digest, err := models.StoreBlob(ctx, instance.ID, e.data)
			if err != nil {
				return err
			}

			q := model.Query[models.GameFile]().
				WhereEq("game_instance_id", instance.ID).
				WhereEq("turn_id", turn.ID).
				WhereEq("category", e.category).
				WhereEq("original_name", e.name).
				WhereNull("deleted_at").
				WhereNull("published_at")
			if e.positionID != nil {
				q = q.WhereEq("position_id", *e.positionID)
			} else {
				q = q.WhereNull("position_id")
			}
			existing, err := q.First(ctx)
			if err != nil && !errors.As(err, &notFound) {
				return err
			}
			version := 1
			var replacesID *int64
			if err == nil {
				version = existing.Version + 1
				eid := existing.ID
				replacesID = &eid
				existing.DeletedAt = &now
				if err := model.Save(ctx, &existing); err != nil {
					return err
				}
			}

			gf := models.GameFile{
				GameInstanceID: instance.ID,
				TurnID:         &turn.ID,
				PositionID:     e.positionID,
				Category:       e.category,
				UploadedBy:     actor.ID,
				StorageKey:     key,
				OriginalName:   e.name,
				ContentType:    e.contentType,
				SizeBytes:      int64(len(e.data)),
				SHA256:         digest,
				Version:        version,
				ReplacesFileID: replacesID,
			}
			if err := model.Create(ctx, &gf); err != nil {
				return err
			}
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "report.import", "turn", &turn.ID, map[string]int{
			"count": len(entries),
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", fmt.Sprintf("Imported %d report file(s). Players cannot see them until you publish the turn.", len(entries)))
	return web.RedirectRoute("gm.turns.show", &instance, &turn)
}

func DestroyStaged(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	turn, err := model.FromRoute[models.Turn](r)
	if err != nil {
		return web.Fail(err)
	}
	gf, err := model.FromRoute[models.GameFile](r, "file")
	if err != nil {
		return web.Fail(err)
	}
	if turn.GameInstanceID != instance.ID || gf.GameInstanceID != instance.ID || gf.TurnID == nil || *gf.TurnID != turn.ID {
		return web.Abort(http.StatusNotFound)
	}
	if turn.State != models.TurnStateLocked || gf.PublishedAt != nil || gf.DeletedAt != nil {
		return web.Invalid("file", "Only staged reports on a locked turn can be removed.")
	}

	now := date.Now(r)
	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		gf.DeletedAt = &now
		if err := model.Save(ctx, &gf); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "report.staged.delete", "game_file", &gf.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "The staged report has been removed.")
	return web.RedirectRoute("gm.turns.show", &instance, &turn)
}

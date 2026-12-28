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
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

const (
	maxArchiveFiles             = 1000
	maxArchiveUncompressedBytes = 200 << 20
)

type ImportZipForm struct {
	Archive *web.Upload `json:"archive"`
}

func Store(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}
	if !instance.Active() {
		return web.Invalid("game", "This game instance is archived and cannot be changed.")
	}

	turn, err := model.FromRoute[models.Turn](r)
	if err != nil {
		return web.Fail(err)
	}
	if turn.GameInstanceID != instance.ID {
		return web.Abort(http.StatusNotFound)
	}
	if turn.State != models.TurnStateLocked {
		return web.Invalid("state", "Reports can only be imported while the turn is locked.")
	}

	form, err := r.Bind[ImportZipForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Archive == nil {
		return web.Invalid("archive", "Attach a ZIP file in the archive field.")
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
			return web.Invalid("archive", fmt.Sprintf("Unexpected archive path %q.", clean))
		}

		name, err := models.SanitizeFilename(rawName)
		if err != nil {
			return web.Invalid("archive", err.Error())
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

	return web.JSON(map[string]any{"imported": len(entries)}).WithStatus(http.StatusCreated)
}

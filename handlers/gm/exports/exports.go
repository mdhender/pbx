package exports

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type manifestEntry struct {
	Position   string `json:"position"`
	Filename   string `json:"filename"`
	Path       string `json:"path"`
	SizeBytes  int64  `json:"size_bytes"`
	SHA256     string `json:"sha256"`
	Version    int    `json:"version"`
	UploadedAt string `json:"uploaded_at"`
}

type orderManifest struct {
	GameSlug   string          `json:"game_slug"`
	TurnLabel  string          `json:"turn_label"`
	TurnState  string          `json:"turn_state"`
	ExportedAt string          `json:"exported_at"`
	Orders     []manifestEntry `json:"orders"`
}

func Download(r *web.Request) *web.Response {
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
	if turn.GameInstanceID != instance.ID {
		return web.Abort(http.StatusNotFound)
	}

	orders, err := model.Query[models.GameFile]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("turn_id", turn.ID).
		WhereEq("category", models.FileCategoryOrder).
		WhereNull("deleted_at").
		With("position").
		OrderBy("position_id").
		OrderBy("original_name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	manifest := orderManifest{
		GameSlug:   instance.FullSlug(),
		TurnLabel:  turn.Label,
		TurnState:  turn.State,
		ExportedAt: date.Now(r).UTC().Format(time.RFC3339),
		Orders:     make([]manifestEntry, 0, len(orders)),
	}

	for _, o := range orders {
		if o.PurgedAt != nil || o.Position == nil {
			continue
		}
		data, err := storage.GetWithLimit(r, o.StorageKey, 64<<20)
		if err != nil {
			return web.Fail(err)
		}
		entryPath := path.Join(o.Position.Identifier, o.OriginalName)
		w, err := zw.Create(entryPath)
		if err != nil {
			return web.Fail(err)
		}
		if _, err := w.Write(data); err != nil {
			return web.Fail(err)
		}

		manifest.Orders = append(manifest.Orders, manifestEntry{
			Position:   o.Position.Identifier,
			Filename:   o.OriginalName,
			Path:       entryPath,
			SizeBytes:  o.SizeBytes,
			SHA256:     o.SHA256,
			Version:    o.Version,
			UploadedAt: o.CreatedAt.UTC().Format(time.RFC3339),
		})
	}

	manifestJSON, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return web.Fail(err)
	}
	mw, err := zw.Create("manifest.json")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := mw.Write(manifestJSON); err != nil {
		return web.Fail(err)
	}
	if err := zw.Close(); err != nil {
		return web.Fail(err)
	}

	filename := fmt.Sprintf("%s-turn-%s-orders.zip", instance.FullSlug(), turn.Label)
	return web.Text(buf.String()).
		WithHeader("Content-Type", "application/zip").
		WithHeader("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
}

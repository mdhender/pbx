package history

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"path"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

func Index(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.PlayInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	turns, err := model.Query[models.Turn]().
		WhereEq("game_instance_id", instance.ID).
		WhereIn("state", []string{models.TurnStatePublished, models.TurnStateArchived}).
		OrderByDesc("sequence").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("games/History", inertia.Props{
		"game":  instance,
		"turns": turns,
	})
}

func Show(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.PlayInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	turn, err := model.FromRoute[models.Turn](r)
	if err != nil {
		return web.Fail(err)
	}
	if turn.GameInstanceID != instance.ID || (turn.State != models.TurnStatePublished && turn.State != models.TurnStateArchived) {
		return web.Abort(http.StatusNotFound)
	}

	files, hiddenCount, err := playerTurnFiles(r, instance.ID, turn.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("games/HistoryTurn", inertia.Props{
		"game":         instance,
		"turn":         turn,
		"files":        files,
		"hidden_count": hiddenCount,
	})
}

func Hide(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.PlayInstance(&instance)); err != nil {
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
	if gf.Category != models.FileCategoryOrder && gf.Category != models.FileCategoryPrivateReport {
		return web.Invalid("file", "Only historical orders and private reports can be hidden.")
	}

	posSet, err := playerPositionSet(r, instance.ID)
	if err != nil {
		return web.Fail(err)
	}
	if gf.PositionID == nil || !posSet[*gf.PositionID] {
		return web.Abort(http.StatusForbidden)
	}

	now := date.Now(r)
	gf.HiddenAt = &now
	if err := model.Save(r, &gf); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "The file has been hidden from your listing. The gamemaster's historical record is unchanged.")
	return web.RedirectRoute("games.history.show", &instance, &turn)
}

func Unhide(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.PlayInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	turn, err := model.FromRoute[models.Turn](r)
	if err != nil {
		return web.Fail(err)
	}
	if turn.GameInstanceID != instance.ID {
		return web.Abort(http.StatusNotFound)
	}

	posIDs, err := playerPositionIDs(r, instance.ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(posIDs) > 0 {
		now := date.Now(r)
		if _, err := db.Table("game_files").
			WhereEq("game_instance_id", instance.ID).
			WhereEq("turn_id", turn.ID).
			WhereIn("position_id", posIDs).
			WhereNotNull("hidden_at").
			Update(r, db.Values{"hidden_at": nil, "updated_at": now}); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", "Hidden files for this turn have been restored to your listing.")
	return web.RedirectRoute("games.history.show", &instance, &turn)
}

func Archive(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.PlayInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	turn, err := model.FromRoute[models.Turn](r)
	if err != nil {
		return web.Fail(err)
	}
	if turn.GameInstanceID != instance.ID || (turn.State != models.TurnStatePublished && turn.State != models.TurnStateArchived) {
		return web.Abort(http.StatusNotFound)
	}

	files, _, err := playerTurnFiles(r, instance.ID, turn.ID)
	if err != nil {
		return web.Fail(err)
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		if f.PurgedAt != nil {
			continue
		}
		data, err := storage.GetWithLimit(r, f.StorageKey, 64<<20)
		if err != nil {
			return web.Fail(err)
		}
		var entryPath string
		switch f.Category {
		case models.FileCategorySharedReport:
			entryPath = path.Join("shared", f.OriginalName)
		case models.FileCategoryPrivateReport:
			posCode := "position"
			if f.Position != nil {
				posCode = f.Position.Identifier
			}
			entryPath = path.Join("reports", posCode, f.OriginalName)
		default:
			posCode := "position"
			if f.Position != nil {
				posCode = f.Position.Identifier
			}
			entryPath = path.Join("orders", posCode, f.OriginalName)
		}
		w, err := zw.Create(entryPath)
		if err != nil {
			return web.Fail(err)
		}
		if _, err := w.Write(data); err != nil {
			return web.Fail(err)
		}
	}
	if err := zw.Close(); err != nil {
		return web.Fail(err)
	}

	filename := fmt.Sprintf("%s-turn-%s.zip", instance.FullSlug(), turn.Label)
	return web.Text(buf.String()).
		WithHeader("Content-Type", "application/zip").
		WithHeader("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
}

func playerPositionIDs(r *web.Request, instanceID int64) ([]int64, error) {
	user := models.CurrentUser(r)
	membership, err := model.Query[models.Membership]().
		WhereEq("game_instance_id", instanceID).
		WhereEq("user_id", user.ID).
		WhereEq("role", models.MembershipRolePlayer).
		First(r)
	if err != nil {
		return nil, err
	}
	assignments, err := model.Query[models.PositionAssignment]().
		WhereEq("game_instance_id", instanceID).
		WhereEq("membership_id", membership.ID).
		Get(r)
	if err != nil {
		return nil, err
	}
	seen := make(map[int64]bool, len(assignments))
	ids := make([]int64, 0, len(assignments))
	for _, a := range assignments {
		if !seen[a.PositionID] {
			seen[a.PositionID] = true
			ids = append(ids, a.PositionID)
		}
	}
	return ids, nil
}

func playerPositionSet(r *web.Request, instanceID int64) (map[int64]bool, error) {
	ids, err := playerPositionIDs(r, instanceID)
	if err != nil {
		return nil, err
	}
	set := make(map[int64]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set, nil
}

func playerTurnFiles(r *web.Request, instanceID, turnID int64) ([]models.GameFile, int, error) {
	posSet, err := playerPositionSet(r, instanceID)
	if err != nil {
		return nil, 0, err
	}

	all, err := model.Query[models.GameFile]().
		WhereEq("game_instance_id", instanceID).
		WhereEq("turn_id", turnID).
		WhereIn("category", []string{
			models.FileCategoryOrder,
			models.FileCategoryPrivateReport,
			models.FileCategorySharedReport,
		}).
		WhereNull("deleted_at").
		With("position").
		OrderBy("category").
		OrderBy("original_name").
		Get(r)
	if err != nil {
		return nil, 0, err
	}

	visible := make([]models.GameFile, 0, len(all))
	hiddenCount := 0
	for _, f := range all {
		switch f.Category {
		case models.FileCategorySharedReport:
			if f.PublishedAt == nil {
				continue
			}
			visible = append(visible, f)
		case models.FileCategoryPrivateReport:
			if f.PublishedAt == nil || f.PositionID == nil || !posSet[*f.PositionID] {
				continue
			}
			if f.HiddenAt != nil {
				hiddenCount++
				continue
			}
			visible = append(visible, f)
		case models.FileCategoryOrder:
			if f.PositionID == nil || !posSet[*f.PositionID] {
				continue
			}
			if f.HiddenAt != nil {
				hiddenCount++
				continue
			}
			visible = append(visible, f)
		}
	}
	return visible, hiddenCount, nil
}

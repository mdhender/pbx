package audit

import (
	"bytes"
	"encoding/csv"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type FilterQuery struct {
	Action string `query:"action"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[FilterQuery]()
	if err != nil {
		return web.Fail(err)
	}

	q := model.Query[models.AuditEvent]()
	if action := strings.TrimSpace(filters.Action); action != "" {
		q = q.WhereEq("action", action)
	}

	events, err := q.OrderByDesc("occurred_at").OrderByDesc("id").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/Audit", inertia.Props{
		"events":  events,
		"filters": filters,
	})
}

func Export(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	events, err := model.Query[models.AuditEvent]().
		OrderByDesc("occurred_at").
		OrderByDesc("id").
		Limit(5000).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"id", "occurred_at", "actor_user_id", "game_id", "action", "subject_type", "subject_id", "detail"})
	for _, ev := range events {
		actor := ""
		if ev.ActorUserID != nil {
			actor = strconv.FormatInt(*ev.ActorUserID, 10)
		}
		gameID := ""
		if ev.GameID != nil {
			gameID = strconv.FormatInt(*ev.GameID, 10)
		}
		subjType := ""
		if ev.SubjectType != nil {
			subjType = *ev.SubjectType
		}
		subjID := ""
		if ev.SubjectID != nil {
			subjID = strconv.FormatInt(*ev.SubjectID, 10)
		}
		detail := ""
		if ev.Detail != nil {
			detail = *ev.Detail
		}
		_ = w.Write([]string{
			strconv.FormatInt(ev.ID, 10),
			ev.OccurredAt.UTC().Format(time.RFC3339),
			actor,
			gameID,
			ev.Action,
			subjType,
			subjID,
			detail,
		})
	}
	w.Flush()

	return web.Text(buf.String()).
		WithHeader("Content-Type", "text/csv; charset=utf-8").
		WithHeader("Content-Disposition", `attachment; filename="audit-events.csv"`)
}

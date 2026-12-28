package players

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type PositionRow struct {
	ID           int64   `json:"id"`
	Identifier   string  `json:"identifier"`
	DisplayName  *string `json:"display_name"`
	Status       string  `json:"status"`
	MembershipID *int64  `json:"membership_id"`
	HolderName   string  `json:"holder_name"`
	HolderEmail  string  `json:"holder_email"`
}

type PlayerRow struct {
	ID        int64    `json:"id"`
	UserID    int64    `json:"user_id"`
	Name      string   `json:"name"`
	Email     string   `json:"email"`
	Status    string   `json:"status"`
	Suspended bool     `json:"suspended"`
	Positions []string `json:"positions"`
}

type GameInvitationRow struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PositionID   *int64    `json:"position_id"`
	PositionName string    `json:"position_name"`
	Status       string    `json:"status"`
	Pending      bool      `json:"pending"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func Index(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	positions, err := model.Query[models.Position]().
		WhereEq("game_instance_id", instance.ID).
		OrderBy("status").
		OrderBy("identifier").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	memberships, err := model.Query[models.Membership]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("role", models.MembershipRolePlayer).
		With("user").
		OrderBy("status").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	currentAssignments, err := model.Query[models.PositionAssignment]().
		WhereEq("game_instance_id", instance.ID).
		WhereNull("ended_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	memberByID := make(map[int64]models.Membership, len(memberships))
	for _, m := range memberships {
		memberByID[m.ID] = m
	}

	posByID := make(map[int64]models.Position, len(positions))
	for _, p := range positions {
		posByID[p.ID] = p
	}

	assignmentByPos := make(map[int64]models.PositionAssignment, len(currentAssignments))
	positionsByMember := make(map[int64][]string)
	for _, a := range currentAssignments {
		assignmentByPos[a.PositionID] = a
		if p, ok := posByID[a.PositionID]; ok {
			positionsByMember[a.MembershipID] = append(positionsByMember[a.MembershipID], p.Label())
		}
	}

	posRows := make([]PositionRow, 0, len(positions))
	for _, p := range positions {
		row := PositionRow{
			ID:          p.ID,
			Identifier:  p.Identifier,
			DisplayName: p.DisplayName,
			Status:      p.Status,
		}
		if a, ok := assignmentByPos[p.ID]; ok {
			mid := a.MembershipID
			row.MembershipID = &mid
			if m, ok := memberByID[mid]; ok && m.User != nil {
				row.HolderName = m.User.Name
				row.HolderEmail = m.User.Email
			}
		}
		posRows = append(posRows, row)
	}

	playerRows := make([]PlayerRow, 0, len(memberships))
	for _, m := range memberships {
		row := PlayerRow{
			ID:        m.ID,
			UserID:    m.UserID,
			Status:    m.Status,
			Positions: positionsByMember[m.ID],
		}
		if row.Positions == nil {
			row.Positions = []string{}
		}
		if m.User != nil {
			row.Name = m.User.Name
			row.Email = m.User.Email
			row.Suspended = m.User.Suspended()
		}
		playerRows = append(playerRows, row)
	}

	invs, err := model.Query[models.Invitation]().
		WhereEq("game_instance_id", instance.ID).
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	invRows := make([]GameInvitationRow, 0, len(invs))
	for _, inv := range invs {
		posLabel := "—"
		if inv.PositionID != nil {
			if p, ok := posByID[*inv.PositionID]; ok {
				posLabel = p.Label()
			}
		}
		invRows = append(invRows, GameInvitationRow{
			ID:           inv.ID,
			Email:        inv.Email,
			PositionID:   inv.PositionID,
			PositionName: posLabel,
			Status:       inv.Status(now),
			Pending:      inv.Pending(now),
			ExpiresAt:    inv.ExpiresAt,
		})
	}

	return inertia.Render("gm/Players", inertia.Props{
		"game":        instance,
		"positions":   posRows,
		"players":     playerRows,
		"invitations": invRows,
	})
}

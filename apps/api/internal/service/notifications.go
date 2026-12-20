package service

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"time"

	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/domain"
)

type Notification struct {
	Kind        string    `json:"kind"`
	ID          int64     `json:"id"`
	FormID      int64     `json:"form_id,omitempty"`
	Title       string    `json:"title"`
	SubmittedAt time.Time `json:"submitted_at"`
}

func RecentNotifications(ctx context.Context, db *sql.DB, user domain.User) ([]Notification, error) {
	if !HasValidAuthorizationState(user) {
		return nil, errors.New("invalid notification scope")
	}
	var scope string
	var args []any
	if user.Role == domain.RoleKepala {
		scope = " AND a.division_id=?"
		args = append(args, *user.DivisionID)
	}
	rows, err := db.QueryContext(ctx, `SELECT a.id,a.submitted_at FROM aspirations a WHERE 1=1`+scope+` ORDER BY a.submitted_at DESC,a.id DESC LIMIT 50`, args...)
	if err != nil {
		return nil, err
	}
	items := make([]Notification, 0, 100)
	for rows.Next() {
		var item Notification
		if err = rows.Scan(&item.ID, &item.SubmittedAt); err != nil {
			rows.Close()
			return nil, err
		}
		item.Kind, item.Title = "aspiration", "Aspirasi baru masuk"
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	scope = ""
	args = nil
	if user.Role == domain.RoleKepala {
		scope = " AND f.division_id=?"
		args = append(args, *user.DivisionID)
	}
	rows, err = db.QueryContext(ctx, `SELECT s.id,f.id,f.title,s.submitted_at FROM registration_submissions s JOIN registration_forms f ON f.id=s.registration_form_id WHERE f.deleted_at IS NULL`+scope+` ORDER BY s.submitted_at DESC,s.id DESC LIMIT 50`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var item Notification
		if err = rows.Scan(&item.ID, &item.FormID, &item.Title, &item.SubmittedAt); err != nil {
			return nil, err
		}
		item.Kind = "registration"
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(items, func(i, j int) bool { return items[i].SubmittedAt.After(items[j].SubmittedAt) })
	if len(items) > 50 {
		items = items[:50]
	}
	return items, nil
}

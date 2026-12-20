package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/config"
	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/database"
	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/database/migrate"
	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/domain"
	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func TestNotificationsDatabaseIntegration(t *testing.T) {
	_, source, _, _ := runtime.Caller(0)
	_ = godotenv.Load(filepath.Join(filepath.Dir(source), "..", "..", "..", "..", ".env"))
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("dedicated test database not configured")
	}
	parsed, err := mysql.ParseDSN(dsn)
	if err != nil || !strings.HasSuffix(strings.ToLower(parsed.DBName), "_test") {
		t.Fatal("requires a dedicated _test database")
	}
	ctx := context.Background()
	db, err := database.OpenWithSettings(ctx, config.DatabaseSettings{URL: dsn, MaxOpenConns: 4, MaxIdleConns: 2, ConnMaxLifetime: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := migrate.Up(ctx, db); err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("notification-test-%d", time.Now().UnixNano())
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	insert := func(query string, args ...any) int64 {
		t.Helper()
		res, err := tx.ExecContext(ctx, query, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	period := insert(`INSERT INTO periods(name,start_date,end_date,status) VALUES(?, '2026-01-01','2026-12-31','ARCHIVED')`, name)
	a := insert(`INSERT INTO divisions(period_id,name,status) VALUES(?, 'A', 'ACTIVE')`, period)
	b := insert(`INSERT INTO divisions(period_id,name,status) VALUES(?, 'B', 'ACTIVE')`, period)
	admin := insert(`INSERT INTO users(name,email,password_hash,role,status) VALUES('Test',?,'hash','SUPER_ADMIN','ACTIVE')`, name+"@example.test")
	aspA := insert(`INSERT INTO aspirations(division_id,subject,message,is_anonymous,status,submitted_at) VALUES(?, 'PRIVATE-A', 'secret', TRUE, 'PENDING',UTC_TIMESTAMP(6))`, a)
	aspB := insert(`INSERT INTO aspirations(division_id,subject,message,is_anonymous,status,submitted_at) VALUES(?, 'PRIVATE-B', 'secret', TRUE, 'PENDING',UTC_TIMESTAMP(6))`, b)
	formA := insert(`INSERT INTO registration_forms(period_id,division_id,created_by,title,slug,open_at,close_at,status) VALUES(?,?,?,?,?,UTC_TIMESTAMP(6),DATE_ADD(UTC_TIMESTAMP(6),INTERVAL 1 DAY),'OPEN')`, period, a, admin, "Form A", name+"-a")
	formB := insert(`INSERT INTO registration_forms(period_id,division_id,created_by,title,slug,open_at,close_at,status) VALUES(?,?,?,?,?,UTC_TIMESTAMP(6),DATE_ADD(UTC_TIMESTAMP(6),INTERVAL 1 DAY),'OPEN')`, period, b, admin, "Form B", name+"-b")
	subA := insert(`INSERT INTO registration_submissions(registration_form_id,full_name,nim,normalized_nim,email,phone) VALUES(?,'PRIVATE-NAME','1','1','private@example.test','1')`, formA)
	subB := insert(`INSERT INTO registration_submissions(registration_form_id,full_name,nim,normalized_nim,email,phone) VALUES(?,'PRIVATE-NAME','2','2','private@example.test','1')`, formB)
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, q := range []struct {
			query string
			args  []any
		}{
			{`DELETE FROM registration_submissions WHERE id IN (?,?)`, []any{subA, subB}}, {`DELETE FROM registration_forms WHERE id IN (?,?)`, []any{formA, formB}}, {`DELETE FROM aspirations WHERE id IN (?,?)`, []any{aspA, aspB}}, {`DELETE FROM users WHERE id=?`, []any{admin}}, {`DELETE FROM divisions WHERE id IN (?,?)`, []any{a, b}}, {`DELETE FROM periods WHERE id=?`, []any{period}},
		} {
			if _, err := db.ExecContext(context.Background(), q.query, q.args...); err != nil && err != sql.ErrConnDone {
				t.Errorf("clean test fixture: %v", err)
			}
		}
	})
	for _, tc := range []struct {
		user                               domain.User
		wantAsp, denyAsp, wantSub, denySub int64
	}{
		{domain.User{Role: domain.RoleKepala, Status: domain.StatusActive, DivisionID: &a}, aspA, aspB, subA, subB},
		{domain.User{Role: domain.RoleKepala, Status: domain.StatusActive, DivisionID: &b}, aspB, aspA, subB, subA},
	} {
		items, err := RecentNotifications(ctx, db, tc.user)
		if err != nil {
			t.Fatal(err)
		}
		var seenAsp, seenSub bool
		for _, item := range items {
			if item.Kind == "aspiration" && item.ID == tc.wantAsp {
				seenAsp = true
			}
			if item.Kind == "registration" && item.ID == tc.wantSub {
				seenSub = true
			}
			if (item.Kind == "aspiration" && item.ID == tc.denyAsp) || (item.Kind == "registration" && item.ID == tc.denySub) {
				t.Fatal("cross-division notification leak")
			}
		}
		if !seenAsp || !seenSub {
			t.Fatal("authorized notifications missing")
		}
		encoded, _ := json.Marshal(items)
		if strings.Contains(string(encoded), "PRIVATE-") || strings.Contains(string(encoded), "private@example.test") {
			t.Fatal("notification payload includes private details")
		}
	}
}

package service

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/domain"
)

var ErrDashboardForbidden = errors.New("dashboard access forbidden")

type DashboardSummary struct {
	GeneratedAt   time.Time             `json:"generated_at"`
	Scope         DashboardScope        `json:"scope"`
	ActivePeriod  *DashboardPeriod      `json:"active_period"`
	Articles      DashboardArticleStats `json:"articles"`
	Registrations DashboardRegStats     `json:"registrations"`
	Aspirations   DashboardAspStats     `json:"aspirations"`
	Documents     DashboardCount        `json:"documents"`
	Announcements DashboardCount        `json:"announcements"`
}

type DashboardScope struct {
	Type     string           `json:"type"`
	Division *domain.Division `json:"division"`
}
type DashboardPeriod struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}
type DashboardCount struct {
	Total int64 `json:"total"`
}
type DashboardArticleStats struct {
	Total     int64 `json:"total"`
	Published int64 `json:"published"`
	Draft     int64 `json:"draft"`
}
type DashboardRegStats struct {
	ActiveForms           int64 `json:"active_forms"`
	ActiveFormSubmissions int64 `json:"active_form_submissions"`
}
type DashboardAspStats struct {
	Total    int64 `json:"total"`
	Pending  int64 `json:"pending"`
	Read     int64 `json:"read"`
	Resolved int64 `json:"resolved"`
}

type DashboardService struct{ db *sql.DB }

func NewDashboardService(db *sql.DB) *DashboardService { return &DashboardService{db: db} }

// Summary returns bounded aggregate counts. Role-derived scope is never accepted from request input.
func (s *DashboardService) Summary(ctx context.Context, user domain.User) (DashboardSummary, error) {
	var result DashboardSummary
	if user.Status != domain.StatusActive {
		return result, ErrDashboardForbidden
	}
	whereArticles, whereForms, whereAspirations, whereDocuments := "", "", "", ""
	switch user.Role {
	case domain.RoleSuperAdmin, domain.RoleBPH:
		if user.DivisionID != nil {
			return result, ErrDashboardForbidden
		}
		result.Scope = DashboardScope{Type: "organization"}
	case domain.RoleKepala:
		if user.DivisionID == nil || *user.DivisionID < 1 {
			return result, ErrDashboardForbidden
		}
		var division domain.Division
		if err := s.db.QueryRowContext(ctx, `SELECT id,name FROM divisions WHERE id=?`, *user.DivisionID).Scan(&division.ID, &division.Name); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return result, ErrDashboardForbidden
			}
			return result, fmt.Errorf("load dashboard division: %w", err)
		}
		whereArticles, whereForms, whereAspirations, whereDocuments = " AND division_id=?", " AND f.division_id=?", " AND division_id=?", " AND division_id=?"
		result.Scope = DashboardScope{Type: "division", Division: &division}
	default:
		return result, ErrDashboardForbidden
	}

	// Scalar subqueries avoid join multiplication while keeping this to one aggregate round trip.
	query := `SELECT UTC_TIMESTAMP(6),
	 (SELECT id FROM periods WHERE status='ACTIVE' LIMIT 1),
	 (SELECT name FROM periods WHERE status='ACTIVE' LIMIT 1),
	 (SELECT start_date FROM periods WHERE status='ACTIVE' LIMIT 1),
	 (SELECT end_date FROM periods WHERE status='ACTIVE' LIMIT 1),
	 (SELECT COUNT(*) FROM articles WHERE deleted_at IS NULL` + whereArticles + `),
	 (SELECT COUNT(*) FROM articles WHERE deleted_at IS NULL AND status='PUBLISHED'` + whereArticles + `),
	 (SELECT COUNT(*) FROM articles WHERE deleted_at IS NULL AND status='DRAFT'` + whereArticles + `),
	 (SELECT COUNT(*) FROM registration_forms f WHERE f.deleted_at IS NULL AND f.status='OPEN' AND UTC_TIMESTAMP(6)>=f.open_at AND UTC_TIMESTAMP(6)<=f.close_at` + whereForms + `),
	 (SELECT COUNT(*) FROM registration_submissions rs INNER JOIN registration_forms f ON f.id=rs.registration_form_id WHERE f.deleted_at IS NULL AND f.status='OPEN' AND UTC_TIMESTAMP(6)>=f.open_at AND UTC_TIMESTAMP(6)<=f.close_at` + whereForms + `),
	 (SELECT COUNT(*) FROM aspirations WHERE 1=1` + whereAspirations + `),
	 (SELECT COUNT(*) FROM aspirations WHERE status='PENDING'` + whereAspirations + `),
	 (SELECT COUNT(*) FROM aspirations WHERE status='READ'` + whereAspirations + `),
	 (SELECT COUNT(*) FROM aspirations WHERE status='RESOLVED'` + whereAspirations + `),
	 (SELECT COUNT(*) FROM documents WHERE delete_pending=FALSE` + whereDocuments + `),
	 (SELECT COUNT(*) FROM announcements WHERE is_active=TRUE AND deleted_at IS NULL AND start_at<=UTC_TIMESTAMP(6) AND (end_at IS NULL OR end_at>=UTC_TIMESTAMP(6)))`
	// Every scoped subquery receives the division ID; the submission aggregate scopes on f.division_id.
	queryArgs := make([]any, 0, 10)
	if user.Role == domain.RoleKepala {
		for range 10 {
			queryArgs = append(queryArgs, *user.DivisionID)
		}
	}
	var generated time.Time
	var periodID, totalArticles, published, drafts, activeForms, submissions, aspirationTotal, pending, read, resolved, documents, announcements sql.NullInt64
	var periodName sql.NullString
	var startDate, endDate sql.NullTime
	err := s.db.QueryRowContext(ctx, query, queryArgs...).Scan(&generated, &periodID, &periodName, &startDate, &endDate,
		&totalArticles, &published, &drafts, &activeForms, &submissions, &aspirationTotal, &pending, &read, &resolved, &documents, &announcements)
	if err != nil {
		return result, fmt.Errorf("aggregate dashboard summary: %w", err)
	}
	result.GeneratedAt = generated.UTC()
	result.Articles = DashboardArticleStats{Total: totalArticles.Int64, Published: published.Int64, Draft: drafts.Int64}
	result.Registrations = DashboardRegStats{ActiveForms: activeForms.Int64, ActiveFormSubmissions: submissions.Int64}
	result.Aspirations = DashboardAspStats{Total: aspirationTotal.Int64, Pending: pending.Int64, Read: read.Int64, Resolved: resolved.Int64}
	result.Documents = DashboardCount{Total: documents.Int64}
	result.Announcements = DashboardCount{Total: announcements.Int64}
	if periodID.Valid {
		result.ActivePeriod = &DashboardPeriod{ID: periodID.Int64, Name: periodName.String, StartDate: startDate.Time, EndDate: endDate.Time}
	}
	return result, nil
}

type DashboardAnalytics struct {
	Days         int                      `json:"days"`
	StartDate    string                   `json:"start_date"`
	EndDate      string                   `json:"end_date"`
	Totals       DashboardAnalyticsTotals `json:"totals"`
	Series       []DashboardDailyPoint    `json:"series"`
	TopPages     []DashboardTopPage       `json:"top_pages"`
	SecurityNote bool                     `json:"security_visible"`
}

type DashboardAnalyticsTotals struct {
	PageViews      int64 `json:"page_views"`
	UniqueVisitors int64 `json:"unique_visitors"`
	Aspirations    int64 `json:"aspirations"`
	Registrations  int64 `json:"registrations"`
	SecurityEvents int64 `json:"security_events"`
}

type DashboardDailyPoint struct {
	Date           string `json:"date"`
	PageViews      int64  `json:"page_views"`
	UniqueVisitors int64  `json:"unique_visitors"`
	Aspirations    int64  `json:"aspirations"`
	Registrations  int64  `json:"registrations"`
	SecurityEvents int64  `json:"security_events"`
}

type DashboardTopPage struct {
	PathGroup string `json:"path_group"`
	Views     int64  `json:"views"`
}

func ClassifyPathGroup(rawPath string) string {
	path := strings.TrimSpace(strings.ToLower(rawPath))
	if q := strings.IndexByte(path, '?'); q >= 0 {
		path = path[:q]
	}
	if h := strings.IndexByte(path, '#'); h >= 0 {
		path = path[:h]
	}
	path = strings.TrimSuffix(path, "/")
	switch {
	case path == "" || path == "/":
		return "home"
	case strings.HasPrefix(path, "/berita"):
		return "berita"
	case strings.HasPrefix(path, "/pendaftaran"):
		return "pendaftaran"
	case strings.HasPrefix(path, "/aspirasi"):
		return "aspirasi"
	case strings.HasPrefix(path, "/organisasi") || strings.HasPrefix(path, "/struktur") || strings.HasPrefix(path, "/tentang") || strings.HasPrefix(path, "/pengurus"):
		return "organisasi"
	default:
		return "lainnya"
	}
}

func (s *DashboardService) RecordPublicPageView(ctx context.Context, rawPath, ipAddress, userAgent string) error {
	now := time.Now().UTC()
	dateStr := now.Format("2006-01-02")
	group := ClassifyPathGroup(rawPath)
	hashInput := dateStr + "|" + strings.TrimSpace(ipAddress) + "|" + strings.TrimSpace(userAgent)
	digest := sha256.Sum256([]byte(hashInput))
	visitorHash := hex.EncodeToString(digest[:])

	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO daily_page_views (view_date, path_group, views) VALUES (?, ?, 1) ON DUPLICATE KEY UPDATE views = views + 1`,
		dateStr, group,
	); err != nil {
		return fmt.Errorf("record daily page view: %w", err)
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT IGNORE INTO daily_unique_visitors (view_date, visitor_hash) VALUES (?, ?)`,
		dateStr, visitorHash,
	); err != nil {
		return fmt.Errorf("record daily unique visitor: %w", err)
	}
	return nil
}

func (s *DashboardService) Analytics(ctx context.Context, user domain.User, days int) (DashboardAnalytics, error) {
	if user.Status != domain.StatusActive {
		return DashboardAnalytics{}, ErrDashboardForbidden
	}
	isKepala := false
	switch user.Role {
	case domain.RoleSuperAdmin, domain.RoleBPH:
		if user.DivisionID != nil {
			return DashboardAnalytics{}, ErrDashboardForbidden
		}
	case domain.RoleKepala:
		if user.DivisionID == nil || *user.DivisionID < 1 {
			return DashboardAnalytics{}, ErrDashboardForbidden
		}
		isKepala = true
	default:
		return DashboardAnalytics{}, ErrDashboardForbidden
	}

	switch days {
	case 7, 14, 30:
	default:
		days = 14
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)
	startDay := today.AddDate(0, 0, -(days - 1))
	startStr := startDay.Format("2006-01-02")
	endStr := today.Format("2006-01-02")
	startTS := startDay

	series := make([]DashboardDailyPoint, days)
	indexByDate := make(map[string]int, days)
	for i := range days {
		d := startDay.AddDate(0, 0, i).Format("2006-01-02")
		series[i] = DashboardDailyPoint{Date: d}
		indexByDate[d] = i
	}
	result := DashboardAnalytics{
		Days:         days,
		StartDate:    startStr,
		EndDate:      endStr,
		Series:       series,
		TopPages:     []DashboardTopPage{},
		SecurityNote: user.Role == domain.RoleSuperAdmin || user.Role == domain.RoleBPH,
	}

	// Daily page views
	pvRows, err := s.db.QueryContext(ctx, `SELECT DATE_FORMAT(view_date, '%Y-%m-%d'), SUM(views) FROM daily_page_views WHERE view_date >= ? AND view_date <= ? GROUP BY view_date`, startStr, endStr)
	if err != nil {
		return result, fmt.Errorf("query daily page views: %w", err)
	}
	defer pvRows.Close()
	for pvRows.Next() {
		var d string
		var views int64
		if err := pvRows.Scan(&d, &views); err != nil {
			return result, fmt.Errorf("scan daily page views: %w", err)
		}
		if idx, ok := indexByDate[d]; ok {
			result.Series[idx].PageViews = views
			result.Totals.PageViews += views
		}
	}

	// Daily unique visitors
	uvRows, err := s.db.QueryContext(ctx, `SELECT DATE_FORMAT(view_date, '%Y-%m-%d'), COUNT(*) FROM daily_unique_visitors WHERE view_date >= ? AND view_date <= ? GROUP BY view_date`, startStr, endStr)
	if err != nil {
		return result, fmt.Errorf("query daily unique visitors: %w", err)
	}
	defer uvRows.Close()
	for uvRows.Next() {
		var d string
		var count int64
		if err := uvRows.Scan(&d, &count); err != nil {
			return result, fmt.Errorf("scan daily unique visitors: %w", err)
		}
		if idx, ok := indexByDate[d]; ok {
			result.Series[idx].UniqueVisitors = count
			result.Totals.UniqueVisitors += count
		}
	}

	// Top pages
	tpRows, err := s.db.QueryContext(ctx, `SELECT path_group, SUM(views) AS total_views FROM daily_page_views WHERE view_date >= ? AND view_date <= ? GROUP BY path_group ORDER BY total_views DESC LIMIT 6`, startStr, endStr)
	if err != nil {
		return result, fmt.Errorf("query top pages: %w", err)
	}
	defer tpRows.Close()
	for tpRows.Next() {
		var tp DashboardTopPage
		if err := tpRows.Scan(&tp.PathGroup, &tp.Views); err != nil {
			return result, fmt.Errorf("scan top pages: %w", err)
		}
		result.TopPages = append(result.TopPages, tp)
	}

	// Daily aspirations
	aspQuery := `SELECT DATE_FORMAT(created_at, '%Y-%m-%d'), COUNT(*) FROM aspirations WHERE created_at >= ?`
	aspArgs := []any{startTS}
	if isKepala {
		aspQuery += ` AND division_id = ?`
		aspArgs = append(aspArgs, *user.DivisionID)
	}
	aspQuery += ` GROUP BY DATE_FORMAT(created_at, '%Y-%m-%d')`
	aspRows, err := s.db.QueryContext(ctx, aspQuery, aspArgs...)
	if err != nil {
		return result, fmt.Errorf("query daily aspirations: %w", err)
	}
	defer aspRows.Close()
	for aspRows.Next() {
		var d string
		var count int64
		if err := aspRows.Scan(&d, &count); err != nil {
			return result, fmt.Errorf("scan daily aspirations: %w", err)
		}
		if idx, ok := indexByDate[d]; ok {
			result.Series[idx].Aspirations = count
			result.Totals.Aspirations += count
		}
	}

	// Daily registration submissions
	regQuery := `SELECT DATE_FORMAT(rs.created_at, '%Y-%m-%d'), COUNT(*) FROM registration_submissions rs INNER JOIN registration_forms f ON f.id = rs.registration_form_id WHERE rs.created_at >= ?`
	regArgs := []any{startTS}
	if isKepala {
		regQuery += ` AND f.division_id = ?`
		regArgs = append(regArgs, *user.DivisionID)
	}
	regQuery += ` GROUP BY DATE_FORMAT(rs.created_at, '%Y-%m-%d')`
	regRows, err := s.db.QueryContext(ctx, regQuery, regArgs...)
	if err != nil {
		return result, fmt.Errorf("query daily registrations: %w", err)
	}
	defer regRows.Close()
	for regRows.Next() {
		var d string
		var count int64
		if err := regRows.Scan(&d, &count); err != nil {
			return result, fmt.Errorf("scan daily registrations: %w", err)
		}
		if idx, ok := indexByDate[d]; ok {
			result.Series[idx].Registrations = count
			result.Totals.Registrations += count
		}
	}

	// Daily security anomaly / suspension events (organization-wide roles only)
	if result.SecurityNote {
		secRows, err := s.db.QueryContext(ctx, `SELECT DATE_FORMAT(created_at, '%Y-%m-%d'), COUNT(*) FROM activity_logs WHERE created_at >= ? AND action IN ('AUTO_LOGOUT_ANOMALY', 'ACCOUNT_SUSPENDED', 'ACCOUNT_AUTO_DISABLED') GROUP BY DATE_FORMAT(created_at, '%Y-%m-%d')`, startTS)
		if err != nil {
			return result, fmt.Errorf("query daily security events: %w", err)
		}
		defer secRows.Close()
		for secRows.Next() {
			var d string
			var count int64
			if err := secRows.Scan(&d, &count); err != nil {
				return result, fmt.Errorf("scan daily security events: %w", err)
			}
			if idx, ok := indexByDate[d]; ok {
				result.Series[idx].SecurityEvents = count
				result.Totals.SecurityEvents += count
			}
		}
	}

	return result, nil
}

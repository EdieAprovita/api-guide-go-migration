package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/moderation"
	"github.com/eacm/api-guide-go-migration/internal/review"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

const reviewReportsPath = "/api/v1/admin/review-reports"

func WithReviewReports(next http.Handler, reports moderation.Repository, reviews review.Repository, users user.Repository, authService *auth.Service) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		isReport := strings.HasPrefix(r.URL.Path, "/api/v1/reviews/") && strings.HasSuffix(r.URL.Path, "/reports")
		isAdminRoute := r.URL.Path == reviewReportsPath || strings.HasPrefix(r.URL.Path, reviewReportsPath+"/")
		if !isReport && !isAdminRoute {
			next.ServeHTTP(w, r)
			return
		}
		if reports == nil || reviews == nil || users == nil || authService == nil || !authService.Enabled() {
			writeError(w, http.StatusNotImplemented, "review reports are not configured")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
		defer cancel()
		current, ok := reportIdentity(ctx, r, users, authService)
		if !ok {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if isReport {
			reportReview(w, r, ctx, current, reports, reviews)
			return
		}
		if !current.IsAdmin {
			writeError(w, http.StatusForbidden, "admin access required")
			return
		}
		remainder := strings.TrimPrefix(r.URL.Path, reviewReportsPath)
		if remainder == "" && r.Method == http.MethodGet {
			listReviewReports(w, r, ctx, reports)
			return
		}
		if r.Method == http.MethodPatch && strings.Count(strings.Trim(remainder, "/"), "/") == 0 && strings.Trim(remainder, "/") != "" {
			resolveReviewReport(w, r, ctx, current.ID, strings.Trim(remainder, "/"), reports)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodPatch {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		writeError(w, http.StatusNotFound, "review report route not found")
	})
}

func reportIdentity(ctx context.Context, r *http.Request, users user.Repository, authService *auth.Service) (user.User, bool) {
	claims, err := authService.VerifyAccess(ctx, requestToken(r))
	if err != nil {
		return user.User{}, false
	}
	current, err := users.FindByID(ctx, claims.UserID)
	if err != nil || current.IsDeleted || !current.IsActive {
		return user.User{}, false
	}
	return current, true
}

func reportReview(w http.ResponseWriter, r *http.Request, ctx context.Context, current user.User, reports moderation.Repository, reviews review.Repository) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	reviewID, err := objectid.ObjectIDFromHex(strings.Trim(strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/reviews/"), "/reports"), "/"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid review id")
		return
	}
	if _, err := reviews.FindByID(ctx, reviewID.Hex()); err != nil {
		if errors.Is(err, review.ErrNotFound) {
			writeError(w, http.StatusNotFound, "review not found")
		} else {
			writeError(w, http.StatusInternalServerError, "unable to validate review")
		}
		return
	}
	var input struct {
		Reason  string `json:"reason"`
		Details string `json:"details"`
	}
	if err := decodeJSONBody(w, r, &input, 2048); err != nil || !validReportReason(input.Reason) || len([]rune(input.Details)) > 1000 {
		writeError(w, http.StatusBadRequest, "invalid review report")
		return
	}
	item, err := reports.Create(ctx, moderation.Report{ReviewID: reviewID, ReporterID: current.ID, Reason: input.Reason, Details: strings.TrimSpace(input.Details)})
	if errors.Is(err, moderation.ErrDuplicate) {
		writeError(w, http.StatusConflict, "review already reported")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "unable to report review")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "data": item})
}

func validReportReason(reason string) bool {
	switch reason {
	case "spam", "harassment", "fake", "other":
		return true
	default:
		return false
	}
}

func listReviewReports(w http.ResponseWriter, r *http.Request, ctx context.Context, reports moderation.Repository) {
	query := r.URL.Query()
	if !validReportListQuery(query) {
		writeError(w, http.StatusBadRequest, "invalid report query")
		return
	}
	status, page, limit := query.Get("status"), 1, 20
	if status == "" {
		status = "open"
	}
	if query.Has("page") {
		page, _ = strconv.Atoi(query.Get("page"))
	}
	if query.Has("limit") {
		limit, _ = strconv.Atoi(query.Get("limit"))
	}
	items, total, err := reports.List(ctx, status, page, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "unable to fetch reports")
		return
	}
	pages := 0
	if total > 0 {
		pages = (total + limit - 1) / limit
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": items, "pagination": map[string]int{"currentPage": page, "itemsPerPage": limit, "totalItems": total, "totalPages": pages}})
}

func validReportListQuery(query url.Values) bool {
	for key, values := range query {
		if (key != "status" && key != "page" && key != "limit") || len(values) != 1 {
			return false
		}
	}
	status := query.Get("status")
	if status != "" && status != "open" && status != "resolved" && status != "dismissed" {
		return false
	}
	if value := query.Get("page"); value != "" && !validInt(value, 1, 100000) {
		return false
	}
	if value := query.Get("limit"); value != "" && !validInt(value, 1, 100) {
		return false
	}
	return true
}

func resolveReviewReport(w http.ResponseWriter, r *http.Request, ctx context.Context, adminID objectid.ObjectID, rawID string, reports moderation.Repository) {
	reportID, err := objectid.ObjectIDFromHex(rawID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid report id")
		return
	}
	var input struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := decodeJSONBody(w, r, &input, 2048); err != nil || (input.Status != "resolved" && input.Status != "dismissed") || len([]rune(input.Note)) > 1000 {
		writeError(w, http.StatusBadRequest, "invalid report resolution")
		return
	}
	item, err := reports.Resolve(ctx, reportID, moderation.Resolution{Status: input.Status, AdminID: adminID, Note: strings.TrimSpace(input.Note), At: time.Now().UTC()})
	if errors.Is(err, moderation.ErrNotFound) {
		writeError(w, http.StatusNotFound, "report not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "unable to resolve report")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": item})
}

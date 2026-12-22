package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/auth"
)

type cacheMonitorRequest struct {
	Interval float64 `json:"interval"`
}

func (h *Handler) cacheHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if h.cacheAdmin == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"success": true, "data": map[string]any{"status": "unhealthy", "error": "cache is not configured"}})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	stats, err := h.cacheAdmin.Stats(ctx)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"success": true, "data": map[string]any{"status": "unhealthy", "error": "cache unavailable"}})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": map[string]any{
		"status":        cacheStatus(stats),
		"hitRatio":      stats.HitRatio,
		"totalRequests": stats.TotalRequests,
		"cacheSize":     stats.CacheSize,
		"memoryUsage":   stats.MemoryUsage,
		"uptime":        stats.Uptime,
	}})
}

func (h *Handler) cacheAdminRoute(w http.ResponseWriter, r *http.Request) {
	if h.cacheAdmin == nil {
		writeError(w, http.StatusNotImplemented, "cache administration is not configured")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	if status := h.userAdminStatus(ctx, r); status != 0 {
		if status == http.StatusUnauthorized {
			writeError(w, status, "Not authorized to access this route")
		} else {
			writeError(w, status, "Admin access required")
		}
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/cache/")
	switch {
	case r.Method == http.MethodGet && path == "stats":
		h.cacheStats(w, ctx)
	case r.Method == http.MethodDelete && path == "flush":
		h.cacheFlush(w, ctx)
	case r.Method == http.MethodDelete && strings.HasPrefix(path, "invalidate/"):
		h.cacheInvalidatePattern(w, ctx, strings.TrimPrefix(path, "invalidate/"))
	case r.Method == http.MethodDelete && strings.HasPrefix(path, "invalidate-tag/"):
		h.cacheInvalidateTag(w, ctx, strings.TrimPrefix(path, "invalidate-tag/"))
	case r.Method == http.MethodPost && strings.HasPrefix(path, "monitor/"):
		h.cacheMonitor(w, r, strings.TrimPrefix(path, "monitor/"))
	default:
		writeError(w, http.StatusNotFound, "cache route not found")
	}
}

func (h *Handler) cacheStats(w http.ResponseWriter, ctx context.Context) {
	stats, err := h.cacheAdmin.Stats(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to get cache statistics")
		return
	}
	hitRate := stats.HitRatio / 100
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": map[string]any{
		"stats": stats,
		"performance": map[string]any{
			"averageResponseTime": stats.Uptime,
			"hitRate":             hitRate,
			"missRate":            1 - hitRate,
			"efficiency":          stats.HitRatio,
		},
		"timestamp": time.Now().UTC().Format(time.RFC3339Nano),
	}})
}

func (h *Handler) cacheFlush(w http.ResponseWriter, ctx context.Context) {
	if err := h.cacheAdmin.Flush(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to flush cache")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Cache flushed successfully"})
}

func (h *Handler) cacheInvalidatePattern(w http.ResponseWriter, ctx context.Context, pattern string) {
	if pattern == "" {
		writeError(w, http.StatusBadRequest, "Pattern parameter required")
		return
	}
	if _, err := h.cacheAdmin.DeleteByPattern(ctx, pattern, 100); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed invalidate cache pattern")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Cache pattern '" + pattern + "' invalidated successfully"})
}

func (h *Handler) cacheInvalidateTag(w http.ResponseWriter, ctx context.Context, tag string) {
	if tag == "" {
		writeError(w, http.StatusBadRequest, "Tag parameter required")
		return
	}
	if _, err := h.cacheAdmin.DeleteByTag(ctx, tag, 100); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed invalidate cache tag")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Cache tag '" + tag + "' invalidated successfully"})
}

func (h *Handler) cacheMonitor(w http.ResponseWriter, r *http.Request, action string) {
	var input cacheMonitorRequest
	if r.Body != nil {
		err := json.NewDecoder(r.Body).Decode(&input)
		if err != nil && err != io.EOF {
			writeError(w, http.StatusBadRequest, "invalid monitor request")
			return
		}
	}
	if input.Interval == 0 {
		input.Interval = 5
	}
	if input.Interval < 0.01 || input.Interval > 1440 {
		writeError(w, http.StatusBadRequest, "interval must be between 0.01 and 1440 minutes")
		return
	}
	switch action {
	case "start":
		h.startCacheMonitor(time.Duration(input.Interval * float64(time.Minute)))
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Cache monitoring started"})
	case "stop":
		h.stopCacheMonitor()
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Cache monitoring stopped"})
	default:
		writeError(w, http.StatusBadRequest, "Invalid action. Use \"start\" or \"stop\"")
	}
}

func (h *Handler) startCacheMonitor(interval time.Duration) {
	h.cacheMonitorMu.Lock()
	if h.cacheMonitorCancel != nil {
		h.cacheMonitorCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	h.cacheMonitorCancel = cancel
	h.cacheMonitoring = true
	h.cacheMonitorMu.Unlock()
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				statsCtx, statsCancel := context.WithTimeout(context.Background(), dependencyTimeout)
				_, _ = h.cacheAdmin.Stats(statsCtx)
				statsCancel()
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (h *Handler) stopCacheMonitor() {
	h.cacheMonitorMu.Lock()
	defer h.cacheMonitorMu.Unlock()
	if h.cacheMonitorCancel != nil {
		h.cacheMonitorCancel()
	}
	h.cacheMonitorCancel = nil
	h.cacheMonitoring = false
}

func cacheStatus(stats auth.CacheStats) string {
	if stats.HitRatio > 0.1 {
		return "healthy"
	}
	return "unhealthy"
}

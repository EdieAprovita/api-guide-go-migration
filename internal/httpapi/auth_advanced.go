package httpapi

import (
	"context"
	"net/http"
	"strings"
)

type refreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

func (h *Handler) refreshToken(w http.ResponseWriter, r *http.Request) {
	if h.authService == nil || !h.authService.SessionEnabled() {
		writeError(w, http.StatusNotImplemented, "advanced auth is not configured")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var input refreshRequest
	if err := decodeJSONBody(w, r, &input, 2048); err != nil || strings.TrimSpace(input.RefreshToken) == "" {
		writeError(w, http.StatusBadRequest, "Refresh token is required")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	pair, err := h.authService.RefreshTokens(ctx, input.RefreshToken)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"success": false, "message": "Invalid refresh token", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Tokens refreshed successfully", "data": pair})
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if h.authService == nil || !h.authService.SessionEnabled() {
		writeError(w, http.StatusNotImplemented, "advanced auth is not configured")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	token := requestToken(r)
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	if _, err := h.authService.VerifyAccess(ctx, token); err != nil {
		writeError(w, http.StatusUnauthorized, "Not authorized to access this route")
		return
	}
	if err := h.authService.Blacklist(ctx, token); err != nil {
		writeError(w, http.StatusInternalServerError, "Logout failed")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "jwt", Value: "", Path: "/", HttpOnly: true, Secure: secureCookiesForRequest(r) || requestIsHTTPS(r, false), SameSite: http.SameSiteLaxMode, MaxAge: -1})
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Logged out successfully"})
}

func (h *Handler) revokeAllTokens(w http.ResponseWriter, r *http.Request) {
	if h.authService == nil || !h.authService.SessionEnabled() {
		writeError(w, http.StatusNotImplemented, "advanced auth is not configured")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	token := requestToken(r)
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	claims, err := h.authService.VerifyAccess(ctx, token)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Not authorized to access this route")
		return
	}
	if err := h.authService.RevokeAllUserTokens(ctx, claims.UserID); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to revoke tokens")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "All tokens revoked successfully"})
}

func requestToken(r *http.Request) string {
	if cookie, err := r.Cookie("jwt"); err == nil && cookie.Value != "" {
		return cookie.Value
	}
	header := r.Header.Get("Authorization")
	if strings.HasPrefix(header, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	}
	return ""
}

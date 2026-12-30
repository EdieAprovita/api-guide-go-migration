package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/user"
	"golang.org/x/crypto/bcrypt"
)

type forgotPasswordRequest struct {
	Email string `json:"email"`
}
type resetPasswordRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

func (h *Handler) forgotPassword(w http.ResponseWriter, r *http.Request) {
	store, ok := h.users.(user.PasswordResetStore)
	if !ok {
		writeError(w, http.StatusNotImplemented, "password recovery is not configured")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var input forgotPasswordRequest
	if err := decodeJSONBody(w, r, &input, 512); err != nil || !emailPattern.MatchString(strings.ToLower(strings.TrimSpace(input.Email))) {
		writeError(w, http.StatusBadRequest, "Invalid email format")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	mailer, _ := r.Context().Value(resetMailerContextKey{}).(PasswordResetMailer)
	if mailer == nil {
		writeError(w, http.StatusServiceUnavailable, "password recovery email is not configured")
		return
	}
	// Keep account existence private: both existing and unknown addresses return the same response.
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to create reset token")
		return
	}
	token := hex.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))
	email := strings.ToLower(strings.TrimSpace(input.Email))
	h.resetSessionMu.RLock()
	matched, err := store.SetPasswordReset(ctx, email, hex.EncodeToString(hash[:]), time.Now().UTC().Add(30*time.Minute))
	h.resetSessionMu.RUnlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to create reset token")
		return
	}
	if matched {
		// Keep SMTP latency out of this public endpoint; never log token or recipient.
		go func() {
			mailCtx, mailCancel := context.WithTimeout(context.Background(), dependencyTimeout)
			defer mailCancel()
			if err := mailer.SendPasswordReset(mailCtx, email, token); err != nil {
				slog.Error("password recovery email delivery failed")
			}
		}()
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "If the email exists, password recovery instructions will be sent"})
}

func (h *Handler) resetPassword(w http.ResponseWriter, r *http.Request) {
	store, ok := h.users.(user.PasswordResetStore)
	if !ok {
		writeError(w, http.StatusNotImplemented, "password recovery is not configured")
		return
	}
	if r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var input resetPasswordRequest
	if err := decodeJSONBody(w, r, &input, 1024); err != nil || len([]rune(input.Token)) < 16 || !validPassword(input.Password) {
		writeError(w, http.StatusBadRequest, "Invalid reset request")
		return
	}
	hash := sha256.Sum256([]byte(input.Token))
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	item, err := store.FindByResetToken(ctx, hex.EncodeToString(hash[:]))
	if errors.Is(err, user.ErrNotFound) {
		writeError(w, http.StatusBadRequest, "Invalid or expired token")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to validate reset token")
		return
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to reset password")
		return
	}
	h.resetSessionMu.Lock()
	defer h.resetSessionMu.Unlock()
	item, err = store.FindByResetToken(ctx, hex.EncodeToString(hash[:]))
	if errors.Is(err, user.ErrNotFound) {
		writeError(w, http.StatusBadRequest, "Invalid or expired token")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to validate reset token")
		return
	}
	if h.authService != nil && h.authService.SessionEnabled() {
		if err := h.authService.RevokeAllUserTokens(ctx, item.ID.Hex()); err != nil {
			writeError(w, http.StatusServiceUnavailable, "Unable to revoke existing sessions; password was not changed")
			return
		}
	}
	userID, consumed, err := store.ConsumePasswordReset(ctx, hex.EncodeToString(hash[:]), string(passwordHash))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to reset password")
		return
	}
	if !consumed {
		writeError(w, http.StatusBadRequest, "Invalid or expired token")
		return
	}
	if userID != item.ID.Hex() {
		writeError(w, http.StatusInternalServerError, "Password reset user changed unexpectedly")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Password reset successfully"})
}

func validPassword(value string) bool {
	if len([]byte(value)) < 8 || len([]byte(value)) > 128 {
		return false
	}
	for _, check := range []string{"abcdefghijklmnopqrstuvwxyz", "ABCDEFGHIJKLMNOPQRSTUVWXYZ", "0123456789", "@$!%*?&"} {
		found := false
		for _, r := range check {
			if strings.ContainsRune(value, r) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return !strings.ContainsAny(value, "\n\r")
}

func (h *Handler) logoutUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "jwt", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: secureCookiesForRequest(r) || requestIsHTTPS(r, false), SameSite: http.SameSiteLaxMode})
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "User logged out successfully"})
}

func (h *Handler) userCollection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	admins, ok := h.users.(user.AdminRepository)
	if !ok {
		writeError(w, http.StatusNotImplemented, "user administration is not configured")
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
	items, err := admins.List(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable fetch users")
		return
	}
	result := make([]user.User, 0, len(items))
	for _, item := range items {
		result = append(result, item.Public())
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) userAdminByID(w http.ResponseWriter, r *http.Request) {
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
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/users/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	if r.Method == http.MethodGet {
		item, err := h.users.FindByID(ctx, id)
		if errors.Is(err, user.ErrNotFound) {
			writeError(w, http.StatusNotFound, "User not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Unable fetch user")
			return
		}
		writeJSON(w, http.StatusOK, item.Public())
		return
	}
	if r.Method == http.MethodDelete {
		admins, ok := h.users.(user.AdminRepository)
		if !ok {
			writeError(w, http.StatusNotImplemented, "user administration is not configured")
			return
		}
		if err := admins.Delete(ctx, id); err != nil {
			if errors.Is(err, user.ErrNotFound) {
				writeError(w, http.StatusNotFound, "User not found")
				return
			}
			if errors.Is(err, user.ErrConflict) {
				writeError(w, http.StatusConflict, "User is referenced by other records")
				return
			}
			writeError(w, http.StatusInternalServerError, "Unable delete user")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "User deleted successfully"})
		return
	}
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}

func (h *Handler) userAdminStatus(ctx context.Context, r *http.Request) int {
	if h.authService == nil || !h.authService.Enabled() || h.users == nil || requestToken(r) == "" {
		return http.StatusUnauthorized
	}
	claims, err := h.authService.VerifyAccess(ctx, requestToken(r))
	if err != nil {
		return http.StatusUnauthorized
	}
	current, err := h.users.FindByID(ctx, claims.UserID)
	if err != nil || current.IsDeleted || !current.IsActive {
		return http.StatusUnauthorized
	}
	if !current.IsAdmin && claims.Role != "admin" {
		return http.StatusForbidden
	}
	return 0
}

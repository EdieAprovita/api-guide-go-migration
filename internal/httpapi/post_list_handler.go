package httpapi

import (
	"context"
	"net/http"

	"github.com/eacm/api-guide-go-migration/internal/post"
)

func (h *Handler) postCollection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	lister, ok := h.posts.(post.Lister)
	if !ok {
		writeError(w, http.StatusNotImplemented, "post listing is not configured")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	items, err := lister.List(ctx)
	if err != nil {
		writeError(w, http.StatusNotFound, "Unable fetch posts")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "Posts fetched successfully",
		"data":    items,
	})
}

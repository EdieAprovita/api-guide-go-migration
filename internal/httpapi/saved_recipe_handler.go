package httpapi

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/auth"
	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/saved"
	"github.com/eacm/api-guide-go-migration/internal/user"
)

const savedRecipesPath = "/api/v1/saved/recipes"

func WithSavedRecipes(next http.Handler, repository saved.Repository, recipes recipe.Repository, users user.Repository, authService *auth.Service) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != savedRecipesPath && !strings.HasPrefix(r.URL.Path, savedRecipesPath+"/") {
			next.ServeHTTP(w, r)
			return
		}
		if repository == nil || recipes == nil || users == nil || authService == nil || !authService.Enabled() {
			writeError(w, http.StatusNotImplemented, "saved recipes are not configured")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
		defer cancel()
		claims, err := authService.VerifyAccess(ctx, requestToken(r))
		if err != nil {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		userID, err := objectid.ObjectIDFromHex(claims.UserID)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid user token")
			return
		}
		current, err := users.FindByID(ctx, claims.UserID)
		if err != nil || !current.IsActive || current.IsDeleted {
			writeError(w, http.StatusUnauthorized, "user account is inactive")
			return
		}
		remainder := strings.TrimPrefix(r.URL.Path, savedRecipesPath)
		if remainder == "" && r.Method == http.MethodGet {
			items, err := repository.ListRecipes(ctx, userID)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "unable to list saved recipes")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": items})
			return
		}
		if remainder == "" && r.Method == http.MethodPost {
			var input struct {
				RecipeID string `json:"recipeId"`
			}
			if err := decodeJSONBody(w, r, &input, 256); err != nil {
				writeError(w, http.StatusBadRequest, "invalid recipe id")
				return
			}
			recipeID, err := objectid.ObjectIDFromHex(input.RecipeID)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid recipe id")
				return
			}
			if _, err := recipes.FindByID(ctx, recipeID.Hex()); err != nil {
				if errors.Is(err, recipe.ErrNotFound) {
					writeError(w, http.StatusNotFound, "recipe not found")
				} else {
					writeError(w, http.StatusInternalServerError, "unable to validate recipe")
				}
				return
			}
			created, err := repository.SaveRecipe(ctx, userID, recipeID)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "unable to save recipe")
				return
			}
			status := http.StatusOK
			if created {
				status = http.StatusCreated
			}
			writeJSON(w, status, map[string]any{"success": true, "saved": true})
			return
		}
		if r.Method == http.MethodDelete && remainder != "" {
			recipeID, err := objectid.ObjectIDFromHex(strings.Trim(remainder, "/"))
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid recipe id")
				return
			}
			if err := repository.RemoveRecipe(ctx, userID, recipeID); err != nil {
				writeError(w, http.StatusInternalServerError, "unable to remove saved recipe")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"success": true})
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodPost && r.Method != http.MethodDelete {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		writeError(w, http.StatusNotFound, "saved recipe route not found")
	})
}

package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/recipe"
	"github.com/eacm/api-guide-go-migration/internal/user"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type recipeCreateRequest struct {
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Instructions string   `json:"instructions"`
	Ingredients  []string `json:"ingredients"`
	TypeDish     string   `json:"typeDish"`
	Image        string   `json:"image"`
	CookingTime  int      `json:"cookingTime"`
	Difficulty   string   `json:"difficulty"`
	Budget       string   `json:"budget"`
}

type recipeUpdateRequest struct {
	Title        *string   `json:"title"`
	Description  *string   `json:"description"`
	Instructions *string   `json:"instructions"`
	Ingredients  *[]string `json:"ingredients"`
	TypeDish     *string   `json:"typeDish"`
	Image        *string   `json:"image"`
	CookingTime  *int      `json:"cookingTime"`
	Difficulty   *string   `json:"difficulty"`
	Budget       *string   `json:"budget"`
}

func (h *Handler) createRecipe(w http.ResponseWriter, r *http.Request) {
	creator, ok := h.recipes.(recipe.Creator)
	if !ok || h.authService == nil || !h.authService.Enabled() {
		writeError(w, http.StatusNotImplemented, "recipe creation is not configured")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	claims, err := h.authService.VerifyAccess(ctx, requestToken(r))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Not authorized access route")
		return
	}
	author, err := bson.ObjectIDFromHex(claims.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Not authorized to access this route")
		return
	}
	if h.users == nil {
		writeError(w, http.StatusNotImplemented, "user repository is not configured")
		return
	}
	current, err := h.users.FindByID(ctx, claims.UserID)
	if err != nil {
		if errors.Is(err, user.ErrNotFound) {
			writeError(w, http.StatusNotFound, "User not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Unable to load current user")
		return
	}
	if current.IsDeleted || !current.IsActive {
		writeError(w, http.StatusUnauthorized, "User account is inactive")
		return
	}
	var input recipeCreateRequest
	if err := decodeJSONBody(w, r, &input, 8192); err != nil || !validRecipeCreate(input) {
		writeError(w, http.StatusBadRequest, "Validation error")
		return
	}
	created, err := creator.Create(ctx, recipe.Recipe{
		Title: strings.TrimSpace(input.Title), Author: author,
		Description: strings.TrimSpace(input.Description), Instructions: strings.TrimSpace(input.Instructions),
		Ingredients: trimRecipeStrings(input.Ingredients), TypeDish: strings.TrimSpace(input.TypeDish),
		Image: strings.TrimSpace(input.Image), CookingTime: input.CookingTime,
		Difficulty: strings.TrimSpace(input.Difficulty), Budget: strings.TrimSpace(input.Budget),
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "data": created})
}

func (h *Handler) updateRecipe(w http.ResponseWriter, r *http.Request) {
	updater, ok := h.recipes.(recipe.Updater)
	if !ok {
		writeError(w, http.StatusNotImplemented, "recipe update is not configured")
		return
	}
	if r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	if !h.businessAdmin(ctx, r) {
		writeError(w, http.StatusForbidden, "Admin access required")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/recipes/")
	if _, err := bson.ObjectIDFromHex(id); err != nil || id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	var input recipeUpdateRequest
	if err := decodeJSONBody(w, r, &input, 8192); err != nil || !validRecipeUpdate(input) {
		writeError(w, http.StatusBadRequest, "Validation error")
		return
	}
	updated, err := updater.Update(ctx, id, recipe.UpdatePatch{
		Title: input.Title, Description: input.Description, Instructions: input.Instructions,
		Ingredients: input.Ingredients, TypeDish: input.TypeDish, Image: input.Image,
		CookingTime: input.CookingTime, Difficulty: input.Difficulty, Budget: input.Budget,
	})
	if err != nil {
		if errors.Is(err, recipe.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Recipe not found")
			return
		}
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": updated})
}

func (h *Handler) deleteRecipe(w http.ResponseWriter, r *http.Request) {
	deleter, ok := h.recipes.(recipe.Deleter)
	if !ok {
		writeError(w, http.StatusNotImplemented, "recipe deletion is not configured")
		return
	}
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), dependencyTimeout)
	defer cancel()
	if !h.businessAdmin(ctx, r) {
		writeError(w, http.StatusForbidden, "Admin access required")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/recipes/")
	if _, err := bson.ObjectIDFromHex(id); err != nil || id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}
	if _, err := deleter.Delete(ctx, id); err != nil {
		if errors.Is(err, recipe.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Recipe not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validRecipeCreate(input recipeCreateRequest) bool {
	return nonEmptyRecipe(input.Title, 2, 200) && nonEmptyRecipe(input.Description, 1, 5000) &&
		nonEmptyRecipe(input.Instructions, 1, 10000) && len(trimRecipeStrings(input.Ingredients)) > 0 && input.CookingTime > 0
}

func validRecipeUpdate(input recipeUpdateRequest) bool {
	if input.Title != nil && !nonEmptyRecipe(*input.Title, 2, 200) {
		return false
	}
	if input.Description != nil && !nonEmptyRecipe(*input.Description, 1, 5000) {
		return false
	}
	if input.Instructions != nil && !nonEmptyRecipe(*input.Instructions, 1, 10000) {
		return false
	}
	if input.Ingredients != nil && len(trimRecipeStrings(*input.Ingredients)) == 0 {
		return false
	}
	if input.CookingTime != nil && *input.CookingTime <= 0 {
		return false
	}
	return true
}

func nonEmptyRecipe(value string, min, max int) bool {
	length := len([]rune(strings.TrimSpace(value)))
	return length >= min && length <= max
}

func trimRecipeStrings(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			result = append(result, value)
		}
	}
	return result
}

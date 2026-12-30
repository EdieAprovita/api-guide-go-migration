package httpapi

import (
	"errors"
	"net/http"
)

func writeCatalogDeleteError(w http.ResponseWriter, err, notFound, conflict error, notFoundMessage, internalMessage string) {
	switch {
	case errors.Is(err, notFound):
		writeError(w, http.StatusNotFound, notFoundMessage)
	case errors.Is(err, conflict):
		writeError(w, http.StatusConflict, "Catalog item cannot be deleted while related records exist")
	default:
		writeError(w, http.StatusInternalServerError, internalMessage)
	}
}

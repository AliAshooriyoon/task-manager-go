package main

import (
	"log"
	"net/http"
)

func (app *application) internalServerError(w http.ResponseWriter, r *http.Request, err error) {
	app.cfg.logger.Errorw("internal error", "method", r.Method, "url", r.URL)
	if err := app.newResponse(w, http.StatusInternalServerError, map[string]any{"error": "internal Error!"}); err != nil {
		log.Print(err)
		return
	}
}

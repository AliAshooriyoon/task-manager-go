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

func (app *application) badRequestError(w http.ResponseWriter, r *http.Request, err error) {
	app.cfg.logger.Errorw("bad request error", "method", r.Method, "url", r.URL)
	if err := app.newResponse(w, http.StatusInternalServerError, map[string]any{"error": "bad Request!"}); err != nil {
		log.Print(err)
		return
	}
}

package main

import (
	"log"
	"net/http"
)

// ErrorResponse is the JSON error shape returned by API handlers.
type ErrorResponse struct {
	Error string `json:"error"`
}

func (app *application) internalServerError(w http.ResponseWriter, r *http.Request, err error) {
	app.cfg.logger.Errorw("internal error", "method", r.Method, "url", r.URL, "error", err)
	if err := app.newResponse(w, http.StatusInternalServerError, map[string]any{"error": "internal Error!"}); err != nil {
		log.Print(err)
		return
	}
}

func (app *application) badRequestError(w http.ResponseWriter, r *http.Request, err error) {
	app.cfg.logger.Errorw("bad request error", "method", r.Method, "url", r.URL, "error", err)
	if err := app.newResponse(w, http.StatusBadRequest, map[string]any{"error": "bad Request!"}); err != nil {
		log.Print(err)
		return
	}
}

func (app *application) notFoundError(w http.ResponseWriter, r *http.Request, err error) {
	app.cfg.logger.Errorw("not found error", "method", r.Method, "url", r.URL, "error", err)
	if err := app.newResponse(w, http.StatusNotFound, map[string]any{"error": "not found!"}); err != nil {
		log.Print(err)
		return
	}
}

func (app *application) unauthorizedError(w http.ResponseWriter, r *http.Request, err error) {
	app.cfg.logger.Errorw("unauthorized error", "method", r.Method, "url", r.URL, "error", err)
	if err := app.newResponse(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized error!"}); err != nil {
		log.Print(err)
		return
	}
}

func (app *application) forbiddenError(w http.ResponseWriter, r *http.Request, err error) {
	app.cfg.logger.Warnw("forbidden error", "method", r.Method, "url", r.URL, "error", err)
	if err := app.newResponse(w, http.StatusForbidden, map[string]any{"error": "forbidden error!"}); err != nil {
		log.Print(err)
		return
	}
}

func (app *application) unauthorizedBasicError(w http.ResponseWriter, r *http.Request, err error) {
	app.cfg.logger.Errorw("unauthorized basic error", "method", r.Method, "url", r.URL, "error", err)
	w.Header().Set("WWW-Authenticate", `Basic realm="restricted",charset="UTF-8"`)
	if err := app.newResponse(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized basic error!"}); err != nil {
		log.Print(err)
		return
	}
}

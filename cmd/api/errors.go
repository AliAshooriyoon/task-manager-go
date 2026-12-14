package main

import (
	"fmt"
	"log"
	"net/http"
)

func (app *application) internalServerError(w http.ResponseWriter, r *http.Request, err error) {
	errLog := fmt.Sprintf(" %s %s", r.URL, err.Error())
	log.Print(errLog)
	if err := app.newResponse(w, http.StatusInternalServerError, map[string]any{"error": "internal Error!"}); err != nil {
		log.Print(err)
		return
	}
}

package main

import "net/http"

func (app *application) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	app.newResponse(w, http.StatusOK, map[string]string{"message": "api is working! "})
}

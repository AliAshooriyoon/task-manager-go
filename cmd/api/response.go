package main

import (
	"encoding/json"
	"net/http"
)

func (app *application) newResponse(writer http.ResponseWriter, status int, data any) error {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	return json.NewEncoder(writer).Encode(data)
}

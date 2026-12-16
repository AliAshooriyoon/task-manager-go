package main

import (
	"encoding/json"
	"net/http"
)

// UserPayload contains the fields accepted by the legacy user creation endpoint.
type UserPayload struct {
	UserName string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// createUserHandler godoc
//
//	@Summary		Create a user (legacy)
//	@Description	Creates a user using the legacy handler, which expects a password string but does not hash it.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		UserPayload	true	"User fields"
//	@Success		201		{object}	map[string]string
//	@Failure		500		{object}	ErrorResponse
//	@Router			/user/ [post]
func (app *application) createUserHandler(w http.ResponseWriter, r *http.Request) {
	var userPayload UserPayload
	if err := json.NewDecoder(r.Body).Decode(&userPayload); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.newResponse(w, http.StatusCreated, map[string]any{"message": "user created!"}); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

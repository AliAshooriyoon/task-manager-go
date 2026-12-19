package main

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi"
)

type userKey string

const userCtx userKey = "user"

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

// ActivateUser godoc
//
//	@Summary		Activates/Register a user
//	@Description	Activates/Register a user by invitation token
//	@Tags			users
//	@Produce		json
//	@Param			token	path		string	true	"Invitation token"
//	@Success		204		{string}	string	"User activated"
//	@Failure		404		{object}	error
//	@Failure		500		{object}	error
//	@Security		ApiKeyAuth
//	@Router			/users/activate/{token} [put]
func (app *application) activateUserHandler(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	if err := app.cfg.store.Users.Active(r.Context(), token); err != nil {
		app.internalServerError(w, r, err)
		return
	}
	app.newResponse(w, http.StatusNoContent, nil)
}

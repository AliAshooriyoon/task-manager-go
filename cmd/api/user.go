package main

import (
	"encoding/json"
	"net/http"

	"project/internal/store"
)

type UserPayload struct {
	UserName string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (app *application) createUserHandler(w http.ResponseWriter, r *http.Request) {
	var userPayload UserPayload
	if err := json.NewDecoder(r.Body).Decode(&userPayload); err != nil {
		app.internalServerError(w, r, err)
		return
	}
	user := store.User{
		UserName: userPayload.UserName,
		Email:    userPayload.Email,
		Password: userPayload.Password,
	}
	if err := app.cfg.store.Users.Create(r.Context(), &user); err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := app.newResponse(w, http.StatusCreated, map[string]any{"message": "user created!"}); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

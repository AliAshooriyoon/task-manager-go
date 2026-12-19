package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"project/internal/mailer"
	"project/internal/store"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type UserWithToken struct {
	*store.User
	Token string `json:"token"`
}

type UserCreatePayload struct {
	Username string `json:"username" validate:"required,max=50"`
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=3,max=72"`
}

// registerUser godoc
//
//	@Summary		Register a user
//	@Description	Creates a user and invitation token, then returns a confirmation message.
//	@Tags			authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		UserCreatePayload	true	"User credentials"
//	@Success		201		{object}	map[string]any
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/authentication/user [post]
func (app *application) registerUser(w http.ResponseWriter, r *http.Request) {
	var userPayload UserCreatePayload
	if err := json.NewDecoder(r.Body).Decode(&userPayload); err != nil {
		app.badRequestError(w, r, err)
		return
	}
	if err := Validate.Struct(userPayload); err != nil {
		app.badRequestError(w, r, err)
		return
	}

	user := store.User{
		Email:    userPayload.Email,
		UserName: userPayload.Username,
	}
	if err := user.Password.Set(userPayload.Password); err != nil {
		app.internalServerError(w, r, err)
		return
	}
	plainToken := uuid.New().String()
	hash := sha256.Sum256([]byte(plainToken))
	tokenHash := hash[:]
	err := app.cfg.store.Users.CreateAndInvite(r.Context(), &user, tokenHash, app.cfg.mail.exp)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	activationURL := fmt.Sprintf("%s/confirm/%s", app.cfg.frontEndURL, plainToken)
	vars := struct {
		Username      string
		ActivationURL string
	}{
		Username:      user.UserName,
		ActivationURL: activationURL,
	}
	if err := app.cfg.mailer.Send(mailer.UserWelcomeTemplate, user.UserName, user.Email, vars, app.cfg.env == "production"); err != nil {
		app.cfg.logger.Errorw("error sending welcome email", "error", err)
		if err := app.cfg.store.Users.Delete(r.Context(), int(user.ID)); err != nil {
			app.internalServerError(w, r, err)
			return
		}
		app.internalServerError(w, r, err)
		return
	}
	if err := app.newResponse(w, http.StatusCreated,
		map[string]any{
			"message": "user registered; check your email to activate the account",
			"data":    UserWithToken{&user, plainToken},
		}); err != nil {
		app.internalServerError(w, r, err)
	}
}

type CreateTokenPayload struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=3,max=72"`
}

// createTokenHandler godoc
//
//	@Summary		Creates a token
//	@Description	Creates a token for a user
//	@Tags			authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		CreateTokenPayload	true	"User credentials"
//	@Success		200		{string}	string				"Token"
//	@Failure		400		{object}	error
//	@Failure		401		{object}	error
//	@Failure		500		{object}	error
//	@Router			/authentication/token [post]
func (app *application) createTokenHandler(w http.ResponseWriter, r *http.Request) {
	var createTokenPayload CreateTokenPayload
	if err := json.NewDecoder(r.Body).Decode(&createTokenPayload); err != nil {
		app.badRequestError(w, r, err)
		return
	}
	if err := Validate.Struct(createTokenPayload); err != nil {
		app.badRequestError(w, r, err)
		return
	}
	user, err := app.cfg.store.Users.GetByEmail(r.Context(), createTokenPayload.Email)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	claims := jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(app.cfg.auth.token.exp).Unix(),
		"iat": time.Now().Unix(),
		"nbf": time.Now().Unix(),
		"iss": app.cfg.auth.token.iss,
	}
	token, err := app.authenticator.GenerateToken(claims)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := app.newResponse(w, http.StatusCreated, map[string]string{"data": *token}); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

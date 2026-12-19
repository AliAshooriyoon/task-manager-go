package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"project/internal/store"

	"github.com/golang-jwt/jwt/v5"
)

func (app *application) AuthTokenMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			app.unauthorizedError(w, r, fmt.Errorf("authorization header not found! "))
			return
		}
		parts := strings.Split(authHeader, " ")
		if parts[0] != "Bearer" || len(parts) != 2 {
			app.unauthorizedError(w, r, fmt.Errorf("invalid authorization header format"))
			return
		}
		token := parts[1]
		jwtToken, err := app.authenticator.ValidateToken(token)
		if err != nil {
			app.unauthorizedError(w, r, err)
			return
		}
		claims, _ := jwtToken.Claims.(jwt.MapClaims)
		userID, err := strconv.ParseInt(fmt.Sprintf("%.f", claims["sub"]), 10, 64)
		if err != nil {
			app.internalServerError(w, r, err)
			return
		}
		ctx := r.Context()
		user, err := app.cfg.store.Users.GetByID(ctx, userID)
		if err != nil {
			app.internalServerError(w, r, err)
			return
		}
		ctx = context.WithValue(ctx, userCtx, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (app *application) basichAuth() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				app.unauthorizedBasicError(w, r, fmt.Errorf("authorization header not found! "))
				return
			}
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[1] != "basic" {
				app.unauthorizedBasicError(w, r, fmt.Errorf("invalid authorization Header format! "))
				return
			}
			decoded, err := base64.StdEncoding.DecodeString(parts[1])
			if err != nil {
				app.unauthorizedBasicError(w, r, err)
				return
			}
			username := app.cfg.auth.basic.username
			password := app.cfg.auth.basic.password
			creds := strings.SplitN(string(decoded), ":", 2)
			if len(creds) != 2 || creds[0] != username || creds[1] != password {
				app.unauthorizedBasicError(w, r, err)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (app *application) checkTaskOwnership(requiredRolle string, next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _ := r.Context().Value(userCtx).(*store.User)
		task := r.Context().Value("task").(*store.Task)
		if user.ID == int64(task.UserID) {
			next.ServeHTTP(w, r)
			return
		}
		allowed, err := app.checkRollPrecedence(r.Context(), user, requiredRolle)
		if err != nil {
			app.internalServerError(w, r, err)
			return
		}
		if !allowed {
			app.forbiddenError(w, r, fmt.Errorf("not allowed role!"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (app *application) checkRollPrecedence(ctx context.Context, user *store.User, requiredRole string) (bool, error) {
	role, err := app.cfg.store.Roles.GetByName(ctx, requiredRole)
	if err != nil {
		return false, err
	}
	return role.ID <= user.Role.Level, nil
}

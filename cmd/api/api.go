package main

import (
	"net/http"
	"time"

	"project/docs"
	"project/internal/auth"
	"project/internal/mailer"
	"project/internal/store"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
	"go.uber.org/zap"
)

type application struct {
	cfg           config
	authenticator auth.Authenticator
}

type config struct {
	addr        string
	env         string
	store       store.Storage
	webAddr     string
	apiURL      string
	logger      *zap.SugaredLogger
	mail        mailConfig
	mailer      mailer.Client
	frontEndURL string
	auth        authCfg
}
type authCfg struct {
	basic basicCfg
	token tokenCfg
}
type tokenCfg struct {
	secret string
	aud    string
	iss    string
	exp    time.Duration
}
type basicCfg struct {
	username string
	password string
}
type mailConfig struct {
	exp      time.Duration
	sendGrid sendGridCfg
}
type sendGridCfg struct {
	apiKey    string
	fromEmail string
}

func (app *application) mount() *chi.Mux {
	route := chi.NewRouter()
	route.Use(middleware.Logger)
	route.Use(middleware.Recoverer)

	specHandler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(docs.SwaggerInfo.ReadDoc()))
	}
	route.Get("/swagger/doc.json", specHandler)
	route.Get("/v1/swagger/doc.json", specHandler)
	route.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))
	route.Route("/v1", func(r chi.Router) {
		r.Get("/swagger/*", httpSwagger.Handler(
			httpSwagger.URL("/swagger/doc.json"),
		))
		r.With(app.basichAuth()).Get("/health", app.healthCheckHandler)
		r.Get("/home", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("hi")) })
		r.Route("/task", func(r chi.Router) {
			r.Use(app.AuthTokenMiddleware)
			r.Post("/", app.createTaskHandler)
			r.Route("/{taskID}", func(r chi.Router) {
				r.Get("/", app.getTaskHandler)
				r.Patch("/", app.checkTaskOwnership("moderator", app.updateTaskHandler))
			})
			r.Get("/browse", app.getAllTasks)
		})
		r.Route("/authentication", func(r chi.Router) {
			r.Post("/user", app.registerUser)
			r.Post("/token", app.createTokenHandler)
		})
		r.Route("/users", func(r chi.Router) {
			r.Put("/activate/{token}", app.activateUserHandler)
		})
	})
	return route
}

func (app *application) run(mux *chi.Mux) {
	docs.SwaggerInfo.Version = version
	docs.SwaggerInfo.Host = app.cfg.apiURL
	docs.SwaggerInfo.BasePath = "/v1"
	srv := &http.Server{
		Addr:    app.cfg.addr,
		Handler: mux,
	}
	app.cfg.logger.Infow("server started sucessfully in ", "addr", app.cfg.addr)
	if err := srv.ListenAndServe(); err != nil {
		app.cfg.logger.Fatal(err)
	}
}

package main

import (
	"fmt"
	"net/http"

	"project/internal/store"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
	"github.com/swaggo/swag/example/basic/docs"
	"go.uber.org/zap"
)

type application struct {
	cfg config
}

type config struct {
	addr    string
	store   store.Storage
	webAddr string
	apiURL  string
	logger  *zap.SugaredLogger
}

func (app *application) mount() *chi.Mux {
	route := chi.NewRouter()
	route.Use(middleware.Logger)
	route.Use(middleware.Recoverer)
	route.Route("/v1", func(r chi.Router) {
		r.Get("/swagger/*", httpSwagger.Handler(
			httpSwagger.URL(fmt.Sprintf("%s/swagger/doc.json", app.cfg.webAddr)),
		))

		r.Get("/home", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("hi")) })
		r.Route("/task", func(r chi.Router) {
			r.Post("/", app.createTaskHandler)
			r.Route("/{taskID}", func(r chi.Router) {
				r.Get("/", app.getTaskHandler)
				r.Patch("/", app.updateTaskHandler)
			})
			r.Get("/browse", app.getAllTasks)
		})
		r.Route("/user", func(r chi.Router) {
			r.Post("/", app.createUserHandler)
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

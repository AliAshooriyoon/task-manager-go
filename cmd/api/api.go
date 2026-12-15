package main

import (
	"log"
	"net/http"

	"project/internal/store"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
)

type application struct {
	cfg config
}

type config struct {
	addr  string
	store store.Storage
}

func (app *application) mount() *chi.Mux {
	route := chi.NewRouter()
	route.Use(middleware.Logger)
	route.Use(middleware.Recoverer)
	route.Route("/v1", func(r chi.Router) {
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
	srv := &http.Server{
		Addr:    app.cfg.addr,
		Handler: mux,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

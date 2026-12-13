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
	addr   string
	dbAddr string
	store  store.Storage
}

func (app *application) mount() *chi.Mux {
	route := chi.NewRouter()
	route.Use(middleware.Logger)
	route.Use(middleware.Recoverer)
	route.Route("/v1", func(r chi.Router) {
		r.Get("/home", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("hi")) })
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

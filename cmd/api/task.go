package main

import (
	"encoding/json"
	"net/http"

	"project/internal/store"
)

type TaskCreate struct {
	ID          int      `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Priority    int      `json:"priority"`
	Tags        []string `json:"tags"`
}

type Response struct {
	Message string `json:"message"`
	Data    any
}

func (app *application) createTaskHandler(w http.ResponseWriter, r *http.Request) {
	var taskPayload TaskCreate
	if err := json.NewDecoder(r.Body).Decode(&taskPayload); err != nil {
		app.newResponse(w, http.StatusBadRequest, Response{Message: "could not read task"})

		return
	}
	task := store.Task{
		Title:       taskPayload.Title,
		Description: taskPayload.Description,
		// TODO: change it after auth
		UserID: 1,
	}
	if err := app.cfg.store.Tasks.Create(r.Context(), &task); err != nil {
		app.newResponse(w, http.StatusInternalServerError, Response{Message: "could not create task"})
		return
	}
	app.newResponse(w, http.StatusCreated, Response{Message: "task created!", Data: task})
}

// TODO: Implement it!
func (app *application) getTaskHandler(w http.ResponseWriter, r *http.Request) {}

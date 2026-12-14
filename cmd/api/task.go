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
		json.NewEncoder(w).Encode(Response{Message: "could not read task"})

		return
	}
	task := store.Task{
		Title:       taskPayload.Title,
		Description: taskPayload.Description,
		// TODO: change it after auth
		UserID: 1,
	}
	if err := app.cfg.store.Tasks.Create(r.Context(), &task); err != nil {
		json.NewEncoder(w).Encode(Response{Message: "could not create task"})
		return
	}
	json.NewEncoder(w).Encode(Response{Message: "task created!", Data: task})
}

package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"project/internal/store"

	"github.com/go-chi/chi"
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
func (app *application) getTaskHandler(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.Atoi(chi.URLParam(r, "taskID"))
	if err != nil {
		app.newResponse(w, http.StatusBadRequest, Response{Message: "Could not get task ID", Data: err})
		return
	}
	task, err := app.cfg.store.Tasks.GETBeyID(r.Context(), taskID)
	if err != nil {
		app.newResponse(w, http.StatusInternalServerError, Response{Message: "Could not get task", Data: err.Error()})
		return
	}
	app.newResponse(w, http.StatusOK, Response{Message: "sucessfully got task", Data: task})
}

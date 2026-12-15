package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"project/internal/store"

	"github.com/go-chi/chi"
)

type TaskCreate struct {
	ID          int      `json:"id"`
	Title       string   `json:"title" validate:"required,max=100"`
	Description string   `json:"description" validate:"max=1000"`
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
	if err := Validate.Struct(taskPayload); err != nil {
		app.internalServerError(w, r, fmt.Errorf("%s", "invalid task input"))
		return
	}
	task := store.Task{
		Title:       taskPayload.Title,
		Description: taskPayload.Description,
		// TODO: change it after auth
		UserID: 1,
	}
	if err := app.cfg.store.Tasks.Create(r.Context(), &task); err != nil {
		app.internalServerError(w, r, err)
		return
	}
	app.newResponse(w, http.StatusCreated, Response{Message: "task created!", Data: task})
}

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

func (app *application) updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.Atoi(chi.URLParam(r, "taskID"))
	if err != nil {
		app.newResponse(w, http.StatusBadRequest, Response{Message: "Could not get task ID", Data: err})
		return
	}
	oldTask, err := app.cfg.store.Tasks.GETBeyID(r.Context(), taskID)
	if err != nil {
		app.newResponse(w, http.StatusInternalServerError, Response{Message: "Could not get task", Data: err.Error()})
		return
	}
	var taskPayload TaskCreate
	if err := json.NewDecoder(r.Body).Decode(&taskPayload); err != nil {
		app.newResponse(w, http.StatusBadRequest, Response{Message: "could not read task"})
		return
	}
	if err := Validate.Struct(taskPayload); err != nil {
		app.internalServerError(w, r, fmt.Errorf("%s", "invalid task input"))
		return
	}
	// TODO: update it
	task := store.Task{ID: taskID, UserID: 1}
	if taskPayload.Title != "" {
		task.Title = taskPayload.Title
	} else {
		task.Title = oldTask.Title
	}
	if taskPayload.Description != "" {
		task.Description = taskPayload.Description
	} else {
		task.Description = oldTask.Description
	}
	if taskPayload.Priority != 0 {
		task.Priority = taskPayload.Priority
	} else {
		task.Priority = oldTask.Priority
	}
	updatedTask, err := app.cfg.store.Tasks.Update(r.Context(), &task)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := app.newResponse(w, http.StatusCreated, Response{Message: "task updated", Data: updatedTask}); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

func (app *application) getAllTasks(w http.ResponseWriter, r *http.Request) {
	userID := int64(1)
	pagingPayload := store.PaginnationStruct{
		Limit:  20,
		Offset: 0,
		Sort:   "desc",
	}
	paging, err := pagingPayload.CheckQuery(r)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	log.Print(paging.Limit)
	if err := Validate.Struct(paging); err != nil {
		app.internalServerError(w, r, err)
		return
	}
	tasks, err := app.cfg.store.Tasks.GETAllTasks(r.Context(), userID, paging)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	app.newResponse(w, http.StatusOK, map[string]any{
		"message": "got all of tasks!",
		"tasks":   tasks,
	})
}

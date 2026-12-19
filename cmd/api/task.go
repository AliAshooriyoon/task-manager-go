package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"project/internal/store"

	"github.com/go-chi/chi"
)

// TaskCreate is the request body accepted when creating or updating a task.
type TaskCreate struct {
	ID          int      `json:"id"`
	Title       string   `json:"title" validate:"required,max=100"`
	Description string   `json:"description" validate:"max=1000"`
	Priority    int      `json:"priority"`
	Tags        []string `json:"tags"`
}

// Response is the common message and data envelope returned by task handlers.
type Response struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// createTaskHandler godoc
//
//	@Summary		Create a task
//	@Description	Creates a task for the current placeholder user (ID 1).
//	@Tags			tasks
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		TaskCreate	true	"Task fields"
//	@Success		201		{object}	Response
//	@Failure		400		{object}	Response
//	@Failure		500		{object}	ErrorResponse
//	@Router			/task/ [post]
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
	user, _ := r.Context().Value(userCtx).(*store.User)
	task := store.Task{
		Title:       taskPayload.Title,
		Description: taskPayload.Description,
		UserID:      int(user.ID),
	}
	if err := app.cfg.store.Tasks.Create(r.Context(), &task); err != nil {
		app.internalServerError(w, r, err)
		return
	}
	app.newResponse(w, http.StatusCreated, Response{Message: "task created!", Data: task})
}

// getTaskHandler godoc
//
//	@Summary	Get a task
//	@Tags		tasks
//	@Produce	json
//	@Param		taskID	path		int	true	"Task ID"
//	@Success	200		{object}	Response
//	@Failure	400		{object}	Response
//	@Failure	500		{object}	Response
//	@Router		/task/{taskID}/ [get]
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

// updateTaskHandler godoc
//
//	@Summary		Update a task
//	@Description	Applies non-empty title and description values and a non-zero priority. Tags are accepted but currently ignored.
//	@Tags			tasks
//	@Accept			json
//	@Produce		json
//	@Param			taskID	path		int			true	"Task ID"
//	@Param			payload	body		TaskCreate	true	"Task fields"
//	@Success		201		{object}	Response
//	@Failure		400		{object}	Response
//	@Failure		500		{object}	Response
//	@Router			/task/{taskID}/ [patch]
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
	user, _ := r.Context().Value(userCtx).(*store.User)
	task := store.Task{ID: taskID, UserID: int(user.ID)}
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

// getAllTasks godoc
//
//	@Summary		Browse tasks
//	@Description	Lists tasks for the current placeholder user (ID 1), ordered by creation time.
//	@Tags			tasks
//	@Produce		json
//	@Param			limit	query		int		false	"Page size (5-20; default 20)"
//	@Param			offset	query		int		false	"Number of tasks to skip (default 0)"
//	@Param			sort	query		string	false	"Sort direction"	Enums(asc, desc)
//	@Success		200		{object}	map[string]interface{}
//	@Failure		500		{object}	ErrorResponse
//	@Router			/task/browse [get]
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

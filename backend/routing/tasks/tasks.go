package routes_tasks

import (
	"aura/logging"
	"aura/tasks"
	"aura/utils/httpx"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type tasksResponse struct {
	Tasks []tasks.Task `json:"tasks"`
}

type taskResponse struct {
	Task *tasks.Task `json:"task"` // Null when the task isn't known, like after aura restarted
}

// GetTasks godoc
// @Summary      Get Background Tasks
// @Description  The tasks aura is running in the background for the app, and the ones that finished in the last 30 minutes.
// @Tags         Tasks
// @Produce      json
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=tasksResponse}
// @Router       /api/tasks [get]
func GetTasks(w http.ResponseWriter, r *http.Request) {
	_, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	httpx.SendResponse(w, ld, tasksResponse{Tasks: tasks.List()})
}

// GetTask godoc
// @Summary      Get Background Task
// @Description  One background task, with its progress or result.
// @Tags         Tasks
// @Produce      json
// @Param        id   path  string  true  "Task ID"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=taskResponse}
// @Router       /api/tasks/{id} [get]
func GetTask(w http.ResponseWriter, r *http.Request) {
	_, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	var response taskResponse
	if task, ok := tasks.Get(chi.URLParam(r, "id")); ok {
		response.Task = &task
	}
	httpx.SendResponse(w, ld, response)
}

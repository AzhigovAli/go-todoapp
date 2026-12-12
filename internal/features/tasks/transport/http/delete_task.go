package tasks_transport

import (
	"net/http"

	core_logger "github.com/AzhigovAli/go-todoapp/internal/core/logger"
	core_http_response "github.com/AzhigovAli/go-todoapp/internal/core/transport/http/response"
	core_http_utils "github.com/AzhigovAli/go-todoapp/internal/core/transport/http/utils"
)

// DeleteTask godoc
// @Summary     Удалить задачу
// @Description Удалить задачу из системы
// @Tags        tasks
// @Param       id path int true "ID задачи"
// @Success     204 "Задача удалена"
// @Failure     400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure     404 {object} core_http_response.ErrorResponse "Task not found"
// @Failure     500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router      /tasks/{id} [delete]
func (h *TasksHTTPHandler) DeleteTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	taskID, err := core_http_utils.GetIntPathValues(r, "id")
	if err != nil {
		responseHandler.ErrorResponse("failed to get taskID path value", err)
		return
	}

	if err = h.tasksService.DeleteTask(ctx, taskID); err != nil {
		responseHandler.ErrorResponse("failed to delete task by id", err)
		return
	}

	responseHandler.NoContentResponse()
}

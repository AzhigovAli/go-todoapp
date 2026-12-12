package tasks_transport

import (
	"net/http"

	core_logger "github.com/AzhigovAli/go-todoapp/internal/core/logger"
	core_http_response "github.com/AzhigovAli/go-todoapp/internal/core/transport/http/response"
	core_http_utils "github.com/AzhigovAli/go-todoapp/internal/core/transport/http/utils"
)

type GetTaskResponse TaskDTOResponse

// GetTask godoc
// @Summary     Получение задачи
// @Description Получение задачи из системы по ее ID
// @Tags        tasks
// @Produce     json
// @Param       id path int true "ID задачи"
// @Success     200 {object} GetTaskResponse
// @Failure     400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure     404 {object} core_http_response.ErrorResponse "Task not found"
// @Failure     500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router      /tasks/{id} [get]
func (h *TasksHTTPHandler) GetTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	taskID, err := core_http_utils.GetIntPathValues(r, "id")
	if err != nil {
		responseHandler.ErrorResponse("failed to get taskID from path values", err)
		return
	}

	taskDomain, err := h.tasksService.GetTask(ctx, taskID)
	if err != nil {
		responseHandler.ErrorResponse("failed to get task by id", err)
		return
	}

	response := GetTaskResponse(taskDTOFromDomain(taskDomain))

	responseHandler.JSONResponse(response, http.StatusOK)
}

package tasks_transport

import (
	"fmt"
	"net/http"

	core_logger "github.com/AzhigovAli/go-todoapp/internal/core/logger"
	core_http_response "github.com/AzhigovAli/go-todoapp/internal/core/transport/http/response"
	core_http_utils "github.com/AzhigovAli/go-todoapp/internal/core/transport/http/utils"
)

type GetTasksResponse []TaskDTOResponse

// GetTasks godoc
// @Summary     Список задач
// @Description Получение задач из системы
// @Tags        tasks
// @Produce     json
// @Param       user_id query int false "Фильтр по автору задачи"
// @Param       limit   query int false "Размер страницы"
// @Param       offset  query int false "Смещение страницы"
// @Success     200 {array}  TaskDTOResponse
// @Failure     400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure     500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router      /tasks [get]
func (h *TasksHTTPHandler) GetTasks(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	userID, limit, offset, err := getUserIDLimitOffsetParams(r)
	if err != nil {
		responseHandler.ErrorResponse("failed to get user_id, limit and offset query params", err)
		return
	}

	taskDomains, err := h.tasksService.GetTasks(ctx, userID, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse("failed to get tasks", err)
		return
	}

	response := GetTasksResponse(tasksDTOFromDomains(taskDomains))

	responseHandler.JSONResponse(response, http.StatusOK)
}

func getUserIDLimitOffsetParams(r *http.Request) (*int, *int, *int, error) {
	userID, err := core_http_utils.GetIntQueryParams(r, "user_id")
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get user_id query param: %w", err)
	}

	limit, err := core_http_utils.GetIntQueryParams(r, "limit")
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get limit query param: %w", err)
	}

	offset, err := core_http_utils.GetIntQueryParams(r, "offset")
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get offset query param: %w", err)
	}

	return userID, limit, offset, nil
}

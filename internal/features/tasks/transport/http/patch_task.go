package tasks_transport

import (
	"fmt"
	"net/http"

	"github.com/AzhigovAli/go-todoapp/internal/core/domain"
	core_logger "github.com/AzhigovAli/go-todoapp/internal/core/logger"
	core_http_request "github.com/AzhigovAli/go-todoapp/internal/core/transport/http/request"
	core_http_response "github.com/AzhigovAli/go-todoapp/internal/core/transport/http/response"
	core_http_types "github.com/AzhigovAli/go-todoapp/internal/core/transport/http/types"
	core_http_utils "github.com/AzhigovAli/go-todoapp/internal/core/transport/http/utils"
)

type PatchTaskRequest struct {
	Title       core_http_types.Nullable[string] `json:"title" swaggertype:"string" example:"Тренировка"`
	Description core_http_types.Nullable[string] `json:"description" swaggertype:"string" example:"Начало в 19:30"`
	Completed   core_http_types.Nullable[bool]   `json:"completed" swaggertype:"boolean" example:"true"`
}

func (r *PatchTaskRequest) Validate() error {
	if r.Title.Set {
		if r.Title.Value == nil {
			return fmt.Errorf("title can't be null")
		}

		titleLen := len([]rune(*r.Title.Value))
		if titleLen < 3 || titleLen > 100 {
			return fmt.Errorf("title must be between 3 and 100 characters")
		}
	}

	if r.Description.Set && r.Description.Value != nil {
		descriptionLen := len([]rune(*r.Description.Value))
		if descriptionLen < 1 || descriptionLen > 1000 {
			return fmt.Errorf("description must be between 1 and 1000 characters")
		}
	}

	if r.Completed.Set && r.Completed.Value == nil {
		return fmt.Errorf("completed can't be null")
	}

	return nil
}

type PatchTaskResponse TaskDTOResponse

// PatchTask godoc
// @Summary     Изменение задачи
// @Description Изменение уже существующей задачи.
// @Description Поле можно не передавать (значение не меняется), передать новое значение или `null`.
// @Description `description` можно очистить через `null`. `title` и `completed` в `null` ставить нельзя.
// @Tags        tasks
// @Accept      json
// @Produce     json
// @Param       id      path int              true "ID задачи"
// @Param       request body PatchTaskRequest true "PatchTask тело запроса"
// @Success     200 {object} PatchTaskResponse
// @Failure     400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure     404 {object} core_http_response.ErrorResponse "Task not found"
// @Failure     409 {object} core_http_response.ErrorResponse "Conflict"
// @Failure     500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router      /tasks/{id} [patch]
func (h *TasksHTTPHandler) PatchTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	taskID, err := core_http_utils.GetIntPathValues(r, "id")
	if err != nil {
		responseHandler.ErrorResponse("failed to get taskID path value", err)
		return
	}

	var request PatchTaskRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse("failed to decode and validate HTTP request", err)
		return
	}

	taskPatch := taskPatchFromRequest(request)

	taskDomain, err := h.tasksService.PatchTask(ctx, taskID, taskPatch)
	if err != nil {
		responseHandler.ErrorResponse("failed to patch task", err)
		return
	}

	response := PatchTaskResponse(taskDTOFromDomain(taskDomain))

	responseHandler.JSONResponse(response, http.StatusOK)
}

func taskPatchFromRequest(request PatchTaskRequest) domain.TaskPatch {
	return domain.NewTaskPatch(
		request.Title.ToDomain(),
		request.Description.ToDomain(),
		request.Completed.ToDomain(),
	)
}

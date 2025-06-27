package controller

import (
	"encoding/json"
	"net/http"
	common_constant "server/internal/server/common"
	common_dto_api "server/internal/server/common/dto/api"
	common_interface "server/internal/server/common/interface"
	"time"
)

type ActionController struct {
	app          common_interface.IApp
	kafkaService common_interface.IKafkaService
}

func NewActionsController(app common_interface.IApp) *ActionController {
	return &ActionController{
		app:          app,
		kafkaService: app.GetServiceContainer().GetKafkaService(),
	}
}

func (c *ActionController) RegisterRoutes(mux *http.ServeMux) {
	RegisterRoute(mux, []Route{
		{
			Path: "/v1/actions",
			HandlerMappings: []HandlerMapping{
				{
					Method:  http.MethodPost,
					Handler: c.AddAction,
				},
			},
		},
	})
}

func (c *ActionController) AddAction(w http.ResponseWriter, r *http.Request) {
	var launchAppActionDTO common_dto_api.LaunchAppActionDTO
	headers := GetHeaders([]string{"X-Identity-Id", "X-Device-Id", "X-Session-Id"}, r)

	if err := json.NewDecoder(r.Body).Decode(&launchAppActionDTO); err != nil {
		SendErrorInvalidBodyRequest(w)
		return
	}

	launchAppActionDTO.DeviceId = headers["X-Device-Id"]
	launchAppActionDTO.IdentityId = headers["X-Identity-Id"]
	launchAppActionDTO.TimeRequested = time.Now().Format(time.RFC3339)
	launchAppActionDTO.SessionId = headers["X-Session-Id"]

	if !ValidateStruct(w, launchAppActionDTO) {
		return
	}
	message, err := json.Marshal(launchAppActionDTO)
	if err != nil {
		SendErrorInvalidBodyRequest(w)
		return
	}

	c.kafkaService.WriteMessage(launchAppActionDTO.SessionId, string(message), common_constant.KAFKA_TOPIC_LAUNCH_APP_ACTION)

	SendSuccessResponse(w, http.StatusOK, nil, nil)
}

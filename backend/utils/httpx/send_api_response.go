package httpx

import (
	"aura/logging"
	"encoding/json"
	"net/http"
)

type JSONResponse struct {
	Status string                `json:"status" example:"success"`
	Data   any                   `json:"data"`
	Error  *logging.LogErrorInfo `json:"error"`
}

type UnauthorizedResponse struct {
	Message string `json:"message" example:"Invalid or expired token"`
}

func SendResponse(w http.ResponseWriter, log *logging.LogData, data any) {
	SendResponseWithStatus(w, log, data, http.StatusInternalServerError)
}

// SendResponseWithStatus is SendResponse with the status code sent when there's an error
func SendResponseWithStatus(w http.ResponseWriter, log *logging.LogData, data any, errorStatus int) {
	var response JSONResponse
	// Always check for error actions
	for _, action := range log.Actions {
		action.Complete()
		if action.Status == logging.StatusError && action.Error != nil {
			response.Error = action.Error
			if log.Status == "" {
				log.Status = logging.StatusError
			}
			break
		}
	}

	if log.Status == "" {
		log.Status = logging.StatusSuccess
	}
	response.Status = log.Status
	response.Data = data

	// Headers have to be set before the status is written
	w.Header().Set("Content-Type", "application/json")

	if log.Status == logging.StatusError {
		w.WriteHeader(errorStatus)
	} else {
		w.WriteHeader(http.StatusOK)
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"obmondo-api/models"
	"obmondo-api/utils"
)

// handles the /api/cmd POST endpoint
func CommandHandler(w http.ResponseWriter, r *http.Request) {
	// set response headers
	w.Header().Set("Content-Type", "application/json")

	// only allow POST method
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		response := models.ErrorResponse{
			Success: false,
			Error:   "Method not allowed. Only POST is supported.",
			Code:    http.StatusMethodNotAllowed,
		}
		json.NewEncoder(w).Encode(response)
		return
	}

	// extract command from query param or JSON body
	command := extractCommand(r)
	if command == "" {
		w.WriteHeader(http.StatusBadRequest)
		response := models.ErrorResponse{
			Success: false,
			Error:   "Command is required. Provide it via 'command' query param or JSON body.",
			Code:    http.StatusBadRequest,
		}
		json.NewEncoder(w).Encode(response)
		return
	}

	// Execute the command
	config := utils.DefaultExecutorConfig()
	output, err := utils.ExecuteCommand(command, config)

	if err != nil {
		// check if it's a "command not found" error
		if strings.Contains(err.Error(), "command not found") {
			w.WriteHeader(http.StatusNotFound)
			response := models.CommandResponse{
				Success: false,
				Error:   err.Error(),
			}
			json.NewEncoder(w).Encode(response)
			return
		}

		// check if it's a timeout error
		if strings.Contains(err.Error(), "timed out") {
			w.WriteHeader(http.StatusRequestTimeout)
			response := models.CommandResponse{
				Success: false,
				Error:   err.Error(),
			}
			json.NewEncoder(w).Encode(response)
			return
		}

		// for other errors, still return the output if available
		w.WriteHeader(http.StatusInternalServerError)
		response := models.CommandResponse{
			Success: false,
			Output:  output, // Command might have partial output before failing
			Error:   err.Error(),
		}
		json.NewEncoder(w).Encode(response)
		return
	}

	// success
	w.WriteHeader(http.StatusOK)
	response := models.CommandResponse{
		Success: true,
		Output:  output,
	}
	json.NewEncoder(w).Encode(response)
}

// extractCommand gets command from query param or JSON body
func extractCommand(r *http.Request) string {
	// first try to get from query parameter
	if cmd := r.URL.Query().Get("command"); cmd != "" {
		return cmd
	}

	// If not found in query, try JSON body
	var req models.CommandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return "" // Invalid JSON or no body
	}

	return strings.TrimSpace(req.Command)
}

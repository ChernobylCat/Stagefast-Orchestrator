package api

import (
	"encoding/json"
	"io"
	"net/http"
	"stagefast/pkg/coordinator"

	"github.com/google/go-github/v53/github"
)

type WebhookHandler struct {
	coord *coordinator.Coordinator
}

func NewWebhookHandler(coord *coordinator.Coordinator) *WebhookHandler {
	return &WebhookHandler{coord: coord}
}

func (h *WebhookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Validate secret... (omitted for MVP speed)
	
	eventType := r.Header.Get("X-GitHub-Event")
	body, _ := io.ReadAll(r.Body)

	if eventType == "pull_request" {
		var event github.PullRequestEvent
		if err := json.Unmarshal(body, &event); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		
		if event.GetAction() == "opened" {
			h.coord.HandlePROpened(r.Context(), &event)
		} else if event.GetAction() == "closed" {
			h.coord.HandlePRClosed(r.Context(), &event)
		}
	}
	w.WriteHeader(http.StatusAccepted)
}

package nyx

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type Handler struct {
	store *Store
}

func NewHandler(store *Store) http.Handler {
	return &Handler{store: store}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/healthz":
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "nyx-api"})
	case r.Method == http.MethodPost && r.URL.Path == "/api/v1/events":
		h.createEvent(w, r)
	case r.Method == http.MethodPost && r.URL.Path == "/api/v1/events/join":
		h.joinEvent(w, r)
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v1/events/"):
		h.getEvent(w, r)
	default:
		writeError(w, http.StatusNotFound, "route not found")
	}
}

func (h *Handler) createEvent(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name      string `json:"name"`
		CreatedBy string `json:"createdBy"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}

	event, participantID, err := h.store.CreateEvent(input.Name, input.CreatedBy)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"event":         event,
		"participantId": participantID,
	})
}

func (h *Handler) joinEvent(w http.ResponseWriter, r *http.Request) {
	var input struct {
		InviteCode  string `json:"inviteCode"`
		DisplayName string `json:"displayName"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}

	event, participantID, err := h.store.JoinEvent(input.InviteCode, input.DisplayName)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "event not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"event":         event,
		"participantId": participantID,
	})
}

func (h *Handler) getEvent(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/events/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusNotFound, "event not found")
		return
	}

	participantID := r.Header.Get("X-Nyx-Participant")
	if participantID == "" {
		writeError(w, http.StatusUnauthorized, "participant token required")
		return
	}

	event, err := h.store.GetEvent(id, participantID)
	if err != nil {
		writeError(w, http.StatusNotFound, "event not found")
		return
	}

	// Never expose participant tokens to other members.
	for i := range event.Participants {
		event.Participants[i].ID = ""
	}
	writeJSON(w, http.StatusOK, event)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

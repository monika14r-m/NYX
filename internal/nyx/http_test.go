package nyx

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestCreateJoinAndReadEvent(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "nyx.json"))
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(store)

	createBody := []byte(`{"name":"Test Night","createdBy":"Asha"}`)
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewReader(createBody))
	createRes := httptest.NewRecorder()
	handler.ServeHTTP(createRes, createReq)
	if createRes.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body=%s", createRes.Code, createRes.Body)
	}

	var created struct {
		Event         Event  `json:"event"`
		ParticipantID string `json:"participantId"`
	}
	if err := json.Unmarshal(createRes.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Event.ID == "" || created.Event.InviteCode == "" || created.ParticipantID == "" {
		t.Fatal("create response missing event credentials")
	}

	joinBody, _ := json.Marshal(map[string]string{
		"inviteCode":  created.Event.InviteCode,
		"displayName": "Mira",
	})
	joinReq := httptest.NewRequest(http.MethodPost, "/api/v1/events/join", bytes.NewReader(joinBody))
	joinRes := httptest.NewRecorder()
	handler.ServeHTTP(joinRes, joinReq)
	if joinRes.Code != http.StatusOK {
		t.Fatalf("join status = %d, body=%s", joinRes.Code, joinRes.Body)
	}

	readReq := httptest.NewRequest(http.MethodGet, "/api/v1/events/"+created.Event.ID, nil)
	readReq.Header.Set("X-Nyx-Participant", created.ParticipantID)
	readRes := httptest.NewRecorder()
	handler.ServeHTTP(readRes, readReq)
	if readRes.Code != http.StatusOK {
		t.Fatalf("read status = %d, body=%s", readRes.Code, readRes.Body)
	}
}

func TestEventReadRequiresParticipantToken(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "nyx.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = store.CreateEvent("Private event", "Asha")
	if err != nil {
		t.Fatal(err)
	}

	handler := NewHandler(store)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/events/not-a-real-id", nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusUnauthorized)
	}
}

package nyx

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var ErrNotFound = errors.New("event not found")

type Participant struct {
	ID          string    `json:"id"`
	DisplayName string    `json:"displayName"`
	JoinedAt    time.Time `json:"joinedAt"`
}

type Event struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	InviteCode   string        `json:"inviteCode"`
	CreatedAt    time.Time     `json:"createdAt"`
	Participants []Participant `json:"participants"`
}

type diskState struct {
	Events []Event `json:"events"`
}

type Store struct {
	mu     sync.RWMutex
	path   string
	events map[string]Event
}

func OpenStore(path string) (*Store, error) {
	s := &Store{
		path:   path,
		events: make(map[string]Event),
	}

	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("read store: %w", err)
	}
	if err == nil {
		var state diskState
		if err := json.Unmarshal(data, &state); err != nil {
			return nil, fmt.Errorf("decode store: %w", err)
		}
		for _, event := range state.Events {
			s.events[event.ID] = event
		}
	}

	return s, nil
}

func (s *Store) CreateEvent(name, owner string) (Event, string, error) {
	name = strings.TrimSpace(name)
	owner = strings.TrimSpace(owner)
	if name == "" || owner == "" {
		return Event{}, "", errors.New("event name and creator name are required")
	}

	id, err := randomHex(12)
	if err != nil {
		return Event{}, "", err
	}
	participantID, err := randomHex(24)
	if err != nil {
		return Event{}, "", err
	}
	code, err := randomHex(4)
	if err != nil {
		return Event{}, "", err
	}

	now := time.Now().UTC()
	event := Event{
		ID:         id,
		Name:       name,
		InviteCode: strings.ToUpper(code),
		CreatedAt:  now,
		Participants: []Participant{
			{
				ID:          participantID,
				DisplayName: owner,
				JoinedAt:    now,
			},
		},
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, existing := range s.events {
		if existing.InviteCode == event.InviteCode {
			return Event{}, "", errors.New("invite code collision; retry")
		}
	}

	s.events[event.ID] = event
	if err := s.persistLocked(); err != nil {
		delete(s.events, event.ID)
		return Event{}, "", err
	}

	return event, participantID, nil
}

func (s *Store) JoinEvent(code, displayName string) (Event, string, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	displayName = strings.TrimSpace(displayName)
	if code == "" || displayName == "" {
		return Event{}, "", errors.New("invite code and display name are required")
	}

	participantID, err := randomHex(24)
	if err != nil {
		return Event{}, "", err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for id, event := range s.events {
		if event.InviteCode != code {
			continue
		}

		event.Participants = append(event.Participants, Participant{
			ID:          participantID,
			DisplayName: displayName,
			JoinedAt:    time.Now().UTC(),
		})
		s.events[id] = event

		if err := s.persistLocked(); err != nil {
			event.Participants = event.Participants[:len(event.Participants)-1]
			s.events[id] = event
			return Event{}, "", err
		}

		return event, participantID, nil
	}

	return Event{}, "", ErrNotFound
}

func (s *Store) GetEvent(id, participantID string) (Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	event, ok := s.events[id]
	if !ok {
		return Event{}, ErrNotFound
	}
	for _, participant := range event.Participants {
		if participant.ID == participantID {
			return event, nil
		}
	}

	return Event{}, ErrNotFound
}

func (s *Store) persistLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o750); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	state := diskState{
		Events: make([]Event, 0, len(s.events)),
	}
	for _, event := range s.events {
		state.Events = append(state.Events, event)
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}

	return os.Rename(tmp, s.path)
}

func randomHex(size int) (string, error) {
	b := make([]byte, size)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

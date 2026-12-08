package assistant

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
)

// stored is a conversation row: the model's state and the client's events,
// secrets already forgotten.
type stored struct {
	State  agent.State `json:"state"`
	Events []Event     `json:"events"`
	Seq    int         `json:"seq"`
}

// chat returns the conversation, loading it on first use.
func (s *Service) chat(key chatKey) (*chat, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c, ok := s.chats[key]; ok {
		return c, nil
	}
	c := &chat{key: key}
	var raw string
	err := s.opts.DB.R.QueryRowContext(context.Background(),
		`SELECT state_json FROM assistant_threads WHERE user_id = ? AND owner_id = ?`, key.actorID, key.ownerID).Scan(&raw)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return nil, fmt.Errorf("assistant: load conversation: %w", err)
	default:
		var row stored
		if err := json.Unmarshal([]byte(raw), &row); err != nil {
			s.opts.Log.Warn("assistant: unreadable conversation, starting fresh", "error", err)
		} else {
			c.state, c.events, c.seq = row.State, row.Events, row.Seq
		}
	}
	s.chats[key] = c
	return c, nil
}

// save writes the conversation.
func (s *Service) save(c *chat) error {
	c.mu.Lock()
	row := stored{State: c.state.Clone(), Seq: c.seq, Events: make([]Event, len(c.events))}
	for i, event := range c.events {
		row.Events[i] = copyEvent(event)
		forgetSecret(&row.Events[i])
	}
	c.mu.Unlock()
	data, err := json.Marshal(row)
	if err != nil {
		return err
	}
	_, err = s.opts.DB.W.ExecContext(context.Background(),
		`INSERT INTO assistant_threads (user_id, owner_id, state_json) VALUES (?, ?, ?)
		 ON CONFLICT (user_id, owner_id) DO UPDATE SET state_json = excluded.state_json,
		 updated_at = strftime('%Y-%m-%dT%H:%M:%fZ','now')`,
		c.key.actorID, c.key.ownerID, string(data))
	return err
}

// reset forgets the conversation.
func (s *Service) reset(c *chat) error {
	c.mu.Lock()
	if c.cancel != nil {
		c.cancel()
	}
	c.gen++
	c.state = agent.State{}
	c.events = nil
	c.notify()
	c.mu.Unlock()
	_, err := s.opts.DB.W.ExecContext(context.Background(),
		`DELETE FROM assistant_threads WHERE user_id = ? AND owner_id = ?`, c.key.actorID, c.key.ownerID)
	return err
}

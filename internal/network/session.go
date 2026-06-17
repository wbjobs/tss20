package network

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type ClientSession struct {
	ID         string
	PlayerID   string
	PlayerName string
	Conn       *websocket.Conn
	Send       chan *Message
	mu         sync.Mutex
	lastActive time.Time
	matches    map[string]bool
}

func NewClientSession(conn *websocket.Conn, playerID, playerName string) *ClientSession {
	return &ClientSession{
		ID:         generateSessionID(),
		PlayerID:   playerID,
		PlayerName: playerName,
		Conn:       conn,
		Send:       make(chan *Message, 256),
		lastActive: time.Now(),
		matches:    make(map[string]bool),
	}
}

func (s *ClientSession) ReadPump(handler func(*ClientSession, *Message)) {
	defer func() {
		s.Conn.Close()
		close(s.Send)
	}()

	s.Conn.SetReadLimit(8192)
	s.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	s.Conn.SetPongHandler(func(string) error {
		s.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, msgBytes, err := s.Conn.ReadMessage()
		if err != nil {
			return
		}

		var msg Message
		if err := json.Unmarshal(msgBytes, &msg); err != nil {
			continue
		}

		s.lastActive = time.Now()
		handler(s, &msg)
	}
}

func (s *ClientSession) WritePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		s.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-s.Send:
			s.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				s.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			data, err := json.Marshal(message)
			if err != nil {
				return
			}

			if err := s.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}

		case <-ticker.C:
			s.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := s.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (s *ClientSession) SendMessage(msg *Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	select {
	case s.Send <- msg:
	default:
	}
}

func (s *ClientSession) JoinMatch(matchID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.matches[matchID] = true
}

func (s *ClientSession) LeaveMatch(matchID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.matches, matchID)
}

func (s *ClientSession) IsInMatch(matchID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.matches[matchID]
}

func (s *ClientSession) GetMatches() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	matches := make([]string, 0, len(s.matches))
	for m := range s.matches {
		matches = append(matches, m)
	}
	return matches
}

func (s *ClientSession) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Conn.Close()
}

func generateSessionID() string {
	b := make([]byte, 16)
	for i := range b {
		b[i] = byte(time.Now().UnixNano() % 256)
	}
	return string(b)
}

package network

import (
	"sync"
)

type SessionManager struct {
	sessions map[string]*ClientSession
	playerToSession map[string]*ClientSession
	mu       sync.RWMutex
}

func NewSessionManager() *SessionManager {
	return &SessionManager{
		sessions:        make(map[string]*ClientSession),
		playerToSession: make(map[string]*ClientSession),
	}
}

func (sm *SessionManager) AddSession(session *ClientSession) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.sessions[session.ID] = session
	if session.PlayerID != "" {
		sm.playerToSession[session.PlayerID] = session
	}
}

func (sm *SessionManager) RemoveSession(sessionID string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if session, ok := sm.sessions[sessionID]; ok {
		delete(sm.sessions, sessionID)
		if session.PlayerID != "" {
			delete(sm.playerToSession, session.PlayerID)
		}
		session.Close()
	}
}

func (sm *SessionManager) GetSession(sessionID string) (*ClientSession, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	session, ok := sm.sessions[sessionID]
	return session, ok
}

func (sm *SessionManager) GetSessionByPlayer(playerID string) (*ClientSession, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	session, ok := sm.playerToSession[playerID]
	return session, ok
}

func (sm *SessionManager) GetAllSessions() []*ClientSession {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	sessions := make([]*ClientSession, 0, len(sm.sessions))
	for _, s := range sm.sessions {
		sessions = append(sessions, s)
	}
	return sessions
}

func (sm *SessionManager) GetSessionsInMatch(matchID string) []*ClientSession {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	var sessions []*ClientSession
	for _, s := range sm.sessions {
		if s.IsInMatch(matchID) {
			sessions = append(sessions, s)
		}
	}
	return sessions
}

func (sm *SessionManager) SessionCount() int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return len(sm.sessions)
}

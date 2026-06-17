package network

import (
	"net/http"

	"github.com/gorilla/websocket"
	"tss20/internal/game"
)

type GameServer struct {
	upgrader      websocket.Upgrader
	sessionManager *SessionManager
	matchManager  *game.MatchManager
	messageHandler *MessageHandler
}

func NewGameServer(maxMatches int) *GameServer {
	server := &GameServer{
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
		sessionManager: NewSessionManager(),
		matchManager:   game.NewMatchManager(maxMatches),
	}
	server.messageHandler = NewMessageHandler(server, server.matchManager)
	return server
}

func (s *GameServer) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	session := NewClientSession(conn, "", "")

	go session.WritePump()
	go func() {
		session.ReadPump(s.messageHandler.HandleMessage)
		s.handleDisconnect(session)
	}()
}

func (s *GameServer) handleDisconnect(session *ClientSession) {
	matches := session.GetMatches()
	for _, matchID := range matches {
		session.LeaveMatch(matchID)
	}
	s.sessionManager.RemoveSession(session.ID)
}

func (s *GameServer) BroadcastToMatch(matchID string, msg *Message) {
	sessions := s.sessionManager.GetSessionsInMatch(matchID)
	for _, session := range sessions {
		session.SendMessage(msg)
	}
}

func (s *GameServer) BroadcastToAll(msg *Message) {
	sessions := s.sessionManager.GetAllSessions()
	for _, session := range sessions {
		session.SendMessage(msg)
	}
}

func (s *GameServer) SendToPlayer(playerID string, msg *Message) {
	if session, ok := s.sessionManager.GetSessionByPlayer(playerID); ok {
		session.SendMessage(msg)
	}
}

func (s *GameServer) GetMatchManager() *game.MatchManager {
	return s.matchManager
}

func (s *GameServer) GetSessionManager() *SessionManager {
	return s.sessionManager
}

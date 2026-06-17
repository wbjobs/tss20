package game

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"tss20/internal/ai"
	"tss20/internal/components"
	"tss20/internal/hexgrid"
	"tss20/internal/replay"
	"tss20/internal/storage"
)

type MatchManager struct {
	matches        map[string]*Match
	extendedMatches map[string]*MatchExtended
	mu             sync.RWMutex
	maxMatches     int
	mongoStore     *storage.MongoStore
}

func NewMatchManager(maxMatches int) *MatchManager {
	return &MatchManager{
		matches:         make(map[string]*Match),
		extendedMatches: make(map[string]*MatchExtended),
		maxMatches:      maxMatches,
	}
}

func (mm *MatchManager) SetMongoStore(store *storage.MongoStore) {
	mm.mongoStore = store
}

func generateMatchID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (mm *MatchManager) CreateMatch(player1, player2 string, gridWidth, gridHeight int, turnTimeout time.Duration) (*Match, error) {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	if len(mm.matches) >= mm.maxMatches {
		return nil, ErrTooManyMatches
	}

	matchID := generateMatchID()

	config := MatchConfig{
		ID:         matchID,
		Players: []PlayerInfo{
			{ID: player1, Name: "Player1", Connected: true},
			{ID: player2, Name: "Player2", Connected: true},
		},
		GridWidth:   gridWidth,
		GridHeight:  gridHeight,
		TurnTimeout: turnTimeout,
	}

	match := NewMatch(config)
	mm.matches[matchID] = match

	return match, nil
}

func (mm *MatchManager) GetMatch(matchID string) (*Match, bool) {
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	match, ok := mm.matches[matchID]
	return match, ok
}

func (mm *MatchManager) RemoveMatch(matchID string) {
	mm.mu.Lock()
	defer mm.mu.Unlock()
	if match, ok := mm.matches[matchID]; ok {
		match.Stop()
		delete(mm.matches, matchID)
	}
}

func (mm *MatchManager) ListMatches() []*Match {
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	matches := make([]*Match, 0, len(mm.matches))
	for _, m := range mm.matches {
		matches = append(matches, m)
	}
	return matches
}

func (mm *MatchManager) CleanupFinishedMatches() int {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	removed := 0
	for id, match := range mm.matches {
		if match.GetStatus() == MatchStatusFinished {
			match.Stop()
			delete(mm.matches, id)
			removed++
		}
	}
	return removed
}

func (mm *MatchManager) GetActiveMatchCount() int {
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	count := 0
	for _, match := range mm.matches {
		if match.GetStatus() == MatchStatusPlaying {
			count++
		}
	}
	return count
}

func (mm *MatchManager) SetupDefaultMatch(match *Match) {
	player1 := match.Config.Players[0].ID
	player2 := match.Config.Players[1].ID

	match.Grid.SetTerrain(hexgrid.HexCoord{Q: 2, R: 2}, hexgrid.TerrainForest)
	match.Grid.SetTerrain(hexgrid.HexCoord{Q: 3, R: 3}, hexgrid.TerrainForest)
	match.Grid.SetTerrain(hexgrid.HexCoord{Q: 4, R: 2}, hexgrid.TerrainForest)
	match.Grid.SetTerrain(hexgrid.HexCoord{Q: 2, R: 4}, hexgrid.TerrainMountain)
	match.Grid.SetTerrain(hexgrid.HexCoord{Q: 5, R: 3}, hexgrid.TerrainMountain)
	match.Grid.SetTerrain(hexgrid.HexCoord{Q: 3, R: 5}, hexgrid.TerrainWater)
	match.Grid.SetTerrain(hexgrid.HexCoord{Q: 4, R: 5}, hexgrid.TerrainWater)
	match.Grid.SetTerrain(hexgrid.HexCoord{Q: 1, R: 1}, hexgrid.TerrainRoad)
	match.Grid.SetTerrain(hexgrid.HexCoord{Q: 2, R: 1}, hexgrid.TerrainRoad)
	match.Grid.SetTerrain(hexgrid.HexCoord{Q: 6, R: 6}, hexgrid.TerrainCastle)
	match.Grid.SetTerrain(hexgrid.HexCoord{Q: 0, R: 0}, hexgrid.TerrainCastle)

	match.AddUnit(player1, "warrior", hexgrid.HexCoord{Q: 0, R: 1}, components.GetUnitTemplate("warrior"))
	match.AddUnit(player1, "archer", hexgrid.HexCoord{Q: 1, R: 0}, components.GetUnitTemplate("archer"))
	match.AddUnit(player1, "mage", hexgrid.HexCoord{Q: 0, R: 2}, components.GetUnitTemplate("mage"))

	match.AddUnit(player2, "knight", hexgrid.HexCoord{Q: 7, R: 6}, components.GetUnitTemplate("knight"))
	match.AddUnit(player2, "archer", hexgrid.HexCoord{Q: 6, R: 7}, components.GetUnitTemplate("archer"))
	match.AddUnit(player2, "healer", hexgrid.HexCoord{Q: 7, R: 5}, components.GetUnitTemplate("healer"))
}

var ErrTooManyMatches = &MatchManagerError{Message: "too many active matches"}

type MatchManagerError struct {
	Message string
}

func (e *MatchManagerError) Error() string {
	return e.Message
}

type CreateAIMatchRequest struct {
	HumanPlayerID   string
	HumanPlayerName string
	AIDifficulty    ai.AIDifficulty
	GridWidth        int
	GridHeight       int
	TurnTimeout      time.Duration
	EnableReplay     bool
}

func (mm *MatchManager) CreateAIMatch(req CreateAIMatchRequest) (*MatchExtended, error) {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	if len(mm.matches)+len(mm.extendedMatches) >= mm.maxMatches {
		return nil, ErrTooManyMatches
	}

	matchID := generateMatchID()
	aiPlayerID := "ai_" + matchID[:8]

	config := MatchConfig{
		ID: matchID,
		Players: []PlayerInfo{
			{ID: req.HumanPlayerID, Name: req.HumanPlayerName, Connected: true},
			{ID: aiPlayerID, Name: "AI对手", Connected: false},
		},
		GridWidth:   req.GridWidth,
		GridHeight:  req.GridHeight,
		TurnTimeout: req.TurnTimeout,
	}

	aiPlayers := map[string]ai.AIDifficulty{
		aiPlayerID: req.AIDifficulty,
	}

	ext := NewMatchExtended(config, req.EnableReplay, aiPlayers)

	mm.extendedMatches[matchID] = ext
	mm.matches[matchID] = ext.Match

	return ext, nil
}

func (mm *MatchManager) CreateMatchWithReplay(player1, player2 string, gridWidth, gridHeight int, turnTimeout time.Duration, enableReplay bool) (*MatchExtended, error) {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	if len(mm.matches)+len(mm.extendedMatches) >= mm.maxMatches {
		return nil, ErrTooManyMatches
	}

	matchID := generateMatchID()

	config := MatchConfig{
		ID: matchID,
		Players: []PlayerInfo{
			{ID: player1, Name: "Player1", Connected: true},
			{ID: player2, Name: "Player2", Connected: true},
		},
		GridWidth:   gridWidth,
		GridHeight:  gridHeight,
		TurnTimeout: turnTimeout,
	}

	ext := NewMatchExtended(config, enableReplay, nil)

	mm.extendedMatches[matchID] = ext
	mm.matches[matchID] = ext.Match

	return ext, nil
}

func (mm *MatchManager) GetExtendedMatch(matchID string) (*MatchExtended, bool) {
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	ext, ok := mm.extendedMatches[matchID]
	return ext, ok
}

func (mm *MatchManager) SaveReplay(matchID string) (*replay.BattleReplay, error) {
	ext, ok := mm.GetExtendedMatch(matchID)
	if !ok {
		return nil, &MatchManagerError{Message: "match not found"}
	}

	replayData := ext.BuildReplay()
	if replayData == nil {
		return nil, &MatchManagerError{Message: "replay not enabled for this match"}
	}

	if mm.mongoStore != nil {
		compressed, err := replay.CompressReplay(replayData)
		if err != nil {
			return nil, err
		}
		if err := mm.mongoStore.SaveReplay(compressed); err != nil {
			return nil, err
		}
	}

	return replayData, nil
}

func (mm *MatchManager) GetReplay(matchID string) (*replay.BattleReplay, error) {
	if mm.mongoStore == nil {
		ext, ok := mm.GetExtendedMatch(matchID)
		if !ok {
			return nil, &MatchManagerError{Message: "replay not found"}
		}
		r := ext.BuildReplay()
		if r == nil {
			return nil, &MatchManagerError{Message: "replay not enabled"}
		}
		return r, nil
	}

	return mm.mongoStore.GetReplay(matchID)
}

func (mm *MatchManager) RemoveMatch(matchID string) {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	if ext, ok := mm.extendedMatches[matchID]; ok {
		if mm.mongoStore != nil && ext.GetRecorder() != nil {
			replayData := ext.BuildReplay()
			if replayData != nil {
				compressed, err := replay.CompressReplay(replayData)
				if err == nil {
					mm.mongoStore.SaveReplay(compressed)
				}
			}
		}
		ext.Stop()
		delete(mm.extendedMatches, matchID)
	}

	if match, ok := mm.matches[matchID]; ok {
		match.Stop()
		delete(mm.matches, matchID)
	}
}

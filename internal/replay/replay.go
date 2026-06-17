package replay

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io/ioutil"
	"time"

	"tss20/internal/ecs"
	"tss20/internal/hexgrid"
)

type UnitSnapshot struct {
	EntityID      ecs.EntityID       `json:"eid"`
	PlayerID      string             `json:"pid"`
	UnitType      string             `json:"type"`
	Position      hexgrid.HexCoord   `json:"pos"`
	MaxHP         int                `json:"mhp"`
	CurrentHP     int                `json:"chp"`
	AttackPower   int                `json:"atk"`
	CurrentMove   int                `json:"cmv"`
	HasMoved      bool               `json:"hmv"`
	HasAttacked   bool               `json:"hat"`
	Attribute     int                `json:"attr"`
}

type FrameSnapshot struct {
	FrameNumber   int            `json:"fn"`
	Timestamp     int64          `json:"ts"`
	TurnNumber    int            `json:"tn"`
	CurrentPlayer string         `json:"cp"`
	Units         []UnitSnapshot `json:"us"`
	IsKeyFrame    bool           `json:"kf"`
}

type ReplayEvent struct {
	FrameNumber int         `json:"fn"`
	Timestamp   int64       `json:"ts"`
	EventType   int         `json:"et"`
	Payload     interface{} `json:"pl"`
}

type BattleReplay struct {
	ReplayID     string            `json:"rid"`
	MatchID      string            `json:"mid"`
	Players      []string          `json:"ps"`
	PlayerNames  map[string]string `json:"pn"`
	GridWidth    int               `json:"gw"`
	GridHeight   int               `json:"gh"`
	Winner       string            `json:"wn"`
	WinReason    string            `json:"wr"`
	StartTime    int64             `json:"st"`
	EndTime      int64             `json:"et"`
	TotalTurns   int               `json:"tt"`
	TotalFrames  int               `json:"tf"`
	KeyFrames    []FrameSnapshot   `json:"kfs"`
	Events       []ReplayEvent     `json:"evs"`
	DurationMs   int64             `json:"dm"`
}

type CompressedReplay struct {
	ReplayID    string `bson:"_id,omitempty"`
	MatchID     string `bson:"match_id"`
	Data        []byte `bson:"data"`
	Compression string `bson:"compression"`
	Size        int    `bson:"size"`
	CreatedAt   int64  `bson:"created_at"`
}

type FrameRecorder struct {
	matchID      string
	gridWidth    int
	gridHeight   int
	players      []string
	playerNames  map[string]string
	keyFrames    []FrameSnapshot
	events       []ReplayEvent
	frameCounter int
	lastKeyFrame int
	keyInterval  int
	startTime    int64
}

func NewFrameRecorder(matchID string, gridWidth, gridHeight int, players []string, playerNames map[string]string) *FrameRecorder {
	return &FrameRecorder{
		matchID:     matchID,
		gridWidth:   gridWidth,
		gridHeight:  gridHeight,
		players:     players,
		playerNames: playerNames,
		keyFrames:   make([]FrameSnapshot, 0),
		events:      make([]ReplayEvent, 0),
		keyInterval: 30,
		startTime:   time.Now().UnixMilli(),
	}
}

func (r *FrameRecorder) RecordKeyFrame(turnNumber int, currentPlayer string, units []UnitSnapshot) {
	r.frameCounter++
	frame := FrameSnapshot{
		FrameNumber:   r.frameCounter,
		Timestamp:     time.Now().UnixMilli() - r.startTime,
		TurnNumber:    turnNumber,
		CurrentPlayer: currentPlayer,
		Units:         units,
		IsKeyFrame:    true,
	}
	r.keyFrames = append(r.keyFrames, frame)
	r.lastKeyFrame = r.frameCounter
}

func (r *FrameRecorder) RecordEvent(eventType int, payload interface{}) {
	r.frameCounter++
	ev := ReplayEvent{
		FrameNumber: r.frameCounter,
		Timestamp:   time.Now().UnixMilli() - r.startTime,
		EventType:   eventType,
		Payload:     payload,
	}
	r.events = append(r.events, ev)
}

func (r *FrameRecorder) ShouldRecordKeyFrame() bool {
	return r.frameCounter-r.lastKeyFrame >= r.keyInterval
}

func (r *FrameRecorder) BuildReplay(winner, winReason string, totalTurns int) *BattleReplay {
	endTime := time.Now().UnixMilli()
	return &BattleReplay{
		ReplayID:    r.matchID,
		MatchID:     r.matchID,
		Players:     r.players,
		PlayerNames: r.playerNames,
		GridWidth:   r.gridWidth,
		GridHeight:  r.gridHeight,
		Winner:      winner,
		WinReason:   winReason,
		StartTime:   r.startTime,
		EndTime:     endTime,
		TotalTurns:  totalTurns,
		TotalFrames: r.frameCounter,
		KeyFrames:   r.keyFrames,
		Events:      r.events,
		DurationMs:  endTime - r.startTime,
	}
}

func CompressReplay(replay *BattleReplay) (*CompressedReplay, error) {
	data, err := json.Marshal(replay)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	gzipWriter := gzip.NewWriter(&buf)
	if _, err := gzipWriter.Write(data); err != nil {
		return nil, err
	}
	if err := gzipWriter.Close(); err != nil {
		return nil, err
	}

	return &CompressedReplay{
		ReplayID:    replay.ReplayID,
		MatchID:     replay.MatchID,
		Data:        buf.Bytes(),
		Compression: "gzip",
		Size:        buf.Len(),
		CreatedAt:   time.Now().UnixMilli(),
	}, nil
}

func DecompressReplay(compressed *CompressedReplay) (*BattleReplay, error) {
	buf := bytes.NewBuffer(compressed.Data)
	gzipReader, err := gzip.NewReader(buf)
	if err != nil {
		return nil, err
	}
	defer gzipReader.Close()

	data, err := ioutil.ReadAll(gzipReader)
	if err != nil {
		return nil, err
	}

	var replay BattleReplay
	if err := json.Unmarshal(data, &replay); err != nil {
		return nil, err
	}

	return &replay, nil
}

type ReplayPlayer struct {
	replay       *BattleReplay
	currentFrame int
	currentIndex int
}

func NewReplayPlayer(replay *BattleReplay) *ReplayPlayer {
	return &ReplayPlayer{
		replay:       replay,
		currentFrame: 0,
		currentIndex: 0,
	}
}

func (rp *ReplayPlayer) GetFrameByNumber(targetFrame int) *FrameSnapshot {
	return rp.GetFrameAt(targetFrame)
}

func (rp *ReplayPlayer) GetFrameAt(targetFrame int) *FrameSnapshot {
	var closest *FrameSnapshot
	for i := range rp.replay.KeyFrames {
		if rp.replay.KeyFrames[i].FrameNumber <= targetFrame {
			closest = &rp.replay.KeyFrames[i]
		} else {
			break
		}
	}
	return closest
}

func (rp *ReplayPlayer) GetFrameByTimestamp(targetMs int64) *FrameSnapshot {
	var closest *FrameSnapshot
	for i := range rp.replay.KeyFrames {
		if rp.replay.KeyFrames[i].Timestamp <= targetMs {
			closest = &rp.replay.KeyFrames[i]
		} else {
			break
		}
	}
	return closest
}

func (rp *ReplayPlayer) GetEventsInRange(startFrame, endFrame int) []ReplayEvent {
	var result []ReplayEvent
	for _, ev := range rp.replay.Events {
		if ev.FrameNumber >= startFrame && ev.FrameNumber <= endFrame {
			result = append(result, ev)
		}
		if ev.FrameNumber > endFrame {
			break
		}
	}
	return result
}

func (rp *ReplayPlayer) GetEventsUpToFrame(endFrame int) []ReplayEvent {
	return rp.GetEventsInRange(0, endFrame)
}

func (rp *ReplayPlayer) GetEventsUpToTimestamp(targetMs int64) []ReplayEvent {
	var result []ReplayEvent
	for _, ev := range rp.replay.Events {
		if ev.Timestamp <= targetMs {
			result = append(result, ev)
		} else {
			break
		}
	}
	return result
}

func (rp *ReplayPlayer) GetTotalFrames() int {
	return rp.replay.TotalFrames
}

func (rp *ReplayPlayer) GetDurationMs() int64 {
	return rp.replay.DurationMs
}

func (rp *ReplayPlayer) GetReplayInfo() map[string]interface{} {
	return map[string]interface{}{
		"replay_id":    rp.replay.ReplayID,
		"match_id":     rp.replay.MatchID,
		"players":      rp.replay.Players,
		"player_names": rp.replay.PlayerNames,
		"winner":       rp.replay.Winner,
		"win_reason":   rp.replay.WinReason,
		"total_turns":  rp.replay.TotalTurns,
		"total_frames": rp.replay.TotalFrames,
		"duration_ms":  rp.replay.DurationMs,
		"grid_width":   rp.replay.GridWidth,
		"grid_height":  rp.replay.GridHeight,
	}
}

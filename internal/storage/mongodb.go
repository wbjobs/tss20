package storage

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"tss20/internal/config"
	"tss20/internal/ecs"
	"tss20/internal/replay"
	"tss20/internal/systems"
)

type BattleEvent struct {
	Timestamp time.Time   `bson:"timestamp"`
	Event     int         `bson:"event"`
	Payload   interface{} `bson:"payload"`
}

type BattleReport struct {
	ID           string        `bson:"_id,omitempty"`
	MatchID      string        `bson:"match_id"`
	Players      []string      `bson:"players"`
	PlayerNames  map[string]string `bson:"player_names"`
	Winner       string        `bson:"winner"`
	WinReason    string        `bson:"win_reason"`
	StartTime    time.Time     `bson:"start_time"`
	EndTime      time.Time     `bson:"end_time"`
	TotalTurns   int           `bson:"total_turns"`
	Events       []BattleEvent `bson:"events"`
	CreatedAt    time.Time     `bson:"created_at"`
}

type MongoStore struct {
	client           *mongo.Client
	database         *mongo.Database
	collection       *mongo.Collection
	replayCollection *mongo.Collection
	ctx              context.Context
}

func NewMongoStore(cfg *config.MongoDBConfig) (*MongoStore, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.URI))
	if err != nil {
		return nil, err
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	database := client.Database(cfg.Database)
	collection := database.Collection(cfg.BattleReportsCollection)
	replayCollection := database.Collection("battle_replays")

	return &MongoStore{
		client:           client,
		database:         database,
		collection:       collection,
		replayCollection: replayCollection,
		ctx:              context.Background(),
	}, nil
}

func (m *MongoStore) SaveBattleReport(report *BattleReport) error {
	report.CreatedAt = time.Now()
	_, err := m.collection.InsertOne(m.ctx, report)
	return err
}

func (m *MongoStore) GetBattleReport(matchID string) (*BattleReport, error) {
	var report BattleReport
	err := m.collection.FindOne(m.ctx, bson.M{"match_id": matchID}).Decode(&report)
	if err != nil {
		return nil, err
	}
	return &report, nil
}

func (m *MongoStore) GetBattleReportsByPlayer(playerID string, limit int64) ([]BattleReport, error) {
	opts := options.Find().SetSort(bson.M{"created_at": -1}).SetLimit(limit)
	cursor, err := m.collection.Find(m.ctx, bson.M{"players": playerID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(m.ctx)

	var reports []BattleReport
	if err := cursor.All(m.ctx, &reports); err != nil {
		return nil, err
	}
	return reports, nil
}

func (m *MongoStore) GetRecentBattleReports(limit int64) ([]BattleReport, error) {
	opts := options.Find().SetSort(bson.M{"created_at": -1}).SetLimit(limit)
	cursor, err := m.collection.Find(m.ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(m.ctx)

	var reports []BattleReport
	if err := cursor.All(m.ctx, &reports); err != nil {
		return nil, err
	}
	return reports, nil
}

func (m *MongoStore) DeleteBattleReport(matchID string) error {
	_, err := m.collection.DeleteOne(m.ctx, bson.M{"match_id": matchID})
	return err
}

func (m *MongoStore) Close() error {
	ctx, cancel := context.WithTimeout(m.ctx, 5*time.Second)
	defer cancel()
	return m.client.Disconnect(ctx)
}

type BattleReportBuilder struct {
	report *BattleReport
}

func NewBattleReportBuilder(matchID string, players []string, playerNames map[string]string) *BattleReportBuilder {
	return &BattleReportBuilder{
		report: &BattleReport{
			MatchID:     matchID,
			Players:     players,
			PlayerNames: playerNames,
			StartTime:   time.Now(),
			Events:      make([]BattleEvent, 0),
		},
	}
}

func (b *BattleReportBuilder) AddEvent(event ecs.Event) {
	b.report.Events = append(b.report.Events, BattleEvent{
		Timestamp: time.Now(),
		Event:     int(event.Type),
		Payload:   event.Payload,
	})
}

func (b *BattleReportBuilder) SetResult(winner string, reason string, totalTurns int) {
	b.report.Winner = winner
	b.report.WinReason = reason
	b.report.EndTime = time.Now()
	b.report.TotalTurns = totalTurns
}

func (b *BattleReportBuilder) Build() *BattleReport {
	return b.report
}

type BattleEventListener struct {
	builder *BattleReportBuilder
}

func NewBattleEventListener(builder *BattleReportBuilder) *BattleEventListener {
	return &BattleEventListener{builder: builder}
}

func (l *BattleEventListener) HandleEvent(event ecs.Event) {
	l.builder.AddEvent(event)
}

func (l *BattleEventListener) OnGameEnded(payload systems.GameEndEventPayload, totalTurns int) {
	l.builder.SetResult(payload.WinnerPlayerID, payload.Reason, totalTurns)
}

func (m *MongoStore) SaveReplay(replayData *replay.CompressedReplay) error {
	_, err := m.replayCollection.InsertOne(m.ctx, replayData)
	return err
}

func (m *MongoStore) GetCompressedReplay(replayID string) (*replay.CompressedReplay, error) {
	var compressed replay.CompressedReplay
	err := m.replayCollection.FindOne(m.ctx, bson.M{"_id": replayID}).Decode(&compressed)
	if err != nil {
		return nil, err
	}
	return &compressed, nil
}

func (m *MongoStore) GetCompressedReplayByMatch(matchID string) (*replay.CompressedReplay, error) {
	var compressed replay.CompressedReplay
	err := m.replayCollection.FindOne(m.ctx, bson.M{"match_id": matchID}).Decode(&compressed)
	if err != nil {
		return nil, err
	}
	return &compressed, nil
}

func (m *MongoStore) GetReplay(replayID string) (*replay.BattleReplay, error) {
	compressed, err := m.GetCompressedReplay(replayID)
	if err != nil {
		return nil, err
	}
	return replay.DecompressReplay(compressed)
}

func (m *MongoStore) GetReplayByMatch(matchID string) (*replay.BattleReplay, error) {
	compressed, err := m.GetCompressedReplayByMatch(matchID)
	if err != nil {
		return nil, err
	}
	return replay.DecompressReplay(compressed)
}

func (m *MongoStore) ListReplays(limit int64) ([]replay.CompressedReplay, error) {
	opts := options.Find().SetSort(bson.M{"created_at": -1}).SetLimit(limit)
	cursor, err := m.replayCollection.Find(m.ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(m.ctx)

	var replays []replay.CompressedReplay
	if err := cursor.All(m.ctx, &replays); err != nil {
		return nil, err
	}
	return replays, nil
}

func (m *MongoStore) ListReplaysByPlayer(playerID string, limit int64) ([]replay.CompressedReplay, error) {
	opts := options.Find().SetSort(bson.M{"created_at": -1}).SetLimit(limit)
	cursor, err := m.replayCollection.Find(m.ctx, bson.M{
		"$or": []bson.M{
			{"player_0": playerID},
			{"player_1": playerID},
		},
	}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(m.ctx)

	var replays []replay.CompressedReplay
	if err := cursor.All(m.ctx, &replays); err != nil {
		return nil, err
	}
	return replays, nil
}

func (m *MongoStore) DeleteReplay(replayID string) error {
	_, err := m.replayCollection.DeleteOne(m.ctx, bson.M{"_id": replayID})
	return err
}

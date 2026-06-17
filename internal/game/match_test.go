package game

import (
	"sync"
	"testing"
	"time"

	"tss20/internal/components"
	"tss20/internal/ecs"
	"tss20/internal/hexgrid"
)

func TestMatchConcurrency(t *testing.T) {
	config := MatchConfig{
		ID:          "test_concurrent",
		GridWidth:   8,
		GridHeight:  8,
		TurnTimeout: 60 * time.Second,
		Players: []PlayerInfo{
			{ID: "player1", Name: "P1", Connected: true},
			{ID: "player2", Name: "P2", Connected: true},
		},
	}

	match := NewMatch(config)

	match.AddUnit("player1", "warrior", hexgrid.HexCoord{Q: 0, R: 0}, components.GetUnitTemplate("warrior"))
	match.AddUnit("player2", "knight", hexgrid.HexCoord{Q: 7, R: 7}, components.GetUnitTemplate("knight"))

	match.Start()
	defer match.Stop()

	time.Sleep(100 * time.Millisecond)

	var wg sync.WaitGroup
	actions := 50

	for i := 0; i < actions; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			player := "player1"
			if id%2 == 1 {
				player = "player2"
			}

			q := id % 5
			r := (id + 1) % 5
			if player == "player2" {
				q = 7 - q
				r = 7 - r
			}

			action := Action{
				Type:        ActionTypeMove,
				PlayerID:    player,
				EntityID:    1,
				TargetCoord: hexgrid.HexCoord{Q: q, R: r},
				Timestamp:   time.Now(),
			}
			if player == "player2" {
				action.EntityID = 2
			}

			match.SubmitAction(action)

			units := match.GetAllUnits()
			_ = len(units)

			if player == "player1" {
				reachable, _ := match.GetReachableCells(1, player)
				_ = reachable
			}

			match.GetStatus()
			match.GetTurnNumber()
		}(i)
	}

	wg.Wait()

	time.Sleep(200 * time.Millisecond)

	units := match.GetAllUnits()
	t.Logf("Final unit count: %d", len(units))

	if match.GetStatus() == MatchStatusFinished {
		t.Log("Match finished normally")
	}
}

func TestMatchActorModel(t *testing.T) {
	config := MatchConfig{
		ID:          "test_actor",
		GridWidth:   6,
		GridHeight:  6,
		TurnTimeout: 60 * time.Second,
		Players: []PlayerInfo{
			{ID: "p1", Name: "P1", Connected: true},
			{ID: "p2", Name: "P2", Connected: true},
		},
	}

	match := NewMatch(config)
	match.AddUnit("p1", "warrior", hexgrid.HexCoord{Q: 0, R: 0}, components.GetUnitTemplate("warrior"))
	match.AddUnit("p2", "archer", hexgrid.HexCoord{Q: 5, R: 5}, components.GetUnitTemplate("archer"))

	match.Start()
	defer match.Stop()

	time.Sleep(100 * time.Millisecond)

	var wg sync.WaitGroup
	iterations := 100

	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			_ = match.GetAllUnits()
			_ = match.GetStatus()
			_ = match.GetTurnNumber()
			_ = match.GetCurrentPlayer()

			reachable, _ := match.GetReachableCells(1, "p1")
			_ = reachable

			attackable, _ := match.GetAttackableTargets(1, "p1")
			_ = attackable
		}()
	}

	wg.Wait()

	t.Log("Actor model concurrency test passed")
}

func BenchmarkMatchActionThroughput(b *testing.B) {
	config := MatchConfig{
		ID:          "bench_match",
		GridWidth:   10,
		GridHeight:  10,
		TurnTimeout: 3600 * time.Second,
		Players: []PlayerInfo{
			{ID: "p1", Name: "P1", Connected: true},
			{ID: "p2", Name: "P2", Connected: true},
		},
	}

	match := NewMatch(config)
	match.AddUnit("p1", "warrior", hexgrid.HexCoord{Q: 0, R: 0}, components.GetUnitTemplate("warrior"))
	match.AddUnit("p2", "knight", hexgrid.HexCoord{Q: 9, R: 9}, components.GetUnitTemplate("knight"))

	match.Start()
	defer match.Stop()

	time.Sleep(50 * time.Millisecond)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		q := i % 4
		r := (i + 2) % 4
		action := Action{
			Type:        ActionTypeMove,
			PlayerID:    "p1",
			EntityID:    1,
			TargetCoord: hexgrid.HexCoord{Q: q, R: r},
			Timestamp:   time.Now(),
		}
		match.SubmitAction(action)
	}
}

func TestMatchDataRace(t *testing.T) {
	config := MatchConfig{
		ID:          "race_test",
		GridWidth:   8,
		GridHeight:  8,
		TurnTimeout: 3600 * time.Second,
		Players: []PlayerInfo{
			{ID: "p1", Name: "P1", Connected: true},
			{ID: "p2", Name: "P2", Connected: true},
		},
	}

	match := NewMatch(config)

	for i := 0; i < 5; i++ {
		match.AddUnit("p1", "warrior", hexgrid.HexCoord{Q: i, R: 0}, components.GetUnitTemplate("warrior"))
	}
	for i := 0; i < 5; i++ {
		match.AddUnit("p2", "knight", hexgrid.HexCoord{Q: 7 - i, R: 7}, components.GetUnitTemplate("knight"))
	}

	match.Start()
	defer match.Stop()

	time.Sleep(100 * time.Millisecond)

	var wg sync.WaitGroup
	workers := 20

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			player := "p1"
			if workerID%2 == 0 {
				player = "p2"
			}

			for i := 0; i < 50; i++ {
				entityID := ecs.EntityID((workerID%5 + 1))
				if player == "p2" {
					entityID = ecs.EntityID(6 + (workerID % 5))
				}

				units := match.GetAllUnits()
				_ = units

				reachable, ok := match.GetReachableCells(entityID, player)
				if ok && len(reachable) > 1 {
					for coord := range reachable {
						action := Action{
							Type:        ActionTypeMove,
							PlayerID:    player,
							EntityID:    entityID,
							TargetCoord: coord,
							Timestamp:   time.Now(),
						}
						match.SubmitAction(action)
						break
					}
				}

				attackable, _ := match.GetAttackableTargets(entityID, player)
				if len(attackable) > 0 {
					action := Action{
						Type:      ActionTypeAttack,
						PlayerID:  player,
						EntityID:  entityID,
						TargetID:  attackable[0],
						Timestamp: time.Now(),
					}
					match.SubmitAction(action)
				}

				_ = match.GetStatus()
				_ = match.GetTurnNumber()
			}
		}(w)
	}

	wg.Wait()

	time.Sleep(500 * time.Millisecond)

	units := match.GetAllUnits()
	t.Logf("Final units: %d", len(units))
	t.Log("Data race test completed - run with -race flag to verify")
}

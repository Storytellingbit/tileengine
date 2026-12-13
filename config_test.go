package tileengine

import (
	"testing"
)

func TestDefaultGameConfig(t *testing.T) {
	config := DefaultGameConfig()

	if config.MaxPlayers != 5 {
		t.Errorf("Expected MaxPlayers to be 5, got %d", config.MaxPlayers)
	}
	if config.MeeplesPerPlayer != 7 {
		t.Errorf("Expected MeeplesPerPlayer to be 7, got %d", config.MeeplesPerPlayer)
	}
	if config.TileLookahead != 1 {
		t.Errorf("Expected TileLookahead to be 1, got %d", config.TileLookahead)
	}
}

func TestNewGameBoardWithConfig(t *testing.T) {
	customConfig := GameConfig{
		MaxPlayers:       3,
		MeeplesPerPlayer: 5,
		TileLookahead:    3,
		TileCatalogID:    StarterCatalogID,
	}

	board := NewGameBoardWithConfig("creator123", customConfig)

	if board.Config.MaxPlayers != 3 {
		t.Errorf("Expected MaxPlayers to be 3, got %d", board.Config.MaxPlayers)
	}
	if board.Config.MeeplesPerPlayer != 5 {
		t.Errorf("Expected MeeplesPerPlayer to be 5, got %d", board.Config.MeeplesPerPlayer)
	}
	if board.Config.TileLookahead != 3 {
		t.Errorf("Expected TileLookahead to be 3, got %d", board.Config.TileLookahead)
	}
}

func TestAddPlayerWithCustomMeeples(t *testing.T) {
	customConfig := GameConfig{
		MaxPlayers:       5,
		MeeplesPerPlayer: 10,
		TileLookahead:    1,
		TileCatalogID:    StarterCatalogID,
	}
	board := NewGameBoardWithConfig("creator123", customConfig)

	err := board.AddPlayer("p1", "Alice")
	if err != nil {
		t.Errorf("Failed to add player: %v", err)
	}

	player := board.Players["p1"]
	if player.ID != "p1" {
		t.Errorf("Expected ID to be 'p1', got %s", player.ID)
	}
	if player.Name != "Alice" {
		t.Errorf("Expected Name to be 'Alice', got %s", player.Name)
	}
	if player.InGameScore != 0 {
		t.Errorf("Expected InGameScore to be 0, got %d", player.InGameScore)
	}
	if player.Meeples != 10 {
		t.Errorf("Expected 10 meeples, got %d", player.Meeples)
	}
	if player.Color == "" {
		t.Error("Expected player to have a color assigned")
	}
}

func TestConfigurableMaxPlayers(t *testing.T) {
	customConfig := GameConfig{
		MaxPlayers:       2,
		MeeplesPerPlayer: 7,
		TileLookahead:    1,
		TileCatalogID:    StarterCatalogID,
	}

	board := NewGameBoardWithConfig("creator123", customConfig)

	// Should be able to add 2 players
	err1 := board.AddPlayer("p1", "Alice")
	if err1 != nil {
		t.Errorf("Should be able to add first player: %v", err1)
	}

	err2 := board.AddPlayer("p2", "Bob")
	if err2 != nil {
		t.Errorf("Should be able to add second player: %v", err2)
	}

	// Should fail to add third player
	err3 := board.AddPlayer("p3", "Charlie")
	if err3 == nil {
		t.Error("Should not be able to add third player when MaxPlayers is 2")
	}
}

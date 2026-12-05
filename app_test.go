package main

import (
	"embed"
	"testing"

	"silo40/internal/model"
)

func TestValidatePlayerProfession(t *testing.T) {
	for _, profession := range []string{"Medical", "Supply", "Mechanical", "Agricultural"} {
		if err := validatePlayerProfession(profession); err != nil {
			t.Errorf("expected %q to remain selectable: %v", profession, err)
		}
	}

	for _, profession := range []string{"Mayor", "Police", "IT", "Judicial", "Mines", "", "it"} {
		app := &App{}
		_, err := app.CreateGame(model.CreateGameRequest{Profession: profession})
		if err == nil {
			t.Errorf("expected %q to be rejected before touching game service", profession)
		}
	}
}

func TestHasActiveGameBeforeStartup(t *testing.T) {
	app := &App{}
	active, err := app.HasActiveGame()
	if err != nil {
		t.Fatalf("pre-startup query returned an error: %v", err)
	}
	if active {
		t.Fatal("pre-startup query must report no active game")
	}
}

func TestHasActiveGameWaitsForStartupReady(t *testing.T) {
	app := NewApp(embed.FS{})
	result := make(chan error, 1)
	go func() {
		_, err := app.HasActiveGame()
		result <- err
	}()
	close(app.ready)
	if err := <-result; err != nil {
		t.Fatalf("ready startup query returned an error: %v", err)
	}
}

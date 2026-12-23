//go:build alela

package routes

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/LukasLow/go-alela/pkg/live"
)

type project struct {
	ID    int
	Title string
}

type task struct {
	ID, Project, Version                       int
	Title, Notes, Status, Priority, Owner, Due string
}

type state struct {
	Projects         []project
	Tasks            []task
	NextID, Revision int
}

var (
	boardMu    sync.Mutex
	boardState state
	boardPath  string
	boardErr   error
	boardInit  sync.Once
	events     = live.New(nil)
	instance   = strconv.FormatInt(time.Now().UnixNano(), 36)
)

func revision(s state) string {
	return fmt.Sprintf("%s-%d", instance, s.Revision)
}

func snapshot() (state, error) {
	boardMu.Lock()
	defer boardMu.Unlock()
	boardInit.Do(load)
	return boardState, boardErr
}

func load() {
	dir := os.Getenv("WERKRAUM_DATA_DIR")
	if dir == "" {
		config, err := os.UserConfigDir()
		if err != nil {
			boardErr = err
			return
		}
		dir = filepath.Join(config, "werkraum")
	}
	boardPath = filepath.Join(dir, "board.json")
	data, err := os.ReadFile(boardPath)
	switch {
	case errors.Is(err, os.ErrNotExist):
		boardState = seed()
		boardErr = save(boardState)
	case err != nil:
		boardErr = err
	default:
		boardErr = json.Unmarshal(data, &boardState)
	}
	if boardErr == nil {
		events.Set("board", revision(boardState))
	}
}

func save(next state) error {
	dir := filepath.Dir(boardPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".board-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err := json.NewEncoder(file).Encode(next); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), boardPath)
}

func update(apply func(*state) error) error {
	boardMu.Lock()
	defer boardMu.Unlock()
	boardInit.Do(load)
	if boardErr != nil {
		return boardErr
	}
	next := boardState
	next.Projects = append([]project(nil), boardState.Projects...)
	next.Tasks = append([]task(nil), boardState.Tasks...)
	if err := apply(&next); err != nil {
		return err
	}
	next.Revision++
	if err := save(next); err != nil {
		return err
	}
	boardState = next
	events.Set("board", revision(next))
	return nil
}

func seed() state {
	now := time.Now()
	date := func(days int) string { return now.AddDate(0, 0, days).Format(time.DateOnly) }
	return state{
		NextID:   15,
		Projects: []project{{1, "Website-Relaunch"}, {2, "Produktentwicklung"}, {3, "Marketing"}, {4, "Team & Prozesse"}},
		Tasks: []task{
			{1, 1, 1, "Wireframes abstimmen", "Feedback zur neuen Seitenstruktur einholen.", "open", "Hoch", "Leo Braun", date(0)},
			{2, 1, 1, "SEO-Metadaten ergänzen", "Seitentitel und Beschreibungen für die wichtigsten Seiten schreiben.", "open", "Mittel", "Mia Beck", date(2)},
			{3, 1, 1, "Bilder für das Team auswählen", "", "open", "Mittel", "Anna Roth", date(6)},
			{4, 1, 1, "Weiterleitungen planen", "", "open", "Niedrig", "Lukas", date(9)},
			{5, 1, 1, "Designsystem aufbauen", "Farben, Typografie und Abstände festlegen.", "active", "Hoch", "Anna Roth", date(0)},
			{6, 1, 1, "Texte für die Startseite", "Überschriften und Handlungsaufforderungen abstimmen.", "active", "Hoch", "Mia Beck", date(1)},
			{7, 1, 1, "Mobile Navigation", "Menü auf kleinen Displays und mit Tastatur testen.", "active", "Mittel", "Lukas", date(4)},
			{8, 1, 1, "Kick-off mit dem Team", "", "done", "Hoch", "Leo Braun", date(-8)},
			{9, 1, 1, "Bestehende Inhalte prüfen", "Alle Seiten erfassen und veraltete Texte markieren.", "done", "Niedrig", "Mia Beck", date(-3)},
			{10, 1, 1, "Zielgruppe definieren", "", "done", "Mittel", "Lukas", date(-6)},
			{11, 2, 1, "Onboarding testen", "", "open", "Hoch", "Lukas", date(0)},
			{12, 2, 1, "Suchfunktion verbessern", "", "active", "Niedrig", "Leo Braun", date(5)},
			{13, 3, 1, "Newsletter entwerfen", "", "open", "Mittel", "Mia Beck", date(6)},
			{14, 4, 1, "Retrospektive vorbereiten", "", "active", "Mittel", "Leo Braun", date(4)},
		},
	}
}

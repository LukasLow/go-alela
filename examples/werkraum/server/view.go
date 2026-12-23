//go:build alela

package routes

import (
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type option struct{ Value, Label string }
type navItem struct {
	Label, Icon, Class, Current, Link string
	Count                             int
}
type cardView struct {
	task
	ProjectName, DueLabel, DueClass, Initials, Link, ToggleLabel, ToggleStatus string
}
type columnView struct {
	Key, Label, AddLink string
	Cards               []cardView
}
type boardView struct {
	Title, View, Mode, BoardClass, Revision                                                         string
	Views, ProjectNav                                                                               []navItem
	Columns                                                                                         []columnView
	ProjectOptions, OwnerOptions                                                                    []option
	OpenProject                                                                                     project
	Editor                                                                                          task
	EditingTask, ConfirmDelete, EditingProject                                                      bool
	Completed, Total, Percent                                                                       int
	Search, Priority, Owner, Home, Add, NewProject, EditProject, Reset, Board, List, Delete, Notice string
	Fields                                                                                          []option
}

var statuses = []option{{"open", "Offen"}, {"active", "In Arbeit"}, {"done", "Erledigt"}}
var priorities = []option{{"Hoch", "Hoch"}, {"Mittel", "Mittel"}, {"Niedrig", "Niedrig"}}
var filters = []string{"view", "mode", "q", "priority", "owner"}

func findProject(s state, id int) project {
	for _, p := range s.Projects {
		if p.ID == id {
			return p
		}
	}
	return project{}
}

func boardQuery(source url.Values) url.Values {
	q := make(url.Values)
	for _, key := range filters {
		if value := source.Get(key); value != "" {
			q.Set(key, value)
		}
	}
	return q
}

func boardLink(q url.Values, pairs ...string) string {
	copy := boardQuery(q)
	for i := 0; i < len(pairs); i += 2 {
		if pairs[i+1] == "" {
			copy.Del(pairs[i])
		} else {
			copy.Set(pairs[i], pairs[i+1])
		}
	}
	if len(copy) == 0 {
		return "/"
	}
	return "/?" + copy.Encode()
}

func belongs(t task, view, today string) bool {
	switch view {
	case "all":
		return true
	case "date":
		return today == t.Due
	case "done":
		return "done" == t.Status
	default:
		return t.Project == number(view)
	}
}

func dueLabel(due string, now time.Time) string {
	if due == "" {
		return "Ohne Termin"
	}
	if due == now.Format(time.DateOnly) {
		return "Heute"
	}
	if due == now.AddDate(0, 0, 1).Format(time.DateOnly) {
		return "Morgen"
	}
	date, err := time.Parse(time.DateOnly, due)
	if err != nil {
		return due
	}
	months := strings.Fields("Jan. Feb. März Apr. Mai Juni Juli Aug. Sept. Okt. Nov. Dez.")
	return fmt.Sprintf("%d. %s", date.Day(), months[date.Month()-1])
}

func initials(name string) string {
	var result strings.Builder
	words := strings.Fields(name)
	for _, word := range words[:min(2, len(words))] {
		for _, character := range word {
			result.WriteRune(character)
			break
		}
	}
	return strings.ToUpper(result.String())
}

func buildBoard(r *http.Request) (boardView, error) {
	s, err := snapshot()
	if err != nil {
		return boardView{}, err
	}
	full := r.URL.Query()
	q := boardQuery(full)
	now := time.Now()
	today := now.Format(time.DateOnly)
	current := q.Get("view")
	if current == "" && len(s.Projects) > 0 {
		current = strconv.Itoa(s.Projects[0].ID)
	}
	selected := findProject(s, number(current))
	if selected.ID == 0 && current != "all" && current != "date" && current != "done" {
		current = "all"
	}
	q.Set("view", current)
	mode := q.Get("mode")
	if mode != "list" {
		mode = "board"
		q.Del("mode")
	}
	b := boardView{
		Title: "Alle Aufgaben", View: current, Mode: mode, BoardClass: "board", Revision: revision(s),
		Search: q.Get("q"), Priority: q.Get("priority"), Owner: q.Get("owner"), OpenProject: selected,
		Home: boardLink(q), Add: boardLink(q, "new", "open") + "#editor",
		NewProject: boardLink(q, "project", "new") + "#editor",
		Reset:      boardLink(q, "q", "", "priority", "", "owner", ""),
		Board:      boardLink(q, "mode", ""), List: boardLink(q, "mode", "list"),
	}
	if mode == "list" {
		b.BoardClass += " list"
	}
	for _, key := range filters {
		b.Fields = append(b.Fields, option{q.Get(key), "return_" + key})
	}
	switch full.Get("notice") {
	case errInput.Error(), errStale.Error(), errDuplicate.Error(), errProjectInUse.Error(), "Änderung konnte nicht gespeichert werden.":
		b.Notice = full.Get("notice")
	}
	for _, view := range []option{{"all", "Alle Aufgaben"}, {"date", "Heute"}, {"done", "Erledigt"}} {
		b.Views = append(b.Views, makeNav(s, q, current, view, view.Value, today))
		if current == view.Value {
			b.Title = view.Label
		}
	}
	for i, p := range s.Projects {
		id := strconv.Itoa(p.ID)
		item := makeNav(s, q, current, option{id, p.Title}, "", today)
		item.Class += " project-link color-" + strconv.Itoa(i%5)
		b.ProjectNav = append(b.ProjectNav, item)
		b.ProjectOptions = append(b.ProjectOptions, option{id, p.Title})
	}
	if selected.ID != 0 {
		b.Title = selected.Title
		b.EditProject = boardLink(q, "project", current) + "#editor"
	}
	owners := map[string]bool{}
	for _, t := range s.Tasks {
		if belongs(t, current, today) {
			b.Total++
			if t.Status == "done" {
				b.Completed++
			}
			if t.Owner != "" {
				owners[t.Owner] = true
			}
		}
	}
	names := make([]string, 0, len(owners))
	for owner := range owners {
		names = append(names, owner)
	}
	sort.Strings(names)
	for _, name := range names {
		b.OwnerOptions = append(b.OwnerOptions, option{name, name})
	}
	if b.Owner != "" && !owners[b.Owner] {
		b.OwnerOptions = append(b.OwnerOptions, option{b.Owner, b.Owner})
	}
	b.Percent = (b.Completed*100 + b.Total/2) / max(1, b.Total)
	search := strings.ToLower(strings.TrimSpace(b.Search))
	for _, status := range statuses {
		column := columnView{Key: status.Value, Label: status.Label, AddLink: boardLink(q, "new", status.Value) + "#editor"}
		for _, t := range s.Tasks {
			if t.Status != status.Value || !belongs(t, current, today) || b.Owner != "" && b.Owner != t.Owner ||
				b.Priority != "" && b.Priority != t.Priority || !strings.Contains(strings.ToLower(t.Title+" "+t.Notes+" "+t.Owner), search) {
				continue
			}
			card := cardView{task: t, ProjectName: findProject(s, t.Project).Title, Initials: initials(t.Owner),
				DueLabel: dueLabel(t.Due, now), Link: boardLink(q, "edit", strconv.Itoa(t.ID)) + "#editor",
				ToggleStatus: "done", ToggleLabel: "Abschließen",
			}
			if t.Status == "done" {
				card.ToggleStatus, card.ToggleLabel = "open", "Wieder öffnen"
			}
			if t.Status != "done" && t.Due != "" && t.Due < today {
				card.DueClass = "late"
			}
			column.Cards = append(column.Cards, card)
		}
		b.Columns = append(b.Columns, column)
	}
	if id := number(full.Get("edit")); id > 0 {
		for _, t := range s.Tasks {
			if id == t.ID {
				b.Editor, b.EditingTask = t, true
				b.ConfirmDelete = full.Get("confirm") == "delete"
				b.Delete = boardLink(q, "edit", strconv.Itoa(id), "confirm", "delete") + "#editor"
				break
			}
		}
		if !b.EditingTask {
			b.Notice = "Diese Aufgabe ist nicht mehr verfügbar."
		}
	} else if validStatus(full.Get("new")) && len(s.Projects) > 0 {
		b.EditingTask = true
		p := selected.ID
		if p == 0 {
			p = s.Projects[0].ID
		}
		b.Editor = task{Project: p, Status: full.Get("new"), Priority: "Mittel"}
	} else if full.Get("project") == "new" || full.Get("project") == current && selected.ID != 0 {
		b.EditingProject = true
	}
	return b, nil
}

func makeNav(s state, q url.Values, current string, item option, icon, today string) navItem {
	n := navItem{Label: item.Label, Icon: icon, Current: "false",
		Link: boardLink(q, "view", item.Value, "q", "", "priority", "", "owner", "")}
	if current == item.Value {
		n.Class, n.Current = "chosen", "page"
	}
	for _, t := range s.Tasks {
		if belongs(t, item.Value, today) && (icon != "" || t.Status != "done") {
			n.Count++
		}
	}
	return n
}

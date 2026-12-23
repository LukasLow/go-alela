//go:build alela

package routes

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	crossOrigin     = http.NewCrossOriginProtection()
	errInput        = errors.New("Bitte prüfe die Eingaben.")
	errStale        = errors.New("Diese Aufgabe wurde inzwischen geändert. Öffne sie erneut.")
	errDuplicate    = errors.New("Ein Projekt mit diesem Namen gibt es bereits.")
	errProjectInUse = errors.New("Verschiebe oder lösche zuerst die Aufgaben dieses Projekts.")
)

func validStatus(status string) bool {
	return status == "open" || status == "active" || status == "done"
}

func validPriority(priority string) bool {
	return priority == "Hoch" || priority == "Mittel" || priority == "Niedrig"
}

func number(s string) int {
	value, _ := strconv.Atoi(s)
	return value
}

func applyAction(s *state, r *http.Request) error {
	action := r.PostFormValue("action")
	id := number(r.PostFormValue("id"))
	version := number(r.PostFormValue("version"))
	if strings.HasPrefix(action, "project-") {
		return applyProject(s, action, id, r)
	}
	index := -1
	for i, t := range s.Tasks {
		if t.ID == id {
			index = i
			break
		}
	}
	if index == -1 && (id != 0 || action != "save") || index >= 0 && s.Tasks[index].Version != version {
		return errStale
	}
	switch action {
	case "save":
		t := task{
			ID:       id,
			Version:  version + 1,
			Project:  number(r.PostFormValue("project")),
			Title:    strings.TrimSpace(r.PostFormValue("title")),
			Notes:    strings.TrimSpace(r.PostFormValue("notes")),
			Status:   r.PostFormValue("status"),
			Priority: r.PostFormValue("priority"),
			Owner:    strings.TrimSpace(r.PostFormValue("owner")),
			Due:      r.PostFormValue("due"),
		}
		if t.Title == "" || utf8.RuneCountInString(t.Title) > 120 || utf8.RuneCountInString(t.Notes) > 4000 ||
			utf8.RuneCountInString(t.Owner) > 48 || !validStatus(t.Status) || !validPriority(t.Priority) ||
			findProject(*s, t.Project).ID == 0 {
			return errInput
		}
		if t.Due != "" {
			if _, err := time.Parse(time.DateOnly, t.Due); err != nil {
				return errInput
			}
		}
		if index < 0 {
			t.ID = s.NextID
			s.NextID++
			s.Tasks = append([]task{t}, s.Tasks...)
		} else {
			s.Tasks[index] = t
		}
	case "delete":
		s.Tasks = append(s.Tasks[:index], s.Tasks[index+1:]...)
	case "move":
		status := r.PostFormValue("status")
		if !validStatus(status) {
			return errInput
		}
		s.Tasks[index].Status = status
		s.Tasks[index].Version++
	default:
		return errInput
	}
	return nil
}

func applyProject(s *state, action string, id int, r *http.Request) error {
	title := strings.TrimSpace(r.PostFormValue("title"))
	if action != "project-delete" {
		if title == "" || utf8.RuneCountInString(title) > 80 {
			return errInput
		}
		for _, p := range s.Projects {
			if p.ID != id && strings.EqualFold(p.Title, title) {
				return errDuplicate
			}
		}
	}
	if action == "project-create" {
		s.Projects = append(s.Projects, project{s.NextID, title})
		s.NextID++
		return nil
	}
	for i, p := range s.Projects {
		if p.ID != id {
			continue
		}
		switch action {
		case "project-edit":
			s.Projects[i].Title = title
			return nil
		case "project-delete":
			for _, t := range s.Tasks {
				if t.Project == id {
					return errProjectInUse
				}
			}
			s.Projects = append(s.Projects[:i], s.Projects[i+1:]...)
			return nil
		}
	}
	return errInput
}

func handleAction(w http.ResponseWriter, r *http.Request) {
	if err := crossOrigin.Check(r); err != nil {
		http.Error(w, "Diese Anfrage ist nicht erlaubt.", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, errInput.Error(), http.StatusBadRequest)
		return
	}
	q := boardQuery(nil)
	for _, key := range filters {
		if value := r.PostFormValue("return_" + key); value != "" {
			q.Set(key, value)
		}
	}
	err := update(func(s *state) error { return applyAction(s, r) })
	switch {
	case err == nil:
		q.Set("saved", "1")
	case errors.Is(err, errInput), errors.Is(err, errStale), errors.Is(err, errDuplicate), errors.Is(err, errProjectInUse):
		q.Set("notice", err.Error())
	default:
		log.Printf("werkraum: save board: %v", err)
		q.Set("notice", "Änderung konnte nicht gespeichert werden.")
	}
	if r.Header.Get("Accept") == "application/json" {
		if err != nil {
			http.Error(w, q.Get("notice"), http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, "/?"+q.Encode(), http.StatusSeeOther)
}

package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type note struct {
	ID        int       `json:"id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

func (a *api) listNotes(w http.ResponseWriter, r *http.Request, userID int) error {
	rows, err := a.db.Query(r.Context(), `SELECT id, text, created_at FROM api_notes WHERE user_id = $1 ORDER BY id DESC LIMIT 100`, userID)
	if err != nil {
		return err
	}
	notes, err := pgx.CollectRows(rows, pgx.RowToStructByPos[note])
	if err != nil {
		return err
	}
	return answer(w, 200, notes)
}

func (a *api) addNote(w http.ResponseWriter, r *http.Request, userID int) error {
	var sent struct {
		Text string `json:"text"`
	}
	if err := read(w, r, &sent); err != nil {
		return err
	}
	text := strings.TrimSpace(strings.ReplaceAll(sent.Text, "\x00", ""))
	if text == "" {
		return problem{400, "Send some text"}
	}
	made := note{Text: text}
	err := a.db.QueryRow(r.Context(), `INSERT INTO api_notes (user_id, text) VALUES ($1, $2) RETURNING id, created_at`, userID, text).Scan(&made.ID, &made.CreatedAt)
	if err != nil {
		return err
	}
	return answer(w, 201, made)
}

func (a *api) deleteNote(w http.ResponseWriter, r *http.Request, userID int) error {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		return notFound
	}
	done, err := a.db.Exec(r.Context(), `DELETE FROM api_notes WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if done.RowsAffected() == 0 {
		return notFound
	}
	w.WriteHeader(204)
	return nil
}

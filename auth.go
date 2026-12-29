package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var emailShape = regexp.MustCompile(`^[^\s\x00]+@[^\s\x00]+\.[^\s\x00]+$`)

// Checked when the email has no account, so the answer takes as long as for one that has.
var nobody = hashPassword(rand.Text())

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (c *credentials) ok() bool {
	c.Email = strings.ToLower(strings.TrimSpace(c.Email))
	return emailShape.MatchString(c.Email) && len(c.Email) <= 200 && len(c.Password) >= 8 && len(c.Password) <= 200
}

// bcrypt reads 72 bytes at most, so a longer password is hashed to a fixed length first.
func shorten(password string) []byte {
	sum := sha256.Sum256([]byte(password))
	return []byte(hex.EncodeToString(sum[:]))
}

func hashPassword(password string) string {
	hash, err := bcrypt.GenerateFromPassword(shorten(password), 12)
	if err != nil {
		panic(err)
	}
	return string(hash)
}

func passwordMatches(password, stored string) bool {
	return bcrypt.CompareHashAndPassword([]byte(stored), shorten(password)) == nil
}

// Only the hash of a session token is stored, so the table alone lets nobody in.
func digest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (a *api) startSession(ctx context.Context, userID int) (string, error) {
	token := rand.Text() + rand.Text()
	_, err := a.db.Exec(ctx, `INSERT INTO api_sessions (token, user_id, ends_at) VALUES ($1, $2, $3)`, digest(token), userID, time.Now().AddDate(0, 0, 30))
	return token, err
}

func (a *api) signUp(w http.ResponseWriter, r *http.Request) error {
	if !a.signupByAddress.allow(address(r)) {
		return tooMany
	}
	var who credentials
	if err := read(w, r, &who); err != nil {
		return err
	}
	if !who.ok() {
		return problem{400, "Send an email and a password of at least 8 characters"}
	}
	var id int
	err := a.db.QueryRow(r.Context(), `INSERT INTO api_users (email, password) VALUES ($1, $2) ON CONFLICT DO NOTHING RETURNING id`, who.Email, hashPassword(who.Password)).Scan(&id)
	if noRows(err) {
		return problem{409, "That email already has an account"}
	}
	if err != nil {
		return err
	}
	return a.answerSession(w, r, 201, id)
}

func (a *api) signIn(w http.ResponseWriter, r *http.Request) error {
	if !a.loginByAddress.allow(address(r)) {
		return tooMany
	}
	var who credentials
	if err := read(w, r, &who); err != nil {
		return err
	}
	if !who.ok() {
		return problem{401, "Wrong email or password"}
	}
	if !a.loginByEmail.allow(who.Email) {
		return tooMany
	}
	id, stored := 0, nobody
	err := a.db.QueryRow(r.Context(), `SELECT id, password FROM api_users WHERE email = $1`, who.Email).Scan(&id, &stored)
	if err != nil && !noRows(err) {
		return err
	}
	if right := passwordMatches(who.Password, stored); !right || id == 0 {
		return problem{401, "Wrong email or password"}
	}
	a.loginByEmail.forget(who.Email)
	return a.answerSession(w, r, 200, id)
}

func (a *api) answerSession(w http.ResponseWriter, r *http.Request, status, userID int) error {
	token, err := a.startSession(r.Context(), userID)
	if err != nil {
		return err
	}
	return answer(w, status, map[string]string{"token": token})
}

// signedIn goes around any route that needs someone signed in. It gives the route their id.
func (a *api) signedIn(route func(w http.ResponseWriter, r *http.Request, userID int) error) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		var userID int
		err := a.db.QueryRow(r.Context(), `SELECT user_id FROM api_sessions WHERE token = $1 AND ends_at > now()`, digest(token)).Scan(&userID)
		if noRows(err) {
			return problem{401, "Sign in first"}
		}
		if err != nil {
			return err
		}
		return route(w, r, userID)
	}
}

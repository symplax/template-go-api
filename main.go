// Sign up, sign in and notes. The routes are listed in main.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type api struct {
	db                                            *pgxpool.Pool
	loginByEmail, loginByAddress, signupByAddress *limit
}

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL is not set. Link a Postgres database to this app.")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := openDatabase(ctx, url)
	if err != nil {
		log.Fatal("Could not open the database: ", err)
	}
	defer db.Close()

	a := &api{db: db, loginByEmail: newLimit(10, 15*time.Minute), loginByAddress: newLimit(50, 15*time.Minute), signupByAddress: newLimit(20, time.Hour)}
	routes := http.NewServeMux()
	routes.Handle("GET /{$}", handler(a.home))
	routes.Handle("POST /signup", handler(a.signUp))
	routes.Handle("POST /login", handler(a.signIn))
	routes.Handle("GET /notes", a.signedIn(a.listNotes))
	routes.Handle("POST /notes", a.signedIn(a.addNote))
	routes.Handle("DELETE /notes/{id}", a.signedIn(a.deleteNote))
	routes.Handle("/", handler(func(http.ResponseWriter, *http.Request) error { return notFound }))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{Addr: ":" + port, Handler: routes, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second}
	go func() {
		<-ctx.Done()
		wait, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = server.Shutdown(wait)
	}()
	log.Println("Listening on", port)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func (a *api) home(w http.ResponseWriter, r *http.Request) error {
	if err := a.db.Ping(r.Context()); err != nil {
		return err
	}
	return answer(w, 200, struct {
		OK     bool     `json:"ok"`
		Routes []string `json:"routes"`
	}{true, []string{"POST /signup", "POST /login", "GET /notes", "POST /notes", "DELETE /notes/{id}"}})
}

// problem is an answer the person may read. Any other error is written to the logs and answered as a 500.
type problem struct {
	status int
	text   string
}

func (p problem) Error() string { return p.text }

var (
	notFound = problem{404, "Not found"}
	tooMany  = problem{429, "Too many tries. Wait a while and try again"}
)

type handler func(w http.ResponseWriter, r *http.Request) error

func (h handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	err := h(w, r)
	if err == nil {
		return
	}
	var known problem
	if !errors.As(err, &known) {
		log.Println(r.Method, r.URL.Path, err)
		known = problem{500, "Something went wrong"}
	}
	_ = answer(w, known.status, map[string]string{"error": known.text})
}

func answer(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(body)
}

func read(w http.ResponseWriter, r *http.Request, into any) error {
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 100_000)).Decode(into) != nil {
		return problem{400, "That is not JSON this API can read"}
	}
	return nil
}

func noRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

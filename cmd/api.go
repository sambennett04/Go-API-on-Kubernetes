package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
	"github.com/sambennett04/students/internal/students"

	"github.com/go-chi/chi/v5/middleware"
)

// mount
func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	// A good base middleware stack
	r.Use(middleware.RequestID)              // used for rate limiting
	r.Use(middleware.ClientIPFromRemoteAddr) // used for rate limiting, analytics and tracing
	r.Use(middleware.Logger)                 //
	r.Use(middleware.Recoverer)              // used for recovering from crashses

	// Set a timeout value on the request context (ctx), that will signal
	// through ctx.Done() that the request has timed out and further
	// processing should be stopped.
	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("all good!"))
	})

	studentService := students.NewService(repo.New(app.db))
	studentHandler := students.NewHandler(studentService)
	r.Get("/students", studentHandler.ListStudents)

	//http.ListenAndServe(":3333", r)

	return r
}

// run
func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	log.Printf("server has started at address %s", app.config.addr)

	return srv.ListenAndServe()
}

type application struct {
	config config
	db     *pgxpool.Pool
}

// goal to be composable from configuration
type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string //string containing secrets needed to conenct to the db
}

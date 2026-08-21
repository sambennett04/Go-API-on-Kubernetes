package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
	"github.com/sambennett04/students/internal/classes"
	"github.com/sambennett04/students/internal/students"

	"github.com/go-chi/chi/v5/middleware"
)

// mount builds the API router and wires each route to its dependencies.
func (app *application) mount() http.Handler {
	//initialize new Chi router
	r := chi.NewRouter()

	// initalize Middleware
	r.Use(middleware.RequestID)              // used for rate limiting
	r.Use(middleware.ClientIPFromRemoteAddr) // used for rate limiting, analytics and tracing
	r.Use(middleware.Logger)                 //
	r.Use(middleware.Recoverer)              // used for recovering from crashses

	// Set a timeout value on the request context (ctx), that will signal
	// through ctx.Done() that the request has timed out and further
	// processing should be stopped.
	r.Use(middleware.Timeout(60 * time.Second))

	// Register HTTP routes and their handlers to Chi router.

	//health
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("all good!"))
	})

	// Create a shared SQLC query set backed by the database connection pool.
	queries := repo.New(app.db)

	//students
	studentService := students.NewService(queries)
	studentHandler := students.NewHandler(studentService)
	r.Get("/students", studentHandler.ListStudents)
	r.Post("/students", studentHandler.EnrollStudentInUniv)
	r.Get("/students/{student_id}", studentHandler.GetStudent)
	r.Delete("/students/{student_id}", studentHandler.DeleteStudent)

	//classes
	classService := classes.NewService(queries)
	classHandler := classes.NewHandler(classService)
	r.Get("/classes", classHandler.ListClasses)
	r.Get("/classes/{class_id}", classHandler.GetClass)
	r.Post("/classes", classHandler.CreateClass)
	r.Delete("/classes/{class_id}", classHandler.DeleteClass)

	//return Chi router for use as server's http handler
	return r
}

func (app *application) run(h http.Handler) error {
	//create new http server and activate it to listen on [addr]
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
	dsn string //string containing secret string needed to conenct to the db
}

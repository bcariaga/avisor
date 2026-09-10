package main

import (
	"fmt"
	"net/http"
	"time"

	handlers "github.com/bcariaga/avisor/internal/public_works/infrastructure/http"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const defaultPort = "5001"

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("avisor it's running!"))
	})
	r.Mount("/public-works", handlers.PublicWorksRouter())
	defer http.ListenAndServe(":"+defaultPort, r)
	fmt.Println("Server is running on port " + defaultPort)
}

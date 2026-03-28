package main

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static/*
var staticFS embed.FS

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx := context.Background()

	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		log.Fatalf("Unable to ping database: %v", err)
	}
	log.Println("Connected to database")

	if err := migrate(ctx, db); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}
	log.Println("Migrations applied")

	if err := seed(ctx, db); err != nil {
		log.Fatalf("Seed failed: %v", err)
	}
	log.Println("Seed check complete")

	tmpl, err := template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		log.Fatalf("Failed to parse templates: %v", err)
	}

	h := &handler{db: db, tmpl: tmpl}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Static files
	staticSub, _ := fs.Sub(staticFS, "static")
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))

	// Health check
	r.Get("/healthz", h.healthz)

	// HTML routes
	r.Get("/", h.listContacts)
	r.Get("/contacts/new", h.newContactForm)
	r.Post("/contacts", h.createContact)
	r.Get("/contacts/{id}", h.viewContact)
	r.Get("/contacts/{id}/edit", h.editContactForm)
	r.Post("/contacts/{id}", h.updateContact)
	r.Post("/contacts/{id}/delete", h.deleteContact)

	// JSON API routes
	r.Route("/api/contacts", func(r chi.Router) {
		r.Get("/", h.apiListContacts)
		r.Post("/", h.apiCreateContact)
		r.Get("/{id}", h.apiGetContact)
		r.Put("/{id}", h.apiUpdateContact)
		r.Delete("/{id}", h.apiDeleteContact)
	})

	addr := fmt.Sprintf("0.0.0.0:%s", port)
	log.Printf("Server starting on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

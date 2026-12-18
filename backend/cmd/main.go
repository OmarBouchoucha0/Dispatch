package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/OmarBouchoucha0/Dispatch/backend/internal/auth"
	"github.com/OmarBouchoucha0/Dispatch/backend/internal/db"
	"github.com/OmarBouchoucha0/Dispatch/backend/internal/handler"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	if os.Getenv("PROD") == "true" && len(os.Getenv("JWT_SECRET")) < 32 {
		slog.Error("JWT_SECRET must contain at least 32 characters when PROD=true")
		os.Exit(1)
	}

	ctx := context.Background()
	dbURL := getEnv("DATABASE_URL", "")
	if dbURL == "" {
		dbURL = (&url.URL{
			Scheme: "postgres",
			User:   url.UserPassword(getEnv("DB_USER", "omar"), getEnv("DB_PASSWORD", "omar2001")),
			Host:   net.JoinHostPort(getEnv("DB_HOST", "localhost"), getEnv("DB_PORT", "5432")),
			Path:   "/" + getEnv("DB_NAME", "dispatch"),
		}).String()
	}
	slog.Info("Connecting to database")
	if err := db.Connect(ctx, dbURL); err != nil {
		slog.Error("Database failed", "error", err)
		os.Exit(1)
	}
	defer db.Pool.Close()
	dbURL = addSSLMode(dbURL)
	if err := db.RunMigrations(dbURL); err != nil {
		slog.Error("Migration failed", "error", err)
		os.Exit(1)
	}
	go db.StartScheduler(ctx, 30*time.Second)

	h := mount()
	addr := fmt.Sprintf("%s:%s", getEnv("HOST", "0.0.0.0"), getEnv("PORT", "8080"))
	if err := run(h, addr); err != nil {
		slog.Error("Server has failed to start", "error", err)
		os.Exit(1)
	}
}

func addSSLMode(dbURL string) string {
	if strings.Contains(dbURL, "sslmode=") {
		return dbURL
	}

	if strings.Contains(dbURL, "?") {
		return dbURL + "&sslmode=disable"
	}

	return dbURL + "?sslmode=disable"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func run(h http.Handler, a string) error {
	srv := &http.Server{
		Addr:         a,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}
	slog.Info("Server starting", "addr", srv.Addr)
	return srv.ListenAndServe()
}

func mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	allowedOrigins := make(map[string]struct{})
	for _, origin := range strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",") {
		origin = strings.TrimSpace(origin)
		if origin != "" {
			allowedOrigins[origin] = struct{}{}
		}
	}
	r.Use(cors.Handler(cors.Options{
		AllowOriginFunc: func(r *http.Request, origin string) bool {
			_, ok := allowedOrigins[origin]
			return ok
		},
		AllowedMethods: []string{
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"OPTIONS",
		},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Use(middleware.Timeout(60 * time.Second))

	r.Route("/user", func(r chi.Router) {
		r.Post("/login", handler.Login)
		r.Post("/signup", handler.Signup)
		r.Get("/logout", handler.Logout)

		r.Group(func(r chi.Router) {
			r.Use(auth.Middleware, handler.TimezoneMiddleware)
			r.Get("/me", handler.Me)
			r.Put("/me", handler.UpdateMe)
			r.Put("/password", handler.ChangePassword)
		})

		r.Group(func(r chi.Router) {
			r.Use(auth.Middleware, handler.TimezoneMiddleware, auth.RequireAdmin)
			r.Get("/", handler.ListUsers)
			r.Post("/", handler.AddUser)
			r.Put("/{id}", handler.UpdateUser)
			r.Delete("/{id}", handler.DeleteUser)
		})
	})

	r.Route("/config", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(auth.Middleware, handler.TimezoneMiddleware)

			r.Get("/{name}", handler.ListConfigsByDeviceName)
			r.Get("/", handler.ListConfigs)
			r.Post("/", handler.AddConfig)
			r.Post("/commit", handler.CommitConfigs)
			r.Put("/rename", handler.RenameConfig)
			r.Delete("/{id}", handler.DeleteConfig)
		})
	})

	r.Route("/device", func(r chi.Router) {
		r.Use(auth.Middleware, handler.TimezoneMiddleware)

		r.Get("/", handler.ListDevices)
		r.Post("/", handler.AddDevice)
		r.Put("/rename", handler.RenameDevice)
		r.Delete("/", handler.DeleteDevice)
		r.Put("/{id}", handler.UpdateDevice)
		r.Delete("/{id}", handler.DeleteDeviceByID)
	})

	r.Route("/event", func(r chi.Router) {
		r.Use(auth.Middleware, handler.TimezoneMiddleware)

		r.Get("/", handler.ListEvents)
		r.Post("/", handler.ScheduleEvent)
		r.Put("/{id}/cancel", handler.CancelEvent)
	})

	r.Route("/logs", func(r chi.Router) {
		r.Use(auth.Middleware, handler.TimezoneMiddleware, auth.RequireAdmin)

		r.Get("/", handler.ListLogs)
		r.Put("/{id}", handler.UpdateLog)
		r.Delete("/{id}", handler.DeleteLog)
	})
	return r
}

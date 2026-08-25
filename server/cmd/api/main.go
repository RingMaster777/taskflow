// Command api runs the TaskFlow HTTP service. With -migrate it applies
// pending database migrations (as the owner role) and exits; otherwise it
// starts the server, which always connects as the restricted app role.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"

	"taskflow/internal/activity"
	"taskflow/internal/auth"
	"taskflow/internal/comments"
	"taskflow/internal/config"
	"taskflow/internal/ctxinfo"
	"taskflow/internal/db"
	"taskflow/internal/httpx"
	mw "taskflow/internal/middleware"
	"taskflow/internal/orgs"
	"taskflow/internal/projects"
	"taskflow/internal/tasks"
)

func main() {
	migrate := flag.Bool("migrate", false, "apply pending migrations and exit")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration error", "err", err)
		os.Exit(1)
	}
	setupLogger(cfg)

	if *migrate {
		if err := db.Migrate(cfg.MigrateDatabaseURL); err != nil {
			slog.Error("migration failed", "err", err)
			os.Exit(1)
		}
		slog.Info("migrations applied")
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database connection failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	srv := &http.Server{
		Addr: cfg.Addr,
		Handler: newRouter(cfg, pool, func(w http.ResponseWriter, r *http.Request) {
			if err := pool.Ping(r.Context()); err != nil {
				httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
				return
			}
			httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		}),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		slog.Info("taskflow api listening", "addr", cfg.Addr, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("graceful shutdown failed", "err", err)
	}
}

// newRouter wires the middleware chain and routes. Tenant-scoped routes sit
// under /api/orgs/{orgId} behind the org resolver; everything else is either
// public (auth, health) or merely authenticated.
func newRouter(cfg *config.Config, pool *pgxpool.Pool, health http.HandlerFunc) http.Handler {
	jwtm := auth.NewJWTManager(cfg.JWTSecret, cfg.AccessTokenTTL)
	userStore := auth.NewUserStore(pool)
	tokenStore := auth.NewTokenStore(pool, cfg.RefreshTokenTTL)
	orgStore := orgs.NewStore(pool)

	authH := auth.NewHandler(jwtm, userStore, orgStore, tokenStore, pool, cfg.RefreshTokenTTL, cfg.CookieSecure)
	orgH := orgs.NewHandler(orgStore, pool, cfg.WebURL)
	activityStore := activity.NewStore(pool)
	projH := projects.NewHandler(projects.NewStore(pool), activityStore, pool)
	taskH := tasks.NewHandler(tasks.NewStore(pool), activityStore, pool)
	comH := comments.NewHandler(comments.NewStore(pool), pool)
	actH := activity.NewHandler(activityStore, pool)
	authn := mw.NewAuthenticator(jwtm)
	orgmw := mw.NewOrgResolver(orgStore)

	r := chi.NewRouter()
	r.Use(chimw.RequestID, chimw.RealIP, chimw.Logger, chimw.Recoverer)
	if len(cfg.AllowedOrigins) > 0 {
		r.Use(cors.Handler(cors.Options{
			AllowedOrigins:   cfg.AllowedOrigins,
			AllowedMethods:   []string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"Authorization", "Content-Type"},
			AllowCredentials: true, // refresh-token cookie
			MaxAge:           300,
		}))
	}

	r.Get("/api/health", health)

	r.Route("/api/auth", func(r chi.Router) {
		r.Post("/signup", authH.Signup)
		r.Post("/login", authH.Login)
		r.Post("/refresh", authH.Refresh)
		r.Post("/logout", authH.Logout)
		r.Group(func(r chi.Router) {
			r.Use(authn.RequireUser)
			r.Get("/me", authH.Me)
		})
	})

	// Authenticated but not org-scoped: listing/creating orgs and accepting
	// invites (the token in the URL, not the path, identifies the org).
	r.Group(func(r chi.Router) {
		r.Use(authn.RequireUser)
		r.Get("/api/orgs", orgH.ListMine)
		r.Post("/api/orgs", orgH.Create)
		r.Post("/api/invites/{token}/accept", orgH.AcceptInvite)
	})

	// Tenant-scoped: the resolver verifies membership and attaches org +
	// role before any handler runs; role gates stack on top of it.
	//
	// Permission model: project management is admin+; working tasks
	// (create/edit/move/comment) is open to every member.
	r.Route("/api/orgs/{orgId}", func(r chi.Router) {
		r.Use(authn.RequireUser, orgmw.RequireMembership)

		r.Get("/members", orgH.ListMembers)
		r.With(mw.RequireRole(ctxinfo.RoleAdmin)).Get("/invites", orgH.ListInvites)
		r.With(mw.RequireRole(ctxinfo.RoleAdmin)).Post("/invites", orgH.CreateInvite)

		r.Get("/projects", projH.List)
		r.With(mw.RequireRole(ctxinfo.RoleAdmin)).Post("/projects", projH.Create)
		r.With(mw.RequireRole(ctxinfo.RoleAdmin)).Patch("/projects/{projectId}", projH.Update)
		r.With(mw.RequireRole(ctxinfo.RoleAdmin)).Delete("/projects/{projectId}", projH.Delete)

		r.Get("/projects/{projectId}/tasks", taskH.List)
		r.Post("/projects/{projectId}/tasks", taskH.Create)
		r.Get("/tasks/{taskId}", taskH.Get)
		r.Patch("/tasks/{taskId}", taskH.Update)
		r.Delete("/tasks/{taskId}", taskH.Delete)

		r.Get("/tasks/{taskId}/comments", comH.List)
		r.Post("/tasks/{taskId}/comments", comH.Create)

		r.Get("/activity", actH.List)
	})

	return r
}

func setupLogger(cfg *config.Config) {
	level := slog.LevelInfo
	if !cfg.IsProd() {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})))
}

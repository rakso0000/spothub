package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/time/rate"

	"github.com/rakso0000/spothub/backend/internal/auth"
	"github.com/rakso0000/spothub/backend/internal/config"
	"github.com/rakso0000/spothub/backend/internal/handlers"
	"github.com/rakso0000/spothub/backend/internal/security"
	"github.com/rakso0000/spothub/backend/internal/ws"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}

	pool, err := pgxpool.New(context.Background(), cfg.DBURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatal("база недоступна: ", err)
	}

	r := chi.NewRouter()

	// WebSocket — до middleware, чтобы не ломать Hijacker
	secret := []byte(cfg.JWTSecret)
	hub := ws.NewHub()
	chatH := &handlers.ChatHandler{DB: pool, Hub: hub, Secret: secret}
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: cfg.CORSOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
	}))
	r.Use(security.Headers)
	r.Use(security.MaxBodyExcept(1<<20, "/api/clips/upload", "/api/me/avatar"))
	general := security.NewLimiter(rate.Limit(20), 40)
	r.Use(general.Middleware)

	wsRouter := chi.NewRouter()
	wsRouter.Get("/spots/{id}", chatH.Serve)
	r.Mount("/ws", wsRouter)

	// Жёсткий лимит на регистрацию и логин: 5 подряд, потом 1 в 12 секунд.
	authLimiter := security.NewLimiter(rate.Every(12*time.Second), 5)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})


	authH := &handlers.AuthHandler{DB: pool, Secret: secret}
	r.With(authLimiter.Middleware).Post("/api/auth/register", authH.Register)
	r.With(authLimiter.Middleware).Post("/api/auth/login", authH.Login)

	spotsH := &handlers.SpotsHandler{DB: pool}
	r.Get("/api/spots", spotsH.List)
	r.Get("/api/spots/{id}", spotsH.Get)
	photosH := &handlers.PhotoHandler{DB: pool, MediaDir: "./uploads/spots"}
	r.Get("/api/spots/{id}/photos", photosH.List)

	r.Get("/api/spots/{id}/messages", chatH.History)

	checkinH := &handlers.CheckinHandler{DB: pool, Hub: hub}
	r.Get("/api/spots/{id}/here", checkinH.Here)
	go checkinH.RunCleanup(context.Background(), 30*time.Second)

	clipsH := &handlers.ClipsHandler{DB: pool, MediaDir: "./uploads/videos"}
	profileH := &handlers.ProfileHandler{DB: pool}
	newsH := &handlers.NewsHandler{DB: pool}
	avatarH := &handlers.AvatarHandler{DB: pool, MediaDir: "./uploads/avatars"}
	r.Get("/api/clips", clipsH.List)
	r.Get("/api/news", newsH.List)
	r.Get("/api/clips/{id}/comments", clipsH.Comments)
	r.Get("/api/users/{nickname}", profileH.GetByNickname)
	r.Get("/api/users/{nickname}/clips", profileH.UserClips)
	r.Get("/api/users/{nickname}/spots", profileH.UserSpots)
	r.Handle("/media/*", http.StripPrefix("/media/", http.FileServer(http.Dir("./uploads"))))

	modH := &handlers.ModerationHandler{DB: pool, Hub: hub}
	go modH.RunPunishmentCleanup(context.Background(), time.Minute)

	r.Group(func(r chi.Router) {
		r.Use(auth.Middleware(secret))
		r.Use(handlers.ActiveUser(pool)) // забаненные дальше не проходят

		r.With(handlers.LimitSpotCreation(pool, 10)).Post("/api/spots", spotsH.Create)
		r.Put("/api/spots/{id}/rating", spotsH.Rate)
		r.Post("/api/spots/{id}/photos", photosH.Upload)
		r.Post("/api/spots/{id}/checkin", checkinH.Checkin)
		r.Delete("/api/spots/{id}/checkin", checkinH.Checkout)
		r.Post("/api/reports", modH.Report)
		r.Post("/api/clips/upload", clipsH.Upload)
		r.Delete("/api/clips/{id}", clipsH.Delete)
		r.Post("/api/clips/{id}/like", clipsH.Like)
		r.Delete("/api/clips/{id}/like", clipsH.Unlike)
		r.Post("/api/clips/{id}/comments", clipsH.AddComment)
		r.Get("/api/spots/my", clipsH.MySpots)
		r.Get("/api/me", profileH.GetMe)
		r.Patch("/api/me", profileH.UpdateMe)
		r.Post("/api/me/avatar", avatarH.Upload)

		// Новости (только модератор)
		r.Group(func(r chi.Router) {
			r.Use(handlers.RequireModerator(pool))
			r.Post("/api/news", newsH.Create)
			r.Patch("/api/news/{id}", newsH.Update)
			r.Delete("/api/news/{id}", newsH.Delete)
		})

		r.Route("/api/admin", func(r chi.Router) {
			r.Use(handlers.RequireModerator(pool))
			r.Get("/reports", modH.ListReports)
			r.Post("/reports/{id}/resolve", modH.ResolveReport)
			r.Get("/spots/pending", modH.PendingSpots)

			r.Get("/photos/pending", photosH.Pending)
			r.Post("/photos/{id}/approve", photosH.Approve)
			r.Post("/photos/{id}/reject", photosH.Reject)
			r.Delete("/photos/{id}", photosH.Delete)
			r.Post("/spots/{id}/approve", modH.ApproveSpot)
			r.Post("/spots/{id}/hide", modH.HideSpot)
			r.Delete("/spots/{id}", modH.DeleteSpot)
			r.Post("/messages/{id}/hide", modH.HideMessage)
			r.Post("/users/{id}/punish", modH.Punish)
			r.Post("/users/{id}/unpunish", modH.Unpunish)
		})
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	log.Println("listening on :" + cfg.Port)
	log.Fatal(srv.ListenAndServe())
}

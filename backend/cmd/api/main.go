// Command api starts the Connect HTTP API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/config"
	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/NicolasReiner/Connect/backend/internal/handler"
	"github.com/NicolasReiner/Connect/backend/internal/repository/ollama"
	"github.com/NicolasReiner/Connect/backend/internal/repository/postgres"
	adminservice "github.com/NicolasReiner/Connect/backend/internal/service/admin"
	"github.com/NicolasReiner/Connect/backend/internal/service/auth"
	"github.com/NicolasReiner/Connect/backend/internal/service/chat"
	"github.com/NicolasReiner/Connect/backend/internal/service/consent"
	"github.com/NicolasReiner/Connect/backend/internal/service/deal"
	"github.com/NicolasReiner/Connect/backend/internal/service/intro"
	"github.com/NicolasReiner/Connect/backend/internal/service/matching"
	"github.com/NicolasReiner/Connect/backend/internal/service/network"
	"github.com/NicolasReiner/Connect/backend/internal/service/notification"
	"github.com/NicolasReiner/Connect/backend/internal/service/points"
	"github.com/NicolasReiner/Connect/backend/internal/service/privacy"
	"github.com/NicolasReiner/Connect/backend/internal/service/profile"
	"github.com/NicolasReiner/Connect/backend/internal/service/request"
	"github.com/NicolasReiner/Connect/backend/internal/worker"
)

func main() {
	if err := run(); err != nil {
		slog.Error("startup failed", "error", err.Error())
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := openDatabase(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}

	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.AccessTokenTTL)
	authService := auth.NewService(db, auth.NewArgon2Hasher(), tokens, auth.Settings{
		AccessTTL: cfg.AccessTokenTTL, RefreshTTL: cfg.RefreshTokenTTL,
		PasswordMinLength:   cfg.PasswordMinLength,
		RequireVerification: cfg.RequireEmailVerification, DevMode: cfg.DevMode,
	})
	profileService := profile.NewService(db)
	consentService := consent.NewService(db, cfg.ConsentPolicyVersion)
	networkService := network.NewService(db)
	matchingService := matching.NewService(db, newEmbedder(cfg.Embedding), matching.Config{
		Policy: domain.MatchingPolicy{
			WeightSkill:          cfg.Matching.WeightSkill,
			WeightTrust:          cfg.Matching.WeightTrust,
			WeightFreshness:      cfg.Matching.WeightFreshness,
			WeightCompleteness:   cfg.Matching.WeightCompleteness,
			FreshnessHalfLife:    cfg.Matching.FreshnessHalfLife,
			ScoreVersion:         cfg.Matching.ScoreVersion,
			MaxAttempts:          cfg.Matching.MaxAttempts,
			RejectedCooldown:     cfg.Matching.RejectedCooldown,
			IntroExpiry:          cfg.Matching.IntroExpiry,
			MinCommunitySize:     cfg.Matching.MinCommunitySize,
			SemanticScoreVersion: cfg.Matching.SemanticScoreVersion,
			MinSimilarity:        cfg.Matching.MinSimilarity,
			SkillSimilarity:      cfg.Matching.SkillSimilarity,
		},
		PolicyVersion: cfg.ConsentPolicyVersion,
		MaxOpenIntros: cfg.Quotas.OpenIntrosPerContact,
	}, logger)
	requestService := request.NewService(db, matchingService, db, db, request.Settings{
		PolicyVersion: cfg.ConsentPolicyVersion, MaxLength: cfg.Quotas.MaxRequestLength,
		OpenRequests:   cfg.Quotas.OpenRequestsPerRequester,
		RequestsPerDay: cfg.Quotas.RequestsPerDay, MaxAttempts: cfg.Matching.MaxAttempts,
		IntroExpiry: cfg.Matching.IntroExpiry,
	})
	introService := intro.NewService(db, intro.Settings{
		SystemMessageTemplate: cfg.Messages["CHAT_SYSTEM_MESSAGE"],
	})
	chatService := chat.NewService(db, chat.Settings{
		MaxMessageLength:  cfg.Quotas.MaxMessageLength,
		MessagesPerMinute: cfg.Quotas.MessagesPerMinute,
		AutoCompleteAfter: cfg.Quotas.AutoCompleteAfter,
	})
	notificationService := notification.NewService(db)
	privacyService := privacy.NewService(db)
	pointsService := points.NewService(db, points.Settings{
		StartBalance: cfg.Points.StartBalance,
		HistoryLimit: cfg.Points.HistoryLimit,
	})

	m := cfg.Messages
	dealService := deal.NewService(db, deal.Settings{
		MaxOffer: cfg.Points.MaxOffer, MaxNoteLength: cfg.Points.MaxNoteLength,
		StartBalance: cfg.Points.StartBalance,
		Templates: deal.Templates{
			Offered: m["DEAL_OFFERED_MESSAGE"], Accepted: m["DEAL_ACCEPTED_MESSAGE"],
			Declined: m["DEAL_DECLINED_MESSAGE"], Withdrawn: m["DEAL_WITHDRAWN_MESSAGE"],
			Completed: m["DEAL_COMPLETED_MESSAGE"], ChatCompleted: m["CHAT_COMPLETED_MESSAGE"],
			JobDeclined: m["JOB_DECLINED_MESSAGE"],
		},
	})

	adminService := adminservice.NewService(db)
	adminHandler := handler.NewAdminHandler(handler.AdminDeps{
		Config: cfg, Auth: authService, Service: adminService, Logger: logger,
	})

	h := handler.New(handler.Deps{
		Config: cfg, Auth: authService, Profile: profileService, Consent: consentService,
		Network: networkService, Requests: requestService, Intros: introService,
		Chats: chatService, Notifications: notificationService, Privacy: privacyService,
		Points: pointsService, Deals: dealService, Tokens: tokens, Admin: adminHandler, Logger: logger,
	})

	background := worker.New(introService, chatService, logger, cfg.WorkerInterval)
	go background.Run(ctx)
	go warmUpEmbedder(ctx, cfg.Embedding, logger)

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           h.Router(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		logger.Info("api listening", "port", cfg.Port, "platform", cfg.PlatformName)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return nil
	case err := <-errCh:
		return err
	}
}

// newEmbedder returns the cached local Ollama embedder, or nil to make the
// matcher use keyword matching only.
func newEmbedder(cfg config.Embedding) matching.Embedder {
	if !cfg.Enabled {
		return nil
	}
	client := &http.Client{Timeout: cfg.Timeout}
	return matching.NewCachedEmbedder(
		ollama.NewEmbedder(client, cfg.OllamaURL, cfg.Model, cfg.KeepAlive), cfg.CacheSize)
}

// warmUpEmbedder loads the model in the background so the first match does
// not hit the short request timeout and fall back to keyword matching.
func warmUpEmbedder(ctx context.Context, cfg config.Embedding, logger *slog.Logger) {
	if !cfg.Enabled {
		return
	}
	client := &http.Client{Timeout: cfg.WarmupTimeout}
	embedder := ollama.NewEmbedder(client, cfg.OllamaURL, cfg.Model, cfg.KeepAlive)
	if _, err := embedder.Embed(ctx, []string{cfg.Model}); err != nil {
		logger.Warn("embedding model warm-up failed; matching falls back to keywords until it is reachable",
			"model", cfg.Model, "error", err.Error())
		return
	}
	logger.Info("embedding model ready", "model", cfg.Model)
}

func openDatabase(ctx context.Context, dsn string) (*postgres.DB, error) {
	var lastErr error
	for attempt := 0; attempt < 30; attempt++ {
		db, err := postgres.Open(ctx, dsn)
		if err == nil {
			return db, nil
		}
		lastErr = err
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return nil, fmt.Errorf("database unavailable: %w", lastErr)
}

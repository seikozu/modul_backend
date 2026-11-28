package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"

	"modul11/app/repository"
	"modul11/app/service"
	"modul11/config"
	"modul11/database"
	"modul11/helper"
	"modul11/route"
)

const minSecretLength = 32

func main() {
	config.LoadEnv()
	logger := config.NewLogger()

	// Parse flag CLI role (-role=api | worker | all)
	roleFlag := flag.String("role", config.GetEnv("APP_ROLE", "all"), "api | worker | all")
	flag.Parse()

	role := *roleFlag
	runAPI := role == "api" || role == "all"
	runWorker := role == "worker" || role == "all"

	if !runAPI && !runWorker {
		logger.Error("role tidak dikenal", slog.String("role", role))
		os.Exit(1)
	}

	// Pool PostgreSQL
	pool, err := database.NewPool(context.Background())
	if err != nil {
		logger.Error("gagal terhubung ke PostgreSQL", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var app *fiber.App
	if runAPI {
		app = startAPI(logger, pool)
		if app == nil {
			os.Exit(1)
		}
	}

	var stopWorker func()
	if runWorker {
		stopWorker = startWorker(ctx, logger, pool)
		if stopWorker == nil {
			os.Exit(1)
		}
	}

	logger.Info("aplikasi berjalan", slog.String("role", role))
	<-ctx.Done()

	// Graceful shutdown
	if app != nil {
		if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
			logger.Error("shutdown HTTP tidak rapi", slog.String("error", err.Error()))
		}
	}
	if stopWorker != nil {
		stopWorker()
	}
	logger.Info("aplikasi berhenti dengan rapi")
}

func startAPI(logger *slog.Logger, pool *pgxpool.Pool) *fiber.App {
	mongoClient, err := database.NewMongoClient(context.Background())
	if err != nil {
		logger.Error("gagal terhubung ke MongoDB", slog.String("error", err.Error()))
		return nil
	}
	mongoDB := mongoClient.Database(config.GetEnv("MONGO_DATABASE", "praktikum_backend"))

	txManager := repository.NewTxManager(pool)
	studentRepo := repository.NewStudentRepository(pool)
	userRepo := repository.NewUserRepository(pool)
	tokenRepo := repository.NewTokenRepository(pool)
	courseRepo := repository.NewCourseRepository(pool)
	outboxRepo := repository.NewOutboxRepository(pool)
	notificationRepo := repository.NewNotificationRepository(pool)
	reviewRepo := repository.NewReviewRepository(mongoDB)
	portfolioRepo := repository.NewPortfolioRepository(mongoDB)

	if err := reviewRepo.EnsureIndexes(context.Background()); err != nil {
		logger.Error("gagal membuat index MongoDB course_reviews", slog.String("error", err.Error()))
		return nil
	}
	if err := portfolioRepo.EnsureIndexes(context.Background()); err != nil {
		logger.Error("gagal membuat index MongoDB student_portfolios", slog.String("error", err.Error()))
		return nil
	}

	jwtSecret := config.GetEnv("JWT_SECRET", "80deb7ec26fa6b775854a4972e7563306239730cf833437a6d7450e2f46c7625")
	if len(jwtSecret) < minSecretLength {
		logger.Error("JWT_SECRET tidak diisi atau terlalu pendek", slog.Int("minimal_karakter", minSecretLength))
		return nil
	}
	jwtIssuer := config.GetEnv("JWT_ISSUER", "modul-backend")
	jwtTTL := time.Duration(config.GetEnvInt("JWT_ACCESS_TTL_MINUTES", 15)) * time.Minute
	refreshTTL := time.Duration(config.GetEnvInt("JWT_REFRESH_TTL_DAYS", 7)) * 24 * time.Hour

	jwtManager := helper.NewJWTManager(jwtSecret, jwtIssuer, jwtTTL)

	rows, err := pool.Query(context.Background(), `SELECT rp.role_name, rp.permission_name FROM role_permissions rp`)
	if err != nil {
		logger.Error("gagal query role_permissions", slog.String("error", err.Error()))
		return nil
	}
	defer rows.Close()

	rawPermissions := make(map[string][]string)
	for rows.Next() {
		var role, perm string
		if err := rows.Scan(&role, &perm); err == nil {
			rawPermissions[role] = append(rawPermissions[role], perm)
		}
	}
	permissions := helper.NewPermissionSet(rawPermissions)

	inspector := asynq.NewInspector(config.RedisOpt())

	studentService := service.NewStudentService(studentRepo, permissions)
	authService := service.NewAuthService(userRepo, tokenRepo, jwtManager, refreshTTL)
	courseService := service.NewCourseService(courseRepo, outboxRepo, txManager)
	reviewService := service.NewReviewService(reviewRepo, courseRepo, permissions)
	portfolioService := service.NewPortfolioService(portfolioRepo, studentRepo)
	notificationService := service.NewNotificationService(notificationRepo, outboxRepo, inspector)

	app := config.NewApp(logger, route.Dependencies{
		Pool:                pool,
		Mongo:               mongoClient,
		JWT:                 jwtManager,
		Permissions:         permissions,
		StudentService:      studentService,
		AuthService:         authService,
		CourseService:       courseService,
		ReviewService:       reviewService,
		PortfolioService:    portfolioService,
		NotificationService: notificationService,
	})

	app.Hooks().OnShutdown(func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = inspector.Close()
		return mongoClient.Disconnect(ctx)
	})

	port := config.GetEnv("APP_PORT", "3000")
	go func() {
		if err := app.Listen(":" + port); err != nil {
			logger.Error("server HTTP berhenti", slog.String("error", err.Error()))
		}
	}()
	logger.Info("server HTTP berjalan", slog.String("port", port))
	return app
}
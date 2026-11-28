package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/hibiken/asynq"

	_ "modul12/docs" 
	"modul12/app/repository"
	"modul12/app/service"
	"modul12/config"
	"modul12/database"
	"modul12/helper"
	"modul12/route"
)

// @title                       API KRS Praktikum Backend Lanjut
// @version                     1.0
// @description                 API pendaftaran kelas (KRS), ulasan kelas, dan notifikasi.
// @description                 Seluruh endpoint selain /auth memerlukan access token.
// @BasePath                    /api/v1
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Isi dengan: Bearer <access_token>
func main() {
	logger := config.NewLogger()

	// 1. PostgreSQL Pool
	pool, err := database.NewPool(context.Background())
	if err != nil {
		logger.Error("gagal terhubung ke PostgreSQL", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	// 2. MongoDB Client
	mongoClient, err := database.NewMongoClient(context.Background())
	if err != nil {
		logger.Error("gagal terhubung ke MongoDB", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = mongoClient.Disconnect(ctx)
	}()
	mongoDB := mongoClient.Database(config.GetEnv("MONGO_DATABASE", "praktikum_backend"))

	// 3. Repositories
	txManager := repository.NewTxManager(pool)
	studentRepo := repository.NewStudentRepository(pool)
	userRepo := repository.NewUserRepository(pool)
	tokenRepo := repository.NewTokenRepository(pool)
	courseRepo := repository.NewCourseRepository(pool)
	outboxRepo := repository.NewOutboxRepository(pool)
	reviewRepo := repository.NewReviewRepository(mongoDB)
	portfolioRepo := repository.NewPortfolioRepository(mongoDB)
	notificationRepo := repository.NewNotificationRepository(pool)

	// Pastikan index MongoDB dibuat untuk ulasan dan portofolio
	if err := reviewRepo.EnsureIndexes(context.Background()); err != nil {
		logger.Error("gagal membuat index MongoDB course_reviews", slog.String("error", err.Error()))
		os.Exit(1)
	}
	if err := portfolioRepo.EnsureIndexes(context.Background()); err != nil {
		logger.Error("gagal membuat index MongoDB student_portfolios", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// 4. JWT & Permissions
	jwtSecret := config.GetEnv("JWT_SECRET", "secret-key-praktikum")
	jwtIssuer := config.GetEnv("JWT_ISSUER", "prak-backend")
	jwtTTL := time.Duration(config.GetEnvInt("JWT_TTL_MINUTES", 60)) * time.Minute
	refreshTTL := time.Duration(config.GetEnvInt("REFRESH_TOKEN_TTL_DAYS", 7)) * 24 * time.Hour

	jwtManager := helper.NewJWTManager(jwtSecret, jwtIssuer, jwtTTL)

	rows, err := pool.Query(context.Background(), `
		SELECT rp.role_name, rp.permission_name 
		FROM role_permissions rp
	`)
	if err != nil {
		logger.Error("gagal query role_permissions", slog.String("error", err.Error()))
		os.Exit(1)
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

	// 5. Inspector & Services
	inspector := asynq.NewInspector(config.RedisOpt())
	defer inspector.Close()

	studentService := service.NewStudentService(studentRepo, permissions)
	authService := service.NewAuthService(userRepo, tokenRepo, jwtManager, refreshTTL)
	courseService := service.NewCourseService(courseRepo, outboxRepo, txManager)
	reviewService := service.NewReviewService(reviewRepo, courseRepo, permissions)
	portfolioService := service.NewPortfolioService(portfolioRepo, studentRepo)
	notificationService := service.NewNotificationService(notificationRepo, outboxRepo, inspector)

	// 6. App & Routes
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
		EnableSwagger:       config.GetEnv("SWAGGER_ENABLED", "false") == "true",
	})

	port := config.GetEnv("APP_PORT", "3000")
	logger.Info("server berjalan di port " + port)
	if err := app.Listen(":" + port); err != nil {
		logger.Error("server berhenti dengan error", slog.String("error", err.Error()))
	}
}
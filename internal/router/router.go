package router

import (
	"time"

	"finvera-be/internal/config"
	"finvera-be/internal/cron"
	"finvera-be/internal/handler"
	"finvera-be/internal/middleware"
	"finvera-be/internal/repository"
	"finvera-be/internal/service"

	_ "finvera-be/docs" // swagger docs

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRouter wires all dependencies, registers routes, and returns the CronService
// so main.go does not need to duplicate dependency initialization.
func SetupRouter(r *gin.Engine, db *gorm.DB, cfg *config.Config) *cron.CronService {
	// ─── Swagger UI ──────────────────────────────────────────────────────
	if !cfg.IsProduction() {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	// ─── Dependency Injection (single source of truth) ────────────────────
	// Repositories
	userRepo := repository.NewUserRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	tagRepo := repository.NewTagRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	scheduledRepo := repository.NewScheduledTransactionRepository(db)
	goalRepo := repository.NewGoalRepository(db)
	budgetRepo := repository.NewBudgetRepository(db)
	templateRepo := repository.NewTemplateRepository(db)

	// Services
	authService := service.NewAuthService(userRepo)
	userService := service.NewUserService(userRepo)
	accountService := service.NewAccountService(accountRepo, userRepo)
	categoryService := service.NewCategoryService(categoryRepo)
	tagService := service.NewTagService(tagRepo)
	transactionService := service.NewTransactionService(transactionRepo, accountRepo, categoryRepo, tagRepo)
	scheduledService := service.NewScheduledTransactionService(scheduledRepo, accountRepo, categoryRepo)
	goalService := service.NewGoalService(goalRepo)
	budgetService := service.NewBudgetService(budgetRepo, categoryRepo)
	healthService := service.NewFinancialHealthService(db)
	templateService := service.NewTemplateService(templateRepo, accountRepo, categoryRepo, tagRepo)

	// Handlers
	authHandler := handler.NewAuthHandler(authService, cfg)
	userHandler := handler.NewUserHandler(userService, cfg)
	accountHandler := handler.NewAccountHandler(accountService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	tagHandler := handler.NewTagHandler(tagService)
	transactionHandler := handler.NewTransactionHandler(transactionService)
	scheduledHandler := handler.NewScheduledTransactionHandler(scheduledService)
	goalHandler := handler.NewGoalHandler(goalService)
	budgetHandler := handler.NewBudgetHandler(budgetService)
	healthHandler := handler.NewFinancialHealthHandler(healthService)
	templateHandler := handler.NewTemplateHandler(templateService)

	// ─── Rate Limiters ────────────────────────────────────────────────────
	// Auth endpoints: max 10 requests per minute per IP (brute force protection)
	authRateLimiter := middleware.NewRateLimiter(10, time.Minute)
	// General API: max 120 requests per minute per IP
	apiRateLimiter := middleware.NewRateLimiter(120, time.Minute)

	// ─── API v1 Routes ────────────────────────────────────────────────────
	v1 := r.Group("/api/v1")
	v1.Use(apiRateLimiter.Middleware())
	{
		auth := v1.Group("/auth")
		auth.Use(authRateLimiter.Middleware())
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/logout", authHandler.Logout)
		}

		v1.GET("/preset-categories", categoryHandler.GetPresetCategories)

		// Protected Routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		{
			// Users
			users := protected.Group("/users")
			{
				users.GET("/me", userHandler.GetProfile)
				users.PUT("/me", userHandler.UpdateProfile)
				users.PATCH("/me/settings", userHandler.UpdateSettings)
				users.PUT("/me/password", userHandler.ChangePassword)
			}

			// Accounts
			accounts := protected.Group("/accounts")
			{
				accounts.POST("", accountHandler.CreateAccount)
				accounts.GET("", accountHandler.GetAccounts)
				accounts.GET("/:id", accountHandler.GetAccountByID)
				accounts.PUT("/:id", accountHandler.UpdateAccount)
				accounts.DELETE("/:id", accountHandler.DeleteAccount)
			}

			// Categories
			categories := protected.Group("/categories")
			{
				categories.POST("", categoryHandler.CreateCategory)
				categories.GET("", categoryHandler.GetCategories)
				categories.GET("/:id", categoryHandler.GetCategoryByID)
				categories.PUT("/:id", categoryHandler.UpdateCategory)
				categories.DELETE("/:id", categoryHandler.DeleteCategory)
			}

			// Tags
			tags := protected.Group("/tags")
			{
				tags.POST("", tagHandler.CreateTag)
				tags.GET("", tagHandler.GetTags)
				tags.GET("/:id", tagHandler.GetTagByID)
				tags.PUT("/:id", tagHandler.UpdateTag)
				tags.DELETE("/:id", tagHandler.DeleteTag)
			}

			// Transactions
			transactions := protected.Group("/transactions")
			{
				transactions.GET("/summary", transactionHandler.GetSummary)
				transactions.POST("", transactionHandler.CreateTransaction)
				transactions.GET("", transactionHandler.GetTransactions)
				transactions.GET("/:id", transactionHandler.GetTransactionByID)
				transactions.PUT("/:id", transactionHandler.UpdateTransaction)
				transactions.DELETE("/:id", transactionHandler.DeleteTransaction)
			}

			// Scheduled Transactions
			scheduled := protected.Group("/scheduled")
			{
				scheduled.POST("", scheduledHandler.CreateScheduled)
				scheduled.GET("", scheduledHandler.GetScheduleds)
				scheduled.GET("/:id", scheduledHandler.GetScheduledByID)
				scheduled.PUT("/:id", scheduledHandler.UpdateScheduled)
				scheduled.DELETE("/:id", scheduledHandler.DeleteScheduled)
			}

			// Financial Goals
			goals := protected.Group("/goals")
			{
				goals.POST("", goalHandler.CreateGoal)
				goals.GET("", goalHandler.GetGoals)
				goals.GET("/:id", goalHandler.GetGoalByID)
				goals.PUT("/:id", goalHandler.UpdateGoal)
				goals.PATCH("/:id/deposit", goalHandler.DepositGoal)
				goals.DELETE("/:id", goalHandler.DeleteGoal)
			}

			// Budgets
			budgets := protected.Group("/budgets")
			{
				budgets.POST("", budgetHandler.CreateBudget)
				budgets.GET("", budgetHandler.GetBudgets)
				budgets.GET("/summary", budgetHandler.GetSummary)
				budgets.PUT("/:id", budgetHandler.UpdateBudget)
				budgets.DELETE("/:id", budgetHandler.DeleteBudget)
			}

			// Financial Health
			protected.GET("/financial-health", healthHandler.GetHealth)

			// Templates
			templates := protected.Group("/templates")
			{
				templates.POST("", templateHandler.CreateTemplate)
				templates.GET("", templateHandler.GetTemplates)
				templates.GET("/:id", templateHandler.GetTemplateByID)
				templates.PUT("/:id", templateHandler.UpdateTemplate)
				templates.DELETE("/:id", templateHandler.DeleteTemplate)
			}
		}
	}

	// Return cron service so main.go can start it without re-instantiating deps
	return cron.NewCronService(db, transactionService)
}

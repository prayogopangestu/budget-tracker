package route

import (
	"github.com/gin-gonic/gin"

	"backend-budget-tracker/internal/application/port/input"
	"backend-budget-tracker/internal/infrastructure/auth"
	"backend-budget-tracker/internal/infrastructure/logger"
	"backend-budget-tracker/internal/presentation/handler"
	"backend-budget-tracker/internal/presentation/middleware"
)

// Routes holds all the input ports (use cases) and dependencies
type Routes struct {
	AuthInputPort        input.AuthInputPort
	UserInputPort        input.UserInputPort
	TransactionInputPort input.TransactionInputPort
	CategoryInputPort    input.CategoryInputPort
	BudgetInputPort      input.BudgetInputPort
	RecurringInputPort   input.RecurringInputPort
	ReportInputPort      input.ReportInputPort
	Logger               *logger.Logger
	JWTManager           *auth.JWTManager
}

// SetupRoutes configures all API routes
func SetupRoutes(r *gin.Engine, routes *Routes) {
	// Global middleware
	r.Use(middleware.CORS())
	r.Use(middleware.Logging(routes.Logger))
	r.Use(middleware.ErrorHandling(routes.Logger))

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1 group
	v1 := r.Group("/api/v1")
	{
		// Public routes (no authentication required)
		authGroup := v1.Group("/auth")
		{
			authHandler := handler.NewAuthHandler(routes.AuthInputPort)
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
			authGroup.POST("/refresh", authHandler.RefreshToken)
			authGroup.GET("/validate", authHandler.ValidateToken)
		}

		// Protected routes (authentication required)
		protected := v1.Group("")
		protected.Use(middleware.Auth(routes.JWTManager))
		{
			// Auth routes
			authHandler := handler.NewAuthHandler(routes.AuthInputPort)
			authGroup := protected.Group("/auth")
			{
				authGroup.POST("/logout", authHandler.Logout)
			}

			// User routes
			userHandler := handler.NewUserHandler(routes.UserInputPort)
			usersGroup := protected.Group("/users")
			{
				usersGroup.GET("/profile", userHandler.GetProfile)
				usersGroup.PUT("/profile", userHandler.UpdateProfile)
				usersGroup.DELETE("/profile", userHandler.DeleteProfile)
				usersGroup.GET("/:id", middleware.RBAC("admin"), userHandler.GetUserByID)
				usersGroup.GET("", middleware.RBAC("admin"), userHandler.ListUsers)
			}

			// Transaction routes
			transactionHandler := handler.NewTransactionHandler(routes.TransactionInputPort)
			transactionsGroup := protected.Group("/transactions")
			{
				transactionsGroup.POST("", transactionHandler.CreateTransaction)
				transactionsGroup.GET("/:id", transactionHandler.GetTransaction)
				transactionsGroup.GET("", transactionHandler.ListTransactions)
				transactionsGroup.PUT("/:id", transactionHandler.UpdateTransaction)
				transactionsGroup.DELETE("/:id", transactionHandler.DeleteTransaction)
				transactionsGroup.GET("/summary", transactionHandler.GetSummary)
			}

			// Category routes
			categoryHandler := handler.NewCategoryHandler(routes.CategoryInputPort)
			categoriesGroup := protected.Group("/categories")
			{
				categoriesGroup.POST("", categoryHandler.CreateCategory)
				categoriesGroup.GET("/:id", categoryHandler.GetCategory)
				categoriesGroup.GET("", categoryHandler.ListCategories)
				categoriesGroup.PUT("/:id", categoryHandler.UpdateCategory)
				categoriesGroup.DELETE("/:id", categoryHandler.DeleteCategory)
			}

			// Budget routes
			budgetHandler := handler.NewBudgetHandler(routes.BudgetInputPort)
			budgetsGroup := protected.Group("/budgets")
			{
				budgetsGroup.POST("", budgetHandler.CreateBudget)
				budgetsGroup.GET("/:id", budgetHandler.GetBudget)
				budgetsGroup.GET("", budgetHandler.ListBudgets)
				budgetsGroup.PUT("/:id", budgetHandler.UpdateBudget)
				budgetsGroup.DELETE("/:id", budgetHandler.DeleteBudget)
				budgetsGroup.GET("/progress", budgetHandler.GetBudgetProgress)
			}

			// Recurring transaction routes
			recurringHandler := handler.NewRecurringHandler(routes.RecurringInputPort)
			recurringGroup := protected.Group("/recurring")
			{
				recurringGroup.POST("", recurringHandler.CreateRecurringTransaction)
				recurringGroup.GET("/:id", recurringHandler.GetRecurringTransaction)
				recurringGroup.GET("", recurringHandler.ListRecurringTransactions)
				recurringGroup.PUT("/:id", recurringHandler.UpdateRecurringTransaction)
				recurringGroup.DELETE("/:id", recurringHandler.DeleteRecurringTransaction)
				recurringGroup.POST("/:id/skip", recurringHandler.SkipNextOccurrence)
			}

			// Report routes
			reportHandler := handler.NewReportHandler(routes.ReportInputPort)
			reportsGroup := protected.Group("/reports")
			{
				reportsGroup.GET("/monthly/:year/:month", reportHandler.GetMonthlyReport)
				reportsGroup.GET("/yearly/:year", reportHandler.GetYearlyReport)
				reportsGroup.GET("/category-breakdown", reportHandler.GetCategoryBreakdown)
				reportsGroup.GET("/trends", reportHandler.GetTrends)
			}
		}
	}
}

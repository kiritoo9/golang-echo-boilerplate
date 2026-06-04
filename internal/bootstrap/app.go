package bootstrap

import (
	"wecomerz-be/configs"
	database "wecomerz-be/database"
	"wecomerz-be/internal/delivery/http/handlers"
	"wecomerz-be/internal/delivery/http/routes"
	"wecomerz-be/internal/repository"
	"wecomerz-be/internal/usecase"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

// CustomValidator wraps go-playground/validator
type CustomValidator struct {
	validator *validator.Validate
}

func (cv *CustomValidator) Validate(i interface{}) error {
	if err := cv.validator.Struct(i); err != nil {
		return err
	}
	return nil
}

type App struct {
	Echo *echo.Echo
}

func NewApp(config *configs.Config) *App {
	// Init cores
	e := echo.New()

	// Set validator
	e.Validator = &CustomValidator{validator: validator.New()}

	// Set prefix endpoint
	publicApi := e.Group("/api")

	// DB connection
	DB := database.Connection(*config)

	// Load repositories
	rolesRepo := repository.NewRolesRepository(DB)
	usersRepo := repository.NewUsersRepository(DB)
	tenantsRepo := repository.NewTenantsRepository(DB)
	tenantBranchesRepo := repository.NewTenantBranchesRepository(DB)
	tenantUsersRepo := repository.NewTenantUsersRepository(DB)
	userSessionsRepo := repository.NewUserSessionsRepository(DB)

	// Load usecases
	healthUC := usecase.NewHealthUsecase()
	authUC := usecase.NewAuthUsecase(usersRepo, tenantsRepo, tenantBranchesRepo, tenantUsersRepo, rolesRepo, userSessionsRepo)
	rolesUC := usecase.NewRolesUsecase(rolesRepo)

	// load handlers
	healthHandler := handlers.NewHealthHandler(healthUC)
	authHandler := handlers.NewAuthHandler(authUC, DB)
	rolesHandler := handlers.NewRolesHandler(rolesUC)

	// load routes
	routes.NewHealthRoutes(publicApi, healthHandler)
	routes.NewAuthRoutes(publicApi, authHandler)
	routes.NewRolesRoutes(publicApi, rolesHandler)

	// return
	return &App{
		Echo: e,
	}
}

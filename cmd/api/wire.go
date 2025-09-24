//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
)

// Wire sets for dependency injection
var (
	// InfrastructureSet provides all// Infrastructure providers
	InfrastructureSet = wire.NewSet(
		ProvideConfig,
		ProvideLogger,
		ProvideMetrics,
		ProvideMetricsInterface,
		ProvideDB,
		ProvideRedis,
		ProvideRedisConnectionManager,
		ProvideDatabaseManager,
		// Repository Factory Providers
		ProvideUserRepositoryFactory,
		ProvideRoleRepositoryFactory,
		ProvidePermissionRepositoryFactory,
		ProvideAuditRepositoryFactory,
		ProvideTransactionManager,
	)

	// ApplicationSet provides all application layer dependencies
	ApplicationSet = wire.NewSet(
		// Repositories
		ProvideUserRepository,
		ProvideRoleRepository,
		ProvidePermissionRepository,
		ProvideAuditRepository,

		// Services
		ProvideTokenService,
		ProvideEmailService,
		ProvideCacheService,
		ProvideAuthConfig,
		ProvideAuthService,
		ProvideUserService,
		ProvideBlacklistService,
		ProvideJWTService,

		// Mappers
		ProvideAuthMapper,
		ProvideUserMapper,

		// Utils
		ProvideUtilsValidator,
		ProvideEventBus,

		// Use Cases
		ProvideLoginUseCase,
		ProvideLogoutUseCase,
		ProvideRegisterUseCase,
		ProvideRefreshTokenUseCase,
		ProvideVerifyEmailUseCase,
		ProvideForgotPasswordUseCase,
		ProvideResetPasswordUseCase,
		ProvideChangePasswordUseCase,
		ProvideCreateUserUseCase,
		ProvideGetUserUseCase,
		ProvideListUsersUseCase,
		ProvideUpdateUserUseCase,
		ProvideDeleteUserUseCase,
	)

	// PresentationSet provides all presentation layer dependencies
	PresentationSet = wire.NewSet(
		// Validators
		ProvideValidator,

		// Handlers
		ProvideAuthHandler,
		ProvideUserHandler,
		ProvideAdminHandler,
		ProvideHealthHandler,

		// Middleware Configs
		ProvideRBACConfig,
		ProvideSecurityConfig,
		ProvideCORSConfig,
		ProvideRecoveryMiddlewareConfig,
		ProvideRequestIDConfig,

		// Middleware
		ProvideAuthMiddleware,
		ProvideRBACMiddleware,
		ProvideSecurityMiddleware,
		ProvideCORSMiddleware,
		ProvideRecoveryMiddleware,
		ProvideRequestIDMiddleware,

		// Router
		ProvideRouter,
	)

	// CompleteSet combines all sets
	CompleteSet = wire.NewSet(
		InfrastructureSet,
		ApplicationSet,
		PresentationSet,
		ProvideContainer,
	)
)

// InitializeContainer creates and configures the complete dependency container
func InitializeContainer() (*Container, error) {
	wire.Build(CompleteSet)
	return &Container{}, nil
}

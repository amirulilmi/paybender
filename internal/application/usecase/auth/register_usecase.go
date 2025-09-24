package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-devlab-boilerplate/internal/application/dto/request"
	"github.com/golang-devlab-boilerplate/internal/application/dto/response"
	"github.com/golang-devlab-boilerplate/internal/application/mapper"
	"github.com/golang-devlab-boilerplate/internal/domain/entity"
	"github.com/golang-devlab-boilerplate/internal/domain/repository"
	"github.com/golang-devlab-boilerplate/internal/domain/service"
	"github.com/golang-devlab-boilerplate/internal/domain/valueobject"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/security"
	"github.com/golang-devlab-boilerplate/pkg/errors"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/utils"
)

// RegisterUseCase handles user registration business logic
type RegisterUseCase struct {
	userRepo       repository.UserRepository
	userService    service.UserService
	jwtService     security.JWTServiceInterface
	transactionMgr repository.TransactionManager
	emailService   service.EmailService
	mapper         *mapper.AuthMapper
	validator      *utils.Validator
	logger         logger.Logger
}

// NewRegisterUseCase creates a new register use case
func NewRegisterUseCase(
	userRepo repository.UserRepository,
	userService service.UserService,
	jwtService security.JWTServiceInterface,
	transactionMgr repository.TransactionManager,
	emailService service.EmailService,
	mapper *mapper.AuthMapper,
	validator *utils.Validator,
	logger logger.Logger,
) *RegisterUseCase {
	return &RegisterUseCase{
		userRepo:       userRepo,
		userService:    userService,
		jwtService:     jwtService,
		transactionMgr: transactionMgr,
		emailService:   emailService,
		mapper:         mapper,
		validator:      validator,
		logger:         logger,
	}
}

// Execute performs user registration with email verification
func (uc *RegisterUseCase) Execute(ctx context.Context, request *request.RegisterRequest) (*response.RegisterResponse, error) {
	// Validate request
	validator := utils.NewValidator()
	validator.Required("email", request.Email)
	validator.Email("email", request.Email)
	validator.Required("username", request.Username)
	validator.MinLength("username", request.Username, 3)
	validator.MaxLength("username", request.Username, 50)
	validator.Required("password", request.Password)
	validator.MinLength("password", request.Password, 8)
	validator.Required("first_name", request.FirstName)
	validator.Required("last_name", request.LastName)

	if validator.HasErrors() {
		uc.logger.Error("Invalid registration request", logger.Fields{"errors": validator.GetErrors()})
		return nil, errors.NewValidationError("Invalid registration data")
	}

	// Check if passwords match
	if request.Password != request.PasswordConfirm {
		return nil, errors.NewValidationError("Passwords do not match")
	}

	// Check if email already exists
	exists, err := uc.userRepo.ExistsByEmail(ctx, request.Email)
	if err != nil {
		uc.logger.Error("Failed to check email existence", logger.Fields{"error": err.Error(), "email": request.Email})
		return nil, errors.NewInternalError("Failed to process registration")
	}
	if exists {
		return nil, errors.NewValidationError("Email address is already registered")
	}

	// Check if username already exists
	exists, err = uc.userRepo.ExistsByUsername(ctx, request.Username)
	if err != nil {
		uc.logger.Error("Failed to check username existence", logger.Fields{"error": err.Error(), "username": request.Username})
		return nil, errors.NewInternalError("Failed to process registration")
	}
	if exists {
		return nil, errors.NewValidationError("Username is already taken")
	}

	// Execute registration in transaction
	var user *entity.User
	var verificationToken string

	err = uc.transactionMgr.ExecuteInTransaction(ctx, nil, func(txCtx context.Context, tx repository.Transaction) error {
		// Create user using user service
		userCreationRequest := &service.UserCreationRequest{
			Email:    request.Email,
			Username: request.Username,
			Password: request.Password,
			Type:     entity.UserTypeRegular,
			Profile: &entity.UserProfile{
				FirstName: request.FirstName,
				LastName:  request.LastName,
			},
			CreatedBy: nil, // Self-registration
		}

		user, err = uc.userService.CreateUser(txCtx, userCreationRequest)
		if err != nil {
			return fmt.Errorf("failed to create user: %w", err)
		}

		// Generate email verification token
		verificationToken, err = uc.jwtService.GenerateVerificationToken(txCtx, user.ID, user.Email)
		if err != nil {
			return fmt.Errorf("failed to generate verification token: %w", err)
		}

		// Update user with verification token
		user.EmailVerifyToken = verificationToken
		expiryTime := time.Now().Add(24 * time.Hour) // 24 hours expiry
		user.EmailVerifyExpiry = &expiryTime

		if err := uc.userRepo.Update(txCtx, user); err != nil {
			return fmt.Errorf("failed to update user with verification token: %w", err)
		}

		return nil
	})

	if err != nil {
		uc.logger.Error("Registration failed", logger.Fields{"error": err.Error(), "email": request.Email})
		return nil, errors.NewInternalError("Failed to process registration")
	}

	// Send verification email (async, don't fail registration if this fails)
	go func() {
		ctx := context.Background() // Use background context for async operation
		if err := uc.sendVerificationEmail(ctx, user, verificationToken); err != nil {
			uc.logger.Error("Failed to send verification email", logger.Fields{"error": err.Error(), "user_id": user.ID.String(), "email": user.Email})
		}
	}()

	// Create response using mapper
	response := uc.mapper.ToRegisterResponse(
		user,
		true,  // requiresEmailVerification
		false, // requiresAdminApproval
		true,  // verificationEmailSent
		[]string{"Please check your email and click the verification link to activate your account."},
	)

	// Log successful registration
	uc.logger.Info("User registered successfully", logger.Fields{"user_id": user.ID.String(), "email": user.Email, "username": user.Username})

	return response, nil
}

// sendVerificationEmail sends email verification to the user
func (uc *RegisterUseCase) sendVerificationEmail(ctx context.Context, user *entity.User, token string) error {
	// Create verification link (this would typically be a frontend URL)
	verificationLink := fmt.Sprintf("https://yourapp.com/verify-email?token=%s", token)

	// Create email address value object
	userEmail, err := valueobject.NewEmail(user.Email)
	if err != nil {
		uc.logger.Error("Failed to create email value object", logger.Fields{"error": err.Error()})
		return errors.NewInternalError("Failed to process email address")
	}

	// Send email using email service template
	templateRequest := &service.EmailTemplateRequest{
		To:           []*valueobject.Email{userEmail},
		TemplateName: "email_verification",
		Variables: map[string]interface{}{
			"UserName":         user.Profile.FirstName,
			"VerificationURL":  verificationLink,
			"VerificationCode": token,
			"ExpiryHours":      "24",
			"CompanyName":      "Your Company",
		},
		Priority: service.EmailPriorityNormal,
	}

	_, err = uc.emailService.SendTemplateEmail(ctx, templateRequest)
	return err
}

// RegisterUseCaseInterface defines the contract for register use case
type RegisterUseCaseInterface interface {
	Execute(ctx context.Context, req *request.RegisterRequest) (*response.RegisterResponse, error)
}

// Ensure RegisterUseCase implements the interface
var _ RegisterUseCaseInterface = (*RegisterUseCase)(nil)

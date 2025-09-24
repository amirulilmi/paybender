package logger

import (
	"context"
	"io"	
	"time"
)

// LogLevel represents the severity level of a log entry
type LogLevel int

const (
	DebugLevel LogLevel = iota
	InfoLevel
	WarnLevel
	ErrorLevel
	FatalLevel
	PanicLevel
)

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case DebugLevel:
		return "debug"
	case InfoLevel:
		return "info"
	case WarnLevel:
		return "warn"
	case ErrorLevel:
		return "error"
	case FatalLevel:
		return "fatal"
	case PanicLevel:
		return "panic"
	default:
		return "unknown"
	}
}

// Fields represents structured logging fields
type Fields map[string]interface{}

// Logger defines the interface for structured logging
type Logger interface {
	// Core logging methods
	Debug(msg string, fields ...Fields)
	Info(msg string, fields ...Fields)
	Warn(msg string, fields ...Fields)
	Error(msg string, fields ...Fields)
	Fatal(msg string, fields ...Fields)
	Panic(msg string, fields ...Fields)

	// Formatted logging methods
	Debugf(format string, args ...interface{})
	Infof(format string, args ...interface{})
	Warnf(format string, args ...interface{})
	Errorf(format string, args ...interface{})
	Fatalf(format string, args ...interface{})
	Panicf(format string, args ...interface{})

	// Context-aware logging
	WithContext(ctx context.Context) Logger
	WithFields(fields Fields) Logger
	WithField(key string, value interface{}) Logger
	WithError(err error) Logger

	// Configuration methods
	SetLevel(level LogLevel)
	GetLevel() LogLevel
	SetOutput(output io.Writer)

	// Utility methods
	IsLevelEnabled(level LogLevel) bool
	Sync() error
	Close() error
}

// LoggerType represents the type of logger implementation
type LoggerType string

const (
	ZapLogger    LoggerType = "zap"
	LogrusLogger LoggerType = "logrus"
)

// Config holds the configuration for logger initialization
type Config struct {
	Type         LoggerType `json:"type" yaml:"type" mapstructure:"type"`
	Level        string     `json:"level" yaml:"level" mapstructure:"level"`
	Format       string     `json:"format" yaml:"format" mapstructure:"format"` // json, text, console
	Output       string     `json:"output" yaml:"output" mapstructure:"output"` // stdout, stderr, file path
	EnableColors bool       `json:"enable_colors" yaml:"enable_colors" mapstructure:"enable_colors"`
	EnableCaller bool       `json:"enable_caller" yaml:"enable_caller" mapstructure:"enable_caller"`
	CallerSkip   int        `json:"caller_skip" yaml:"caller_skip" mapstructure:"caller_skip"`
	MaxSize      int        `json:"max_size" yaml:"max_size" mapstructure:"max_size"` // MB
	MaxBackups   int        `json:"max_backups" yaml:"max_backups" mapstructure:"max_backups"`
	MaxAge       int        `json:"max_age" yaml:"max_age" mapstructure:"max_age"` // days
	Compress     bool       `json:"compress" yaml:"compress" mapstructure:"compress"`
	LocalTime    bool       `json:"local_time" yaml:"local_time" mapstructure:"local_time"`
}

// DefaultConfig returns the default logger configuration
func DefaultConfig() *Config {
	return &Config{
		Type:         ZapLogger,
		Level:        "info",
		Format:       "json",
		Output:       "stdout",
		EnableColors: false,
		EnableCaller: true,
		CallerSkip:   1,
		MaxSize:      100,
		MaxBackups:   3,
		MaxAge:       28,
		Compress:     true,
		LocalTime:    true,
	}
}

// Factory interface for creating logger instances
type Factory interface {
	CreateLogger(config *Config) (Logger, error)
	GetSupportedTypes() []LoggerType
}

// LoggerFactory is the main factory for creating logger instances
type LoggerFactory struct {
	factories map[LoggerType]Factory
}

// NewLoggerFactory creates a new logger factory instance
func NewLoggerFactory() *LoggerFactory {
	return &LoggerFactory{
		factories: make(map[LoggerType]Factory),
	}
}

// RegisterFactory registers a logger factory for a specific type
func (lf *LoggerFactory) RegisterFactory(loggerType LoggerType, factory Factory) {
	lf.factories[loggerType] = factory
}

// CreateLogger creates a logger instance based on the configuration
func (lf *LoggerFactory) CreateLogger(config *Config) (Logger, error) {
	if config == nil {
		config = DefaultConfig()
	}

	factory, exists := lf.factories[config.Type]
	if !exists {
		return nil, &LoggerError{
			Type:    "unsupported_logger_type",
			Message: "unsupported logger type: " + string(config.Type),
			Code:    "LOGGER_001",
		}
	}

	return factory.CreateLogger(config)
}

// GetSupportedTypes returns all supported logger types
func (lf *LoggerFactory) GetSupportedTypes() []LoggerType {
	types := make([]LoggerType, 0, len(lf.factories))
	for loggerType := range lf.factories {
		types = append(types, loggerType)
	}
	return types
}

// LoggerError represents errors that occur during logger operations
type LoggerError struct {
	Type      string    `json:"type"`
	Message   string    `json:"message"`
	Code      string    `json:"code"`
	Timestamp time.Time `json:"timestamp"`
	Context   Fields    `json:"context,omitempty"`
}

// Error implements the error interface
func (e *LoggerError) Error() string {
	return e.Message
}

// NewLoggerError creates a new logger error
func NewLoggerError(errorType, message, code string, context ...Fields) *LoggerError {
	err := &LoggerError{
		Type:      errorType,
		Message:   message,
		Code:      code,
		Timestamp: time.Now(),
	}

	if len(context) > 0 {
		err.Context = context[0]
	}

	return err
}

// Global logger factory instance
var globalFactory *LoggerFactory

// init initializes the global logger factory
func init() {
	globalFactory = NewLoggerFactory()
}

// RegisterGlobalFactory registers a factory in the global factory instance
func RegisterGlobalFactory(loggerType LoggerType, factory Factory) {
	globalFactory.RegisterFactory(loggerType, factory)
}

// NewLogger creates a new logger using the global factory
func NewLogger(config *Config) (Logger, error) {
	return globalFactory.CreateLogger(config)
}

// GetSupportedLoggerTypes returns supported logger types from global factory
func GetSupportedLoggerTypes() []LoggerType {
	return globalFactory.GetSupportedTypes()
}

// ParseLogLevel parses a string log level to LogLevel
func ParseLogLevel(level string) LogLevel {
	switch level {
	case "debug":
		return DebugLevel
	case "info":
		return InfoLevel
	case "warn", "warning":
		return WarnLevel
	case "error":
		return ErrorLevel
	case "fatal":
		return FatalLevel
	case "panic":
		return PanicLevel
	default:
		return InfoLevel
	}
}

// ValidateConfig validates the logger configuration
func ValidateConfig(config *Config) error {
	if config == nil {
		return NewLoggerError("invalid_config", "config cannot be nil", "LOGGER_002")
	}

	if config.Type == "" {
		return NewLoggerError("invalid_config", "logger type cannot be empty", "LOGGER_003")
	}

	if config.Level == "" {
		return NewLoggerError("invalid_config", "log level cannot be empty", "LOGGER_004")
	}

	if config.Format == "" {
		return NewLoggerError("invalid_config", "log format cannot be empty", "LOGGER_005")
	}

	if config.Output == "" {
		return NewLoggerError("invalid_config", "log output cannot be empty", "LOGGER_006")
	}

	if config.MaxSize <= 0 {
		return NewLoggerError("invalid_config", "max size must be greater than 0", "LOGGER_007")
	}

	if config.MaxBackups < 0 {
		return NewLoggerError("invalid_config", "max backups cannot be negative", "LOGGER_008")
	}

	if config.MaxAge <= 0 {
		return NewLoggerError("invalid_config", "max age must be greater than 0", "LOGGER_009")
	}

	return nil
}

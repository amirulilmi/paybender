package logger

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ZapLoggerImpl implements the Logger interface using Zap
type ZapLoggerImpl struct {
	logger *zap.Logger
	sugar  *zap.SugaredLogger
	config *Config
	level  *zap.AtomicLevel
}

// ZapFactory implements the Factory interface for Zap logger
type ZapFactory struct{}

// NewZapFactory creates a new Zap factory instance
func NewZapFactory() *ZapFactory {
	return &ZapFactory{}
}

// CreateLogger creates a new Zap logger instance
func (f *ZapFactory) CreateLogger(config *Config) (Logger, error) {
	if err := ValidateConfig(config); err != nil {
		return nil, err
	}

	return NewZapLogger(config)
}

// GetSupportedTypes returns the supported logger types
func (f *ZapFactory) GetSupportedTypes() []LoggerType {
	return []LoggerType{ZapLogger}
}

// NewZapLogger creates a new Zap logger with the given configuration
func NewZapLogger(config *Config) (*ZapLoggerImpl, error) {
	if config == nil {
		config = DefaultConfig()
	}

	// Create atomic level for dynamic level changes
	atomicLevel := zap.NewAtomicLevel()
	atomicLevel.SetLevel(parseZapLogLevel(config.Level))

	// Create encoder config
	encoderConfig := createZapEncoderConfig(config)

	// Create encoder based on format
	var encoder zapcore.Encoder
	switch strings.ToLower(config.Format) {
	case "json":
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	case "console", "text":
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	default:
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	}

	// Create writer syncer
	writeSyncer, err := createZapWriteSyncer(config)
	if err != nil {
		return nil, NewLoggerError("writer_creation_failed", err.Error(), "ZAP_001")
	}

	// Create core
	core := zapcore.NewCore(encoder, writeSyncer, atomicLevel)

	// Create logger options
	opts := createZapOptions(config)

	// Create logger
	zapLogger := zap.New(core, opts...)

	return &ZapLoggerImpl{
		logger: zapLogger,
		sugar:  zapLogger.Sugar(),
		config: config,
		level:  &atomicLevel,
	}, nil
}

// createZapEncoderConfig creates the encoder configuration for Zap
func createZapEncoderConfig(config *Config) zapcore.EncoderConfig {
	encoderConfig := zap.NewProductionEncoderConfig()

	// Configure time encoding
	if config.LocalTime {
		encoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05.000")
	} else {
		encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	}

	// Configure level encoding
	if config.EnableColors && (config.Format == "console" || config.Format == "text") {
		encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	}

	// Configure caller encoding
	if config.EnableCaller {
		encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	}

	// Configure duration encoding
	encoderConfig.EncodeDuration = zapcore.StringDurationEncoder

	// Configure name encoding
	encoderConfig.EncodeName = zapcore.FullNameEncoder

	return encoderConfig
}

// createZapWriteSyncer creates the write syncer for Zap
func createZapWriteSyncer(config *Config) (zapcore.WriteSyncer, error) {
	switch strings.ToLower(config.Output) {
	case "stdout":
		return zapcore.AddSync(os.Stdout), nil
	case "stderr":
		return zapcore.AddSync(os.Stderr), nil
	default:
		// File output - create directory if needed
		if err := ensureLogDirectory(config.Output); err != nil {
			return nil, err
		}

		// Open file for writing
		file, err := os.OpenFile(config.Output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file %s: %w", config.Output, err)
		}

		return zapcore.AddSync(file), nil
	}
}

// createZapOptions creates the options for Zap logger
func createZapOptions(config *Config) []zap.Option {
	opts := []zap.Option{
		zap.AddStacktrace(zapcore.ErrorLevel),
	}

	if config.EnableCaller {
		opts = append(opts, zap.AddCaller(), zap.AddCallerSkip(config.CallerSkip))
	}

	return opts
}

// ensureLogDirectory ensures the log directory exists
func ensureLogDirectory(logPath string) error {
	dir := filepath.Dir(logPath)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create log directory %s: %w", dir, err)
		}
	}
	return nil
}

// convertLogLevelToZap converts LogLevel to Zap log level
func convertLogLevelToZap(level LogLevel) zapcore.Level {
	switch level {
	case DebugLevel:
		return zapcore.DebugLevel
	case InfoLevel:
		return zapcore.InfoLevel
	case WarnLevel:
		return zapcore.WarnLevel
	case ErrorLevel:
		return zapcore.ErrorLevel
	case FatalLevel:
		return zapcore.FatalLevel
	case PanicLevel:
		return zapcore.PanicLevel
	default:
		return zapcore.InfoLevel
	}
}

// convertZapLevelToLogLevel converts Zap log level to LogLevel
func convertZapLevelToLogLevel(level zapcore.Level) LogLevel {
	switch level {
	case zapcore.DebugLevel:
		return DebugLevel
	case zapcore.InfoLevel:
		return InfoLevel
	case zapcore.WarnLevel:
		return WarnLevel
	case zapcore.ErrorLevel:
		return ErrorLevel
	case zapcore.FatalLevel:
		return FatalLevel
	case zapcore.PanicLevel:
		return PanicLevel
	default:
		return InfoLevel
	}
}

// parseZapLogLevel converts string log level to Zap log level
func parseZapLogLevel(level string) zapcore.Level {
	switch strings.ToLower(level) {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn", "warning":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	case "fatal":
		return zapcore.FatalLevel
	case "panic":
		return zapcore.PanicLevel
	default:
		return zapcore.InfoLevel
	}
}

// convertFieldsToZap converts Fields to Zap fields
func convertFieldsToZap(fields ...Fields) []zap.Field {
	if len(fields) == 0 {
		return nil
	}

	var zapFields []zap.Field
	for _, fieldMap := range fields {
		for key, value := range fieldMap {
			zapFields = append(zapFields, zap.Any(key, value))
		}
	}
	return zapFields
}

// Core logging methods

// Debug logs a debug message with optional fields
func (z *ZapLoggerImpl) Debug(msg string, fields ...Fields) {
	z.logger.Debug(msg, convertFieldsToZap(fields...)...)
}

// Info logs an info message with optional fields
func (z *ZapLoggerImpl) Info(msg string, fields ...Fields) {
	z.logger.Info(msg, convertFieldsToZap(fields...)...)
}

// Warn logs a warning message with optional fields
func (z *ZapLoggerImpl) Warn(msg string, fields ...Fields) {
	z.logger.Warn(msg, convertFieldsToZap(fields...)...)
}

// Error logs an error message with optional fields
func (z *ZapLoggerImpl) Error(msg string, fields ...Fields) {
	z.logger.Error(msg, convertFieldsToZap(fields...)...)
}

// Fatal logs a fatal message with optional fields and exits
func (z *ZapLoggerImpl) Fatal(msg string, fields ...Fields) {
	z.logger.Fatal(msg, convertFieldsToZap(fields...)...)
}

// Panic logs a panic message with optional fields and panics
func (z *ZapLoggerImpl) Panic(msg string, fields ...Fields) {
	z.logger.Panic(msg, convertFieldsToZap(fields...)...)
}

// Formatted logging methods

// Debugf logs a formatted debug message
func (z *ZapLoggerImpl) Debugf(format string, args ...interface{}) {
	z.sugar.Debugf(format, args...)
}

// Infof logs a formatted info message
func (z *ZapLoggerImpl) Infof(format string, args ...interface{}) {
	z.sugar.Infof(format, args...)
}

// Warnf logs a formatted warning message
func (z *ZapLoggerImpl) Warnf(format string, args ...interface{}) {
	z.sugar.Warnf(format, args...)
}

// Errorf logs a formatted error message
func (z *ZapLoggerImpl) Errorf(format string, args ...interface{}) {
	z.sugar.Errorf(format, args...)
}

// Fatalf logs a formatted fatal message and exits
func (z *ZapLoggerImpl) Fatalf(format string, args ...interface{}) {
	z.sugar.Fatalf(format, args...)
}

// Panicf logs a formatted panic message and panics
func (z *ZapLoggerImpl) Panicf(format string, args ...interface{}) {
	z.sugar.Panicf(format, args...)
}

// Context-aware logging methods

// WithContext returns a logger with context (Zap doesn't use context directly)
func (z *ZapLoggerImpl) WithContext(ctx context.Context) Logger {
	// Extract common context values
	fields := make(Fields)

	if requestID := ctx.Value("request_id"); requestID != nil {
		fields["request_id"] = requestID
	}

	if userID := ctx.Value("user_id"); userID != nil {
		fields["user_id"] = userID
	}

	if traceID := ctx.Value("trace_id"); traceID != nil {
		fields["trace_id"] = traceID
	}

	if spanID := ctx.Value("span_id"); spanID != nil {
		fields["span_id"] = spanID
	}

	if len(fields) > 0 {
		return z.WithFields(fields)
	}

	return z
}

// WithFields returns a logger with additional fields
func (z *ZapLoggerImpl) WithFields(fields Fields) Logger {
	zapFields := convertFieldsToZap(fields)
	newLogger := z.logger.With(zapFields...)

	return &ZapLoggerImpl{
		logger: newLogger,
		sugar:  newLogger.Sugar(),
		config: z.config,
		level:  z.level,
	}
}

// WithField returns a logger with an additional field
func (z *ZapLoggerImpl) WithField(key string, value interface{}) Logger {
	return z.WithFields(Fields{key: value})
}

// WithError returns a logger with an error field
func (z *ZapLoggerImpl) WithError(err error) Logger {
	return z.WithField("error", err.Error())
}

// Configuration methods

// SetLevel sets the logging level
func (z *ZapLoggerImpl) SetLevel(level LogLevel) {
	z.level.SetLevel(convertLogLevelToZap(level))
}

// GetLevel returns the current logging level
func (z *ZapLoggerImpl) GetLevel() LogLevel {
	return convertZapLevelToLogLevel(z.level.Level())
}

// SetOutput sets the output writer (limited support in Zap)
func (z *ZapLoggerImpl) SetOutput(output io.Writer) {
	// Zap doesn't support dynamic output changes easily
	// This is a limitation of the current implementation
	// For production use, consider recreating the logger
}

// Utility methods

// IsLevelEnabled checks if a log level is enabled
func (z *ZapLoggerImpl) IsLevelEnabled(level LogLevel) bool {
	return z.level.Enabled(convertLogLevelToZap(level))
}

// Sync flushes any buffered log entries
func (z *ZapLoggerImpl) Sync() error {
	return z.logger.Sync()
}

// Close closes the logger and releases resources
func (z *ZapLoggerImpl) Close() error {
	return z.Sync()
}

// Additional Zap-specific methods

// GetZapLogger returns the underlying Zap logger
func (z *ZapLoggerImpl) GetZapLogger() *zap.Logger {
	return z.logger
}

// GetSugaredLogger returns the underlying Zap sugared logger
func (z *ZapLoggerImpl) GetSugaredLogger() *zap.SugaredLogger {
	return z.sugar
}

// Named creates a named logger
func (z *ZapLoggerImpl) Named(name string) Logger {
	namedLogger := z.logger.Named(name)
	return &ZapLoggerImpl{
		logger: namedLogger,
		sugar:  namedLogger.Sugar(),
		config: z.config,
		level:  z.level,
	}
}

// init registers the Zap factory with the global factory
func init() {
	RegisterGlobalFactory(ZapLogger, NewZapFactory())
}

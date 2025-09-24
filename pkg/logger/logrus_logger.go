package logger

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/sirupsen/logrus"
)

// LogrusLoggerImpl implements the Logger interface using Logrus
type LogrusLoggerImpl struct {
	logger *logrus.Logger
	config *Config
}

// LogrusFactory implements the Factory interface for Logrus loggers
type LogrusFactory struct{}

// NewLogrusFactory creates a new Logrus factory
func NewLogrusFactory() Factory {
	return &LogrusFactory{}
}

// CreateLogger creates a new Logrus logger with the given configuration
func (f *LogrusFactory) CreateLogger(config *Config) (Logger, error) {
	return NewLogrusLogger(config)
}

// GetSupportedTypes returns the supported logger types
func (f *LogrusFactory) GetSupportedTypes() []LoggerType {
	return []LoggerType{LogrusLogger}
}

// NewLogrusLogger creates a new Logrus logger with the given configuration
func NewLogrusLogger(config *Config) (*LogrusLoggerImpl, error) {
	if config == nil {
		config = DefaultConfig()
	}

	// Validate configuration
	if err := ValidateConfig(config); err != nil {
		return nil, fmt.Errorf("invalid logger configuration: %w", err)
	}

	// Create Logrus logger
	logrusLogger := logrus.New()

	// Set log level
	logrusLogger.SetLevel(convertLogLevelToLogrus(ParseLogLevel(config.Level)))

	// Set formatter
	formatter, err := createLogrusFormatter(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create formatter: %w", err)
	}
	logrusLogger.SetFormatter(formatter)

	// Set output
	output, err := createLogrusOutput(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create output: %w", err)
	}
	logrusLogger.SetOutput(output)

	// Set report caller if enabled
	logrusLogger.SetReportCaller(config.EnableCaller)

	return &LogrusLoggerImpl{
		logger: logrusLogger,
		config: config,
	}, nil
}

// createLogrusFormatter creates the appropriate formatter for Logrus
func createLogrusFormatter(config *Config) (logrus.Formatter, error) {
	switch strings.ToLower(config.Format) {
	case "json":
		return &logrus.JSONFormatter{
			TimestampFormat:  "2006-01-02T15:04:05.000Z07:00",
			DisableTimestamp: false,
			PrettyPrint:      false,
		}, nil
	case "text", "console":
		return &logrus.TextFormatter{
			TimestampFormat:  "2006-01-02T15:04:05.000Z07:00",
			DisableTimestamp: false,
			FullTimestamp:    true,
			ForceColors:      config.EnableColors,
			DisableColors:    !config.EnableColors,
		}, nil
	default:
		return nil, fmt.Errorf("unsupported format: %s", config.Format)
	}
}

// createLogrusOutput creates the output writer for Logrus
func createLogrusOutput(config *Config) (io.Writer, error) {
	switch strings.ToLower(config.Output) {
	case "stdout":
		return os.Stdout, nil
	case "stderr":
		return os.Stderr, nil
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

		return file, nil
	}
}

// convertLogLevelToLogrus converts LogLevel to Logrus log level
func convertLogLevelToLogrus(level LogLevel) logrus.Level {
	switch level {
	case DebugLevel:
		return logrus.DebugLevel
	case InfoLevel:
		return logrus.InfoLevel
	case WarnLevel:
		return logrus.WarnLevel
	case ErrorLevel:
		return logrus.ErrorLevel
	case FatalLevel:
		return logrus.FatalLevel
	case PanicLevel:
		return logrus.PanicLevel
	default:
		return logrus.InfoLevel
	}
}

// convertLogrusLevelToLogLevel converts Logrus log level to LogLevel
func convertLogrusLevelToLogLevel(level logrus.Level) LogLevel {
	switch level {
	case logrus.DebugLevel:
		return DebugLevel
	case logrus.InfoLevel:
		return InfoLevel
	case logrus.WarnLevel:
		return WarnLevel
	case logrus.ErrorLevel:
		return ErrorLevel
	case logrus.FatalLevel:
		return FatalLevel
	case logrus.PanicLevel:
		return PanicLevel
	default:
		return InfoLevel
	}
}

// convertFieldsToLogrus converts Fields to Logrus fields
func convertFieldsToLogrus(fields ...Fields) logrus.Fields {
	logrusFields := make(logrus.Fields)
	for _, fieldMap := range fields {
		for key, value := range fieldMap {
			logrusFields[key] = value
		}
	}
	return logrusFields
}

// convertContextToLogrus extracts context values for Logrus
func convertContextToLogrus(ctx context.Context) logrus.Fields {
	fields := make(logrus.Fields)

	// Extract common context values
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

	return fields
}

// Core logging methods

// Debug logs a debug message with optional fields
func (l *LogrusLoggerImpl) Debug(msg string, fields ...Fields) {
	entry := l.logger.WithFields(convertFieldsToLogrus(fields...))
	entry.Debug(msg)
}

// Info logs an info message with optional fields
func (l *LogrusLoggerImpl) Info(msg string, fields ...Fields) {
	entry := l.logger.WithFields(convertFieldsToLogrus(fields...))
	entry.Info(msg)
}

// Warn logs a warning message with optional fields
func (l *LogrusLoggerImpl) Warn(msg string, fields ...Fields) {
	entry := l.logger.WithFields(convertFieldsToLogrus(fields...))
	entry.Warn(msg)
}

// Error logs an error message with optional fields
func (l *LogrusLoggerImpl) Error(msg string, fields ...Fields) {
	entry := l.logger.WithFields(convertFieldsToLogrus(fields...))
	entry.Error(msg)
}

// Fatal logs a fatal message with optional fields and exits
func (l *LogrusLoggerImpl) Fatal(msg string, fields ...Fields) {
	entry := l.logger.WithFields(convertFieldsToLogrus(fields...))
	entry.Fatal(msg)
}

// Panic logs a panic message with optional fields and panics
func (l *LogrusLoggerImpl) Panic(msg string, fields ...Fields) {
	entry := l.logger.WithFields(convertFieldsToLogrus(fields...))
	entry.Panic(msg)
}

// Formatted logging methods

// Debugf logs a formatted debug message
func (l *LogrusLoggerImpl) Debugf(format string, args ...interface{}) {
	l.logger.Debugf(format, args...)
}

// Infof logs a formatted info message
func (l *LogrusLoggerImpl) Infof(format string, args ...interface{}) {
	l.logger.Infof(format, args...)
}

// Warnf logs a formatted warning message
func (l *LogrusLoggerImpl) Warnf(format string, args ...interface{}) {
	l.logger.Warnf(format, args...)
}

// Errorf logs a formatted error message
func (l *LogrusLoggerImpl) Errorf(format string, args ...interface{}) {
	l.logger.Errorf(format, args...)
}

// Fatalf logs a formatted fatal message and exits
func (l *LogrusLoggerImpl) Fatalf(format string, args ...interface{}) {
	l.logger.Fatalf(format, args...)
}

// Panicf logs a formatted panic message and panics
func (l *LogrusLoggerImpl) Panicf(format string, args ...interface{}) {
	l.logger.Panicf(format, args...)
}

// Context-aware logging methods

// DebugContext logs a debug message with context
func (l *LogrusLoggerImpl) DebugContext(ctx context.Context, msg string, fields ...Fields) {
	logrusFields := convertFieldsToLogrus(fields...)
	contextFields := convertContextToLogrus(ctx)
	for k, v := range contextFields {
		logrusFields[k] = v
	}
	entry := l.logger.WithFields(logrusFields)
	entry.Debug(msg)
}

// InfoContext logs an info message with context
func (l *LogrusLoggerImpl) InfoContext(ctx context.Context, msg string, fields ...Fields) {
	logrusFields := convertFieldsToLogrus(fields...)
	contextFields := convertContextToLogrus(ctx)
	for k, v := range contextFields {
		logrusFields[k] = v
	}
	entry := l.logger.WithFields(logrusFields)
	entry.Info(msg)
}

// WarnContext logs a warning message with context
func (l *LogrusLoggerImpl) WarnContext(ctx context.Context, msg string, fields ...Fields) {
	logrusFields := convertFieldsToLogrus(fields...)
	contextFields := convertContextToLogrus(ctx)
	for k, v := range contextFields {
		logrusFields[k] = v
	}
	entry := l.logger.WithFields(logrusFields)
	entry.Warn(msg)
}

// ErrorContext logs an error message with context
func (l *LogrusLoggerImpl) ErrorContext(ctx context.Context, msg string, fields ...Fields) {
	logrusFields := convertFieldsToLogrus(fields...)
	contextFields := convertContextToLogrus(ctx)
	for k, v := range contextFields {
		logrusFields[k] = v
	}
	entry := l.logger.WithFields(logrusFields)
	entry.Error(msg)
}

// FatalContext logs a fatal message with context and exits
func (l *LogrusLoggerImpl) FatalContext(ctx context.Context, msg string, fields ...Fields) {
	logrusFields := convertFieldsToLogrus(fields...)
	contextFields := convertContextToLogrus(ctx)
	for k, v := range contextFields {
		logrusFields[k] = v
	}
	entry := l.logger.WithFields(logrusFields)
	entry.Fatal(msg)
}

// PanicContext logs a panic message with context and panics
func (l *LogrusLoggerImpl) PanicContext(ctx context.Context, msg string, fields ...Fields) {
	logrusFields := convertFieldsToLogrus(fields...)
	contextFields := convertContextToLogrus(ctx)
	for k, v := range contextFields {
		logrusFields[k] = v
	}
	entry := l.logger.WithFields(logrusFields)
	entry.Panic(msg)
}

// Logger enhancement methods

// WithContext returns a logger with context (Logrus doesn't use context directly)
func (l *LogrusLoggerImpl) WithContext(ctx context.Context) Logger {
	// Extract context fields
	contextFields := convertContextToLogrus(ctx)

	// Create new logger with context fields
	entry := l.logger.WithFields(contextFields)
	newLogger := &logrus.Logger{
		Out:          l.logger.Out,
		Formatter:    l.logger.Formatter,
		Hooks:        l.logger.Hooks,
		Level:        l.logger.Level,
		ExitFunc:     l.logger.ExitFunc,
		ReportCaller: l.logger.ReportCaller,
	}
	newLogger.SetOutput(l.logger.Out)

	return &LogrusLoggerImpl{
		logger: entry.Logger,
		config: l.config,
	}
}

// WithFields returns a logger with additional fields
func (l *LogrusLoggerImpl) WithFields(fields Fields) Logger {
	logrusFields := convertFieldsToLogrus(fields)
	entry := l.logger.WithFields(logrusFields)

	return &LogrusLoggerImpl{
		logger: entry.Logger,
		config: l.config,
	}
}

// WithField returns a logger with an additional field
func (l *LogrusLoggerImpl) WithField(key string, value interface{}) Logger {
	return l.WithFields(Fields{key: value})
}

// WithError returns a logger with an error field
func (l *LogrusLoggerImpl) WithError(err error) Logger {
	return l.WithField("error", err.Error())
}

// Logger configuration methods

// SetLevel sets the logging level
func (l *LogrusLoggerImpl) SetLevel(level LogLevel) {
	l.logger.SetLevel(convertLogLevelToLogrus(level))
}

// GetLevel returns the current logging level
func (l *LogrusLoggerImpl) GetLevel() LogLevel {
	return convertLogrusLevelToLogLevel(l.logger.GetLevel())
}

// SetOutput sets the output writer
func (l *LogrusLoggerImpl) SetOutput(output io.Writer) {
	l.logger.SetOutput(output)
}

// IsLevelEnabled checks if a log level is enabled
func (l *LogrusLoggerImpl) IsLevelEnabled(level LogLevel) bool {
	return l.logger.IsLevelEnabled(convertLogLevelToLogrus(level))
}

// Sync flushes any buffered log entries (no-op for Logrus)
func (l *LogrusLoggerImpl) Sync() error {
	// Logrus doesn't have explicit sync, but we can flush if output is a file
	if file, ok := l.logger.Out.(*os.File); ok {
		return file.Sync()
	}
	return nil
}

// Close closes the logger and releases resources
func (l *LogrusLoggerImpl) Close() error {
	// Close file if output is a file
	if file, ok := l.logger.Out.(*os.File); ok && file != os.Stdout && file != os.Stderr {
		return file.Close()
	}
	return nil
}

// Logrus-specific methods

// GetLogrusLogger returns the underlying Logrus logger
func (l *LogrusLoggerImpl) GetLogrusLogger() *logrus.Logger {
	return l.logger
}

// Named creates a named logger (using fields since Logrus doesn't have native named loggers)
func (l *LogrusLoggerImpl) Named(name string) Logger {
	return l.WithField("logger", name)
}

// AddHook adds a Logrus hook
func (l *LogrusLoggerImpl) AddHook(hook logrus.Hook) {
	l.logger.AddHook(hook)
}

// SetFormatter sets the Logrus formatter
func (l *LogrusLoggerImpl) SetFormatter(formatter logrus.Formatter) {
	l.logger.SetFormatter(formatter)
}

// SetReportCaller sets whether to report caller information
func (l *LogrusLoggerImpl) SetReportCaller(reportCaller bool) {
	l.logger.SetReportCaller(reportCaller)
}

package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/metrics"
)

// CompressionMiddleware handles response compression
type CompressionMiddleware struct {
	config  *CompressionConfig
	logger  logger.Logger
	metrics metrics.Metrics
	pool    sync.Pool
}

// CompressionConfig defines compression middleware configuration
type CompressionConfig struct {
	// Enable compression
	Enabled bool
	// Compression level (1-9, where 9 is best compression)
	Level int
	// Minimum response size to compress (bytes)
	MinSize int64
	// Content types to compress
	ContentTypes []string
	// Content types to exclude from compression
	ExcludeContentTypes []string
	// Paths to exclude from compression
	ExcludePaths []string
	// Maximum response size to compress (bytes, 0 = no limit)
	MaxSize int64
	// Vary header to add
	VaryHeader string
}

// gzipResponseWriter wraps gin.ResponseWriter to provide gzip compression
type gzipResponseWriter struct {
	gin.ResponseWriter
	writer *gzip.Writer
	size   int64
}

// Write compresses and writes data
func (g *gzipResponseWriter) Write(data []byte) (int, error) {
	if g.writer == nil {
		return g.ResponseWriter.Write(data)
	}
	n, err := g.writer.Write(data)
	g.size += int64(n)
	return n, err
}

// WriteString compresses and writes string data
func (g *gzipResponseWriter) WriteString(s string) (int, error) {
	if g.writer == nil {
		return g.ResponseWriter.WriteString(s)
	}
	n, err := g.writer.Write([]byte(s))
	g.size += int64(n)
	return n, err
}

// Close closes the gzip writer
func (g *gzipResponseWriter) Close() error {
	if g.writer != nil {
		return g.writer.Close()
	}
	return nil
}

// DefaultCompressionConfig returns default compression configuration
func DefaultCompressionConfig() *CompressionConfig {
	return &CompressionConfig{
		Enabled: true,
		Level:   gzip.DefaultCompression,
		MinSize: 1024, // 1KB
		ContentTypes: []string{
			"text/html",
			"text/css",
			"text/javascript",
			"text/plain",
			"text/xml",
			"application/json",
			"application/javascript",
			"application/xml",
			"application/rss+xml",
			"application/atom+xml",
			"image/svg+xml",
		},
		ExcludeContentTypes: []string{
			"image/jpeg",
			"image/png",
			"image/gif",
			"image/webp",
			"video/mp4",
			"audio/mpeg",
			"application/zip",
			"application/gzip",
			"application/pdf",
		},
		ExcludePaths: []string{
			"/health",
			"/metrics",
			"/debug",
		},
		MaxSize:     10 * 1024 * 1024, // 10MB
		VaryHeader:  "Accept-Encoding",
	}
}

// DevelopmentCompressionConfig returns development compression configuration
func DevelopmentCompressionConfig() *CompressionConfig {
	config := DefaultCompressionConfig()
	config.Level = gzip.BestSpeed
	config.MinSize = 512 // 512 bytes
	return config
}

// ProductionCompressionConfig returns production compression configuration
func ProductionCompressionConfig() *CompressionConfig {
	config := DefaultCompressionConfig()
	config.Level = gzip.BestCompression
	config.MinSize = 2048 // 2KB
	return config
}

// NewCompressionMiddleware creates a new compression middleware instance
func NewCompressionMiddleware(config *CompressionConfig, logger logger.Logger, metrics metrics.Metrics) *CompressionMiddleware {
	if config == nil {
		config = DefaultCompressionConfig()
	}

	return &CompressionMiddleware{
		config:  config,
		logger:  logger,
		metrics: metrics,
		pool: sync.Pool{
			New: func() interface{} {
				writer, _ := gzip.NewWriterLevel(io.Discard, config.Level)
				return writer
			},
		},
	}
}

// Compression returns the compression middleware handler
func (m *CompressionMiddleware) Compression() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip if compression is disabled
		if !m.config.Enabled {
			c.Next()
			return
		}

		// Skip if path is excluded
		if m.shouldSkipPath(c.Request.URL.Path) {
			c.Next()
			return
		}

		// Check if client accepts gzip encoding
		if !m.acceptsGzip(c.Request.Header.Get("Accept-Encoding")) {
			c.Next()
			return
		}

		// Create gzip response writer
		gzipWriter := m.getGzipWriter(c.Writer)
		defer m.putGzipWriter(gzipWriter)

		// Wrap response writer
		grw := &gzipResponseWriter{
			ResponseWriter: c.Writer,
			writer:         gzipWriter,
		}

		// Set compression headers
		c.Header("Content-Encoding", "gzip")
		c.Header("Vary", m.config.VaryHeader)

		// Replace writer
		c.Writer = grw

		// Process request
		c.Next()

		// Check if we should compress based on content type and size
		contentType := c.Writer.Header().Get("Content-Type")
		if !m.shouldCompress(contentType, grw.size) {
			// Remove compression headers and reset writer
			c.Header("Content-Encoding", "")
			c.Header("Vary", "")
			grw.writer = nil
			c.Writer = grw.ResponseWriter
			return
		}

		// Close gzip writer
		if err := grw.Close(); err != nil {
			m.logger.Error("Failed to close gzip writer", logger.Fields{"error": err})
		}

		// Record metrics
		m.recordMetrics(grw.size, contentType)
	}
}

// shouldSkipPath checks if the path should be excluded from compression
func (m *CompressionMiddleware) shouldSkipPath(path string) bool {
	for _, excludePath := range m.config.ExcludePaths {
		if strings.HasPrefix(path, excludePath) {
			return true
		}
	}
	return false
}

// acceptsGzip checks if the client accepts gzip encoding
func (m *CompressionMiddleware) acceptsGzip(acceptEncoding string) bool {
	return strings.Contains(strings.ToLower(acceptEncoding), "gzip")
}

// shouldCompress determines if the response should be compressed
func (m *CompressionMiddleware) shouldCompress(contentType string, size int64) bool {
	// Check minimum size
	if size < m.config.MinSize {
		return false
	}

	// Check maximum size
	if m.config.MaxSize > 0 && size > m.config.MaxSize {
		return false
	}

	// Extract base content type (remove charset, etc.)
	baseContentType := strings.Split(contentType, ";")[0]
	baseContentType = strings.TrimSpace(baseContentType)

	// Check if content type is excluded
	for _, excludeType := range m.config.ExcludeContentTypes {
		if strings.EqualFold(baseContentType, excludeType) {
			return false
		}
	}

	// Check if content type is included
	for _, includeType := range m.config.ContentTypes {
		if strings.EqualFold(baseContentType, includeType) {
			return true
		}
	}

	// Default to not compress if not explicitly included
	return false
}

// getGzipWriter gets a gzip writer from the pool
func (m *CompressionMiddleware) getGzipWriter(w io.Writer) *gzip.Writer {
	gzipWriter := m.pool.Get().(*gzip.Writer)
	gzipWriter.Reset(w)
	return gzipWriter
}

// putGzipWriter returns a gzip writer to the pool
func (m *CompressionMiddleware) putGzipWriter(w *gzip.Writer) {
	w.Reset(io.Discard)
	m.pool.Put(w)
}

// recordMetrics records compression metrics
func (m *CompressionMiddleware) recordMetrics(compressedSize int64, contentType string) {
	if m.metrics != nil {
		m.metrics.RecordHTTPRequest(
			"COMPRESSION",
			"middleware",
			strconv.Itoa(http.StatusOK),
			0, // duration not applicable here
			0, // original size not tracked here
			compressedSize,
		)
	}
}

// NewDefaultCompressionMiddleware creates compression middleware with default config
func NewDefaultCompressionMiddleware(logger logger.Logger, metrics metrics.Metrics) *CompressionMiddleware {
	return NewCompressionMiddleware(DefaultCompressionConfig(), logger, metrics)
}

// NewDevelopmentCompressionMiddleware creates compression middleware with development config
func NewDevelopmentCompressionMiddleware(logger logger.Logger, metrics metrics.Metrics) *CompressionMiddleware {
	return NewCompressionMiddleware(DevelopmentCompressionConfig(), logger, metrics)
}

// NewProductionCompressionMiddleware creates compression middleware with production config
func NewProductionCompressionMiddleware(logger logger.Logger, metrics metrics.Metrics) *CompressionMiddleware {
	return NewCompressionMiddleware(ProductionCompressionConfig(), logger, metrics)
}
package email

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/golang-devlab-boilerplate/internal/domain/service"
	"github.com/golang-devlab-boilerplate/internal/infrastructure/config"
	"github.com/golang-devlab-boilerplate/pkg/logger"
	"github.com/golang-devlab-boilerplate/pkg/utils"
)

// SMTPConnectionPool manages SMTP connections
type SMTPConnectionPool struct {
	connections chan *smtp.Client
	config      *config.SMTPConfig
	logger      logger.Logger
	mu          sync.RWMutex
	closed      bool
}

// SMTPConnection represents a single SMTP connection
type SMTPConnection struct {
	client    *smtp.Client
	createdAt time.Time
	lastUsed  time.Time
	inUse     bool
}

// SMTPService implements email sending via SMTP
type SMTPService struct {
	config         *config.EmailConfig
	smtpConfig     *config.SMTPConfig
	senderConfig   *config.SenderConfig
	connectionPool *SMTPConnectionPool
	logger         logger.Logger
	mu             sync.RWMutex
	metrics        *SMTPMetrics
}

// SMTPMetrics tracks SMTP service metrics
type SMTPMetrics struct {
	TotalSent      int64
	TotalFailed    int64
	TotalRetries   int64
	ConnectionsUsed int64
	AverageLatency time.Duration
	mu             sync.RWMutex
}

// SMTPServiceInterface defines the SMTP service contract
type SMTPServiceInterface interface {
	// Core email sending
	SendEmail(ctx context.Context, message *service.EmailMessage) (*service.EmailDeliveryResult, error)
	SendRawEmail(ctx context.Context, from string, to []string, data []byte) error
	
	// Connection management
	TestConnection(ctx context.Context) error
	GetConnectionStatus() map[string]interface{}
	CloseConnections() error
	
	// Health and metrics
	GetMetrics() *SMTPMetrics
	GetHealth() map[string]interface{}
	Reset() error
}

// NewSMTPService creates a new SMTP service instance
func NewSMTPService(
	emailConfig *config.EmailConfig,
	logger logger.Logger,
) (SMTPServiceInterface, error) {
	if emailConfig == nil {
		return nil, fmt.Errorf("email config is required")
	}
	
	if logger == nil {
		return nil, fmt.Errorf("logger is required")
	}
	
	smtpConfig := emailConfig.GetSMTPConfig()
	if err := smtpConfig.Validate(); err != nil {
		return nil, fmt.Errorf("invalid SMTP configuration: %w", err)
	}
	
	senderConfig := emailConfig.GetDefaultSender()
	
	// Create connection pool
	pool, err := newSMTPConnectionPool(&smtpConfig, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}
	
	service := &SMTPService{
		config:         emailConfig,
		smtpConfig:     &smtpConfig,
		senderConfig:   &senderConfig,
		connectionPool: pool,
		logger:         logger,
		metrics:        &SMTPMetrics{},
	}
	
	logger.Infof("SMTP service initialized with host: %s:%d", smtpConfig.Host, smtpConfig.Port)
	
	return service, nil
}

// newSMTPConnectionPool creates a new SMTP connection pool
func newSMTPConnectionPool(config *config.SMTPConfig, logger logger.Logger) (*SMTPConnectionPool, error) {
	maxConnections := config.MaxConnections
	if maxConnections <= 0 {
		maxConnections = 10
	}
	
	pool := &SMTPConnectionPool{
		connections: make(chan *smtp.Client, maxConnections),
		config:      config,
		logger:      logger,
	}
	
	return pool, nil
}

// getConnection gets a connection from the pool or creates a new one
func (p *SMTPConnectionPool) getConnection(ctx context.Context) (*smtp.Client, error) {
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return nil, fmt.Errorf("connection pool is closed")
	}
	p.mu.RUnlock()
	
	select {
	case client := <-p.connections:
		// Test if connection is still alive
		if err := client.Noop(); err != nil {
			client.Close()
			return p.createConnection()
		}
		return client, nil
	default:
		return p.createConnection()
	}
}

// createConnection creates a new SMTP connection
func (p *SMTPConnectionPool) createConnection() (*smtp.Client, error) {
	address := fmt.Sprintf("%s:%d", p.config.Host, p.config.Port)
	
	// Set connection timeout
	timeout := p.config.ConnectionTimeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	
	var conn net.Conn
	var err error
	
	if p.config.UseSSL {
		// Direct SSL connection
		tlsConfig := &tls.Config{
			ServerName: p.config.Host,
		}
		conn, err = tls.DialWithDialer(&net.Dialer{Timeout: timeout}, "tcp", address, tlsConfig)
	} else {
		// Plain connection
		conn, err = net.DialTimeout("tcp", address, timeout)
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to connect to SMTP server: %w", err)
	}
	
	client, err := smtp.NewClient(conn, p.config.Host)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create SMTP client: %w", err)
	}
	
	// Set local name for HELO/EHLO
	if p.config.LocalName != "" {
		if err := client.Hello(p.config.LocalName); err != nil {
			client.Close()
			return nil, fmt.Errorf("failed to send HELO: %w", err)
		}
	}
	
	// Start TLS if required and not using SSL
	if p.config.UseTLS && !p.config.UseSSL {
		tlsConfig := &tls.Config{
			ServerName: p.config.Host,
		}
		if err := client.StartTLS(tlsConfig); err != nil {
			client.Close()
			return nil, fmt.Errorf("failed to start TLS: %w", err)
		}
	}
	
	// Authenticate if credentials are provided
	if p.config.Username != "" && p.config.Password != "" {
		var auth smtp.Auth
		
		switch strings.ToLower(p.config.AuthMethod) {
		case "plain":
			auth = smtp.PlainAuth("", p.config.Username, p.config.Password, p.config.Host)
		case "login":
			// Note: Go's smtp package doesn't have built-in LOGIN auth
			// For production, you might want to implement it or use a third-party library
			auth = smtp.PlainAuth("", p.config.Username, p.config.Password, p.config.Host)
		case "cram-md5":
			auth = smtp.CRAMMD5Auth(p.config.Username, p.config.Password)
		default:
			auth = smtp.PlainAuth("", p.config.Username, p.config.Password, p.config.Host)
		}
		
		if err := client.Auth(auth); err != nil {
			client.Close()
			return nil, fmt.Errorf("SMTP authentication failed: %w", err)
		}
	}
	
	p.logger.Debugf("Created new SMTP connection to %s", address)
	return client, nil
}

// returnConnection returns a connection to the pool
func (p *SMTPConnectionPool) returnConnection(client *smtp.Client) {
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		client.Close()
		return
	}
	p.mu.RUnlock()
	
	select {
	case p.connections <- client:
		// Connection returned to pool
	default:
		// Pool is full, close the connection
		client.Close()
	}
}

// close closes all connections in the pool
func (p *SMTPConnectionPool) close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	if p.closed {
		return nil
	}
	
	p.closed = true
	close(p.connections)
	
	// Close all connections in the pool
	for client := range p.connections {
		client.Close()
	}
	
	p.logger.Infof("SMTP connection pool closed")
	return nil
}

// SendEmail sends an email message via SMTP
func (s *SMTPService) SendEmail(ctx context.Context, message *service.EmailMessage) (*service.EmailDeliveryResult, error) {
	if message == nil {
		return nil, fmt.Errorf("email message is required")
	}
	
	if len(message.To) == 0 {
		return nil, fmt.Errorf("at least one recipient is required")
	}
	
	startTime := time.Now()
	defer func() {
		s.updateMetrics(time.Since(startTime))
	}()
	
	// Build email data
	emailData, err := s.buildEmailData(message)
	if err != nil {
		s.metrics.mu.Lock()
		s.metrics.TotalFailed++
		s.metrics.mu.Unlock()
		return nil, fmt.Errorf("failed to build email data: %w", err)
	}
	
	// Determine sender
	from := s.senderConfig.Email
	if message.From != nil {
		from = message.From.Address()
	}
	
	// Collect all recipients
	var recipients []string
	for _, to := range message.To {
		recipients = append(recipients, to.Address())
	}
	for _, cc := range message.CC {
		recipients = append(recipients, cc.Address())
	}
	for _, bcc := range message.BCC {
		recipients = append(recipients, bcc.Address())
	}
	
	// Send email
	err = s.SendRawEmail(ctx, from, recipients, emailData)
	if err != nil {
		s.metrics.mu.Lock()
		s.metrics.TotalFailed++
		s.metrics.mu.Unlock()
		
		s.logger.Errorf("Failed to send email to %v: %v", recipients, err)
		
		return &service.EmailDeliveryResult{
			MessageID:  message.ID,
			ProviderID: fmt.Sprintf("smtp-%s", uuid.New().String()[:8]),
			Status:     service.EmailStatusFailed,
			Error:      err.Error(),
			RetryCount: message.RetryCount,
		}, err
	}
	
	s.metrics.mu.Lock()
	s.metrics.TotalSent++
	s.metrics.mu.Unlock()
	
	s.logger.Infof("Email sent successfully to %v", recipients)
	
	return &service.EmailDeliveryResult{
		MessageID:   message.ID,
		ProviderID:  fmt.Sprintf("smtp-%s", uuid.New().String()[:8]),
		Status:      service.EmailStatusSent,
		DeliveredAt: utils.TimePtr(time.Now()),
		RetryCount:  message.RetryCount,
	}, nil
}

// SendRawEmail sends raw email data via SMTP
func (s *SMTPService) SendRawEmail(ctx context.Context, from string, to []string, data []byte) error {
	if len(to) == 0 {
		return fmt.Errorf("no recipients specified")
	}
	
	// Get connection from pool
	client, err := s.connectionPool.getConnection(ctx)
	if err != nil {
		return fmt.Errorf("failed to get SMTP connection: %w", err)
	}
	
	// Return connection to pool when done
	defer s.connectionPool.returnConnection(client)
	
	// Set sender
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}
	
	// Set recipients
	for _, recipient := range to {
		if err := client.Rcpt(recipient); err != nil {
			return fmt.Errorf("failed to set recipient %s: %w", recipient, err)
		}
	}
	
	// Send email data
	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to get data writer: %w", err)
	}
	
	_, err = wc.Write(data)
	if err != nil {
		wc.Close()
		return fmt.Errorf("failed to write email data: %w", err)
	}
	
	if err := wc.Close(); err != nil {
		return fmt.Errorf("failed to close data writer: %w", err)
	}
	
	s.metrics.mu.Lock()
	s.metrics.ConnectionsUsed++
	s.metrics.mu.Unlock()
	
	return nil
}

// buildEmailData builds the raw email data from EmailMessage
func (s *SMTPService) buildEmailData(message *service.EmailMessage) ([]byte, error) {
	var builder strings.Builder
	
	// Headers
	builder.WriteString(fmt.Sprintf("Message-ID: <%s@%s>\r\n", message.ID.String(), s.smtpConfig.Host))
	builder.WriteString(fmt.Sprintf("Date: %s\r\n", time.Now().Format(time.RFC1123Z)))
	
	// From header
	from := s.senderConfig.Email
	fromName := s.senderConfig.Name
	if message.From != nil {
		from = message.From.Address()
		// Extract name if available from metadata or use default
	}
	
	if fromName != "" {
		builder.WriteString(fmt.Sprintf("From: %s <%s>\r\n", fromName, from))
	} else {
		builder.WriteString(fmt.Sprintf("From: %s\r\n", from))
	}
	
	// To header
	var toAddresses []string
	for _, to := range message.To {
		toAddresses = append(toAddresses, to.Address())
	}
	builder.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(toAddresses, ", ")))
	
	// CC header
	if len(message.CC) > 0 {
		var ccAddresses []string
		for _, cc := range message.CC {
			ccAddresses = append(ccAddresses, cc.Address())
		}
		builder.WriteString(fmt.Sprintf("Cc: %s\r\n", strings.Join(ccAddresses, ", ")))
	}
	
	// Reply-To header
	replyTo := s.senderConfig.ReplyTo
	if message.ReplyTo != nil {
		replyTo = message.ReplyTo.Address()
	}
	if replyTo != "" {
		builder.WriteString(fmt.Sprintf("Reply-To: %s\r\n", replyTo))
	}
	
	// Subject
	builder.WriteString(fmt.Sprintf("Subject: %s\r\n", message.Subject))
	
	// Priority
	switch message.Priority {
	case service.EmailPriorityHigh:
		builder.WriteString("X-Priority: 1\r\n")
		builder.WriteString("Importance: high\r\n")
	case service.EmailPriorityUrgent:
		builder.WriteString("X-Priority: 1\r\n")
		builder.WriteString("Importance: high\r\n")
		builder.WriteString("X-MSMail-Priority: High\r\n")
	case service.EmailPriorityLow:
		builder.WriteString("X-Priority: 5\r\n")
		builder.WriteString("Importance: low\r\n")
	}
	
	// Custom headers
	for key, value := range message.Headers {
		builder.WriteString(fmt.Sprintf("%s: %s\r\n", key, value))
	}
	
	// MIME headers
	builder.WriteString("MIME-Version: 1.0\r\n")
	
	// Content type based on available content
	hasHTML := message.BodyHTML != ""
	hasText := message.BodyText != ""
	hasAttachments := len(message.Attachments) > 0
	
	if hasAttachments {
		// Multipart mixed for attachments
		boundary := fmt.Sprintf("boundary_%s", uuid.New().String())
		builder.WriteString(fmt.Sprintf("Content-Type: multipart/mixed; boundary=%s\r\n", boundary))
		builder.WriteString("\r\n")
		
		// Body part
		builder.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		if hasHTML && hasText {
			// Multipart alternative
			altBoundary := fmt.Sprintf("alt_boundary_%s", uuid.New().String())
			builder.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=%s\r\n", altBoundary))
			builder.WriteString("\r\n")
			
			// Text part
			builder.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
			builder.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
			builder.WriteString("\r\n")
			builder.WriteString(message.BodyText)
			builder.WriteString("\r\n")
			
			// HTML part
			builder.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
			builder.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
			builder.WriteString("\r\n")
			builder.WriteString(message.BodyHTML)
			builder.WriteString("\r\n")
			
			builder.WriteString(fmt.Sprintf("--%s--\r\n", altBoundary))
		} else if hasHTML {
			builder.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
			builder.WriteString("\r\n")
			builder.WriteString(message.BodyHTML)
			builder.WriteString("\r\n")
		} else {
			builder.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
			builder.WriteString("\r\n")
			builder.WriteString(message.BodyText)
			builder.WriteString("\r\n")
		}
		
		// Attachments (simplified - in production you'd want proper encoding)
		for _, attachment := range message.Attachments {
			builder.WriteString(fmt.Sprintf("--%s\r\n", boundary))
			builder.WriteString(fmt.Sprintf("Content-Type: %s\r\n", attachment.ContentType))
			builder.WriteString(fmt.Sprintf("Content-Disposition: attachment; filename=\"%s\"\r\n", attachment.Filename))
			builder.WriteString("Content-Transfer-Encoding: base64\r\n")
			builder.WriteString("\r\n")
			// Note: In production, you'd want to properly encode the attachment data
			builder.WriteString("[ATTACHMENT_DATA_PLACEHOLDER]\r\n")
		}
		
		builder.WriteString(fmt.Sprintf("--%s--\r\n", boundary))
	} else if hasHTML && hasText {
		// Multipart alternative
		boundary := fmt.Sprintf("boundary_%s", uuid.New().String())
		builder.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=%s\r\n", boundary))
		builder.WriteString("\r\n")
		
		// Text part
		builder.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		builder.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
		builder.WriteString("\r\n")
		builder.WriteString(message.BodyText)
		builder.WriteString("\r\n")
		
		// HTML part
		builder.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		builder.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
		builder.WriteString("\r\n")
		builder.WriteString(message.BodyHTML)
		builder.WriteString("\r\n")
		
		builder.WriteString(fmt.Sprintf("--%s--\r\n", boundary))
	} else if hasHTML {
		// HTML only
		builder.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
		builder.WriteString("\r\n")
		builder.WriteString(message.BodyHTML)
		builder.WriteString("\r\n")
	} else {
		// Text only
		builder.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
		builder.WriteString("\r\n")
		builder.WriteString(message.BodyText)
		builder.WriteString("\r\n")
	}
	
	return []byte(builder.String()), nil
}

// TestConnection tests the SMTP connection
func (s *SMTPService) TestConnection(ctx context.Context) error {
	client, err := s.connectionPool.getConnection(ctx)
	if err != nil {
		return fmt.Errorf("failed to get connection: %w", err)
	}
	
	defer s.connectionPool.returnConnection(client)
	
	if err := client.Noop(); err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}
	
	s.logger.Infof("SMTP connection test successful")
	return nil
}

// GetConnectionStatus returns connection pool status
func (s *SMTPService) GetConnectionStatus() map[string]interface{} {
	s.connectionPool.mu.RLock()
	defer s.connectionPool.mu.RUnlock()
	
	return map[string]interface{}{
		"pool_size":     len(s.connectionPool.connections),
		"max_connections": s.smtpConfig.MaxConnections,
		"host":          s.smtpConfig.Host,
		"port":          s.smtpConfig.Port,
		"use_tls":       s.smtpConfig.UseTLS,
		"use_ssl":       s.smtpConfig.UseSSL,
		"closed":        s.connectionPool.closed,
	}
}

// CloseConnections closes all SMTP connections
func (s *SMTPService) CloseConnections() error {
	return s.connectionPool.close()
}

// GetMetrics returns SMTP service metrics
func (s *SMTPService) GetMetrics() *SMTPMetrics {
	s.metrics.mu.RLock()
	defer s.metrics.mu.RUnlock()
	
	return &SMTPMetrics{
		TotalSent:       s.metrics.TotalSent,
		TotalFailed:     s.metrics.TotalFailed,
		TotalRetries:    s.metrics.TotalRetries,
		ConnectionsUsed: s.metrics.ConnectionsUsed,
		AverageLatency:  s.metrics.AverageLatency,
	}
}

// GetHealth returns service health information
func (s *SMTPService) GetHealth() map[string]interface{} {
	metrics := s.GetMetrics()
	connectionStatus := s.GetConnectionStatus()
	
	health := map[string]interface{}{
		"status":     "healthy",
		"metrics":    metrics,
		"connection": connectionStatus,
		"config": map[string]interface{}{
			"host":        s.smtpConfig.Host,
			"port":        s.smtpConfig.Port,
			"use_tls":     s.smtpConfig.UseTLS,
			"use_ssl":     s.smtpConfig.UseSSL,
			"auth_method": s.smtpConfig.AuthMethod,
		},
	}
	
	// Test connection to determine actual health
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := s.TestConnection(ctx); err != nil {
		health["status"] = "unhealthy"
		health["error"] = err.Error()
	}
	
	return health
}

// Reset resets service metrics and state
func (s *SMTPService) Reset() error {
	s.metrics.mu.Lock()
	defer s.metrics.mu.Unlock()
	
	s.metrics.TotalSent = 0
	s.metrics.TotalFailed = 0
	s.metrics.TotalRetries = 0
	s.metrics.ConnectionsUsed = 0
	s.metrics.AverageLatency = 0
	
	s.logger.Infof("SMTP service metrics reset")
	return nil
}

// updateMetrics updates service metrics
func (s *SMTPService) updateMetrics(latency time.Duration) {
	s.metrics.mu.Lock()
	defer s.metrics.mu.Unlock()
	
	// Update average latency (simple moving average)
	if s.metrics.AverageLatency == 0 {
		s.metrics.AverageLatency = latency
	} else {
		s.metrics.AverageLatency = (s.metrics.AverageLatency + latency) / 2
	}
}
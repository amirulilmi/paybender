package dto

import (
	"time"
)

// SwaggerDeletedAt represents gorm.DeletedAt for Swagger documentation
// This is used to provide proper Swagger documentation for soft delete fields
// @Description Soft delete timestamp field
type SwaggerDeletedAt struct {
	// Time when the record was deleted
	Time time.Time `json:"time,omitempty" example:"2024-01-01T12:00:00Z"`
	// Valid indicates if the deletion timestamp is valid (true means deleted)
	Valid bool `json:"valid" example:"false"`
}

package utils

import (
	"time"

	"github.com/google/uuid"
)

// Pointer utility functions for creating pointers to primitive types

// StringPtr returns a pointer to the given string value
func StringPtr(s string) *string {
	return &s
}

// IntPtr returns a pointer to the given int value
func IntPtr(i int) *int {
	return &i
}

// Int32Ptr returns a pointer to the given int32 value
func Int32Ptr(i int32) *int32 {
	return &i
}

// Int64Ptr returns a pointer to the given int64 value
func Int64Ptr(i int64) *int64 {
	return &i
}

// Float32Ptr returns a pointer to the given float32 value
func Float32Ptr(f float32) *float32 {
	return &f
}

// Float64Ptr returns a pointer to the given float64 value
func Float64Ptr(f float64) *float64 {
	return &f
}

// BoolPtr returns a pointer to the given bool value
func BoolPtr(b bool) *bool {
	return &b
}

// TimePtr returns a pointer to the given time.Time value
func TimePtr(t time.Time) *time.Time {
	return &t
}

// BytePtr returns a pointer to the given byte value
func BytePtr(b byte) *byte {
	return &b
}

// RunePtr returns a pointer to the given rune value
func RunePtr(r rune) *rune {
	return &r
}

// UUIDPtr returns a pointer to the given uuid.UUID value
func UUIDPtr(u uuid.UUID) *uuid.UUID {
	return &u
}

// DurationPtr returns a pointer to the given time.Duration value
func DurationPtr(d time.Duration) *time.Duration {
	return &d
}

package helpers

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/relicta-tech/relicta-plugin-sdk/plugin"
)

// ValidationBuilder helps construct validation responses.
type ValidationBuilder struct {
	errors []plugin.ValidationError
}

// NewValidationBuilder creates a new validation builder.
func NewValidationBuilder() *ValidationBuilder {
	return &ValidationBuilder{}
}

// AddError adds a validation error.
func (b *ValidationBuilder) AddError(field, message string) *ValidationBuilder {
	b.errors = append(b.errors, plugin.ValidationError{
		Field:   field,
		Message: message,
	})
	return b
}

// AddErrorWithCode adds a validation error with an error code.
func (b *ValidationBuilder) AddErrorWithCode(field, message, code string) *ValidationBuilder {
	b.errors = append(b.errors, plugin.ValidationError{
		Field:   field,
		Message: message,
		Code:    code,
	})
	return b
}

// RequireString adds an error if the field is empty or missing.
func (b *ValidationBuilder) RequireString(config map[string]any, field, envFallback string) *ValidationBuilder {
	val, ok := config[field]
	if !ok || val == nil {
		// Check environment variable fallback
		if envFallback != "" && os.Getenv(envFallback) != "" {
			return b
		}
		b.AddError(field, fmt.Sprintf("%s is required", field))
		return b
	}

	if s, ok := val.(string); !ok || s == "" {
		if envFallback != "" && os.Getenv(envFallback) != "" {
			return b
		}
		b.AddError(field, fmt.Sprintf("%s cannot be empty", field))
	}
	return b
}

// ValidateURL validates that a field contains a valid URL.
func (b *ValidationBuilder) ValidateURL(config map[string]any, field string) *ValidationBuilder {
	val, ok := config[field]
	if !ok || val == nil {
		return b
	}

	s, ok := val.(string)
	if !ok {
		b.AddError(field, fmt.Sprintf("%s must be a string", field))
		return b
	}

	if s == "" {
		return b // Empty is not an error, use RequireString for that
	}

	if _, err := url.ParseRequestURI(s); err != nil {
		b.AddError(field, fmt.Sprintf("%s must be a valid URL", field))
	}
	return b
}

// ValidatePattern validates that a field matches a regex pattern.
func (b *ValidationBuilder) ValidatePattern(config map[string]any, field, pattern, message string) *ValidationBuilder {
	val, ok := config[field]
	if !ok || val == nil {
		return b
	}

	s, ok := val.(string)
	if !ok {
		return b
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		b.AddError(field, fmt.Sprintf("invalid validation pattern: %v", err))
		return b
	}

	if !re.MatchString(s) {
		b.AddError(field, message)
	}
	return b
}

// ValidateOneOf validates that a field contains one of the allowed values.
func (b *ValidationBuilder) ValidateOneOf(config map[string]any, field string, allowed []string) *ValidationBuilder {
	val, ok := config[field]
	if !ok || val == nil {
		return b
	}

	s, ok := val.(string)
	if !ok {
		return b
	}

	for _, a := range allowed {
		if s == a {
			return b
		}
	}

	b.AddError(field, fmt.Sprintf("%s must be one of: %s", field, strings.Join(allowed, ", ")))
	return b
}

// Build creates the final ValidateResponse.
func (b *ValidationBuilder) Build() *plugin.ValidateResponse {
	return &plugin.ValidateResponse{
		Valid:  len(b.errors) == 0,
		Errors: b.errors,
	}
}

// HasErrors returns true if there are validation errors.
func (b *ValidationBuilder) HasErrors() bool {
	return len(b.errors) > 0
}

// ValidateAssetPath validates that an asset path is safe and exists.
// This prevents path traversal attacks and ensures the file can be accessed.
func ValidateAssetPath(path string) error {
	// Clean the path
	cleaned := filepath.Clean(path)

	// Check for path traversal attempts
	if strings.Contains(cleaned, "..") {
		return fmt.Errorf("path traversal not allowed: %s", path)
	}

	// Check if path is absolute and within expected boundaries
	abs, err := filepath.Abs(cleaned)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	// Verify the file exists
	info, err := os.Stat(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file not found: %s", path)
		}
		return fmt.Errorf("cannot access file: %w", err)
	}

	// Ensure it's a file, not a directory
	if info.IsDir() {
		return fmt.Errorf("path is a directory, not a file: %s", path)
	}

	return nil
}

// ExpandGlob expands a glob pattern to matching file paths.
func ExpandGlob(pattern string) ([]string, error) {
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid glob pattern: %w", err)
	}
	return matches, nil
}

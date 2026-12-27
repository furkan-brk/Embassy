// Masks sensitive data before it leaves the company.

package embassy

import (
	"strings"
	"sync"
)

// DefaultRedactionMask is the standard replacement string for confidential fields.
const DefaultRedactionMask = "[REDACTED]"

// SanitizerOption defines functional configuration options for DataSanitizer.
type SanitizerOption func(*DataSanitizer)

// WithStripMode configures the sanitizer to completely omit confidential keys instead of redacting.
func WithStripMode(strip bool) SanitizerOption {
	return func(s *DataSanitizer) {
		s.stripMode = strip
	}
}

// WithRedactionMask configures a custom mask string for redacted fields.
func WithRedactionMask(mask string) SanitizerOption {
	return func(s *DataSanitizer) {
		s.redactionMask = mask
	}
}

// WithSensitiveKeys registers additional exact sensitive keys.
func WithSensitiveKeys(keys ...string) SanitizerOption {
	return func(s *DataSanitizer) {
		for _, k := range keys {
			s.exactKeys[strings.ToLower(strings.TrimSpace(k))] = true
		}
	}
}

// WithPatterns registers wildcard patterns for sensitive field detection.
func WithPatterns(patterns ...string) SanitizerOption {
	return func(s *DataSanitizer) {
		for _, p := range patterns {
			s.patterns = append(s.patterns, strings.ToLower(strings.TrimSpace(p)))
		}
	}
}

// DataSanitizer inspects, filters, and redacts sensitive data from cross-border payloads.
// It deep-traverses nested maps, slices, and primitives to prevent confidential leakage.
type DataSanitizer struct {
	exactKeys     map[string]bool
	patterns      []string
	redactionMask string
	stripMode     bool
	mu            sync.RWMutex
}

// NewDefaultDataSanitizer creates a DataSanitizer initialized with default enterprise DLP rules.
func NewDefaultDataSanitizer() *DataSanitizer {
	return NewDataSanitizer()
}

// NewDataSanitizer constructs a DataSanitizer with standard rules and optional overrides.
func NewDataSanitizer(opts ...SanitizerOption) *DataSanitizer {
	s := &DataSanitizer{
		exactKeys:     make(map[string]bool),
		patterns:      make([]string, 0),
		redactionMask: DefaultRedactionMask,
		stripMode:     false,
	}

	// Standard baseline sensitive keys
	defaultKeys := []string{
		"auth_token", "authorization", "token", "jwt", "jwt_token",
		"api_key", "apikey", "secret", "password", "passwd",
		"internal_budget_limit", "company_private_tax_id", "tax_id",
		"ssn", "tckn", "credit_card", "cvv", "pin",
		"private_key", "secret_key", "internal_secret",
	}
	for _, k := range defaultKeys {
		s.exactKeys[k] = true
	}

	// Standard baseline patterns
	s.patterns = append(s.patterns,
		"private_*",
		"*_secret",
		"secret_*",
		"*_token",
		"token_*",
		"*_key",
		"*tax_id*",
		"*budget*",
	)

	for _, opt := range opts {
		opt(s)
	}

	return s
}

// AddSensitiveKey registers an exact sensitive key for inspection.
func (s *DataSanitizer) AddSensitiveKey(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.exactKeys[strings.ToLower(strings.TrimSpace(key))] = true
}

// AddPattern registers a wildcard pattern for sensitive key matching.
func (s *DataSanitizer) AddPattern(pattern string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.patterns = append(s.patterns, strings.ToLower(strings.TrimSpace(pattern)))
}

// IsSensitiveKey returns true if the key matches any sensitive rule or heuristic pattern.
func (s *DataSanitizer) IsSensitiveKey(key string) bool {
	norm := strings.ToLower(strings.TrimSpace(key))
	if norm == "" {
		return false
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	// 1. Direct exact match
	if s.exactKeys[norm] {
		return true
	}

	// 2. Wildcard pattern matching
	for _, p := range s.patterns {
		if matchPattern(p, norm) {
			return true
		}
	}

	// 3. Built-in DLP heuristics for corporate boundaries
	if strings.HasPrefix(norm, "private_") ||
		strings.Contains(norm, "secret") ||
		strings.Contains(norm, "token") ||
		strings.Contains(norm, "api_key") ||
		strings.Contains(norm, "apikey") ||
		strings.Contains(norm, "tax_id") ||
		strings.Contains(norm, "taxid") ||
		strings.Contains(norm, "budget") ||
		strings.Contains(norm, "password") {
		return true
	}

	return false
}

// SanitizeOutbound creates a deep-sanitized copy of the payload for outbound transit.
func (s *DataSanitizer) SanitizeOutbound(data map[string]any) map[string]any {
	s.mu.RLock()
	strip := s.stripMode
	s.mu.RUnlock()
	return s.sanitizeMap(data, strip)
}

// SanitizeInbound creates a deep-sanitized copy of the payload for inbound processing.
func (s *DataSanitizer) SanitizeInbound(data map[string]any) map[string]any {
	s.mu.RLock()
	strip := s.stripMode
	s.mu.RUnlock()
	return s.sanitizeMap(data, strip)
}

// StripConfidential removes all sensitive keys from the payload entirely.
func (s *DataSanitizer) StripConfidential(data map[string]any) map[string]any {
	return s.sanitizeMap(data, true)
}

// RedactConfidential masks all sensitive keys with the configured redaction mask.
func (s *DataSanitizer) RedactConfidential(data map[string]any) map[string]any {
	return s.sanitizeMap(data, false)
}

// sanitizeMap performs deep traversal of maps, filtering or redacting matching keys.
func (s *DataSanitizer) sanitizeMap(data map[string]any, strip bool) map[string]any {
	if data == nil {
		return nil
	}

	out := make(map[string]any, len(data))
	for k, v := range data {
		if s.IsSensitiveKey(k) {
			if strip {
				continue
			}
			out[k] = s.redactionMask
		} else {
			out[k] = s.sanitizeValue(v, strip)
		}
	}
	return out
}

// sanitizeSlice recursively traverses slice elements.
func (s *DataSanitizer) sanitizeSlice(slice []any, strip bool) []any {
	if slice == nil {
		return nil
	}

	out := make([]any, len(slice))
	for i, v := range slice {
		out[i] = s.sanitizeValue(v, strip)
	}
	return out
}

// sanitizeValue handles type dispatch for nested structures.
func (s *DataSanitizer) sanitizeValue(val any, strip bool) any {
	if val == nil {
		return nil
	}

	switch v := val.(type) {
	case map[string]any:
		return s.sanitizeMap(v, strip)
	case []any:
		return s.sanitizeSlice(v, strip)
	case map[string]string:
		m := make(map[string]any, len(v))
		for mk, mv := range v {
			m[mk] = mv
		}
		return s.sanitizeMap(m, strip)
	case []string:
		out := make([]string, len(v))
		copy(out, v)
		return out
	case []map[string]any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = s.sanitizeMap(item, strip)
		}
		return out
	default:
		return val
	}
}

// matchPattern evaluates simple wildcards: "*x*", "*x", "x*", or exact "x".
func matchPattern(pattern, target string) bool {
	if pattern == "*" || pattern == target {
		return true
	}
	if strings.HasPrefix(pattern, "*") && strings.HasSuffix(pattern, "*") {
		sub := strings.Trim(pattern, "*")
		return strings.Contains(target, sub)
	}
	if strings.HasPrefix(pattern, "*") {
		suffix := strings.TrimPrefix(pattern, "*")
		return strings.HasSuffix(target, suffix)
	}
	if strings.HasSuffix(pattern, "*") {
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(target, prefix)
	}
	return false
}

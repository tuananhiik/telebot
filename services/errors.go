package services

import "errors"

// Provider-level sentinel errors so callers can use errors.Is(...) to take action.
// IMPORTANT: Keep these as stable/internal messages. User-facing Vietnamese messages
// should be added by wrapping with fmt.Errorf("...: %w", ErrX).
var (
	// ErrCookiesMissing indicates the provider requires cookies but none are configured.
	ErrCookiesMissing = errors.New("cookies missing")
	// ErrCookiesExpired indicates the provider cookies are present but no longer valid (eg 401).
	ErrCookiesExpired = errors.New("cookies expired")

	// Optional shared sentinels for consistent classification.
	ErrProviderError = errors.New("provider error")
	ErrLinkInvalid   = errors.New("invalid link")
	ErrParsingFailed = errors.New("parsing failed")
	ErrNotFound      = errors.New("not found")
)

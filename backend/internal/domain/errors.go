package domain

import "errors"

var (
	// ErrRegionNotFound is returned when a named region doesn't exist
	ErrRegionNotFound = errors.New("region not found")

	// ErrNoMonitor is returned when no monitor can be detected
	ErrNoMonitor = errors.New("no monitor found")

	// ErrCaptureeFailed is returned when screen capture fails
	ErrCaptureFailed = errors.New("screen capture failed")

	// ErrOCRFailed is returned when text recognition fails
	ErrOCRFailed = errors.New("OCR failed")

	// ErrItemNotFound is returned when an item isn't in the market database
	ErrItemNotFound = errors.New("item not found")

	// ErrMarketUnavailable is returned when the market API is unreachable
	ErrMarketUnavailable = errors.New("market API unavailable")

	// ErrInvalidImage is returned when an image cannot be processed
	ErrInvalidImage = errors.New("invalid image")

	// ErrContextCanceled is returned when an operation is canceled
	ErrContextCanceled = errors.New("operation canceled")
)

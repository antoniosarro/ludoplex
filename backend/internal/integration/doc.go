// Package integration contains end-to-end integration tests for Ludoplex.
//
// These tests verify that all components work together correctly.
// They are tagged with "integration" and can be run separately:
//
//	go test -tags=integration ./internal/integration/...
//
// Some tests require external resources:
//   - Sample images in ../../../sample/
//   - Market API access (set TEST_MARKET_API=1)
package integration

package services

import (
	"fmt"
	"testing"
)

func TestNewGinlongProvider(t *testing.T) {
	provider := NewGinlongProvider("Pierre", "redacted@example.invalid", "REDACTED_PASSWORD", "172533", 10, nil)
	if provider == nil {
		t.Error("Expected provider")
	}
	status, err := provider.GetSolarStatus()
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	fmt.Printf("%+v", status)
}

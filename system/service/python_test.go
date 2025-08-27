package service_test

import (
	"fmt"
	"jung/service"
	"testing"
)

func TestLemmatize(t *testing.T) {
	text := "The quick brown fox jumps over all lazy dogs."
	expected := "all brown dog fox jump lazy over quick the"

	result, err := service.Lemmatize(text)
	if err != nil {
		t.Fatalf("Failed to lemmatize text: %v", err)
	}

	if len(result) != len(expected) {
		t.Fatalf("Expected %s lemmas, got %s", expected, result)
	}

	fmt.Printf("%s", result)
}

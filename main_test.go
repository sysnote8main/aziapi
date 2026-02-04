package aziapi

import (
	"os"
	"testing"
)

func TestCounts(t *testing.T) {
	apiToken, ok := os.LookupEnv("AZI_API_TOKEN")
	if !ok {
		t.Errorf("Failed to get api token from environment. Please set api token as AZI_API_TOKEN")
		return
	}

	apiClient := NewAziApiClient(
		apiToken,
	)

	res, err := apiClient.GetCounts()
	if err != nil {
		t.Errorf("Failed to get counts: %v", err)
		return
	}

	if res == nil {
		t.Errorf("Response is nil!")
		return
	}
}

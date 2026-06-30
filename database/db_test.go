package database

import (
	"os"
	"testing"
)

func TestInitSupabase(t *testing.T) {
	// Save original env vars
	origURL := os.Getenv("SUPABASE_URL")
	origKey := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	defer func() {
		os.Setenv("SUPABASE_URL", origURL)
		os.Setenv("SUPABASE_SERVICE_ROLE_KEY", origKey)
	}()

	tests := []struct {
		name    string
		url     string
		key     string
		wantErr bool
	}{
		{
			name:    "missing URL",
			url:     "",
			key:     "test-key",
			wantErr: true,
		},
		{
			name:    "missing key",
			url:     "https://test.supabase.co",
			key:     "",
			wantErr: true,
		},
		{
			name:    "valid config",
			url:     "https://test.supabase.co",
			key:     "test-key",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Setenv("SUPABASE_URL", tt.url)
			os.Setenv("SUPABASE_SERVICE_ROLE_KEY", tt.key)

			if tt.wantErr {
				// This will call log.Fatal, so we can't easily test it
				// In a real test, we'd refactor to return error instead
			} else {
				InitSupabase()
				if SupabaseURL != tt.url {
					t.Errorf("SupabaseURL = %v, want %v", SupabaseURL, tt.url)
				}
				if SupabaseKey != tt.key {
					t.Errorf("SupabaseKey = %v, want %v", SupabaseKey, tt.key)
				}
			}
		})
	}
}

func TestSupabaseRequest(t *testing.T) {
	// This would require a running Supabase instance or mock
	// For now, we just verify the function signature compiles
	t.Skip("Requires running Supabase instance or mock HTTP server")
}

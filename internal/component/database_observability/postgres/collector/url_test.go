package collector

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseURL_ErrorOmitsCredentials(t *testing.T) {
	tests := []struct {
		name string
		dsn  string
		// secrets are the password and the fragments of it that the URL
		// parser or pq would quote in their own errors.
		secrets []string
	}{
		{
			name:    "invalid percent-escape in the password",
			dsn:     "postgres://app:s3cr%t@db.example.com:5432/orders",
			secrets: []string{"s3cr%t", "%t"},
		},
		{
			name:    "unescaped slash in the password",
			dsn:     "postgres://app:s3/cr3t@db.example.com/orders",
			secrets: []string{"s3/cr3t", ":s3", "cr3t"},
		},
		{
			name:    "encoded space in the password",
			dsn:     "postgres://app:s3%20cr3t@db.example.com/orders",
			secrets: []string{"s3 cr3t", "s3%20cr3t", "cr3t"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseURL(tc.dsn)
			require.Error(t, err)
			require.NotContains(t, err.Error(), tc.dsn)
			for _, secret := range tc.secrets {
				require.NotContains(t, err.Error(), secret)
			}
		})
	}
}

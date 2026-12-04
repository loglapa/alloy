package postgres_exporter

import (
	"testing"

	config_util "github.com/prometheus/common/config"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

func Test_ParsePostgresURL(t *testing.T) {
	t.Run("with valid url", func(t *testing.T) {
		dsn := "postgresql://linus:42secret@localhost:5432/postgres?sslmode=disable"
		expected := map[string]string{
			"dbname":   "postgres",
			"host":     "localhost",
			"password": "42secret",
			"port":     "5432",
			"sslmode":  "disable",
			"user":     "linus",
		}

		actual, err := parsePostgresURL(dsn)
		require.NoError(t, err)
		require.Equal(t, actual, expected)
	})

	t.Run("with minimal url", func(t *testing.T) {
		minimal := "postgres://"
		expected := map[string]string{}
		actual, err := parsePostgresURL(minimal)
		require.NoError(t, err)
		require.Equal(t, actual, expected)
	})
}

func Test_InstanceKey_ErrorOmitsCredentials(t *testing.T) {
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
			cfg := Config{DataSourceNames: []config_util.Secret{config_util.Secret(tc.dsn)}}

			_, err := cfg.InstanceKey("")
			require.ErrorContains(t, err, "cannot parse DSN")
			require.NotContains(t, err.Error(), tc.dsn)
			for _, secret := range tc.secrets {
				require.NotContains(t, err.Error(), secret)
			}
		})
	}
}

func Test_getDataSourceNames(t *testing.T) {
	tt := []struct {
		name   string
		config string
		env    string
		expect []string
	}{
		{
			name:   "env",
			config: "{}",
			env:    "foo",
			expect: []string{"foo"},
		},
		{
			name:   "multi-env",
			config: "{}",
			env:    "foo,bar",
			expect: []string{"foo", "bar"},
		},
		{
			name: "config",
			config: `{
        "data_source_names": [
          "foo"
        ]
      }`,
			env:    "",
			expect: []string{"foo"},
		},
		{
			name: "config and env",
			config: `{
        "data_source_names": [
          "foo"
        ]
      }`,
			env:    "bar",
			expect: []string{"foo"},
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("POSTGRES_EXPORTER_DATA_SOURCE_NAME", tc.env)

			var cfg Config
			err := yaml.Unmarshal([]byte(tc.config), &cfg)
			require.NoError(t, err)

			res, err := cfg.getDataSourceNames()
			require.NoError(t, err)
			require.Equal(t, tc.expect, res)
		})
	}
}

package mcpp

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfigFromFile(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		got, err, marshalErr := LoadConfigFromFile("testdata/valid_config.json")

		assert.NoError(t, err)
		assert.NoError(t, marshalErr)

		expect := Config{
			Servers: map[string]ServerConfig{
				"rubik": {
					Transport: "stdio",
					Command:   "rubik_mcp",
					Args:      []string{"--stdio"},
					Env: map[string]string{
						"CONFLUENCE_API_KEY": "TEST_KEY_VALUE",
					},
				},
				"chrome": {
					Transport: "stdio",
					Command:   "npx",
					Args:      []string{"-y", "chrome-devtools-mcp@latest", "--browserUrl", "http://127.0.0.1:9222"},
				},
			},
		}

		assert.Equal(t, expect, got)
	})

	t.Run("not valid", func(t *testing.T) {
		_, err, marshalErr := LoadConfigFromFile("testdata/not_valid.json")

		assert.NoError(t, err)
		assert.Error(t, marshalErr)
		assert.ErrorContains(t, marshalErr, "invalid server name")
	})
}

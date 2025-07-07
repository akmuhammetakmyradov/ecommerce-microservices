package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type Test[T any] struct {
	name         string
	body         T
	wantStatus   int
	wantContains string
}

func RunTests[T any](t *testing.T, method string, url string, tests []Test[T]) {
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var payload []byte
			var err error

			switch v := any(tc.body).(type) {
			case []byte:
				payload = v
			default:
				payload, err = json.Marshal(tc.body)
				assert.NoError(t, err)
			}

			resp, resBody := DoRequestJSON(t, method, url, payload)

			assert.Equal(t, tc.wantStatus, resp.StatusCode)
			if tc.wantContains != "" {
				assert.Contains(t, resBody, tc.wantContains)
			}
		})
	}
}

func DoRequestJSON(t *testing.T, method, url string, body []byte) (*http.Response, string) {
	t.Helper()

	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	require.NoError(t, err)

	req.Header.Set("Content-Type", "application/json")

	resp, err := Client.Do(req)
	require.NoError(t, err)

	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp, string(respBody)
}

func mustJSON(m map[string]interface{}) []byte {
	b, _ := json.Marshal(m)
	return b
}

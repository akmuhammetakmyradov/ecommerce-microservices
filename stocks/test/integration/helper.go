package integration

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func DoRequestJSON(t *testing.T, method, url string, body []byte) (*http.Response, string) {
	t.Helper()

	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	assert.NoError(t, err)

	req.Header.Set("Content-Type", "application/json")

	resp, err := Client.Do(req)
	assert.NoError(t, err)

	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)

	return resp, string(respBody)
}

package server

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// GXB (gxb-2): query values never reach the log.

func TestRedactQuery_Forms(t *testing.T) {
	cases := map[string]string{
		"":                      "",
		"q=hello":               "q=[redacted 5 chars]",
		"q=":                    "q=[redacted 0 chars]",
		"flag":                  "flag",
		"a=1&&b=22":             "a=[redacted 1 chars]&b=[redacted 2 chars]",
		"filter[name]=x":        "filter[name]=[redacted 1 chars]",
		"q=a%3Db%26c":           "q=[redacted 9 chars]",
		"q=a=b":                 "q=[redacted 3 chars]",
		"Ünï=1":                 "[key redacted 5 chars]=[redacted 1 chars]",
		"has space=1":           "[key redacted 9 chars]=[redacted 1 chars]",
		strings.Repeat("k", 33): "[key redacted 33 chars]",
		strings.Repeat("k", 32): strings.Repeat("k", 32),
		"tok%3Dsecret=1":        "[key redacted 12 chars]=[redacted 1 chars]",
	}
	for in, want := range cases {
		assert.Equal(t, want, redactQuery(in), "input %q", in)
	}
}

func TestRedactQuery_Cap(t *testing.T) {
	parts := []string{}
	for i := 0; i < 20; i++ {
		parts = append(parts, "k=v")
	}
	got := redactQuery(strings.Join(parts, "&"))
	assert.Equal(t, 16, strings.Count(got, "k=[redacted 1 chars]"))
	assert.True(t, strings.HasSuffix(got, "&[+4 more]"), got)
}

func TestMiddleware_LoggingNeverHoldsAQueryValue(t *testing.T) {
	out := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(out, nil))
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	middleware := WithLoggingMiddleware(logger, 80, 443, handler)

	markers := []string{"GXBMARKERSEARCHWORDS", "GXBMARKERCODE", "GXBMARKERSTATE", "GXBMARKERENC"}
	url := "http://app.example.com/list?q=GXBMARKERSEARCHWORDS&code=GXBMARKERCODE&state=GXBMARKERSTATE&x=a%3DGXBMARKERENC"
	middleware.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", url, nil))

	for _, m := range markers {
		assert.NotContains(t, out.String(), m)
	}
	var line map[string]any
	require.NoError(t, json.Unmarshal(out.Bytes(), &line))
	assert.Equal(t, "q=[redacted 20 chars]&code=[redacted 13 chars]&state=[redacted 14 chars]&x=[redacted 16 chars]", line["query"])
}

func TestMiddleware_LoggingNoQueryNoField(t *testing.T) {
	out := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(out, nil))
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	WithLoggingMiddleware(logger, 80, 443, handler).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "http://app.example.com/up", nil))
	assert.NotContains(t, out.String(), `"query"`)
}

package openapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParameterAddToHeaderOrQueryDecimal(t *testing.T) {
	cases := []struct {
		name string
		obj  interface{}
		want string
	}{
		{"value", decimal.RequireFromString("12.50"), "12.5"},
		{"pointer", func() *decimal.Decimal { d := decimal.RequireFromString("1224077.63"); return &d }(), "1224077.63"},
		{"negative", decimal.RequireFromString("-0.01"), "-0.01"},
		{"zero", decimal.Zero, "0"},
		{"large", decimal.RequireFromString("123456789012345678.99"), "123456789012345678.99"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			query := url.Values{}
			parameterAddToHeaderOrQuery(query, "amount", c.obj, "")
			assert.Equal(t, c.want, query.Get("amount"))

			headers := map[string]string{}
			parameterAddToHeaderOrQuery(headers, "amount", c.obj, "")
			assert.Equal(t, c.want, headers["amount"])
		})
	}
}

func TestParameterAddToHeaderOrQueryDecimalSlice(t *testing.T) {
	amounts := []decimal.Decimal{decimal.RequireFromString("1.10"), decimal.RequireFromString("2")}

	csv := url.Values{}
	parameterAddToHeaderOrQuery(csv, "amount", amounts, "csv")
	assert.Equal(t, []string{"1.1,2"}, csv["amount"])

	multi := url.Values{}
	parameterAddToHeaderOrQuery(multi, "amount", amounts, "multi")
	assert.Equal(t, []string{"1.1", "2"}, multi["amount"])
}

func TestParameterAddToHeaderOrQueryUnchangedTypes(t *testing.T) {
	ts := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		obj  interface{}
		want string
	}{
		{"string", "abc", "abc"},
		{"int32", int32(25), "25"},
		{"bool", true, "true"},
		{"time", ts, "2024-03-01T12:00:00Z"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			query := url.Values{}
			parameterAddToHeaderOrQuery(query, "p", c.obj, "")
			assert.Equal(t, c.want, query.Get("p"))
		})
	}
}

func TestListAccountLedgerEntriesSendsDecimalAmount(t *testing.T) {
	var got url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count":0,"start_index":0,"end_index":0,"is_more":false,"data":[]}`))
	}))
	defer server.Close()

	cfg := NewConfiguration()
	cfg.Servers = ServerConfigurations{{URL: server.URL}}
	client := NewAPIClient(cfg)

	_, _, err := client.LedgerEntriesAPI.ListAccountLedgerEntries(context.Background(), "acct_token").
		Amount(decimal.RequireFromString("25.75")).
		Count(10).
		Execute()
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "25.75", got.Get("amount"))
	assert.Equal(t, "10", got.Get("count"))
}

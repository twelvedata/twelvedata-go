package twelvedata

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestGetCurrencyConversionPreservesAmountPrecision(t *testing.T) {
	const want = 1_000_000.01
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Log(r.URL.RequestURI())
		raw := r.URL.Query().Get("amount")
		got, err := strconv.ParseFloat(raw, 64)
		if err != nil || got != want {
			t.Errorf("amount=%q, want %.2f (parse error: %v)", raw, want, err)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"symbol":"EUR/USD","rate":1,"amount":1,"timestamp":1}`)
	}))
	defer srv.Close()

	cfg, err := NewConfig("test", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := NewAPIClient(cfg)
	_, _, err = client.CurrenciesAPI.GetCurrencyConversion(context.Background()).
		Symbol("EUR/USD").
		Amount(want).
		Execute()
	if err != nil {
		t.Fatal(err)
	}
}

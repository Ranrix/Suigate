package middleware

import (
	"net/http"
	"testing"
)

// Pins down the billing rules: any change to shouldRefundQuota fails here first.
func TestShouldRefundQuota(t *testing.T) {
	cases := []struct {
		status int
		want   bool
		why    string
	}{
		{http.StatusOK, false, "success"},
		{http.StatusFound, false, "3xx success"},
		{http.StatusBadRequest, false, "caller error, billed"},
		{http.StatusNotFound, false, "upstream 404 passed through, billed"},
		{http.StatusTooManyRequests, false, "upstream 429 passed through, billed"},
		{499, false, "client disconnected early: upstream may already be computing, billed"},
		{http.StatusInternalServerError, true, "gateway internal error"},
		{http.StatusBadGateway, true, "upstream unavailable"},
		{http.StatusServiceUnavailable, true, "upstream overloaded"},
		{http.StatusGatewayTimeout, true, "upstream timeout"},
	}
	for _, tc := range cases {
		if got := shouldRefundQuota(tc.status); got != tc.want {
			t.Errorf("status=%d (%s): want refund=%v, got %v", tc.status, tc.why, tc.want, got)
		}
	}
}

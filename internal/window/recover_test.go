package window

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPanicBecomesAnInternalError(t *testing.T) {
	h := recovering(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boum") }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/saves", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("code %d, attendu 500", rec.Code)
	}
}

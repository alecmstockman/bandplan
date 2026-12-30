package accountverification

import (
	"html/template"
	"net/http/httptest"
	"testing"
)

func TestVerificationPageReferrerPolicy(t *testing.T) {
	tmpl := template.Must(template.New("email-verification.html").Parse("verify"))
	handler := NewHandler(tmpl, nil)
	response := httptest.NewRecorder()
	handler.Page(response, httptest.NewRequest("GET", "/email/verification/page", nil))
	if got := response.Header().Get("Referrer-Policy"); got != "strict-origin" {
		t.Fatalf("Referrer-Policy = %q, want strict-origin", got)
	}
}

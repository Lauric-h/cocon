package schoolmenus

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchFindsMenuPDFForCurrentWeek(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`
			<html><body>
				<h2>Menus des écoles et des mercredis</h2>
				<p><a href="/menus/novembre.pdf">Du 02 au 27 novembre 2026</a></p>
				<p><a href="/menus/decembre.pdf">Du 30 novembre au 18 décembre 2026</a></p>
				<h2>Inscriptions scolaires</h2>
				<p><a href="/menus/a-ignorer.pdf">Autre document</a></p>
			</body></html>`))
	}))
	defer server.Close()

	menus, err := fetch(server.Client(), server.URL, time.Date(2026, time.December, 7, 0, 0, 0, 0, time.Local))
	if err != nil {
		t.Fatal(err)
	}
	if len(menus) != 2 {
		t.Fatalf("expected 2 menus, got %d", len(menus))
	}
	if menus[1].URL != server.URL+"/menus/decembre.pdf" {
		t.Fatalf("unexpected URL: %s", menus[1].URL)
	}
	if !menus[1].Current {
		t.Fatal("current period not detected")
	}
	if strings.Contains(menus[0].URL, "a-ignorer") {
		t.Fatal("link after next section was collected")
	}
}

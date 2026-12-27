package desktop

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		cur, latest string
		want        int
	}{
		{"1.0.0", "v1.0.2", 1},
		{"1.0.2", "v1.0.2", 0},
		{"v1.2.0", "v1.1.9", -1},
		{"1.0", "1.0.1", 1},
		{"1.0.0", "1.0.0-beta.1", 0},
		{"", "v1.0.0", 1},
	}
	for _, tc := range cases {
		if got := compareVersions(tc.cur, tc.latest); got != tc.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", tc.cur, tc.latest, got, tc.want)
		}
	}
}

func TestFetchLatestRelease(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/vnd.github+json" {
			t.Errorf("Accept = %q", r.Header.Get("Accept"))
		}
		_ = json.NewEncoder(w).Encode(githubRelease{
			TagName: "v1.0.3",
			HTMLURL: "https://github.com/S0z1e/GitOwl/releases/tag/v1.0.3",
		})
	}))
	defer srv.Close()

	rel, err := fetchLatestRelease(srv.URL, "1.0.2")
	if err != nil {
		t.Fatalf("fetchLatestRelease: %v", err)
	}
	if rel.TagName != "v1.0.3" || rel.HTMLURL == "" {
		t.Fatalf("unexpected release: %+v", rel)
	}
}

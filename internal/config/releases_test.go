package config

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/layer5io/meshery-adapter-library/adapter"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestGetLatestReleaseNames(t *testing.T) {
	old := http.DefaultClient.Transport
	t.Cleanup(func() { http.DefaultClient.Transport = old })

	for _, tc := range []struct {
		name, body string
		want       []adapter.Version
	}{
		{"fewer releases than asked for", `[{"name":"v0.1.0"},{"name":"v0.2.0"}]`, []adapter.Version{"0.2.0", "0.1.0"}},
		{"more releases than asked for", `[{"name":"0.1.0"},{"name":"0.2.0"},{"name":"0.3.0"},{"name":"0.4.0"}]`, []adapter.Version{"0.4.0", "0.3.0", "0.2.0"}},
		{"no usable release", `[{"name":"nightly"}]`, []adapter.Version{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			http.DefaultClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})
			got, err := getLatestReleaseNames(3)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

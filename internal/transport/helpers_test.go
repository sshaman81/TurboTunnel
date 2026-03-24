package transport

import (
	"errors"
	"testing"
)

func TestNormalizePublicBaseURL(t *testing.T) {
	if got := normalizePublicBaseURL("https", ":9443"); got != "https://localhost:9443" {
		t.Fatalf("unexpected localhost base url: %s", got)
	}
	if got := normalizePublicBaseURL("http", "edge.example:9080"); got != "http://edge.example:9080" {
		t.Fatalf("unexpected explicit base url: %s", got)
	}
}

func TestForwardedPath(t *testing.T) {
	if got := forwardedPath("/my-route", "my-route"); got != "/" {
		t.Fatalf("expected root path, got %s", got)
	}
	if got := forwardedPath("/my-route/api/health", "my-route"); got != "/api/health" {
		t.Fatalf("expected forwarded path, got %s", got)
	}
}

func TestExtractRouteID(t *testing.T) {
	if got := extractRouteID("/my-route/api"); got != "my-route" {
		t.Fatalf("expected route id my-route, got %s", got)
	}
	if got := extractRouteID("/"); got != "" {
		t.Fatalf("expected empty route id, got %s", got)
	}
}

func TestTransportTypedErrors(t *testing.T) {
	if !errors.Is(routeInUseError("demo"), ErrRouteInUse) {
		t.Fatal("expected routeInUseError to match ErrRouteInUse")
	}
	if !errors.Is(ErrInvalidToken, ErrInvalidToken) {
		t.Fatal("expected invalid token sentinel to match itself")
	}
}

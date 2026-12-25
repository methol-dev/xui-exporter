package fetch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNetworkErrorsOmitCredentials(t *testing.T) {
	const secret = "private_secret_value"

	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer slow.Close()
	defer close(release)
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()

	original := kiwivmServiceInfoURL
	t.Cleanup(func() { kiwivmServiceInfoURL = original })

	for name, base := range map[string]string{
		"refused":   closed.URL,
		"timeout":   slow.URL,
		"malformed": closed.URL + "/%zz",
	} {
		kiwivmServiceInfoURL = base
		for source, get := range map[string]func(context.Context) error{
			"kiwivm": func(ctx context.Context) error { _, err := GetKiwivmServiceInfo(ctx, "1", secret); return err },
			"xui":    func(ctx context.Context) error { _, err := GetHTML(ctx, base+"/sub/"+secret); return err },
			"flux":   func(ctx context.Context) error { _, err := GetFluxAPI(ctx, base+"/"+secret, secret); return err },
		} {
			t.Run(source+"/"+name, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
				defer cancel()
				err := get(ctx)
				if err == nil {
					t.Fatal("expected an error")
				}
				if strings.Contains(err.Error(), secret) {
					t.Fatalf("error leaked credentials: %v", err)
				}
			})
		}
	}
}

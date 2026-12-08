package recentlyViewed

import (
	"io"
	"net/http"
	"os"
	"testing"

	client "api-tests-template/internal/client/http/recentlyViewed"
	ads "api-tests-template/internal/managers/advertisements/models"
	"api-tests-template/internal/managers/auth"
	"api-tests-template/internal/managers/response"
	"api-tests-template/internal/utils"

	"github.com/stretchr/testify/require"
)

func setup(t *testing.T) {
	t.Helper()
	utils.LoadEnv()
	utils.LoadSpecificEnvFile(".env.recently-viewed.local")
	if os.Getenv("API_URL") == "" {
		t.Setenv("API_URL", "https://testboard.avito.com/api/v1")
	}
	// Do not print authorization headers or credentials in request logs.
	t.Setenv("DEBUG", "false")
}

// The Swagger contract requires BearerAuth for all three server methods.
// This does not deny the guest UI feature, whose history is stored locally.
func TestRecentlyViewedUnauthorized(t *testing.T) {
	setup(t)
	for _, tokenCase := range []struct{ name, token string }{
		{"missing_token", ""}, {"invalid_token", "invalid-test-token"},
	} {
		t.Run(tokenCase.name, func(t *testing.T) {
			for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodDelete} {
				t.Run(method, func(t *testing.T) {
					var raw *http.Response
					switch method {
					case http.MethodGet:
						raw = client.Get(t, tokenCase.token, http.StatusUnauthorized)
					case http.MethodPost:
						// Syntactically valid UUID; authorization must precede recording a view.
						raw = client.Record(t, tokenCase.token, "3fa85f64-5717-4562-b3fc-2c963f66afa6", http.StatusUnauthorized)
					case http.MethodDelete:
						raw = client.Clear(t, tokenCase.token, http.StatusUnauthorized)
					}
					require.Contains(t, raw.Header.Get("Content-Type"), "application/json")
					body := response.JSON[map[string]any](t, raw)
					require.NotNil(t, body, "Error response must be a JSON object")
					for _, field := range []string{"error", "message"} {
						if value, exists := body[field]; exists {
							_, isString := value.(string)
							require.True(t, isString, "%s must be a string when present", field)
						}
					}
				})
			}
		})
	}
}

func requireEmptyBody(t *testing.T, raw *http.Response) {
	t.Helper()
	defer response.Close(t, raw)
	body, err := io.ReadAll(raw.Body)
	require.NoError(t, err)
	require.Empty(t, body, "204 must not contain a response body")
}

func TestRecentlyViewedLifecycle(t *testing.T) {
	setup(t)
	if os.Getenv("RECENTLY_VIEWED_ALLOW_CLEAR") != "1" {
		t.Skip("Requires a disposable account and RECENTLY_VIEWED_ALLOW_CLEAR=1; clears its entire history")
	}
	email, password, adID := os.Getenv("RECENTLY_VIEWED_EMAIL"), os.Getenv("RECENTLY_VIEWED_PASSWORD"), os.Getenv("RECENTLY_VIEWED_AD_ID")
	require.NotEmpty(t, email, "Set RECENTLY_VIEWED_EMAIL for a disposable account")
	require.NotEmpty(t, password, "Set RECENTLY_VIEWED_PASSWORD")
	require.NotEmpty(t, adID, "Set RECENTLY_VIEWED_AD_ID to an available advertisement")
	token := auth.Login(t, email, password).Token
	require.NotEmpty(t, token)
	requireEmptyBody(t, client.Clear(t, token, http.StatusNoContent))
	t.Cleanup(func() { requireEmptyBody(t, client.Clear(t, token, http.StatusNoContent)) })
	type history struct {
		Items []ads.Advertisement `json:"items"`
	}
	getItems := func() []ads.Advertisement {
		return response.JSON[history](t, client.Get(t, token, http.StatusOK)).Items
	}

	// API-01: confirm the empty baseline, then the exact result of one view.
	require.Empty(t, getItems(), "History must be empty before recording the first view")
	requireEmptyBody(t, client.Record(t, token, adID, http.StatusNoContent))
	items := getItems()
	require.Len(t, items, 1, "The first view must produce exactly one entry")
	require.Equal(t, adID, items[0].ID)

	requireEmptyBody(t, client.Clear(t, token, http.StatusNoContent))
	require.Empty(t, getItems(), "GET must confirm that history was cleared")
}

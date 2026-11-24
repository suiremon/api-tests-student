package advertisements

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSearchReadsNextPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("search") != "ЛА" {
			http.Error(w, "wrong search", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("cursor") {
		case "":
			_, _ = w.Write([]byte(`{"items":[{"id":"other","title":"Лампа"}],"total":2,"has_next":true,"next_cursor":"page-2"}`))
		case "page-2":
			_, _ = w.Write([]byte(`{"items":[{"id":"target","title":"ЛАБУБУ"}],"total":2,"has_next":false,"next_cursor":""}`))
		default:
			http.Error(w, "wrong cursor", http.StatusBadRequest)
		}
	}))
	defer server.Close()
	t.Setenv("API_URL", server.URL)
	list := GetAdvertisementsList(t, "test-token", "ЛА")
	require.Len(t, list.Items, 2, "Поиск должен прочитать вторую страницу")
	require.Equal(t, "ЛАБУБУ", list.Items[1].Title)
	require.Equal(t, 2, list.Total)
	require.False(t, list.HasNext)
}

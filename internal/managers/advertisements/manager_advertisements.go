package advertisements

import (
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/client/http/advertisements"
	"api-tests-template/internal/managers/advertisements/models"
	"api-tests-template/internal/managers/response"
)

// GetAdvertisementsList собирает все страницы результатов поиска объявлений.
func GetAdvertisementsList(t *testing.T, token, text string) models.AdvertisementsList {
	t.Helper()
	resp := models.AdvertisementsList{}
	raw := advertisements.HttpGetAdvertisements(t, token, text)
	seenCursors := map[string]bool{"": true}
	for {
		page := response.JSON[models.AdvertisementsList](t, raw)
		resp.Items = append(resp.Items, page.Items...)
		resp.Total = page.Total
		if !page.HasNext {
			return resp
		}
		require.NotEmptyf(t, page.NextCursor, "Поиск %q: has_next=true, но next_cursor пустой", text)
		require.Falsef(t, seenCursors[page.NextCursor], "Поиск %q: сервер повторил курсор %q", text, page.NextCursor)
		seenCursors[page.NextCursor] = true
		raw = advertisements.HttpGetAdvertisementsPage(t, token, text, page.NextCursor)
	}
}

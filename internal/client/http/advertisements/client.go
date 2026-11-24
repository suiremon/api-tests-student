package advertisements

import (
	"net/http"
	"testing"

	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
)

const searchPageSize = "50"

// HttpGetAdvertisements получает первую страницу поиска объявлений.
func HttpGetAdvertisements(t *testing.T, token, textForSearch string) *http.Response {
	t.Helper()
	return HttpGetAdvertisementsPage(t, token, textForSearch, "")
}

// HttpGetAdvertisementsPage получает страницу поиска по переданному курсору.
func HttpGetAdvertisementsPage(t *testing.T, token, textForSearch, cursor string) *http.Response {
	t.Helper()
	request := apiRunner.GetRunner().Auth(token).Create().
		Get(path.AdvertisementsPath).
		Query("search", textForSearch).
		Query("limit", searchPageSize)
	if cursor != "" {
		request.Query("cursor", cursor)
	}
	return request.Expect(t).
		Status(http.StatusOK).
		End().Response
}

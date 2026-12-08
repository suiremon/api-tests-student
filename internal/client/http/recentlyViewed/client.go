package recentlyViewed

import (
	"net/http"
	"testing"

	apiRunner "api-tests-template/internal/helpers/api-runner"
)

const endpoint = "/recently-viewed"

func Get(t *testing.T, token string, status int) *http.Response {
	t.Helper()
	return apiRunner.GetRunner().Auth(token).Create().Get(endpoint).
		Expect(t).Status(status).End().Response
}

func Record(t *testing.T, token, id string, status int) *http.Response {
	t.Helper()
	return apiRunner.GetRunner().Auth(token).Create().Post(endpoint).
		JSON(map[string]string{"advertisement_id": id}).
		Expect(t).Status(status).End().Response
}

func Clear(t *testing.T, token string, status int) *http.Response {
	t.Helper()
	return apiRunner.GetRunner().Auth(token).Create().Delete(endpoint).
		Expect(t).Status(status).End().Response
}

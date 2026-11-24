package advertisementCreation

import (
	"net/http"
	"path/filepath"
	"testing"

	"api-tests-template/internal/assertions"
	advertisement "api-tests-template/internal/managers/advertisement"
	"api-tests-template/tests/fixtures"
)

func TestCreateAdvertisementUnsupportedPhoto(t *testing.T) {
	owner := fixtures.Login(t)
	request := fixtures.AdvertisementRequest(t)
	request.Photos = []string{filepath.Join(filepath.Dir(request.Photos[0]), "unsupported.txt")}

	t.Logf("Создаём объявление с неподдерживаемым файлом %q", request.Photos[0])
	response := advertisement.CreateAdvertisementError(t, owner.Token, request, http.StatusBadRequest)
	assertions.APIError(t, response, "invalid_request", `photo 1: file type not allowed: extension ".txt"`)
	t.Log("Получили 400: текстовый файл не принят как фотография")
}

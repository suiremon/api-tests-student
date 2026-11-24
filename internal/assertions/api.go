package assertions

import (
	"testing"

	"github.com/stretchr/testify/require"

	advModels "api-tests-template/internal/managers/advertisement/models"
	"api-tests-template/internal/managers/advertisements/models"
	favModels "api-tests-template/internal/managers/favorites/models"
)

// APIError сравнивает код и сообщение ошибки API с ожидаемыми.
func APIError(t *testing.T, actual advModels.ErrorResponse, code, message string) {
	t.Helper()
	require.Equalf(t, code, actual.Error, "Код ошибки: ожидали %q, получили %q; сообщение сервера: %q", code, actual.Error, actual.Message)
	require.Equalf(t, message, actual.Message, "Сообщение ошибки %q: ожидали %q, получили %q", code, message, actual.Message)
}

// ContainsAdvertisementByID проверяет наличие конкретного объявления в поиске.
func ContainsAdvertisementByID(t *testing.T, items []models.Advertisement, id string) {
	t.Helper()
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	require.Containsf(t, ids, id, "Поиск не вернул объявление %s; найдены ID: %v", id, ids)
}

// FavoritePresence проверяет наличие или отсутствие объявления в избранном.
func FavoritePresence(t *testing.T, list favModels.FavoritesList, id string, expected bool) {
	t.Helper()
	found := false
	for _, item := range list.Items {
		if item.Advertisement.ID == id {
			found = true
			break
		}
	}
	require.Equalf(t, expected, found, "Объявление %s в избранном: ожидали наличие=%t, получили %t", id, expected, found)
}

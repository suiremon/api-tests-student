package advertisementCreation

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/assertions"
	advertisement "api-tests-template/internal/managers/advertisement"
	"api-tests-template/internal/managers/advertisements"
	"api-tests-template/tests/fixtures"
)

func TestCreateAdvertisement(t *testing.T) {
	owner := fixtures.Login(t)
	t.Log("Создаём объявление со всеми полями и тремя фото")
	request := fixtures.AdvertisementRequest(t)
	request.Fields["description"] = strings.Repeat("я", 500)
	request.Fields["price"] = "1000000"
	request.Fields["quantity"] = "100"
	request.Photos = append(request.Photos, request.Photos[0], request.Photos[0])
	ad := fixtures.CreateAdvertisement(t, owner.Token, request)
	require.NotEmptyf(t, ad.ID, "POST /advertisement не вернул ID для объявления %q", request.Fields["title"])

	t.Log("Получаем объявление по ID и проверяем поля")
	actual := advertisement.GetAdvertisement(t, ad.ID)
	require.Equalf(t, request.Fields["title"], actual.Title,
		"Объявление %s, title: ожидали %q, получили %q", ad.ID, request.Fields["title"], actual.Title)
	require.Equalf(t, request.Fields["description"], actual.Description,
		"Объявление %s, description: ожидали %q, получили %q", ad.ID, request.Fields["description"], actual.Description)
	require.Equalf(t, float64(1000000), actual.Price,
		"Объявление %s, price: ожидали 1000000, получили %v", ad.ID, actual.Price)
	require.Equalf(t, 100, actual.Quantity,
		"Объявление %s, quantity: ожидали 100, получили %d", ad.ID, actual.Quantity)
	require.Equalf(t, owner.User.Id, actual.UserID,
		"Объявление %s, user_id: ожидали %s, получили %s", ad.ID, owner.User.Id, actual.UserID)
	require.Equalf(t, ad.ID, actual.ID,
		"GET /advertisement?id=%s вернул ID %s", ad.ID, actual.ID)
	require.Equalf(t, ad.Photos, actual.Photos,
		"GET /advertisement?id=%s вернул фотографии, отличающиеся от ответа создания", ad.ID)

	t.Log("Ищем объявление по полному названию")
	list := advertisements.GetAdvertisementsList(t, owner.Token, actual.Title)
	assertions.ContainsAdvertisementByTitle(t, list.Items, actual.Title)
	assertions.ContainsAdvertisementByID(t, list.Items, ad.ID)

	t.Log("Получаем список фото и скачиваем каждое")
	photos := advertisement.GetPhotos(t, owner.Token, ad.ID)
	require.Lenf(t, photos, len(request.Photos),
		"Объявление %s: ожидали %d фото, получили %d", ad.ID, len(request.Photos), len(photos))
	require.Equalf(t, actual.Photos, photos,
		"GET /advertisements/%s/photos вернул фотографии, отличающиеся от карточки", ad.ID)
	for i, photo := range photos {
		require.NotEmptyf(t, photo.ID, "Объявление %s, фото %d: сервер не вернул ID", ad.ID, i+1)
		require.NotEmptyf(t, photo.URL, "Объявление %s, фото %s: сервер не вернул URL", ad.ID, photo.ID)
		require.Equalf(t, i, photo.SortOrder,
			"Объявление %s, фото %s: ожидали sort_order=%d, получили %d", ad.ID, photo.ID, i, photo.SortOrder)
		expected, err := os.ReadFile(request.Photos[i])
		require.NoErrorf(t, err, "Не удалось прочитать файл %q для объявления %s", request.Photos[i], ad.ID)
		require.Equalf(t, expected, advertisement.DownloadPhoto(t, photo.URL),
			"Объявление %s, фото %s: содержимое %q отличается от скачанного по %s", ad.ID, photo.ID, request.Photos[i], photo.URL)
	}
	t.Log("Поля объявления и фотографии совпали, поиск нашёл объявление")
}

package controller

import (
	"encoding/json"
	"net/http"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoServiceRedisPROF/internal/service"
)

// RequestAddressSearch описывает запрос на поиск адреса
type RequestAddressSearch struct {
	Query string `json:"query"`
}

// RequestAddressGeocode описывает запрос на геокодирование
type RequestAddressGeocode struct {
	Lat string `json:"lat"`
	Lng string `json:"lng"`
}

type ResponseAddress struct {
	Addresses []*service.Address `json:"addresses"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// AddressController отвечает за обработку запросов, связанных с адресами
type AddressController struct {
	responder  Responder
	geoService service.GeoServicer
}

// NewAddressController создаёт новый экземпляр контроллера
func NewAddressController(responder Responder, geoService service.GeoServicer) *AddressController {
	return &AddressController{
		responder:  responder,
		geoService: geoService,
	}
}

// AddressSearchHandler обрабатывает запрос на поиск адресов
//
// @Summary Поиск адреса
// @Description Выполняет поиск адреса по строке запроса
// @Accept json
// @Produce json
// @Param query body RequestAddressSearch true "Запрос с адресом"
// @Success 200 {object} ResponseAddress
// @Failure 400 {object} ErrorResponse "Неверный запрос"
// @Failure 500 {object} ErrorResponse "Ошибка сервера"
// @Router /api/address/search [post]
func (ac *AddressController) AddressSearchHandler(w http.ResponseWriter, r *http.Request) {
	var req RequestAddressSearch
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ac.responder.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Вызываем бизнес-логику
	addresses, err := ac.geoService.AddressSearch(req.Query)
	if err != nil {
		ac.responder.RespondError(w, http.StatusInternalServerError, "Service unavailable")
		return
	}
	w.Header().Set("Content-Type", "application/json")

	ac.responder.RespondJSON(w, http.StatusOK, ResponseAddress{Addresses: addresses})
}

// AddressGeocodeHandler выполняет поиск адреса по геоданным
//
// @Summary Поиск координат
// @Description Выполняет поиск адреса по координатам
// @Accept json
// @Produce json
// @Param query body RequestAddressGeocode true "Запрос с координатами"
// @Success 200 {object} ResponseAddress
// @Failure 400 {object} ErrorResponse "Неверный запрос"
// @Failure 500 {object} ErrorResponse "Ошибка сервера"
// @Router /api/address/geocode [post]
func (ac *AddressController) AddressGeocodeHandler(w http.ResponseWriter, r *http.Request) {
	var req RequestAddressGeocode
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ac.responder.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	addresses, err := ac.geoService.GeoCode(req.Lat, req.Lng)
	if err != nil {
		ac.responder.RespondError(w, http.StatusInternalServerError, "Service unavailable")
		return
	}
	w.Header().Set("Content-Type", "application/json")

	ac.responder.RespondJSON(w, http.StatusOK, ResponseAddress{Addresses: addresses})
}

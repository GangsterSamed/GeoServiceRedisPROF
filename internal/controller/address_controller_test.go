package controller

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoServiceRedisPROF/internal/service"
	"testing"
)

// stubGeo для контроллера
type stubGeo struct {
	SearchResult []*service.Address
	GeoResult    []*service.Address
	Err          error
}

func (s *stubGeo) AddressSearch(input string) ([]*service.Address, error) {
	if s.Err != nil {
		return nil, s.Err
	}
	return s.SearchResult, nil
}

func (s *stubGeo) GeoCode(lat, lng string) ([]*service.Address, error) {
	if s.Err != nil {
		return nil, s.Err
	}
	return s.GeoResult, nil
}

func TestAddressSearchHandler_Success(t *testing.T) {
	stub := &stubGeo{SearchResult: []*service.Address{
		{City: "TestCity", Street: "TestStr", House: "1", Lat: "0", Lon: "0"},
	}}
	ctrl := NewAddressController(JSONResponder{}, stub)

	body := `{"query":"q"}`
	req := httptest.NewRequest("POST", "/api/address/search", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	ctrl.AddressSearchHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("code=%d, want %d", w.Code, http.StatusOK)
	}
	var resp struct {
		Addresses []*service.Address `json:"addresses"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(resp.Addresses) != 1 || resp.Addresses[0].City != "TestCity" {
		t.Errorf("got %v", resp.Addresses)
	}
}

func TestAddressSearchHandler_BadJSON(t *testing.T) {
	ctrl := NewAddressController(JSONResponder{}, &stubGeo{})
	req := httptest.NewRequest("POST", "/api/address/search", bytes.NewBufferString("not json"))
	w := httptest.NewRecorder()

	ctrl.AddressSearchHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("code=%d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestGeocodeHandler_Success(t *testing.T) {
	stub := &stubGeo{GeoResult: []*service.Address{
		{City: "GCity", Street: "GStr", House: "2", Lat: "1", Lon: "1"},
	}}
	ctrl := NewAddressController(JSONResponder{}, stub)

	body := `{"lat":"1","lng":"1"}`
	req := httptest.NewRequest("POST", "/api/address/geocode", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	ctrl.AddressGeocodeHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("code=%d, want %d", w.Code, http.StatusOK)
	}
	var resp struct {
		Addresses []*service.Address `json:"addresses"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(resp.Addresses) != 1 || resp.Addresses[0].City != "GCity" {
		t.Errorf("got %v", resp.Addresses)
	}
}

func TestGeocodeHandler_BadJSON(t *testing.T) {
	ctrl := NewAddressController(JSONResponder{}, &stubGeo{})
	req := httptest.NewRequest("POST", "/api/address/geocode", bytes.NewBufferString("xxx"))
	w := httptest.NewRecorder()

	ctrl.AddressGeocodeHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("code=%d, want %d", w.Code, http.StatusBadRequest)
	}
}

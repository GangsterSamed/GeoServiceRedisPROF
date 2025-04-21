package service

import (
	"fmt"
	"testing"
	"time"
)

// stubGeo реализует GeoServicer для тестирования
type stubGeo struct {
	AddressData []*Address
	GeoData     []*Address
	Calls       int
	Err         error
}

func (s *stubGeo) AddressSearch(input string) ([]*Address, error) {
	s.Calls++
	if s.Err != nil {
		return nil, s.Err
	}
	return s.AddressData, nil
}

func (s *stubGeo) GeoCode(lat, lng string) ([]*Address, error) {
	s.Calls++
	if s.Err != nil {
		return nil, s.Err
	}
	return s.GeoData, nil
}

func TestProxy_AddressSearch_Caches(t *testing.T) {
	// подключаемся к реальному Redis, если его нет — пропускаем
	cache, err := NewRedisCache("localhost:6379", "", 0, 1*time.Minute)
	if err != nil {
		t.Skip("redis unavailable:", err)
	}
	// чистим ключи после теста
	key := fmt.Sprintf("address_search:%s", "foo")
	defer cache.client.Del(cache.ctx, key)

	stub := &stubGeo{AddressData: []*Address{{City: "X"}}}
	proxy := NewGeoServiceProxy(stub, cache)

	// первый вызов — из внешнего сервиса
	res1, err := proxy.AddressSearch("foo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res1) != 1 || res1[0].City != "X" {
		t.Errorf("got %v, want X", res1)
	}
	if stub.Calls != 1 {
		t.Errorf("real service should be called once, got %d", stub.Calls)
	}

	// меняем stub, второй вызов — из кэша, stub.Calls не увеличивается
	stub.AddressData = []*Address{{City: "Y"}}
	res2, err := proxy.AddressSearch("foo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res2) != 1 || res2[0].City != "X" {
		t.Errorf("cache should return old value X, got %v", res2)
	}
	if stub.Calls != 1 {
		t.Errorf("real service should not be called again, got %d", stub.Calls)
	}
}

func TestProxy_GeoCode_Caches(t *testing.T) {
	cache, err := NewRedisCache("localhost:6379", "", 0, 1*time.Minute)
	if err != nil {
		t.Skip("redis unavailable:", err)
	}
	key := fmt.Sprintf("geocode:%s:%s", "1", "2")
	defer cache.client.Del(cache.ctx, key)

	stub := &stubGeo{GeoData: []*Address{{City: "G"}}}
	proxy := NewGeoServiceProxy(stub, cache)

	res1, err := proxy.GeoCode("1", "2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res1) != 1 || res1[0].City != "G" {
		t.Errorf("got %v, want G", res1)
	}
	if stub.Calls != 1 {
		t.Errorf("real service should be called once, got %d", stub.Calls)
	}

	stub.GeoData = []*Address{{City: "H"}}
	res2, err := proxy.GeoCode("1", "2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res2) != 1 || res2[0].City != "G" {
		t.Errorf("cache should return G, got %v", res2)
	}
	if stub.Calls != 1 {
		t.Errorf("real service should not be called again, got %d", stub.Calls)
	}
}

func TestProxy_PropagatesError(t *testing.T) {
	cache, err := NewRedisCache("localhost:6379", "", 0, 1*time.Minute)
	if err != nil {
		t.Skip("redis unavailable:", err)
	}
	stub := &stubGeo{Err: fmt.Errorf("boom")}
	proxy := NewGeoServiceProxy(stub, cache)

	if _, err := proxy.AddressSearch("x"); err == nil {
		t.Error("expected error, got nil")
	}
	if _, err := proxy.GeoCode("1", "2"); err == nil {
		t.Error("expected error, got nil")
	}
}

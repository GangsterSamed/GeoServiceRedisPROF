package service

import "fmt"

type GeoServiceProxy struct {
	realService GeoServicer
	cache       *RedisCache
}

func NewGeoServiceProxy(real GeoServicer, cache *RedisCache) *GeoServiceProxy {
	return &GeoServiceProxy{
		realService: real,
		cache:       cache,
	}
}

func (p *GeoServiceProxy) AddressSearch(input string) ([]*Address, error) {
	key := fmt.Sprintf("address_search:%s", input)

	var cached []*Address
	found, err := p.cache.Get(key, &cached)
	if err != nil {
		return nil, err
	}
	if found {
		return cached, nil
	}

	// если нет в кэше — обращаемся к настоящему сервису
	result, err := p.realService.AddressSearch(input)
	if err != nil {
		return nil, err
	}

	// сохраняем в кэш
	if len(result) > 0 {
		_ = p.cache.Set(key, result)
		fmt.Println("🌐 Ответ получен от внешнего сервиса и закэширован")
	} else {
		fmt.Println("⚠️ Ответ пустой, не сохраняем в Redis")
	}

	return result, nil
}

func (p *GeoServiceProxy) GeoCode(lat, lng string) ([]*Address, error) {
	key := fmt.Sprintf("geocode:%s:%s", lat, lng)

	var cached []*Address
	found, err := p.cache.Get(key, &cached)
	if err != nil {
		return nil, err
	}
	if found {
		return cached, nil
	}

	result, err := p.realService.GeoCode(lat, lng)
	if err != nil {
		return nil, err
	}

	if len(result) > 0 {
		_ = p.cache.Set(key, result)
		fmt.Println("🌐 Ответ получен от внешнего сервиса и закэширован")
	} else {
		fmt.Println("⚠️ Ответ пустой, не сохраняем в Redis")
	}

	return result, nil
}

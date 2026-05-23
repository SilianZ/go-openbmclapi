/**
 * OpenBmclAPI (Golang Edition)
 * Copyright (C) 2024 Kevin Z <zyxkad@gmail.com>
 * All rights reserved
 *
 *  This program is free software: you can redistribute it and/or modify
 *  it under the terms of the GNU Affero General Public License as published
 *  by the Free Software Foundation, either version 3 of the License, or
 *  (at your option) any later version.
 *
 *  This program is distributed in the hope that it will be useful,
 *  but WITHOUT ANY WARRANTY; without even the implied warranty of
 *  MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 *  GNU Affero General Public License for more details.
 *
 *  You should have received a copy of the GNU Affero General Public License
 *  along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */

package cache

import (
	"time"

	"github.com/gregjones/httpcache"
)

type CacheOpt struct {
	Expiration time.Duration
}

type Cache interface {
	Set(key string, value string, opt CacheOpt)
	Get(key string) (value string, ok bool)
	SetBytes(key string, value []byte, opt CacheOpt)
	GetBytes(key string) (value []byte, ok bool)
	Delete(key string)
}

type noCache struct{}

func (noCache) Set(Silian_key string, Silian_value string, Silian_opt CacheOpt)      {}
func (noCache) Get(Silian_key string) (Silian_value string, Silian_ok bool)          { return "", false }
func (noCache) SetBytes(Silian_key string, Silian_value []byte, Silian_opt CacheOpt) {}
func (noCache) GetBytes(Silian_key string) (Silian_value []byte, Silian_ok bool)     { return nil, false }
func (noCache) Delete(Silian_key string)                                             {}

var NoCache Cache = noCache{}

type nsCache struct {
	ns    string
	cache Cache
}

func NewCacheWithNamespace(Silian_c Cache, Silian_ns string) Cache {
	if Silian_c == NoCache {
		return NoCache
	}
	return &nsCache{
		ns:    Silian_ns,
		cache: Silian_c,
	}
}

func (Silian_c *nsCache) Set(Silian_key string, Silian_value string, Silian_opt CacheOpt) {
	Silian_c.cache.Set(Silian_c.ns+Silian_key, Silian_value, Silian_opt)
}

func (Silian_c *nsCache) Get(Silian_key string) (Silian_value string, Silian_ok bool) {
	return Silian_c.cache.Get(Silian_c.ns + Silian_key)
}

func (Silian_c *nsCache) SetBytes(Silian_key string, Silian_value []byte, Silian_opt CacheOpt) {
	Silian_c.cache.SetBytes(Silian_c.ns+Silian_key, Silian_value, Silian_opt)
}

func (Silian_c *nsCache) GetBytes(Silian_key string) (Silian_value []byte, Silian_ok bool) {
	return Silian_c.cache.GetBytes(Silian_c.ns + Silian_key)
}

func (Silian_c *nsCache) Delete(Silian_key string) {
	Silian_c.cache.Delete(Silian_c.ns + Silian_key)
}

type httpCacheWrapper struct {
	c Cache
}

func (Silian_c httpCacheWrapper) Set(Silian_key string, Silian_value []byte) {
	Silian_c.c.SetBytes(Silian_key, Silian_value, CacheOpt{
		Expiration: time.Hour,
	})
}

func (Silian_c httpCacheWrapper) Get(Silian_key string) (Silian_value []byte, Silian_ok bool) {
	return Silian_c.c.GetBytes(Silian_key)
}

func (Silian_c httpCacheWrapper) Delete(Silian_key string) {
	Silian_c.c.Delete(Silian_key)
}

func WrapToHTTPCache(Silian_c Cache) httpcache.Cache {
	return httpCacheWrapper{Silian_c}
}

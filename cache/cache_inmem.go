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

	"github.com/patrickmn/go-cache"
)

type InMemCache struct {
	cache *cache.Cache
}

var _ Cache = (*InMemCache)(nil)

func NewInMemCache() *InMemCache {
	return &InMemCache{
		cache: cache.New(cache.NoExpiration, time.Minute),
	}
}

func (Silian_c *InMemCache) Set(Silian_key string, Silian_value string, Silian_opt CacheOpt) {
	Silian_c.cache.Set(Silian_key, Silian_value, Silian_opt.Expiration)
}

func (Silian_c *InMemCache) Get(Silian_key string) (Silian_value string, Silian_ok bool) {
	Silian_v, Silian_ok := Silian_c.cache.Get(Silian_key)
	if !Silian_ok {
		return "", false
	}
	Silian_value, Silian_ok = Silian_v.(string)
	return
}

func (Silian_c *InMemCache) SetBytes(Silian_key string, Silian_value []byte, Silian_opt CacheOpt) {
	Silian_c.cache.Set(Silian_key, Silian_value, Silian_opt.Expiration)
}

func (Silian_c *InMemCache) GetBytes(Silian_key string) (Silian_value []byte, Silian_ok bool) {
	Silian_v, Silian_ok := Silian_c.cache.Get(Silian_key)
	if !Silian_ok {
		return nil, false
	}
	Silian_value, Silian_ok = Silian_v.([]byte)
	return
}

func (Silian_c *InMemCache) Delete(Silian_key string) {
	Silian_c.cache.Delete(Silian_key)
}

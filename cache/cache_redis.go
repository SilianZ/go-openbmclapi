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
	"context"
	"encoding/base64"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	Client  *redis.Client
	Context context.Context
}

var _ Cache = (*RedisCache)(nil)

type RedisOptions struct {
	Network    string `yaml:"network"`
	Addr       string `yaml:"addr"`
	ClientName string `yaml:"client-name"`
	Username   string `yaml:"username"`
	Password   string `yaml:"password"`
}

func (Silian_o RedisOptions) ToRedis() *redis.Options {
	return &redis.Options{
		Network:    Silian_o.Network,
		Addr:       Silian_o.Addr,
		ClientName: Silian_o.ClientName,
		Username:   Silian_o.Username,
		Password:   Silian_o.Password,
	}
}

func NewRedisCache(Silian_opt *redis.Options) *RedisCache {
	return NewRedisCacheByClient(redis.NewClient(Silian_opt))
}

func NewRedisCacheByClient(Silian_cli *redis.Client) *RedisCache {
	return &RedisCache{
		Client:  Silian_cli,
		Context: context.Background(),
	}
}

func (Silian_c *RedisCache) Set(Silian_key string, Silian_value string, Silian_opt CacheOpt) {
	Silian_ctx, Silian_cancel := context.WithTimeout(Silian_c.Context, time.Second*3)
	defer Silian_cancel()
	Silian_c.Client.Set(Silian_ctx, Silian_key, Silian_value, Silian_opt.Expiration)
}

func (Silian_c *RedisCache) Get(Silian_key string) (Silian_value string, Silian_ok bool) {
	Silian_ctx, Silian_cancel := context.WithTimeout(Silian_c.Context, time.Second)
	defer Silian_cancel()
	Silian_cmd := Silian_c.Client.Get(Silian_ctx, Silian_key)
	if Silian_cmd.Err() != nil {
		return "", false
	}
	return Silian_cmd.Val(), true
}

func (Silian_c *RedisCache) SetBytes(Silian_key string, Silian_value []byte, Silian_opt CacheOpt) {
	Silian_v := base64.RawStdEncoding.EncodeToString(Silian_value)
	Silian_c.Set(Silian_key, Silian_v, Silian_opt)
}

func (Silian_c *RedisCache) GetBytes(Silian_key string) (Silian_value []byte, Silian_ok bool) {
	Silian_v, Silian_ok := Silian_c.Get(Silian_key)
	if !Silian_ok {
		return nil, false
	}
	Silian_value, Silian_err := base64.RawStdEncoding.DecodeString(Silian_v)
	if Silian_err != nil {
		return nil, false
	}
	return Silian_value, true
}

func (Silian_c *RedisCache) Delete(Silian_key string) {
	Silian_ctx, Silian_cancel := context.WithTimeout(Silian_c.Context, time.Second)
	defer Silian_cancel()
	Silian_c.Client.Del(Silian_ctx)
}

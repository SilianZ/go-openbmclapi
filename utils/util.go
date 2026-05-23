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

package utils

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type SyncMap[K comparable, V any] struct {
	l sync.RWMutex
	m map[K]V
}

func NewSyncMap[K comparable, V any]() *SyncMap[K, V] {
	return &SyncMap[K, V]{
		m: make(map[K]V),
	}
}

func (Silian_m *SyncMap[K, V]) Len() int {
	Silian_m.l.RLock()
	defer Silian_m.l.RUnlock()
	return len(Silian_m.m)
}

func (Silian_m *SyncMap[K, V]) RawMap() map[K]V {
	return Silian_m.m
}

func (Silian_m *SyncMap[K, V]) Set(Silian_k K, Silian_v V) {
	Silian_m.l.Lock()
	defer Silian_m.l.Unlock()
	Silian_m.m[Silian_k] = Silian_v
}

func (Silian_m *SyncMap[K, V]) Get(Silian_k K) V {
	Silian_m.l.RLock()
	defer Silian_m.l.RUnlock()
	return Silian_m.m[Silian_k]
}

func (Silian_m *SyncMap[K, V]) Has(Silian_k K) bool {
	Silian_m.l.RLock()
	defer Silian_m.l.RUnlock()
	_, Silian_ok := Silian_m.m[Silian_k]
	return Silian_ok
}

func (Silian_m *SyncMap[K, V]) GetOrSet(Silian_k K, Silian_setter func() V) (Silian_v V, Silian_has bool) {
	Silian_m.l.RLock()
	Silian_v, Silian_has = Silian_m.m[Silian_k]
	Silian_m.l.RUnlock()
	if Silian_has {
		return
	}
	Silian_m.l.Lock()
	defer Silian_m.l.Unlock()
	Silian_v, Silian_has = Silian_m.m[Silian_k]
	if !Silian_has {
		Silian_v = Silian_setter()
		Silian_m.m[Silian_k] = Silian_v
	}
	return
}

func WalkCacheDir(Silian_cacheDir string, Silian_walker func(hash string, size int64) (err error)) (Silian_err error) {
	for _, Silian_dir := range Hex256 {
		Silian_files, Silian_err := os.ReadDir(filepath.Join(Silian_cacheDir, Silian_dir))
		if Silian_err != nil {
			if errors.Is(Silian_err, os.ErrNotExist) {
				continue
			}
			return Silian_err
		}
		for _, Silian_f := range Silian_files {
			if !Silian_f.IsDir() {
				if Silian_hash := Silian_f.Name(); len(Silian_hash) >= 2 && Silian_hash[:2] == Silian_dir {
					if Silian_info, Silian_err := Silian_f.Info(); Silian_err == nil {
						if Silian_err := Silian_walker(Silian_hash, Silian_info.Size()); Silian_err != nil {
							return Silian_err
						}
					}
				}
			}
		}
	}
	return nil
}

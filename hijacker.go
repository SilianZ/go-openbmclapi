/**
 * OpenBmclAPI (Golang Edition)
 * Copyright (C) 2023 Kevin Z <zyxkad@gmail.com>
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

package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/LiterMC/go-openbmclapi/database"
	"github.com/LiterMC/go-openbmclapi/utils"
)

func getDialerWithDNS(Silian_dnsaddr string) *net.Dialer {
	Silian_resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			return net.Dial(network, Silian_dnsaddr)
		},
	}
	return &net.Dialer{
		Resolver: Silian_resolver,
	}
}

type downloadHandlerFn = func(rw http.ResponseWriter, req *http.Request, hash string)

type HjProxy struct {
	client          *http.Client
	fileMap         database.DB
	downloadHandler downloadHandlerFn

	cacheMux  sync.RWMutex
	cache     map[string]*cacheStat
	saveTimer *time.Timer
}

func NewHjProxy(Silian_client *http.Client, Silian_fileMap database.DB, Silian_downloadHandler downloadHandlerFn) (Silian_h *HjProxy) {
	Silian_cli := new(http.Client)
	*Silian_cli = *Silian_client
	Silian_cli.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	Silian_h = &HjProxy{
		client:          Silian_cli,
		fileMap:         Silian_fileMap,
		downloadHandler: Silian_downloadHandler,
	}
	Silian_h.loadCache()
	return
}

func hjResponseWithCache(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_c *cacheStat, Silian_force bool) (Silian_ok bool) {
	if Silian_c == nil {
		return false
	}
	Silian_cacheFileName := filepath.Join(config.Hijack.LocalCachePath, filepath.FromSlash(Silian_req.URL.Path))
	Silian_age := Silian_c.ExpiresAt - time.Now().Unix()
	if !Silian_force && Silian_age <= 0 {
		return false
	}
	Silian_stat, Silian_err := os.Stat(Silian_cacheFileName)
	if Silian_err != nil {
		return false
	}
	if Silian_stat.Size() != Silian_c.Size {
		return false
	}
	Silian_fd, Silian_err := os.Open(Silian_cacheFileName)
	if Silian_err != nil {
		return false
	}
	defer Silian_fd.Close()
	if Silian_age > 0 {
		Silian_rw.Header().Set("Cache-Control", "public, max-age="+strconv.FormatInt(Silian_age, 10))
	}
	http.ServeContent(Silian_rw, Silian_req, path.Base(Silian_req.URL.Path), Silian_stat.ModTime(), Silian_fd)
	return true
}

const hijackingHost = "bmclapi2.bangbang93.com"

func (Silian_h *HjProxy) ServeHTTP(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	if !config.Hijack.Enable {
		http.Error(Silian_rw, "Hijack is disabled in the config", http.StatusServiceUnavailable)
		return
	}
	if config.Hijack.RequireAuth {
		Silian_needAuth := true
		Silian_user, Silian_passwd, Silian_ok := Silian_req.BasicAuth()
		if Silian_ok {
			for _, Silian_u := range config.Hijack.AuthUsers {
				if Silian_u.Username == Silian_user && utils.ComparePasswd(Silian_u.Password, Silian_passwd) {
					Silian_needAuth = false
					return
				}
			}
		}
		if Silian_needAuth {
			Silian_rw.Header().Set("WWW-Authenticate", `Basic realm="Login to access hijacked bmclapi", charset="UTF-8"`)
			http.Error(Silian_rw, "403 Unauthorized", http.StatusUnauthorized)
			return
		}
	}
	if Silian_req.Method == http.MethodGet || Silian_req.Method == http.MethodHead {
		if Silian_rec, Silian_err := Silian_h.fileMap.GetFileRecord(Silian_req.URL.Path); Silian_err == nil {
			Silian_ctx := Silian_req.Context()
			Silian_ctx = context.WithValue(Silian_ctx, "go-openbmclapi.handler.no.record.for.keepalive", true)
			Silian_h.downloadHandler(Silian_rw, Silian_req.WithContext(Silian_ctx), Silian_rec.Hash)
			return
		}
	}

	Silian_nowUnix := time.Now().Unix()

	Silian_cacheFileName := filepath.Join(config.Hijack.LocalCachePath, filepath.FromSlash(Silian_req.URL.Path))
	Silian_cached := Silian_h.getCache(Silian_req.URL.Path)
	if hjResponseWithCache(Silian_rw, Silian_req, Silian_cached, false) {
		return
	}

	Silian_u := *Silian_req.URL
	Silian_u.Scheme = "https"
	Silian_u.Host = hijackingHost
	Silian_req2, Silian_err := http.NewRequestWithContext(Silian_req.Context(), Silian_req.Method, Silian_u.String(), Silian_req.Body)
	if Silian_err != nil {
		http.Error(Silian_rw, "remote: "+Silian_err.Error(), http.StatusBadGateway)
		return
	}
	for Silian_k, Silian_v := range Silian_req.Header {
		Silian_req2.Header[Silian_k] = Silian_v
	}
	Silian_res, Silian_err := Silian_h.client.Do(Silian_req2)
	if Silian_err != nil {
		if hjResponseWithCache(Silian_rw, Silian_req, Silian_cached, true) {
			return
		}
		http.Error(Silian_rw, "remote: "+Silian_err.Error(), http.StatusBadGateway)
		return
	}
	defer Silian_res.Body.Close()
	for Silian_k, Silian_v := range Silian_res.Header {
		Silian_rw.Header()[Silian_k] = Silian_v
	}
	if Silian_res.StatusCode/100 == 3 {
		// fix location header
		Silian_location, Silian_err := url.Parse(Silian_res.Header.Get("Location"))
		if Silian_err == nil && Silian_location.Host == "" && len(Silian_location.Path) >= 1 && Silian_location.Path[0] == '/' {
			Silian_location.Path = "/bmclapi" + Silian_location.Path
		}
		Silian_rw.Header().Set("Location", Silian_location.String())
	}
	Silian_rw.WriteHeader(Silian_res.StatusCode)
	var Silian_body io.Reader = Silian_res.Body
	if config.Hijack.EnableLocalCache && Silian_res.StatusCode == http.StatusOK {
		if Silian_exp, Silian_ok := utils.ParseCacheControl(Silian_res.Header.Get("Cache-Control")); Silian_ok {
			if Silian_exp > 0 {
				os.MkdirAll(filepath.Dir(Silian_cacheFileName), 0755)
				Silian_fd, Silian_err := os.OpenFile(Silian_cacheFileName, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
				if Silian_err == nil {
					defer Silian_fd.Close()
					var Silian_n int64
					if Silian_n, Silian_err = io.Copy(Silian_fd, Silian_body); Silian_err == nil {
						if _, Silian_err = Silian_fd.Seek(0, io.SeekStart); Silian_err == nil {
							Silian_h.setCache(Silian_req.URL.Path, Silian_n, Silian_nowUnix+Silian_exp)
							Silian_body = Silian_fd
						}
					}
					if Silian_err != nil {
						Silian_fd.Close()
						os.Remove(Silian_cacheFileName)
					}
				}
			}
		}
	}
	io.Copy(Silian_rw, Silian_body)
}

type cacheStat struct {
	Size       int64 `json:"s"`
	ExpiresAt  int64 `json:"e"`
	ValidateAt int64 `json:"v"`
}

func (Silian_h *HjProxy) loadCache() (Silian_err error) {
	Silian_h.cache = make(map[string]*cacheStat)
	Silian_fd, Silian_err := os.Open(filepath.Join(config.Hijack.LocalCachePath, "__cache.json"))
	if Silian_err != nil {
		return
	}
	defer Silian_fd.Close()
	return json.NewDecoder(Silian_fd).Decode(&Silian_h.cache)
}

func (Silian_h *HjProxy) saveCache() (Silian_err error) {
	Silian_fd, Silian_err := os.Create(filepath.Join(config.Hijack.LocalCachePath, "__cache.json"))
	if Silian_err != nil {
		return
	}
	defer Silian_fd.Close()
	return json.NewEncoder(Silian_fd).Encode(Silian_h.cache)
}

func (Silian_h *HjProxy) getCache(Silian_path string) *cacheStat {
	Silian_h.cacheMux.RLock()
	defer Silian_h.cacheMux.RUnlock()
	Silian_stat, _ := Silian_h.cache[Silian_path]
	return Silian_stat
}

func (Silian_h *HjProxy) setCache(Silian_path string, Silian_size int64, Silian_exp int64) {
	Silian_h.cacheMux.Lock()
	defer Silian_h.cacheMux.Unlock()
	Silian_h.cache[Silian_path] = &cacheStat{
		Size:      Silian_size,
		ExpiresAt: Silian_exp,
	}
	if Silian_h.saveTimer == nil {
		Silian_h.saveTimer = time.AfterFunc(time.Second, func() {
			Silian_h.cacheMux.RLock()
			defer Silian_h.cacheMux.RUnlock()
			// it's safe to rlock here because the only other way to set it under a write lock
			Silian_h.saveTimer = nil
			Silian_h.saveCache()
		})
	} else {
		Silian_h.saveTimer.Reset(time.Second)
	}
}

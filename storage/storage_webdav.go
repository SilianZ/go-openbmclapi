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

package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/studio-b12/gowebdav"
	"gopkg.in/yaml.v3"

	gocache "github.com/LiterMC/go-openbmclapi/cache"
	"github.com/LiterMC/go-openbmclapi/internal/build"
	"github.com/LiterMC/go-openbmclapi/internal/gosrc"
	"github.com/LiterMC/go-openbmclapi/limited"
	"github.com/LiterMC/go-openbmclapi/log"
	"github.com/LiterMC/go-openbmclapi/utils"
)

type WebDavStorageOption struct {
	MaxConn           int                `yaml:"max-conn"`
	MaxUploadRate     int                `yaml:"max-upload-rate"`
	MaxDownloadRate   int                `yaml:"max-download-rate"`
	PreGenMeasures    bool               `yaml:"pre-gen-measures"`
	FollowRedirect    bool               `yaml:"follow-redirect"`
	RedirectLinkCache utils.YAMLDuration `yaml:"redirect-link-cache"`

	Alias      string `yaml:"alias,omitempty"`
	WebDavUser `yaml:",inline,omitempty"`

	AliasUser    *WebDavUser `yaml:"-"`
	FullEndPoint string      `yaml:"-"`
}

type WebDavUser struct {
	EndPoint string `yaml:"endpoint,omitempty"`
	Username string `yaml:"username,omitempty"`
	Password string `yaml:"password,omitempty"`
}

var (
	_ yaml.Marshaler   = (*WebDavStorageOption)(nil)
	_ yaml.Unmarshaler = (*WebDavStorageOption)(nil)
)

func (Silian_o *WebDavStorageOption) MarshalYAML() (any, error) {
	type T WebDavStorageOption
	return (*T)(Silian_o), nil
}

func (Silian_o *WebDavStorageOption) UnmarshalYAML(Silian_n *yaml.Node) (Silian_err error) {
	// set default values
	Silian_o.MaxConn = 64
	Silian_o.MaxUploadRate = 0
	Silian_o.MaxDownloadRate = 0
	Silian_o.PreGenMeasures = false
	Silian_o.FollowRedirect = false
	Silian_o.RedirectLinkCache = 0
	Silian_o.Alias = ""

	type T WebDavStorageOption
	if Silian_err = Silian_n.Decode((*T)(Silian_o)); Silian_err != nil {
		return
	}
	return
}

func (Silian_o *WebDavStorageOption) GetEndPoint() string {
	return Silian_o.FullEndPoint
}

func (Silian_o *WebDavStorageOption) GetUsername() string {
	if Silian_o.Username != "" {
		return Silian_o.Username
	}
	if Silian_o.Alias != "" {
		// assert o.aliasUser != nil
		return Silian_o.AliasUser.Username
	}
	return ""
}

func (Silian_o *WebDavStorageOption) GetPassword() string {
	if Silian_o.Password != "" {
		return Silian_o.Password
	}
	if Silian_o.Alias != "" {
		// assert o.aliasUser != nil
		return Silian_o.AliasUser.Password
	}
	return ""
}

type WebDavStorage struct {
	opt WebDavStorageOption

	cache         gocache.Cache
	cli           *gowebdav.Client
	limitedDialer *limited.LimitedDialer
	httpCli       *http.Client
	noRedCli      *http.Client // no redirect client

	measures  *utils.SyncMap[int, struct{}]
	working   atomic.Int32
	checkMux  sync.RWMutex
	lastCheck time.Time
}

var _ Storage = (*WebDavStorage)(nil)

func init() {
	RegisterStorageFactory(StorageWebdav, StorageFactory{
		New:       func() Storage { return new(WebDavStorage) },
		NewConfig: func() any { return new(WebDavStorageOption) },
	})
}

func (Silian_s *WebDavStorage) String() string {
	return fmt.Sprintf("<WebDavStorage endpoint=%q user=%s>", Silian_s.opt.GetEndPoint(), Silian_s.opt.GetUsername())
}

func (Silian_s *WebDavStorage) Options() any {
	return &Silian_s.opt
}

func (Silian_s *WebDavStorage) SetOptions(Silian_newOpts any) {
	Silian_s.opt = *(Silian_newOpts.(*WebDavStorageOption))
}

func webdavIsHTTPError(Silian_err error, Silian_code int) bool {
	Silian_expect := fmt.Sprintf("%v %v", Silian_code, http.StatusText(Silian_code))
	return strings.Contains(Silian_err.Error(), Silian_expect)
}

const ClusterCacheCtxKey = "go-openbmclapi.cluster.cache"

func (Silian_s *WebDavStorage) Init(Silian_ctx context.Context) (Silian_err error) {
	if Silian_s.opt.GetEndPoint() == "" {
		return errors.New("Webdav endpoint cannot be empty")
	}

	if Silian_cache, Silian_ok := Silian_ctx.Value(ClusterCacheCtxKey).(gocache.Cache); Silian_ok && Silian_cache != nil {
		Silian_s.cache = gocache.NewCacheWithNamespace(Silian_cache, fmt.Sprintf("redirect-cache@%s;%s@", Silian_s.opt.GetUsername(), Silian_s.opt.GetEndPoint()))
	} else {
		Silian_s.cache = gocache.NoCache
	}

	Silian_s.limitedDialer = limited.NewLimitedDialer(nil, Silian_s.opt.MaxConn, Silian_s.opt.MaxDownloadRate*1024, Silian_s.opt.MaxUploadRate*1024)
	Silian_s.limitedDialer.SetMinReadRate(1024)
	Silian_s.limitedDialer.SetMinWriteRate(1024)

	Silian_s.httpCli = &http.Client{
		Transport: &http.Transport{
			DialContext: Silian_s.limitedDialer.DialContext,
		},
	}
	Silian_s.noRedCli = new(http.Client)
	*Silian_s.noRedCli = *Silian_s.httpCli
	Silian_s.noRedCli.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	Silian_s.cli = gowebdav.NewClient(Silian_s.opt.GetEndPoint(), Silian_s.opt.GetUsername(), Silian_s.opt.GetPassword())
	Silian_s.cli.SetHeader("User-Agent", build.ClusterUserAgentFull)

	if _, Silian_err = Silian_s.cli.ReadDir(""); Silian_err != nil {
		return
	}

	Silian_s.measures = utils.NewSyncMap[int, struct{}]()
	if Silian_err := Silian_s.cli.Mkdir("measure", 0755); Silian_err != nil {
		if !webdavIsHTTPError(Silian_err, http.StatusConflict) {
			log.Warnf("Cannot create measure folder for %s: %v", Silian_s.String(), Silian_err)
		}
	}
	if Silian_s.opt.PreGenMeasures {
		log.Info("Creating measure files at %s", Silian_s.String())
		for Silian_i := 1; Silian_i <= 200; Silian_i++ {
			if Silian_err := Silian_s.createMeasureFile(Silian_ctx, Silian_i); Silian_err != nil {
				log.Errorf("Cannot create measure file %d", Silian_i)
			}
		}
		log.Info("Measure files created")
	}
	Silian_s.working.Store(1)
	return
}

func (Silian_s *WebDavStorage) putFile(Silian_path string, Silian_r io.ReadSeeker) error {
	return Silian_s.putFileWithClient(Silian_s.httpCli, Silian_path, Silian_r)
}

func (Silian_s *WebDavStorage) putFileWithClient(Silian_cli *http.Client, Silian_path string, Silian_r io.ReadSeeker) error {
	Silian_size, Silian_err := utils.GetReaderRemainSize(Silian_r)
	if Silian_err != nil {
		return Silian_err
	}
	Silian_target, Silian_err := url.JoinPath(Silian_s.opt.GetEndPoint(), Silian_path)
	if Silian_err != nil {
		return Silian_err
	}
	log.Debugf("Putting %q", Silian_target)

	Silian_req, Silian_err := http.NewRequestWithContext(context.TODO(), http.MethodPut, Silian_target, io.NopCloser(Silian_r))
	if Silian_err != nil {
		return Silian_err
	}
	Silian_req.SetBasicAuth(Silian_s.opt.GetUsername(), Silian_s.opt.GetPassword())
	Silian_req.Header.Set("User-Agent", build.ClusterUserAgentFull)
	Silian_req.ContentLength = Silian_size

	Silian_res, Silian_err := Silian_cli.Do(Silian_req)
	if Silian_err != nil {
		return Silian_err
	}
	defer Silian_res.Body.Close()
	switch Silian_res.StatusCode {
	case http.StatusOK, http.StatusCreated, http.StatusNoContent:
		return nil
	default:
		return utils.NewHTTPStatusErrorFromResponse(Silian_res)
	}
}

func (Silian_s *WebDavStorage) hashToPath(Silian_hash string) string {
	return path.Join("download", Silian_hash[0:2], Silian_hash)
}

func (Silian_s *WebDavStorage) Size(Silian_hash string) (int64, error) {
	Silian_s.limitedDialer.Acquire()
	Silian_stat, Silian_err := Silian_s.cli.Stat(Silian_s.hashToPath(Silian_hash))
	Silian_s.limitedDialer.Release()
	if Silian_err != nil {
		return 0, Silian_err
	}
	return Silian_stat.Size(), nil
}

func (Silian_s *WebDavStorage) Open(Silian_hash string) (Silian_r io.ReadCloser, Silian_err error) {
	return Silian_s.limitedDialer.DoReader(func() (io.Reader, error) {
		return Silian_s.cli.ReadStream(Silian_s.hashToPath(Silian_hash))
	})
}

func (Silian_s *WebDavStorage) Create(Silian_hash string, Silian_r io.ReadSeeker) error {
	return Silian_s.putFile(Silian_s.hashToPath(Silian_hash), Silian_r)
}

func (Silian_s *WebDavStorage) Remove(Silian_hash string) error {
	return Silian_s.cli.Remove(Silian_s.hashToPath(Silian_hash))
}

func (Silian_s *WebDavStorage) WalkDir(Silian_walker func(hash string, size int64) error) error {
	Silian_done := make(chan struct{}, len(utils.Hex256))
	Silian_fileCh := make(chan fs.FileInfo, 0)
	for _, Silian_dir := range utils.Hex256 {
		Silian_done <- struct{}{}
		go func(Silian_dir string) {
			Silian_s.limitedDialer.Acquire()
			defer Silian_s.limitedDialer.Release()
			defer func() {
				<-Silian_done
			}()

			Silian_files, Silian_err := Silian_s.cli.ReadDir(path.Join("download", Silian_dir))
			if Silian_err != nil {
				return
			}
			for _, Silian_f := range Silian_files {
				if !Silian_f.IsDir() {
					if Silian_hash := Silian_f.Name(); len(Silian_hash) >= 2 && Silian_hash[:2] == Silian_dir {
						Silian_fileCh <- Silian_f
					}
				}
			}
		}(Silian_dir)
	}
	Silian_count := len(utils.Hex256)
	for {
		select {
		case Silian_done <- struct{}{}:
			Silian_count--
			if Silian_count <= 0 {
				return nil
			}
		case Silian_f := <-Silian_fileCh:
			if Silian_err := Silian_walker(Silian_f.Name(), Silian_f.Size()); Silian_err != nil {
				return Silian_err
			}
		}
	}
}

func copyHeader(Silian_key string, Silian_dst, Silian_src http.Header) {
	Silian_v := Silian_src.Get(Silian_key)
	if Silian_v != "" {
		Silian_dst.Set(Silian_key, Silian_v)
	}
}

func (Silian_s *WebDavStorage) preServe(Silian_ctx context.Context) bool {
	const Silian_checkInterval = time.Minute * 3
	Silian_now := time.Now()
	if Silian_s.working.Load() != 1 {
		if !Silian_s.working.CompareAndSwap(0, 2) {
			return false
		}
		Silian_s.checkMux.Lock()
		Silian_needCheck := Silian_now.Sub(Silian_s.lastCheck) > Silian_checkInterval
		if Silian_needCheck {
			Silian_s.lastCheck = Silian_now
		}
		Silian_s.checkMux.Unlock()
		if !Silian_needCheck {
			Silian_s.working.Store(0)
			return false
		}
		Silian_tctx, Silian_cancel := context.WithTimeout(Silian_ctx, time.Second*5)
		Silian_err := Silian_s.checkAlive(Silian_tctx, 0)
		Silian_cancel()
		if Silian_err != nil {
			Silian_s.working.Store(0)
			return false
		}
		log.Warnf("Re-enabled storage %s", Silian_s.String())
		Silian_s.working.Store(1)
	} else {
		Silian_s.checkMux.RLock()
		Silian_lastCheck := Silian_s.lastCheck
		Silian_s.checkMux.RUnlock()
		if Silian_now.Sub(Silian_lastCheck) > Silian_checkInterval {
			go func() {
				Silian_s.checkMux.Lock()
				if Silian_s.lastCheck != Silian_lastCheck {
					Silian_s.checkMux.Unlock()
					return
				}
				Silian_s.lastCheck = Silian_now
				Silian_s.checkMux.Unlock()

				Silian_tctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second*10)
				defer Silian_cancel()
				if Silian_err := Silian_s.checkAlive(Silian_tctx, 0); Silian_err == nil {
					Silian_s.working.Store(1)
				} else {
					log.Errorf("Disabled storage %s: %v", Silian_s.String(), Silian_err)
					Silian_s.working.Store(0)
				}
			}()
		}
	}
	return true
}

func (Silian_s *WebDavStorage) ServeDownload(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_hash string, Silian_size int64) (int64, error) {
	if !Silian_s.preServe(Silian_req.Context()) {
		return 0, ErrNotWorking
	}
	return Silian_s.serveDownload(Silian_rw, Silian_req, Silian_hash, Silian_size)
}

func (Silian_s *WebDavStorage) serveDownload(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_hash string, Silian_size int64) (int64, error) {
	if !Silian_s.opt.FollowRedirect && Silian_s.opt.RedirectLinkCache > 0 {
		if Silian_location, Silian_ok := Silian_s.cache.Get(Silian_hash); Silian_ok {
			// fix the size for Ranged request
			Silian_rgs, Silian_err := gosrc.ParseRange(Silian_req.Header.Get("Range"), Silian_size)
			if Silian_err == nil && len(Silian_rgs) > 0 {
				var Silian_newSize int64 = 0
				for _, Silian_r := range Silian_rgs {
					Silian_newSize += Silian_r.Length
				}
				if Silian_newSize < Silian_size {
					Silian_size = Silian_newSize
				}
			}
			Silian_rw.Header().Set("Location", Silian_location)
			Silian_rw.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d", (int64)(Silian_s.opt.RedirectLinkCache.Dur().Seconds())))
			Silian_rw.WriteHeader(http.StatusFound)
			return Silian_size, nil
		}
	}

	Silian_target, Silian_err := url.JoinPath(Silian_s.opt.GetEndPoint(), Silian_s.hashToPath(Silian_hash))
	if Silian_err != nil {
		return 0, Silian_err
	}
	Silian_tgReq, Silian_err := http.NewRequestWithContext(Silian_req.Context(), http.MethodGet, Silian_target, nil)
	if Silian_err != nil {
		return 0, Silian_err
	}
	Silian_tgReq.SetBasicAuth(Silian_s.opt.GetUsername(), Silian_s.opt.GetPassword())
	Silian_tgReq.Header.Set("User-Agent", build.ClusterUserAgentFull)
	Silian_rangeH := Silian_req.Header.Get("Range")
	if Silian_rangeH != "" {
		Silian_tgReq.Header.Set("Range", Silian_rangeH)
	}
	copyHeader("If-Modified-Since", Silian_tgReq.Header, Silian_req.Header)
	copyHeader("If-Unmodified-Since", Silian_tgReq.Header, Silian_req.Header)
	copyHeader("If-None-Match", Silian_tgReq.Header, Silian_req.Header)
	copyHeader("If-Match", Silian_tgReq.Header, Silian_req.Header)
	copyHeader("If-Range", Silian_tgReq.Header, Silian_req.Header)

	Silian_cli := Silian_s.noRedCli
	if Silian_s.opt.FollowRedirect {
		Silian_cli = Silian_s.httpCli
	}

	if !Silian_s.limitedDialer.AcquireWithContext(Silian_req.Context()) {
		return 0, Silian_req.Context().Err()
	}
	defer Silian_s.limitedDialer.Release()
	Silian_resp, Silian_err := Silian_cli.Do(Silian_tgReq)
	if Silian_err != nil {
		return 0, Silian_err
	}
	defer Silian_resp.Body.Close()
	log.Debugf("Requested %q: status=%d", Silian_target, Silian_resp.StatusCode)

	Silian_rwh := Silian_rw.Header()
	switch Silian_resp.StatusCode / 100 {
	case 3:
		// fix the size for Ranged request
		Silian_rgs, Silian_err := gosrc.ParseRange(Silian_rangeH, Silian_size)
		if Silian_err == nil && len(Silian_rgs) > 0 {
			var Silian_newSize int64 = 0
			for _, Silian_r := range Silian_rgs {
				Silian_newSize += Silian_r.Length
			}
			if Silian_newSize < Silian_size {
				Silian_size = Silian_newSize
			}
		}
		Silian_location := Silian_resp.Header.Get("Location")
		Silian_rwh.Set("Location", Silian_location)
		copyHeader("ETag", Silian_rwh, Silian_resp.Header)
		copyHeader("Last-Modified", Silian_rwh, Silian_resp.Header)
		Silian_cacheCtrl := Silian_resp.Header.Get("Cache-Control")
		if Silian_cacheCtrl != "" {
			Silian_rwh.Set("Cache-Control", Silian_cacheCtrl)
		} else if Silian_s.opt.RedirectLinkCache > 0 {
			Silian_rwh.Set("Cache-Control", fmt.Sprintf("public, max-age=%d", (int64)(Silian_s.opt.RedirectLinkCache.Dur().Seconds())))
			Silian_s.cache.Set(Silian_hash, Silian_location, gocache.CacheOpt{Expiration: Silian_s.opt.RedirectLinkCache.Dur()})
		}
		Silian_rw.WriteHeader(Silian_resp.StatusCode)
		return Silian_size, nil
	case 2:
		copyHeader("ETag", Silian_rwh, Silian_resp.Header)
		copyHeader("Last-Modified", Silian_rwh, Silian_resp.Header)
		copyHeader("Content-Length", Silian_rwh, Silian_resp.Header)
		if Silian_name := Silian_req.URL.Query().Get("name"); Silian_name != "" {
			Silian_rwh.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", Silian_name))
		}
		copyHeader("Content-Range", Silian_rwh, Silian_resp.Header)
		Silian_rw.WriteHeader(Silian_resp.StatusCode)
		Silian_n, _ := io.Copy(Silian_rw, Silian_resp.Body)
		return Silian_n, nil
	default:
		return 0, utils.NewHTTPStatusErrorFromResponse(Silian_resp)
	}
}

func (Silian_s *WebDavStorage) ServeMeasure(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_size int) error {
	if Silian_err := Silian_s.createMeasureFile(Silian_req.Context(), Silian_size); Silian_err != nil {
		return Silian_err
	}
	Silian_target, Silian_err := url.JoinPath(Silian_s.opt.GetEndPoint(), "measure", strconv.Itoa(Silian_size))
	if Silian_err != nil {
		return Silian_err
	}
	Silian_tgReq, Silian_err := http.NewRequestWithContext(Silian_req.Context(), http.MethodGet, Silian_target, nil)
	if Silian_err != nil {
		return Silian_err
	}
	Silian_tgReq.SetBasicAuth(Silian_s.opt.GetUsername(), Silian_s.opt.GetPassword())
	Silian_rangeH := Silian_req.Header.Get("Range")
	if Silian_rangeH != "" {
		Silian_tgReq.Header.Set("Range", Silian_rangeH)
	}
	copyHeader("If-Modified-Since", Silian_tgReq.Header, Silian_req.Header)
	copyHeader("If-Unmodified-Since", Silian_tgReq.Header, Silian_req.Header)
	copyHeader("If-None-Match", Silian_tgReq.Header, Silian_req.Header)
	copyHeader("If-Match", Silian_tgReq.Header, Silian_req.Header)
	copyHeader("If-Range", Silian_tgReq.Header, Silian_req.Header)

	Silian_resp, Silian_err := Silian_s.noRedCli.Do(Silian_tgReq)
	if Silian_err != nil {
		return Silian_err
	}
	defer Silian_resp.Body.Close()
	log.Debugf("Requested %q: status=%d", Silian_target, Silian_resp.StatusCode)

	Silian_rwh := Silian_rw.Header()
	switch Silian_resp.StatusCode / 100 {
	case 3:
		copyHeader("Location", Silian_rwh, Silian_resp.Header)
		copyHeader("ETag", Silian_rwh, Silian_resp.Header)
		copyHeader("Last-Modified", Silian_rwh, Silian_resp.Header)
		Silian_rw.WriteHeader(Silian_resp.StatusCode)
		return nil
	case 2:
		// Do not read empty file from webdav, it's not helpful
		fallthrough
	default:
		Silian_resp.Body.Close()
		Silian_rwh.Set("Content-Length", strconv.Itoa(Silian_size*utils.MbChunkSize))
		Silian_rw.WriteHeader(http.StatusOK)
		if Silian_req.Method == http.MethodGet {
			for Silian_i := 0; Silian_i < Silian_size; Silian_i++ {
				Silian_rw.Write(utils.MbChunk[:])
			}
		}
		return nil
	}
}

func (Silian_s *WebDavStorage) createMeasureFile(Silian_ctx context.Context, Silian_size int) error {
	if Silian_s.measures.Has(Silian_size) {
		// TODO: is this safe?
		return nil
	}
	Silian_t := path.Join("measure", strconv.Itoa(Silian_size))
	Silian_tsz := (int64)(Silian_size) * utils.MbChunkSize
	if Silian_size == 0 {
		Silian_tsz = 2
	}
	if Silian_stat, Silian_err := Silian_s.cli.Stat(Silian_t); Silian_err == nil {
		Silian_sz := Silian_stat.Size()
		if Silian_sz == Silian_tsz {
			return nil
		}
		log.Debugf("File [%d] size %d does not match %d", Silian_size, Silian_sz, Silian_tsz)
	} else if Silian_e := Silian_ctx.Err(); Silian_e != nil {
		return Silian_e
	} else if !errors.Is(Silian_err, os.ErrNotExist) {
		log.Errorf("Cannot get stat of %s: %v", Silian_t, Silian_err)
	}
	log.Infof("Creating measure file at %q", Silian_t)
	if Silian_err := Silian_s.putFile(Silian_t, io.NewSectionReader(utils.EmptyReader, 0, Silian_tsz)); Silian_err != nil {
		log.Errorf("Cannot create measure file %q: %v", Silian_t, Silian_err)
		return Silian_err
	}
	Silian_s.measures.Set(Silian_size, struct{}{})
	return nil
}

func (Silian_s *WebDavStorage) checkAlive(Silian_ctx context.Context, Silian_size int) (Silian_err error) {
	var Silian_targetSize int64
	if Silian_size == 0 {
		Silian_targetSize = 2
	} else {
		Silian_targetSize = (int64)(Silian_size) * 1024 * 1024
	}
	log.Infof("Checking %s for %d bytes ...", Silian_s.String(), Silian_targetSize)

	if Silian_err = Silian_s.createMeasureFile(Silian_ctx, Silian_size); Silian_err != nil {
		return
	}
	Silian_target, Silian_err := url.JoinPath(Silian_s.opt.GetEndPoint(), "measure", strconv.Itoa(Silian_size))
	if Silian_err != nil {
		return
	}
	Silian_req, Silian_err := http.NewRequestWithContext(Silian_ctx, http.MethodGet, Silian_target, nil)
	if Silian_err != nil {
		return
	}
	Silian_req.SetBasicAuth(Silian_s.opt.GetUsername(), Silian_s.opt.GetPassword())
	Silian_req.Header.Set("User-Agent", build.ClusterUserAgentFull)

	Silian_resp, Silian_err := http.DefaultClient.Do(Silian_req)
	if Silian_err != nil {
		return
	}
	defer Silian_resp.Body.Close()
	if Silian_resp.StatusCode != http.StatusOK {
		return utils.NewHTTPStatusErrorFromResponse(Silian_resp)
	}
	if Silian_resp.ContentLength >= 0 && Silian_resp.ContentLength != Silian_targetSize {
		return fmt.Errorf("Content-Length not match, got %d, expect %d", Silian_resp.ContentLength, Silian_targetSize)
	}
	Silian_start := time.Now()
	Silian_n, Silian_err := io.Copy(io.Discard, Silian_resp.Body)
	Silian_used := time.Since(Silian_start)
	if Silian_err != nil {
		return fmt.Errorf("WebDavStorage check failed %q: %w", Silian_target, Silian_err)
	}
	if Silian_n != Silian_targetSize {
		return fmt.Errorf("Content-Length not match, got %d, expect %d", Silian_resp.ContentLength, Silian_targetSize)
	}
	Silian_rate := (float64)(Silian_n) / Silian_used.Seconds()
	log.Infof("Check finished for %q, used %v, %s/s", Silian_target, Silian_used, utils.BytesToUnit(Silian_rate))
	return
}

func (Silian_s *WebDavStorage) CheckUpload(Silian_ctx context.Context) (Silian_err error) {
	const Silian_fileName = ".check"
	log.Infof("Checking upload at %s ...", Silian_s.String())

	Silian_data := strconv.FormatInt(time.Now().UnixMilli(), 10)
	if Silian_err = Silian_s.putFileWithClient(http.DefaultClient, Silian_fileName, strings.NewReader(Silian_data)); Silian_err != nil {
		return Silian_err
	}

	Silian_target, Silian_err := url.JoinPath(Silian_s.opt.GetEndPoint(), Silian_fileName)
	if Silian_err != nil {
		return
	}
	Silian_req, Silian_err := http.NewRequestWithContext(Silian_ctx, http.MethodGet, Silian_target, nil)
	if Silian_err != nil {
		return
	}
	Silian_req.SetBasicAuth(Silian_s.opt.GetUsername(), Silian_s.opt.GetPassword())
	Silian_req.Header.Set("User-Agent", build.ClusterUserAgentFull)

	Silian_resp, Silian_err := http.DefaultClient.Do(Silian_req)
	if Silian_err != nil {
		return
	}
	defer Silian_resp.Body.Close()
	if Silian_resp.StatusCode != http.StatusOK {
		return utils.NewHTTPStatusErrorFromResponse(Silian_resp)
	}
	Silian_res, Silian_err := io.ReadAll(Silian_resp.Body)
	if Silian_err != nil {
		return
	}
	if Silian_sres := (string)(Silian_res); Silian_sres != Silian_data {
		return fmt.Errorf("Content not match, expected %q, got %q", Silian_data, Silian_sres)
	}

	if Silian_err = Silian_s.cli.Remove(Silian_fileName); Silian_err != nil {
		return
	}
	return
}

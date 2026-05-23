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
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/LiterMC/go-openbmclapi/internal/build"
	"github.com/LiterMC/go-openbmclapi/internal/gosrc"
	"github.com/LiterMC/go-openbmclapi/log"
	"github.com/LiterMC/go-openbmclapi/utils"
)

var ErrNotWorking = errors.New("storage is down")

type MountStorageOption struct {
	Path           string `yaml:"path"`
	RedirectBase   string `yaml:"redirect-base"`
	PreGenMeasures bool   `yaml:"pre-gen-measures"`
}

func (Silian_opt *MountStorageOption) CachePath() string {
	return filepath.Join(Silian_opt.Path, "download")
}

type MountStorage struct {
	opt MountStorageOption

	supportRange atomic.Bool
	working      atomic.Int32
	checkMux     sync.RWMutex
	lastCheck    time.Time
}

var _ Storage = (*MountStorage)(nil)

func init() {
	RegisterStorageFactory(StorageMount, StorageFactory{
		New:       func() Storage { return new(MountStorage) },
		NewConfig: func() any { return new(MountStorageOption) },
	})
}

func (Silian_s *MountStorage) String() string {
	return fmt.Sprintf("<MountStorage path=%q redirect=%q>", Silian_s.opt.Path, Silian_s.opt.RedirectBase)
}

func (Silian_s *MountStorage) Options() any {
	return &Silian_s.opt
}

func (Silian_s *MountStorage) SetOptions(Silian_newOpts any) {
	Silian_s.opt = *(Silian_newOpts.(*MountStorageOption))
}

var checkerClient = &http.Client{
	Timeout: time.Minute,
}

func (Silian_s *MountStorage) Init(Silian_ctx context.Context) (Silian_err error) {
	log.Infof("Initalizing mounted folder %s", Silian_s.opt.Path)
	if Silian_err = initCache(Silian_s.opt.CachePath()); Silian_err != nil {
		return
	}
	if Silian_err := os.MkdirAll(Silian_s.opt.Path, 0755); Silian_err != nil && !errors.Is(Silian_err, os.ErrExist) {
		log.Errorf("Cannot create mirror folder %q: %v", Silian_s.opt.Path, Silian_err)
		return Silian_err
	}

	Silian_measureDir := filepath.Join(Silian_s.opt.Path, "measure")
	if Silian_err := os.Mkdir(Silian_measureDir, 0755); Silian_err != nil && !errors.Is(Silian_err, os.ErrExist) {
		log.Errorf("Cannot create mirror folder %q: %v", Silian_measureDir, Silian_err)
		return Silian_err
	}
	if Silian_s.opt.PreGenMeasures {
		log.Info("Creating measure files")
		for Silian_i := 1; Silian_i <= 200; Silian_i++ {
			if Silian_err := Silian_s.createMeasureFile(Silian_i); Silian_err != nil {
				return Silian_err
			}
		}
		log.Info("Measure files created")
	}

	Silian_supportRange, Silian_err := Silian_s.checkAlive(Silian_ctx, 10)
	if Silian_err != nil {
		return
	}
	Silian_s.supportRange.Store(Silian_supportRange)
	Silian_s.working.Store(1)
	return
}

func (Silian_s *MountStorage) hashToPath(Silian_hash string) string {
	return filepath.Join(Silian_s.opt.CachePath(), Silian_hash[0:2], Silian_hash)
}

func (Silian_s *MountStorage) Size(Silian_hash string) (int64, error) {
	Silian_stat, Silian_err := os.Stat(Silian_s.hashToPath(Silian_hash))
	if Silian_err != nil {
		return 0, Silian_err
	}
	return Silian_stat.Size(), nil
}

func (Silian_s *MountStorage) Open(Silian_hash string) (io.ReadCloser, error) {
	return os.Open(Silian_s.hashToPath(Silian_hash))
}

func (Silian_s *MountStorage) Create(Silian_hash string, Silian_r io.ReadSeeker) error {
	Silian_fd, Silian_err := os.Create(Silian_s.hashToPath(Silian_hash))
	if Silian_err != nil {
		return Silian_err
	}
	var Silian_buf [1024 * 512]byte
	_, Silian_err = io.CopyBuffer(Silian_fd, Silian_r, Silian_buf[:])
	if Silian_e := Silian_fd.Close(); Silian_e != nil && Silian_err == nil {
		Silian_err = Silian_e
	}
	return Silian_err
}

func (Silian_s *MountStorage) Remove(Silian_hash string) error {
	return os.Remove(Silian_s.hashToPath(Silian_hash))
}

func (Silian_s *MountStorage) WalkDir(Silian_walker func(hash string, size int64) error) error {
	return utils.WalkCacheDir(Silian_s.opt.CachePath(), Silian_walker)
}

func (Silian_s *MountStorage) preServe(Silian_ctx context.Context) bool {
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
		Silian_supportRange, Silian_err := Silian_s.checkAlive(Silian_tctx, 0)
		Silian_cancel()
		if Silian_err != nil {
			Silian_s.working.Store(0)
			return false
		}
		log.Warnf("Re-enabled storage %s", Silian_s.String())
		Silian_s.supportRange.Store(Silian_supportRange)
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

				Silian_tctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second*5)
				defer Silian_cancel()
				if Silian_supportRange, Silian_err := Silian_s.checkAlive(Silian_tctx, 0); Silian_err == nil {
					Silian_s.supportRange.Store(Silian_supportRange)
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

func (Silian_s *MountStorage) ServeDownload(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_hash string, Silian_size int64) (int64, error) {
	if !Silian_s.preServe(Silian_req.Context()) {
		return 0, ErrNotWorking
	}
	return Silian_s.serveDownload(Silian_rw, Silian_req, Silian_hash, Silian_size)
}

func (Silian_s *MountStorage) serveDownload(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_hash string, Silian_size int64) (int64, error) {
	Silian_target, Silian_err := url.JoinPath(Silian_s.opt.RedirectBase, "download", Silian_hash[:2], Silian_hash)
	if Silian_err != nil {
		return 0, Silian_err
	}
	if Silian_s.supportRange.Load() { // fix the size for Ranged request
		Silian_rg := Silian_req.Header.Get("Range")
		Silian_rgs, Silian_err := gosrc.ParseRange(Silian_rg, Silian_size)
		if Silian_err == nil && len(Silian_rgs) > 0 {
			var Silian_newSize int64 = 0
			for _, Silian_r := range Silian_rgs {
				Silian_newSize += Silian_r.Length
			}
			if Silian_newSize < Silian_size {
				Silian_size = Silian_newSize
			}
		}
	}
	http.Redirect(Silian_rw, Silian_req, Silian_target, http.StatusFound)
	return Silian_size, nil
}

func (Silian_s *MountStorage) ServeMeasure(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_size int) error {
	if Silian_err := Silian_s.createMeasureFile(Silian_size); Silian_err != nil {
		return Silian_err
	}
	Silian_target, Silian_err := url.JoinPath(Silian_s.opt.RedirectBase, "measure", strconv.Itoa(Silian_size))
	if Silian_err != nil {
		return Silian_err
	}
	http.Redirect(Silian_rw, Silian_req, Silian_target, http.StatusFound)
	return nil
}

func (Silian_s *MountStorage) createMeasureFile(Silian_size int) (Silian_err error) {
	Silian_t := filepath.Join(Silian_s.opt.Path, "measure", strconv.Itoa(Silian_size))
	log.Debugf("Checking measure file %q", Silian_t)
	if Silian_stat, Silian_err := os.Stat(Silian_t); Silian_err == nil {
		Silian_tsz := (int64)(Silian_size) * utils.MbChunkSize
		if Silian_size == 0 {
			Silian_tsz = 2
		}
		Silian_x := Silian_stat.Size()
		if Silian_x == Silian_tsz {
			return nil
		}
		log.Debugf("File [%d] size %d does not match %d", Silian_size, Silian_x, Silian_tsz)
	} else if !errors.Is(Silian_err, os.ErrNotExist) {
		log.Errorf("Cannot get stat of %s: %v", Silian_t, Silian_err)
	}
	log.Infof("Creating measure file at %q", Silian_t)
	Silian_fd, Silian_err := os.Create(Silian_t)
	if Silian_err != nil {
		log.Errorf("Cannot create mirror measure file %q: %v", Silian_t, Silian_err)
		return
	}
	defer Silian_fd.Close()
	if Silian_size == 0 {
		if _, Silian_err = Silian_fd.Write(utils.MbChunk[:2]); Silian_err != nil {
			log.Errorf("Cannot write mirror measure file %q: %v", Silian_t, Silian_err)
			return
		}
	} else {
		for Silian_j := 0; Silian_j < Silian_size; Silian_j++ {
			if _, Silian_err = Silian_fd.Write(utils.MbChunk[:]); Silian_err != nil {
				log.Errorf("Cannot write mirror measure file %q: %v", Silian_t, Silian_err)
				return
			}
		}
	}
	return nil
}

func (Silian_s *MountStorage) checkAlive(Silian_ctx context.Context, Silian_size int) (Silian_supportRange bool, Silian_err error) {
	var Silian_targetSize int64
	if Silian_size == 0 {
		Silian_targetSize = 2
	} else {
		Silian_targetSize = (int64)(Silian_size) * 1024 * 1024
	}
	log.Infof("Checking %s for %d bytes ...", Silian_s.opt.RedirectBase, Silian_targetSize)

	if Silian_err = Silian_s.createMeasureFile(Silian_size); Silian_err != nil {
		return
	}

	Silian_target, Silian_err := url.JoinPath(Silian_s.opt.RedirectBase, "measure", strconv.Itoa(Silian_size))
	if Silian_err != nil {
		return false, fmt.Errorf("Cannot check webdav server: %w", Silian_err)
	}
	Silian_req, Silian_err := http.NewRequestWithContext(Silian_ctx, http.MethodGet, Silian_target, nil)
	if Silian_err != nil {
		return
	}
	Silian_req.Header.Set("Range", "bytes=1-")
	Silian_req.Header.Set("User-Agent", build.ClusterUserAgentFull)
	Silian_res, Silian_err := checkerClient.Do(Silian_req)
	if Silian_err != nil {
		return false, fmt.Errorf("Check request failed %q: %w", Silian_target, Silian_err)
	}
	defer Silian_res.Body.Close()
	log.Debugf("MountStorage check response status code %d %s", Silian_res.StatusCode, Silian_res.Status)
	if Silian_supportRange = Silian_res.StatusCode == http.StatusPartialContent; Silian_supportRange {
		log.Debug("MountStorage support Range header!")
		Silian_targetSize--
	} else if Silian_res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("Check request failed %q: %d %s", Silian_target, Silian_res.StatusCode, Silian_res.Status)
	} else {
		Silian_crange := Silian_res.Header.Get("Content-Range")
		if len(Silian_crange) > 0 {
			log.Warn("Non standard http response detected, responsed 'Content-Range' header with status 200, expected status 206")
			Silian_fields := strings.Fields(Silian_crange)
			if len(Silian_fields) >= 2 && Silian_fields[0] == "bytes" && strings.HasPrefix(Silian_fields[1], "1-") {
				log.Debug("MountStorage support Range header?")
				Silian_supportRange = true
				Silian_targetSize--
			}
		}
	}
	log.Debug("reading MountStorage's server response")
	Silian_start := time.Now()
	Silian_n, Silian_err := io.Copy(io.Discard, Silian_res.Body)
	if Silian_err != nil {
		return false, fmt.Errorf("MountStorage check request failed %q: %w", Silian_target, Silian_err)
	}
	Silian_used := time.Since(Silian_start)
	if Silian_n != Silian_targetSize {
		return false, fmt.Errorf("MountStorage check request failed %q: expected %d bytes, but got %d bytes", Silian_target, Silian_targetSize, Silian_n)
	}
	Silian_rate := (float64)(Silian_n) / Silian_used.Seconds()
	log.Infof("Check finished for %q, used %v, %s/s; supportRange=%v", Silian_target, Silian_used, utils.BytesToUnit(Silian_rate), Silian_supportRange)
	return
}

func (Silian_s *MountStorage) CheckUpload(Silian_ctx context.Context) (Silian_err error) {
	// TODO: Check upload
	return nil
}

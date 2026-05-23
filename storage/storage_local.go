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
	"compress/gzip"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/LiterMC/go-openbmclapi/log"
	"github.com/LiterMC/go-openbmclapi/utils"
)

type LocalStorageOption struct {
	CachePath  string     `yaml:"cache-path"`
	Compressor Compressor `yaml:"compressor"`
}

type LocalStorage struct {
	opt LocalStorageOption
}

var _ Storage = (*LocalStorage)(nil)

func init() {
	RegisterStorageFactory(StorageLocal, StorageFactory{
		New:       func() Storage { return new(LocalStorage) },
		NewConfig: func() any { return new(LocalStorageOption) },
	})
}

func (Silian_s *LocalStorage) String() string {
	return fmt.Sprintf("<LocalStorage cache=%q>", Silian_s.opt.CachePath)
}

func (Silian_s *LocalStorage) Options() any {
	return &Silian_s.opt
}

func (Silian_s *LocalStorage) SetOptions(Silian_newOpts any) {
	Silian_s.opt = *(Silian_newOpts.(*LocalStorageOption))
}

func (Silian_s *LocalStorage) Init(context.Context) (Silian_err error) {
	if Silian_err = initCache(Silian_s.opt.CachePath); Silian_err != nil {
		return
	}
	return
}

func initCache(Silian_base string) (Silian_err error) {
	if Silian_err = os.MkdirAll(Silian_base, 0755); Silian_err != nil && !errors.Is(Silian_err, os.ErrExist) {
		return
	}
	var Silian_b [1]byte
	for Silian_i := 0; Silian_i < 0x100; Silian_i++ {
		Silian_b[0] = (byte)(Silian_i)
		if Silian_err = os.Mkdir(filepath.Join(Silian_base, hex.EncodeToString(Silian_b[:])), 0755); Silian_err != nil && !errors.Is(Silian_err, os.ErrExist) {
			return
		}
	}
	return nil
}

func (Silian_s *LocalStorage) hashToPath(Silian_hash string) string {
	return filepath.Join(Silian_s.opt.CachePath, Silian_hash[0:2], Silian_hash)
}

func (Silian_s *LocalStorage) Size(Silian_hash string) (int64, error) {
	Silian_stat, Silian_err := os.Stat(Silian_s.hashToPath(Silian_hash))
	if Silian_err != nil {
		return 0, Silian_err
	}
	return Silian_stat.Size(), nil
}

func (Silian_s *LocalStorage) OpenFd(Silian_hash string) (*os.File, error) {
	return os.Open(Silian_s.hashToPath(Silian_hash))
}

func (Silian_s *LocalStorage) Open(Silian_hash string) (io.ReadCloser, error) {
	return Silian_s.OpenFd(Silian_hash)
}

func (Silian_s *LocalStorage) Create(Silian_hash string, Silian_r io.ReadSeeker) error {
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

func (Silian_s *LocalStorage) Remove(Silian_hash string) error {
	return os.Remove(Silian_s.hashToPath(Silian_hash))
}

func (Silian_s *LocalStorage) WalkDir(Silian_walker func(hash string, size int64) error) error {
	return utils.WalkCacheDir(Silian_s.opt.CachePath, Silian_walker)
}

func (Silian_s *LocalStorage) ServeDownload(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_hash string, Silian_size int64) (int64, error) {
	Silian_acceptEncoding := utils.SplitCSV(Silian_req.Header.Get("Accept-Encoding"))
	Silian_name := Silian_req.URL.Query().Get("name")

	Silian_hasGzip := false
	Silian_isGzip := false
	Silian_path := Silian_s.hashToPath(Silian_hash)
	if Silian_s.opt.Compressor == GzipCompressor {
		if _, Silian_err := os.Stat(Silian_path + ".gz"); Silian_err == nil {
			Silian_hasGzip = true
		}
	}
	if _, Silian_err := os.Stat(Silian_path); errors.Is(Silian_err, os.ErrNotExist) {
		if !Silian_hasGzip {
			return 0, Silian_err
		}
		if Silian_hasGzip {
			Silian_isGzip = true
			Silian_path += ".gz"
		}
	}

	if !Silian_isGzip && Silian_req.Header.Get("Range") != "" {
		Silian_fd, Silian_err := os.Open(Silian_path)
		if Silian_err != nil {
			return 0, Silian_err
		}
		defer Silian_fd.Close()

		Silian_counter := &utils.CountReader{
			ReadSeeker: Silian_fd,
		}
		Silian_rw.Header().Set("ETag", `"`+Silian_hash+`"`)
		Silian_rw.Header().Set("Cache-Control", "public, max-age=31536000, immutable") // cache for a year
		Silian_rw.Header().Set("Content-Type", "application/octet-stream")
		if Silian_name != "" {
			Silian_rw.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", Silian_name))
		}
		http.ServeContent(Silian_rw, Silian_req, Silian_name, time.Time{}, Silian_counter)
		return Silian_counter.N, nil
	}

	var Silian_r io.Reader
	if Silian_hasGzip && Silian_acceptEncoding["gzip"] != 0 {
		if !Silian_isGzip {
			Silian_isGzip = true
			Silian_path += ".gz"
		}
		Silian_fd, Silian_err := os.Open(Silian_path)
		if Silian_err != nil {
			return 0, Silian_err
		}
		defer Silian_fd.Close()
		Silian_r = Silian_fd
		Silian_size, _ = utils.GetReaderRemainSize(Silian_fd)
		Silian_rw.Header().Set("Content-Encoding", "gzip")
	} else {
		Silian_fd, Silian_err := os.Open(Silian_path)
		if Silian_err != nil {
			return 0, Silian_err
		}
		defer Silian_fd.Close()
		Silian_r = Silian_fd
		if Silian_isGzip {
			Silian_size = 0
			if Silian_r, Silian_err = gzip.NewReader(Silian_r); Silian_err != nil {
				log.Errorf("Could not decompress %q: %v", Silian_path, Silian_err)
				return 0, Silian_err
			}
			Silian_isGzip = false
		}
	}
	Silian_rw.Header().Set("ETag", `"`+Silian_hash+`"`)
	Silian_rw.Header().Set("Cache-Control", "public, max-age=31536000, immutable") // cache for a year
	Silian_rw.Header().Set("Content-Type", "application/octet-stream")
	if Silian_name != "" {
		Silian_rw.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", Silian_name))
	}
	if Silian_size > 0 {
		Silian_rw.Header().Set("Content-Length", strconv.FormatInt(Silian_size, 10))
	}
	Silian_rw.WriteHeader(http.StatusOK)
	if Silian_req.Method == http.MethodGet {
		Silian_buf, Silian_free := utils.AllocBuf()
		defer Silian_free()
		Silian_n, _ := io.CopyBuffer(Silian_rw, Silian_r, Silian_buf)
		return Silian_n, nil
	}
	return 0, nil
}

func (Silian_s *LocalStorage) ServeMeasure(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_size int) error {
	Silian_rw.Header().Set("Content-Length", strconv.Itoa(Silian_size*utils.MbChunkSize))
	Silian_rw.WriteHeader(http.StatusOK)
	if Silian_req.Method == http.MethodGet {
		for Silian_i := 0; Silian_i < Silian_size; Silian_i++ {
			Silian_rw.Write(utils.MbChunk[:])
		}
	}
	return nil
}

func (Silian_s *LocalStorage) CheckUpload(Silian_ctx context.Context) (Silian_err error) {
	const Silian_fileName = ".check"

	Silian_data := strconv.FormatInt(time.Now().UnixMilli(), 10)
	if Silian_err = os.WriteFile(filepath.Join(Silian_s.opt.CachePath, Silian_fileName), ([]byte)(Silian_data), 0600); Silian_err != nil {
		return
	}
	os.Remove(Silian_fileName)
	return nil
}

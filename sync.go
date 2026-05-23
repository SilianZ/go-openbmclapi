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

package main

import (
	"compress/gzip"
	"compress/zlib"
	"context"
	"crypto"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hamba/avro/v2"
	"github.com/klauspost/compress/zstd"
	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"

	"github.com/LiterMC/go-openbmclapi/internal/build"
	"github.com/LiterMC/go-openbmclapi/limited"
	"github.com/LiterMC/go-openbmclapi/log"
	"github.com/LiterMC/go-openbmclapi/storage"
	"github.com/LiterMC/go-openbmclapi/update"
	"github.com/LiterMC/go-openbmclapi/utils"
)

func (Silian_cr *Cluster) CloneFileset() map[string]int64 {
	Silian_cr.filesetMux.RLock()
	defer Silian_cr.filesetMux.RUnlock()
	Silian_fileset := make(map[string]int64, len(Silian_cr.fileset))
	for Silian_k, Silian_v := range Silian_cr.fileset {
		Silian_fileset[Silian_k] = Silian_v
	}
	return Silian_fileset
}

func (Silian_cr *Cluster) CachedFileSize(Silian_hash string) (Silian_size int64, Silian_ok bool) {
	Silian_cr.filesetMux.RLock()
	defer Silian_cr.filesetMux.RUnlock()
	if Silian_size, Silian_ok = Silian_cr.fileset[Silian_hash]; !Silian_ok {
		return
	}
	if Silian_size < 0 {
		Silian_size = -Silian_size
	}
	return
}

func (Silian_cr *Cluster) makeReq(Silian_ctx context.Context, Silian_method string, Silian_relpath string, Silian_query url.Values) (Silian_req *http.Request, Silian_err error) {
	return Silian_cr.makeReqWithBody(Silian_ctx, Silian_method, Silian_relpath, Silian_query, nil)
}

func (Silian_cr *Cluster) makeReqWithBody(
	Silian_ctx context.Context,
	Silian_method string, Silian_relpath string,
	Silian_query url.Values, Silian_body io.Reader,
) (Silian_req *http.Request, Silian_err error) {
	var Silian_u *url.URL
	if Silian_u, Silian_err = url.Parse(Silian_cr.prefix); Silian_err != nil {
		return
	}
	Silian_u.Path = path.Join(Silian_u.Path, Silian_relpath)
	if Silian_query != nil {
		Silian_u.RawQuery = Silian_query.Encode()
	}
	Silian_target := Silian_u.String()

	Silian_req, Silian_err = http.NewRequestWithContext(Silian_ctx, Silian_method, Silian_target, Silian_body)
	if Silian_err != nil {
		return
	}
	Silian_req.Header.Set("User-Agent", build.ClusterUserAgent)
	return
}

func (Silian_cr *Cluster) makeReqWithAuth(Silian_ctx context.Context, Silian_method string, Silian_relpath string, Silian_query url.Values) (Silian_req *http.Request, Silian_err error) {
	Silian_req, Silian_err = Silian_cr.makeReq(Silian_ctx, Silian_method, Silian_relpath, Silian_query)
	if Silian_err != nil {
		return
	}
	Silian_token, Silian_err := Silian_cr.GetAuthToken(Silian_ctx)
	if Silian_err != nil {
		return
	}
	Silian_req.Header.Set("Authorization", "Bearer "+Silian_token)
	return
}

type FileInfo struct {
	Path  string `json:"path" avro:"path"`
	Hash  string `json:"hash" avro:"hash"`
	Size  int64  `json:"size" avro:"size"`
	Mtime int64  `json:"mtime" avro:"mtime"`
}

// from <https://github.com/bangbang93/openbmclapi/blob/master/src/constants.ts>
var fileListSchema = avro.MustParse(`{
	"type": "array",
	"items": {
		"type": "record",
		"name": "fileinfo",
		"fields": [
			{"name": "path", "type": "string"},
			{"name": "hash", "type": "string"},
			{"name": "size", "type": "long"},
			{"name": "mtime", "type": "long"}
		]
	}
}`)

func (Silian_cr *Cluster) GetFileList(Silian_ctx context.Context, Silian_lastMod int64) (Silian_files []FileInfo, Silian_err error) {
	var Silian_query url.Values
	if Silian_lastMod > 0 {
		Silian_query = url.Values{
			"lastModified": {strconv.FormatInt(Silian_lastMod, 10)},
		}
	}
	Silian_req, Silian_err := Silian_cr.makeReqWithAuth(Silian_ctx, http.MethodGet, "/openbmclapi/files", Silian_query)
	if Silian_err != nil {
		return
	}
	Silian_res, Silian_err := Silian_cr.cachedCli.Do(Silian_req)
	if Silian_err != nil {
		return
	}
	defer Silian_res.Body.Close()
	switch Silian_res.StatusCode {
	case http.StatusOK:
		//
	case http.StatusNoContent, http.StatusNotModified:
		return
	default:
		Silian_err = utils.NewHTTPStatusErrorFromResponse(Silian_res)
		return
	}
	log.Debug("Parsing filelist body ...")
	Silian_zr, Silian_err := zstd.NewReader(Silian_res.Body)
	if Silian_err != nil {
		return
	}
	defer Silian_zr.Close()
	if Silian_err = avro.NewDecoderForSchema(fileListSchema, Silian_zr).Decode(&Silian_files); Silian_err != nil {
		return
	}
	log.Debugf("Filelist parsed, length = %d", len(Silian_files))
	return
}

type syncStats struct {
	slots  *limited.BufSlots
	noOpen bool

	totalSize          int64
	okCount, failCount atomic.Int32
	totalFiles         int

	pg       *mpb.Progress
	totalBar *mpb.Bar
	lastInc  atomic.Int64
}

func (Silian_cr *Cluster) SyncFiles(Silian_ctx context.Context, Silian_files []FileInfo, Silian_heavyCheck bool) bool {
	log.Infof(Tr("info.sync.prepare"), len(Silian_files))
	if !Silian_cr.issync.CompareAndSwap(false, true) {
		log.Warn("Another sync task is running!")
		return false
	}
	defer Silian_cr.issync.Store(false)

	sort.Slice(Silian_files, func(Silian_i, Silian_j int) bool { return Silian_files[Silian_i].Hash < Silian_files[Silian_j].Hash })
	if Silian_cr.syncFiles(Silian_ctx, Silian_files, Silian_heavyCheck) != nil {
		return false
	}

	Silian_cr.filesetMux.Lock()
	for _, Silian_f := range Silian_files {
		Silian_cr.fileset[Silian_f.Hash] = Silian_f.Size
	}
	Silian_cr.filesetMux.Unlock()

	return true
}

type fileInfoWithTargets struct {
	FileInfo
	tgMux   sync.Mutex
	targets []storage.Storage
}

func (Silian_cr *Cluster) checkFileFor(
	Silian_ctx context.Context,
	Silian_sto storage.Storage, Silian_files []FileInfo,
	Silian_heavy bool,
	Silian_missing *utils.SyncMap[string, *fileInfoWithTargets],
	Silian_pg *mpb.Progress,
) (Silian_err error) {
	var Silian_missingCount atomic.Int32
	Silian_addMissing := func(Silian_f FileInfo) {
		Silian_missingCount.Add(1)
		if Silian_info, Silian_has := Silian_missing.GetOrSet(Silian_f.Hash, func() *fileInfoWithTargets {
			return &fileInfoWithTargets{
				FileInfo: Silian_f,
				targets:  []storage.Storage{Silian_sto},
			}
		}); Silian_has {
			Silian_info.tgMux.Lock()
			Silian_info.targets = append(Silian_info.targets, Silian_sto)
			Silian_info.tgMux.Unlock()
		}
	}

	log.Infof(Tr("info.check.start"), Silian_sto.String(), Silian_heavy)

	var (
		Silian_checkingHashMux  sync.Mutex
		Silian_checkingHash     string
		Silian_lastCheckingHash string
		Silian_slots            *limited.BufSlots
	)

	if Silian_heavy {
		Silian_slots = limited.NewBufSlots(runtime.GOMAXPROCS(0) * 2)
	}

	Silian_bar := Silian_pg.AddBar(0,
		mpb.BarRemoveOnComplete(),
		mpb.PrependDecorators(
			decor.Name(Tr("hint.check.checking")),
			decor.Name(Silian_sto.String()),
			decor.OnCondition(
				decor.Any(func(decor.Statistics) string {
					Silian_c, Silian_l := Silian_slots.Cap(), Silian_slots.Len()
					return fmt.Sprintf(" (%d / %d)", Silian_c-Silian_l, Silian_c)
				}),
				Silian_heavy,
			),
		),
		mpb.AppendDecorators(
			decor.CountersNoUnit("%d / %d", decor.WCSyncSpaceR),
			decor.NewPercentage("%d", decor.WCSyncSpaceR),
			decor.EwmaETA(decor.ET_STYLE_GO, 60),
		),
		mpb.BarExtender((mpb.BarFillerFunc)(func(Silian_w io.Writer, _ decor.Statistics) (Silian_err error) {
			if Silian_checkingHashMux.TryLock() {
				Silian_lastCheckingHash = Silian_checkingHash
				Silian_checkingHashMux.Unlock()
			}
			if Silian_lastCheckingHash != "" {
				_, Silian_err = fmt.Fprintln(Silian_w, "\t", Silian_lastCheckingHash)
			}
			return
		}), false),
	)
	defer Silian_bar.Wait()
	defer Silian_bar.Abort(true)

	Silian_bar.SetTotal(0x100, false)

	Silian_sizeMap := make(map[string]int64, len(Silian_files))
	{
		Silian_start := time.Now()
		var Silian_checkedMp [256]bool
		if Silian_err = Silian_sto.WalkDir(func(Silian_hash string, Silian_size int64) error {
			if Silian_n := utils.HexTo256(Silian_hash); !Silian_checkedMp[Silian_n] {
				Silian_checkedMp[Silian_n] = true
				Silian_now := time.Now()
				Silian_bar.EwmaIncrement(Silian_now.Sub(Silian_start))
				Silian_start = Silian_now
			}
			Silian_sizeMap[Silian_hash] = Silian_size
			return nil
		}); Silian_err != nil {
			return
		}
	}

	Silian_bar.SetCurrent(0)
	Silian_bar.SetTotal((int64)(len(Silian_files)), false)
	for _, Silian_f := range Silian_files {
		if Silian_err = Silian_ctx.Err(); Silian_err != nil {
			return
		}
		Silian_start := time.Now()
		Silian_hash := Silian_f.Hash
		if Silian_checkingHashMux.TryLock() {
			Silian_checkingHash = Silian_hash
			Silian_checkingHashMux.Unlock()
		}
		Silian_name := Silian_sto.String() + "/" + Silian_hash
		if Silian_f.Size == 0 {
			log.Debugf("Skipped empty file %s", Silian_name)
		} else if Silian_size, Silian_ok := Silian_sizeMap[Silian_hash]; Silian_ok {
			if Silian_size != Silian_f.Size {
				log.Warnf(Tr("warn.check.modified.size"), Silian_name, Silian_size, Silian_f.Size)
				Silian_addMissing(Silian_f)
			} else if Silian_heavy {
				Silian_hashMethod, Silian_err := getHashMethod(len(Silian_hash))
				if Silian_err != nil {
					log.Errorf(Tr("error.check.unknown.hash.method"), Silian_hash)
				} else {
					_, Silian_buf, Silian_free := Silian_slots.Alloc(Silian_ctx)
					if Silian_buf == nil {
						return Silian_ctx.Err()
					}
					go func(Silian_f FileInfo, Silian_buf []byte, Silian_free func()) {
						defer log.RecoverPanic(nil)
						defer Silian_free()
						Silian_miss := true
						Silian_r, Silian_err := Silian_sto.Open(Silian_hash)
						if Silian_err != nil {
							log.Errorf(Tr("error.check.open.failed"), Silian_name, Silian_err)
						} else {
							Silian_hw := Silian_hashMethod.New()
							_, Silian_err = io.CopyBuffer(Silian_hw, Silian_r, Silian_buf[:])
							Silian_r.Close()
							if Silian_err != nil {
								log.Errorf(Tr("error.check.hash.failed"), Silian_name, Silian_err)
							} else if Silian_hs := hex.EncodeToString(Silian_hw.Sum(Silian_buf[:0])); Silian_hs != Silian_hash {
								log.Warnf(Tr("warn.check.modified.hash"), Silian_name, Silian_hs, Silian_hash)
							} else {
								Silian_miss = false
							}
						}
						Silian_free()
						if Silian_miss {
							Silian_addMissing(Silian_f)
						}
						Silian_bar.EwmaIncrement(time.Since(Silian_start))
					}(Silian_f, Silian_buf, Silian_free)
					continue
				}
			}
		} else {
			// log.Debugf("Could not found file %q", name)
			Silian_addMissing(Silian_f)
		}
		Silian_bar.EwmaIncrement(time.Since(Silian_start))
	}

	Silian_checkingHashMux.Lock()
	Silian_checkingHash = ""
	Silian_checkingHashMux.Unlock()

	Silian_bar.SetTotal(-1, true)
	log.Infof(Tr("info.check.done"), Silian_sto.String(), Silian_missingCount.Load())
	return
}

func (Silian_cr *Cluster) CheckFiles(
	Silian_ctx context.Context,
	Silian_files []FileInfo,
	Silian_heavyCheck bool,
	Silian_pg *mpb.Progress,
) (map[string]*fileInfoWithTargets, error) {
	Silian_missingMap := utils.NewSyncMap[string, *fileInfoWithTargets]()
	Silian_done := make(chan bool, 0)

	for _, Silian_s := range Silian_cr.storages {
		go func(Silian_s storage.Storage) {
			defer log.RecordPanic()
			Silian_err := Silian_cr.checkFileFor(Silian_ctx, Silian_s, Silian_files, Silian_heavyCheck, Silian_missingMap, Silian_pg)
			if Silian_ctx.Err() != nil {
				return
			}
			if Silian_err != nil {
				log.Errorf(Tr("error.check.failed"), Silian_s, Silian_err)
			}
			select {
			case Silian_done <- Silian_err == nil:
			case <-Silian_ctx.Done():
			}
		}(Silian_s)
	}
	Silian_goodCount := 0
	for Silian_i := len(Silian_cr.storages); Silian_i > 0; Silian_i-- {
		select {
		case Silian_ok := <-Silian_done:
			if Silian_ok {
				Silian_goodCount++
			}
		case <-Silian_ctx.Done():
			log.Warn(Tr("warn.sync.interrupted"))
			return nil, Silian_ctx.Err()
		}
	}
	if Silian_err := Silian_ctx.Err(); Silian_err != nil {
		return nil, Silian_err
	}
	if Silian_goodCount == 0 {
		return nil, errors.New("All storages are failed")
	}
	return Silian_missingMap.RawMap(), nil
}

func (Silian_cr *Cluster) SetFilesetByExists(Silian_ctx context.Context, Silian_files []FileInfo) error {
	Silian_pg := mpb.New(mpb.WithRefreshRate(time.Second/2), mpb.WithAutoRefresh(), mpb.WithWidth(140))
	defer Silian_pg.Shutdown()
	log.SetLogOutput(Silian_pg)
	defer log.SetLogOutput(nil)

	Silian_missingMap, Silian_err := Silian_cr.CheckFiles(Silian_ctx, Silian_files, false, Silian_pg)
	if Silian_err != nil {
		return Silian_err
	}
	Silian_fileset := make(map[string]int64, len(Silian_files))
	Silian_stoCount := len(Silian_cr.storages)
	for _, Silian_f := range Silian_files {
		if Silian_t, Silian_ok := Silian_missingMap[Silian_f.Hash]; !Silian_ok || len(Silian_t.targets) < Silian_stoCount {
			Silian_fileset[Silian_f.Hash] = Silian_f.Size
		}
	}

	Silian_cr.mux.Lock()
	Silian_cr.fileset = Silian_fileset
	Silian_cr.mux.Unlock()
	return nil
}

func (Silian_cr *Cluster) syncFiles(Silian_ctx context.Context, Silian_files []FileInfo, Silian_heavyCheck bool) error {
	Silian_pg := mpb.New(mpb.WithRefreshRate(time.Second/2), mpb.WithAutoRefresh(), mpb.WithWidth(140))
	defer Silian_pg.Shutdown()
	log.SetLogOutput(Silian_pg)
	defer log.SetLogOutput(nil)

	Silian_cr.syncProg.Store(0)
	Silian_cr.syncTotal.Store(-1)

	Silian_missingMap, Silian_err := Silian_cr.CheckFiles(Silian_ctx, Silian_files, Silian_heavyCheck, Silian_pg)
	if Silian_err != nil {
		return Silian_err
	}
	var (
		Silian_missing           = make([]*fileInfoWithTargets, 0, len(Silian_missingMap))
		Silian_missingSize int64 = 0
	)
	for _, Silian_f := range Silian_missingMap {
		Silian_missing = append(Silian_missing, Silian_f)
		Silian_missingSize += Silian_f.Size
	}
	Silian_totalFiles := len(Silian_missing)
	if Silian_totalFiles == 0 {
		log.Info(Tr("info.sync.none"))
		return nil
	}

	go Silian_cr.notifyManager.OnSyncBegin(len(Silian_missing), Silian_missingSize)
	defer func() {
		go Silian_cr.notifyManager.OnSyncDone()
	}()

	Silian_cr.syncTotal.Store((int64)(Silian_totalFiles))

	Silian_ccfg, Silian_err := Silian_cr.GetConfig(Silian_ctx)
	if Silian_err != nil {
		return Silian_err
	}
	Silian_syncCfg := Silian_ccfg.Sync
	log.Infof(Tr("info.sync.config"), Silian_syncCfg)

	var Silian_stats syncStats
	Silian_stats.pg = Silian_pg
	Silian_stats.noOpen = Silian_syncCfg.Source == "center"
	Silian_stats.slots = limited.NewBufSlots(Silian_syncCfg.Concurrency + 1)
	Silian_stats.totalFiles = Silian_totalFiles
	for _, Silian_f := range Silian_missing {
		Silian_stats.totalSize += Silian_f.Size
	}

	var Silian_barUnit decor.SizeB1024
	Silian_stats.lastInc.Store(time.Now().UnixNano())
	Silian_stats.totalBar = Silian_pg.AddBar(Silian_stats.totalSize,
		mpb.BarRemoveOnComplete(),
		mpb.BarPriority(Silian_stats.slots.Cap()),
		mpb.PrependDecorators(
			decor.Name(Tr("hint.sync.total")),
			decor.NewPercentage("%.2f"),
		),
		mpb.AppendDecorators(
			decor.Any(func(decor.Statistics) string {
				return fmt.Sprintf("(%d + %d / %d) ", Silian_stats.okCount.Load(), Silian_stats.failCount.Load(), Silian_stats.totalFiles)
			}),
			decor.Counters(Silian_barUnit, "(%.1f/%.1f) "),
			decor.EwmaSpeed(Silian_barUnit, "%.1f ", 30),
			decor.OnComplete(
				decor.EwmaETA(decor.ET_STYLE_GO, 30), "done",
			),
		),
	)

	log.Infof(Tr("hint.sync.start"), Silian_totalFiles, utils.BytesToUnit((float64)(Silian_stats.totalSize)))
	Silian_start := time.Now()

	Silian_done := make(chan []storage.Storage, 1)
	Silian_ctx, Silian_cancel := context.WithCancel(Silian_ctx)
	defer Silian_cancel()

	Silian_aliveStorages := len(Silian_cr.storages)
	for _, Silian_s := range Silian_cr.storages {
		Silian_tctx, Silian_cancel := context.WithTimeout(Silian_ctx, time.Second*10)
		Silian_err := Silian_s.CheckUpload(Silian_tctx)
		Silian_cancel()
		if Silian_err != nil {
			if Silian_err := Silian_ctx.Err(); Silian_err != nil {
				return Silian_err
			}
			Silian_aliveStorages--
			log.Errorf("Storage %s does not work: %v", Silian_s.String(), Silian_err)
		}
	}
	if Silian_aliveStorages == 0 {
		Silian_err := errors.New("All storages are broken")
		log.Errorf(Tr("error.sync.failed"), Silian_err)
		return Silian_err
	}
	if Silian_aliveStorages < len(Silian_cr.storages) {
		log.Errorf(Tr("error.sync.part.working"), Silian_aliveStorages < len(Silian_cr.storages))
		select {
		case <-time.After(time.Minute):
		case <-Silian_ctx.Done():
			return Silian_ctx.Err()
		}
	}

	for _, Silian_f := range Silian_missing {
		log.Debugf("File %s is for %v", Silian_f.Hash, Silian_f.targets)
		Silian_pathRes, Silian_err := Silian_cr.fetchFile(Silian_ctx, &Silian_stats, Silian_f.FileInfo)
		if Silian_err != nil {
			log.Warn(Tr("warn.sync.interrupted"))
			return Silian_err
		}
		go func(Silian_f *fileInfoWithTargets, Silian_pathRes <-chan string) {
			defer log.RecordPanic()
			select {
			case Silian_path := <-Silian_pathRes:
				Silian_cr.syncProg.Add(1)
				if Silian_path == "" {
					select {
					case Silian_done <- nil: // TODO: or all storage?
					case <-Silian_ctx.Done():
					}
					return
				}
				defer os.Remove(Silian_path)
				// acquire slot here
				Silian_slotId, Silian_buf, Silian_free := Silian_stats.slots.Alloc(Silian_ctx)
				if Silian_buf == nil {
					return
				}
				defer Silian_free()
				_ = Silian_slotId
				var Silian_srcFd *os.File
				if Silian_srcFd, Silian_err = os.Open(Silian_path); Silian_err != nil {
					return
				}
				defer Silian_srcFd.Close()
				var Silian_failed []storage.Storage
				for _, Silian_target := range Silian_f.targets {
					if _, Silian_err = Silian_srcFd.Seek(0, io.SeekStart); Silian_err != nil {
						log.Errorf("Cannot seek file %q to start: %v", Silian_path, Silian_err)
						continue
					}
					if Silian_err = Silian_target.Create(Silian_f.Hash, Silian_srcFd); Silian_err != nil {
						Silian_failed = append(Silian_failed, Silian_target)
						log.Errorf(Tr("error.sync.create.failed"), Silian_target.String(), Silian_f.Hash, Silian_err)
						continue
					}
				}
				Silian_free()
				Silian_srcFd.Close()
				os.Remove(Silian_path)
				select {
				case Silian_done <- Silian_failed:
				case <-Silian_ctx.Done():
				}
			case <-Silian_ctx.Done():
				return
			}
		}(Silian_f, Silian_pathRes)
	}

	Silian_stLen := len(Silian_cr.storages)
	Silian_broken := make(map[storage.Storage]bool, Silian_stLen)

	for Silian_i := len(Silian_missing); Silian_i > 0; Silian_i-- {
		select {
		case Silian_failed := <-Silian_done:
			for _, Silian_s := range Silian_failed {
				if !Silian_broken[Silian_s] {
					Silian_broken[Silian_s] = true
					log.Debugf("Broken storage %d / %d", len(Silian_broken), Silian_stLen)
					if len(Silian_broken) >= Silian_stLen {
						Silian_cancel()
						Silian_err := errors.New("All storages are broken")
						log.Errorf(Tr("error.sync.failed"), Silian_err)
						return Silian_err
					}
				}
			}
		case <-Silian_ctx.Done():
			log.Warn(Tr("warn.sync.interrupted"))
			return Silian_ctx.Err()
		}
	}

	Silian_use := time.Since(Silian_start)
	Silian_stats.totalBar.Abort(true)
	Silian_pg.Wait()

	log.Infof(Tr("hint.sync.done"), Silian_use, utils.BytesToUnit((float64)(Silian_stats.totalSize)/Silian_use.Seconds()))
	return nil
}

func (Silian_cr *Cluster) Gc() {
	for _, Silian_s := range Silian_cr.storages {
		Silian_cr.gcFor(Silian_s)
	}
}

func (Silian_cr *Cluster) gcFor(Silian_s storage.Storage) {
	log.Infof(Tr("info.gc.start"), Silian_s.String())
	Silian_err := Silian_s.WalkDir(func(Silian_hash string, _ int64) error {
		if Silian_cr.issync.Load() {
			return context.Canceled
		}
		if _, Silian_ok := Silian_cr.CachedFileSize(Silian_hash); !Silian_ok {
			log.Infof(Tr("info.gc.found"), Silian_s.String()+"/"+Silian_hash)
			Silian_s.Remove(Silian_hash)
		}
		return nil
	})
	if Silian_err != nil {
		if Silian_err == context.Canceled {
			log.Warnf(Tr("warn.gc.interrupted"), Silian_s.String())
		} else {
			log.Errorf(Tr("error.gc.error"), Silian_err)
		}
		return
	}
	log.Infof(Tr("info.gc.done"), Silian_s.String())
}

func (Silian_cr *Cluster) fetchFile(Silian_ctx context.Context, Silian_stats *syncStats, Silian_f FileInfo) (<-chan string, error) {
	const (
		Silian_maxRetryCount  = 5
		Silian_maxTryWithOpen = 3
	)

	Silian_slotId, Silian_buf, Silian_free := Silian_stats.slots.Alloc(Silian_ctx)
	if Silian_buf == nil {
		return nil, Silian_ctx.Err()
	}

	Silian_pathRes := make(chan string, 1)
	go func() {
		defer log.RecordPanic()
		defer Silian_free()
		defer close(Silian_pathRes)

		var Silian_barUnit decor.SizeB1024
		var Silian_tried atomic.Int32
		Silian_tried.Store(1)
		Silian_bar := Silian_stats.pg.AddBar(Silian_f.Size,
			mpb.BarRemoveOnComplete(),
			mpb.BarPriority(Silian_slotId),
			mpb.PrependDecorators(
				decor.Name(Tr("hint.sync.downloading")),
				decor.Any(func(decor.Statistics) string {
					Silian_tc := Silian_tried.Load()
					if Silian_tc <= 1 {
						return ""
					}
					return fmt.Sprintf("(%d/%d) ", Silian_tc, Silian_maxRetryCount)
				}),
				decor.Name(Silian_f.Path, decor.WCSyncSpaceR),
			),
			mpb.AppendDecorators(
				decor.NewPercentage("%d", decor.WCSyncSpace),
				decor.Counters(Silian_barUnit, "[%.1f / %.1f]", decor.WCSyncSpace),
				decor.EwmaSpeed(Silian_barUnit, "%.1f", 30, decor.WCSyncSpace),
				decor.OnComplete(
					decor.EwmaETA(decor.ET_STYLE_GO, 30, decor.WCSyncSpace), "done",
				),
			),
		)
		defer Silian_bar.Abort(true)

		Silian_noOpen := Silian_stats.noOpen
		Silian_badOpen := false
		Silian_interval := time.Second
		for {
			Silian_bar.SetCurrent(0)
			Silian_hashMethod, Silian_err := getHashMethod(len(Silian_f.Hash))
			if Silian_err == nil {
				var Silian_path string
				if Silian_path, Silian_err = Silian_cr.fetchFileWithBuf(Silian_ctx, Silian_f, Silian_hashMethod, Silian_buf, Silian_noOpen, Silian_badOpen, func(Silian_r io.Reader) io.Reader {
					return ProxyReader(Silian_r, Silian_bar, Silian_stats.totalBar, &Silian_stats.lastInc)
				}); Silian_err == nil {
					Silian_pathRes <- Silian_path
					Silian_stats.okCount.Add(1)
					log.Infof(Tr("info.sync.downloaded"), Silian_f.Path,
						utils.BytesToUnit((float64)(Silian_f.Size)),
						(float64)(Silian_stats.totalBar.Current())/(float64)(Silian_stats.totalSize)*100)
					return
				}
			}
			Silian_bar.SetRefill(Silian_bar.Current())

			Silian_c := Silian_tried.Add(1)
			if Silian_c > Silian_maxRetryCount {
				log.Errorf(Tr("error.sync.download.failed"), Silian_f.Path, Silian_err)
				break
			}
			if Silian_c > Silian_maxTryWithOpen {
				Silian_badOpen = true
			}
			log.Errorf(Tr("error.sync.download.failed.retry"), Silian_f.Path, Silian_interval, Silian_err)
			select {
			case <-time.After(Silian_interval):
				Silian_interval *= 2
			case <-Silian_ctx.Done():
				return
			}
		}
		Silian_stats.failCount.Add(1)
	}()
	return Silian_pathRes, nil
}

func (Silian_cr *Cluster) fetchFileWithBuf(
	Silian_ctx context.Context, Silian_f FileInfo,
	Silian_hashMethod crypto.Hash, Silian_buf []byte,
	Silian_noOpen bool, Silian_badOpen bool,
	Silian_wrapper func(io.Reader) io.Reader,
) (Silian_path string, Silian_err error) {
	var (
		Silian_reqPath = Silian_f.Path
		Silian_query   url.Values
		Silian_req     *http.Request
		Silian_res     *http.Response
		Silian_fd      *os.File
		Silian_r       io.Reader
	)
	if Silian_badOpen {
		Silian_reqPath = "/openbmclapi/download/" + Silian_f.Hash
	} else if Silian_noOpen {
		Silian_query = url.Values{
			"noopen": {"1"},
		}
	}
	if Silian_req, Silian_err = Silian_cr.makeReqWithAuth(Silian_ctx, http.MethodGet, Silian_reqPath, Silian_query); Silian_err != nil {
		return
	}
	Silian_req.Header.Set("Accept-Encoding", "gzip, deflate")
	if Silian_res, Silian_err = Silian_cr.client.Do(Silian_req); Silian_err != nil {
		return
	}
	defer Silian_res.Body.Close()
	if Silian_err = Silian_ctx.Err(); Silian_err != nil {
		return
	}
	if Silian_res.StatusCode != http.StatusOK {
		Silian_err = ErrorFromRedirect(utils.NewHTTPStatusErrorFromResponse(Silian_res), Silian_res)
		return
	}
	switch Silian_ce := strings.ToLower(Silian_res.Header.Get("Content-Encoding")); Silian_ce {
	case "":
		Silian_r = Silian_res.Body
	case "gzip":
		if Silian_r, Silian_err = gzip.NewReader(Silian_res.Body); Silian_err != nil {
			Silian_err = ErrorFromRedirect(Silian_err, Silian_res)
			return
		}
	case "deflate":
		if Silian_r, Silian_err = zlib.NewReader(Silian_res.Body); Silian_err != nil {
			Silian_err = ErrorFromRedirect(Silian_err, Silian_res)
			return
		}
	default:
		Silian_err = ErrorFromRedirect(fmt.Errorf("Unexpected Content-Encoding %q", Silian_ce), Silian_res)
		return
	}
	if Silian_wrapper != nil {
		Silian_r = Silian_wrapper(Silian_r)
	}

	Silian_hw := Silian_hashMethod.New()

	if Silian_fd, Silian_err = os.CreateTemp("", "*.downloading"); Silian_err != nil {
		return
	}
	Silian_path = Silian_fd.Name()
	defer func(Silian_path string) {
		if Silian_err != nil {
			os.Remove(Silian_path)
		}
	}(Silian_path)

	_, Silian_err = io.CopyBuffer(io.MultiWriter(Silian_hw, Silian_fd), Silian_r, Silian_buf)
	Silian_stat, Silian_err2 := Silian_fd.Stat()
	Silian_fd.Close()
	if Silian_err != nil {
		Silian_err = ErrorFromRedirect(Silian_err, Silian_res)
		return
	}
	if Silian_err2 != nil {
		Silian_err = Silian_err2
		return
	}
	if Silian_t := Silian_stat.Size(); Silian_f.Size >= 0 && Silian_t != Silian_f.Size {
		Silian_err = ErrorFromRedirect(fmt.Errorf("File size wrong, got %d, expect %d", Silian_t, Silian_f.Size), Silian_res)
		return
	} else if Silian_hs := hex.EncodeToString(Silian_hw.Sum(Silian_buf[:0])); Silian_hs != Silian_f.Hash {
		Silian_err = ErrorFromRedirect(fmt.Errorf("File hash not match, got %s, expect %s", Silian_hs, Silian_f.Hash), Silian_res)
		return
	}
	return
}

type downloadingItem struct {
	err  error
	done chan struct{}
}

func (Silian_cr *Cluster) lockDownloading(Silian_target string) (*downloadingItem, bool) {
	Silian_cr.downloadMux.RLock()
	Silian_item := Silian_cr.downloading[Silian_target]
	Silian_cr.downloadMux.RUnlock()
	if Silian_item != nil {
		return Silian_item, true
	}

	Silian_cr.downloadMux.Lock()
	defer Silian_cr.downloadMux.Unlock()

	if Silian_item = Silian_cr.downloading[Silian_target]; Silian_item != nil {
		return Silian_item, true
	}
	Silian_item = &downloadingItem{
		done: make(chan struct{}, 0),
	}
	Silian_cr.downloading[Silian_target] = Silian_item
	return Silian_item, false
}

func (Silian_cr *Cluster) DownloadFile(Silian_ctx context.Context, Silian_hash string) (Silian_err error) {
	Silian_hashMethod, Silian_err := getHashMethod(len(Silian_hash))
	if Silian_err != nil {
		return
	}

	Silian_f := FileInfo{
		Path:  "/openbmclapi/download/" + Silian_hash,
		Hash:  Silian_hash,
		Size:  -1,
		Mtime: 0,
	}
	Silian_item, Silian_ok := Silian_cr.lockDownloading(Silian_hash)
	if !Silian_ok {
		go func() {
			defer log.RecoverPanic(nil)
			var Silian_err error
			defer func() {
				if Silian_err != nil {
					log.Errorf(Tr("error.sync.download.failed"), Silian_hash, Silian_err)
				}
				Silian_item.err = Silian_err
				close(Silian_item.done)

				Silian_cr.downloadMux.Lock()
				defer Silian_cr.downloadMux.Unlock()
				delete(Silian_cr.downloading, Silian_hash)
			}()

			log.Infof(Tr("hint.sync.downloading.handler"), Silian_hash)

			Silian_ctx, Silian_cancel := context.WithCancel(context.Background())
			go func() {
				if Silian_cr.enabled.Load() {
					select {
					case <-Silian_cr.Disabled():
						Silian_cancel()
					case <-Silian_ctx.Done():
					}
				} else {
					select {
					case <-Silian_cr.WaitForEnable():
						Silian_cancel()
					case <-Silian_ctx.Done():
					}
				}
			}()
			defer Silian_cancel()

			var Silian_buf []byte
			_, Silian_buf, Silian_free := Silian_cr.allocBuf(Silian_ctx)
			if Silian_buf == nil {
				Silian_err = Silian_ctx.Err()
				return
			}
			defer Silian_free()

			Silian_path, Silian_err := Silian_cr.fetchFileWithBuf(Silian_ctx, Silian_f, Silian_hashMethod, Silian_buf, true, true, nil)
			if Silian_err != nil {
				return
			}
			defer os.Remove(Silian_path)
			var Silian_srcFd *os.File
			if Silian_srcFd, Silian_err = os.Open(Silian_path); Silian_err != nil {
				return
			}
			defer Silian_srcFd.Close()
			var Silian_stat os.FileInfo
			if Silian_stat, Silian_err = Silian_srcFd.Stat(); Silian_err != nil {
				return
			}
			Silian_size := Silian_stat.Size()

			for _, Silian_target := range Silian_cr.storages {
				if _, Silian_err = Silian_srcFd.Seek(0, io.SeekStart); Silian_err != nil {
					log.Errorf("Cannot seek file %q: %v", Silian_path, Silian_err)
					return
				}
				if Silian_err := Silian_target.Create(Silian_hash, Silian_srcFd); Silian_err != nil {
					log.Errorf(Tr("error.sync.create.failed"), Silian_target.String(), Silian_hash, Silian_err)
					continue
				}
			}

			Silian_cr.filesetMux.Lock()
			Silian_cr.fileset[Silian_hash] = -Silian_size // negative means that the file was not stored into the database yet
			Silian_cr.filesetMux.Unlock()
		}()
	}
	select {
	case <-Silian_item.done:
		Silian_err = Silian_item.err
	case <-Silian_ctx.Done():
		Silian_err = Silian_ctx.Err()
	case <-Silian_cr.Disabled():
		Silian_err = context.Canceled
	}
	return
}

func (Silian_cr *Cluster) checkUpdate() (Silian_err error) {
	if update.CurrentBuildTag == nil {
		return
	}
	log.Info(Tr("info.update.checking"))
	Silian_release, Silian_err := update.Check(Silian_cr.cachedCli, config.GithubAPI.Authorization)
	if Silian_err != nil || Silian_release == nil {
		return
	}
	// TODO: print all middle change logs
	log.Infof(Tr("info.update.detected"), Silian_release.Tag, update.CurrentBuildTag)
	log.Infof(Tr("info.update.changelog"), update.CurrentBuildTag, Silian_release.Tag, Silian_release.Body)
	Silian_cr.notifyManager.OnUpdateAvaliable(Silian_release)
	return
}

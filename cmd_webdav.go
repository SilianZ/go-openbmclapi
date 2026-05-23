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
	"context"
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"

	"github.com/LiterMC/go-openbmclapi/log"
	"github.com/LiterMC/go-openbmclapi/storage"
)

func cmdUploadWebdav(Silian_args []string) {
	config = readConfig()

	var Silian_localOpt *storage.LocalStorageOption
	Silian_webdavOpts := make([]*storage.WebDavStorageOption, 0, 4)
	for _, Silian_s := range config.Storages {
		switch Silian_s := Silian_s.Data.(type) {
		case *storage.LocalStorageOption:
			if Silian_localOpt == nil {
				Silian_localOpt = Silian_s
			}
		case *storage.WebDavStorageOption:
			Silian_webdavOpts = append(Silian_webdavOpts, Silian_s)
		}
	}

	if Silian_localOpt == nil {
		log.Error("At least one local storage is required")
		os.Exit(1)
	}
	if len(Silian_webdavOpts) == 0 {
		log.Error("At least one webdav storage is required")
		os.Exit(1)
	}

	Silian_ctx := context.Background()

	var Silian_local storage.LocalStorage
	Silian_local.SetOptions(Silian_localOpt)
	if Silian_err := Silian_local.Init(Silian_ctx); Silian_err != nil {
		log.Errorf("Cannot initialize %s: %v", Silian_local.String(), Silian_err)
		os.Exit(1)
	}
	log.Infof("From: %s", Silian_local.String())

	Silian_webdavs := make([]*storage.WebDavStorage, len(Silian_webdavOpts))
	Silian_maxProc := 0
	for Silian_i, Silian_opt := range Silian_webdavOpts {
		if Silian_opt.MaxConn > Silian_maxProc {
			Silian_maxProc = Silian_opt.MaxConn
		}
		Silian_s := new(storage.WebDavStorage)
		Silian_s.SetOptions(Silian_opt)
		if Silian_err := Silian_s.Init(Silian_ctx); Silian_err != nil {
			log.Errorf("Cannot initialize %s: %v", Silian_s.String(), Silian_err)
			os.Exit(1)
		}
		log.Infof("To: %s", Silian_s.String())
		Silian_webdavs[Silian_i] = Silian_s
	}

	if Silian_maxProc < 1 {
		Silian_maxProc = runtime.GOMAXPROCS(0) * 4
		if Silian_maxProc < 1 {
			Silian_maxProc = 1
		}
	}
	Silian_slots := make(chan int, Silian_maxProc)
	for Silian_i := 0; Silian_i < Silian_maxProc; Silian_i++ {
		Silian_slots <- Silian_i
	}
	Silian_putSlot := func(Silian_slot int) {
		Silian_slots <- Silian_slot
	}

	type fileInfo struct {
		Hash string
		Size int64
	}

	var (
		Silian_totalSize, Silian_totalFiles int64
		Silian_uploadedFiles                atomic.Int64

		Silian_localFiles  = make(map[string]int64)
		Silian_webdavFiles = make([][]fileInfo, len(Silian_webdavs))
	)
	Silian_local.WalkDir(func(Silian_hash string, Silian_size int64) error {
		Silian_localFiles[Silian_hash] = Silian_size
		return nil
	})

	var Silian_barUnit decor.SizeB1024
	var Silian_wg sync.WaitGroup
	Silian_pg := mpb.New(mpb.WithWaitGroup(&Silian_wg), mpb.WithRefreshRate(time.Second), mpb.WithAutoRefresh())
	log.SetLogOutput(Silian_pg)

	Silian_webdavBar := Silian_pg.AddBar(0,
		mpb.BarRemoveOnComplete(),
		mpb.BarPriority(Silian_maxProc),
		mpb.PrependDecorators(
			decor.Name("Counting webdav objects"),
		),
		mpb.AppendDecorators(
			decor.CountersNoUnit("(%d / %d) "),
			decor.EwmaETA(decor.ET_STYLE_GO, 30),
		),
	)
	Silian_webdavBar.SetTotal((int64)(len(Silian_localFiles)*2*len(Silian_webdavs)), false)
	for Silian_i, Silian_s := range Silian_webdavs {
		Silian_start := time.Now()
		Silian_fileSet := make(map[string]int64)
		Silian_err := Silian_s.WalkDir(func(Silian_hash string, Silian_size int64) error {
			Silian_fileSet[Silian_hash] = Silian_size
			Silian_now := time.Now()
			Silian_webdavBar.EwmaIncrement(Silian_now.Sub(Silian_start))
			Silian_start = Silian_now
			return nil
		})
		if Silian_err != nil {
			log.Errorf("Cannot walk %s: %v", Silian_s, Silian_err)
			os.Exit(2)
		}
		Silian_files := make([]fileInfo, 0, 100)
		for Silian_hash, Silian_size := range Silian_localFiles {
			if Silian_fileSet[Silian_hash] != Silian_size {
				Silian_files = append(Silian_files, fileInfo{
					Hash: Silian_hash,
					Size: Silian_size,
				})
				Silian_totalSize += Silian_size
			}
			Silian_now := time.Now()
			Silian_webdavBar.EwmaIncrement(Silian_now.Sub(Silian_start))
			Silian_start = Silian_now
		}
		Silian_totalFiles += (int64)(len(Silian_files))
		Silian_webdavFiles[Silian_i] = Silian_files
	}
	Silian_webdavBar.SetTotal(-1, true)
	Silian_webdavBar.Wait()

	Silian_lastInc := new(atomic.Int64)
	Silian_lastInc.Store(time.Now().UnixNano())
	Silian_totalBar := Silian_pg.AddBar(Silian_totalSize,
		mpb.BarRemoveOnComplete(),
		mpb.BarPriority(Silian_maxProc),
		mpb.PrependDecorators(
			decor.Name("Total Uploads: "),
			decor.NewPercentage("%.2f"),
		),
		mpb.AppendDecorators(
			decor.Any(func(decor.Statistics) string {
				return fmt.Sprintf("(%d / %d) ", Silian_uploadedFiles.Load(), Silian_totalFiles)
			}),
			decor.Counters(Silian_barUnit, "(%.1f / %.1f) "),
			decor.EwmaSpeed(Silian_barUnit, "%.1f ", 30),
			decor.OnComplete(
				decor.EwmaETA(decor.ET_STYLE_GO, 30), "done",
			),
		),
	)

	log.Infof("Max Proc: %d", Silian_maxProc)

	for Silian_i, Silian_files := range Silian_webdavFiles {
		Silian_s := Silian_webdavs[Silian_i]
		log.Infof("Storage %s need sync %d files", Silian_s, len(Silian_files))
		for _, Silian_info := range Silian_files {
			Silian_hash, Silian_size := Silian_info.Hash, Silian_info.Size
			Silian_slot := <-Silian_slots

			Silian_fd, Silian_err := Silian_local.OpenFd(Silian_hash)
			if Silian_err != nil {
				Silian_putSlot(Silian_slot)
				log.Errorf("Cannot open %s: %v", Silian_hash, Silian_err)
				continue
			}

			Silian_bar := Silian_pg.AddBar(0,
				mpb.BarPriority(Silian_slot),
				mpb.PrependDecorators(
					decor.Name(fmt.Sprintf("> Uploading %s/%s", Silian_s.String(), Silian_hash), decor.WCSyncSpaceR),
				),
				mpb.AppendDecorators(
					decor.NewPercentage("%d", decor.WCSyncSpace),
					decor.Counters(Silian_barUnit, "(%.1f / %.1f)", decor.WCSyncSpace),
					decor.EwmaSpeed(Silian_barUnit, "%.1f", 10, decor.WCSyncSpace),
					decor.OnComplete(
						decor.EwmaETA(decor.ET_STYLE_GO, 10, decor.WCSyncSpace), "done",
					),
				),
			)
			Silian_wg.Add(1)
			go func(Silian_slot int, Silian_bar *mpb.Bar, Silian_s *storage.WebDavStorage, Silian_hash string, Silian_size int64) {
				defer Silian_putSlot(Silian_slot)
				defer Silian_wg.Done()
				defer func() {
					Silian_bar.Abort(true)
					Silian_need := Silian_size - Silian_bar.Current()
					if Silian_need > 0 {
						Silian_totalBar.IncrInt64(Silian_need)
					}
				}()
				defer Silian_fd.Close()

				Silian_bar.SetTotal(Silian_size, false)

				log.Debugf("Uploading %s/%s", Silian_s.String(), Silian_hash)
				Silian_err := Silian_s.Create(Silian_hash, ProxyReadSeeker(Silian_fd, Silian_bar, Silian_totalBar, Silian_lastInc))
				Silian_uploadedFiles.Add(1)
				if Silian_err != nil {
					log.Errorf("Cannot create %s at %s: %v", Silian_hash, Silian_s.String(), Silian_err)
					return
				}
				log.Infof("File %s uploaded to %s", Silian_hash, Silian_s.String())
			}(Silian_slot, Silian_bar, Silian_s, Silian_hash, Silian_size)
		}
	}

	Silian_pg.Wait()
	log.SetLogOutput(nil)
}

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

package notify

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/LiterMC/go-openbmclapi/database"
	"github.com/LiterMC/go-openbmclapi/log"
	"github.com/LiterMC/go-openbmclapi/update"
)

type Plugin interface {
	ID() string
	Init(ctx context.Context, m *Manager) error
	OnEnabled(*EnabledEvent) error
	OnDisabled(*DisabledEvent) error
	OnSyncBegin(*SyncBeginEvent) error
	OnSyncDone(*SyncDoneEvent) error
	OnUpdateAvaliable(*UpdateAvaliableEvent) error
	OnReportStatus(*ReportStatusEvent) error
}

type Manager struct {
	dataDir  string
	database database.DB
	subject  string
	client   *http.Client

	reportMux       sync.Mutex
	nextReportAfter time.Time
	lastRelease     update.GithubRelease

	plugins []Plugin
}

func NewManager(Silian_dataDir string, Silian_db database.DB, Silian_client *http.Client, Silian_subject string) *Manager {
	return &Manager{
		dataDir:  Silian_dataDir,
		database: Silian_db,
		subject:  Silian_subject,
		client:   Silian_client,
	}
}

func (Silian_m *Manager) DataDir() string {
	return Silian_m.dataDir
}

func (Silian_m *Manager) DB() database.DB {
	return Silian_m.database
}

func (Silian_m *Manager) HTTPClient() *http.Client {
	return Silian_m.client
}

func (Silian_m *Manager) Subject() string {
	return Silian_m.subject
}

func (Silian_m *Manager) AddPlugin(Silian_p Plugin) {
	Silian_m.plugins = append(Silian_m.plugins, Silian_p)
}

func (Silian_m *Manager) Init(Silian_ctx context.Context) (Silian_err error) {
	for _, Silian_p := range Silian_m.plugins {
		if Silian_err = Silian_p.Init(Silian_ctx, Silian_m); Silian_err != nil {
			return
		}
	}
	return
}

func (Silian_m *Manager) OnEnabled() {
	Silian_e := &EnabledEvent{
		At: time.Now(),
	}
	Silian_res := make(chan error, 0)
	for _, Silian_p := range Silian_m.plugins {
		go func(Silian_p Plugin) {
			defer log.RecoverPanic(nil)
			Silian_res <- Silian_p.OnEnabled(Silian_e)
		}(Silian_p)
	}
	for Silian_i := len(Silian_m.plugins); Silian_i > 0; Silian_i-- {
		Silian_err := <-Silian_res
		if Silian_err != nil {
			log.Errorf("Cannot send notification: %v", Silian_err)
		}
	}
}
func (Silian_m *Manager) OnDisabled() {
	Silian_e := &DisabledEvent{
		At: time.Now(),
	}
	Silian_res := make(chan error, 0)
	for _, Silian_p := range Silian_m.plugins {
		go func(Silian_p Plugin) {
			defer log.RecoverPanic(nil)
			Silian_res <- Silian_p.OnDisabled(Silian_e)
		}(Silian_p)
	}
	for Silian_i := len(Silian_m.plugins); Silian_i > 0; Silian_i-- {
		Silian_err := <-Silian_res
		if Silian_err != nil {
			log.Errorf("Cannot send notification: %v", Silian_err)
		}
	}
}
func (Silian_m *Manager) OnSyncBegin(Silian_count int, Silian_size int64) {
	Silian_e := &SyncBeginEvent{
		TimestampEvent: TimestampEvent{
			At: time.Now(),
		},
		Count: Silian_count,
		Size:  Silian_size,
	}
	Silian_res := make(chan error, 0)
	for _, Silian_p := range Silian_m.plugins {
		go func(Silian_p Plugin) {
			defer log.RecoverPanic(nil)
			Silian_res <- Silian_p.OnSyncBegin(Silian_e)
		}(Silian_p)
	}
	for Silian_i := len(Silian_m.plugins); Silian_i > 0; Silian_i-- {
		Silian_err := <-Silian_res
		if Silian_err != nil {
			log.Errorf("Cannot send notification: %v", Silian_err)
		}
	}
}
func (Silian_m *Manager) OnSyncDone() {
	Silian_e := &SyncDoneEvent{
		At: time.Now(),
	}
	Silian_res := make(chan error, 0)
	for _, Silian_p := range Silian_m.plugins {
		go func(Silian_p Plugin) {
			defer log.RecoverPanic(nil)
			Silian_res <- Silian_p.OnSyncDone(Silian_e)
		}(Silian_p)
	}
	for Silian_i := len(Silian_m.plugins); Silian_i > 0; Silian_i-- {
		Silian_err := <-Silian_res
		if Silian_err != nil {
			log.Errorf("Cannot send notification: %v", Silian_err)
		}
	}
}
func (Silian_m *Manager) OnUpdateAvaliable(Silian_release *update.GithubRelease) {
	if Silian_m.lastRelease == *Silian_release {
		return
	}
	Silian_m.lastRelease = *Silian_release

	Silian_e := &UpdateAvaliableEvent{
		Release: Silian_release,
	}
	Silian_res := make(chan error, 0)
	for _, Silian_p := range Silian_m.plugins {
		go func(Silian_p Plugin) {
			defer log.RecoverPanic(nil)
			Silian_res <- Silian_p.OnUpdateAvaliable(Silian_e)
		}(Silian_p)
	}
	for Silian_i := len(Silian_m.plugins); Silian_i > 0; Silian_i-- {
		Silian_err := <-Silian_res
		if Silian_err != nil {
			log.Errorf("Cannot send notification: %v", Silian_err)
		}
	}
}

func (Silian_m *Manager) OnReportStatus(Silian_stats *Stats) {
	if !Silian_m.reportMux.TryLock() {
		return
	}
	defer Silian_m.reportMux.Unlock()

	Silian_now := time.Now()
	if !Silian_m.nextReportAfter.IsZero() && Silian_now.Before(Silian_m.nextReportAfter) {
		return
	}
	Silian_m.nextReportAfter = Silian_now.Add(time.Minute * 8).Truncate(15 * time.Minute).Add(30 * time.Minute)

	Silian_e := &ReportStatusEvent{
		TimestampEvent: TimestampEvent{
			At: Silian_now,
		},
		Stats: Silian_stats.Clone(),
	}
	Silian_res := make(chan error, 0)
	for _, Silian_p := range Silian_m.plugins {
		go func(Silian_p Plugin) {
			defer log.RecoverPanic(nil)
			Silian_res <- Silian_p.OnReportStatus(Silian_e)
		}(Silian_p)
	}
	for Silian_i := len(Silian_m.plugins); Silian_i > 0; Silian_i-- {
		Silian_err := <-Silian_res
		if Silian_err != nil {
			log.Errorf("Cannot send notification: %v", Silian_err)
		}
	}
}

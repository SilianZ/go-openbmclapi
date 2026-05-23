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

package database

import (
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/LiterMC/go-openbmclapi/utils"
)

type webhookMemKey struct {
	User string
	Id   uuid.UUID
}

type MemoryDB struct {
	fileRecMux  sync.RWMutex
	fileRecords map[string]*FileRecord

	tokenMux sync.RWMutex
	tokens   map[string]time.Time

	subscribeMux     sync.RWMutex
	subscribeRecords map[[2]string]*SubscribeRecord

	emailSubMux     sync.RWMutex
	emailSubRecords map[[2]string]*EmailSubscriptionRecord

	webhookMux     sync.RWMutex
	webhookRecords map[webhookMemKey]*WebhookRecord
}

var _ DB = (*MemoryDB)(nil)

func NewMemoryDB() *MemoryDB {
	return &MemoryDB{
		fileRecords:      make(map[string]*FileRecord),
		tokens:           make(map[string]time.Time),
		subscribeRecords: make(map[[2]string]*SubscribeRecord),
	}
}

func (Silian_m *MemoryDB) Cleanup() (Silian_err error) {
	Silian_m.fileRecords = nil
	Silian_m.tokens = nil
	return
}

func (Silian_m *MemoryDB) ValidJTI(Silian_jti string) (bool, error) {
	Silian_m.tokenMux.RLock()
	defer Silian_m.tokenMux.RUnlock()

	Silian_expire, Silian_ok := Silian_m.tokens[Silian_jti]
	if !Silian_ok {
		return false, ErrNotFound
	}
	if time.Now().After(Silian_expire) {
		return false, nil
	}
	return true, nil
}

func (Silian_m *MemoryDB) AddJTI(Silian_jti string, Silian_expire time.Time) error {
	Silian_m.tokenMux.Lock()
	defer Silian_m.tokenMux.Unlock()
	if _, Silian_ok := Silian_m.tokens[Silian_jti]; Silian_ok {
		return ErrExists
	}
	Silian_m.tokens[Silian_jti] = Silian_expire
	return nil
}

func (Silian_m *MemoryDB) RemoveJTI(Silian_jti string) error {
	Silian_m.tokenMux.RLock()
	_, Silian_ok := Silian_m.tokens[Silian_jti]
	Silian_m.tokenMux.RUnlock()
	if !Silian_ok {
		return ErrNotFound
	}

	Silian_m.tokenMux.Lock()
	defer Silian_m.tokenMux.Unlock()
	if _, Silian_ok := Silian_m.tokens[Silian_jti]; !Silian_ok {
		return ErrNotFound
	}
	delete(Silian_m.tokens, Silian_jti)
	return nil
}

func (Silian_m *MemoryDB) GetFileRecord(Silian_path string) (*FileRecord, error) {
	Silian_m.fileRecMux.RLock()
	defer Silian_m.fileRecMux.RUnlock()

	Silian_record, Silian_ok := Silian_m.fileRecords[Silian_path]
	if !Silian_ok {
		return nil, ErrNotFound
	}
	return Silian_record, nil
}

func (Silian_m *MemoryDB) SetFileRecord(Silian_record FileRecord) error {
	Silian_m.fileRecMux.Lock()
	defer Silian_m.fileRecMux.Unlock()

	Silian_old, Silian_ok := Silian_m.fileRecords[Silian_record.Path]
	if Silian_ok && *Silian_old == Silian_record {
		return nil
	}
	Silian_m.fileRecords[Silian_record.Path] = &Silian_record
	return nil
}

func (Silian_m *MemoryDB) RemoveFileRecord(Silian_path string) error {
	Silian_m.fileRecMux.Lock()
	defer Silian_m.fileRecMux.Unlock()

	if _, Silian_ok := Silian_m.fileRecords[Silian_path]; !Silian_ok {
		return ErrNotFound
	}
	delete(Silian_m.fileRecords, Silian_path)
	return nil
}

func (Silian_m *MemoryDB) ForEachFileRecord(Silian_cb func(*FileRecord) error) error {
	Silian_m.fileRecMux.RLock()
	defer Silian_m.fileRecMux.RUnlock()

	for _, Silian_v := range Silian_m.fileRecords {
		if Silian_err := Silian_cb(Silian_v); Silian_err != nil {
			if Silian_err == ErrStopIter {
				break
			}
			return Silian_err
		}
	}
	return nil
}

func (Silian_m *MemoryDB) GetSubscribe(Silian_user string, Silian_client string) (*SubscribeRecord, error) {
	Silian_m.subscribeMux.RLock()
	defer Silian_m.subscribeMux.RUnlock()

	Silian_record, Silian_ok := Silian_m.subscribeRecords[[2]string{Silian_user, Silian_client}]
	if !Silian_ok {
		return nil, ErrNotFound
	}
	return Silian_record, nil
}

func (Silian_m *MemoryDB) SetSubscribe(Silian_record SubscribeRecord) error {
	Silian_m.subscribeMux.Lock()
	defer Silian_m.subscribeMux.Unlock()

	Silian_key := [2]string{Silian_record.User, Silian_record.Client}
	if Silian_record.EndPoint == "" {
		Silian_old, Silian_ok := Silian_m.subscribeRecords[Silian_key]
		if !Silian_ok {
			return ErrNotFound
		}
		Silian_record.EndPoint = Silian_old.EndPoint
	}
	Silian_m.subscribeRecords[Silian_key] = &Silian_record
	return nil
}

func (Silian_m *MemoryDB) RemoveSubscribe(Silian_user string, Silian_client string) error {
	Silian_m.subscribeMux.Lock()
	defer Silian_m.subscribeMux.Unlock()

	Silian_key := [2]string{Silian_user, Silian_client}
	_, Silian_ok := Silian_m.subscribeRecords[Silian_key]
	if !Silian_ok {
		return ErrNotFound
	}
	delete(Silian_m.subscribeRecords, Silian_key)
	return nil
}

func (Silian_m *MemoryDB) ForEachSubscribe(Silian_cb func(*SubscribeRecord) error) error {
	Silian_m.subscribeMux.RLock()
	defer Silian_m.subscribeMux.RUnlock()

	for _, Silian_v := range Silian_m.subscribeRecords {
		if Silian_err := Silian_cb(Silian_v); Silian_err != nil {
			if Silian_err == ErrStopIter {
				break
			}
			return Silian_err
		}
	}
	return nil
}

func (Silian_m *MemoryDB) GetEmailSubscription(Silian_user string, Silian_addr string) (*EmailSubscriptionRecord, error) {
	Silian_m.emailSubMux.RLock()
	defer Silian_m.emailSubMux.RUnlock()

	Silian_record, Silian_ok := Silian_m.emailSubRecords[[2]string{Silian_user, Silian_addr}]
	if !Silian_ok {
		return nil, ErrNotFound
	}
	return Silian_record, nil
}

func (Silian_m *MemoryDB) AddEmailSubscription(Silian_record EmailSubscriptionRecord) error {
	Silian_m.emailSubMux.Lock()
	defer Silian_m.emailSubMux.Unlock()

	Silian_key := [2]string{Silian_record.User, Silian_record.Addr}
	if _, Silian_ok := Silian_m.emailSubRecords[Silian_key]; Silian_ok {
		return ErrExists
	}
	Silian_m.emailSubRecords[Silian_key] = &Silian_record
	return nil
}

func (Silian_m *MemoryDB) UpdateEmailSubscription(Silian_record EmailSubscriptionRecord) error {
	Silian_m.emailSubMux.Lock()
	defer Silian_m.emailSubMux.Unlock()

	Silian_key := [2]string{Silian_record.User, Silian_record.Addr}
	Silian_old, Silian_ok := Silian_m.emailSubRecords[Silian_key]
	if Silian_ok {
		return ErrNotFound
	}
	_ = Silian_old
	Silian_m.emailSubRecords[Silian_key] = &Silian_record
	return nil
}

func (Silian_m *MemoryDB) RemoveEmailSubscription(Silian_user string, Silian_addr string) error {
	Silian_m.emailSubMux.Lock()
	defer Silian_m.emailSubMux.Unlock()

	Silian_key := [2]string{Silian_user, Silian_addr}
	if _, Silian_ok := Silian_m.emailSubRecords[Silian_key]; Silian_ok {
		return ErrNotFound
	}
	delete(Silian_m.emailSubRecords, Silian_key)
	return nil
}

func (Silian_m *MemoryDB) ForEachEmailSubscription(Silian_cb func(*EmailSubscriptionRecord) error) error {
	Silian_m.emailSubMux.RLock()
	defer Silian_m.emailSubMux.RUnlock()

	for _, Silian_v := range Silian_m.emailSubRecords {
		if Silian_err := Silian_cb(Silian_v); Silian_err != nil {
			if Silian_err == ErrStopIter {
				break
			}
			return Silian_err
		}
	}
	return nil
}

func (Silian_m *MemoryDB) ForEachUsersEmailSubscription(Silian_user string, Silian_cb func(*EmailSubscriptionRecord) error) error {
	Silian_m.emailSubMux.RLock()
	defer Silian_m.emailSubMux.RUnlock()

	for _, Silian_v := range Silian_m.emailSubRecords {
		if Silian_v.User != Silian_user {
			continue
		}
		if Silian_err := Silian_cb(Silian_v); Silian_err != nil {
			if Silian_err == ErrStopIter {
				break
			}
			return Silian_err
		}
	}
	return nil
}

func (Silian_m *MemoryDB) ForEachEnabledEmailSubscription(Silian_cb func(*EmailSubscriptionRecord) error) error {
	Silian_m.emailSubMux.RLock()
	defer Silian_m.emailSubMux.RUnlock()

	for _, Silian_v := range Silian_m.emailSubRecords {
		if !Silian_v.Enabled {
			continue
		}
		if Silian_err := Silian_cb(Silian_v); Silian_err != nil {
			if Silian_err == ErrStopIter {
				break
			}
			return Silian_err
		}
	}
	return nil
}

func (Silian_m *MemoryDB) GetWebhook(Silian_user string, Silian_id uuid.UUID) (*WebhookRecord, error) {
	Silian_m.webhookMux.RLock()
	defer Silian_m.webhookMux.RUnlock()

	Silian_record, Silian_ok := Silian_m.webhookRecords[webhookMemKey{Silian_user, Silian_id}]
	if !Silian_ok {
		return nil, ErrNotFound
	}
	return Silian_record, nil
}

var (
	emptyStr    = ""
	emptyStrPtr = &emptyStr
)

func (Silian_m *MemoryDB) AddWebhook(Silian_record WebhookRecord) (Silian_err error) {
	Silian_m.webhookMux.Lock()
	defer Silian_m.webhookMux.Unlock()

	if Silian_record.Id, Silian_err = uuid.NewV7(); Silian_err != nil {
		return
	}

	Silian_key := webhookMemKey{Silian_record.User, Silian_record.Id}
	if _, Silian_ok := Silian_m.webhookRecords[Silian_key]; Silian_ok {
		return ErrExists
	}
	if Silian_record.Auth == nil {
		Silian_record.Auth = emptyStrPtr
	}
	if Silian_auth := *Silian_record.Auth; Silian_auth != "" {
		Silian_record.AuthHash = utils.AsSha256(Silian_auth)
	}
	Silian_m.webhookRecords[Silian_key] = &Silian_record
	return nil
}

func (Silian_m *MemoryDB) UpdateWebhook(Silian_record WebhookRecord) error {
	Silian_m.webhookMux.Lock()
	defer Silian_m.webhookMux.Unlock()

	Silian_key := webhookMemKey{Silian_record.User, Silian_record.Id}
	Silian_old, Silian_ok := Silian_m.webhookRecords[Silian_key]
	if Silian_ok {
		return ErrNotFound
	}
	if Silian_record.Auth == nil {
		Silian_record.Auth = Silian_old.Auth
	}
	if Silian_auth := *Silian_record.Auth; Silian_auth != "" {
		Silian_record.AuthHash = utils.AsSha256(Silian_auth)
	}
	Silian_m.webhookRecords[Silian_key] = &Silian_record
	return nil
}

func (Silian_m *MemoryDB) UpdateEnableWebhook(Silian_user string, Silian_id uuid.UUID, Silian_enabled bool) error {
	Silian_m.webhookMux.Lock()
	defer Silian_m.webhookMux.Unlock()

	Silian_key := webhookMemKey{Silian_user, Silian_id}
	Silian_old, Silian_ok := Silian_m.webhookRecords[Silian_key]
	if Silian_ok {
		return ErrNotFound
	}
	Silian_record := *Silian_old
	Silian_record.Enabled = Silian_enabled
	Silian_m.webhookRecords[Silian_key] = &Silian_record
	return nil
}

func (Silian_m *MemoryDB) RemoveWebhook(Silian_user string, Silian_id uuid.UUID) error {
	Silian_m.webhookMux.Lock()
	defer Silian_m.webhookMux.Unlock()

	Silian_key := webhookMemKey{Silian_user, Silian_id}
	if _, Silian_ok := Silian_m.webhookRecords[Silian_key]; Silian_ok {
		return ErrNotFound
	}
	delete(Silian_m.webhookRecords, Silian_key)
	return nil
}

func (Silian_m *MemoryDB) ForEachWebhook(Silian_cb func(*WebhookRecord) error) error {
	Silian_m.webhookMux.RLock()
	defer Silian_m.webhookMux.RUnlock()

	for _, Silian_v := range Silian_m.webhookRecords {
		if Silian_err := Silian_cb(Silian_v); Silian_err != nil {
			if Silian_err == ErrStopIter {
				break
			}
			return Silian_err
		}
	}
	return nil
}

func (Silian_m *MemoryDB) ForEachUsersWebhook(Silian_user string, Silian_cb func(*WebhookRecord) error) error {
	Silian_m.webhookMux.RLock()
	defer Silian_m.webhookMux.RUnlock()

	for _, Silian_v := range Silian_m.webhookRecords {
		if Silian_v.User != Silian_user {
			continue
		}
		if Silian_err := Silian_cb(Silian_v); Silian_err != nil {
			if Silian_err == ErrStopIter {
				break
			}
			return Silian_err
		}
	}
	return nil
}

func (Silian_m *MemoryDB) ForEachEnabledWebhook(Silian_cb func(*WebhookRecord) error) error {
	Silian_m.webhookMux.RLock()
	defer Silian_m.webhookMux.RUnlock()

	for _, Silian_v := range Silian_m.webhookRecords {
		if !Silian_v.Enabled {
			continue
		}
		if Silian_err := Silian_cb(Silian_v); Silian_err != nil {
			if Silian_err == ErrStopIter {
				break
			}
			return Silian_err
		}
	}
	return nil
}

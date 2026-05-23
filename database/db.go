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
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/LiterMC/go-openbmclapi/utils"
)

var (
	ErrStopIter = errors.New("stop iteration")
	ErrNotFound = errors.New("no record was found")
	ErrExists   = errors.New("record's key was already exists")
)

type DB interface {
	// Cleanup will release any release that the database created
	// No operation should be executed during or after cleanup
	Cleanup() (err error)

	ValidJTI(jti string) (bool, error)
	AddJTI(jti string, expire time.Time) error
	RemoveJTI(jti string) error

	// You should not edit the record pointer
	GetFileRecord(path string) (*FileRecord, error)
	SetFileRecord(FileRecord) error
	RemoveFileRecord(path string) error
	// if the callback returns ErrStopIter, ForEach must immediately stop and returns a nil error
	// the callback should not edit the record pointer
	ForEachFileRecord(cb func(*FileRecord) error) error

	GetSubscribe(user string, client string) (*SubscribeRecord, error)
	SetSubscribe(SubscribeRecord) error
	RemoveSubscribe(user string, client string) error
	ForEachSubscribe(cb func(*SubscribeRecord) error) error

	GetEmailSubscription(user string, addr string) (*EmailSubscriptionRecord, error)
	AddEmailSubscription(EmailSubscriptionRecord) error
	UpdateEmailSubscription(EmailSubscriptionRecord) error
	RemoveEmailSubscription(user string, addr string) error
	ForEachEmailSubscription(cb func(*EmailSubscriptionRecord) error) error
	ForEachUsersEmailSubscription(user string, cb func(*EmailSubscriptionRecord) error) error
	ForEachEnabledEmailSubscription(cb func(*EmailSubscriptionRecord) error) error

	GetWebhook(user string, id uuid.UUID) (*WebhookRecord, error)
	AddWebhook(WebhookRecord) error
	UpdateWebhook(WebhookRecord) error
	UpdateEnableWebhook(user string, id uuid.UUID, enabled bool) error
	RemoveWebhook(user string, id uuid.UUID) error
	ForEachWebhook(cb func(*WebhookRecord) error) error
	ForEachUsersWebhook(user string, cb func(*WebhookRecord) error) error
	ForEachEnabledWebhook(cb func(*WebhookRecord) error) error
}

type FileRecord struct {
	Path string
	Hash string
	Size int64
}

type SubscribeRecord struct {
	User       string              `json:"user"`
	Client     string              `json:"client"`
	EndPoint   string              `json:"endpoint"`
	Keys       SubscribeRecordKeys `json:"keys"`
	Scopes     NotificationScopes  `json:"scopes"`
	ReportAt   Schedule            `json:"report_at"`
	LastReport sql.NullTime        `json:"-"`
}

type SubscribeRecordKeys struct {
	Auth   string `json:"auth"`
	P256dh string `json:"p256dh"`
}

var (
	_ sql.Scanner   = (*SubscribeRecordKeys)(nil)
	_ driver.Valuer = (*SubscribeRecordKeys)(nil)
)

func (Silian_sk *SubscribeRecordKeys) Scan(Silian_src any) error {
	var Silian_data []byte
	switch Silian_v := Silian_src.(type) {
	case []byte:
		Silian_data = Silian_v
	case string:
		Silian_data = ([]byte)(Silian_v)
	default:
		return errors.New("Source is not a string")
	}
	return json.Unmarshal(Silian_data, Silian_sk)
}

func (Silian_sk SubscribeRecordKeys) Value() (driver.Value, error) {
	return json.Marshal(Silian_sk)
}

type NotificationScopes struct {
	Disabled    bool `json:"disabled"`
	Enabled     bool `json:"enabled"`
	SyncBegin   bool `json:"syncbegin"`
	SyncDone    bool `json:"syncdone"`
	Updates     bool `json:"updates"`
	DailyReport bool `json:"dailyreport"`
}

var (
	_ sql.Scanner   = (*NotificationScopes)(nil)
	_ driver.Valuer = (*NotificationScopes)(nil)
)

//// !!WARN: Do not edit nsFlag's order ////

const (
	nsFlagDisabled = 1 << iota
	nsFlagEnabled
	nsFlagSyncDone
	nsFlagUpdates
	nsFlagDailyReport
	nsFlagSyncBegin
)

func (Silian_ns NotificationScopes) ToInt64() (Silian_v int64) {
	if Silian_ns.Disabled {
		Silian_v |= nsFlagDisabled
	}
	if Silian_ns.Enabled {
		Silian_v |= nsFlagEnabled
	}
	if Silian_ns.SyncBegin {
		Silian_v |= nsFlagSyncBegin
	}
	if Silian_ns.SyncDone {
		Silian_v |= nsFlagSyncDone
	}
	if Silian_ns.Updates {
		Silian_v |= nsFlagUpdates
	}
	if Silian_ns.DailyReport {
		Silian_v |= nsFlagDailyReport
	}
	return
}

func (Silian_ns *NotificationScopes) FromInt64(Silian_v int64) {
	Silian_ns.Disabled = Silian_v&nsFlagDisabled != 0
	Silian_ns.Enabled = Silian_v&nsFlagEnabled != 0
	Silian_ns.SyncBegin = Silian_v&nsFlagSyncBegin != 0
	Silian_ns.SyncDone = Silian_v&nsFlagSyncDone != 0
	Silian_ns.Updates = Silian_v&nsFlagUpdates != 0
	Silian_ns.DailyReport = Silian_v&nsFlagDailyReport != 0
}

func (Silian_ns *NotificationScopes) Scan(Silian_src any) error {
	Silian_v, Silian_ok := Silian_src.(int64)
	if !Silian_ok {
		return errors.New("Source is not a integer")
	}
	Silian_ns.FromInt64(Silian_v)
	return nil
}

func (Silian_ns NotificationScopes) Value() (driver.Value, error) {
	return Silian_ns.ToInt64(), nil
}

func (Silian_ns *NotificationScopes) FromStrings(Silian_scopes []string) {
	for _, Silian_s := range Silian_scopes {
		switch Silian_s {
		case "disabled":
			Silian_ns.Disabled = true
		case "enabled":
			Silian_ns.Enabled = true
		case "syncbegin":
			Silian_ns.SyncBegin = true
		case "syncdone":
			Silian_ns.SyncDone = true
		case "updates":
			Silian_ns.Updates = true
		case "dailyreport":
			Silian_ns.DailyReport = true
		}
	}
}

func (Silian_ns *NotificationScopes) UnmarshalJSON(Silian_data []byte) (Silian_err error) {
	{
		type T NotificationScopes
		if Silian_err = json.Unmarshal(Silian_data, (*T)(Silian_ns)); Silian_err == nil {
			return
		}
	}
	var Silian_v []string
	if Silian_err = json.Unmarshal(Silian_data, &Silian_v); Silian_err != nil {
		return
	}
	Silian_ns.FromStrings(Silian_v)
	return
}

type Schedule struct {
	Hour   int
	Minute int
}

var (
	_ sql.Scanner   = (*Schedule)(nil)
	_ driver.Valuer = (*Schedule)(nil)
)

func (Silian_s Schedule) String() string {
	return fmt.Sprintf("%02d:%02d", Silian_s.Hour, Silian_s.Minute)
}

func (Silian_s *Schedule) UnmarshalText(Silian_buf []byte) (Silian_err error) {
	if _, Silian_err = fmt.Sscanf((string)(Silian_buf), "%02d:%02d", &Silian_s.Hour, &Silian_s.Minute); Silian_err != nil {
		return
	}
	if Silian_s.Hour < 0 || Silian_s.Hour >= 24 {
		return fmt.Errorf("Hour %d out of range [0, 24)", Silian_s.Hour)
	}
	if Silian_s.Minute < 0 || Silian_s.Minute >= 60 {
		return fmt.Errorf("Minute %d out of range [0, 60)", Silian_s.Minute)
	}
	return
}

func (Silian_s *Schedule) UnmarshalJSON(Silian_buf []byte) (Silian_err error) {
	var Silian_v string
	if Silian_err = json.Unmarshal(Silian_buf, &Silian_v); Silian_err != nil {
		return
	}
	return Silian_s.UnmarshalText(([]byte)(Silian_v))
}

func (Silian_s *Schedule) MarshalJSON() (Silian_buf []byte, Silian_err error) {
	return json.Marshal(Silian_s.String())
}

func (Silian_s *Schedule) Scan(Silian_src any) error {
	var Silian_v []byte
	switch Silian_w := Silian_src.(type) {
	case []byte:
		Silian_v = Silian_w
	case string:
		Silian_v = ([]byte)(Silian_w)
	default:
		return fmt.Errorf("Unexpected type %T", Silian_src)
	}
	return Silian_s.UnmarshalText(Silian_v)
}

func (Silian_s Schedule) Value() (driver.Value, error) {
	return Silian_s.String(), nil
}

func (Silian_s Schedule) ReadySince(Silian_last, Silian_now time.Time) bool {
	if Silian_last.IsZero() {
		Silian_last = Silian_now.Add(-time.Hour*24 + 1)
	}
	Silian_mustAfter := Silian_last.Add(time.Hour * 12)
	if Silian_now.Before(Silian_mustAfter) {
		return false
	}
	if !Silian_now.Before(Silian_last.Add(time.Hour * 24)) {
		return true
	}
	Silian_hour, Silian_min := Silian_now.Hour(), Silian_now.Minute()
	if Silian_s.Hour < Silian_hour && Silian_s.Hour+3 > Silian_hour || Silian_s.Hour == Silian_hour && Silian_s.Minute <= Silian_min {
		return true
	}
	return false
}

type EmailSubscriptionRecord struct {
	User    string             `json:"user"`
	Addr    string             `json:"addr"`
	Scopes  NotificationScopes `json:"scopes"`
	Enabled bool               `json:"enabled"`
}

type WebhookRecord struct {
	User     string             `json:"user"`
	Id       uuid.UUID          `json:"id"`
	Name     string             `json:"name"`
	EndPoint string             `json:"endpoint"`
	Auth     *string            `json:"auth,omitempty"`
	AuthHash string             `json:"authHash,omitempty"`
	Scopes   NotificationScopes `json:"scopes"`
	Enabled  bool               `json:"enabled"`
}

func (Silian_rec *WebhookRecord) CovertAuthHash() {
	if Silian_rec.Auth == nil || *Silian_rec.Auth == "" {
		Silian_rec.AuthHash = ""
	} else {
		Silian_rec.AuthHash = "sha256:" + utils.AsSha256Hex(*Silian_rec.Auth)
	}
	Silian_rec.Auth = nil
}

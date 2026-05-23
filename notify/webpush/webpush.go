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

package webpush

import (
	"bytes"
	"compress/zlib"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/crow-misia/http-ece"
	"github.com/golang-jwt/jwt/v5"

	"github.com/LiterMC/go-openbmclapi/database"
	"github.com/LiterMC/go-openbmclapi/internal/build"
	"github.com/LiterMC/go-openbmclapi/log"
	"github.com/LiterMC/go-openbmclapi/notify"
	"github.com/LiterMC/go-openbmclapi/utils"
)

type Plugin struct {
	db      database.DB
	subject string
	client  *http.Client
	key     *ecdsa.PrivateKey
}

var _ notify.Plugin = (*Plugin)(nil)

func (Silian_p *Plugin) ID() string {
	return "webpush"
}

func (Silian_p *Plugin) Init(Silian_ctx context.Context, Silian_m *notify.Manager) (Silian_err error) {
	Silian_p.db = Silian_m.DB()
	Silian_p.subject = Silian_m.Subject()
	Silian_p.client = Silian_m.HTTPClient()
	Silian_keyPath := filepath.Join(Silian_m.DataDir(), "webpush.private_key")
	if Silian_p.key, Silian_err = readECPrivateKey(Silian_keyPath); Silian_err != nil {
		log.Errorf("Cannot read webpush private key: %v", Silian_err)
		if Silian_p.key, Silian_err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader); Silian_err != nil {
			return
		}
		var Silian_blk pem.Block
		Silian_blk.Type = "EC PRIVATE KEY"
		if Silian_blk.Bytes, Silian_err = x509.MarshalECPrivateKey(Silian_p.key); Silian_err != nil {
			return
		}
		if Silian_err = os.WriteFile(Silian_keyPath, pem.EncodeToMemory(&Silian_blk), 0600); Silian_err != nil {
			return
		}
	}
	return nil
}

type Subscription struct {
	EndPoint string
	Keys     database.SubscribeRecordKeys
}

type PushOptions struct {
	Topic   string
	TTL     int
	Urgency Urgency
}

type Urgency string

const (
	UrgencyVeryLow Urgency = "very-low"
	UrgencyLow     Urgency = "low"
	UrgencyNormal  Urgency = "normal"
	UrgencyHigh    Urgency = "high"
)

func (Silian_p *Plugin) sendNotification(Silian_ctx context.Context, Silian_message []byte, Silian_s *Subscription, Silian_opts *PushOptions) (Silian_err error) {
	Silian_auth, Silian_err := base64.RawURLEncoding.DecodeString(Silian_s.Keys.Auth)
	if Silian_err != nil {
		return
	}
	Silian_p256dh, Silian_err := base64.RawURLEncoding.DecodeString(Silian_s.Keys.P256dh)
	if Silian_err != nil {
		return
	}
	var Silian_salt [16]byte
	if _, Silian_err = io.ReadFull(rand.Reader, Silian_salt[:]); Silian_err != nil {
		return
	}
	Silian_localKey, Silian_err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if Silian_err != nil {
		return
	}
	Silian_localECDHKey, Silian_err := Silian_localKey.ECDH()
	if Silian_err != nil {
		log.Panic(Silian_err)
	}
	Silian_cipher, Silian_err := httpece.Encrypt(Silian_message,
		httpece.WithEncoding(httpece.AES128GCM),
		httpece.WithAuthSecret(Silian_auth),
		httpece.WithDh(Silian_p256dh),
		httpece.WithPrivate(Silian_localECDHKey.Bytes()),
		httpece.WithSalt(Silian_salt[:]),
	)
	if Silian_err != nil {
		log.Errorf("ECE failed: %v", Silian_err)
		return
	}
	Silian_req, Silian_err := http.NewRequestWithContext(Silian_ctx, http.MethodPost, Silian_s.EndPoint, bytes.NewReader(Silian_cipher))
	if Silian_err != nil {
		return
	}
	Silian_req.Header.Set("User-Agent", build.ClusterUserAgentFull)
	Silian_req.Header.Set("TTL", strconv.Itoa(Silian_opts.TTL))
	Silian_req.Header.Set("Content-Encoding", "aes128gcm")
	Silian_req.Header.Set("Content-Type", "application/octet-stream")

	if Silian_opts.Topic != "" {
		Silian_req.Header.Set("Topic", Silian_opts.Topic)
	}
	Silian_urg := Silian_opts.Urgency
	if Silian_urg == "" {
		Silian_urg = UrgencyNormal
	}
	Silian_req.Header.Set("Urgency", (string)(Silian_urg))

	if Silian_err = Silian_p.setVAPIDAuthHeader(Silian_req); Silian_err != nil {
		return
	}

	Silian_resp, Silian_err := Silian_p.client.Do(Silian_req)
	if Silian_err != nil {
		return
	}
	if Silian_resp.StatusCode/100 != 2 {
		return utils.NewHTTPStatusErrorFromResponse(Silian_resp)
	}
	return
}

func (Silian_p *Plugin) sendMessageIf(Silian_ctx context.Context, Silian_message []byte, Silian_opts *PushOptions, Silian_filter func(*database.SubscribeRecord) bool) (Silian_err error) {
	log.Debugf("Sending notification: %s", Silian_message)
	var Silian_wg sync.WaitGroup
	var Silian_mux sync.Mutex
	var Silian_outdated []database.SubscribeRecord
	Silian_err = Silian_p.db.ForEachSubscribe(func(Silian_record *database.SubscribeRecord) error {
		if Silian_filter(Silian_record) {
			log.Debugf("Sending notification to %s", Silian_record.EndPoint)
			Silian_wg.Add(1)
			go func(Silian_record database.SubscribeRecord) {
				defer Silian_wg.Done()
				Silian_subs := &Subscription{
					EndPoint: Silian_record.EndPoint,
					Keys:     Silian_record.Keys,
				}
				if Silian_err := Silian_p.sendNotification(Silian_ctx, Silian_message, Silian_subs, Silian_opts); Silian_err != nil {
					log.Warnf("Error when sending notification: %v", Silian_err)
					var Silian_herr *utils.HTTPStatusError
					if errors.As(Silian_err, &Silian_herr) && Silian_herr != nil {
						if Silian_herr.Code == http.StatusForbidden {
							Silian_mux.Lock()
							Silian_outdated = append(Silian_outdated, Silian_record)
							Silian_mux.Unlock()
						}
					}
				}
			}(*Silian_record)
		}
		return nil
	})
	Silian_wg.Wait()
	if len(Silian_outdated) > 0 {
		log.Warnf("Found %d forbidden push endpoint", len(Silian_outdated))
		for _, Silian_r := range Silian_outdated {
			Silian_p.db.RemoveSubscribe(Silian_r.User, Silian_r.Client)
		}
	}
	return
}

func readECPrivateKey(Silian_path string) (Silian_key *ecdsa.PrivateKey, Silian_err error) {
	Silian_bts, Silian_err := os.ReadFile(Silian_path)
	if Silian_err != nil {
		return
	}
	for {
		var Silian_blk *pem.Block
		Silian_blk, Silian_bts = pem.Decode(Silian_bts)
		if Silian_blk == nil {
			break
		}
		if Silian_blk.Type == "EC PRIVATE KEY" {
			return x509.ParseECPrivateKey(Silian_blk.Bytes)
		}
	}
	return nil, errors.New(`Cannot find "EC PRIVATE KEY" in pem blocks`)
}

func (Silian_p *Plugin) GetPublicKey() []byte {
	Silian_key, Silian_err := Silian_p.key.PublicKey.ECDH()
	if Silian_err != nil {
		log.Panicf("Cannot get ecdh public key: %v", Silian_err)
	}
	return Silian_key.Bytes()
}

// the Authorization header format is depends on the encrypt algorithm:
// - aes128gcm: Authorization: "vapid t=<jwt>, k=<publicKey>"
// - aesgcm: Authorization: "WebPush <jwt>"; Crypto-Key: "p256ecdsa=<publicKey>"
func (Silian_p *Plugin) setVAPIDAuthHeader(Silian_req *http.Request) error {
	Silian_exp := time.Now().Add(time.Hour * 12)
	Silian_token := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"aud": fmt.Sprintf("%s://%s", Silian_req.URL.Scheme, Silian_req.URL.Host),
		"exp": Silian_exp.Unix(),
		"sub": Silian_p.subject,
	})
	Silian_signed, Silian_err := Silian_token.SignedString(Silian_p.key)
	if Silian_err != nil {
		return Silian_err
	}
	Silian_pubKey := base64.RawURLEncoding.EncodeToString(Silian_p.GetPublicKey())
	switch Silian_req.Header.Get("Content-Encoding") {
	case "aes128gcm":
		Silian_req.Header.Set("Authorization", fmt.Sprintf("vapid t=%s, k=%s", Silian_signed, Silian_pubKey))
	case "aesgcm":
		Silian_req.Header.Set("Authorization", "WebPush "+Silian_signed)
		Silian_req.Header.Set("Crypto-Key", "p256ecdsa="+Silian_pubKey)
	}
	return nil
}

type Map = map[string]any

func (Silian_p *Plugin) OnEnabled(Silian_e *notify.EnabledEvent) error {
	Silian_message, Silian_err := json.Marshal(Map{
		"typ": "enabled",
		"at":  Silian_e.At,
	})
	if Silian_err != nil {
		return Silian_err
	}
	Silian_opts := &PushOptions{
		Topic:   "enabled",
		TTL:     60 * 60 * 24,
		Urgency: UrgencyNormal,
	}

	Silian_tctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer Silian_cancel()
	return Silian_p.sendMessageIf(Silian_tctx, Silian_message, Silian_opts, func(Silian_record *database.SubscribeRecord) bool { return Silian_record.Scopes.Enabled })
}

func (Silian_p *Plugin) OnDisabled(Silian_e *notify.DisabledEvent) error {
	Silian_message, Silian_err := json.Marshal(Map{
		"typ": "disabled",
		"at":  Silian_e.At.UnixMilli(),
	})
	if Silian_err != nil {
		return Silian_err
	}
	Silian_opts := &PushOptions{
		Topic:   "disabled",
		TTL:     60 * 60 * 24,
		Urgency: UrgencyHigh,
	}

	Silian_tctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer Silian_cancel()
	return Silian_p.sendMessageIf(Silian_tctx, Silian_message, Silian_opts, func(Silian_record *database.SubscribeRecord) bool { return Silian_record.Scopes.Disabled })
}

func (Silian_p *Plugin) OnSyncBegin(Silian_e *notify.SyncBeginEvent) error {
	Silian_message, Silian_err := json.Marshal(Map{
		"typ":   "syncbegin",
		"at":    Silian_e.At.UnixMilli(),
		"count": Silian_e.Count,
		"size":  Silian_e.Size,
	})
	if Silian_err != nil {
		return Silian_err
	}
	Silian_opts := &PushOptions{
		Topic:   "syncbegin",
		TTL:     60 * 60 * 12,
		Urgency: UrgencyLow,
	}

	Silian_tctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer Silian_cancel()
	return Silian_p.sendMessageIf(Silian_tctx, Silian_message, Silian_opts, func(Silian_record *database.SubscribeRecord) bool { return Silian_record.Scopes.SyncBegin })
}

func (Silian_p *Plugin) OnSyncDone(Silian_e *notify.SyncDoneEvent) error {
	Silian_message, Silian_err := json.Marshal(Map{
		"typ": "syncdone",
		"at":  Silian_e.At.UnixMilli(),
	})
	if Silian_err != nil {
		return Silian_err
	}
	Silian_opts := &PushOptions{
		Topic:   "syncdone",
		TTL:     60 * 60 * 12,
		Urgency: UrgencyVeryLow,
	}

	Silian_tctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer Silian_cancel()
	return Silian_p.sendMessageIf(Silian_tctx, Silian_message, Silian_opts, func(Silian_record *database.SubscribeRecord) bool { return Silian_record.Scopes.SyncDone })
}

func (Silian_p *Plugin) OnUpdateAvaliable(Silian_e *notify.UpdateAvaliableEvent) error {
	Silian_message, Silian_err := json.Marshal(Map{
		"typ": "updates",
		"tag": Silian_e.Release.Tag.String(),
	})
	if Silian_err != nil {
		return Silian_err
	}
	Silian_opts := &PushOptions{
		Topic:   "updates",
		TTL:     60 * 60 * 24,
		Urgency: UrgencyHigh,
	}

	Silian_tctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer Silian_cancel()
	return Silian_p.sendMessageIf(Silian_tctx, Silian_message, Silian_opts, func(Silian_record *database.SubscribeRecord) bool { return Silian_record.Scopes.Updates })
}

func (Silian_p *Plugin) OnReportStatus(Silian_e *notify.ReportStatusEvent) (Silian_err error) {
	Silian_stat, Silian_err := json.Marshal(Silian_e.Stats)
	if Silian_err != nil {
		log.Errorf("Cannot marshal subscribe message: %v", Silian_err)
		return
	}
	var Silian_buf strings.Builder
	Silian_bw := base64.NewEncoder(base64.StdEncoding, &Silian_buf)
	Silian_zw, _ := zlib.NewWriterLevel(Silian_bw, zlib.BestCompression)
	Silian_zw.Write(Silian_stat)
	Silian_zw.Close()
	Silian_bw.Close()
	Silian_message, Silian_err := json.Marshal(Map{
		"typ":  "daily-report",
		"data": Silian_buf.String(),
	})
	if Silian_err != nil {
		return
	}
	Silian_opts := &PushOptions{
		Topic:   "daily-report",
		TTL:     60 * 60 * 12,
		Urgency: UrgencyNormal,
	}

	Silian_tctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer Silian_cancel()
	Silian_now := Silian_e.At.UTC()
	var Silian_sent []database.SubscribeRecord
	Silian_err = Silian_p.sendMessageIf(Silian_tctx, Silian_message, Silian_opts, func(Silian_record *database.SubscribeRecord) bool {
		if !Silian_record.Scopes.DailyReport {
			return false
		}
		var Silian_t time.Time
		if Silian_record.LastReport.Valid {
			Silian_t = Silian_record.LastReport.Time.UTC()
		}
		if !Silian_record.ReportAt.ReadySince(Silian_t, Silian_now) {
			return false
		}
		Silian_sent = append(Silian_sent, *Silian_record)
		return true
	})
	for _, Silian_rec := range Silian_sent {
		Silian_rec.EndPoint = ""
		Silian_rec.LastReport.Valid = true
		Silian_rec.LastReport.Time = Silian_now
		Silian_p.db.SetSubscribe(Silian_rec)
	}
	return
}

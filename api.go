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
	"compress/gzip"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"runtime/pprof"
	// "github.com/gorilla/websocket"
	"github.com/google/uuid"

	"github.com/LiterMC/go-openbmclapi/database"
	"github.com/LiterMC/go-openbmclapi/internal/build"
	"github.com/LiterMC/go-openbmclapi/limited"
	"github.com/LiterMC/go-openbmclapi/log"
	"github.com/LiterMC/go-openbmclapi/notify"
	"github.com/LiterMC/go-openbmclapi/utils"
)

const (
	clientIdCookieName = "_id"

	clientIdKey = "go-openbmclapi.cluster.client.id"
)

func apiGetClientId(Silian_req *http.Request) (Silian_id string) {
	return Silian_req.Context().Value(clientIdKey).(string)
}

func (Silian_cr *Cluster) cliIdHandle(Silian_next http.Handler) http.Handler {
	return (http.HandlerFunc)(func(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
		var Silian_id string
		if Silian_cid, _ := Silian_req.Cookie(clientIdCookieName); Silian_cid != nil {
			Silian_id = Silian_cid.Value
		} else {
			var Silian_err error
			Silian_id, Silian_err = utils.GenRandB64(16)
			if Silian_err != nil {
				http.Error(Silian_rw, "cannot generate random number", http.StatusInternalServerError)
				return
			}
			http.SetCookie(Silian_rw, &http.Cookie{
				Name:     clientIdCookieName,
				Value:    Silian_id,
				Expires:  time.Now().Add(time.Hour * 24 * 365 * 16),
				Secure:   true,
				HttpOnly: true,
			})
		}
		Silian_req = Silian_req.WithContext(context.WithValue(Silian_req.Context(), clientIdKey, utils.AsSha256(Silian_id)))
		Silian_next.ServeHTTP(Silian_rw, Silian_req)
	})
}

func (Silian_cr *Cluster) authMiddleware(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_next http.Handler) {
	Silian_cli := apiGetClientId(Silian_req)

	Silian_ctx := Silian_req.Context()

	var (
		Silian_id  string
		Silian_uid string
		Silian_err error
	)
	if Silian_req.Method == http.MethodGet {
		if Silian_tk := Silian_req.URL.Query().Get("_t"); Silian_tk != "" {
			Silian_path := GetRequestRealPath(Silian_req)
			if Silian_id, Silian_uid, Silian_err = Silian_cr.verifyAPIToken(Silian_cli, Silian_tk, Silian_path, Silian_req.URL.Query()); Silian_err == nil {
				Silian_ctx = context.WithValue(Silian_ctx, tokenTypeKey, tokenTypeAPI)
			}
		}
	}
	if Silian_id == "" {
		Silian_auth := Silian_req.Header.Get("Authorization")
		Silian_tk, Silian_ok := strings.CutPrefix(Silian_auth, "Bearer ")
		if !Silian_ok {
			if Silian_err == nil {
				Silian_err = ErrUnsupportAuthType
			}
		} else if Silian_id, Silian_uid, Silian_err = Silian_cr.verifyAuthToken(Silian_cli, Silian_tk); Silian_err != nil {
			Silian_id = ""
		} else {
			Silian_ctx = context.WithValue(Silian_ctx, tokenTypeKey, tokenTypeAuth)
		}
	}
	if Silian_id != "" {
		Silian_ctx = context.WithValue(Silian_ctx, loggedUserKey, Silian_uid)
		Silian_ctx = context.WithValue(Silian_ctx, tokenIdKey, Silian_id)
		Silian_req = Silian_req.WithContext(Silian_ctx)
	}
	Silian_next.ServeHTTP(Silian_rw, Silian_req)
}

func (Silian_cr *Cluster) apiAuthHandle(Silian_next http.Handler) http.Handler {
	return (http.HandlerFunc)(func(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
		if Silian_req.Context().Value(tokenTypeKey) == nil {
			writeJson(Silian_rw, http.StatusUnauthorized, Map{
				"error": "403 Unauthorized",
			})
			return
		}
		Silian_next.ServeHTTP(Silian_rw, Silian_req)
	})
}

func (Silian_cr *Cluster) apiAuthHandleFunc(Silian_next http.HandlerFunc) http.Handler {
	return Silian_cr.apiAuthHandle(Silian_next)
}

func (Silian_cr *Cluster) initAPIv0() http.Handler {
	Silian_mux := http.NewServeMux()
	Silian_mux.HandleFunc("/", func(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
		writeJson(Silian_rw, http.StatusNotFound, Map{
			"error": "404 not found",
			"path":  Silian_req.URL.Path,
		})
	})

	Silian_mux.HandleFunc("/ping", Silian_cr.apiV1Ping)
	Silian_mux.HandleFunc("/status", Silian_cr.apiV0Status)
	Silian_mux.Handle("/stat/", http.StripPrefix("/stat/", (http.HandlerFunc)(Silian_cr.apiV0Stat)))

	Silian_mux.HandleFunc("/challenge", Silian_cr.apiV1Challenge)
	Silian_mux.HandleFunc("/login", Silian_cr.apiV0Login)
	Silian_mux.Handle("/requestToken", Silian_cr.apiAuthHandleFunc(Silian_cr.apiV0RequestToken))
	Silian_mux.Handle("/logout", Silian_cr.apiAuthHandleFunc(Silian_cr.apiV1Logout))

	Silian_mux.HandleFunc("/log.io", Silian_cr.apiV1LogIO)
	Silian_mux.Handle("/pprof", Silian_cr.apiAuthHandleFunc(Silian_cr.apiV1Pprof))
	Silian_mux.HandleFunc("/subscribeKey", Silian_cr.apiV0SubscribeKey)
	Silian_mux.Handle("/subscribe", Silian_cr.apiAuthHandleFunc(Silian_cr.apiV0Subscribe))
	Silian_mux.Handle("/subscribe_email", Silian_cr.apiAuthHandleFunc(Silian_cr.apiV0SubscribeEmail))
	Silian_mux.Handle("/webhook", Silian_cr.apiAuthHandleFunc(Silian_cr.apiV0Webhook))

	Silian_mux.Handle("/log_files", Silian_cr.apiAuthHandleFunc(Silian_cr.apiV0LogFiles))
	Silian_mux.Handle("/log_file/", Silian_cr.apiAuthHandle(http.StripPrefix("/log_file/", (http.HandlerFunc)(Silian_cr.apiV0LogFile))))

	Silian_next := Silian_cr.apiRateLimiter.WrapHandler(Silian_mux)
	return (http.HandlerFunc)(func(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
		Silian_cr.authMiddleware(Silian_rw, Silian_req, Silian_next)
	})
}

func (Silian_cr *Cluster) initAPIv1() http.Handler {
	Silian_mux := http.NewServeMux()
	Silian_mux.HandleFunc("/", func(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
		writeJson(Silian_rw, http.StatusNotFound, Map{
			"error": "404 not found",
			"path":  Silian_req.URL.Path,
		})
	})

	Silian_mux.HandleFunc("/ping", Silian_cr.apiV1Ping)

	Silian_mux.HandleFunc("/challenge", Silian_cr.apiV1Challenge)
	Silian_mux.Handle("/logout", Silian_cr.apiAuthHandleFunc(Silian_cr.apiV1Logout))

	Silian_mux.HandleFunc("/log.io", Silian_cr.apiV1LogIO)
	Silian_mux.Handle("/pprof", Silian_cr.apiAuthHandleFunc(Silian_cr.apiV1Pprof))

	Silian_next := Silian_cr.apiRateLimiter.WrapHandler(Silian_mux)
	return (http.HandlerFunc)(func(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
		Silian_cr.authMiddleware(Silian_rw, Silian_req, Silian_next)
	})
}

func (Silian_cr *Cluster) apiV1Ping(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	if checkRequestMethodOrRejectWithJson(Silian_rw, Silian_req, http.MethodGet) {
		return
	}
	limited.SetSkipRateLimit(Silian_req)
	Silian_authed := getRequestTokenType(Silian_req) == tokenTypeAuth
	writeJson(Silian_rw, http.StatusOK, Map{
		"version": build.BuildVersion,
		"time":    time.Now().UnixMilli(),
		"authed":  Silian_authed,
	})
}

func (Silian_cr *Cluster) apiV0Status(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	if checkRequestMethodOrRejectWithJson(Silian_rw, Silian_req, http.MethodGet) {
		return
	}
	limited.SetSkipRateLimit(Silian_req)
	type syncData struct {
		Prog  int64 `json:"prog"`
		Total int64 `json:"total"`
	}
	type statusData struct {
		StartAt  time.Time     `json:"startAt"`
		Stats    *notify.Stats `json:"stats"`
		Enabled  bool          `json:"enabled"`
		IsSync   bool          `json:"isSync"`
		Sync     *syncData     `json:"sync,omitempty"`
		Storages []string      `json:"storages"`
	}
	Silian_storages := make([]string, len(Silian_cr.storageOpts))
	for Silian_i, Silian_opt := range Silian_cr.storageOpts {
		Silian_storages[Silian_i] = Silian_opt.Id
	}
	Silian_status := statusData{
		StartAt:  startTime,
		Stats:    &Silian_cr.stats,
		Enabled:  Silian_cr.enabled.Load(),
		IsSync:   Silian_cr.issync.Load(),
		Storages: Silian_storages,
	}
	if Silian_status.IsSync {
		Silian_status.Sync = &syncData{
			Prog:  Silian_cr.syncProg.Load(),
			Total: Silian_cr.syncTotal.Load(),
		}
	}
	writeJson(Silian_rw, http.StatusOK, &Silian_status)
}

func (Silian_cr *Cluster) apiV0Stat(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	if checkRequestMethodOrRejectWithJson(Silian_rw, Silian_req, http.MethodGet) {
		return
	}
	limited.SetSkipRateLimit(Silian_req)
	Silian_name := Silian_req.URL.Path
	if Silian_name == "" {
		Silian_rw.Header().Set("Cache-Control", "public, max-age=60")
		writeJson(Silian_rw, http.StatusOK, &Silian_cr.stats)
		return
	}
	Silian_data, Silian_err := Silian_cr.stats.MarshalSubStat(Silian_name)
	if Silian_err != nil {
		http.Error(Silian_rw, "Error when encoding response: "+Silian_err.Error(), http.StatusInternalServerError)
		return
	}
	Silian_rw.Header().Set("Cache-Control", "public, max-age=30")
	writeJson(Silian_rw, http.StatusOK, (json.RawMessage)(Silian_data))
}

func (Silian_cr *Cluster) apiV1Challenge(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	if checkRequestMethodOrRejectWithJson(Silian_rw, Silian_req, http.MethodGet) {
		return
	}
	Silian_cli := apiGetClientId(Silian_req)
	Silian_query := Silian_req.URL.Query()
	Silian_action := Silian_query.Get("action")
	Silian_token, Silian_err := Silian_cr.generateChallengeToken(Silian_cli, Silian_action)
	if Silian_err != nil {
		writeJson(Silian_rw, http.StatusInternalServerError, Map{
			"error":   "Cannot generate token",
			"message": Silian_err.Error(),
		})
		return
	}
	writeJson(Silian_rw, http.StatusOK, Map{
		"token": Silian_token,
	})
}

func (Silian_cr *Cluster) apiV0Login(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	if checkRequestMethodOrRejectWithJson(Silian_rw, Silian_req, http.MethodPost) {
		return
	}
	if !config.Dashboard.Enable {
		writeJson(Silian_rw, http.StatusServiceUnavailable, Map{
			"error": "dashboard is disabled in the config",
		})
		return
	}
	Silian_cli := apiGetClientId(Silian_req)

	type T = struct {
		User      string `json:"username"`
		Challenge string `json:"challenge"`
		Signature string `json:"signature"`
	}
	Silian_data, Silian_ok := parseRequestBody(Silian_rw, Silian_req, func(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_ct string, Silian_data *T) error {
		switch Silian_ct {
		case "application/x-www-form-urlencoded":
			Silian_data.User = Silian_req.PostFormValue("username")
			Silian_data.Challenge = Silian_req.PostFormValue("challenge")
			Silian_data.Signature = Silian_req.PostFormValue("signature")
			return nil
		default:
			return errUnknownContent
		}
	})
	if !Silian_ok {
		return
	}

	Silian_expectUsername, Silian_expectPassword := config.Dashboard.Username, config.Dashboard.Password
	if Silian_expectUsername == "" || Silian_expectPassword == "" {
		writeJson(Silian_rw, http.StatusUnauthorized, Map{
			"error": "The username or password was not set on the server",
		})
		return
	}

	if Silian_err := Silian_cr.verifyChallengeToken(Silian_cli, "login", Silian_data.Challenge); Silian_err != nil {
		writeJson(Silian_rw, http.StatusUnauthorized, Map{
			"error": "Invalid challenge",
		})
		return
	}
	Silian_expectPassword = utils.AsSha256Hex(Silian_expectPassword)
	Silian_expectSignature := utils.HMACSha256Hex(Silian_expectPassword, Silian_data.Challenge)
	if subtle.ConstantTimeCompare(([]byte)(Silian_expectUsername), ([]byte)(Silian_data.User)) == 0 ||
		subtle.ConstantTimeCompare(([]byte)(Silian_expectSignature), ([]byte)(Silian_data.Signature)) == 0 {
		writeJson(Silian_rw, http.StatusUnauthorized, Map{
			"error": "The username or password is incorrect",
		})
		return
	}
	Silian_token, Silian_err := Silian_cr.generateAuthToken(Silian_cli, Silian_data.User)
	if Silian_err != nil {
		writeJson(Silian_rw, http.StatusInternalServerError, Map{
			"error":   "Cannot generate token",
			"message": Silian_err.Error(),
		})
		return
	}
	writeJson(Silian_rw, http.StatusOK, Map{
		"token": Silian_token,
	})
}

func (Silian_cr *Cluster) apiV0RequestToken(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	if checkRequestMethodOrRejectWithJson(Silian_rw, Silian_req, http.MethodPost) {
		return
	}
	defer Silian_req.Body.Close()
	if getRequestTokenType(Silian_req) != tokenTypeAuth {
		writeJson(Silian_rw, http.StatusUnauthorized, Map{
			"error": "invalid authorization type",
		})
		return
	}

	var Silian_payload struct {
		Path  string            `json:"path"`
		Query map[string]string `json:"query,omitempty"`
	}
	if Silian_err := json.NewDecoder(Silian_req.Body).Decode(&Silian_payload); Silian_err != nil {
		writeJson(Silian_rw, http.StatusBadRequest, Map{
			"error":   "cannot decode payload in json format",
			"message": Silian_err.Error(),
		})
	}
	log.Debugf("payload: %#v", Silian_payload)
	if Silian_payload.Path == "" || Silian_payload.Path[0] != '/' {
		writeJson(Silian_rw, http.StatusBadRequest, Map{
			"error":   "path is invalid",
			"message": "'path' must be a non empty string which starts with '/'",
		})
		return
	}
	Silian_cli := apiGetClientId(Silian_req)
	Silian_user := getLoggedUser(Silian_req)
	Silian_token, Silian_err := Silian_cr.generateAPIToken(Silian_cli, Silian_user, Silian_payload.Path, Silian_payload.Query)
	if Silian_err != nil {
		writeJson(Silian_rw, http.StatusInternalServerError, Map{
			"error":   "cannot generate token",
			"message": Silian_err.Error(),
		})
		return
	}
	writeJson(Silian_rw, http.StatusOK, Map{
		"token": Silian_token,
	})
}

func (Silian_cr *Cluster) apiV1Logout(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	if checkRequestMethodOrRejectWithJson(Silian_rw, Silian_req, http.MethodPost) {
		return
	}
	limited.SetSkipRateLimit(Silian_req)
	Silian_tid := Silian_req.Context().Value(tokenIdKey).(string)
	Silian_cr.database.RemoveJTI(Silian_tid)
	Silian_rw.WriteHeader(http.StatusNoContent)
}

func (Silian_cr *Cluster) apiV1LogIO(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	Silian_addr, _ := Silian_req.Context().Value(RealAddrCtxKey).(string)

	Silian_conn, Silian_err := Silian_cr.wsUpgrader.Upgrade(Silian_rw, Silian_req, nil)
	if Silian_err != nil {
		log.Debugf("[log.io]: Websocket upgrade error: %v", Silian_err)
		http.Error(Silian_rw, Silian_err.Error(), http.StatusInternalServerError)
		return
	}
	defer Silian_conn.Close()

	Silian_cli := apiGetClientId(Silian_req)

	Silian_ctx, Silian_cancel := context.WithCancel(Silian_req.Context())
	defer Silian_cancel()

	Silian_conn.SetReadLimit(1024 * 4)
	Silian_pongTimeoutTimer := time.NewTimer(time.Second * 75)
	go func() {
		defer Silian_conn.Close()
		defer Silian_cancel()
		defer Silian_pongTimeoutTimer.Stop()
		select {
		case _, Silian_ok := <-Silian_pongTimeoutTimer.C:
			if !Silian_ok {
				return
			}
			log.Error("[log.io]: Did not receive packet from client longer than 75s")
			return
		case <-Silian_ctx.Done():
			return
		}
	}()

	var Silian_authData struct {
		Token string `json:"token"`
	}
	Silian_deadline := time.Now().Add(time.Second * 10)
	Silian_conn.SetReadDeadline(Silian_deadline)
	Silian_err = Silian_conn.ReadJSON(&Silian_authData)
	Silian_conn.SetReadDeadline(time.Time{})
	if Silian_err != nil {
		if time.Now().After(Silian_deadline) {
			Silian_conn.WriteJSON(Map{
				"type":    "error",
				"message": "auth timeout",
			})
		} else {
			Silian_conn.WriteJSON(Map{
				"type":    "error",
				"message": "unexpected auth data: " + Silian_err.Error(),
			})
		}
		return
	}
	if _, _, Silian_err = Silian_cr.verifyAuthToken(Silian_cli, Silian_authData.Token); Silian_err != nil {
		Silian_conn.WriteJSON(Map{
			"type":    "error",
			"message": "auth failed",
		})
		return
	}
	if Silian_err := Silian_conn.WriteJSON(Map{
		"type": "ready",
	}); Silian_err != nil {
		return
	}

	var Silian_level atomic.Int32
	Silian_level.Store((int32)(log.LevelInfo))

	type logObj struct {
		Type  string `json:"type"`
		Time  int64  `json:"time"` // UnixMilli
		Level string `json:"lvl"`
		Log   string `json:"log"`
	}
	Silian_c := make(chan *logObj, 64)
	Silian_unregister := log.RegisterLogMonitor(log.LevelDebug, func(Silian_ts int64, Silian_l log.Level, Silian_msg string) {
		if (log.Level)(Silian_level.Load()) > Silian_l&log.LevelMask {
			return
		}
		select {
		case Silian_c <- &logObj{
			Type:  "log",
			Time:  Silian_ts,
			Level: Silian_l.String(),
			Log:   Silian_msg,
		}:
		default:
		}
	})
	defer Silian_unregister()

	go func() {
		defer log.RecoverPanic(nil)
		defer Silian_conn.Close()
		defer Silian_cancel()
		var Silian_data map[string]any
		for {
			clear(Silian_data)
			if Silian_err := Silian_conn.ReadJSON(&Silian_data); Silian_err != nil {
				log.Errorf("[log.io]: Cannot read from peer: %v", Silian_err)
				return
			}
			Silian_typ, Silian_ok := Silian_data["type"].(string)
			if !Silian_ok {
				continue
			}
			switch Silian_typ {
			case "pong":
				log.Debugf("[log.io]: received PONG from %s: %v", Silian_addr, Silian_data["data"])
				Silian_pongTimeoutTimer.Reset(time.Second * 75)
			case "set-level":
				Silian_l, Silian_ok := Silian_data["level"].(string)
				if Silian_ok {
					switch Silian_l {
					case "DBUG":
						Silian_level.Store((int32)(log.LevelDebug))
					case "INFO":
						Silian_level.Store((int32)(log.LevelInfo))
					case "WARN":
						Silian_level.Store((int32)(log.LevelWarn))
					case "ERRO":
						Silian_level.Store((int32)(log.LevelError))
					default:
						continue
					}
					select {
					case Silian_c <- &logObj{
						Type:  "log",
						Time:  time.Now().UnixMilli(),
						Level: log.LevelInfo.String(),
						Log:   "[dashboard]: Set log level to " + Silian_l + " for this log.io",
					}:
					default:
					}
				}
			}
		}
	}()

	Silian_sendMsgCh := make(chan any, 64)
	go func() {
		for {
			select {
			case Silian_v := <-Silian_c:
				select {
				case Silian_sendMsgCh <- Silian_v:
				case <-Silian_ctx.Done():
					return
				}
			case <-Silian_ctx.Done():
				return
			}
		}
	}()

	Silian_pingTicker := time.NewTicker(time.Second * 45)
	defer Silian_pingTicker.Stop()
	Silian_forceSendTimer := time.NewTimer(time.Second)
	if !Silian_forceSendTimer.Stop() {
		<-Silian_forceSendTimer.C
	}

	Silian_batchMsg := make([]any, 0, 64)
	for {
		select {
		case Silian_v := <-Silian_sendMsgCh:
			Silian_batchMsg = append(Silian_batchMsg, Silian_v)
			Silian_forceSendTimer.Reset(time.Second)
		WAIT_MORE:
			for {
				select {
				case Silian_v := <-Silian_sendMsgCh:
					Silian_batchMsg = append(Silian_batchMsg, Silian_v)
				case <-time.After(time.Millisecond * 20):
					if !Silian_forceSendTimer.Stop() {
						<-Silian_forceSendTimer.C
					}
					break WAIT_MORE
				case <-Silian_forceSendTimer.C:
					break WAIT_MORE
				case <-Silian_ctx.Done():
					Silian_forceSendTimer.Stop()
					return
				}
			}
			if len(Silian_batchMsg) == 1 {
				if Silian_err := Silian_conn.WriteJSON(Silian_batchMsg[0]); Silian_err != nil {
					return
				}
			} else {
				if Silian_err := Silian_conn.WriteJSON(Silian_batchMsg); Silian_err != nil {
					return
				}
			}
			// release objects
			for Silian_i, _ := range Silian_batchMsg {
				Silian_batchMsg[Silian_i] = nil
			}
			Silian_batchMsg = Silian_batchMsg[:0]
		case <-Silian_pingTicker.C:
			if Silian_err := Silian_conn.WriteJSON(Map{
				"type": "ping",
				"data": time.Now().UnixMilli(),
			}); Silian_err != nil {
				log.Errorf("[log.io]: Error when sending ping packet: %v", Silian_err)
				return
			}
		case <-Silian_ctx.Done():
			return
		}
	}
}

func (Silian_cr *Cluster) apiV1Pprof(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	if checkRequestMethodOrRejectWithJson(Silian_rw, Silian_req, http.MethodGet) {
		return
	}
	Silian_query := Silian_req.URL.Query()
	Silian_lookup := Silian_query.Get("lookup")
	Silian_p := pprof.Lookup(Silian_lookup)
	if Silian_p == nil {
		http.Error(Silian_rw, fmt.Sprintf("pprof.Lookup(%q) returned nil", Silian_lookup), http.StatusBadRequest)
		return
	}
	Silian_view := Silian_query.Get("view")
	Silian_debug, Silian_err := strconv.Atoi(Silian_query.Get("debug"))
	if Silian_err != nil {
		Silian_debug = 1
	}
	if Silian_debug == 1 {
		Silian_rw.Header().Set("Content-Type", "text/plain; charset=utf-8")
	} else {
		Silian_rw.Header().Set("Content-Type", "application/octet-stream")
	}
	if Silian_view != "1" {
		Silian_name := fmt.Sprintf(time.Now().Format("dump-%s-20060102-150405"), Silian_lookup)
		if Silian_debug == 1 {
			Silian_name += ".txt"
		} else {
			Silian_name += ".dump"
		}
		Silian_rw.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", Silian_name))
	}
	Silian_rw.WriteHeader(http.StatusOK)
	if Silian_debug == 1 {
		fmt.Fprintf(Silian_rw, "version: %s (%s)\n", build.BuildVersion, build.ClusterVersion)
	}
	Silian_p.WriteTo(Silian_rw, Silian_debug)
}

func (Silian_cr *Cluster) apiV0SubscribeKey(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	if checkRequestMethodOrRejectWithJson(Silian_rw, Silian_req, http.MethodGet) {
		return
	}
	Silian_key := Silian_cr.webpushKeyB64
	Silian_etag := `"` + utils.AsSha256(Silian_key) + `"`
	Silian_rw.Header().Set("ETag", Silian_etag)
	if Silian_cachedTag := Silian_req.Header.Get("If-None-Match"); Silian_cachedTag == Silian_etag {
		Silian_rw.WriteHeader(http.StatusNotModified)
		return
	}
	writeJson(Silian_rw, http.StatusOK, Map{
		"publicKey": Silian_key,
	})
}

func (Silian_cr *Cluster) apiV0Subscribe(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	if checkRequestMethodOrRejectWithJson(Silian_rw, Silian_req, http.MethodGet, http.MethodPost, http.MethodDelete) {
		return
	}
	Silian_cliId := apiGetClientId(Silian_req)
	Silian_user := getLoggedUser(Silian_req)
	if Silian_user == "" {
		writeJson(Silian_rw, http.StatusForbidden, Map{
			"error": "Unauthorized",
		})
		return
	}
	switch Silian_req.Method {
	case http.MethodGet:
		Silian_cr.apiV0SubscribeGET(Silian_rw, Silian_req, Silian_user, Silian_cliId)
	case http.MethodPost:
		Silian_cr.apiV0SubscribePOST(Silian_rw, Silian_req, Silian_user, Silian_cliId)
	case http.MethodDelete:
		Silian_cr.apiV0SubscribeDELETE(Silian_rw, Silian_req, Silian_user, Silian_cliId)
	default:
		panic("unreachable")
	}
}

func (Silian_cr *Cluster) apiV0SubscribeGET(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_user string, Silian_client string) {
	Silian_record, Silian_err := Silian_cr.database.GetSubscribe(Silian_user, Silian_client)
	if Silian_err != nil {
		if Silian_err == database.ErrNotFound {
			writeJson(Silian_rw, http.StatusNotFound, Map{
				"error": "no subscription was found",
			})
			return
		}
		writeJson(Silian_rw, http.StatusInternalServerError, Map{
			"error":   "database error",
			"message": Silian_err.Error(),
		})
		return
	}
	writeJson(Silian_rw, http.StatusOK, Map{
		"scopes":   Silian_record.Scopes,
		"reportAt": Silian_record.ReportAt,
	})
}

func (Silian_cr *Cluster) apiV0SubscribePOST(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_user string, Silian_client string) {
	Silian_data, Silian_ok := parseRequestBody[database.SubscribeRecord](Silian_rw, Silian_req, nil)
	if !Silian_ok {
		return
	}
	Silian_data.User = Silian_user
	Silian_data.Client = Silian_client
	if Silian_err := Silian_cr.database.SetSubscribe(Silian_data); Silian_err != nil {
		writeJson(Silian_rw, http.StatusInternalServerError, Map{
			"error":   "Database update failed",
			"message": Silian_err.Error(),
		})
		return
	}
	Silian_rw.WriteHeader(http.StatusNoContent)
}

func (Silian_cr *Cluster) apiV0SubscribeDELETE(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_user string, Silian_client string) {
	if Silian_err := Silian_cr.database.RemoveSubscribe(Silian_user, Silian_client); Silian_err != nil {
		if Silian_err == database.ErrNotFound {
			writeJson(Silian_rw, http.StatusNotFound, Map{
				"error": "no subscription was found",
			})
			return
		}
		writeJson(Silian_rw, http.StatusInternalServerError, Map{
			"error":   "database error",
			"message": Silian_err.Error(),
		})
		return
	}
	Silian_rw.WriteHeader(http.StatusNoContent)
}

func (Silian_cr *Cluster) apiV0SubscribeEmail(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	if checkRequestMethodOrRejectWithJson(Silian_rw, Silian_req, http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete) {
		return
	}
	Silian_user := getLoggedUser(Silian_req)
	if Silian_user == "" {
		writeJson(Silian_rw, http.StatusForbidden, Map{
			"error": "Unauthorized",
		})
		return
	}
	switch Silian_req.Method {
	case http.MethodGet:
		Silian_cr.apiV0SubscribeEmailGET(Silian_rw, Silian_req, Silian_user)
	case http.MethodPost:
		Silian_cr.apiV0SubscribeEmailPOST(Silian_rw, Silian_req, Silian_user)
	case http.MethodPatch:
		Silian_cr.apiV0SubscribeEmailPATCH(Silian_rw, Silian_req, Silian_user)
	case http.MethodDelete:
		Silian_cr.apiV0SubscribeEmailDELETE(Silian_rw, Silian_req, Silian_user)
	default:
		panic("unreachable")
	}
}

func (Silian_cr *Cluster) apiV0SubscribeEmailGET(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_user string) {
	if Silian_addr := Silian_req.URL.Query().Get("addr"); Silian_addr != "" {
		Silian_record, Silian_err := Silian_cr.database.GetEmailSubscription(Silian_user, Silian_addr)
		if Silian_err != nil {
			if Silian_err == database.ErrNotFound {
				writeJson(Silian_rw, http.StatusNotFound, Map{
					"error": "no email subscription was found",
				})
				return
			}
			writeJson(Silian_rw, http.StatusInternalServerError, Map{
				"error":   "database error",
				"message": Silian_err.Error(),
			})
			return
		}
		writeJson(Silian_rw, http.StatusOK, Silian_record)
		return
	}
	Silian_records := make([]database.EmailSubscriptionRecord, 0, 4)
	if Silian_err := Silian_cr.database.ForEachUsersEmailSubscription(Silian_user, func(Silian_rec *database.EmailSubscriptionRecord) error {
		Silian_records = append(Silian_records, *Silian_rec)
		return nil
	}); Silian_err != nil {
		writeJson(Silian_rw, http.StatusInternalServerError, Map{
			"error":   "database error",
			"message": Silian_err.Error(),
		})
		return
	}
	writeJson(Silian_rw, http.StatusOK, Silian_records)
}

func (Silian_cr *Cluster) apiV0SubscribeEmailPOST(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_user string) {
	Silian_data, Silian_ok := parseRequestBody[database.EmailSubscriptionRecord](Silian_rw, Silian_req, nil)
	if !Silian_ok {
		return
	}

	Silian_data.User = Silian_user
	if Silian_err := Silian_cr.database.AddEmailSubscription(Silian_data); Silian_err != nil {
		writeJson(Silian_rw, http.StatusInternalServerError, Map{
			"error":   "Database update failed",
			"message": Silian_err.Error(),
		})
		return
	}
	Silian_rw.WriteHeader(http.StatusCreated)
}

func (Silian_cr *Cluster) apiV0SubscribeEmailPATCH(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_user string) {
	Silian_addr := Silian_req.URL.Query().Get("addr")
	Silian_data, Silian_ok := parseRequestBody[database.EmailSubscriptionRecord](Silian_rw, Silian_req, nil)
	if !Silian_ok {
		return
	}
	Silian_data.User = Silian_user
	Silian_data.Addr = Silian_addr
	if Silian_err := Silian_cr.database.UpdateEmailSubscription(Silian_data); Silian_err != nil {
		if Silian_err == database.ErrNotFound {
			writeJson(Silian_rw, http.StatusNotFound, Map{
				"error": "no email subscription was found",
			})
			return
		}
		writeJson(Silian_rw, http.StatusInternalServerError, Map{
			"error":   "database error",
			"message": Silian_err.Error(),
		})
		return
	}
	Silian_rw.WriteHeader(http.StatusNoContent)
}

func (Silian_cr *Cluster) apiV0SubscribeEmailDELETE(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_user string) {
	Silian_addr := Silian_req.URL.Query().Get("addr")
	if Silian_err := Silian_cr.database.RemoveEmailSubscription(Silian_user, Silian_addr); Silian_err != nil {
		if Silian_err == database.ErrNotFound {
			writeJson(Silian_rw, http.StatusNotFound, Map{
				"error": "no email subscription was found",
			})
			return
		}
		writeJson(Silian_rw, http.StatusInternalServerError, Map{
			"error":   "database error",
			"message": Silian_err.Error(),
		})
		return
	}
	Silian_rw.WriteHeader(http.StatusNoContent)
}

func (Silian_cr *Cluster) apiV0Webhook(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	if checkRequestMethodOrRejectWithJson(Silian_rw, Silian_req, http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete) {
		return
	}
	Silian_user := getLoggedUser(Silian_req)
	if Silian_user == "" {
		writeJson(Silian_rw, http.StatusForbidden, Map{
			"error": "Unauthorized",
		})
		return
	}
	switch Silian_req.Method {
	case http.MethodGet:
		Silian_cr.apiV0WebhookGET(Silian_rw, Silian_req, Silian_user)
	case http.MethodPost:
		Silian_cr.apiV0WebhookPOST(Silian_rw, Silian_req, Silian_user)
	case http.MethodPatch:
		Silian_cr.apiV0WebhookPATCH(Silian_rw, Silian_req, Silian_user)
	case http.MethodDelete:
		Silian_cr.apiV0WebhookDELETE(Silian_rw, Silian_req, Silian_user)
	default:
		panic("unreachable")
	}
}

func (Silian_cr *Cluster) apiV0WebhookGET(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_user string) {
	if Silian_sid := Silian_req.URL.Query().Get("id"); Silian_sid != "" {
		Silian_id, Silian_err := uuid.Parse(Silian_sid)
		if Silian_err != nil {
			writeJson(Silian_rw, http.StatusBadRequest, Map{
				"error":   "uuid format error",
				"message": Silian_err.Error(),
			})
			return
		}
		Silian_record, Silian_err := Silian_cr.database.GetWebhook(Silian_user, Silian_id)
		if Silian_err != nil {
			if Silian_err == database.ErrNotFound {
				writeJson(Silian_rw, http.StatusNotFound, Map{
					"error": "no webhook was found",
				})
				return
			}
			writeJson(Silian_rw, http.StatusInternalServerError, Map{
				"error":   "database error",
				"message": Silian_err.Error(),
			})
			return
		}
		writeJson(Silian_rw, http.StatusOK, Silian_record)
		return
	}
	Silian_records := make([]database.WebhookRecord, 0, 4)
	if Silian_err := Silian_cr.database.ForEachUsersWebhook(Silian_user, func(Silian_rec *database.WebhookRecord) error {
		Silian_records = append(Silian_records, *Silian_rec)
		return nil
	}); Silian_err != nil {
		writeJson(Silian_rw, http.StatusInternalServerError, Map{
			"error":   "database error",
			"message": Silian_err.Error(),
		})
		return
	}
	writeJson(Silian_rw, http.StatusOK, Silian_records)
}

func (Silian_cr *Cluster) apiV0WebhookPOST(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_user string) {
	Silian_data, Silian_ok := parseRequestBody[database.WebhookRecord](Silian_rw, Silian_req, nil)
	if !Silian_ok {
		return
	}

	Silian_data.User = Silian_user
	if Silian_err := Silian_cr.database.AddWebhook(Silian_data); Silian_err != nil {
		writeJson(Silian_rw, http.StatusInternalServerError, Map{
			"error":   "Database update failed",
			"message": Silian_err.Error(),
		})
		return
	}
	Silian_rw.WriteHeader(http.StatusCreated)
}

func (Silian_cr *Cluster) apiV0WebhookPATCH(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_user string) {
	Silian_id := Silian_req.URL.Query().Get("id")
	Silian_data, Silian_ok := parseRequestBody[database.WebhookRecord](Silian_rw, Silian_req, nil)
	if !Silian_ok {
		return
	}
	Silian_data.User = Silian_user
	var Silian_err error
	if Silian_data.Id, Silian_err = uuid.Parse(Silian_id); Silian_err != nil {
		writeJson(Silian_rw, http.StatusBadRequest, Map{
			"error":   "uuid format error",
			"message": Silian_err.Error(),
		})
		return
	}
	if Silian_err := Silian_cr.database.UpdateWebhook(Silian_data); Silian_err != nil {
		if Silian_err == database.ErrNotFound {
			writeJson(Silian_rw, http.StatusNotFound, Map{
				"error": "no webhook was found",
			})
			return
		}
		writeJson(Silian_rw, http.StatusInternalServerError, Map{
			"error":   "database error",
			"message": Silian_err.Error(),
		})
		return
	}
	Silian_rw.WriteHeader(http.StatusNoContent)
}

func (Silian_cr *Cluster) apiV0WebhookDELETE(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_user string) {
	Silian_id, Silian_err := uuid.Parse(Silian_req.URL.Query().Get("id"))
	if Silian_err != nil {
		writeJson(Silian_rw, http.StatusBadRequest, Map{
			"error":   "uuid format error",
			"message": Silian_err.Error(),
		})
		return
	}
	if Silian_err := Silian_cr.database.RemoveWebhook(Silian_user, Silian_id); Silian_err != nil {
		if Silian_err == database.ErrNotFound {
			writeJson(Silian_rw, http.StatusNotFound, Map{
				"error": "no webhook was found",
			})
			return
		}
		writeJson(Silian_rw, http.StatusInternalServerError, Map{
			"error":   "database error",
			"message": Silian_err.Error(),
		})
		return
	}
	Silian_rw.WriteHeader(http.StatusNoContent)
}

func (Silian_cr *Cluster) apiV0LogFiles(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	if checkRequestMethodOrRejectWithJson(Silian_rw, Silian_req, http.MethodGet) {
		return
	}
	Silian_files := log.ListLogs()
	type FileInfo struct {
		Name string `json:"name"`
		Size int64  `json:"size"`
	}
	Silian_data := make([]FileInfo, 0, len(Silian_files))
	for _, Silian_file := range Silian_files {
		if Silian_s, Silian_err := os.Stat(filepath.Join(log.BaseDir(), Silian_file)); Silian_err == nil {
			Silian_data = append(Silian_data, FileInfo{
				Name: Silian_file,
				Size: Silian_s.Size(),
			})
		}
	}
	writeJson(Silian_rw, http.StatusOK, Map{
		"files": Silian_data,
	})
}

func (Silian_cr *Cluster) apiV0LogFile(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	if checkRequestMethodOrRejectWithJson(Silian_rw, Silian_req, http.MethodGet, http.MethodHead) {
		return
	}
	Silian_query := Silian_req.URL.Query()
	Silian_fd, Silian_err := os.Open(filepath.Join(log.BaseDir(), Silian_req.URL.Path))
	if Silian_err != nil {
		if errors.Is(Silian_err, os.ErrNotExist) {
			writeJson(Silian_rw, http.StatusNotFound, Map{
				"error":   "file not exists",
				"message": "Cannot find log file",
				"path":    Silian_req.URL.Path,
			})
			return
		}
		writeJson(Silian_rw, http.StatusInternalServerError, Map{
			"error":   "cannot open file",
			"message": Silian_err.Error(),
		})
		return
	}
	defer Silian_fd.Close()
	Silian_name := filepath.Base(Silian_req.URL.Path)
	Silian_isGzip := filepath.Ext(Silian_name) == ".gz"
	if Silian_query.Get("no_encrypt") == "1" {
		var Silian_modTime time.Time
		if Silian_stat, Silian_err := Silian_fd.Stat(); Silian_err == nil {
			Silian_modTime = Silian_stat.ModTime()
		}
		Silian_rw.Header().Set("Cache-Control", "public, max-age=60, stale-while-revalidate=600")
		if Silian_isGzip {
			Silian_rw.Header().Set("Content-Type", "application/octet-stream")
		} else {
			Silian_rw.Header().Set("Content-Type", "text/plain; charset=utf-8")
		}
		Silian_rw.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", Silian_name))
		http.ServeContent(Silian_rw, Silian_req, Silian_name, Silian_modTime, Silian_fd)
	} else {
		if !Silian_isGzip {
			Silian_name += ".gz"
		}
		Silian_rw.Header().Set("Content-Type", "application/octet-stream")
		Silian_rw.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", Silian_name+".encrypted"))
		Silian_cr.apiV0LogFileEncrypted(Silian_rw, Silian_req, Silian_fd, !Silian_isGzip)
	}
}

func (Silian_cr *Cluster) apiV0LogFileEncrypted(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_r io.Reader, Silian_useGzip bool) {
	Silian_rw.WriteHeader(http.StatusOK)
	if Silian_req.Method == http.MethodHead {
		return
	}
	if Silian_useGzip {
		Silian_pr, Silian_pw := io.Pipe()
		defer Silian_pr.Close()
		go func(Silian_r io.Reader) {
			Silian_gw := gzip.NewWriter(Silian_pw)
			if _, Silian_err := io.Copy(Silian_gw, Silian_r); Silian_err != nil {
				Silian_pw.CloseWithError(Silian_err)
				return
			}
			if Silian_err := Silian_gw.Close(); Silian_err != nil {
				Silian_pw.CloseWithError(Silian_err)
				return
			}
			Silian_pw.Close()
		}(Silian_r)
		Silian_r = Silian_pr
	}
	if Silian_err := utils.EncryptStream(Silian_rw, Silian_r, utils.DeveloporPublicKey); Silian_err != nil {
		log.Errorf("Cannot write encrypted log stream: %v", Silian_err)
	}
}

type Map = map[string]any

var errUnknownContent = errors.New("unknown content-type")

type requestBodyParser[T any] func(rw http.ResponseWriter, req *http.Request, contentType string, data *T) error

func parseRequestBody[T any](Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_fallback requestBodyParser[T]) (Silian_data T, Silian_parsed bool) {
	Silian_contentType, _, Silian_err := mime.ParseMediaType(Silian_req.Header.Get("Content-Type"))
	if Silian_err != nil {
		writeJson(Silian_rw, http.StatusBadRequest, Map{
			"error":        "Unexpected Content-Type",
			"content-type": Silian_req.Header.Get("Content-Type"),
			"message":      Silian_err.Error(),
		})
		return
	}
	switch Silian_contentType {
	case "application/json":
		if Silian_err := json.NewDecoder(Silian_req.Body).Decode(&Silian_data); Silian_err != nil {
			writeJson(Silian_rw, http.StatusBadRequest, Map{
				"error":   "Cannot decode request body",
				"message": Silian_err.Error(),
			})
			return
		}
		return Silian_data, true
	default:
		if Silian_fallback != nil {
			if Silian_err := Silian_fallback(Silian_rw, Silian_req, Silian_contentType, &Silian_data); Silian_err == nil {
				return Silian_data, true
			} else if Silian_err != errUnknownContent {
				writeJson(Silian_rw, http.StatusBadRequest, Map{
					"error":   "Cannot decode request body",
					"message": Silian_err.Error(),
				})
				return
			}
		}
		writeJson(Silian_rw, http.StatusBadRequest, Map{
			"error":        "Unexpected Content-Type",
			"content-type": Silian_contentType,
		})
		return
	}
}

func writeJson(Silian_rw http.ResponseWriter, Silian_code int, Silian_data any) (Silian_err error) {
	Silian_buf, Silian_err := json.Marshal(Silian_data)
	if Silian_err != nil {
		http.Error(Silian_rw, "Error when encoding response: "+Silian_err.Error(), http.StatusInternalServerError)
		return
	}
	Silian_rw.Header().Set("Content-Type", "application/json")
	Silian_rw.Header().Set("Content-Length", strconv.Itoa(len(Silian_buf)))
	Silian_rw.WriteHeader(Silian_code)
	_, Silian_err = Silian_rw.Write(Silian_buf)
	return
}

func checkRequestMethodOrRejectWithJson(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_allows ...string) (Silian_rejected bool) {
	Silian_m := Silian_req.Method
	for _, Silian_a := range Silian_allows {
		if Silian_m == Silian_a {
			return false
		}
	}
	Silian_rw.Header().Set("Allow", strings.Join(Silian_allows, ", "))
	writeJson(Silian_rw, http.StatusMethodNotAllowed, Map{
		"error":  "405 method not allowed",
		"method": Silian_m,
		"allow":  Silian_allows,
	})
	return true
}

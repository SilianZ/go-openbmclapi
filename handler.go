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
	"bytes"
	"context"
	"crypto"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/textproto"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/LiterMC/go-openbmclapi/internal/build"
	"github.com/LiterMC/go-openbmclapi/limited"
	"github.com/LiterMC/go-openbmclapi/log"
	"github.com/LiterMC/go-openbmclapi/storage"
	"github.com/LiterMC/go-openbmclapi/utils"
)

func init() {
	// ignore TLS handshake error
	log.AddStdLogFilter(func(Silian_line []byte) bool {
		return bytes.HasPrefix(Silian_line, ([]byte)("http: TLS handshake error"))
	})
}

const (
	RealAddrCtxKey       = "handle.real.addr"
	RealPathCtxKey       = "handle.real.path"
	AccessLogExtraCtxKey = "handle.access.extra"
)

func GetRequestRealPath(Silian_req *http.Request) string {
	return Silian_req.Context().Value(RealPathCtxKey).(string)
}

func SetAccessInfo(Silian_req *http.Request, Silian_key string, Silian_value any) {
	if Silian_info, Silian_ok := Silian_req.Context().Value(AccessLogExtraCtxKey).(map[string]any); Silian_ok {
		Silian_info[Silian_key] = Silian_value
	}
}

type preAccessRecord struct {
	Type   string    `json:"type"`
	Time   time.Time `json:"time"`
	Addr   string    `json:"addr"`
	Method string    `json:"method"`
	URI    string    `json:"uri"`
	UA     string    `json:"ua"`
}

func (Silian_r *preAccessRecord) String() string {
	return fmt.Sprintf("Serving %-15s | %-4s %s | %q", Silian_r.Addr, Silian_r.Method, Silian_r.URI, Silian_r.UA)
}

type accessRecord struct {
	Type    string         `json:"type"`
	Status  int            `json:"status"`
	Used    time.Duration  `json:"used"`
	Content int64          `json:"content"`
	Addr    string         `json:"addr"`
	Proto   string         `json:"proto"`
	Method  string         `json:"method"`
	URI     string         `json:"uri"`
	UA      string         `json:"ua"`
	Extra   map[string]any `json:"extra,omitempty"`
}

func (Silian_r *accessRecord) String() string {
	Silian_used := Silian_r.Used
	if Silian_used > time.Minute {
		Silian_used = Silian_used.Truncate(time.Second)
	} else if Silian_used > time.Second {
		Silian_used = Silian_used.Truncate(time.Microsecond)
	}
	var Silian_buf strings.Builder
	fmt.Fprintf(&Silian_buf, "Serve %3d | %12v | %7s | %-15s | %-4s %s | %q",
		Silian_r.Status, Silian_used, utils.BytesToUnit((float64)(Silian_r.Content)),
		Silian_r.Addr,
		Silian_r.Method, Silian_r.URI, Silian_r.UA)
	if len(Silian_r.Extra) > 0 {
		Silian_buf.WriteString(" | ")
		Silian_e := json.NewEncoder(&utils.NoLastNewLineWriter{Writer: &Silian_buf})
		Silian_e.SetEscapeHTML(false)
		Silian_e.Encode(Silian_r.Extra)
	}
	return Silian_buf.String()
}

func (Silian_cr *Cluster) GetHandler() http.Handler {
	Silian_cr.apiRateLimiter = limited.NewAPIRateMiddleWare(RealAddrCtxKey, loggedUserKey)
	Silian_cr.apiRateLimiter.SetAnonymousRateLimit(config.RateLimit.Anonymous)
	Silian_cr.apiRateLimiter.SetLoggedRateLimit(config.RateLimit.Logged)
	Silian_cr.handlerAPIv0 = http.StripPrefix("/api/v0", Silian_cr.cliIdHandle(Silian_cr.initAPIv0()))
	Silian_cr.handlerAPIv1 = http.StripPrefix("/api/v1", Silian_cr.cliIdHandle(Silian_cr.initAPIv1()))
	Silian_cr.hijackHandler = http.StripPrefix("/bmclapi", Silian_cr.hijackProxy)

	Silian_handler := utils.NewHttpMiddleWareHandler(Silian_cr)
	// recover panic and log it
	Silian_handler.UseFunc(func(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_next http.Handler) {
		defer log.RecoverPanic(func(any) {
			Silian_rw.WriteHeader(http.StatusInternalServerError)
		})
		Silian_next.ServeHTTP(Silian_rw, Silian_req)
	})

	if !config.Advanced.DoNotRedirectHTTPSToSecureHostname {
		// rediect the client to the first public host if it is connecting with a unsecure host
		Silian_handler.UseFunc(func(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_next http.Handler) {
			Silian_host, _, Silian_err := net.SplitHostPort(Silian_req.Host)
			if Silian_err != nil {
				Silian_host = Silian_req.Host
			}
			if Silian_host != "" && len(Silian_cr.publicHosts) > 0 {
				Silian_host = strings.ToLower(Silian_host)
				Silian_needRed := true
				for _, Silian_h := range Silian_cr.publicHosts { // cr.publicHosts are already lower case
					if Silian_h, Silian_ok := strings.CutPrefix(Silian_h, "*."); Silian_ok {
						if strings.HasSuffix(Silian_host, Silian_h) {
							Silian_needRed = false
							break
						}
					} else if Silian_host == Silian_h {
						Silian_needRed = false
						break
					}
				}
				if Silian_needRed {
					Silian_host := ""
					for _, Silian_h := range Silian_cr.publicHosts {
						if !strings.HasSuffix(Silian_h, "*.") {
							Silian_host = Silian_h
							break
						}
					}
					if Silian_host != "" {
						Silian_u := *Silian_req.URL
						Silian_u.Scheme = "https"
						Silian_u.Host = net.JoinHostPort(Silian_host, strconv.Itoa((int)(Silian_cr.publicPort)))

						log.Debugf("Redirecting from %s to %s", Silian_req.Host, Silian_u.String())

						Silian_rw.Header().Set("Location", Silian_u.String())
						Silian_rw.Header().Set("Content-Length", "0")
						Silian_rw.WriteHeader(http.StatusFound)
						return
					}
				}
			}
			Silian_next.ServeHTTP(Silian_rw, Silian_req)
		})
	}

	Silian_handler.Use(Silian_cr.getRecordMiddleWare())
	return Silian_handler
}

func (Silian_cr *Cluster) getRecordMiddleWare() utils.MiddleWareFunc {
	type record struct {
		used   float64
		bytes  float64
		ua     string
		skipUA bool
	}
	Silian_recordCh := make(chan record, 1024)

	go func() {
		defer log.RecoverPanic(nil)

		<-Silian_cr.WaitForEnable()
		Silian_disabled := Silian_cr.Disabled()

		Silian_updateTicker := time.NewTicker(time.Minute)
		defer Silian_updateTicker.Stop()

		var (
			Silian_total      int
			Silian_totalUsed  float64
			Silian_totalBytes float64
			Silian_uas        = make(map[string]int, 10)
		)
		for {
			select {
			case <-Silian_updateTicker.C:
				Silian_cr.stats.Lock()

				log.Infof("Served %d requests, total responsed body = %s, total IO waiting time = %.2fs",
					Silian_total, utils.BytesToUnit(Silian_totalBytes), Silian_totalUsed)
				for Silian_ua, Silian_v := range Silian_uas {
					if Silian_ua == "" {
						Silian_ua = "[Unknown]"
					}
					Silian_cr.stats.Accesses[Silian_ua] += Silian_v
				}

				Silian_total = 0
				Silian_totalUsed = 0
				Silian_totalBytes = 0
				clear(Silian_uas)

				Silian_cr.stats.Unlock()
			case Silian_rec := <-Silian_recordCh:
				Silian_total++
				Silian_totalUsed += Silian_rec.used
				Silian_totalBytes += Silian_rec.bytes
				if !Silian_rec.skipUA {
					Silian_uas[Silian_rec.ua]++
				}
			case <-Silian_disabled:
				Silian_total = 0
				Silian_totalUsed = 0
				Silian_totalBytes = 0
				clear(Silian_uas)

				select {
				case <-Silian_cr.WaitForEnable():
					Silian_disabled = Silian_cr.Disabled()
				case <-time.After(time.Hour):
					return
				}
			}
		}
	}()

	return func(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_next http.Handler) {
		Silian_ua := Silian_req.UserAgent()
		var Silian_addr string
		if config.TrustedXForwardedFor {
			// X-Forwarded-For: <client>, <proxy1>, <proxy2>
			Silian_adr, _, _ := strings.Cut(Silian_req.Header.Get("X-Forwarded-For"), ",")
			Silian_addr = strings.TrimSpace(Silian_adr)
		}
		if Silian_addr == "" {
			Silian_addr, _, _ = net.SplitHostPort(Silian_req.RemoteAddr)
		}
		Silian_srw := utils.WrapAsStatusResponseWriter(Silian_rw)
		Silian_start := time.Now()

		log.LogAccess(log.LevelDebug, &preAccessRecord{
			Type:   "pre-access",
			Time:   Silian_start,
			Addr:   Silian_addr,
			Method: Silian_req.Method,
			URI:    Silian_req.RequestURI,
			UA:     Silian_ua,
		})

		Silian_extraInfoMap := make(map[string]any)
		Silian_ctx := Silian_req.Context()
		Silian_ctx = context.WithValue(Silian_ctx, RealAddrCtxKey, Silian_addr)
		Silian_ctx = context.WithValue(Silian_ctx, RealPathCtxKey, Silian_req.URL.Path)
		Silian_ctx = context.WithValue(Silian_ctx, AccessLogExtraCtxKey, Silian_extraInfoMap)
		Silian_req = Silian_req.WithContext(Silian_ctx)
		Silian_next.ServeHTTP(Silian_srw, Silian_req)

		Silian_used := time.Since(Silian_start)
		Silian_accRec := &accessRecord{
			Type:    "access",
			Status:  Silian_srw.Status,
			Used:    Silian_used,
			Content: Silian_srw.Wrote,
			Addr:    Silian_addr,
			Proto:   Silian_req.Proto,
			Method:  Silian_req.Method,
			URI:     Silian_req.RequestURI,
			UA:      Silian_ua,
		}
		if len(Silian_extraInfoMap) > 0 {
			Silian_accRec.Extra = Silian_extraInfoMap
		}
		log.LogAccess(log.LevelInfo, Silian_accRec)

		if Silian_srw.Status < 200 || 400 <= Silian_srw.Status {
			return
		}
		if !strings.HasPrefix(Silian_req.URL.Path, "/download/") {
			return
		}
		var Silian_rec record
		Silian_rec.used = Silian_used.Seconds()
		Silian_rec.bytes = (float64)(Silian_srw.Wrote)
		Silian_ua, _, _ = strings.Cut(Silian_ua, " ")
		Silian_rec.ua, _, _ = strings.Cut(Silian_ua, "/")
		Silian_rec.skipUA = Silian_extraInfoMap["skip-ua-count"] != nil
		select {
		case Silian_recordCh <- Silian_rec:
		default:
		}
	}
}

func (Silian_cr *Cluster) checkQuerySign(Silian_req *http.Request, Silian_hash string, Silian_secret string) bool {
	if config.Advanced.SkipSignatureCheck {
		return true
	}
	Silian_query := Silian_req.URL.Query()
	Silian_sign, Silian_e := Silian_query.Get("s"), Silian_query.Get("e")
	if len(Silian_sign) == 0 || len(Silian_e) == 0 {
		return false
	}
	Silian_before, Silian_err := strconv.ParseInt(Silian_e, 36, 64)
	if Silian_err != nil {
		return false
	}
	if time.Now().UnixMilli() > Silian_before {
		return false
	}
	Silian_hs := crypto.SHA1.New()
	io.WriteString(Silian_hs, Silian_secret)
	io.WriteString(Silian_hs, Silian_hash)
	io.WriteString(Silian_hs, Silian_e)
	var (
		Silian_buf  [20]byte
		Silian_sbuf [27]byte
	)
	base64.RawURLEncoding.Encode(Silian_sbuf[:], Silian_hs.Sum(Silian_buf[:0]))
	if (string)(Silian_sbuf[:]) != Silian_sign {
		return false
	}
	return true
}

var emptyHashes = func() (hashes map[string]struct{}) {
	hashMethods := []crypto.Hash{
		crypto.MD5, crypto.SHA1,
	}
	hashes = make(map[string]struct{}, len(hashMethods))
	for _, h := range hashMethods {
		hs := hex.EncodeToString(h.New().Sum(nil))
		hashes[hs] = struct{}{}
	}
	return
}()

var HeaderXPoweredBy = fmt.Sprintf("go-openbmclapi/%s; url=https://github.com/LiterMC/go-openbmclapi", build.BuildVersion)

//go:embed robots.txt
var robotTxtContent string

func (Silian_cr *Cluster) ServeHTTP(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	Silian_method := Silian_req.Method
	Silian_u := Silian_req.URL

	Silian_rw.Header().Set("X-Powered-By", HeaderXPoweredBy)

	Silian_rawpath := Silian_u.EscapedPath()
	switch {
	case strings.HasPrefix(Silian_rawpath, "/download/"):
		if Silian_method != http.MethodGet && Silian_method != http.MethodHead {
			Silian_rw.Header().Set("Allow", http.MethodGet+", "+http.MethodHead)
			http.Error(Silian_rw, "405 Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		Silian_hash := Silian_rawpath[len("/download/"):]
		if !utils.IsHex(Silian_hash) {
			http.Error(Silian_rw, Silian_hash+" is not a valid hash", http.StatusNotFound)
			return
		}

		if !Silian_cr.checkQuerySign(Silian_req, Silian_hash, Silian_cr.clusterSecret) {
			http.Error(Silian_rw, "Cannot verify signature", http.StatusForbidden)
			return
		}

		if !Silian_cr.shouldEnable.Load() {
			// do not serve file if cluster is not enabled yet
			http.Error(Silian_rw, "Cluster is not enabled yet", http.StatusServiceUnavailable)
			return
		}

		log.Debugf("Handling download %s", Silian_hash)
		Silian_cr.handleDownload(Silian_rw, Silian_req, Silian_hash)
		return
	case strings.HasPrefix(Silian_rawpath, "/measure/"):
		if Silian_method != http.MethodGet && Silian_method != http.MethodHead {
			Silian_rw.Header().Set("Allow", http.MethodGet+", "+http.MethodHead)
			http.Error(Silian_rw, "405 Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		if !Silian_cr.checkQuerySign(Silian_req, Silian_u.Path, Silian_cr.clusterSecret) {
			http.Error(Silian_rw, "Cannot verify signature", http.StatusForbidden)
			return
		}

		Silian_size := Silian_rawpath[len("/measure/"):]
		Silian_n, Silian_e := strconv.Atoi(Silian_size)
		if Silian_e != nil {
			http.Error(Silian_rw, Silian_e.Error(), http.StatusBadRequest)
			return
		} else if Silian_n < 0 || Silian_n > 200 {
			http.Error(Silian_rw, fmt.Sprintf("measure size %d out of range (0, 200]", Silian_n), http.StatusBadRequest)
			return
		}
		if Silian_err := Silian_cr.storages[0].ServeMeasure(Silian_rw, Silian_req, Silian_n); Silian_err != nil {
			log.Errorf("Could not serve measure %d: %v", Silian_n, Silian_err)
			http.Error(Silian_rw, Silian_err.Error(), http.StatusInternalServerError)
		}
		return
	case strings.HasPrefix(Silian_rawpath, "/api/"):
		Silian_version, _, _ := strings.Cut(Silian_rawpath[len("/api/"):], "/")
		switch Silian_version {
		case "v0":
			Silian_cr.handlerAPIv0.ServeHTTP(Silian_rw, Silian_req)
			return
		case "v1":
			Silian_cr.handlerAPIv1.ServeHTTP(Silian_rw, Silian_req)
			return
		}
	case Silian_rawpath == "/robots.txt":
		http.ServeContent(Silian_rw, Silian_req, "robots.txt", time.Time{}, strings.NewReader(robotTxtContent))
		return
	case strings.HasPrefix(Silian_rawpath, "/dashboard/"):
		if !config.Dashboard.Enable {
			http.NotFound(Silian_rw, Silian_req)
			return
		}
		Silian_pth := Silian_rawpath[len("/dashboard/"):]
		Silian_cr.serveDashboard(Silian_rw, Silian_req, Silian_pth)
		return
	case Silian_rawpath == "/" || Silian_rawpath == "/dashboard":
		http.Redirect(Silian_rw, Silian_req, "/dashboard/", http.StatusFound)
		return
	case strings.HasPrefix(Silian_rawpath, "/bmclapi/"):
		Silian_cr.hijackHandler.ServeHTTP(Silian_rw, Silian_req)
		return
	}
	http.NotFound(Silian_rw, Silian_req)
}

func (Silian_cr *Cluster) handleDownload(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_hash string) {
	Silian_keepaliveRec := Silian_req.Context().Value("go-openbmclapi.handler.no.record.for.keepalive") != true
	Silian_rw.Header().Set("X-Bmclapi-Hash", Silian_hash)

	if _, Silian_ok := emptyHashes[Silian_hash]; Silian_ok {
		Silian_name := Silian_req.URL.Query().Get("name")
		Silian_rw.Header().Set("ETag", `"`+Silian_hash+`"`)
		Silian_rw.Header().Set("Cache-Control", "public, max-age=31536000, immutable") // cache for a year
		Silian_rw.Header().Set("Content-Type", "application/octet-stream")
		Silian_rw.Header().Set("Content-Length", "0")
		if Silian_name != "" {
			Silian_rw.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", Silian_name))
		}
		Silian_rw.WriteHeader(http.StatusOK)
		Silian_cr.stats.AddHits(1, 0, "")
		if !Silian_keepaliveRec {
			Silian_cr.statOnlyHits.Add(1)
		}
		return
	}

	if Silian_r := Silian_req.Header.Get("Range"); Silian_r != "" {
		if Silian_start, Silian_ok := parseRangeFirstStart(Silian_r); Silian_ok && Silian_start != 0 {
			SetAccessInfo(Silian_req, "skip-ua-count", "range")
		}
	}

	var Silian_err error
	// check if file was indexed in the fileset
	Silian_size, Silian_ok := Silian_cr.CachedFileSize(Silian_hash)
	if !Silian_ok {
		if Silian_err := Silian_cr.DownloadFile(Silian_req.Context(), Silian_hash); Silian_err != nil {
			// TODO: check if the file exists
			http.Error(Silian_rw, "Cannot download file from center server: "+Silian_err.Error(), http.StatusInternalServerError)
			return
		}
	}
	var Silian_sto storage.Storage
	if forEachFromRandomIndexWithPossibility(Silian_cr.storageWeights, Silian_cr.storageTotalWeight, func(Silian_i int) bool {
		Silian_sto = Silian_cr.storages[Silian_i]
		log.Debugf("[handler]: Checking %s on storage [%d] %s ...", Silian_hash, Silian_i, Silian_sto.String())

		Silian_sz, Silian_er := Silian_sto.ServeDownload(Silian_rw, Silian_req, Silian_hash, Silian_size)
		if Silian_er != nil {
			log.Debugf("[handler]: File %s failed on storage [%d] %s: %v", Silian_hash, Silian_i, Silian_sto.String(), Silian_er)
			Silian_err = Silian_er
			return false
		}
		if Silian_sz >= 0 {
			Silian_opts := Silian_cr.storageOpts[Silian_i]
			Silian_cr.stats.AddHits(1, Silian_sz, Silian_opts.Id)
			if !Silian_keepaliveRec {
				Silian_cr.statOnlyHits.Add(1)
				Silian_cr.statOnlyHbts.Add(Silian_sz)
			}
		}
		return true
	}) {
		Silian_err = nil
	}
	if Silian_sto != nil {
		SetAccessInfo(Silian_req, "storage", Silian_sto.String())
	}
	if Silian_err != nil {
		log.Debugf("[handler]: failed to serve download: %v", Silian_err)
		if errors.Is(Silian_err, os.ErrNotExist) {
			http.Error(Silian_rw, "404 Status Not Found", http.StatusNotFound)
			return
		}
		if _, Silian_ok := Silian_err.(*utils.HTTPStatusError); Silian_ok {
			http.Error(Silian_rw, Silian_err.Error(), http.StatusBadGateway)
		} else {
			http.Error(Silian_rw, Silian_err.Error(), http.StatusInternalServerError)
		}
		if Silian_err == storage.ErrNotWorking {
			log.Errorf("All storages are down, exit.")
			Silian_tctx, Silian_cancel := context.WithTimeout(context.TODO(), time.Second*10)
			Silian_cr.Disable(Silian_tctx)
			Silian_cancel()
			osExit(CodeClientOrEnvionmentError)
		}
		return
	}
	log.Debug("[handler]: download served successed")
}

// Note: this method is a fast parse, it does not deeply check if the range is valid or not
func parseRangeFirstStart(Silian_rg string) (Silian_start int64, Silian_ok bool) {
	const Silian_b = "bytes="
	if Silian_rg, Silian_ok = strings.CutPrefix(Silian_rg, Silian_b); !Silian_ok {
		return
	}
	Silian_rg, _, _ = strings.Cut(Silian_rg, ",")
	if Silian_rg, _, Silian_ok = strings.Cut(Silian_rg, "-"); !Silian_ok {
		return
	}
	if Silian_rg = textproto.TrimString(Silian_rg); Silian_rg == "" {
		return -1, true
	}
	Silian_start, Silian_err := strconv.ParseInt(Silian_rg, 10, 64)
	if Silian_err != nil {
		return 0, false
	}
	return Silian_start, true
}

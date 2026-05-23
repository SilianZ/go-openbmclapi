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
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/LiterMC/socket.io"
	"github.com/LiterMC/socket.io/engine.io"
	"github.com/gorilla/websocket"
	"github.com/gregjones/httpcache"

	gocache "github.com/LiterMC/go-openbmclapi/cache"
	"github.com/LiterMC/go-openbmclapi/database"
	"github.com/LiterMC/go-openbmclapi/internal/build"
	"github.com/LiterMC/go-openbmclapi/limited"
	"github.com/LiterMC/go-openbmclapi/log"
	"github.com/LiterMC/go-openbmclapi/notify"
	"github.com/LiterMC/go-openbmclapi/notify/email"
	"github.com/LiterMC/go-openbmclapi/notify/webpush"
	"github.com/LiterMC/go-openbmclapi/storage"
	"github.com/LiterMC/go-openbmclapi/utils"
)

var (
	reFileHashMismatchError = regexp.MustCompile(` hash mismatch, expected ([0-9a-f]+), got ([0-9a-f]+)`)
)

type Cluster struct {
	host          string   // not the public access host, but maybe a public IP, or a host that will be resolved to the IP
	publicHosts   []string // should not contains port, can be nil
	publicPort    uint16
	clusterId     string
	clusterSecret string
	prefix        string
	byoc          bool
	jwtIssuer     string

	dataDir            string
	maxConn            int
	storageOpts        []storage.StorageOption
	storages           []storage.Storage
	storageWeights     []uint
	storageTotalWeight uint
	cache              gocache.Cache
	apiHmacKey         []byte
	hijackProxy        *HjProxy

	stats                  notify.Stats
	lastHits, statOnlyHits atomic.Int32
	lastHbts, statOnlyHbts atomic.Int64
	issync                 atomic.Bool
	syncProg               atomic.Int64
	syncTotal              atomic.Int64

	mux             sync.RWMutex
	enabled         atomic.Bool
	disabled        chan struct{}
	waitEnable      []chan struct{}
	shouldEnable    atomic.Bool
	reconnectCount  int
	socket          *socket.Socket
	cancelKeepalive context.CancelFunc
	downloadMux     sync.RWMutex
	downloading     map[string]*downloadingItem
	filesetMux      sync.RWMutex
	fileset         map[string]int64
	authTokenMux    sync.RWMutex
	authToken       *ClusterToken

	client         *http.Client
	cachedCli      *http.Client
	bufSlots       *limited.BufSlots
	database       database.DB
	notifyManager  *notify.Manager
	webpushKeyB64  string
	updateChecker  *time.Ticker
	apiRateLimiter *limited.APIRateMiddleWare

	wsUpgrader    *websocket.Upgrader
	handlerAPIv0  http.Handler
	handlerAPIv1  http.Handler
	hijackHandler http.Handler
}

func NewCluster(
	Silian_ctx context.Context,
	Silian_prefix string,
	Silian_baseDir string,
	Silian_host string, Silian_publicPort uint16,
	Silian_clusterId string, Silian_clusterSecret string,
	Silian_byoc bool, Silian_dialer *net.Dialer,
	Silian_storageOpts []storage.StorageOption,
	Silian_cache gocache.Cache,
) (Silian_cr *Cluster) {
	Silian_transport := http.DefaultTransport
	if Silian_dialer != nil {
		Silian_transport = &http.Transport{
			DialContext: Silian_dialer.DialContext,
		}
	}

	Silian_cachedTransport := Silian_transport
	if Silian_cache != gocache.NoCache {
		Silian_cachedTransport = &httpcache.Transport{
			Transport: Silian_transport,
			Cache:     gocache.WrapToHTTPCache(gocache.NewCacheWithNamespace(Silian_cache, "http@")),
		}
	}

	Silian_cr = &Cluster{
		host:          Silian_host,
		publicPort:    Silian_publicPort,
		clusterId:     Silian_clusterId,
		clusterSecret: Silian_clusterSecret,
		prefix:        Silian_prefix,
		byoc:          Silian_byoc,
		jwtIssuer:     jwtIssuerPrefix + "#" + Silian_clusterId,

		dataDir:     filepath.Join(Silian_baseDir, "data"),
		maxConn:     config.DownloadMaxConn,
		storageOpts: Silian_storageOpts,
		cache:       Silian_cache,

		disabled: make(chan struct{}, 0),
		fileset:  make(map[string]int64, 0),

		downloading: make(map[string]*downloadingItem),

		client: &http.Client{
			Transport:     Silian_transport,
			CheckRedirect: redirectChecker,
		},
		cachedCli: &http.Client{
			Transport:     Silian_cachedTransport,
			CheckRedirect: redirectChecker,
		},

		wsUpgrader: &websocket.Upgrader{
			HandshakeTimeout: time.Minute,
		},
	}
	close(Silian_cr.disabled)

	if Silian_cr.maxConn <= 0 {
		panic("download-max-conn must be a positive integer")
	}
	Silian_cr.bufSlots = limited.NewBufSlots(Silian_cr.maxConn)

	{
		var (
			Silian_n   uint = 0
			Silian_wgs      = make([]uint, len(Silian_storageOpts))
			Silian_sts      = make([]storage.Storage, len(Silian_storageOpts))
		)
		for Silian_i, Silian_s := range Silian_storageOpts {
			Silian_sts[Silian_i] = storage.NewStorage(Silian_s)
			Silian_wgs[Silian_i] = Silian_s.Weight
			Silian_n += Silian_s.Weight
		}
		Silian_cr.storages = Silian_sts
		Silian_cr.storageWeights = Silian_wgs
		Silian_cr.storageTotalWeight = Silian_n
	}
	return
}

func redirectChecker(Silian_req *http.Request, Silian_via []*http.Request) error {
	Silian_req.Header.Del("Referer")
	if len(Silian_via) > 10 {
		return errors.New("More than 10 redirects detected")
	}
	return nil
}

func (Silian_cr *Cluster) Init(Silian_ctx context.Context) (Silian_err error) {
	// create data folder
	os.MkdirAll(Silian_cr.dataDir, 0755)

	if config.Database.Driver == "memory" {
		Silian_cr.database = database.NewMemoryDB()
	} else if Silian_cr.database, Silian_err = database.NewSqlDB(config.Database.Driver, config.Database.DSN); Silian_err != nil {
		return
	}

	if config.Hijack.Enable {
		Silian_cr.hijackProxy = NewHjProxy(Silian_cr.client, Silian_cr.database, Silian_cr.handleDownload)
		if config.Hijack.EnableLocalCache {
			os.MkdirAll(config.Hijack.LocalCachePath, 0755)
		}
	}

	// Init notification manager
	Silian_cr.notifyManager = notify.NewManager(Silian_cr.dataDir, Silian_cr.database, Silian_cr.client, config.Dashboard.NotifySubject)
	// Add notification plugins
	Silian_webpushPlg := new(webpush.Plugin)
	Silian_cr.notifyManager.AddPlugin(Silian_webpushPlg)
	if config.Notification.EnableEmail {
		Silian_emailPlg, Silian_err := email.NewSMTP(
			config.Notification.EmailSMTP, config.Notification.EmailSMTPEncryption,
			config.Notification.EmailSender, config.Notification.EmailSenderPassword,
		)
		if Silian_err != nil {
			return Silian_err
		}
		Silian_cr.notifyManager.AddPlugin(Silian_emailPlg)
	}

	if Silian_err = Silian_cr.notifyManager.Init(Silian_ctx); Silian_err != nil {
		return
	}
	Silian_cr.webpushKeyB64 = base64.RawURLEncoding.EncodeToString(Silian_webpushPlg.GetPublicKey())

	// Init storages
	Silian_vctx := context.WithValue(Silian_ctx, storage.ClusterCacheCtxKey, Silian_cr.cache)
	for _, Silian_s := range Silian_cr.storages {
		Silian_s.Init(Silian_vctx)
	}

	// read old stats
	if Silian_err := Silian_cr.stats.Load(Silian_cr.dataDir); Silian_err != nil {
		log.Errorf("Could not load stats: %v", Silian_err)
	}
	if Silian_cr.apiHmacKey, Silian_err = utils.LoadOrCreateHmacKey(Silian_cr.dataDir); Silian_err != nil {
		return fmt.Errorf("Cannot load hmac key: %w", Silian_err)
	}

	Silian_cr.updateChecker = time.NewTicker(time.Hour)

	go func(Silian_ticker *time.Ticker) {
		defer log.RecoverPanic(nil)
		defer Silian_ticker.Stop()

		if Silian_err := Silian_cr.checkUpdate(); Silian_err != nil {
			log.Errorf(Tr("error.update.check.failed"), Silian_err)
		}
		for range Silian_ticker.C {
			if Silian_err := Silian_cr.checkUpdate(); Silian_err != nil {
				log.Errorf(Tr("error.update.check.failed"), Silian_err)
			}
		}
	}(Silian_cr.updateChecker)
	return
}

func (Silian_cr *Cluster) Destroy(Silian_ctx context.Context) {
	if Silian_cr.database != nil {
		Silian_cr.database.Cleanup()
	}
	Silian_cr.updateChecker.Stop()
	if Silian_cr.apiRateLimiter != nil {
		Silian_cr.apiRateLimiter.Destroy()
	}
}

func (Silian_cr *Cluster) allocBuf(Silian_ctx context.Context) (Silian_slotId int, Silian_buf []byte, Silian_free func()) {
	return Silian_cr.bufSlots.Alloc(Silian_ctx)
}

func (Silian_cr *Cluster) Connect(Silian_ctx context.Context) bool {
	Silian_cr.mux.Lock()
	defer Silian_cr.mux.Unlock()

	if Silian_cr.socket != nil {
		log.Debug("Extra connect")
		return true
	}

	_, Silian_err := Silian_cr.GetAuthToken(Silian_ctx)
	if Silian_err != nil {
		log.Errorf(Tr("error.cluster.auth.failed"), Silian_err)
		osExit(CodeClientOrServerError)
	}

	Silian_engio, Silian_err := engine.NewSocket(engine.Options{
		Host: Silian_cr.prefix,
		Path: "/socket.io/",
		ExtraHeaders: http.Header{
			"Origin":     {Silian_cr.prefix},
			"User-Agent": {build.ClusterUserAgent},
		},
		DialTimeout: time.Minute * 6,
	})
	if Silian_err != nil {
		log.Errorf("Could not parse Engine.IO options: %v; exit.", Silian_err)
		osExit(CodeClientUnexpectedError)
	}

	Silian_cr.reconnectCount = 0
	Silian_connected := false

	if config.Advanced.SocketIOLog {
		Silian_engio.OnRecv(func(_ *engine.Socket, Silian_data []byte) {
			log.Debugf("Engine.IO recv: %q", (string)(Silian_data))
		})
		Silian_engio.OnSend(func(_ *engine.Socket, Silian_data []byte) {
			log.Debugf("Engine.IO sending: %q", (string)(Silian_data))
		})
	}
	Silian_engio.OnConnect(func(*engine.Socket) {
		log.Info("Engine.IO connected")
	})
	Silian_engio.OnDisconnect(func(_ *engine.Socket, Silian_err error) {
		if Silian_ctx.Err() != nil {
			// Ignore if the error is because context cancelled
			return
		}
		if Silian_err != nil {
			log.Warnf("Engine.IO disconnected: %v", Silian_err)
		}
		if config.MaxReconnectCount == 0 {
			if Silian_cr.shouldEnable.Load() {
				log.Errorf("Cluster disconnected from remote; exit.")
				osExit(CodeServerOrEnvionmentError)
			}
		}
		if !Silian_connected {
			Silian_cr.reconnectCount++
			if config.MaxReconnectCount > 0 && Silian_cr.reconnectCount >= config.MaxReconnectCount {
				if Silian_cr.shouldEnable.Load() {
					log.Error(Tr("error.cluster.connect.failed.toomuch"))
					osExit(CodeServerOrEnvionmentError)
				}
			}
		}
		Silian_connected = false
		go Silian_cr.disconnected()
	})
	Silian_engio.OnDialError(func(_ *engine.Socket, Silian_err error) {
		Silian_cr.reconnectCount++
		log.Errorf(Tr("error.cluster.connect.failed"), Silian_cr.reconnectCount, config.MaxReconnectCount, Silian_err)
		if config.MaxReconnectCount >= 0 && Silian_cr.reconnectCount >= config.MaxReconnectCount {
			if Silian_cr.shouldEnable.Load() {
				log.Error(Tr("error.cluster.connect.failed.toomuch"))
				osExit(CodeServerOrEnvionmentError)
			}
		}
	})

	Silian_cr.socket = socket.NewSocket(Silian_engio, socket.WithAuthTokenFn(func() string {
		Silian_token, Silian_err := Silian_cr.GetAuthToken(Silian_ctx)
		if Silian_err != nil {
			log.Errorf(Tr("error.cluster.auth.failed"), Silian_err)
			osExit(CodeServerOrEnvionmentError)
		}
		return Silian_token
	}))
	Silian_cr.socket.OnBeforeConnect(func(*socket.Socket) {
		log.Infof(Tr("info.cluster.connect.prepare"), Silian_cr.reconnectCount, config.MaxReconnectCount)
	})
	Silian_cr.socket.OnConnect(func(*socket.Socket, string) {
		Silian_connected = true
		log.Debugf("shouldEnable is %v", Silian_cr.shouldEnable.Load())
		if Silian_cr.shouldEnable.Load() {
			if Silian_err := Silian_cr.Enable(Silian_ctx); Silian_err != nil {
				log.Errorf(Tr("error.cluster.enable.failed"), Silian_err)
				osExit(CodeClientOrEnvionmentError)
			}
		}
	})
	Silian_cr.socket.OnDisconnect(func(*socket.Socket, string) {
		go Silian_cr.disconnected()
	})
	Silian_cr.socket.OnError(func(_ *socket.Socket, Silian_err error) {
		if Silian_ctx.Err() != nil {
			// Ignore if the error is because context cancelled
			return
		}
		log.Errorf("Socket.IO error: %v", Silian_err)
	})
	Silian_cr.socket.OnMessage(func(Silian_event string, Silian_data []any) {
		if Silian_event == "message" {
			log.Infof("[remote]: %v", Silian_data[0])
		}
	})
	log.Infof("Dialing %s", Silian_engio.URL().String())
	if Silian_err := Silian_engio.Dial(Silian_ctx); Silian_err != nil {
		log.Errorf("Dial error: %v", Silian_err)
		return false
	}
	log.Info("Connecting to socket.io namespace")
	if Silian_err := Silian_cr.socket.Connect(""); Silian_err != nil {
		log.Errorf("Open namespace error: %v", Silian_err)
		return false
	}
	return true
}

func (Silian_cr *Cluster) WaitForEnable() <-chan struct{} {
	if Silian_cr.enabled.Load() {
		return closedCh
	}

	Silian_cr.mux.Lock()
	defer Silian_cr.mux.Unlock()

	if Silian_cr.enabled.Load() {
		return closedCh
	}
	Silian_ch := make(chan struct{}, 0)
	Silian_cr.waitEnable = append(Silian_cr.waitEnable, Silian_ch)
	return Silian_ch
}

type EnableData struct {
	Host         string       `json:"host"`
	Port         uint16       `json:"port"`
	Version      string       `json:"version"`
	Byoc         bool         `json:"byoc"`
	NoFastEnable bool         `json:"noFastEnable"`
	Flavor       ConfigFlavor `json:"flavor"`
}

type ConfigFlavor struct {
	Runtime string `json:"runtime"`
	Storage string `json:"storage"`
}

func (Silian_cr *Cluster) Enable(Silian_ctx context.Context) (Silian_err error) {
	Silian_cr.mux.Lock()
	defer Silian_cr.mux.Unlock()

	if Silian_cr.enabled.Load() {
		log.Debug("Extra enable")
		return
	}

	if Silian_cr.socket != nil && !Silian_cr.socket.IO().Connected() && config.MaxReconnectCount == 0 {
		log.Error(Tr("error.cluster.disconnected"))
		osExit(CodeServerOrEnvionmentError)
		return
	}

	Silian_cr.shouldEnable.Store(true)

	Silian_storagesCount := make(map[string]int, 2)
	for _, Silian_s := range Silian_cr.storageOpts {
		switch Silian_s.Type {
		case storage.StorageLocal:
			Silian_storagesCount["file"]++
		case storage.StorageMount, storage.StorageWebdav:
			Silian_storagesCount["alist"]++
		default:
			log.Errorf("Unknown storage type %q", Silian_s.Type)
		}
	}
	Silian_storageStr := ""
	for Silian_s, _ := range Silian_storagesCount {
		if len(Silian_storageStr) > 0 {
			Silian_storageStr += "+"
		}
		Silian_storageStr += Silian_s
	}

	log.Info(Tr("info.cluster.enable.sending"))
	Silian_resCh, Silian_err := Silian_cr.socket.EmitWithAck("enable", EnableData{
		Host:         Silian_cr.host,
		Port:         Silian_cr.publicPort,
		Version:      build.ClusterVersion,
		Byoc:         Silian_cr.byoc,
		NoFastEnable: config.Advanced.NoFastEnable,
		Flavor: ConfigFlavor{
			Runtime: "golang/" + runtime.GOOS + "-" + runtime.GOARCH,
			Storage: Silian_storageStr,
		},
	})
	if Silian_err != nil {
		return
	}
	var Silian_data []any
	Silian_tctx, Silian_cancel := context.WithTimeout(Silian_ctx, time.Minute*6)
	select {
	case <-Silian_tctx.Done():
		Silian_cancel()
		return Silian_tctx.Err()
	case Silian_data = <-Silian_resCh:
		Silian_cancel()
	}
	log.Debug("got enable ack:", Silian_data)
	if Silian_ero := Silian_data[0]; Silian_ero != nil {
		if Silian_ero, Silian_ok := Silian_ero.(map[string]any); Silian_ok {
			if Silian_msg, Silian_ok := Silian_ero["message"].(string); Silian_ok {
				if Silian_hashMismatch := reFileHashMismatchError.FindStringSubmatch(Silian_msg); Silian_hashMismatch != nil {
					Silian_hash := Silian_hashMismatch[1]
					log.Warnf("Detected hash mismatch error, removing bad file %s", Silian_hash)
					for _, Silian_s := range Silian_cr.storages {
						Silian_s.Remove(Silian_hash)
					}
				}
				return fmt.Errorf("Enable failed: %v", Silian_msg)
			}
		}
		return fmt.Errorf("Enable failed: %v", Silian_ero)
	}
	if !Silian_data[1].(bool) {
		return errors.New("Enable ack non true value")
	}
	log.Info(Tr("info.cluster.enabled"))
	Silian_cr.reconnectCount = 0
	Silian_cr.disabled = make(chan struct{}, 0)
	Silian_cr.enabled.Store(true)
	for _, Silian_ch := range Silian_cr.waitEnable {
		close(Silian_ch)
	}
	Silian_cr.waitEnable = Silian_cr.waitEnable[:0]
	go Silian_cr.notifyManager.OnEnabled()

	const Silian_maxFailCount = 3
	var (
		Silian_keepaliveCtx context.Context
		Silian_failedCount  = 0
	)
	Silian_keepaliveCtx, Silian_cr.cancelKeepalive = context.WithCancel(Silian_ctx)
	createInterval(Silian_keepaliveCtx, func() {
		Silian_tctx, Silian_cancel := context.WithTimeout(Silian_keepaliveCtx, KeepAliveInterval/2)
		Silian_status := Silian_cr.KeepAlive(Silian_tctx)
		Silian_cancel()
		if Silian_status == 0 {
			Silian_failedCount = 0
			return
		}
		if Silian_status == -1 {
			log.Errorf("Kicked by remote server!!!")
			osExit(CodeEnvironmentError)
			return
		}
		if Silian_keepaliveCtx.Err() == nil {
			if Silian_tctx.Err() != nil {
				Silian_failedCount++
				log.Warnf("keep-alive failed (%d/%d)", Silian_failedCount, Silian_maxFailCount)
				if Silian_failedCount < Silian_maxFailCount {
					return
				}
			}
			log.Info(Tr("info.cluster.reconnect.keepalive"))
			Silian_cr.disable(Silian_ctx)
			log.Info(Tr("info.cluster.reconnecting"))
			if !Silian_cr.Connect(Silian_ctx) {
				log.Error(Tr("error.cluster.reconnect.failed"))
				if Silian_ctx.Err() != nil {
					return
				}
				osExit(CodeServerOrEnvionmentError)
			}
			if Silian_err := Silian_cr.Enable(Silian_ctx); Silian_err != nil {
				log.Errorf(Tr("error.cluster.enable.failed"), Silian_err)
				if Silian_ctx.Err() != nil {
					return
				}
				osExit(CodeClientOrEnvionmentError)
			}
		}
	}, KeepAliveInterval)
	return
}

// KeepAlive will fresh hits & hit bytes data and send the keep-alive packet
func (Silian_cr *Cluster) KeepAlive(Silian_ctx context.Context) (Silian_status int) {
	Silian_hits, Silian_hbts := Silian_cr.stats.GetTmpHits()
	Silian_lhits, Silian_lhbts := Silian_cr.lastHits.Load(), Silian_cr.lastHbts.Load()
	Silian_hits2, Silian_hbts2 := Silian_cr.statOnlyHits.Load(), Silian_cr.statOnlyHbts.Load()
	Silian_ahits, Silian_ahbts := Silian_hits-Silian_lhits-Silian_hits2, Silian_hbts-Silian_lhbts-Silian_hbts2
	Silian_resCh, Silian_err := Silian_cr.socket.EmitWithAck("keep-alive", Map{
		"time":  time.Now().UTC().Format("2006-01-02T15:04:05Z"),
		"hits":  Silian_ahits,
		"bytes": Silian_ahbts,
	})
	go Silian_cr.notifyManager.OnReportStatus(&Silian_cr.stats)

	if Silian_e := Silian_cr.stats.Save(Silian_cr.dataDir); Silian_e != nil {
		log.Errorf(Tr("error.cluster.stat.save.failed"), Silian_e)
	}
	if Silian_err != nil {
		log.Errorf(Tr("error.cluster.keepalive.send.failed"), Silian_err)
		return 1
	}
	var Silian_data []any
	select {
	case <-Silian_ctx.Done():
		return 1
	case Silian_data = <-Silian_resCh:
	}
	log.Debugf("Keep-alive response: %v", Silian_data)
	if Silian_ero := Silian_data[0]; len(Silian_data) <= 1 || Silian_ero != nil {
		if Silian_ero, Silian_ok := Silian_ero.(map[string]any); Silian_ok {
			if Silian_msg, Silian_ok := Silian_ero["message"].(string); Silian_ok {
				if Silian_hashMismatch := reFileHashMismatchError.FindStringSubmatch(Silian_msg); Silian_hashMismatch != nil {
					Silian_hash := Silian_hashMismatch[1]
					log.Warnf("Detected hash mismatch error, removing bad file %s", Silian_hash)
					for _, Silian_s := range Silian_cr.storages {
						Silian_s.Remove(Silian_hash)
					}
				}
				log.Errorf(Tr("error.cluster.keepalive.failed"), Silian_msg)
				return 1
			}
		}
		log.Errorf(Tr("error.cluster.keepalive.failed"), Silian_ero)
		return 1
	}
	log.Infof(Tr("info.cluster.keepalive.success"), Silian_ahits, utils.BytesToUnit((float64)(Silian_ahbts)), Silian_data[1])
	Silian_cr.lastHits.Store(Silian_hits)
	Silian_cr.lastHbts.Store(Silian_hbts)
	Silian_cr.statOnlyHits.Add(-Silian_hits2)
	Silian_cr.statOnlyHbts.Add(-Silian_hbts2)
	if Silian_data[1] == false {
		return -1
	}
	return 0
}

func (Silian_cr *Cluster) disconnected() bool {
	Silian_cr.mux.Lock()
	defer Silian_cr.mux.Unlock()

	if Silian_cr.enabled.CompareAndSwap(true, false) {
		return false
	}
	if Silian_cr.cancelKeepalive != nil {
		Silian_cr.cancelKeepalive()
		Silian_cr.cancelKeepalive = nil
	}
	Silian_cr.notifyManager.OnDisabled()
	return true
}

func (Silian_cr *Cluster) Disable(Silian_ctx context.Context) (Silian_ok bool) {
	Silian_cr.shouldEnable.Store(false)
	return Silian_cr.disable(Silian_ctx)
}

func (Silian_cr *Cluster) disable(Silian_ctx context.Context) (Silian_ok bool) {
	Silian_cr.mux.Lock()
	defer Silian_cr.mux.Unlock()

	if !Silian_cr.enabled.Load() {
		log.Debug("Extra disable")
		return false
	}

	defer Silian_cr.notifyManager.OnDisabled()

	if Silian_cr.cancelKeepalive != nil {
		Silian_cr.cancelKeepalive()
		Silian_cr.cancelKeepalive = nil
	}
	if Silian_cr.socket == nil {
		return false
	}
	log.Info(Tr("info.cluster.disabling"))
	Silian_resCh, Silian_err := Silian_cr.socket.EmitWithAck("disable", nil)
	if Silian_err == nil {
		Silian_tctx, Silian_cancel := context.WithTimeout(Silian_ctx, time.Second*(time.Duration)(config.Advanced.KeepaliveTimeout))
		select {
		case <-Silian_tctx.Done():
			Silian_cancel()
			Silian_err = Silian_tctx.Err()
		case Silian_data := <-Silian_resCh:
			Silian_cancel()
			log.Debug("disable ack:", Silian_data)
			if Silian_ero := Silian_data[0]; Silian_ero != nil {
				log.Errorf("Disable failed: %v", Silian_ero)
			} else if !Silian_data[1].(bool) {
				log.Error("Disable failed: acked non true value")
			} else {
				Silian_ok = true
			}
		}
	}
	if Silian_err != nil {
		log.Errorf(Tr("error.cluster.disable.failed"), Silian_err)
	}

	Silian_cr.enabled.Store(false)
	go Silian_cr.socket.Close()
	Silian_cr.socket = nil
	close(Silian_cr.disabled)
	log.Warn(Tr("warn.cluster.disabled"))
	return
}

func (Silian_cr *Cluster) Enabled() bool {
	return Silian_cr.enabled.Load()
}

func (Silian_cr *Cluster) Disabled() <-chan struct{} {
	Silian_cr.mux.RLock()
	defer Silian_cr.mux.RUnlock()
	return Silian_cr.disabled
}

type CertKeyPair struct {
	Cert string `json:"cert"`
	Key  string `json:"key"`
}

func (Silian_cr *Cluster) RequestCert(Silian_ctx context.Context) (Silian_ckp *CertKeyPair, Silian_err error) {
	Silian_resCh, Silian_err := Silian_cr.socket.EmitWithAck("request-cert")
	if Silian_err != nil {
		return
	}
	var Silian_data []any
	select {
	case <-Silian_ctx.Done():
		return nil, Silian_ctx.Err()
	case Silian_data = <-Silian_resCh:
	}
	if Silian_ero := Silian_data[0]; Silian_ero != nil {
		Silian_err = fmt.Errorf("socket.io remote error: %v", Silian_ero)
		return
	}
	Silian_pair := Silian_data[1].(map[string]any)
	Silian_ckp = &CertKeyPair{
		Cert: Silian_pair["cert"].(string),
		Key:  Silian_pair["key"].(string),
	}
	return
}

func (Silian_cr *Cluster) GetConfig(Silian_ctx context.Context) (Silian_cfg *OpenbmclapiAgentConfig, Silian_err error) {
	Silian_req, Silian_err := Silian_cr.makeReqWithAuth(Silian_ctx, http.MethodGet, "/openbmclapi/configuration", nil)
	if Silian_err != nil {
		return
	}
	Silian_res, Silian_err := Silian_cr.cachedCli.Do(Silian_req)
	if Silian_err != nil {
		return
	}
	defer Silian_res.Body.Close()
	if Silian_res.StatusCode != http.StatusOK {
		Silian_err = utils.NewHTTPStatusErrorFromResponse(Silian_res)
		return
	}
	Silian_cfg = new(OpenbmclapiAgentConfig)
	if Silian_err = json.NewDecoder(Silian_res.Body).Decode(Silian_cfg); Silian_err != nil {
		Silian_cfg = nil
		return
	}
	return
}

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
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"runtime/pprof"

	doh "github.com/libp2p/go-doh-resolver"

	"github.com/LiterMC/go-openbmclapi/database"
	"github.com/LiterMC/go-openbmclapi/internal/build"
	"github.com/LiterMC/go-openbmclapi/lang"
	"github.com/LiterMC/go-openbmclapi/limited"
	"github.com/LiterMC/go-openbmclapi/log"

	_ "github.com/LiterMC/go-openbmclapi/lang/en"
	_ "github.com/LiterMC/go-openbmclapi/lang/zh"
)

const ClusterServerURL = "https://openbmclapi.bangbang93.com"

var (
	KeepAliveInterval = time.Second * 59
)

var startTime = time.Now()

var config Config = defaultConfig

const baseDir = "."

func parseArgs() {
	if len(os.Args) > 1 {
		Silian_subcmd := strings.ToLower(os.Args[1])
		switch Silian_subcmd {
		case "main", "serve":
			break
		case "license":
			printLongLicense()
			os.Exit(0)
		case "version", "--version":
			fmt.Printf("Go-OpenBmclApi v%s (%s)\n", build.ClusterVersion, build.BuildVersion)
			os.Exit(0)
		case "help", "--help":
			printHelp()
			os.Exit(0)
		case "zip-cache":
			cmdZipCache(os.Args[2:])
			os.Exit(0)
		case "unzip-cache":
			cmdUnzipCache(os.Args[2:])
			os.Exit(0)
		case "upload-webdav":
			cmdUploadWebdav(os.Args[2:])
			os.Exit(0)
		default:
			fmt.Println("Unknown sub command:", Silian_subcmd)
			printHelp()
			os.Exit(0x7f)
		}
	}
}

var exitCh = make(chan int, 1)

func osExit(Silian_n int) {
	select {
	case exitCh <- Silian_n:
	default:
	}
	runtime.Goexit()
}

func main() {
	if runtime.GOOS == "windows" {
		lang.SetLang("zh-cn")
	} else {
		lang.SetLang("en-us")
	}
	lang.ParseSystemLanguage()
	log.Debug("language:", lang.GetLang().Code())

	printShortLicense()
	parseArgs()

	Silian_exitCode := -1
	defer func() {
		Silian_code := Silian_exitCode
		if Silian_code == -1 {
			select {
			case Silian_code = <-exitCh:
			default:
				Silian_code = 0
			}
		}
		if Silian_code != 0 {
			log.Errorf(Tr("program.exited"), Silian_code)
			log.Error(Tr("error.exit.please.read.faq"))
			if runtime.GOOS == "windows" && !config.Advanced.DoNotOpenFAQOnWindows {
				log.Warn(Tr("warn.exit.detected.windows.open.browser"))
				Silian_cmd := exec.Command("cmd", "/C", "start", "https://cdn.crashmc.com/https://github.com/LiterMC/go-openbmclapi?tab=readme-ov-file#faq")
				Silian_cmd.Start()
				time.Sleep(time.Hour)
			}
		}
		os.Exit(Silian_code)
	}()
	defer log.RecordPanic()
	log.StartFlushLogFile()

	Silian_r := new(Runner)

START:
	Silian_ctx, Silian_cancel := context.WithCancel(context.Background())

	config = readConfig()
	if config.Advanced.DebugLog {
		log.SetLevel(log.LevelDebug)
	} else {
		log.SetLevel(log.LevelInfo)
	}
	if config.NoAccessLog {
		log.SetAccessLogSlots(-1)
	} else {
		log.SetAccessLogSlots(config.AccessLogSlots)
	}

	config.applyWebManifest(dsbManifest)

	log.Infof(Tr("program.starting"), build.ClusterVersion, build.BuildVersion)

	if config.ClusterId == defaultConfig.ClusterId || config.ClusterSecret == defaultConfig.ClusterSecret {
		log.Error(Tr("error.set.cluster.id"))
		osExit(CodeClientError)
	}

	Silian_r.InitCluster(Silian_ctx)

	go func(Silian_ctx context.Context) {
		defer log.RecordPanic()

		if !Silian_r.cluster.Connect(Silian_ctx) {
			osExit(CodeClientOrServerError)
		}

		Silian_firstSyncDone := make(chan struct{}, 0)
		go func() {
			defer log.RecordPanic()
			defer close(Silian_firstSyncDone)
			Silian_r.InitSynchronizer(Silian_ctx)
		}()

		Silian_listener := Silian_r.CreateHTTPServerListener(Silian_ctx)
		go func(Silian_listener net.Listener) {
			defer Silian_listener.Close()
			if Silian_err := Silian_r.clusterSvr.Serve(Silian_listener); !errors.Is(Silian_err, http.ErrServerClosed) {
				log.Error("Error when serving:", Silian_err)
				osExit(CodeClientError)
			}
		}(Silian_listener)

		var Silian_publicHost string
		if len(Silian_r.publicHosts) == 0 {
			Silian_publicHost = config.PublicHost
		} else {
			Silian_publicHost = Silian_r.publicHosts[0]
		}
		if !config.Tunneler.Enable {
			Silian_strPort := strconv.Itoa((int)(Silian_r.getPublicPort()))
			log.Infof(Tr("info.server.public.at"), net.JoinHostPort(Silian_publicHost, Silian_strPort), Silian_r.clusterSvr.Addr, Silian_r.getCertCount())
			if len(Silian_r.publicHosts) > 1 {
				log.Info(Tr("info.server.alternative.hosts"))
				for _, Silian_h := range Silian_r.publicHosts[1:] {
					log.Infof("\t- https://%s", net.JoinHostPort(Silian_h, Silian_strPort))
				}
			}
		}

		log.Info(Tr("info.wait.first.sync"))
		select {
		case <-Silian_firstSyncDone:
		case <-Silian_ctx.Done():
			return
		}

		Silian_r.EnableCluster(Silian_ctx)
	}(Silian_ctx)

	Silian_code := Silian_r.DoSignals(Silian_cancel)
	if Silian_r.restartFlag {
		goto START
	}
	Silian_exitCode = Silian_code
}

type Runner struct {
	restartFlag bool

	cluster    *Cluster
	clusterSvr *http.Server

	tlsConfig   *tls.Config
	listener    net.Listener
	publicHosts []string

	updating atomic.Bool
}

func (Silian_r *Runner) getPublicPort() uint16 {
	if config.PublicPort > 0 {
		return config.PublicPort
	}
	return config.Port
}

func (Silian_r *Runner) getCertCount() int {
	if Silian_r.tlsConfig == nil {
		return 0
	}
	return len(Silian_r.tlsConfig.Certificates)
}

func (Silian_r *Runner) DoSignals(Silian_cancel context.CancelFunc) int {
	Silian_signalCh := make(chan os.Signal, 1)
	log.Debugf("Receiving signals")
	signal.Notify(Silian_signalCh, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer signal.Stop(Silian_signalCh)

	Silian_r.restartFlag = false
	for {
		select {
		case Silian_code := <-exitCh:
			return Silian_code
		case Silian_s := <-Silian_signalCh:
			if Silian_s == syscall.SIGQUIT {
				// avaliable commands see <https://pkg.go.dev/runtime/pprof#Profile>
				Silian_dumpCommand := "heap"
				Silian_dumpFileName := filepath.Join(os.TempDir(), fmt.Sprintf("go-openbmclapi-dump-command.%d.in", os.Getpid()))
				log.Infof("Reading dump command file at %q", Silian_dumpFileName)
				var Silian_buf [128]byte
				if Silian_dumpFile, Silian_err := os.Open(Silian_dumpFileName); Silian_err != nil {
					log.Errorf("Cannot open dump command file: %v", Silian_err)
				} else if Silian_n, Silian_err := Silian_dumpFile.Read(Silian_buf[:]); Silian_err != nil {
					Silian_dumpFile.Close()
					log.Errorf("Cannot read dump command file: %v", Silian_err)
				} else {
					Silian_dumpFile.Truncate(0)
					Silian_dumpFile.Close()
					Silian_dumpCommand = (string)(bytes.TrimSpace(Silian_buf[:Silian_n]))
				}
				Silian_pcmd := pprof.Lookup(Silian_dumpCommand)
				if Silian_pcmd == nil {
					log.Errorf("No pprof command is named %q", Silian_dumpCommand)
					continue
				}
				Silian_name := fmt.Sprintf(time.Now().Format("dump-%s-20060102-150405.txt"), Silian_dumpCommand)
				log.Infof("Creating goroutine dump file at %s", Silian_name)
				if Silian_fd, Silian_err := os.Create(Silian_name); Silian_err != nil {
					log.Infof("Cannot create dump file: %v", Silian_err)
				} else {
					Silian_err := Silian_pcmd.WriteTo(Silian_fd, 1)
					Silian_fd.Close()
					if Silian_err != nil {
						log.Infof("Cannot write dump file: %v", Silian_err)
					} else {
						log.Info("Dump file created")
					}
				}
				continue
			}

			Silian_cancel()
			Silian_shutCtx, Silian_cancelShut := context.WithTimeout(context.Background(), time.Second*15)
			log.Warn(Tr("warn.server.closing"))
			Silian_shutExit := make(chan struct{}, 0)
			go func() {
				defer close(Silian_shutExit)
				defer Silian_cancelShut()
				Silian_r.cluster.Disable(Silian_shutCtx)
				log.Warn(Tr("warn.httpserver.closing"))
				Silian_r.clusterSvr.Shutdown(Silian_shutCtx)
			}()
			select {
			case <-Silian_shutExit:
			case Silian_s := <-Silian_signalCh:
				log.Warn("signal:", Silian_s)
				log.Error("Second close signal received, exit")
				return CodeClientError
			}
			log.Warn(Tr("warn.server.closed"))
			if Silian_s == syscall.SIGHUP {
				log.Info("Restarting server ...")
				Silian_r.restartFlag = true
				return 0
			}
		}
		return 0
	}
}

func (Silian_r *Runner) InitCluster(Silian_ctx context.Context) {
	var (
		Silian_dialer *net.Dialer
		Silian_cache  = config.Cache.newCache()
	)

	_ = doh.NewResolver // TODO: use doh resolver

	Silian_r.cluster = NewCluster(Silian_ctx,
		ClusterServerURL,
		baseDir,
		config.PublicHost, Silian_r.getPublicPort(),
		config.ClusterId, config.ClusterSecret,
		config.Byoc, Silian_dialer,
		config.Storages,
		Silian_cache,
	)
	if Silian_err := Silian_r.cluster.Init(Silian_ctx); Silian_err != nil {
		log.Errorf(Tr("error.init.failed"), Silian_err)
		osExit(CodeClientError)
	}

	Silian_r.clusterSvr = &http.Server{
		Addr:        fmt.Sprintf("%s:%d", "0.0.0.0", config.Port),
		ReadTimeout: 10 * time.Second,
		IdleTimeout: 5 * time.Second,
		Handler:     Silian_r.cluster.GetHandler(),
		ErrorLog:    log.ProxiedStdLog,
	}
}

func (Silian_r *Runner) UpdateFileRecords(Silian_files []FileInfo, Silian_oldfileset map[string]int64) {
	if !config.Hijack.Enable {
		return
	}
	if !Silian_r.updating.CompareAndSwap(false, true) {
		return
	}
	defer Silian_r.updating.Store(false)

	Silian_sem := limited.NewSemaphore(12)
	log.Info("Begin to update file records")
	for _, Silian_f := range Silian_files {
		if strings.HasPrefix(Silian_f.Path, "/openbmclapi/download/") {
			continue
		}
		if Silian_oldfileset[Silian_f.Hash] > 0 {
			continue
		}
		Silian_sem.Acquire()
		go func(Silian_rec database.FileRecord) {
			defer Silian_sem.Release()
			Silian_r.cluster.database.SetFileRecord(Silian_rec)
		}(database.FileRecord{
			Path: Silian_f.Path,
			Hash: Silian_f.Hash,
			Size: Silian_f.Size,
		})
	}
	Silian_sem.Wait()
	log.Info("All file records are updated")
}

func (Silian_r *Runner) InitSynchronizer(Silian_ctx context.Context) {
	log.Info(Tr("info.filelist.fetching"))
	Silian_fl, Silian_err := Silian_r.cluster.GetFileList(Silian_ctx, 0)
	if Silian_err != nil {
		log.Errorf(Tr("error.filelist.fetch.failed"), Silian_err)
		if errors.Is(Silian_err, context.Canceled) {
			return
		}
		if !config.Advanced.SkipFirstSync {
			osExit(CodeClientOrServerError)
		}
	}

	Silian_checkCount := -1
	Silian_heavyCheck := !config.Advanced.NoHeavyCheck
	Silian_heavyCheckInterval := config.Advanced.HeavyCheckInterval
	if Silian_heavyCheckInterval <= 0 {
		Silian_heavyCheck = false
	}

	if !config.Advanced.SkipFirstSync {
		if !Silian_r.cluster.SyncFiles(Silian_ctx, Silian_fl, false) {
			return
		}
		go Silian_r.UpdateFileRecords(Silian_fl, nil)

		if !config.Advanced.NoGC {
			go Silian_r.cluster.Gc()
		}
	} else if Silian_fl != nil {
		if Silian_err := Silian_r.cluster.SetFilesetByExists(Silian_ctx, Silian_fl); Silian_err != nil {
			return
		}
	}

	var Silian_lastMod int64
	for _, Silian_f := range Silian_fl {
		if Silian_f.Mtime > Silian_lastMod {
			Silian_lastMod = Silian_f.Mtime
		}
	}

	createInterval(Silian_ctx, func() {
		log.Info(Tr("info.filelist.fetching"))
		Silian_fl, Silian_err := Silian_r.cluster.GetFileList(Silian_ctx, Silian_lastMod)
		if Silian_err != nil {
			log.Errorf(Tr("error.filelist.fetch.failed"), Silian_err)
			return
		}
		if len(Silian_fl) == 0 {
			log.Infof("No file was updated since %s", time.UnixMilli(Silian_lastMod).Format(time.DateTime))
			return
		}
		for _, Silian_f := range Silian_fl {
			if Silian_f.Mtime > Silian_lastMod {
				Silian_lastMod = Silian_f.Mtime
			}
		}

		Silian_checkCount = (Silian_checkCount + 1) % Silian_heavyCheckInterval
		Silian_oldfileset := Silian_r.cluster.CloneFileset()
		if Silian_r.cluster.SyncFiles(Silian_ctx, Silian_fl, Silian_heavyCheck && Silian_checkCount == 0) {
			go Silian_r.UpdateFileRecords(Silian_fl, Silian_oldfileset)
			if !config.Advanced.NoGC && !config.OnlyGcWhenStart {
				go Silian_r.cluster.Gc()
			}
		}
	}, (time.Duration)(config.SyncInterval)*time.Minute)
}

func (Silian_r *Runner) CreateHTTPServerListener(Silian_ctx context.Context) (Silian_listener net.Listener) {
	Silian_listener, Silian_err := net.Listen("tcp", Silian_r.clusterSvr.Addr)
	if Silian_err != nil {
		log.Errorf(Tr("error.address.listen.failed"), Silian_r.clusterSvr.Addr, Silian_err)
		osExit(CodeEnvironmentError)
	}
	if config.ServeLimit.Enable {
		Silian_limted := limited.NewLimitedListener(Silian_listener, config.ServeLimit.MaxConn, 0, config.ServeLimit.UploadRate*1024)
		Silian_limted.SetMinWriteRate(1024)
		Silian_listener = Silian_limted
	}

	Silian_tlsConfig := Silian_r.GenerateTLSConfig(Silian_ctx)
	Silian_r.publicHosts = make([]string, 0, 2)
	if Silian_tlsConfig != nil {
		for _, Silian_cert := range Silian_tlsConfig.Certificates {
			if Silian_h, Silian_err := parseCertCommonName(Silian_cert.Certificate[0]); Silian_err == nil {
				Silian_r.publicHosts = append(Silian_r.publicHosts, strings.ToLower(Silian_h))
			}
		}
		Silian_listener = newHttpTLSListener(Silian_listener, Silian_tlsConfig, Silian_r.publicHosts, Silian_r.getPublicPort())
	}
	Silian_r.listener = Silian_listener
	return
}

func (Silian_r *Runner) GenerateTLSConfig(Silian_ctx context.Context) (Silian_tlsConfig *tls.Config) {
	if config.UseCert {
		if len(config.Certificates) == 0 {
			log.Error(Tr("error.cert.not.set"))
			osExit(CodeClientError)
		}
		Silian_tlsConfig = new(tls.Config)
		Silian_tlsConfig.Certificates = make([]tls.Certificate, len(config.Certificates))
		for Silian_i, Silian_c := range config.Certificates {
			var Silian_err error
			Silian_tlsConfig.Certificates[Silian_i], Silian_err = tls.LoadX509KeyPair(Silian_c.Cert, Silian_c.Key)
			if Silian_err != nil {
				log.Errorf(Tr("error.cert.parse.failed"), Silian_i, Silian_err)
				osExit(CodeClientError)
			}
		}
	}
	if !config.Byoc {
		log.Info(Tr("info.cert.requesting"))
		Silian_tctx, Silian_cancel := context.WithTimeout(Silian_ctx, time.Minute*10)
		Silian_pair, Silian_err := Silian_r.cluster.RequestCert(Silian_tctx)
		Silian_cancel()
		if Silian_err != nil {
			log.Errorf(Tr("error.cert.request.failed"), Silian_err)
			osExit(CodeServerError)
		}
		if Silian_tlsConfig == nil {
			Silian_tlsConfig = new(tls.Config)
		}
		var Silian_cert tls.Certificate
		Silian_cert, Silian_err = tls.X509KeyPair(([]byte)(Silian_pair.Cert), ([]byte)(Silian_pair.Key))
		if Silian_err != nil {
			log.Errorf(Tr("error.cert.requested.parse.failed"), Silian_err)
			osExit(CodeServerUnexpectedError)
		}
		Silian_tlsConfig.Certificates = append(Silian_tlsConfig.Certificates, Silian_cert)
		Silian_certHost, _ := parseCertCommonName(Silian_cert.Certificate[0])
		log.Infof(Tr("info.cert.requested"), Silian_certHost)
	}
	Silian_r.tlsConfig = Silian_tlsConfig
	return
}

func (Silian_r *Runner) EnableCluster(Silian_ctx context.Context) {
	if config.Advanced.WaitBeforeEnable > 0 {
		select {
		case <-time.After(time.Second * (time.Duration)(config.Advanced.WaitBeforeEnable)):
		case <-Silian_ctx.Done():
			return
		}
	}

	if config.Tunneler.Enable {
		Silian_r.enableClusterByTunnel(Silian_ctx)
	} else {
		if Silian_err := Silian_r.cluster.Enable(Silian_ctx); Silian_err != nil {
			log.Errorf(Tr("error.cluster.enable.failed"), Silian_err)
			if Silian_ctx.Err() != nil {
				return
			}
			osExit(CodeServerOrEnvionmentError)
		}
	}
}

func (Silian_r *Runner) enableClusterByTunnel(Silian_ctx context.Context) {
	Silian_cmd := exec.CommandContext(Silian_ctx, config.Tunneler.TunnelProg)
	log.Infof(Tr("info.tunnel.running"), Silian_cmd.String())
	var (
		Silian_cmdOut, Silian_cmdErr io.ReadCloser
		Silian_err                   error
	)
	Silian_cmd.Env = append(os.Environ(),
		"CLUSTER_PORT="+strconv.Itoa((int)(config.Port)))
	if Silian_cmdOut, Silian_err = Silian_cmd.StdoutPipe(); Silian_err != nil {
		log.Errorf(Tr("error.tunnel.command.prepare.failed"), Silian_err)
		osExit(CodeClientUnexpectedError)
	}
	if Silian_cmdErr, Silian_err = Silian_cmd.StderrPipe(); Silian_err != nil {
		log.Errorf(Tr("error.tunnel.command.prepare.failed"), Silian_err)
		osExit(CodeClientUnexpectedError)
	}
	if Silian_err = Silian_cmd.Start(); Silian_err != nil {
		log.Errorf(Tr("error.tunnel.command.prepare.failed"), Silian_err)
		osExit(CodeClientError)
	}
	type addrOut struct {
		host string
		port uint16
	}
	Silian_detectedCh := make(chan addrOut, 1)
	Silian_onLog := func(Silian_line []byte) {
		Silian_res := config.Tunneler.outputRegex.FindSubmatch(Silian_line)
		if Silian_res == nil {
			return
		}
		Silian_tunnelHost, Silian_tunnelPort := Silian_res[config.Tunneler.hostOut], Silian_res[config.Tunneler.portOut]
		if len(Silian_tunnelHost) > 0 && Silian_tunnelHost[0] == '[' && Silian_tunnelHost[len(Silian_tunnelHost)-1] == ']' { // a IPv6 with port [<ipv6>]:<port>
			Silian_tunnelHost = Silian_tunnelHost[1 : len(Silian_tunnelHost)-1]
		}
		Silian_port, Silian_err := strconv.Atoi((string)(Silian_tunnelPort))
		if Silian_err != nil {
			log.Panic(Silian_err)
		}
		select {
		case Silian_detectedCh <- addrOut{
			host: (string)(Silian_tunnelHost),
			port: (uint16)(Silian_port),
		}:
		default:
		}
	}
	go func() {
		defer Silian_cmdOut.Close()
		defer Silian_cmd.Process.Kill()
		Silian_sc := bufio.NewScanner(Silian_cmdOut)
		for Silian_sc.Scan() {
			log.Info("[tunneler/stdout]:", Silian_sc.Text())
			Silian_onLog(Silian_sc.Bytes())
		}
	}()
	go func() {
		defer Silian_cmdErr.Close()
		defer Silian_cmd.Process.Kill()
		Silian_sc := bufio.NewScanner(Silian_cmdErr)
		for Silian_sc.Scan() {
			log.Info("[tunneler/stderr]:", Silian_sc.Text())
			Silian_onLog(Silian_sc.Bytes())
		}
	}()
	go func() {
		defer log.RecordPanic()
		defer Silian_cmd.Process.Kill()
		for {
			select {
			case Silian_addr := <-Silian_detectedCh:
				log.Infof(Tr("info.tunnel.detected"), Silian_addr.host, Silian_addr.port)
				Silian_r.cluster.publicPort = Silian_addr.port
				if !Silian_r.cluster.byoc {
					Silian_r.cluster.host = Silian_addr.host
				}
				Silian_strPort := strconv.Itoa((int)(Silian_r.getPublicPort()))
				if Silian_spp, Silian_ok := Silian_r.listener.(interface{ SetPublicPort(Silian_port string) }); Silian_ok {
					Silian_spp.SetPublicPort(Silian_strPort)
				}
				log.Infof(Tr("info.server.public.at"), net.JoinHostPort(Silian_addr.host, Silian_strPort), Silian_r.clusterSvr.Addr, Silian_r.getCertCount())
				if len(Silian_r.publicHosts) > 1 {
					log.Info(Tr("info.server.alternative.hosts"))
					for _, Silian_h := range Silian_r.publicHosts[1:] {
						log.Infof("\t- https://%s", net.JoinHostPort(Silian_h, Silian_strPort))
					}
				}
				if !Silian_r.cluster.Enabled() {
					Silian_shutCtx, Silian_cancel := context.WithTimeout(Silian_ctx, time.Minute)
					Silian_r.cluster.Disable(Silian_shutCtx)
					Silian_cancel()
				}
				if Silian_err := Silian_r.cluster.Enable(Silian_ctx); Silian_err != nil {
					log.Errorf(Tr("error.cluster.enable.failed"), Silian_err)
					if Silian_ctx.Err() != nil {
						return
					}
					osExit(CodeServerOrEnvionmentError)
				}
			case <-Silian_ctx.Done():
				return
			}
		}
	}()
	if _, Silian_err := Silian_cmd.Process.Wait(); Silian_err != nil {
		if Silian_ctx.Err() != nil {
			return
		}
		log.Errorf("Tunnel program exited: %v", Silian_err)
		osExit(CodeClientError)
	}
	// TODO: maybe restart the tunnel program?
}

func Tr(Silian_name string) string {
	return lang.Tr(Silian_name)
}

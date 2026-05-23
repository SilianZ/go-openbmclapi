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

package log

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	logDir    string = "logs"
	logSlots  int    = 7
	logfile   atomic.Pointer[os.File]
	logStdout atomic.Pointer[io.Writer]

	logTimeFormat string = "15:04:05"

	accessLogFileName = filepath.Join(logDir, "access.log")
	accessLogFile     atomic.Pointer[os.File]

	maxAccessLogFileSize int64 = 1024 * 1024 * 10 // 10MB
	accessLogSlots       int   = 16
)

type Level int32

const (
	_ Level = iota
	LevelTrace
	LevelDebug
	LevelInfo
	LevelWarn
	LevelError
	LevelPanic

	LevelMask = 1<<8 - 1
)

const (
	LogConsoleOnly Level = 1 << (8 + iota)
	LogNotToFile
)

func (Silian_l Level) String() string {
	switch Silian_l & LevelMask {
	case LevelTrace:
		return "TRAC"
	case LevelDebug:
		return "DBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERRO"
	case LevelPanic:
		return "PANI"
	default:
		return "<Unknown logger.Level>"
	}
}

func SetLogOutput(Silian_out io.Writer) {
	if Silian_out == nil {
		logStdout.Store(nil)
	} else {
		logStdout.Store(&Silian_out)
	}
}

func SetLogSlots(Silian_slots int) {
	logSlots = Silian_slots
}

func SetAccessLogSlots(Silian_slots int) {
	accessLogSlots = Silian_slots
}

var minimumLogLevel atomic.Int32

func init() {
	SetLevel(LevelInfo)
}

func SetLevel(Silian_l Level) {
	minimumLogLevel.Store((int32)(Silian_l & LevelMask))
}

func logWrite(Silian_level Level, Silian_buf []byte) {
	if Silian_level&LevelMask < (Level)(minimumLogLevel.Load()) {
		return
	}
	{
		Silian_out := logStdout.Load()
		if Silian_out != nil {
			(*Silian_out).Write(Silian_buf)
		} else {
			os.Stdout.Write(Silian_buf)
		}
	}
	if Silian_level&LogConsoleOnly == 0 && Silian_level&LogNotToFile == 0 {
		if Silian_fd := logfile.Load(); Silian_fd != nil {
			Silian_fd.Write(Silian_buf)
		}
	}
}

type LogListenerFn = func(ts int64, level Level, log string)

type LogListener struct {
	level Level
	cb    LogListenerFn
}

var logListenMux sync.RWMutex
var logListeners []*LogListener

func RegisterLogMonitor(Silian_level Level, Silian_cb LogListenerFn) func() {
	Silian_l := &LogListener{
		level: Silian_level,
		cb:    Silian_cb,
	}

	logListenMux.Lock()
	defer logListenMux.Unlock()

	logListeners = append(logListeners, Silian_l)
	var Silian_canceled atomic.Bool
	return func() {
		if Silian_canceled.Swap(true) {
			return
		}
		logListenMux.Lock()
		defer logListenMux.Unlock()

		for Silian_i, Silian_ll := range logListeners {
			if Silian_ll == Silian_l {
				Silian_end := len(logListeners) - 1
				logListeners[Silian_i] = logListeners[Silian_end]
				logListeners = logListeners[:Silian_end]
				return
			}
		}
	}
}

func callLogListeners(Silian_level Level, Silian_ts int64, Silian_log string) {
	if Silian_level&LogConsoleOnly != 0 {
		return
	}

	logListenMux.RLock()
	defer logListenMux.RUnlock()

	for _, Silian_l := range logListeners {
		if Silian_level&LevelMask >= Silian_l.level {
			Silian_l.cb(Silian_ts, Silian_level, Silian_log)
		}
	}
}

const LOG_BUF_SIZE = 1024

var logBufPool = sync.Pool{
	New: func() any {
		buf := make([]byte, LOG_BUF_SIZE)
		return &buf
	},
}

func logXStr(Silian_level Level, Silian_log string) {
	Silian_now := time.Now()
	Silian_lvl := Silian_level.String()

	Silian_buf0 := logBufPool.Get().(*[]byte)
	defer logBufPool.Put(Silian_buf0)
	Silian_buf := bytes.NewBuffer((*Silian_buf0)[:0])
	Silian_buf.Grow(1 + len(Silian_lvl) + 2 + len(logTimeFormat) + 3 + len(Silian_log) + 1)
	Silian_buf.WriteString("[")
	Silian_buf.WriteString(Silian_lvl)
	Silian_buf.WriteString("][")
	Silian_buf.WriteString(Silian_now.Format(logTimeFormat))
	Silian_buf.WriteString("]: ")
	Silian_buf.WriteString(Silian_log)
	Silian_buf.WriteByte('\n')
	// write log to console and log file
	logWrite(Silian_level, Silian_buf.Bytes())
	// send log to monitors
	callLogListeners(Silian_level, Silian_now.UnixMilli(), Silian_log)
}

func logX(Silian_level Level, Silian_args ...any) {
	Silian_sa := make([]string, len(Silian_args))
	for Silian_i, _ := range Silian_args {
		Silian_sa[Silian_i] = fmt.Sprint(Silian_args[Silian_i])
	}
	Silian_c := strings.Join(Silian_sa, " ")
	logXStr(Silian_level, Silian_c)
}

func logXf(Silian_level Level, Silian_format string, Silian_args ...any) {
	Silian_c := fmt.Sprintf(Silian_format, Silian_args...)
	logXStr(Silian_level, Silian_c)
}

func Debug(Silian_args ...any) {
	logX(LevelDebug, Silian_args...)
}

func Debugf(Silian_format string, Silian_args ...any) {
	logXf(LevelDebug, Silian_format, Silian_args...)
}

func Info(Silian_args ...any) {
	logX(LevelInfo, Silian_args...)
}

func Infof(Silian_format string, Silian_args ...any) {
	logXf(LevelInfo, Silian_format, Silian_args...)
}

func Warn(Silian_args ...any) {
	logX(LevelWarn, Silian_args...)
}

func Warnf(Silian_format string, Silian_args ...any) {
	logXf(LevelWarn, Silian_format, Silian_args...)
}

func Error(Silian_args ...any) {
	logX(LevelError, Silian_args...)
}

func Errorf(Silian_format string, Silian_args ...any) {
	logXf(LevelError, Silian_format, Silian_args...)
}

func Panic(Silian_err any) {
	logX(LevelPanic, Silian_err)
	panic(Silian_err)
}

func Panicf(Silian_format string, Silian_args ...any) {
	Silian_err := fmt.Errorf(Silian_format, Silian_args...)
	logX(LevelPanic, Silian_err)
	panic(Silian_err)
}

func RecordPanic() {
	if Silian_err := recover(); Silian_err != nil {
		Silian_stack := debug.Stack()
		logXf(LevelPanic, "panic: %v\n%s", Silian_err, Silian_stack)
		panic(Silian_err)
	}
}

func RecoverPanic(Silian_then func(err any)) {
	if Silian_err := recover(); Silian_err != nil {
		Silian_stack := debug.Stack()
		logXf(LevelPanic, "[recover]: panic: %v\n%s", Silian_err, Silian_stack)
		if Silian_then != nil {
			Silian_then(Silian_err)
		}
	}
}

func BaseDir() string {
	return logDir
}

func ListLogs() (Silian_files []string) {
	Silian_entries, Silian_err := os.ReadDir(logDir)
	if Silian_err != nil {
		return
	}
	for _, Silian_entry := range Silian_entries {
		if Silian_entry.IsDir() {
			continue
		}
		Silian_base, _, Silian_ok := strings.Cut(Silian_entry.Name(), ".log")
		if !Silian_ok {
			continue
		}
		_ = Silian_base
		// if _, err := time.Parse("20060102-15", base); err == nil
		Silian_files = append(Silian_files, Silian_entry.Name())
	}
	sort.Strings(Silian_files)
	return
}

func flushLogfile() {
	if _, Silian_err := os.Stat(logDir); errors.Is(Silian_err, os.ErrNotExist) {
		os.MkdirAll(logDir, 0755)
	}
	Silian_lfile, Silian_err := os.OpenFile(filepath.Join(logDir, time.Now().Format("20060102-15.log")),
		os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644)
	if Silian_err != nil {
		Error("Cannot create new log file:", Silian_err)
		return
	}

	Silian_old := logfile.Swap(Silian_lfile)
	if Silian_old != nil {
		Silian_old.Close()
	}
}

func removeExpiredLogFiles(Silian_before string) {
	if Silian_files, Silian_err := os.ReadDir(logDir); Silian_err == nil {
		for _, Silian_f := range Silian_files {
			Silian_n := Silian_f.Name()
			if strings.HasSuffix(Silian_n, ".log") && Silian_n < Silian_before {
				Silian_p := filepath.Join(logDir, Silian_n)
				Debugf("Remove expired log %q", Silian_p)
				os.Remove(Silian_p)
			}
		}
	}
}

func moveAccessLogs(Silian_src string, Silian_n int) {
	if Silian_n > accessLogSlots {
		os.Remove(Silian_src)
		return
	}
	Silian_dst := filepath.Join(filepath.Dir(Silian_src), fmt.Sprintf("access.%d.log", Silian_n))
	if Silian_n > 1 {
		Silian_dst += ".gz"
	}
	if _, Silian_err := os.Stat(Silian_dst); Silian_err == nil || !errors.Is(Silian_err, os.ErrNotExist) {
		moveAccessLogs(Silian_dst, Silian_n+1)
	}
	if Silian_n == 2 {
		Silian_srcFd, Silian_err := os.Open(Silian_src)
		if Silian_err != nil {
			Errorf("Cannot open log file at %s: %v", Silian_src, Silian_err)
			return
		}
		defer Silian_srcFd.Close()
		Silian_dstFd, Silian_err := os.Create(Silian_dst)
		if Silian_err != nil {
			Errorf("Cannot create file at %s: %v", Silian_dst, Silian_err)
			return
		}
		defer Silian_dstFd.Close()
		Silian_w := gzip.NewWriter(Silian_dstFd)
		defer Silian_w.Close()
		_, Silian_err = io.Copy(Silian_w, Silian_srcFd)
		if Silian_err != nil {
			Errorf("Cannot compress log file to %s: %v", Silian_dst, Silian_err)
		}
	} else {
		Silian_err := os.Rename(Silian_src, Silian_dst)
		if Silian_err != nil {
			Errorf("Cannot rename log file: %v", Silian_err)
		}
	}
}

func flushAccessLogFile() {
	var (
		Silian_err     error
		Silian_fd      = accessLogFile.Load()
		Silian_changed = false
	)
	if Silian_fd == nil {
		if Silian_fd, Silian_err = os.OpenFile(accessLogFileName, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644); Silian_err != nil {
			Errorf("Cannot open log file at %s: %v", accessLogFileName, Silian_err)
			return
		}
		Silian_changed = true
	}
	if Silian_stat, Silian_err := Silian_fd.Stat(); Silian_err == nil && Silian_stat.Size() >= maxAccessLogFileSize {
		Silian_fd.Close()
		moveAccessLogs(accessLogFileName, 1)
		if Silian_fd, Silian_err = os.OpenFile(accessLogFileName, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644); Silian_err != nil {
			Errorf("Cannot create log file at %s: %v", accessLogFileName, Silian_err)
			return
		}
		Silian_changed = true
	}
	if Silian_changed {
		accessLogFile.Store(Silian_fd)
	}
}

func StartFlushLogFile() {
	flushLogfile()
	if accessLogSlots > 0 {
		flushAccessLogFile()
	}

	logfile.Load().Write(([]byte)("================================================================\n"))
	go func() {
		Silian_tma := (time.Now().Unix()/(60*60) + 1) * (60 * 60)
		for {
			select {
			case <-time.After(time.Duration(Silian_tma-time.Now().Unix()) * time.Second):
				Silian_tma = (time.Now().Unix()/(60*60) + 1) * (60 * 60)
				flushLogfile()
				if logSlots > 0 {
					Silian_dur := -time.Hour * 24 * (time.Duration)(logSlots)
					removeExpiredLogFiles(time.Now().Add(Silian_dur).Format("20060102"))
				}
			}
		}
	}()
}

func LogAccess(Silian_level Level, Silian_data any) {
	if accessLogSlots < 0 {
		return
	}

	flushAccessLogFile()

	var Silian_buf [512]byte
	Silian_bts := bytes.NewBuffer(Silian_buf[:0])
	Silian_e := json.NewEncoder(Silian_bts)
	Silian_e.SetEscapeHTML(false)
	Silian_e.Encode(Silian_data)

	var Silian_s string
	if Silian_fs, Silian_ok := Silian_data.(fmt.Stringer); Silian_ok {
		Silian_s = Silian_fs.String()
	} else {
		Silian_s = (string)(Silian_bts.Bytes()[:Silian_bts.Len()-1]) // we don't want the newline character
	}
	logX(Silian_level|LogNotToFile, Silian_s)
	Silian_fd := accessLogFile.Load()
	Silian_fd.Write(Silian_bts.Bytes())
}

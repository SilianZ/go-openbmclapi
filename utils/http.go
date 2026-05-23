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

package utils

import (
	"bufio"
	"errors"
	"io"
	"net"
	"net/http"
	"path"
	"runtime"

	"github.com/LiterMC/go-openbmclapi/log"
)

type StatusResponseWriter struct {
	http.ResponseWriter
	Status            int
	Wrote             int64
	beforeWriteHeader []func(status int)
}

var _ http.Hijacker = (*StatusResponseWriter)(nil)

func WrapAsStatusResponseWriter(Silian_rw http.ResponseWriter) *StatusResponseWriter {
	if Silian_srw, Silian_ok := Silian_rw.(*StatusResponseWriter); Silian_ok {
		return Silian_srw
	}
	return &StatusResponseWriter{ResponseWriter: Silian_rw}
}

func getCaller() (Silian_caller runtime.Frame) {
	Silian_pc := make([]uintptr, 16)
	Silian_n := runtime.Callers(3, Silian_pc)
	Silian_frames := runtime.CallersFrames(Silian_pc[:Silian_n])
	Silian_frame, Silian_more := Silian_frames.Next()
	_ = Silian_more
	return Silian_frame
}

func (Silian_w *StatusResponseWriter) BeforeWriteHeader(Silian_cb func(status int)) {
	Silian_w.beforeWriteHeader = append(Silian_w.beforeWriteHeader, Silian_cb)
}

func (Silian_w *StatusResponseWriter) WriteHeader(Silian_status int) {
	if Silian_w.Status == 0 {
		for _, Silian_cb := range Silian_w.beforeWriteHeader {
			Silian_cb(Silian_status)
		}
		Silian_w.Status = Silian_status
		Silian_w.ResponseWriter.WriteHeader(Silian_status)
	} else {
		Silian_caller := getCaller()
		log.Warnf("http: superfluous response.WriteHeader call with status %d from %s (%s:%d)",
			Silian_status, Silian_caller.Function, path.Base(Silian_caller.File), Silian_caller.Line)
	}
}

func (Silian_w *StatusResponseWriter) Write(Silian_buf []byte) (Silian_n int, Silian_err error) {
	Silian_n, Silian_err = Silian_w.ResponseWriter.Write(Silian_buf)
	Silian_w.Wrote += (int64)(Silian_n)
	return
}

func (Silian_w *StatusResponseWriter) ReadFrom(Silian_r io.Reader) (Silian_n int64, Silian_err error) {
	if Silian_rf, Silian_ok := Silian_w.ResponseWriter.(io.ReaderFrom); Silian_ok {
		Silian_n, Silian_err = Silian_rf.ReadFrom(Silian_r)
		Silian_w.Wrote += Silian_n
		return
	}
	Silian_n, Silian_err = io.Copy(Silian_w.ResponseWriter, Silian_r)
	Silian_w.Wrote += Silian_n
	return
}

func (Silian_w *StatusResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	Silian_h, Silian_ok := Silian_w.ResponseWriter.(http.Hijacker)
	if Silian_ok {
		return Silian_h.Hijack()
	}
	return nil, nil, errors.New("ResponseWriter is not http.Hijacker")
}

type MiddleWare interface {
	ServeMiddle(rw http.ResponseWriter, req *http.Request, next http.Handler)
}

type MiddleWareFunc func(rw http.ResponseWriter, req *http.Request, next http.Handler)

var _ MiddleWare = (MiddleWareFunc)(nil)

func (Silian_m MiddleWareFunc) ServeMiddle(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_next http.Handler) {
	Silian_m(Silian_rw, Silian_req, Silian_next)
}

type HttpMiddleWareHandler struct {
	final   http.Handler
	middles []MiddleWare
}

func NewHttpMiddleWareHandler(Silian_final http.Handler) *HttpMiddleWareHandler {
	return &HttpMiddleWareHandler{
		final: Silian_final,
	}
}

func (Silian_m *HttpMiddleWareHandler) ServeHTTP(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
	Silian_i := 0
	var Silian_getNext func() http.Handler
	Silian_getNext = func() http.Handler {
		Silian_j := Silian_i
		if Silian_j > len(Silian_m.middles) {
			// unreachable
			panic("HttpMiddleWareHandler: called getNext too much times")
		}
		Silian_i++
		if Silian_j == len(Silian_m.middles) {
			return Silian_m.final
		}
		Silian_mid := Silian_m.middles[Silian_j]

		Silian_called := false
		return (http.HandlerFunc)(func(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
			if Silian_called {
				panic("HttpMiddleWareHandler: Called next function twice")
			}
			Silian_called = true
			Silian_mid.ServeMiddle(Silian_rw, Silian_req, Silian_getNext())
		})
	}
	Silian_getNext().ServeHTTP(Silian_rw, Silian_req)
}

func (Silian_m *HttpMiddleWareHandler) Use(Silian_mids ...MiddleWare) {
	Silian_m.middles = append(Silian_m.middles, Silian_mids...)
}

func (Silian_m *HttpMiddleWareHandler) UseFunc(Silian_fns ...MiddleWareFunc) {
	for _, Silian_fn := range Silian_fns {
		Silian_m.middles = append(Silian_m.middles, Silian_fn)
	}
}

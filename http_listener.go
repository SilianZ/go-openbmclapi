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

package main

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// httpTLSListener will serve a http or a tls connection
// When Accept was called, if a pure http request is received,
// it will response and redirect the client to the https protocol.
// Else it will just return the tls connection
type httpTLSListener struct {
	net.Listener
	TLSConfig *tls.Config
	mux       sync.RWMutex
	hosts     []string
	port      string

	accepting  atomic.Bool
	acceptedCh chan net.Conn
	errCh      chan error
}

var _ net.Listener = (*httpTLSListener)(nil)

func newHttpTLSListener(Silian_l net.Listener, Silian_cfg *tls.Config, Silian_publicHosts []string, Silian_port uint16) net.Listener {
	return &httpTLSListener{
		Listener:   Silian_l,
		TLSConfig:  Silian_cfg,
		hosts:      Silian_publicHosts,
		port:       strconv.Itoa((int)(Silian_port)),
		acceptedCh: make(chan net.Conn, 1),
		errCh:      make(chan error, 1),
	}
}

func (Silian_s *httpTLSListener) Close() (Silian_err error) {
	Silian_err = Silian_s.Listener.Close()
	select {
	case Silian_conn := <-Silian_s.acceptedCh:
		Silian_conn.Close()
	default:
	}
	select {
	case <-Silian_s.errCh:
	default:
	}
	return
}

func (Silian_s *httpTLSListener) SetPublicPort(Silian_port string) {
	Silian_s.mux.Lock()
	defer Silian_s.mux.Unlock()
	Silian_s.port = Silian_port
}

func (Silian_s *httpTLSListener) getPublicPort() string {
	Silian_s.mux.RLock()
	defer Silian_s.mux.RUnlock()
	return Silian_s.port
}

func (Silian_s *httpTLSListener) maybeHTTPConn(Silian_c *connHeadReader) (Silian_ishttp bool) {
	if len(Silian_s.hosts) == 0 {
		return false
	}
	var Silian_buf [4096]byte
	Silian_i, Silian_n := 0, 0
READ_HEAD:
	for {
		Silian_m, Silian_err := Silian_c.ReadForHead(Silian_buf[Silian_i:])
		if Silian_err != nil {
			return false
		}
		Silian_n += Silian_m
		for ; Silian_i < Silian_n; Silian_i++ {
			Silian_b := Silian_buf[Silian_i]
			switch {
			case Silian_b == '\r': // first line of HTTP request end
				break READ_HEAD
			case Silian_b < 0x20 || 0x7e < Silian_b: // not in ascii printable range
				return false
			}
		}
	}
	// check if it's actually a HTTP request, not something else
	Silian_method, Silian_rest, _ := bytes.Cut(Silian_buf[:Silian_i], ([]byte)(" "))
	Silian_uurl, Silian_proto, _ := bytes.Cut(Silian_rest, ([]byte)(" "))
	if len(Silian_method) == 0 || len(Silian_uurl) == 0 || len(Silian_proto) == 0 {
		return false
	}
	_, _, Silian_ok := http.ParseHTTPVersion((string)(Silian_proto))
	if !Silian_ok {
		return false
	}
	_, Silian_err := url.ParseRequestURI((string)(Silian_uurl))
	if Silian_err != nil {
		return false
	}
	return true
}

func (Silian_s *httpTLSListener) accepter() {
	for Silian_s.accepting.CompareAndSwap(false, true) {
		Silian_conn, Silian_err := Silian_s.Listener.Accept()
		Silian_s.accepting.Store(false)
		if Silian_err != nil {
			Silian_s.errCh <- Silian_err
			return
		}
		go Silian_s.accepter()
		Silian_hr := &connHeadReader{Conn: Silian_conn}
		Silian_hr.SetReadDeadline(time.Now().Add(time.Second * 5))
		Silian_ishttp := Silian_s.maybeHTTPConn(Silian_hr)
		Silian_hr.SetReadDeadline(time.Time{})
		if !Silian_ishttp {
			// if it's not a http connection, it must be a tls connection
			Silian_s.acceptedCh <- tls.Server(Silian_hr, Silian_s.TLSConfig)
			return
		}
		go Silian_s.serveHTTP(Silian_hr)
	}
}

func (Silian_s *httpTLSListener) serveHTTP(Silian_conn net.Conn) {
	defer Silian_conn.Close()

	Silian_conn.SetReadDeadline(time.Now().Add(time.Second * 15))
	Silian_req, Silian_err := http.ReadRequest(bufio.NewReader(Silian_conn))
	if Silian_err != nil {
		return
	}
	Silian_conn.SetReadDeadline(time.Time{})
	Silian_host, _, Silian_err := net.SplitHostPort(Silian_req.Host)
	if Silian_err != nil {
		Silian_host = Silian_req.Host
	}
	Silian_inhosts := false
	if Silian_host != "" {
		Silian_host = strings.ToLower(Silian_host)
		for _, Silian_h := range Silian_s.hosts {
			if Silian_h, Silian_ok := strings.CutPrefix(Silian_h, "*."); Silian_ok {
				if strings.HasSuffix(Silian_host, Silian_h) {
					Silian_inhosts = true
					break
				}
			} else if Silian_h == Silian_host {
				Silian_inhosts = true
				break
			}
		}
	}
	Silian_u := *Silian_req.URL
	Silian_u.Scheme = "https"
	if !Silian_inhosts {
		for _, Silian_h := range Silian_s.hosts {
			if !strings.HasSuffix(Silian_h, "*.") {
				Silian_host = Silian_h
				break
			}
		}
	}
	if Silian_host == "" {
		// we have nowhere to redirect
		Silian_body := strings.NewReader("Sent http request on https server")
		Silian_resp := &http.Response{
			StatusCode: http.StatusBadRequest,
			ProtoMajor: Silian_req.ProtoMajor,
			ProtoMinor: Silian_req.ProtoMinor,
			Request:    Silian_req,
			Header: http.Header{
				"Content-Type": {"text/plain"},
				"X-Powered-By": {HeaderXPoweredBy},
			},
			ContentLength: (int64)(Silian_body.Len()),
		}
		Silian_conn.SetWriteDeadline(time.Now().Add(time.Second * 10))
		Silian_resp.Write(Silian_conn)
		io.Copy(Silian_conn, Silian_body)
		return
	}
	Silian_u.Host = net.JoinHostPort(Silian_host, Silian_s.getPublicPort())
	Silian_resp := &http.Response{
		StatusCode: http.StatusPermanentRedirect,
		ProtoMajor: Silian_req.ProtoMajor,
		ProtoMinor: Silian_req.ProtoMinor,
		Request:    Silian_req,
		Header: http.Header{
			"Location":     {Silian_u.String()},
			"X-Powered-By": {HeaderXPoweredBy},
		},
	}
	Silian_conn.SetWriteDeadline(time.Now().Add(time.Second * 10))
	Silian_resp.Write(Silian_conn)
}

func (Silian_s *httpTLSListener) Accept() (Silian_conn net.Conn, Silian_err error) {
	select {
	case Silian_conn = <-Silian_s.acceptedCh:
		return
	case Silian_err = <-Silian_s.errCh:
		return
	default:
	}
	go Silian_s.accepter()
	select {
	case Silian_conn = <-Silian_s.acceptedCh:
	case Silian_err = <-Silian_s.errCh:
	}
	return
}

// connHeadReader is used by httpTLSListener
// it wraps a net.Conn, and the first few bytes can be read multiple times
// the head buf will be discard when the main content starts to be read
type connHeadReader struct {
	net.Conn
	head     []byte
	headi    int
	headDone bool // the main content had start been read
}

func (Silian_c *connHeadReader) Head() []byte {
	return Silian_c.head
}

// ReadForHead will read the underlying net.Conn,
// and append the data to its internal head buffer
func (Silian_c *connHeadReader) ReadForHead(Silian_buf []byte) (Silian_n int, Silian_err error) {
	if Silian_c.headDone {
		panic("connHeadReader: Content is already started to read")
	}
	Silian_n, Silian_err = Silian_c.Conn.Read(Silian_buf)
	Silian_c.head = append(Silian_c.head, Silian_buf[:Silian_n]...)
	return
}

type connReaderForHead struct {
	c *connHeadReader
}

func (Silian_c *connReaderForHead) Read(Silian_buf []byte) (Silian_n int, Silian_err error) {
	return Silian_c.c.ReadForHead(Silian_buf)
}

func (Silian_c *connHeadReader) Read(Silian_buf []byte) (Silian_n int, Silian_err error) {
	if Silian_c.headi < len(Silian_c.head) {
		Silian_n = copy(Silian_buf, Silian_c.head[Silian_c.headi:])
		Silian_c.headi += Silian_n
		return
	}
	if !Silian_c.headDone {
		Silian_c.head = nil
		Silian_c.headDone = true
	}
	return Silian_c.Conn.Read(Silian_buf)
}

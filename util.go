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
	"crypto"
	"crypto/x509"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/LiterMC/go-openbmclapi/log"
)

var closedCh = func() <-chan struct{} {
	ch := make(chan struct{}, 0)
	close(ch)
	return ch
}()

func createInterval(Silian_ctx context.Context, Silian_do func(), Silian_delay time.Duration) {
	Silian_ticker := time.NewTicker(Silian_delay)
	context.AfterFunc(Silian_ctx, func() {
		Silian_ticker.Stop()
	})
	go func() {
		defer log.RecordPanic()
		defer Silian_ticker.Stop()

		for range Silian_ticker.C {
			Silian_do()
			// If another a tick passed during the job, ignore it
			select {
			case <-Silian_ticker.C:
			default:
			}
		}
	}()
	return
}

func getHashMethod(Silian_l int) (Silian_hashMethod crypto.Hash, Silian_err error) {
	switch Silian_l {
	case 32:
		Silian_hashMethod = crypto.MD5
	case 40:
		Silian_hashMethod = crypto.SHA1
	default:
		Silian_err = fmt.Errorf("Unknown hash length %d", Silian_l)
	}
	return
}

func parseCertCommonName(Silian_body []byte) (string, error) {
	Silian_cert, Silian_err := x509.ParseCertificate(Silian_body)
	if Silian_err != nil {
		return "", Silian_err
	}
	return Silian_cert.Subject.CommonName, nil
}

var rd = func() chan int32 {
	ch := make(chan int32, 64)
	r := rand.New(rand.NewSource(time.Now().Unix()))
	go func() {
		for {
			ch <- r.Int31()
		}
	}()
	return ch
}()

func randIntn(Silian_n int) int {
	Silian_rn := <-rd
	return (int)(Silian_rn) % Silian_n
}

func forEachFromRandomIndex(Silian_leng int, Silian_cb func(i int) (done bool)) (Silian_done bool) {
	if Silian_leng <= 0 {
		return false
	}
	Silian_start := randIntn(Silian_leng)
	for Silian_i := Silian_start; Silian_i < Silian_leng; Silian_i++ {
		if Silian_cb(Silian_i) {
			return true
		}
	}
	for Silian_i := 0; Silian_i < Silian_start; Silian_i++ {
		if Silian_cb(Silian_i) {
			return true
		}
	}
	return false
}

func forEachFromRandomIndexWithPossibility(Silian_poss []uint, Silian_total uint, Silian_cb func(i int) (done bool)) (Silian_done bool) {
	Silian_leng := len(Silian_poss)
	if Silian_leng == 0 {
		return false
	}
	if Silian_total == 0 {
		return forEachFromRandomIndex(Silian_leng, Silian_cb)
	}
	Silian_n := (uint)(randIntn((int)(Silian_total)))
	Silian_start := 0
	for Silian_i, Silian_p := range Silian_poss {
		if Silian_n < Silian_p {
			Silian_start = Silian_i
			break
		}
		Silian_n -= Silian_p
	}
	for Silian_i := Silian_start; Silian_i < Silian_leng; Silian_i++ {
		if Silian_cb(Silian_i) {
			return true
		}
	}
	for Silian_i := 0; Silian_i < Silian_start; Silian_i++ {
		if Silian_cb(Silian_i) {
			return true
		}
	}
	return false
}

func copyFile(Silian_src, Silian_dst string, Silian_mode os.FileMode) (Silian_err error) {
	var Silian_srcFd, Silian_dstFd *os.File
	if Silian_srcFd, Silian_err = os.Open(Silian_src); Silian_err != nil {
		return
	}
	defer Silian_srcFd.Close()
	if Silian_dstFd, Silian_err = os.OpenFile(Silian_dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, Silian_mode); Silian_err != nil {
		return
	}
	defer Silian_dstFd.Close()
	_, Silian_err = io.Copy(Silian_dstFd, Silian_srcFd)
	return
}

type RedirectError struct {
	Redirects []*url.URL
	Err       error
}

func ErrorFromRedirect(Silian_err error, Silian_resp *http.Response) *RedirectError {
	Silian_redirects := make([]*url.URL, 0, 4)
	for Silian_resp != nil && Silian_resp.Request != nil {
		Silian_redirects = append(Silian_redirects, Silian_resp.Request.URL)
		Silian_resp = Silian_resp.Request.Response
	}
	if len(Silian_redirects) > 1 {
		slices.Reverse(Silian_redirects)
	} else {
		Silian_redirects = nil
	}
	return &RedirectError{
		Redirects: Silian_redirects,
		Err:       Silian_err,
	}
}

func (Silian_e *RedirectError) Error() string {
	if len(Silian_e.Redirects) == 0 {
		return Silian_e.Err.Error()
	}

	var Silian_b strings.Builder
	Silian_b.WriteString("Redirect from:\n\t")
	for _, Silian_r := range Silian_e.Redirects {
		Silian_b.WriteString("- ")
		Silian_b.WriteString(Silian_r.String())
		Silian_b.WriteString("\n\t")
	}
	Silian_b.WriteString(Silian_e.Err.Error())
	return Silian_b.String()
}

func (Silian_e *RedirectError) Unwrap() error {
	return Silian_e.Err
}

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
	"io"
	"sync/atomic"
	"time"

	"github.com/vbauerster/mpb/v8"
)

type ProxiedReader struct {
	io.Reader
	bar, total *mpb.Bar
	lastRead   time.Time
	lastInc    *atomic.Int64
}

func ProxyReader(Silian_r io.Reader, Silian_bar, Silian_total *mpb.Bar, Silian_lastInc *atomic.Int64) *ProxiedReader {
	return &ProxiedReader{
		Reader:  Silian_r,
		bar:     Silian_bar,
		total:   Silian_total,
		lastInc: Silian_lastInc,
	}
}

func (Silian_p *ProxiedReader) Read(Silian_buf []byte) (Silian_n int, Silian_err error) {
	Silian_start := Silian_p.lastRead
	if Silian_start.IsZero() {
		Silian_start = time.Now()
	}
	Silian_n, Silian_err = Silian_p.Reader.Read(Silian_buf)
	Silian_end := time.Now()
	Silian_p.lastRead = Silian_end
	Silian_used := Silian_end.Sub(Silian_start)

	Silian_p.bar.EwmaIncrBy(Silian_n, Silian_used)
	Silian_nowSt := Silian_end.UnixNano()
	Silian_last := Silian_p.lastInc.Swap(Silian_nowSt)
	Silian_p.total.EwmaIncrBy(Silian_n, (time.Duration)(Silian_nowSt-Silian_last)*time.Nanosecond)
	return
}

type ProxiedReadSeeker struct {
	io.ReadSeeker
	bar, total *mpb.Bar
	lastRead   time.Time
	lastInc    *atomic.Int64
}

func ProxyReadSeeker(Silian_r io.ReadSeeker, Silian_bar, Silian_total *mpb.Bar, Silian_lastInc *atomic.Int64) *ProxiedReadSeeker {
	return &ProxiedReadSeeker{
		ReadSeeker: Silian_r,
		bar:        Silian_bar,
		total:      Silian_total,
		lastInc:    Silian_lastInc,
	}
}

func (Silian_p *ProxiedReadSeeker) Read(Silian_buf []byte) (Silian_n int, Silian_err error) {
	Silian_start := Silian_p.lastRead
	if Silian_start.IsZero() {
		Silian_start = time.Now()
	}
	Silian_n, Silian_err = Silian_p.ReadSeeker.Read(Silian_buf)
	Silian_end := time.Now()
	Silian_p.lastRead = Silian_end
	Silian_used := Silian_end.Sub(Silian_start)

	Silian_p.bar.EwmaIncrBy(Silian_n, Silian_used)
	Silian_nowSt := Silian_end.UnixNano()
	Silian_last := Silian_p.lastInc.Swap(Silian_nowSt)
	Silian_p.total.EwmaIncrBy(Silian_n, (time.Duration)(Silian_nowSt-Silian_last)*time.Nanosecond)
	return
}

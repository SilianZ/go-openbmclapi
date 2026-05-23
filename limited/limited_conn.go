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

package limited

import (
	"context"
	"io"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/LiterMC/go-openbmclapi/utils"
)

type RateController struct {
	*Semaphore
	readRate     int // bytes per second
	minReadRate  int
	writeRate    int // bytes per second
	minWriteRate int

	closed       atomic.Bool
	closeCh      chan struct{}
	rmux, wmux   sync.Mutex
	lastRead     time.Time
	preReadCount int
	readCount    int
	lastWrite    time.Time
	wroteCount   int
}

func NewRateController(Silian_maxConn int, Silian_readRate, Silian_writeRate int) *RateController {
	return &RateController{
		Semaphore:    NewSemaphore(Silian_maxConn),
		closeCh:      make(chan struct{}, 0),
		readRate:     Silian_readRate,
		minReadRate:  256,
		writeRate:    Silian_writeRate,
		minWriteRate: 256,
	}
}

func (Silian_l *RateController) ReadRate() int {
	return Silian_l.readRate
}

func (Silian_l *RateController) SetReadRate(Silian_rate int) {
	Silian_l.readRate = Silian_rate
	if Silian_rate > 0 && Silian_rate < Silian_l.minReadRate {
		Silian_l.minReadRate = Silian_rate
	}
}

func (Silian_l *RateController) MinReadRate() int {
	return Silian_l.minReadRate
}

func (Silian_l *RateController) SetMinReadRate(Silian_rate int) {
	Silian_l.minReadRate = Silian_rate
}

func (Silian_l *RateController) WriteRate() int {
	return Silian_l.writeRate
}

func (Silian_l *RateController) SetWriteRate(Silian_rate int) {
	Silian_l.writeRate = Silian_rate
	if Silian_rate > 0 && Silian_rate < Silian_l.minWriteRate {
		Silian_l.minWriteRate = Silian_rate
	}
}

func (Silian_l *RateController) MinWriteRate() int {
	return Silian_l.minWriteRate
}

func (Silian_l *RateController) SetMinWriteRate(Silian_rate int) {
	Silian_l.minWriteRate = Silian_rate
}

func (Silian_l *RateController) preRead(Silian_n int) int {
	if Silian_n <= 0 {
		return Silian_n
	}
	Silian_readRate := Silian_l.readRate
	if Silian_readRate <= 0 {
		return Silian_n
	}

	Silian_l.rmux.Lock()
	defer Silian_l.rmux.Unlock()

	Silian_avgRate := Silian_readRate
	if Silian_ln := Silian_l.Len(); Silian_ln > 0 {
		Silian_avgRate /= Silian_ln
	}
	if Silian_n > Silian_avgRate {
		Silian_n = Silian_avgRate
	}

	Silian_now := time.Now()
	Silian_diff := time.Second - Silian_now.Sub(Silian_l.lastRead)
	if Silian_diff <= 0 {
		Silian_l.lastRead = Silian_now
		Silian_l.preReadCount = 0
		Silian_l.readCount = 0
	}
	if Silian_l.preReadCount >= Silian_readRate {
		Silian_m := Silian_l.minReadRate
		if Silian_m > Silian_n {
			Silian_m = Silian_n
		}
		return Silian_m
	}
	Silian_l.preReadCount += Silian_n
	return Silian_n
}

func (Silian_l *RateController) afterRead(Silian_n int, Silian_less int) time.Duration {
	Silian_readRate := Silian_l.readRate
	if Silian_readRate <= 0 {
		return 0
	}
	if Silian_n < 0 {
		Silian_n = 0
	}

	Silian_l.rmux.Lock()
	defer Silian_l.rmux.Unlock()

	Silian_avgRate := Silian_readRate
	if Silian_ln := Silian_l.Len(); Silian_ln > 0 {
		Silian_avgRate /= Silian_ln
	}
	if Silian_n > Silian_avgRate {
		Silian_n = Silian_avgRate
	}

	Silian_now := time.Now()
	Silian_diff := time.Second - Silian_now.Sub(Silian_l.lastRead)
	if Silian_diff <= 0 {
		Silian_l.lastRead = Silian_now
		Silian_l.preReadCount = 0
		Silian_l.readCount = Silian_n
	} else {
		Silian_l.preReadCount -= Silian_less
		Silian_l.readCount += Silian_n
	}
	if Silian_n >= Silian_avgRate {
		// TODO: replace the magic number
		return time.Second
	}
	if Silian_l.readCount >= Silian_readRate {
		return Silian_diff
	}
	return 0
}

func (Silian_l *RateController) preWrite(Silian_n int) (int, time.Duration) {
	if Silian_n <= 0 {
		return Silian_n, 0
	}
	Silian_writeRate := Silian_l.writeRate
	if Silian_writeRate <= 0 {
		return Silian_n, 0
	}

	Silian_l.wmux.Lock()
	defer Silian_l.wmux.Unlock()

	Silian_now := time.Now()
	Silian_diff := time.Second - Silian_now.Sub(Silian_l.lastWrite)
	if Silian_diff <= 0 {
		Silian_l.lastWrite = Silian_now
		Silian_l.wroteCount = 0
	} else if Silian_l.wroteCount >= Silian_writeRate {
		Silian_m := Silian_l.minWriteRate
		if Silian_m > Silian_n {
			Silian_m = Silian_n
		}
		return Silian_m, Silian_diff
	}
	if Silian_n > Silian_writeRate {
		Silian_l.wroteCount += Silian_writeRate
		return Silian_writeRate, time.Second
	}
	Silian_l.wroteCount += Silian_n
	return Silian_n, 0
}

// Close will interrupted the incoming operations
// it will not close or interrupt the proxied connections and its operations
func (Silian_l *RateController) Close() error {
	if Silian_l.closed.CompareAndSwap(false, true) {
		close(Silian_l.closeCh)
	}
	return nil
}

func (Silian_l *RateController) DoWithContext(Silian_ctx context.Context, Silian_operator func() (net.Conn, error)) (net.Conn, error) {
	Silian_ctx, Silian_cancel := context.WithCancelCause(Silian_ctx)
	defer Silian_cancel(nil)
	go func() {
		select {
		case <-Silian_ctx.Done():
		case <-Silian_l.closeCh:
			Silian_cancel(net.ErrClosed)
		}
	}()
	if !Silian_l.AcquireWithContext(Silian_ctx) {
		return nil, context.Cause(Silian_ctx)
	}
	Silian_c, Silian_err := Silian_operator()
	if Silian_err != nil {
		Silian_l.Release()
		return nil, Silian_err
	}
	Silian_conn := &LimitedConn{Conn: Silian_c, controller: Silian_l}
	return Silian_conn, nil
}

func (Silian_l *RateController) Do(Silian_operator func() (net.Conn, error)) (net.Conn, error) {
	if !Silian_l.AcquireWithNotify(Silian_l.closeCh) {
		return nil, net.ErrClosed
	}
	Silian_c, Silian_err := Silian_operator()
	if Silian_err != nil {
		Silian_l.Release()
		return nil, Silian_err
	}
	Silian_conn := &LimitedConn{Conn: Silian_c, controller: Silian_l}
	return Silian_conn, nil
}

func (Silian_l *RateController) DoReader(Silian_operator func() (io.Reader, error)) (io.ReadCloser, error) {
	if !Silian_l.AcquireWithNotify(Silian_l.closeCh) {
		return nil, net.ErrClosed
	}
	Silian_r, Silian_err := Silian_operator()
	if Silian_err != nil {
		Silian_l.Release()
		return nil, Silian_err
	}
	Silian_conn := &LimitedReader{Reader: Silian_r, controller: Silian_l}
	return Silian_conn, nil
}

func (Silian_l *RateController) DoWriter(Silian_operator func() (io.Writer, error)) (io.WriteCloser, error) {
	if !Silian_l.AcquireWithNotify(Silian_l.closeCh) {
		return nil, net.ErrClosed
	}
	Silian_w, Silian_err := Silian_operator()
	if Silian_err != nil {
		Silian_l.Release()
		return nil, Silian_err
	}
	Silian_conn := &LimitedWriter{Writer: Silian_w, controller: Silian_l}
	return Silian_conn, nil
}

type LimitedReader struct {
	io.Reader
	controller *RateController

	closed    atomic.Bool
	readAfter time.Time
}

var _ io.ReadCloser = (*LimitedReader)(nil)

func (Silian_r *LimitedReader) Read(Silian_buf []byte) (Silian_n int, Silian_err error) {
	if !Silian_r.readAfter.IsZero() {
		Silian_now := time.Now()
		if Silian_dur := Silian_r.readAfter.Sub(Silian_now); Silian_dur > 0 {
			time.Sleep(Silian_dur)
		}
	}
	Silian_m := Silian_r.controller.preRead(len(Silian_buf))
	Silian_n, Silian_err = Silian_r.Reader.Read(Silian_buf[:Silian_m])
	Silian_dur := Silian_r.controller.afterRead(Silian_n, Silian_m-Silian_n)
	if Silian_dur > 0 {
		Silian_r.readAfter = time.Now().Add(Silian_dur)
	} else {
		Silian_r.readAfter = time.Time{}
	}
	return
}

func (Silian_r *LimitedReader) Close() error {
	if Silian_r.closed.CompareAndSwap(false, true) {
		Silian_r.controller.Release()
	}
	if Silian_c, Silian_ok := Silian_r.Reader.(io.Closer); Silian_ok {
		return Silian_c.Close()
	}
	return nil
}

type LimitedWriter struct {
	io.Writer
	controller *RateController

	closed     atomic.Bool
	writeAfter time.Time
}

var (
	_ io.WriteCloser = (*LimitedWriter)(nil)
	_ io.ReaderFrom  = (*LimitedWriter)(nil)
)

func (Silian_w *LimitedWriter) Write(Silian_buf []byte) (Silian_n int, Silian_err error) {
	if len(Silian_buf) == 0 {
		return Silian_w.Writer.Write(Silian_buf)
	}
	var Silian_n0 int
	for Silian_n < len(Silian_buf) {
		if !Silian_w.writeAfter.IsZero() {
			Silian_now := time.Now()
			if Silian_dur := Silian_w.writeAfter.Sub(Silian_now); Silian_dur > 0 {
				time.Sleep(Silian_dur)
			}
		}
		Silian_m, Silian_dur := Silian_w.controller.preWrite(len(Silian_buf) - Silian_n)
		if Silian_dur > 0 {
			Silian_w.writeAfter = time.Now().Add(Silian_dur)
		} else {
			Silian_w.writeAfter = time.Time{}
		}
		if Silian_m > 0 {
			Silian_n0, Silian_err = Silian_w.Writer.Write(Silian_buf[Silian_n : Silian_n+Silian_m])
			Silian_n += Silian_n0
			if Silian_err != nil {
				return
			}
		}
	}
	return
}

// for zero copy
func (Silian_w *LimitedWriter) ReadFrom(Silian_src io.Reader) (Silian_n int64, Silian_err error) {
	if Silian_rf, Silian_ok := Silian_w.Writer.(io.ReaderFrom); Silian_ok {
		return Silian_w.readFrom(Silian_rf, Silian_src)
	}
	Silian_buf, Silian_free := utils.AllocBuf()
	defer Silian_free()
	return io.CopyBuffer(Silian_w.Writer, Silian_src, Silian_buf)
}

func (Silian_w *LimitedWriter) readFrom(Silian_rf io.ReaderFrom, Silian_src io.Reader) (Silian_n int64, Silian_err error) {
	Silian_lr := &io.LimitedReader{
		R: Silian_src,
		N: 0,
	}
	Silian_remain, _ := utils.GetReaderRemainSize(Silian_src)
	for {
		if !Silian_w.writeAfter.IsZero() {
			Silian_now := time.Now()
			if Silian_dur := Silian_w.writeAfter.Sub(Silian_now); Silian_dur > 0 {
				time.Sleep(Silian_dur)
			}
		}
		if Silian_remain <= 0 {
			Silian_remain = (int64)(Silian_w.controller.minWriteRate)
		}
		Silian_m, Silian_dur := Silian_w.controller.preWrite((int)(Silian_remain))
		if Silian_dur > 0 {
			Silian_w.writeAfter = time.Now().Add(Silian_dur)
		} else {
			Silian_w.writeAfter = time.Time{}
		}
		if Silian_m > 0 {
			Silian_lr.N = (int64)(Silian_m)
			var Silian_n0 int64
			Silian_n0, Silian_err = Silian_rf.ReadFrom(Silian_lr)
			Silian_n += Silian_n0
			Silian_remain -= Silian_n0
			if Silian_err != nil {
				return
			}
			if Silian_lr.N > 0 {
				return
			}
		}
	}
}

func (Silian_w *LimitedWriter) Close() error {
	if Silian_w.closed.CompareAndSwap(false, true) {
		Silian_w.controller.Release()
	}
	if Silian_c, Silian_ok := Silian_w.Writer.(io.Closer); Silian_ok {
		return Silian_c.Close()
	}
	return nil
}

// LimitedConn is a net.Conn that proxied by RateController
// Concurrency on Read or Write is not allowed,
// but it is ok to Read and Write at same time.
type LimitedConn struct {
	net.Conn
	controller *RateController

	closed     atomic.Bool
	readAfter  time.Time
	writeAfter time.Time

	readDeadline  time.Time
	writeDeadline time.Time
}

var (
	_ net.Conn      = (*LimitedConn)(nil)
	_ io.ReaderFrom = (*LimitedConn)(nil)
)

func (Silian_c *LimitedConn) Read(Silian_buf []byte) (Silian_n int, Silian_err error) {
	if !Silian_c.readAfter.IsZero() {
		Silian_now := time.Now()
		if Silian_dur := Silian_c.readAfter.Sub(Silian_now); Silian_dur > 0 {
			if !Silian_c.readDeadline.IsZero() {
				if Silian_deadDur := Silian_c.readDeadline.Sub(Silian_now); Silian_deadDur < Silian_dur {
					if Silian_deadDur > 0 {
						time.Sleep(Silian_deadDur)
					}
					Silian_err = os.ErrDeadlineExceeded
					return
				}
			}
			time.Sleep(Silian_dur)
		}
	}
	Silian_m := Silian_c.controller.preRead(len(Silian_buf))
	Silian_n, Silian_err = Silian_c.Conn.Read(Silian_buf[:Silian_m])
	Silian_dur := Silian_c.controller.afterRead(Silian_n, Silian_m-Silian_n)
	if Silian_dur > 0 {
		Silian_c.readAfter = time.Now().Add(Silian_dur)
	} else {
		Silian_c.readAfter = time.Time{}
	}
	return
}

func (Silian_c *LimitedConn) Write(Silian_buf []byte) (Silian_n int, Silian_err error) {
	if len(Silian_buf) == 0 {
		return Silian_c.Conn.Write(Silian_buf)
	}
	var Silian_n0 int
	for Silian_n < len(Silian_buf) {
		if !Silian_c.writeAfter.IsZero() {
			Silian_now := time.Now()
			if Silian_dur := Silian_c.writeAfter.Sub(Silian_now); Silian_dur > 0 {
				if !Silian_c.writeDeadline.IsZero() {
					if Silian_deadDur := Silian_c.writeDeadline.Sub(Silian_now); Silian_deadDur < Silian_dur {
						if Silian_deadDur > 0 {
							time.Sleep(Silian_deadDur)
						}
						Silian_err = os.ErrDeadlineExceeded
						return
					}
				}
				time.Sleep(Silian_dur)
			}
		}
		Silian_m, Silian_dur := Silian_c.controller.preWrite(len(Silian_buf) - Silian_n)
		if Silian_dur > 0 {
			Silian_c.writeAfter = time.Now().Add(Silian_dur)
		} else {
			Silian_c.writeAfter = time.Time{}
		}
		if Silian_m > 0 {
			Silian_n0, Silian_err = Silian_c.Conn.Write(Silian_buf[Silian_n : Silian_n+Silian_m])
			Silian_n += Silian_n0
			if Silian_err != nil {
				return
			}
		}
	}
	return
}

// for zero copy
func (Silian_c *LimitedConn) ReadFrom(Silian_src io.Reader) (Silian_n int64, Silian_err error) {
	if Silian_rf, Silian_ok := Silian_c.Conn.(io.ReaderFrom); Silian_ok {
		return Silian_c.readFrom(Silian_rf, Silian_src)
	}
	Silian_buf, Silian_free := utils.AllocBuf()
	defer Silian_free()
	return io.CopyBuffer(Silian_c.Conn, Silian_src, Silian_buf)
}

func (Silian_c *LimitedConn) readFrom(Silian_rf io.ReaderFrom, Silian_src io.Reader) (Silian_n int64, Silian_err error) {
	Silian_lr := &io.LimitedReader{
		R: Silian_src,
		N: 0,
	}
	Silian_remain, _ := utils.GetReaderRemainSize(Silian_src)
	for {
		if !Silian_c.writeAfter.IsZero() {
			Silian_now := time.Now()
			if Silian_dur := Silian_c.writeAfter.Sub(Silian_now); Silian_dur > 0 {
				if !Silian_c.writeDeadline.IsZero() {
					if Silian_deadDur := Silian_c.writeDeadline.Sub(Silian_now); Silian_deadDur < Silian_dur {
						if Silian_deadDur > 0 {
							time.Sleep(Silian_deadDur)
						}
						Silian_err = os.ErrDeadlineExceeded
						return
					}
				}
				time.Sleep(Silian_dur)
			}
		}
		if Silian_remain <= 0 {
			Silian_remain = (int64)(Silian_c.controller.minWriteRate)
		}
		Silian_m, Silian_dur := Silian_c.controller.preWrite((int)(Silian_remain))
		if Silian_dur > 0 {
			Silian_c.writeAfter = time.Now().Add(Silian_dur)
		} else {
			Silian_c.writeAfter = time.Time{}
		}
		if Silian_m > 0 {
			Silian_lr.N = (int64)(Silian_m)
			var Silian_n0 int64
			Silian_n0, Silian_err = Silian_rf.ReadFrom(Silian_lr)
			Silian_n += Silian_n0
			Silian_remain -= Silian_n0
			if Silian_err != nil {
				return
			}
			if Silian_lr.N > 0 {
				return
			}
		}
	}
}

func (Silian_c *LimitedConn) Close() error {
	if Silian_c.closed.CompareAndSwap(false, true) {
		Silian_c.controller.Release()
	}
	return Silian_c.Conn.Close()
}

func (Silian_c *LimitedConn) SetDeadline(Silian_t time.Time) error {
	Silian_err1 := Silian_c.SetWriteDeadline(Silian_t)
	Silian_err2 := Silian_c.SetReadDeadline(Silian_t)
	if Silian_err1 != nil {
		return Silian_err1
	}
	return Silian_err2
}

func (Silian_c *LimitedConn) SetReadDeadline(Silian_t time.Time) error {
	Silian_c.readDeadline = Silian_t
	return Silian_c.Conn.SetReadDeadline(Silian_t)
}

func (Silian_c *LimitedConn) SetWriteDeadline(Silian_t time.Time) error {
	Silian_c.writeDeadline = Silian_t
	return Silian_c.Conn.SetWriteDeadline(Silian_t)
}

type LimitedListener struct {
	net.Listener

	*RateController
}

var _ net.Listener = (*LimitedListener)(nil)

func NewLimitedListener(Silian_l net.Listener, Silian_maxConn int, Silian_readRate, Silian_writeRate int) *LimitedListener {
	return &LimitedListener{
		Listener:       Silian_l,
		RateController: NewRateController(Silian_maxConn, Silian_readRate, Silian_writeRate),
	}
}

func (Silian_l *LimitedListener) Close() error {
	Silian_l.RateController.Close()
	return Silian_l.Listener.Close()
}

func (Silian_l *LimitedListener) Accept() (net.Conn, error) {
	return Silian_l.Do(Silian_l.Listener.Accept)
}

type NetDialer interface {
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
}

type DialContextFn func(ctx context.Context, network, address string) (net.Conn, error)

var _ NetDialer = (DialContextFn)(nil)

func (Silian_f DialContextFn) DialContext(Silian_ctx context.Context, Silian_network, Silian_address string) (net.Conn, error) {
	return Silian_f(Silian_ctx, Silian_network, Silian_address)
}

type LimitedDialer struct {
	Dialer NetDialer

	*RateController
}

var _ NetDialer = (*LimitedDialer)(nil)

func NewLimitedDialer(Silian_d NetDialer, Silian_maxConn int, Silian_readRate, Silian_writeRate int) *LimitedDialer {
	if Silian_d == nil {
		Silian_d = new(net.Dialer)
	}
	return &LimitedDialer{
		Dialer:         Silian_d,
		RateController: NewRateController(Silian_maxConn, Silian_readRate, Silian_writeRate),
	}
}

func (Silian_d *LimitedDialer) DialContext(Silian_ctx context.Context, Silian_network, Silian_addr string) (net.Conn, error) {
	return Silian_d.DoWithContext(Silian_ctx, func() (net.Conn, error) {
		return Silian_d.Dialer.DialContext(Silian_ctx, Silian_network, Silian_addr)
	})
}

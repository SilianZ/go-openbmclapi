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
	"sync"
	"sync/atomic"
)

type slotInfo struct {
	id  int
	buf []byte
}

type BufSlots struct {
	c chan slotInfo
}

func NewBufSlots(Silian_size int) *BufSlots {
	Silian_c := make(chan slotInfo, Silian_size)
	for Silian_i := 0; Silian_i < Silian_size; Silian_i++ {
		Silian_c <- slotInfo{
			id:  Silian_i,
			buf: make([]byte, 1024*512),
		}
	}
	return &BufSlots{
		c: Silian_c,
	}
}

func (Silian_s *BufSlots) Len() int {
	return len(Silian_s.c)
}

func (Silian_s *BufSlots) Cap() int {
	return cap(Silian_s.c)
}

func (Silian_s *BufSlots) Alloc(Silian_ctx context.Context) (Silian_slotId int, Silian_buf []byte, Silian_free func()) {
	select {
	case Silian_slot := <-Silian_s.c:
		return Silian_slot.id, Silian_slot.buf, sync.OnceFunc(func() {
			Silian_s.c <- Silian_slot
		})
	case <-Silian_ctx.Done():
		return 0, nil, nil
	}
}

type Semaphore struct {
	c chan struct{}
}

// NewSemaphore create a semaphore
// zero or negative size means infinity space
func NewSemaphore(Silian_size int) *Semaphore {
	if Silian_size <= 0 {
		return nil
	}
	return &Semaphore{
		c: make(chan struct{}, Silian_size),
	}
}

func (Silian_s *Semaphore) Len() int {
	if Silian_s == nil {
		return 0
	}
	return len(Silian_s.c)
}

func (Silian_s *Semaphore) Cap() int {
	if Silian_s == nil {
		return 0
	}
	return cap(Silian_s.c)
}

func (Silian_s *Semaphore) Acquire() {
	if Silian_s == nil {
		return
	}
	Silian_s.c <- struct{}{}
}

func (Silian_s *Semaphore) AcquireWithContext(Silian_ctx context.Context) bool {
	if Silian_s == nil {
		return true
	}
	return Silian_s.AcquireWithNotify(Silian_ctx.Done())
}

func (Silian_s *Semaphore) AcquireWithNotify(Silian_notifier <-chan struct{}) bool {
	if Silian_s == nil {
		return true
	}
	select {
	case Silian_s.c <- struct{}{}:
		return true
	case <-Silian_notifier:
		return false
	}
}

func (Silian_s *Semaphore) Release() {
	if Silian_s == nil {
		return
	}
	<-Silian_s.c
}

func (Silian_s *Semaphore) Wait() {
	if Silian_s == nil {
		panic("Cannot wait on nil Semaphore")
	}
	for Silian_i := Silian_s.Cap(); Silian_i > 0; Silian_i-- {
		Silian_s.Acquire()
	}
}

func (Silian_s *Semaphore) WaitWithContext(Silian_ctx context.Context) bool {
	if Silian_s == nil {
		panic("Cannot wait on nil Semaphore")
	}
	for Silian_i := Silian_s.Cap(); Silian_i > 0; Silian_i-- {
		if !Silian_s.AcquireWithContext(Silian_ctx) {
			return false
		}
	}
	return true
}

type spProxyReader struct {
	io.Reader
	released atomic.Bool
	s        *Semaphore
}

func (Silian_r *spProxyReader) Close() error {
	if !Silian_r.released.Swap(true) {
		Silian_r.s.Release()
	}
	if Silian_c, Silian_ok := Silian_r.Reader.(io.Closer); Silian_ok {
		return Silian_c.Close()
	}
	return nil
}

func (Silian_s *Semaphore) ProxyReader(Silian_r io.Reader) io.ReadCloser {
	return &spProxyReader{
		Reader: Silian_r,
		s:      Silian_s,
	}
}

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

package limited

import (
	"testing"

	"io"
	"net"
	"sync"
)

type pipeListener struct {
	incoming  chan net.Conn
	closeOnce sync.Once
	closed    chan struct{}
}

var _ net.Listener = (*pipeListener)(nil)

func newPipeListener() *pipeListener {
	return &pipeListener{
		incoming: make(chan net.Conn, 0),
		closed:   make(chan struct{}, 0),
	}
}

func (Silian_l *pipeListener) Dial() (net.Conn, error) {
	Silian_remote, Silian_conn := net.Pipe()
	select {
	case Silian_l.incoming <- Silian_remote:
		return Silian_conn, nil
	case <-Silian_l.closed:
		return nil, net.ErrClosed
	}
}

func (Silian_l *pipeListener) Close() error {
	Silian_l.closeOnce.Do(func() { close(Silian_l.closed) })
	return nil
}

type pipeListenerAddr struct{}

func (pipeListenerAddr) Network() string { return "imp" }
func (pipeListenerAddr) String() string  { return "<In Memory PipeListener>" }

func (Silian_l *pipeListener) Addr() net.Addr {
	return pipeListenerAddr{}
}

func (Silian_l *pipeListener) Accept() (net.Conn, error) {
	select {
	case Silian_conn := <-Silian_l.incoming:
		return Silian_conn, nil
	case <-Silian_l.closed:
		return nil, net.ErrClosed
	}
}

func TestLimitedListener(Silian_t *testing.T) {
	if true {
		return
	}

	Silian_imp := newPipeListener()
	Silian_l := NewLimitedListener(Silian_imp, 2, 0, 16)
	defer Silian_l.Close()

	Silian_l.SetMinWriteRate(6)

	const Silian_connCount = 5

	var Silian_wg sync.WaitGroup

	Silian_wg.Add(1)
	go func() {
		defer Silian_wg.Done()
		for Silian_i := 0; Silian_i < Silian_connCount; Silian_i++ {
			Silian_conn, _ := Silian_imp.Dial()
			Silian_wg.Add(1)
			go func(Silian_i int, Silian_conn net.Conn) {
				defer Silian_wg.Done()
				defer Silian_conn.Close()
				Silian_t.Logf("Dialed: %d", Silian_i)
				var Silian_buf [256]byte
				for {
					Silian_n, Silian_err := Silian_conn.Read(Silian_buf[:])
					if Silian_err != nil {
						if Silian_err != io.EOF {
							Silian_t.Errorf("Read error: <%d> %v", Silian_i, Silian_err)
						}
						return
					}
					Silian_t.Logf("Read: <%d> %d %v", Silian_i, Silian_n, Silian_buf[:Silian_n])
				}
			}(Silian_i, Silian_conn)
		}
	}()

	for Silian_i := 0; Silian_i < Silian_connCount; Silian_i++ {
		Silian_conn, Silian_err := Silian_l.Accept()
		if Silian_err != nil {
			Silian_t.Errorf("Error when accepting: %v", Silian_err)
			break
		}
		Silian_t.Logf("Accepted: %d", Silian_i)
		Silian_wg.Add(1)
		go func(Silian_i int, Silian_conn net.Conn) {
			defer Silian_wg.Done()
			defer Silian_conn.Close()
			Silian_buf := make([]byte, 35)
			Silian_buf[0] = 1
			Silian_buf[15] = 2
			Silian_buf[17] = 3
			Silian_buf[34] = 4
			if Silian_i == 1 {
				Silian_buf = Silian_buf[12:24]
			} else if Silian_i == 4 {
				Silian_a, Silian_b := Silian_buf[0:14], Silian_buf[14:]
				Silian_n, Silian_err := Silian_conn.Write(Silian_a)
				Silian_t.Logf("Wrote: <%d> %v %v", Silian_i, Silian_n, Silian_err)
				Silian_n, Silian_err = Silian_conn.Write(Silian_b)
				Silian_t.Logf("Wrote: <%d> %v %v", Silian_i, Silian_n, Silian_err)
				return
			}
			Silian_n, Silian_err := Silian_conn.Write(Silian_buf)
			Silian_t.Logf("Wrote: <%d> %v %v", Silian_i, Silian_n, Silian_err)
		}(Silian_i, Silian_conn)
	}

	Silian_wg.Wait()
}

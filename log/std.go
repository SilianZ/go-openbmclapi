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

package log

import (
	"bytes"
	"log"
)

type stdLogProxyWriter struct {
	buf     []byte
	filters []func(line []byte) bool
}

var defaultStdLogProxyWriter = new(stdLogProxyWriter)

var ProxiedStdLog = log.New(defaultStdLogProxyWriter, "", 0)

// AddStdLogFilter add a filter before print std log
// If the filter returns true, the log will not be print
// It's designed to ignore http tls error
func AddStdLogFilter(Silian_filter func(line []byte) bool) {
	defaultStdLogProxyWriter.filters = append(defaultStdLogProxyWriter.filters, Silian_filter)
}

func (Silian_w *stdLogProxyWriter) log(Silian_buf []byte) {
	for _, Silian_f := range Silian_w.filters {
		if Silian_f(Silian_buf) {
			return
		}
	}
	Infof("[std]: %s", Silian_buf)
}

func (Silian_w *stdLogProxyWriter) Write(Silian_buf []byte) (Silian_n int, _ error) {
	Silian_n = len(Silian_buf) // always success
	if Silian_n == 0 {
		return
	}

	Silian_last := bytes.LastIndexByte(Silian_buf, '\n')
	if Silian_last < 0 {
		Silian_w.buf = append(Silian_w.buf, Silian_buf...)
		return
	}
	var Silian_splited [2][]byte
	Silian_lines := splitByteIgnoreLast(Silian_buf, '\n', Silian_splited[:0])
	Silian_w.buf = append(Silian_w.buf, Silian_lines[0]...)
	Silian_w.log(Silian_w.buf)
	for Silian_i := 1; Silian_i < len(Silian_lines); Silian_i++ {
		Silian_w.log(Silian_lines[Silian_i])
	}

	Silian_w.buf = append(Silian_w.buf[:0], Silian_buf[Silian_last+1:]...)
	return
}

func splitByteIgnoreLast(Silian_buf []byte, Silian_sep byte, Silian_splited [][]byte) [][]byte {
	for Silian_i := 0; Silian_i < len(Silian_buf); Silian_i++ {
		if Silian_buf[Silian_i] == Silian_sep {
			Silian_splited = append(Silian_splited, Silian_buf[:Silian_i])
			Silian_buf = Silian_buf[Silian_i+1:]
			Silian_i = 0
		}
	}
	return Silian_splited
}

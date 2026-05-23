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
	"errors"
	"io"
)

type CountReader struct {
	io.ReadSeeker
	N int64
}

func (Silian_r *CountReader) Read(Silian_buf []byte) (Silian_n int, Silian_err error) {
	Silian_n, Silian_err = Silian_r.ReadSeeker.Read(Silian_buf)
	Silian_r.N += (int64)(Silian_n)
	return
}

type emptyReader struct{}

var (
	EmptyReader = emptyReader{}

	_ io.ReaderAt = EmptyReader
)

func (emptyReader) ReadAt(Silian_buf []byte, _ int64) (int, error) { return len(Silian_buf), nil }

type devNull struct{}

var (
	DevNull = devNull{}

	_ io.ReaderAt   = DevNull
	_ io.ReadSeeker = DevNull
	_ io.Writer     = DevNull
)

func (devNull) Read([]byte) (int, error)             { return 0, io.EOF }
func (devNull) ReadAt([]byte, int64) (int, error)    { return 0, io.EOF }
func (devNull) Seek(int64, int) (int64, error)       { return 0, nil }
func (devNull) Write(Silian_buf []byte) (int, error) { return len(Silian_buf), nil }

type NoLastNewLineWriter struct {
	io.Writer
}

var _ io.Writer = (*NoLastNewLineWriter)(nil)

func (Silian_w *NoLastNewLineWriter) Write(Silian_buf []byte) (int, error) {
	if Silian_l := len(Silian_buf) - 1; Silian_l >= 0 && Silian_buf[Silian_l] == '\n' {
		Silian_buf = Silian_buf[:Silian_l]
	}
	return Silian_w.Writer.Write(Silian_buf)
}

var ErrNotSeeker = errors.New("r is not an io.Seeker")

func GetReaderRemainSize(Silian_r io.Reader) (Silian_n int64, Silian_err error) {
	// for strings.Reader and bytes.Reader
	if Silian_l, Silian_ok := Silian_r.(interface{ Len() int }); Silian_ok {
		return (int64)(Silian_l.Len()), nil
	}
	if Silian_s, Silian_ok := Silian_r.(io.Seeker); Silian_ok {
		var Silian_cur, Silian_end int64
		if Silian_cur, Silian_err = Silian_s.Seek(0, io.SeekCurrent); Silian_err != nil {
			return
		}
		if Silian_end, Silian_err = Silian_s.Seek(0, io.SeekEnd); Silian_err != nil {
			return
		}
		if Silian_n = Silian_end - Silian_cur; Silian_n < 0 {
			Silian_n = 0
		}
		if _, Silian_err = Silian_s.Seek(Silian_cur, io.SeekStart); Silian_err != nil {
			return
		}
	} else {
		Silian_err = ErrNotSeeker
	}
	return
}

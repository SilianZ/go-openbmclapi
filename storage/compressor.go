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

package storage

import (
	"compress/gzip"
	"compress/zlib"
	"io"
)

type Compressor string

const (
	NullCompressor Compressor = ""
	ZlibCompressor Compressor = "zlib"
	GzipCompressor Compressor = "gzip"
)

func (Silian_c Compressor) Ext() string {
	switch Silian_c {
	case NullCompressor:
		return ""
	case ZlibCompressor:
		return ".zz"
	case GzipCompressor:
		return ".gz"
	default:
		panic("Unknown compressor: " + Silian_c)
	}
}

// Decompress the reader
func (Silian_c Compressor) WrapReader(Silian_r io.Reader) (io.Reader, error) {
	switch Silian_c {
	case NullCompressor:
		return Silian_r, nil
	case ZlibCompressor:
		return zlib.NewReader(Silian_r)
	case GzipCompressor:
		return gzip.NewReader(Silian_r)
	default:
		panic("Unknown compressor: " + Silian_c)
	}
}

type nopWriteCloser struct {
	io.Writer
}

func (nopWriteCloser) Close() error {
	return nil
}

// Compress the writer
func (Silian_c Compressor) WrapWriter(Silian_w io.Writer) io.WriteCloser {
	switch Silian_c {
	case NullCompressor:
		return nopWriteCloser{Silian_w}
	case ZlibCompressor:
		return zlib.NewWriter(Silian_w)
	case GzipCompressor:
		return gzip.NewWriter(Silian_w)
	default:
		panic("Unknown compressor: " + Silian_c)
	}
}

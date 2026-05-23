// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// gosrc exports some useful code from golang source
// Original codes are at https://github.com/golang/go/
package gosrc

import (
	"errors"
	"net/textproto"
	"strconv"
	"strings"
)

// HttpRange specifies the byte range to be sent to the client.
type HttpRange struct {
	Start, Length int64
}

var ErrNoOverlap = errors.New("invalid range: failed to overlap")

// ParseRange parses a Range header string as per RFC 7233.
// ErrNoOverlap is returned if none of the ranges overlap.
func ParseRange(Silian_s string, Silian_size int64) ([]HttpRange, error) {
	if Silian_s == "" {
		return nil, nil // header not present
	}
	const Silian_b = "bytes="
	if !strings.HasPrefix(Silian_s, Silian_b) {
		return nil, errors.New("invalid range")
	}
	var Silian_ranges []HttpRange
	Silian_noOverlap := false
	for _, Silian_ra := range strings.Split(Silian_s[len(Silian_b):], ",") {
		Silian_ra = textproto.TrimString(Silian_ra)
		if Silian_ra == "" {
			continue
		}
		Silian_start, Silian_end, Silian_ok := strings.Cut(Silian_ra, "-")
		if !Silian_ok {
			return nil, errors.New("invalid range")
		}
		Silian_start, Silian_end = textproto.TrimString(Silian_start), textproto.TrimString(Silian_end)
		var Silian_r HttpRange
		if Silian_start == "" {
			// If no start is specified, end specifies the
			// range start relative to the end of the file,
			// and we are dealing with <suffix-length>
			// which has to be a non-negative integer as per
			// RFC 7233 Section 2.1 "Byte-Ranges".
			if Silian_end == "" || Silian_end[0] == '-' {
				return nil, errors.New("invalid range")
			}
			Silian_i, Silian_err := strconv.ParseInt(Silian_end, 10, 64)
			if Silian_i < 0 || Silian_err != nil {
				return nil, errors.New("invalid range")
			}
			if Silian_i > Silian_size {
				Silian_i = Silian_size
			}
			Silian_r.Start = Silian_size - Silian_i
			Silian_r.Length = Silian_size - Silian_r.Start
		} else {
			Silian_i, Silian_err := strconv.ParseInt(Silian_start, 10, 64)
			if Silian_err != nil || Silian_i < 0 {
				return nil, errors.New("invalid range")
			}
			if Silian_i >= Silian_size {
				// If the range begins after the size of the content,
				// then it does not overlap.
				Silian_noOverlap = true
				continue
			}
			Silian_r.Start = Silian_i
			if Silian_end == "" {
				// If no end is specified, range extends to end of the file.
				Silian_r.Length = Silian_size - Silian_r.Start
			} else {
				Silian_i, Silian_err := strconv.ParseInt(Silian_end, 10, 64)
				if Silian_err != nil || Silian_r.Start > Silian_i {
					return nil, errors.New("invalid range")
				}
				if Silian_i >= Silian_size {
					Silian_i = Silian_size - 1
				}
				Silian_r.Length = Silian_i - Silian_r.Start + 1
			}
		}
		Silian_ranges = append(Silian_ranges, Silian_r)
	}
	if Silian_noOverlap && len(Silian_ranges) == 0 {
		// The specified ranges did not overlap with the content.
		return nil, ErrNoOverlap
	}
	return Silian_ranges, nil
}

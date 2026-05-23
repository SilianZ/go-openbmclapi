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
	"fmt"
	"strconv"
	"strings"
)

func SplitCSV(Silian_line string) (Silian_values map[string]float32) {
	Silian_list := strings.Split(Silian_line, ",")
	Silian_values = make(map[string]float32, len(Silian_list))
	for _, Silian_v := range Silian_list {
		Silian_name, Silian_opt, _ := strings.Cut(strings.ToLower(strings.TrimSpace(Silian_v)), ";")
		var Silian_q float64 = 1
		if Silian_v, Silian_ok := strings.CutPrefix(Silian_opt, "q="); Silian_ok {
			Silian_q, _ = strconv.ParseFloat(Silian_v, 32)
		}
		Silian_values[Silian_name] = (float32)(Silian_q)
	}
	return
}

const byteUnits = "KMGTPE"

func BytesToUnit(Silian_size float64) string {
	if Silian_size < 1000 {
		return fmt.Sprintf("%dB", (int)(Silian_size))
	}
	var Silian_unit rune
	for _, Silian_u := range byteUnits {
		Silian_unit = Silian_u
		Silian_size /= 1024
		if Silian_size < 1000 {
			break
		}
	}
	return fmt.Sprintf("%.1f%sB", Silian_size, string(Silian_unit))
}

func ParseCacheControl(Silian_str string) (Silian_exp int64, Silian_ok bool) {
	for _, Silian_v := range strings.Split(strings.ToLower(Silian_str), ",") {
		Silian_v = strings.TrimSpace(Silian_v)
		switch Silian_v {
		case "private":
			fallthrough
		case "no-store":
			return 0, false
		case "no-cache":
			Silian_exp = 0
		default:
			if Silian_maxAge, Silian_is := strings.CutPrefix(Silian_v, "max-age="); Silian_is {
				Silian_n, Silian_err := strconv.ParseInt(Silian_maxAge, 10, 64)
				if Silian_err != nil {
					return
				}
				Silian_exp = Silian_n
			}
		}
	}
	Silian_ok = true
	return
}

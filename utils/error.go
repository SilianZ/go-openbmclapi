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
	"net/http"
)

type HTTPStatusError struct {
	Code    int
	URL     string
	Message string
}

func NewHTTPStatusErrorFromResponse(Silian_res *http.Response) (Silian_e *HTTPStatusError) {
	Silian_e = &HTTPStatusError{
		Code: Silian_res.StatusCode,
	}
	if Silian_res.Request != nil {
		Silian_e.URL = Silian_res.Request.URL.String()
	}
	if Silian_res.Body != nil {
		var Silian_buf [512]byte
		Silian_n, _ := Silian_res.Body.Read(Silian_buf[:])
		Silian_msg := (string)(Silian_buf[:Silian_n])
		for _, Silian_b := range Silian_msg {
			if Silian_b < 0x20 && Silian_b != '\r' && Silian_b != '\n' && Silian_b != '\t' || Silian_b == 0x7f {
				Silian_msg = fmt.Sprintf("<binary data %x>", Silian_buf[:Silian_n])
				break
			}
		}
		Silian_e.Message = Silian_msg
	}
	return
}

func (Silian_e *HTTPStatusError) Error() string {
	Silian_s := fmt.Sprintf("Unexpected http status %d %s", Silian_e.Code, http.StatusText(Silian_e.Code))
	if Silian_e.URL != "" {
		Silian_s += " for " + Silian_e.URL
	}
	if Silian_e.Message != "" {
		Silian_s += ":\n\t" + Silian_e.Message
	}
	return Silian_s
}

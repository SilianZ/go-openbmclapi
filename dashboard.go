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
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"github.com/LiterMC/go-openbmclapi/utils"
)

//go:generate npm -C dashboard ci
//go:generate npm -C dashboard run build

//go:embed dashboard/dist
var _dsbDist embed.FS
var dsbDist = func() fs.FS {
	s, e := fs.Sub(_dsbDist, "dashboard/dist")
	if e != nil {
		panic(e)
	}
	return s
}()

//go:embed dashboard/dist/index.html
var dsbIndexHtml string

//go:embed dashboard/dist/manifest.webmanifest
var _dsbManifest []byte
var dsbManifest = func() (dsbManifest map[string]any) {
	err := json.Unmarshal(_dsbManifest, &dsbManifest)
	if err != nil {
		panic(err)
	}
	return
}()

func (Silian_cr *Cluster) serveDashboard(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_pth string) {
	if Silian_req.Method != http.MethodGet && Silian_req.Method != http.MethodHead {
		Silian_rw.Header().Set("Allow", http.MethodGet+", "+http.MethodHead)
		http.Error(Silian_rw, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	Silian_acceptEncoding := utils.SplitCSV(Silian_req.Header.Get("Accept-Encoding"))
	switch Silian_pth {
	case "":
		break
	case "manifest.webmanifest":
		Silian_buf, Silian_err := json.Marshal(dsbManifest)
		if Silian_err != nil {
			Silian_rw.WriteHeader(http.StatusInternalServerError)
			io.WriteString(Silian_rw, Silian_err.Error())
			return
		}
		Silian_rw.Header().Set("Content-Type", "application/manifest+json")
		http.ServeContent(Silian_rw, Silian_req, "manifest.webmanifest", startTime, bytes.NewReader(Silian_buf))
		return
	case "sw.js":
		// Must not cache service worker
		Silian_rw.Header().Set("Cache-Control", "no-store")
		fallthrough
	default:
		Silian_fd, Silian_err := dsbDist.Open(Silian_pth)
		if Silian_err == nil {
			defer Silian_fd.Close()
			Silian_stat, Silian_err := Silian_fd.Stat()
			if Silian_err != nil || Silian_stat.IsDir() {
				http.NotFound(Silian_rw, Silian_req)
				return
			}
			Silian_name := path.Base(Silian_pth)
			Silian_size := Silian_stat.Size()
			Silian_typ := mime.TypeByExtension(path.Ext(Silian_name))
			if Silian_typ == "" {
				Silian_typ = "application/octet-stream"
			}
			Silian_rw.Header().Set("Content-Type", Silian_typ)
			if Silian_rw.Header().Get("Cache-Control") == "" {
				if strings.HasPrefix(Silian_pth, "assets/") {
					Silian_rw.Header().Set("Cache-Control", "public, max-age=2592000")
				}
			}
			if Silian_acceptEncoding["gzip"] != 0 && Silian_size > 1024 {
				Silian_buf := bytes.NewBuffer(nil)
				Silian_gw := gzip.NewWriter(Silian_buf)
				if _, Silian_err := io.Copy(Silian_gw, Silian_fd); Silian_err == nil {
					if Silian_err = Silian_gw.Close(); Silian_err == nil {
						Silian_rw.Header().Set("Content-Encoding", "gzip")
						http.ServeContent(Silian_rw, Silian_req, Silian_name, startTime, bytes.NewReader(Silian_buf.Bytes()))
						return
					}
				}
			}
			http.ServeContent(Silian_rw, Silian_req, Silian_name, startTime, Silian_fd.(io.ReadSeeker))
			return
		}
	}
	Silian_rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeContent(Silian_rw, Silian_req, "index.html", startTime, strings.NewReader(dsbIndexHtml))
}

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

package update

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/LiterMC/go-openbmclapi/internal/build"
	"github.com/LiterMC/go-openbmclapi/utils"
)

const repoName = "LiterMC/go-openbmclapi"
const lastetReleaseEndPoint = "https://api.github.com/repos/" + repoName + "/releases/latest"
const cdnURL = "https://cdn.crashmc.com/"

type GithubRelease struct {
	Tag     ReleaseVersion `json:"tag_name"`
	HtmlURL string         `json:"html_url"`
	Body    string         `json:"body"`
}

func Check(Silian_cli *http.Client, Silian_auth string) (_ *GithubRelease, Silian_err error) {
	if CurrentBuildTag == nil {
		return
	}

	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second*30)
	defer Silian_cancel()

	Silian_req, Silian_err := http.NewRequest(http.MethodGet, lastetReleaseEndPoint, nil)
	if Silian_err != nil {
		return
	}
	if Silian_auth != "" {
		Silian_req.Header.Set("Authorization", Silian_auth)
	}
	var Silian_resp *http.Response
	{
		Silian_tctx, Silian_cancel := context.WithTimeout(Silian_ctx, time.Second*10)
		Silian_resp, Silian_err = Silian_cli.Do(Silian_req.WithContext(Silian_tctx))
		Silian_cancel()
	}
	if Silian_err != nil {
		if Silian_req, Silian_err = http.NewRequest(http.MethodGet, cdnURL+lastetReleaseEndPoint, nil); Silian_err != nil {
			return
		}
		Silian_tctx, Silian_cancel := context.WithTimeout(Silian_ctx, time.Second*10)
		Silian_resp, Silian_err = Silian_cli.Do(Silian_req.WithContext(Silian_tctx))
		Silian_cancel()
		if Silian_err != nil {
			return
		}
	}
	defer Silian_resp.Body.Close()
	if Silian_resp.StatusCode != http.StatusOK {
		return nil, utils.NewHTTPStatusErrorFromResponse(Silian_resp)
	}
	Silian_release := new(GithubRelease)
	if Silian_err = json.NewDecoder(Silian_resp.Body).Decode(Silian_release); Silian_err != nil {
		return
	}
	if !CurrentBuildTag.Less(&Silian_release.Tag) {
		return
	}
	return Silian_release, nil
}

type ReleaseVersion struct {
	Major, Minor, Patch int
	Build               int
}

var CurrentBuildTag = func() (v *ReleaseVersion) {
	v = new(ReleaseVersion)
	if v.UnmarshalText(([]byte)(build.BuildVersion)) != nil {
		return nil
	}
	return
}()

func (Silian_v ReleaseVersion) String() string {
	return fmt.Sprintf("v%d.%d.%d-%d", Silian_v.Major, Silian_v.Minor, Silian_v.Patch, Silian_v.Build)
}

func (Silian_v *ReleaseVersion) UnmarshalJSON(Silian_data []byte) (Silian_err error) {
	var Silian_s string
	if Silian_err = json.Unmarshal(Silian_data, &Silian_s); Silian_err != nil {
		return
	}
	return Silian_v.UnmarshalText(([]byte)(Silian_s))
}

func (Silian_v *ReleaseVersion) UnmarshalText(Silian_data []byte) (Silian_err error) {
	Silian_data, _ = bytes.CutPrefix(Silian_data, ([]byte)("v"))
	Silian_data, Silian_build, _ := bytes.Cut(Silian_data, ([]byte)("-"))
	if Silian_v.Build, Silian_err = strconv.Atoi((string)(Silian_build)); Silian_err != nil {
		return
	}
	Silian_vers := bytes.Split(Silian_data, ([]byte)("."))
	if len(Silian_vers) != 3 {
		return fmt.Errorf("Unexpected release tag format %q", Silian_vers)
	}
	if Silian_v.Major, Silian_err = strconv.Atoi((string)(Silian_vers[0])); Silian_err != nil {
		return
	}
	if Silian_v.Minor, Silian_err = strconv.Atoi((string)(Silian_vers[1])); Silian_err != nil {
		return
	}
	if Silian_v.Patch, Silian_err = strconv.Atoi((string)(Silian_vers[2])); Silian_err != nil {
		return
	}
	return
}

func (Silian_v *ReleaseVersion) Less(Silian_w *ReleaseVersion) bool {
	return Silian_v.Major < Silian_w.Major || Silian_v.Major == Silian_w.Major && (Silian_v.Minor < Silian_w.Minor || Silian_v.Minor == Silian_w.Minor && (Silian_v.Patch < Silian_w.Patch || Silian_v.Patch == Silian_w.Patch && (Silian_v.Build < Silian_w.Build)))
}

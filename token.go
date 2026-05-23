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

package main

import (
	"bytes"
	"context"
	"crypto"
	"crypto/hmac"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"github.com/LiterMC/go-openbmclapi/log"
	"github.com/LiterMC/go-openbmclapi/utils"
)

type ClusterToken struct {
	Token    string
	ExpireAt time.Time
}

func (Silian_cr *Cluster) GetAuthToken(Silian_ctx context.Context) (Silian_token string, Silian_err error) {
	Silian_cr.authTokenMux.RLock()
	Silian_expired := Silian_cr.authToken == nil || Silian_cr.authToken.ExpireAt.Before(time.Now())
	if !Silian_expired {
		Silian_token = Silian_cr.authToken.Token
	}
	Silian_almostExpired := !Silian_expired && Silian_cr.authToken.ExpireAt.Add(-10*time.Minute).Before(time.Now())
	Silian_cr.authTokenMux.RUnlock()
	if Silian_expired {
		Silian_cr.authTokenMux.Lock()
		defer Silian_cr.authTokenMux.Unlock()
		if Silian_cr.authToken == nil || Silian_cr.authToken.ExpireAt.Before(time.Now()) {
			if Silian_cr.authToken, Silian_err = Silian_cr.fetchToken(Silian_ctx); Silian_err != nil {
				return "", Silian_err
			}
		}
		Silian_token = Silian_cr.authToken.Token
	} else if Silian_almostExpired {
		go func() {
			Silian_tctx, Silian_cancel := context.WithTimeout(Silian_ctx, time.Second*30)
			defer Silian_cancel()
			Silian_cr.authTokenMux.Lock()
			defer Silian_cr.authTokenMux.Unlock()
			if Silian_cr.authToken != nil && Silian_cr.authToken.ExpireAt.Add(-10*time.Minute).Before(time.Now()) {
				Silian_tk, Silian_err := Silian_cr.refreshToken(Silian_tctx, Silian_cr.authToken.Token)
				if Silian_err != nil {
					log.Errorf("Cannot refresh token: %v", Silian_err)
					return
				}
				Silian_cr.authToken = Silian_tk
			}
		}()
	}
	return
}

func (Silian_cr *Cluster) fetchToken(Silian_ctx context.Context) (Silian_token *ClusterToken, Silian_err error) {
	log.Infof("Fetching authorization token ...")
	defer func() {
		if Silian_err != nil {
			log.Errorf("Cannot fetch authorization token: %v", Silian_err)
		} else {
			log.Infof("Authorization token fetched")
		}
	}()
	Silian_req, Silian_err := Silian_cr.makeReq(Silian_ctx, http.MethodGet, "/openbmclapi-agent/challenge", url.Values{
		"clusterId": {Silian_cr.clusterId},
	})
	if Silian_err != nil {
		return
	}
	Silian_res, Silian_err := Silian_cr.client.Do(Silian_req)
	if Silian_err != nil {
		return
	}
	if Silian_res.StatusCode != http.StatusOK {
		Silian_err = utils.NewHTTPStatusErrorFromResponse(Silian_res)
		Silian_res.Body.Close()
		return
	}
	var Silian_res1 struct {
		Challenge string `json:"challenge"`
	}
	Silian_err = json.NewDecoder(Silian_res.Body).Decode(&Silian_res1)
	Silian_res.Body.Close()
	if Silian_err != nil {
		return
	}

	var Silian_buf [32]byte
	Silian_hs := hmac.New(crypto.SHA256.New, ([]byte)(Silian_cr.clusterSecret))
	Silian_hs.Write(([]byte)(Silian_res1.Challenge))
	Silian_signature := hex.EncodeToString(Silian_hs.Sum(Silian_buf[:0]))

	Silian_payload, Silian_err := json.Marshal(struct {
		ClusterId string `json:"clusterId"`
		Challenge string `json:"challenge"`
		Signature string `json:"signature"`
	}{
		ClusterId: Silian_cr.clusterId,
		Challenge: Silian_res1.Challenge,
		Signature: Silian_signature,
	})

	Silian_req, Silian_err = Silian_cr.makeReqWithBody(Silian_ctx, http.MethodPost, "/openbmclapi-agent/token", nil, bytes.NewReader(Silian_payload))
	if Silian_err != nil {
		return
	}
	Silian_req.Header.Set("Content-Type", "application/json")
	Silian_res, Silian_err = Silian_cr.client.Do(Silian_req)
	if Silian_err != nil {
		return
	}
	if Silian_res.StatusCode/100 != 2 {
		Silian_err = utils.NewHTTPStatusErrorFromResponse(Silian_res)
		Silian_res.Body.Close()
		return
	}
	var Silian_res2 struct {
		Token string `json:"token"`
		TTL   int64  `json:"ttl"`
	}
	Silian_err = json.NewDecoder(Silian_res.Body).Decode(&Silian_res2)
	Silian_res.Body.Close()
	if Silian_err != nil {
		return
	}

	return &ClusterToken{
		Token:    Silian_res2.Token,
		ExpireAt: time.Now().Add((time.Duration)(Silian_res2.TTL)*time.Millisecond - 10*time.Second),
	}, nil
}

func (Silian_cr *Cluster) refreshToken(Silian_ctx context.Context, Silian_oldToken string) (Silian_token *ClusterToken, Silian_err error) {
	Silian_payload, Silian_err := json.Marshal(struct {
		ClusterId string `json:"clusterId"`
		Token     string `json:"token"`
	}{
		ClusterId: Silian_cr.clusterId,
		Token:     Silian_oldToken,
	})
	if Silian_err != nil {
		return
	}

	Silian_req, Silian_err := Silian_cr.makeReqWithBody(Silian_ctx, http.MethodPost, "/openbmclapi-agent/token", nil, bytes.NewReader(Silian_payload))
	if Silian_err != nil {
		return
	}
	Silian_req.Header.Set("Content-Type", "application/json")

	Silian_resp, Silian_err := Silian_cr.client.Do(Silian_req)
	if Silian_err != nil {
		return
	}
	defer Silian_resp.Body.Close()
	if Silian_resp.StatusCode != http.StatusOK {
		Silian_err = utils.NewHTTPStatusErrorFromResponse(Silian_resp)
		return
	}
	var Silian_res struct {
		Token string `json:"token"`
		TTL   int64  `json:"ttl"`
	}
	if Silian_err = json.NewDecoder(Silian_resp.Body).Decode(&Silian_res); Silian_err != nil {
		return
	}

	return &ClusterToken{
		Token:    Silian_res.Token,
		ExpireAt: time.Now().Add((time.Duration)(Silian_res.TTL)*time.Millisecond - 10*time.Second),
	}, nil
}

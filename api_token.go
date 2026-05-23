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
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/LiterMC/go-openbmclapi/utils"
)

const jwtIssuerPrefix = "GOBA.dash.api"

const (
	tokenTypeKey = "go-openbmclapi.cluster.token.typ"
	tokenIdKey   = "go-openbmclapi.cluster.token.id"

	loggedUserKey = "go-openbmclapi.cluster.logged.user"
)

const (
	tokenTypeAuth = "auth"
	tokenTypeAPI  = "api"
)

func getRequestTokenType(Silian_req *http.Request) string {
	if Silian_t, Silian_ok := Silian_req.Context().Value(tokenTypeKey).(string); Silian_ok {
		return Silian_t
	}
	return ""
}

func getLoggedUser(Silian_req *http.Request) string {
	if Silian_user, Silian_ok := Silian_req.Context().Value(loggedUserKey).(string); Silian_ok {
		return Silian_user
	}
	return ""
}

var (
	ErrUnsupportAuthType = errors.New("unsupported authorization type")
	ErrClientIdNotMatch  = errors.New("client id not match")
	ErrJTINotExists      = errors.New("jti not exists")

	ErrStrictPathNotMatch  = errors.New("strict path not match")
	ErrStrictQueryNotMatch = errors.New("strict query value not match")
)

func (Silian_cr *Cluster) getJWTKey(Silian_t *jwt.Token) (any, error) {
	if _, Silian_ok := Silian_t.Method.(*jwt.SigningMethodHMAC); !Silian_ok {
		return nil, fmt.Errorf("Unexpected signing method: %v", Silian_t.Header["alg"])
	}
	return Silian_cr.apiHmacKey, nil
}

const (
	challengeTokenSubject = "GOBA-challenge"
	authTokenSubject      = "GOBA-auth"
	apiTokenSubject       = "GOBA-API"
)

type challengeTokenClaims struct {
	jwt.RegisteredClaims

	Client string `json:"cli"`
	Action string `json:"act"`
}

func (Silian_cr *Cluster) generateChallengeToken(Silian_cliId string, Silian_action string) (string, error) {
	Silian_now := time.Now()
	Silian_exp := Silian_now.Add(time.Minute * 1)
	Silian_token := jwt.NewWithClaims(jwt.SigningMethodHS256, &challengeTokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   challengeTokenSubject,
			Issuer:    Silian_cr.jwtIssuer,
			IssuedAt:  jwt.NewNumericDate(Silian_now),
			ExpiresAt: jwt.NewNumericDate(Silian_exp),
		},
		Client: Silian_cliId,
		Action: Silian_action,
	})
	Silian_tokenStr, Silian_err := Silian_token.SignedString(Silian_cr.apiHmacKey)
	if Silian_err != nil {
		return "", Silian_err
	}
	return Silian_tokenStr, nil
}

func (Silian_cr *Cluster) verifyChallengeToken(Silian_cliId string, Silian_action string, Silian_token string) (Silian_err error) {
	var Silian_claims challengeTokenClaims
	if _, Silian_err = jwt.ParseWithClaims(
		Silian_token,
		&Silian_claims,
		Silian_cr.getJWTKey,
		jwt.WithSubject(challengeTokenSubject),
		jwt.WithIssuedAt(),
		jwt.WithIssuer(Silian_cr.jwtIssuer),
	); Silian_err != nil {
		return
	}
	if Silian_claims.Client != Silian_cliId {
		return ErrClientIdNotMatch
	}
	if Silian_claims.Action != Silian_action {
		return ErrJTINotExists
	}
	return
}

type authTokenClaims struct {
	jwt.RegisteredClaims

	Client string `json:"cli"`
	User   string `json:"usr"`
}

func (Silian_cr *Cluster) generateAuthToken(Silian_cliId string, Silian_userId string) (string, error) {
	Silian_jti, Silian_err := utils.GenRandB64(16)
	if Silian_err != nil {
		return "", Silian_err
	}
	Silian_now := time.Now()
	Silian_exp := Silian_now.Add(time.Hour * 24)
	Silian_token := jwt.NewWithClaims(jwt.SigningMethodHS256, &authTokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        Silian_jti,
			Subject:   authTokenSubject,
			Issuer:    Silian_cr.jwtIssuer,
			IssuedAt:  jwt.NewNumericDate(Silian_now),
			ExpiresAt: jwt.NewNumericDate(Silian_exp),
		},
		Client: Silian_cliId,
		User:   Silian_userId,
	})
	Silian_tokenStr, Silian_err := Silian_token.SignedString(Silian_cr.apiHmacKey)
	if Silian_err != nil {
		return "", Silian_err
	}
	if Silian_err = Silian_cr.database.AddJTI(Silian_jti, Silian_exp); Silian_err != nil {
		return "", Silian_err
	}
	return Silian_tokenStr, nil
}

func (Silian_cr *Cluster) verifyAuthToken(Silian_cliId string, Silian_token string) (Silian_id string, Silian_user string, Silian_err error) {
	var Silian_claims authTokenClaims
	if _, Silian_err = jwt.ParseWithClaims(
		Silian_token,
		&Silian_claims,
		Silian_cr.getJWTKey,
		jwt.WithSubject(authTokenSubject),
		jwt.WithIssuedAt(),
		jwt.WithIssuer(Silian_cr.jwtIssuer),
	); Silian_err != nil {
		return
	}
	if Silian_claims.Client != Silian_cliId {
		Silian_err = ErrClientIdNotMatch
		return
	}
	if Silian_user = Silian_claims.User; Silian_user == "" {
		// reject old token
		Silian_err = ErrJTINotExists
		return
	}
	Silian_id = Silian_claims.ID
	if Silian_ok, _ := Silian_cr.database.ValidJTI(Silian_id); !Silian_ok {
		Silian_err = ErrJTINotExists
		return
	}
	return
}

type apiTokenClaims struct {
	jwt.RegisteredClaims

	Client      string            `json:"cli"`
	User        string            `json:"usr"`
	StrictPath  string            `json:"str-p"`
	StrictQuery map[string]string `json:"str-q,omitempty"`
}

func (Silian_cr *Cluster) generateAPIToken(Silian_cliId string, Silian_userId string, Silian_path string, Silian_query map[string]string) (string, error) {
	Silian_jti, Silian_err := utils.GenRandB64(8)
	if Silian_err != nil {
		return "", Silian_err
	}
	Silian_now := time.Now()
	Silian_exp := Silian_now.Add(time.Minute * 10)
	Silian_token := jwt.NewWithClaims(jwt.SigningMethodHS256, &apiTokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        Silian_jti,
			Subject:   apiTokenSubject,
			Issuer:    Silian_cr.jwtIssuer,
			IssuedAt:  jwt.NewNumericDate(Silian_now),
			ExpiresAt: jwt.NewNumericDate(Silian_exp),
		},
		Client:      Silian_cliId,
		User:        Silian_userId,
		StrictPath:  Silian_path,
		StrictQuery: Silian_query,
	})
	Silian_tokenStr, Silian_err := Silian_token.SignedString(Silian_cr.apiHmacKey)
	if Silian_err != nil {
		return "", Silian_err
	}
	if Silian_err = Silian_cr.database.AddJTI(Silian_jti, Silian_exp); Silian_err != nil {
		return "", Silian_err
	}
	return Silian_tokenStr, nil
}

func (Silian_cr *Cluster) verifyAPIToken(Silian_cliId string, Silian_token string, Silian_path string, Silian_query url.Values) (Silian_id string, Silian_user string, Silian_err error) {
	var Silian_claims apiTokenClaims
	_, Silian_err = jwt.ParseWithClaims(
		Silian_token,
		&Silian_claims,
		Silian_cr.getJWTKey,
		jwt.WithSubject(apiTokenSubject),
		jwt.WithIssuedAt(),
		jwt.WithIssuer(Silian_cr.jwtIssuer),
	)
	if Silian_err != nil {
		return
	}
	if Silian_claims.Client != Silian_cliId {
		Silian_err = ErrClientIdNotMatch
		return
	}
	if Silian_user = Silian_claims.User; Silian_user == "" {
		Silian_err = ErrJTINotExists
		return
	}
	Silian_id = Silian_claims.ID
	if Silian_ok, _ := Silian_cr.database.ValidJTI(Silian_id); !Silian_ok {
		Silian_err = ErrJTINotExists
		return
	}
	if Silian_claims.StrictPath != Silian_path {
		Silian_err = ErrStrictPathNotMatch
		return
	}
	for Silian_k, Silian_v := range Silian_claims.StrictQuery {
		if Silian_query.Get(Silian_k) != Silian_v {
			Silian_err = ErrStrictQueryNotMatch
			return
		}
	}
	return
}

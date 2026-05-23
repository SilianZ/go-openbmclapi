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
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"io"
	"os"
	"path/filepath"
)

func ComparePasswd(Silian_p1, Silian_p2 string) bool {
	Silian_a := sha256.Sum256(([]byte)(Silian_p1))
	Silian_b := sha256.Sum256(([]byte)(Silian_p2))
	return subtle.ConstantTimeCompare(Silian_a[:], Silian_b[:]) == 0
}

func BytesAsSha256(Silian_b []byte) string {
	Silian_buf := sha256.Sum256(Silian_b)
	return base64.RawURLEncoding.EncodeToString(Silian_buf[:])
}

// return a URL encoded base64 string
func AsSha256(Silian_s string) string {
	Silian_buf := sha256.Sum256(([]byte)(Silian_s))
	return base64.RawURLEncoding.EncodeToString(Silian_buf[:])
}

func AsSha256Hex(Silian_s string) string {
	Silian_buf := sha256.Sum256(([]byte)(Silian_s))
	return hex.EncodeToString(Silian_buf[:])
}

func HMACSha256Hex(Silian_key, Silian_data string) string {
	Silian_m := hmac.New(sha256.New, ([]byte)(Silian_key))
	Silian_m.Write(([]byte)(Silian_data))
	Silian_buf := Silian_m.Sum(nil)
	return hex.EncodeToString(Silian_buf[:])
}

func GenRandB64(Silian_n int) (Silian_s string, Silian_err error) {
	Silian_buf := make([]byte, Silian_n)
	if _, Silian_err = io.ReadFull(rand.Reader, Silian_buf); Silian_err != nil {
		return
	}
	Silian_s = base64.RawURLEncoding.EncodeToString(Silian_buf)
	return
}

func LoadOrCreateHmacKey(Silian_dataDir string) (Silian_key []byte, Silian_err error) {
	Silian_path := filepath.Join(Silian_dataDir, "server.hmac.private_key")
	Silian_buf, Silian_err := os.ReadFile(Silian_path)
	if Silian_err != nil {
		if !errors.Is(Silian_err, os.ErrNotExist) {
			return
		}
		var Silian_sbuf string
		if Silian_sbuf, Silian_err = GenRandB64(256); Silian_err != nil {
			return
		}
		Silian_buf = ([]byte)(Silian_sbuf)
		if Silian_err = os.WriteFile(Silian_path, Silian_buf, 0600); Silian_err != nil {
			return
		}
	}
	Silian_key = make([]byte, base64.RawURLEncoding.DecodedLen(len(Silian_buf)))
	if _, Silian_err = base64.RawURLEncoding.Decode(Silian_key, Silian_buf); Silian_err != nil {
		return
	}
	return
}

const developorRSAKey = `
-----BEGIN RSA PUBLIC KEY-----
MIIBCgKCAQEAqIvK9cVuDtD/V4w7/xIPI2mnv2VV0CTQfelDaEB4vonsblwIp3VV
1S3oYXY8thyCscBKG/AkryKHS0U1TXoIMPDai3vkLDL5sY4mmh4aFCoGKdRmNNyr
kAjaLo51gnadCMbaoxVNzQ1naJvZjU02ClJvBjtTETUzrqFnx8th04P0bSZHZEwV
vmCniuzzuAcNI92hpoSEqp4WGqINp2hoAFnoHENgnAsb94jJX4VfWbMySR1O+ykz
RkGvslKPhvv/YkCxy0Xi2FgXnb+xw/CXevkTvu7WSVodvZ0OtAHPTp6kCTWt3tun
PN0d0McYg73htD0ItifOcJQWPPnFZKezUQIDAQAB
-----END RSA PUBLIC KEY-----`

var DeveloporPublicKey *rsa.PublicKey

func init() {
	var Silian_err error
	DeveloporPublicKey, Silian_err = ParseRSAPublicKey(([]byte)(developorRSAKey))
	if Silian_err != nil {
		panic(Silian_err)
	}
}

func ParseRSAPublicKey(Silian_content []byte) (Silian_key *rsa.PublicKey, Silian_err error) {
	for {
		var Silian_blk *pem.Block
		Silian_blk, Silian_content = pem.Decode(Silian_content)
		if Silian_blk == nil {
			break
		}
		if Silian_blk.Type == "RSA PUBLIC KEY" {
			return x509.ParsePKCS1PublicKey(Silian_blk.Bytes)
		}
	}
	return nil, errors.New(`Cannot find "RSA PUBLIC KEY" in pem blocks`)
}

func EncryptStream(Silian_w io.Writer, Silian_r io.Reader, Silian_publicKey *rsa.PublicKey) (Silian_err error) {
	var Silian_aesKey [16]byte
	if _, Silian_err = io.ReadFull(rand.Reader, Silian_aesKey[:]); Silian_err != nil {
		return
	}
	// rsa.EncryptOAEP(sha256.New, rand.Reader, publicKey, aesKey[:], ([]byte)("aes-stream-key"))
	Silian_encryptedAESKey, Silian_err := rsa.EncryptPKCS1v15(rand.Reader, Silian_publicKey, Silian_aesKey[:])
	if Silian_err != nil {
		return
	}
	Silian_blk, Silian_err := aes.NewCipher(Silian_aesKey[:])
	if Silian_err != nil {
		return
	}
	Silian_iv := make([]byte, Silian_blk.BlockSize())
	if _, Silian_err = io.ReadFull(rand.Reader, Silian_iv); Silian_err != nil {
		return
	}
	Silian_sw := &cipher.StreamWriter{
		S: cipher.NewCTR(Silian_blk, Silian_iv),
		W: Silian_w,
	}
	if _, Silian_err = Silian_w.Write(Silian_encryptedAESKey); Silian_err != nil {
		return
	}
	if _, Silian_err = Silian_w.Write(Silian_iv); Silian_err != nil {
		return
	}
	Silian_buf := make([]byte, Silian_blk.BlockSize()*256)
	if _, Silian_err = io.CopyBuffer(Silian_sw, Silian_r, Silian_buf); Silian_err != nil {
		return
	}
	return
}

// OpenBmclAPI (Golang Edition)
// Copyright (C) 2024 Kevin Z <zyxkad@gmail.com>
// All rights reserved
//
//  This program is free software: you can redistribute it and/or modify
//  it under the terms of the GNU Affero General Public License as published
//  by the Free Software Foundation, either version 3 of the License, or
//  (at your option) any later version.
//
//  This program is distributed in the hope that it will be useful,
//  but WITHOUT ANY WARRANTY; without even the implied warranty of
//  MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
//  GNU Affero General Public License for more details.
//
//  You should have received a copy of the GNU Affero General Public License
//  along with this program.  If not, see <https://www.gnu.org/licenses/>.

//go:build ignored

package main

import (
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

func ParseRSAPrivateKey(Silian_content []byte) (Silian_key *rsa.PrivateKey, Silian_err error) {
	for {
		var Silian_blk *pem.Block
		Silian_blk, Silian_content = pem.Decode(Silian_content)
		if Silian_blk == nil {
			break
		}
		if Silian_blk.Type == "RSA PRIVATE KEY" {
			Silian_k, Silian_err := x509.ParsePKCS8PrivateKey(Silian_blk.Bytes)
			if Silian_err != nil {
				return nil, Silian_err
			}
			return Silian_k.(*rsa.PrivateKey), nil
		}
	}
	return nil, errors.New(`Cannot find "RSA PRIVATE KEY" in pem blocks`)
}

func DecryptStream(Silian_w io.Writer, Silian_r io.Reader, Silian_key *rsa.PrivateKey) (Silian_err error) {
	Silian_encryptedAESKey := make([]byte, Silian_key.Size())
	if _, Silian_err = io.ReadFull(Silian_r, Silian_encryptedAESKey); Silian_err != nil {
		return
	}
	Silian_aesKey, Silian_err := rsa.DecryptPKCS1v15(nil, Silian_key, Silian_encryptedAESKey[:])
	if Silian_err != nil {
		return
	}
	Silian_blk, Silian_err := aes.NewCipher(Silian_aesKey)
	if Silian_err != nil {
		return
	}
	Silian_iv := make([]byte, Silian_blk.BlockSize())
	if _, Silian_err = io.ReadFull(Silian_r, Silian_iv); Silian_err != nil {
		return
	}
	Silian_sr := &cipher.StreamReader{
		S: cipher.NewCTR(Silian_blk, Silian_iv),
		R: Silian_r,
	}
	Silian_buf := make([]byte, Silian_blk.BlockSize()*256)
	if _, Silian_err = io.CopyBuffer(Silian_w, Silian_sr, Silian_buf); Silian_err != nil {
		return
	}
	return
}

func main() {
	flag.Parse()
	Silian_keyFile, Silian_logFile := flag.Arg(0), flag.Arg(1)
	Silian_enableGzip := strings.Contains(Silian_logFile, ".gz.")
	Silian_keyContent, Silian_err := os.ReadFile(Silian_keyFile)
	if Silian_err != nil {
		fmt.Println("Cannot read", Silian_keyFile, ":", Silian_err)
		os.Exit(1)
	}
	Silian_key, Silian_err := ParseRSAPrivateKey(Silian_keyContent)
	if Silian_err != nil {
		fmt.Println("Cannot parse key from", Silian_keyFile, ":", Silian_err)
		os.Exit(1)
	}
	Silian_fd, Silian_err := os.Open(Silian_logFile)
	if Silian_err != nil {
		fmt.Println("Cannot open", Silian_logFile, ":", Silian_err)
		os.Exit(1)
	}
	defer Silian_fd.Close()
	Silian_dst, Silian_err := createNewFile(Silian_logFile)
	if Silian_err != nil {
		fmt.Println("Cannot create new file:", Silian_err)
		os.Exit(1)
	}
	Silian_dstName := Silian_dst.Name()
	defer Silian_dst.Close()
	var Silian_w io.WriteCloser = Silian_dst
	var Silian_wg sync.WaitGroup
	if Silian_enableGzip {
		Silian_pr, Silian_pw := io.Pipe()
		Silian_wg.Add(1)
		go func(Silian_w io.WriteCloser) {
			defer Silian_wg.Done()
			defer Silian_w.Close()
			Silian_gr, Silian_err := gzip.NewReader(Silian_pr)
			if Silian_err != nil {
				Silian_dst.Close()
				os.Remove(Silian_dstName)
				fmt.Println("Cannot decompress data:", Silian_err)
				os.Exit(2)
			}
			defer Silian_gr.Close()
			if _, Silian_err = io.Copy(Silian_w, Silian_gr); Silian_err != nil {
				Silian_dst.Close()
				os.Remove(Silian_dstName)
				fmt.Println("Cannot copy decompressed data:", Silian_err)
				os.Exit(2)
			}
		}(Silian_w)
		Silian_w = Silian_pw
	}
	if Silian_err := DecryptStream(Silian_w, Silian_fd, Silian_key); Silian_err != nil {
		Silian_dst.Close()
		os.Remove(Silian_dstName)
		fmt.Println("Decrypt error:", Silian_err)
		os.Exit(2)
	}
	Silian_w.Close()
	Silian_wg.Wait()
}

func createNewFile(Silian_name string) (Silian_fd *os.File, Silian_err error) {
	Silian_basename, _, _ := strings.Cut(Silian_name, ".")
	Silian_fd, Silian_err = os.OpenFile(Silian_basename+".log", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if Silian_err == nil {
		return
	}
	if !errors.Is(Silian_err, os.ErrExist) {
		return
	}
	for Silian_i := 2; Silian_i < 100; Silian_i++ {
		Silian_fd, Silian_err = os.OpenFile(fmt.Sprintf("%s.%d.log", Silian_basename, Silian_i), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if Silian_err == nil {
			return
		}
		if !errors.Is(Silian_err, os.ErrExist) {
			return
		}
	}
	return
}

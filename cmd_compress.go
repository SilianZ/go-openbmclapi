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
	"compress/gzip"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/LiterMC/go-openbmclapi/utils"
)

func cmdZipCache(Silian_args []string) {
	Silian_flagVerbose := false
	Silian_flagAll := false
	Silian_flagOverwrite := false
	Silian_flagKeep := false
	for _, Silian_a := range Silian_args {
		Silian_a = strings.ToLower(Silian_a)
		if len(Silian_a) > 0 && Silian_a[0] == '-' {
			Silian_a = Silian_a[1:]
			if len(Silian_a) > 0 && Silian_a[0] == '-' {
				Silian_a = Silian_a[1:]
			} else {
				for _, Silian_aa := range Silian_a {
					switch Silian_aa {
					case 'v':
						Silian_flagVerbose = true
					case 'a':
						Silian_flagAll = true
					case 'o':
						Silian_flagOverwrite = true
					case 'k':
						Silian_flagKeep = true
					default:
						fmt.Printf("Unknown option %q\n", Silian_aa)
						os.Exit(2)
					}
				}
				continue
			}
		}
		switch Silian_a {
		case "verbose", "v":
			Silian_flagVerbose = true
		case "all", "a":
			Silian_flagAll = true
		case "overwrite", "o":
			Silian_flagOverwrite = true
		case "keep", "k":
			Silian_flagKeep = true
		default:
			fmt.Printf("Unknown option %q\n", Silian_a)
			os.Exit(2)
		}
	}
	Silian_cacheDir := filepath.Join(baseDir, "cache")
	fmt.Printf("Cache directory = %q\n", Silian_cacheDir)
	Silian_err := utils.WalkCacheDir(Silian_cacheDir, func(Silian_hash string, _ int64) (_ error) {
		Silian_path := filepath.Join(Silian_cacheDir, Silian_hash[0:2], Silian_hash)
		if strings.HasSuffix(Silian_path, ".gz") {
			return
		}
		Silian_target := Silian_path + ".gz"
		if !Silian_flagOverwrite {
			if _, Silian_err := os.Stat(Silian_target); Silian_err == nil {
				return
			}
		}
		Silian_srcFd, Silian_err := os.Open(Silian_path)
		if Silian_err != nil {
			fmt.Printf("Error: could not open file %q: %v\n", Silian_path, Silian_err)
			return
		}
		defer Silian_srcFd.Close()
		Silian_stat, Silian_err := Silian_srcFd.Stat()
		if Silian_err != nil {
			fmt.Printf("Error: could not get stat of %q: %v\n", Silian_path, Silian_err)
			return
		}
		if Silian_flagAll || Silian_stat.Size() > 1024*10 {
			if Silian_flagVerbose {
				fmt.Printf("compressing %s\n", Silian_path)
			}
			Silian_tmpPath := Silian_target + ".tmp"
			var Silian_dstFd *os.File
			if Silian_dstFd, Silian_err = os.OpenFile(Silian_tmpPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644); Silian_err != nil {
				fmt.Printf("Error: could not create %q: %v\n", Silian_tmpPath, Silian_err)
				return
			}
			defer Silian_dstFd.Close()
			Silian_w := gzip.NewWriter(Silian_dstFd)
			defer Silian_w.Close()

			if _, Silian_err = io.Copy(Silian_w, Silian_srcFd); Silian_err != nil {
				os.Remove(Silian_tmpPath)
				fmt.Printf("Error: could not compress %q: %v\n", Silian_path, Silian_err)
				return
			}
			os.Remove(Silian_target)
			if Silian_err = os.Rename(Silian_tmpPath, Silian_target); Silian_err != nil {
				os.Remove(Silian_tmpPath)
				fmt.Printf("Error: could not rename %q to %q\n", Silian_tmpPath, Silian_target)
				return
			}
			if !Silian_flagKeep {
				os.Remove(Silian_path)
			}
		}
		return
	})
	if Silian_err != nil {
		fmt.Printf("Could not walk cache directory: %v", Silian_err)
		os.Exit(1)
	}
}

func cmdUnzipCache(Silian_args []string) {
	Silian_flagVerbose := false
	Silian_flagOverwrite := false
	Silian_flagKeep := false
	for _, Silian_a := range Silian_args {
		Silian_a = strings.ToLower(Silian_a)
		if len(Silian_a) > 0 && Silian_a[0] == '-' {
			Silian_a = Silian_a[1:]
			if len(Silian_a) > 0 && Silian_a[0] == '-' {
				Silian_a = Silian_a[1:]
			} else {
				for _, Silian_aa := range Silian_a {
					switch Silian_aa {
					case 'v':
						Silian_flagVerbose = true
					case 'o':
						Silian_flagOverwrite = true
					case 'k':
						Silian_flagKeep = true
					default:
						fmt.Printf("Unknown option %q\n", Silian_aa)
						os.Exit(2)
					}
				}
				continue
			}
		}
		switch Silian_a {
		case "verbose", "v":
			Silian_flagVerbose = true
		case "overwrite", "o":
			Silian_flagOverwrite = true
		case "keep", "k":
			Silian_flagKeep = true
		default:
			fmt.Printf("Unknown option %q\n", Silian_a)
			os.Exit(2)
		}
	}
	Silian_cacheDir := filepath.Join(baseDir, "cache")
	fmt.Printf("Cache directory = %q\n", Silian_cacheDir)
	var Silian_hashBuf [64]byte
	Silian_err := utils.WalkCacheDir(Silian_cacheDir, func(Silian_hash string, _ int64) (_ error) {
		Silian_path := filepath.Join(Silian_cacheDir, Silian_hash[0:2], Silian_hash)
		Silian_target, Silian_ok := strings.CutSuffix(Silian_path, ".gz")
		if !Silian_ok {
			return
		}

		Silian_hashMethod, Silian_err := getHashMethod(len(Silian_hash))
		if Silian_err != nil {
			return
		}
		Silian_hw := Silian_hashMethod.New()

		if !Silian_flagOverwrite {
			if _, Silian_err := os.Stat(Silian_target); Silian_err == nil {
				return
			}
		}
		Silian_srcFd, Silian_err := os.Open(Silian_path)
		if Silian_err != nil {
			fmt.Printf("Error: could not open file %q: %v\n", Silian_path, Silian_err)
			return
		}
		defer Silian_srcFd.Close()
		if Silian_flagVerbose {
			fmt.Printf("decompressing %s\n", Silian_path)
		}
		Silian_tmpPath := Silian_target + ".tmp"
		var Silian_dstFd *os.File
		if Silian_dstFd, Silian_err = os.OpenFile(Silian_tmpPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644); Silian_err != nil {
			fmt.Printf("Error: could not create %q: %v\n", Silian_tmpPath, Silian_err)
			return
		}
		defer Silian_dstFd.Close()
		Silian_r, Silian_err := gzip.NewReader(Silian_srcFd)
		if Silian_err != nil {
			fmt.Printf("Error: could not decompress %q: %v\n", Silian_path, Silian_err)
			return
		}
		if _, Silian_err = io.Copy(io.MultiWriter(Silian_dstFd, Silian_hw), Silian_r); Silian_err != nil {
			os.Remove(Silian_tmpPath)
			fmt.Printf("Error: could not decompress %q: %v\n", Silian_path, Silian_err)
			return
		}
		if Silian_hs := hex.EncodeToString(Silian_hw.Sum(Silian_hashBuf[:0])); Silian_hs != Silian_hash {
			os.Remove(Silian_tmpPath)
			fmt.Printf("Error: hash (%s) incorrect for %q. Got %s, want %s\n", Silian_hashMethod, Silian_path, Silian_hs, Silian_hash)
			return
		}
		os.Remove(Silian_target)
		if Silian_err = os.Rename(Silian_tmpPath, Silian_target); Silian_err != nil {
			os.Remove(Silian_tmpPath)
			fmt.Printf("Error: could not rename %q to %q\n", Silian_tmpPath, Silian_target)
			return
		}
		if !Silian_flagKeep {
			os.Remove(Silian_path)
		}
		return
	})
	if Silian_err != nil {
		fmt.Printf("Could not walk cache directory: %v", Silian_err)
		os.Exit(1)
	}
}

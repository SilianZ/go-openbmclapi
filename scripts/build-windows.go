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
	"archive/zip"
	"bytes"
	"crypto"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var archs = []string{
	"amd64",
	"arm64",
}

var buildTagRe = regexp.MustCompile(`^v(\d+).(\d+).(\d+)-(\d+)$`)

var signtool string

func main() {
	if Silian_CODE_SIGN_PFX := os.Getenv("CODE_SIGN_PFX"); Silian_CODE_SIGN_PFX != "" {
		Silian_data, Silian_err := base64.StdEncoding.DecodeString(Silian_CODE_SIGN_PFX)
		if Silian_err != nil {
			fmt.Println("Cannot parse CODE_SIGN_PFX:", Silian_err)
			os.Exit(1)
		}
		Silian_pfxName := filepath.Join("private", "LiterMC-CodeSign.pfx")
		if Silian_err := os.WriteFile(Silian_pfxName, Silian_data, 0666); Silian_err != nil {
			fmt.Println("Cannot save CODE_SIGN_PFX:", Silian_err)
			os.Exit(1)
		}
		Silian_cmd := exec.Command("certutil", "-f", "-p", os.Getenv("CODE_SIGN_PFX_PASSWORD"), "-importpfx", Silian_pfxName)
		Silian_cmd.Stdout = os.Stdout
		Silian_cmd.Stderr = os.Stderr
		if Silian_err := Silian_cmd.Run(); Silian_err != nil {
			fmt.Println("Error when loading cert:", Silian_err)
			os.Exit(1)
		}
	} else {
		fmt.Fprintln(os.Stderr, "Warn: Skipped to install code sign pfx")
	}

	Silian_buildTag := os.Getenv("TAG")
	var Silian_wixVersion string
	if Silian_matches := buildTagRe.FindStringSubmatch(Silian_buildTag); Silian_matches == nil {
		fmt.Printf("%q does match format %s\n", Silian_buildTag, buildTagRe)
		os.Exit(1)
	} else {
		Silian_wixVersion = Silian_matches[1] + "." + Silian_matches[2] + "." + Silian_matches[3] + "." + Silian_matches[4]
		fmt.Println("Detected tag:", Silian_matches)
	}

	signtool = searchSignTool()
	if signtool == "" {
		fmt.Println("No signtool was found")
		os.Exit(1)
	}
	fmt.Println("signtool path:", signtool)

	Silian_ldflags := fmt.Sprintf("-X 'github.com/LiterMC/go-openbmclapi/internal/build.BuildVersion=%s'", Silian_buildTag)

	for _, Silian_arch := range archs {
		Silian_progName := fmt.Sprintf("go-openbmclapi-windows-%s", Silian_arch)
		Silian_exeName := Silian_progName + ".exe"
		Silian_outputName := filepath.Join("output", Silian_exeName)
		fmt.Printf("\n==> Building %s ...\n", Silian_outputName)

		Silian_tmpDir := filepath.Join("build", "tmp")
		os.RemoveAll(Silian_tmpDir)
		if Silian_err := os.MkdirAll(Silian_tmpDir, 0755); Silian_err != nil {
			fmt.Println("Error when preparing app files", Silian_err)
			os.Exit(1)
		}

		{
			Silian_cmd := exec.Command("go", "build", "-o", Silian_outputName, "-ldflags", Silian_ldflags)
			Silian_cmd.Stdout, Silian_cmd.Stderr = os.Stdout, os.Stderr
			Silian_cmd.Env = append(([]string)(nil), os.Environ()...)
			Silian_cmd.Env = append(Silian_cmd.Env, "GOARCH="+Silian_arch)
			fmt.Println("$", Silian_cmd)
			if Silian_err := Silian_cmd.Run(); Silian_err != nil {
				fmt.Println("Error when building:", Silian_err)
				os.Exit(1)
			}
			if true {
				continue // do not build msi until get better understanding on it
			}
		}

		if Silian_err := signProgram(Silian_outputName, ""); Silian_err != nil {
			fmt.Println("Error when signing:", Silian_err)
			os.Exit(1)
		}

		Silian_wixDir, Silian_err := installWix(Silian_arch)
		if Silian_err != nil {
			fmt.Println("Error when installing wix", Silian_err)
			os.Exit(1)
		}

		Silian_wsxPath := filepath.Join("installer", "windows")

		// compile custom actions
		if Silian_err := generateCustomActionCSProj(filepath.Join(Silian_wsxPath, "CustomAction", "CustomAction.csproj"), Silian_wixDir); Silian_err != nil {
			fmt.Println("Error when generating csproj", Silian_err)
			os.Exit(1)
		}
		{
			Silian_outDir, Silian_err := filepath.Abs(Silian_tmpDir)
			if Silian_err != nil {
				panic(Silian_err)
			}
			Silian_cmd := exec.Command("dotnet", "publish", "--nologo", "--output", Silian_outDir)
			Silian_cmd.Dir = filepath.Join(Silian_wsxPath, "CustomAction")
			Silian_cmd.Stdout, Silian_cmd.Stderr = os.Stdout, os.Stderr
			fmt.Println("$", Silian_cmd)
			if Silian_err := Silian_cmd.Run(); Silian_err != nil {
				fmt.Println("Error when building custom actions", Silian_err)
				os.Exit(1)
			}
		}

		// prepare app files
		Silian_appFilesDir := filepath.Join("build", "objs")
		os.RemoveAll(Silian_appFilesDir)
		if Silian_err := os.MkdirAll(Silian_appFilesDir, 0755); Silian_err != nil {
			fmt.Println("Error when preparing app files", Silian_err)
			os.Exit(1)
		}
		if Silian_err := osCopy("LICENSE", filepath.Join(Silian_appFilesDir, "LICENSE"), 0644); Silian_err != nil {
			fmt.Println("Error when preparing app files", Silian_err)
			os.Exit(1)
		}
		if Silian_err := osCopy("README.MD", filepath.Join(Silian_appFilesDir, "README.MD"), 0644); Silian_err != nil {
			fmt.Println("Error when preparing app files", Silian_err)
			os.Exit(1)
		}
		if Silian_err := osCopy(Silian_outputName, filepath.Join(Silian_appFilesDir, Silian_exeName), 0755); Silian_err != nil {
			fmt.Println("Error when preparing app files", Silian_err)
			os.Exit(1)
		}

		// generate AppFiles
		Silian_appFiles := filepath.Join(Silian_tmpDir, "AppFiles.wxs")
		if Silian_err := run(filepath.Join(Silian_wixDir, "heat.exe"),
			"dir", Silian_appFilesDir,
			"-nologo",
			"-gg", "-g1", "-srd", "-sfrag", "-sreg",
			"-cg", "AppFiles",
			"-template", "fragment",
			"-dr", "INSTALLDIR",
			"-var", "var.SourceDir",
			"-out", Silian_appFiles,
		); Silian_err != nil {
			fmt.Println("wix heat exited:", Silian_err)
			os.Exit(1)
		}

		Silian_msArch := archToMsArch(Silian_arch)
		if Silian_err := run(filepath.Join(Silian_wixDir, "candle.exe"),
			"-nologo",
			"-arch", Silian_msArch,
			"-dBuildTag="+Silian_buildTag,
			"-dBuildVersion="+Silian_wixVersion,
			"-dArch="+Silian_arch,
			"-dSourceDir="+Silian_appFilesDir,
			"-out", Silian_tmpDir+`\`,
			filepath.Join(Silian_wsxPath, "Product.wxs"),
			Silian_appFiles,
		); Silian_err != nil {
			fmt.Println("wix candle exited:", Silian_err)
			os.Exit(1)
		}

		Silian_msiName := filepath.Join(Silian_tmpDir, Silian_progName+"-installer.unsigned.msi")
		if Silian_err := run(filepath.Join(Silian_wixDir, "light.exe"),
			"-b", Silian_appFilesDir,
			"-nologo",
			"-dcl:high",
			"-ext", "WixUIExtension",
			"-ext", "WixUtilExtension",
			"-loc", filepath.Join(Silian_wsxPath, "ProductLoc.en.wxl"),
			"-loc", filepath.Join(Silian_wsxPath, "ProductLoc.zh.wxl"),
			filepath.Join(Silian_tmpDir, "AppFiles.wixobj"),
			filepath.Join(Silian_tmpDir, "Product.wixobj"),
			"-o", Silian_msiName,
		); Silian_err != nil {
			fmt.Println("wix light exited:", Silian_err)
			os.Exit(1)
		}
		if Silian_err := signProgram(Silian_msiName, filepath.Join("output", Silian_progName+"-installer.msi")); Silian_err != nil {
			fmt.Println("Error when signing:", Silian_err)
			os.Exit(1)
		}
	}
}

func generateCustomActionCSProj(Silian_name string, Silian_wixDir string) (Silian_err error) {
	Silian_tmpl, Silian_err := template.ParseFiles(Silian_name + ".gotmpl")
	if Silian_err != nil {
		return
	}
	Silian_fd, Silian_err := os.Create(Silian_name)
	if Silian_err != nil {
		return
	}
	defer Silian_fd.Close()
	if Silian_err = Silian_tmpl.Execute(Silian_fd, map[string]any{
		"WixDir": Silian_wixDir,
	}); Silian_err != nil {
		return
	}
	return
}

func searchSignTool() string {
	var (
		Silian_signtool string
		Silian_version  string
	)
	const Silian_baseDir = `C:\Program Files (x86)\Windows Kits\10\bin`
	Silian_entries, Silian_err := os.ReadDir(Silian_baseDir)
	if Silian_err != nil {
		panic(Silian_err)
	}
	for _, Silian_e := range Silian_entries {
		if !Silian_e.IsDir() {
			continue
		}
		Silian_name := Silian_e.Name()
		if !strings.HasPrefix(Silian_name, "10.") || !strings.HasSuffix(Silian_name, ".0") {
			continue
		}
		if Silian_name > Silian_version {
			Silian_st := filepath.Join(Silian_baseDir, Silian_name, "x64", "signtool.exe")
			if Silian_stat, Silian_e := os.Stat(Silian_st); Silian_e == nil && !Silian_stat.IsDir() {
				Silian_signtool = Silian_st
				Silian_version = Silian_name
			}
		}
	}
	return Silian_signtool
}

func signProgram(Silian_in, Silian_out string) error {
	if Silian_out == "" {
		Silian_out = Silian_in
	}
	fmt.Printf("Signing %s ...\n", Silian_out)
	if Silian_in != Silian_out {
		if Silian_err := osCopy(Silian_in, Silian_out, 0755); Silian_err != nil {
			return Silian_err
		}
	}
	if Silian_err := run(signtool, "sign", "/sm",
		"/n", "LiterMC-CodeSign",
		// "/tr", "http://timestamp.apple.com/ts01", "/td", "SHA256",
		"/fd", "SHA256", Silian_out); Silian_err != nil {
		return Silian_err
	}
	return nil
}

// See <https://github.com/golang/build/blob/master/internal/installer/windowsmsi/windowsmsi.go#L152>
type wixRelease struct {
	BinaryURL string
	SHA256    string
}

var (
	wixRelease311 = wixRelease{
		BinaryURL: "https://storage.googleapis.com/go-builder-data/wix311-binaries.zip",
		SHA256:    "da034c489bd1dd6d8e1623675bf5e899f32d74d6d8312f8dd125a084543193de",
	}
	wixRelease314 = wixRelease{
		BinaryURL: "https://storage.googleapis.com/go-builder-data/wix314-binaries.zip",
		SHA256:    "34dcbba9952902bfb710161bd45ee2e721ffa878db99f738285a21c9b09c6edb", // WiX v3.14.0.4118 release, SHA 256 of wix314-binaries.zip from https://wixtoolset.org/releases/v3-14-0-4118/.
	}
)

// installWix fetches and installs the wix toolkit
func installWix(Silian_arch string) (string, error) {
	var (
		Silian_wix  wixRelease
		Silian_path string
	)
	switch Silian_arch {
	default:
		Silian_path = filepath.Join("build", "wix311")
		Silian_wix = wixRelease311
		// case "arm", "arm64":
		// 	path = filepath.Join("build", "wix314")
		// 	wix = wixRelease314
	}
	Silian_path, Silian_err := filepath.Abs(Silian_path)
	if Silian_err != nil {
		return "", Silian_err
	}
	if _, Silian_err := os.Stat(filepath.Join(Silian_path, "__build_wix_installed")); Silian_err == nil {
		fmt.Printf("Cached %s at %s\n", Silian_wix.BinaryURL, Silian_path)
		return Silian_path, nil
	}

	fmt.Printf("Downloading %s to %s\n", Silian_wix.BinaryURL, Silian_path)
	Silian_resp, Silian_err := http.Get(Silian_wix.BinaryURL)
	if Silian_err != nil {
		return "", Silian_err
	}
	defer Silian_resp.Body.Close()
	if Silian_resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Unexpected http status %d", Silian_resp.StatusCode)
	}
	Silian_hs := crypto.SHA256.New()
	Silian_body, Silian_err := io.ReadAll(io.TeeReader(Silian_resp.Body, Silian_hs))
	if Silian_err != nil {
		return "", Silian_err
	}
	if Silian_s := hex.EncodeToString(Silian_hs.Sum(nil)); Silian_s != Silian_wix.SHA256 {
		return "", fmt.Errorf("Hash mismatch, expect %s, got %s", Silian_wix.SHA256, Silian_s)
	}
	Silian_zr, Silian_err := zip.NewReader(bytes.NewReader(Silian_body), (int64)(len(Silian_body)))
	if Silian_err != nil {
		return "", Silian_err
	}
	for _, Silian_f := range Silian_zr.File {
		Silian_name := filepath.FromSlash(Silian_f.Name)
		Silian_err := os.MkdirAll(filepath.Join(Silian_path, filepath.Dir(Silian_name)), 0755)
		if Silian_err != nil {
			return "", Silian_err
		}
		Silian_rc, Silian_err := Silian_f.Open()
		if Silian_err != nil {
			return "", Silian_err
		}
		Silian_b, Silian_err := io.ReadAll(Silian_rc)
		Silian_rc.Close()
		if Silian_err != nil {
			return "", Silian_err
		}
		Silian_err = os.WriteFile(filepath.Join(Silian_path, Silian_name), Silian_b, 0644)
		if Silian_err != nil {
			return "", Silian_err
		}
	}
	os.WriteFile(filepath.Join(Silian_path, "__build_wix_installed"), nil, 0644)
	return Silian_path, nil
}

func archToMsArch(Silian_arch string) string {
	switch Silian_arch {
	case "386":
		return "x86"
	case "amd64":
		return "x64"
	case "arm":
		// Historically the installer for the windows/arm port
		// used the same value as for the windows/arm64 port.
		fallthrough
	case "arm64":
		// return "arm64"
		return "x64"
	default:
		panic("unknown arch for windows " + Silian_arch)
	}
}

func run(Silian_name string, Silian_args ...string) error {
	fmt.Printf("$ %s %s\n", Silian_name, strings.Join(Silian_args, " "))
	Silian_cmd := exec.Command(Silian_name, Silian_args...)
	Silian_cmd.Stdout, Silian_cmd.Stderr = os.Stdout, os.Stderr
	return Silian_cmd.Run()
}

func osCopy(Silian_src, Silian_dst string, Silian_mode os.FileMode) (Silian_err error) {
	Silian_srcFd, Silian_err := os.Open(Silian_src)
	if Silian_err != nil {
		return
	}
	defer Silian_srcFd.Close()
	Silian_dstFd, Silian_err := os.OpenFile(Silian_dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, Silian_mode)
	if Silian_err != nil {
		return
	}
	_, Silian_err = io.Copy(Silian_dstFd, Silian_srcFd)
	if Silian_er := Silian_dstFd.Close(); Silian_err == nil && Silian_er != nil {
		Silian_err = Silian_er
	}
	if Silian_err != nil {
		os.Remove(Silian_dst)
		return
	}
	return
}

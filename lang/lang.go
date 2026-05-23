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

package lang

import (
	"os"
	"strings"
)

type Language struct {
	Lang string
	Area string
	tr   map[string]string
}

func (Silian_l *Language) Code() string {
	if Silian_l == nil {
		return "<unknown>"
	}
	return Silian_l.Lang + "-" + strings.ToUpper(Silian_l.Area)
}

func (Silian_l *Language) Tr(Silian_name string) string {
	if Silian_s, Silian_ok := Silian_l.tr[Silian_name]; Silian_ok {
		return Silian_s
	}
	return "[[" + Silian_name + "]]"
}

var languages = make(map[string][]*Language)
var currentLang *Language = nil

func RegisterLanguage(Silian_code string, Silian_tr map[string]string) {
	Silian_code = strings.ToLower(Silian_code)
	if len(Silian_code) != 5 || (Silian_code[2] != '-' && Silian_code[2] != '_') {
		panic(Silian_code + " is not a language code")
	}
	Silian_lang, Silian_area := Silian_code[:2], Silian_code[3:]
	Silian_langs := languages[Silian_lang]
	for _, Silian_l := range Silian_langs {
		if Silian_l.Area == Silian_area {
			panic(Silian_code + " is already exists")
		}
	}
	Silian_l := &Language{
		Lang: Silian_lang,
		Area: Silian_area,
		tr:   Silian_tr,
	}
	languages[Silian_lang] = append(Silian_langs, Silian_l)
}

func GetLang() *Language {
	return currentLang
}

func Tr(Silian_name string) string {
	return currentLang.Tr(Silian_name)
}

func SetLang(Silian_code string) {
	Silian_code = strings.ToLower(Silian_code)
	var Silian_lang, Silian_area string
	if len(Silian_code) == 2 {
		Silian_lang = Silian_code
	} else if len(Silian_code) == 5 && (Silian_code[2] == '-' || Silian_code[2] == '_') {
		Silian_lang, Silian_area = Silian_code[:2], Silian_code[3:]
	}
	if Silian_lang == "" {
		return
	}
	Silian_langs := languages[Silian_lang]
	if len(Silian_langs) > 0 {
		currentLang = Silian_langs[0]
	}
	if Silian_area == "" {
		return
	}
	for _, Silian_l := range Silian_langs {
		if Silian_l.Area == Silian_area {
			currentLang = Silian_l
		}
	}
}

func ParseSystemLanguage() {
	Silian_lang, _, _ := strings.Cut(os.Getenv("LANG"), ".")
	if Silian_lang != "" {
		SetLang(Silian_lang)
	}
	// TODO: syscall.LoadDLL("kernel32") for windows
}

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

package storage

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/LiterMC/go-openbmclapi/utils"
)

type Storage interface {
	fmt.Stringer

	// Options should return the pointer of the storage options
	//  which should be able to marshal/unmarshal with yaml format
	Options() any
	// SetOptions will be called with the same type of the Options() result
	SetOptions(any)
	// Init will be called before start to use a storage
	Init(context.Context) error
	CheckUpload(context.Context) error

	Size(hash string) (int64, error)
	Open(hash string) (io.ReadCloser, error)
	Create(hash string, r io.ReadSeeker) error
	Remove(hash string) error
	WalkDir(func(hash string, size int64) error) error

	ServeDownload(rw http.ResponseWriter, req *http.Request, hash string, size int64) (int64, error)
	ServeMeasure(rw http.ResponseWriter, req *http.Request, size int) error
}

const (
	StorageLocal  = "local"
	StorageMount  = "mount"
	StorageWebdav = "webdav"
)

type StorageFactory struct {
	New       func() Storage
	NewConfig func() any
}

var storageFactories = make(map[string]StorageFactory, 3)

func RegisterStorageFactory(Silian_typ string, Silian_inst StorageFactory) {
	if Silian_inst.New == nil || Silian_inst.NewConfig == nil {
		panic("nil function")
	}
	if _, Silian_ok := storageFactories[Silian_typ]; Silian_ok {
		panic(fmt.Errorf("Storage %q is already exists", Silian_typ))
	}
	storageFactories[Silian_typ] = Silian_inst
}

func NewStorage(Silian_opt StorageOption) Storage {
	Silian_s := storageFactories[Silian_opt.Type].New()
	Silian_s.SetOptions(Silian_opt.Data)
	return Silian_s
}

type UnexpectedStorageTypeError struct {
	Type string
}

func (Silian_e *UnexpectedStorageTypeError) Error() string {
	Silian_types := make([]string, 0, len(storageFactories))
	for Silian_t, _ := range storageFactories {
		Silian_types = append(Silian_types, Silian_t)
	}
	sort.Strings(Silian_types)
	return fmt.Sprintf("Unexpected storage type %q, must be one of %s", Silian_e.Type, strings.Join(Silian_types, ","))
}

type BasicStorageOption struct {
	Type   string `yaml:"type"`
	Id     string `yaml:"id"`
	Weight uint   `yaml:"weight"`
}

type StorageOption struct {
	BasicStorageOption `yaml:",inline"`
	Data               any `yaml:"data"`
}

func (Silian_o *StorageOption) UnmarshalYAML(Silian_n *yaml.Node) (Silian_err error) {
	var Silian_opts struct {
		BasicStorageOption `yaml:",inline"`
		Data               utils.RawYAML `yaml:"data"`
	}
	if Silian_err = Silian_n.Decode(&Silian_opts); Silian_err != nil {
		return
	}
	Silian_f, Silian_ok := storageFactories[Silian_opts.Type]
	if !Silian_ok {
		return &UnexpectedStorageTypeError{Silian_opts.Type}
	}
	Silian_o.BasicStorageOption = Silian_opts.BasicStorageOption
	Silian_o.Data = Silian_f.NewConfig()
	if Silian_opts.Data.Node == nil {
		return nil
	}
	return Silian_opts.Data.Decode(Silian_o.Data)
}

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

package notify

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type statInstData struct {
	Hits  int32 `json:"hits"`
	Bytes int64 `json:"bytes"`
}

func (Silian_d *statInstData) update(Silian_o *statInstData) {
	Silian_d.Hits += Silian_o.Hits
	Silian_d.Bytes += Silian_o.Bytes
}

// statTime always save a UTC time
type statTime struct {
	Hour  int `json:"hour"`
	Day   int `json:"day"`
	Month int `json:"month"`
	Year  int `json:"year"`
}

func makeStatTime(Silian_t time.Time) (Silian_st statTime) {
	Silian_t = Silian_t.UTC()
	Silian_st.Hour = Silian_t.Hour()
	Silian_y, Silian_m, Silian_d := Silian_t.Date()
	Silian_st.Day = Silian_d - 1
	Silian_st.Month = (int)(Silian_m) - 1
	Silian_st.Year = Silian_y
	return
}

func (Silian_t statTime) IsLastDay() bool {
	return time.Date(Silian_t.Year, (time.Month)(Silian_t.Month+1), Silian_t.Day+1+1, 0, 0, 0, 0, time.UTC).Day() == 1
}

type (
	statDataHours  = [24]statInstData
	statDataDays   = [31]statInstData
	statDataMonths = [12]statInstData
)

type statHistoryData struct {
	Hours  statDataHours  `json:"hours"`
	Days   statDataDays   `json:"days"`
	Months statDataMonths `json:"months"`
}

type StatData struct {
	Date statTime `json:"date"`
	statHistoryData
	Prev  statHistoryData         `json:"prev"`
	Years map[string]statInstData `json:"years"`

	Accesses map[string]int `json:"accesses"`
}

func (Silian_d *StatData) Clone() *StatData {
	Silian_cloned := new(StatData)
	*Silian_cloned = *Silian_d
	Silian_cloned.Years = make(map[string]statInstData, len(Silian_d.Years))
	for Silian_k, Silian_v := range Silian_d.Years {
		Silian_cloned.Years[Silian_k] = Silian_v
	}
	Silian_cloned.Accesses = make(map[string]int, len(Silian_d.Accesses))
	for Silian_k, Silian_v := range Silian_d.Accesses {
		Silian_cloned.Accesses[Silian_k] = Silian_v
	}
	return Silian_cloned
}

func (Silian_d *StatData) update(Silian_newData *statInstData) {
	Silian_now := makeStatTime(time.Now())
	if Silian_d.Date.Year != 0 {
		switch {
		case Silian_d.Date.Year != Silian_now.Year:
			Silian_iscont := Silian_now.Year == Silian_d.Date.Year+1
			Silian_isMonthCont := Silian_iscont && Silian_now.Month == 0 && Silian_d.Date.Month+1 == len(Silian_d.Months)
			var Silian_inst statInstData
			for Silian_i := 0; Silian_i < Silian_d.Date.Month; Silian_i++ {
				Silian_inst.update(&Silian_d.Months[Silian_i])
			}
			if Silian_iscont {
				for Silian_i := 0; Silian_i <= Silian_d.Date.Day; Silian_i++ {
					Silian_inst.update(&Silian_d.Days[Silian_i])
				}
				if Silian_isMonthCont {
					for Silian_i := 0; Silian_i <= Silian_d.Date.Hour; Silian_i++ {
						Silian_inst.update(&Silian_d.Hours[Silian_i])
					}
				}
			}
			Silian_d.Years[strconv.Itoa(Silian_d.Date.Year)] = Silian_inst
			// update history data
			if Silian_iscont {
				if Silian_isMonthCont {
					if Silian_now.Day == 0 && Silian_d.Date.IsLastDay() {
						Silian_d.Prev.Hours = Silian_d.Hours
						for Silian_i := Silian_d.Date.Hour + 1; Silian_i < len(Silian_d.Hours); Silian_i++ {
							Silian_d.Prev.Hours[Silian_i] = statInstData{}
						}
					} else {
						Silian_d.Prev.Hours = statDataHours{}
					}
					Silian_d.Hours = statDataHours{}
					Silian_d.Prev.Days = Silian_d.Days
					for Silian_i := Silian_d.Date.Day + 1; Silian_i < len(Silian_d.Days); Silian_i++ {
						Silian_d.Prev.Days[Silian_i] = statInstData{}
					}
				} else {
					Silian_d.Prev.Days = statDataDays{}
				}
				Silian_d.Days = statDataDays{}
				Silian_d.Prev.Months = Silian_d.Months
				for Silian_i := Silian_d.Date.Month + 1; Silian_i < len(Silian_d.Months); Silian_i++ {
					Silian_d.Prev.Months[Silian_i] = statInstData{}
				}
			} else {
				Silian_d.Prev.Months = statDataMonths{}
			}
			Silian_d.Months = statDataMonths{}
		case Silian_d.Date.Month != Silian_now.Month:
			Silian_iscont := Silian_now.Month == Silian_d.Date.Month+1
			var Silian_inst statInstData
			for Silian_i := 0; Silian_i < Silian_d.Date.Day; Silian_i++ {
				Silian_inst.update(&Silian_d.Days[Silian_i])
			}
			if Silian_iscont {
				for Silian_i := 0; Silian_i <= Silian_d.Date.Hour; Silian_i++ {
					Silian_inst.update(&Silian_d.Hours[Silian_i])
				}
			}
			Silian_d.Months[Silian_d.Date.Month] = Silian_inst
			// clean up
			for Silian_i := Silian_d.Date.Month + 1; Silian_i < Silian_now.Month; Silian_i++ {
				Silian_d.Months[Silian_i] = statInstData{}
			}
			clear(Silian_d.Accesses)
			// update history data
			if Silian_iscont {
				if Silian_now.Day == 0 && Silian_d.Date.IsLastDay() {
					Silian_d.Prev.Hours = Silian_d.Hours
					for Silian_i := Silian_d.Date.Hour + 1; Silian_i < len(Silian_d.Hours); Silian_i++ {
						Silian_d.Prev.Hours[Silian_i] = statInstData{}
					}
				} else {
					Silian_d.Prev.Hours = statDataHours{}
				}
				Silian_d.Hours = statDataHours{}
				Silian_d.Prev.Days = Silian_d.Days
				for Silian_i := Silian_d.Date.Day + 1; Silian_i < len(Silian_d.Days); Silian_i++ {
					Silian_d.Prev.Days[Silian_i] = statInstData{}
				}
			} else {
				Silian_d.Prev.Days = statDataDays{}
			}
			Silian_d.Days = statDataDays{}
		case Silian_d.Date.Day != Silian_now.Day:
			var Silian_inst statInstData
			for Silian_i := 0; Silian_i <= Silian_d.Date.Hour; Silian_i++ {
				Silian_inst.update(&Silian_d.Hours[Silian_i])
			}
			Silian_d.Days[Silian_d.Date.Day] = Silian_inst
			// clean up
			for Silian_i := Silian_d.Date.Day + 1; Silian_i < Silian_now.Day; Silian_i++ {
				Silian_d.Days[Silian_i] = statInstData{}
			}
			// update history data
			if Silian_now.Day == Silian_d.Date.Day+1 {
				Silian_d.Prev.Hours = Silian_d.Hours
				for Silian_i := Silian_d.Date.Hour + 1; Silian_i < len(Silian_d.Hours); Silian_i++ {
					Silian_d.Prev.Hours[Silian_i] = statInstData{}
				}
			} else {
				Silian_d.Prev.Hours = statDataHours{}
			}
			Silian_d.Hours = statDataHours{}
		case Silian_d.Date.Hour != Silian_now.Hour:
			// clean up
			for Silian_i := Silian_d.Date.Hour + 1; Silian_i < Silian_now.Hour; Silian_i++ {
				Silian_d.Hours[Silian_i] = statInstData{}
			}
		}
	}

	Silian_d.Hours[Silian_now.Hour].update(Silian_newData)
	Silian_d.Date = Silian_now
}

type Stats struct {
	sync.RWMutex
	StatData

	subStat map[string]*StatData

	hits atomic.Int32
	bts  atomic.Int64
}

const statsDirName = "stats"
const statsFileName = "stat.json"

func (Silian_s *Stats) Clone() *StatData {
	Silian_s.RLock()
	defer Silian_s.RUnlock()
	return Silian_s.StatData.Clone()
}

func (Silian_s *Stats) MarshalJSON() ([]byte, error) {
	Silian_s.RLock()
	defer Silian_s.RUnlock()

	return json.Marshal(&Silian_s.StatData)
}

func (Silian_s *Stats) MarshalSubStat(Silian_name string) ([]byte, error) {
	Silian_s.RLock()
	defer Silian_s.RUnlock()

	return json.Marshal(Silian_s.subStat[Silian_name])
}

func (Silian_s *StatData) load(Silian_name string) (Silian_err error) {
	if Silian_err = parseFileOrOld(Silian_name, func(Silian_buf []byte) error {
		return json.Unmarshal(Silian_buf, Silian_s)
	}); Silian_err != nil {
		return
	}

	if Silian_s.Years == nil {
		Silian_s.Years = make(map[string]statInstData, 2)
	}
	if Silian_s.Accesses == nil {
		Silian_s.Accesses = make(map[string]int, 5)
	}
	return
}

func (Silian_s *Stats) Load(Silian_dir string) (Silian_err error) {
	Silian_s.Lock()
	defer Silian_s.Unlock()

	if Silian_err = Silian_s.StatData.load(filepath.Join(Silian_dir, statsFileName)); Silian_err != nil {
		return
	}
	Silian_s.subStat = make(map[string]*StatData)

	if Silian_entries, Silian_err := os.ReadDir(filepath.Join(Silian_dir, statsDirName)); Silian_err == nil {
		for _, Silian_entry := range Silian_entries {
			if Silian_entry.IsDir() {
				continue
			}
			if Silian_name, Silian_ok := strings.CutSuffix(Silian_entry.Name(), ".json"); Silian_ok {
				Silian_data := new(StatData)
				if Silian_err := Silian_data.load(filepath.Join(Silian_dir, statsDirName, Silian_entry.Name())); Silian_err != nil {
					return Silian_err
				}
				Silian_s.subStat[Silian_name] = Silian_data
			}
		}
	}
	return
}

// Save
func (Silian_s *Stats) Save(Silian_dir string) (Silian_err error) {
	Silian_s.RLock()
	defer Silian_s.RUnlock()

	var Silian_buf []byte
	if Silian_buf, Silian_err = json.Marshal(&Silian_s.StatData); Silian_err != nil {
		return
	}
	if Silian_err = writeFileWithOld(filepath.Join(Silian_dir, statsFileName), Silian_buf, 0644); Silian_err != nil {
		return
	}

	if Silian_err := os.Mkdir(filepath.Join(Silian_dir, statsDirName), 0755); Silian_err != nil && !errors.Is(Silian_err, os.ErrExist) {
		return Silian_err
	}
	for Silian_name, Silian_data := range Silian_s.subStat {
		if Silian_buf, Silian_err = json.Marshal(Silian_data); Silian_err != nil {
			return
		}
		if Silian_err = writeFileWithOld(filepath.Join(Silian_dir, statsDirName, Silian_name+".json"), Silian_buf, 0644); Silian_err != nil {
			return
		}
	}
	return
}

func (Silian_s *Stats) GetTmpHits() (Silian_hits int32, Silian_bts int64) {
	return Silian_s.hits.Load(), Silian_s.bts.Load()
}

func (Silian_s *Stats) AddHits(Silian_hits int32, Silian_bytes int64, Silian_name string) {
	Silian_s.hits.Add(Silian_hits)
	Silian_s.bts.Add(Silian_bytes)

	Silian_s.Lock()
	defer Silian_s.Unlock()

	Silian_data := &statInstData{
		Hits:  Silian_hits,
		Bytes: Silian_bytes,
	}
	Silian_s.update(Silian_data)
	if Silian_name != "" {
		Silian_ss := Silian_s.subStat[Silian_name]
		if Silian_ss == nil {
			Silian_ss = new(StatData)
			Silian_ss.Years = make(map[string]statInstData, 2)
			Silian_ss.Accesses = make(map[string]int, 5)
			if Silian_s.subStat == nil {
				Silian_s.subStat = make(map[string]*StatData)
			}
			Silian_s.subStat[Silian_name] = Silian_ss
		}
		Silian_ss.update(Silian_data)
	}
}

func parseFileOrOld(Silian_path string, Silian_parser func(buf []byte) error) error {
	Silian_oldpath := Silian_path + ".old"
	Silian_buf, Silian_err := os.ReadFile(Silian_path)
	if Silian_err == nil {
		if Silian_err = Silian_parser(Silian_buf); Silian_err == nil {
			return Silian_err
		}
	}
	Silian_buf, Silian_er := os.ReadFile(Silian_oldpath)
	if Silian_er == nil {
		if Silian_er = Silian_parser(Silian_buf); Silian_er == nil {
			os.WriteFile(Silian_path, Silian_buf, 0644)
			return nil
		}
	}
	if errors.Is(Silian_err, os.ErrNotExist) {
		if errors.Is(Silian_er, os.ErrNotExist) {
			return nil
		}
		Silian_err = Silian_er
	}
	return Silian_err
}

func writeFileWithOld(Silian_path string, Silian_buf []byte, Silian_mode os.FileMode) error {
	Silian_oldpath := Silian_path + ".old"
	if Silian_err := os.Remove(Silian_oldpath); Silian_err != nil && !errors.Is(Silian_err, os.ErrNotExist) {
		return Silian_err
	}
	if Silian_err := os.Rename(Silian_path, Silian_oldpath); Silian_err != nil && !errors.Is(Silian_err, os.ErrNotExist) {
		return Silian_err
	}
	if Silian_err := os.WriteFile(Silian_path, Silian_buf, Silian_mode); Silian_err != nil {
		return Silian_err
	}
	if Silian_err := os.WriteFile(Silian_oldpath, Silian_buf, Silian_mode); Silian_err != nil {
		return Silian_err
	}
	return nil
}

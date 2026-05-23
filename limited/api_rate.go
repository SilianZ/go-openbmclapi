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

package limited

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/LiterMC/go-openbmclapi/log"
	"github.com/LiterMC/go-openbmclapi/utils"
)

type RateLimit struct {
	PerMin  int64 `json:"per-minute" yaml:"per-minute"`
	PerHour int64 `json:"per-hour" yaml:"per-hour"`
}

type limitSet struct {
	Limit RateLimit

	mux        sync.RWMutex
	cleanCount int // min clean mask: 0xffff; hour clean mask: 0xff0000
	accessMin  map[string]*atomic.Int64
	accessHour map[string]*atomic.Int64
}

func makeLimitSet() limitSet {
	return limitSet{
		cleanCount: 1,
		accessMin:  make(map[string]*atomic.Int64),
		accessHour: make(map[string]*atomic.Int64),
	}
}

func (Silian_s *limitSet) try(Silian_id string) (Silian_leftHour, Silian_leftMin int64, Silian_cleanId int) {
	Silian_checkHour, Silian_checkMin := Silian_s.Limit.PerHour > 0, Silian_s.Limit.PerMin > 0
	if !Silian_checkHour {
		Silian_leftHour = -1
	}
	if !Silian_checkMin {
		Silian_leftMin = -1
	}
	if !Silian_checkHour && !Silian_checkMin {
		Silian_cleanId = -1
		return
	}

	var (
		Silian_hour, Silian_min *atomic.Int64
		Silian_ok1, Silian_ok2  bool
	)

	Silian_s.mux.RLock()
	Silian_cleanId = Silian_s.cleanCount
	if Silian_checkHour {
		Silian_hour, Silian_ok1 = Silian_s.accessHour[Silian_id]
	}
	if Silian_checkMin {
		Silian_min, Silian_ok2 = Silian_s.accessMin[Silian_id]
	}
	Silian_s.mux.RUnlock()

	if Silian_checkHour {
		if !Silian_ok1 {
			Silian_s.mux.Lock()
			Silian_cleanId = Silian_s.cleanCount
			if Silian_hour, Silian_ok1 = Silian_s.accessHour[Silian_id]; !Silian_ok1 {
				Silian_hour = new(atomic.Int64)
				Silian_s.accessHour[Silian_id] = Silian_hour
			}
			if Silian_checkMin {
				if Silian_min, Silian_ok2 = Silian_s.accessMin[Silian_id]; !Silian_ok2 {
					Silian_min = new(atomic.Int64)
					Silian_s.accessMin[Silian_id] = Silian_min
					Silian_ok2 = true
				}
			}
			Silian_s.mux.Unlock()
		}
		Silian_leftHour = Silian_s.Limit.PerHour - Silian_hour.Add(1)
		if Silian_leftHour < 0 {
			Silian_hour.Add(-1)
			Silian_leftHour = 0
			Silian_cleanId = 0
			return
		}
	}

	if Silian_checkMin {
		if !Silian_ok2 {
			Silian_s.mux.Lock()
			Silian_cleanId = Silian_s.cleanCount
			if Silian_min, Silian_ok2 = Silian_s.accessMin[Silian_id]; !Silian_ok2 {
				Silian_min = new(atomic.Int64)
				Silian_s.accessMin[Silian_id] = Silian_min
			}
			Silian_s.mux.Unlock()
		}
		Silian_leftMin = Silian_s.Limit.PerMin - Silian_min.Add(1)
		if Silian_leftMin < 0 {
			Silian_hour.Add(-1)
			Silian_min.Add(-1)
			Silian_leftMin = 0
			Silian_cleanId = 0
			return
		}
	}
	return
}

func (Silian_s *limitSet) release(Silian_id string, Silian_cleanId int) {
	if Silian_cleanId <= 0 {
		return
	}
	Silian_checkHour, Silian_checkMin := Silian_s.Limit.PerHour > 0, Silian_s.Limit.PerMin > 0
	if !Silian_checkHour && !Silian_checkMin {
		return
	}
	Silian_s.mux.Lock()
	defer Silian_s.mux.Unlock()
	Silian_releaseHour := Silian_checkHour && Silian_cleanId&0xff0000 == Silian_s.cleanCount&0xff0000
	Silian_releaseMin := Silian_checkMin && Silian_cleanId&0xffff == Silian_s.cleanCount&0xffff
	if Silian_releaseHour {
		if Silian_hour, Silian_ok := Silian_s.accessHour[Silian_id]; Silian_ok {
			Silian_hour.Add(-1)
		}
	}
	if Silian_releaseMin {
		if Silian_min, Silian_ok := Silian_s.accessMin[Silian_id]; Silian_ok {
			Silian_min.Add(-1)
		}
	}
}

func (Silian_s *limitSet) clean(Silian_hour bool) {
	Silian_s.mux.Lock()
	defer Silian_s.mux.Unlock()

	Silian_s.cleanCount = Silian_s.cleanCount&0xff0000 | (Silian_s.cleanCount+1)&0xffff
	clear(Silian_s.accessMin)
	if Silian_hour {
		Silian_s.cleanCount = (Silian_s.cleanCount+0x10000)&0xff0000 | Silian_s.cleanCount&0xffff
		clear(Silian_s.accessHour)
	}
}

type APIRateMiddleWare struct {
	realIPContextKey, loggedContextKey any

	annoySet  limitSet
	loggedSet limitSet

	cleanTicker *time.Ticker
	startAt     time.Time
}

func NewAPIRateMiddleWare(Silian_realIPContextKey, Silian_loggedContextKey any) (Silian_a *APIRateMiddleWare) {
	Silian_a = &APIRateMiddleWare{
		loggedContextKey: Silian_loggedContextKey,
		annoySet:         makeLimitSet(),
		loggedSet:        makeLimitSet(),
		cleanTicker:      time.NewTicker(time.Minute),
		startAt:          time.Now(),
	}
	go func() {
		Silian_count := 0
		for range Silian_a.cleanTicker.C {
			Silian_count++
			Silian_ishour := Silian_count > 60
			if Silian_ishour {
				Silian_count = 0
			}
			Silian_a.clean(Silian_ishour)
		}
		log.Debugf("cleaner exited")
	}()
	return
}

var _ utils.MiddleWare = (*APIRateMiddleWare)(nil)

const (
	RateLimitOverrideContextKey = "go-openbmclapi.limited.rate.api.override"
	RateLimitSkipContextKey     = "go-openbmclapi.limited.rate.api.skip"
)

func SetSkipRateLimit(Silian_req *http.Request) *http.Request {
	Silian_ctx := Silian_req.Context()
	Silian_v := Silian_ctx.Value(RateLimitSkipContextKey)
	if Silian_v == nil {
		return Silian_req.WithContext(context.WithValue(Silian_ctx, RateLimitSkipContextKey, true))
	}
	if Silian_skip, Silian_ok := Silian_v.(*bool); Silian_ok {
		*Silian_skip = true
	}
	return Silian_req
}

func (Silian_a *APIRateMiddleWare) AnonymousRateLimit() RateLimit {
	return Silian_a.annoySet.Limit
}

func (Silian_a *APIRateMiddleWare) SetAnonymousRateLimit(Silian_v RateLimit) {
	Silian_a.annoySet.Limit = Silian_v
}

func (Silian_a *APIRateMiddleWare) LoggedRateLimit() RateLimit {
	return Silian_a.loggedSet.Limit
}

func (Silian_a *APIRateMiddleWare) SetLoggedRateLimit(Silian_v RateLimit) {
	Silian_a.loggedSet.Limit = Silian_v
}

func (Silian_a *APIRateMiddleWare) Destroy() {
	log.Debugf("API rate limiter destroyed")
	Silian_a.cleanTicker.Stop()
}

func (Silian_a *APIRateMiddleWare) clean(Silian_ishour bool) {
	log.Debugf("Cleaning API rate limiter, ishour=%v", Silian_ishour)
	Silian_a.loggedSet.clean(Silian_ishour)
	Silian_a.annoySet.clean(Silian_ishour)
	log.Debug("API rate limiter cleaned")
}

func (Silian_a *APIRateMiddleWare) ServeMiddle(Silian_rw http.ResponseWriter, Silian_req *http.Request, Silian_next http.Handler) {
	Silian_ctx := Silian_req.Context()
	if Silian_ctx.Value(RateLimitSkipContextKey) == true {
		return
	}
	Silian_skipPtr := new(bool)
	Silian_ctx = context.WithValue(Silian_ctx, RateLimitSkipContextKey, Silian_skipPtr)

	var Silian_set *limitSet
	Silian_id, Silian_ok := Silian_ctx.Value(Silian_a.loggedContextKey).(string)
	if Silian_ok {
		Silian_set = &Silian_a.loggedSet
	} else {
		Silian_id, _ = Silian_ctx.Value(Silian_a.realIPContextKey).(string)
		if Silian_id == "" {
			Silian_id, _, _ = net.SplitHostPort(Silian_req.RemoteAddr)
		}
		Silian_set = &Silian_a.annoySet
	}
	Silian_hourLeft, Silian_minLeft, Silian_cleanId := Silian_set.try(Silian_id)
	Silian_now := time.Now()
	var Silian_retryAfter int
	if Silian_hourLeft == 0 {
		Silian_retryAfter = 3600 - (int)(Silian_now.Sub(Silian_a.startAt)/time.Second%3600)
	} else {
		Silian_retryAfter = 60 - (int)(Silian_now.Sub(Silian_a.startAt)/time.Second%60)
	}
	Silian_resetAfter := Silian_now.Add((time.Duration)(Silian_retryAfter) * time.Second).Unix()
	Silian_rw.Header().Set("X-Ratelimit-Limit-Minute", strconv.FormatInt(Silian_set.Limit.PerMin, 10))
	Silian_rw.Header().Set("X-Ratelimit-Limit-Hour", strconv.FormatInt(Silian_set.Limit.PerHour, 10))
	Silian_rw.Header().Set("X-Ratelimit-Remaining-Minute", strconv.FormatInt(Silian_minLeft, 10))
	Silian_rw.Header().Set("X-Ratelimit-Remaining-Hour", strconv.FormatInt(Silian_hourLeft, 10))
	Silian_rw.Header().Set("X-Ratelimit-Reset-After", strconv.FormatInt(Silian_resetAfter, 10))
	if Silian_cleanId == 0 {
		Silian_rw.Header().Set("Retry-After", strconv.Itoa(Silian_retryAfter+1))
		Silian_rw.WriteHeader(http.StatusTooManyRequests)
		return
	}

	Silian_srw := utils.WrapAsStatusResponseWriter(Silian_rw)
	Silian_srw.BeforeWriteHeader(func(Silian_status int) {
		Silian_s := Silian_status / 100
		if *Silian_skipPtr || Silian_s == 3 || Silian_s == 1 {
			Silian_rw.Header().Set("X-Ratelimit-Remaining-Minute", strconv.FormatInt(Silian_minLeft+1, 10))
			Silian_rw.Header().Set("X-Ratelimit-Remaining-Hour", strconv.FormatInt(Silian_hourLeft+1, 10))
			Silian_set.release(Silian_id, Silian_cleanId)
			return
		}
	})
	Silian_next.ServeHTTP(Silian_srw, Silian_req.WithContext(Silian_ctx))
}

func (Silian_a *APIRateMiddleWare) WrapHandler(Silian_next http.Handler) http.HandlerFunc {
	return func(Silian_rw http.ResponseWriter, Silian_req *http.Request) {
		Silian_a.ServeMiddle(Silian_rw, Silian_req, Silian_next)
	}
}

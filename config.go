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

package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/LiterMC/go-openbmclapi/cache"
	"github.com/LiterMC/go-openbmclapi/limited"
	"github.com/LiterMC/go-openbmclapi/log"
	"github.com/LiterMC/go-openbmclapi/storage"
	"github.com/LiterMC/go-openbmclapi/utils"
)

type UserItem struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

type AdvancedConfig struct {
	DebugLog           bool `yaml:"debug-log"`
	SocketIOLog        bool `yaml:"socket-io-log"`
	NoHeavyCheck       bool `yaml:"no-heavy-check"`
	NoGC               bool `yaml:"no-gc"`
	HeavyCheckInterval int  `yaml:"heavy-check-interval"`
	KeepaliveTimeout   int  `yaml:"keepalive-timeout"`
	SkipFirstSync      bool `yaml:"skip-first-sync"`
	SkipSignatureCheck bool `yaml:"skip-signature-check"`
	NoFastEnable       bool `yaml:"no-fast-enable"`
	WaitBeforeEnable   int  `yaml:"wait-before-enable"`

	DoNotRedirectHTTPSToSecureHostname bool `yaml:"do-NOT-redirect-https-to-SECURE-hostname"`
	DoNotOpenFAQOnWindows              bool `yaml:"do-not-open-faq-on-windows"`
}

type CertificateConfig struct {
	Cert string `yaml:"cert"`
	Key  string `yaml:"key"`
}

type ServeLimitConfig struct {
	Enable     bool `yaml:"enable"`
	MaxConn    int  `yaml:"max-conn"`
	UploadRate int  `yaml:"upload-rate"`
}

type APIRateLimitConfig struct {
	Anonymous limited.RateLimit `yaml:"anonymous"`
	Logged    limited.RateLimit `yaml:"logged"`
}

type NotificationConfig struct {
	EnableEmail         bool   `yaml:"enable-email"`
	EmailSMTP           string `yaml:"email-smtp"`
	EmailSMTPEncryption string `yaml:"email-smtp-encryption"`
	EmailSender         string `yaml:"email-sender"`
	EmailSenderPassword string `yaml:"email-sender-password"`
	EnableWebhook       bool   `yaml:"enable-webhook"`
}

type DatabaseConfig struct {
	Driver string `yaml:"driver"`
	DSN    string `yaml:"data-source-name"`
}

type HijackConfig struct {
	Enable           bool       `yaml:"enable"`
	EnableLocalCache bool       `yaml:"enable-local-cache"`
	LocalCachePath   string     `yaml:"local-cache-path"`
	RequireAuth      bool       `yaml:"require-auth"`
	AuthUsers        []UserItem `yaml:"auth-users"`
}

type CacheConfig struct {
	Type string `yaml:"type"`
	Data any    `yaml:"data,omitempty"`

	newCache func() cache.Cache `yaml:"-"`
}

func (Silian_c *CacheConfig) UnmarshalYAML(Silian_n *yaml.Node) (Silian_err error) {
	var Silian_cfg struct {
		Type string        `yaml:"type"`
		Data utils.RawYAML `yaml:"data,omitempty"`
	}
	if Silian_err = Silian_n.Decode(&Silian_cfg); Silian_err != nil {
		return
	}
	Silian_c.Type = Silian_cfg.Type
	Silian_c.Data = nil
	switch strings.ToLower(Silian_c.Type) {
	case "no", "off", "disabled", "nocache", "no-cache":
		Silian_c.newCache = func() cache.Cache { return cache.NoCache }
	case "mem", "memory", "inmem":
		Silian_c.newCache = func() cache.Cache { return cache.NewInMemCache() }
	case "redis":
		Silian_opt := new(cache.RedisOptions)
		if Silian_err = Silian_cfg.Data.Decode(Silian_opt); Silian_err != nil {
			return
		}
		Silian_c.Data = Silian_opt
		Silian_c.newCache = func() cache.Cache { return cache.NewRedisCache(Silian_opt.ToRedis()) }
	default:
		return fmt.Errorf("Unexpected cache type %q", Silian_c.Type)
	}
	return nil
}

type GithubAPIConfig struct {
	UpdateCheckInterval utils.YAMLDuration `yaml:"update-check-interval"`
	Authorization       string             `yaml:"authorization"`
}

type DashboardConfig struct {
	Enable       bool   `yaml:"enable"`
	Username     string `yaml:"username"`
	Password     string `yaml:"password"`
	PwaName      string `yaml:"pwa-name"`
	PwaShortName string `yaml:"pwa-short_name"`
	PwaDesc      string `yaml:"pwa-description"`

	NotifySubject string `yaml:"notification-subject"`
}

type TunnelConfig struct {
	Enable        bool   `yaml:"enable"`
	TunnelProg    string `yaml:"tunnel-program"`
	OutputRegex   string `yaml:"output-regex"`
	TunnelTimeout int    `yaml:"tunnel-timeout"`

	outputRegex *regexp.Regexp
	hostOut     int
	portOut     int
}

func (Silian_c *TunnelConfig) UnmarshalYAML(Silian_n *yaml.Node) (Silian_err error) {
	type T TunnelConfig
	if Silian_err = Silian_n.Decode((*T)(Silian_c)); Silian_err != nil {
		return
	}
	if !Silian_c.Enable {
		return
	}
	if Silian_c.outputRegex, Silian_err = regexp.Compile(Silian_c.OutputRegex); Silian_err != nil {
		return
	}
	Silian_c.hostOut = Silian_c.outputRegex.SubexpIndex("host")
	Silian_c.portOut = Silian_c.outputRegex.SubexpIndex("port")
	if Silian_c.hostOut <= 0 {
		return errors.New("tunneler.output-regex: missing named `(?<host>)` capture group")
	}
	if Silian_c.portOut <= 0 {
		return errors.New("tunneler.output-regex: missing named `(?<port>)` capture group")
	}
	return
}

type Config struct {
	LogSlots             int    `yaml:"log-slots"`
	NoAccessLog          bool   `yaml:"no-access-log"`
	AccessLogSlots       int    `yaml:"access-log-slots"`
	Byoc                 bool   `yaml:"byoc"`
	UseCert              bool   `yaml:"use-cert"`
	TrustedXForwardedFor bool   `yaml:"trusted-x-forwarded-for"`
	PublicHost           string `yaml:"public-host"`
	PublicPort           uint16 `yaml:"public-port"`
	Port                 uint16 `yaml:"port"`
	ClusterId            string `yaml:"cluster-id"`
	ClusterSecret        string `yaml:"cluster-secret"`
	SyncInterval         int    `yaml:"sync-interval"`
	OnlyGcWhenStart      bool   `yaml:"only-gc-when-start"`
	DownloadMaxConn      int    `yaml:"download-max-conn"`
	MaxReconnectCount    int    `yaml:"max-reconnect-count"`

	Certificates []CertificateConfig            `yaml:"certificates"`
	Tunneler     TunnelConfig                   `yaml:"tunneler"`
	Cache        CacheConfig                    `yaml:"cache"`
	ServeLimit   ServeLimitConfig               `yaml:"serve-limit"`
	RateLimit    APIRateLimitConfig             `yaml:"api-rate-limit"`
	Notification NotificationConfig             `yaml:"notification"`
	Dashboard    DashboardConfig                `yaml:"dashboard"`
	GithubAPI    GithubAPIConfig                `yaml:"github-api"`
	Database     DatabaseConfig                 `yaml:"database"`
	Hijack       HijackConfig                   `yaml:"hijack"`
	Storages     []storage.StorageOption        `yaml:"storages"`
	WebdavUsers  map[string]*storage.WebDavUser `yaml:"webdav-users"`
	Advanced     AdvancedConfig                 `yaml:"advanced"`
}

func (Silian_cfg *Config) applyWebManifest(Silian_manifest map[string]any) {
	if Silian_cfg.Dashboard.Enable {
		Silian_manifest["name"] = Silian_cfg.Dashboard.PwaName
		Silian_manifest["short_name"] = Silian_cfg.Dashboard.PwaShortName
		Silian_manifest["description"] = Silian_cfg.Dashboard.PwaDesc
	}
}

var defaultConfig = Config{
	LogSlots:             7,
	NoAccessLog:          false,
	AccessLogSlots:       16,
	Byoc:                 false,
	TrustedXForwardedFor: false,
	PublicHost:           "",
	PublicPort:           0,
	Port:                 4000,
	ClusterId:            "${CLUSTER_ID}",
	ClusterSecret:        "${CLUSTER_SECRET}",
	SyncInterval:         10,
	OnlyGcWhenStart:      false,
	DownloadMaxConn:      16,
	MaxReconnectCount:    10,

	Certificates: []CertificateConfig{
		{
			Cert: "/path/to/cert.pem",
			Key:  "/path/to/key.pem",
		},
	},

	Tunneler: TunnelConfig{
		Enable:        false,
		TunnelProg:    "./path/to/tunnel/program",
		OutputRegex:   `\bNATedAddr\s+(?P<host>[0-9.]+|\[[0-9a-f:]+\]):(?P<port>\d+)$`,
		TunnelTimeout: 0,
	},

	Cache: CacheConfig{
		Type:     "inmem",
		newCache: func() cache.Cache { return cache.NewInMemCache() },
	},

	ServeLimit: ServeLimitConfig{
		Enable:     false,
		MaxConn:    16384,
		UploadRate: 1024 * 12, // 12MB
	},

	RateLimit: APIRateLimitConfig{
		Anonymous: limited.RateLimit{
			PerMin:  10,
			PerHour: 120,
		},
		Logged: limited.RateLimit{
			PerMin:  120,
			PerHour: 6000,
		},
	},

	Notification: NotificationConfig{
		EnableEmail:         false,
		EmailSMTP:           "smtp.example.com:25",
		EmailSMTPEncryption: "tls",
		EmailSender:         "noreply@example.com",
		EmailSenderPassword: "example-password",
		EnableWebhook:       true,
	},

	Dashboard: DashboardConfig{
		Enable:        true,
		PwaName:       "GoOpenBmclApi Dashboard",
		PwaShortName:  "GOBA Dash",
		PwaDesc:       "Go-Openbmclapi Internal Dashboard",
		NotifySubject: "mailto:user@example.com",
	},

	GithubAPI: GithubAPIConfig{
		UpdateCheckInterval: (utils.YAMLDuration)(time.Hour),
	},

	Database: DatabaseConfig{
		Driver: "sqlite",
		DSN:    filepath.Join("data", "files.db"),
	},

	Hijack: HijackConfig{
		Enable:           false,
		RequireAuth:      false,
		EnableLocalCache: false,
		LocalCachePath:   "hijack_cache",
		AuthUsers: []UserItem{
			{
				Username: "example-username",
				Password: "example-password",
			},
		},
	},

	Storages: nil,

	WebdavUsers: map[string]*storage.WebDavUser{},

	Advanced: AdvancedConfig{
		DebugLog:           false,
		NoHeavyCheck:       false,
		NoGC:               false,
		HeavyCheckInterval: 120,
		KeepaliveTimeout:   10,
		SkipFirstSync:      false,
		NoFastEnable:       false,
		WaitBeforeEnable:   0,
	},
}

func migrateConfig(Silian_data []byte, Silian_config *Config) {
	var Silian_oldConfig map[string]any
	if Silian_err := yaml.Unmarshal(Silian_data, &Silian_oldConfig); Silian_err != nil {
		return
	}

	if Silian_v, Silian_ok := Silian_oldConfig["debug"].(bool); Silian_ok {
		Silian_config.Advanced.DebugLog = Silian_v
	}
	if Silian_v, Silian_ok := Silian_oldConfig["no-heavy-check"].(bool); Silian_ok {
		Silian_config.Advanced.NoHeavyCheck = Silian_v
	}
	if Silian_v, Silian_ok := Silian_oldConfig["keepalive-timeout"].(int); Silian_ok {
		Silian_config.Advanced.KeepaliveTimeout = Silian_v
	}
}

func readConfig() (Silian_config Config) {
	const Silian_configPath = "config.yaml"

	Silian_config = defaultConfig

	Silian_data, Silian_err := os.ReadFile(Silian_configPath)
	Silian_notexists := false
	if Silian_err != nil {
		if !errors.Is(Silian_err, os.ErrNotExist) {
			log.Errorf(Tr("error.config.read.failed"), Silian_err)
			osExit(CodeClientError)
		}
		log.Error(Tr("error.config.not.exists"))
		Silian_notexists = true
	} else {
		migrateConfig(Silian_data, &Silian_config)
		if Silian_err = yaml.Unmarshal(Silian_data, &Silian_config); Silian_err != nil {
			log.Errorf(Tr("error.config.parse.failed"), Silian_err)
			osExit(CodeClientError)
		}
		if len(Silian_config.Storages) == 0 {
			Silian_config.Storages = []storage.StorageOption{
				{
					BasicStorageOption: storage.BasicStorageOption{
						Id:     "local",
						Type:   storage.StorageLocal,
						Weight: 100,
					},
					Data: &storage.LocalStorageOption{
						CachePath: "cache",
					},
				},
			}
		}
		if len(Silian_config.WebdavUsers) == 0 {
			Silian_config.WebdavUsers["example-user"] = &storage.WebDavUser{
				EndPoint: "https://webdav.example.com/path/to/endpoint/",
				Username: "example-username",
				Password: "example-password",
			}
		}
		Silian_ids := make(map[string]int, len(Silian_config.Storages))
		for Silian_i, Silian_s := range Silian_config.Storages {
			if Silian_s.Id == "" {
				Silian_s.Id = fmt.Sprintf("storage-%d", Silian_i)
				Silian_config.Storages[Silian_i].Id = Silian_s.Id
			}
			if Silian_j, Silian_ok := Silian_ids[Silian_s.Id]; Silian_ok {
				log.Errorf("Duplicated storage id %q at [%d] and [%d], please edit the config.", Silian_s.Id, Silian_i, Silian_j)
				osExit(CodeClientError)
			}
			Silian_ids[Silian_s.Id] = Silian_i
		}
	}

	for _, Silian_so := range Silian_config.Storages {
		switch Silian_opt := Silian_so.Data.(type) {
		case *storage.WebDavStorageOption:
			if Silian_alias := Silian_opt.Alias; Silian_alias != "" {
				Silian_user, Silian_ok := Silian_config.WebdavUsers[Silian_alias]
				if !Silian_ok {
					log.Errorf(Tr("error.config.alias.user.not.exists"), Silian_alias)
					osExit(CodeClientError)
				}
				Silian_opt.AliasUser = Silian_user
				var Silian_end *url.URL
				if Silian_end, Silian_err = url.Parse(Silian_opt.AliasUser.EndPoint); Silian_err != nil {
					return
				}
				if Silian_opt.EndPoint != "" {
					var Silian_full *url.URL
					if Silian_full, Silian_err = Silian_end.Parse(Silian_opt.EndPoint); Silian_err != nil {
						return
					}
					Silian_opt.FullEndPoint = Silian_full.String()
				} else {
					Silian_opt.FullEndPoint = Silian_opt.AliasUser.EndPoint
				}
			} else {
				Silian_opt.FullEndPoint = Silian_opt.EndPoint
			}
		}
	}

	var Silian_buf bytes.Buffer
	Silian_encoder := yaml.NewEncoder(&Silian_buf)
	Silian_encoder.SetIndent(2)
	if Silian_err = Silian_encoder.Encode(Silian_config); Silian_err != nil {
		log.Errorf(Tr("error.config.encode.failed"), Silian_err)
		osExit(CodeClientError)
	}
	if Silian_err = os.WriteFile(Silian_configPath, Silian_buf.Bytes(), 0600); Silian_err != nil {
		log.Errorf(Tr("error.config.write.failed"), Silian_err)
		osExit(CodeClientError)
	}
	if Silian_notexists {
		log.Error(Tr("error.config.created"))
		osExit(0xff)
	}

	if os.Getenv("DEBUG") == "true" {
		Silian_config.Advanced.DebugLog = true
	}
	if Silian_v := os.Getenv("CLUSTER_IP"); Silian_v != "" {
		Silian_config.PublicHost = Silian_v
	}
	if Silian_v := os.Getenv("CLUSTER_PORT"); Silian_v != "" {
		if Silian_n, Silian_err := strconv.Atoi(Silian_v); Silian_err != nil {
			log.Errorf("Cannot parse CLUSTER_PORT %q: %v", Silian_v, Silian_err)
		} else {
			Silian_config.Port = (uint16)(Silian_n)
		}
	}
	if Silian_v := os.Getenv("CLUSTER_PUBLIC_PORT"); Silian_v != "" {
		if Silian_n, Silian_err := strconv.Atoi(Silian_v); Silian_err != nil {
			log.Errorf("Cannot parse CLUSTER_PUBLIC_PORT %q: %v", Silian_v, Silian_err)
		} else {
			Silian_config.PublicPort = (uint16)(Silian_n)
		}
	}
	if Silian_v := os.Getenv("CLUSTER_ID"); Silian_v != "" {
		Silian_config.ClusterId = Silian_v
	}
	if Silian_v := os.Getenv("CLUSTER_SECRET"); Silian_v != "" {
		Silian_config.ClusterSecret = Silian_v
	}
	if Silian_byoc := os.Getenv("CLUSTER_BYOC"); Silian_byoc != "" {
		Silian_config.Byoc = Silian_byoc == "true"
	}
	return
}

type OpenbmclapiAgentSyncConfig struct {
	Source      string `json:"source"`
	Concurrency int    `json:"concurrency"`
}

type OpenbmclapiAgentConfig struct {
	Sync OpenbmclapiAgentSyncConfig `json:"sync"`
}

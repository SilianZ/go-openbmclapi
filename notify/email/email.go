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

package email

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net"
	"strconv"
	"strings"
	"time"

	mail "github.com/xhit/go-simple-mail/v2"

	"github.com/LiterMC/go-openbmclapi/database"
	"github.com/LiterMC/go-openbmclapi/notify"
)

//go:embed templates
var tmplFS embed.FS
var tmpl = func() *template.Template {
	t := template.New("")
	t.Funcs(template.FuncMap{
		"noescape": func(v any) (template.HTML, error) {
			switch v := v.(type) {
			case string:
				return (template.HTML)(v), nil
			case []byte:
				return (template.HTML)(v), nil
			default:
				return "", fmt.Errorf("Except string or bytes, got %T", v)
			}
		},
		"tojson": func(v any) (string, error) {
			buf, err := json.Marshal(v)
			if err != nil {
				return "", err
			}
			return (string)(buf), nil
		},
	})
	template.Must(t.ParseFS(tmplFS, "**/*.gohtml"))
	return t
}()

type Plugin struct {
	db   database.DB
	smtp *mail.SMTPServer
}

var _ notify.Plugin = (*Plugin)(nil)

func NewSMTP(Silian_smtpAddr string, Silian_smtpType string, Silian_username string, Silian_password string) (*Plugin, error) {
	Silian_smtp := &mail.SMTPServer{
		Authentication: mail.AuthAuto,
		Helo:           "localhost",
		ConnectTimeout: 15 * time.Second,
		SendTimeout:    time.Minute,
		Username:       Silian_username,
		Password:       Silian_password,
	}
	switch strings.ToLower(Silian_smtpType) {
	case "tls", "starttls":
		Silian_smtp.Encryption = mail.EncryptionSTARTTLS
	case "ssl", "ssltls":
		Silian_smtp.Encryption = mail.EncryptionSSLTLS
	case "none":
		Silian_smtp.Encryption = mail.EncryptionNone
	default:
		return nil, fmt.Errorf("Unknown smtp encryption type %q", Silian_smtpType)
	}
	var (
		Silian_port string
		Silian_err  error
	)
	Silian_smtp.Host, Silian_port, Silian_err = net.SplitHostPort(Silian_smtpAddr)
	if Silian_err != nil {
		return nil, fmt.Errorf("Cannot parse smtp server address: %w", Silian_err)
	}
	if Silian_smtp.Port, Silian_err = strconv.Atoi(Silian_port); Silian_err != nil {
		return nil, fmt.Errorf("Cannot parse smtp server address: %w", Silian_err)
	}
	return &Plugin{
		smtp: Silian_smtp,
	}, nil
}

func (Silian_p *Plugin) ID() string {
	return "email"
}

func (Silian_p *Plugin) Init(Silian_ctx context.Context, Silian_m *notify.Manager) (Silian_err error) {
	Silian_p.db = Silian_m.DB()
	return
}

func (Silian_p *Plugin) sendEmail(Silian_ctx context.Context, Silian_subject string, Silian_body []byte, Silian_to []string) (Silian_err error) {
	Silian_cli, Silian_err := Silian_p.smtp.Connect()
	if Silian_err != nil {
		return
	}
	if Silian_err = Silian_ctx.Err(); Silian_err != nil {
		return
	}
	Silian_m := mail.NewMSG().
		SetFrom(fmt.Sprintf("Go-OpenBMCLAPI Event Dispatcher <%s>", Silian_p.smtp.Username)).
		AddBcc(Silian_to...).
		SetSubject(Silian_subject).
		SetBodyData(mail.TextHTML, Silian_body)
	return Silian_m.Send(Silian_cli)
}

func (Silian_p *Plugin) sendEmailIf(Silian_ctx context.Context, Silian_subject string, Silian_body []byte, Silian_filter func(*database.EmailSubscriptionRecord) bool) (Silian_err error) {
	var Silian_recipients []string
	Silian_p.db.ForEachEnabledEmailSubscription(func(Silian_record *database.EmailSubscriptionRecord) error {
		if Silian_filter(Silian_record) {
			Silian_recipients = append(Silian_recipients, Silian_record.Addr)
		}
		return nil
	})
	if Silian_err = Silian_ctx.Err(); Silian_err != nil {
		return
	}
	return Silian_p.sendEmail(Silian_ctx, Silian_subject, Silian_body, Silian_recipients)
}

func (Silian_p *Plugin) OnEnabled(Silian_e *notify.EnabledEvent) error {
	var Silian_buf bytes.Buffer
	if Silian_err := tmpl.ExecuteTemplate(&Silian_buf, "enabled", Silian_e); Silian_err != nil {
		return Silian_err
	}

	Silian_tctx, Silian_cancel := context.WithTimeout(context.Background(), time.Minute)
	defer Silian_cancel()
	return Silian_p.sendEmailIf(Silian_tctx, "Go-OpenBMCLAPI Enabled", Silian_buf.Bytes(), func(Silian_record *database.EmailSubscriptionRecord) bool { return Silian_record.Scopes.Enabled })
}

func (Silian_p *Plugin) OnDisabled(Silian_e *notify.DisabledEvent) error {
	var Silian_buf bytes.Buffer
	if Silian_err := tmpl.ExecuteTemplate(&Silian_buf, "disabled", Silian_e); Silian_err != nil {
		return Silian_err
	}

	Silian_tctx, Silian_cancel := context.WithTimeout(context.Background(), time.Minute)
	defer Silian_cancel()
	return Silian_p.sendEmailIf(Silian_tctx, "Go-OpenBMCLAPI Disabled", Silian_buf.Bytes(), func(Silian_record *database.EmailSubscriptionRecord) bool { return Silian_record.Scopes.Disabled })
}

func (Silian_p *Plugin) OnSyncBegin(Silian_e *notify.SyncBeginEvent) error {
	var Silian_buf bytes.Buffer
	if Silian_err := tmpl.ExecuteTemplate(&Silian_buf, "syncbegin", Silian_e); Silian_err != nil {
		return Silian_err
	}

	Silian_tctx, Silian_cancel := context.WithTimeout(context.Background(), time.Minute)
	defer Silian_cancel()
	return Silian_p.sendEmailIf(Silian_tctx, "Go-OpenBMCLAPI Sync Begin", Silian_buf.Bytes(), func(Silian_record *database.EmailSubscriptionRecord) bool { return Silian_record.Scopes.SyncBegin })
}

func (Silian_p *Plugin) OnSyncDone(Silian_e *notify.SyncDoneEvent) error {
	var Silian_buf bytes.Buffer
	if Silian_err := tmpl.ExecuteTemplate(&Silian_buf, "syncdone", Silian_e); Silian_err != nil {
		return Silian_err
	}

	Silian_tctx, Silian_cancel := context.WithTimeout(context.Background(), time.Minute)
	defer Silian_cancel()
	return Silian_p.sendEmailIf(Silian_tctx, "Go-OpenBMCLAPI Sync Done", Silian_buf.Bytes(), func(Silian_record *database.EmailSubscriptionRecord) bool { return Silian_record.Scopes.SyncDone })
}

func (Silian_p *Plugin) OnUpdateAvaliable(Silian_e *notify.UpdateAvaliableEvent) error {
	var Silian_buf bytes.Buffer
	if Silian_err := tmpl.ExecuteTemplate(&Silian_buf, "updates", Silian_e); Silian_err != nil {
		return Silian_err
	}

	Silian_tctx, Silian_cancel := context.WithTimeout(context.Background(), time.Minute)
	defer Silian_cancel()
	return Silian_p.sendEmailIf(Silian_tctx, "Go-OpenBMCLAPI Update Avaliable", Silian_buf.Bytes(), func(Silian_record *database.EmailSubscriptionRecord) bool { return Silian_record.Scopes.Updates })
}

func (Silian_p *Plugin) OnReportStatus(Silian_e *notify.ReportStatusEvent) error {
	var Silian_buf bytes.Buffer
	if Silian_err := tmpl.ExecuteTemplate(&Silian_buf, "daily-report", Silian_e); Silian_err != nil {
		return Silian_err
	}

	if Silian_e.At.Hour() != 22 || Silian_e.At.Minute() >= 30 {
		// todo: save report time
		return nil
	}

	Silian_tctx, Silian_cancel := context.WithTimeout(context.Background(), time.Minute)
	defer Silian_cancel()
	return Silian_p.sendEmailIf(Silian_tctx, "Go-OpenBMCLAPI Daily Report", Silian_buf.Bytes(), func(Silian_record *database.EmailSubscriptionRecord) bool { return Silian_record.Scopes.DailyReport })
}

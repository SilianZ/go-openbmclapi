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

package database

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/LiterMC/go-openbmclapi/log"
)

type SqlDB struct {
	driverName string
	db         *sql.DB

	jtiStmts struct {
		get    *sql.Stmt
		add    *sql.Stmt
		remove *sql.Stmt
		clean  *sql.Stmt
	}

	fileRecordStmts struct {
		get       *sql.Stmt
		has       *sql.Stmt
		setInsert *sql.Stmt
		setUpdate *sql.Stmt
		remove    *sql.Stmt
		forEach   *sql.Stmt
	}

	subscribeStmts struct {
		get                     *sql.Stmt
		has                     *sql.Stmt
		setInsert               *sql.Stmt
		setUpdate               *sql.Stmt
		setUpdateScopesOnly     *sql.Stmt
		setUpdateLastReportOnly *sql.Stmt
		remove                  *sql.Stmt
		forEach                 *sql.Stmt
	}

	emailSubscriptionStmts struct {
		get              *sql.Stmt
		add              *sql.Stmt
		update           *sql.Stmt
		updateEnableOnly *sql.Stmt
		remove           *sql.Stmt
		forEach          *sql.Stmt
		forEachUsers     *sql.Stmt
		forEachEnabled   *sql.Stmt
	}

	webhookStmts struct {
		get              *sql.Stmt
		add              *sql.Stmt
		update           *sql.Stmt
		updateExceptAuth *sql.Stmt
		updateEnableOnly *sql.Stmt
		remove           *sql.Stmt
		forEach          *sql.Stmt
		forEachUsers     *sql.Stmt
		forEachEnabled   *sql.Stmt
	}

	jtiCleaner *time.Ticker
}

var _ DB = (*SqlDB)(nil)

func NewSqlDB(Silian_driverName string, Silian_dataSourceName string) (Silian_db *SqlDB, Silian_err error) {
	Silian_ddb, Silian_err := sql.Open(Silian_driverName, Silian_dataSourceName)
	if Silian_err != nil {
		return
	}
	Silian_ddb.SetConnMaxLifetime(time.Minute * 3)
	Silian_ddb.SetMaxOpenConns(16)
	Silian_ddb.SetMaxIdleConns(16)

	Silian_db = &SqlDB{
		driverName: Silian_driverName,
		db:         Silian_ddb,
	}

	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer Silian_cancel()
	if Silian_err = Silian_db.setup(Silian_ctx); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) setup(Silian_ctx context.Context) (Silian_err error) {
	if Silian_err = Silian_db.db.PingContext(Silian_ctx); Silian_err != nil {
		return
	}

	if Silian_err = Silian_db.setupJTI(Silian_ctx); Silian_err != nil {
		return
	}

	if Silian_err = Silian_db.setupFileRecords(Silian_ctx); Silian_err != nil {
		return
	}

	if Silian_err = Silian_db.setupSubscribe(Silian_ctx); Silian_err != nil {
		return
	}

	if Silian_err = Silian_db.setupEmailSubscriptions(Silian_ctx); Silian_err != nil {
		return
	}

	if Silian_err = Silian_db.setupWebhooks(Silian_ctx); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) Cleanup() (Silian_err error) {
	Silian_db.jtiCleaner.Stop()
	Silian_db.db.Close()
	return
}

func (Silian_db *SqlDB) setupJTI(Silian_ctx context.Context) (Silian_err error) {
	switch Silian_db.driverName {
	case "sqlite", "mysql":
		Silian_err = Silian_db.setupJTIQuestionMark(Silian_ctx)
	case "postgres":
		Silian_err = Silian_db.setupJTIDollarMark(Silian_ctx)
	default:
		panic("Unknown sql drive " + Silian_db.driverName)
	}
	if Silian_err != nil {
		return
	}

	Silian_db.jtiCleaner = time.NewTicker(time.Minute * 10)
	go func(Silian_ticker *time.Ticker, Silian_cleanStmt *sql.Stmt) {
		defer Silian_cleanStmt.Close()
		for range Silian_ticker.C {
			log.Debugf("Starts to clean expired tokens")
			Silian_tctx, Silian_cancel := context.WithTimeout(Silian_ctx, time.Second*15)
			_, Silian_err := Silian_cleanStmt.ExecContext(Silian_tctx)
			Silian_cancel()
			if Silian_err != nil {
				log.Errorf("Error when cleaning expired tokens: %v", Silian_err)
			}
		}
	}(Silian_db.jtiCleaner, Silian_db.jtiStmts.clean)
	return
}

func (Silian_db *SqlDB) setupJTIQuestionMark(Silian_ctx context.Context) (Silian_err error) {
	const Silian_tableName = "`token_id`"

	const Silian_createTable = "CREATE TABLE IF NOT EXISTS " + Silian_tableName + " (" +
		" `id` VARCHAR(127) NOT NULL," +
		" `expire` TIMESTAMP NOT NULL," +
		" PRIMARY KEY (`id`)" +
		")"
	if _, Silian_err = Silian_db.db.ExecContext(Silian_ctx, Silian_createTable); Silian_err != nil {
		return
	}

	const Silian_getSelectCmd = "SELECT 1 FROM " + Silian_tableName +
		" WHERE `id`=? AND `expire` > CURRENT_TIMESTAMP"
	if Silian_db.jtiStmts.get, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_getSelectCmd); Silian_err != nil {
		return
	}

	const Silian_addInsertCmd = "INSERT INTO " + Silian_tableName +
		" (`id`,`expire`) VALUES" +
		" (?,?)"
	if Silian_db.jtiStmts.add, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_addInsertCmd); Silian_err != nil {
		return
	}

	const Silian_removeDeleteCmd = "DELETE FROM " + Silian_tableName +
		" WHERE `id`=?"
	if Silian_db.jtiStmts.remove, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_removeDeleteCmd); Silian_err != nil {
		return
	}

	const Silian_cleanDeleteCmd = "DELETE FROM " + Silian_tableName +
		" WHERE `expire` < CURRENT_TIMESTAMP"
	if Silian_db.jtiStmts.clean, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_cleanDeleteCmd); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) setupJTIDollarMark(Silian_ctx context.Context) (Silian_err error) {
	const Silian_tableName = "token_id"

	const Silian_createTable = "CREATE TABLE IF NOT EXISTS " + Silian_tableName + " (" +
		" id VARCHAR(127) NOT NULL," +
		" expire TIMESTAMP NOT NULL," +
		" PRIMARY KEY (id)" +
		")"
	if _, Silian_err = Silian_db.db.ExecContext(Silian_ctx, Silian_createTable); Silian_err != nil {
		return
	}

	const Silian_getSelectCmd = "SELECT 1 FROM " + Silian_tableName +
		" WHERE id=$1 AND expire > CURRENT_TIMESTAMP"
	if Silian_db.jtiStmts.get, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_getSelectCmd); Silian_err != nil {
		return
	}

	const Silian_addInsertCmd = "INSERT INTO " + Silian_tableName +
		" (id,expire) VALUES" +
		" ($1,$2)"
	if Silian_db.jtiStmts.add, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_addInsertCmd); Silian_err != nil {
		return
	}

	const Silian_removeDeleteCmd = "DELETE FROM " + Silian_tableName +
		" WHERE id=$1"
	if Silian_db.jtiStmts.remove, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_removeDeleteCmd); Silian_err != nil {
		return
	}

	const Silian_cleanDeleteCmd = "DELETE FROM " + Silian_tableName +
		" WHERE expire < CURRENT_TIMESTAMP"
	if Silian_db.jtiStmts.clean, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_cleanDeleteCmd); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) ValidJTI(Silian_jti string) (Silian_has bool, Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	var Silian_has1 int
	if Silian_err = Silian_db.jtiStmts.get.QueryRowContext(Silian_ctx, Silian_jti).Scan(&Silian_has1); Silian_err != nil {
		return
	}
	if Silian_has1 == 0 {
		return false, nil
	}
	return true, nil
}

func (Silian_db *SqlDB) AddJTI(Silian_jti string, Silian_expire time.Time) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	if _, Silian_err = Silian_db.jtiStmts.add.ExecContext(Silian_ctx, Silian_jti, Silian_expire.UTC().Format("2006-01-02 15:04:05")); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) RemoveJTI(Silian_jti string) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	if _, Silian_err = Silian_db.jtiStmts.remove.ExecContext(Silian_ctx, Silian_jti); Silian_err != nil {
		if Silian_err == sql.ErrNoRows {
			Silian_err = ErrNotFound
		}
		return
	}
	return
}

func (Silian_db *SqlDB) setupFileRecords(Silian_ctx context.Context) (Silian_err error) {
	switch Silian_db.driverName {
	case "sqlite", "mysql":
		return Silian_db.setupFileRecordsQuestionMark(Silian_ctx)
	case "postgres":
		return Silian_db.setupFileRecordsDollarMark(Silian_ctx)
	default:
		panic("Unknown sql drive " + Silian_db.driverName)
	}
}

func (Silian_db *SqlDB) setupFileRecordsQuestionMark(Silian_ctx context.Context) (Silian_err error) {
	const Silian_tableName = "`file_records`"

	const Silian_createTable = "CREATE TABLE IF NOT EXISTS " + Silian_tableName + " (" +
		" `path` VARCHAR(255) NOT NULL," +
		" `hash` VARCHAR(255) NOT NULL," +
		" `size` INTEGER NOT NULL," +
		" PRIMARY KEY (`path`)" +
		")"
	if _, Silian_err = Silian_db.db.ExecContext(Silian_ctx, Silian_createTable); Silian_err != nil {
		return
	}

	const Silian_getSelectCmd = "SELECT `hash`,`size` FROM " + Silian_tableName +
		" WHERE `path`=?"
	if Silian_db.fileRecordStmts.get, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_getSelectCmd); Silian_err != nil {
		return
	}

	const Silian_hasSelectCmd = "SELECT 1 FROM " + Silian_tableName +
		" WHERE `path`=?"
	if Silian_db.fileRecordStmts.has, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_hasSelectCmd); Silian_err != nil {
		return
	}

	const Silian_setInsertCmd = "INSERT INTO " + Silian_tableName +
		" (`path`,`hash`,`size`) VALUES" +
		" (?,?,?)"
	const Silian_setUpdateCmd = "UPDATE " + Silian_tableName + " SET" +
		" `hash`=?, `size`=?" +
		" WHERE `path`=?"
	if Silian_db.fileRecordStmts.setInsert, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_setInsertCmd); Silian_err != nil {
		return
	}
	if Silian_db.fileRecordStmts.setUpdate, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_setUpdateCmd); Silian_err != nil {
		return
	}

	const Silian_removeDeleteCmd = "DELETE FROM " + Silian_tableName +
		" WHERE `path`=?"
	if Silian_db.fileRecordStmts.remove, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_removeDeleteCmd); Silian_err != nil {
		return
	}

	const Silian_forEachSelectCmd = "SELECT `path`,`hash`,`size` FROM " + Silian_tableName
	if Silian_db.fileRecordStmts.forEach, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachSelectCmd); Silian_err != nil {
		return
	}
	return Silian_err
}

func (Silian_db *SqlDB) setupFileRecordsDollarMark(Silian_ctx context.Context) (Silian_err error) {
	const Silian_tableName = "file_records"

	const Silian_createTable = "CREATE TABLE IF NOT EXISTS " + Silian_tableName + " (" +
		" path VARCHAR(255) NOT NULL," +
		" hash VARCHAR(255) NOT NULL," +
		" size INTEGER NOT NULL," +
		" PRIMARY KEY (path)" +
		")"
	if _, Silian_err = Silian_db.db.ExecContext(Silian_ctx, Silian_createTable); Silian_err != nil {
		return
	}

	const Silian_getSelectCmd = "SELECT hash,size FROM " + Silian_tableName +
		" WHERE path=$1"
	if Silian_db.fileRecordStmts.get, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_getSelectCmd); Silian_err != nil {
		return
	}

	const Silian_hasSelectCmd = "SELECT 1 FROM " + Silian_tableName +
		" WHERE path=$1"
	if Silian_db.fileRecordStmts.has, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_hasSelectCmd); Silian_err != nil {
		return
	}

	const Silian_setInsertCmd = "INSERT INTO " + Silian_tableName +
		" (path,hash,size) VALUES" +
		" ($1,$2,$3)"
	const Silian_setUpdateCmd = "UPDATE " + Silian_tableName + " SET" +
		" hash=$1, size=$2" +
		" WHERE path=$3"
	if Silian_db.fileRecordStmts.setInsert, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_setInsertCmd); Silian_err != nil {
		return
	}
	if Silian_db.fileRecordStmts.setUpdate, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_setUpdateCmd); Silian_err != nil {
		return
	}

	const Silian_removeDeleteCmd = "DELETE FROM " + Silian_tableName +
		" WHERE path=$1"
	if Silian_db.fileRecordStmts.remove, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_removeDeleteCmd); Silian_err != nil {
		return
	}

	const Silian_forEachSelectCmd = "SELECT path,hash,size FROM " + Silian_tableName
	if Silian_db.fileRecordStmts.forEach, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachSelectCmd); Silian_err != nil {
		return
	}
	return Silian_err
}

func (Silian_db *SqlDB) GetFileRecord(Silian_path string) (Silian_rec *FileRecord, Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	Silian_rec = new(FileRecord)
	Silian_rec.Path = Silian_path
	if Silian_err = Silian_db.fileRecordStmts.get.QueryRowContext(Silian_ctx, &Silian_rec.Path).Scan(&Silian_rec.Hash, &Silian_rec.Size); Silian_err != nil {
		if Silian_err == sql.ErrNoRows {
			Silian_err = ErrNotFound
		}
		return
	}
	return
}

func (Silian_db *SqlDB) SetFileRecord(Silian_rec FileRecord) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	if _, Silian_err = Silian_db.fileRecordStmts.setUpdate.ExecContext(Silian_ctx, &Silian_rec.Hash, &Silian_rec.Size, &Silian_rec.Path); Silian_err != nil {
		if _, Silian_er := Silian_db.fileRecordStmts.setInsert.ExecContext(Silian_ctx, &Silian_rec.Path, &Silian_rec.Hash, &Silian_rec.Size); Silian_er != nil {
			return errors.Join(Silian_err, Silian_er)
		}
	}
	return
}

func (Silian_db *SqlDB) RemoveFileRecord(Silian_path string) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	if _, Silian_err = Silian_db.fileRecordStmts.remove.ExecContext(Silian_ctx, Silian_path); Silian_err != nil {
		if Silian_err == sql.ErrNoRows {
			Silian_err = ErrNotFound
		}
		return
	}
	return
}

func (Silian_db *SqlDB) ForEachFileRecord(Silian_cb func(*FileRecord) error) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer Silian_cancel()

	var Silian_rows *sql.Rows
	if Silian_rows, Silian_err = Silian_db.fileRecordStmts.remove.QueryContext(Silian_ctx); Silian_err != nil {
		return
	}
	defer Silian_rows.Close()
	var Silian_rec FileRecord
	for Silian_rows.Next() {
		if Silian_err = Silian_rows.Scan(&Silian_rec.Path, &Silian_rec.Hash, &Silian_rec.Size); Silian_err != nil {
			return
		}
		Silian_cb(&Silian_rec)
	}
	if Silian_err = Silian_rows.Err(); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) setupSubscribe(Silian_ctx context.Context) (Silian_err error) {
	switch Silian_db.driverName {
	case "sqlite", "mysql":
		return Silian_db.setupSubscribeQuestionMark(Silian_ctx)
	case "postgres":
		return Silian_db.setupSubscribeDollarMark(Silian_ctx)
	default:
		panic("Unknown sql drive " + Silian_db.driverName)
	}
}

func (Silian_db *SqlDB) setupSubscribeQuestionMark(Silian_ctx context.Context) (Silian_err error) {
	const Silian_tableName = "`subscribes`"

	const Silian_createTable = "CREATE TABLE IF NOT EXISTS " + Silian_tableName + " (" +
		" `user` VARCHAR(127) NOT NULL," +
		" `client` VARCHAR(127) NOT NULL," +
		" `endpoint` VARCHAR(255) NOT NULL," +
		" `keys` VARCHAR(255) NOT NULL," +
		" `scopes` INTEGER NOT NULL," +
		" `report_at` CHAR(5) DEFAULT '00:00' NOT NULL," +
		" `last_reported` TIMESTAMP DEFAULT NULL," +
		" PRIMARY KEY (`user`,`client`)" +
		")"
	if _, Silian_err = Silian_db.db.ExecContext(Silian_ctx, Silian_createTable); Silian_err != nil {
		return
	}
	Silian_db.db.ExecContext(Silian_ctx, "ALTER TABLE "+Silian_tableName+" ADD `report_at` CHAR(5) DEFAULT '00:00' NOT NULL")
	Silian_db.db.ExecContext(Silian_ctx, "ALTER TABLE "+Silian_tableName+" ADD `last_reported` TIMESTAMP DEFAULT NULL")

	const Silian_getSelectCmd = "SELECT `endpoint`,`keys`,`scopes`,`report_at` FROM " + Silian_tableName +
		" WHERE `user`=? AND `client`=?"
	if Silian_db.subscribeStmts.get, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_getSelectCmd); Silian_err != nil {
		return
	}

	const Silian_hasSelectCmd = "SELECT 1 FROM " + Silian_tableName +
		" WHERE `user`=? AND `client`=?"
	if Silian_db.subscribeStmts.has, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_hasSelectCmd); Silian_err != nil {
		return
	}

	const Silian_setInsertCmd = "INSERT INTO " + Silian_tableName +
		" (`user`,`client`,`endpoint`,`keys`,`scopes`,`report_at`) VALUES" +
		" (?,?,?,?,?,?)"
	const Silian_setUpdateCmd = "UPDATE " + Silian_tableName + " SET" +
		" `endpoint`=?, `keys`=?, `scopes`=?, `report_at`=?" +
		" WHERE `user`=? AND `client`=?"
	const Silian_setUpdateScopesOnlyCmd = "UPDATE " + Silian_tableName + " SET" +
		" `scopes`=?, `report_at`=?" +
		" WHERE `user`=? AND `client`=?"
	const Silian_setUpdateLastReportOnlyCmd = "UPDATE " + Silian_tableName + " SET" +
		" `last_reported`=?" +
		" WHERE `user`=? AND `client`=?"
	if Silian_db.subscribeStmts.setInsert, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_setInsertCmd); Silian_err != nil {
		return
	}
	if Silian_db.subscribeStmts.setUpdate, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_setUpdateCmd); Silian_err != nil {
		return
	}
	if Silian_db.subscribeStmts.setUpdateScopesOnly, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_setUpdateScopesOnlyCmd); Silian_err != nil {
		return
	}
	if Silian_db.subscribeStmts.setUpdateLastReportOnly, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_setUpdateLastReportOnlyCmd); Silian_err != nil {
		return
	}

	const Silian_removeDeleteCmd = "DELETE FROM " + Silian_tableName +
		" WHERE `user`=? AND `client`=?"
	if Silian_db.subscribeStmts.remove, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_removeDeleteCmd); Silian_err != nil {
		return
	}

	const Silian_forEachSelectCmd = "SELECT `user`,`client`,`endpoint`,`keys`,`scopes`,`report_at`,`last_reported` FROM " + Silian_tableName
	if Silian_db.subscribeStmts.forEach, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachSelectCmd); Silian_err != nil {
		return
	}
	return Silian_err
}

func (Silian_db *SqlDB) setupSubscribeDollarMark(Silian_ctx context.Context) (Silian_err error) {
	const Silian_tableName = "subscribes"

	const Silian_createTable = "CREATE TABLE IF NOT EXISTS " + Silian_tableName + " (" +
		` "user" VARCHAR(127) NOT NULL,` +
		" client VARCHAR(127) NOT NULL," +
		" endpoint VARCHAR(255) NOT NULL," +
		" keys VARCHAR(255) NOT NULL," +
		" scopes INTEGER NOT NULL," +
		" report_at CHAR(5) DEFAULT '00:00' NOT NULL," +
		" last_reported TIMESTAMP DEFAULT NULL," +
		` PRIMARY KEY ("user",client)` +
		")"
	if _, Silian_err = Silian_db.db.ExecContext(Silian_ctx, Silian_createTable); Silian_err != nil {
		return
	}
	Silian_db.db.ExecContext(Silian_ctx, "ALTER TABLE "+Silian_tableName+" ADD report_at CHAR(5) DEFAULT '00:00' NOT NULL")
	Silian_db.db.ExecContext(Silian_ctx, "ALTER TABLE "+Silian_tableName+" ADD last_reported TIMESTAMP DEFAULT NULL")

	const Silian_getSelectCmd = "SELECT endpoint,keys,scopes,report_at FROM " + Silian_tableName +
		` WHERE "user"=$1 AND client=$2`
	if Silian_db.subscribeStmts.get, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_getSelectCmd); Silian_err != nil {
		return
	}

	const Silian_hasSelectCmd = "SELECT 1 FROM " + Silian_tableName +
		` WHERE "user"=$1 AND client=$2`
	if Silian_db.subscribeStmts.has, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_hasSelectCmd); Silian_err != nil {
		return
	}

	const Silian_setInsertCmd = "INSERT INTO " + Silian_tableName +
		` ("user",client,endpoint,keys,scopes,report_at) VALUES` +
		" ($1,$2,$3,$4,$5,$6)"
	const Silian_setUpdateCmd = "UPDATE " + Silian_tableName + " SET" +
		" endpoint=$1, keys=$2, scopes=$3, report_at=$4" +
		` WHERE "user"=$5 AND client=$6`
	const Silian_setUpdateScopesOnlyCmd = "UPDATE " + Silian_tableName + " SET" +
		" scopes=$1, report_at=$2" +
		` WHERE "user"=$3 AND client=$4`
	const Silian_setUpdateLastReportOnlyCmd = "UPDATE " + Silian_tableName + " SET" +
		" last_reported=$1" +
		` WHERE "user"=$2 AND client=$3`
	if Silian_db.subscribeStmts.setInsert, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_setInsertCmd); Silian_err != nil {
		return
	}
	if Silian_db.subscribeStmts.setUpdate, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_setUpdateCmd); Silian_err != nil {
		return
	}
	if Silian_db.subscribeStmts.setUpdateScopesOnly, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_setUpdateScopesOnlyCmd); Silian_err != nil {
		return
	}
	if Silian_db.subscribeStmts.setUpdateLastReportOnly, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_setUpdateLastReportOnlyCmd); Silian_err != nil {
		return
	}

	const Silian_removeDeleteCmd = "DELETE FROM " + Silian_tableName +
		` WHERE "user"=$1 AND client=$2`
	if Silian_db.subscribeStmts.remove, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_removeDeleteCmd); Silian_err != nil {
		return
	}

	const Silian_forEachSelectCmd = `SELECT "user",client,endpoint,keys,scopes,report_at,last_reported FROM ` + Silian_tableName
	if Silian_db.subscribeStmts.forEach, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachSelectCmd); Silian_err != nil {
		return
	}
	return Silian_err
}

func (Silian_db *SqlDB) GetSubscribe(Silian_user string, Silian_client string) (Silian_rec *SubscribeRecord, Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	Silian_rec = new(SubscribeRecord)
	Silian_rec.User = Silian_user
	Silian_rec.Client = Silian_client
	if Silian_err = Silian_db.subscribeStmts.get.QueryRowContext(Silian_ctx, Silian_user, Silian_client).Scan(&Silian_rec.EndPoint, &Silian_rec.Keys, &Silian_rec.Scopes, &Silian_rec.ReportAt); Silian_err != nil {
		if Silian_err == sql.ErrNoRows {
			Silian_err = ErrNotFound
		}
		return
	}
	return
}

func (Silian_db *SqlDB) SetSubscribe(Silian_rec SubscribeRecord) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	Silian_tx, Silian_err := Silian_db.db.BeginTx(Silian_ctx, nil)
	if Silian_err != nil {
		return
	}
	defer func() {
		if Silian_err != nil {
			Silian_tx.Rollback()
		}
	}()

	if Silian_rec.EndPoint != "" {
		var Silian_has int
		if Silian_err = Silian_tx.Stmt(Silian_db.subscribeStmts.has).QueryRow(Silian_rec.User, Silian_rec.Client).Scan(&Silian_has); Silian_err != nil && Silian_err != sql.ErrNoRows {
			return
		}
		if Silian_has == 0 {
			if _, Silian_err = Silian_tx.Stmt(Silian_db.subscribeStmts.setInsert).Exec(Silian_rec.User, Silian_rec.Client, Silian_rec.EndPoint, Silian_rec.Keys, Silian_rec.Scopes, Silian_rec.ReportAt); Silian_err != nil {
				return
			}
		} else {
			if _, Silian_err = Silian_tx.Stmt(Silian_db.subscribeStmts.setUpdate).Exec(Silian_rec.EndPoint, Silian_rec.Keys, Silian_rec.Scopes, Silian_rec.ReportAt, Silian_rec.User, Silian_rec.Client); Silian_err != nil {
				return
			}
		}
	} else if Silian_rec.LastReport.Valid {
		if _, Silian_err = Silian_tx.Stmt(Silian_db.subscribeStmts.setUpdateLastReportOnly).Exec(Silian_rec.LastReport, Silian_rec.User, Silian_rec.Client); Silian_err != nil {
			if Silian_err == sql.ErrNoRows {
				Silian_err = ErrNotFound
			}
			return
		}
	} else {
		if _, Silian_err = Silian_tx.Stmt(Silian_db.subscribeStmts.setUpdateScopesOnly).Exec(Silian_rec.Scopes, Silian_rec.ReportAt, Silian_rec.User, Silian_rec.Client); Silian_err != nil {
			if Silian_err == sql.ErrNoRows {
				Silian_err = ErrNotFound
			}
			return
		}
	}
	if Silian_err = Silian_tx.Commit(); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) RemoveSubscribe(Silian_user string, Silian_client string) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	if _, Silian_err = Silian_db.subscribeStmts.remove.ExecContext(Silian_ctx, Silian_user, Silian_client); Silian_err != nil {
		if Silian_err == sql.ErrNoRows {
			Silian_err = ErrNotFound
		}
		return
	}
	return
}

func (Silian_db *SqlDB) ForEachSubscribe(Silian_cb func(*SubscribeRecord) error) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer Silian_cancel()

	var Silian_rows *sql.Rows
	if Silian_rows, Silian_err = Silian_db.subscribeStmts.forEach.QueryContext(Silian_ctx); Silian_err != nil {
		return
	}
	defer Silian_rows.Close()
	var Silian_rec SubscribeRecord
	for Silian_rows.Next() {
		if Silian_err = Silian_rows.Scan(&Silian_rec.User, &Silian_rec.Client, &Silian_rec.EndPoint, &Silian_rec.Keys, &Silian_rec.Scopes, &Silian_rec.ReportAt, &Silian_rec.LastReport); Silian_err != nil {
			return
		}
		Silian_cb(&Silian_rec)
	}
	if Silian_err = Silian_rows.Err(); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) setupEmailSubscriptions(Silian_ctx context.Context) (Silian_err error) {
	switch Silian_db.driverName {
	case "sqlite", "mysql":
		return Silian_db.setupEmailSubscriptionsQuestionMark(Silian_ctx)
	case "postgres":
		return Silian_db.setupEmailSubscriptionsDollarMark(Silian_ctx)
	default:
		panic("Unknown sql drive " + Silian_db.driverName)
	}
}

func (Silian_db *SqlDB) setupEmailSubscriptionsQuestionMark(Silian_ctx context.Context) (Silian_err error) {
	const Silian_tableName = "`email_subscriptions`"

	const Silian_createTable = "CREATE TABLE IF NOT EXISTS " + Silian_tableName + " (" +
		" `user` VARCHAR(127) NOT NULL," +
		" `addr` VARCHAR(127) NOT NULL," +
		" `scopes` INTEGER NOT NULL," +
		" `enabled` BOOLEAN NOT NULL," +
		" PRIMARY KEY (`user`,`addr`)" +
		")"
	if _, Silian_err = Silian_db.db.ExecContext(Silian_ctx, Silian_createTable); Silian_err != nil {
		return
	}

	const Silian_getSelectCmd = "SELECT `scopes`,`enabled` FROM " + Silian_tableName +
		" WHERE `user`=? AND `addr`=?"
	if Silian_db.emailSubscriptionStmts.get, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_getSelectCmd); Silian_err != nil {
		return
	}

	const Silian_addInsertCmd = "INSERT INTO " + Silian_tableName +
		" (`user`,`addr`,`scopes`,`enabled`) VALUES" +
		" (?,?,?,?)"
	if Silian_db.emailSubscriptionStmts.add, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_addInsertCmd); Silian_err != nil {
		return
	}

	const Silian_updateCmd = "UPDATE " + Silian_tableName + " SET" +
		" `scopes`=?" +
		" WHERE `user`=? AND `addr`=?"
	if Silian_db.emailSubscriptionStmts.update, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_updateCmd); Silian_err != nil {
		return
	}

	const Silian_updateEnableOnlyCmd = "UPDATE " + Silian_tableName + " SET" +
		" `enabled`=?" +
		" WHERE `user`=? AND `addr`=?"
	if Silian_db.emailSubscriptionStmts.updateEnableOnly, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_updateEnableOnlyCmd); Silian_err != nil {
		return
	}

	const Silian_removeDeleteCmd = "DELETE FROM " + Silian_tableName +
		" WHERE `user`=? AND `addr`=?"
	if Silian_db.emailSubscriptionStmts.remove, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_removeDeleteCmd); Silian_err != nil {
		return
	}

	const Silian_forEachSelectCmd = "SELECT `user`,`addr`,`scopes`,`enabled` FROM " + Silian_tableName
	if Silian_db.emailSubscriptionStmts.forEach, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachSelectCmd); Silian_err != nil {
		return
	}

	const Silian_forEachUsersSelectCmd = "SELECT `addr`,`scopes`,`enabled` FROM " + Silian_tableName +
		" WHERE `user`=?"
	if Silian_db.emailSubscriptionStmts.forEachUsers, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachUsersSelectCmd); Silian_err != nil {
		return
	}

	const Silian_forEachEnabledSelectCmd = "SELECT `user`,`addr`,`scopes` FROM " + Silian_tableName +
		" WHERE `enabled`=TRUE"
	if Silian_db.emailSubscriptionStmts.forEachEnabled, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachEnabledSelectCmd); Silian_err != nil {
		return
	}
	return Silian_err
}

func (Silian_db *SqlDB) setupEmailSubscriptionsDollarMark(Silian_ctx context.Context) (Silian_err error) {
	const Silian_tableName = "email_subscriptions"

	const Silian_createTable = "CREATE TABLE IF NOT EXISTS " + Silian_tableName + " (" +
		` "user" VARCHAR(127) NOT NULL,` +
		" addr VARCHAR(127) NOT NULL," +
		" scopes INTEGER NOT NULL," +
		" enabled BOOLEAN NOT NULL," +
		` PRIMARY KEY ("user",addr)` +
		")"
	if _, Silian_err = Silian_db.db.ExecContext(Silian_ctx, Silian_createTable); Silian_err != nil {
		return
	}

	const Silian_getSelectCmd = "SELECT scopes,enabled FROM " + Silian_tableName +
		` WHERE "user"=$1 AND addr=$2`
	if Silian_db.emailSubscriptionStmts.get, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_getSelectCmd); Silian_err != nil {
		return
	}

	const Silian_addInsertCmd = "INSERT INTO " + Silian_tableName +
		` ("user",addr,scopes,enabled) VALUES` +
		" ($1,$2,$3,$4)"
	if Silian_db.emailSubscriptionStmts.add, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_addInsertCmd); Silian_err != nil {
		return
	}

	const Silian_updateCmd = "UPDATE " + Silian_tableName + " SET" +
		" scopes=$1" +
		` WHERE "user"=$2 AND addr=$3`
	if Silian_db.emailSubscriptionStmts.update, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_updateCmd); Silian_err != nil {
		return
	}

	const Silian_updateEnableOnlyCmd = "UPDATE " + Silian_tableName + " SET" +
		" enabled=$1" +
		` WHERE "user"=$2 AND addr=$3`
	if Silian_db.emailSubscriptionStmts.updateEnableOnly, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_updateEnableOnlyCmd); Silian_err != nil {
		return
	}

	const Silian_removeDeleteCmd = "DELETE FROM " + Silian_tableName +
		` WHERE "user"=$1 AND addr=$2`
	if Silian_db.emailSubscriptionStmts.remove, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_removeDeleteCmd); Silian_err != nil {
		return
	}

	const Silian_forEachSelectCmd = `SELECT "user",addr,scopes,enabled FROM ` + Silian_tableName
	if Silian_db.emailSubscriptionStmts.forEach, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachSelectCmd); Silian_err != nil {
		return
	}

	const Silian_forEachUsersSelectCmd = "SELECT addr,scopes,enabled FROM " + Silian_tableName +
		` WHERE "user"=$1`
	if Silian_db.emailSubscriptionStmts.forEachUsers, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachUsersSelectCmd); Silian_err != nil {
		return
	}

	const Silian_forEachEnabledSelectCmd = `SELECT "user",addr,scopes FROM ` + Silian_tableName +
		" WHERE enabled=TRUE"
	if Silian_db.emailSubscriptionStmts.forEachEnabled, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachEnabledSelectCmd); Silian_err != nil {
		return
	}
	return Silian_err
}

func (Silian_db *SqlDB) GetEmailSubscription(Silian_user string, Silian_addr string) (Silian_rec *EmailSubscriptionRecord, Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	Silian_rec = new(EmailSubscriptionRecord)
	Silian_rec.User = Silian_user
	Silian_rec.Addr = Silian_addr
	if Silian_err = Silian_db.emailSubscriptionStmts.get.QueryRowContext(Silian_ctx, Silian_user, Silian_addr).Scan(&Silian_rec.Scopes, &Silian_rec.Enabled); Silian_err != nil {
		if Silian_err == sql.ErrNoRows {
			Silian_err = ErrNotFound
		}
		return
	}
	return
}

func (Silian_db *SqlDB) AddEmailSubscription(Silian_rec EmailSubscriptionRecord) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	if _, Silian_err = Silian_db.emailSubscriptionStmts.add.ExecContext(Silian_ctx, Silian_rec.User, Silian_rec.Addr, Silian_rec.Scopes, Silian_rec.Enabled); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) UpdateEmailSubscription(Silian_rec EmailSubscriptionRecord) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	if _, Silian_err = Silian_db.emailSubscriptionStmts.update.ExecContext(Silian_ctx, Silian_rec.Scopes, Silian_rec.User, Silian_rec.Addr); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) UpdateEnableEmailSubscription(Silian_user string, Silian_addr string, Silian_enabled bool) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	if _, Silian_err = Silian_db.emailSubscriptionStmts.updateEnableOnly.ExecContext(Silian_ctx, Silian_enabled, Silian_user, Silian_addr); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) RemoveEmailSubscription(Silian_user string, Silian_addr string) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	if _, Silian_err = Silian_db.emailSubscriptionStmts.remove.ExecContext(Silian_ctx, Silian_user, Silian_addr); Silian_err != nil {
		if Silian_err == sql.ErrNoRows {
			Silian_err = ErrNotFound
		}
		return
	}
	return
}

func (Silian_db *SqlDB) ForEachEmailSubscription(Silian_cb func(*EmailSubscriptionRecord) error) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer Silian_cancel()

	var Silian_rows *sql.Rows
	if Silian_rows, Silian_err = Silian_db.emailSubscriptionStmts.forEach.QueryContext(Silian_ctx); Silian_err != nil {
		return
	}
	defer Silian_rows.Close()
	var Silian_rec EmailSubscriptionRecord
	for Silian_rows.Next() {
		if Silian_err = Silian_rows.Scan(&Silian_rec.User, &Silian_rec.Addr, &Silian_rec.Scopes, &Silian_rec.Enabled); Silian_err != nil {
			return
		}
		Silian_cb(&Silian_rec)
	}
	if Silian_err = Silian_rows.Err(); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) ForEachUsersEmailSubscription(Silian_user string, Silian_cb func(*EmailSubscriptionRecord) error) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer Silian_cancel()

	var Silian_rows *sql.Rows
	if Silian_rows, Silian_err = Silian_db.emailSubscriptionStmts.forEachUsers.QueryContext(Silian_ctx, Silian_user); Silian_err != nil {
		return
	}
	defer Silian_rows.Close()
	var Silian_rec EmailSubscriptionRecord
	Silian_rec.User = Silian_user
	for Silian_rows.Next() {
		if Silian_err = Silian_rows.Scan(&Silian_rec.Addr, &Silian_rec.Scopes, &Silian_rec.Enabled); Silian_err != nil {
			return
		}
		Silian_cb(&Silian_rec)
	}
	if Silian_err = Silian_rows.Err(); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) ForEachEnabledEmailSubscription(Silian_cb func(*EmailSubscriptionRecord) error) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer Silian_cancel()

	var Silian_rows *sql.Rows
	if Silian_rows, Silian_err = Silian_db.emailSubscriptionStmts.forEachEnabled.QueryContext(Silian_ctx); Silian_err != nil {
		return
	}
	defer Silian_rows.Close()
	var Silian_rec EmailSubscriptionRecord
	for Silian_rows.Next() {
		if Silian_err = Silian_rows.Scan(&Silian_rec.User, &Silian_rec.Addr, &Silian_rec.Scopes); Silian_err != nil {
			return
		}
		Silian_cb(&Silian_rec)
	}
	if Silian_err = Silian_rows.Err(); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) setupWebhooks(Silian_ctx context.Context) (Silian_err error) {
	switch Silian_db.driverName {
	case "sqlite", "mysql":
		return Silian_db.setupWebhooksQuestionMark(Silian_ctx)
	case "postgres":
		return Silian_db.setupWebhooksDollarMark(Silian_ctx)
	default:
		panic("Unknown sql drive " + Silian_db.driverName)
	}
}

func (Silian_db *SqlDB) setupWebhooksQuestionMark(Silian_ctx context.Context) (Silian_err error) {
	const Silian_tableName = "`webhooks`"

	const Silian_createTable = "CREATE TABLE IF NOT EXISTS " + Silian_tableName + " (" +
		" `user` VARCHAR(127) NOT NULL," +
		" `id` CHAR(32) NOT NULL," +
		" `name` VARCHAR(31) NOT NULL," +
		" `endpoint` VARCHAR(255) NOT NULL," +
		" `auth` VARCHAR(255) NOT NULL," +
		" `scopes` INTEGER NOT NULL," +
		" `enabled` BOOLEAN NOT NULL," +
		" PRIMARY KEY (`user`,`id`)" +
		")"
	if _, Silian_err = Silian_db.db.ExecContext(Silian_ctx, Silian_createTable); Silian_err != nil {
		return
	}

	const Silian_getSelectCmd = "SELECT `name`,`endpoint`,`auth`,`scopes`,`enabled` FROM " + Silian_tableName +
		" WHERE `user`=? AND `id`=?"
	if Silian_db.webhookStmts.get, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_getSelectCmd); Silian_err != nil {
		return
	}

	const Silian_addInsertCmd = "INSERT INTO " + Silian_tableName +
		" (`user`,`id`,`endpoint`,`auth`,`scopes`,`enabled`) VALUES" +
		" (?,?,?,?,?,?)"
	if Silian_db.webhookStmts.add, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_addInsertCmd); Silian_err != nil {
		return
	}

	const Silian_updateCmd = "UPDATE " + Silian_tableName + " SET" +
		" `name`=?, `endpoint`=?, `auth`=?, `scopes`=?" +
		" WHERE `user`=? AND `id`=?"
	const Silian_updateExceptAuthCmd = "UPDATE " + Silian_tableName + " SET" +
		" `name`=?, `endpoint`=?, `scopes`=?" +
		" WHERE `user`=? AND `id`=?"
	if Silian_db.webhookStmts.update, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_updateCmd); Silian_err != nil {
		return
	}
	if Silian_db.webhookStmts.updateExceptAuth, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_updateExceptAuthCmd); Silian_err != nil {
		return
	}

	const Silian_updateEnableOnlyCmd = "UPDATE " + Silian_tableName + " SET" +
		" `enabled`=?" +
		" WHERE `user`=? AND `id`=?"
	if Silian_db.webhookStmts.updateEnableOnly, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_updateEnableOnlyCmd); Silian_err != nil {
		return
	}

	const Silian_removeDeleteCmd = "DELETE FROM " + Silian_tableName +
		" WHERE `user`=? AND `id`=?"
	if Silian_db.webhookStmts.remove, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_removeDeleteCmd); Silian_err != nil {
		return
	}

	const Silian_forEachSelectCmd = "SELECT `user`,`id`,`name`,`endpoint`,`auth`,`scopes`,`enabled` FROM " + Silian_tableName
	if Silian_db.webhookStmts.forEach, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachSelectCmd); Silian_err != nil {
		return
	}

	const Silian_forEachUsersSelectCmd = "SELECT `id`,`name`,`endpoint`,`auth`,`scopes`,`enabled` FROM " + Silian_tableName +
		" WHERE `user`=?"
	if Silian_db.webhookStmts.forEachUsers, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachUsersSelectCmd); Silian_err != nil {
		return
	}

	const Silian_forEachEnabledSelectCmd = "SELECT `user`,`id`,`name`,`endpoint`,`auth`,`scopes` FROM " + Silian_tableName +
		" WHERE `enabled`=TRUE"
	if Silian_db.webhookStmts.forEachEnabled, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachEnabledSelectCmd); Silian_err != nil {
		return
	}
	return Silian_err
}

func (Silian_db *SqlDB) setupWebhooksDollarMark(Silian_ctx context.Context) (Silian_err error) {
	const Silian_tableName = "webhooks"

	const Silian_createTable = "CREATE TABLE IF NOT EXISTS " + Silian_tableName + " (" +
		` "user" VARCHAR(127) NOT NULL,` +
		" id CHAR(32) NOT NULL," +
		" name VARCHAR(31) NOT NULL," +
		" endpoint VARCHAR(255) NOT NULL," +
		" auth VARCHAR(255) NOT NULL," +
		" scopes INTEGER NOT NULL," +
		" enabled BOOLEAN NOT NULL," +
		` PRIMARY KEY ("user",id)` +
		")"
	if _, Silian_err = Silian_db.db.ExecContext(Silian_ctx, Silian_createTable); Silian_err != nil {
		return
	}

	const Silian_getSelectCmd = "SELECT name,endpoint,auth,scopes,enabled FROM " + Silian_tableName +
		` WHERE "user"=$1 AND id=$2`
	if Silian_db.webhookStmts.get, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_getSelectCmd); Silian_err != nil {
		return
	}

	const Silian_addInsertCmd = "INSERT INTO " + Silian_tableName +
		` ("user",id,endpoint,auth,scopes,enabled) VALUES` +
		" ($1,$2,$3,$4,$5,$6)"
	if Silian_db.webhookStmts.add, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_addInsertCmd); Silian_err != nil {
		return
	}

	const Silian_updateCmd = "UPDATE " + Silian_tableName + " SET" +
		" name=$1, endpoint=$2, auth=$3, scopes=$4" +
		` WHERE "user"=$5 AND id=$6`
	const Silian_updateExceptAuthCmd = "UPDATE " + Silian_tableName + " SET" +
		" name=$1, endpoint=$2, scopes=$3" +
		` WHERE "user"=$4 AND id=$5`
	if Silian_db.webhookStmts.update, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_updateCmd); Silian_err != nil {
		return
	}
	if Silian_db.webhookStmts.updateExceptAuth, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_updateExceptAuthCmd); Silian_err != nil {
		return
	}

	const Silian_updateEnableOnlyCmd = "UPDATE " + Silian_tableName + " SET" +
		" enabled=$1" +
		` WHERE "user"=$2 AND id=$3`
	if Silian_db.webhookStmts.updateEnableOnly, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_updateEnableOnlyCmd); Silian_err != nil {
		return
	}

	const Silian_removeDeleteCmd = "DELETE FROM " + Silian_tableName +
		` WHERE "user"=$1 AND id=$2`
	if Silian_db.webhookStmts.remove, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_removeDeleteCmd); Silian_err != nil {
		return
	}

	const Silian_forEachSelectCmd = `SELECT "user",id,name,endpoint,auth,scopes,enabled FROM ` + Silian_tableName
	if Silian_db.webhookStmts.forEach, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachSelectCmd); Silian_err != nil {
		return
	}

	const Silian_forEachUsersSelectCmd = "SELECT id,name,endpoint,auth,scopes,enabled FROM " + Silian_tableName +
		` WHERE "user"=$1`
	if Silian_db.webhookStmts.forEachUsers, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachUsersSelectCmd); Silian_err != nil {
		return
	}

	const Silian_forEachEnabledSelectCmd = `SELECT "user",id,name,endpoint,auth,scopes FROM ` + Silian_tableName +
		" WHERE enabled=TRUE"
	if Silian_db.webhookStmts.forEachEnabled, Silian_err = Silian_db.db.PrepareContext(Silian_ctx, Silian_forEachEnabledSelectCmd); Silian_err != nil {
		return
	}
	return Silian_err
}

func (Silian_db *SqlDB) GetWebhook(Silian_user string, Silian_id uuid.UUID) (Silian_rec *WebhookRecord, Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	Silian_rec = new(WebhookRecord)
	Silian_rec.User = Silian_user
	Silian_rec.Id = Silian_id
	if Silian_err = Silian_db.webhookStmts.get.QueryRowContext(Silian_ctx, Silian_user, hex.EncodeToString(Silian_id[:])).Scan(&Silian_rec.Name, &Silian_rec.EndPoint, &Silian_rec.Auth, &Silian_rec.Scopes, &Silian_rec.Enabled); Silian_err != nil {
		if Silian_err == sql.ErrNoRows {
			Silian_err = ErrNotFound
		}
		return
	}
	return
}

func (Silian_db *SqlDB) AddWebhook(Silian_rec WebhookRecord) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	if Silian_rec.Id, Silian_err = uuid.NewV7(); Silian_err != nil {
		return
	}
	if _, Silian_err = Silian_db.webhookStmts.add.ExecContext(Silian_ctx, Silian_rec.User, hex.EncodeToString(Silian_rec.Id[:]), Silian_rec.Name, Silian_rec.EndPoint, Silian_rec.Auth, Silian_rec.Scopes, Silian_rec.Enabled); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) UpdateWebhook(Silian_rec WebhookRecord) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	if Silian_rec.Auth == nil {
		if _, Silian_err = Silian_db.webhookStmts.updateExceptAuth.ExecContext(Silian_ctx, Silian_rec.Name, Silian_rec.EndPoint, Silian_rec.Scopes, Silian_rec.User, hex.EncodeToString(Silian_rec.Id[:])); Silian_err != nil {
			return
		}
	} else {
		if _, Silian_err = Silian_db.webhookStmts.update.ExecContext(Silian_ctx, Silian_rec.Name, Silian_rec.EndPoint, Silian_rec.Auth, Silian_rec.Scopes, Silian_rec.User, hex.EncodeToString(Silian_rec.Id[:])); Silian_err != nil {
			return
		}
	}
	return
}

func (Silian_db *SqlDB) UpdateEnableWebhook(Silian_user string, Silian_id uuid.UUID, Silian_enabled bool) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	if _, Silian_err = Silian_db.webhookStmts.updateExceptAuth.ExecContext(Silian_ctx, Silian_enabled, Silian_user, hex.EncodeToString(Silian_id[:])); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) RemoveWebhook(Silian_user string, Silian_id uuid.UUID) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), time.Second)
	defer Silian_cancel()

	if _, Silian_err = Silian_db.webhookStmts.remove.ExecContext(Silian_ctx, Silian_user, hex.EncodeToString(Silian_id[:])); Silian_err != nil {
		if Silian_err == sql.ErrNoRows {
			Silian_err = ErrNotFound
		}
		return
	}
	return
}

func (Silian_db *SqlDB) ForEachWebhook(Silian_cb func(*WebhookRecord) error) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer Silian_cancel()

	var Silian_rows *sql.Rows
	if Silian_rows, Silian_err = Silian_db.webhookStmts.forEach.QueryContext(Silian_ctx); Silian_err != nil {
		return
	}
	defer Silian_rows.Close()
	var Silian_rec WebhookRecord
	for Silian_rows.Next() {
		if Silian_err = Silian_rows.Scan(&Silian_rec.User, &Silian_rec.Id, &Silian_rec.Name, &Silian_rec.EndPoint, &Silian_rec.Auth, &Silian_rec.Scopes, &Silian_rec.Enabled); Silian_err != nil {
			return
		}
		Silian_cb(&Silian_rec)
	}
	if Silian_err = Silian_rows.Err(); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) ForEachUsersWebhook(Silian_user string, Silian_cb func(*WebhookRecord) error) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer Silian_cancel()

	var Silian_rows *sql.Rows
	if Silian_rows, Silian_err = Silian_db.webhookStmts.forEachUsers.QueryContext(Silian_ctx, Silian_user); Silian_err != nil {
		return
	}
	defer Silian_rows.Close()
	var Silian_rec WebhookRecord
	Silian_rec.User = Silian_user
	for Silian_rows.Next() {
		if Silian_err = Silian_rows.Scan(&Silian_rec.Id, &Silian_rec.Name, &Silian_rec.EndPoint, &Silian_rec.Auth, &Silian_rec.Scopes, &Silian_rec.Enabled, &Silian_rec.User); Silian_err != nil {
			return
		}
		Silian_cb(&Silian_rec)
	}
	if Silian_err = Silian_rows.Err(); Silian_err != nil {
		return
	}
	return
}

func (Silian_db *SqlDB) ForEachEnabledWebhook(Silian_cb func(*WebhookRecord) error) (Silian_err error) {
	Silian_ctx, Silian_cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer Silian_cancel()

	var Silian_rows *sql.Rows
	if Silian_rows, Silian_err = Silian_db.webhookStmts.forEachEnabled.QueryContext(Silian_ctx); Silian_err != nil {
		return
	}
	defer Silian_rows.Close()
	var Silian_rec WebhookRecord
	for Silian_rows.Next() {
		if Silian_err = Silian_rows.Scan(&Silian_rec.User, &Silian_rec.Id, &Silian_rec.Name, &Silian_rec.EndPoint, &Silian_rec.Auth, &Silian_rec.Scopes); Silian_err != nil {
			return
		}
		Silian_cb(&Silian_rec)
	}
	if Silian_err = Silian_rows.Err(); Silian_err != nil {
		return
	}
	return
}

// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package sql

import (
	q "database/sql"

	context "context"
	driver "database/sql/driver"
	"github.com/goplus/ixgo/reg"
	time "time"
)

func init() {
	reg.RegisterDirectCalls("database/sql", map[string]reg.DirectCallAdapter{
		"(*ColumnType).DatabaseTypeName": method_ptr_ColumnType_DatabaseTypeName,
		"(*ColumnType).Name":             method_ptr_ColumnType_Name,
		"(*ColumnType).ScanType":         method_ptr_ColumnType_ScanType,
		"(*Conn).Close":                  method_ptr_Conn_Close,
		"(*Conn).PingContext":            method_ptr_Conn_PingContext,
		"(*Conn).QueryRowContext":        method_ptr_Conn_QueryRowContext,
		"(*Conn).Raw":                    method_ptr_Conn_Raw,
		"(*DB).Close":                    method_ptr_DB_Close,
		"(*DB).Driver":                   method_ptr_DB_Driver,
		"(*DB).Ping":                     method_ptr_DB_Ping,
		"(*DB).PingContext":              method_ptr_DB_PingContext,
		"(*DB).QueryRow":                 method_ptr_DB_QueryRow,
		"(*DB).QueryRowContext":          method_ptr_DB_QueryRowContext,
		"(*DB).SetConnMaxIdleTime":       method_ptr_DB_SetConnMaxIdleTime,
		"(*DB).SetConnMaxLifetime":       method_ptr_DB_SetConnMaxLifetime,
		"(*DB).SetMaxIdleConns":          method_ptr_DB_SetMaxIdleConns,
		"(*DB).SetMaxOpenConns":          method_ptr_DB_SetMaxOpenConns,
		"(*DB).Stats":                    method_ptr_DB_Stats,
		"(*IsolationLevel).String":       method_ptr_IsolationLevel_String,
		"(*NullBool).Scan":               method_ptr_NullBool_Scan,
		"(*NullByte).Scan":               method_ptr_NullByte_Scan,
		"(*NullFloat64).Scan":            method_ptr_NullFloat64_Scan,
		"(*NullInt16).Scan":              method_ptr_NullInt16_Scan,
		"(*NullInt32).Scan":              method_ptr_NullInt32_Scan,
		"(*NullInt64).Scan":              method_ptr_NullInt64_Scan,
		"(*NullString).Scan":             method_ptr_NullString_Scan,
		"(*NullTime).Scan":               method_ptr_NullTime_Scan,
		"(*Row).Err":                     method_ptr_Row_Err,
		"(*Row).Scan":                    method_ptr_Row_Scan,
		"(*Rows).Close":                  method_ptr_Rows_Close,
		"(*Rows).Err":                    method_ptr_Rows_Err,
		"(*Rows).Next":                   method_ptr_Rows_Next,
		"(*Rows).NextResultSet":          method_ptr_Rows_NextResultSet,
		"(*Rows).Scan":                   method_ptr_Rows_Scan,
		"(*Stmt).Close":                  method_ptr_Stmt_Close,
		"(*Stmt).QueryRow":               method_ptr_Stmt_QueryRow,
		"(*Stmt).QueryRowContext":        method_ptr_Stmt_QueryRowContext,
		"(*Tx).Commit":                   method_ptr_Tx_Commit,
		"(*Tx).QueryRow":                 method_ptr_Tx_QueryRow,
		"(*Tx).QueryRowContext":          method_ptr_Tx_QueryRowContext,
		"(*Tx).Rollback":                 method_ptr_Tx_Rollback,
		"(*Tx).Stmt":                     method_ptr_Tx_Stmt,
		"(*Tx).StmtContext":              method_ptr_Tx_StmtContext,
		"(IsolationLevel).String":        method_IsolationLevel_String,
		"ConvertAssign":                  func_ConvertAssign,
		"Drivers":                        func_Drivers,
		"Named":                          func_Named,
		"OpenDB":                         func_OpenDB,
		"Register":                       func_Register,
	})
}

func method_ptr_ColumnType_DatabaseTypeName(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ColumnType).DatabaseTypeName(reg.DirectCallArg[*q.ColumnType](ctx, 0)))
}

func method_ptr_ColumnType_Name(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ColumnType).Name(reg.DirectCallArg[*q.ColumnType](ctx, 0)))
}

func method_ptr_ColumnType_ScanType(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ColumnType).ScanType(reg.DirectCallArg[*q.ColumnType](ctx, 0)))
}

func method_ptr_Conn_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).Close(reg.DirectCallArg[*q.Conn](ctx, 0)))
}

func method_ptr_Conn_PingContext(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).PingContext(reg.DirectCallArg[*q.Conn](ctx, 0), reg.DirectCallArg[context.Context](ctx, 1)))
}

func method_ptr_Conn_QueryRowContext(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).QueryRowContext(reg.DirectCallArg[*q.Conn](ctx, 0), reg.DirectCallArg[context.Context](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[[]any](ctx, 3)...))
}

func method_ptr_Conn_Raw(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).Raw(reg.DirectCallArg[*q.Conn](ctx, 0), reg.DirectCallArg[func(driverConn any) error](ctx, 1)))
}

func func_ConvertAssign(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ConvertAssign(reg.DirectCallArg[driver.ScanContext](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[driver.Value](ctx, 2)))
}

func method_ptr_DB_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DB).Close(reg.DirectCallArg[*q.DB](ctx, 0)))
}

func method_ptr_DB_Driver(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DB).Driver(reg.DirectCallArg[*q.DB](ctx, 0)))
}

func method_ptr_DB_Ping(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DB).Ping(reg.DirectCallArg[*q.DB](ctx, 0)))
}

func method_ptr_DB_PingContext(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DB).PingContext(reg.DirectCallArg[*q.DB](ctx, 0), reg.DirectCallArg[context.Context](ctx, 1)))
}

func method_ptr_DB_QueryRow(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DB).QueryRow(reg.DirectCallArg[*q.DB](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[[]any](ctx, 2)...))
}

func method_ptr_DB_QueryRowContext(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DB).QueryRowContext(reg.DirectCallArg[*q.DB](ctx, 0), reg.DirectCallArg[context.Context](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[[]any](ctx, 3)...))
}

func method_ptr_DB_SetConnMaxIdleTime(ctx reg.DirectCallContext) {
	(*q.DB).SetConnMaxIdleTime(reg.DirectCallArg[*q.DB](ctx, 0), reg.DirectCallArg[time.Duration](ctx, 1))
}

func method_ptr_DB_SetConnMaxLifetime(ctx reg.DirectCallContext) {
	(*q.DB).SetConnMaxLifetime(reg.DirectCallArg[*q.DB](ctx, 0), reg.DirectCallArg[time.Duration](ctx, 1))
}

func method_ptr_DB_SetMaxIdleConns(ctx reg.DirectCallContext) {
	(*q.DB).SetMaxIdleConns(reg.DirectCallArg[*q.DB](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_ptr_DB_SetMaxOpenConns(ctx reg.DirectCallContext) {
	(*q.DB).SetMaxOpenConns(reg.DirectCallArg[*q.DB](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_ptr_DB_Stats(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DB).Stats(reg.DirectCallArg[*q.DB](ctx, 0)))
}

func func_Drivers(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Drivers())
}

func method_IsolationLevel_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsolationLevel.String(reg.DirectCallArg[q.IsolationLevel](ctx, 0)))
}

func method_ptr_IsolationLevel_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IsolationLevel).String(reg.DirectCallArg[*q.IsolationLevel](ctx, 0)))
}

func func_Named(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Named(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_NullBool_Scan(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NullBool).Scan(reg.DirectCallArg[*q.NullBool](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_NullByte_Scan(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NullByte).Scan(reg.DirectCallArg[*q.NullByte](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_NullFloat64_Scan(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NullFloat64).Scan(reg.DirectCallArg[*q.NullFloat64](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_NullInt16_Scan(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NullInt16).Scan(reg.DirectCallArg[*q.NullInt16](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_NullInt32_Scan(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NullInt32).Scan(reg.DirectCallArg[*q.NullInt32](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_NullInt64_Scan(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NullInt64).Scan(reg.DirectCallArg[*q.NullInt64](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_NullString_Scan(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NullString).Scan(reg.DirectCallArg[*q.NullString](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_NullTime_Scan(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NullTime).Scan(reg.DirectCallArg[*q.NullTime](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func func_OpenDB(ctx reg.DirectCallContext) {
	ctx.SetResult(q.OpenDB(reg.DirectCallArg[driver.Connector](ctx, 0)))
}

func func_Register(ctx reg.DirectCallContext) {
	q.Register(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[driver.Driver](ctx, 1))
}

func method_ptr_Row_Err(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Row).Err(reg.DirectCallArg[*q.Row](ctx, 0)))
}

func method_ptr_Row_Scan(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Row).Scan(reg.DirectCallArg[*q.Row](ctx, 0), reg.DirectCallArg[[]any](ctx, 1)...))
}

func method_ptr_Rows_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rows).Close(reg.DirectCallArg[*q.Rows](ctx, 0)))
}

func method_ptr_Rows_Err(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rows).Err(reg.DirectCallArg[*q.Rows](ctx, 0)))
}

func method_ptr_Rows_Next(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rows).Next(reg.DirectCallArg[*q.Rows](ctx, 0)))
}

func method_ptr_Rows_NextResultSet(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rows).NextResultSet(reg.DirectCallArg[*q.Rows](ctx, 0)))
}

func method_ptr_Rows_Scan(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rows).Scan(reg.DirectCallArg[*q.Rows](ctx, 0), reg.DirectCallArg[[]any](ctx, 1)...))
}

func method_ptr_Stmt_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Stmt).Close(reg.DirectCallArg[*q.Stmt](ctx, 0)))
}

func method_ptr_Stmt_QueryRow(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Stmt).QueryRow(reg.DirectCallArg[*q.Stmt](ctx, 0), reg.DirectCallArg[[]any](ctx, 1)...))
}

func method_ptr_Stmt_QueryRowContext(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Stmt).QueryRowContext(reg.DirectCallArg[*q.Stmt](ctx, 0), reg.DirectCallArg[context.Context](ctx, 1), reg.DirectCallArg[[]any](ctx, 2)...))
}

func method_ptr_Tx_Commit(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Tx).Commit(reg.DirectCallArg[*q.Tx](ctx, 0)))
}

func method_ptr_Tx_QueryRow(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Tx).QueryRow(reg.DirectCallArg[*q.Tx](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[[]any](ctx, 2)...))
}

func method_ptr_Tx_QueryRowContext(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Tx).QueryRowContext(reg.DirectCallArg[*q.Tx](ctx, 0), reg.DirectCallArg[context.Context](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[[]any](ctx, 3)...))
}

func method_ptr_Tx_Rollback(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Tx).Rollback(reg.DirectCallArg[*q.Tx](ctx, 0)))
}

func method_ptr_Tx_Stmt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Tx).Stmt(reg.DirectCallArg[*q.Tx](ctx, 0), reg.DirectCallArg[*q.Stmt](ctx, 1)))
}

func method_ptr_Tx_StmtContext(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Tx).StmtContext(reg.DirectCallArg[*q.Tx](ctx, 0), reg.DirectCallArg[context.Context](ctx, 1), reg.DirectCallArg[*q.Stmt](ctx, 2)))
}

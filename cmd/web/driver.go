//go:build js && wasm

package main

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"syscall/js"
	"time"
)

// This connects Go's database package to sql.js, which is SQLite built for the browser. The page
// puts the open database in the global forumDB.

func init() { sql.Register("sqljs", sqljs{}) }

type sqljs struct{}

func (sqljs) Open(string) (driver.Conn, error) { return conn{}, nil }

type conn struct{}

func (conn) Prepare(query string) (driver.Stmt, error) { return stmt(query), nil }
func (conn) Close() error                              { return nil }
func (conn) Begin() (driver.Tx, error)                 { return nil, errors.New("the demo has no transactions") }

type stmt string

func (stmt) Close() error  { return nil }
func (stmt) NumInput() int { return -1 }

// call runs a sql.js method. JavaScript reports a mistake by throwing, which arrives as a panic.
func call(on js.Value, method string, args ...any) (result js.Value, err error) {
	defer func() {
		if problem := recover(); problem != nil {
			err = fmt.Errorf("sqlite: %v", problem)
		}
	}()
	return on.Call(method, args...), nil
}

func database() js.Value { return js.Global().Get("forumDB") }

func toJS(args []driver.Value) []any {
	out := make([]any, len(args))
	for i, arg := range args {
		switch v := arg.(type) {
		case time.Time:
			out[i] = v.UTC().Format(time.DateTime)
		case bool:
			out[i] = 0
			if v {
				out[i] = 1
			}
		case []byte:
			out[i] = string(v)
		default:
			out[i] = v
		}
	}
	return out
}

type result struct{ id, changed int64 }

func (r result) LastInsertId() (int64, error) { return r.id, nil }
func (r result) RowsAffected() (int64, error) { return r.changed, nil }

func (s stmt) Exec(args []driver.Value) (driver.Result, error) {
	db := database()
	var err error
	if len(args) == 0 {
		_, err = call(db, "exec", string(s)) // may hold several statements
	} else {
		_, err = call(db, "run", string(s), toJS(args))
	}
	if err != nil {
		return nil, err
	}
	changed := db.Call("getRowsModified").Int()
	id := db.Call("exec", "SELECT last_insert_rowid()").Index(0).Get("values").Index(0).Index(0).Int()
	return result{int64(id), int64(changed)}, nil
}

type rows struct {
	columns []string
	values  [][]driver.Value
}

func (r *rows) Columns() []string { return r.columns }
func (r *rows) Close() error      { return nil }
func (r *rows) Next(into []driver.Value) error {
	if len(r.values) == 0 {
		return io.EOF
	}
	copy(into, r.values[0])
	r.values = r.values[1:]
	return nil
}

func (s stmt) Query(args []driver.Value) (driver.Rows, error) {
	st, err := call(database(), "prepare", string(s), toJS(args))
	if err != nil {
		return nil, err
	}
	defer st.Call("free")

	out := &rows{}
	names := st.Call("getColumnNames")
	for i := range names.Length() {
		out.columns = append(out.columns, names.Index(i).String())
	}
	for {
		more, err := call(st, "step")
		if err != nil {
			return nil, err
		}
		if !more.Bool() {
			return out, nil
		}
		cells := st.Call("get")
		row := make([]driver.Value, cells.Length())
		for i := range row {
			row[i] = fromJS(cells.Index(i))
		}
		out.values = append(out.values, row)
	}
}

var dateTime = regexp.MustCompile(`^\d{4}-\d\d-\d\d \d\d:\d\d:\d\d$`)

func fromJS(v js.Value) driver.Value {
	switch v.Type() {
	case js.TypeNumber:
		if n := v.Float(); n == math.Trunc(n) {
			return int64(n)
		} else {
			return n
		}
	case js.TypeString:
		text := v.String()
		if dateTime.MatchString(text) {
			if t, err := time.Parse(time.DateTime, text); err == nil {
				return t
			}
		}
		return text
	}
	return nil
}

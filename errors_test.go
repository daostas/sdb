package sdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/daostas/slogger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestDatabaseErrorMessages(t *testing.T) {
	tests := []struct {
		name, code, detail, column, want string
	}{
		{"unique", "23505", "Key (email)=(private@example.com) already exists.", "", "Запись с таким значением поля email уже существует"},
		{"composite unique", "23505", "Key (tenant_id, email)=(1, private@example.com) already exists.", "", "Запись с такой комбинацией полей tenant_id, email уже существует"},
		{"unique no detail", "23505", "", "", "Запись с такими данными уже существует"},
		{"unique column", "23505", "", "email", "Запись с таким значением поля email уже существует"},
		{"unique detail preferred", "23505", "Key (tenant_id, email)=(1, private@example.com) already exists.", "email", "Запись с такой комбинацией полей tenant_id, email уже существует"},
		{"unique localized", "23505", "Ключ (email)=(private@example.com) уже существует.", "", "Запись с такими данными уже существует"},
		{"unique expression", "23505", "Key (lower(email))=(private@example.com) already exists.", "", "Запись с такими данными уже существует"},
		{"not null", "23502", "", "email", "Не заполнено обязательное поле email"},
		{"not null unknown", "23502", "", "", "Не заполнено обязательное поле"},
		{"foreign key", "23503", "", "", "Операция невозможна: существуют связанные данные или указанная связанная запись не найдена"},
		{"foreign key detail", "23503", "Key (tenant_id, user_id)=(1, 2) is not present in table users.", "", "Операция невозможна: существуют связанные данные или указанная связанная запись не найдена для полей tenant_id, user_id"},
		{"foreign key referenced", "23503", "Key (id)=(2) is still referenced from table users.", "", "Операция невозможна: существуют связанные данные или указанная связанная запись не найдена для поля id"},
		{"foreign key column", "23503", "", "user_id", "Операция невозможна: существуют связанные данные или указанная связанная запись не найдена для поля user_id"},
		{"check", "23514", "", "", "Данные не соответствуют ограничениям"},
		{"check column", "23514", "", "age", "Данные не соответствуют ограничениям для поля age"},
		{"exclusion", "23P01", "", "", "Запись конфликтует с существующими данными"},
		{"exclusion key", "23P01", "Key (room, period)=(1, secret) conflicts with existing key (room, period)=(1, secret).", "", "Запись конфликтует с существующими данными для полей room, period"},
		{"exclusion column", "23P01", "", "period", "Запись конфликтует с существующими данными для поля period"},
		{"length", "22001", "", "", "Значение слишком длинное"},
		{"length column", "22001", "", "username", "Значение слишком длинное для поля username"},
		{"number", "22003", "", "", "Числовое значение выходит за допустимые пределы"},
		{"number column", "22003", "", "age", "Числовое значение выходит за допустимые пределы для поля age"},
		{"format", "22P02", "", "", "Некорректный формат данных"},
		{"format column", "22P02", "", "age", "Некорректный формат данных для поля age"},
		{"invalid column", "22P02", "", "private@example.com", "Некорректный формат данных"},
		{"data", "22007", "", "", "Некорректное значение данных"},
		{"data column", "22007", "", "created_at", "Некорректное значение данных для поля created_at"},
		{"integrity", "23000", "", "", "Данные не соответствуют ограничениям"},
		{"integrity column", "23000", "", "age", "Данные не соответствуют ограничениям для поля age"},
		{"integrity invalid column", "23000", "", "private@example.com", "Данные не соответствуют ограничениям"},
		{"connection", "08006", "", "", "Нет соединения с базой данных"},
		{"connection ignores column", "08006", "", "field", "Нет соединения с базой данных"},
		{"transaction", "40001", "", "", "Операция не выполнена из-за конфликта транзакций"},
		{"transaction ignores column", "40001", "", "field", "Операция не выполнена из-за конфликта транзакций"},
		{"unknown", "XX000", "", "", "Не удалось выполнить операцию с базой данных"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := &pgconn.PgError{Code: tt.code, Detail: tt.detail, ColumnName: tt.column, Message: "private"}
			wrapped := fmt.Errorf("operation: %w", original)
			err := databaseError(wrapped)
			if err.Error() != tt.want {
				t.Fatalf("got %q, want %q", err, tt.want)
			}
			if strings.Contains(err.Error(), "private") {
				t.Fatalf("message exposes database details: %s", err)
			}
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr != original || !errors.Is(err, wrapped) {
				t.Fatal("original error is not preserved")
			}
			if databaseError(err) != err {
				t.Fatal("database error was wrapped twice")
			}
		})
	}
	if databaseError(nil) != nil {
		t.Fatal("nil error should remain nil")
	}
}

type errorDB struct {
	err  error
	rows pgx.Rows
}

func (db errorDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, db.err
}
func (db errorDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return db.rows, db.err
}
func (db errorDB) QueryRow(context.Context, string, ...any) pgx.Row { return nil }
func (db errorDB) Begin(context.Context) (pgx.Tx, error)            { return nil, db.err }

type errorTx struct {
	pgx.Tx
	err error
}

func (tx errorTx) Commit(context.Context) error   { return tx.err }
func (tx errorTx) Rollback(context.Context) error { return tx.err }

type errorPGXRows struct {
	pgx.Rows
	err error
}

func (r errorPGXRows) Next() bool { return false }
func (r errorPGXRows) Err() error { return r.err }
func (r errorPGXRows) Close()     {}

func TestDatabaseErrorPaths(t *testing.T) {
	original := &pgconn.PgError{Code: "23505", Detail: "Key (email)=(secret) already exists."}
	want := "Запись с таким значением поля email уже существует"
	check := func(t *testing.T, err error) {
		t.Helper()
		if err == nil || err.Error() != want {
			t.Fatalf("got %v, want %q", err, want)
		}
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr != original {
			t.Fatal("original PostgreSQL error is not preserved")
		}
	}

	t.Run("exec", func(t *testing.T) {
		check(t, Create(Sdb{db: errorDB{err: original}}, TestStruct{}).Values(Map{"email": "secret"}).Exec())
	})
	t.Run("query", func(t *testing.T) {
		_, err := SelectOne(Sdb{db: errorDB{err: original}}, TestStruct{}).Exec()
		check(t, err)
	})
	t.Run("rows", func(t *testing.T) {
		_, err := SelectOne(Sdb{db: errorDB{rows: errorPGXRows{err: original}}}, TestStruct{}).Exec()
		check(t, err)
	})
	t.Run("routine", func(t *testing.T) {
		_, err := CallRoutine(Sdb{db: errorDB{err: original}}, "routine")
		check(t, err)
	})
	t.Run("columns", func(t *testing.T) {
		_, err := ColumnsByTable(Sdb{db: errorDB{err: original}}, "public.users")
		check(t, err)
	})
	t.Run("commit", func(t *testing.T) {
		check(t, (Sdb{tx: errorTx{err: original}}).Commit().Err())
	})
	t.Run("rollback", func(t *testing.T) {
		check(t, (Sdb{tx: errorTx{err: original}}).Rollback().Err())
	})
	t.Run("begin", func(t *testing.T) {
		_, err := (Sdb{db: errorDB{err: original}}).BeginContext(context.Background())
		check(t, err)
	})
	t.Run("not found", func(t *testing.T) {
		_, err := SelectOne(Sdb{db: errorDB{rows: errorPGXRows{}}}, TestStruct{}).Exec()
		if !errors.Is(err, ErrRecordNotFound) {
			t.Fatalf("got %v, want ErrRecordNotFound", err)
		}
	})
}

func TestDatabaseErrorPreservesNonDatabaseErrors(t *testing.T) {
	original := errors.New("scanner error")
	if postgresError(original) != original {
		t.Fatal("non-PostgreSQL scanner error changed")
	}
	rows := newFakeRows([]string{"id"})
	rows.err = original
	var result []int
	err := Scan(rows, &result)
	if !errors.Is(err, original) || err.Error() != "Не удалось выполнить операцию с базой данных" {
		t.Fatalf("row error not wrapped: %v", err)
	}
}

func TestReturnFullErrorPaths(t *testing.T) {
	original := &pgconn.PgError{Code: "23505", Message: "original error", Detail: "Key (email)=(secret) already exists."}
	db := Sdb{db: errorDB{err: original}, returnFullError: true}
	check := func(t *testing.T, err error) {
		t.Helper()
		if err != original {
			t.Fatalf("got %#v, want the original error %#v", err, original)
		}
	}
	t.Run("exec", func(t *testing.T) {
		check(t, Create(db, TestStruct{}).Values(Map{"email": "secret"}).Exec())
	})
	t.Run("query", func(t *testing.T) {
		_, err := SelectOne(db, TestStruct{}).Exec()
		check(t, err)
	})
	t.Run("rows", func(t *testing.T) {
		rowDB := db
		rowDB.db = errorDB{rows: errorPGXRows{err: original}}
		_, err := SelectOne(rowDB, TestStruct{}).Exec()
		check(t, err)
	})
	t.Run("routine", func(t *testing.T) {
		_, err := CallRoutine(db, "routine")
		check(t, err)
	})
	t.Run("columns", func(t *testing.T) {
		_, err := ColumnsByTable(db, "public.users")
		check(t, err)
	})
	t.Run("begin", func(t *testing.T) {
		_, err := db.BeginContext(context.Background())
		check(t, err)
		check(t, db.Begin().Err())
	})
	t.Run("commit", func(t *testing.T) {
		txDB := db
		txDB.tx = errorTx{err: original}
		check(t, txDB.Commit().Err())
	})
	t.Run("rollback", func(t *testing.T) {
		txDB := db
		txDB.tx = errorTx{err: original}
		check(t, txDB.Rollback().Err())
	})
	t.Run("copy", func(t *testing.T) {
		check(t, Create(db.Copy(false), TestStruct{}).Exec())
	})
	t.Run("scan error", func(t *testing.T) {
		check(t, db.handleScanError(scanRowError("struct", original)))
	})
}

func TestDatabaseErrorLogging(t *testing.T) {
	for _, full := range []bool{false, true} {
		t.Run(fmt.Sprintf("full=%t", full), func(t *testing.T) {
			dir := t.TempDir()
			logger := slogger.NewLogger("test", slogger.Config{Directory: dir, ErrorFile: "error.log", InfoFile: "info.log"})
			original := &pgconn.PgError{Code: "23505", Message: "duplicate key", Detail: "Key (email)=(secret) already exists.", Hint: "diagnostic hint"}
			db := Sdb{db: errorDB{err: original}, logger: logger, log: true, logInFile: true, returnFullError: full}
			err := Create(db, TestStruct{}).Exec()
			if full && err != original {
				t.Fatal("expected original error")
			}

			if !full && (err == nil || !strings.Contains(err.Error(), "email")) {
				t.Fatalf("expected simplified error, got %v", err)
			}
			data, err := os.ReadFile(filepath.Join(dir, "error.log"))
			if err != nil {
				t.Fatal(err)
			}
			for _, text := range []string{"Запись с таким значением поля email уже существует", "duplicate key", "Key (email)=(secret)", "diagnostic hint"} {
				if !strings.Contains(string(data), text) {
					t.Errorf("log missing %q: %s", text, data)
				}
			}
			if strings.Count(string(data), "sdb: database error") != 1 {
				t.Fatalf("expected one log record, got %s", data)
			}
		})
	}
}

func TestConnectErrorModeFromConfig(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	for _, full := range []bool{false, true} {
		t.Run(fmt.Sprintf("full=%t", full), func(t *testing.T) {
			config := Config{Server: "127.0.0.1", Port: port, Username: "test", Name: "test", ReturnFullError: full}
			_, err := Connect(config, slogger.NewLogger("test"), "")
			if err == nil {
				t.Fatal("expected a connection error")
			}
			var simplified *DatabaseError
			if errors.As(err, &simplified) == full {
				t.Fatalf("unexpected error mode: %T %v", err, err)
			}
			if !full && err.Error() != "Не удалось выполнить операцию с базой данных" {
				t.Fatalf("unexpected message: %v", err)
			}
		})
	}
}

func TestReturnFullErrorConfigJSON(t *testing.T) {
	var config Config
	if err := json.Unmarshal([]byte(`{"return_full_error":true}`), &config); err != nil || !config.ReturnFullError {
		t.Fatalf("config flag was not decoded: %#v, %v", config, err)
	}
}

package sdb

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5/pgconn"
)

// DatabaseError provides a Russian user-facing message while retaining the
// original database error for errors.Is and errors.As. Database operations
// return it automatically unless Config.ReturnFullError is set, including for
// errors delivered while reading rows or committing a transaction. The message
// does not contain database values.
// Column names are included only when PostgreSQL supplies them in a recognizable
// form; they are database identifiers, not localized field labels.
//
// Errors originating in the query builder, scanner, or application are not
// necessarily DatabaseError values and should not be shown to users blindly.
type DatabaseError struct {
	message string
	cause   error
}

func (e *DatabaseError) Error() string { return e.message }
func (e *DatabaseError) Unwrap() error { return e.cause }

// handleDatabaseError logs both representations once, then selects the one
// requested by the caller. Logging follows the Sdb logging configuration.
func (sdb Sdb) handleDatabaseError(err error) error {
	if err == nil {
		return nil
	}
	simplified := databaseError(err)
	var dbErr *DatabaseError
	if !errors.As(simplified, &dbErr) {
		return simplified
	}
	original := dbErr.Unwrap()
	if sdb.log {
		args := []interface{}{"sdb: database error", "simplified:", dbErr.Error(), "original:", original}
		var pgErr *pgconn.PgError
		if errors.As(original, &pgErr) {
			args = append(args, "postgres:", fmt.Sprintf("%+v", *pgErr))
		}
		if sdb.logInFile {
			sdb.logger.ErrorFl(args...)
		} else {
			sdb.logger.Err(args...)
		}
	}
	if sdb.returnFullError {
		return original
	}
	return simplified
}

func (sdb Sdb) handleScanError(err error) error {
	var dbErr *DatabaseError
	if errors.As(err, &dbErr) || errors.Is(err, ErrQueryTimeout) {
		return sdb.handleDatabaseError(err)
	}
	if err != nil && sdb.log {
		if sdb.logInFile {
			sdb.logger.ErrorFl(err)
		} else {
			sdb.logger.Err(err)
		}
	}
	return err
}

// ErrQueryTimeout is wrapped into errors of queries that exceeded the query timeout
// (Config.QueryTimeout / WithTimeout) or the deadline of the handle context.
// Check with errors.Is(err, sdb.ErrQueryTimeout).
var ErrQueryTimeout = errors.New("sdb: query timeout")

const queryTimeoutMessage = "Превышено время выполнения запроса"

// timeoutError marks err as a query timeout when the query context deadline has passed.
// The driver may report it as a context error, a network timeout or a server-side
// cancellation (57014), so the context state is the reliable source.
func timeoutError(ctx context.Context, err error) error {
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) && !errors.Is(err, ErrQueryTimeout) {
		return fmt.Errorf("%w: %w", ErrQueryTimeout, err)
	}
	return err
}

// databaseError converts errors returned by the database driver. PostgreSQL
// details and values are not included in the message.
func databaseError(err error) error {
	if err == nil {
		return nil
	}
	// Таймаут проверяется до уже сконвертированных ошибок: ошибка чтения строк
	// конвертируется в Scan раньше, чем exec узнаёт, что истёк таймаут запроса
	if errors.Is(err, ErrQueryTimeout) || errors.Is(err, context.DeadlineExceeded) {
		var converted *DatabaseError
		if errors.As(err, &converted) && converted.message == queryTimeoutMessage {
			return err
		}
		return &DatabaseError{message: queryTimeoutMessage, cause: err}
	}
	var converted *DatabaseError
	if errors.As(err, &converted) {
		return err
	}

	message := "Не удалось выполнить операцию с базой данных"
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "57014":
			// Запрос отменён на сервере не по нашему таймауту (pg_cancel_backend, statement_timeout)
			message = "Выполнение запроса было прервано"
		case "23505":
			columns := errorColumns(pgErr, true)
			switch len(columns) {
			case 0:
				message = "Запись с такими данными уже существует"
			case 1:
				message = fmt.Sprintf("Запись с таким значением поля %s уже существует", columns[0])
			default:
				message = fmt.Sprintf("Запись с такой комбинацией полей %s уже существует", strings.Join(columns, ", "))
			}
		case "23502":
			message = "Не заполнено обязательное поле"
			if columns := errorColumns(pgErr, false); len(columns) > 0 {
				message += " " + columns[0]
			}
		case "23503":
			message = "Операция невозможна: существуют связанные данные или указанная связанная запись не найдена"
			message += fieldContext(errorColumns(pgErr, true))
		case "23514":
			message = "Данные не соответствуют ограничениям"
			message += fieldContext(errorColumns(pgErr, false))
		case "23P01":
			message = "Запись конфликтует с существующими данными"
			message += fieldContext(errorColumns(pgErr, true))
		case "22001":
			message = "Значение слишком длинное"
			message += fieldContext(errorColumns(pgErr, false))
		case "22003":
			message = "Числовое значение выходит за допустимые пределы"
			message += fieldContext(errorColumns(pgErr, false))
		case "22P02":
			message = "Некорректный формат данных"
			message += fieldContext(errorColumns(pgErr, false))
		default:
			if strings.HasPrefix(pgErr.Code, "22") {
				message = "Некорректное значение данных"
				message += fieldContext(errorColumns(pgErr, false))
			} else if strings.HasPrefix(pgErr.Code, "23") {
				message = "Данные не соответствуют ограничениям"
				message += fieldContext(errorColumns(pgErr, false))
			} else if strings.HasPrefix(pgErr.Code, "08") {
				message = "Нет соединения с базой данных"
			} else if strings.HasPrefix(pgErr.Code, "40") {
				message = "Операция не выполнена из-за конфликта транзакций"
			}
		}
	}
	return &DatabaseError{message: message, cause: err}
}

func postgresError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return databaseError(err)
	}
	return err
}

func fieldContext(columns []string) string {
	switch len(columns) {
	case 0:
		return ""
	case 1:
		return " для поля " + columns[0]
	default:
		return " для полей " + strings.Join(columns, ", ")
	}
}

func errorColumns(err *pgconn.PgError, keyDetail bool) []string {
	if keyDetail {
		if columns := keyColumns(err.Detail); len(columns) > 0 {
			return columns
		}
	}
	if validColumnName(err.ColumnName) {
		return []string{err.ColumnName}
	}
	return nil
}

// Key details may be omitted or localized, and expression indexes may not
// contain plain column names.
func keyColumns(detail string) []string {
	if !strings.HasPrefix(detail, "Key (") {
		return nil
	}
	end := strings.Index(detail, ")=(")
	if end < len("Key (") {
		return nil
	}
	columns := strings.Split(detail[len("Key ("):end], ", ")
	for _, column := range columns {
		if !validColumnName(column) {
			return nil
		}
	}
	return columns
}

func validColumnName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '$' {
			return false
		}
	}
	return true
}

var (
	SelectError       = fmt.Errorf("error in getting data from database")
	CreateError       = fmt.Errorf("error in inserting data into database")
	UpdateError       = fmt.Errorf("error in updating data in database")
	DeleteError       = fmt.Errorf("error in deleting data from database")
	ErrRecordNotFound = fmt.Errorf("record not found")
)

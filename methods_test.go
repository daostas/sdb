package sdb

import (
	"errors"
	"testing"
)

// Методы вызываются от значения Sdb и должны видеть то же состояние (в том числе
// транзакцию и её ошибку), что и функции-обёртки: запрос берёт соединение из db.
func TestMethodsUseConnectionState(t *testing.T) {
	boom := errors.New("tx failed")
	db := Sdb{txErr: boom}

	calls := map[string]func() error{
		"SelectAll":   func() error { _, err := db.SelectAll(TestStruct{}).Exec(); return err },
		"SelectOne":   func() error { _, err := db.SelectOne(TestStruct{}).Exec(); return err },
		"Count":       func() error { _, err := db.Count(TestStruct{}).Exec(); return err },
		"Columns":     func() error { _, err := db.Columns(TestStruct{}); return err },
		"CallRoutine": func() error { _, err := db.CallRoutine("some_func", 1); return err },
	}
	for name, call := range calls {
		if err := call(); !errors.Is(err, boom) {
			t.Errorf("%s: err = %v, want %v", name, err, boom)
		}
	}
}

func TestMethodsAndFunctionsAreEquivalent(t *testing.T) {
	db := Sdb{}

	_, methodErr := db.SelectAll(TestStruct{}).Exec()
	_, funcErr := SelectAll(db, TestStruct{}).Exec()
	if methodErr == nil || funcErr == nil || methodErr.Error() != funcErr.Error() {
		t.Fatalf("method err = %v, function err = %v", methodErr, funcErr)
	}
}

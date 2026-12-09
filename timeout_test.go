package sdb

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func expiredContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	t.Cleanup(cancel)
	<-ctx.Done()
	return ctx
}

func TestTimeoutErrorMessage(t *testing.T) {
	ctx := expiredContext(t)
	causes := map[string]error{
		"context error":         context.DeadlineExceeded,
		"server cancellation":   &pgconn.PgError{Code: "57014", Message: "canceling statement due to user request"},
		"network timeout":       errors.New("read tcp: i/o timeout"),
		"already converted row": databaseError(errors.New("conn closed")),
	}
	for name, cause := range causes {
		t.Run(name, func(t *testing.T) {
			err := databaseError(timeoutError(ctx, cause))
			if err.Error() != queryTimeoutMessage {
				t.Fatalf("message = %q, want %q", err.Error(), queryTimeoutMessage)
			}
			if !errors.Is(err, ErrQueryTimeout) {
				t.Fatal("errors.Is(err, ErrQueryTimeout) must be true")
			}
			if !errors.Is(err, cause) {
				t.Fatal("original error must be kept")
			}
		})
	}
}

func TestTimeoutErrorOnlyWhenDeadlinePassed(t *testing.T) {
	cause := &pgconn.PgError{Code: "57014"}

	// Контекст жив — это не наш таймаут, а отмена на сервере
	err := databaseError(timeoutError(context.Background(), cause))
	if errors.Is(err, ErrQueryTimeout) || err.Error() != "Выполнение запроса было прервано" {
		t.Fatalf("unexpected: %v", err)
	}

	// Отмена контекста без дедлайна — тоже не таймаут
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if errors.Is(timeoutError(ctx, cause), ErrQueryTimeout) {
		t.Fatal("cancelled context is not a timeout")
	}

	if timeoutError(expiredContext(t), nil) != nil {
		t.Fatal("nil error must stay nil")
	}
}

func TestHandleScanErrorConvertsTimeout(t *testing.T) {
	err := Sdb{}.handleScanError(timeoutError(expiredContext(t), fmt.Errorf("scan: %w", errors.New("conn closed"))))
	if err == nil || err.Error() != queryTimeoutMessage {
		t.Fatalf("unexpected: %v", err)
	}
}

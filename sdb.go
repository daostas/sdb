package sdb

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/daostas/slogger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgconn/ctxwatch"
	"github.com/jackc/pgx/v5/pgxpool"
)

const InformationSchemaColumns = "information_schema.columns"

// cancelDeadlineDelay — сколько ждать ответа сервера на отмену запроса, прежде чем разорвать соединение
const cancelDeadlineDelay = 5 * time.Second

type DigitConstraints interface {
	int | int8 | int16 | int32 | int64
}

type ModelTable interface {
	Table() string
}

// dbConn is implemented by both pgxpool.Pool and pgx.Tx.
type dbConn interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type Sdb struct {
	db     dbConn
	pool   *pgxpool.Pool
	tx     pgx.Tx
	txErr  error
	logger slogger.Logger
	log    bool
	// quiet disables query text logging; errors are still logged (see Quiet).
	quiet           bool
	logInFile       bool
	returnFullError bool
	// ctx is the base context for queries (see WithContext), nil means context.Background.
	ctx context.Context
	// queryTimeout limits each query, 0 means no limit (see WithTimeout).
	queryTimeout time.Duration
}

type Config struct {
	Server                 string `yaml:"server" json:"server"`
	Port                   int    `yaml:"port" json:"port"`
	Username               string `yaml:"username" json:"username"`
	Password               string `yaml:"password" json:"password"`
	Name                   string `yaml:"name" json:"name"`
	Ssl                    bool   `yaml:"ssl" json:"ssl"`
	SkipDefaultTransaction bool   `yaml:"skip_default_transaction" json:"skip-default-transaction"`
	MaxIdleConnections     int    `yaml:"max_idle_connections" json:"max_idle_connections"`
	MaxOpenConnections     int    `yaml:"max_open_connections" json:"max_open_connections"`
	MaxLifeTime            int    `yaml:"max_life_time" json:"max_life_time"`
	MaxIdleLifeTime        int    `yaml:"max_idle_life_time" json:"max_idle_life_time"`
	Log                    bool   `yaml:"log" json:"log"`
	LogInFile              bool   `yaml:"log_in_file" json:"log_in_file"`
	// ReturnFullError returns database errors without replacing their messages.
	ReturnFullError bool `yaml:"return_full_error" json:"return_full_error"`
	// QueryTimeout limits each query in milliseconds. 0 means no limit.
	QueryTimeout int `yaml:"query_timeout" json:"query_timeout"`
	// QueryExecMode selects how pgx sends queries: "exec" (default) or "cache_statement".
	// sdb inlines values into the SQL text, so every query text is unique and the pgx
	// prepared statement cache only adds a Parse/Describe round trip per query.
	QueryExecMode string `yaml:"query_exec_mode" json:"query_exec_mode"`
}

func Connect(config Config, logger slogger.Logger, loggerPrefix string) (Sdb, error) {
	logger.AddToPrefix(loggerPrefix)
	sdb := Sdb{
		logger:          logger,
		log:             config.Log,
		logInFile:       config.LogInFile,
		returnFullError: config.ReturnFullError,
		queryTimeout:    time.Duration(config.QueryTimeout) * time.Millisecond,
	}
	dsnURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(config.Username, config.Password),
		Host:   net.JoinHostPort(config.Server, strconv.Itoa(config.Port)),
		Path:   "/" + config.Name,
	}
	if !config.Ssl {
		query := dsnURL.Query()
		query.Set("sslmode", "disable")
		dsnURL.RawQuery = query.Encode()
	}

	poolConfig, err := pgxpool.ParseConfig(dsnURL.String())
	if err != nil {
		return Sdb{}, fmt.Errorf("sdb: parse PostgreSQL config: %w", err)
	}
	if config.MaxOpenConnections > 0 {
		poolConfig.MaxConns = int32(config.MaxOpenConnections)
	} else {
		// database/sql interpreted zero as unlimited. pgxpool requires a
		// positive limit, so use the largest supported int32 value.
		poolConfig.MaxConns = int32(^uint32(0) >> 1)
	}
	switch config.QueryExecMode {
	case "", "exec":
		poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeExec
	case "cache_statement":
		poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeCacheStatement
	default:
		return Sdb{}, fmt.Errorf("sdb: unknown query_exec_mode %q", config.QueryExecMode)
	}
	// При отмене контекста (таймаут запроса) серверу сразу отправляется запрос отмены:
	// PostgreSQL прерывает запрос, а соединение остаётся рабочим и возвращается в пул.
	// По умолчанию pgx только рвёт сокет — запрос продолжал бы выполняться на сервере.
	// Если сервер не ответит на отмену за cancelDeadlineDelay, соединение всё же разрывается.
	poolConfig.ConnConfig.BuildContextWatcherHandler = func(conn *pgconn.PgConn) ctxwatch.Handler {
		return &pgconn.CancelRequestContextWatcherHandler{
			Conn:          conn,
			DeadlineDelay: cancelDeadlineDelay,
		}
	}
	const effectivelyUnlimited = time.Duration(1<<63 - 1)
	poolConfig.MaxConnLifetime = effectivelyUnlimited
	if config.MaxLifeTime > 0 {
		poolConfig.MaxConnLifetime = time.Duration(config.MaxLifeTime) * time.Millisecond
	}
	poolConfig.MaxConnIdleTime = effectivelyUnlimited
	if config.MaxIdleLifeTime > 0 {
		poolConfig.MaxConnIdleTime = time.Duration(config.MaxIdleLifeTime) * time.Millisecond
	}
	// pgxpool has MinConns but no direct equivalent of database/sql's
	// MaxIdleConns. Keep the pool's default minimum rather than reserving
	// connections just to emulate MaxIdleConnections.
	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return Sdb{}, sdb.handleDatabaseError(err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		return Sdb{}, sdb.handleDatabaseError(err)
	}

	sdb.db = pool
	sdb.pool = pool
	return sdb, nil
}

func (sdb *Sdb) Close() error {
	if sdb == nil {
		return nil
	}
	if sdb.tx != nil {
		return fmt.Errorf("sdb: cannot close pool from a transaction handle; commit or rollback the transaction")
	}
	if sdb.pool != nil {
		sdb.pool.Close()
		return nil
	}
	return sdb.txErr
}

func (s *Sdb) Set(log bool, logger ...slogger.Logger) *Sdb {
	if len(logger) >= 1 {
		s.logger = logger[0]
	}
	s.log = log || s.log
	return s
}

func (s Sdb) Copy(log bool, logger ...slogger.Logger) (copy Sdb) {
	copy = s
	if len(logger) >= 1 {
		copy.logger = logger[0]
	}
	copy.log = log || copy.log
	return
}

// Quiet returns a copy that does not log SQL query text. Database errors are
// still logged according to the logging configuration. Useful for service
// queries that run on every request (session checks, audit records).
func (s Sdb) Quiet() Sdb {
	s.quiet = true
	return s
}

// WithContext returns a copy whose queries run with ctx: cancelling ctx (for example,
// when the client disconnects or the server shuts down) cancels the running query.
// The query timeout, if any, is applied on top of ctx.
func (s Sdb) WithContext(ctx context.Context) Sdb {
	s.ctx = ctx
	return s
}

// WithTimeout returns a copy with a per-query timeout that overrides the configured
// query_timeout. 0 disables the timeout. Useful for long reports or sync jobs.
func (s Sdb) WithTimeout(timeout time.Duration) Sdb {
	s.queryTimeout = timeout
	return s
}

// queryContext returns the context for one query. cancel must always be called.
func (s Sdb) queryContext() (context.Context, context.CancelFunc) {
	ctx := s.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	if s.queryTimeout > 0 {
		return context.WithTimeout(ctx, s.queryTimeout)
	}
	return context.WithCancel(ctx)
}

// logQuery logs the query text unless logging is disabled or the handle is quiet.
func (s Sdb) logQuery(query string) {
	if !s.log || s.quiet {
		return
	}
	if s.logInFile {
		s.logger.InfoFl(query)
	} else {
		s.logger.Info(query)
	}
}

// Begin starts a transaction. Errors are retained on the returned Sdb and
// can be checked with Err(); use BeginContext when explicit error handling is preferred.
func (sdb Sdb) Begin() Sdb {
	ctx, cancel := sdb.queryContext()
	defer cancel()
	txDB, err := sdb.BeginContext(ctx)
	if err != nil {
		txDB.txErr = err
	}
	return txDB
}

// BeginContext starts a transaction and returns any startup error immediately.
// ctx is used only for the BEGIN statement; queries in the transaction use the
// handle context (see WithContext) and the query timeout.
func (sdb Sdb) BeginContext(ctx context.Context) (Sdb, error) {
	if sdb.txErr != nil {
		return sdb, sdb.txErr
	}
	if sdb.tx != nil {
		return sdb, fmt.Errorf("sdb: nested transactions are not supported")
	}
	if sdb.db == nil {
		return sdb, fmt.Errorf("sdb: database is not connected")
	}
	tx, err := sdb.db.(interface {
		Begin(context.Context) (pgx.Tx, error)
	}).Begin(ctx)
	if err != nil {
		return sdb, sdb.handleDatabaseError(timeoutError(ctx, err))
	}
	sdb.db = tx
	sdb.tx = tx
	return sdb, nil
}

func (sdb Sdb) Rollback() Sdb {
	if sdb.tx == nil {
		sdb.txErr = fmt.Errorf("sdb: rollback called outside a transaction")
		return sdb
	}
	// Rollback must run even if the request context is already cancelled
	if err := sdb.tx.Rollback(context.Background()); err != nil {
		sdb.txErr = sdb.handleDatabaseError(err)
	}
	sdb.tx = nil
	if sdb.pool != nil {
		sdb.db = sdb.pool
	}
	return sdb
}

func (sdb Sdb) Commit() Sdb {
	if sdb.tx == nil {
		sdb.txErr = fmt.Errorf("sdb: commit called outside a transaction")
		return sdb
	}
	ctx, cancel := sdb.queryContext()
	defer cancel()
	if err := sdb.tx.Commit(ctx); err != nil {
		sdb.txErr = sdb.handleDatabaseError(timeoutError(ctx, err))
	}
	sdb.tx = nil
	if sdb.pool != nil {
		sdb.db = sdb.pool
	}
	return sdb
}

// Err returns a transaction lifecycle error retained by Begin, Commit or Rollback.
func (sdb Sdb) Err() error {
	return sdb.txErr
}

// CallRoutine calls the database routine as SELECT * FROM funcName(args...).
func (sdb Sdb) CallRoutine(funcName string, args ...any) (m map[string]interface{}, err error) {
	query := fmt.Sprintf("SELECT * FROM %s(", funcName)
	for i, arg := range args {
		query += ValueToPostgresValue(arg)
		if i < len(args)-1 {
			query += ", "
		}
	}
	query += ")"

	sdb.logQuery(query)
	if sdb.txErr != nil {
		return nil, sdb.txErr
	}
	if sdb.db == nil {
		return nil, fmt.Errorf("sdb: database is not connected")
	}
	ctx, cancel := sdb.queryContext()
	defer cancel()
	rows, err := sdb.db.Query(ctx, query)
	if err != nil {
		return nil, sdb.handleDatabaseError(timeoutError(ctx, err))
	}
	err = sdb.handleScanError(timeoutError(ctx, Scan(rows, &m)))
	return
}

// CallRoutine is the function form of Sdb.CallRoutine.
//
// Deprecated: use db.CallRoutine(funcName, args...).
func CallRoutine(sdb Sdb, funcName string, args ...any) (m map[string]interface{}, err error) {
	return sdb.CallRoutine(funcName, args...)
}

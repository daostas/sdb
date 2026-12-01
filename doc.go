// Package sdb provides PostgreSQL query builders and result scanning.
//
// Database and driver failures normally return a Russian user-facing message.
// Set Config.ReturnFullError to true to return the original driver error instead.
// This also applies to transaction operations and errors encountered while
// reading query results. Standalone Scan has no Config and always returns
// simplified database errors.
//
// When Config.Log is enabled, both forms are logged regardless of the flag.
// The full error and PostgreSQL diagnostic fields may contain sensitive data;
// protect access to the logs. Config.LogInFile selects file rather than console.
// Common integrity and data errors are identified by PostgreSQL SQLSTATE;
// other driver failures receive a generic message.
//
// Data and integrity error messages include column names when PostgreSQL
// supplies them separately or in recognizable key details for unique, foreign
// key, or exclusion violations. Otherwise they use a generic message.
// For foreign keys, the reported columns may belong to either related table.
// The package does not translate database column names into application labels.
// Other errors, such as query-builder and scanner errors, are not necessarily
// safe to display directly. Existing code that compares error text must account
// for the new messages; errors.Is and errors.As still reach the original error.
package sdb

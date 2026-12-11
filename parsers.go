package sdb

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"time"

	qp "github.com/daostas/query_parser"
)

func parseQueryParam(sdb Sdb, table string, fields []string, param qp.QueryParam, columns ...string) (result string, err error) {

	var makeSqlString = func(key, _type, sign, value string) string {
		return fmt.Sprintf(`%s%s %s %s`, key, _type, sign, value)
	}

	//проходимся по ключам
	for i, key := range param.KeyArray {

		if i == 0 {
			result += "("
		} else {
			result += " or "
		}

		//если поиск идет по всем полям
		if key == "*" {
			//если не были указаны определенные fields, достаем список колонок из таблицы
			if fields[0] == "*" {

				if len(columns) == 0 {
					columns, err = ColumnsByTable(sdb, table)
					if err != nil {
						return
					}
				}

				param.Type = "::text"

				for i, column := range columns {
					if i != 0 {
						result += " or "
					}
					result += makeSqlString(column, param.Type, param.Sign, param.Value)
				}

			} else {
				//Если переданы fields, работаем с ними
				for i, v := range fields {
					if i != 0 {
						result += " or "
					}
					result += makeSqlString(v, param.Type, param.Sign, param.Value)
				}
			}
		} else {
			result += makeSqlString(key, param.Type, param.Sign, param.Value)
		}
	}
	result += ")"

	for _, param := range param.OR {
		result += " or "
		res, err := parseQueryParam(sdb, table, fields, *param, columns...)
		if err != nil {
			return "", err
		}

		result += res
	}
	return
}

//func parseQueryParam[Model ModelTable](sdb Sdb, model Model, fields string, param qp.QueryParam) (result string, err error) {
//	if param.Key == "*" {
//		if fields == "*" {
//			columns, err := Columns(sdb, model)
//			if err != nil {
//				return "", err
//			}
//
//			for i, name := range columns {
//				if i == 0 {
//					result += "("
//				} else if i < len(columns) {
//					result += ", "
//				}
//				result += name
//			}
//			result += ")"
//		} else {
//			result += fmt.Sprintf("(%s)", fields)
//		}
//
//		param.Type = "::text"
//		result += fmt.Sprintf("%s %s %s", param.Type, param.Sign, param.Value)
//
//	} else {
//		result += param.String()
//	}
//	return
//}

func parseQueryParams(sdb Sdb, table string, fields []string, params qp.QueryParams) (result string, err error) {
	for _, param := range params {
		str, err := parseQueryParam(sdb, table, fields, param)
		if err != nil {
			return "", err
		}

		if result != "" {
			result += " and "
		}
		result += str
	}
	return
}

// ReplaceForSqlQuery quotes str as a SQL string literal. With isArray it returns
// str as a quoted element of an array literal (the caller quotes the whole literal).
func ReplaceForSqlQuery(str string, isArray ...bool) string {
	if len(isArray) != 0 && isArray[0] {
		return quoteArrayElement(str)
	}
	return quoteLiteral(str)
}

// quoteLiteral returns str as a SQL string literal: '...' with ' doubled.
func quoteLiteral(str string) string {
	return "'" + strings.ReplaceAll(str, "'", "''") + "'"
}

// arrayElementEscaper escapes characters that are special inside a quoted array element.
var arrayElementEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

// quoteArrayElement returns str as a double-quoted element of an array literal.
// Commas, braces and spaces need no escaping inside quotes; only \ and " do.
func quoteArrayElement(str string) string {
	return `"` + arrayElementEscaper.Replace(str) + `"`
}

// Raw is an SQL fragment inserted into the query as is, without quoting.
// Strings are always quoted, so keywords must be passed as Raw:
//
//	sdb.Map{"status": sdb.Default, "modified": sdb.Raw("now()")}
//
// Never build Raw from user input.
type Raw string

// Default inserts the column default value.
const Default Raw = "DEFAULT"

// MakeSqlWhereFromApiWhere builds a WHERE condition from API query parameters.
func (sdb Sdb) MakeSqlWhereFromApiWhere(table string, fields []string, where interface{}) (result string, err error) {
	switch t := where.(type) {
	case qp.QueryParams:
		return parseQueryParams(sdb, table, fields, t)
	case *qp.QueryParams:
		return parseQueryParams(sdb, table, fields, *t)
	case qp.QueryParam:
		return parseQueryParam(sdb, table, fields, t)
	case *qp.QueryParam:
		return parseQueryParam(sdb, table, fields, *t)
	}
	return
}

// MakeSqlWhereFromApiWhere is the function form of Sdb.MakeSqlWhereFromApiWhere.
//
// Deprecated: use db.MakeSqlWhereFromApiWhere(table, fields, where).
func MakeSqlWhereFromApiWhere(sdb Sdb, table string, fields []string, where interface{}) (result string, err error) {
	return sdb.MakeSqlWhereFromApiWhere(table, fields, where)
}

// ValueToPostgresValue converts a Go value to a SQL literal. With isArray it
// returns the value as an element of an array literal instead.
func ValueToPostgresValue(arg interface{}, isArray ...bool) string {
	if len(isArray) != 0 && isArray[0] {
		return arrayElement(arg)
	}

	switch t := arg.(type) {
	case nil:
		return "null"
	case Raw:
		return string(t)
	case string:
		return quoteLiteral(t)
	case time.Time:
		return quoteLiteral(t.Format(time.RFC3339Nano))
	case json.RawMessage:
		return quoteLiteral(string(t))
	case []byte:
		return quoteLiteral(string(t))
	}

	v := reflect.ValueOf(arg)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return "null"
		}
		return ValueToPostgresValue(v.Elem().Interface())
	case reflect.String:
		// Named string types (type Status string) must be quoted as well
		return ValueToPostgresValue(v.String())
	case reflect.Struct, reflect.Map:
		data, _ := json.Marshal(arg)
		return quoteLiteral(string(data))
	case reflect.Slice, reflect.Array:
		return quoteLiteral(arrayLiteral(v))
	default:
		return fmt.Sprint(arg)
	}
}

// arrayLiteral builds the text of an array literal ({...}) without the outer SQL quotes.
func arrayLiteral(v reflect.Value) string {
	var b strings.Builder
	b.WriteByte('{')
	for i := 0; i < v.Len(); i++ {
		if i != 0 {
			b.WriteByte(',')
		}
		b.WriteString(arrayElement(v.Index(i).Interface()))
	}
	b.WriteByte('}')
	return b.String()
}

// arrayElement converts a value to an element of an array literal.
func arrayElement(arg interface{}) string {
	switch t := arg.(type) {
	case nil:
		return "NULL"
	case Raw:
		return string(t)
	case string:
		return quoteArrayElement(t)
	case time.Time:
		return quoteArrayElement(t.Format(time.RFC3339Nano))
	case json.RawMessage:
		return quoteArrayElement(string(t))
	case []byte:
		return quoteArrayElement(string(t))
	}

	v := reflect.ValueOf(arg)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return "NULL"
		}
		return arrayElement(v.Elem().Interface())
	case reflect.String:
		return arrayElement(v.String())
	case reflect.Struct, reflect.Map:
		data, _ := json.Marshal(arg)
		return quoteArrayElement(string(data))
	case reflect.Slice, reflect.Array:
		// Nested array (multidimensional)
		return arrayLiteral(v)
	default:
		return fmt.Sprint(arg)
	}
}

var (
	aliasRegexp     = regexp.MustCompile(`(?i)^(.+?)\s+AS\s+(.+)$`)
	aggregateRegexp = regexp.MustCompile(`(?i)^(SUM|AVG|MIN|MAX|COUNT)\((.+)\)$`)
	// Аргумент агрегата с DISTINCT: count(distinct id) — подсчёт уникальных значений
	distinctArgRegexp = regexp.MustCompile(`(?i)^DISTINCT\s+(.+)$`)
	listSplitRegexp   = regexp.MustCompile(`\s*,\s*`)
	orderRegexp       = regexp.MustCompile(`^(\w+)\s*(desc|asc|)$`)
)

// stringList converts a list of fields given as a string ("a, b"), []string
// or []any (as decoded from JSON) to []string.
func stringList(value interface{}) []string {
	switch t := value.(type) {
	case []string:
		return t
	case string:
		return listSplitRegexp.Split(t, -1)
	case []interface{}:
		list := make([]string, 0, len(t))
		for _, v := range t {
			if s, ok := v.(string); ok {
				list = append(list, s)
			}
		}
		return list
	}
	return nil
}

func _parseFields(fields []string) (res string, resArray []string) {

	for i, v := range fields {
		if i != 0 {
			res += ", "
		}

		v = strings.TrimSpace(v)
		alias := ""
		if match := aliasRegexp.FindStringSubmatch(v); match != nil {
			v = strings.TrimSpace(match[1])
			alias = quoteFieldIdentifier(match[2])
		}

		if match := aggregateRegexp.FindStringSubmatch(v); match != nil {
			argument := strings.TrimSpace(match[2])
			// count(distinct id): ключевое слово выносим, поле экранируем как обычно
			distinct := ""
			if m := distinctArgRegexp.FindStringSubmatch(argument); m != nil {
				distinct = "DISTINCT "
				argument = strings.TrimSpace(m[1])
			}
			if argument != "*" {
				argument = quoteFieldIdentifier(argument)
			}
			v = fmt.Sprintf("%s(%s%s)", strings.ToUpper(match[1]), distinct, argument)
		} else {
			v = quoteFieldIdentifier(v)
		}

		res += v
		resArray = append(resArray, v)
		if alias != "" {
			res += " AS " + alias
		}
	}
	return
}

func quoteFieldIdentifier(identifier string) string {
	identifier = strings.TrimSpace(identifier)
	if len(identifier) >= 2 && identifier[0] == '"' && identifier[len(identifier)-1] == '"' {
		identifier = strings.ReplaceAll(identifier[1:len(identifier)-1], `""`, `"`)
	}
	return fmt.Sprintf(`"%s"`, strings.ReplaceAll(identifier, `"`, `""`))
}

func parseFields(fields interface{}) (res string, resArray []string) {
	if list := stringList(fields); len(list) != 0 {
		res, resArray = _parseFields(list)
	}

	if fields == nil || len(resArray) == 0 {
		res = "*"
		resArray = append(resArray, "*")
	}
	return
}

func parseDistinct(distinct interface{}) (res string) {
	if list := stringList(distinct); len(list) != 0 {
		res, _ = _parseFields(list)
	}
	return
}

func parseOrders(orders interface{}) (res string) {
	if orders != nil {
		r := orderRegexp
		switch t := orders.(type) {
		case []string:
			for i, v := range t {
				if r.MatchString(v) {
					matches := r.FindStringSubmatch(v)
					if i != 0 {
						res += ", "
					}
					res += fmt.Sprintf(`"%s" %s`, strings.ReplaceAll(matches[1], `"`, `""`), matches[2])
				}
			}
		case string:
			if r.MatchString(t) {
				matches := r.FindStringSubmatch(t)
				res = fmt.Sprintf(`"%s" %s`, strings.ReplaceAll(matches[1], `"`, `""`), matches[2])
			}
		}
	}
	return
}

func NewWhere(where string, args ...interface{}) string {
	for _, v := range args {
		where = strings.Replace(where, "?", parseValue(v), 1)
	}
	return where
}

func parseWhere(sdb Sdb, table string, fields []string, where interface{}, args []interface{}) (_where string, err error) {
	switch t := where.(type) {
	case string:
		if len(t) >= 2 {
			if t[0] == '[' && t[len(t)-1] == ']' {
				arr := qp.QueryParams{}
				err = arr.Unmarshal([]byte(t))
				if err != nil {
					return
				}

				_where, err = MakeSqlWhereFromApiWhere(sdb, table, fields, arr)
			} else {
				if len(args) != 0 {
					_where = NewWhere(t, args...)
				} else {
					_where = t
				}
			}
		}
	case qp.QueryParams, qp.QueryParam, *qp.QueryParams, *qp.QueryParam:
		_where, err = MakeSqlWhereFromApiWhere(sdb, table, fields, t)
		if err != nil {
			return
		}
	}
	return
}

func parseValue(value interface{}) string {
	if isNilValue(value) {
		return "null"
	}
	return ValueToPostgresValue(value)
}

// isNilValue reports whether value is nil or a nil pointer, map, slice or interface.
func isNilValue(value interface{}) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Map, reflect.Pointer, reflect.UnsafePointer, reflect.Interface, reflect.Slice, reflect.Chan, reflect.Func:
		return v.IsNil()
	}
	return false
}

func parseLimit(limit interface{}) (i int) {
	if limit == nil {
		i = 0
	} else {
		switch v := limit.(type) {
		case int:
			i = v
		case int32:
			i = int(v)
		}
	}
	return
}

func parseOffset(offset interface{}) (i int) {
	if offset == nil {
		i = 0
	} else {
		switch v := offset.(type) {
		case int:
			i = v
		case int32:
			i = int(v)
		}
	}
	return
}

func parseGroupBy(groupBy interface{}) (res string) {
	if list := stringList(groupBy); len(list) != 0 {
		res, _ = _parseFields(list)
	}
	return
}

// parseHaving: a string is SQL written by the developer (use NewWhere for values),
// an object is a condition in filter format and is safe for client input (see ParseHaving).
func parseHaving(having interface{}, args ...interface{}) (string, error) {
	switch t := having.(type) {
	case nil:
		return "", nil
	case string:
		if len(args) != 0 {
			return NewWhere(t, args...), nil
		}
		return t, nil
	default:
		return ParseHaving(t)
	}
}

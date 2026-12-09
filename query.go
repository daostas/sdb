package sdb

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"

	"github.com/jackc/pgx/v5"
)

type (
	query[Out any] struct {
		table            string
		queryType        QueryType
		distinct         interface{}
		fields           interface{}
		orders           interface{}
		where            interface{}
		whereArgs        []interface{}
		limit            interface{}
		offset           interface{}
		groupBy          interface{}
		having           interface{}
		values           map[string]string
		updateValues     map[string]string
		conflict         interface{}
		doNothing        bool
		exclude          bool
		optimizeUpdate   bool
		ignoreNullValues bool
		db               Sdb
	}

	Map           map[string]interface{}
	QueryType     int
	ConflictParam int
	ValuesParam   int
)

var (
	queryTypeMap = map[QueryType]string{
		selectAll:       "SELECT ",
		selectOne:       "SELECT ",
		create:          "INSERT INTO ",
		createSelect:    "INSERT INTO ",
		upsert:          "INSERT INTO ",
		upsertSelectAll: "INSERT INTO ",
		upsertSelectOne: "INSERT INTO ",
		update:          "UPDATE ",
		updateSelectAll: "UPDATE ",
		updateSelectOne: "UPDATE ",
		deleteType:      "DELETE ",
		count:           "SELECT COUNT(%s)",
	}
	queryTypeConst = map[string]map[QueryType]bool{
		"distinct": {
			selectAll: true,
		},
		"fields": {
			selectAll: true,
			selectOne: true,
			count:     true,
		},
		"from": {
			selectAll:  true,
			selectOne:  true,
			deleteType: true,
			count:      true,
		},
		"orders": {
			selectAll: true,
		},
		"where": {
			selectAll:       true,
			selectOne:       true,
			update:          true,
			updateSelectAll: true,
			updateSelectOne: true,
			deleteType:      true,
			count:           true,
			upsert:          true,
			upsertSelectAll: true,
			upsertSelectOne: true,
		},
		"groupBy": {
			selectAll: true,
		},
		"limit": {
			selectAll: true,
			selectOne: true,
		},
		"offset": {
			selectAll: true,
		},
		"values": {
			create:          true,
			createSelect:    true,
			update:          true,
			updateSelectAll: true,
			updateSelectOne: true,
			upsert:          true,
			upsertSelectOne: true,
			upsertSelectAll: true,
		},
		"set": {
			update:          true,
			updateSelectAll: true,
			updateSelectOne: true,
		},
		"returning": {
			createSelect:    true,
			updateSelectAll: true,
			updateSelectOne: true,
			upsertSelectOne: true,
			upsertSelectAll: true,
		},
		"on conflict": {
			upsert:          true,
			upsertSelectOne: true,
			upsertSelectAll: true,
		},
		"set1": {
			upsert:          true,
			upsertSelectAll: true,
			upsertSelectOne: true,
		},
	}
)

const (
	selectAll QueryType = iota
	selectOne
	create
	createSelect
	update
	updateSelectAll
	updateSelectOne
	deleteType
	count
	routine
	upsert
	upsertSelectAll
	upsertSelectOne
)

const (
	DoNothing ConflictParam = iota
	Excluded
)

const (
	IgnoreNullValues ValuesParam = iota
	OptimizeUpdate
)

func (q *query[Out]) setQuery(db Sdb, table any, queryType QueryType) {
	if model, ok := table.(ModelTable); ok {
		q.table = model.Table()
	} else {
		switch t := table.(type) {
		case string:
			q.table = t
		}
	}
	q.db = db
	q.queryType = queryType
}

func (q *query[Out]) setDistinct(distinct interface{}) *query[Out] {
	q.distinct = distinct
	return q
}

func (q *query[Out]) setFields(fields interface{}) *query[Out] {
	q.fields = fields
	return q
}

func (q *query[Out]) setOrders(orders interface{}) *query[Out] {
	q.orders = orders
	return q
}

func (q *query[Out]) setWhere(where interface{}, args ...interface{}) *query[Out] {
	q.where = where
	q.whereArgs = args
	return q
}

func (q *query[Out]) setLimit(limit interface{}) *query[Out] {
	q.limit = limit
	return q
}

func (q *query[Out]) setOffset(offset interface{}) *query[Out] {
	if offset == nil {
		q.offset = 0
	} else {
		switch v := offset.(type) {
		case int:
			q.offset = v
		case int32:
			q.offset = int(v)
		}
	}
	return q
}

func (q *query[Out]) setGroupBy(groupBy interface{}) *query[Out] {
	q.groupBy = groupBy
	return q
}

func (q *query[Out]) setHaving(having interface{}) *query[Out] {
	q.having = having
	return q
}

func (q *query[Out]) setValues(values Map, params ...ValuesParam) *query[Out] {
	if q.values == nil {
		q.values = make(map[string]string)
	}
	q.setValuesParams(params...)

	q._setValues(q.values, values)
	return q
}

func (q *query[Out]) setUpdateValues(updateValues Map, params ...ValuesParam) *query[Out] {
	if q.updateValues == nil {
		q.updateValues = make(map[string]string)
	}

	q._setValues(q.updateValues, updateValues)

	return q
}

func (q *query[Out]) _setValues(dest map[string]string, values Map) {

	for k, value := range values {
		switch reflect.ValueOf(value).Kind() {
		case reflect.Chan, reflect.Func:
			continue
		}
		if isNilValue(value) {
			if !q.ignoreNullValues {
				dest[k] = "null"
			}
			continue
		}
		dest[k] = ValueToPostgresValue(value)
	}
}

func (q *query[Out]) setConflict(conflict interface{}, params ...ConflictParam) *query[Out] {
	q.conflict = conflict
	q.setConflictParams(params...)
	return q
}

func (q *query[Out]) setValuesParams(params ...ValuesParam) *query[Out] {
	for _, v := range params {
		switch v {
		case IgnoreNullValues:
			q.ignoreNullValues = true
		case OptimizeUpdate:
			q.optimizeUpdate = true
		}
	}

	return q
}

func (q *query[Out]) setConflictParams(params ...ConflictParam) *query[Out] {
	for _, v := range params {
		switch v {
		case DoNothing:
			q.doNothing = true
		case Excluded:
			q.exclude = true
		}
	}

	return q
}

func (q *query[Out]) exec() (out Out, err error) {
	query, err := q.getQuery()
	if err != nil {
		return
	}
	if q.db.txErr != nil {
		return out, q.db.txErr
	}
	if q.db.db == nil {
		return out, fmt.Errorf("sdb: database is not connected")
	}

	q.db.logQuery(query)

	ctx, cancel := q.db.queryContext()
	defer cancel()
	switch q.queryType {
	case create, update, deleteType, upsert:
		_, err = q.db.db.Exec(ctx, query)
		err = q.db.handleDatabaseError(timeoutError(ctx, err))
	default:
		var rows pgx.Rows
		rows, err = q.db.db.Query(ctx, query)
		if err == nil {
			if q.queryType == selectOne {
				err = scanFirst(rows, &out)
			} else {
				err = Scan(rows, &out)
			}
			err = q.db.handleScanError(timeoutError(ctx, err))
		} else {
			err = q.db.handleDatabaseError(timeoutError(ctx, err))
		}
	}

	return
}

func (q query[Out]) getQuery() (s string, err error) {
	s = queryTypeMap[q.queryType]

	//Distinct
	if queryTypeConst["distinct"][q.queryType] {
		distinct := parseDistinct(q.distinct)
		if distinct != "" {
			s += fmt.Sprintf("DISTINCT ON (%s) ", distinct)
		}
	}

	//Fields
	fields, fieldsArray := parseFields(q.fields)
	if queryTypeConst["fields"][q.queryType] {
		fields := fields
		if q.queryType == count {
			if fields != "*" {
				fields = fmt.Sprintf("(%s)", fields)
			}
			s = fmt.Sprintf(s+" ", fields)
		} else {
			s += fields + " "
		}
	}

	//From and table name
	if queryTypeConst["from"][q.queryType] {
		s += "FROM "
	}
	s += q.table + " "

	conflict, conflictArray := parseFields(q.conflict)
	//Values
	for round := 0; round < 2; round++ {
		if queryTypeConst["on conflict"][q.queryType] {
			if round == 1 {
				s += fmt.Sprintf("ON CONFLICT (%s) ", conflict)
				if q.doNothing {
					s += "DO NOTHING "
					continue
				}
			}
		} else if round == 1 {
			continue
		}

		if queryTypeConst["values"][q.queryType] {
			i := 0
			if queryTypeConst["set"][q.queryType] || (queryTypeConst["set1"][q.queryType] && round == 1) {

				if round == 1 {
					if q.updateValues != nil {
						q.values = q.updateValues
					}

					var counter = len(q.values)
					for k := range q.values {
						for _, field := range conflictArray {
							if field == fmt.Sprintf(`"%s"`, k) {
								counter--
							}
						}
					}

					if counter == 0 {
						s += "DO NOTHING "
						q.doNothing = true
						continue
					} else {
						s += "DO UPDATE "
					}
				}

				s += "SET "
			valueLoop:
				for _, k := range sortedKeys(q.values) {
					v := q.values[k]
					if round == 1 {
						for _, field := range conflictArray {
							if field == fmt.Sprintf(`"%s"`, k) {
								delete(q.values, k)
								continue valueLoop
							}
						}

						if q.exclude {
							v = fmt.Sprintf(`EXCLUDED."%s"`, k)
						}

					}
					if i != 0 {
						s += ", "
					}
					s += fmt.Sprintf(`"%s" = %s`, k, v)
					i++
				}
				s += " "
			} else {
				var (
					template = "("
					values   = "("
				)
				for _, k := range sortedKeys(q.values) {
					v := q.values[k]
					if i != 0 {
						template += ", "
						values += ", "
					}
					template += fmt.Sprintf(`"%s"`, k)
					values += v
					i++
				}
				template += ")"
				values += ")"
				s += fmt.Sprintf("%s VALUES %s ", template, values)
			}
		}

	}

	//Where
	if queryTypeConst["where"][q.queryType] {
		if q.doNothing {
			return s, nil
		}

		where, err := parseWhere(q.db, q.table, fieldsArray, q.where, q.whereArgs)
		if err != nil {
			return s, err
		}
		if where != "" {
			if q.optimizeUpdate && (queryTypeConst["set"][q.queryType] || queryTypeConst["set1"][q.queryType]) {
				where = fmt.Sprintf("(%s)", where)
			}
			s += "WHERE " + where + " "
		}

		if (queryTypeConst["set"][q.queryType] || queryTypeConst["set1"][q.queryType]) && len(q.values) != 0 && q.optimizeUpdate {
			keys, values := "(", "("
			i := 0
			for _, k := range sortedKeys(q.values) {
				v := q.values[k]
				if q.exclude {
					v = fmt.Sprintf(`EXCLUDED."%s"`, k)
				}

				if i != 0 {
					keys += ", "
					values += ", "
				}

				if queryTypeConst["set1"][q.queryType] {
					keys += fmt.Sprintf(`%s."%s"`, q.table, k)
				} else {
					keys += k
				}

				values += v
				i++
			}
			keys += ")"
			values += ")"

			if where == "" {
				s += "WHERE "
			} else {
				s += "and "
			}

			s += fmt.Sprintf("(%s IS DISTINCT FROM %s) ", keys, values)
		}

	}

	//GroupBy
	if queryTypeConst["groupBy"][q.queryType] {
		if q.groupBy != nil {
			groupBy := parseGroupBy(q.groupBy)
			if groupBy != "" {
				s += "GROUP BY " + groupBy + " "
				having, err := parseHaving(q.having)
				if err != nil {
					return s, err
				}
				if having != "" {
					s += "HAVING " + having + " "
				}
			}
		}

	}

	//Orders
	if queryTypeConst["orders"][q.queryType] {
		orders := parseOrders(q.orders)
		if orders != "" {
			s += "ORDER BY " + orders + " "
		}
	}

	//Limit
	if queryTypeConst["limit"][q.queryType] {
		limit := parseLimit(q.limit)
		if limit != 0 && limit != -1 {
			s += "LIMIT " + strconv.Itoa(limit) + " "
		}
	}

	//Offset
	if queryTypeConst["offset"][q.queryType] {
		offset := parseOffset(q.offset)
		if offset != 0 && offset != -1 {
			s += "OFFSET " + strconv.Itoa(offset) + " "
		}
	}

	//Returning
	if queryTypeConst["returning"][q.queryType] {
		s += "RETURNING " + fields
	}
	return
}

// sortedKeys returns map keys in a stable order, so the same query always produces
// the same SQL text (readable logs, comparable queries). Sorting a handful of
// column names is negligible compared to the query itself.
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

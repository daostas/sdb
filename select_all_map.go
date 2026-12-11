package sdb

type SelectAllMapQuery[Out any] struct {
	query query[Out]
}

// SelectAllMap starts a query on this connection (or on the transaction, if db was returned by Begin).
func (db Sdb) SelectAllMap[Model any](model Model) (q SelectAllMapQuery[[]map[string]interface{}]) {
	q.query.setQuery(db, model, selectAll)
	return
}

// SelectAllMap is the function form of Sdb.SelectAllMap.
//
// Deprecated: use db.SelectAllMap(model).
func SelectAllMap[Model any](db Sdb, model Model) (q SelectAllMapQuery[[]map[string]interface{}]) {
	return db.SelectAllMap(model)
}

func (q SelectAllMapQuery[Out]) Distinct(distinct interface{}) SelectAllMapQuery[Out] {
	q.query.setDistinct(distinct)
	return q
}

func (q SelectAllMapQuery[Out]) Fields(fields interface{}) SelectAllMapQuery[Out] {
	q.query.setFields(fields)
	return q
}

func (q SelectAllMapQuery[Out]) Orders(orders interface{}) SelectAllMapQuery[Out] {
	q.query.setOrders(orders)
	return q
}

func (q SelectAllMapQuery[Out]) Where(where interface{}, args ...interface{}) SelectAllMapQuery[Out] {
	q.query.setWhere(where, args...)
	return q
}

func (q SelectAllMapQuery[Out]) GroupBy(groupBy interface{}) SelectAllMapQuery[Out] {
	q.query.setGroupBy(groupBy)
	return q
}

// Having sets the HAVING condition (applied only together with GroupBy).
// A string is inserted as SQL written by the developer (use NewWhere for values) —
// never pass client input as a string. Client conditions must be passed as an object
// in filter format, e.g. {"count(*)[>]": 1}, which is validated and escaped (see ParseHaving).
func (q SelectAllMapQuery[Out]) Having(having interface{}) SelectAllMapQuery[Out] {
	q.query.setHaving(having)
	return q
}

func (q SelectAllMapQuery[Out]) Limit(limit interface{}) SelectAllMapQuery[Out] {
	q.query.setLimit(limit)
	return q
}

func (q SelectAllMapQuery[Out]) Offset(offset interface{}) SelectAllMapQuery[Out] {
	q.query.setOffset(offset)
	return q
}

func (q SelectAllMapQuery[Out]) Exec() (out Out, err error) {
	out, err = q.query.exec()
	return
}

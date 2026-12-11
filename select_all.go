package sdb

type SelectAllQuery[Out any] struct {
	query query[Out]
}

// SelectAll starts a query on this connection (or on the transaction, if db was returned by Begin).
func (db Sdb) SelectAll[Model ModelTable](model Model) (q SelectAllQuery[[]*Model]) {
	q.query.setQuery(db, model, selectAll)
	return
}

// SelectAll is the function form of Sdb.SelectAll.
//
// Deprecated: use db.SelectAll(model).
func SelectAll[Model ModelTable](db Sdb, model Model) (q SelectAllQuery[[]*Model]) {
	return db.SelectAll(model)
}

func (q SelectAllQuery[Out]) Distinct(distinct interface{}) SelectAllQuery[Out] {
	q.query.setDistinct(distinct)
	return q
}

func (q SelectAllQuery[Out]) Fields(fields interface{}) SelectAllQuery[Out] {
	q.query.setFields(fields)
	return q
}

func (q SelectAllQuery[Out]) Orders(orders interface{}) SelectAllQuery[Out] {
	q.query.setOrders(orders)
	return q
}

func (q SelectAllQuery[Out]) Where(where interface{}, args ...interface{}) SelectAllQuery[Out] {
	q.query.setWhere(where, args...)
	return q
}

func (q SelectAllQuery[Out]) Limit(limit interface{}) SelectAllQuery[Out] {
	q.query.setLimit(limit)
	return q
}

func (q SelectAllQuery[Out]) Offset(offset interface{}) SelectAllQuery[Out] {
	q.query.setOffset(offset)
	return q
}

func (q SelectAllQuery[Out]) GroupBy(groupBy interface{}) SelectAllQuery[Out] {
	q.query.setGroupBy(groupBy)
	return q
}

// Having sets the HAVING condition (applied only together with GroupBy).
// A string is inserted as SQL written by the developer (use NewWhere for values) —
// never pass client input as a string. Client conditions must be passed as an object
// in filter format, e.g. {"count(*)[>]": 1}, which is validated and escaped (see ParseHaving).
func (q SelectAllQuery[Out]) Having(having interface{}) SelectAllQuery[Out] {
	q.query.setHaving(having)
	return q
}

func (q SelectAllQuery[Out]) Exec() (out Out, err error) {
	out, err = q.query.exec()
	return
}

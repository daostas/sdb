package sdb

type SelectOneMapQuery[Out any] struct {
	query query[Out]
}

// SelectOneMap starts a query on this connection (or on the transaction, if db was returned by Begin).
func (db Sdb) SelectOneMap[Model any](model Model) (q SelectOneMapQuery[map[string]interface{}]) {
	q.query.setQuery(db, model, selectOne)
	q.query.setLimit(1)
	return
}

// SelectOneMap is the function form of Sdb.SelectOneMap.
//
// Deprecated: use db.SelectOneMap(model).
func SelectOneMap[Model any](db Sdb, model Model) (q SelectOneMapQuery[map[string]interface{}]) {
	return db.SelectOneMap(model)
}

func (q SelectOneMapQuery[Out]) Fields(fields interface{}) SelectOneMapQuery[Out] {
	q.query.setFields(fields)
	return q
}

func (q SelectOneMapQuery[Out]) Where(where interface{}, args ...interface{}) SelectOneMapQuery[Out] {
	q.query.setWhere(where, args...)
	return q
}

func (q SelectOneMapQuery[Out]) Exec() (out Out, err error) {
	out, err = q.query.exec()
	return
}

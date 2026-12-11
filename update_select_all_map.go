package sdb

type UpdateSelectAllMapQuery[Out any] struct {
	query query[Out]
}

// UpdateSelectAllMap starts a query on this connection (or on the transaction, if db was returned by Begin).
func (db Sdb) UpdateSelectAllMap[Model any](model Model) (q UpdateSelectAllMapQuery[[]map[string]interface{}]) {
	q.query.setQuery(db, model, updateSelectAll)
	return
}

// UpdateSelectAllMap is the function form of Sdb.UpdateSelectAllMap.
//
// Deprecated: use db.UpdateSelectAllMap(model).
func UpdateSelectAllMap[Model any](db Sdb, model Model) (q UpdateSelectAllMapQuery[[]map[string]interface{}]) {
	return db.UpdateSelectAllMap(model)
}

func (q UpdateSelectAllMapQuery[Out]) Fields(fields interface{}) UpdateSelectAllMapQuery[Out] {
	q.query.setFields(fields)
	return q
}

func (q UpdateSelectAllMapQuery[Out]) Values(values Map, params ...ValuesParam) UpdateSelectAllMapQuery[Out] {
	q.query.setValues(values, params...)
	return q
}

func (q UpdateSelectAllMapQuery[Out]) Where(where interface{}, args ...interface{}) UpdateSelectAllMapQuery[Out] {
	q.query.setWhere(where, args...)
	return q
}

func (q UpdateSelectAllMapQuery[Out]) Exec() (out Out, err error) {
	out, err = q.query.exec()
	return
}

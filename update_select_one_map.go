package sdb

type UpdateSelectOneMapQuery[Out any] struct {
	query query[Out]
}

// UpdateSelectOneMap starts a query on this connection (or on the transaction, if db was returned by Begin).
func (db Sdb) UpdateSelectOneMap[Model any](model Model) (q UpdateSelectOneMapQuery[map[string]interface{}]) {
	q.query.setQuery(db, model, updateSelectOne)
	return
}

// UpdateSelectOneMap is the function form of Sdb.UpdateSelectOneMap.
//
// Deprecated: use db.UpdateSelectOneMap(model).
func UpdateSelectOneMap[Model any](db Sdb, model Model) (q UpdateSelectOneMapQuery[map[string]interface{}]) {
	return db.UpdateSelectOneMap(model)
}

func (q UpdateSelectOneMapQuery[Out]) Fields(fields interface{}) UpdateSelectOneMapQuery[Out] {
	q.query.setFields(fields)
	return q
}

func (q UpdateSelectOneMapQuery[Out]) Values(values Map, params ...ValuesParam) UpdateSelectOneMapQuery[Out] {
	q.query.setValues(values, params...)
	return q
}

func (q UpdateSelectOneMapQuery[Out]) Where(where interface{}, args ...interface{}) UpdateSelectOneMapQuery[Out] {
	q.query.setWhere(where, args...)
	return q
}

func (q UpdateSelectOneMapQuery[Out]) Exec() (out Out, err error) {
	out, err = q.query.exec()
	return
}

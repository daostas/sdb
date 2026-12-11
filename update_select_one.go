package sdb

type UpdateSelectOneQuery[Out any] struct {
	query query[Out]
}

// UpdateSelectOne starts a query on this connection (or on the transaction, if db was returned by Begin).
func (db Sdb) UpdateSelectOne[Model ModelTable](model Model) (q UpdateSelectOneQuery[Model]) {
	q.query.setQuery(db, model, updateSelectOne)
	return
}

// UpdateSelectOne is the function form of Sdb.UpdateSelectOne.
//
// Deprecated: use db.UpdateSelectOne(model).
func UpdateSelectOne[Model ModelTable](db Sdb, model Model) (q UpdateSelectOneQuery[Model]) {
	return db.UpdateSelectOne(model)
}

func (q UpdateSelectOneQuery[Out]) Fields(fields interface{}) UpdateSelectOneQuery[Out] {
	q.query.setFields(fields)
	return q
}

func (q UpdateSelectOneQuery[Out]) Values(values Map, params ...ValuesParam) UpdateSelectOneQuery[Out] {
	q.query.setValues(values, params...)
	return q
}

func (q UpdateSelectOneQuery[Out]) Where(where interface{}, args ...interface{}) UpdateSelectOneQuery[Out] {
	q.query.setWhere(where, args...)
	return q
}

func (q UpdateSelectOneQuery[Out]) Exec() (out Out, err error) {
	out, err = q.query.exec()
	return
}

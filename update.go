package sdb

type UpdateQuery[Out any] struct {
	query query[Out]
}

// Update starts a query on this connection (or on the transaction, if db was returned by Begin).
func (db Sdb) Update[Model ModelTable](model Model) (q UpdateQuery[Model]) {
	q.query.setQuery(db, model, update)
	return
}

// Update is the function form of Sdb.Update.
//
// Deprecated: use db.Update(model).
func Update[Model ModelTable](db Sdb, model Model) (q UpdateQuery[Model]) {
	return db.Update(model)
}

func (q UpdateQuery[Out]) Values(values Map, params ...ValuesParam) UpdateQuery[Out] {
	params = append(params, OptimizeUpdate)
	q.query.setValues(values, params...)
	return q
}

func (q UpdateQuery[Out]) Where(where interface{}, args ...interface{}) UpdateQuery[Out] {
	q.query.setWhere(where, args...)
	return q
}

func (q UpdateQuery[Out]) Exec() (err error) {
	_, err = q.query.exec()
	return
}

package sdb

type DeleteQuery[Out any] struct {
	query query[Out]
}

// Delete starts a query on this connection (or on the transaction, if db was returned by Begin).
func (db Sdb) Delete[Model ModelTable](model Model) (q DeleteQuery[Model]) {
	q.query.setQuery(db, model, deleteType)
	return
}

// Delete is the function form of Sdb.Delete.
//
// Deprecated: use db.Delete(model).
func Delete[Model ModelTable](db Sdb, model Model) (q DeleteQuery[Model]) {
	return db.Delete(model)
}

func (q DeleteQuery[Out]) Where(where interface{}, args ...interface{}) DeleteQuery[Out] {
	q.query.setWhere(where, args...)
	return q
}

func (q DeleteQuery[Out]) Exec() (err error) {
	_, err = q.query.exec()
	return
}

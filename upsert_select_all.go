package sdb

type UpsertSelectAllQuery[Out any] struct {
	query query[Out]
}

// UpsertSelectAll starts a query on this connection (or on the transaction, if db was returned by Begin).
func (db Sdb) UpsertSelectAll[Model ModelTable](model Model) (q UpsertSelectAllQuery[[]*Model]) {
	q.query.setQuery(db, model, upsertSelectAll)
	return
}

// UpsertSelectAll is the function form of Sdb.UpsertSelectAll.
//
// Deprecated: use db.UpsertSelectAll(model).
func UpsertSelectAll[Model ModelTable](db Sdb, model Model) (q UpsertSelectAllQuery[[]*Model]) {
	return db.UpsertSelectAll(model)
}

func (q UpsertSelectAllQuery[Out]) Fields(fields interface{}) UpsertSelectAllQuery[Out] {
	q.query.setFields(fields)
	return q
}

func (q UpsertSelectAllQuery[Out]) Values(values Map, params ...ValuesParam) UpsertSelectAllQuery[Out] {
	q.query.setValues(values, params...)
	return q
}

func (q UpsertSelectAllQuery[Out]) Conflict(conflict interface{}, params ...ConflictParam) UpsertSelectAllQuery[Out] {
	q.query.setConflict(conflict, params...)
	return q
}

func (q UpsertSelectAllQuery[Out]) UpdateValues(values Map, params ...ValuesParam) UpsertSelectAllQuery[Out] {
	q.query.setUpdateValues(values, params...)
	return q
}

func (q UpsertSelectAllQuery[Out]) Where(where interface{}, args ...interface{}) UpsertSelectAllQuery[Out] {
	q.query.setWhere(where, args...)
	return q
}

func (q UpsertSelectAllQuery[Out]) Exec() (out Out, err error) {
	_, err = q.query.exec()
	return
}

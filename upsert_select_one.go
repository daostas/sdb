package sdb

type UpsertSelectOneQuery[Out any] struct {
	query query[Out]
}

// UpsertSelectOne starts a query on this connection (or on the transaction, if db was returned by Begin).
func (db Sdb) UpsertSelectOne[Model ModelTable](model Model) (q UpsertSelectOneQuery[Model]) {
	q.query.setQuery(db, model, upsertSelectOne)
	return
}

// UpsertSelectOne is the function form of Sdb.UpsertSelectOne.
//
// Deprecated: use db.UpsertSelectOne(model).
func UpsertSelectOne[Model ModelTable](db Sdb, model Model) (q UpsertSelectOneQuery[Model]) {
	return db.UpsertSelectOne(model)
}

func (q UpsertSelectOneQuery[Out]) Fields(fields interface{}) UpsertSelectOneQuery[Out] {
	q.query.setFields(fields)
	return q
}

func (q UpsertSelectOneQuery[Out]) Values(values Map, params ...ValuesParam) UpsertSelectOneQuery[Out] {
	q.query.setValues(values, params...)
	return q
}

func (q UpsertSelectOneQuery[Out]) Conflict(conflict interface{}, params ...ConflictParam) UpsertSelectOneQuery[Out] {
	q.query.setConflict(conflict, params...)
	return q
}

func (q UpsertSelectOneQuery[Out]) UpdateValues(values Map, params ...ValuesParam) UpsertSelectOneQuery[Out] {
	q.query.setUpdateValues(values, params...)
	return q
}

func (q UpsertSelectOneQuery[Out]) Where(where interface{}, args ...interface{}) UpsertSelectOneQuery[Out] {
	q.query.setWhere(where, args...)
	return q
}

func (q UpsertSelectOneQuery[Out]) Exec() (out Out, err error) {
	out, err = q.query.exec()
	return
}

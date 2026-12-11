package sdb

type SelectOneQuery[Out any] struct {
	query query[Out]
}

// SelectOne starts a query on this connection (or on the transaction, if db was returned by Begin).
func (db Sdb) SelectOne[Model ModelTable](model Model) (q SelectOneQuery[Model]) {
	q.query.setQuery(db, model, selectOne)
	q.query.setLimit(1)
	return
}

// SelectOne is the function form of Sdb.SelectOne.
//
// Deprecated: use db.SelectOne(model).
func SelectOne[Model ModelTable](db Sdb, model Model) (q SelectOneQuery[Model]) {
	return db.SelectOne(model)
}

func (q SelectOneQuery[Out]) Fields(fields interface{}) SelectOneQuery[Out] {
	q.query.setFields(fields)
	return q
}

func (q SelectOneQuery[Out]) Where(where interface{}, args ...interface{}) SelectOneQuery[Out] {
	q.query.setWhere(where, args...)
	return q
}

func (q SelectOneQuery[Out]) Exec() (out Out, err error) {
	out, err = q.query.exec()
	return
}

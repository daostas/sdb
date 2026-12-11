package sdb

type CreateSelectQuery[Out any] struct {
	query query[Out]
}

// CreateSelect starts a query on this connection (or on the transaction, if db was returned by Begin).
func (db Sdb) CreateSelect[Model ModelTable](model Model) (q CreateSelectQuery[Model]) {
	q.query.setQuery(db, model, createSelect)
	return
}

// CreateSelect is the function form of Sdb.CreateSelect.
//
// Deprecated: use db.CreateSelect(model).
func CreateSelect[Model ModelTable](db Sdb, model Model) (q CreateSelectQuery[Model]) {
	return db.CreateSelect(model)
}

func (q CreateSelectQuery[Out]) Fields(fields interface{}) CreateSelectQuery[Out] {
	q.query.setFields(fields)
	return q
}

func (q CreateSelectQuery[Out]) Values(values Map) CreateSelectQuery[Out] {
	q.query.setValues(values)
	return q
}

func (q CreateSelectQuery[Out]) Exec() (out Out, err error) {
	out, err = q.query.exec()
	return
}

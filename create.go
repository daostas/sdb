package sdb

type CreateQuery[Out any] struct {
	query query[Out]
}

// Create starts a query on this connection (or on the transaction, if db was returned by Begin).
func (db Sdb) Create[Model ModelTable](model Model) (q CreateQuery[Model]) {
	q.query.setQuery(db, model, create)
	return
}

// Create is the function form of Sdb.Create.
//
// Deprecated: use db.Create(model).
func Create[Model ModelTable](db Sdb, model Model) (q CreateQuery[Model]) {
	return db.Create(model)
}

func (q CreateQuery[Out]) Values(values Map) CreateQuery[Out] {
	q.query.setValues(values)
	return q
}

func (q CreateQuery[Out]) Exec() (err error) {
	_, err = q.query.exec()
	return
}

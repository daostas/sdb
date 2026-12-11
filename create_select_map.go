package sdb

type CreateSelectMapQuery[Out any] struct {
	query query[Out]
}

// CreateSelectMap starts a query on this connection (or on the transaction, if db was returned by Begin).
func (db Sdb) CreateSelectMap[Model any](model Model) (q CreateSelectMapQuery[map[string]interface{}]) {
	q.query.setQuery(db, model, createSelect)
	return
}

// CreateSelectMap is the function form of Sdb.CreateSelectMap.
//
// Deprecated: use db.CreateSelectMap(model).
func CreateSelectMap[Model any](db Sdb, model Model) (q CreateSelectMapQuery[map[string]interface{}]) {
	return db.CreateSelectMap(model)
}

func (q CreateSelectMapQuery[Out]) Fields(fields interface{}) CreateSelectMapQuery[Out] {
	q.query.setFields(fields)
	return q
}

func (q CreateSelectMapQuery[Out]) Values(values Map) CreateSelectMapQuery[Out] {
	q.query.setValues(values)
	return q
}

func (q CreateSelectMapQuery[Out]) Exec() (out Out, err error) {
	out, err = q.query.exec()
	return
}

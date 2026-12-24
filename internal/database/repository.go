package database

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository[Model any, UpdateModel WithParseForUpdate] struct {
	table string
}

func NewRepository[Model any, UpdateModel WithParseForUpdate](table string) Repository[Model, UpdateModel] {
	return Repository[Model, UpdateModel]{
		table: table,
	}
}

func (repo Repository[Model, UpdateModel]) Query(tx *gorm.DB) gorm.ChainInterface[Model] {
	return repo.query(tx).Scopes()
}

func (repo Repository[Model, UpdateModel]) query(tx *gorm.DB) gorm.CreateInterface[Model] {
	return GetRepo[Model](tx).Table(repo.table)
}

func (repo Repository[Model, UpdateModel]) FindOne(
	ctx context.Context,
	query gorm.ChainInterface[Model],
) (Model, error) {
	q := query
	if query == nil {
		q = repo.Query(nil)
	}

	items, err := repo.FindAll(ctx, q)
	if err != nil {
		var zero Model
		return zero, err
	}

	if len(items) < 1 {
		var zero Model
		return zero, nil
	}

	return items[0], nil
}

func (repo Repository[Model, UpdateModel]) FindAll(
	ctx context.Context,
	query gorm.ChainInterface[Model],
) ([]Model, error) {
	q := query
	if query == nil {
		q = repo.Query(nil)
	}

	items, err := q.Find(ctx)
	if err != nil {
		return nil, CreateGromError(err)
	}

	return items, nil
}

func (repo Repository[Model, UpdateModel]) Create(
	ctx context.Context,
	l Model,
	tx *gorm.DB,
) (Model, error) {
	if err := repo.query(tx).Create(ctx, &l); err != nil {
		var zero Model
		return zero, CreateGromError(err)
	}

	return l, nil
}

func (repo Repository[Model, UpdateModel]) Update(
	ctx context.Context,
	query gorm.ChainInterface[Model],
	l UpdateModel,
	hasReturn bool,
) ([]Model, error) {
	toUpdate := l.ParseForUpdate()

	assignments := make([]clause.Assigner, 0, len(toUpdate))

	for key, val := range toUpdate {
		assignments = append(assignments, clause.Assignment{
			Column: clause.Column{Name: key},
			Value:  val,
		})
	}

	q := query
	if query == nil {
		q = repo.Query(nil)
	}

	_, e := q.Set(assignments...).Update(ctx)

	if e != nil {
		return nil, CreateGromError(e)
	}

	if !hasReturn {
		return nil, nil
	}

	records, err := repo.FindAll(ctx, q)
	if err != nil {
		return nil, err
	}

	return records, nil
}

func (repo Repository[Model, UpdateModel]) UpdateById(
	ctx context.Context,
	id int,
	l UpdateModel,
	query gorm.ChainInterface[Model],
	hasReturn bool,
) (Model, error) {
	q := query
	if query == nil {
		q = repo.Query(nil)
	}

	q = q.Where("id = ?", id)

	r, e := repo.Update(ctx, q, l, hasReturn)

	var zero Model

	if e != nil {
		return zero, e
	}

	if !hasReturn {
		return zero, nil
	}

	if len(r) < 1 {
		return zero, nil
	}

	return r[0], nil
}

func (repo Repository[Model, UpdateModel]) DeleteById(
	ctx context.Context,
	id int,
	query gorm.ChainInterface[Model],
) error {
	q := query
	if query == nil {
		q = repo.Query(nil)
	}

	if _, err := q.Where("id = ?", id).Delete(ctx); err != nil {
		return CreateGromError(err)
	}

	return nil
}

func (repo Repository[Model, UpdateModel]) FindOneById(
	ctx context.Context,
	id int,
	query gorm.ChainInterface[Model],
) (Model, error) {
	q := query
	if query == nil {
		q = repo.Query(nil)
	}

	q = q.Where("id = ?", id)

	r, e := repo.FindAll(ctx, q)

	var zero Model

	if e != nil {
		return zero, e
	}

	if len(r) < 1 {
		return zero, nil
	}

	return r[0], nil
}

func (repo Repository[Model, UpdateModel]) Paginate(
	ctx context.Context,
	query gorm.ChainInterface[Model],
	page int,
	size int,
) (Paginated[Model], error) {
	q := query
	if query == nil {
		q = repo.Query(nil)
	}

	count, countErr := q.Count(ctx, "*")
	if countErr != nil {
		return Paginated[Model]{}, CreateGromError(countErr)
	}

	rows, findErr := q.Order(repo.table + ".id").Limit(size).Offset((page - 1) * size).Find(ctx)
	if findErr != nil {
		return Paginated[Model]{}, CreateGromError(findErr)
	}

	return Paginated[Model]{Rows: rows, Count: count}, nil
}

func (repo Repository[Model, UpdateModel]) Delete(
	ctx context.Context,
	query gorm.ChainInterface[Model],
) (int, error) {
	if query == nil {
		return 0, ErrDeleteWithoutConditions
	}

	deleted, err := query.Delete(ctx)
	if err != nil {
		return 0, CreateGromError(err)
	}

	return deleted, nil
}

type Paginated[Model any] struct {
	Rows  []Model
	Count int64
}

type WithParseForUpdate interface {
	ParseForUpdate() map[string]any
}

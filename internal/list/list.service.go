package list

import (
	"context"

	"a.com/test/internal/database"
	errorx "a.com/test/internal/httpx/errors"
)

func ReadAllListService(ctx context.Context) ([]List, errorx.HandledError) {
	query := ListRepository.Query(nil).Order("id").Joins(database.LeftJoin("Item"), nil)
	r, e := ListRepository.FindAll(ctx, query)
	if e != nil {
		return nil, errorx.DatabaseError(e)
	}

	return r, errorx.HandledError{}
}

func SaveListService(ctx context.Context, dto CreateListDto) (List, errorx.HandledError) {
	r, e := ListRepository.Create(
		ctx,
		List{
			Title:  dto.Title,
			Status: ListStatusCreated,
		},
		nil,
	)

	if e != nil {
		return List{}, errorx.DatabaseError(e)
	}

	return r, errorx.HandledError{}
}

func UpdateListService(ctx context.Context, dto UpdateListDto) ([]List, errorx.HandledError) {
	tx := database.GetTradtionalRepo(nil).Begin()
	query := ListRepository.Query(tx).Where("id", 2)
	r, e := ListRepository.Update(
		ctx,
		query,
		UpdateList(dto),
		true,
	)

	if e != nil {
		return nil, errorx.DatabaseError(e)
	}

	return r, errorx.HandledError{}
}

func UpdateListByIdService(ctx context.Context, id int, dto UpdateListDto) (List, errorx.HandledError) {
	r, e := ListRepository.UpdateById(
		ctx,
		id,
		UpdateList(dto),
		nil,
		true,
	)

	if e != nil {
		return List{}, errorx.DatabaseError(e)
	}

	return r, errorx.HandledError{}
}

func DeleteListService(ctx context.Context, id int) errorx.HandledError {
	e := ListRepository.DeleteById(ctx, id, nil)
	if e != nil {
		return errorx.DatabaseError(e)
	}
	return errorx.HandledError{}
}

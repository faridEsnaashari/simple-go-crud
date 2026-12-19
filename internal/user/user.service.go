package user

import (
	"context"

	"a.com/test/internal/database"
	errorx "a.com/test/internal/httpx/errors"
	"a.com/test/internal/models"
)

func (module *Module) FindRelatedUsersService(
	ctx context.Context,
	user models.User,
) ([]models.User, *errorx.HandledError) {
	query := models.UserRelationRepository.
		Query(nil).
		Where("user_id = ?", user.ID).
		Joins(database.InnerJoin("Related"), nil)

	r, e := models.UserRelationRepository.FindAll(ctx, query)

	if e != nil {
		return nil, errorx.DatabaseError(e)
	}

	var result []models.User
	for _, d := range r {
		result = append(result, *d.Related)
	}

	result = append(result, user)

	return result, nil
}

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

func (module *Module) ResolveTargetUserIdService(
	ctx context.Context,
	requestedUserId *int,
	user models.User,
) (int, *errorx.HandledError) {
	if requestedUserId == nil || *requestedUserId == 0 || *requestedUserId == user.ID {
		return user.ID, nil
	}

	query := models.UserRelationRepository.
		Query(nil).
		Where("user_id = ? AND related_to = ?", user.ID, *requestedUserId)

	relation, e := models.UserRelationRepository.FindOne(ctx, query)
	if e != nil {
		return 0, errorx.DatabaseError(e)
	}

	if relation.ID == 0 {
		return 0, errorx.ForbiddenError("user-not-related")
	}

	return *requestedUserId, nil
}

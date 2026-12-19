package models

import "a.com/test/internal/database"

var UserRelationRepository = database.NewRepository[UserRelation, UpdateUserRelation]("user_relations")

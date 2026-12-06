package models

import "a.com/test/internal/database"

var UserRepository = database.NewRepository[User, UpdateUser]("users")

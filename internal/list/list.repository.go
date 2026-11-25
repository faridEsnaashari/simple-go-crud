package list

import "a.com/test/internal/database"

var ListRepository = database.NewRepository[List, UpdateList]("lists")

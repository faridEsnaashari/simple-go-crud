package item

import "a.com/test/internal/database"

var ItemRepository = database.NewRepository[Item, UpdateItem]("items")

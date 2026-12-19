package models

import "a.com/test/internal/database"

var UnitRepository = database.NewRepository[Unit, UpdateUnit]("units")

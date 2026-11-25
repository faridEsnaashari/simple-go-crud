package database

import "gorm.io/gorm/clause"

func LeftJoin(Association string) clause.JoinTarget {
	return clause.JoinTarget{Association: "Item", Type: clause.LeftJoin}
}

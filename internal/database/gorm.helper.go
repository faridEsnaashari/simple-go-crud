package database

import "gorm.io/gorm/clause"

func LeftJoin(association string) clause.JoinTarget {
	return clause.JoinTarget{Association: association, Type: clause.LeftJoin}
}

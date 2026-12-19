package database

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func LeftJoin(association string) clause.JoinTarget {
	return clause.JoinTarget{Association: association, Type: clause.LeftJoin}
}

func RightJoin(association string) clause.JoinTarget {
	return clause.JoinTarget{Association: association, Type: clause.RightJoin}
}

func InnerJoin(association string) clause.JoinTarget {
	return clause.JoinTarget{Association: association, Type: clause.InnerJoin}
}

func JoinSelect(selects ...string) func(db gorm.JoinBuilder, joinTable, curTable clause.Table) error {
	return func(db gorm.JoinBuilder, _, _ clause.Table) error {
		db.Select(selects...)
		return nil
	}
}

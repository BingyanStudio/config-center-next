package model

import (
	"github.com/BingyanStudio/config-center-next/internal/config"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type QueryFilter struct {
	Where  map[string]any
	Order  map[string]bool // false for ASC, true for DESC
	Offset int
	Limit  int
}

func BuildQuery[T any](db *gorm.DB, f QueryFilter) gorm.ChainInterface[T] {
	res := gorm.G[T](db).Offset(f.Offset).Limit(f.Limit)
	for field, value := range f.Where {
		res = res.Where(field+" = ?", value)
	}
	for field, isDesc := range f.Order {
		if isDesc {
			res = res.Order(field + " DESC")
		} else {
			res = res.Order(field + " ASC")
		}
	}
	return res
}

func init() {
	err := InitDB(config.C.DSN)
	if err != nil {
		logrus.Fatal(err)
	}
}

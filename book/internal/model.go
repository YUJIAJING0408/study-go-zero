package internal

import "gorm.io/gorm"

/*
@Date:
@Auth: YUJIAJING
@Desp:
*/

type Book struct {
	gorm.Model
	Name  string
	Price float64
}

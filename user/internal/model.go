package internal

import "gorm.io/gorm"

/*
@Date:
@Auth: YUJIAJING
@Desp:
*/

type User struct {
	gorm.Model
	UserID   int64
	UserName string
	Password string
}

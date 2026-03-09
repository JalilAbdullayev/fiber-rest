package database

import (
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	db, err := gorm.Open(sqlite.Open("todo-app.db"))

	if err != nil {
		fmt.Println("Database connection error.", err)
	}

	DB = db

	fmt.Println("Database connected")
}

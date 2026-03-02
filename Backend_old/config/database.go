package config

import (
	"database/sql"

	_ "assets/mysql"
)

func Default() (*sql.DB, error) {
	db, err := sql.Open("mysql", "root:P@ssw0rd@tcp(172.18.135.223)/briperment")

	return db, err
}

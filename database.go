package golangdatabase

import (
	"database/sql"
	"time"
)

func GetConnection() *sql.DB {
	/*
		Problem of time.Time Parsing
		By default, the MySQL driver queries data types like DATE, TIME, DATETIME, and TIMESTAMP as []byte/[]uint8.
		While we could manually convert these values to strings and then parse them into time.Time, that approach is cumbersome.
		Fortunately, we don’t need to handle this manually—the MySQL driver can do it for us by adding the parameter parseTime=true to the connection string.
	*/

	db, err := sql.Open("mysql", "root@tcp(localhost:3306)/golang_database?parseTime=true")
	if err != nil {
		panic(err)
	}

	// set connection pool
	db.SetMaxIdleConns(10)
	db.SetMaxOpenConns(100)
	db.SetConnMaxIdleTime(5 * time.Minute)
	db.SetConnMaxLifetime(60 * time.Minute)

	return db
}
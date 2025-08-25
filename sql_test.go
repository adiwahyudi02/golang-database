package golangdatabase

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"
)

func TestExecSql (t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	script := "insert into customer(id, name) values('doe', 'Doe')"
	_, err := db.ExecContext(ctx, script)
	if err != nil {
		panic(err)
	}

	fmt.Println("Success insert data into customer")
}

func TestQuerySql (t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	script := "select id, name from customer"
	rows, err := db.QueryContext(ctx, script)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, name string
		err := rows.Scan(&id, &name)
		if err != nil {
			panic(err)
		}
		fmt.Println(id, name)
	}
}

func TestDataTypeMapping (t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	script := "select id, name, email, balance, rating, birth_date, married, created_at from buyer"
	rows, err := db.QueryContext(ctx, script)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			id, name string
			email sql.NullString // nullable
			balance int32
			rating float64
			birthDate sql.NullTime // nullable
			createdAt time.Time
			married bool
		)

		/*
			Problem of time.Time Parsing
			By default, the MySQL driver queries data types like DATE, TIME, DATETIME, and TIMESTAMP as []byte/[]uint8.
			While we could manually convert these values to strings and then parse them into time.Time, that approach is cumbersome.
			Fortunately, we don’t need to handle this manually—the MySQL driver can do it for us by adding the parameter parseTime=true to the connection string.
		*/

		/*
			Problem with nullable values
			By default, the MySQL driver does not handle nullable data types properly.
			Fortunately, the database/sql package provides built-in types to safely handle nullable values.
		*/

		err := rows.Scan(&id, &name, &email, &balance, &rating, &birthDate, &married, &createdAt)
		if err != nil {
			panic(err)
		}

		fmt.Println("id:", id)
		fmt.Println("name:", name)
		if email.Valid {
			fmt.Println("email:", email.String)
		}
		fmt.Println("balance:", balance)
		fmt.Println("rating:", rating)
		if birthDate.Valid {
			fmt.Println("birthDate:", birthDate.Time)
		}
		fmt.Println("married:", married)
		fmt.Println("createdAt:", createdAt)
		fmt.Println("---------------")
	}

}


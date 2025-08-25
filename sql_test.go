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

func TestSqlInjection (t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	// this will success, even though the username and password is wrong
	username := "admin'; #"
	password := "salah"

	// This is prone to SQL injection attacks, because we can manipulate the username and password parameters,
	// to solve this problem, we can use prepared statements on the Exec or Query
	script := "select username from user where username='" + username + "' and password='" + password + "' limit 1"

	rows, err := db.QueryContext(ctx, script)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	if rows.Next() {
		var username string
		err := rows.Scan(&username)
		if err != nil {
			panic(err)
		}
		fmt.Println("Success login as", username)
	} else {
		fmt.Println("Failed login")
	}
}

func TestSqlInjectionSafely (t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	// this will fail, because the username and password is escaped via the parameter
	username := "admin'; #"
	password := "salah"

	script := "select username from user where username = ? and password = ? limit 1"

	rows, err := db.QueryContext(ctx, script, username, password)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	if rows.Next() {
		var username string
		err := rows.Scan(&username)
		if err != nil {
			panic(err)
		}
		fmt.Println("Success login as", username)
	} else {
		fmt.Println("Failed login")
	}
}

func TestExecSqlParameter (t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	id := "fulan; DROP TABLE customer; #"
	name := "Fulan"

	script := "insert into customer(id, name) values(?, ?)"
	_, err := db.ExecContext(ctx, script, id, name)
	if err != nil {
		panic(err)
	}

	fmt.Println("Success insert data into customer")
}

func TestAutoIncrement (t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	email := "adi@example.com"
	comment := "Comment test"

	script := "insert into comments(email, comment) values(?, ?)"
	result, err := db.ExecContext(ctx, script, email, comment)
	if err != nil {
		panic(err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		panic(err)
	}

	fmt.Println("Success insert data into comments with id", id)
}

/*
	Query or Exec with Parameters

	- When we use Query or Exec with parameters, internally they rely 
	  on prepared statements.
	- The process is: first the statement is prepared, then the 
	  parameters are bound and executed.
	- This is convenient when running single queries, but sometimes 
	  we want to perform the same operation multiple times with 
	  different parameters (e.g., bulk inserts).
	- In such cases, it’s more efficient to create and reuse a 
	  prepared statement manually rather than relying on Query or Exec.

	Prepare Statement

	- A prepared statement is tied to a specific database connection.  
	- Once prepared, the same statement can be executed multiple times 
	  with different parameters, using the same connection.
	- This makes execution faster and more efficient since the 
	  preparation step only happens once.
	- If we only use Query or Exec with parameters, we cannot guarantee 
	  the same connection will be reused. As a result, the statement 
	  may be re-prepared multiple times, even for the same SQL.
	- To create a prepared statement, use:
	      db.PrepareContext(ctx, sql)
	- Prepared statements are represented by the `*sql.Stmt` struct.
	- Like other SQL resources, a statement must be closed with Close() 
	  when no longer needed.
*/

func TestPrepareStatement (t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	script := "insert into comments(email, comment) values(?, ?)"
	statement, err := db.PrepareContext(ctx, script)
	if err != nil {
		panic(err)
	}
	defer statement.Close()

	for i := range 10 {
		email := fmt.Sprintf("email-%d@example.com", i)
		comment := fmt.Sprintf("Comment test %d", i)

		result, err := statement.ExecContext(ctx, email, comment)
		if err != nil {
			panic(err)
		}

		id, err := result.LastInsertId()
		if err != nil {
			panic(err)
		}

		fmt.Println("Success insert data into comments with id", id)
	}
}

/*
  Transactions in Go

  - By default, all SQL commands executed in Go are automatically committed 
    to the database (auto-commit).
  - However, we can use transactions so that SQL commands are not immediately committed. 
    This gives us control to either commit or rollback later.
  - To start a transaction, we use the function `DB.Begin()`, which returns 
    a `Tx` struct representing the transaction.
  - The `Tx` struct is then used instead of `DB` to execute queries. 
    Most functions available in `DB` are also available in `Tx`, 
    such as `Exec`, `Query`, or `Prepare`.
  - After finishing all operations within the transaction, 
    we can call `Tx.Commit()` to permanently save the changes, 
    or `Tx.Rollback()` to undo them.
*/

func TestTransaction(t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	tx, err := db.Begin()
	if err != nil {
		panic(err)
	}

	// do transaction

	script := "insert into comments(email, comment) values(?, ?)"
	for i := range 10 {
		email := fmt.Sprintf("email-%d@example.com", i)
		comment := fmt.Sprintf("Comment test %d", i)

		result, err := tx.ExecContext(ctx, script, email, comment)
		if err != nil {
			panic(err)
		}

		id, err := result.LastInsertId()
		if err != nil {
			panic(err)
		}

		fmt.Println("Success insert data into comments with id", id)
	}

	err = tx.Rollback()
	if err != nil {
		panic(err)
	}
}
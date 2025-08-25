package golangdatabase

import (
	"context"
	"fmt"
	"testing"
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


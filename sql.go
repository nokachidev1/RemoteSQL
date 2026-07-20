package main

import (
	"bufio"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Parse command-line flags
	dbname := flag.String("db", "hello.sqlite", "database file name")
	query := flag.String("query", "", "SQL query to execute (non-interactive mode)")
	flag.Parse()

	// Connect to database
	db, err := sql.Open("sqlite3", *dbname)
	if err != nil {
		fmt.Printf("Error opening database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		fmt.Printf("Error connecting to database: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Connected to database: %s\n", *dbname)

	// Non-interactive mode: execute query and exit
	if *query != "" {
		executeQuery(db, *query)
		return
	}

	// Interactive mode: read queries from stdin
	fmt.Println("SQL Controller - Type 'exit' to quit, 'help' for commands")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("sql> ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		if strings.ToLower(input) == "exit" {
			fmt.Println("Goodbye!")
			break
		}

		if strings.ToLower(input) == "help" {
			showHelp()
			continue
		}

		executeQuery(db, input)
	}
}

func executeQuery(db *sql.DB, query string) {
	// Determine query type
	queryType := strings.ToUpper(strings.Fields(query)[0])

	if queryType == "SELECT" {
		rows, err := db.Query(query)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		defer rows.Close()

		// Get column names
		columns, err := rows.Columns()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		fmt.Println(strings.Join(columns, " | "))
		fmt.Println(strings.Repeat("-", 50))

		// Read rows
		for rows.Next() {
			values := make([]interface{}, len(columns))
			valuePtrs := make([]interface{}, len(columns))
			for i := range columns {
				valuePtrs[i] = &values[i]
			}

			err := rows.Scan(valuePtrs...)
			if err != nil {
				fmt.Printf("Error scanning row: %v\n", err)
				continue
			}

			for i := range columns {
				var v interface{}
				val := values[i]
				b, ok := val.([]byte)
				if ok {
					v = string(b)
				} else {
					v = val
				}
				fmt.Printf("%v", v)
				if i < len(columns)-1 {
					fmt.Print(" | ")
				}
			}
			fmt.Println()
		}
	} else {
		// INSERT, UPDATE, DELETE, CREATE, etc.
		result, err := db.Exec(query)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		rowsAffected, err := result.RowsAffected()
		if err == nil {
			fmt.Printf("Rows affected: %d\n", rowsAffected)
		}
	}
}

func showHelp() {
	fmt.Println(`
Commands:
  SELECT ... - Query data from database
  INSERT ... - Add new data
  UPDATE ... - Modify existing data
  DELETE ... - Remove data
  CREATE ... - Create tables
  DROP ...   - Delete tables
  .schema    - Show database schema
  exit       - Exit the program
  help       - Show this message
`)
}

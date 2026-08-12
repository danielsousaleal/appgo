package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"
	_ "github.com/ncruces/go-sqlite3/driver"
)

type User struct {
	ID int
	Nome string
	Email string
	Status string
	Created time.Time
}

type Dependent struct {
	ID int
	User int
	Name string
	Kind string
	Brith time.Time
}

func main() {
	db, err := sql.Open("sqlite3", "banco.db")

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	db.Exec(`
	CREATE TABLE IF NOT EXISTS users (
		id      INTEGER PRIMARY KEY AUTOINCREMENT,
		name    TEXT    NOT NULL,
		email   TEXT    NOT NULL UNIQUE,
		status  TEXT    NOT NULL DEFAULT 'active'
						CHECK (status IN ('active','inactive')),
		created TEXT    NOT NULL
	);

	CREATE TABLE IF NOT EXISTS dependents (
		id     INTEGER PRIMARY KEY AUTOINCREMENT,
		user   INTEGER NOT NULL REFERENCES users(id),
		name   TEXT    NOT NULL,
		kind   TEXT    NOT NULL
					CHECK (kind IN ('spouse','child','parent','other')),
		birth  TEXT    NOT NULL
	);

	`)



	scanner := bufio.NewScanner(os.Stdin)
	for {
		comandos := []string{"help", "?", "exit", "ajuda"}
		fmt.Print("appname>")

		if !scanner.Scan() {
			fmt.Println("error: unable to read line")
			break
		}

		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "reading standard input:", err)
			break
		}
		input := scanner.Text()
		if input == "exit" {
			break
		}
		help := "help"
		ajuda := "ajuda"
		interogacao := "?"
		if input == help || input == ajuda || input == interogacao {
			fmt.Println(`The following commands are available:

.				Commands in this context:
?              - Displays a list of commands.
help           - Displays a list of commands.
exit           - Exits the program.
user           - Changes to the 'user' context.
dependent      - Changes to the 'dependent' context.`)

			continue
		}

		if input != comandos[0] {
			fmt.Println("Comando desconhecido")
			continue
		}

	}
}

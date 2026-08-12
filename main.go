package main

import (
	"bufio"
	"fmt"
	"os"
	"ncruces/go-sqlite3/driver"
	"ncruces/go-sqlite3/embed"
)

func main() {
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

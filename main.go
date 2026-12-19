package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/YF00789/advp/bank"
	"github.com/YF00789/advp/company"
	"github.com/YF00789/advp/library"
	"github.com/YF00789/advp/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()
	acc := bank.NewBankAccount("KZ001", "Student")

	for {
		fmt.Println("\nMain Menu")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}
		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			lib.RunMenu(scanner)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			acc.RunMenu(scanner)
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}

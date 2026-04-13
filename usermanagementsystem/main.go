package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
)

type User struct {
	Name string `validate:"min=2"`
	Age  int    `validate:"required,gte=0"`
}

var validateData = validator.New()

func (u *User) createNewUser(scanner *bufio.Scanner) bool {
	var err error
	fmt.Println("Enter your name: ")
	scanner.Scan()
	u.Name = scanner.Text()

	if strings.EqualFold(u.Name, "exit") {
		return false
	}

	if err = validateData.StructPartial(u,"Name");err!=nil{
		fmt.Printf("\n%v",err)
		return false
	}

	fmt.Println("Enter ur age: ")
	scanner.Scan()
	ageStr := scanner.Text()
	u.Age, err = strconv.Atoi(ageStr)
	if err!=nil{
		fmt.Println("Age must be int")
	}

	if err=validateData.StructPartial(u,"Age"); err!=nil{
		fmt.Printf("%v",err)
		return false
	}

	return true
}

// func (u User) ValidateStruct() error {
// 	return validateData.Struct(u)
// }

func (u User) printData() {
	fmt.Printf("My name is %v and age is %v", u.Name, u.Age)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	user := User{}

	ok := user.createNewUser(scanner)
	if !ok {
		return
	}

	// if err := user.ValidateStruct(); err != nil {
	// 	fmt.Printf("Error: %v", err)
	// }


	user.printData()
}

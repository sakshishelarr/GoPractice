package main

import (
	"fmt"
	"io"
)

type employee struct {
	name   string
	age    int
	salary int
}

type address struct {
	street string
	city   string
}
func(e employee) printEmployee(a address){
	fmt.Printf("\nName: %v \nAge: %v \nSalary: %v\n",e.name,e.age,e.salary)
	a.printAdd()
}

func (a address) printAdd() {
	fmt.Printf("Addrress: %v, %v",a.city, a.street)
}

func findError(err error) {
	if err != nil {
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			fmt.Println("Input finished/ input ended abruptly; ", err)
		} else {
			fmt.Println("Error reading input: ", err)
		}
	}
}

func main() {
	emp1 := employee{}
	addr1 := address{}

	var err error

	fmt.Println("Enter name: ")
	_, err = fmt.Scan(&emp1.name)
	findError(err)

	fmt.Println("Enter age: ")
	_, err= fmt.Scan(&emp1.age)
	findError(err)

	fmt.Println("Enter salary: ")
	_, err= fmt.Scan(&emp1.salary)
	findError(err)

	fmt.Println("Enter street")
	_, err= fmt.Scan(&addr1.street)
	findError(err)

	fmt.Println("Enter city: ")
	_, err= fmt.Scan(&addr1.city)
	findError(err)

	emp1.printEmployee(addr1)

}

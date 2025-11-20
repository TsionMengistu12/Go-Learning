package main

import "fmt"

func main() {

	const confName = "GO CONFERENCE"
	const ticketNum = 50

	var remTicket uint = 50
	var bookings = [50]string{}

	fmt.Printf(" Welcome to our %v application \n", confName)
	fmt.Printf(" We have %v tickets remaining tickets are %v ", ticketNum, remTicket)
	fmt.Println(" Get your tickets here to attend ")

	// we assign the types along with the variables
	// we use %T to print the type of the variable

	var firstName string
	var lastName string
	var email string
	var userTickets uint

	fmt.Println("Enter your first name: ")
	fmt.Scan(&firstName)

	fmt.Println("Enter your last name: ")
	fmt.Scan(&lastName)

	fmt.Println("Enter your email: ")
	fmt.Scan(&email)

	fmt.Println("Enter number of tickets: ")
	fmt.Scan(&userTickets)

	remTicket = remTicket - userTickets
	bookings[0] = firstName + " " + lastName

	fmt.Printf("The whole array %v \n", bookings)
	fmt.Printf(" the first value %v \n", bookings[0])

	// array type in go is the size and the type we declared the contents to be
	fmt.Printf(" the type of the array %T\n ", bookings)
	fmt.Printf("Array length %v \n", len(bookings))

	fmt.Printf("Dear user %v %v you have booked %v tickets you will recieve a comformation email at %v \n", firstName, lastName, userTickets, email)
	fmt.Printf(" %v Tickets remaining for %v \n", confName, remTicket)

	// arrays in Go have fixed size and can only store similar data types
	// for dynamic array sizes we use Slices they are abstraction of an array,
	// more flexiable and powerful they are index based and have a size but can resize when needed

}

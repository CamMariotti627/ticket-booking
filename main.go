// Bison Up Conference ticket booking: command line form

package main

import (
	"bufio"   //reads whole lines w_
	"fmt"     //printing
	"os"      //os.stdin =keybrd
	"strconv" //text-> number
	"strings" //trim _ search txt
)

const conferenceName = "Bison Up Conference"
const conferenceTickets = 50

// booking is one customer's reservation
type Booking struct {
	FirstName string
	LastName  string
	Email     string
	Tickets   int
}

var scanner = bufio.NewScanner(os.Stdin)

// one shared line reader

// prompt shows label, reads one line, trims spaces
// 2nd return val (ok) is false when input has ended

func prompt(label string) (string, bool) {
	fmt.Print(label)
	if !scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}

//isValidEmail requires exactly 1 @ w text on both sides
//basic check can also req .com/org/edu etc

func isValidEmail(email string) bool {
	at := strings.Index(email, "@")          //posit of @ -1 ifno
	return strings.Count(email, "@") == 1 && //exact 1@
		at > 0 && //something before it
		at < len(email)-1 //something after it
}

// validate checks every field returns ticket count & error msg

func validate(first, last, email, ticketText string, remaining int) (int, string) {
	if first == "" || last == "" {
		return 0, "First and last name required."
	}
	if !isValidEmail(email) {
		return 0, "Enter valid email address (name@example.com)."
	}
	tickets, err := strconv.Atoi(ticketText)
	if err != nil {
		return 0, "Ticket quantity must be whole number."
	}
	if tickets <= 0 {
		return 0, "Ticket quantity must be at least 1."
	}
	if tickets > remaining {
		return 0, fmt.Sprintf("Only %d tickets remain.", remaining)
	}
	return tickets, ""
}

// printWelcome shows conference name/3sessions/availtx

func printWelcome(sessions [3]string, remaining int) {
	fmt.Printf("Welcome to the %s!\n", conferenceName)
	fmt.Println("Sessions:")
	for i, session := range sessions {
		fmt.Printf(" %d. %s\n", i+1, session)
	}
	fmt.Printf("Available tickets: %d\n\n", remaining)
}

// printConfirmation shows details of one successful booking

func printConfirmation(b Booking, remaining int) {
	fmt.Printf("Thanks %s %s for booking %d tickets.\n", b.FirstName, b.LastName, b.Tickets)
	fmt.Printf("Confirmation email address: %s\n", b.Email)
	fmt.Printf("%d tickets remaining for %s\n", remaining, conferenceName)
}

func printBookings(bookings []Booking) {
	fmt.Println("Current bookings:")
	for i, b := range bookings {
		fmt.Printf("%d. %s %s - %d tickets\n", i+1, b.FirstName, b.LastName, b.Tickets)
	}
}

func printSummary(bookings []Booking, remaining int) {
	fmt.Println()
	fmt.Printf("Total bookings: %d\n", len(bookings))
	fmt.Printf("Tickets sold: %d\n", conferenceTickets-remaining)
	fmt.Printf("Tickets remaining: %d\n", remaining)
}

func main() {
	sessions := [3]string{"Opening Keynote", "Cloud Workshop", "Career Panel"}
	remaining := conferenceTickets
	bookings := []Booking{}

	printWelcome(sessions, remaining)

	for remaining > 0 {
		first, _ := prompt("Enter your first name: ")
		last, _ := prompt("Enter your last name: ")
		email, _ := prompt("Enter your email: ")
		ticketText, ok := prompt("Enter number of tickets: ")
		if !ok {
			break
		}

		tickets, problem := validate(first, last, email, ticketText, remaining)
		if problem != "" {
			fmt.Println("Invalid booking:", problem)
			fmt.Println()
			continue
		}

		booking := Booking{FirstName: first, LastName: last, Email: email, Tickets: tickets}
		bookings = append(bookings, booking)
		remaining -= tickets
		printConfirmation(booking, remaining)
		printBookings(bookings)

		if remaining == 0 {
			fmt.Println("The conference is now sold out!")
			break
		}
		answer, ok := prompt("Book another reservation? (y/n): ")
		if !ok || strings.ToLower(answer) != "y" {
			break
		}
		fmt.Println()
	}
	printSummary(bookings, remaining)
}

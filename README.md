# Bison Up Conference Ticket Booking

A Go command-line booking form for the Bison Up Conference.

**Author:** Cam Mariotti

## Requirements
- Go 1.21 or newer

## Run it
```powershell
cd ticket-booking
go run .
```

Answer prompts.  After each booking, type 'y' to make another or 'n' to finish, which ends program and prints a summary.

## How it works
- **Fixed array:** `[3]string` holds the three session names shown in the welcome message.
- **Struct + slice:** each valid booking is stored as a `Booking` struct (first name, last name, email, tickets) in a `[]Booking` slice.
- **Validation:** `validate()` rejects blank names, emails without exactly one `@` that has text on both sides, non-numeric or non-positive quantities, and requests above the remaining tickets.
- **Invalid submissions change nothing:** records are added and tickets subtracted only after every field passes validation.
- **Loop:** bookings repeat until user enters `n` or the conference sells out, then a summary shows total bookings, tickets sold, and tickets remaining.
- **Functions:** input (`prompt`), validation (`validate`, `isValidEmail`), and reporting (`printWelcome`, `printConfirmation`, `printBookings`, `printSummary`).

## Test results
| # | Test | Result | Screenshot |
|---|---|---|---|
| 1 | Successful booking (2 tickets) | Confirmation, 48 remaining | ![](screenshots/alltests.png) |
| 2 | Multiple bookings | Both listed | ![](screenshots/alltests.png) |
| 3 | Blank name | Rejected | ![](screenshots/alltests.png) |
| 4 | Invalid email | Rejected | ![](screenshots/alltests.png) |
| 5 | Non-numeric quantity | Rejected | ![](screenshots/alltests.png) |
| 6 | Zero / negative quantity | Rejected | ![](screenshots/alltests.png) |
| 7 | Above inventory | Rejected | ![](screenshots/alltests.png) |
| 8 | Exact sellout (50) | Sold out + summary | ![](screenshots/exact50booking.png) |
| 9 | User exit (`n`) | Summary | ![](screenshots/alltests.png) |


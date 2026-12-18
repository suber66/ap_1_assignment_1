## Checkpoint – week 2 practice, 18.12.2026

Dias, SE-2533. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: Employees in order – 3/3 tests in 6:34.
- Recall: 2 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                                  |
| --- | -------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | go run . then i see 1.Library 2.Shapes 3.Company 4.Bank 0. Back > exitted with 0, go vet ./... output empty                           |
| 2   | Library errors       | Passed | go run . 1 1 B1 Name Author 1 Another Someone -> get Error: Book already in library, after this 2 X9 -> get Error: Book doesn't exist |
| 3   | Shapes 3-4-5         | Passed | go run . 2 4 3 4 5 5 -> Triangle area: 6.00 perimeter: 12.00                                                                          |
| 4   | Bank edge cases      | Passed | go run . 4 1 0 -> Error: amount must be greater than 0, 1 100 2 150 -> Error: amount must be no more than balance, 4 -> +100$         |

- The clearest name, and why: AddBook - says what it does
- The least clear name, and why: Tittle - right name is title

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card             | Req. | Topic              | Result | My prediction                          | Did what A1 asks |
| ---------------- | ---- | ------------------ | ------ | -------------------------------------- | ---------------- |
| Forget make      | L2   | Maps               | ✓      | –                                      | –                |
| Same list twice? | L6   | Maps               | ✓      | B1 B2 B3 B4                            | –                |
| go vet           | P2   | Packages and names | ✓      | it won't print anything for my project | –                |

### Bug forecast – on my own

| Bug              | My forecast                                                        | What I saw                                                                                     | Result |
| ---------------- | ------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------- | ------ |
| Circle confusion | If radius of circle isn't 2 it will calculate Area wrong           | go vet didn't see this and go run is working, but calculation is wrong                         | ✓      |
| Wrong key        | It will allow us to add 2 book with same id which lead to an error | go run . and go vet ./... doesn't find anything, but adding book with same id will rewrite one | ✓      |
| History lies     | it will append transaction that might be invalid                   | It added to transaction history transaction that was invalid                                   | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                             | Result |
| ------------------------------------------------------------------------------ | ------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transaction []string                  | ~      |
| The exact error message when you borrow a book that does not exist.            | Error: doesn't have book with this ID | ~      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit and Withdraw                  | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | typeof.Name()                         | ~      |
| Key type and value type of the map in Company.                                 | uint64 and Employee                   | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)
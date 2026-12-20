# Design Decisions

1. **Map in `Library` vs. slice in `BankAccount`**
   Maps make it easy to add, borrow, return and lookup books instantly by their ID in a Library. In Bank slices are used because there are no unique IDs, transactions can have the same amounts, and must preserve the order they happened in.

2. **Pointer receiver**
   In Bank a pointer is needed to directly modify the balance and transactions and not create a temporary copy of it, which would happen without a proper pointer.

3. **Polymorphism in `Company.ListEmployees`**
   `Company.Employees` stores values of the interface `Employee`, which  requires a `GetDetails() string`. Both `FullTimeEmployee` and `PartTimeEmployee` implement `GetDetails()`. Inside `ListEmployees()`, the loop calls `e.GetDetails()` on each interface value, and Go's runtime uses dynamic dispatch to invoke the matching struct's `GetDetails()` method without `ListEmployees` needing type assertions or knowing the concrete struct type.

4. **Change request: listing available books in insertion order**
   Go maps iterate in randomized order. To implement actual insertion order I would add a `bookOrder []string` field to the `Library` struct and initialize it in `NewLibrary()`. In `AddBook(b Book)`, after`l.Books[b.ID] = b`, I would append `b.ID` to `l.bookOrder`. And then in `ListAvailableBooks()`, I would iterate over `l.bookOrder` instead of `l.Books`, look up each book via `b := l.Books[id]`, and append it to the result slice if `!b.IsBorrowed`.

5. **No changes were made after the checkpoint**
   The project was already complete by then and satisified all the requirements and implemented the necesseary features, even passing the vet and formatting tests, hence a decision to make no changes was made.

## Checkpoint  Review

### Official check

| # | Check | Result | Note |
| - | ----- | ------ | ---- |
| 1 | go run, menu, go vet | Passed | Run `go run .` and `go vet ./...` |
| 2 | Library errors | Passed | Adding `B1` twice prints `Error: book with ID B1 already exists`; borrowing `X9` prints `Error: book X9 not found` |
| 3 | Shapes 3-4-5 | Passed | `Triangle   area: 6.00  perimeter: 12.00` |
| 4 | Bank edge cases | Passed | Deposit `0` prints `Error: deposit amount must be greater than 0`; withdraw `150` on balance `100` prints `Error: insufficient funds`; history has only the `100.00` deposit |

- The clearest name, and why: `ListAvailableBooks` in `library/library.go` – clearly states what it filters and returns.
- The least clear name, and why: `Run` in `shapes/shapes.go` and `company/company.go` – generic and does not say it runs a demo printout.

#### Requirements sweep

| ID | Requirement | Result | Note |
| -- | ----------- | ------ | ---- |
| P1 | Four lowercase packages; only main.go has package main | OK | – |
| P2 | go run . works and go vet ./... is clean | OK | – |
| L1 | Book has ID (string), Title, Author, IsBorrowed (bool) | OK | – |
| L2 | Library keeps a map[string]Book; NewLibrary() *Library makes the map | OK | – |
| L3 | AddBook refuses a duplicate ID | OK | – |
| L4 | BorrowBook refuses a missing or already borrowed book | OK | – |
| L5 | ReturnBook refuses a missing or not borrowed book | OK | – |
| L6 | ListAvailableBooks shows only books that are not borrowed | OK | – |
| L7 | Menu: Add, Borrow, Return, List available, Back | OK | – |
| S1 | Shape interface with Area() and Perimeter() (float64) | OK | – |
| S2 | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron | OK | – |
| S3 | One []Shape loop prints type, area, perimeter with 2 decimals | OK | – |
| C1 | Employee interface with GetDetails() string | OK | – |
| C2 | FullTimeEmployee and PartTimeEmployee both implement Employee | OK | – |
| C3 | Company keeps map[uint64]Employee; NewCompany() *Company | OK | – |
| C4 | AddEmployee refuses a duplicate ID | OK | – |
| C5 | ListEmployees prints the details of every employee | OK | – |
| B1 | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK | – |
| B2 | Deposit refuses 0 and negative amounts | OK | – |
| B3 | Withdraw refuses 0, negative and more than the balance | OK | – |
| B4 | GetBalance() returns the balance | OK | – |
| B5 | Only successful operations go into the history | OK | – |
| B6 | Menu: Deposit, Withdraw, Balance, Transaction history, Back | OK | – |

### Recall

| Question | My answer | Result |
| -------- | --------- | ------ |
| Exact name and type of transactions field in BankAccount | `Transactions []string` | ✓ |
| Exact error message when borrowing a missing book | `book %s not found` | ✓ |
| Which BankAccount methods have a pointer receiver? | `Deposit`, `Withdraw`, `GetBalance`, `RunMenu` | ✓ |
| How does Shapes loop print the type name? | `strings.TrimPrefix(fmt.Sprintf("%T", s), "shapes.")` | ✓ |
| Key type and value type of the map in Company | key: `uint64`, value: `Employee` interface | ✓ |
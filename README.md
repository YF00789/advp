# Assignment 1 – Go Basics

## How to Run

```bash
go run .
```

To verify formatting and static checks:

```bash
gofmt -l .
go vet ./...
```

## Sample Sessions

### 1. Library
```text
Main Menu
1. Library  2. Shapes  3. Company  4. Bank  0. Exit
> 1

Library
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: A1
Title: Book 
Author: Author
Book added.

Library
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: A1
Title: Duplicate
Author: Author
Error: book with ID A1 already exists

Library
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 4
A1 | Book by Author

Library
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 3
ID: A1
Error: book A1 is not borrowed

Library
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 2
ID: A1
Book borrowed.

Library
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 4
No available books.

Library
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 3
ID: A1
Book returned.

Library
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 4
A1 | Book by Author
```

### 2. Shapes
```text
> 2

Shapes
Rectangle  area: 2.00  perimeter: 6.00
Circle     area: 28.27  perimeter: 18.85
Square     area: 36.00  perimeter: 24.00
Triangle   area: 14.70  perimeter: 18.00
```

### 3. Company
```text
> 3

Company
Duplicate test error: employee with ID 1 already exists
[Full-Time] ID: 1 | Name: Amina | Monthly Salary: 450000.00
[Part-Time] ID: 2 | Name: Timur | Hourly Rate: 3500.00 | Hours: 20.0
```

### 4. Bank
```text
> 4

Bank Account (KZ001 - Student)
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 1
Amount: 0
Error: deposit amount must be greater than 0
> 1
Amount: 100
Deposit successful.
> 2
Amount: 150
Error: insufficient funds
> 2
Amount: 40
Withdrawal successful.
> 3
Balance: 60.00
> 4
1. Deposit: +100.00 (Balance: 100.00)
2. Withdraw: -40.00 (Balance: 60.00)
```

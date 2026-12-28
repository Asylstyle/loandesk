# Loan Desk

Advanced Programming 1, Assignment 2

The catalog has 12 books. A book is available when its `loan_days` value is 0.

## How to run

Use Go 1.26 or later. Run these commands from the project folder. The race detector needs CGO and a C compiler.

```sh
go run -race ./exercises/a1
go run -race ./exercises/a2
go run -race ./exercises/a3
go run -race ./exercises/a4
go run -race ./exercises/a5
go run -race ./exercises/a6
```

```sh
go run ./cmd/loandesk
go run ./cmd/loandesk -file books.csv -workers 8 -members 5
go test -race -count=10 ./...
go vet ./...
gofmt -l .
```

### Output of `go run ./cmd/loandesk`

```text
Loaded 12 books from books.csv
Records 12
Sequential 7
Channel 7
Mutex 7
Every ID seen once: true
Cancelled run stopped
Members 3 tried 12 books each
Borrowed 7, rejected 29
Available after simulation 0
Available after returns 7
```

## Part A

### A1. Why is the fees slice safe?

Each goroutine writes to a different index. The slice stays the same size and main reads the fees only after `wg.Wait()` returns.

### A2. Why do the IDs keep their order?

One goroutine sends all six IDs in order, and each send waits for a receiver. With two workers, the worker that gets the second book can finish first.

### A3. What if the third send comes before the receive?

The buffer already holds 42 and 7. Sending 0 blocks main, so it never reaches the receive that would free a slot.

```text
fatal error: all goroutines are asleep - deadlock!
```

### A4. What if the loop stops at zero?

It prints only 42 and 7. Book 0 is a real book, so stopping there skips 0, 18, 23 and 51 and leaves the sender blocked.

### A5. Why drain the channel?

After `close(done)`, both cases can be ready when main is receiving, so `select` can still choose to send. Draining lets main ignore extra values and wait for the producer to close its channel.

### A6. Why can the unsafe counter print 20000?

The result depends on timing, and the same code printed both 20000 and 16947 in five runs. If both workers read 10 and both write 11, two increments only add one.

First three lines from the unsafe version with `-race`:

```text
==================
WARNING: DATA RACE
Write at 0x00c00008e078 by goroutine 9:
```

## Part C

### 1. Who closes the channels?

`feed` closes `jobs` when it stops sending. The coordinator in `Run` waits for the producer and all workers, then closes `results`. A worker could finish while another worker is still sending, and sending on a closed channel would panic. In `Simulate`, the coordinator closes `attempts` after all members finish.

### 2. What if only the producer checks done?

A worker may already have a book and be waiting to send its result. If the caller stops reading, the worker stays blocked and the coordinator cannot finish `wg.Wait()`.

### 3. Why skip the cancelled count?

The command cancels after one result. The workers may have processed only part of the catalog, so that count would be unreliable.

### 4. What does the registry lock protect?

The mutex protects every read and write of the loans map. If two members could check book 42 before either of them recorded the loan, both could see it as free. Keeping the check and the update together lets only one of them borrow it.

### 5. What changes if book 7 becomes available?

Changing the last field of book 7 from 30 to 0 makes one more book available. With three members there are still 36 attempts, so I expect 8 successful loans and 28 rejections.

I ran the command with `-workers 1` and `-workers 8` on the changed CSV. Both runs gave the same output. These are the lines that changed from the original run:

```text
Sequential 8
Channel 8
Mutex 8
Borrowed 8, rejected 28
Available after returns 8
```

After the simulation there are still 0 available books. Returning book 7 now frees it because it was borrowed during this run. With eight workers, different workers can process the books and the results may arrive in a different order. The mutex version also splits the indices into eight groups instead of one. Which member gets each book can vary between runs.

## Test checks

On a temporary copy, removing the lock in `Borrow` gave a data race in `TestBorrowSameBook`. Replacing the worker's `select` with a plain send made `TestCancelWithoutReading` fail because a worker was still waiting to send.

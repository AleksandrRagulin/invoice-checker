# Invoice checker
Console utility written on Go- language. Read file with invoices, filter duplicates by vendor ID and invoice number. Sum "correct" records by vendor + currency.

# Usage

Run program
```
go run . <your_filename.csv>
```

Run tests
```
go test
```

Build program
```
go build -o invoice-checker .
```

## Input data

CSV file with header line

Fields:

`invoice_no,vendor_id,vendor_name,date,amount,currency`

Record is correct if:

- Contains 6 fields;
- Fields `invoice_no`, `vendor_id` and `currency` not empty and not contains only spaces
- `date` — real date in format `YYYY-MM-DD`;
- `amount` — integer or exactly 2 decimals. Can be negative.

Example:

`testdata/invoices.csv. `

## Output format

1. **Sums** `TOTALS`: `vendor_id currency sum records`. Sorted by vendor then by currency.
2. **Duplicates** `DUPLICATES`: `vendor_id invoice_no records`. Records are duplicate if they have equal
`vendor_id` and `invoice_num`
3. **Incorrect rows**: don't stop program. In stderr there is number of incorrect row
and error description.
4. **File errors**: exit code 1. E.g. no argument, no file, no access and etc.

## Error handling

1. **Incorrect record** (from p."Input data") -> warning to Stderr with number of record
and error description
2. **Bad csv** Exit code 1
3. **No argument** Exit code 1 and explanation "No argument"

## Design decisions
1. **Amounts in cents** The reason is if we store amount in float we could get some
transformation as 0.29 -> operations -> 0.28.
2. We check amount by regexp to avoid "integer overflow" when we try to convert data
using ``strconv.Atoi``
3. Function `process` get parameters `io.Reader` and `io.Writer`. It's easier and more flexible way to test data as we don't need real file for every test case.

## Testing

24 test cases in file `cases_test.go` contains test groups:
- File errors as access problems, empty file
- Tests with main logic w/o errors
- Tests that program catch errors for incorrect rows

Test with real csv file `TestProcessFile`

## Limitations and possible improvements

- amount sum can overflow int64
- Invoices sorted like strings (e.g. `INV10` earlier than `INV2`)
- File is read fully for mapping. Could be problem for large files
- No json output format.

package main

import (
	"cmp"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type fileLine struct {
	invoiceNo   string
	vendorID    string
	vendorName  string
	date        string
	amountCents int
	currency    string
}

type totalsKey struct {
	vendorID string
	currency string
}

type uniqueKey struct {
	vendorID  string
	invoiceNo string
}

type totalsRes struct {
	amountCents int
	items       int
}

type totalsPrintType struct {
	key totalsKey
	res totalsRes
}

type duplicatesPrintType struct {
	key uniqueKey
	res string
}

func main() {
	var filename string
	if len(os.Args) >= 2 {
		filename = os.Args[1]
	} else {
		os.Stderr.Write([]byte("usage: invoice-checker <file.csv>\n"))
		os.Exit(1)

	}

	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "open file:", err)
		os.Exit(1)
	}

	defer file.Close()

	err = process(file, os.Stdout, os.Stderr)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

}

func process(r io.Reader, out, errOut io.Writer) error {

	var totals = map[totalsKey]totalsRes{}
	var duplicates = map[uniqueKey]string{}
	var uniques = map[uniqueKey]int{}

	var totalsPrint []totalsPrintType
	var duplicatesPrint []duplicatesPrintType

	var lineData fileLine

	reader := csv.NewReader(r)
	reader.FieldsPerRecord = 6

	lineNumber := 0

	for {

		line, err := reader.Read()
		if err == io.EOF {
			break
		}

		lineNumber = lineNumber + 1
		if lineNumber == 1 {
			continue
		}

		if errors.Is(err, csv.ErrFieldCount) {
			fmt.Fprintln(errOut, err, lineNumber)
			continue
		}

		if err != nil {
			return fmt.Errorf("строка %d: %w", lineNumber, err)
		}

		lineData, err = parseLine(line)
		if err != nil {

			fmt.Fprintln(errOut, err, lineNumber)
			continue
		}

		distribute(totals, duplicates, uniques, lineData, lineNumber)
	}

	totalsPrint, duplicatesPrint = makeSlices(totals, duplicates)

	printAll(out, &totalsPrint, &duplicatesPrint)

	return nil
}

func parseLine(parts []string) (result fileLine, err error) {

	if len(parts) != 6 {
		err = errors.New("Inadequate number of  parameters")
		return
	}

	//date check part[3]
	_, newErr := time.Parse(time.DateOnly, parts[3])
	if newErr != nil {
		err = errors.New("Inadequate date type")
		return
	}

	//amount format check parts[4]
	parts[4] = strings.TrimSpace(strings.ToUpper(parts[4]))
	//check int

	matched, newErr := regexp.MatchString(`^-?[0-9]+$`, parts[4])
	if newErr != nil || !matched { //check if float

		matched, newErr = regexp.MatchString(`^-?[0-9]+[.][0-9]{2}$`, parts[4])
		if newErr != nil || !matched { //bad type
			err = errors.New("Inadequate amount type")
			return
		}
		//float
		amountString := strings.TrimSpace(strings.ToUpper(parts[4]))
		amountString = strings.ReplaceAll(amountString, ".", "")
		result.amountCents, newErr = strconv.Atoi(amountString)
		if newErr != nil {
			err = fmt.Errorf("сумма %q: %w", parts[4], newErr)
			return
		}

	} else { //int
		result.amountCents, newErr = strconv.Atoi(parts[4] + "00")
		if newErr != nil {
			err = fmt.Errorf("сумма %q: %w", parts[4], newErr)
			return
		}
		//result.amountCents = result.amountCents * 100
	}

	result.invoiceNo = strings.TrimSpace(strings.ToUpper(parts[0]))
	result.vendorID = strings.TrimSpace(strings.ToUpper(parts[1]))
	result.vendorName = strings.TrimSpace(strings.ToUpper(parts[2]))
	result.date = strings.TrimSpace(strings.ToUpper(parts[3]))

	result.currency = strings.TrimSpace(strings.ToUpper(parts[5]))

	if result.invoiceNo == "" || result.vendorID == "" || result.date == "" || result.currency == "" {
		err = errors.New("Empty string parameters")
		return
	}

	return result, nil

}

func distribute(totals map[totalsKey]totalsRes, duplicates map[uniqueKey]string, uniques map[uniqueKey]int, line fileLine, lineNum int) {
	var unique uniqueKey
	unique.vendorID = line.vendorID
	unique.invoiceNo = line.invoiceNo

	var total totalsKey
	total.vendorID = line.vendorID
	total.currency = line.currency

	//if duplicate
	uniqLine, existed := uniques[unique]
	if existed {
		var duplicate uniqueKey
		duplicate.vendorID = unique.vendorID
		duplicate.invoiceNo = unique.invoiceNo

		//if existed duplicate
		dupl, existed := duplicates[duplicate]
		if existed {
			duplicates[duplicate] = dupl + "," + strconv.Itoa(lineNum)
			return
		}

		//if new duplicate
		duplicates[duplicate] = strconv.Itoa(uniqLine) + "," + strconv.Itoa(lineNum)
		return

	}

	//add new unique
	uniques[unique] = lineNum
	var amountCents int
	var totalsRes totalsRes

	//if existed total
	totalsRes, existed = totals[total]
	if existed {
		amountCents = line.amountCents
		totalsRes.amountCents = totalsRes.amountCents + amountCents
		totalsRes.items = totalsRes.items + 1
		totals[total] = totalsRes
		return
	}

	//if new total
	totalsRes.amountCents = line.amountCents
	totalsRes.items = 1
	totals[total] = totalsRes
}

func printAll(out io.Writer, totalsPrint *[]totalsPrintType, duplicatesPrint *[]duplicatesPrintType) {

	fmt.Fprintln(out, "TOTALS")
	for _, v := range *totalsPrint {
		fmt.Fprint(out, v.key.vendorID, " ")
		fmt.Fprint(out, v.key.currency, " ")
		fmt.Fprint(out, printAmountCents(v.res.amountCents), " ")
		fmt.Fprint(out, v.res.items)
		fmt.Fprintln(out)
	}
	fmt.Fprintln(out, "")
	fmt.Fprintln(out, "DUPLICATES")
	for _, v := range *duplicatesPrint {
		fmt.Fprintln(out, v.key.vendorID, v.key.invoiceNo, v.res)
	}
}

func makeSlices(totals map[totalsKey]totalsRes, duplicates map[uniqueKey]string) (totalsPrint []totalsPrintType, duplicatesPrint []duplicatesPrintType) {
	var totalPrint totalsPrintType
	for k, v := range totals {
		totalPrint.key = k
		totalPrint.res = v
		totalsPrint = append(totalsPrint, totalPrint)
	}
	slices.SortFunc(totalsPrint, func(a, b totalsPrintType) int {
		if n := cmp.Compare(a.key.vendorID, b.key.vendorID); n != 0 {
			return n
		}
		return cmp.Compare(a.key.currency, b.key.currency)
	})

	var duplicatePrint duplicatesPrintType
	for k, v := range duplicates {
		duplicatePrint.key = k
		duplicatePrint.res = v
		duplicatesPrint = append(duplicatesPrint, duplicatePrint)
	}
	slices.SortFunc(duplicatesPrint, func(a, b duplicatesPrintType) int {
		if n := cmp.Compare(a.key.vendorID, b.key.vendorID); n != 0 {
			return n
		}
		return cmp.Compare(a.key.invoiceNo, b.key.invoiceNo)
	})
	return totalsPrint, duplicatesPrint
}

func printAmountCents(amountCents int) string {
	result := ""
	if amountCents < 0 {
		amountCents = -amountCents
		result = "-"
	}

	result += strconv.Itoa(amountCents / 100)
	result += "."
	formatted := fmt.Sprintf("%02d", amountCents%100)
	result += formatted

	return result
}

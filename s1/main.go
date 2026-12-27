package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

/*
 * Complete the 'findSmallestMissingPositive' function below.
 *
 * The function is expected to return an INTEGER.
 * The function accepts INTEGER_ARRAY orderNumbers as parameter.
 */

func findSmallestMissingPositive(orderNumbers []int32) int32 {
	n := len(orderNumbers)
	if n == 0 {
		return 1
	}
	i := 0

	for i < n {
		value := orderNumbers[i]

		if value >= 1 && value <= int32(n) {
			correctIndex := int(value - 1)
			if orderNumbers[i] != orderNumbers[correctIndex] {
				orderNumbers[i], orderNumbers[correctIndex] = orderNumbers[correctIndex], orderNumbers[i]
				continue
			}
		}
		i++
	}
	for i := 0; i < n; i++ {
		if orderNumbers[i] != int32(i+1) {
			return int32(i + 1)
		}
	}
	return int32(n + 1)
}

func main() {
	reader := bufio.NewReaderSize(os.Stdin, 16*1024*1024)

	orderNumbersCount, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
	checkError(err)

	var orderNumbers []int32

	for i := 0; i < int(orderNumbersCount); i++ {
		orderNumbersItemTemp, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
		checkError(err)
		orderNumbersItem := int32(orderNumbersItemTemp)
		orderNumbers = append(orderNumbers, orderNumbersItem)
	}

	result := findSmallestMissingPositive(orderNumbers)

	fmt.Printf("%d\n", result)
}

func readLine(reader *bufio.Reader) string {
	str, _, err := reader.ReadLine()
	if err == io.EOF {
		return ""
	}

	return strings.TrimRight(string(str), "\r\n")
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}

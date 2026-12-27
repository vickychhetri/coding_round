package main

import (
    "bufio"
    "fmt"
    "io"
    "os"
    "strings"
)



/* Complete the 'isAlphabeticPalindrome' function below.
 *
 * The function is expected to return a BOOLEAN.
 * The function accepts STRING code as parameter.
 */

func  isLetter(ch byte) bool {
    if (ch >= 'A' && ch <='Z') || (ch >='a' && ch <='z') {
        return true
    }
    return false
}

func isAlphabeticPalindrome(code string) bool {
    code = strings.ToLower(code)
    var letter []rune
    for _, ch := range code {
        
        if isLetter(byte(ch)){
            letter = append(letter, ch)
        }
    }
     
    left  := 0
    right := len(letter)-1

    for left < right {
        if letter[left]!=letter[right] {
            return false
        }
        left++
        right--
    }
    return true
}


 

func main() {
    reader := bufio.NewReaderSize(os.Stdin, 16 * 1024 * 1024)

    code := readLine(reader)

    result := isAlphabeticPalindrome(code)

    fmt.Printf("%s\n", (map[bool]string{true: "1", false: "0"})[result])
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

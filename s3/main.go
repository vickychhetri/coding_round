package main

import (
    "bufio"
    "fmt"
    "io"
    "os"
    "strings"
)



/*
 * Complete the 'isNonTrivialRotation' function below.
 *
 * The function is expected to return a BOOLEAN.
 * The function accepts following parameters:
 *  1. STRING s1
 *  2. STRING s2
 */

func isNonTrivialRotation(s1 string, s2 string) bool {
   if len(s1) ==  len(s2) &&  len(s1)==1 {
    return false
   }
   if s1 == s2 {
    return false
   }    
   if len(s1) != len(s2) {
    return false
   }
   res := strings.Contains(s1+s1, s2)
    return res
}

func main() {
    reader := bufio.NewReaderSize(os.Stdin, 16 * 1024 * 1024)

    s1 := readLine(reader)

    s2 := readLine(reader)

    result := isNonTrivialRotation(s1, s2)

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

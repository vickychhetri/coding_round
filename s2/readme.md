# Check Palindrome by Filtering Non-Letters

## Problem Description

Given a string containing letters, digits, and symbols, determine whether it reads the same forwards and backwards when considering only alphabetic characters.

The comparison must be case-insensitive.

Return:
- `1` if the filtered string is a palindrome.
- `0` otherwise.

## Example

**Input:**
```text
A1b2B!a
```

**Output:**
```text
1
```

**Explanation:**

1. Extract alphabetic characters: `A, b, B, a`
2. Convert to lowercase: `a, b, b, a`
3. Compare forwards and backwards: `abba == abba`.
4. Since both sequences match, return `1`.

## Constraints

- `0 <= code.length <= 1000`
- `33 <= ASCII(code[i]) <= 126`
- Input contains only printable ASCII characters.
- Characters may include uppercase letters, lowercase letters, digits, and symbols.

## Approach: Filtering + Two Pointers

### 1. Case Normalization

Use Go's `strings.ToLower()` to convert the input string to lowercase.

### 2. Filter Alphabetic Characters

Create an `isLetter()` helper function to identify English alphabetic characters using ASCII ranges:

- `A-Z`
- `a-z`

Ignore digits, spaces, and special characters.

### 3. Two-Pointer Comparison

Use two pointers to compare the filtered characters:

- `left` starts at index `0`.
- `right` starts at the last index.
- Compare both characters.
- If they differ, return `false`.
- Otherwise, move `left` forward and `right` backward.
- If all comparisons match, return `true`.

## Go Implementation

```go
package main

import (
    "bufio"
    "fmt"
    "io"
    "os"
    "strings"
)

func isLetter(ch byte) bool {
    return (ch >= 'A' && ch <= 'Z') ||
           (ch >= 'a' && ch <= 'z')
}

func isAlphabeticPalindrome(code string) bool {
    code = strings.ToLower(code)

    var letter []rune

    for _, ch := range code {
        if isLetter(byte(ch)) {
            letter = append(letter, ch)
        }
    }

    left := 0
    right := len(letter) - 1

    for left < right {
        if letter[left] != letter[right] {
            return false
        }

        left++
        right--
    }

    return true
}

func main() {
    reader := bufio.NewReaderSize(os.Stdin, 16*1024*1024)

    code := readLine(reader)

    result := isAlphabeticPalindrome(code)

    fmt.Printf("%s\n", (map[bool]string{
        true:  "1",
        false: "0",
    })[result])
}

func readLine(reader *bufio.Reader) string {
    str, _, err := reader.ReadLine()

    if err == io.EOF {
        return ""
    }

    return strings.TrimRight(string(str), "\r\n")
}
```

## Complexity Analysis

Let `n` be the length of the input string.

| Metric | Complexity |
|---|---|
| Time Complexity | O(n) |
| Space Complexity | O(n) |

**Explanation:**
- Lowercase conversion takes O(n).
- Filtering alphabetic characters takes O(n).
- Two-pointer comparison takes O(n).
- The additional slice requires O(n) space.

## Test Cases

| Input | Expected Output |
|---|---|
| `A1b2B!a` | 1 |
| `Z` | 1 |
| `abc123cba` | 1 |
| `Hello123` | 0 |
| `Madam` | 1 |
| `a!b!a` | 1 |
| `12345` | 1 |
| Empty string | 1 |

## Key Go Concepts

- String manipulation with `strings.ToLower()`
- ASCII character comparison
- Helper functions
- Rune slices
- Two-pointer algorithm
- Time and space complexity

## Algorithm Pattern

**Two Pointers + String Filtering**

This approach is useful for palindrome validation and other string-processing problems where certain characters must be ignored.
# Check for Non-Identical String Rotation

## Problem Description

Given two strings `s1` and `s2`, determine whether `s2` is a rotation of `s1` but is not identical to `s1`.

Return:
- `1` if `s2` is a non-identical rotation of `s1`.
- `0` otherwise.

## Approach: String Concatenation

The solution uses string concatenation and Go's `strings.Contains()` function.

### Logic

1. Check whether both strings have equal lengths. If not, return `false`.
2. Check whether both strings are identical. If yes, return `false`.
3. Concatenate `s1` with itself: `s1 + s1`.
4. Check whether the concatenated string contains `s2` using `strings.Contains()`.
5. Return the result.

### Go Code

```go
func isNonIdenticalRotation(s1 string, s2 string) bool {
    if len(s1) != len(s2) {
        return false
    }

    if s1 == s2 {
        return false
    }

    combined := s1 + s1

    return strings.Contains(combined, s2)
}
```

## Example 1

**Input:**
```text
s1 = abcde
s2 = cdeab
```

**Explanation:**

- Concatenate `s1 + s1` = `abcdeabcde`.
- Check whether `cdeab` exists in `abcdeabcde`.
- It exists, and both original strings are different.

**Output:**
```text
1
```

## Example 2

**Input:**
```text
s1 = a
s2 = a
```

**Explanation:**

Both strings are identical, so this is not a non-identical rotation.

**Output:**
```text
0
```

## Example 3

**Input:**
```text
s1 = a
s2 = b
```

**Explanation:**

The concatenated string `aa` does not contain `b`.

**Output:**
```text
0
```

## Complexity Analysis

Let `n` be the length of the strings.

| Operation | Complexity |
|---|---|
| Length comparison | O(1) |
| String comparison | O(n) |
| String concatenation | O(n) |
| `strings.Contains()` | O(n²) worst-case general bound |
| Auxiliary space | O(n) |

## Important Go Concepts

- `strings.Contains(s, substr)`: Checks whether a substring exists inside a string.
- `s1 + s1`: Concatenates two strings.
- `len(s)`: Returns the byte length of a string.
- `s1 == s2`: Compares two strings.

## Key Takeaway

Every possible rotation of a string exists as a substring of the original string concatenated with itself.

```go
strings.Contains(s1+s1, s2)
```

This is a simple and effective technique for solving string rotation problems in Go.
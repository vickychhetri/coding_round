# Find Smallest Missing Positive Integer

A Go implementation to find the **smallest missing positive integer** from an unsorted integer array using an in-place cyclic sort approach.

## Problem Statement

Given an unsorted array of integers `orderNumbers`, find the smallest positive integer (greater than zero) that does not appear in the array.

### Examples

**Example 1**

```text
Input:
[3, 4, -1, 1]

Output:
2

Explanation:
The positive integers 1, 3, and 4 are present.
The smallest missing positive integer is 2.
```

**Example 2**

```text
Input:
[1, 2, 0]

Output:
3
```

**Example 3**

```text
Input:
[7, 8, 9, 11, 12]

Output:
1
```

**Example 4**

```text
Input:
[1, 2, 3, 4, 5]

Output:
6
```

## Approach: In-Place Cyclic Sort

The solution uses an in-place rearrangement technique to achieve linear time complexity without requiring additional data structures.

### How It Works

1. Get the length of the input array (`n`).
2. Iterate through the array and identify values within the valid range `[1, n]`.
3. Place each valid number at its correct index:
   - Number `1` belongs at index `0`.
   - Number `2` belongs at index `1`.
   - Number `3` belongs at index `2`.
   - Number `n` belongs at index `n-1`.
4. Swap elements until each valid number reaches its correct position.
5. Iterate through the rearranged array.
6. The first index where `orderNumbers[i] != i + 1` identifies the smallest missing positive integer.
7. If every number is in its correct position, return `n + 1`.

### Example Walkthrough

Input:

```text
[3, 4, -1, 1]
```

After cyclic rearrangement:

```text
[1, -1, 3, 4]
```

Check each index:

| Index | Expected | Actual |
|---|---|---|
| 0 | 1 | 1 |
| 1 | 2 | -1 |
| 2 | 3 | 3 |
| 3 | 4 | 4 |

The first mismatch occurs at index `1`.

Therefore:

```text
Output: 2
```

## Complexity Analysis

| Complexity | Value | Explanation |
|---|---|---|
| Time | O(n) | Each valid number is moved to its correct position at most once, with linear scanning. |
| Space | O(1) | Rearrangement happens directly inside the input array. |

Where `n` represents the number of elements in the input array.

## Input Format

```text
n
orderNumbers[0]
orderNumbers[1]
...
orderNumbers[n-1]
```

- First line contains the number of elements.
- Each subsequent line contains one integer.

## Output Format

Print a single integer representing the smallest missing positive integer.

## Sample Input

```text
4
3
4
-1
1
```

## Sample Output

```text
2
```

## How to Run

### Prerequisites

- Go 1.18 or later

### Execute

```bash
go run main.go
```

### Build

```bash
go build -o smallest-missing-positive main.go
```

### Run Executable

```bash
./smallest-missing-positive
```

## Edge Cases Handled

- Empty array → Returns `1`.
- Array containing only negative numbers → Returns `1`.
- Array containing zero → Ignores zero.
- Duplicate elements → Handles duplicates without infinite loops.
- Unsorted input → Rearranges elements in place.
- All consecutive positive integers from `1` to `n` → Returns `n + 1`.
- Numbers greater than `n` → Ignores them during rearrangement.

## Key Takeaways

- Uses an in-place cyclic sort algorithm.
- Achieves O(n) time complexity.
- Requires O(1) auxiliary space.
- Handles negative numbers, zero, duplicates, and unsorted arrays.
- Avoids sorting the entire array or using additional hash maps/sets.

---

**Language:** Go (Golang)  
**Algorithm:** Cyclic Sort / Index Placement  
**Time Complexity:** O(n)  
**Space Complexity:** O(1)

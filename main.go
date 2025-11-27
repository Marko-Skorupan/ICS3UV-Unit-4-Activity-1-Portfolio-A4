/*
 * @author Marko Skorupan
 * @version 1.0.0
 * @date 2025-11-27
 * @fileoverview Sum 5 Numbers.
 */

package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
)

func main() {
    reader := bufio.NewReader(os.Stdin)

    fmt.Print("How many integers will be added: ")
    countStr, _ := reader.ReadString('\n')
    countStr = strings.TrimSpace(countStr)
    count, _ := strconv.Atoi(countStr)

    sum := 0

    for i := 0; i < count; i++ {
        fmt.Print("Enter an integer: ")
        valueStr, _ := reader.ReadString('\n')
        valueStr = strings.TrimSpace(valueStr)
        value, _ := strconv.Atoi(valueStr)

        sum += value
    }

    fmt.Printf("The sum is %d\n", sum)

		fmt.Println("\nDone.")
}
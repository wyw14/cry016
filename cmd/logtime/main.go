package main

import (
    "fmt"
    "os"
    "strconv"
    "time"
)

func main() {
    if len(os.Args) == 3 && os.Args[1] == "convert" {
        value, err := strconv.ParseInt(os.Args[2], 10, 64)
        if err != nil { fmt.Fprintln(os.Stderr, "invalid timestamp"); os.Exit(2) }
        if len(os.Args[2]) == 13 { value /= 1000 }
        fmt.Println(time.Unix(value, 0).UTC().Format(time.RFC3339)); return
    }
    fmt.Println("logtime commands: convert logparse range timezone stat formats completion")
}

package main
import (
 "fmt"
 "os"
 "strconv"
)
func main() {
 n, err := strconv.Atoi(os.Args[1]); if err != nil { panic(err) }
 x := 1
 for i := 0; i < n; i++ { x = (x * 17 + 23) % 104729 }
 fmt.Println(x)
}

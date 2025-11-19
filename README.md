### LaraDumps Go

```go
package main

import (
	"github.com/laradumps/laradumps-go/ds"
)

func main() {
    ds.Clear()
    
    ds.Ds("hello")
    ds.Ds(42)
    ds.Ds(true)
    ds.Ds(3.14)
    ds.Ds(map[string]any{"x": 1})
    ds.Ds([]int{1, 2, 3})
    ds.Ds(struct{ Name string }{"Luan"})
    ds.Table(
        []map[string]any{
            {"Name": "Alice", "Age": 30},
            {"Name": "Bob", "Age": 25},
        },
    )
    ds.Label("Custom Label")
    ds.Dsd("Dump and Die")
    
    ds.Screen("New Screen") // doesn't work yet
}
```
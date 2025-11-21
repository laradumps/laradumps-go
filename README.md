<p align="center">
  <img src="https://github.com/laradumps/laradumps/blob/ac0ed16a2f650a6c0399877720cf4ebd10c1c4ba/art/logo.png" height="128" alt="" />
</p>
<h1 align="center">LaraDumps</h1>
<div align="center">
  <h4><a href="https://laradumps.dev/get-started/installation.html" target="_blank">Download the App</a></h4>
  <sub>Available for Windows, Linux and macOS.</sub>
  <br />
  <br />
  <p>
    <a href="https://laradumps.dev"> 📚 Documentation </a>
  </p>
</div>
<br/>

### 👋 Hello Dev,

A lightweight Go client for sending debugging information to the **LaraDumps** desktop application.  
Allows dumping values, JSON, structs, tables, labels, and development-only logs — similar to `dd()` in Laravel.

---

## 1. Installation

```bash
go get github.com/laradumps/laradumps-go
```

## 2. Basic Usage (Direct)

```go
package main

import "github.com/laradumps/laradumps-go/ds"

func main() {
    ds.Clear()

    ds.Ds("hello")
	
    ds.Ds(42)
	
    ds.Ds(true)
	
    ds.Ds(map[string]any{"x": 1})
	
    ds.Ds([]int{1, 2, 3})
	
    ds.Ds(struct{ Name string }{"Luan"})

    ds.Table([]map[string]any{
        {"Name": "Luan", "Age": 35},
        {"Name": "Samuka", "Age": 23},
    })

    ds.Label("Custom Label")
	
    ds.Dsd("Dump and Die")
}
```

## 3. Usage in Development Only

To enable LaraDumps only in development, you can use Go build tags.
This ensures dumps never go to production and no cleanup is required.

---

Development mode:

```bash
touch log_dev.go
```

```go
//go:build dev

package main

import "github.com/laradumps/laradumps-go/ds"

func ds(v ...interface{}) {
    ds.Ds(v...)
}
```

Production mode:

```bash
touch log_prod.go
```

```go
//go:build !dev

package main

import "fmt"

func ds(v ...interface{}) {
    fmt.Println(v...) // or empty
}
```

```go
package main

func main() {
	// Calls to ds() will be replaced with fmt.Println() in production mode

	ds("This will only be dumped in development mode")
	ds(struct{ Name string }{"Luan"})
}
```
* Running in dev mode
```bash
go run -tags dev .
```

* Running in prod mode
```bash
go run .
```

### Credits

- Author: [Luan Freitas](https://github.com/luanfreitasdev)
- Thanks to all [contributors](http://github.com/laradumps/laradumps-go/contributors)

### Licence

MIT
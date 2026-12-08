<p align="center">
  <img src="https://raw.githubusercontent.com/laradumps/laradumps-core/5.x/art/logo.png" height="128" alt="" />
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
Allows dumping values, JSON, structs, tables, labels, and development-only logs — similar to `dump()` in Laravel.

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
}
```

## 3. Configuration

The client posts to the LaraDumps desktop app (v5 or later) at `http://127.0.0.1:9191`. Change it with environment variables or `ds.Configure`:

| variable | default | what |
|---|---|---|
| `LARADUMPS_HOST` | `http://127.0.0.1:9191` | app address; from Docker use `http://host.docker.internal:9191` |
| `LARADUMPS_APP_TOKEN` | empty | the app's server token (Settings → Integrations), needed when the app is not on this machine |
| `LARADUMPS_PROJECT_PATH` | empty | project root sent with each dump; leave it empty unless the folder has a `laradumps.yaml` |
| `LARADUMPS_WORKDIR`, `LARADUMPS_WSL` | empty | path mapping for containers and WSL |

```go
ds.Configure(ds.Config{Host: "http://host.docker.internal:9191", Token: "your-app-token"})
```

## 4. Web servers (net/http, Laravel Go)

Dumps are safe from many goroutines. Inside a handler, chain the label on the dump you sent (`ds.Ds(order).Label("order")`): the top-level `ds.Label` and `ds.Screen` change the last dump of the whole process, which may belong to another request.

Each dump is sent before `Ds` returns, so a dump is never lost when the program ends. When the app is not running, the call returns at once (connection refused); an address that does not answer waits up to 2 seconds per dump.

## 5. Usage in Development Only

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

func Ds(v ...interface{}) {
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

func Ds(v ...interface{}) {
    fmt.Println(v...) // or empty
}
```

```go
package main

func main() {
	// Calls to ds() will be replaced with fmt.Println() in production mode

	Ds("This will only be dumped in development mode")
	Ds(struct{ Name string }{"Luan"})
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
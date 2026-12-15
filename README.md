# reverse-proxy

A reverse proxy in Go, written to learn what one does. Standard library only.

Status: early and paused. It routes requests by path to hard-coded backends; it does not load balance or read a config file yet.

## What it does today

`GET /server/{id}` forwards the request to the backend on port 900`{id}` (1 to 3) and streams the response back. Any other id returns 404.

## Run it

Start three `httpbin` backends on ports 9001 to 9003 (the commands are in the `Makefile`), then:

```bash
go run .
curl localhost:8080/server/2
```

## Next

`requirements.md` sketches the next step: a validated configuration file, loaded with Viper, that lists the server config and the resources it can reach.

## Layout

```
main.go        server setup and routes
handlers.go    request handlers
Makefile       starts the three test backends
requirements.md
```

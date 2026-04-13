# Test rest service

## Description

Simple Properties API in Go

## Extranal dependencies

Go 1.25.1

## Local build

```
go build -o build/gotest go/main.go
```

### Local run
```
go run ./go/main.go
```

### Handler test run

```
go test ./go -v
```

### Logic test run

```
go test ./go/property_api -v
```
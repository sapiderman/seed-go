# Golang Seed

![Go](https://github.com/sapiderman/seed-go/actions/workflows/go.yml/badge.svg)  

Small starter project to play around with golang features, github actions and various pipelines. Works well as example and mock server.

## Features

| Features          | Description                                                 |  
| :-----------------| :---------------------------------------------------------: |  
| net/http ServeMux | [routing with the standard library `http.ServeMux`](https://pkg.go.dev/net/http#ServeMux) |  
| contexts          | [contexts](https://golang.org/pkg/context/)                 |  
| log/slog          | [structured logging with the standard library `log/slog`](https://pkg.go.dev/log/slog) |  
| pgx               | [postgres driver and pool](https://github.com/jackc/pgx)    |  
| jwt               | [access and refresh tokens with golang-jwt](https://github.com/golang-jwt/jwt/v5) |  
| argon2id          | [password hashing with x/crypto](https://pkg.go.dev/golang.org/x/crypto/argon2) |  
| health check      | [RFC-style health JSON](https://tools.ietf.org/id/draft-inadarei-api-health-check-04.html), uptime and hostname checks, no dependency |  
| swagger ui        | [swagger.io](https://swagger.io/specification/) assets in `static/swagger`, served at `/docs/` |  
| | |  

todo:  

- circuit breaker  
- profiler  
- test

## endpoints

GET /  
GET /health  
GET /docs/  
GET /v1/hello  
GET /v1/time  
GET /v1/timeout  
GET /web/  

GET /v1/users  
GET /v1/devices  
POST /v1/user  
POST /v1/device  
POST /v1/callback/kredini  
POST /v1/checkout/inquiry  
POST /v1/onboarding  

## build

`go build ./...`  

## tests

`go test ./... -v -covermode=count -coverprofile=coverage.out`  

or  

`make test`  
`make test-coverage`  

## generate-binary

`go build -a -o seed-go-img cmd/Main.go`  
  
or  
  
`make build`  

## create docker

`make docker`  

## run docker  

`make docker-run`  

## some docs  

[license](./LICENSE)  
[code of conduct](./code_of_conduct.md)  

## project structure

├── cmd  
├── internal  
└── static  
  
| name          | descriptions                                       |  
| :------------ | :------------------------------------------------: |
| cmd           | main application lives here                        |  
| internal      | internal application and libraries are here        |  
| static        | swagger ui assets and spec (embedded, served at `/docs/`), web static files (served at `/web/`) |  
  
Further information see:  

1. [Golang Project Structure](https://tutorialedge.net/golang/go-project-structure-best-practices).

2. [Golang standard project layout](https://github.com/golang-standards/project-layout)  

## integrations  

Using some free ci tools and code quality scanners.  There's some really great tools for public projects, trying them here.

| Service           | Status                                               |
| :-------------    | :-----------------------------------:                 |
| [github integations](www.github.com/features/actions)     |               |
| [github codeQL](![CodeQL](https://github.com/sapiderman/seed-go/actions/workflows/codeql-analysis.yml/badge.svg)) | ![CodeQL](https://github.com/sapiderman/seed-go/actions/workflows/codeql-analysis.yml/badge.svg) |
| [azure](dev.azure.com) | [![Build Status](https://dev.azure.com/sapiderman/seed-go/_apis/build/status/sapiderman.seed-go?branchName=master)](https://dev.azure.com/sapiderman/seed-go/_build/latest?definitionId=1&branchName=master)               |
| [circleci](circleci.com) | [![Build Status](https://travis-ci.com/sapiderman/seed-go.svg?branch=master)](https://travis-ci.com/sapiderman/seed-go) |
| [travic-ci.com](https://travis-ci.com) |[![Build Status](https://travis-ci.com/sapiderman/seed-go.svg?branch=master)](https://travis-ci.com/sapiderman/seed-go)             |
| [appveyor.com](https://appveyor.com) | [![Build status](https://ci.appveyor.com/api/projects/status/dd8phuty1k4n4v23/branch/master?svg=true)](https://ci.appveyor.com/project/Budhi/seed-go/branch/master) |
| [goreportcard.com](https://goreportcard.com)  | [![Go Report Card](https://goreportcard.com/badge/github.com/sapiderman/seed-go)](https://goreportcard.com/report/github.com/sapiderman/seed-go)             |
| [codeclimate.com](https://www.codeclimate.com) | [![Maintainability](https://api.codeclimate.com/v1/badges/a99a88d28ad37a79dbf6/maintainability)](https://codeclimate.com/github/codeclimate/codeclimate/maintainability) |
|                   | [![Test Coverage](https://api.codeclimate.com/v1/badges/a99a88d28ad37a79dbf6/test_coverage)](https://codeclimate.com/github/codeclimate/codeclimate/test_coverage)             |  
| | |  

fork. clone. contribute and share!  

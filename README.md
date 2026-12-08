# Go example project

[![Go Reference](https://pkg.go.dev/badge/golang.org/x/example.svg)](https://pkg.go.dev/golang.org/x/example)

This repository is a fork of the basic Golang example repo, trimmed down to contain a single example.


## Build the project

```
$ cd hello
$ go build
```


A simple application that takes a command line argument, and then returns it to you in a string:

```
$ chmod +x hello/hello
$ ./hello/hello John Doe
```


The above will return 'Hello, John Doe!'

## Tests and Buildkite Test Engine

Run the tests locally with `go test ./hello`. To generate a sample failure, set
`DEMO_FAIL_TEST=1` before running the tests.

The Buildkite pipeline runs the tests in Docker and uploads results with the
Tests plugin. The test suite defaults to the pipeline slug. Configure the
suite's OIDC policy to allow this pipeline with `read_suites`, `read_test_plan`,
`write_test_plan`, and `write_uploads` scopes. The pipeline enables the sample
failure and treats test exit status 1 as a soft failure so the greeting
workflow can continue. Other test failures with exit status 1 are also soft
failures.

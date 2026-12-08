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

## Kubernetes image pipeline

Configure a Buildkite pipeline to upload `.buildkite/k8spipeline.yaml` and use
the `kubernetes` queue. Start it manually and enter the image version tag when
prompted. It builds the Git ref selected for the Buildkite build; the entered
version is the image tag, not a Git checkout selector.

Set `REGISTRY_SLUG` to your Buildkite OCI registry slug and create a cluster
secret named `REGISTRY_WRITE_TOKEN` with a Buildkite API token that has Read
Packages and Write Packages access. The image is pushed as
`packages.buildkite.com/<organization>/<registry>/hello:<version>`.

The Kubernetes cluster must allow rootless BuildKit user namespaces and the
pipeline's unconfined seccomp profile. Depending on the node configuration,
AppArmor may also need to be unconfined. The Buildkite Kubernetes agent stack
must support the step `image` attribute.

## GitHub releases

In the Buildkite pipeline's GitHub settings, enable release builds under
**Additional Webhooks**, and configure the GitHub repository webhook to send
release events. A release creation event builds and uploads the Linux
executable as a release asset, then publishes the release if it is still a
draft. The name prompt and greeting run only for UI builds.

The release job runs in Docker and downloads a pinned GitHub CLI binary. It
requires a Buildkite secret named
`GITHUB_RELEASE_TOKEN` containing a GitHub token with repository contents write
access. Restrict access to this secret to trusted release jobs. The release tag
must refer to the commit being built. Existing assets are not overwritten.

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

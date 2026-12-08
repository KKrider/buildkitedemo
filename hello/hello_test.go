package main

import (
	"io/ioutil"
	"os"
	"testing"
)

func TestGreeting(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{name: "single name", args: []string{"Ada"}, want: "Hello, Ada!\n"},
		{name: "multiple words", args: []string{"Jane", "Doe"}, want: "Hello, Jane Doe!\n"},
		{name: "no name", want: "Hello, !\n"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			reader, writer, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()

			originalArgs, originalStdout := os.Args, os.Stdout
			defer func() {
				os.Args, os.Stdout = originalArgs, originalStdout
			}()
			os.Args = append([]string{"hello"}, test.args...)
			os.Stdout = writer
			main()
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}

			output, err := ioutil.ReadAll(reader)
			if err != nil {
				t.Fatal(err)
			}
			if string(output) != test.want {
				t.Errorf("got %q, want %q", output, test.want)
			}
		})
	}
}

func TestIntentionalFailure(t *testing.T) {
	if os.Getenv("DEMO_FAIL_TEST") != "1" {
		t.Skip("set DEMO_FAIL_TEST=1 to generate a sample failure")
	}
	t.Fatal("intentional failure for Buildkite Test Engine")
}

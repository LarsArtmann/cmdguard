package core_test

import (
	"fmt"

	core "github.com/larsartmann/cmdguard/core"
)

func ExampleParsePort() {
	p, err := core.ParsePort("8080")
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	fmt.Println(p.Int(), p.IsValid())
	// Output: 8080 true
}

func ExampleParsePort_named() {
	p, err := core.ParsePort("https")
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	fmt.Println(p.Int())
	// Output: 443
}

func ExampleParseEmail() {
	e, err := core.ParseEmail("user@example.com")
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	fmt.Println(e.String())
	// Output: user@example.com
}

func ExampleParseURL() {
	u, err := core.ParseURL("https://example.com/path")
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	fmt.Println(u.String())
	// Output: https://example.com/path
}

func ExampleParseDuration() {
	d, err := core.ParseDuration("1h30m")
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	fmt.Println(d.String(), d.Seconds())
	// Output: 1h30m0s 5400
}

func ExampleParseHostPort() {
	hp, err := core.ParseHostPort("localhost:8080")
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	fmt.Println(hp.String())
	// Output: localhost:8080
}

func ExampleParseFilePath() {
	fp, err := core.ParseFilePath("/tmp/data.log", false)
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	fmt.Println(fp.String() != "")
	// Output: true
}

func ExampleParseLogLevel() {
	l, err := core.ParseLogLevel("debug")
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	fmt.Println(l.String())
	// Output: debug
}

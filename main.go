// SPDX-FileCopyrightText: Copyright 2026 The OpenVEX Authors
// SPDX-License-Identifier: Apache-2.0

// demo-vexflow is a small program with vulnerable dependencies, used to test
// and demo vexflow. It reads a list of people from a YAML file and greets
// each of them.
package main

import (
	"fmt"
	"io"
	"os"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
)

// Config is the file the program reads.
type Config struct {
	// Greeting is the word to greet with. Defaults to "hello".
	Greeting string `yaml:"greeting"`

	// People are the names to greet.
	People []string `yaml:"people"`
}

const defaultGreeting = "hello"

// readConfig parses the YAML data of a configuration file.
func readConfig(r io.Reader) (*Config, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	conf := &Config{}
	if err := yaml.Unmarshal(data, conf); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}
	if conf.Greeting == "" {
		conf.Greeting = defaultGreeting
	}
	return conf, nil
}

// greet writes a line greeting each of the people in the config, with the
// words in title case.
func greet(w io.Writer, conf *Config) error {
	title := cases.Title(language.English)
	for _, name := range conf.People {
		if _, err := fmt.Fprintf(w, "%s, %s!\n", title.String(conf.Greeting), title.String(name)); err != nil {
			return fmt.Errorf("writing greeting: %w", err)
		}
	}
	return nil
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	in := stdin
	if len(args) > 0 && args[0] != "-" {
		f, err := os.Open(args[0])
		if err != nil {
			return fmt.Errorf("opening config: %w", err)
		}
		defer f.Close() //nolint:errcheck // Read only
		in = f
	}

	conf, err := readConfig(in)
	if err != nil {
		return err
	}
	return greet(stdout, conf)
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

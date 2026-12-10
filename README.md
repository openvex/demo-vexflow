# demo-vexflow

A repository to test and demo [vexflow](https://github.com/openvex/vexflow),
the OpenVEX tool to manage VEX data.

It holds a small Go program built on dependencies with known
vulnerabilities, so that vexflow always has something to triage here.

> [!WARNING]
> The dependencies of this program are vulnerable on purpose. Do not use it
> for anything, and do not update the dependencies to fix the
> vulnerabilities: they are the test data.

## The program

`demo-vexflow` reads a list of people from a YAML file and greets each of
them:

```console
$ go run . people.yaml
Hello, Ada Lovelace!
Hello, Grace Hopper!
```

## The vulnerabilities

The dependencies are pinned in [`go.mod`](go.mod) to versions with known
vulnerabilities. Some reach the program and some do not, to have both kinds
of VEX statements to make:

| Vulnerability | Package | What it is | Does it affect the program? |
| --- | --- | --- | --- |
| CVE-2022-28948 | `gopkg.in/yaml.v3` | `Unmarshal` panics on invalid input | Yes: the program calls `yaml.Unmarshal` on the file it is given |
| CVE-2022-32149 | `golang.org/x/text` | `language.ParseAcceptLanguage` takes a long time to parse a crafted header | No: the program never calls it, it only uses `cases.Title` |
| CVE-2026-56851 | `golang.org/x/text` | The Nickname profile of `secure/precis` panics on crafted input | No: the `secure/precis` package is not part of the program |
| CVE-2026-56852 | `golang.org/x/text` | A `unicode/norm` iterator loops forever on invalid UTF-8 | Needs a real triage: `cases` builds on `unicode/norm` |

Vulnerability databases change: scanners may report more than these over
time. The Go version in `go.mod` is kept up to date so that the standard
library does not add findings of its own.

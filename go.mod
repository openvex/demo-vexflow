module github.com/openvex/demo-vexflow

go 1.27.5

// These versions are old on purpose: they have known vulnerabilities for
// vexflow to find. See the README before updating them.
require (
	golang.org/x/text v0.3.7
	gopkg.in/yaml.v3 v3.0.0-20210107192922-496545a6307b
)

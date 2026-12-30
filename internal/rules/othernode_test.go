package rules

import (
	"os"
	"strings"
	"testing"

	"github.com/pritam-ago/unbotch/internal/testkit"
)

func TestMajorFor(t *testing.T) {
	for rng, want := range map[string]int{"14.x": 14, ">=18 <21": 20, "^16.13.0 || >=18": 24, "15": 15, "v14.20, v16.13 or v18.10": 18, ">= 12.0.0 < 15": 14, "<17": 16, "lts/*": 0, "": 0, "~10.24.1": 10, "14.17.0": 14} {
		if got := majorFor(rng); got != want {
			t.Errorf("%q: Node %d, want %d", rng, got, want)
		}
	}
}

// A failure about Node's version offers that Node, for this project only.
func TestOtherNode(t *testing.T) {
	defer func(v func() string) { nodeVersionNow = v }(nodeVersionNow)
	nodeVersionNow = func() string { return "22.24.0" }
	const gyp = "npm error gyp ERR! stack Error\nnpm error gyp ERR! not ok\n"
	for name, c := range map[string]struct {
		files     map[string]string
		out, want string
	}{
		"npm engines":         {nil, "npm error code EBADENGINE\nnpm error notsup Required: {\"node\":\"14.x\"}\nnpm error notsup Actual:   {\"npm\":\"10.9.9\",\"node\":\"v22.24.0\"}\n", "use Node 14 for this (it asks for Node 14.x)"},
		"yarn engines":        {nil, `error a@1.0.0: The engine "node" is incompatible with this module. Expected version ">=12 <17". Got "22.24.0"`, "use Node 16 "},
		"a tool's own":        {nil, "The Angular CLI requires a minimum Node.js version of v24.1.\n\n", "use Node 24 "},
		"gulp 3":              {nil, "ReferenceError: primordials is not defined\n    at fs.js:47:5\n", "use Node 10 "},
		"gulp 3, .nvmrc":      {map[string]string{".nvmrc": "v8.17.0\n"}, "ReferenceError: primordials is not defined\n", "use Node 8 "},
		"node-sass":           {map[string]string{"package.json": `{"dependencies":{"node-sass":"^4.13.1"}}`}, gyp + "npm error gyp ERR! cwd /p/node_modules/node-sass\nnpm error path /p/node_modules/node-sass/x\n", "use Node 12 "},
		"native, old project": {map[string]string{".nvmrc": "14"}, gyp, "use Node 14 for this (.nvmrc says 14)"},
		"native, no word":     {nil, gyp, ""},
		"native, new project": {map[string]string{"package.json": `{"engines":{"node":">=18"}}`}, gyp, ""},
		"something else":      {map[string]string{".nvmrc": "14"}, "TypeError: x is not a function\n", ""},
	} {
		wd, _ := os.Getwd()
		os.Chdir(testkit.Setup(t, c.files))
		f := OtherNode(&Target{Cmd: []string{"npm", "install"}, Lang: "node"}, c.out)
		os.Chdir(wd)
		if got := ""; f != nil {
			got = f.Desc
			if c.want == "" || !strings.HasPrefix(got, c.want) {
				t.Errorf("%s: %q, want %q", name, got, c.want)
			}
			if f.Auto() {
				t.Errorf("%s: it downloads, so it has to ask", name)
			}
		} else if c.want != "" {
			t.Errorf("%s: nothing, want %q", name, c.want)
		}
	}
}

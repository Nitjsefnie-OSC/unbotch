package services

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pritam-ago/unbotch/internal/checks"
	"github.com/pritam-ago/unbotch/internal/plan"
)

// offered are the services a fix started while a program is run by itself, outside unbotch up.
var offered = NewSvcRun()

// StopOffered stops what the fixes started, as unbotch up does at its end. Nothing is removed.
func StopOffered() { StopServices(offered.Recorded()) }

// ProjectRoot is the project the current folder belongs to: what unbotch up said, or the nearest
// folder above with a .git, or this one.
func ProjectRoot() string {
	wd, _ := os.Getwd()
	if r := os.Getenv("UNBOTCH_ROOT"); r != "" {
		return r
	}
	for d := wd; ; d = filepath.Dir(d) {
		if checks.Exists(filepath.Join(d, ".git")) {
			return d
		}
		if filepath.Dir(d) == d {
			return wd
		}
	}
}

// StartFix is the fix for a service on this machine that isn't running: the project's own compose
// service, or a new container with the app's login. ok is false when unbotch can't start it.
func StartFix(service string, port int) (fix checks.Fix, ok bool) {
	if !checks.Has("docker") {
		return fix, false
	}
	wd, _ := os.Getwd()
	root := ProjectRoot()
	dir := filepath.ToSlash(plan.RelTo(root, wd))
	need := plan.Need{Service: service, Port: port}
	for _, n := range plan.FindNeeds(root, dir, []string{service}, nil) {
		if n.Service == service && !n.Remote && n.Port == port {
			need = n
		}
	}
	for _, s := range planStarts(root, filepath.Base(root), []string{dir}, []plan.Need{need}, winServiceLookup) {
		s.run = offered
		var how string
		switch s.kind {
		case "compose":
			how = fmt.Sprintf("start %s with the project's compose file (%s: %s)", s.labels(), filepath.Base(s.file), strings.Join(s.names, ", "))
		case "container":
			how = fmt.Sprintf("start %s in a Docker container, %s, on port %d", s.labels(), s.container, s.port)
		default:
			continue
		}
		if s.ask != "" {
			how += ". " + s.ask
		}
		return checks.Fix{Desc: how, Does: "runs it until your program ends, and keeps its data", Apply: func() error {
			if !waitForDocker() {
				return errors.New("Docker isn't running")
			}
			if s.kind == "container" {
				s.startContainer(root)
			} else if s.keepExisting(root) {
				s.startCompose(root)
			}
			if !s.answering() {
				return errors.New(s.labels() + " still isn't answering on its port")
			}
			return nil
		}}, true
	}
	return fix, false
}

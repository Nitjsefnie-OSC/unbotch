package rules

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/pritam-ago/unbotch/internal/checks"
)

// More errors of public projects, found on December 30, 2026. Like the rest of plainWords,
// their words leave no doubt, whatever the command.
func init() {
	plainWords = append(plainWords, []says{
		// JavaScript and its workspaces
		{re: rx(`(?m)^(\S+) ([\w:-]+): (?:/bin/)?(?:sh|bash): (?:line )?(?:\d+: )?([\w.-]+): (?:command )?not found$`), fix: toolOfScript, say: "the ${2} script of ${1} runs ${3}, which isn't installed"},
		{re: rx(`Cannot determine project or target for command`), say: "angular.json gives no project here this command can work on: it has no such target (test, lint, e2e), or no project of this name", try: "look at \"architect\" in angular.json. ng generate config, or ng add, adds a target; ng test and the project's name chooses one"},
		{re: rx(`DriverPackageNotInstalledError: (\w+) package has not been found installed\. Try to install it: npm install ([\w@/.-]+)`), say: "TypeORM needs the package ${2} for this kind of database, and it isn't installed", try: "add it to the project: npm install ${2}. If the project has another driver, the type in its TypeORM settings doesn't fit it"},
		{re: rx(`Playwright does not support (\w+) on ([\w.-]+)`), say: "this Playwright has no ${1} for this system (${2}): the system is newer than it, or a kind it doesn't cover", try: "update Playwright. To install the project without its browsers: PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=1 in front of the install"},
		{re: rx(`npm (?:error|ERR!) Exit handler never called`), say: "npm itself stopped in the middle: it's a fault in npm, often after a download broke off", try: "run it again. If it happens again: npm cache verify, or a newer npm (npm install -g npm@latest)"},
		// PHP
		{re: rx(`Please run \[?\.?/?(vendor/bin/pest)\]? instead`), say: "the tests are written for Pest, and PHPUnit can't run them", fix: usePest},
		{re: rx(`(?m)^(?:\d+\) )?No tests found in class "([^"]+)"`), say: "PHPUnit found no tests in ${1}", try: "a test is a public method whose name starts with test, or one with #[Test] above it. PHPUnit 12 and newer don't read @test in a comment any more: change it to #[Test], or use the PHPUnit version the project was made for"},
		{re: rx(`(?m)^No tests executed!`), say: "PHPUnit found no tests to run", try: "check the folder in phpunit.xml, and that the files there end in Test.php"},
		// Python
		{re: rx(`Multiple top-level (packages|modules) discovered in a flat-layout: ([^\n]{1,120})`), say: "setuptools can't tell which folders belong to the package, so it won't build it: ${2}", try: "name them in pyproject.toml: [tool.setuptools] with packages = [\"the_one\"]. If the project isn't a package but an app, don't install it: install what it needs (requirements.txt, or uv sync --no-install-project)"},
		{re: rx(`module 'pkgutil' has no attribute 'ImpImporter'`), say: "an old setuptools, which one of the packages asks for, doesn't work with Python 3.12 or newer", try: "the package it was building (the last Collecting line above) is from before that Python: ask for a newer version of it. Or make the virtual environment with an older Python: uv venv --python 3.11, or pyenv"},
		{re: rx(`(\w+)/[\w/]+\.pyx:\d+:\d+: [^\n]+\n(?s:.*)(?:Error compiling Cython file|Cython\.Compiler\.Errors\.CompileError)`), say: "the package ${1} has to be built here, and its source doesn't fit the Cython of today", try: "it has no ready-made file for this Python. Make the virtual environment with an older Python (uv venv --python 3.11, or pyenv), or ask for a newer version of the package that wants ${1}"},
		{re: rx(`pkg-config could not find libraries \['([\w.+-]+)'`), say: "a package has to be built here, and that needs the C library ${1}, which isn't installed, or its development files aren't", fix: showLib},
		{re: rx(`ERROR: Missing required plugins: ([^\n]+)`), say: "pytest's settings here ask for plugins that aren't installed: ${1}", fix: pytestPlugin},
		{re: rx(`(?s)The Poetry configuration is invalid:\s+- ([^\n]+)`), say: "Poetry can't use pyproject.toml: ${1}", fix: templateFolder},
		// Ruby
		{re: rx("Permission(?: |\\+)denied(?: |\\+)(?:@|%40)(?: |\\+)dir_s_mkdir(?: |\\+)-(?: |\\+)((?:/|%2F)(?:var|usr|opt|Library)\\S*?)(?:(?:/|%2F)cache)?(?:&|\\s|$)"), say: "Bundler can't install the gems: your user may not write in the system's folder for them", fix: gemsHere},
		{re: rx(`(?m)^An error occurred while installing (\S+) \(([^)]+)\), and Bundler cannot continue`), say: "the gem ${1} ${2} didn't install, and the lines above it say why", fix: gemsHere},
		{re: rx(`Your Ruby version is ([\d.]+), but your Gemfile specified ([^\n]+)`), say: "the Gemfile wants Ruby ${2}, and this is Ruby ${1}", try: "get that Ruby beside this one (rbenv, asdf or mise install it). If the app isn't strict about it, change the ruby line in the Gemfile"},
		// Java and Scala
		{re: rx(`(?:Setting a Security Manager is not supported|UnsupportedOperationException cannot be cast to class xsbti\.FullReload)`), say: "this sbt is too old for this Java: Java 24 took away something it uses (the Security Manager)", try: "raise sbt.version in project/build.properties to 1.10 or newer, or run it with an older JDK (17 or 21): point JAVA_HOME at one"},
		{re: rx(`Failed to execute goal ([\w.-]+):([\w.-]+):[^\n]*Unsupported class file major version (\d+)`), fix: classVersion, say: "the Maven plugin ${2} is older than this Java, and can't read what it compiles"},
		{re: rx(`Project directory '([^']+)' is not part of the build defined by settings file '([^']+)'`), fix: gradleNotIncluded, say: "Gradle doesn't know this folder: the settings file above it doesn't list it"},
		{re: rx(`Step '([\w-]*(?:java-?format|google-?java)[\w-]*)' found problem in[^\n]*(?s:.*?)NoSuchMethodError: '[^']*com\.sun\.tools\.javac`), say: "the code formatter Spotless runs, ${1}, is older than this Java and can't work with it", try: "run without the formatting check: mvn -Dspotless.check.skip=true -Dspotless.apply.skip=true, or with Gradle: -x spotlessCheck. To keep it, raise ${1}'s version, or use an older JDK"},
		// Go
		{re: rx(`(?s)Key: '[\w.\[\]]+' Error:Field validation for .*`), say: "the program's settings, or the request, miss a value they must have", fix: missingFields},
		// .NET
		{re: rx(`LocalDB is not supported on this platform`), say: "the app's connection string names LocalDB, a SQL Server that only Windows has", try: "run SQL Server in Docker (mcr.microsoft.com/mssql/server), and point the connection string in appsettings.Development.json at it: Server=localhost,1433;User Id=sa;Password=...;TrustServerCertificate=True"},
		{re: rx(`GitVersioning\S*[^\n]*(?:ThrowShallowClone|[Ss]hallow clone)`), say: "the project counts its git history to make its version number, and this clone has only the newest part of it", fix: wholeHistory},
		{re: rx(`error ASPIRE\d+:[^\n]*Aspire CLI`), say: "this .NET Aspire project needs the Aspire command line tool, which isn't installed", try: "install it from https://get.aspire.dev, then open a new terminal"},
		{re: rx(`error CS8102: Public signing was specified and requires a public key`), say: "the project signs what it builds, and names no key file, or one that isn't here", try: "see AssemblyOriginatorKeyFile in the project file or Directory.Build.props. To build without signing: dotnet build -p:SignAssembly=false -p:PublicSign=false"},
		// Rust, Haskell, Swift
		{re: rx("unable to update (https?://[^\\s#?]+)[^\\n]*(?s:.*?)revision (\\w{7})\\w* not found"), say: "Cargo couldn't get the commit ${2} of ${1}, which the project depends on", try: "if you can open that address, the commit was deleted there, or the connection broke: try again, or with CARGO_NET_GIT_FETCH_WITH_CLI=true. If it's gone: cargo update, and the package's name, takes a newer one"},
		{re: rx(`The package list for 'hackage\.haskell\.org' does not exist`), say: "cabal hasn't downloaded the list of Haskell packages yet, so it finds none", fix: runFix("cabal", "update")},
		{re: rx(`(?s)needed since \S+ is a build target.*?Recommended action: try adding the following to your extra-deps`), say: "the project uses packages that aren't in the Stackage snapshot stack.yaml names, or other versions of them", try: "add the lines above, with their long numbers, to extra-deps in stack.yaml. Or choose a snapshot (resolver) from the project's time"},
		{re: rx(`error: '([^']+)': unknown package '([^']+)' in dependencies of target '([^']+)'; valid packages are: '([^']+)' \(at '([^']+)'`), say: "Swift knows a local package by its folder's name, and that is ${4} here, while the project calls it ${2}", try: "rename the folder to ${2}, or clone it again under that name: git clone, the address, ${2}"},
		{re: rx(`(?s)error: [^\n]+\n.*Failed frontend command:\n[^\n]*?/\.build/checkouts/([\w.-]+)/`), say: "a package the project uses, ${1}, doesn't compile with this Swift", try: "get newer versions of the packages: swift package update. If Package.swift holds ${1} back, raise its version there. On Linux, an Apple-only version may never compile"},
		// C and system tools
		{re: rx(`rejecting: \S+ \(conflict: pkg-config package ([\w.+-]+?)(?:-any|[<>=^]\S*)?, not found in the pkg-config database\)`), say: "the project needs the C library ${1}, which isn't installed, or its development files aren't", fix: showLib},
		{re: rx(`(?m)unable to find llvm-config`), say: "building this needs LLVM's own development files, and its llvm-config program isn't on the PATH", try: "install the LLVM version the project's README names. Ubuntu, Debian: sudo apt install llvm-dev. macOS: brew install llvm. If the README offers a build without LLVM, that is far quicker"},
		{re: rx(`(?s)CMake Error.*?\(missing: (\w+?)_(?:LIBRAR|INCLUDE)\w+`), say: "CMake didn't find the library ${1}, which the project needs", fix: showLib},
		{re: rx(`(?m)^Error: (\S+?)/lib/luarocks/\S+ does not exist and your user does not have write permissions in (\S+)`), say: "your user may not write in ${2}, where LuaRocks installs the project's packages", try: "keep them in your own folder: luarocks install --local, or luarocks make --local. Only for a system-wide install: sudo"},
	}...)
}

// toolOfScript: a script inside a workspace runs a tool; which one decides where it comes from.
func toolOfScript(t *Target, m []string, d *checks.Diagnosis) {
	switch n := m[3]; {
	case checks.Contains(managers, n):
		offerManager(d, n)
	case ToolInstall(n, libOS) != "":
		d.Advise("to install it: %s", ToolInstall(n, libOS))
	case checks.Exists("node_modules"):
		d.Advise("if it's one of the packages' own programs, install them again: %s install. If not, install %s on this computer", checks.NpmTool(), n)
	default:
		d.Advise("install the project's packages first: %s install. If %s isn't one of them, install it on this computer", checks.NpmTool(), n)
	}
}

// pytestPlugin offers the plugins pytest's settings ask for.
func pytestPlugin(t *Target, m []string, d *checks.Diagnosis) {
	names := strings.FieldsFunc(m[1], func(r rune) bool { return r == ',' || r == ' ' })
	for _, n := range names {
		if !checks.Pat(`^[\w.\[\]-]+$`).MatchString(n) {
			return
		}
	}
	d.Advise("install them into the project's virtual environment: pip install %s", strings.Join(names, " "))
}

// templateFolder: a cookiecutter template's files have {{ }} where a name will be.
func templateFolder(t *Target, m []string, d *checks.Diagnosis) {
	if wd, _ := filepath.Abs("."); strings.Contains(wd, "{{") {
		d.Cause = "this folder is a template, not a project yet: Poetry can't read the {{ }} in its pyproject.toml"
		d.Check("the folder's own name has {{ }} in it")
		d.Advise("make a project from it first: uvx cookiecutter, and the template's address or folder")
		return
	}
	d.Advise("fix that line, and check the file with: poetry check")
}

// classVersion names the Java that a class file's number stands for.
func classVersion(t *Target, m []string, d *checks.Diagnosis) {
	n := 0
	fmt.Sscan(m[3], &n)
	if n > 44 {
		d.Check("class file version %d is Java %d", n, n-44)
	}
	d.Advise("raise the version of %s:%s in pom.xml, or build with an older JDK (17 or 21): point JAVA_HOME at one", m[1], m[2])
}

// usePest runs the tests with the program they are for.
func usePest(t *Target, m []string, d *checks.Diagnosis) {
	if !checks.Exists(m[1]) {
		d.Advise("run them with: php %s", m[1])
		return
	}
	d.Fixes = []checks.Fix{{Desc: "run them with Pest: php " + m[1], Safe: true, Keep: "run php " + m[1] + " instead of phpunit",
		Apply: func() error { t.Cmd = []string{"php", m[1]}; return nil }}}
}

// gradleNotIncluded says which settings file has to list the folder.
func gradleNotIncluded(t *Target, m []string, d *checks.Diagnosis) {
	if rel, err := filepath.Rel(filepath.Dir(m[2]), m[1]); err == nil && !strings.HasPrefix(rel, "..") {
		d.Advise("list it in %s: include(\"%s\")", filepath.Base(m[2]), strings.ReplaceAll(filepath.ToSlash(rel), "/", ":"))
	}
	d.Advise("if it's left out on purpose (only for another system, say), it can't be built here")
}

// wholeHistory offers to get the rest of a shallow clone.
func wholeHistory(t *Target, m []string, d *checks.Diagnosis) {
	d.Fixes = []checks.Fix{{Desc: "get the whole history: git fetch --unshallow", Does: "downloads the project's older commits",
		Apply: func() error { return checks.Loud("git", "fetch", "--unshallow") }}}
}

// runFix is a fix that runs one command, which downloads something.
func runFix(cmd ...string) func(*Target, []string, *checks.Diagnosis) {
	return func(t *Target, m []string, d *checks.Diagnosis) {
		d.Fixes = []checks.Fix{{Desc: strings.Join(cmd, " "), Does: "downloads the list", Apply: func() error { return checks.Loud(cmd[0], cmd[1:]...) }}}
	}
}

// missingFields names what Go's validator found missing or wrong, all of it at once.
func missingFields(t *Target, m []string, d *checks.Diagnosis) {
	var missing, wrong []string
	config := false
	for _, f := range checks.Pat(`Key: '([\w.\[\]]+)' Error:Field validation for '\w+' failed on the '(\w+)' tag`).FindAllStringSubmatch(m[0], -1) {
		top, name, _ := strings.Cut(f[1], ".")
		config = config || checks.Pat(`(?i)conf|setting|env|option`).MatchString(top)
		if strings.HasPrefix(f[2], "required") {
			missing = append(missing, name)
		} else {
			wrong = append(wrong, name+" (its rule: "+f[2]+")")
		}
	}
	what := "values that must be there are empty: "
	if config {
		what = "settings the program must have aren't set: "
	}
	switch {
	case len(missing) > 0:
		d.Cause = what + strings.Join(missing, ", ")
	case len(wrong) > 0:
		d.Cause = "values don't pass the program's own check: " + strings.Join(wrong, ", ")
	}
	if config {
		d.Advise("give them a value in the program's config file or its environment variables: the README, or the struct with these fields, says what each is called there")
	} else {
		d.Advise("the struct's `validate` tags say what each field must be. Look at where the value is filled in")
	}
}

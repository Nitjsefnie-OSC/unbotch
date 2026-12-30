package rules

import "github.com/pritam-ago/unbotch/internal/checks"

// pyWord is one of Python's own error messages in plain words: what it means, and what to try.
// The groups of re are ${n} in both.
type pyWord struct {
	kind string // "" for any
	re   *checks.Re
	why  string
	try  string
}

var pyFromModule = checks.Rx(`^module '([\w]+)' has no attribute|^cannot import name '[^']+' from '([\w]+)'`)

var pyWords = []pyWord{
	{"TypeError", rx(`can only concatenate str \(not "(\w+)"\) to str`), "the code joins text and a value of type ${1} with +, and + needs two of the same kind", "to join them as text: str(value), or an f-string like f\"{a}{b}\". To add them as numbers, turn the text into one with int() or float(): input() always gives text"},
	{"TypeError", rx(`unsupported operand type\(s\) for (\S+): '(\w+)' and '(\w+)'`), "${1} doesn't work between a value of type ${2} and one of type ${3}", "check where both come from. input() and files give text: int() or float() turns it into a number. NoneType means it never got a value"},
	{"TypeError", rx(`'([^']+)' not supported between instances of '(\w+)' and '(\w+)'`), "${1} can't compare a value of type ${2} with one of type ${3}", "turn one into the other's type first: input() and files give text, and int() makes a number of it"},
	{"TypeError", rx(`(\S+) missing (\d+) required (?:positional|keyword-only) arguments?: (.+)`), "${1} was called without something it needs: ${3}", "give it in the call, or a default in the def line. When self is what's missing, the class itself was called on: make an object first, with ClassName()"},
	{"TypeError", rx(`(\S+) takes (?:from )?(\d+)(?: to \d+)? positional arguments? but (\d+) (?:was|were) given`), "${1} was called with ${3} values, and it takes ${2}", "compare the call with the def line. In a class, Python passes the object itself first, so a method's first parameter has to be self"},
	{"TypeError", rx(`(\S+) got an unexpected keyword argument '(\w+)'`), "${1} has no parameter called ${2}", "check the spelling. When it's a library's function, the installed version may be newer or older than the code: its release notes say when ${2} came or went"},
	{"TypeError", rx(`(\S+) got multiple values for (?:keyword )?argument '(\w+)'`), "${1} got ${2} twice, once by its place and once by its name", "take one of them out of the call"},
	{"TypeError", rx(`'NoneType' object is not (\w+)|argument of type 'NoneType' is not iterable`), "a value is None where a real one was expected", "find where that value comes from. A function with no return gives None, and so do list.sort() and list.append()"},
	{"AttributeError", rx(`'NoneType' object has no attribute '(\w+)'`), "something is None where a real value was expected, and the code asked it for .${1}", "find where that value comes from. A function with no return gives None, and so does a search that found nothing"},
	{"TypeError", rx(`'(\w+)' object is not callable`), "a value of type ${1} is followed by ( ), as if it were a function", "a variable may have the name of a function (list, str, sum) and hide it: rename it. Or an operator or comma is missing before the ("},
	{"TypeError", rx(`'(\w+)' object is not subscriptable`), "a value of type ${1} is followed by [ ], and it has nothing inside to look up", "if it's a function, call it with ( ). Else check what the value really is, with print(type(x))"},
	{"TypeError", rx(`'(\w+)' object is not iterable`), "the code loops over a value of type ${1}, which isn't a list or anything like one", "to count up to a number: range(n)"},
	{"TypeError", rx(`'(\w+)' object does not support item assignment`), "a ${1} can't be changed in place", "make a new one, or use a list: list(x)"},
	{"TypeError", rx(`(?:list|tuple) indices must be integers or slices, not (\w+)`), "a list was asked for an item by ${1}, and it only knows positions (0, 1, 2)", "if it holds dicts, choose one first: items[0][\"name\"], or loop over it"},
	{"TypeError", rx(`string (?:indices must be integers|index indices must be integers)`), "a piece of text was asked for an item by name, as if it were a dict", "if it's JSON, json.loads(text) makes a dict of it. In a loop over a dict, the loop variable is the key, not the value"},
	{"TypeError", rx(`(?:cannot use '(\w+)' as a (?:dict key|set element) \()?unhashable type: '(\w+)'`), "a ${2} can't be a dict's key or go in a set, because it can change", "use a tuple for a list, or a value that names it, like its id"},
	{"TypeError", rx(`Object of type (\w+) is not JSON serializable`), "JSON has no way to write a value of type ${1}", "turn it into text or a number first: str(x) or x.isoformat() for a date, x.tolist() for NumPy, or json.dumps(..., default=str)"},
	{"TypeError", rx(`object (\w+) can't be used in 'await' expression`), "the code awaits a value of type ${1}, which isn't something to wait for", "take the await away: that function isn't async"},
	{"TypeError", rx(`'coroutine' object is not|'coroutine' object has no`), "an async function was called without await, so the code has a promise of the answer, not the answer", "put await before the call"},
	{"AttributeError", rx(`'coroutine' object has no attribute`), "an async function was called without await, so the code has a promise of the answer, not the answer", "put await before the call"},
	{"TypeError", rx(`Descriptors cannot be created directly`), "a package here was made for an older protobuf than the one installed", "pip install \"protobuf<=3.20.3\", or a newer version of the package that uses it"},
	{"ValueError", rx(`invalid literal for int\(\) with base 10: (.+)`), "int() got ${1}, which isn't a whole number", "check the text first (text.strip().isdigit()), or catch ValueError and ask again. For a number with a point, use float()"},
	{"ValueError", rx(`could not convert string to float: (.+)`), "float() got ${1}, which isn't a number", "look for spaces, a currency sign, a comma in place of the point, or a header line of the file"},
	{"ValueError", rx(`(?:too many|not enough) values to unpack \(expected (?:at least )?(\d+)(?:, got (\d+))?\)`), "the names on the left of = and the values on the right aren't as many: ${1} names", "print the right side. To loop over a dict's keys and values: for k, v in d.items()"},
	{"ValueError", rx(`The truth value of (?:a|an) (\w+)(?: with more than one element)? is ambiguous`), "if got a whole ${1}, not one yes or no", "say which you mean: .any(), .all() or .empty. To combine conditions, use & and |, each side in ( )"},
	{"ValueError", rx(`time data '([^']+)' does not match format '([^']+)'`), "the date ${1} isn't written the way the code expects, ${2}", "change the format to fit: %d day, %m month, %Y year with 4 digits, %H:%M hours and minutes"},
	{"NameError", rx(`name '(\w+)' is not defined`), "nothing is called ${1} at this point", "check the spelling and the capitals, that it gets its value above this line, and that it's imported. If it's meant as text, put quotes around it"},
	{"UnboundLocalError", rx(`(?:local variable '(\w+)' referenced before assignment|cannot access local variable '(\w+)')`), "${1}${2} is used in the function before it has a value there", "the name gets a value somewhere in this function, so Python treats it as the function's own. Pass it in, or give it a value first; global works too"},
	{"AttributeError", rx(`(?:partially initialized )?module '([\w.]+)' has no attribute '(\w+)'`), "the module ${1} has nothing called ${2}", "check the spelling. When it's a library, the installed version may be newer or older than the code: pip show ${1}"},
	{"AttributeError", rx(`'(\w+)' object has no attribute '(\w+)'`), "a value of type ${1} has nothing called ${2}", "check the spelling, and that the value is what you think: print(type(x)). When the type is a library's, its version may be newer or older than the code"},
	{"ImportError", rx(`cannot import name '([\w.]+)' from '([\w.]+)'`), "${2} has nothing called ${1} to import", "check the spelling. When it's a library, the installed version is probably newer or older than the code expects. When it's your own file, two files may import each other"},
	{"ImportError", rx(`attempted relative import beyond top-level package`), "the dots in an import go above the package's top folder", "run it from the folder above the package: python -m package.file"},
	{"IndexError", nil, "it asked for a position past the end of a list", "the last item is at len(x) - 1, and an empty list has none. x[-1] is the last one"},
	{"KeyError", nil, "it asked a dict for a key that isn't there", "compare the key with the dict's contents, or use .get()"},
	{"ZeroDivisionError", nil, "it divided by zero", "check the number before dividing. An empty list's len() is a usual zero"},
	{"RecursionError", nil, "a function keeps calling itself and never stops", "give it a case where it returns without calling itself"},
	{"UnicodeDecodeError", nil, "the file isn't in the text encoding Python assumed", `open it with open(path, encoding="utf-8")`},
	{"UnicodeEncodeError", nil, "the text has a character that this terminal or file can't show", `for a file: open(path, "w", encoding="utf-8"). For the terminal: set PYTHONUTF8=1`},
	{"JSONDecodeError", nil, "the text isn't valid JSON", "print it first. \"line 1 column 1 (char 0)\" means it's empty, or a web page and not JSON"},
	{"EOFError", nil, "the program asked for input, and there was none to read", "run it in a terminal, where you can type. In CI or a container there's nobody to answer"},
	{"NotImplementedError", nil, "the code reached a part that its author left unwritten, or that this system doesn't have", ""},
	{"StopIteration", nil, "next() was called on something with nothing left", "give next() a second value to use then: next(it, None)"},
	{"ModuleNotFoundError", nil, "", ""},
}

// pythonPlain puts one of Python's own errors in plain words, or gives "".
func pythonPlain(kind, msg string) (why, try string) {
	for _, w := range pyWords {
		if w.kind != kind {
			continue
		}
		if w.re == nil {
			return w.why, w.try
		}
		if i := w.re.FindStringSubmatchIndex(msg); i != nil {
			fill := func(s string) string { return string(w.re.Regexp().ExpandString(nil, s, msg, i)) }
			return fill(w.why), fill(w.try)
		}
	}
	return "", ""
}

// pythonSyntax is what to do about a mistake Python can't read past.
func pythonSyntax(kind, msg string) string {
	for _, s := range []struct {
		re  *checks.Re
		try string
	}{
		{rx(`'(.)' was never closed`), "find where that bracket should end, and close it there. The marked line is where it opens"},
		{rx(`unexpected EOF|EOF while scanning triple|unterminated triple-quoted`), "the file ended while something was still open: a bracket, or text in three quotes"},
		{rx(`unterminated (?:f-)?string literal|EOL while scanning string literal`), "a quote is missing at the end of the text. Text over several lines needs three quotes"},
		{rx(`expected ':'`), "put a : at the end of that line: if, for, while, def, class, else and try all need one"},
		{rx(`expected an indented block`), "the lines that belong to the one before it have to be moved in, by 4 spaces. For nothing yet, write pass"},
		{rx(`unexpected indent`), "that line begins further in than the one above it, with no reason: line them up"},
		{rx(`unindent does not match`), "that line begins at a place none of the lines above do: line it up with the block it belongs to"},
		{rx(`inconsistent use of tabs`), "the file mixes tabs and spaces. Your editor can turn all tabs into spaces"},
		{rx(`Perhaps you forgot a comma`), "look for a missing comma, or an operator, between two values"},
		{rx(`Maybe you meant '==' or ':=' instead of '='|cannot assign to`), "= gives a value; to compare, write =="},
		{rx(`unicodeescape`), "a Windows path has backslashes, and \\U means something else in text: put r before the quotes, or use /"},
		{rx(`f-string`), "look inside the { } of that f-string: each needs its other half, and before Python 3.12 the quotes in it have to differ from those around it"},
		{rx(`invalid character|invalid non-printable`), "that character isn't one Python knows, often a curly quote or space copied from a web page: type it again"},
		{rx(`(?:'return'|'await'|'yield') outside (?:async )?function|'(?:break|continue)' (?:outside|not properly in) loop`), "check how far that line is moved in: it isn't inside the function or loop it belongs to"},
		{rx(`(?:positional argument follows keyword|non-default argument follows default|parameter without a default follows)`), "put the ones without = first"},
		{rx(`invalid syntax`), "look at the marked place and at the end of the line above: a missing bracket, quote, comma or : often shows up one line late. If the code is right, it may need a newer Python than this one"},
	} {
		if s.re.MatchString(msg) {
			return s.try
		}
	}
	return ""
}

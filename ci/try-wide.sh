#!/usr/bin/env bash
# Tries unbotch on one public project of any kind, in CI only, to find errors it doesn't know yet.
# An app is started with unbotch up; then, in every project, the plan's install, build and test
# steps are run through unbotch one at a time. PROJECT is "owner/repo commit", MINUTES the limit.
# It always succeeds: the log is the result. Lines starting "@@" mark its parts.
set -u
repo=${PROJECT% *}
sha=${PROJECT#* }
logs=$RUNNER_TEMP/logs
dir=$RUNNER_TEMP/project
mkdir -p "$logs" "$dir" && cd "$dir" || exit 1
git init -q && git remote add origin "https://github.com/$repo" &&
	git fetch -q --depth 1 origin "$sha" && git checkout -q FETCH_HEAD || { echo "@@ fetch failed"; exit 0; }
U=$RUNNER_TEMP/unbotch
export UNBOTCH_CONFIG_DIR=$RUNNER_TEMP/config
end=$(( $(date +%s) + ${MINUTES:-12} * 60 ))
left() { echo $(( end - $(date +%s) )); }

# clean takes the colours and carriage returns out, and the y's the terminal echoes
clean() { sed -E 's/\x1b\[[0-9;?]*[A-Za-z]//g; s/\x1b\][^\x07]*\x07//g; s/\r/\n/g' "$1" | grep -av '^y*$'; }

# tty runs a command in a real terminal, answering y once a second: tty <log> <seconds> <command>
tty() {
	( while true; do echo y; sleep 1; done | timeout -k 10 "$2" script -qefc "$3" "$1" > /dev/null 2>&1 )
}

"$U" plan > "$logs/plan.txt" 2>&1
echo "@@ plan"; cat "$logs/plan.txt"
ports=$(sed -nE 's/^  port +([0-9][0-9, ]*[0-9]|[0-9]) .*/\1/p' "$logs/plan.txt" | tr ',' ' ')

if grep -qE '^  run ' "$logs/plan.txt"; then
	limit=$(( $(left) * 2 / 3 ))
	tty "$logs/up.log" "$limit" "$U up" &
	up=$!
	stop=$(( $(date +%s) + limit - 15 ))
	result="time ran out"
	while [ "$(date +%s)" -lt "$stop" ]; do
		if [ -n "$ports" ]; then
			missing=""
			for p in $ports; do nc -z -w 2 127.0.0.1 "$p" 2>/dev/null || missing="$missing $p"; done
			[ -z "$missing" ] && { result="runs"; break; }
		fi
		kill -0 $up 2>/dev/null || { result="ended"; break; }
		sleep 3
	done
	if [ "$result" = runs ]; then # a port that answers can still answer with an error
		for p in $ports; do echo "@@ http $p $(curl -s -o /dev/null -w '%{http_code}' --max-time 30 "http://127.0.0.1:$p/")"; done
		sleep 3
	fi
	pkill -INT -f "$U up"; sleep 5; pkill -KILL -f "$U up"; wait $up 2>/dev/null
	echo "@@ up $result (ports: ${ports:-none named})"
	clean "$logs/up.log" | tail -n 150
fi

# Each step of each part, in its folder
folder=.
while IFS= read -r line; do
	case $line in
	"  folder "*) folder=$(sed -E 's/^  folder +//; s/  +.*//' <<< "$line") ;;
	"  install "* | "  build "* | "  test "*)
		kind=$(awk '{print $1}' <<< "$line")
		cmd=$(sed -E 's/^  [a-z]+ +//; s/  +from .*//' <<< "$line")
		[ "$(left)" -lt 45 ] && { echo "@@ step skipped, no time: $cmd"; continue; }
		t=$(left); [ "$t" -gt 300 ] && t=300
		run=$cmd
		case $cmd in *"&&"* | *"|"* | *";"* | *">"*) run="bash -c $(printf %q "$cmd")" ;; esac
		log="$logs/step-$RANDOM.log"
		( cd "$dir/$folder" 2>/dev/null && tty "$log" "$t" "$U $run" ); code=$?
		echo "@@ step $code [$kind] ($folder) $cmd"
		[ "$code" -ne 0 ] && clean "$log" | tail -n 90
		;;
	esac
done < "$logs/plan.txt"
echo "@@ done"
exit 0

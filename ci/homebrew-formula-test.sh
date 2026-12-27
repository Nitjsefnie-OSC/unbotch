#!/usr/bin/env bash
# Checks ci/homebrew-formula.sh on a made-up release: every platform gets its own url and sha256,
# and a pre-release tag or a missing checksum is refused. Runs in CI, before any tag.
set -u
fail=0
d=$(mktemp -d); trap 'rm -rf "$d"' EXIT
for p in darwin-arm64 darwin-amd64 linux-arm64 linux-amd64 windows-amd64; do
	printf '%064d  unbotch-v1.2.3-%s.tar.gz\n' "${#p}${p//[!0-9]/}" "$p" >>"$d/SHA256SUMS"
done
out=$(bash ci/homebrew-formula.sh v1.2.3 "$d") || { echo "formula: failed on a good release"; fail=1; }
for p in darwin-arm64 darwin-amd64 linux-arm64 linux-amd64; do
	grep -q "download/v1.2.3/unbotch-v1.2.3-$p.tar.gz\"" <<<"$out" || { echo "formula: no url for $p"; fail=1; }
done
[ "$(grep -c 'sha256 "' <<<"$out")" = 4 ] || { echo "formula: want 4 sha256 lines"; fail=1; }
grep -q 'version "1.2.3"' <<<"$out" || { echo "formula: wrong version"; fail=1; }
bash ci/homebrew-formula.sh v1.2.3-beta.1 "$d" >/dev/null 2>&1 && { echo "formula: took a pre-release"; fail=1; }
grep -v linux-arm64 "$d/SHA256SUMS" >"$d/s2" && mv "$d/s2" "$d/SHA256SUMS"
bash ci/homebrew-formula.sh v1.2.3 "$d" >/dev/null 2>&1 && { echo "formula: took a missing checksum"; fail=1; }
[ $fail = 0 ] && echo "homebrew formula: ok"
exit $fail

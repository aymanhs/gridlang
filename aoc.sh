#!/usr/bin/env bash
# aoc.sh - tiny Advent of Code runner for GridLang (puzzles live in aoc/YEAR/dNN/{pN.grid,tN.txt,input.txt}).
#   aoc.sh [-y YEAR] [-p PART] [-i INPUT] [--go|--js|--both] [DAY]   run puzzles (default engine: Go)
#   aoc.sh check [-y YEAR] [-w] [DAY...]                              Go vs JS vs pN.ans (-w writes the .ans files)
#   aoc.sh new [-y YEAR] [-g] DAY                                     scaffold dNN; -g = grid/maze template with viz hook
# No DAY: every dNN with a pN.grid. No -p: every pN.grid. No -i: every t*.txt, then input.txt (empty files skipped);
# -i takes t1 / t1.txt / input. DAY is 5 or d05. YEAR defaults to the newest dir under aoc/.
# check statuses: OK / DIFF (ports disagree) / FAIL / NOANS (no .ans yet) / WRONG (differs from .ans).
set -uo pipefail
root=$(cd "$(dirname "$0")" && pwd); here=$root/aoc
usage() { sed -n '2,7p' "$0" | sed 's/^# \{0,1\}//'; exit "${1:-2}"; }
mk() { printf 'd%02d' "$((10#${1#d}))"; }
ms() { echo $(( ($(date +%s%N) - $1) / 1000000 )); }

mode=run
case "${1:-}" in check|new) mode=$1; shift ;; esac
year="" part="" inp="" grid=0 write=0 engines=(go)
args=()
while [ $# -gt 0 ]; do
  case $1 in
    -y) year=$2; shift 2 ;; -p) part=${2#p}; shift 2 ;; -i) inp=${2%.txt}; shift 2 ;;
    -g|--grid) grid=1; shift ;; -w) write=1; shift ;;
    --go) engines=(go); shift ;; --js) engines=(js); shift ;; --both) engines=(go js); shift ;;
    -h|--help) usage 0 ;; -*) usage ;; *) args+=("$1"); shift ;;
  esac
done
year=${year:-$(ls -d "$here"/[0-9]*/ | sort | tail -1 | xargs basename)}

if [ $mode = new ]; then
  [ ${#args[@]} -eq 1 ] || usage
  dir=$here/$year/$(mk "${args[0]}")
  mkdir -p "$dir"; touch "$dir/input.txt" "$dir/t1.txt"
  if [ ! -e "$dir/p1.grid" ]; then
    if [ $grid -eq 1 ]; then
      cat > "$dir/p1.grid" <<TPL
# $(mk "${args[0]}")
g = input_grid()
s = g.points("S")[0]
e = g.points("E")[0]
route = g.path(s, e, "#")
print(route.len() - 1)

# watch it: gridlang --ui p1.grid input.txt    export it: gridlang --gif out.gif p1.grid input.txt
# (headless runs skip this). g.colorMap = "height" or {"S": "red"} to recolor.
g.playPath(route, {sps: 30})
TPL
    else
      printf '# %s\n' "$(mk "${args[0]}")" > "$dir/p1.grid"
    fi
  fi
  echo "$dir"; exit 0
fi

# engines: Go binary built from go/ (cached by the go tool), JS via node
gobin=${TMPDIR:-/tmp}/gridlang-aoc
if [ $mode = check ] || [[ " ${engines[*]} " == *" go "* ]]; then (cd "$root/go" && go build -o "$gobin" .) || exit 1; fi
exec_engine() { # engine script input
  case $1 in
    go) timeout 120 "$gobin" "$2" "$3" 2>&1 ;;
    js) timeout 300 node "$root/js/gridlang-cli.js" "$2" "$3" 2>&1 ;;
  esac
}

if [ $mode = check ]; then
  days=("${args[@]}")
  [ ${#days[@]} -gt 0 ] || days=($(cd "$here/$year" && ls -d d[0-9][0-9]))
  bad=0
  for d in "${days[@]}"; do
    d=$(mk "$d"); dir=$here/$year/$d
    for p in "$dir"/p[0-9]*.grid; do
      [ -e "$p" ] || continue; pn=$(basename "$p" .grid); in=$dir/input.txt
      t=$(date +%s%N); go=$(exec_engine go "$p" "$in"); grc=$?; gms=$(ms $t)
      t=$(date +%s%N); js=$(exec_engine js "$p" "$in"); jrc=$?; jms=$(ms $t)
      ans=$dir/$pn.ans; st=OK
      if [ $grc -ne 0 ] || [ $jrc -ne 0 ]; then st=FAIL
      elif [ "$go" != "$js" ]; then st=DIFF
      elif [ $write -eq 1 ]; then printf '%s\n' "$go" > "$ans"
      elif [ ! -e "$ans" ]; then st=NOANS
      elif [ "$go" != "$(cat "$ans")" ]; then st=WRONG; fi
      [ $st = OK ] || [ $st = NOANS ] || bad=$((bad+1))
      printf '%s/%s %-3s %-6s go=%6dms js=%6dms  %s\n' "$year" "$d" "$pn" "$st" "$gms" "$jms" "$(echo "$go" | head -c 60 | tr '\n' '|')"
      [ $st = DIFF ] && printf '   js: %s\n' "$(echo "$js" | head -c 120 | tr '\n' '|')"
      [ $st = FAIL ] && printf '   go(%d): %s\n   js(%d): %s\n' $grc "$(echo "$go" | tail -2 | tr '\n' '|')" $jrc "$(echo "$js" | tail -2 | tr '\n' '|')"
    done
  done
  [ $bad -eq 0 ]; exit
fi

# run
[ ${#args[@]} -le 1 ] || usage
if [ ${#args[@]} -eq 1 ]; then days=("$here/$year/$(mk "${args[0]}")")
else days=("$here/$year"/d[0-9][0-9]); fi
total=0 fails=0 n=0 diffs=0
for dir in "${days[@]}"; do
  [ -d "$dir" ] || { echo "no such day: $dir" >&2; exit 1; }
  day=$(basename "$dir")
  if [ -n "$part" ]; then parts=("$dir/p$part.grid"); else parts=("$dir"/p[0-9]*.grid); fi
  if [ -n "$inp" ]; then files=("$dir/${inp%.txt}.txt"); else files=("$dir"/t*.txt "$dir/input.txt"); fi
  for p in "${parts[@]}"; do
    [ -e "$p" ] || continue
    pn=$(basename "$p" .grid)
    for f in "${files[@]}"; do
      [ -s "$f" ] || { [ -n "$inp" ] && echo "missing/empty: $f" >&2; continue; }
      first=""
      for e in "${engines[@]}"; do
        t0=$(date +%s%N)
        out=$(exec_engine "$e" "$p" "$f"); rc=$?
        t=$(ms $t0); total=$((total + t)); n=$((n + 1))
        [ $rc -eq 0 ] || fails=$((fails + 1))
        tag=""; [ ${#engines[@]} -gt 1 ] && tag="[$e] "
        mark=""
        if [ ${#engines[@]} -gt 1 ]; then
          if [ -z "$first" ]; then first=$out; elif [ "$out" != "$first" ]; then mark="  DIFF"; diffs=$((diffs + 1)); fi
        fi
        out=${out//$'\n'/ | }
        printf '%-4s %-3s %-10s %s%s\n     %d ms%s%s\n' "$day" "$pn" "$(basename "$f")" "$tag" "$out" "$t" "$([ $rc -eq 0 ] || echo '  FAIL')" "$mark"
      done
    done
  done
done
printf '%d runs, %d ms total%s%s\n' "$n" "$total" "$([ $fails -eq 0 ] || echo ", $fails failed")" "$([ $diffs -eq 0 ] || echo ", $diffs differ")"
[ $fails -eq 0 ] && [ $diffs -eq 0 ]

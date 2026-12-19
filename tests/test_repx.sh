#!/usr/bin/env bash
set -euo pipefail

SCRIPT="./src/repx"
TMP_DIR=$(mktemp -d)
trap 'rm -rf "$TMP_DIR"' EXIT

echo "=== Test 1: Help & Version flags ==="
"$SCRIPT" -h > /dev/null
ver=$("$SCRIPT" --version)
[[ "$ver" == repx* ]] || { echo "FAIL Test 1: got '$ver'"; exit 1; }

echo "=== Test 2: Pipe + add-first + add-end ==="
out=$(printf "hello\nworld" | "$SCRIPT" -af ">> " -ae " !")
expected=$(printf ">> hello !\n>> world !")
test "$out" = "$expected" || { echo "FAIL Test 2: got '$out'"; exit 1; }

echo "=== Test 3: Select & replace (including empty replacement) ==="
out=$(echo "foo bar baz" | "$SCRIPT" -s "bar" -r "qux" -s " baz" -r "")
test "$out" = "foo qux" || { echo "FAIL Test 3: got '$out'"; exit 1; }

echo "=== Test 4: In-place edit with backup (no trailing newline) ==="
printf "line1\nline2" > "$TMP_DIR/test.txt"
"$SCRIPT" "$TMP_DIR/test.txt" -i -b -s "line" -r "baris" -q
test -f "$TMP_DIR/test.txt.bak" || { echo "FAIL Test 4: backup not created"; exit 1; }
test "$(cat "$TMP_DIR/test.txt")" = "$(printf "baris1\nbaris2")" || { echo "FAIL Test 4: wrong content"; exit 1; }

echo "=== Test 5: Same input and output file via -o ==="
echo "abc" > "$TMP_DIR/same.txt"
"$SCRIPT" "$TMP_DIR/same.txt" -af "[" -ae "]" -o "$TMP_DIR/same.txt" -q
test "$(cat "$TMP_DIR/same.txt")" = "[abc]" || { echo "FAIL Test 5: got '$(cat "$TMP_DIR/same.txt")'"; exit 1; }

echo "=== Test 6: Dry-run does not modify file ==="
echo "original" > "$TMP_DIR/dry.txt"
out=$("$SCRIPT" "$TMP_DIR/dry.txt" -i -n -s "original" -r "changed" -q)
test "$out" = "changed" || { echo "FAIL Test 6: dry-run output got '$out'"; exit 1; }
test "$(cat "$TMP_DIR/dry.txt")" = "original" || { echo "FAIL Test 6: file was modified!"; exit 1; }

echo "=== Test 7: Trim & skip-empty ==="
out=$(printf "  hello  \n\n   world\t\n" | "$SCRIPT" --trim --skip-empty -af "[" -ae "]")
expected=$(printf "[hello]\n\n[world]")
test "$out" = "$expected" || { echo "FAIL Test 7: got '$out'"; exit 1; }

echo "=== Test 8: Case-insensitive replace (-I) ==="
out=$(echo "Hello hello HELLO" | "$SCRIPT" -I -s "hello" -r "hi" -q)
test "$out" = "hi hi hi" || { echo "FAIL Test 8: got '$out'"; exit 1; }

echo "=== Test 9: End of options (--) with leading dash filename ==="
echo "dashfile" > "$TMP_DIR/-weird.txt"
out=$("$SCRIPT" -af "> " -q -- "$TMP_DIR/-weird.txt")
test "$out" = "> dashfile" || { echo "FAIL Test 9: got '$out'"; exit 1; }

echo "=== Test 10: Multi-file in-place edit ==="
echo "old a" > "$TMP_DIR/m1.txt"
echo "old b" > "$TMP_DIR/m2.txt"
"$SCRIPT" "$TMP_DIR/m1.txt" "$TMP_DIR/m2.txt" -i -s "old" -r "new" -q
test "$(cat "$TMP_DIR/m1.txt")" = "new a" || { echo "FAIL Test 10 m1"; exit 1; }
test "$(cat "$TMP_DIR/m2.txt")" = "new b" || { echo "FAIL Test 10 m2"; exit 1; }

echo "=== Test 11: Template (-t) with {line} and {n} ==="
out=$(printf "alpha\nbeta\n" | "$SCRIPT" -t "{n}: https://{line}" -q)
expected=$(printf "1: https://alpha\n2: https://beta")
test "$out" = "$expected" || { echo "FAIL Test 11: got '$out'"; exit 1; }

echo "=== Test 12: Deduplication (--dedup) preserving order ==="
out=$(printf "b\na\nb\nc\na\n" | "$SCRIPT" --dedup -q)
expected=$(printf "b\na\nc")
test "$out" = "$expected" || { echo "FAIL Test 12: got '$out'"; exit 1; }

echo "=== Test 13: Uppercase & lowercase ==="
out=$(echo "Hello World" | "$SCRIPT" --upper -q)
test "$out" = "HELLO WORLD" || { echo "FAIL Test 13a: got '$out'"; exit 1; }
out=$(echo "Hello World" | "$SCRIPT" --lower -q)
test "$out" = "hello world" || { echo "FAIL Test 13b: got '$out'"; exit 1; }

echo "=== Test 14: Keep & drop filters ==="
out=$(printf "api.example.com\ndev.example.com\nadmin.test.com\n" | "$SCRIPT" --keep "example.com" --drop "dev." -q)
test "$out" = "api.example.com" || { echo "FAIL Test 14: got '$out'"; exit 1; }


echo "All tests passed!"

#!/usr/bin/env bash
set -euo pipefail

if [ -z "${GITEE_TOKEN:-}" ]; then
  printf "Gitee token: "
  IFS= read -r -s GITEE_TOKEN
  echo
fi
[ -n "$GITEE_TOKEN" ] || { echo "GITEE_TOKEN required" >&2; exit 1; }

GITEE_OWNER="${GITEE_OWNER:-rdor}"
GITEE_REPO="${GITEE_REPO:-ndor}"
TARGET="${GITEE_TARGET:-master}"
VERSION="$(python3 -c 'import json; print(json.load(open("mygo.json"))["version"])')"
TAG="v${VERSION}"
API="https://gitee.com/api/v5/repos/${GITEE_OWNER}/${GITEE_REPO}"

echo "==> build release assets (mac arm64 / win amd64)"
go tool mygo build -platform darwin/arm64,windows/amd64

FILES=()
for f in build/darwin-arm64/*.dmg build/windows-amd64/*-setup-*.exe; do
  [ -f "$f" ] && FILES+=("$f")
done
[ "${#FILES[@]}" -gt 0 ] || { echo "no release assets found" >&2; exit 1; }

SUMS="build/SHA256SUMS.txt"
: > "$SUMS"
for f in "${FILES[@]}"; do
  (cd "$(dirname "$f")" && shasum -a 256 "$(basename "$f")") >> "$SUMS"
done

echo "==> assets"
ls -lh "${FILES[@]}" "$SUMS"

printf "Upload these files to Gitee release %s? [y/N] " "$TAG"
read -r ans
case "$ans" in
  y|Y|yes|YES) ;;
  *) echo "aborted"; exit 1 ;;
esac

echo "==> ensure gitee release $TAG"
release_json="$(curl -sS "$API/releases/tags/$TAG?access_token=$GITEE_TOKEN")"
rid="$(printf '%s' "$release_json" | python3 -c 'import json,sys
d=json.load(sys.stdin)
print(d.get("id","") if isinstance(d,dict) else "")')"
if [ -z "$rid" ]; then
  release_json="$(curl -fsS -X POST "$API/releases" \
    -F "access_token=$GITEE_TOKEN" \
    -F "tag_name=$TAG" \
    -F "name=$TAG" \
    -F "body=Ndor $TAG" \
    -F "target_commitish=$TARGET")"
  rid="$(printf '%s' "$release_json" | python3 -c 'import json,sys
d=json.load(sys.stdin)
if not isinstance(d,dict) or not d.get("id"): raise SystemExit("failed to create release: "+str(d))
print(d["id"])')"
fi
echo "release id: $rid"

upload() {
  local file="$1" name ids id
  name="$(basename "$file")"
  echo "==> upload $name"
  ids="$(curl -sS "$API/releases/$rid/attach_files?access_token=$GITEE_TOKEN&per_page=100" | python3 -c 'import json,sys
name=sys.argv[1]
d=json.load(sys.stdin)
items=d if isinstance(d,list) else []
for f in items:
    if isinstance(f,dict) and f.get("name")==name:
        print(f["id"])' "$name")"
  if [ -n "$ids" ]; then
    while IFS= read -r id; do
      [ -n "$id" ] || continue
      curl -fsS -X DELETE "$API/releases/$rid/attach_files/$id?access_token=$GITEE_TOKEN" >/dev/null
      echo "deleted old $name ($id)"
    done <<< "$ids"
  fi
  curl -fsS -X POST "$API/releases/$rid/attach_files" \
    -F "access_token=$GITEE_TOKEN" \
    -F "file=@$file" >/dev/null
}

for f in "${FILES[@]}"; do
  upload "$f"
done
upload "$SUMS"

echo "==> done: https://gitee.com/${GITEE_OWNER}/${GITEE_REPO}/releases/tag/$TAG"

#!/bin/sh
# Stop: コードに変更があれば verify-fast を通すまで作業を終えない
input=$(cat)
# 一度差し戻した後は止め続けない(無限ループ防止)
printf '%s' "$input" | python3 -c 'import json,sys; sys.exit(0 if json.load(sys.stdin).get("stop_hook_active") else 1)' && exit 0
cd "${CLAUDE_PROJECT_DIR:-.}" || exit 0
git status --porcelain -- '*.go' '*.ts' '*.tsx' 'go.mod' 'webapp/package.json' | grep -q . || exit 0
log=$(make verify-fast 2>&1) && exit 0
{ echo "make verify-fast が失敗しました。直してから終了してください。"; printf '%s\n' "$log" | tail -40; } >&2
exit 2

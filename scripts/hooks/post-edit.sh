#!/bin/sh
# PostToolUse: 編集した Go ファイルを整形する
file=$(python3 -c 'import json,sys; print(json.load(sys.stdin).get("tool_input",{}).get("file_path",""))')
case "$file" in
  *.pb.go) echo "生成ファイルは直接編集せず、proto/greeter.proto を直して make proto を実行してください" >&2; exit 2 ;;
  *.go) gofmt -w "$file" || exit 2 ;;
esac
exit 0

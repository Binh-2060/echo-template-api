#!/usr/bin/env bash
#
# Creates internal/<feature> with the same files as internal/example. Each file has
# only its package line.
#
#   scripts/new_feature.sh order        -> internal/order
#   scripts/new_feature.sh order_item   -> internal/orderitem

set -euo pipefail

name=${1:-}
pattern='^[a-z][a-z0-9]*(_[a-z0-9]+)*$'
if [ $# -ne 1 ] || ! [[ $name =~ $pattern ]]; then
	echo "usage: scripts/new_feature.sh <name>   (snake_case, such as order_item)" >&2
	exit 2
fi

cd "$(dirname "${BASH_SOURCE[0]}")/.."

pkg=${name//_/}
dir=internal/$pkg

if [ -e "$dir" ]; then
	echo "error: $dir already exists" >&2
	exit 1
fi

mkdir "$dir"

for file in "$pkg" dto input handler service repository routes; do
	echo "package $pkg" >"$dir/$file.go"
done

for file in handler service repository; do
	echo "package ${pkg}_test" >"$dir/${file}_test.go"
done

echo "Created $dir"

#!/bin/sh
# Prints the version that comes after the highest one tagged in this repository:
#
#	v0.0.1-alpha.2   v0.0.1-alpha.3
#	v0.0.1           v0.0.2
#
# Tags that are not whole versions, such as v2 or draft, do not count.
set -e
# The setting puts v0.0.1-alpha.2 before v0.0.1, as Go and Semantic Versioning do.
last=$(git -c versionsort.suffix=- tag --list --sort=version:refname |
	grep -E '^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$' | tail -n 1)
case "$last" in
"") echo v0.0.1-alpha.1 ;;
*-*)
	number=${last##*[!0-9]}
	case "$last" in
	*."$number") [ -n "$number" ] && echo "${last%"$number"}$((number + 1))" || echo "${last}1" ;;
	*) echo "$last.1" ;; # such as v1.0.0-rc
	esac
	;;
*) echo "${last%.*}.$((${last##*.} + 1))" ;;
esac

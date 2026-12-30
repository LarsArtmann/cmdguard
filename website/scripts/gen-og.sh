#!/usr/bin/env bash
# Usage: bash website/scripts/gen-og.sh  (needs ImageMagick 7 `magick`; writes website/public/og/<route-slug>.png)
# Each card shows the page title and description from its docs frontmatter (website/src/content/docs/**);
# the landing card takes both from website/src/data/config.ts and is only rewritten with OG_REGENERATE_HOME=1.
# Output is idempotent: ImageMagick's date:create/date:modify/date:timestamp tEXt and tIME chunks are excluded,
# so a re-run rewrites byte-identical files. Run it after adding or renaming a page or changing a title, then
# `pnpm build`; scripts/check-website-links.py fails on any built page whose card is missing or not 1200x630.

set -euo pipefail

readonly WIDTH=1200 HEIGHT=630 MARGIN=84
readonly MAX_TEXT_WIDTH=$((WIDTH - 2 * MARGIN))
readonly TITLE_FONT='Noto-Sans-Bold' TITLE_SIZE=68 TITLE_MIN_SIZE=44
readonly TEXT_FONT='Noto-Sans' TEXT_SIZE=30 TEXT_MAX_LINES=2 TEXT_LINE_HEIGHT=46
readonly WORDMARK_FONT='Noto-Sans-SemiBold' MARK_FONT='Noto-Sans-Mono-Bold'
readonly BG='#0c0a09' ACCENT='#7c83f0' TEXT='#e7e5e4' MUTED='#a8a29e' HAIRLINE='#292524'
readonly ELLIPSIS='…'

readonly website_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
readonly docs_dir="$website_dir/src/content/docs"
readonly site_config="$website_dir/src/data/config.ts"
readonly out_dir="${OG_OUT_DIR:-$website_dir/public/og}"

LINES=()
TITLE_TEXT='' TITLE_SIZE_USED=$TITLE_SIZE

fail() {
	printf 'gen-og: %s\n' "$*" >&2
	exit 1
}

# Prints the value with surrounding whitespace and matching quotes removed.
unquote() {
	local value="$1"
	value="${value#"${value%%[![:space:]]*}"}"
	value="${value%"${value##*[![:space:]]}"}"
	case "$value" in
	\"*\") value="${value#\"}"; value="${value%\"}"; value="${value//\\\"/\"}" ;;
	\'*\') value="${value#\'}"; value="${value%\'}"; value="${value//\'\'/\'}" ;;
	esac
	printf '%s' "$value"
}

# Prints the frontmatter value of a key (single-line scalars only) or fails naming the file.
frontmatter_value() {
	local value
	value="$(awk -v key="$2" '
		NR == 1 { next }
		$0 == "---" { exit }
		!found && index($0, key ":") == 1 { found = 1; print substr($0, length(key) + 2) }
	' "$1")"
	value="$(unquote "$value")"
	case "$value" in
	'') fail "$1: frontmatter has no single-line $2" ;;
	'|'* | '>'*) fail "$1: multi-line $2 is not supported" ;;
	'@'*) fail "$1: $2 starting with @ is not supported" ;;
	esac
	printf '%s' "$value"
}

# Prints a string property of siteConfig; a formatter may wrap the value onto the next line,
# so an empty remainder falls through to the next non-blank line.
config_value() {
	local value
	value="$(awk -v key="$1" '
		function ltrim() { sub(/^[[:space:]]+/, "") }
		!found {
			ltrim()
			if (index($0, key ":") != 1) next
			found = 1
			rest = substr($0, length(key) + 2)
			if (rest !~ /[^[:space:]]/) { getline; ltrim(); rest = $0 }
			sub(/[[:space:]]*,[[:space:]]*$/, "", rest)
			print rest
			exit
		}
	' "$site_config")"
	value="$(unquote "$value")"
	[[ -n "$value" ]] || fail "$site_config: siteConfig has no string property $1"
	printf '%s' "$value"
}

# Advance width in pixels of text drawn with the given font and point size.
text_width() {
	magick -background none -font "$1" -pointsize "$2" "label:$3" -format '%w' info:
}

# Prints the longest prefix of text plus an ellipsis that fits max_width (cut mid-word).
truncate_to_width() {
	local candidate
	for ((length = 1; length <= ${#4}; length++)); do
		candidate="${4:0:length}${ELLIPSIS}"
		if (($(text_width "$1" "$2" "$candidate") > $3)); then
			((length > 1)) || fail "cannot fit '${4:0:1}' into ${3}px"
			printf '%s' "${4:0:length - 1}${ELLIPSIS}"
			return
		fi
	done
	printf '%s' "$candidate"
}

# Greedy word wrap into LINES[] of at most $3 px, at most $4 lines long; text beyond that is
# cut at a word boundary and marked with an ellipsis, so nothing ever leaves the text column.
wrap_text() {
	local -a words=()
	read -r -a words <<<"$5"
	local word line=''
	for word in "${words[@]}"; do
		if [[ -n "$line" && $(text_width "$1" "$2" "$line $word") -gt $3 ]]; then
			LINES+=("$line")
			line="$word"
		else
			line="${line:+$line }$word"
		fi
	done
	LINES+=("$line")
	if ((${#LINES[@]} > $4)); then
		LINES=("${LINES[@]:0:$4}")
		line="${LINES[$4 - 1]}"
		while [[ "$line" == *" " && $(text_width "$1" "$2" "$line$ELLIPSIS") -gt $3 ]]; do
			line="${line% *}"
		done
		LINES[$4 - 1]="$line$ELLIPSIS"
	fi
	local index
	for index in "${!LINES[@]}"; do
		if (($(text_width "$1" "$2" "${LINES[index]}") > $3)); then
			LINES[index]="$(truncate_to_width "$1" "$2" "$3" "${LINES[index]}")"
		fi
	done
}

# Shrinks the title font until the title fits one line; sets TITLE_TEXT and TITLE_SIZE_USED.
fit_title() {
	local size
	for ((size = TITLE_SIZE; size >= TITLE_MIN_SIZE; size -= 4)); do
		if (($(text_width "$TITLE_FONT" "$size" "$1") <= MAX_TEXT_WIDTH)); then
			TITLE_TEXT="$1" TITLE_SIZE_USED="$size"
			return
		fi
	done
	TITLE_TEXT="$(truncate_to_width "$TITLE_FONT" "$TITLE_MIN_SIZE" "$MAX_TEXT_WIDTH" "$1")"
	TITLE_SIZE_USED="$TITLE_MIN_SIZE"
}

# Writes the 1200x630 card for one route: dark site background, wordmark on top, title, summary.
render_card() {
	fit_title "$2"
	wrap_text "$TEXT_FONT" "$TEXT_SIZE" "$MAX_TEXT_WIDTH" "$TEXT_MAX_LINES" "$3"
	local -a draw=(
		-size "${WIDTH}x${HEIGHT}" "xc:$BG"
		\( -size 1400x1400 "radial-gradient:rgba(124,131,240,0.35)-rgba(124,131,240,0)" \)
		-gravity Northwest -geometry +520-720 -composite
		-fill "$HAIRLINE" -draw "rectangle $MARGIN,150 $((WIDTH - MARGIN)),151"
		\( -size 44x44 xc:none -fill "$ACCENT" -draw 'roundrectangle 0,0 43,43 10,10'
		-gravity Center -font "$MARK_FONT" -pointsize 20 -fill white -annotate +0+1 'CG' \)
		-gravity Northwest -geometry +84,58 -composite
		-font "$WORDMARK_FONT" -pointsize 34 -fill "$TEXT" -annotate +146+67 'cmdguard'
		-font "$TITLE_FONT" -pointsize "$TITLE_SIZE_USED" -fill "$TEXT" -annotate "+$MARGIN+250" "$TITLE_TEXT"
	)
	local index
	for index in "${!LINES[@]}"; do
		draw+=(
			-font "$TEXT_FONT" -pointsize "$TEXT_SIZE" -fill "$MUTED"
			-annotate "+$MARGIN+$((340 + index * TEXT_LINE_HEIGHT))" "${LINES[index]}"
		)
	done
	draw+=(-depth 8 -alpha off -define png:exclude-chunks=date,time "png:$1")
	mkdir -p "$(dirname "$1")"
	magick "${draw[@]}"
}

for tool in magick; do
	command -v "$tool" >/dev/null || fail "$tool is not installed"
done
font_list="$(magick -list font)"
for font in "$TITLE_FONT" "$TEXT_FONT" "$WORDMARK_FONT" "$MARK_FONT"; do
	grep -qx "[[:space:]]*Font: $font" <<<"$font_list" || fail "font $font is not installed"
done
[[ -d "$docs_dir" ]] || fail "$docs_dir does not exist"

written=()
shopt -s globstar nullglob
for file in "$docs_dir"/**/*.mdx; do
	slug="${file#"$docs_dir"/}"
	slug="${slug%.mdx}"
	render_card "$out_dir/$slug.png" \
		"$(frontmatter_value "$file" title)" "$(frontmatter_value "$file" description)"
	written+=("$slug.png")
done

if [[ -e "$out_dir/home.png" && "${OG_REGENERATE_HOME:-0}" != 1 ]]; then
	home_state='kept'
else
	render_card "$out_dir/home.png" "$(config_value title)" "$(config_value description)"
	home_state='written'
fi

stale=()
for file in "$out_dir"/**/*.png; do
	slug="${file#"$out_dir"/}"
	[[ " ${written[*]} " == *" $slug "* || "$slug" == home.png ]] || stale+=("$slug")
done

printf 'gen-og: wrote %d cards to %s (home.png %s)' "${#written[@]}" "$out_dir" "$home_state"
if ((${#stale[@]})); then
	printf '; not produced by this run, kept: %s' "${stale[*]}"
fi
printf '\n'

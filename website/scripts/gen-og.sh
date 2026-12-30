#!/usr/bin/env bash
# Open Graph images: writes one 1200x630 PNG per website route into website/public/og/,
# named after the page URL (getting-started/quick-start.png, changelog.png, ...), with the
# title and summary taken from each docs page's frontmatter (website/src/content/docs/**).
# Run `bash website/scripts/gen-og.sh` after adding a docs page or changing its title or
# description; re-runs are byte-identical. OG_HOME=1 also replaces the hand-made og/home.png.

set -euo pipefail

WEBSITE=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
DOCS_DIR="$WEBSITE/src/content/docs"
SITE_CONFIG="$WEBSITE/src/data/config.ts"
OUT_DIR="$WEBSITE/public/og"

# Fonts installed on this machine (closest to the site's Space Grotesk / JetBrains Mono).
# Override with OG_FONT_TITLE / OG_FONT_BODY / OG_FONT_MONO when generating elsewhere.
FONT_TITLE=${OG_FONT_TITLE:-Red-Hat-Display-Bold}
FONT_BODY=${OG_FONT_BODY:-Red-Hat-Text-Regular}
FONT_MONO=${OG_FONT_MONO:-DejaVu-Sans-Mono-Bold}

W=1200
H=630
MARGIN=84
MAXW=$((W - 2 * MARGIN))
BG="#0c0a09"     # --color-bg-primary
ACCENT="#7c83f0" # --color-accent
TEXT="#e7e5e4"   # --color-text-primary
MUTED="#a8a29e"  # --color-text-secondary
TITLE_SIZE=76
TITLE_MIN=48
TITLE_Y=292
SUMMARY_SIZE=32
SUMMARY_LEADING=10
SUMMARY_LINES=3
SUMMARY_GAP=50
title_size=$TITLE_SIZE
summary_max_h=0

die() {
	printf 'gen-og: %s\n' "$*" >&2
	exit 1
}

# ImageMagick reads `%` as an escape and a leading `@` as a file name.
im_text() {
	local text=$1
	[[ $text != @* ]] || die "unsupported leading '@' in: $text"
	printf '%s' "$text" | sed 's/%/%%/g'
}

text_width() {
	magick -font "$1" -pointsize "$2" label:"$(im_text "$3")" -format '%w' info:
}

caption_height() {
	magick -background none -font "$1" -pointsize "$2" -interline-spacing "$SUMMARY_LEADING" \
		-size "$3x" caption:"$(im_text "$4")" -format '%h' info:
}

title_fits() {
	(("$(text_width "$FONT_TITLE" "$title_size" "$1")" <= MAXW))
}

summary_fits() {
	(("$(caption_height "$FONT_BODY" "$SUMMARY_SIZE" "$MAXW" "$1")" <= summary_max_h))
}

with_ellipsis() {
	local joined="$*"
	printf '%s…' "${joined%%[,.:;-]}"
}

# truncate_to_fit MEASURE TEXT: TEXT when MEASURE accepts it, else the longest word prefix
# (plus an ellipsis) that MEASURE accepts, found by binary search over the word count.
truncate_to_fit() {
	local measure=$1 text=$2 lo=1 mid hi candidate
	local words=()
	if "$measure" "$text"; then
		printf '%s' "$text"
		return
	fi
	read -r -a words <<<"$text"
	hi=$((${#words[@]} - 1))
	((hi >= 1)) || die "a single word does not fit: $text"
	while ((lo < hi)); do
		mid=$(((lo + hi + 1) / 2))
		candidate=$(with_ellipsis "${words[@]:0:mid}")
		if "$measure" "$candidate"; then lo=$mid; else hi=$((mid - 1)); fi
	done
	with_ellipsis "${words[@]:0:lo}"
}

render() { # slug title summary
	local slug=$1 title=$2 summary=$3 summary_y
	while ((title_size > TITLE_MIN)) && ! title_fits "$title"; do
		title_size=$((title_size - 4))
	done
	if ! title_fits "$title"; then
		title=$(truncate_to_fit title_fits "$title")
	fi
	summary_max_h=$((SUMMARY_LINES * $(caption_height "$FONT_BODY" "$SUMMARY_SIZE" "$MAXW" "Ag") + 2))
	if ! summary_fits "$summary"; then
		summary=$(truncate_to_fit summary_fits "$summary")
	fi
	summary_y=$((TITLE_Y + title_size + SUMMARY_GAP))
	title_size=$TITLE_SIZE

	mkdir -p "$OUT_DIR/$(dirname "$slug")"
	# png:exclude-chunks drops the tIME and date:* chunks ImageMagick embeds by default;
	# that is what makes re-runs byte-identical.
	magick -size "${W}x${H}" xc:"$BG" \
		\( -size 1800x1800 radial-gradient:"rgba(124,131,240,0.22)-rgba(124,131,240,0" \) \
		-gravity Center -geometry +260-420 -compose Over -composite \
		-fill "$ACCENT" -draw "roundrectangle $MARGIN,64 $((MARGIN + 44)),108 10,10" \
		\( -size 44x44 xc:none -font "$FONT_MONO" -pointsize 22 -fill white -gravity Center \
		-annotate +0+0 "CG" \) -gravity NorthWest -geometry +"$MARGIN"+64 -composite \
		-font "$FONT_TITLE" -pointsize 34 -fill "$TEXT" -gravity NorthWest \
		-annotate +$((MARGIN + 62))+66 "cmdguard" \
		-fill "$ACCENT" -draw "rectangle $MARGIN,262 $((MARGIN + 64)),267" \
		-font "$FONT_TITLE" -pointsize "$title_size" -fill "$TEXT" -gravity NorthWest \
		-annotate +"$MARGIN"+"$TITLE_Y" "$title" \
		\( -background none -font "$FONT_BODY" -pointsize "$SUMMARY_SIZE" -fill "$MUTED" \
		-interline-spacing "$SUMMARY_LEADING" -size "${MAXW}x" caption:"$(im_text "$summary")" \) \
		-gravity NorthWest -geometry +"$MARGIN"+"$summary_y" -compose Over -composite \
		-depth 8 -define png:exclude-chunks=date,time -define png:compression-level=9 \
		"$OUT_DIR/$slug.png"
	printf 'wrote website/public/og/%s.png\n' "$slug"
}

# frontmatter_value FILE KEY: the single-line frontmatter value KEY of a Markdown file.
frontmatter_value() {
	local value
	value=$(awk -v key="$2" '
		NR == 1 { if ($0 != "---") exit 1; in_frontmatter = 1; next }
		in_frontmatter && $0 == "---" { exit 1 }
		in_frontmatter && index($0, key ":") == 1 { sub("^" key ":[ ]*", ""); print; exit }
	' "$1") || die "$1: no '$2' in its frontmatter"
	case $value in
	'' | '|'*) die "$1: '$2' must be a single line" ;;
	esac
	if [[ $value == \"*\" || $value == \'*\' ]]; then
		value=${value:1:${#value}-2}
	fi
	[[ -n $value ]] || die "$1: empty '$2'"
	printf '%s\n' "$value"
}

# config_value KEY: the string value of KEY in the site config, the landing page's source.
config_value() {
	local value
	value=$(awk -v key="$1" '
		match($0, "^[ \t]*" key ":[ \t]*") {
			line = $0
			sub("^[ \t]*" key ":[ \t]*", "", line)
			if (line == "") getline line
			gsub(/^[ \t]+|[ \t,]+$/, "", line)
			print line
			exit
		}' "$SITE_CONFIG") || die "$SITE_CONFIG: cannot read '$1'"
	case $value in
	\"*\" | \'*\') value=${value:1:${#value}-2} ;;
	esac
	[[ -n $value ]] || die "$SITE_CONFIG: empty '$1'"
	printf '%s\n' "$value"
}

command -v magick >/dev/null 2>&1 || die "ImageMagick 7 (magick) is not installed"
font_list=$(magick -list font)
for font in "$FONT_TITLE" "$FONT_BODY" "$FONT_MONO"; do
	grep -qx "  Font: $font" <<<"$font_list" ||
		die "font '$font' is not installed (install it or set OG_FONT_TITLE / OG_FONT_BODY / OG_FONT_MONO)"
done

shopt -s globstar nullglob
files=("$DOCS_DIR"/**/*.md "$DOCS_DIR"/**/*.mdx)
((${#files[@]})) || die "no docs pages under $DOCS_DIR"
mapfile -t files < <(printf '%s\n' "${files[@]}" | LC_ALL=C sort)
generated=()
for file in "${files[@]}"; do
	slug=${file#"$DOCS_DIR"/}
	slug=${slug%.*}
	render "$slug" "$(frontmatter_value "$file" title)" "$(frontmatter_value "$file" description)"
	generated+=("$slug.png")
done

if [[ ! -f $OUT_DIR/home.png || ${OG_HOME:-0} == 1 ]]; then
	render home "$(config_value title)" "$(config_value description)"
else
	printf 'kept website/public/og/home.png (hand-made screenshot; OG_HOME=1 regenerates it)\n'
fi
generated+=(home.png)

existing=("$OUT_DIR"/**/*.png)
for png in "${existing[@]}"; do
	relative=${png#"$OUT_DIR"/}
	if [[ " ${generated[*]} " != *" $relative "* ]]; then
		printf 'stale (not removed): website/public/og/%s\n' "$relative" >&2
	fi
done
printf 'gen-og: %s docs pages rendered into website/public/og\n' "$((${#generated[@]} - 1))"

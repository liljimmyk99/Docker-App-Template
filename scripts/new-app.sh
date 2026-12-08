#!/usr/bin/env bash
# Turn a fresh copy of this template into a new app: replace every
# placeholder name, rename the files that carry it, and start a clean git
# history. Run it once, from the copy's root:
#
#   scripts/new-app.sh "Plate Pusher"                    slug plate-pusher, Go module under liljimmyk99
#   scripts/new-app.sh "Plate Pusher" --owner someone    a different GitHub owner for the Go module path
#
# Placeholders it replaces (and greps for afterwards):
#   Template App    display name       →  "Plate Pusher"
#   template-app    slug               →  plate-pusher  (Compose project, /srv folder, package names, deploy file)
#   liljimmyk99     GitHub owner        →  --owner, if given
#
# Afterwards, `grep -rn "TODO(new-app)" .` lists what still needs a decision.
set -euo pipefail
source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib.sh"

[ $# -ge 1 ] || die "usage: scripts/new-app.sh \"Display Name\" [--owner github-user]"
NAME="$1"; shift
OWNER=""
while [ $# -gt 0 ]; do
  case "$1" in
    --owner) OWNER="${2:?--owner needs a value}"; shift 2 ;;
    *) die "unknown option $1" ;;
  esac
done

# "Plate Pusher" → "plate-pusher": lowercase, anything else becomes a hyphen.
SLUG="$(printf '%s' "$NAME" | tr '[:upper:]' '[:lower:]' | sed -E 's/[^a-z0-9]+/-/g; s/^-+|-+$//g')"
[ -n "$SLUG" ] || die "couldn't make a slug from \"$NAME\""
[ "$SLUG" != template-app ] || die "pick a name other than the template's own"

cd "$ROOT"
say "Renaming Template App → $NAME (slug $SLUG)"

# Every text file that mentions a placeholder, minus dependencies, build
# output and this script. (A plain string rather than an array or process
# substitution, so it works on macOS's bash 3.2.)
FILES="$(grep -rIl --exclude-dir={.git,node_modules,dist,.local,test-results,playwright-report} \
  --exclude=new-app.sh -e 'template-app' -e 'Template App' -e 'liljimmyk99' . || true)"

while IFS= read -r f; do
  [ -n "$f" ] || continue
  # Perl for an in-place edit that behaves the same on macOS and Linux. Values
  # go in through the environment, so quotes or slashes in the name are safe.
  NEW_NAME="$NAME" NEW_SLUG="$SLUG" perl -pi -e 's/Template App/$ENV{NEW_NAME}/g; s/template-app/$ENV{NEW_SLUG}/g' "$f"
  if [ -n "$OWNER" ]; then NEW_OWNER="$OWNER" perl -pi -e 's/liljimmyk99/$ENV{NEW_OWNER}/g' "$f"; fi
done <<<"$FILES"

# Files named after the placeholder.
if [ -f deploy/template-app.caddy ]; then mv deploy/template-app.caddy "deploy/$SLUG.caddy"; fi

# Lockfiles carry the package names; refresh them so `npm ci` stays happy.
for dir in web e2e; do
  if [ -f "$dir/package-lock.json" ] && command -v npm >/dev/null 2>&1; then
    (cd "$dir" && npm install --package-lock-only --silent)
  fi
done

# A new app starts its own history (the template's commits aren't its story).
if [ -d .git ] && [ "${KEEP_GIT:-0}" != 1 ]; then
  warn "removing the template's .git (set KEEP_GIT=1 to keep it)"
  rm -rf .git
fi
if [ ! -d .git ]; then git init -q -b master && say "Started a new git repository on master"; fi

left="$(grep -rIl --exclude-dir={.git,node_modules,dist,.local} --exclude=new-app.sh -e 'template-app' -e 'Template App' . || true)"
[ -z "$left" ] || warn "placeholders still in: $left"

say "Done. Next:"
echo "  1. Fill in AGENTS.md §1 (purpose), §5 (domain), §6 (use cases), §7 (scope), §9 (milestones)"
echo "  2. grep -rn \"TODO(new-app)\" .   to see what else needs a decision"
echo "  3. make generate && make check   then commit"

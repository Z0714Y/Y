#!/usr/bin/env bash
set -Eeuo pipefail

usage() {
  echo "Usage:"
  echo "  repo-maint.sh commit MESSAGE [DIRECTORY]"
  echo "  repo-maint.sh snapshot --repo OWNER/REPO --branch BRANCH [--dir PATH] [--force]"
  echo "  repo-maint.sh releases --repo OWNER/REPO --project rules|geoip"
  exit 2
}

fail() {
  echo "::error::$*" >&2
  exit 1
}

commit_files() {
  local message="$1" repo_dir="${2:-.}" file
  local -a files=()

  mapfile -d '' -t files < <(
    git -C "$repo_dir" diff --cached --no-renames --name-only -z | LC_ALL=C sort -z
  )

  for file in "${files[@]}"; do
    git -C "$repo_dir" commit -m "$message: $file" -- "$file"
  done
}

snapshot() {
  local repo="$1" branch="$2" dir="$3" force="$4"
  local temp="" base commit remote auth actual merge_base item parent file valid snapshot_branch
  local -a changed=()

  : "${GH_TOKEN:?GH_TOKEN is required}"
  auth="AUTHORIZATION: basic $(printf 'x-access-token:%s' "$GH_TOKEN" | base64 -w0)"

  if [[ -z "$dir" ]]; then
    temp="$(mktemp -d)"
    dir="$temp/repo"
    git -c http.extraheader="$auth" clone --no-checkout "https://github.com/$repo.git" "$dir"
    git -C "$dir" -c http.extraheader="$auth" fetch origin "refs/heads/$branch"
    git -C "$dir" checkout -B "$branch" FETCH_HEAD
    remote="$(git -C "$dir" rev-parse HEAD)"
  else
    [[ -d "$dir/.git" ]] || fail "Not a Git working tree: $dir"
    git -C "$dir" -c http.extraheader="$auth" fetch origin "refs/heads/$branch"
    remote="$(git -C "$dir" rev-parse FETCH_HEAD)"
    base="$(git -C "$dir" rev-parse HEAD)"
    merge_base="$(git -C "$dir" merge-base "$base" "$remote")"
    [[ "$merge_base" == "$remote" ]] || fail "$repo/$branch changed since checkout; refusing to overwrite it."
  fi

  base="$remote"
  git -C "$dir" config user.name "github-actions[bot]"
  git -C "$dir" config user.email "41898282+github-actions[bot]@users.noreply.github.com"
  git -C "$dir" add -A

  valid=true
  declare -A seen=()
  while IFS= read -r item; do
    parent="$(git -C "$dir" rev-list --parents -n 1 "$item" | awk '{print $2}')"
    if [[ -n "$parent" ]]; then
      mapfile -d '' -t changed < <(git -C "$dir" diff-tree --no-commit-id --no-renames --name-only -r -z "$parent" "$item")
    else
      mapfile -d '' -t changed < <(git -C "$dir" diff-tree --root --no-commit-id --no-renames --name-only -r -z "$item")
    fi
    if [[ "${#changed[@]}" -ne 1 ]]; then
      valid=false
      break
    fi
    file="${changed[0]}"
    if [[ -n "${seen[$file]+x}" ]]; then
      valid=false
      break
    fi
    seen["$file"]=1
  done < <(git -C "$dir" rev-list --reverse "$base")

  if git -C "$dir" diff --cached "$base" --quiet && [[ "$valid" == true && "$force" != true ]]; then
    echo "No changes in $repo/$branch; per-file snapshot is already valid."
    [[ -z "$temp" ]] || rm -rf "$temp"
    return 0
  fi

  snapshot_branch="snapshot-$$"
  git -C "$dir" checkout --orphan "$snapshot_branch"
  git -C "$dir" rm -r --cached --ignore-unmatch . >/dev/null
  git -C "$dir" add -A
  commit_files "Snapshot" "$dir"

  if git -C "$dir" diff --cached --quiet && [[ "$(git -C "$dir" rev-parse HEAD 2>/dev/null || true)" == "" ]]; then
    git -C "$dir" commit --allow-empty -m "Snapshot: empty repository"
  fi

  commit="$(git -C "$dir" rev-parse HEAD)"
  git -C "$dir" -c http.extraheader="$auth" push \
    --force-with-lease="refs/heads/$branch:$base" origin "$commit:refs/heads/$branch"

  actual="$(git -C "$dir" -c http.extraheader="$auth" ls-remote origin "refs/heads/$branch" | awk 'NR == 1 {print $1}')"
  [[ "$actual" == "$commit" ]] || fail "Snapshot verification failed for $repo/$branch."

  if [[ -z "$temp" ]]; then
    git -C "$dir" checkout -B "$branch" "$commit"
  fi
  echo "Per-file snapshot verified: $repo/$branch $commit"
  [[ -z "$temp" ]] || rm -rf "$temp"
}

release_filter() {
  case "$1" in
    rules)
      jq '[.[] | select(
        .draft == false and .prerelease == false and
        (.tag_name | test("^Rules-[0-9]{4}\\.[0-9]{2}\\.[0-9]{2}-[0-9]{2}\\.[0-9]{2}\\.[0-9]{2}-[0-9]+$")) and
        ([.assets[]?.name] as $a |
          ($a | length) == 4 and
          ($a | unique | length) == ($a | length) and
          ($a | index("Direct.txt") != null) and
          ($a | index("Proxy.txt") != null) and
          all($a[]; . == "Direct.txt" or . == "Proxy.txt" or . == "Direct-loon.txt" or . == "Proxy-loon.txt"))
      )]'
      ;;
    geoip)
      jq '[.[] | select(
        .draft == false and .prerelease == false and
        (.tag_name | test("^GeoIP-[0-9]{4}\\.[0-9]{2}\\.[0-9]{2}-[0-9]{2}\\.[0-9]{2}\\.[0-9]{2}-[0-9]+$")) and
        ([.assets[]?.name] as $a |
          ($a | length) >= 1 and ($a | length) <= 2 and
          ($a | unique | length) == ($a | length) and
          all($a[]; . == "cn.mmdb" or . == "cn-private.mmdb" or . == "asn.mmdb") and
          (($a | length) == 1 or
           (($a | index("asn.mmdb") != null) and
            (($a | index("cn.mmdb") != null) or
             ($a | index("cn-private.mmdb") != null)))))
      )]'
      ;;
    *) fail "Unknown Release project: $1" ;;
  esac
}

releases() {
  local repo="$1" project="$2" data filtered count latest entries tag remaining verify
  : "${GH_TOKEN:?GH_TOKEN is required}"

  data="$(gh api --paginate "repos/$repo/releases?per_page=100" | jq -s 'add')" ||
    fail "Unable to list Releases in $repo."
  filtered="$(release_filter "$project" <<< "$data")" ||
    fail "Unable to identify $project Releases in $repo."
  count="$(jq 'length' <<< "$filtered")"

  if [[ "$count" -eq 0 ]]; then
    echo "No matching published $project Release in $repo."
    return 0
  fi

  latest="$(jq -r 'sort_by(.published_at) | reverse | .[0].tag_name' <<< "$filtered")"
  entries="$(jq -r 'sort_by(.published_at) | reverse | .[1:][] | .tag_name' <<< "$filtered")"

  while IFS= read -r tag; do
    [[ -n "$tag" ]] || continue
    echo "Deleting old $project Release: $repo/$tag"
    gh release delete "$tag" --cleanup-tag --yes --repo "$repo" ||
      fail "Failed to delete $repo/$tag."
  done <<< "$entries"

  data="$(gh api --paginate "repos/$repo/releases?per_page=100" | jq -s 'add')" ||
    fail "Unable to recheck Releases in $repo."
  filtered="$(release_filter "$project" <<< "$data")" ||
    fail "Unable to re-identify $project Releases in $repo."
  remaining="$(jq 'length' <<< "$filtered")"
  [[ "$remaining" -eq 1 ]] || fail "Expected one $project Release in $repo; found $remaining."

  verify="$(jq -r '.[0].tag_name' <<< "$filtered")"
  [[ "$verify" == "$latest" ]] || fail "Latest $project Release changed during cleanup in $repo."
  echo "Retained latest $project Release: $repo/$latest"
}

[[ $# -ge 1 ]] || usage
action="$1"
shift

if [[ "$action" == "commit" ]]; then
  [[ $# -ge 1 && $# -le 2 ]] || usage
  commit_files "$1" "${2:-.}"
  exit 0
fi

repo=""
branch=""
dir=""
project=""
force=false

while [[ $# -gt 0 ]]; do
  case "$1" in
    --repo) repo="${2:?}"; shift 2 ;;
    --branch) branch="${2:?}"; shift 2 ;;
    --dir) dir="${2:?}"; shift 2 ;;
    --project) project="${2:?}"; shift 2 ;;
    --force) force=true; shift ;;
    *) usage ;;
  esac
done

[[ "$repo" == */* ]] || usage
case "$action" in
  snapshot)
    [[ -n "$branch" && -z "$project" ]] || usage
    snapshot "$repo" "$branch" "$dir" "$force"
    ;;
  releases)
    [[ -n "$project" && -z "$branch" && -z "$dir" && "$force" == false ]] || usage
    releases "$repo" "$project"
    ;;
  *) usage ;;
esac

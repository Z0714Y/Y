#!/usr/bin/env bash

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  set -Eeuo pipefail
fi
# 输出命令用法并以参数错误状态退出。
usage() {
  echo "Usage:"
  echo "  common.sh commit MESSAGE [DIRECTORY]"
  echo "  common.sh snapshot --repo OWNER/REPO --branch BRANCH"
  echo "  common.sh releases --repo OWNER/REPO --project rules|geoip"
  exit 2
}

# 输出 GitHub Actions 错误标记并终止当前脚本。
fail() {
  echo "::error::$*" >&2
  exit 1
}

# 配置提交身份，供后续 Git 提交复用。
git_identity() {
  local repo_dir="${1:-.}"
  git -C "$repo_dir" config user.name "github-actions[bot]"
  git -C "$repo_dir" config user.email "41898282+github-actions[bot]@users.noreply.github.com"
}

# 按 GeoIP 配置暂存启用的 MaxMind 数据源，并检查文件完整性。
stage_maxmind() {
  local source_dir="${1:?Source directory is required}"
  local cn_enabled csv_enabled asn_enabled

  cn_enabled="$(jq '[.input[] | select(.target == "cn" and .enabled == true)] | length' geoip/scripts/config.json)"
  csv_enabled="$(jq '[.input[] | select(.target == "cn" and .type == "maxmindGeoLite2CountryCSV" and .enabled == true)] | length' geoip/scripts/config.json)"
  asn_enabled="$(jq '[.input[] | select(.target == "asn" and .enabled == true)] | length' geoip/scripts/config.json)"

  mkdir -p geoip/scripts/private/maxmind
  if (( cn_enabled > 0 )); then
    cp "$source_dir/Country.mmdb" geoip/scripts/private/maxmind/Country.mmdb
    test -s geoip/scripts/private/maxmind/Country.mmdb
  fi
  if (( csv_enabled > 0 )); then
    cp "$source_dir/GeoLite2-Country-CSV.zip" geoip/scripts/private/maxmind/GeoLite2-Country-CSV.zip
    test -s geoip/scripts/private/maxmind/GeoLite2-Country-CSV.zip
  fi
  if (( asn_enabled > 0 )); then
    cp "$source_dir/ASN.mmdb" geoip/scripts/private/maxmind/ASN.mmdb
    test -s geoip/scripts/private/maxmind/ASN.mmdb
  fi
}

# 通过临时 Git 配置注入令牌认证，不将令牌写入远程 URL。
git_auth() {
  local token="$1"
  # 认证信息仅作用于当前 Git 命令，不写入仓库配置或远程地址。
  : "${token:?GitHub token is required}"
  shift
  GIT_CONFIG_COUNT=1 \
  GIT_CONFIG_KEY_0=http.extraheader \
  GIT_CONFIG_VALUE_0="AUTHORIZATION: basic $(printf 'x-access-token:%s' "$token" | base64 -w0)" \
  git "$@"
}

# 根据两个仓库现有标签生成统一的下一个 Release 序号。
release_tag() {
  local prefix="$1" version="$2" repo token count max=0
  shift 2

  # 限定支持的 Release 项目及参数数量，避免错误标签进入序号计算。
  [[ "$prefix" == Rules || "$prefix" == GeoIP ]] || fail "Unknown Release prefix: $prefix"
  [[ $# -eq 4 ]] || fail "release_tag requires two repositories and tokens."

  # 分别读取两个仓库的现有序号，取较大值后递增，避免标签重复。
  while [[ $# -gt 0 ]]; do
    repo="$1"
    token="$2"
    : "${token:?GitHub token is required}"
    shift 2
    count="$(
      GH_TOKEN="$token" gh api --paginate "repos/$repo/git/matching-refs/tags/$prefix-" --jq '.[].ref' |
        awk -F '[-.]' -v prefix="refs/tags/$prefix" '
          NF == 8 && $1 == prefix && $2 ~ /^[0-9]{4}$/ && $3 ~ /^[0-9]{2}$/ &&
          $4 ~ /^[0-9]{2}$/ && $5 ~ /^[0-9]{2}$/ &&
          $6 ~ /^[0-9]{2}$/ && $7 ~ /^[0-9]{2}$/ &&
          $8 ~ /^[0-9]+$/ && $8 + 0 > max { max = $8 + 0 }
          END { print max + 1 }
        '
    )" || fail "Unable to calculate $prefix Release sequence for $repo."
    if (( count > max )); then max="$count"; fi
  done

  echo "$prefix-$version-$max"
}

# 校验 Release 资产数量及其内容是否与本地文件完全一致。
verify_release_assets() {
  local repo="$1" token="$2" tag="$3" metadata expected actual path name id digest hash file
  : "${token:?GitHub token is required}"
  shift 3
  local -a paths=("$@")

  (( ${#paths[@]} > 0 )) || fail "No Release assets supplied for $repo/$tag."
  # 读取目标 Release 元数据，先确认其已正式发布且资产状态完整。
  metadata="$(GH_TOKEN="$token" gh api "repos/$repo/releases/tags/$tag")" ||
    fail "Unable to read Release metadata: $repo/$tag."
  [[ "$(jq -r '.draft' <<< "$metadata")" == false ]] ||
    fail "Release is still a draft: $repo/$tag."

  # 先核对资产数量，再逐个检查文件名及 SHA-256 内容摘要。
  expected="${#paths[@]}"
  actual="$(jq '[.assets[] | select(.state == "uploaded")] | length' <<< "$metadata")"
  [[ "$actual" == "$expected" ]] || {
    echo "Unexpected Release asset count in $repo/$tag: $actual (expected $expected)" >&2
    return 1
  }

  # 优先比较 Release 元数据中的 digest；缺少摘要时下载资产进行复核。
  for path in "${paths[@]}"; do
    test -s "$path" || fail "Missing local Release asset: $path."
    name="$(basename "$path")"
    id="$(jq -r --arg name "$name" '[.assets[] | select(.name == $name and .state == "uploaded")][0].id // empty' <<< "$metadata")"
    digest="$(jq -r --arg name "$name" '[.assets[] | select(.name == $name)][0].digest // empty' <<< "$metadata")"
    [[ "$id" =~ ^[0-9]+$ ]] || fail "Missing Release asset: $repo/$name."
    hash="sha256:$(sha256sum "$path" | awk '{print $1}')"

    if [[ -n "$digest" ]]; then
      [[ "$digest" == "$hash" ]] || fail "Release asset digest mismatch: $repo/$name."
    else
      file="$(mktemp)"
      if ! GH_TOKEN="$token" gh api "repos/$repo/releases/assets/$id" \
        -H "Accept: application/octet-stream" > "$file"; then
        rm -f "$file"
        fail "Unable to download Release asset: $repo/$name."
      fi
      actual="sha256:$(sha256sum "$file" | awk '{print $1}')"
      rm -f "$file"
      [[ "$actual" == "$hash" ]] || fail "Release asset content mismatch: $repo/$name."
    fi
  done
}

# 提交指定目录中的文件变更，并跳过无内容变化的提交。
commit_files() {
  local message="$1" repo_dir="${2:-.}" file
  local -a files=()

  # 按路径排序后逐文件提交，保证提交顺序稳定且便于追踪。
  mapfile -d '' -t files < <(
    git -C "$repo_dir" diff --cached --no-renames --name-only -z | LC_ALL=C sort -z
  )

  for file in "${files[@]}"; do
    git -C "$repo_dir" commit -m "$message: $file" -- "$file"
  done
}

# 读取指定仓库分支并生成可验证的逐文件快照。
snapshot() {
  local repo="$1" branch="$2"
  local temp dir base commit remote actual item parent file valid snapshot_branch
  local -a changed=()

  : "${GH_TOKEN:?GH_TOKEN is required}"
  temp="$(mktemp -d)"
  dir="$temp/repo"
  git_auth "$GH_TOKEN" clone --no-checkout "https://github.com/$repo.git" "$dir"
  git_auth "$GH_TOKEN" -C "$dir" fetch origin "refs/heads/$branch"
  git -C "$dir" checkout -B "$branch" FETCH_HEAD
  base="$(git -C "$dir" rev-parse HEAD)"
  git_identity "$dir"
  git -C "$dir" add -A

  # 检查历史提交是否满足每个提交只修改一个文件，以判断快照历史能否复用。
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

  # 文件内容未变且历史结构有效时，无需重建快照分支。
  if git -C "$dir" diff --cached "$base" --quiet && [[ "$valid" == true ]]; then
    echo "No changes in $repo/$branch; per-file snapshot is already valid."
    rm -rf "$temp"
    return 0
  fi

  # 将当前文件树重建为每个文件各自独立提交的快照历史。
  snapshot_branch="snapshot-${BASHPID}"
  git -C "$dir" checkout --orphan "$snapshot_branch"
  git -C "$dir" rm -r --cached --ignore-unmatch . >/dev/null
  git -C "$dir" add -A
  commit_files "Snapshot" "$dir"

  if git -C "$dir" diff --cached --quiet && [[ "$(git -C "$dir" rev-parse HEAD 2>/dev/null || true)" == "" ]]; then
    git -C "$dir" commit --allow-empty -m "Snapshot: empty repository"
  fi

  commit="$(git -C "$dir" rev-parse HEAD)"
  git_auth "$GH_TOKEN" -C "$dir" push \
    --force-with-lease="refs/heads/$branch:$base" origin "$commit:refs/heads/$branch"

  # 推送后重新读取远端分支，确认远端确实指向本次生成的提交。
  actual="$(git_auth "$GH_TOKEN" -C "$dir" ls-remote origin "refs/heads/$branch" | awk 'NR == 1 {print $1}')"
  [[ "$actual" == "$commit" ]] || fail "Snapshot verification failed for $repo/$branch."

  echo "Per-file snapshot verified: $repo/$branch $commit"
  rm -rf "$temp"
}

# 读取指定仓库的全部 Release，供筛选和清理前后复核共用。
list_releases() {
  gh api --paginate "repos/$1/releases?per_page=100" | jq -s 'add'
}

# 按项目标签格式筛选正式 Release，排除草稿和预发布版本。
release_filter() {
  # 仅识别项目约定格式的正式 Release，忽略草稿、预发布及其他标签。
  case "$1" in
    rules)
      jq '[.[] | select(
        .draft == false and .prerelease == false and
        (.tag_name | test("^Rules-[0-9]{4}\\.[0-9]{2}\\.[0-9]{2}-[0-9]{2}\\.[0-9]{2}\\.[0-9]{2}-[0-9]+$"))
      )]'
      ;;
    geoip)
      jq '[.[] | select(
        .draft == false and .prerelease == false and
        (.tag_name | test("^GeoIP-[0-9]{4}\\.[0-9]{2}\\.[0-9]{2}-[0-9]{2}\\.[0-9]{2}\\.[0-9]{2}-[0-9]+$"))
      )]'
      ;;
    *) fail "Unknown Release project: $1" ;;
  esac
}

# 保留项目最新的正式 Release，删除其余匹配的历史版本并复核结果。
releases() {
  local repo="$1" project="$2" data filtered count latest entries tag remaining verify
  : "${GH_TOKEN:?GH_TOKEN is required}"

  data="$(list_releases "$repo")" ||
    fail "Unable to list Releases in $repo."
  filtered="$(release_filter "$project" <<< "$data")" ||
    fail "Unable to identify $project Releases in $repo."
  count="$(jq 'length' <<< "$filtered")"

  if [[ "$count" -eq 0 ]]; then
    echo "No matching published $project Release in $repo."
    return 0
  fi

  # 以发布时间而非标签字符串确定最新版本，避免序号格式影响版本选择。
  latest="$(jq -r 'sort_by(.published_at) | reverse | .[0].tag_name' <<< "$filtered")"
  entries="$(jq -r 'sort_by(.published_at) | reverse | .[1:][] | .tag_name' <<< "$filtered")"

  # 待删除列表从第二个版本开始，确保最新 Release 不会被删除。
  while IFS= read -r tag; do
    [[ -n "$tag" ]] || continue
    echo "Deleting old $project Release: $repo/$tag"
    gh release delete "$tag" --cleanup-tag --yes --repo "$repo" ||
      fail "Failed to delete $repo/$tag."
  done <<< "$entries"

  data="$(list_releases "$repo")" ||
    fail "Unable to recheck Releases in $repo."
  filtered="$(release_filter "$project" <<< "$data")" ||
    fail "Unable to re-identify $project Releases in $repo."
  remaining="$(jq 'length' <<< "$filtered")"
  [[ "$remaining" -eq 1 ]] || fail "Expected one $project Release in $repo; found $remaining."

  verify="$(jq -r '.[0].tag_name' <<< "$filtered")"
  [[ "$verify" == "$latest" ]] || fail "Latest $project Release changed during cleanup in $repo."
  echo "Retained latest $project Release: $repo/$latest"
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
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
project=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    --repo) repo="${2:?}"; shift 2 ;;
    --branch) branch="${2:?}"; shift 2 ;;
    --project) project="${2:?}"; shift 2 ;;
    *) usage ;;
  esac
done

[[ "$repo" == */* ]] || usage
case "$action" in
  snapshot)
    [[ -n "$branch" && -z "$project" ]] || usage
    snapshot "$repo" "$branch"
    ;;
  releases)
    [[ -n "$project" && -z "$branch" ]] || usage
    releases "$repo" "$project"
    ;;
  *) usage ;;
esac

fi

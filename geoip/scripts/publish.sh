#!/usr/bin/env bash
set -euo pipefail
source "$GITHUB_WORKSPACE/common.sh"
WORK_DIR="$(mktemp -d)"
R_DIR="$WORK_DIR/r"
trap 'rm -rf "$WORK_DIR"' EXIT

git_y() { git_auth "$GH_TOKEN" "$@"; }
git_r() { git_auth "$R_TOKEN" "$@"; }
gh_y() { GH_TOKEN="$GH_TOKEN" gh "$@"; }
gh_r() { GH_TOKEN="$R_TOKEN" gh "$@"; }

remote_sha() {
  git_auth "$2" -C "$1" ls-remote origin "refs/heads/$3" |
    awk 'NR == 1 { print $1 }'
}

compgen -G "geoip/scripts/publish/*.mmdb" >/dev/null || {
  echo "No valid database snapshot is available." >&2
  exit 1
}

RELEASE_ASSETS=()
for name in cn.mmdb asn.mmdb; do
  case "$name:$CN_REBUILT:$ASN_REBUILT" in
    cn.mmdb:true:*) test -s "geoip/scripts/release/$name" || exit 1; RELEASE_ASSETS+=("geoip/scripts/release/$name") ;;
    asn.mmdb:*:true) test -s "geoip/scripts/release/$name" || exit 1; RELEASE_ASSETS+=("geoip/scripts/release/$name") ;;
    *) test ! -e "geoip/scripts/release/$name" || {
         echo "Unexpected Release asset: $name" >&2
         exit 1
       } ;;
  esac
done
(( ${#RELEASE_ASSETS[@]} > 0 )) || {
  echo "No successfully built database is available for Release publication." >&2
  exit 1
}

# 更新 Y/main/geoip，只提交 GeoIP 目录，不重写共享主分支历史。
git_identity

rm -f geoip/cn.mmdb geoip/asn.mmdb
cp geoip/scripts/publish/*.mmdb geoip/
git add -A -- geoip

Y_UPDATED=true
if git diff --cached --quiet; then
  if [[ "$FORCE_UPDATE" == true ]]; then
    git commit --allow-empty -m "Force update GeoIP databases"
  else
    Y_UPDATED=false
  fi
else
  bash common.sh commit "Update GeoIP"
fi
Y_NEW_SHA="$(git rev-parse HEAD)"

# 推送到 Y/main；变基时保留其他文件及并发提交。
if [[ "$Y_UPDATED" == true || "$FORCE_UPDATE" == true ]]; then
  for attempt in 1 2 3 4 5; do
    if git_y push origin HEAD:refs/heads/main; then
      break
    fi
    if [[ "$attempt" -eq 5 ]]; then
      echo "::error::多次尝试后仍无法推送 Y/main。"
      exit 1
    fi
    git_y fetch origin refs/heads/main
    if ! git rebase FETCH_HEAD; then
      git rebase --abort || true
      echo "::error::Y/main 更新期间发生冲突，拒绝覆盖其他文件。"
      exit 1
    fi
    sleep "$attempt"
  done
  Y_NEW_SHA="$(git rev-parse HEAD)"
  [[ "$(remote_sha "$GITHUB_WORKSPACE" "$GH_TOKEN" main)" == "$Y_NEW_SHA" ]] || {
    echo "Y/main push verification failed." >&2
    exit 1
  }
else
  git_y fetch origin refs/heads/main
  Y_NEW_SHA="$(git rev-parse FETCH_HEAD)"
fi

# 将两个数据库同步到 R/main 根目录，保留 LICENSE 等其他文件。
git_r clone "https://github.com/$R_REPO.git" "$R_DIR"
git_identity "$R_DIR"

R_FILES=()
for name in cn.mmdb asn.mmdb; do
  if [[ -s "geoip/scripts/publish/$name" ]]; then
    cp "geoip/scripts/publish/$name" "$R_DIR/$name"
    R_FILES+=("$name")
  fi
done
(( ${#R_FILES[@]} > 0 )) || {
  echo "::error::No valid database is available for R synchronization."
  exit 1
}
git -C "$R_DIR" add -- "${R_FILES[@]}"

R_UPDATED=true
if git -C "$R_DIR" diff --cached --quiet; then
  if [[ "$FORCE_UPDATE" == true ]]; then
    git -C "$R_DIR" commit --allow-empty -m "Force sync GeoIP databases"
  else
    R_UPDATED=false
  fi
else
  bash "$GITHUB_WORKSPACE/common.sh" commit "Sync GeoIP" "$R_DIR"
fi
R_NEW_SHA="$(git -C "$R_DIR" rev-parse HEAD)"

# 推送到 R/main；变基时保留其他文件及并发提交。
if [[ "$R_UPDATED" == true || "$FORCE_UPDATE" == true ]]; then
  for attempt in 1 2 3 4 5; do
    if git_r -C "$R_DIR" push origin HEAD:refs/heads/main; then
      break
    fi
    if [[ "$attempt" -eq 5 ]]; then
      echo "::error::多次尝试后仍无法推送 R/main。"
      exit 1
    fi
    git_r -C "$R_DIR" fetch origin refs/heads/main
    if ! git -C "$R_DIR" rebase FETCH_HEAD; then
      git -C "$R_DIR" rebase --abort || true
      echo "::error::R/main 更新期间发生冲突，拒绝覆盖其他文件。"
      exit 1
    fi
    sleep "$attempt"
  done
  R_NEW_SHA="$(git -C "$R_DIR" rev-parse HEAD)"
  [[ "$(remote_sha "$R_DIR" "$R_TOKEN" main)" == "$R_NEW_SHA" ]] || {
    echo "R/main push verification failed." >&2
    exit 1
  }
fi

if [[ "$Y_UPDATED" != true && "$R_UPDATED" != true && "$FORCE_UPDATE" != true ]]; then
  echo "Both repositories already contain the current snapshot; Release skipped."
  exit 0
fi

# 两个仓库共用版本号，避免同一次发布出现不同 Tag。
VERSION="$(TZ=Asia/Shanghai date +%Y.%m.%d-%H.%M.%S)"
TAG="$(release_tag GeoIP "$VERSION" "$Y_REPO" "$GH_TOKEN" "$R_REPO" "$R_TOKEN")"

NOTES="Build time: $(TZ=Asia/Shanghai date '+%Y-%m-%d %H:%M:%S CST')"
for name in cn.mmdb asn.mmdb; do
  if [[ "$name" == cn.mmdb && "$CN_REBUILT" == true || "$name" == asn.mmdb && "$ASN_REBUILT" == true ]]; then
    NOTES+=$'\n'"$name SHA-256: $(sha256sum "geoip/scripts/release/$name" | awk '{print $1}')"
    NOTES+=$'\n'"$name: built in this run"
  elif [[ -s "geoip/scripts/publish/$name" ]]; then
    NOTES+=$'\n'"$name: retained from previous snapshot; not included in this Release"
  else
    NOTES+=$'\n'"$name: unavailable"
  fi
done

# 发布 Y Release；R 仅在其分支发生变化或手动强制时发布。
gh_y release create "$TAG" "${RELEASE_ASSETS[@]}" \
  --repo "$Y_REPO" --target "$Y_NEW_SHA" --title "$TAG" --notes "$NOTES"
verify_release_assets "$Y_REPO" "$GH_TOKEN" "$TAG" "${RELEASE_ASSETS[@]}"

gh_r release create "$TAG" "${RELEASE_ASSETS[@]}" \
  --repo "$R_REPO" --target "$R_NEW_SHA" --title "$TAG" --notes "$NOTES"
verify_release_assets "$R_REPO" "$R_TOKEN" "$TAG" "${RELEASE_ASSETS[@]}"

for path in "${RELEASE_ASSETS[@]}"; do
  name="$(basename "$path")"
  curl --fail --silent --show-error "https://purge.jsdelivr.net/gh/$R_REPO@main/$name" ||
    echo "Warning: jsDelivr purge failed for $name"
done

{
  echo "## GeoIP publication"
  echo
  printf -- '- Version: %s\n' "$TAG"
  printf -- '- Y/main/geoip: %s\n' "$([[ "$Y_UPDATED" == true ]] && echo updated || echo unchanged)"
  printf -- '- R/main: %s\n' "$([[ "$R_UPDATED" == true || "$FORCE_UPDATE" == true ]] && echo updated || echo unchanged)"
  echo "- Release assets: ${#RELEASE_ASSETS[@]}"
} >> "$GITHUB_STEP_SUMMARY"

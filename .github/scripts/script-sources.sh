# 模块说明
# 1. 功能目标
#  集中登记 script-sync.yml 使用的资源来源，并为每个来源分配稳定的两位来源代号。
# 2. 数据定义
#  SOURCE_NAMES 按固定顺序保存来源名称；SOURCE_KEYS 保存来源名称与编号的对应关系；
#  USED_KEYS 用于检查编号冲突。
# 3. 处理流程
#  将来源名称规范化后按顺序生成两位编号；发生冲突时尝试后续字符组合，
#  必要时按固定字符集生成未占用编号。重复来源或编号耗尽时返回错误。
# 4. 输出结果
#  register_sources 建立来源编号映射；set_source 设置当前来源名称、目标目录及对应编号，
#  供 script-sync.yml 调用。
# 5. 维护规则
#  新来源追加到 SOURCE_NAMES 末尾；不要重排或删除已有来源，以免改变编号分配。

SOURCE_NAMES=(
  "KOP-XIAO"
  "test"
  "zmqcherish"
  "fmz200"
  "app2smile"
  "kokoryh"
  "dcpengx"
  "Peng-YM"
  "kelee"
  "VirgilClyne"
  "Maasea"
  "ZenmoFeiShi"
  "RuCu6"
  "ddgksf2013"
  "Hey-sayiwanna"
)

declare -A SOURCE_KEYS=()
declare -A USED_KEYS=()

# 从源名中按顺序生成两位候选编号
generate_source_key() {
  local SOURCE_NAME="$1"
  local NORMALIZED
  local CANDIDATE
  local INDEX
  local INNER
  local FIRST
  local SECOND
  local CHARS="abcdefghijklmnopqrstuvwxyz0123456789"

  NORMALIZED=$(printf '%s' "$SOURCE_NAME" | tr '[:upper:]' '[:lower:]' | tr -cd 'a-z0-9')

  for ((INDEX = 0; INDEX + 1 < ${#NORMALIZED}; INDEX += 2)); do
    CANDIDATE="${NORMALIZED:INDEX:2}"
    if [[ -z "${USED_KEYS[$CANDIDATE]:-}" ]]; then
      printf '%s' "$CANDIDATE"
      return 0
    fi
  done

  # 候选编号全部冲突时，按固定顺序生成未占用编号
  for ((INDEX = 0; INDEX < ${#CHARS}; INDEX++)); do
    FIRST="${CHARS:INDEX:1}"
    for ((INNER = 0; INNER < ${#CHARS}; INNER++)); do
      SECOND="${CHARS:INNER:1}"
      CANDIDATE="$FIRST$SECOND"
      if [[ -z "${USED_KEYS[$CANDIDATE]:-}" ]]; then
        printf '%s' "$CANDIDATE"
        return 0
      fi
    done
  done

  echo "::error::两位来源编号已耗尽：$SOURCE_NAME" >&2
  return 1
}

# 按登记顺序分配编号，追加新来源不会改变旧编号
register_sources() {
  local SOURCE_NAME
  local SOURCE_KEY

  for SOURCE_NAME in "${SOURCE_NAMES[@]}"; do
    if [[ -n "${SOURCE_KEYS[$SOURCE_NAME]:-}" ]]; then
      echo "::error::来源重复登记：$SOURCE_NAME"
      return 1
    fi

    SOURCE_KEY=$(generate_source_key "$SOURCE_NAME") || return 1
    SOURCE_KEYS["$SOURCE_NAME"]="$SOURCE_KEY"
    USED_KEYS["$SOURCE_KEY"]="$SOURCE_NAME"
  done
}

# 设置当前来源、目标目录和来源编号
set_source() {
  local SOURCE_NAME="$1"
  local SOURCE_KEY="${SOURCE_KEYS[$1]:-}"

  if [[ ! "$SOURCE_KEY" =~ ^[a-z0-9]{2}$ ]]; then
    echo "::error::未登记的来源：$SOURCE_NAME"
    return 1
  fi

  CURRENT_SOURCE="$SOURCE_NAME"
  TARGET_DIR="$2"
  CHANGELOG_KEY="$SOURCE_KEY"
}

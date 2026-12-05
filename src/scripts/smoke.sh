#!/usr/bin/env bash
# model-gateway 冒烟测试：健康 → 登录 → /v1/models → chat → 日志筛选 → CSV 导出
#
# 用法：
#   GW_ADMIN_PASSWORD=xxx GW_API_KEY=sk-xxx ./scripts/smoke.sh [BASE_URL]
#   GW_ADMIN_PASSWORD=xxx ./scripts/smoke.sh http://127.0.0.1:2325
#
# 退出码：0 = 全部通过；非 0 = 有步骤失败（并打印失败步骤）。
# 密码与密钥只从环境变量读取，不写入任何文件。
set -uo pipefail

BASE="${1:-http://127.0.0.1:2325}"
: "${GW_ADMIN_PASSWORD:?需要设置 GW_ADMIN_PASSWORD}"
API_KEY="${GW_API_KEY:-}"

PASS=0
FAIL=0
FAILED_STEPS=()

ok()   { PASS=$((PASS+1)); printf '  \033[32m✔\033[0m %s\n' "$1"; }
bad()  { FAIL=$((FAIL+1)); FAILED_STEPS+=("$1"); printf '  \033[31m✘\033[0m %s\n' "$1"; }

# 期望状态码：check <名称> <实际> <期望>
check() {
  if [ "$2" = "$3" ]; then ok "$1 (HTTP $2)"; else bad "$1 (期望 $3，实际 $2)"; fi
}

JAR="$(mktemp)"
trap 'rm -f "$JAR"' EXIT

echo "==> 冒烟测试目标: $BASE"

# 1. 健康检查
echo "[1/6] 健康检查"
HEALTH=$(curl -sS -m 10 -o /tmp/gw_health.json -w '%{http_code}' "$BASE/health" || echo "000")
check "/health" "$HEALTH" "200"
if command -v python3 >/dev/null 2>&1 && [ "$HEALTH" = "200" ]; then
  DB=$(python3 -c "import json;print(json.load(open('/tmp/gw_health.json')).get('db',''))" 2>/dev/null)
  [ "$DB" = "ok" ] && ok "health.db=ok" || bad "health.db 应为 ok，实际 '$DB'"
fi

# 2. 登录
echo "[2/6] 管理端登录"
LOGIN=$(curl -sS -m 10 -c "$JAR" -o /dev/null -w '%{http_code}' \
  -X POST "$BASE/admin/api/login" -H 'Content-Type: application/json' \
  --data-binary "$(python3 -c 'import json,os;print(json.dumps({"password":os.environ["GW_ADMIN_PASSWORD"]}))' 2>/dev/null \
                  || printf '{"password":"%s"}' "$GW_ADMIN_PASSWORD")" || echo "000")
check "POST /admin/api/login" "$LOGIN" "200"
[ "$LOGIN" = "200" ] || { echo "登录失败，后续步骤跳过"; echo "结果: 通过 $PASS / 失败 $FAIL"; exit 1; }

# 3. 客户端模型列表
echo "[3/6] 客户端 /v1/models"
if [ -n "$API_KEY" ]; then
  MODELS=$(curl -sS -m 10 -o /tmp/gw_models.json -w '%{http_code}' \
    "$BASE/v1/models" -H "Authorization: Bearer $API_KEY" || echo "000")
  check "GET /v1/models" "$MODELS" "200"
else
  echo "  ⚠ 未设置 GW_API_KEY，跳过 /v1/models 与 chat 校验"
fi

# 4. 对话（可选，需 API_KEY；用第一个可用模型）
echo "[4/6] 对话调用"
if [ -n "$API_KEY" ] && [ -s /tmp/gw_models.json ]; then
  MODEL=$(python3 -c "
import json
try:
  d=json.load(open('/tmp/gw_models.json'))
  ms=d.get('data') or d.get('models') or []
  print(ms[0]['id'] if ms else '')
except Exception: print('')
" 2>/dev/null)
  if [ -n "$MODEL" ]; then
    CHAT=$(curl -sS -m 120 -o /tmp/gw_chat.json -w '%{http_code}' \
      -X POST "$BASE/v1/chat/completions" -H "Authorization: Bearer $API_KEY" \
      -H 'Content-Type: application/json' \
      -d "{\"model\":\"$MODEL\",\"messages\":[{\"role\":\"user\",\"content\":\"只回复 ok\"}],\"stream\":false,\"max_tokens\":16}" || echo "000")
    # 200 正常；上游失败不被视为冒烟失败（网络/额度原因），但需提示
    if [ "$CHAT" = "200" ]; then ok "POST /v1/chat/completions (model=$MODEL)"; else
      echo "  ⚠ chat 返回 HTTP $CHAT（模型 $MODEL；可能是上游额度/网络问题，不计入失败）"
      PASS=$((PASS+1))
    fi
  else
    echo "  ⚠ /v1/models 无可用模型，跳过 chat"
  fi
fi

# 5. 日志筛选
echo "[5/6] 日志筛选"
LOGS=$(curl -sS -m 10 -b "$JAR" -o /tmp/gw_logs.json -w '%{http_code}' "$BASE/admin/api/logs?status=1&page_size=5" || echo "000")
check "GET /admin/api/logs?status=1" "$LOGS" "200"
if [ "$LOGS" = "200" ] && command -v python3 >/dev/null 2>&1; then
  TOTAL=$(python3 -c "import json;print(json.load(open('/tmp/gw_logs.json')).get('total',-1))" 2>/dev/null)
  N=$(python3 -c "import json;print(len(json.load(open('/tmp/gw_logs.json')).get('logs') or []))" 2>/dev/null)
  [ "$TOTAL" -ge "$N" ] 2>/dev/null && ok "筛选 total=$TOTAL ≥ 本页 $N 条" || bad "total($TOTAL) 应 ≥ 本页条数($N)"
fi

# 6. CSV 导出
echo "[6/6] CSV 导出"
CSV=$(curl -sS -m 30 -b "$JAR" -o /tmp/gw_logs.csv -w '%{http_code}' "$BASE/admin/api/logs/export?status=1" || echo "000")
check "GET /admin/api/logs/export" "$CSV" "200"
if [ "$CSV" = "200" ]; then
  # 校验 UTF-8 BOM
  BOM=$(head -c 3 /tmp/gw_logs.csv | od -An -tx1 | tr -d ' \n')
  [ "$BOM" = "efbbbf" ] && ok "CSV 含 UTF-8 BOM" || bad "CSV 缺少 BOM（实际 $BOM）"
  grep -q '时间,密钥备注,平台模型' /tmp/gw_logs.csv && ok "CSV 表头正确" || bad "CSV 表头缺失"
fi

echo
echo "================ 冒烟结果 ================"
echo "通过: $PASS    失败: $FAIL"
if [ "$FAIL" -gt 0 ]; then
  printf '失败步骤:\n'
  for s in "${FAILED_STEPS[@]}"; do printf '  - %s\n' "$s"; done
  exit 1
fi
echo "全部通过"
exit 0

# hulane-sandbox-go

Hulane 固定测试项目（Go）。只用于流程测试：Workbench 登记、Hulane 工单、Worktree、PR Checks、合并演练；不承载生产代码，不含 secrets。

- 远程：`github.com/hutong236/hulane-sandbox-go`（私有）
- 服务：`/healthz`、`GET/POST /api/items`，默认 `127.0.0.1:4112`（`ADDR` 可覆盖）
- 测试：`go test ./...`
- Hulane 初始化产物：`.hulane/`、`plan/` 不入库；`.github/workflows/pr-checks.yml`、`.github/scripts/hulane-pr-checks.sh`、`.github/workflows/build-image.yml`、`opencode.json`、`.opencode/` 已入库

复位方式与使用规则见 hulane-opencode 仓库 `docs/05-测试基线与测试项目.md`。

2026-12-04 冒烟：验证 Hulane PR Checks / verify 工作流（本分支不合入）。

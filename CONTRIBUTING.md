# Contributing to lingbox

感谢你对 **lingbox（玲珑盒）** 的关注与贡献！欢迎提交 Bug 反馈、新子命令建议和 Pull Request。

## 开发环境

- Go **1.26** 或更高版本
- 克隆仓库后，在项目根目录构建并运行：

```bash
go build -ldflags "-s -w" -trimpath -o lingbox .
./lingbox --help
```

## 测试与检查

提交 PR 前，请确保本地测试全部通过：

```bash
go test ./...
go vet ./...
```

## 新增或修改子命令的约定

1. **保持离线优先**：核心逻辑尽量不依赖外部网络；如果确实需要外部数据（如 `ipgeo`），请支持本地缓存。
2. **代码分层**：CLI 参数解析与输出放在 `cmd/`，可复用的核心逻辑放在 `internal/<pkg>/` 并补齐单元测试。
3. **短别名**：新增功能子命令时，请在 `internal/shell/aliases.go` 中同步注册对应的 `lb*` 别名（并保持无冲突）。
4. **文档同步**：
   - 完整参数与示例更新到 `docs/commands.md` 和 `docs/commands_en.md`；
   - `README.md` 和 `README_en.md` 只需更新「命令速查 / Quick Reference」表格（保持精简）。
5. **脚本权限**：如修改了 `install.sh` 等 shell 脚本，请保留可执行权限（`chmod +x`）。

## 分支与提交规范

- 从最新的 `master` 分支切出特性分支（如 `feat/xxx`、`fix/xxx`、`docs/xxx`）。
- 提交信息建议使用 Conventional Commits 风格，例如：
  - `feat(copy): add OSC 52 clipboard support`
  - `fix(ipcalc): handle /32 single-host range`
  - `docs: update command manual for new subcommand`
- 每个 PR 尽量聚焦一个改动主题，并在描述中说明改动内容与验证方式。

# 贡献指南

感谢你对 KubeSage 的兴趣！这个项目欢迎任何形式的贡献——bug 报告、功能建议、文档改进、代码提交。

## 快速贡献

### 报告 Bug / 提建议

1. 在 [Issues](https://github.com/HugoXH/kubesage/issues) 搜索是否已有相同问题。
2. 没有就开新 issue，描述清楚：
   - 复现步骤
   - 期望行为 vs 实际行为
   - 环境（Go 版本、K8s 版本、OS）

### 提交代码

1. **Fork** 仓库到自己的账号。
2. **拉分支**：`git checkout -b feat/my-feature`（新功能用 `feat/`，修 bug 用 `fix/`）。
3. **写代码**，遵守下方规范。
4. **跑测试**：
   ```bash
   make fmt vet test
   ```
5. **提交**：commit message 用 [Conventional Commits](https://www.conventionalcommits.org/) 格式，例如：
   - `feat(rca): add parallel evidence collection`
   - `fix(connector): handle empty namespace`
   - `docs: update README`
6. **开 PR**，描述清楚改了什么、为什么改。如果关联某个 issue，写 `Closes #123`。

## 代码规范

- **语言**：Go 1.22+，用 `gofmt` / `goimports` 格式化（`make fmt`）。
- **风格**：
  - 包注释、导出符号必须有文档注释。
  - 错误要处理，不要 `_ = err`。
  - 接口先定义在消费方，实现方不必显式声明实现（隐式接口）。
- **目录**：业务代码进 `internal/`，可被外部引用的进 `pkg/`。
- **测试**：新功能尽量带测试，放在同目录的 `_test.go`。

## 开发环境

```bash
git clone https://github.com/HugoXH/kubesage.git
cd kubesage
cp .env.example .env    # 按需修改
make run                # 启动服务（默认 :8080）
```

需要 Go 1.22+。Makefile 已设置 `CGO_ENABLED=0` 以兼容新版 macOS。

## 分支与发布

- `main`：稳定分支，PR 合入即发版。
- 功能分支从 `main` 拉，命名 `feat/xxx`、`fix/xxx`、`docs/xxx`。
- 版本号遵循 [SemVer](https://semver.org/)，用 git tag 标记，如 `v0.1.0`。

## 行为准则

参与本项目即代表你同意遵守 [Code of Conduct](CODE_OF_CONDUCT.md)。请在交流中保持友善、尊重。

## 许可证

提交的贡献将以 [Apache-2.0](LICENSE) 许可证发布。提交 PR 即表示你同意该许可。

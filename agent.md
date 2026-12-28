# Tsubasa 服务端与传输库开发规范

维护 Linux 服务端及双端共享传输库。先读 [项目说明](README.md)。与 Yamabiko 配套的服务端入口为 `cmd/tsubasa-tun`，使用 streams。共享协议改动同时检查客户端兼容性。

## 开发与验收

- 拥塞控制、流调度与中继分别从 `internal/cc/`、`internal/stream/` 和 `relay/` 追踪。修改纠错分组时先核对 `stripe.go`、`features.go` 及 `adaptive_fec_test.go`，保持每组创建时判定一次，覆盖样本不足、高丢包、恢复、换路、短 RTT、客户端及数据报场景。
- 严格自适应 FEC 是默认方案。组合激进版只作独立候选。使用 `TSU_DISABLE=adaptive-fec` 做对照前确认版本支持，旧版本回退前移除未知选项。实验计数器和测试覆盖文件不得混入正式包。
- 在仓库根目录用 Bash 运行以下检查，隔离父目录的 Go 工作区。按改动补充全包测试、竞态检查及 Linux AMD64、ARM64 构建。

```bash
export GOWORK=off GOFLAGS='-mod=readonly -pgo=off'
go test -p=1 -count=1 ./internal/cc ./internal/stream ./relay
go vet ./internal/cc ./internal/stream ./relay
```

- 性能对照记录双方提交、架构、种子、带宽、RTT、双向丢包、时长、有效吞吐、尾延迟和 CPU。覆盖正常线路、高丢包、恢复和长传；区分实际触发次数与吞吐变化。保留已有 `lab-31305`、`lab-31305-loss/strict` 及组合候选的补丁顺序。
- 发行使用 `deploy/build-release.sh` 的明确清单，核验归档、校验和及 `commits.txt`。历史 `dist/` 只在确认可再生成或可从正式渠道恢复后清理。

## 分支与发布

- 这是个人性能版 Fork。先读 [贡献说明](CONTRIBUTING.md)，保留 [许可证](LICENSE)、[署名](NOTICE) 和第三方声明。核实 `origin` 指向 AFK-in-RL 上游、`personal` 指向对应的 cytusc 仓库。上游只读，推送前用 `git remote get-url --push --all personal` 核对目标。
- 从 `personal/dev` 构建候选，`personal/main` 为稳定首页。核对 `upstream.version` 对应的上游标签实际提交，标签移动时先保留旧引用并复核差异。双端使用同一个新性能版标签，候选版本见 [构建工作流](.github/workflows/custom-build.yml)。
- 先确定 Tsubasa 发布提交，再把完整 SHA 写入 Yamabiko 的 `transport.lock`。在 TSUI 仓库运行 `python -B -m scripts.release --perf "$perf"` 预检，`perf` 为待发标签。获准发布后才追加 `--publish`。按 Tsubasa、Yamabiko 的顺序发布，全部验包后快进两仓 `main`。分支分叉时保留双方提交，在 `dev` 合并并重验。回退使用已核验的历史标签附件，禁止重打标签或强推。

## 每次开始与交付

- 在仓库根目录执行 `git status -sb`、`git branch -vv` 和 `git worktree list`。先读相关实现、测试和已有改动。保留他人的修改，日志中隐藏真实地址、节点、订阅、口令和密钥。
- 日常开发、测试及性能优化使用 `dev`。若当前是 `main`，先定位已有开发工作树。只有工作区干净且没有其他工作树占用时才切换分支。修改保持单一目标，行为变化补回归测试。
- 交付前执行 `git diff --check` 和 `git status --short`，另查新增文件与暂存差异。说明影响、验证结果、未测项及回退方式。按授权提交、推送、发布或部署。提交使用中文摘要，显式选择本次文件。

## 归档与清理

- 临时构建和试验放在仓库外的独立临时目录。需要复用的成果集中保存到受限归档根目录下的 `<项目>/<日期>-<主题>/`，本机沿用 `E:\TSUI-backups`。归档附 README，记录基线提交、补丁顺序、环境、复现命令、结果、局限和恢复步骤。
- 保留源码、独有改动、脱敏数据和报告。生成 `SHA256SUMS` 后从归档目录运行 `sha256sum -c SHA256SUMS`，确认可恢复后再清理源副本。敏感配置和签名材料单独受限保存，禁止进入仓库、普通实验包和发布附件。
- 仅清理本次生成或明确授权的可再生产物。先核对真实路径、跟踪状态和占用情况，避免递归清理父目录。保留工作树、stash、上游引用、历史标签和必要回退副本。禁止用 `git clean -fdx` 或强制重置代替逐项检查。

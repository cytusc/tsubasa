# Tsubasa 自编译性能版

[下载性能版](https://github.com/cytusc/tsubasa/releases/latest) · [上游官方版](https://github.com/AFK-in-RL/tsubasa/releases/latest) · [上游英文文档](https://github.com/AFK-in-RL/tsubasa/blob/main/README.md) · [日本語](README.ja.md)

本仓库是 [AFK-in-RL/Tsubasa](https://github.com/AFK-in-RL/tsubasa) 的非官方 Fork，由 [cytusc](https://github.com/cytusc) 维护自编译版本。Tsubasa 提供传输库和隧道程序，可在存在丢包、乱序的网络上承载 UDP 或 IP 流量。本仓库主要发布与 [Yamabiko 自编译版](https://github.com/cytusc/yamabiko) 配套的 Linux 服务端。

**已有节点或订阅？** Windows 用户可直接下载 [TSUI](https://github.com/cytusc/tsui/releases/latest)，Linux 用户可安装 [Yamabiko 客户端](https://github.com/cytusc/yamabiko)。以下步骤适用于自建服务端。

## 选择服务程序

| 需求 | 程序 | 说明 |
| --- | --- | --- |
| 为 Yamabiko 提供节点 | `tsubasa-tun` | 使用服务端模式并启用 `-streams`，一键安装默认选择此项 |
| 转发单个应用的 UDP 流量 | `tsubasa-client` 和 `tsubasa-server` | 两端配对使用，`tsubasa-server` 不提供 Yamabiko 所需的 TCP streams 功能 |
| 增加中间转发节点 | `tsubasa-middle` | 用于多跳部署，见[上游部署示例](https://github.com/AFK-in-RL/tsubasa/blob/main/docs/setups.md) |

## Linux 一键安装

支持 AMD64 和 ARM64。请在具备 systemd、TUN 和网络管理权限的主机上操作。需要 Bash、wget、curl、tar、sha256sum、flock、iproute2 和 iptables。安装脚本由 [TSUI](https://github.com/cytusc/tsui) 维护，可先[查看源码](https://github.com/cytusc/tsui/blob/main/install.sh)。

在 root 终端运行以下命令，按提示输入客户端能够访问的域名或 IP。

```bash
bash <(wget -qO- https://raw.githubusercontent.com/cytusc/tsui/main/install.sh) tsubasa
```

脚本下载并校验正式包，生成随机密钥，创建配置并启用 `tsubasa-tun.service`。服务默认监听 **UDP 15300**，启用转发、NAT 和 streams。请确认云安全组与主机防火墙允许预期的入站流量。

1. 运行 `tsubasa status` 确认服务已启动。若启动失败，用 `tsubasa logs` 查看原因。
2. 在管理员终端运行 `tsubasa node`，将生成的 `tsubasa://` 链接导入 Yamabiko 或 TSUI。
3. 在客户端选择该节点，验证实际连接。若只有握手成功，请继续检查端口、转发和出口网络。

服务配置位于 `/etc/tsubasa/tun.env`，节点链接位于 `/etc/tsubasa/node.txt`。两者均含密钥，请勿粘贴至公开日志、截图或 Issue。

## 管理与升级

已有 `tsubasa-tun.service` 时，在安装命令末尾加 `--manage` 即可补装管理命令，不覆盖程序与配置，也不重启服务。首装前加 `--check` 可查询将使用的版本和摘要。

| 目的 | 命令 |
| --- | --- |
| 状态、运行版本和日志 | `tsubasa status`、`tsubasa version`、`tsubasa logs` |
| 启动、停止或重启 | `tsubasa start`、`tsubasa stop`、`tsubasa restart` |
| 开启或取消开机启动 | `tsubasa enable`、`tsubasa disable` |
| 检查并升级 | `tsubasa check`、`tsubasa update` |
| 固定目标版本 | `tsubasa upgrade v313.05-perf.3` |
| 从本机备份恢复 | `tsubasa rollback` |

升级和回退要求服务正在运行。脚本保留配置和服务单元，替换程序时会重启服务。请预留备用连接，升级后用真实客户端验证。回退依赖上次升级前的本地备份，详见[维护指南](https://github.com/cytusc/tsui/blob/main/docs/deployment.md)。

## 与上游的关系

传输协议、隧道程序和基础实现源自 AFK-in-RL。此 Fork 调整了高负载下的短流调度、发送窗口保护和 Linux 批量收发统计。实际效果受 CPU、丢包、排队和并发影响。上游文档中的性能数据对应其测试环境，不能直接代表本构建的表现。

从 `v313.05-perf.4` 起默认启用服务端自适应 FEC。路径的平滑 RTT 至少为 120 ms、至少 1024 个包已有收发结果且累计丢包率达到 6% 后，服务端还会检查低于链路容量时的丢包率和近期丢包率。两者都达到 5%，且近期估计已积累 512 个包，才把普通纠错分组的上限从 256 包降到 128 包。条件不再满足时恢复原有规则。客户端发送和数据报分组沿用原有逻辑。

对照测试时，给服务端进程设置 `TSU_DISABLE=adaptive-fec` 并重启即可关闭自适应分组，原有纠错继续工作。已有禁用项可用逗号追加。此选项适用于包含该改动的构建，`v313.05-perf.3` 不识别它。

`vX.Y-perf.N` 表示基于上游 `vX.Y` 的第 `N` 个自编译版本。以 `v313.05-perf.3` 为例，可对照[上游基线](https://github.com/AFK-in-RL/tsubasa/tree/14fe23b6c97e052e3ea99b532b4bebc17daf7b01)和[本仓库发布源码](https://github.com/cytusc/tsubasa/tree/v313.05-perf.3)。

- 性能版开发在 [dev](https://github.com/cytusc/tsubasa/tree/dev)，正式构建以对应标签为准。见[构建工作流](https://github.com/cytusc/tsubasa/blob/dev/.github/workflows/custom-build.yml)和[版本对应表](https://github.com/cytusc/tsui/blob/main/docs/kernel-channels.md)。
- Release 提供 Linux AMD64、ARM64 归档及 `SHA256SUMS-<版本>`。双端自建建议选择相同的 `-perf.N` 标签，核对客户端 `commits.txt` 中的 `transport` 与服务端 `source` 一致。
- 深入了解实现可阅读[传输机制](docs/how-it-works.md)、[协议格式](PROTOCOL.md)、[威胁模型](THREAT-MODEL.md)和 [systemd 手动部署说明](deploy/systemd/README.md)。

## 反馈与许可

自编译相关问题请在[本仓库](https://github.com/cytusc/tsubasa)反馈，并附系统、架构、双端版本和脱敏复现步骤。安全问题请按 [安全说明](https://github.com/cytusc/tsubasa/blob/dev/SECURITY.md) 私下报告。提交改动前请阅读 [贡献条款](https://github.com/cytusc/tsubasa/blob/dev/CONTRIBUTING.md)。

感谢 AFK-in-RL 和上游贡献者。本项目沿用 [PolyForm Noncommercial License 1.0.0](LICENSE)（`PolyForm-Noncommercial-1.0.0`）。源码可见，使用、修改与再分发须符合许可规定的用途限制。商业使用需向上游权利人另行取得授权。

再分发时须随附许可条款或[许可网址](https://polyformproject.org/licenses/noncommercial/1.0.0)，并保留 [NOTICE](NOTICE) 中的原始声明。依赖遵循各自许可，发行包内的 `THIRD-PARTY-LICENSES.txt` 收录相关文本。

```text
Required Notice: Copyright 2026 AFK-in-RL (https://github.com/AFK-in-RL)
```

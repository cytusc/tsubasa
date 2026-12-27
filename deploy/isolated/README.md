# 家里云 perf.9 独立试用

> 以下为已归档的 perf.9 试验记录。正式部署请使用发布包内的 [systemd 指南](../systemd/README.md)。

两个内核源码均使用 cytusc 下的 perf/v310.34-perf.9 分支。将 yamabiko 和 tsubasa 放在同一父目录。在父目录使用 Go 1.27.3 编译。

```bash
export GOWORK="$PWD/yamabiko/go.work.perf9" GOFLAGS=-mod=readonly CGO_ENABLED=0 GOOS=linux
flags="-s -w -X github.com/AFK-in-RL/tsubasa/version.Version=310.34-perf.9"
GOARCH=amd64 go build -trimpath -pgo=off -ldflags="$flags" -o tsubasa-tun ./tsubasa/cmd/tsubasa-tun
GOARCH=arm64 go build -trimpath -pgo=off -ldflags="$flags" -o yamabiko-arm64 ./yamabiko/cmd/yamabiko
```

## 服务端

适用于 IPv4 转发已经开启的 Linux 主机。先确认 UDP 35431、172.31.253.0/30 和 tsup9 未占用。将 server、tsubasa-tun 放在 /opt/tsu-perf9 下，目录和程序权限 0700。uplink 文件一行存放出口网卡名与公网 IPv4，中间用空格分隔。server.env 使用 0600 权限，存放 TSUBASA_PASSWORD 变量，值为本次独立生成的 32 字节随机数的十六进制表示。密钥、节点链接和实际配置均不入库。

将 tsu-perf9.service 安装到 /etc/systemd/system，执行 daemon-reload 和 enable --now。仅将指定公网地址的 UDP 35431 转给独立命名空间。正式 15300 和原有 TUN 保持不变。检查 ip netns exec tsu-perf9 ss -lun 和 systemctl is-active tsu-perf9。停止服务后确认 tsup9 和带 tsu-perf9 标记的 iptables 规则消失。


使用 bash manage install FILE SHA256 UPLINK ENV 可自动执行上述安装，参数为可信的解压后二进制、其 SHA256、网卡配置文件和密钥文件。已部署的隔离实例可直接使用 bash manage status 和 bash manage update FILE SHA256。自动检查进程、隧道和端口，另需从客户端测试 HTTPS。失败时自动恢复，也可执行 bash manage rollback。uninstall 保留配置及凭据，重装前手动移存。不会操作官方服务。

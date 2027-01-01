# CloudflareST

CloudflareST 是一款命令行测速工具，用于比较 Cloudflare 节点的延迟、丢包率和下载速度。项目基于 [XIU2/CloudflareSpeedTest](https://github.com/XIU2/CloudflareSpeedTest) 修改，感谢原作者 [XIU2](https://github.com/XIU2/) 的贡献。

[![Go Version](https://img.shields.io/github/go-mod/go-version/masgzy/CloudflareST.svg?style=flat-square&label=Go&color=00ADD8&logo=go)](https://github.com/masgzy/CloudflareST)
[![Release Version](https://img.shields.io/github/v/release/masgzy/CloudflareST.svg?style=flat-square&label=Release&color=00ADD8&logo=github)](https://github.com/masgzy/CloudflareST/releases/latest)
[![GitHub license](https://img.shields.io/github/license/masgzy/CloudflareST.svg?style=flat-square&label=License&color=00ADD8&logo=github)](https://github.com/masgzy/CloudflareST)
[![GitHub Star](https://img.shields.io/github/stars/masgzy/CloudflareST.svg?style=flat-square&label=Star&color=00ADD8&logo=github)](https://github.com/masgzy/CloudflareST)
[![GitHub Fork](https://img.shields.io/github/forks/masgzy/CloudflareST.svg?style=flat-square&label=Fork&color=00ADD8&logo=github)](https://github.com/masgzy/CloudflareST)

本工具也支持对其他 CDN 或解析到多个 IP 地址的网站进行延迟测速。如需测试下载速度，请自行提供与目标 CDN 或网站匹配的下载地址。

> [!IMPORTANT]
> 使用 Cloudflare CDN 时，请遵守其服务条款。通过 CDN 转发代理流量可能违反相关规定，请自行评估风险。相关讨论：[#382](https://github.com/XIU2/CloudflareSpeedTest/discussions/382)、[#383](https://github.com/XIU2/CloudflareSpeedTest/discussions/383)。


## \# 关于本项目

**项目来源与参考**

- [XIU2/CloudflareSpeedTest](https://github.com/XIU2/CloudflareSpeedTest) — 本项目以其 Go 版本为基础
- [GuangYu-yu/CloudflareST-Rust](https://github.com/GuangYu-yu/CloudflareST-Rust) — 功能与设计参考
- [aspnmy/CloudflareSpeedTest](https://github.com/aspnmy/CloudflareSpeedTest) — 性能对标参考（[#650](https://github.com/XIU2/CloudflareSpeedTest/discussions/650)），无直接代码贡献

> [!NOTE]
> 自 v2.3.5-mod-3.1 起，Go 模块路径已改为 `github.com/masgzy/CloudflareST`。可运行 `go install github.com/masgzy/CloudflareST@latest` 安装，也可从 [GitHub Releases](https://github.com/masgzy/CloudflareST/releases) 下载预编译版本，或克隆仓库后在项目根目录运行 `go build`。

**首次运行与项目维护**

发行版压缩包中包含 `.first_run` 标记文件。程序启动时若在当前目录检测到该文件，会显示原作者署名和声明，然后删除标记文件，后续运行时不再重复显示。

<details>
<summary><strong>AI 辅助开发说明与模型列表（按首次使用顺序排列）</strong></summary>

以下模型曾用于辅助修改代码。所有改动均由项目维护者决定是否采纳，并由维护者测试和合并。

1. GLM-5
2. MiniMax-M2.5
3. MiniMax-M2.7
4. DeepSeek-V4-Pro
5. MiMo-V2.5-Pro
6. MiniMax-M3
7. GLM-5.2
8. GLM-5.3
9. GLM-5.3 Flash
10. GPT 6.3 Astra

部分文档和发行说明由 DeepSeek、MiMo-V2.5-Pro、MiniMax-M3、GLM-5.2、GLM-5.3 和 GLM-5.3 Flash 辅助撰写。

以上信息供使用者了解项目的开发方式，评估是否符合自身需求。

</details>

本项目会不定期跟进 [上游项目](https://github.com/XIU2/CloudflareSpeedTest) 和 [GuangYu-yu/CloudflareST-Rust](https://github.com/GuangYu-yu/CloudflareST-Rust) 的更新，并根据实际需求选择性地同步改动。

****
## \# 快速使用

### 下载与运行

1. 从 [GitHub Releases](https://github.com/masgzy/CloudflareST/releases) 下载与操作系统和处理器架构匹配的压缩包并解压。
2. 在 Windows 上，双击解压目录中的 `cfst.exe`，等待测速完成。Linux 用户可参考下方示例。

<details>
<summary><strong>Linux 下载与运行示例</strong></summary>

****

以下命令仅为示例。请根据 [发行页面](https://github.com/masgzy/CloudflareST/releases) 中的实际版本号和文件名调整命令。

``` yaml
# 如果是第一次使用，则建议创建新文件夹（后续更新时，跳过该步骤）
mkdir cfst

# 进入文件夹（后续更新，只需要从这里重复下面的下载、解压命令即可）
cd cfst

# 下载 CFST 压缩包（自行根据需求替换 URL 中 [版本号] 和 [文件名]）
wget -N https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_amd64.tar.gz
# 校验压缩包完整性（推荐：SHA256SUMS.txt 由 CI 自动生成并随 Release 发布）
wget -N https://github.com/masgzy/CloudflareST/releases/latest/download/SHA256SUMS.txt
sha256sum -c --ignore-missing SHA256SUMS.txt
# 如果你是在国内网络环境中下载，那么请使用下面这几个镜像加速之一：
# wget -N https://wget.la/https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_amd64.tar.gz
# wget -N https://ghfast.top/https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_amd64.tar.gz
# wget -N https://ghproxy.it/https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_amd64.tar.gz
# wget -N https://gh-proxy.org/https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_amd64.tar.gz
# wget -N https://cdn.gh-proxy.org/https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_amd64.tar.gz
# 如果下载失败的话，尝试删除 -N 参数（如果是为了更新，则记得提前删除旧压缩包 rm cfst_linux_amd64.tar.gz ）

# 解压（不需要删除旧文件，会直接覆盖，自行根据需求替换 文件名）
tar -zxf cfst_linux_amd64.tar.gz

# 赋予执行权限
chmod +x cfst

# 运行（不带参数）
./cfst

# 运行（带参数示例）
./cfst -tl 200 -dn 20
```

> 如果平**均延迟非常低**（如 0.xx），则说明 CFST **测速时走了代理**，请先关闭代理软件后再测速。  
> 如果在**路由器**上运行，建议先关闭路由器内的代理（或将其排除），否则测速结果可能会**不准确/无法使用**。

</details>

****

> _在**手机**上独立运行 CFST 测速的简单教程：**[Android](https://github.com/XIU2/CloudflareSpeedTest/discussions/61)、[Android APP](https://github.com/xianshenglu/cloudflare-ip-tester-app)、[IOS](https://github.com/XIU2/CloudflareSpeedTest/discussions/321)**_

> [!NOTE]
> 注意！本软件仅适用于网站，**不支持给使用 UDP 协议的 Cloudflare WARP 优选 IP**，具体见：[#392](https://github.com/XIU2/CloudflareSpeedTest/discussions/392)

### 按平台选择安装包

下载链接统一格式：`https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_系统_架构.tar.gz` 或 `.zip`。可直接运行 `./cfst -v` 让程序自动识别并下载覆盖。

| 系统        | 架构       | 位数   | 文件                                                                                                | 备注                                  |
|-------------|------------|--------|-----------------------------------------------------------------------------------------------------|---------------------------------------|
| macOS       | x86_64     | 64 位  | [cfst_darwin_amd64.zip](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_darwin_amd64.zip)         | 最低要求 macOS 11                     |
| macOS       | ARM v8     | 64 位  | [cfst_darwin_arm64.zip](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_darwin_arm64.zip)         | 最低要求 macOS 11                     |
| macOS       | x86_64     | 64 位  | [cfst_darwin_amd64_old.zip](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_darwin_amd64_old.zip) | 适用于 macOS 10 及旧版本              |
| macOS       | ARM v8     | 64 位  | [cfst_darwin_arm64_old.zip](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_darwin_arm64_old.zip) | 适用于 macOS 10 及旧版本              |
| Linux       | x86        | 32 位  | [cfst_linux_386.tar.gz](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_386.tar.gz)         | 最低要求 Linux 内核 3.2（下同）       |
| Linux       | x86_64     | 64 位  | [cfst_linux_amd64.tar.gz](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_amd64.tar.gz)     | ...                                   |
| Linux       | ARM v8     | 64 位  | [cfst_linux_arm64.tar.gz](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_arm64.tar.gz)     | ARM v8 即 AArch64                     |
| Linux       | ARM v5     | 32 位  | [cfst_linux_armv5.tar.gz](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_armv5.tar.gz)     | ...                                   |
| Linux       | ARM v6     | 32 位  | [cfst_linux_armv6.tar.gz](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_armv6.tar.gz)     | ...                                   |
| Linux       | ARM v7     | 32 位  | [cfst_linux_armv7.tar.gz](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_armv7.tar.gz)     | ...                                   |
| Linux       | Mips       | 32 位  | [cfst_linux_mips.tar.gz](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_mips.tar.gz)       | ...                                   |
| Linux       | Mips       | 64 位  | [cfst_linux_mips64.tar.gz](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_mips64.tar.gz)   | ...                                   |
| Linux       | Mipsle     | 32 位  | [cfst_linux_mipsle.tar.gz](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_mipsle.tar.gz)   | ...                                   |
| Linux       | Mipsle     | 64 位  | [cfst_linux_mips64le.tar.gz](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_linux_mips64le.tar.gz) | ...                                   |
| Windows     | x86        | 32 位  | [cfst_windows_386.zip](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_windows_386.zip)           | 最低要求 Windows 10 + Server 2016     |
| Windows     | x86_64     | 64 位  | [cfst_windows_amd64.zip](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_windows_amd64.zip)       | 最低要求 Windows 10 + Server 2016     |
| Windows     | x86        | 32 位  | [cfst_windows_386_old.zip](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_windows_386_old.zip)   | 适用于 Windows 7/8 + Server 2008/2012 |
| Windows     | x86_64     | 64 位  | [cfst_windows_amd64_old.zip](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_windows_amd64_old.zip) | 适用于 Windows 7/8 + Server 2008/2012 |
| Windows     | ARM v8     | 64 位  | [cfst_windows_arm64.zip](https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_windows_arm64.zip)       | 提供给 ARM 架构的，别下错了          |

### 结果示例

测速完成后，终端默认最多显示 **10 条结果**。下图展示了延迟测速进度条、实时下载速度和结果表格。图中的 IP 地址和测速数据仅供示例。进度条采用 Catppuccin 渐变配色，可随终端主题切换。

![测速结果示例](docs/result_example.png)

下载速度和平均延迟是两个不同的指标。下载速度最快的 IP 不一定延迟最低，请根据使用场景选择。

默认情况下，程序将完整结果保存到当前目录的 `result.csv`。可用文本编辑器或电子表格软件打开，文件格式如下：

```
IP 地址,已发送,已接收,丢包率,平均延迟,下载速度(MB/s),地区码
104.27.200.69,4,4,0.00,146.23,28.64,LAX
```

> [!NOTE]
> 如果下载速度均为 `0.00 MB/s`，请添加 `-debug` 参数查看错误信息，参考下文的[下载测速排查说明](#download-troubleshooting)。
> 可在测速前设置过滤条件，也可在测速后对 CSV 文件中的结果进一步筛选。

****
## \# 测速流程图

**整体流程：**

```mermaid
flowchart TD
    A[启动程序] --> B[参数解析与校验<br/>-tll 钳制 / -tp 自动端口 / -url / -durl 校验]
    B --> C[加载 IP 段数据<br/>-f 文件 / -ip 指定 / 网段=数量采样]
    C --> D[延迟测速<br/>TCPing（默认）或 HTTPing（-httping）]
    D --> E[过滤平均延迟上下限<br/>-tl / -tll]
    E --> F[过滤丢包率<br/>-tlr]
    F --> G{开启 -getcolo<br/>且为 TCPing？}
    G -- 是 --> H[并发 HEAD 请求<br/>补齐机场三字码]
    G -- 否 --> I
    H --> I{-dd 禁用下载测速？}
    I -- 是 --> J[按延迟排序]
    I -- 否 --> K[下载测速（前 -dn 个）<br/>-dt 时长 / -sl 速度下限]
    K --> L[按速度排序<br/>或 -zs 综合排序]
    J --> M[输出：CSV（-o）+ 终端表格（-p）]
    L --> M
```

**单个 IP 的测速时序：**

```mermaid
sequenceDiagram
    participant M as 主流程
    participant W as 测速线程池（-n）
    participant IP as 目标 IP:443
    participant U as 延迟测速地址（-url）
    participant D as 下载测速地址（-durl）

    M->>W: 加载 IP 段并启动并发测速
    loop 每个 IP（默认 4 次）
        W->>IP: TCP SYN（TCPing）
        IP-->>W: SYN/ACK（记录 RTT）
    end
    Note over W,U: HTTPing 模式改为 HEAD -url<br/>并从响应头解析地区码
    W->>W: 过滤：-tl / -tll / -tlr
    alt 开启 -getcolo（仅 TCPing）
        W->>U: HEAD（直连该 IP，不计入测速）
        U-->>W: cf-ray → 机场三字码
    end
    alt 未指定 -dd
        loop 前 -dn 个 IP
            W->>D: GET 下载测速（最长 -dt 秒）
            D-->>W: 数据流 → 平均速度 + 地区码
        end
    end
    W->>M: 排序 → CSV / 终端表格输出
```

****

## \# 进阶使用

不带参数运行 `cfst` 即使用默认设置。运行 `cfst --help` 查看分组帮助、默认值和示例。

### 常用命令

```bash
# 仅测试延迟，不下载
cfst --no-download --max-latency 200

# 指定 IP 文件并保存结果
cfst --ip-file ip.txt --output results.csv

# 筛选下载速度至少为 5 MB/s 的 IP
cfst --max-latency 200 --min-speed 5 --download-count 10
```

### 参数速查

长参数与原参数等价，可混合使用。例如 `cfst -dd -tl 200` 等价于 `cfst --no-download --max-latency 200`。同一参数重复指定时，以最后一次为准。拼写错误时，程序会提示相近的参数名，不会自动执行建议的命令。

#### 输入与采样

| 长参数 | 原参数 | 说明 |
| --- | --- | --- |
| `--ip` | `-ip` | IP 或 CIDR，多个条目用英文逗号分隔 |
| `--ip-file` | `-f` | IP 数据文件；与 `--ip` 合并，命令行条目在前 |
| `--ipv6` | `-ipv6` | 使用 ipv6.txt；显式指定的文件优先 |
| `--sample-count` | `-qn` | 均匀采样的总数量，0 表示使用默认规则 |
| `--all-ipv4` | `-allip` | 测试 IPv4 网段内的所有地址 |

#### 网络与运行控制

| 长参数 | 原参数 | 说明 |
| --- | --- | --- |
| `--port` | `-tp` | 测速端口；HTTP 模式下默认根据协议选择 |
| `--interface` | `-intf` | 绑定网络接口或本地 IP |
| `--fwmark` | `-fwm` | Linux 测速连接的套接字标记（fwmark），默认 0 不设置 |
| `--timeout` | `-timeout` | 程序超时（秒），0 表示不限，不含暂停时间 |

`--fwmark` 仅在 Linux 生效，非 Linux 平台会提示并忽略。取值范围为 uint32（`0`–`4294967295`），支持十六进制；`0` 表示不设置，保留系统默认标记，不保证绕过继承的标记。标记须匹配已有策略路由，程序不会自动配置路由；仅作用于测速连接，不包含版本检查与更新。

Linux 设置非零标记需要 `CAP_NET_ADMIN`，或在 Linux ≥ 5.17 上使用 `CAP_NET_RAW`；权限不足或系统不支持时，程序启动失败并以非零状态退出。请勿为此授予不必要的权限。

```bash
cfst --fwmark 0x100 --no-download
```

#### 延迟测速

| 长参数 | 原参数 | 说明 |
| --- | --- | --- |
| `--concurrency` | `-n` | 延迟测速并发数 |
| `--ping-count` | `-t` | 每个 IP 的延迟测速次数 |
| `--ping-interval` | `-pi` | 同一 IP 的请求间隔（毫秒） |
| `--ping-target` | `-tn` | 达到指定可用 IP 数量后结束延迟测速 |
| `--http-ping` | `-httping` | 使用 HTTP 测量延迟，默认使用 TCP |
| `--ping-url` | `-url` | HTTP 延迟测速和地区码查询地址 |
| `--http-status` | `-httping-code` | 指定一个有效 HTTP 状态码 |
| `--get-colo` | `-getcolo` | 为 TCP 测速结果补充地区码 |

#### 下载测速

| 长参数 | 原参数 | 说明 |
| --- | --- | --- |
| `--download-count` | `-dn` | 下载测速目标数量 |
| `--download-time` | `-dt` | 每个 IP 的最长下载时间（秒） |
| `--download-url` | `-durl` | 下载测速地址，独立于延迟测速地址 |
| `--no-download` | `-dd` | 跳过下载测速，按延迟排序 |

#### 过滤条件

| 长参数 | 原参数 | 说明 |
| --- | --- | --- |
| `--max-latency` | `-tl` | 平均延迟上限（毫秒） |
| `--min-latency` | `-tll` | 平均延迟下限（毫秒） |
| `--max-loss-rate` | `-tlr` | 丢包率上限（0–1），0 表示不允许丢包 |
| `--min-speed` | `-sl` | 下载速度下限（MB/s） |
| `--colo` | `-cfcolo` | 按地区码筛选，多个地区码用英文逗号分隔 |

#### 结果与输出

| 长参数 | 原参数 | 说明 |
| --- | --- | --- |
| `--print-count` | `-p` | 终端显示条数，0 表示不显示结果表 |
| `--output` | `-o` | CSV 文件路径，`--output=` 表示不写文件 |
| `--show-port` | `-sp` | 在结果中显示端口 |
| `--z-score` | `-zs` | 根据下载速度、延迟和丢包率综合排序 |
| `--theme` | `-theme` | 终端主题：auto、mocha、latte |
| `--color` | `-color` | 颜色模式：auto、always、never |

#### 帮助与诊断

| 长参数 | 原参数 | 说明 |
| --- | --- | --- |
| `--help` | `-h` | 显示帮助 |
| `--version` | `-v` | 显示版本并检查更新 |
| `--debug` | `-debug` | 输出调试信息 |

**输入规则**：单独使用 `--ip` 不读取默认文件。与 `--ip-file` 或 `--ipv6` 一起使用时，先处理命令行条目，再处理文件条目，按清理后的文本保序去重。支持端口（如 `192.0.2.1:443`、`[2001:db8::1]:443`）和按网段采样（如 `192.0.2.0/24=10`）。网段单独指定的采样数量优先于 `--sample-count`，后者优先于 `--all-ipv4`。

<details>
<summary>版本检查与自动更新</summary>

运行 `cfst --version` 显示当前版本并检查更新。仅当远端版本较新时才提示更新。直接按回车跳过，输入 `y` 并回车确认。

更新包默认经加速代理下载（更新前会明确提示代理地址；可用环境变量 `CFST_GITHUB_PROXY`更换代理或设 off 直连 GitHub），完整性通过直连 GitHub 获取的 SHA256SUMS 独立校验，校验不匹配一律中止、绝不覆盖本地程序。每次更新会在程序同目录的 `cfst_update.log`留下一行审计记录（时间、版本变更、下载信道、校验方式）。环境变量 `CFST_UPDATE_INSECURE=1` 可跳过校验（不推荐，会在日志中永久留痕），确认后自动从 `https://github.com/masgzy/CloudflareST/releases/latest/download/cfst_系统_架构.<ext>`下载并替换当前二进制（Windows 走 .new + 脚本完成覆盖并自动重启；程序所在目录对其他用户可写时会拒绝自动更新以防篡改，请改为手动下载）。

</details>

### 终端配色

帮助、首次运行声明、测速进度、直角结果表和版本更新共用 [Catppuccin](https://catppuccin.com/palette/) 配色。浅色终端试用 `cfst --theme latte -h`，需要纯文本时使用 `cfst --color never`。CSV 文件始终不带颜色。

`--theme auto` 读取 `COLORFGBG` 的背景色编号（例如 `0;15`）。背景为 7 或 15 时选择 Latte，其余情况或没有提示时使用 Mocha。不会向终端发送背景色查询。手动指定主题优先。

程序分别检测标准输出和标准错误，自动模式按终端能力选择色深，默认重定向时不输出颜色。非空的 `NO_COLOR`、`TERM=dumb` 或 `CLICOLOR=0` 优先禁色，其次采用 `--color never|always`。自动模式下，非空且不为 `0` 的 `FORCE_COLOR` 或 `CLICOLOR_FORCE` 可以开启彩色输出。

配色参考 [catppuccin-cli-skill](https://github.com/masgzy/catppuccin-cli-skill)（CC BY 4.0），使用官方 Go 调色板和 Lip Gloss v1。源码构建需要 Go 1.19 或更高版本。

### 中途停止与暂停

在交互式终端中按 `P` 或 `p` 暂停，再按一次从原进度继续，不用回车。进度条会显示「已暂停 · P 继续」。标准输入或输出被重定向时不会读取快捷键。

暂停后不再发起新的延迟、地区码或下载测速请求。已发出的请求会正常完成，因此进度可能还会变化；当前 IP 的下载测速也会测完。暂停时间不计入 `-timeout`，但单次请求的超时仍然有效。

运行或暂停时按一次 `Ctrl+C` 会停止测速，按原输出设置导出、显示已有结果；再次按 `Ctrl+C` 立即退出。

### 界面解释

以下示例说明延迟测速和下载测速各阶段的计数含义，以及过滤条件如何影响最终结果。

<details>
<summary><code><strong>「 点击展开 查看内容 」</strong></code></summary>

****

> 该示例把常用参数都给加上了，即为：`-tll 40 -tl 150 -sl 1 -dn 5`，最后输出结果如下：

```python
# XIU2/CloudflareSpeedTest vX.X.X

开始延迟测速（模式：TCP, 端口：443, 范围：40 ~ 150 ms, 丢包：1.00)
321 / 321 [-----------------------------------------------------------] 可用: 30
开始下载测速（下限：1.00 MB/s, 数量：5, 队列：10）
3 / 5 [-----------------------------------------↗--------------------]
IP 地址           已发送  已接收  丢包率  平均延迟  下载速度(MB/s)  地区码
XXX.XXX.XXX.XXX   4      4       0.00   83.32     3.66           LAX
XXX.XXX.XXX.XXX   4      4       0.00   107.81    2.49           LAX
XXX.XXX.XXX.XXX   4      3       0.25   149.59    1.04           N/A

完整测速结果已写入 result.csv 文件，可使用记事本/表格软件查看。
按下 回车键 或 Ctrl+C 退出。
```

****

**为什么显示 30 个可用 IP，最终却只有 3 条结果？**

「可用」「队列」和最终结果对应不同的筛选阶段。以上面的 321 个 IP 为例：

1. **延迟测速**：进度条显示 `可用: 30`，表示截至当前已收集到 30 个候选 IP。
2. **条件筛选**：按平均延迟范围（40–150 ms）和丢包率上限过滤后，剩余 10 个 IP。指定 `-dd` 时，程序直接输出这 10 个 IP 的结果。
3. **下载测速**：程序依次测试队列中的 IP。`-dn 5` 表示目标是找到 5 个达标的 IP。若测完 10 个 IP 后，只有 3 个达到 1 MB/s 的下限，最终就只返回这 3 个。

**如何判断下载测速是否仍在进行？**

进度条中的 `3|7` 表示 3 个 IP 达标、7 个未达标或测速失败。即使达标数量没有增加，程序也可能仍在测试队列中的其他 IP。

**如何缩短测速时间？**

设置下载速度下限 `-sl` 后，程序会持续测试，直到找到 `-dn` 指定数量的 IP 或测完队列。若只需测试延迟最低的前 20 个 IP，可移除 `-sl` 并设置 `-dn 20`。

</details>

****

### 使用示例

Windows 要指定参数需要在 CMD 中运行，或者把参数添加到快捷方式目标中。

> [!TIP]
> - 各参数均有**默认值**，当使用默认值时参数可以省略（**按需选择**），参数**不分前后顺序**。  
> - Windows PowerShell：将示例中的 `cfst` 替换为 `.\cfst.exe`。
> - Linux / macOS：在程序所在目录运行时，将 `cfst` 替换为 `./cfst`。

****

#### \# CMD 带参数运行

在 Windows 命令提示符（CMD）中，可按以下步骤运行带参数的命令。

<details>
<summary><code><strong>「 点击展开 查看内容 」</strong></code></summary>

****

很多人打开 CMD 直接就以**绝对路径**运行 CFST 会报错，这是因为默认的 `-f ip.txt` 参数是相对路径，需要指定绝对路径的 ip.txt 才行，但这样毕竟太麻烦了，因此还是建议进入 CFST 程序目录下，以**相对路径**方式运行：

**方式 一**：
1. 打开 CFST 程序所在目录  
2. 空白处按下 <kbd>Shift + 鼠标右键</kbd> 显示右键菜单  
3. 选择 **\[在此处打开命令窗口\]** 来打开 CMD 窗口，此时默认就位于当前目录下  
4. 输入带参数的命令，如：`cfst -tl 200 -dn 20` 即可运行

**方式 二**：
1. 打开 CFST 程序所在目录  
2. 直接在文件夹地址栏中全选(或清空)并输入 `cmd` 回车就能打开 CMD 窗口，此时默认就位于当前目录下  
4. 输入带参数的命令，如：`cfst -tl 200 -dn 20` 即可运行

> 也可在已打开的 CMD 窗口中使用 `cd /d "D:\Program Files\cfst"` 切换到程序目录。

> **提示**：如果用的是 **PowerShell** 只需把命令中的 `cfst.exe` 改为 `.\cfst.exe` 即可。  
> **注意**：在 **PowerShell** 下使用 `-o ""` 会被忽略掉空参数导致报错，可加个空格 `-o " "` 解决

</details>

****

#### \# Windows 快捷方式带参数运行

如果不经常修改运行参数（比如平时都是直接双击运行）的人，建议使用快捷方式，更方便点。

<details>
<summary><code><strong>「 点击展开 查看内容 」</strong></code></summary>

****

右键 `cfst.exe` 文件 - **\[创建快捷方式\]**，然后右键该快捷方式 - **\[属性\]**，修改其**目标**：

``` bash
# 如果要不输出结果文件，那么请加上 -o " "，引号里的是空格（不加空格会导致该空参数被忽略从而报错）。
D:\ABC\cfst\cfst.exe -tl 200 -dn 20 -o " "

# 如果文件路径包含引号，则需要把启动参数放在引号外面，记得引号和 - 之间有空格。
"D:\Program Files\cfst\cfst.exe" -tl 200 -dn 20 -o " "

# 注意！快捷方式 - 起始位置 不能是空的，否则就会因为绝对路径而找不到 ip.txt 文件
```

</details>

****

#### \# IPv4/IPv6

<details>
<summary><code><strong>「 点击展开 查看内容 」</strong></code></summary>

****
``` bash
# 指定自带的 IPv4 数据文件可测速这些 IPv4 地址（-f 默认值就是 ip.txt，所以该参数可省略）
cfst -f ip.txt

# 使用随 release 自带的 Cloudflare 官方 IPv4 段（cf.txt 由 actions 工作流在 build 时从 https://www.cloudflare.com/ips-v4/ 拉取）
cfst -f cf.txt

# 测速 Cloudflare 官方 IPv6 段
cfst -f cf6.txt

# 指定自带的 IPv6 数据文件可测速这些 IPv6 地址
cfst -f ipv6.txt
cfst -ipv6

# 也可以直接通过参数指定要测速的 IP（支持指定端口）
cfst -ip 1.1.1.1,2606:4700::/32
cfst -ip 1.1.1.1:443,2.2.2.0/24:8443

# 支持对网段指定采样数量（均匀分区间随机采样，结果不重复），搭配 -tn 提前结束延迟测速更高效
cfst -ip 2606:4700::/48=1000 -tn 300
cfst -ip 104.16.0.0/24=50,[2606:4700::/32]:443=200

# 或用 -qn 直接指定总测速数量（在所有 IP 段间尽量平均分配，IPv4/IPv6 均支持）
cfst -qn 2000 -tn 300
cfst -ipv6 -qn 500 -tn 50

# IP 数据文件（-f）同样支持端口、「网段=数量」写法，以及 # 与 // 开头的注释行；重复的 IP 段会自动去重
```

> `cf.txt` / `cf6.txt` 在每次 GitHub Actions 构建时从 `https://www.cloudflare.com/ips-v4/` 和 `https://www.cloudflare.com/ips-v6/` 拉取，随 release 资源一起发布；旧版 `-cfips` 及其子命令已移除。

> 测速 IPv6 时，可能会注意到每次测速数量都不一样，了解原因： [#120](https://github.com/XIU2/CloudflareSpeedTest/issues/120)  
> IPv6 地址空间较大，且许多网段尚未启用。随附的 `ipv6.txt` 仅包含部分网段，可按需增删。ASN 数据来源：[bgp.he.net](https://bgp.he.net/AS13335#_prefixes6)。

</details>

****

#### \# HTTPing

<details>
<summary><code><strong>「 点击展开 查看内容 」</strong></code></summary>

****

目前有两种延迟测速模式，分别为 **TCP 协议、HTTP 协议**。  
TCP 协议耗时更短、消耗资源更少，超时时间为 1 秒，该协议为默认模式。  
HTTP 协议适用于快速测试某域名指向某 IP 时是否可以访问，超时时间为 2 秒。  
同一个 IP，各协议去 Ping 得到的延迟一般为：**ICMP < TCP < HTTP**，越靠右对丢包等网络波动越敏感。

> 注意：HTTPing 本质上也算一种**网络扫描**行为，因此如果你在服务器上面运行，需要**降低并发**(`-n`)，否则可能会被一些严格的商家暂停服务。如果你遇到 HTTPing 首次测速可用 IP 数量正常，后续测速越来越少甚至直接为 0，但停一段时间后又恢复了的情况，那么也可能是被 运营商、Cloudflare CDN 认为你在网络扫描而**触发临时限制机制**，因此才会过一会儿就恢复了，建议**降低并发**(`-n`)减少这种情况的发生。

> 另外，本软件 HTTPing 仅获取**响应头(response headers)**，并不获取正文内容（即 URL 文件大小不影响 HTTPing 测试，但如果你还要下载测速的话，那么还是需要一个大文件的），类似于 curl -i 功能。

> 另外，HTTPing 过程中，软件会从 HTTP 响应头中获取该 IP 当前地区码（支持 Cloudflare、AWS CloudFront、Fastly、Gcore、CDN77、Bunny 等 CDN）并显示出来，而 TCPing 过程中无法这样做（但 下载测速 时也会这样做来获取地区码，毕竟下载测速也是个 HTTP 链接）

``` bash
# 只需加上 -httping 参数即可切换到 HTTP 协议延迟测速模式
cfst -httping

# 软件会根据访问时网页返回的有效 HTTP 状态码来判断可用性（当然超时也算），默认对返回 200 301 302 这三个 HTTP 状态码的视为有效，可以手动指定认为有效的 HTTP 状态码，但只能指定一个（你需要提前确定测试地址正常情况下会返回哪个状态码）
cfst -httping -httping-code 200

# 通过 -url 参数来指定 HTTPing 测试地址（可以是任意网页 URL，不局限于具体文件地址）
cfst -httping -url https://cf.xiu2.xyz/url
# 如果你要 HTTPing 测试其他网站/CDN，那么指定一个该网站/使用该 CDN 的地址（因为软件默认地址是 Cloudflare 的，只能用于测试 Cloudflare 的 IP）

# 注意：如果测速地址为 HTTP 协议，记得加上 -tp 80（这个参数会影响 延迟测速/下载测速 时使用的端口）
# 同理，如果要测速 80 端口，HTTPing 模式需要加上 -url 参数指定一个 http:// 协议的地址（且该地址不会强制重定向至 HTTPS），
# 下载测速需要加上 -durl 参数指定一个 http:// 协议的大文件地址；如果是非 80 443 端口，需要确定该测速地址是否支持通过该端口访问。
cfst -httping -tp 80 -url http://cdn.cloudflare.steamstatic.com/steam/apps/5952/movie_max.webm
```

</details>

****

#### \# 匹配指定地区

<details>
<summary><code><strong>「 点击展开 查看内容 」</strong></code></summary>

****

Cloudflare CDN 使用 Anycast（任播）技术。同一个 IP 地址可以由多个节点提供服务，实际访问的节点和网络路径可能随所在地区、运营商和时间变化。

> **地区筛选只能从当前网络可访问的节点中选择，不能指定路由。** 即使目标地区设有节点，测速结果也可能不包含该地区的 IP。

可通过[多地区延迟测试](https://ping.sx/ping?t=104.16.123.96)比较不同网络访问同一 IP 的延迟。

在线 IP 归属地查询通常无法确定本次请求实际到达的 Anycast 节点。

程序从 HTTP 响应头中提取地区码。对于 Cloudflare，也可访问 `http://CloudflareIP/cdn-cgi/trace` 查看实际节点的地区码，其中 `CloudflareIP` 需替换为待测 IP 地址。

> 该功能支持 **Cloudflare、AWS CloudFront、Fastly、Gcore、CDN77、Bunny** 等 CDN。  
> 但注意，不是所有 CDN 都支持 Anycast 技术的，很多 CDN 会限制一个网站能使用的 IP 范围。

> 其中 **Cloudflare、AWS CloudFront、Fastly** 都使用的是 **`IATA 三字机场地区码`**，如：HKG,LAX  
> 而 **CDN77、Bunny** 使用的是 **`二字国家/区域码`**，如：US,CN  
> **Gcore** 则使用的是 **`二字城市码`**，如：FR,AM  
> 使用 `-cfcolo` 时，请根据目标 CDN 选择对应的地区码格式。

> **注意**：如果你要用于筛选 AWS CloudFront CDN 地区，那么要通过 `-url` 参数指定一个使用 AWS CloudFront CDN 的下载测速地址（因为软件默认下载测速地址是 Cloudflare CDN 的），另外有时候 HTTPing 模式测速一些 AWS CloudFront 地址会返回 403 错误，这种情况下需要加上 `-httping-code 403` 才能正确获取地区码。

``` bash
# 指定地区名后，延迟测速后得到的结果就都是指定地区的 IP 了（如果没有指定 -dd 的话则会继续进行下载测速）
# 如果延迟测速后结果为 0，则说明没有找到任何一个（未超时可用的）指定地区的 IP。
# 节点地区名为当地 IATA 机场地区码或国家/城市码，指定多个时用英文逗号分隔，v2.2.3 版本后支持小写

cfst -httping -cfcolo HKG,KHH,NRT,LAX,SEA,SJC,FRA,MAD

# HTTPing 模式下，软件是在延迟测速时通过 HTTP 响应头获得该 IP 的实际地区码并直接过滤

# v2.3.5-mod-3.4 起 TCPing 模式同样可用：会自动启用 [-getcolo]，
# 测速结束后对结果逐个发起轻量 HEAD 请求获取地区码（不计入测速结果），再按 -cfcolo 过滤
# （地区码获取失败的 N/A 结果会被移除；也可以显式指定 -getcolo 开启）
cfst -cfcolo HKG
cfst -cfcolo HKG,SJC -getcolo -dd

# 另外，HTTPing 过程中，软件会从 HTTP 响应头中获取该 IP 当前地区码（支持 Cloudflare、AWS CloudFront、Fastly、Gcore、CDN77、Bunny 等 CDN）并显示出来，而 TCPing 过程中无法这样做（但 下载测速 时也会这样做来获取地区码，毕竟下载测速也是个 HTTP 链接）
```

> **`IATA 三字机场地区码`**，可见：https://www.cloudflarestatus.com/  
> **`二字国家码`**，可见：[https://zh.wikipedia.org/wiki/ISO_3166-1二位字母代码#正式分配代码](https://zh.wikipedia.org/wiki/ISO_3166-1%E4%BA%8C%E4%BD%8D%E5%AD%97%E6%AF%8D%E4%BB%A3%E7%A0%81#%E6%AD%A3%E5%BC%8F%E5%88%86%E9%85%8D%E4%BB%A3%E7%A0%81)

</details>

****

#### \# 文件相对/绝对路径

<details>
<summary><code><strong>「 点击展开 查看内容 」</strong></code></summary>

****

``` bash
# 指定 IPv4 数据文件，不显示结果直接退出，输出结果到文件（-p 值为 0）
cfst -f 1.txt -p 0 -dd

# 指定 IPv4 数据文件，不输出结果到文件，直接显示结果（-p 值为 10 条，-o 值为空但引号不能少）
cfst -f 2.txt -o "" -p 10 -dd

# 指定 IPv4 数据文件 及 输出结果到文件（相对路径，即当前目录下，如含空格请加上引号）
cfst -f 3.txt -o result.txt -dd


# 指定 IPv4 数据文件 及 输出结果到文件（相对路径，即当前目录内的 abc 文件夹下，如含空格请加上引号）
# Linux（CFST 程序所在目录内的 abc 文件夹下）
./cfst -f abc/3.txt -o abc/result.txt -dd

# Windows（注意是反斜杠）
cfst -f abc\3.txt -o abc\result.txt -dd


# 指定 IPv4 数据文件 及 输出结果到文件（绝对路径，即 C:\abc\ 目录下，如含空格请加上引号）
# Linux（/abc/ 目录下）
./cfst -f /abc/4.txt -o /abc/result.csv -dd

# Windows（注意是反斜杠）
cfst -f C:\abc\4.txt -o C:\abc\result.csv -dd


# 如果要以【绝对路径】运行 CFST，那么 -f / -o 参数中的文件名也必须是【绝对路径】，否则会报错找不到文件！
# Linux（/abc/ 目录下）
/abc/cfst -f /abc/4.txt -o /abc/result.csv -dd

# Windows（注意是反斜杠）
C:\abc\cfst.exe -f C:\abc\4.txt -o C:\abc\result.csv -dd
```
</details>

****

#### \# 测速其他端口

<details>
<summary><code><strong>「 点击展开 查看内容 」</strong></code></summary>

****

``` bash
# 如果你想要测速非默认 443 的其他端口，则需要通过 -tp 参数指定（该参数会影响 延迟测速/下载测速 时使用的端口）

# 如果要延迟测速 80 端口+下载测速（如果 -dd 禁用了下载测速则不需要），那么还需要指定 http:// 协议的下载测速地址才行（且该地址不会强制重定向至 HTTPS，因为那样就变成 443 端口了）
cfst -tp 80 -url http://cdn.cloudflare.steamstatic.com/steam/apps/5952/movie_max.webm

# 如果是非 80 443 的其他端口，那么需要确定你使用的下载测速地址是否支持通过该非标端口访问。

# 也可以针对单个 IP 直接指定端口（不需要 -tp），格式见"单独对一个或多个 IP 测速"章节
./cfst -ip 104.248.145.216:6666
```

</details>

****

#### \# 自定义测速地址

<details>
<summary><code><strong>「 点击展开 查看内容 」</strong></code></summary>

****

``` bash
# 该参数适用于下载测速 及 HTTP 协议的延迟测速，对于后者该地址可以是任意网页 URL（不局限于具体文件地址）

# 地址要求：可以直接下载、文件大小超过 200MB、用的是 Cloudflare CDN
cfst -url https://cf.xiu2.xyz/url

# 注意：如果测速地址为 HTTP 协议（该地址不能强制重定向至 HTTPS），记得加上 -tp 80（这个参数会影响 延迟测速/下载测速 时使用的端口），如果是非 80 443 端口，那么需要确定下载测速地址是否支持通过该端口访问。
cfst -tp 80 -url http://cdn.cloudflare.steamstatic.com/steam/apps/5952/movie_max.webm
```

</details>

****

#### \# 自定义测速条件（指定 延迟/丢包/下载速度 的目标范围）

<details>
<summary><code><strong>「 点击展开 查看内容 」</strong></code></summary>

****

> 注意：延迟测速进度条右边的**可用数量**，仅指延迟测速过程中**未超时的 IP 数量**，和延迟上下限条件无关。

- 仅指定 **[平均延迟上限]** 条件

``` bash
# 平均延迟上限：200 ms，下载速度下限：0 MB/s
# 即找到平均延迟低于 200 ms 的 IP，然后再按延迟从低到高进行 10 次下载测速
cfst -tl 200
```

> 如果**没有找到一个满足延迟**条件的 IP，那么不会输出任何内容。

****

- 仅指定 **[平均延迟上限]** 条件，且**只延迟测速，不下载测速**

``` bash
# 平均延迟上限：200 ms，下载速度下限：0 MB/s，数量：不知道多少 个
# 即只输出低于 200ms 的 IP，且不再下载测速（因为不再下载测速，所以 -dn 参数就无效了）
cfst -tl 200 -dd
```

- 仅指定 **[丢包几率上限]** 条件

``` bash
# 丢包几率上限：0.25
# 即找到丢包率低于等于 0.25 的 IP，范围 0.00~1.00，如果 -tlr 0 则代表过滤掉任何丢包的 IP
cfst -tlr 0.25
```

****

- 仅指定 **[下载速度下限]** 条件

``` bash
# 平均延迟上限：9999 ms，下载速度下限：5 MB/s，数量：10 个（可选）
# 即需要找到 10 个平均延迟低于 9999 ms 且下载速度高于 5 MB/s 的 IP 才会停止测速
cfst -sl 5 -dn 10
```

> 如果没有 IP 达到下载速度下限，可添加 `-debug` 查看各 IP 的实测速度，再调整 `-sl`。同时设置平均延迟上限 `-tl` 可缩小下载测速的候选范围。

****

- 同时指定 **[平均延迟上限] + [下载速度下限]** 条件

``` bash
# 平均延迟上限、下载速度下限均支持小数（如 -sl 0.5）
# 平均延迟上限：200 ms，下载速度下限：5.6 MB/s，数量：10 个（可选）
# 即需要找到 10 个平均延迟低于 200 ms 且下载速度高于 5 .6MB/s 的 IP 才会停止测速
cfst -tl 200 -sl 5.6 -dn 10
```

> 建议先按默认设置测速，了解当前网络的延迟和下载速度，再设置过滤条件。`-sl 0.01` 可过滤下载速度低于 0.01 MB/s 的结果，但不能据此判断 IP 的用途。

****

正常完成测速时，程序按以下规则筛选结果：

| 条件 | 返回的结果 |
| --- | --- |
| 没有 IP 通过延迟和丢包率筛选 | 跳过下载测速，结果为空。`-debug` 不会取消这一筛选。 |
| 指定 `-dd` | 仅返回通过筛选的延迟测速结果。 |
| 未设置下载速度下限 | 保留通过前序筛选的所有 IP，包括未进行下载测速的 IP。 |
| 设置了 `-sl` 且有 IP 达标 | 仅返回达到下载速度下限的 IP。 |
| 设置了 `-sl` 但没有 IP 达标 | 默认结果为空；启用 `-debug` 时，返回下载测速前的候选列表及已测得的速度。 |

</details>

****

#### \# 单独对一个或多个 IP 测速

<details>
<summary><code><strong>「 点击展开 查看内容 」</strong></code></summary>

****

**方式 一**：
直接通过参数指定要测速的 IP 段数据。
``` bash
# 先进入 CFST 所在目录，然后运行：
# Windows 系统（在 CMD 中运行）
cfst -ip 1.1.1.1,2.2.2.2/24,2606:4700::/32

# Linux 系统
./cfst -ip 1.1.1.1,2.2.2.2/24,2606:4700::/32

# 指定端口测速（端口会覆盖全局 -tp 参数，仅对当前 IP 生效）
# IPv4 单个 IP 指定端口 → 直接 IP:端口，不要带 /32
./cfst -ip 104.248.145.216:6666

# IPv4 网段指定端口 → 网段:端口
./cfst -ip 1.1.1.0/24:6666

# 混合指定（未指定端口的 IP 使用 -tp 全局端口）
./cfst -ip 1.1.1.1:8080,2.2.2.2/24,2606:4700::/32

# IPv6 指定端口 → 必须用 [] 包裹地址
./cfst -ip [2606:4700::/32]:443
```

> **端口指定规则**：
> - **单个 IPv4**：`IP:端口`，例如 `1.1.1.1:443`，**不要**带 `/32`
> - **IPv4 网段**：`网段:端口`，例如 `1.1.1.0/24:443`
> - **单个 IPv6**：`[IPv6地址]:端口`，例如 `[::1]:443`
> - **IPv6 网段**：`[IPv6网段]:端口`，例如 `[2606:4700::/32]:443`
> - 不指定端口时使用全局 `-tp` 参数（默认 443）

****

**方式 二**：
或者把这些 IP 按如下格式写入到任意文本文件中，例如：`1.txt`

```
1.1.1.1
1.1.1.200
1.0.0.1/24
2606:4700::/32
# 文件中也支持端口：IP:端口 或 网段:端口
1.1.1.1:8080
1.0.0.0/24:6666
```

> 单个 IP 的话可以省略 `/32` 子网掩码了（即 `1.1.1.1`等同于 `1.1.1.1/32`）。  
> 子网掩码 `/24` 指的是这个 IP 最后一段，即 `1.0.0.1~1.0.0.255`。


然后运行 CFST 时加上启动参数 `-f 1.txt` 来指定 IP 段数据文件。

``` bash
# 先进入 CFST 所在目录，然后运行：
# Windows 系统（在 CMD 中运行）
cfst -f 1.txt

# Linux 系统
./cfst -f 1.txt

# 对于 1.0.0.1/24 这样的 IP 段只会随机最后一段（1.0.0.1~255），如果要测速该 IP 段中的所有 IP，请加上 -allip 参数。
```

> **时区说明**：程序所有时间输出默认使用**系统本地时区**，无需额外配置。

</details>

****

<a id="download-troubleshooting"></a>

#### \# 下载测速都是 0.00 ？

<details>
<summary><code><strong>「 点击展开 查看内容 」</strong></code></summary>

****
**测速原理**

下载测速时，程序连接待测 IP，同时保留下载地址中的域名。TCP 连接成功并不代表该 IP 能为指定域名提供下载服务。

如果所有结果均为 `0.00 MB/s`，请先确认未使用 `-dd` 禁用下载测速，再在原命令末尾添加 `-debug` 并重新运行。根据输出中的错误信息排查：

| 错误信息 | 含义与排查建议 |
| --- | --- |
| `connection reset by peer` | 连接被重置。检查服务器和网络状态，仅凭此错误无法确定重置原因。 |
| HTTP `403` 或 `404` | `403` 表示服务器拒绝访问，`404` 表示未找到请求的资源。请检查下载地址及访问权限。 |
| `context deadline exceeded` | 请求超时。检查网络连接以及 `-dt` 设置的下载测速时长。 |
| `tls: handshake failure` 或 `tls: failed to verify certificate` | TLS 握手或证书验证失败。请确认目标 IP 支持下载地址中的域名，并查看后续错误信息。 |
| `certificate is valid for …, not …` | 服务器证书与下载地址的域名不匹配。请核对域名和目标 IP。 |
| `certificate has expired or is not yet valid` | 证书已过期或尚未生效。请检查系统时间和证书有效期。 |
| `certificate signed by unknown authority` | 系统无法验证证书的信任链。请检查本地根证书和服务端证书链。Termux 用户可参考 [上游讨论 #61](https://github.com/XIU2/CloudflareSpeedTest/discussions/61)。 |

**进一步排查**

每次只更改一个条件，便于比较结果：

1. **下载地址**：保持待测 IP 不变，使用 `-durl` 更换同一 CDN 上的下载地址。不同地区的地址可用性可能不同，可参考 [上游讨论 #490](https://github.com/XIU2/CloudflareSpeedTest/discussions/490) 中的示例和自建方法。
2. **待测 IP**：保持下载地址不变，改用同一 CDN 的其他 IP，检查问题是否仅出现在特定 IP 上。
3. **网络环境**：使用相同命令，分别在宽带和移动网络下测试。使用移动网络时请留意流量消耗。

若问题仍未解决，请在反馈时附上运行命令和调试输出，并先隐去敏感信息。

****

</details>

****

#### \# 通过本地 DNS 配置多个域名

如需为多个使用 Cloudflare CDN 的网站指定 IP，可通过本地 DNS 服务集中管理解析规则，无需逐个修改 `hosts` 文件。相关讨论：[上游问题 #8](https://github.com/XIU2/CloudflareSpeedTest/issues/8)、[本地解析配置](https://github.com/XIU2/CloudflareSpeedTest/discussions/71)、[自定义 DNS 解析](https://github.com/XIU2/CloudflareSpeedTest/discussions/317)。

****

#### \# 自动更新 Hosts

考虑到很多人获得最快 Cloudflare CDN IP 后，需要替换 Hosts 文件中的 IP。

可以看这个 [**Issues**](https://github.com/XIU2/CloudflareSpeedTest/discussions/312) 获取 **Windows/Linux 自动更新 Hosts 脚本**！

****

## 系统调优建议

在大量 IP 并发测速时，操作系统可能会因 `TIME_WAIT` 套接字堆积或端口耗尽而影响测速准确性。本项目已内置 `SO_LINGER(0)` 机制（close 时发送 RST 而非 FIN，跳过 TIME_WAIT），但以下系统级调优可进一步提升高并发场景下的稳定性：

<details>
<summary><code><strong>「 点击展开 Windows 系统调优 」</strong></code></summary>

****

Windows 默认的 `TIME_WAIT` 时长为 **120 秒**（比 Linux 的 60 秒更长），且默认端口范围较小，高并发测速时容易出现端口耗尽。

**以管理员身份运行 PowerShell，执行以下命令：**

```powershell
# 缩短 TIME_WAIT 时长为 30 秒（默认 120 秒）
Set-ItemProperty -Path "HKLM:\SYSTEM\CurrentControlSet\Services\Tcpip\Parameters" -Name "TcpTimedWaitDelay" -Value 30

# 增大可用端口范围（默认 49152~65535，扩大到 10000~65535）
Set-ItemProperty -Path "HKLM:\SYSTEM\CurrentControlSet\Services\Tcpip\Parameters" -Name "MaxUserPort" -Value 65534

# 启用严格 TIME_WAIT 序列号检查（安全加固）
Set-ItemProperty -Path "HKLM:\SYSTEM\CurrentControlSet\Services\Tcpip\Parameters" -Name "StrictTimeWaitSeqCheck" -Value 1
```

修改后需要 **重启计算机** 生效。

> **注意**：本项目已内置 `SO_LINGER(0)` 处理 TIME_WAIT，上述注册表调整为额外保险措施。如果测速后 IP 数量正常，则无需调整。

</details>

<details>
<summary><code><strong>「 点击展开 Linux 系统调优 」</strong></code></summary>

****

Linux 默认的 `TIME_WAIT` 时长为 **60 秒**，可通过以下命令临时调整：

```bash
# 启用 TIME_WAIT 端口复用（推荐）
sysctl -w net.ipv4.tcp_tw_reuse=1

# 增大文件描述符上限（高并发需要）
ulimit -n 65535

# 查看当前 TIME_WAIT 数量
ss -s | grep TIME-WAIT
```

如需永久生效，将配置写入 `/etc/sysctl.conf`：

```ini
net.ipv4.tcp_tw_reuse = 1
```

然后执行 `sysctl -p` 使配置生效。

> **注意**：不要设置 `tcp_tw_recycle=1`（已在 Linux 4.12+ 中移除，且在 NAT 环境下会导致丢包）。

</details>

<details>
<summary><code><strong>「 点击展开 macOS 系统调优 」</strong></code></summary>

****

macOS 默认文件描述符上限较低，高并发测速时可能成为瓶颈。

```bash
# 查看当前文件描述符上限
ulimit -n

# 临时提升文件描述符上限
ulimit -n 65535
```

如需永久生效，在 `~/.zshrc`（或 `~/.bash_profile`）中添加：

```bash
ulimit -n 65535
```

> **注意**：macOS 的 `TIME_WAIT` 行为由内核管理，通常不需要额外调整。本项目已内置 `SO_LINGER(0)` 机制处理 TIME_WAIT。

</details>

### 测速注意事项

- **`-pi` 参数**：如果测速完成后发现部分 IP 的 443 端口不可用（超时/连接被拒），可能是测速频率过高触发了服务端防护。此时可使用 `-pi 200`（每次 ping 间隔 200ms）增加间隔，但这会显著增加测速耗时。

- **Cloudflare 防护**：测速完成后请尽快使用结果 IP，若访问时 443 端口超时，可能是触发了 Cloudflare 的防护机制。建议：
  - 降低并发数（如 `-n 200`）
  - 增加 ping 间隔（如 `-pi 200`）
  - 等待 5-10 分钟后重试

****

## 问题反馈

提交反馈前，请先搜索本仓库的 [Issues](https://github.com/masgzy/CloudflareST/issues)，包括[已关闭的问题](https://github.com/masgzy/CloudflareST/issues?q=is%3Aissue+is%3Aclosed)。

- **报告问题或提出功能建议**：如无相同记录，请[新建 Issue](https://github.com/masgzy/CloudflareST/issues/new)。报告问题时，请注明程序版本、操作系统、复现步骤、预期结果和实际结果。
- **反馈上游版本的问题**：请前往 [XIU2/CloudflareSpeedTest Issues](https://github.com/XIU2/CloudflareSpeedTest/issues)。
- **交流使用经验或讨论其他话题**：请前往 [Discussions](https://github.com/masgzy/CloudflareST/discussions)。

****

## 致谢

感谢 [Spedoske/CloudflareScanner](https://github.com/Spedoske/CloudflareScanner) 为上游项目提供基础。上游项目在此基础上重构了代码，并根据用户反馈持续改进功能、修复问题。

****

## 手动编译

<details>
<summary><code><strong>「 点击展开 查看内容 」</strong></code></summary>

****

在项目根目录运行以下命令，通过 `-ldflags` 将版本号写入 `main.version`。示例版本号为 `v1.0.0`：

```bash
go build -trimpath -ldflags "-s -w -X main.version=v1.0.0"
# 默认构建目标为当前操作系统和处理器架构。
```

如需交叉编译，请通过 `GOOS` 和 `GOARCH` 分别指定目标操作系统和处理器架构。

例如，在 Windows 上为 Linux（amd64）构建可执行文件：

```bat
SET GOOS=linux
SET GOARCH=amd64
go build -trimpath -ldflags "-s -w -X main.version=v1.0.0"
```

例如在 Linux 系统下编译一个适用于 **Windows 系统 amd 架构 32 位**的二进制程序：

```bash
GOOS=windows
GOARCH=386
go build -trimpath -ldflags "-s -w -X main.version=v1.0.0"
```

> 可以运行 `go tool dist list` 来查看当前 Go 版本支持编译哪些组合。

****

批量构建时，可先将版本号保存到变量中，再在各条构建命令中引用该变量。
同时，批量编译的话，还需要分开放到不同文件夹才行（或者文件名不同），需要加上 `-o` 参数指定。

```bat
:: Windows 系统下是这样：
SET version=v1.0.0
SET GOOS=linux
SET GOARCH=amd64
go build -o Releases\cfst_linux_amd64\cfst -ldflags "-s -w -X main.version=%version%"
```

```bash
# Linux 系统下是这样：
version=v1.0.0
GOOS=windows
GOARCH=386
go build -o Releases/cfst_windows_386/cfst.exe -ldflags "-s -w -X main.version=${version}"
```

</details>

****

## 开发计划

尚未实现的功能与优化统一记录在 [TODO.md](TODO.md)（如 ICMP Ping、CIDR 默认均匀采样、下载速度中位数-MAD 加权等），欢迎按需取用 / 提 PR。已完成的功能不再列为待办。

****

## License

The GPL-3.0 License.

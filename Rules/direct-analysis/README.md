# Direct GeoIP Analysis

独立分析生成后的 `Direct.txt` 与 `GeoIP/cn-private.mmdb` 的匹配关系。只生成报告，不修改正式规则和工作流。

## 运行

在仓库根目录执行：

```sh
cd Rules/direct-analysis
go run . -input ../Direct.txt -custom ../data/direct.txt -mmdb ../../GeoIP/cn-private.mmdb -output report
```

如果有已知子域名清单（每行一个完整域名），可传入：

```sh
go run . -subdomains subdomains.txt
```

可选参数：

- `-workers 32`：并发 DNS 查询数。
- `-timeout 5s`：单个主机名 DNS 超时时间。
- `-input`：待分析的 Direct.txt。
- `-custom`：自定义直连规则文件。这些规则及被自定义 DOMAIN-SUFFIX 覆盖的规则会受到保护。
- `-subdomains`：已知子域名清单，用于补充 DOMAIN-SUFFIX 的样本。
- `-mmdb`：CN GeoIP 数据库。
- `-output`：报告输出目录。

## 输出

| 文件 | 内容 |
|---|---|
| `summary.md` | 分类数量汇总 |
| `direct-analysis.csv` | 每条规则、DNS 样本、IP 和数据库匹配详情 |
| `direct-candidates.txt` | 精确 DOMAIN 且本次所有解析 IP 均命中 CN 的候选规则 |
| `direct-review.txt` | 其余规则，供继续审核 |

## 分类

| 状态 | 含义 |
|---|---|
| `CN_CANDIDATE` | 精确 DOMAIN 本次解析出的所有 IP 均在数据库中标记为 CN |
| `NOT_IN_CN_DB` | 至少一个 IP 未命中 CN 数据库；不等于已证明该 IP 在中国境外 |
| `MIXED` | 同时存在 CN 与非 CN 数据库记录（包括未命中数据库）或 PRIVATE |
| `PRIVATE_ONLY` | 所有解析 IP 均标记为 PRIVATE |
| `DNS_FAILED` | 没有成功解析到可用 IP |
| `SUFFIX_REVIEW` | DOMAIN-SUFFIX。即使采样子域名全部命中 CN，也不会列入候选删除文件 |
| `CUSTOM_PROTECTED` | 自定义规则或被自定义 DOMAIN-SUFFIX 覆盖的规则，不参与候选精简 |

## 判断边界

- `cn-private.mmdb` 是中国 IP 与 PRIVATE 地址库，不是完整全球国家数据库。IP 未命中只能说明数据库中没有该记录，不能断言它属于海外。
- `CN_CANDIDATE` 只代表当前 DNS 观察结果，不证明域名永远只使用中国 IP。CDN、地域 DNS、轮询和地址变化都可能改变结果。
- DOMAIN-SUFFIX 会匹配任意子域名。只查询根域名无法代表整个后缀；子域名清单也只是有限样本，因此始终标记为 `SUFFIX_REVIEW`。
- DNS 查询会跟随解析链得到最终 A/AAAA 地址；结果受当前运行环境的 DNS、地域和时间影响。
- 自定义规则默认从 `Rules/data/direct.txt` 读取并保护。
- 只分析 DOMAIN 和 DOMAIN-SUFFIX；其他规则类型不参与本工具的 DNS 分析。
- `direct-candidates.txt` 仅供人工审核，不会自动覆盖或删除正式规则。

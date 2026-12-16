# Direct GeoIP Analysis

独立分析 Direct.txt 中的域名规则与 `cn-private.mmdb` 的解析结果关系。该工具只生成 CSV 报告，不修改正式规则。

## 运行

在仓库根目录执行：

```sh
cd Rules/direct-analysis
go run . -input ../Direct.txt -mmdb ../../GeoIP/cn-private.mmdb -output direct-analysis.csv
```

可选参数：

- `-workers 32`：并发 DNS 查询数。
- `-timeout 5s`：单个域名 DNS 超时时间。

## 分类

| 状态 | 含义 |
|---|---|
| `CN_CANDIDATE` | DOMAIN 当前解析到的所有 IP 均被数据库标记为 CN，只是候选精简项，不代表可直接删除 |
| `NON_CN` | DOMAIN 解析结果均未标记为 CN，应保留进一步评估 |
| `MIXED` | 同时存在 CN 与非 CN 或无 GeoIP 记录的 IP，应保留 |
| `DNS_FAILED` | DNS 查询失败或没有可用 GeoIP 记录 |
| `SUFFIX_REVIEW` | DOMAIN-SUFFIX。只查询后缀根域名，不能代表所有子域名，因此不自动判定可删除 |

工具会查询 A、AAAA 记录，DNS 库返回的地址已包含 CNAME 解析后的最终地址。DNS 结果受地域、解析器和时间影响，报告只代表本次查询观察结果。

## 边界

- 只分析 `DOMAIN` 和 `DOMAIN-SUFFIX`；其他规则类型不参与 DNS 分析。
- 不会自动删除任何规则。
- 当前输入是生成后的 Direct.txt，因此无法可靠还原每条规则来自哪个源；自定义规则与外部源规则会一起进入报告。
- 分析数据库应与客户端实际用于 `GEOIP,CN` 的数据库一致，否则结果不能证明客户端会命中。
- 对 DOMAIN-SUFFIX，不能仅凭根域名 IP 归属推断整个后缀空间。

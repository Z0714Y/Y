# Direct GeoIP Analysis

独立分析 Direct.txt 中的域名规则与 cn-private.mmdb 的覆盖关系。

本目录用于分析，不参与正式规则生成，也不修改 Rules/Direct.txt。

分析范围：
- 外部直连源生成的 DOMAIN 和 DOMAIN-SUFFIX 规则。
- 使用 GeoIP 数据库判断 DNS 解析结果的国家归属。
- 区分 CN、非 CN、混合和无法判断的结果。
- DOMAIN-SUFFIX 需要保守处理，不能仅凭根域名解析结果判定可删除。

自定义直连规则不自动删除。分析结果仅作为人工审核依据。

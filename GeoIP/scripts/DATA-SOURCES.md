# Data Sources and Licenses

This file records the upstream sources referenced by `config.json`. It is an informational inventory, not a grant of additional rights. The license of this project's code does not apply to third-party data.

| Source | Data used by this project | Upstream license or terms | Notes |
|---|---|---|---|
| [MaxMind GeoLite](https://www.maxmind.com/en/geolite/eula) | GeoLite2 Country CSV data, Country.mmdb and ASN.mmdb extracted from the GeoLite2 Country and ASN archives | CC BY-SA 4.0 applies to copyrightable elements as specified in the GeoLite EULA; the EULA also applies | Attribution is required. The EULA contains additional conditions, including restrictions on disclosure, downstream obligations, prohibited uses, and deletion of outdated versions. Review the current EULA and account-specific terms before using or redistributing generated databases containing this data. |
| [gaoyifan/china-operator-ip](https://github.com/gaoyifan/china-operator-ip) | China IPv4 and IPv6 ranges | The upstream repository includes an MIT License | The upstream repository's license is recorded here; users should confirm its scope for the specific data files and any underlying source material. |
| [mayaxcn/china-ip-list](https://github.com/mayaxcn/china-ip-list) | China IPv4 and IPv6 ranges | The repository's LICENSE states MIT for the project and identifies generated IP data as derived from the APNIC public registry, subject to APNIC terms | The MIT notice should not be treated as replacing APNIC's terms for the underlying registry data. |
| [ipverse/geo-ip-blocks](https://github.com/ipverse/geo-ip-blocks) | China IPv4 and IPv6 ranges | CC0 1.0 Universal in the upstream repository | Applies to material the upstream licensor is entitled to dedicate under CC0. |
| [misakaio/chnroutes2](https://github.com/misakaio/chnroutes2) | China IPv4 ranges | CC BY-SA 4.0 | Attribution and ShareAlike conditions apply to the licensed material and adaptations as defined by the license. |
| [17mon/china_ip_list](https://github.com/17mon/china_ip_list) | China IPv4 ranges | CC BY-NC-SA 4.0, as stated in the upstream README | NonCommercial and ShareAlike conditions apply. |
| [metowolf/iplist](https://github.com/metowolf/iplist) | China IPv4 ranges | No explicit data license identified in the upstream README or repository LICENSE file checked for this inventory | The upstream README attributes data to OpenIPDB and references IPinfo and bgp.tools. Public availability alone does not establish redistribution permission. |
| [ispip.clang.cn](https://ispip.clang.cn/) | China IPv4 and IPv6 ranges | No explicit data license identified | Public availability alone does not establish redistribution permission. |
| Project-maintained special-purpose ranges | `PRIVATE` category in `cn.mmdb` | Project-maintained data; individual source and rights should be assessed where applicable | Includes special-purpose ranges beyond RFC 1918 private-use addresses. |

## Important notes

- The table describes the sources configured by the project; it does not certify that every source grants permission for every use or redistribution scenario.
- A license attached to source code does not automatically license separately sourced datasets.
- Multiple datasets are combined to build the MMDB outputs. This project does not claim that the combined files have one uniform license.
- Before redistributing a generated database, review the terms of every included source and determine whether those terms permit the intended redistribution.
- For MaxMind data, the current applicable agreement controls. The required GeoLite attribution is:

  > This product includes GeoLite Data created by MaxMind, available from https://www.maxmind.com.

  See the [GeoLite EULA](https://www.maxmind.com/en/geolite/eula) and any separate agreement that applies. Do not treat attribution alone as permission to redistribute a complete database.

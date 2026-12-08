## 更新

- Scripts/sources/Hey-sayiwanna/JDPure.qx.conf · 更新成功 · +6 / -6

<details>
<summary>展开差异（+6 / -6）</summary>

```diff
@@ -7,12 +7,12 @@
 hostname = api.m.jd.com, beta-api.m.jd.com, api-ai.jd.com, color.jddj.com, pro.m.jd.com, h5static.m.jd.com, storage.jd.com, storage.360buyimg.com, mars.jd.com, sh.jd.com, ccc-x.jd.com, uranus.jd.com, saturn.jd.com, perf.m.jd.com, perf-lite.m.jd.com, ex.m.jd.com, cactus.jd.com, h5speed.m.jd.com, cltm.jd.com, anti-sdk-report.m.jd.com, dsap.jd.com, mllog.jd.com, policy.jd.com, sgm-w.jd.com, talos-transfer.jd.com, dns.jd.com, httpdns.jdcloud.com, jddebug.com, *.jddebug.com, jzt.jd.com, *.jzt.jd.com, img-x.jd.com, *.img-x.jd.com, c-nfa.jd.com, *.c-nfa.jd.com, cm.jd.com, *.cm.jd.com, ad.3.cn, *.ad.3.cn, bdsp.x.jd.com, *.bdsp.x.jd.com, bdsp-x.jd.com, *.bdsp-x.jd.com, dsp-x.jd.com, *.dsp-x.jd.com, jd.c-ptsp.com.cn, *.jd.c-ptsp.com.cn, janapi.jd.com, *.janapi.jd.com
 
 # 一、去广告设置页（本地网页，不连京东服务器；保存要读请求内容，所以单独用 analyze 版）
+^https?:\/\/pro\.m\.jd\.com\/jdpure\/save url script-analyze-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JD/JDPure.v18.js
+^https?:\/\/pro\.m\.jd\.com\/jdpure\/(?!save) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JD/JDPure.v18.js
-^https?:\/\/pro\.m\.jd\.com\/jdpure\/save url script-analyze-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
-^https?:\/\/pro\.m\.jd\.com\/jdpure\/(?!save) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
 
 # 二、弹窗、引导气泡、底栏角标、直播红包雨气泡、搜索框推广词：本地应答（内容和 Surge 版 Map Local 一样，由脚本给出）
+^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com)\/client\.action\?(?:.*&)?functionId=(?:queryPagePopWindow|babelGetGuideTips|getWidgetV\d+|stationPullService|pendant|videoRedPacket|hourOrder_entrance_bubble|discoverCorner\w*|bottomNavigationCorner\w*|cornerCarousel|getBubbleInfo|searchBoxWord|cfc_traces)(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JD/JDPure.v18.js
+^https?:\/\/color\.jddj\.com\/client\.action\?(?:.*&)?functionId=search_recommendRanking(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JD/JDPure.v18.js
-^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com)\/client\.action\?(?:.*&)?functionId=(?:queryPagePopWindow|babelGetGuideTips|getWidgetV\d+|stationPullService|pendant|videoRedPacket|hourOrder_entrance_bubble|discoverCorner\w*|bottomNavigationCorner\w*|cornerCarousel|getBubbleInfo|searchBoxWord|cfc_traces)(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
-^https?:\/\/color\.jddj\.com\/client\.action\?(?:.*&)?functionId=search_recommendRanking(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
 
 # 三、刷视频「看视频赚现金」活动页、底栏「最高减15」角标、购物车砸金蛋挂件、消息页靠左用的透明图
 ^https?:\/\/pro\.m\.jd\.com\/mall\/active\/3LdUeBmbQLYm1FK7rnv7E2tLuNLS\/ url reject-200
@@ -30,8 +30,8 @@
 ^https?:\/\/(?:mars\.jd\.com\/log\/|uranus\.jd\.com\/log\/|saturn\.jd\.com\/log\/|perf(?:-lite)?\.m\.jd\.com\/app_monitor\/|ex\.m\.jd\.com\/exception_monitor\/|cactus\.jd\.com\/behavior_report|h5speed\.m\.jd\.com\/(?:v\d+|event)\/|cltm\.jd\.com\/event\/|anti-sdk-report\.m\.jd\.com\/|dsap\.jd\.com\/api\/v\d+\/websdk\/report|mllog\.jd\.com\/|policy\.jd\.com\/m\/log\/|sgm-w\.jd\.com\/h5|talos-transfer\.jd\.com\/upload) url reject-dict
 
 # 五、页面数据去广告与精简（和 Surge 版同一个脚本）
+^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com|color\.jddj\.com)\/(?:client\.action|api)?\?(?:[^#]*&)?functionId=(?:basicConfig|start|welcomeHome|personinfoBusiness|myOrderInfo|deliverLayer|orderTrackBusiness|getTabHomeInfo|queryFloorDataForColor|hours_home|hours_feeds_\d+|hours_feeds_page|wmHome|dp\w*|dianping\w*|uniformRecommend\w*|payFinish\w*|getPayFinish\w*|queryMessages\w*|accountButtonV714|msgConfig|cart|qryAppBabelFloors|queryUpgradeMultiTab|myjdSetBusiness|jdDiscoveryFloorWithList|videoHb_newCustomerHbLayer|hotSearchTerms|wareBusiness|queryWechatDomainActivity_jsf)(?:&|$) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JD/JDPure.v18.js
+^https?:\/\/(?:pro|h5static)\.m\.jd\.com\/mall\/active\/(?:3qiRpDyYgnnYFbuzuTatBgbKdtFr|3ejBfFZtaQMQ4RYpBxHekmm9vyrs)\/ url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JD/JDPure.v18.js
-^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com|color\.jddj\.com)\/(?:client\.action|api)?\?(?:[^#]*&)?functionId=(?:basicConfig|start|welcomeHome|personinfoBusiness|myOrderInfo|deliverLayer|orderTrackBusiness|getTabHomeInfo|queryFloorDataForColor|hours_home|hours_feeds_\d+|hours_feeds_page|wmHome|dp\w*|dianping\w*|uniformRecommend\w*|payFinish\w*|getPayFinish\w*|queryMessages\w*|accountButtonV714|msgConfig|cart|qryAppBabelFloors|queryUpgradeMultiTab|myjdSetBusiness|jdDiscoveryFloorWithList|videoHb_newCustomerHbLayer|hotSearchTerms|wareBusiness|queryWechatDomainActivity_jsf)(?:&|$) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
-^https?:\/\/(?:pro|h5static)\.m\.jd\.com\/mall\/active\/(?:3qiRpDyYgnnYFbuzuTatBgbKdtFr|3ejBfFZtaQMQ4RYpBxHekmm9vyrs)\/ url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
 
 # 六、去掉加密协商头和字典压缩请求头（j-e-c / j-e-h / available-dictionary），服务器才会回明文、普通压缩，脚本才处理得了
 # 放在最后：QX 里同一个地址如果只认第一条重写，也要保证上面的去广告脚本先生效
```
</details>
- Scripts/sources/Hey-sayiwanna/JDPure.sgmodule · 更新成功 · +3 / -3

<details>
<summary>展开差异（+3 / -3）</summary>

```diff
@@ -93,11 +93,11 @@
 
 [Script]
 # v11：只认 URL 里带 functionId 的目标接口（京东主接口、api-ai、秒送的 color.jddj.com 都算），startup / strategy 这类不带 functionId 的请求不再进脚本
+JDPure-Core = type=http-response,pattern=^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com|color\.jddj\.com)\/(?:client\.action|api)?\?(?:[^#]*&)?functionId=(?:basicConfig|start|welcomeHome|personinfoBusiness|myOrderInfo|deliverLayer|orderTrackBusiness|getTabHomeInfo|queryFloorDataForColor|hours_home|hours_feeds_\d+|hours_feeds_page|wmHome|dp\w*|dianping\w*|uniformRecommend\w*|payFinish\w*|getPayFinish\w*|queryMessages\w*|accountButtonV714|msgConfig|cart|qryAppBabelFloors|queryUpgradeMultiTab|myjdSetBusiness|jdDiscoveryFloorWithList|videoHb_newCustomerHbLayer|hotSearchTerms|wareBusiness|queryWechatDomainActivity_jsf)(?:&|$),requires-body=1,max-size=2097152,timeout=8,engine=jsc,argument="顶栏保留特价={{{顶栏保留特价}}}&顶栏保留新品={{{顶栏保留新品}}}&我的保留钱包={{{我的保留钱包}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JD/JDPure.v18.js,script-update-interval=86400
-JDPure-Core = type=http-response,pattern=^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com|color\.jddj\.com)\/(?:client\.action|api)?\?(?:[^#]*&)?functionId=(?:basicConfig|start|welcomeHome|personinfoBusiness|myOrderInfo|deliverLayer|orderTrackBusiness|getTabHomeInfo|queryFloorDataForColor|hours_home|hours_feeds_\d+|hours_feeds_page|wmHome|dp\w*|dianping\w*|uniformRecommend\w*|payFinish\w*|getPayFinish\w*|queryMessages\w*|accountButtonV714|msgConfig|cart|qryAppBabelFloors|queryUpgradeMultiTab|myjdSetBusiness|jdDiscoveryFloorWithList|videoHb_newCustomerHbLayer|hotSearchTerms|wareBusiness|queryWechatDomainActivity_jsf)(?:&|$),requires-body=1,max-size=2097152,timeout=8,engine=jsc,argument="顶栏保留特价={{{顶栏保留特价}}}&顶栏保留新品={{{顶栏保留新品}}}&我的保留钱包={{{我的保留钱包}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js,script-update-interval=86400
 # v10：京东「设置 → 去广告设置」打开的本地开关页面（不连京东服务器，脚本直接返回网页；保存写进 Surge 本地存储）
+JDPure-Settings = type=http-request,pattern=^https?:\/\/pro\.m\.jd\.com\/jdpure\/,requires-body=1,max-size=65536,timeout=10,engine=webview,argument="顶栏保留特价={{{顶栏保留特价}}}&顶栏保留新品={{{顶栏保留新品}}}&我的保留钱包={{{我的保留钱包}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JD/JDPure.v18.js,script-update-interval=86400
-JDPure-Settings = type=http-request,pattern=^https?:\/\/pro\.m\.jd\.com\/jdpure\/,requires-body=1,max-size=65536,timeout=10,engine=webview,argument="顶栏保留特价={{{顶栏保留特价}}}&顶栏保留新品={{{顶栏保留新品}}}&我的保留钱包={{{我的保留钱包}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js,script-update-interval=86400
 # v12：H5 活动页——秒送「购物」页藏顶部两排图标；新品页只留商品流
+JDPure-H5 = type=http-response,pattern=^https?:\/\/(?:pro|h5static)\.m\.jd\.com\/mall\/active\/(?:3qiRpDyYgnnYFbuzuTatBgbKdtFr|3ejBfFZtaQMQ4RYpBxHekmm9vyrs)\/,requires-body=1,max-size=2097152,timeout=8,engine=jsc,argument="顶栏保留特价={{{顶栏保留特价}}}&顶栏保留新品={{{顶栏保留新品}}}&我的保留钱包={{{我的保留钱包}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JD/JDPure.v18.js,script-update-interval=86400
-JDPure-H5 = type=http-response,pattern=^https?:\/\/(?:pro|h5static)\.m\.jd\.com\/mall\/active\/(?:3qiRpDyYgnnYFbuzuTatBgbKdtFr|3ejBfFZtaQMQ4RYpBxHekmm9vyrs)\/,requires-body=1,max-size=2097152,timeout=8,engine=jsc,argument="顶栏保留特价={{{顶栏保留特价}}}&顶栏保留新品={{{顶栏保留新品}}}&我的保留钱包={{{我的保留钱包}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js,script-update-interval=86400
 
 [Host]
 # v14：京东随机子域名的调试探测（xxxx.jddebug.com），日志里常见 DNS 超时；直接给 0.0.0.0，App 立刻失败，不用等
```
</details>
- Scripts/sources/Hey-sayiwanna/PDDPure.sgmodule · 更新成功 · +55 / -31

<details>
<summary>展开差异（+55 / -31）</summary>

```diff
@@ -1,68 +1,92 @@
 #!name=拼多多去广告与界面极致精简
+#!desc=v9：补拦 titan.pinduoduo.com 的腾讯云长连接服务器，以及电信、联通网络下的拼多多长连接网关，修复非移动网络用户首页广告去不掉、用一会儿又回来的问题（只拦不带域名的私有连接，正常 HTTPS 不受影响）。v8：补拦两段漏网的 Titan 私有长连接网段（114.110.98.0/23、49.235.102.0/24），修复用一会儿后首页又全是广告、过一阵又好了的问题。v7：修复 Egern 及日常非抓包状态下未解密 TLS 连接（meta.pinduoduo.com 动态组件网关、pinduoduo.com / yangkeduo.com 跳转入口与商品图）被 Titan 裸 TCP 规则误拦导致 Wi-Fi 下商品页显示不出、入口阻断的问题，放行 Volantis 页面组件 CDN（cdl-1 / cdl-p2）；同时继续 100% 封死老用户本地缓存的裸 IP Titan 私有通道（无域名 SNI 的裸 TCP）与新增 121.5.84.85 调度节点，补齐拼多多 8.34.0 首页横滑金刚区（slide_icon_set）、商品页 banner_popup 弹窗与 H5 代理接口净化（脚本 PDDPure.v4.js）。v6：去掉个人中心底部「优惠券即将过期」红包横幅；新增参数「隐藏商品页问一问」（默认保留）；商品页没有要删的内容时直接放行。
-#!desc=v6：去掉个人中心底部「优惠券即将过期」红包横幅；新增参数「隐藏商品页问一问」（默认保留）；商品页没有要删的内容时直接放行，大响应更快（脚本 PDDPure.v3.js，同时兼容 Quantumult X）。v5：拦截 Titan 私有协议直连（裸 TCP 连拼多多网关 IP 的 80/443 端口，不是 HTTP/HTTPS），聊天页、个人中心的推荐商品流和横幅回到 HTTPS 接口由模块处理；只拦拼多多域名和拼多多网关 IP 上 80/443 端口的非 HTTP/HTTPS 连接，不影响其他 App。v4：修正 v3 一条拦截规则的写法（正则里的逗号让 Surge 报「未知策略」并丢掉了这条规则），补拦更多私有长连接 / IPv6 接口域名与 pinduoduo.net 的 QUIC。v3：拦截新版拼多多走裸 IP 的加密通道（http://IP/d5，titan-gslb），聊天页、个人中心底部推荐流与首页数据重新走标准 HTTPS，模块规则才能生效；同时接管标准版与长辈版首页（/homepage/hub 与 /homepage/hub/elder）：彻底去除首页顶部「多多买菜（明天达）」「百亿补贴」、双12大促领券横幅、限时秒杀金刚区与搜索框预填广告词；修复首页商品瀑布流误删普通竞价商品导致下拉刷新卡死的问题，恢复全量正常刷新与丝滑翻页；底栏仅留「首页·聊天·个人中心」，聊天页与个人中心底部商品推荐流及娱乐图标排彻底清空。
 #!author=Hey-sayiwanna
 #!category=Surge去广告
+#!date=2026-12-08
+#!version=9
-#!date=2026-12-07
-#!version=6
 #!arguments=保留底栏聊天:1,保留底栏分类:0,精简首页顶栏:2,隐藏首页金刚区:1,隐藏大促横幅与补贴栏:1,保留百亿补贴入口:0,精简个人中心:1,去除信息流广告:1,隐藏商品页问一问:0,脚本引擎:jsc
 #!arguments-desc=1. 保留底栏聊天：1=底栏保留「首页·聊天·个人中心」3栏（默认），0=连「聊天」一并隐藏仅留「首页·个人中心」2栏（「多多视频」「点我领券」「多多买菜」一律去除）\n2. 保留底栏分类：0=不显示底栏「分类」（默认），1=恢复底栏「分类」入口\n3. 精简首页顶栏：2=保留「推荐·食品·水果·女装」等清爽文字分类并去除花哨促销图标（默认），1=去除全部子分类仅留「推荐」，0=保持原样\n4. 隐藏首页金刚区：1=隐藏首页「限时秒杀·多多买菜·9块9特卖·潮流好价·其他」一整排营销图标（默认），0=保留\n5. 隐藏大促横幅与补贴栏：1=去除首页「多多买菜」横卡、双12大促送券横幅、新人专区与搜索框预填广告词（默认），0=保留\n6. 保留百亿补贴入口：0=连同首页「百亿补贴」横卡一并隐藏让首屏直接出商品流（默认），1=保留首页「百亿补贴」卡片\n7. 精简个人中心：1=去除个人中心「省钱月卡」横幅、底部「优惠券即将过期」红包、多多果园/牧场/视频/消消乐/看短剧等娱乐栏、火车票营销条与底部推荐瀑布流（默认），0=仅去弹窗\n8. 去除信息流广告：1=仅剔除显式带广告角标与非商品活动横幅卡片、100%保留正常商品下拉刷新与翻页（默认），0=原样放行\n9. 隐藏商品页问一问：0=保留商品页右下角「问一问」AI 助手按钮（默认），1=去除\n10. 脚本引擎：jsc=极速低内存（默认推荐），webview=兼容备用
 
 [Rule]
+# 阻断 QUIC 与 Titan 私有长连接 / WebSocket 隧道（含裸 IP /ngrtt/ 升级），强制个人中心、聊天页与首页接口回退标准 HTTPS
-# 阻断 QUIC 与 Titan 私有长连接 / WebSocket 隧道（含裸 IP /ngrtt/ 升级），强制个人中心与订单接口回退标准 HTTPS
 AND,((DOMAIN-SUFFIX,pinduoduo.com,extended-matching),(PROTOCOL,QUIC)),REJECT
 AND,((DOMAIN-SUFFIX,yangkeduo.com,extended-matching),(PROTOCOL,QUIC)),REJECT
 AND,((DOMAIN-SUFFIX,pinduoduo.net,extended-matching),(PROTOCOL,QUIC)),REJECT
 DOMAIN,titan.pinduoduo.com,REJECT-NO-DROP,extended-matching
 DOMAIN,titan-mt.pinduoduo.com,REJECT-NO-DROP,extended-matching
 DOMAIN,titan.yangkeduo.com,REJECT-NO-DROP,extended-matching
-# v4：补齐其他私有长连接 / 私有 QUIC / IPv6 接口域名（拦掉后回落到 api.pinduoduo.com 的标准 HTTPS）
 DOMAIN,titan-a.pinduoduo.com,REJECT-NO-DROP,extended-matching
 DOMAIN,titan-b.pinduoduo.com,REJECT-NO-DROP,extended-matching
 DOMAIN,titan-c.pinduoduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,titan-d.pinduoduo.com,REJECT-NO-DROP,extended-matching
 DOMAIN,titan-im.pinduoduo.com,REJECT-NO-DROP,extended-matching
 DOMAIN,titan-v2.pinduoduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,titan-ws.pinduoduo.com,REJECT-NO-DROP,extended-matching
 DOMAIN,titan-im.yangkeduo.com,REJECT-NO-DROP,extended-matching
 DOMAIN,titan-mt.yangkeduo.com,REJECT-NO-DROP,extended-matching
 DOMAIN,longlink.pinduoduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,longlink.yangkeduo.com,REJECT-NO-DROP,extended-matching
 DOMAIN,quic.pinduoduo.com,REJECT-NO-DROP,extended-matching
 DOMAIN,api-ipv6.pinduoduo.com,REJECT-NO-DROP,extended-matching
 DOMAIN,api-ipv6.yangkeduo.com,REJECT-NO-DROP,extended-matching
 DOMAIN,xg.pinduoduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,xg.yangkeduo.com,REJECT-NO-DROP,extended-matching
+URL-REGEX,^http:\/\/(?:[0-9]+\.){3}[0-9]+(?::[0-9]+)?\/ngrtt\/,REJECT-NO-DROP
+URL-REGEX,^http:\/\/\[[0-9a-fA-F:]+\](?::[0-9]+)?\/ngrtt\/,REJECT-NO-DROP
-URL-REGEX,^http:\/\/(?:[0-9]+\.){3}[0-9]+\/ngrtt\/,REJECT-NO-DROP
 
+# 拼多多私有 HTTPDNS 与裸 IP 加密调度通道（POST http://IP/d5，服务器 titan-gslb）0ms 秒拒
-# 拼多多私有 HTTPDNS 秒拒（补齐 114.110.96.0/23 与 101.35.212.35 在 pre-matching 层 0ms 拦截，消除后台百次连接重试）
 IP-CIDR,114.110.96.0/23,REJECT-NO-DROP,no-resolve,pre-matching
 IP-CIDR,101.35.204.35/32,REJECT-NO-DROP,no-resolve,pre-matching
 IP-CIDR,101.35.212.35/32,REJECT-NO-DROP,no-resolve,pre-matching
+IP-CIDR,81.69.130.131/32,REJECT-NO-DROP,no-resolve,pre-matching
+IP-CIDR,81.69.130.121/32,REJECT-NO-DROP,no-resolve,pre-matching
+IP-CIDR,121.5.84.85/32,REJECT-NO-DROP,no-resolve,pre-matching
 AND,((URL-REGEX,^http:\/\/(?:[0-9]+\.){3}[0-9]+(?:\/v?\d+)?\/d\d?\?,extended-matching),(USER-AGENT,*pinduoduo*)),REJECT-NO-DROP
 AND,((URL-REGEX,^http:\/\/\[[0-9a-fA-F:]+\](?:\/v?\d+)?\/d\d?\?,extended-matching),(USER-AGENT,*pinduoduo*)),REJECT-NO-DROP
-# v3：新版走裸 IP 的加密通道（POST http://IP/d5，服务器 titan-gslb，UA 不带 pinduoduo、URL 不带问号），不拦的话聊天页 / 个人中心推荐流和首页数据都绕过 MITM
 URL-REGEX,^http:\/\/(?:[0-9]+\.){3}[0-9]+(?::[0-9]+)?\/d[0-9]+(?:\?|$),REJECT-NO-DROP
 URL-REGEX,^http:\/\/\[[0-9a-fA-F:]+\](?::[0-9]+)?\/d[0-9]+(?:\?|$),REJECT-NO-DROP
-IP-CIDR,81.69.130.131/32,REJECT-NO-DROP,no-resolve,pre-matching
-IP-CIDR,81.69.130.121/32,REJECT-NO-DROP,no-resolve,pre-matching
-# v5：Titan 私有协议（裸 TCP，头部 000a0065，不是 HTTP/HTTPS）直连拼多多网关 IP 的 80/443 端口，聊天页 / 个人中心的推荐流和横幅都从这里下发、绕过 MITM
-# 只拦「拼多多域名或拼多多网关网段 + 80/443 端口 + 非 HTTP/HTTPS」的连接，正常的 HTTPS 接口照常走；拦掉后 App 回落到 api.pinduoduo.com 的 HTTPS
-AND,((DOMAIN-SUFFIX,pinduoduo.com,extended-matching),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
-AND,((DOMAIN-SUFFIX,yangkeduo.com,extended-matching),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
-AND,((DOMAIN-SUFFIX,pinduoduo.net,extended-matching),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
-AND,((IP-CIDR,36.152.46.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
-AND,((IP-CIDR,117.185.242.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
-AND,((IP-CIDR,117.185.244.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
-AND,((IP-CIDR,183.194.214.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
 
+# 拦截老用户本地缓存的裸 IP Titan 私有协议（裸 TCP 头部 000a0065，无 TLS SNI 域名，也不是 HTTP/HTTPS）
+# 显式豁免携带 .com / .net / .cn SNI 的正常未解密 TLS 连接（兼容 Egern 将未 MITM 的 443 连接识别为 TLS 而非 HTTPS 的行为，保护 meta.pinduoduo.com 组件网关与跳转入口）
+AND,((IP-CIDR,36.152.46.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,117.185.242.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,117.185.244.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,183.194.214.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,114.110.98.0/23,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,49.235.102.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+# v9：titan.pinduoduo.com 解析出的腾讯云长连接服务器（拼多多先用加密 HTTPDNS 查到 IP 再直连，域名规则拦不到；逐个 IP，不拦整段）
+AND,((IP-CIDR,81.69.104.17/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,81.69.104.33/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,81.69.105.47/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,81.69.105.56/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,81.69.116.33/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,81.69.204.21/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,111.231.95.17/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,111.231.130.223/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,212.129.232.162/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+# v9：电信网络下的拼多多接入网关（与 api / meta / m.pinduoduo 同一批机器）
+AND,((IP-CIDR,101.226.73.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,101.226.147.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,101.226.152.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,180.163.214.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,58.217.134.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+# v9：联通网络下的拼多多接入网关
+AND,((IP-CIDR,116.128.184.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,220.196.137.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,223.167.252.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,58.240.182.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+
+# 埋点与 APM 性能日志秒断（不拦截 cdl-1 / cdl-p2 等 Volantis 动态页面组件包 CDN，防止 Wi-Fi 下商品页/下单页动态模板更新失败）
-# 埋点、APM 性能日志与营销预推流秒断
 DOMAIN,th.pinduoduo.com,REJECT-NO-DROP,pre-matching
 DOMAIN,th-a.pinduoduo.com,REJECT-NO-DROP,pre-matching
 DOMAIN,th-b.pinduoduo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,th.yangkeduo.com,REJECT-NO-DROP,pre-matching
 DOMAIN,ta.pinduoduo.com,REJECT-NO-DROP,pre-matching
 DOMAIN,ta-a.pinduoduo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,ta.yangkeduo.com,REJECT-NO-DROP,pre-matching
 DOMAIN,abtk.pinduoduo.com,REJECT-NO-DROP,pre-matching
 DOMAIN,apm.pinduoduo.com,REJECT-NO-DROP,pre-matching
 DOMAIN,apm-a.pinduoduo.com,REJECT-NO-DROP,pre-matching
-DOMAIN,cdl-1.pddpic.com,REJECT-NO-DROP,pre-matching
-DOMAIN,cdl-p2.pddpic.com,REJECT-NO-DROP,pre-matching
-DOMAIN,cd-1.pddpic.com,REJECT-NO-DROP,pre-matching
 
 # 核心接口与静态资源直连快速通道（跳过末尾 GEOIP CN 同步 DNS 解析锁）
 DOMAIN-SUFFIX,pinduoduo.com,DIRECT
@@ -72,19 +96,19 @@
 DOMAIN-SUFFIX,pddugc.com,DIRECT
 
 [Map Local]
+# 开屏广告、全屏弹窗层、首页底部悬浮领券条与多多视频红点轮询 0ms 秒空（同时覆盖原生网关与 H5 /proxy/api 代理网关）
+^https?:\/\/(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/api\/cappuccino\/splash(?:\?|$) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/api\/growth\/nagato\/app\/index\/gather(?:\?|$) data-type=text data="{\"newer_index_banner\":{\"valid_data\":false},\"push_banner\":{\"valid_data\":false}}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/api\/light\/live_tab\/query\/live_red_dot(?:\?|$) data-type=text data="{\"success\":true,\"error_code\":1000000,\"result\":{\"red_dot_result_list\":[]}}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/api\/(?:aquarius|flow)\/hungary\/(?:window\/)?global\/ data-type=text data="{\"result\":{\"list\":[]},\"list\":[]}" status-code=200 header="Content-Type:application/json"
-# 开屏广告、全屏弹窗层、首页底部悬浮领券条与多多视频红点轮询 0ms 秒空
-^https?:\/\/api\.(?:pinduoduo|yangkeduo)\.com\/api\/cappuccino\/splash(?:\?|$) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
-^https?:\/\/api\.(?:pinduoduo|yangkeduo)\.com\/api\/growth\/nagato\/app\/index\/gather(?:\?|$) data-type=text data="{\"newer_index_banner\":{\"valid_data\":false},\"push_banner\":{\"valid_data\":false}}" status-code=200 header="Content-Type:application/json"
-^https?:\/\/api\.(?:pinduoduo|yangkeduo)\.com\/api\/light\/live_tab\/query\/live_red_dot(?:\?|$) data-type=text data="{\"success\":true,\"error_code\":1000000,\"result\":{\"red_dot_result_list\":[]}}" status-code=200 header="Content-Type:application/json"
-^https?:\/\/api\.(?:pinduoduo|yangkeduo)\.com\/api\/(?:aquarius|flow)\/hungary\/(?:window\/)?global\/ data-type=text data="{\"result\":{\"list\":[]},\"list\":[]}" status-code=200 header="Content-Type:application/json"
 ^https?:\/\/m\.pinduoduo\.net\/(?:vlayer_tab_popup\.html|mhu_lucky_prefetch\.json) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
 
+# 搜索热词推广、聊天页商品推荐、个人中心/订单/收藏底部商品推荐瀑布流、商品页弹窗横幅与评价催促弹窗 0ms 秒空
+^https?:\/\/(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/(?:search_hotquery|api\/(?:zaire_biz\/chat\/resource\/get_list_data|caterham\/v\d+\/query\/(?:new_chat_group|personal|my_order_group|order_express_group|order_detail_group|likes)(?:_elder)?|aristotle\/(?:unrated_order_for_unreceived_tab|query_order_list_tabs_element)|engels\/(?:reviews\/require\/append|wait\/receive\/review)|brand-olay\/goods_detail\/bybt_guide|oak\/integration\/render\/banner_popup|goods_detail_lego_pages\/get_config\/banner_popup|buffon\/nasus\/recommend|alexa\/goods\/back_up|phantom\/gbdbpdv\/extra|manufacturer\/cross\/shortcut\/list|tyrion\/arec_list|dunkirk\/liveactivity\/push\/create\/url\/report))(?:\?|$) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
-# 搜索热词推广、聊天页商品推荐、个人中心/订单/收藏底部商品推荐瀑布流与评价催促弹窗 0ms 秒空
-^https?:\/\/api\.(?:pinduoduo|yangkeduo)\.com\/(?:search_hotquery|api\/(?:zaire_biz\/chat\/resource\/get_list_data|caterham\/v\d+\/query\/(?:new_chat_group|personal|my_order_group|order_express_group|order_detail_group|likes)(?:_elder)?|aristotle\/(?:unrated_order_for_unreceived_tab|query_order_list_tabs_element)|engels\/(?:reviews\/require\/append|wait\/receive\/review)|brand-olay\/goods_detail\/bybt_guide|buffon\/nasus\/recommend|alexa\/goods\/back_up|phantom\/gbdbpdv\/extra|manufacturer\/cross\/shortcut\/list|tyrion\/arec_list|dunkirk\/liveactivity\/push\/create\/url\/report))(?:\?|$) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
 
 [Script]
 # 接管拼多多标准版与长辈版首页（/homepage/hub、/elder、/refresh）、底栏/顶栏、个人中心、商品流与订单页净化
+PDDPure-Core = type=http-response,pattern=^https?:\/\/(?:(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/(?:api\/(?:alexa\/(?:homepage\/hub(?:\/[a-z0-9_]+)?|cells\/hub\/v\d+)|philo\/personal\/hub(?:\/[a-z0-9_]+)?|oak\/integration\/render|aristotle\/order_list_v\d+|express\/post\/waybill\/red_packet\/goods_list)|order\/[^?]*|search))(?:\?|$),requires-body=1,max-size=2097152,timeout=8,engine={{{脚本引擎}}},argument="保留底栏聊天={{{保留底栏聊天}}}&保留底栏分类={{{保留底栏分类}}}&精简首页顶栏={{{精简首页顶栏}}}&隐藏首页金刚区={{{隐藏首页金刚区}}}&隐藏大促横幅与补贴栏={{{隐藏大促横幅与补贴栏}}}&保留百亿补贴入口={{{保留百亿补贴入口}}}&精简个人中心={{{精简个人中心}}}&去除信息流广告={{{去除信息流广告}}}&隐藏商品页问一问={{{隐藏商品页问一问}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v4.js,script-update-interval=86400
-PDDPure-Core = type=http-response,pattern=^https?:\/\/(?:api\.(?:pinduoduo|yangkeduo)\.com\/(?:api\/(?:alexa\/(?:homepage\/hub(?:\/[a-z0-9_]+)?|cells\/hub\/v\d+)|philo\/personal\/hub(?:\/[a-z0-9_]+)?|oak\/integration\/render|aristotle\/order_list_v\d+)|order\/|search(?:\?|$))|mobile\.yangkeduo\.com\/proxy\/api\/api\/express\/post\/waybill\/red_packet\/goods_list)(?:\?|$),requires-body=1,max-size=2097152,timeout=8,engine={{{脚本引擎}}},argument="保留底栏聊天={{{保留底栏聊天}}}&保留底栏分类={{{保留底栏分类}}}&精简首页顶栏={{{精简首页顶栏}}}&隐藏首页金刚区={{{隐藏首页金刚区}}}&隐藏大促横幅与补贴栏={{{隐藏大促横幅与补贴栏}}}&保留百亿补贴入口={{{保留百亿补贴入口}}}&精简个人中心={{{精简个人中心}}}&去除信息流广告={{{去除信息流广告}}}&隐藏商品页问一问={{{隐藏商品页问一问}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDDPure.v3.js,script-update-interval=86400
 
 [MITM]
 hostname = %APPEND% api.pinduoduo.com, api.yangkeduo.com, mobile.yangkeduo.com, m.pinduoduo.net
```
</details>
- Scripts/sources/Hey-sayiwanna/TencentVideoAdBlock.sgmodule · 更新成功 · +3 / -3

<details>
<summary>展开差异（+3 / -3）</summary>

```diff
@@ -11,9 +11,9 @@
 DOMAIN,disp-qryapi.3g.qq.com,REJECT
 
 [Script]
+TxVideo-tRPC-Req = type=http-request,pattern=^https?:\/\/i\.video\.qq\.com\/(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=524288,timeout=10,argument="cut_tabs={{cut_tabs}}&drop_more={{drop_more}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.21.js,script-update-interval=86400
+TxVideo-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|config\.ab\.qq\.com\/tab\/GetTabRemoteConfig)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=2097152,timeout=10,argument="cut_tabs={{cut_tabs}}&drop_more={{drop_more}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.21.js,script-update-interval=86400
+TxVideo-RDelivery-Resp = type=http-response,pattern=^https:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get(?:\?.*)?$,requires-body=1,max-size=262144,timeout=10,argument="cut_tabs={{cut_tabs}}&drop_more={{drop_more}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.21.js,script-update-interval=86400
-TxVideo-tRPC-Req = type=http-request,pattern=^https?:\/\/i\.video\.qq\.com\/(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=524288,timeout=10,argument="cut_tabs={{cut_tabs}}&drop_more={{drop_more}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Txvideoad.surge.v1.21.js,script-update-interval=86400
-TxVideo-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|config\.ab\.qq\.com\/tab\/GetTabRemoteConfig)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=2097152,timeout=10,argument="cut_tabs={{cut_tabs}}&drop_more={{drop_more}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Txvideoad.surge.v1.21.js,script-update-interval=86400
-TxVideo-RDelivery-Resp = type=http-response,pattern=^https:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get(?:\?.*)?$,requires-body=1,max-size=262144,timeout=10,argument="cut_tabs={{cut_tabs}}&drop_more={{drop_more}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Txvideoad.surge.v1.21.js,script-update-interval=86400
 
 [MITM]
 hostname = %APPEND% i.video.qq.com,iacc.qq.com,config.ab.qq.com,rdelivery.qq.com
```
</details>
- Scripts/sources/Hey-sayiwanna/TencentVideoHD-iPad.sgmodule · 更新成功 · +1 / -1

<details>
<summary>展开差异（+1 / -1）</summary>

```diff
@@ -50,7 +50,7 @@
 ^https?:\/\/(?!fairplay\.)[^\/]+\.l\.qq\.com\/ data-type=text data="{}" status-code=200 header="Content-Type:application/json"
 
 [Script]
+TxVideoHD-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|bypass\.video\.qq\.com\/[^?]*)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=1048576,timeout=8,engine={{{engine}}},argument="drop_more={{{drop_more}}}&own_splash=0",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.ipad.v1.21.js,script-update-interval=86400
-TxVideoHD-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|bypass\.video\.qq\.com\/[^?]*)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=1048576,timeout=8,engine={{{engine}}},argument="drop_more={{{drop_more}}}&own_splash=0",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Txvideoad.ipad.v1.21.js,script-update-interval=86400
 
 [MITM]
 hostname = %INSERT% -fairplay.l.qq.com, i.video.qq.com, iacc.qq.com, bypass.video.qq.com, *.l.qq.com
```
</details>
- Scripts/sources/Hey-sayiwanna/WeiboPure.qx.conf · 更新成功 · +17 / -16

<details>
<summary>展开差异（+17 / -16）</summary>

```diff
@@ -1,10 +1,10 @@
+#!name=微博去广告与极致精简（Quantumult X 版）
+#!desc=Surge 模块 WeiboPure v22 的 Quantumult X 版本（v22：修复轻享版极简模式关闭首页推荐后空白的问题，默认进关注仅对主版生效；v21：动态页删领红包通知、任务中心去弹窗），同时接管「微博」与「微博轻享版」，去广告内容与 Surge 版一样，只需添加这一个重写。QX 没有模块参数，默认值与 Surge 版相同；想改可在 QX 本地存储 WeiboPure_args 里写（例如 默认进关注=0）。
-#!name=微博去广告与极致精简（Quantumult X 测试版）
-#!desc=Surge 模块 WeiboPure v20 的 Quantumult X 版本，同时接管「微博」与「微博轻享版」，去广告内容与 Surge 版一样，只需添加这一个重写。QX 没有模块参数，默认值与 Surge 版相同；想改可在 QX 本地存储 WeiboPure_args 里写（例如 默认进关注=0）。
 #!author=Hey-sayiwanna
 #!homepage=https://github.com/Hey-sayiwanna/Surge-Modules
+#!date=2026-12-08
-#!date=2026-12-07
 
+hostname = api.weibo.cn, mapi.weibo.com, weibointl.api.weibo.cn, dp.im.weibo.cn, m.weibo.cn, *.uve.weibo.com, tqt.weibo.cn, new.vip.weibo.cn, ai.s.weibo.com, sdkmonitor.biz.weibo.com, dns.weibo.cn, spotlight.sinaimg.cn, huodong.weibo.cn, adstrategy.biz.weibo.com, kadmimage.biz.weibo.com, adimg.vue.weibo.com, zymo.mps.weibo.com, alitui.weibo.com, alitui.weibo.com.cn, wax.weibo.com, wax.weibo.com.cn, tui.weibo.com, adpinpai.video.weibocdn.com, game.weibo.com, game.weibo.cn, sbeacon.sina.com.cn, api.touch-moblie.com, *.api.touch-moblie.com
-hostname = api.weibo.cn, mapi.weibo.com, weibointl.api.weibo.cn, dp.im.weibo.cn, *.uve.weibo.com, tqt.weibo.cn, new.vip.weibo.cn, ai.s.weibo.com, sdkmonitor.biz.weibo.com, dns.weibo.cn, spotlight.sinaimg.cn, huodong.weibo.cn, adstrategy.biz.weibo.com, kadmimage.biz.weibo.com, adimg.vue.weibo.com, zymo.mps.weibo.com, alitui.weibo.com, alitui.weibo.com.cn, wax.weibo.com, wax.weibo.com.cn, tui.weibo.com, adpinpai.video.weibocdn.com, game.weibo.com, game.weibo.cn, sbeacon.sina.com.cn, api.touch-moblie.com, *.api.touch-moblie.com
 
 # 一、微博私有 HTTPDNS（明文 HTTP，不用解密就能拦）：拦掉后 App 改走系统 DNS，重写才管得到
 ^http:\/\/(?:[0-9]+\.){3}[0-9]+(?:\/v?\d+)?\/(?:sign_)?(?:(?:d|ss)[46]?|resolve)\?appkey= url reject
@@ -15,21 +15,22 @@
 
 # 三、开屏、AI 智搜预载、超话抽屉、直播横栏、任务红包、信息流广告与轻享版开屏 / 搜索推广：本地应答（内容与 Surge 版 Map Local 完全一致，放在脚本前面优先生效）
 ^https?:\/\/sdkmonitor\.biz\.weibo\.com\/common-resource(?:\?|$) url reject-dict
+^https?:\/\/ai\.s\.weibo\.com\/api\/chat\/pm\/preload\.json url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/direct_messages\/ai_may_be_ask_(?:show|generate)(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/statuses\/container_timeline_topic\?(?:.*&)?(?:fid|flowId|fromlog)=232590_-_left_discovery url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/)?live\/media_homelist(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/task\/[\w\/]*|checkin\/(?:add|show|list|stream|popup|task|reward|info)|ug\/(?:checkin|task|gold|coin|incentive|welfare)\/[\w\/]*)(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
-^https?:\/\/ai\.s\.weibo\.com\/api\/chat\/pm\/preload\.json url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
-^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/direct_messages\/ai_may_be_ask_(?:show|generate)(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
-^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/statuses\/container_timeline_topic\?(?:.*&)?(?:fid|flowId|fromlog)=232590_-_left_discovery url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
-^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/)?live\/media_homelist(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
-^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/task\/[\w\/]*|checkin\/(?:add|show|list|stream|popup|task|reward|info)|ug\/(?:checkin|task|gold|coin|incentive|welfare)\/[\w\/]*)(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
 ^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:ad\/[\w\/]*|comments\/bullet_screens|statuses\/(?:container_positive|push_info|friends\/bubble)|ug\/(?:checkin\/(?:list|stream)|read\/redpacket\/config)|push\/(?:daily|info)|!\/multimedia\/video\/red_package\/[\w\/]*|video\/(?:redpacket|tiny_video_info_show)|photo\/info|vote\/get_vote_detail|account\/recommend_interesttags|profile\/recommend_popuser)(?:\?|$) url reject-dict
 ^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/chaohua\/discovery\/home_bottom\/switch|!\/huati\/(?:discovery_home_bottom_getdotinfo|mobile_discovery_searchchange)|!\/wbox\/\w+\/(?:home_bottom_modal|home_bottom_toast|interest_category)|!\/(?:search\/finder_nav_polling|sug\/list\/finderchange|was\/finder\/searchbarchange)|search\/finder_nav_polling|hot\/hours_spotlight)(?:\?|$) url reject-dict
+^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_coopen_ads(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
+^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_searching_info(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
+^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?:hot_search_users|treehole)(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
-^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_coopen_ads(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
-^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_searching_info(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
-^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?:hot_search_users|treehole)(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
 ^https?:\/\/tqt\.weibo\.cn\/(?:api\/fortune\/decisionMaker|data\/collect\.php|sdk\/v\d+\/conf) url reject-dict
+^https?:\/\/bootrealtime\.uve\.weibo\.com\/v\d+\/ad\/realtime url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
-^https?:\/\/bootrealtime\.uve\.weibo\.com\/v\d+\/ad\/realtime url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
 ^https?:\/\/sdkapp\.uve\.weibo\.com\/interface\/sdk\/(?:get-lbs-cell-info\.php|sdkconfig\.php) url reject-dict
 
 # 四、开屏预下载清理、轻享版 portal 与 VIP 图标、主版全部页面净化（和 Surge 版同一个脚本）
+^https?:\/\/(?:bootpreload\.uve\.weibo\.com\/v\d+\/ad\/preload|sdkapp\.uve\.weibo\.com\/interface\/sdk\/sdkad\.php|wbapp\.uve\.weibo\.com\/(?:preload\/get_ad|wbapplua\/wbpullad\.lua))(?:\?|$) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
+^https?:\/\/m\.weibo\.cn\/c\/checkin\/ug\/v2\/signin\/signin url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
+^https?:\/\/(?:weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?!(?:get_coopen_ads|get_searching_info|hot_search_users|treehole|get_feedback|show|user_footprint_new|forbid_footprint)(?:&|$))\w+|new\.vip\.weibo\.cn\/(?:aj\/(?:appicon|iconstyle)\/\w+|littleskin\/preview)|dp\.im\.weibo\.cn\/entrance(?:\?|$)) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:push\/active|account\/login|device\/get|remind\/unread_count|client\/(?:publisher_list|abserver_list|get_grayfeature|interrupt)|!\/client\/light_skin|checkin\/[\w\/]*|groups\/(?:allgroups(?:\/v\d+)?|timeline)|cardlist|page|0?flowpage|flowlist|searchall|search\/(?:finder|container_discover|container_timeline)|!\/huati\/discovery_home_bottom_channels|container\/(?:asyn|get_item)|statuses\/(?:(?!.*[?&]c=weicoabroad)(?:container_detail(?=\?|$)|extend|show|longtext_show_batch)|container_detail_(?:comment|mix|forward)|container_timeline(?:_hot|_topic|_topicpage|_unread)?|unread_hot_timeline|unread_friends_timeline|unread_topic_timeline|friends\/timeline|friends_timeline|repost_timeline|video_mixtimeline)|\w{5}\/(?:statuses_unread_hot_timeline|timeline|cardlist)|comments\/(?:build_comments|mix_comments)|(?!.*[?&]c=weicoabroad)profile\/(?:me|userinfo|container_timeline|statuses\/tab|dealatt)|(?!.*[?&]c=weicoabroad)like\/set_like|friendships\/(?:create|destroy)|direct_messages\/user_list|messageflow\/notice|video\/(?:remind_info|home_channels|detail_frame|comment_half_screen|flow_video_list|flow_stream|flow_stream_cache|tiny_stream_video_list|full_screen_stream|tiny_stream_mid_detail|community_tab))(?:\?|$) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
-^https?:\/\/(?:bootpreload\.uve\.weibo\.com\/v\d+\/ad\/preload|sdkapp\.uve\.weibo\.com\/interface\/sdk\/sdkad\.php|wbapp\.uve\.weibo\.com\/(?:preload\/get_ad|wbapplua\/wbpullad\.lua))(?:\?|$) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
-^https?:\/\/(?:weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?!(?:get_coopen_ads|get_searching_info|hot_search_users|treehole|get_feedback|show|user_footprint_new|forbid_footprint)(?:&|$))\w+|new\.vip\.weibo\.cn\/(?:aj\/(?:appicon|iconstyle)\/\w+|littleskin\/preview)|dp\.im\.weibo\.cn\/entrance(?:\?|$)) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
-^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:push\/active|account\/login|device\/get|remind\/unread_count|client\/(?:publisher_list|abserver_list|get_grayfeature|interrupt)|!\/client\/light_skin|checkin\/[\w\/]*|groups\/(?:allgroups(?:\/v\d+)?|timeline)|cardlist|page|0?flowpage|flowlist|searchall|search\/(?:finder|container_discover|container_timeline)|!\/huati\/discovery_home_bottom_channels|container\/(?:asyn|get_item)|statuses\/(?:(?!.*[?&]c=weicoabroad)(?:container_detail(?=\?|$)|extend|show|longtext_show_batch)|container_detail_(?:comment|mix|forward)|container_timeline(?:_hot|_topic|_topicpage|_unread)?|unread_hot_timeline|unread_friends_timeline|unread_topic_timeline|friends\/timeline|friends_timeline|repost_timeline|video_mixtimeline)|\w{5}\/(?:statuses_unread_hot_timeline|timeline|cardlist)|comments\/(?:build_comments|mix_comments)|(?!.*[?&]c=weicoabroad)profile\/(?:me|userinfo|container_timeline|statuses\/tab|dealatt)|(?!.*[?&]c=weicoabroad)like\/set_like|friendships\/(?:create|destroy)|direct_messages\/user_list|messageflow\/notice|video\/(?:remind_info|home_channels|detail_frame|comment_half_screen|flow_video_list|flow_stream|flow_stream_cache|tiny_stream_video_list|full_screen_stream|tiny_stream_mid_detail|community_tab))(?:\?|$) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
```
</details>
- Scripts/sources/Hey-sayiwanna/WeiboPure.sgmodule · 更新成功 · +11 / -8

<details>
<summary>展开差异（+11 / -8）</summary>

```diff
@@ -1,11 +1,11 @@
 #!name=微博去广告与极致精简
+#!desc=v22：修复轻享版在「极简模式」关闭「首页推荐」后首页空白的问题；「默认进关注」参数仅对主版生效。v21：消息页「动态」删掉「微博任务」的「你完成了一项任务，快去领取奖励」等领红包通知；任务中心去掉活动大弹窗、回归红包等弹窗（任务、积分、提现照常）。v20：脚本同时兼容 Quantumult X（另有 WeiboPure.qx.conf），Surge 下效果不变。单模块同时接管「微博」与「微博轻享版（原国际版）」，无需再挂其他微博去广告模块。内置开屏/信息流/评论区/视频流去广告与双端「微博投票」水帖屏蔽、阻断点赞与刷视频突发「领金币/现金红包/限时宝箱」任务弹窗及桌面图标/底栏皮肤解锁；双端将推荐频道自动刷新周期推迟至60年（防32位整数溢出）并精准剔除微博大赏·精选等官方强塞活动栏，自由增删新频道不受限；阻断首页左上角超话入口切换与抽屉内容，首次进入搜索页直接去除顶部「错过了什么热搜」，去除视频半屏评论区左下角 AI 智搜圆钮，「我」页面只去每日签到排与不可关推广并完整跟随「更多功能」自由显隐；轻享版完整解锁「极简模式」15项本地持久化开关、个性图标并清除全部会员皇冠角标。
-#!desc=v20：脚本同时兼容 Quantumult X（另有 WeiboPure.qx.conf），Surge 下效果不变。单模块同时接管「微博」与「微博轻享版（原国际版）」，无需再挂其他微博去广告模块。内置开屏/信息流/评论区/视频流去广告与双端「微博投票」水帖屏蔽、阻断点赞与刷视频突发「领金币/现金红包/限时宝箱」任务弹窗及桌面图标/底栏皮肤解锁；双端将推荐频道自动刷新周期推迟至60年（防32位整数溢出）并精准剔除微博大赏·精选等官方强塞活动栏，自由增删新频道不受限；阻断首页左上角超话入口切换与抽屉内容，首次进入搜索页直接去除顶部「错过了什么热搜」，去除视频半屏评论区左下角 AI 智搜圆钮，「我」页面只去每日签到排与不可关推广并完整跟随「更多功能」自由显隐；轻享版完整解锁「极简模式」15项本地持久化开关、个性图标并清除全部会员皇冠角标。
 #!author=Hey-sayiwanna
 #!category=Surge去广告
+#!date=2026-12-08
+#!version=22
-#!date=2026-12-07
-#!version=20
 #!arguments=默认进关注:1,隐藏顶栏推荐:0,锁定推荐频道:0,屏蔽投票微博:1,热搜改单列:0,精简评论区:1,我的页宫格:8,精简我的页:1,精简消息页:1,去除AI智搜:1,轻享消息动态:1,脚本引擎:jsc
+#!arguments-desc=1. 默认进关注：1=主版每次打开默认停在「关注」页且不自动跳回推荐（默认），0=保持官方默认\n2. 隐藏顶栏推荐：0=保留顶栏「推荐」二字（默认），1=主版顶栏彻底隐藏「推荐」仅留「关注」\n3. 锁定推荐频道：0=不锁定个人频道，你在App内可随时自由添加/删除/排序新频道，同时将频道自动刷新推迟60年并自动剔除微博大赏·精选等官方活动栏（默认推荐）；也可填 热门/实时/同城 强制固定\n4. 屏蔽投票微博：1=在主版与轻享版关注、推荐/热门/实时/同城、探索发现、搜索、超话与视频流中自动过滤带「微博投票」卡片的水帖（含转发投票帖，不误伤带 AI 观点总结的普通微博，默认），0=保留\n5. 热搜改单列：0=保留原版双列热搜样式（默认），1=改为单列显示完整长标题\n6. 精简评论区：1=主版评论区对齐轻享版极简样式，去掉「首评」角标与全部会员皇冠/等级挂件（默认），0=保留原样\n7. 我的页宫格：8=保留主版「我」页面完整两排8个图标（默认），4=仅留第一排4个图标（相册·赞收藏·浏览记录·草稿箱）\n8. 精简我的页：1=去除VIP横幅与「每日签到/做任务」横排等不可关推广，默认底部只留「更多功能」栏，你在「更多功能」里开启的任何模块（如超话·钱包等）均原样显示（默认），0=仅去广告\n9. 精简消息页：1=去掉消息页左上角「发现群」并隐藏钱包·活动·微博小秘书等营销通知夹（不影响动态页，默认），0=仅去广告\n10. 去除AI智搜：1=移除帖子详情·视频半屏评论区左下角·搜索里的微博智搜/罗伯特AI图标及预载（默认），0=保留\n11. 轻享消息动态：1=轻享版初始默认开启消息动态模式（后续你在轻享版「我->极简模式设置->极简模式」里拨动任意一项开关均由 Surge 本地持久化接管并实时生效，默认），0=初始默认关闭\n12. 脚本引擎：jsc=极速高并发无排队（默认推荐），webview=兼容备用
-#!arguments-desc=1. 默认进关注：1=每次打开默认停在「关注」页且不自动跳回推荐（默认），0=保持官方默认\n2. 隐藏顶栏推荐：0=保留顶栏「推荐」二字（默认），1=主版顶栏彻底隐藏「推荐」仅留「关注」\n3. 锁定推荐频道：0=不锁定个人频道，你在App内可随时自由添加/删除/排序新频道，同时将频道自动刷新推迟60年并自动剔除微博大赏·精选等官方活动栏（默认推荐）；也可填 热门/实时/同城 强制固定\n4. 屏蔽投票微博：1=在主版与轻享版关注、推荐/热门/实时/同城、探索发现、搜索、超话与视频流中自动过滤带「微博投票」卡片的水帖（含转发投票帖，不误伤带 AI 观点总结的普通微博，默认），0=保留\n5. 热搜改单列：0=保留原版双列热搜样式（默认），1=改为单列显示完整长标题\n6. 精简评论区：1=主版评论区对齐轻享版极简样式，去掉「首评」角标与全部会员皇冠/等级挂件（默认），0=保留原样\n7. 我的页宫格：8=保留主版「我」页面完整两排8个图标（默认），4=仅留第一排4个图标（相册·赞收藏·浏览记录·草稿箱）\n8. 精简我的页：1=去除VIP横幅与「每日签到/做任务」横排等不可关推广，默认底部只留「更多功能」栏，你在「更多功能」里开启的任何模块（如超话·钱包等）均原样显示（默认），0=仅去广告\n9. 精简消息页：1=去掉消息页左上角「发现群」并隐藏钱包·活动·微博小秘书等营销通知夹（不影响动态页，默认），0=仅去广告\n10. 去除AI智搜：1=移除帖子详情·视频半屏评论区左下角·搜索里的微博智搜/罗伯特AI图标及预载（默认），0=保留\n11. 轻享消息动态：1=轻享版初始默认开启消息动态模式（后续你在轻享版「我->极简模式设置->极简模式」里拨动任意一项开关均由 Surge 本地持久化接管并实时生效，默认），0=初始默认关闭\n12. 脚本引擎：jsc=极速高并发无排队（默认推荐），webview=兼容备用
 
 [Rule]
 # 微博私有 HTTPDNS 与 Spotlight 词包秒拒：仅按域名与明文 HTTP appkey 路径精准秒断，严禁封禁共用网关 IP 以免误伤 m.weibo.cn / WBox 小程序
@@ -82,13 +82,16 @@
 
 [Script]
 # 极速接管「微博」主版与双端共用核心流（轻享版 c=weicoabroad 自动豁免长文展开/帖子详情/主页等透传接口，零缓冲直通提速）
+WeiboPure-Main = type=http-response,pattern=^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:push\/active|account\/login|device\/get|remind\/unread_count|client\/(?:publisher_list|abserver_list|get_grayfeature|interrupt)|!\/client\/light_skin|checkin\/[\w\/]*|groups\/(?:allgroups(?:\/v\d+)?|timeline)|cardlist|page|0?flowpage|flowlist|searchall|search\/(?:finder|container_discover|container_timeline)|!\/huati\/discovery_home_bottom_channels|container\/(?:asyn|get_item)|statuses\/(?:(?!.*[?&]c=weicoabroad)(?:container_detail(?=\?|$)|extend|show|longtext_show_batch)|container_detail_(?:comment|mix|forward)|container_timeline(?:_hot|_topic|_topicpage|_unread)?|unread_hot_timeline|unread_friends_timeline|unread_topic_timeline|friends\/timeline|friends_timeline|repost_timeline|video_mixtimeline)|\w{5}\/(?:statuses_unread_hot_timeline|timeline|cardlist)|comments\/(?:build_comments|mix_comments)|(?!.*[?&]c=weicoabroad)profile\/(?:me|userinfo|container_timeline|statuses\/tab|dealatt)|(?!.*[?&]c=weicoabroad)like\/set_like|friendships\/(?:create|destroy)|direct_messages\/user_list|messageflow\/notice|video\/(?:remind_info|home_channels|detail_frame|comment_half_screen|flow_video_list|flow_stream|flow_stream_cache|tiny_stream_video_list|full_screen_stream|tiny_stream_mid_detail|community_tab))(?:\?|$),requires-body=1,max-size=1572864,timeout=5,engine={{{脚本引擎}}},argument="默认进关注={{{默认进关注}}}&隐藏顶栏推荐={{{隐藏顶栏推荐}}}&锁定推荐频道={{{锁定推荐频道}}}&屏蔽投票微博={{{屏蔽投票微博}}}&热搜改单列={{{热搜改单列}}}&精简评论区={{{精简评论区}}}&我的页宫格={{{我的页宫格}}}&精简我的页={{{精简我的页}}}&精简消息页={{{精简消息页}}}&去除AI智搜={{{去除AI智搜}}}&轻享消息动态={{{轻享消息动态}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js,script-update-interval=86400
-WeiboPure-Main = type=http-response,pattern=^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:push\/active|account\/login|device\/get|remind\/unread_count|client\/(?:publisher_list|abserver_list|get_grayfeature|interrupt)|!\/client\/light_skin|checkin\/[\w\/]*|groups\/(?:allgroups(?:\/v\d+)?|timeline)|cardlist|page|0?flowpage|flowlist|searchall|search\/(?:finder|container_discover|container_timeline)|!\/huati\/discovery_home_bottom_channels|container\/(?:asyn|get_item)|statuses\/(?:(?!.*[?&]c=weicoabroad)(?:container_detail(?=\?|$)|extend|show|longtext_show_batch)|container_detail_(?:comment|mix|forward)|container_timeline(?:_hot|_topic|_topicpage|_unread)?|unread_hot_timeline|unread_friends_timeline|unread_topic_timeline|friends\/timeline|friends_timeline|repost_timeline|video_mixtimeline)|\w{5}\/(?:statuses_unread_hot_timeline|timeline|cardlist)|comments\/(?:build_comments|mix_comments)|(?!.*[?&]c=weicoabroad)profile\/(?:me|userinfo|container_timeline|statuses\/tab|dealatt)|(?!.*[?&]c=weicoabroad)like\/set_like|friendships\/(?:create|destroy)|direct_messages\/user_list|messageflow\/notice|video\/(?:remind_info|home_channels|detail_frame|comment_half_screen|flow_video_list|flow_stream|flow_stream_cache|tiny_stream_video_list|full_screen_stream|tiny_stream_mid_detail|community_tab))(?:\?|$),requires-body=1,max-size=1572864,timeout=5,engine={{{脚本引擎}}},argument="默认进关注={{{默认进关注}}}&隐藏顶栏推荐={{{隐藏顶栏推荐}}}&锁定推荐频道={{{锁定推荐频道}}}&屏蔽投票微博={{{屏蔽投票微博}}}&热搜改单列={{{热搜改单列}}}&精简评论区={{{精简评论区}}}&我的页宫格={{{我的页宫格}}}&精简我的页={{{精简我的页}}}&精简消息页={{{精简消息页}}}&去除AI智搜={{{去除AI智搜}}}&轻享消息动态={{{轻享消息动态}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js,script-update-interval=86400
 
 # 接管「微博轻享版」portal.php（含极简模式本地持久化、VIP专属设置去图标解锁、探索页/趋势页联动）、主版私信入口与桌面图标/皮肤解锁
+WeiboPure-IntlAndVip = type=http-response,pattern=^https?:\/\/(?:weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?!(?:get_coopen_ads|get_searching_info|hot_search_users|treehole|get_feedback|show|user_footprint_new|forbid_footprint)(?:&|$))\w+|new\.vip\.weibo\.cn\/(?:aj\/(?:appicon|iconstyle)\/\w+|littleskin\/preview)|dp\.im\.weibo\.cn\/entrance(?:\?|$)),requires-body=1,max-size=524288,timeout=5,engine={{{脚本引擎}}},argument="默认进关注={{{默认进关注}}}&隐藏顶栏推荐={{{隐藏顶栏推荐}}}&锁定推荐频道={{{锁定推荐频道}}}&屏蔽投票微博={{{屏蔽投票微博}}}&热搜改单列={{{热搜改单列}}}&精简评论区={{{精简评论区}}}&我的页宫格={{{我的页宫格}}}&精简我的页={{{精简我的页}}}&精简消息页={{{精简消息页}}}&去除AI智搜={{{去除AI智搜}}}&轻享消息动态={{{轻享消息动态}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js,script-update-interval=86400
-WeiboPure-IntlAndVip = type=http-response,pattern=^https?:\/\/(?:weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?!(?:get_coopen_ads|get_searching_info|hot_search_users|treehole|get_feedback|show|user_footprint_new|forbid_footprint)(?:&|$))\w+|new\.vip\.weibo\.cn\/(?:aj\/(?:appicon|iconstyle)\/\w+|littleskin\/preview)|dp\.im\.weibo\.cn\/entrance(?:\?|$)),requires-body=1,max-size=524288,timeout=5,engine={{{脚本引擎}}},argument="默认进关注={{{默认进关注}}}&隐藏顶栏推荐={{{隐藏顶栏推荐}}}&锁定推荐频道={{{锁定推荐频道}}}&屏蔽投票微博={{{屏蔽投票微博}}}&热搜改单列={{{热搜改单列}}}&精简评论区={{{精简评论区}}}&我的页宫格={{{我的页宫格}}}&精简我的页={{{精简我的页}}}&精简消息页={{{精简消息页}}}&去除AI智搜={{{去除AI智搜}}}&轻享消息动态={{{轻享消息动态}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js,script-update-interval=86400
 
 # 接管双端开屏广告预下载清理（清空本地缓存开屏订单）
+WeiboPure-Splash = type=http-response,pattern=^https?:\/\/(?:bootpreload\.uve\.weibo\.com\/v\d+\/ad\/preload|sdkapp\.uve\.weibo\.com\/interface\/sdk\/sdkad\.php|wbapp\.uve\.weibo\.com\/(?:preload\/get_ad|wbapplua\/wbpullad\.lua))(?:\?|$),requires-body=1,max-size=524288,timeout=5,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js,script-update-interval=86400
+
+# v21：任务中心（m.weibo.cn 签到页）去活动大弹窗、回归红包等弹窗，签到、任务、积分与提现照常
+WeiboPure-TaskCenter = type=http-response,pattern=^https?:\/\/m\.weibo\.cn\/c\/checkin\/ug\/v2\/signin\/signin,requires-body=1,max-size=524288,timeout=5,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js,script-update-interval=86400
-WeiboPure-Splash = type=http-response,pattern=^https?:\/\/(?:bootpreload\.uve\.weibo\.com\/v\d+\/ad\/preload|sdkapp\.uve\.weibo\.com\/interface\/sdk\/sdkad\.php|wbapp\.uve\.weibo\.com\/(?:preload\/get_ad|wbapplua\/wbpullad\.lua))(?:\?|$),requires-body=1,max-size=524288,timeout=5,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js,script-update-interval=86400
 
 [MITM]
+hostname = %APPEND% api.weibo.cn, mapi.weibo.com, weibointl.api.weibo.cn, dp.im.weibo.cn, m.weibo.cn, *.uve.weibo.com, tqt.weibo.cn, new.vip.weibo.cn, ai.s.weibo.com, sdkmonitor.biz.weibo.com
-hostname = %APPEND% api.weibo.cn, mapi.weibo.com, weibointl.api.weibo.cn, dp.im.weibo.cn, *.uve.weibo.com, tqt.weibo.cn, new.vip.weibo.cn, ai.s.weibo.com, sdkmonitor.biz.weibo.com
```
</details>
- Scripts/sources/KOP-XIAO/resource-parser.js · 更新成功 · +253 / -126

<details>
<summary>展开差异（+253 / -126）</summary>

```diff
@@ -1,5 +1,5 @@
 /** 
+☑️ 资源解析器 ©𝐒𝐡𝐚𝐰𝐧  ⟦2026-12-08 13:36⟧
-☑️ 资源解析器 ©𝐒𝐡𝐚𝐰𝐧  ⟦2026-12-07 09:53⟧
 ----------------------------------------------------------
 🛠 发现 𝐁𝐔𝐆 请反馈: https://t.me/ShawnKOP_Parser_Bot
 ⛳️ 关注 🆃🅶 相关频道: https://t.me/QuanX_API
@@ -176,8 +176,7 @@
         type: "select",
         key: "ntf",
         label: "解析通知",
+        description: "用 ntf 设置解析通知。正常导入及筛选无匹配项时默认静默。",
-        description:
-          "用 ntf 设置解析通知。默认提示解析异常。仅关键提醒时，正常筛空静默。",
         options: [
           { label: "异常提醒（默认）", value: "" },
           { label: "仅关键提醒", value: "0" },
@@ -1068,6 +1067,8 @@
 ];
 const ruleViaInterface = /^via-interface\s*=\s*\S+$/i;
 const ruleRegexLine = /^(?:domain|url)-regex\s*,/i;
+const rewriteProfileSection =
+  /^[ \t]*\[(?:body rewrite|filter(?:_local)?|header rewrite|map local|mitm|rewrite(?:_local)?|rule|script|url rewrite)\][ \t]*\r?$/im;
 var Paead = resourceParams.get("aead") ?? "";
 var Phost = resourceParams.get("host") ?? "";
 var Pcsha256 = version >= 646 ? (resourceParams.get("csha") ?? "") : "";
@@ -1176,6 +1177,35 @@
   return sni || host;
 }
 
+function VLESSWebSocketTLS(sni, host, verification, override, source) {
+  sni = TLSHostValue(sni);
+  host = TLSHostValue(host);
+  if (!sni || !host || sni.toLowerCase() == host.toLowerCase())
+    return { host: sni || host, verification };
+  if (sni.toLowerCase() == "off" || !NodeHostname(host)) {
+    return { host: TLSWebSocketHost(sni, host), verification };
+  }
+  if (!Phost) {
+    // WSS 以 Host 路由请求。可单独指定证书校验域名时，保留来源的有效校验对象。
+    if (
+      !TLSCertDomainValue(override) &&
+      !Pcsha256 &&
+      !Ppsha256 &&
+      (!verification || verification == "true") &&
+      sni.includes(".") &&
+      NodeHostname(sni)
+    ) {
+      verification = TLSCertDomainValue(sni) || verification;
+    }
+    source.tlsAdjustment ??= {
+      protocol: "vless",
+      reason:
+        "已按来源 WebSocket Host 导入，Quantumult X 同时用该域名发起 TLS 握手",
+    };
+  }
+  return { host, verification };
+}
+
 function TLSFromURI(uri) {
   var query = uri.split("#", 1)[0].split("?").slice(1).join("?");
   var verification = "";
@@ -1227,12 +1257,13 @@
   ssocks: "SOCKS",
 };
 const nodeSkipped = new Map();
+const nodeTLSAdjustments = [];
-const hy2TLSAdjustments = [];
 const preparedNodeSources = [];
 const noticeExampleLimit = 3;
 const noticeDetailNumbers = ["1️⃣", "2️⃣", "3️⃣"];
 const noticeDetailLimit = noticeDetailNumbers.length;
 const nodeIssues = [];
+const githubRawHint = "请使用 GitHub 原始文件（Raw）链接。";
 const clashProviderEntries = new Map();
 var loonProfile, loonRemote, loonConnections, rocketProfile;
 if (
@@ -2018,9 +2049,10 @@
   type0 = "sub-http";
   $done({ content: ResourceParse() });
 } else if (rocketSubscription) {
+  NotifyNodeResult(0, {
+    failed: true,
+    nextStep: "订阅分享链接无效，请检查封装的 HTTP(S) 地址。",
+  });
-  NotifyResource("❌ 订阅分享链接无效", [
-    "请检查分享链接中封装的 HTTP(S) 订阅地址。",
-  ]);
   $done({ error: "订阅分享链接无效，请检查封装的 HTTP(S) 地址。" });
 } else if (
   retryUserAgent &&
@@ -2058,7 +2090,9 @@
           ? "ALPN 格式无效，请填写 h2、http/1.1 或有效的十六进制。"
           : "");
   if (parameterError) {
+    if (nodeTarget)
+      NotifyNodeResult(0, { failed: true, nextStep: parameterError });
+    else NotifyResource("❌ 资源参数无效", [parameterError]);
-    NotifyResource("❌ 资源参数无效", [parameterError]);
     return FailResource(parameterError);
   }
   try {
@@ -2166,8 +2200,13 @@
       var kind = typec.split("-")[0];
       var category = { server: "节点", rewrite: "重写", filter: "分流" }[kind];
       var action = ResourceAddAction(link0, Field[kind], "重新添加的资源");
+      var title = nodeTarget
+        ? PRelay
+          ? "⚠️ 未生成代理链规则"
+          : "⚠️ 节点未导入"
+        : "⚠️ 资源添加类型有误";
       NotifyResource(
+        title,
-        "⚠️ 资源添加类型有误",
         [
           category
             ? "检测为" + category + "资源。"
@@ -2226,7 +2265,7 @@
           : "节点";
     var title = kind + "解析中断";
     var reason = err.nodeReason || title + "，请检查资源格式与解析参数。";
+    if (kind == "节点") NotifyNodeResult(0, { failed: true, nextStep: reason });
-    if (kind == "节点") NotifyNodeResult(0, "❌ " + title, reason);
     else NotifyResource("❌ " + title, [reason]);
     return FailResource(reason);
   }
@@ -2398,9 +2437,10 @@
 
 function FailInput(title, step, body) {
   if (RequestNodeUARetry(body)) return "";
+  var reason = title + "。" + step;
+  if (nodeTarget) NotifyNodeResult(0, { failed: true, nextStep: reason });
-  if (nodeTarget) NotifyNodeResult(0, "❌ " + title, step);
   else NotifyResource("❌ " + title, [step]);
+  return FailResource(reason);
-  return FailResource(title + "。" + step);
 }
 
 function ResourceParse(body, routingRules) {
@@ -2550,7 +2590,7 @@
     return "";
   } else if (type0 == "unknown") {
     if (nodeTarget && HttpProxyParts(content0)) {
+      NotifyNodeResult(1, { nodeContent: content0.trim(), relay: false });
-      NotifyNodeResult(1, "", "", content0.trim());
       return content0;
     }
     if (typeQ == "rewrite" && content0.split("\n").every(IsRuleMetadata)) {
@@ -2565,10 +2605,10 @@
   }
 
   if (flag == 1) {
+    var keptSources = nodeTLSAdjustments.length ? [] : undefined;
-    var keptSources = hy2TLSAdjustments.length ? [] : undefined;
     var nodes = isQuanX(
       total.join("\n"),
+      keptSources ? nodeTLSAdjustments : undefined,
-      keptSources ? hy2TLSAdjustments : undefined,
       keptSources,
     );
     function filterNodes(predicate) {
@@ -2611,7 +2651,7 @@
     } catch (err) {
       nodeCounts.filtered = converted - nodes.length;
       var reason = filterParameter + " 筛选正则无效，请检查参数。";
+      NotifyNodeResult(0, { failed: true, nextStep: reason });
-      NotifyNodeResult(0, "❌ 节点解析中断", reason);
       return FailResource(reason);
     }
     if (nodes.length && Psfilter) {
@@ -2670,30 +2710,32 @@
         expire_date: 1854193966,
       };
     }
-    NotifyNodeResult(nodes.length, "", "", nodeContent, [
-      ...adjustmentGroups.values(),
-    ]);
     var allFiltered = converted > 0 && nodeCounts.filtered == converted;
+    var failure = "";
     if (!output && !allFiltered) {
       if (PNS)
+        failure = "未能导入节点，共跳过 " + PNS + " 条。请查看解析通知。";
+      else if (
+        !nodeCounts.emptyList ||
+        !(clashProviderEntries.size || loonRemote?.count)
-        return FailResource(
-          "未能导入节点，共跳过 " + PNS + " 条。请查看解析通知。",
-        );
-      if (
-        nodeCounts.emptyList &&
-        (clashProviderEntries.size || loonRemote?.count)
-      )
-        return "";
-      if (
-        type0 == "Clash" &&
-        (clashProviderEntries.size || nodeIssues.length)
       ) {
+        if (
+          type0 == "Clash" &&
+          (clashProviderEntries.size || nodeIssues.length)
+        ) {
+          failure = "Clash 资源没有可直接导入的节点。请查看解析通知。";
+        } else if (type0 != "Clash" && typec != "server-sip008") {
+          failure = "资源中没有可导入的节点。";
+        }
-        return FailResource("Clash 资源没有可直接导入的节点。请查看解析通知。");
       }
-      if (type0 != "Clash" && typec != "server-sip008")
-        return FailResource("资源中没有可导入的节点。");
     }
+    NotifyNodeResult(nodes.length, {
+      failed: !!failure,
+      filteredOut: allFiltered,
+      nodeContent,
+      adjustments: [...adjustmentGroups.values()],
+    });
+    return failure ? FailResource(failure) : output;
-    return output;
   }
   // 说明先随规则完成转换和筛选，输出到不支持说明的客户端时才降级。
   var rows = total.split("\n").map(RuleNoteOutput);
@@ -2823,64 +2865,78 @@
 
 function NotifyNodeResult(
   kept,
+  {
+    failed = false,
+    filteredOut = false,
+    nextStep = "",
+    nodeContent = "",
+    adjustments = [],
+    relay = !!PRelay,
+  } = {},
-  title = "",
-  nextStep = "",
-  nodeContent = "",
-  adjustments = [],
 ) {
   var reasons = Array.from(nodeSkipped.values());
+  var showSummary = Pntf0 == 1;
+  var showDetails = showSummary || Pcnt;
+  if (!showDetails) adjustments = [];
+  var issues =
+    kept && !showDetails
+      ? nodeIssues.filter((issue) => issue !== githubRawHint)
+      : nodeIssues;
   var adjusted = adjustments.reduce((sum, group) => sum + group.count, 0);
+  var hostAdjusted = adjustments.reduce(
+    (sum, group) => sum + (group.label == "VLESS" ? group.count : 0),
+    0,
+  );
   var providerCount = clashProviderEntries.size;
   var action =
     providerCount && !(version && version < 670)
       ? AddResourceURL({ server_remote: [...clashProviderEntries.values()] })
       : LoonRemoteAction();
   var critical =
-    adjusted > 0 ||
     reasons.some((item) => item.critical) ||
+    issues.length > 0 ||
-    nodeIssues.length > 0 ||
     providerCount > 0 ||
     !!(loonRemote?.count || loonRemote?.skipped);
-  var showSummary = Pntf0 == 1;
   var showNodes = Pcnt && nodeContent != "";
+  var emptyList = nodeCounts.emptyList && !PNS && !critical && !failed;
+  var hasResult = !failed && (kept > 0 || emptyList || filteredOut);
-  var filteredOut = !kept && nodeCounts.filtered > 0;
-  var emptyList = nodeCounts.emptyList && !PNS && !critical && !title;
-  var hasResult = kept > 0 || emptyList || (filteredOut && Pntf0 == 0);
   if (
     !ShouldNotifyResult(
       hasResult,
       PNS,
+      critical,
-      critical || !!title,
       showNodes || !!nodeFlow || (Pcnt && filteredOut),
     )
   )
     return;
 
+  var title;
+  if (kept) {
+    if (relay)
+      title = PNS
+        ? "⚠️ 已生成 " + kept + " 条代理链规则"
+        : "✅ 代理链规则生成成功";
+    else title = PNS ? "⚠️ 已导入 " + kept + " 条节点" : "✅ 节点导入成功";
+  } else if (filteredOut) {
+    title =
+      (PNS ? "⚠️ " : "ℹ️ ") + (relay ? "筛选后无代理链规则" : "筛选后无节点");
+  } else if (emptyList) {
+    title = "ℹ️ 节点列表为空";
+  } else if (!failed && (providerCount || loonRemote?.count)) {
+    title = "ℹ️ 暂无节点导入";
+  } else {
+    title = relay ? "❌ 代理链规则生成失败" : "❌ 节点导入失败";
-  var skipInTitle = !title && kept > 0 && PNS > 0;
-  if (!title) {
-    if (emptyList) title = "ℹ️ 节点列表为空";
-    else if (!kept && providerCount && !PNS && !filteredOut)
-      title = "ℹ️ 检测到 Clash 子订阅";
-    else if (!PNS && loonRemote?.count && !filteredOut)
-      title = "ℹ️ 检测到 Loon 远程资源";
-    else if (!kept) title = filteredOut ? "⚠️ 筛选后无节点" : "❌ 未导入节点";
-    else if (PNS) title = "⚠️ " + PNS + " 条节点未导入";
-    else if (adjusted) title = "⚠️ 节点校验设置已调整";
-    else if (critical) title = "⚠️ 节点处理需检查";
-    else if (showNodes) title = "ℹ️ 节点解析明细";
-    else title = showSummary ? "✅ 节点解析完成" : "ℹ️ 订阅流量";
-  }
-  var showAllCounts = showSummary || Pcnt;
-  var counts = ["保留 " + kept + " 条"];
-  for (var [label, count] of [
-    ["筛除", nodeCounts.filtered],
-    ["跳过", PNS],
-    ["去重", nodeCounts.duplicates],
-  ]) {
-    if (!(label == "跳过" && skipInTitle) && (count || showAllCounts))
-      counts.push(label + " " + count + " 条");
   }
+  var counts = [];
+  if (!kept || !PNS)
+    counts.push((relay ? "已生成 " : "已导入 ") + kept + " 条");
+  if (PNS) counts.push((relay ? "未生成 " : "未导入 ") + PNS + " 条");
+  if (nodeCounts.filtered) counts.push("筛除 " + nodeCounts.filtered + " 条");
+  if (nodeCounts.duplicates)
+    counts.push("去重 " + nodeCounts.duplicates + " 条");
+  if (adjusted > hostAdjusted)
+    counts.push("校验调整 " + (adjusted - hostAdjusted) + " 条");
+  if (hostAdjusted) counts.push("连接调整 " + hostAdjusted + " 条");
-  if (adjusted) counts.push("校验调整 " + adjusted + " 条");
 
   var details = [];
   if (nextStep) details.push(nextStep);
@@ -2890,7 +2946,7 @@
     !emptyList &&
     !PNS &&
     !providerCount &&
+    !issues.length &&
-    !nodeIssues.length &&
     !loonRemote?.count &&
     !loonRemote?.skipped
   ) {
@@ -2916,7 +2972,7 @@
       limit - details.length,
     ),
   );
+  details.push(...issues.slice(0, limit - details.length));
-  details.push(...nodeIssues.slice(0, limit - details.length));
   if (showSummary) {
     if (nodeCounts.unnamed)
       details.push("补全 " + nodeCounts.unnamed + " 个空节点名。");
@@ -3362,6 +3418,15 @@
   var encodedPayload;
   if (IsHTML(subs)) {
     type = "web";
+  } else if (
+    typeQ == "rewrite" &&
+    Pdst !== "filter" &&
+    (!typeU || typeU == "X" || typeU == "module") &&
+    /^[ \t]*\[proxy\][ \t]*\r?$/im.test(subs) &&
+    rewriteProfileSection.test(subs)
+  ) {
+    typec = "rewrite-surge-profile";
+    type = "sgmodule";
   } else if ((vmessRecords = ReadVMessShareJSON(subs))) {
     typec = "server-v2rayn-json";
     type = allowNodeExtensions ? "Subs" : "wrong-field";
@@ -3631,12 +3696,13 @@
     }
     names.add(name.trim());
     nodes.push(finalRow);
+    var adjustment = source?.tlsAdjustment;
+    if (adjustment)
-    if (source?.hy2TLSAdjustment)
       RecordNodeReason(
         adjustments,
+        adjustment.protocol,
+        adjustment.reason,
+        false,
-        "hysteria2",
-        source.hy2TLSAdjustment,
-        true,
         source,
       );
   }
@@ -3820,8 +3886,7 @@
 
 function ToRaw(cnt) {
   var raw = cnt.split("\n").map(rawtest).filter(Boolean).join("\n");
+  nodeIssues.push(githubRawHint);
-  var step = "请使用 GitHub 原始文件（Raw）链接。";
-  nodeIssues.push(step);
   return raw || cnt;
 }
 
@@ -5867,8 +5932,8 @@
     if (hy2Kind) {
       node = LoonProfileEndpoint(HY2Convert(hy2Kind, list0[i], source), source);
       if (node) {
+        if (!PRelay && source.tlsAdjustment)
+          nodeTLSAdjustments[QXlist.length] = source;
-        if (!PRelay && source.hy2TLSAdjustment)
-          hy2TLSAdjustments[QXlist.length] = source;
         QXlist.push(node);
       }
       continue;
@@ -6022,7 +6087,11 @@
           if (Pudp != 0) candidate = XUDP(candidate, Pudp);
           if (Ptfo != 0) candidate = XTFO(candidate, Ptfo);
           candidate = LoonProfileEndpoint(candidate, source);
+          if (candidate) {
+            if (!PRelay && source.tlsAdjustment)
+              nodeTLSAdjustments[QXlist.length] = source;
+            QXlist.push(candidate);
+          }
-          if (candidate) QXlist.push(candidate);
         } catch (err) {
           NodeSkip(
             sourceType,
@@ -6330,6 +6399,7 @@
 }
 
 function ReadShareURI(row) {
+  row = row.replace(/\r$/, "");
   var parts =
     /^[a-z][\w+.-]*:\/\/([^?#\r\n]+)(?:\?([^#\r\n]*))?(?:#([^\r\n]*))?$/i.exec(
       row,
@@ -6455,6 +6525,7 @@
     NodeInvalid("当前目标格式无法保留禁用 SNI 的设置");
   var fields = [(socks ? "socks5" : protocol) + "=" + host + ":" + port];
   var reality;
+  var verification;
   if (socks) {
     if ((secret && !user) || (user && !secret))
       NodeInvalid("SOCKS 认证字段不完整");
@@ -6548,7 +6619,26 @@
     }
     if (ws || http) {
       fields.push("obfs=" + (http ? "http" : tls ? "wss" : "ws"));
+      var obfsHost;
+      if (
+        tls &&
+        protocol == "vless" &&
+        !reality &&
+        !options.pcs &&
+        !options.pinsha256
+      ) {
+        var wss = VLESSWebSocketTLS(
+          sni,
+          wsHost,
+          node.uri ? TLSFromURI(node.uri) : node.verification,
+          Pcert0,
+          source,
+        );
+        obfsHost = wss.host;
+        verification = wss.verification;
+      } else {
+        obfsHost = tls ? TLSWebSocketHost(sni, wsHost) : TLSHostValue(wsHost);
+      }
-      var obfsHost = tls ? TLSWebSocketHost(sni, wsHost) : TLSHostValue(wsHost);
       if (obfsHost) fields.push("obfs-host=" + obfsHost);
       var path = options.path || options.wspath || options["obfs-uri"] || "/";
       fields.push(SharePathField(path));
@@ -6564,7 +6654,10 @@
   }
   if (tls && !reality) {
     fields.push(
+      TLSCertParam(
+        Pcert0,
+        verification ?? (node.uri ? TLSFromURI(node.uri) : node.verification),
+      ),
-      TLSCertParam(Pcert0, node.uri ? TLSFromURI(node.uri) : node.verification),
     );
     if (PTls13 == 1) fields.push("tls13=true");
   }
@@ -7184,6 +7277,7 @@
 
 function NodeBool(value, fallback) {
   if (value === undefined) return fallback;
+  if (typeof value == "string") value = value.trim();
   if (
     value === true ||
     value === 1 ||
@@ -7214,6 +7308,7 @@
 
 function NodePin(value) {
   if (value === undefined || value === "") return "";
+  if (typeof value == "string") value = value.trim();
   if (
     typeof value != "string" ||
     !/^(?:[0-9a-f]{64}|(?:[0-9a-f]{2}:){31}[0-9a-f]{2})$/i.test(value)
@@ -7228,14 +7323,17 @@
   if (!text.trim()) return fields;
   text.split(/,[ \t]*(?=[a-z][\w-]*[ \t]*=)/i).forEach(function (part) {
     var m = part.trim().match(/^([a-z][\w-]*)[ \t]*=([\s\S]*)$/i);
+    if (!m) NodeInvalid("节点字段无效");
+    var key = m[1].toLowerCase();
-    if (!m || m[1].toLowerCase() in fields) NodeInvalid("节点字段无效或重复");
     var value = m[2].trim();
     if (quoted && /^["']/.test(value)) {
       if (value.length < 2 || value.slice(-1) != value[0])
         NodeInvalid("字段引号不完整");
       value = value.slice(1, -1);
     }
+    if (key in fields && fields[key] !== value)
+      NodeInvalid("节点字段重复且值不同");
+    fields[key] = value;
-    fields[m[1].toLowerCase()] = value;
   });
   return fields;
 }
@@ -7253,7 +7351,8 @@
     var value = decodeURIComponent(
       formEncoding ? raw.replace(/\+/g, " ") : raw,
     );
+    if (key in params && params[key] !== value)
+      NodeInvalid("URI 参数重复且值不同");
-    if (key in params) NodeInvalid("URI 参数重复");
     params[key] = value;
   });
   return params;
@@ -7275,14 +7374,17 @@
   var allowInsecure = NodeBool(params.allowinsecure);
   var insecure = NodeBool(params.insecure, allowInsecure ?? false);
   var ports = address[2] || "443";
+  var obfs = params.obfs?.trim().toLowerCase();
+  var gecko = obfs == "gecko";
-  var gecko = /^gecko$/i.test(params.obfs || "");
   var geckoKey = params["gecko-password"];
   if (
+    obfs != "none" &&
+    obfs != "plain" &&
+    ((gecko && params["salamander-password"] !== undefined) ||
+      (!gecko && geckoKey !== undefined) ||
+      (geckoKey !== undefined &&
+        params["obfs-password"] !== undefined &&
+        geckoKey !== params["obfs-password"]))
-    (gecko && params["salamander-password"] !== undefined) ||
-    (!gecko && geckoKey !== undefined) ||
-    (geckoKey !== undefined &&
-      params["obfs-password"] !== undefined &&
-      geckoKey !== params["obfs-password"])
   ) {
     NodeInvalid("混淆模式与密钥字段冲突");
   }
@@ -7302,8 +7404,8 @@
     certPin,
     chainAndPin: !insecure && !!certPin,
     udp: params.udp,
+    obfs,
+    key: obfs
-    obfs: params.obfs,
-    key: params.obfs
       ? params["obfs-password"] ||
         params[gecko ? "gecko-password" : "salamander-password"]
       : params["salamander-password"],
@@ -7351,7 +7453,6 @@
     sni: p.sni,
     verification: skipVerify ? "false" : verifyName || "true",
     certPin: pin,
-    pinOnly: !!pin,
     udp: p["udp-relay"],
     key: p[gecko ? "gecko-password" : "salamander-password"],
     obfs: gecko ? "gecko" : undefined,
@@ -7384,7 +7485,7 @@
       NodeVerifyName(node["name-cert-verify"]) ||
       (skipVerify ? "false" : "true"),
     certPin: node.fingerprint,
+    clashFingerprint: !!node.fingerprint,
-    pinOnly: !!node.fingerprint,
     udp: node.udp,
     obfs: node.obfs,
     key: node.obfs ? node["obfs-password"] : undefined,
@@ -7567,22 +7668,19 @@
   var keyOverride = Ppsha256 && NodePin(decodeURIComponent(Ppsha256));
   var hasPinOverride = certOverride || keyOverride;
   var sourceDisabled = verification == "false";
+  // Clash 指纹可以指向 CA 或服务端证书。QuanX 的证书指纹只匹配服务端证书。
   if (
+    (node.clashFingerprint ||
+      (!node.native && sourceDisabled && (certPin || keyPin))) &&
-    node.chainAndPin &&
-    !hasPinOverride &&
-    verifyOverride != "false" &&
-    !verifyByName
-  ) {
-    NodeInvalid("Quantumult X 无法同时保留 Hy2 的证书链校验与证书指纹");
-  }
-  // 来源的指纹方式须能等价转换，或由明确指定的校验方式替代。
-  if (
-    (node.pinOnly || (!node.native && sourceDisabled && (certPin || keyPin))) &&
     !hasPinOverride &&
     verifyOverride != "false" &&
     !verifyByName
   ) {
+    NodeInvalid(
+      node.clashFingerprint
+        ? "无法区分 Clash 指纹指定的是服务端还是 CA 证书"
+        : "来源关闭证书校验且设置了指纹，请指定校验方式",
+    );
-    NodeInvalid("当前目标格式无法等价保留仅凭指纹验证的设置");
   }
   verification = verifyOverride || verification;
 
@@ -7605,7 +7703,7 @@
       : keyPin || (certPin && certPin != certOverride);
     if (
       conflict ||
+      node.clashFingerprint ||
-      node.pinOnly ||
       node.chainAndPin ||
       (verification && verification != "true")
     ) {
@@ -7626,6 +7724,11 @@
     );
     return { verification, certPin: "", keyPin: "" };
   }
+  if (node.chainAndPin) {
+    adjustments.push(
+      "已保留源证书指纹。Quantumult X 仅核对指纹，无法同时验证证书链",
+    );
+  }
   if (certPin && keyPin) {
     adjustments.push("同时设置了证书和公钥指纹，已采用公钥指纹");
     certPin = "";
@@ -7645,8 +7748,9 @@
   if (node.native) host = node.host; // 保留原生地址的方括号写法或无括号写法。
   if (!NodeSafeValue(node.auth))
     NodeInvalid("认证密码缺失或含 QuanX 无法安全表示的字符");
+  var sni =
+    typeof node.sni == "string" ? node.sni.trim() || undefined : node.sni;
+  if (sni !== undefined && !NodeHostname(sni)) NodeInvalid("SNI 无效");
-  if (node.sni !== undefined && !NodeHostname(node.sni))
-    NodeInvalid("SNI 无效");
   var hopping =
     node.ports === undefined || node.ports === ""
       ? ""
@@ -7671,20 +7775,16 @@
     NodeInvalid("QuanX 端口跳跃仅支持 5–3600 秒的固定间隔");
   }
   // ⟦2026-11-20 12:11⟧ obfs=none/plain 表示无混淆，输出时省略 Salamander 密钥。
+  var obfs =
+    typeof node.obfs == "string" ? node.obfs.trim().toLowerCase() : node.obfs;
+  var plainObfs = obfs == "none" || obfs == "plain";
+  var gecko = obfs == "gecko";
+  if (obfs && !plainObfs && !gecko && obfs != "salamander")
-  var plainObfs =
-    typeof node.obfs == "string" && /^(?:none|plain)$/i.test(node.obfs);
-  if (plainObfs && node.key !== undefined && node.key !== "")
-    NodeInvalid("无混淆设置与混淆密钥冲突");
-  var gecko = typeof node.obfs == "string" && /^gecko$/i.test(node.obfs);
-  if (node.obfs && !plainObfs && !gecko && node.obfs != "salamander")
     NodeInvalid("不支持此 Hysteria2 混淆类型");
   if (gecko && version < 969) NodeInvalid("Gecko 需要 build 969+");
   if (gecko && node.geckoSizing)
     NodeInvalid("当前目标格式不能保留 Gecko 自定义报文大小");
+  if (!plainObfs && (node.key !== undefined || obfs == "salamander" || gecko)) {
-  if (
-    !plainObfs &&
-    (node.key !== undefined || node.obfs == "salamander" || gecko)
-  ) {
     if (
       !NodeSafeValue(node.key) ||
       encodeURIComponent(node.key).replace(/%[A-F0-9]{2}/g, "x").length < 4
@@ -7731,7 +7831,7 @@
   }
   var fields = {
     password: node.auth,
+    "tls-host": sni,
-    "tls-host": node.sni,
     "tls-verification": verification,
     "tls-cert-sha256": certPin,
     "tls-pubkey-sha256": keyPin,
@@ -7796,7 +7896,12 @@
               : HY2Clash(input),
       adjustments,
     );
+    if (adjustments.length) {
+      source.tlsAdjustment ??= {
+        protocol: "hysteria2",
+        reason: adjustments.join("。"),
+      };
+    }
-    if (adjustments.length) source.hy2TLSAdjustment ??= adjustments.join("。");
     return row;
   } catch (err) {
     return NodeSkip(
@@ -8121,6 +8226,7 @@
 //vls = VLESS,1.1.1.1,443,"b0dd64e4-0fbd-4038-9139-d1f32a68a0dc",transport=ws,path=patha,host=host.com,udp=true,over-tls=true,tls-name=sni.co
 function VL2QX(subs, Pudp, Ptfo, Pcert0, PTls13, source) {
   var nvless = [];
+  var verification;
   var cnt = subs.split("vless://")[1];
   var uri = cnt.split("#", 1)[0];
   if (
@@ -8184,7 +8290,26 @@
     }
     if (obfs == "obfs=wss") {
       var options = NodeQuery(uri.slice(uri.indexOf("?") + 1), false);
+      var wssHost;
+      if (
+        options.security == "tls" &&
+        options.pbk === undefined &&
+        options.sid === undefined &&
+        !options.pcs &&
+        !options.pinsha256
+      ) {
+        var wss = VLESSWebSocketTLS(
+          options.peer || options.sni,
+          options.host,
+          TLSFromURI(cnt),
+          Pcert0,
+          source,
+        );
+        wssHost = wss.host;
+        verification = wss.verification;
+      } else {
+        wssHost = TLSWebSocketHost(options.peer || options.sni, options.host);
+      }
-      var wssHost = TLSWebSocketHost(options.peer || options.sni, options.host);
       thost = wssHost ? "obfs-host=" + wssHost : "";
       if (options.path) puri = SharePathField(options.path);
     } else {
@@ -8214,7 +8339,7 @@
   }
   if (obfs == "obfs=wss" || obfs == "obfs=over-tls") {
     ptls13 = PTls13 == 1 ? "tls13=true" : "tls13=false";
+    pcert = TLSCertParam(Pcert0, verification ?? TLSFromURI(cnt));
-    pcert = TLSCertParam(Pcert0, TLSFromURI(cnt));
   } else {
     pcert = "";
     ptls13 = "";
@@ -8779,7 +8904,7 @@
   var hasOutput = kept > 0 || hostnameCount > 0;
   var filteredOut =
     !hasOutput && (report.filtered > 0 || report.hostnameFiltered > 0);
+  var hasResult = hasOutput || emptyList || filteredOut;
-  var hasResult = hasOutput || emptyList || (filteredOut && Pntf0 == 0);
   var showPreview = preview.length > 0;
   var failures = report.failures;
   var compatibility = [];
@@ -8792,7 +8917,7 @@
   var changed = report.warnings.length;
   var hostnameFailures = report.hostnameFailures;
   var hostnameIssues = hostnameFailures.length;
+  var hostnameFilteredOut = report.hostnameEmpty && (Pntf0 == 1 || Pcnt);
-  var hostnameFilteredOut = report.hostnameEmpty && (Pntf0 != 0 || Pcnt);
   var ruleSets = report.ruleSets?.length || 0;
   var action = ruleSets
     ? version && version < 670
@@ -8812,7 +8937,6 @@
   var critical =
     changed > 0 ||
     hostnameIssues > 0 ||
-    hostnameFilteredOut ||
     failures.some((item) => item.critical) ||
     remoteDetails.length > 0;
   if (
@@ -8921,6 +9045,7 @@
     inComment = false,
     sectionInComment = false;
   var loonModule = typec == "rewrite-loon" || IsLoonPlugin();
+  var surgeProfile = typec == "rewrite-surge-profile";
   for (var i = 0; i < cnt.length; i++) {
     if (cnt[i]) {
       var originalRewrite = cnt[i].replace(/\r$/, "");
@@ -8948,9 +9073,11 @@
       }
       if (/^\[[^\]]+\]$/.test(cnti)) {
         section = cnti.toLowerCase();
+        if (surgeProfile && section == "[filter]") section = "[rule]";
         sectionInComment = inComment;
         continue;
       }
+      if (surgeProfile && !rewriteProfileSection.test(section)) continue;
       if (/^hostname\s*=/i.test(cnti)) {
         cnt0.push(originalRewrite);
         continue;
```
</details>

## 失败

- Scripts/sources/Hey-sayiwanna/PDDPure.v2.js · HTTP 404 / curl 22 · curl: (22) The requested URL returned error: 404 
- Scripts/sources/Hey-sayiwanna/SanlianPure.sgmodule · HTTP 404 / curl 22 · curl: (22) The requested URL returned error: 404 
- Scripts/sources/Hey-sayiwanna/SanlianPure.v10.js · HTTP 404 / curl 22 · curl: (22) The requested URL returned error: 404 
- Scripts/sources/Hey-sayiwanna/SanlianPure.v9.js · HTTP 404 / curl 22 · curl: (22) The requested URL returned error: 404 
- Scripts/sources/Hey-sayiwanna/TaobaoFlashPure.sgmodule · HTTP 404 / curl 22 · curl: (22) The requested URL returned error: 404 
- Scripts/sources/Hey-sayiwanna/TaobaoFlashPure.v9.js · HTTP 404 / curl 22 · curl: (22) The requested URL returned error: 404 
- Scripts/sources/ddgksf2013/Scripts/dongqiudi.js · 格式化失败，保留原始下载内容
- Scripts/sources/ddgksf2013/Scripts/nicegram_body.js · 格式化失败，保留原始下载内容
- Scripts/sources/test/testA.js · 格式化失败，保留原始下载内容
- Scripts/sources/test/testB.js · 格式化失败，保留原始下载内容

## 统计

目录 15 · 资源 210 · 插件 22 · 脚本 159 · 其他 29
成功 204 · 新增 0 · 更新 8 · 无变化 196
下载失败 6 · 写入失败 0 · 格式化失败 4

## 更新

- Scripts/mirrors/Hey-sayiwanna/AppleDirect.sgmodule · 新增成功 · +60 / -0

<details>
<summary>展开差异（+60 / -0）</summary>

```diff
@@ -0,0 +1,60 @@
+#!name=苹果直连 v8（仅 App Store / Apple Music / 图书 / 云上贵州直连 + 广告秒断）
+#!desc=白名单精简架构：仅对 App Store（浏览/搜索/预览视频/下载更新，含 se2 与 apptrailers）、Apple Music（流媒体与曲库，排除 tv.applemusic.com）、Apple 图书（books.apple.com / books.itunes.apple.com / apple-ibooks.cn）及中国区云上贵州（icloud.com.cn / icloud-content.com.cn / apple.com.cn）走 DIRECT 直连提速；其余苹果服务（Apple News、Apple 播客、Apple TV 策略组、定位、地图、天气、国际区 iCloud 等）完全不触碰，交由外层配置各自策略组分流；同时用 pre-matching + REJECT-NO-DROP 秒断 fides-pol 空记录域名、Apple Search Ads 归因（api-adservices.apple.com）与内置 iAd 广告。
+
+[Rule]
+# 1. 苹果无解析记录联邦学习域名、搜索广告归因与内置 iAd 广告秒断（零 DNS 查询、省掉 650ms DNS 与挂死等待）
+DOMAIN,fides-pol.apple.com,REJECT-NO-DROP,pre-matching
+DOMAIN,api-adservices.apple.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,qwapi.com,REJECT-NO-DROP,pre-matching
+DOMAIN,qwapi.apple.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,iadsdk.apple.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,iad.apple.com,REJECT-NO-DROP,pre-matching
+DOMAIN,prd-usw2-requestattribution-iad.apple.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,iad-apple.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,advp.apple.com,REJECT-NO-DROP,pre-matching
+DOMAIN,iadcontent.apple.com,REJECT-NO-DROP,pre-matching
+DOMAIN,iadmoo.apple.com,REJECT-NO-DROP,pre-matching
+DOMAIN,iadworkbench.apple.com,REJECT-NO-DROP,pre-matching
+DOMAIN,banners.itunes.apple.com,REJECT-NO-DROP,pre-matching
+DOMAIN,apple.comscoreresearch.com,REJECT-NO-DROP,pre-matching
+
+# 2. App Store 与商店资源下载直连（严格按精确子域名放行，不写宽泛 apple.com / itunes.apple.com 后缀）
+DOMAIN-SUFFIX,apps.apple.com,DIRECT
+DOMAIN,itunes.apple.com,DIRECT
+DOMAIN,iosapps.itunes.apple.com,DIRECT
+DOMAIN,osxapps.itunes.apple.com,DIRECT
+DOMAIN,pd.itunes.apple.com,DIRECT
+DOMAIN,se-edge.itunes.apple.com,DIRECT
+DOMAIN,se.itunes.apple.com,DIRECT
+DOMAIN,se2.itunes.apple.com,DIRECT
+DOMAIN,apptrailers.itunes.apple.com,DIRECT
+DOMAIN,search.itunes.apple.com,DIRECT
+DOMAIN,su.itunes.apple.com,DIRECT
+DOMAIN,ppq.apple.com,DIRECT
+DOMAIN-SUFFIX,mzstatic.com,DIRECT
+DOMAIN-SUFFIX,cdn-apple.com,DIRECT
+
+# 3. Apple Music 曲库与无损音频流直连（显式排除归属 Apple TV 策略组的 tv.applemusic.com）
+DOMAIN-SUFFIX,music.apple.com,DIRECT
+AND,((DOMAIN-SUFFIX,applemusic.com),(NOT,((DOMAIN,tv.applemusic.com)))),DIRECT
+DOMAIN-SUFFIX,blobstore.apple.com,DIRECT
+DOMAIN,aod.itunes.apple.com,DIRECT
+DOMAIN,aod-ssl.itunes.apple.com,DIRECT
+DOMAIN,audio.itunes.apple.com,DIRECT
+DOMAIN,audio-ssl.itunes.apple.com,DIRECT
+DOMAIN,mvod.itunes.apple.com,DIRECT
+DOMAIN,streamingaudio.itunes.apple.com,DIRECT
+DOMAIN,musicstatus.itunes.apple.com,DIRECT
+DOMAIN,radio.itunes.apple.com,DIRECT
+DOMAIN,radio-services.itunes.apple.com,DIRECT
+DOMAIN,radio-activity.itunes.apple.com,DIRECT
+
+# 4. Apple 图书（Books）书城与电子书下载直连（国区同步走下方云上贵州直连）
+DOMAIN-SUFFIX,books.apple.com,DIRECT
+DOMAIN,books.itunes.apple.com,DIRECT
+DOMAIN-SUFFIX,apple-ibooks.cn,DIRECT
+
+# 5. 中国区云上贵州 iCloud 与国内官网直连（国际区 icloud.com / apple-cloudkit.com 不碰，留给外层策略组）
+DOMAIN-SUFFIX,icloud.com.cn,DIRECT
+DOMAIN-SUFFIX,icloud-content.com.cn,DIRECT
+DOMAIN-SUFFIX,apple.com.cn,DIRECT
```
</details>
- Scripts/mirrors/Hey-sayiwanna/JDPure.qx.conf · 新增成功 · +38 / -0

<details>
<summary>展开差异（+38 / -0）</summary>

```diff
@@ -0,0 +1,38 @@
+#!name=京东去广告与界面极致精简（Quantumult X 版）
+#!desc=Surge 模块 JDPure v19 的 Quantumult X 版本，去广告内容和 Surge 版一样，只需添加这一个重写。开关在京东「我的 → 设置 → 去广告设置」里改（QX 没有模块参数）。不用改配置。分流 JDPure.qx.list 可选，加了多拦一层京东 HTTPDNS 的 IP。
+#!author=Hey-sayiwanna
+#!homepage=https://github.com/Hey-sayiwanna/Surge-Modules
+#!date=2026-12-07
+
+hostname = api.m.jd.com, beta-api.m.jd.com, api-ai.jd.com, color.jddj.com, pro.m.jd.com, h5static.m.jd.com, storage.jd.com, storage.360buyimg.com, mars.jd.com, sh.jd.com, ccc-x.jd.com, uranus.jd.com, saturn.jd.com, perf.m.jd.com, perf-lite.m.jd.com, ex.m.jd.com, cactus.jd.com, h5speed.m.jd.com, cltm.jd.com, anti-sdk-report.m.jd.com, dsap.jd.com, mllog.jd.com, policy.jd.com, sgm-w.jd.com, talos-transfer.jd.com, dns.jd.com, httpdns.jdcloud.com, jddebug.com, *.jddebug.com, jzt.jd.com, *.jzt.jd.com, img-x.jd.com, *.img-x.jd.com, c-nfa.jd.com, *.c-nfa.jd.com, cm.jd.com, *.cm.jd.com, ad.3.cn, *.ad.3.cn, bdsp.x.jd.com, *.bdsp.x.jd.com, bdsp-x.jd.com, *.bdsp-x.jd.com, dsp-x.jd.com, *.dsp-x.jd.com, jd.c-ptsp.com.cn, *.jd.c-ptsp.com.cn, janapi.jd.com, *.janapi.jd.com
+
+# 一、去广告设置页（本地网页，不连京东服务器；保存要读请求内容，所以单独用 analyze 版）
+^https?:\/\/pro\.m\.jd\.com\/jdpure\/save url script-analyze-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
+^https?:\/\/pro\.m\.jd\.com\/jdpure\/ url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
+
+# 二、弹窗、引导气泡、底栏角标、直播红包雨气泡、搜索框推广词：本地应答（内容和 Surge 版 Map Local 一样，由脚本给出）
+^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com)\/client\.action\?(?:.*&)?functionId=(?:queryPagePopWindow|babelGetGuideTips|getWidgetV\d+|stationPullService|pendant|videoRedPacket|hourOrder_entrance_bubble|discoverCorner\w*|bottomNavigationCorner\w*|cornerCarousel|getBubbleInfo|searchBoxWord|cfc_traces)(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
+^https?:\/\/color\.jddj\.com\/client\.action\?(?:.*&)?functionId=search_recommendRanking(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
+
+# 三、刷视频「看视频赚现金」活动页、底栏「最高减15」角标、购物车砸金蛋挂件、消息页靠左用的透明图
+^https?:\/\/pro\.m\.jd\.com\/mall\/active\/3LdUeBmbQLYm1FK7rnv7E2tLuNLS\/ url reject-200
+^https?:\/\/storage\.jd\.com\/appcms\/\d+homeLabel\w*\.json url reject-dict
+^https?:\/\/storage\.360buyimg\.com\/appcartsoa\/(?:client\/cart_egg_entry|datataro)\.json url reject-dict
+^https?:\/\/storage\.360buyimg\.com\/jdpure\/blank\.png url reject-img
+
+# 三之二、原来分流里的拦截，合进重写，只加这一个链接就够：京东 HTTPDNS（拦掉后 App 改走系统 DNS）、调试探测、广告投放与曝光追踪域名
+^https?:\/\/(?:dns\.jd\.com|httpdns\.jdcloud\.com|101\.124\.19\.122|103\.224\.222\.208|106\.39\.206\.(?:21|25|70)|\[2402:db40:5100:1011::5\])(?::\d+)?\/ url reject
+^https?:\/\/(?:[^\/:]+\.)?(?:jddebug\.com|jzt\.jd\.com|img-x\.jd\.com|c-nfa\.jd\.com|cm\.jd\.com|ad\.3\.cn|bdsp\.x\.jd\.com|bdsp-x\.jd\.com|dsp-x\.jd\.com|jd\.c-ptsp\.com\.cn|janapi\.jd\.com)(?::\d+)?\/ url reject
+
+# 四、商品曝光、广告点击计数和各类监控日志上报：本地回成功，不连网
+^https?:\/\/sh\.jd\.com\/j\/ url reject-dict
+^https?:\/\/ccc-x\.jd\.com\/dsp\/ url reject-dict
+^https?:\/\/(?:mars\.jd\.com\/log\/|uranus\.jd\.com\/log\/|saturn\.jd\.com\/log\/|perf(?:-lite)?\.m\.jd\.com\/app_monitor\/|ex\.m\.jd\.com\/exception_monitor\/|cactus\.jd\.com\/behavior_report|h5speed\.m\.jd\.com\/(?:v\d+|event)\/|cltm\.jd\.com\/event\/|anti-sdk-report\.m\.jd\.com\/|dsap\.jd\.com\/api\/v\d+\/websdk\/report|mllog\.jd\.com\/|policy\.jd\.com\/m\/log\/|sgm-w\.jd\.com\/h5|talos-transfer\.jd\.com\/upload) url reject-dict
+
+# 五、页面数据去广告与精简（和 Surge 版同一个脚本）
+^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com|color\.jddj\.com)\/(?:client\.action|api)?\?(?:[^#]*&)?functionId=(?:basicConfig|start|welcomeHome|personinfoBusiness|myOrderInfo|deliverLayer|orderTrackBusiness|getTabHomeInfo|queryFloorDataForColor|hours_home|hours_feeds_\d+|hours_feeds_page|wmHome|dp\w*|dianping\w*|uniformRecommend\w*|payFinish\w*|getPayFinish\w*|queryMessages\w*|accountButtonV714|msgConfig|cart|qryAppBabelFloors|queryUpgradeMultiTab|myjdSetBusiness|jdDiscoveryFloorWithList|videoHb_newCustomerHbLayer|hotSearchTerms|wareBusiness|queryWechatDomainActivity_jsf)(?:&|$) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
+^https?:\/\/(?:pro|h5static)\.m\.jd\.com\/mall\/active\/(?:3qiRpDyYgnnYFbuzuTatBgbKdtFr|3ejBfFZtaQMQ4RYpBxHekmm9vyrs)\/ url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
+
+# 六、去掉加密协商头和字典压缩请求头（j-e-c / j-e-h / available-dictionary），服务器才会回明文、普通压缩，脚本才处理得了
+# 放在最后：QX 里同一个地址如果只认第一条重写，也要保证上面的去广告脚本先生效
+^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com|color\.jddj\.com)\/ url request-header (\r\n)(?:[Jj]-[Ee]-[CcHh]|[Aa]vailable-[Dd]ictionary):[^\r\n]* request-header $1X-JDPure: 1
```
</details>
- Scripts/mirrors/Hey-sayiwanna/JDPure.qx.list · 新增成功 · +23 / -0

<details>
<summary>展开差异（+23 / -0）</summary>

```diff
@@ -0,0 +1,23 @@
+# 京东去广告分流（Quantumult X 用，可选）：重写 JDPure.qx.conf 已经包含这里的拦截，只加重写就够；加上这个能在连接层再拦一层（含 HTTPS 直连 IP 的京东 HTTPDNS）
+# 规则里的 reject 是 QX 自带策略，添加分流时「策略」保持默认、不要设成强制策略（force-policy）
+# 京东自己的 HTTPDNS：拦掉后 App 改走系统 DNS，重写和 MITM 才管得到
+host, dns.jd.com, reject
+host, httpdns.jdcloud.com, reject
+ip-cidr, 101.124.19.122/32, reject
+ip-cidr, 103.224.222.208/32, reject
+ip-cidr, 106.39.206.21/32, reject
+ip-cidr, 106.39.206.25/32, reject
+ip-cidr, 106.39.206.70/32, reject
+ip6-cidr, 2402:db40:5100:1011::5/128, reject
+# 调试探测、广告投放与曝光追踪域名
+host-suffix, jddebug.com, reject
+host-suffix, jzt.jd.com, reject
+host-suffix, img-x.jd.com, reject
+host-suffix, c-nfa.jd.com, reject
+host-suffix, cm.jd.com, reject
+host-suffix, ad.3.cn, reject
+host-suffix, bdsp.x.jd.com, reject
+host-suffix, bdsp-x.jd.com, reject
+host-suffix, dsp-x.jd.com, reject
+host-suffix, jd.c-ptsp.com.cn, reject
+host-suffix, janapi.jd.com, reject
```
</details>
- Scripts/mirrors/Hey-sayiwanna/JDPure.sgmodule · 新增成功 · +107 / -0

<details>
<summary>展开差异（+107 / -0）</summary>

```diff
@@ -0,0 +1,107 @@
+#!name=京东去广告与界面极致精简
+#!desc=v19：脚本同时兼容 Quantumult X（另有 JDPure.qx.conf 重写和 JDPure.qx.list 分流），Surge 下效果不变。三个开关——首页顶栏保留「特价」（默认开）、保留「新品」（默认关）、「我的」页保留钱包（默认关），也可以在京东「我的 → 设置 → 去广告设置」里点；其余功能一直开着。商品页去「红包即将过期」黄条和分享键上的「领福利」；特价、新品点开直接是商品，新品页只留商品流；首页图标、搜索页热榜去掉；秒送页去「常点」、购物页去顶部图标和「下单返现」悬浮窗、外卖页去插播横幅（京东 App 秒送页另去横条 / 超级补贴，京东外卖 App 首页顶部保持原样），外卖「我的」去「每日赚钱」那排；我的页去「工具」气泡和秒送券；消息页「优惠」「互动」点进去是空的。京东和京东外卖 App 都生效。底栏「逛」是主程序写死的，去不掉。
+#!author=Hey-sayiwanna
+#!category=Surge去广告
+#!date=2026-12-07
+#!version=19
+#!arguments=顶栏保留特价:1,顶栏保留新品:0,我的保留钱包:0
+#!arguments-desc=1. 顶栏保留特价：1=首页顶栏保留「特价」（默认），0=去掉，就没有特价页\n2. 顶栏保留新品：1=首页顶栏加上「新品」，0=不要（默认）\n3. 我的保留钱包：1=京东和京东外卖「我的」页保留钱包栏（白条 / 金条 / 银行卡 / 钱包），0=去掉（默认）\n「首页」「秒送」一直保留；也可以在京东「我的 → 设置 → 去广告设置」里改
+
+[Rule]
+# v9：api-ai.jd.com 不再拦（搜索要用，且它从不退回普通 HTTPS）。仅在已纳入 MITM 的核心 API 网关上阻断 443 私有非 TLS 长连接（Surge 未解密的普通子域在日常关抓包时协议均为 TCP，严禁扩大到整个 jd.com，否则会误杀 h5.m / item.m / u.jd / waapdg 等 155+ 正常网页与加购风控子域）
+AND,((DOMAIN,api.m.jd.com,extended-matching),(DEST-PORT,443),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((DOMAIN,beta-api.m.jd.com,extended-matching),(DEST-PORT,443),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+
+# 阻断 QUIC 与京东全系双栈/京东云 HTTPDNS（101.124.19.122 / 103.224.222.208 / 106.39.206.x / 2402:db40:5100:1011::5），防止核心网关绕过 MITM
+AND,((DOMAIN-SUFFIX,jd.com,extended-matching),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN-SUFFIX,jddj.com,extended-matching),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN-SUFFIX,360buyimg.com,extended-matching),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN-SUFFIX,360buy.com,extended-matching),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN-SUFFIX,3.cn,extended-matching),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN-SUFFIX,jdcloud.com,extended-matching),(PROTOCOL,QUIC)),REJECT-NO-DROP
+DOMAIN,dns.jd.com,REJECT-NO-DROP,extended-matching,pre-matching
+DOMAIN,httpdns.jdcloud.com,REJECT-NO-DROP,extended-matching,pre-matching
+IP-CIDR,101.124.19.122/32,REJECT-NO-DROP,no-resolve,pre-matching
+IP-CIDR,103.224.222.208/32,REJECT-NO-DROP,no-resolve,pre-matching
+IP-CIDR,106.39.206.21/32,REJECT-NO-DROP,no-resolve,pre-matching
+IP-CIDR,106.39.206.25/32,REJECT-NO-DROP,no-resolve,pre-matching
+IP-CIDR,106.39.206.70/32,REJECT-NO-DROP,no-resolve,pre-matching
+IP-CIDR6,2402:db40:5100:1011::5/128,REJECT-NO-DROP,no-resolve,pre-matching
+URL-REGEX,^https?:\/\/dns\.jd\.com\/,REJECT-NO-DROP
+
+# 纯广告 DSP 投放、商业曝光追踪与诊断域名秒断（保留 kepler / du.jd.com / mapi.m.jd.com 确保微信与外部优惠口令正常唤起落地页）
+DOMAIN-SUFFIX,jddebug.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,jzt.jd.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,img-x.jd.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,c-nfa.jd.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,cm.jd.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,ad.3.cn,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,bdsp.x.jd.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,bdsp-x.jd.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,dsp-x.jd.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,jd.c-ptsp.com.cn,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,janapi.jd.com,REJECT-NO-DROP,pre-matching
+
+# 核心业务、外链跳转与图片 CDN 直连快速通道（跳过末尾 GEOIP CN 同步 DNS 解析锁）
+DOMAIN-SUFFIX,jd.com,DIRECT
+DOMAIN-SUFFIX,jddj.com,DIRECT
+DOMAIN-SUFFIX,360buyimg.com,DIRECT
+DOMAIN-SUFFIX,360buy.com,DIRECT
+DOMAIN-SUFFIX,3.cn,DIRECT
+DOMAIN-SUFFIX,jdpay.com,DIRECT
+DOMAIN-SUFFIX,300hu.com,DIRECT
+DOMAIN-SUFFIX,healthjd.com,DIRECT
+DOMAIN-SUFFIX,jkcsjd.com,DIRECT
+DOMAIN-SUFFIX,jingxi.com,DIRECT
+
+[Header Rewrite]
+# 剥离京东 16.2+ 原生网关响应加密协商头（含 api-ai.jd.com，防止服务端返回密文导致 JSON 净化失效，触发客户端自动回退标准明文）
+^https?:\/\/(?:api\.m\.jd\.com|beta-api\.m\.jd\.com|api-ai\.jd\.com|color\.jddj\.com)\/ header-del j-e-c
+^https?:\/\/(?:api\.m\.jd\.com|beta-api\.m\.jd\.com|api-ai\.jd\.com|color\.jddj\.com)\/ header-del J-E-C
+^https?:\/\/(?:api\.m\.jd\.com|beta-api\.m\.jd\.com|api-ai\.jd\.com|color\.jddj\.com)\/ header-del j-e-h
+^https?:\/\/(?:api\.m\.jd\.com|beta-api\.m\.jd\.com|api-ai\.jd\.com|color\.jddj\.com)\/ header-del J-E-H
+# v13：不让服务器用字典压缩（content-encoding: dcb，商品详情已经在用）回包，Surge 解不开，脚本就处理不了
+^https?:\/\/(?:api\.m\.jd\.com|beta-api\.m\.jd\.com|api-ai\.jd\.com|color\.jddj\.com)\/ header-del available-dictionary
+^https?:\/\/(?:api\.m\.jd\.com|beta-api\.m\.jd\.com|api-ai\.jd\.com|color\.jddj\.com)\/ header-del Available-Dictionary
+
+[Map Local]
+# v14：商品曝光上报（sh.jd.com/j/…，每分钟二十来次）和广告点击计数（ccc-x.jd.com/dsp/）本地回成功，不连网
+^https?:\/\/sh\.jd\.com\/j\/ data-type=text data="{\"code\":\"0\",\"state\":\"1\"}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/ccc-x\.jd\.com\/dsp\/ data-type=text data="{\"state\":\"1\"}" status-code=200 header="Content-Type:application/json"
+# 京东后台高频监控日志与链路追踪上报本地 0ms 秒回合法 JSON，省电防重试
+^https?:\/\/(?:mars\.jd\.com\/log\/|uranus\.jd\.com\/log\/|saturn\.jd\.com\/log\/|perf(?:-lite)?\.m\.jd\.com\/app_monitor\/|ex\.m\.jd\.com\/exception_monitor\/|cactus\.jd\.com\/behavior_report|h5speed\.m\.jd\.com\/(?:v\d+|event)\/|cltm\.jd\.com\/event\/|anti-sdk-report\.m\.jd\.com\/|dsap\.jd\.com\/api\/v\d+\/websdk\/report|mllog\.jd\.com\/|policy\.jd\.com\/m\/log\/|sgm-w\.jd\.com\/h5|talos-transfer\.jd\.com\/upload) data-type=text data="{\"code\":0,\"c\":\"0\",\"errCode\":\"0\"}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com)\/client\.action\?(?:.*&)?functionId=cfc_traces(?:&|$) data-type=text data="{\"result\":\"请求成功\",\"resultCode\":\"1\"}" status-code=200 header="Content-Type:application/json"
+
+# 屏蔽刷视频「看视频赚现金」活动页、广告弹窗、引导气泡、秒送冷启动气泡与底栏视频角标
+^https?:\/\/pro\.m\.jd\.com\/mall\/active\/3LdUeBmbQLYm1FK7rnv7E2tLuNLS\/ data-type=text data="" status-code=200 header="Content-Type:text/html"
+^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com)\/client\.action\?(?:.*&)?functionId=(?:queryPagePopWindow|babelGetGuideTips|getWidgetV\d+|stationPullService|pendant|videoRedPacket|hourOrder_entrance_bubble|discoverCorner\w*|bottomNavigationCorner\w*)(?:&|$) data-type=text data="{\"code\":\"0\",\"subCode\":\"0\",\"isShow\":\"0\",\"msg\":\"success\",\"result\":{},\"success\":true}" status-code=200 header="Content-Type:application/json"
+
+# v5：底栏图标上轮播的「待领取 7元」「国补」角标（cornerCarousel）与底栏冒出的「直播红包雨」气泡（getBubbleInfo）
+^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com)\/client\.action\?(?:.*&)?functionId=cornerCarousel(?:&|$) data-type=text data="{\"code\":\"0\",\"bizCode\":\"0\",\"message\":\"success\",\"data\":{\"cornerInfoList\":[]}}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com)\/client\.action\?(?:.*&)?functionId=getBubbleInfo(?:&|$) data-type=text data="{\"code\":\"0\",\"result\":[]}" status-code=200 header="Content-Type:application/json"
+
+# 消息页图标靠左用的 1×1 透明图（这个地址京东上不存在，只在本地返回）
+^https?:\/\/storage\.360buyimg\.com\/jdpure\/blank\.png data-type=base64 data="iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNgYGBgAAAABQABeqhXUAAAAABJRU5ErkJggg==" status-code=200 header="Content-Type:image/png"
+
+# 屏蔽首页搜索框里轮播的推广词（v7：搜索页的 hotWords / hotSearchTerms 不再拦截，避免搜索页卡住；注意：uniformRecommend 承载 0.01 元红包半屏商详页与凑单商品流，绝不可在此处清空，改由下方脚本无损去广告卡）
+^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com)\/client\.action\?(?:.*&)?functionId=searchBoxWord(?:&|$) data-type=text data="{\"code\":\"0\",\"data\":[],\"list\":[]}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/color\.jddj\.com\/client\.action\?(?:.*&)?functionId=search_recommendRanking(?:&|$) data-type=text data="{\"code\":\"0\",\"result\":[]}" status-code=200 header="Content-Type:application/json"
+
+# 屏蔽底栏「最高减15」4字动效角标与购物车右侧砸金蛋悬浮挂件
+^https?:\/\/storage\.jd\.com\/appcms\/\d+homeLabel\w*\.json data-type=text data="{}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/storage\.360buyimg\.com\/appcartsoa\/(?:client\/cart_egg_entry|datataro)\.json data-type=text data="{}" status-code=200 header="Content-Type:application/json"
+
+[Script]
+# v11：只认 URL 里带 functionId 的目标接口（京东主接口、api-ai、秒送的 color.jddj.com 都算），startup / strategy 这类不带 functionId 的请求不再进脚本
+JDPure-Core = type=http-response,pattern=^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com|color\.jddj\.com)\/(?:client\.action|api)?\?(?:[^#]*&)?functionId=(?:basicConfig|start|welcomeHome|personinfoBusiness|myOrderInfo|deliverLayer|orderTrackBusiness|getTabHomeInfo|queryFloorDataForColor|hours_home|hours_feeds_\d+|hours_feeds_page|wmHome|dp\w*|dianping\w*|uniformRecommend\w*|payFinish\w*|getPayFinish\w*|queryMessages\w*|accountButtonV714|msgConfig|cart|qryAppBabelFloors|queryUpgradeMultiTab|myjdSetBusiness|jdDiscoveryFloorWithList|videoHb_newCustomerHbLayer|hotSearchTerms|wareBusiness|queryWechatDomainActivity_jsf)(?:&|$),requires-body=1,max-size=2097152,timeout=8,engine=jsc,argument="顶栏保留特价={{{顶栏保留特价}}}&顶栏保留新品={{{顶栏保留新品}}}&我的保留钱包={{{我的保留钱包}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js,script-update-interval=86400
+# v10：京东「设置 → 去广告设置」打开的本地开关页面（不连京东服务器，脚本直接返回网页；保存写进 Surge 本地存储）
+JDPure-Settings = type=http-request,pattern=^https?:\/\/pro\.m\.jd\.com\/jdpure\/,requires-body=1,max-size=65536,timeout=10,engine=webview,argument="顶栏保留特价={{{顶栏保留特价}}}&顶栏保留新品={{{顶栏保留新品}}}&我的保留钱包={{{我的保留钱包}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js,script-update-interval=86400
+# v12：H5 活动页——秒送「购物」页藏顶部两排图标；新品页只留商品流
+JDPure-H5 = type=http-response,pattern=^https?:\/\/(?:pro|h5static)\.m\.jd\.com\/mall\/active\/(?:3qiRpDyYgnnYFbuzuTatBgbKdtFr|3ejBfFZtaQMQ4RYpBxHekmm9vyrs)\/,requires-body=1,max-size=2097152,timeout=8,engine=jsc,argument="顶栏保留特价={{{顶栏保留特价}}}&顶栏保留新品={{{顶栏保留新品}}}&我的保留钱包={{{我的保留钱包}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js,script-update-interval=86400
+
+[Host]
+# v14：京东随机子域名的调试探测（xxxx.jddebug.com），日志里常见 DNS 超时；直接给 0.0.0.0，App 立刻失败，不用等
+*.jddebug.com = 0.0.0.0
+
+[MITM]
+hostname = %APPEND% api.m.jd.com, beta-api.m.jd.com, api-ai.jd.com, color.jddj.com, pro.m.jd.com, h5static.m.jd.com, storage.jd.com, storage.360buyimg.com, mars.jd.com, sh.jd.com, ccc-x.jd.com, uranus.jd.com, saturn.jd.com, perf.m.jd.com, perf-lite.m.jd.com, ex.m.jd.com, cactus.jd.com, h5speed.m.jd.com, cltm.jd.com, anti-sdk-report.m.jd.com, dsap.jd.com, mllog.jd.com, policy.jd.com, sgm-w.jd.com, talos-transfer.jd.com
```
</details>
- Scripts/mirrors/Hey-sayiwanna/JDPure.v17.js · 新增成功 · +923 / -0

<details>
<summary>展开差异（+923 / -0）</summary>

```diff
@@ -0,0 +1,923 @@
+// JDPure.v17.js — 京东 16.2+ / 京东外卖 界面精简与去广告脚本 (Hey-sayiwanna)
+// v17：新增开关「我的页保留钱包」（默认关）：打开后京东「我的」的钱包栏（白条 / 金条 / 银行卡 / 钱包）和京东外卖「我的」的钱包楼层原样保留
+// v16：京东外卖 App 首页顶部「钓个外卖」横条和「超级补贴」恢复原样（v15 的空楼层占位会多出一条白条），京东 App 秒送页照旧去掉
+// v15：修京东外卖 App 首页第一家店被筛选栏盖住（外卖首页顶部楼层删空后 App 排版算错，现在留一个内容为空的楼层占位）
+// v14：新品页连分页懒加载的楼层也一起藏（页面数据里的 paginationFlrs 名单）；外卖首页 / 翻页、搜索热榜先看有没有要去的东西，没有就不解析；
+//      模块里把商品曝光 / 广告点击上报（sh.jd.com、ccc-x.jd.com）本地回成功，jddebug.com 探测域名直接解析到 0.0.0.0，不再等 DNS 超时
+// v13：商品页去底部「您有 1 个红包即将过期」黄条（wareBusiness 的 BottomTipBar）和分享键上的「领福利」气泡（queryWechatDomainActivity_jsf）；
+//      新品页改成「只藏不删」：v12 把楼层从页面数据里删掉，和服务器先渲染好的页面对不上，商品流顶上的分类就只剩文字了；
+//      现在页面数据只去悬浮广告，其余楼层用样式藏起来；秒送购物页去右下角「下单返现」悬浮窗；
+//      商品详情请求去掉 available-dictionary 头（模块里），服务器就不会回 Surge 解不开的字典压缩（dcb），脚本才处理得到
+// v12：外卖「我的」去「每日赚钱 · 超级月卡 · 领券中心 · 亲密卡 · 签到领券」一排；
+//      首页顶栏「特价」「新品」直接打开商品页，不再套多分栏容器（顶部「推荐 / 特价二手」「新品推荐 / 新奇集市…」那排没了）；
+//      新品页只留商品流，去掉新发布 / 十点抢新 / 尖货抽签 / 天天领红包和悬浮广告；
+//      秒送翻页接口 hours_feeds_page 也去插播横幅；
+//      试关京东私有加密通道（basicConfig JDCronet 开关）：外卖往下滑时翻页请求先走私有通道被拒、要等十来秒才改走 HTTPS，就是「加载中」卡住的原因
+// v11：只剩两个开关（顶栏保留「特价」「新品」），首页图标、特价分栏、搜索热榜、秒送常点 / 购物页图标 / 外卖横条全去，按 functionId 分发
+// 整个脚本包在 try 里：任何意外都直接放行原响应，绝不让 Surge 干等到超时（那样 App 会卡住）
+function jdpure() {
+  const url = ($request && $request.url) || "";
+  const ua = (() => {
+    const h = ($request && $request.headers) || {};
+    for (const k of Object.keys(h))
+      if (k.toLowerCase() === "user-agent") return String(h[k]);
+    return "";
+  })();
+
+  // 1. 开关：Surge 参数 → 京东「设置 → 去广告设置」里保存的值（优先）
+  const args = {
+    top_keep_tejia: 1,
+    top_keep_new: 0,
+    keep_wallet: 0
+  };
+  const ARG_MAP = {
+    "顶栏保留特价": "top_keep_tejia",
+    "顶栏保留新品": "top_keep_new",
+    top_keep_tejia: "top_keep_tejia",
+    top_keep_new: "top_keep_new",
+    "我的保留钱包": "keep_wallet",
+    keep_wallet: "keep_wallet"
+  };
+  const store = typeof $persistentStore !== "undefined" ? $persistentStore : null;
+  const readStore = (k) => {
+    try {
+      return store ? store.read(k) : null;
+    } catch (_) {
+      return null;
+    }
+  };
+  const writeStore = (v, k) => {
+    try {
+      if (store) store.write(v, k);
+    } catch (_) {}
+  };
+  if (typeof $argument === "string" && $argument) {
+    for (const pair of $argument.split("&")) {
+      const eq = pair.indexOf("=");
+      if (eq <= 0) continue;
+      let k = pair.slice(0, eq).trim(),
+        v = pair.slice(eq + 1).trim();
+      try {
+        k = decodeURIComponent(k);
+        v = decodeURIComponent(v);
+      } catch (_) {}
+      const key = ARG_MAP[k];
+      if (key && v !== "" && !v.startsWith("{{{")) args[key] = Number(v) ? 1 : 0;
+    }
+  }
+  const SETTINGS_KEY = "JDPure_settings";
+  let saved = null;
+  try {
+    const raw = readStore(SETTINGS_KEY);
+    if (raw) saved = JSON.parse(raw);
+  } catch (_) {
+    saved = null;
+  }
+  if (saved && typeof saved === "object")
+    for (const k of Object.keys(args))
+      if (k in saved) args[k] = Number(saved[k]) ? 1 : 0;
+
+  // 2. 请求阶段：只有本地设置页
+  if (typeof $response === "undefined") {
+    return /^https?:\/\/pro\.m\.jd\.com\/jdpure\//.test(url) ? settingsPage() : $done({});
+  }
+  const body = $response && typeof $response.body === "string" ? $response.body : "";
+  if (body.length < 10) return $done({});
+
+  // 3. H5 活动页（秒送「购物」页 / 新品页）
+  if (/\/mall\/active\/(?:3qiRpDyYgnnYFbuzuTatBgbKdtFr|3ejBfFZtaQMQ4RYpBxHekmm9vyrs)\//.test(url)) return h5Page();
+
+  const m = url.match(/[?&]functionId=([^&#]+)/);
+  let fid = m ? m[1] : "";
+  try {
+    fid = decodeURIComponent(fid);
+  } catch (_) {}
+  // 商品详情（约 200 KB，下单主流程）不整包解析再生成，只把「BottomTipBar」这一段原样剪掉，其余一个字节都不动
+  if (fid === "wareBusiness") {
+    const cut = cutKey(body, "BottomTipBar");
+    return $done(cut === body ? {} : {
+      body: cut
+    });
+  }
+  const H = handlers();
+  const handler = (Object.prototype.hasOwnProperty.call(H, fid) && H[fid]) || (/^uniformRecommend/.test(fid) ? recommend : /^hours_feeds_\d+$/.test(fid) ? hoursFeeds : /^queryMessages/.test(fid) ? queryMessages : /^(?:payFinish|getPayFinish)\w*$/.test(fid) ? payFinish : /^(?:dp|dianping)/.test(fid) ? dianping : null);
+  if (!handler) return $done({});
+  // 大响应先看一眼有没有要改的东西，没有就不解析
+  const NEED = {
+    queryWechatDomainActivity_jsf: /bubbleTextContent/,
+    hotSearchTerms: /"rankName"/,
+    hours_feeds_page: /CMS_Banner|Retail_Hot_Products/
+  };
+  const need = NEED[fid] || (/^hours_feeds_\d+$/.test(fid) ? /Operation_Tags|HotProductFloor|CMS_Banner|Retail_Hot_Products|"floorStyle":"?92\b/ : null);
+  if (need && !need.test(body)) return $done({});
+  const c = body.charAt(0) === "{" ? "{" : body.trimStart().charAt(0);
+  if (c !== "{") return $done({});
+  let obj;
+  try {
+    obj = JSON.parse(body);
+  } catch (_) {
+    return $done({});
+  }
+  if (!obj || typeof obj !== "object") return $done({});
+  let changed = false;
+  try {
+    changed = handler(obj) === true;
+  } catch (_) {
+    changed = false;
+  }
+  return $done(changed ? {
+    body: JSON.stringify(obj)
+  } : {});
+
+  // ───────────────────────── H5 页 ─────────────────────────
+  // 页面是服务器先渲染好再由页面脚本接管的，楼层不能从数据里删（删了对不上，样式会乱），只用样式藏：
+  //   购物页：顶部两排图标（class=quickLinks）；新品页：除商品流（providerData 里带 tabList 的那层）以外的楼层（class=module_楼层号）。
+  // 悬浮广告（「下单返现」「赢明星红包」）不在服务器渲染的页面里，可以安全地从数据里去掉
+  function h5Page() {
+    if (body.includes("jdpure-h5")) return $done({});
+    const shop = url.includes("3qiRpDyYgnnYFbuzuTatBgbKdtFr");
+    const hide = shop ? [".quickLinks"] : [];
+    let out = body;
+    const mark = "window.__react_data__ = ";
+    const st = body.indexOf(mark);
+    const a = st < 0 ? -1 : st + mark.length;
+    const b = a < 0 ? -1 : body.indexOf("\n", a);
+    if (b > a) {
+      let raw = body.slice(a, b).trimEnd();
+      const semi = raw.endsWith(";");
+      if (semi) raw = raw.slice(0, -1);
+      let d = null;
+      try {
+        d = JSON.parse(raw);
+      } catch (_) {
+        d = null;
+      }
+      const ad = d && d.activityData;
+      if (ad && Array.isArray(ad.floorList)) {
+        if (!shop) {
+          const isFeed = (f) => f && f.providerData && Array.isArray(f.providerData.tabList);
+          const feed = ad.floorList.find(isFeed);
+          if (feed) {
+            // 页面里已有的楼层 + 分页名单里往下滑才加载的楼层，除了商品流全藏
+            const ids = new Set();
+            for (const f of ad.floorList)
+              if (f && f !== feed && f.moduleId != null) ids.add(String(f.moduleId));
+            try {
+              for (const g of JSON.parse(ad.paginationFlrs || "[]"))
+                if (Array.isArray(g))
+                  for (const id of g) ids.add(String(id));
+            } catch (_) {}
+            ids.delete(String(feed.moduleId));
+            for (const id of ids)
+              if (/^\d+$/.test(id)) hide.push(".module_" + id);
+          }
+        }
+        const isFloat = (f) => f && f.template === "floatLayer";
+        if (ad.floorList.some(isFloat) || (Array.isArray(ad.floatLayerList) && ad.floatLayerList.length)) {
+          ad.floorList = ad.floorList.filter((f) => !isFloat(f));
+          if (Array.isArray(ad.orderedFloorList)) ad.orderedFloorList = ad.orderedFloorList.filter((f) => !isFloat(f));
+          ad.floatLayerList = [];
+          if ("haveFloatLayer" in ad) ad.haveFloatLayer = false;
+          // 写回同一行；</ 和 U+2028/2029 要转义，不然会截断页面里的 <script>
+          const json = JSON.stringify(d).replace(/<\//g, "<\\/").replace(/\u2028/g, "\\u2028").replace(/\u2029/g, "\\u2029");
+          out = body.slice(0, a) + json + (semi ? ";" : "") + body.slice(b);
+        }
+      }
+    }
+    const i = out.indexOf("</head>");
+    if (hide.length && i > 0) out = out.slice(0, i) + '<style id="jdpure-h5">' + hide.join(",") + "{display:none!important}</style>" + out.slice(i);
+    return $done(out === body ? {} : {
+      body: out
+    });
+  }
+
+  // ───────────────────────── 工具 ─────────────────────────
+  function isAd(it) {
+    if (!it || typeof it !== "object") return false;
+    if (it.isAd === 1 || it.isAd === true || it.isAd === "1" || it.adFlag === 1 || it.adFlag === true || it.adFlag === "1") return true;
+    if (it.ad_info || it.advertInfo || it.adInfo || it.adSource) return true;
+    if (typeof it.clickUrl === "string" && /(?:jzt|img-x|c-nfa|cm|bdsp(?:-x)?|dsp-x)\.jd\.com|ad\.3\.cn/i.test(it.clickUrl)) return true;
+    return /^(?:recommend_surveyPositive|recommend_surveyProfile|recommend_JDUR_interactive|recommend_ad_\w+)$/i.test(String(it.templateId || it.mId || it.refId || it.floorType || it.moduleId || ""));
+  }
+  // 删掉对象里存在的键，返回是否删过
+  function del(o, keys) {
+    let hit = false;
+    if (o && typeof o === "object")
+      for (const k of keys)
+        if (k in o) {
+          delete o[k];
+          hit = true;
+        }
+    return hit;
+  }
+  // 过滤数组字段，返回是否变了
+  function filt(o, k, keep) {
+    const a = o && o[k];
+    if (!Array.isArray(a)) return false;
+    const b = a.filter(keep);
+    if (b.length === a.length) return false;
+    o[k] = b;
+    return true;
+  }
+  // 特价页的 babelChannel：首页顶栏「特价」链接里带（16.2.0 是 ttt49），处理 welcomeHome 时记下来
+  function isTejia(o) {
+    const cp = o && o.channelPoint;
+    if (!cp || !cp.babelChannel) return false;
+    const ch = String(cp.babelChannel);
+    return ch === "ttt49" || String(readStore("JDPure_tejia_channel") || "").split(",").includes(ch);
+  }
+
+  // ───────────────────────── 各接口 ─────────────────────────
+  // functionId → 处理函数（函数声明会提升，上面分发时就能用）
+  function handlers() {
+    return {
+      basicConfig,
+      start,
+      queryMessagesV1326: queryMessages,
+      accountButtonV714: accountButton,
+      msgConfig,
+      cart,
+      qryAppBabelFloors: babelFloors,
+      queryUpgradeMultiTab: babelTabs,
+      welcomeHome,
+      payFinish: payFinish,
+      getPayFinish: payFinish,
+      myOrderInfo,
+      deliverLayer,
+      orderTrackBusiness: deliverLayer,
+      personinfoBusiness: personinfo,
+      myjdSetBusiness: myjdSet,
+      jdDiscoveryFloorWithList: discovery,
+      videoHb_newCustomerHbLayer: newCustomerHb,
+      hotSearchTerms,
+      queryWechatDomainActivity_jsf: shareBubble,
+      hours_home: hoursHome,
+      hours_feeds_page: hoursFeedsPage,
+      wmHome,
+      getTabHomeInfo: tabHomeInfo,
+      queryFloorDataForColor: floorDataForColor
+    };
+  }
+
+  function basicConfig(obj) {
+    const d = obj.data;
+    if (!d || typeof d !== "object") return false;
+    if (d.JDHttpToolKit && d.JDHttpToolKit.httpdns) {
+      d.JDHttpToolKit.httpdns.httpdns = "0";
+      d.JDHttpToolKit.httpdns.dnsvip = "";
+    }
+    if (d.JDHttpToolKit && d.JDHttpToolKit.dnsvipV6) d.JDHttpToolKit.dnsvipV6.dnsvip_v6 = "";
+    const fc = d.JDFoundationConfig;
+    if (fc && fc.NetworkConfig) {
+      fc.NetworkConfig.encryptTransmission = "0";
+      fc.NetworkConfig.encryptFailedThreshold = 1;
+    }
+    if (fc && fc.PhcEngineConfig) fc.PhcEngineConfig.phcEngineConfig = "0";
+    if (d.JDReact && d.JDReact.JDReactDNS) d.JDReact.JDReactDNS.switch = "0";
+    if (d.JDCart && d.JDCart.requestEncryption) d.JDCart.requestEncryption.isRequestBodyEncrypt = "0";
+    const s = d.JDSearch;
+    if (s && s.couponEncryptBodySwitcher) s.couponEncryptBodySwitcher.shouldOpenEncrypt = "0";
+    if (s && s.searchRequest) s.searchRequest.isEncryptBody = "0"; // 搜索请求不加密，走普通 HTTPS
+    // 消息页底部推荐抽屉（source 101）本地缓存张数改 0，不然接口回空了还显示上次的
+    const cc = d.JDUniformRecommend && d.JDUniformRecommend.cacheCardCount;
+    if (cc && cc.value && typeof cc.value === "object") cc.value["101"] = "0";
+    if (d.JDMyJd && d.JDMyJd.recommendPreloadSwitchV15110) d.JDMyJd.recommendPreloadSwitchV15110.value = "0";
+    const msg = d.JDMessage;
+    if (msg && msg.socketmonitor) {
+      msg.socketmonitor.isSocketEstablishedAhead = 0;
+      msg.socketmonitor.isSocketReport = 0;
+    }
+    if (msg && msg.pushguide) {
+      msg.pushguide.popUpTimes = "0";
+      msg.pushguide.requestTimes = "0";
+      msg.pushguide.pushDialogStyle4 = "0";
+    }
+    if (d.JDXView && d.JDXView.TejiaTabTip && d.JDXView.TejiaTabTip.config) d.JDXView.TejiaTabTip.config.disable = true;
+    if (d.JDXView && d.JDXView.xviewLaunchReqOptA2) d.JDXView.xviewLaunchReqOptA2.close = 1;
+    // v12：私有加密通道（抓包里首字节 16 5f 58 的连接，模块一直在拦）的开关和走它的接口名单都在 JDCronet 里（加密的），删掉让请求直接走 HTTPS，
+    //      省掉每次启动一百多次被拒的连接，也让秒送翻页不用先失败再等十来秒
+    if (d.JDCronet) del(d.JDCronet, ["enc_switch", "enc_businessTask"]);
+    return true;
+  }
+
+  // 开屏广告
+  function start(obj) {
+    let ch = false;
+    if (Array.isArray(obj.images) && obj.images.length) {
+      obj.images = [];
+      ch = true;
+    }
+    if (Array.isArray(obj.data) && obj.data.length) {
+      obj.data = [];
+      ch = true;
+    }
+    if ("showTimesDaily" in obj && obj.showTimesDaily !== 0) {
+      obj.showTimesDaily = 0;
+      ch = true;
+    }
+    return ch;
+  }
+
+  // 推荐接口：只动首页（9）/ 特价页（93）/ 购物车（6）/ 消息页抽屉（101），商品卡片流（38 等）原样放行
+  function recommend(obj) {
+    if (/[?&]appid=MessageCenter(?:&|$)/i.test(url)) {
+      for (const k of Object.keys(obj)) delete obj[k];
+      Object.assign(obj, {
+        code: "0",
+        hasNext: false,
+        wareInfoList: [],
+        floors: [],
+        data: [],
+        list: []
+      });
+      return true;
+    }
+    if (fid === "uniformRecommend") {
+      // 消息页抽屉：第 1 页带 recommend_message_tab，往下滑的每一页都带 userFlagInfo + isRetry + title（商品卡片流三个都没有）
+      const isMsg = (obj.tabTnInfo && JSON.stringify(obj.tabTnInfo).includes("recommend_message_tab")) || ("userFlagInfo" in obj && "isRetry" in obj && "title" in obj);
+      if (!isMsg) return false;
+      obj.wareInfoList = [];
+      obj.tabs = [];
+      obj.hasNext = false;
+      delete obj.interactiveTab;
+      return true;
+    }
+    if (fid === "uniformRecommend6") { // 购物车底部「快点来看看」
+      if (!Array.isArray(obj.wareInfoList)) return false;
+      obj.wareInfoList = [];
+      obj.hasNext = false;
+      if ("title" in obj) obj.title = "";
+      if ("dmTitle" in obj) obj.dmTitle = "";
+      return true;
+    }
+    const home = fid === "uniformRecommend9",
+      tejia = fid === "uniformRecommend93";
+    if (!home && !tejia) return false;
+    let ch = false;
+    // v11：特价页商品流上面那排分类（推荐 / 特价权益 / 数码 / 休闲食品…31 个）整排去掉，只看「推荐」
+    if (tejia && Array.isArray(obj.tabs) && obj.tabs.length) {
+      obj.tabs = [];
+      delete obj.tabTnInfo;
+      ch = true;
+    }
+    const list = obj.wareInfoList;
+    if (Array.isArray(list) && list.length) {
+      const kept = list.filter((it) => {
+        if (!it || isAd(it)) return false;
+        if (it.isMonetized === true || it.isMonetized === "true" || it.isMonetized === "True") return false;
+        if (String(it.itemType) === "66") return false; // 直播间卡片
+        if (home && String(it.isStoreGoods) === "1") return false; // 首页里的秒送外卖门店商品
+        return true;
+      });
+      if (kept.length && kept.length !== list.length) {
+        obj.wareInfoList = kept;
+        ch = true;
+      }
+      // 首页商品点开走完整商品详情页（去掉 rec_mini 沉浸式卡片跳转）
+      if (home)
+        for (const it of obj.wareInfoList)
+          if (it && it.jumpUrlType === "rec_mini") {
+            delete it.jumpUrlType;
+            delete it.jumpDesUrl;
+            delete it.isJumpApp;
+            ch = true;
+          }
+    }
+    return ch;
+  }
+
+  // 消息页：「优惠」「互动」照常显示，点进去是空的；红点清零，活动日历去掉
+  function queryMessages(obj) {
+    let ch = false;
+    const isPromo = (x) => x && (/^(?:Promotion|Interact)$/.test(String(x.tabName)) || String(x.accountType) === "2" || String(x.accountType) === "12" || x.tabId === "1_2" || x.tabId === "1_12");
+    if (Array.isArray(obj.topTabList)) {
+      for (const p of obj.topTabList.filter(isPromo)) {
+        if (p.bubblesCount || p.redPoint || p.oldBubblesCount || p.oldRedPoint) ch = true;
+        p.bubblesCount = 0;
+        p.oldBubblesCount = 0;
+        p.redPoint = false;
+        p.oldRedPoint = false;
+        if ("msgTitle" in p) p.msgTitle = "";
+      }
+      const cur = typeof obj.index === "number" ? obj.topTabList[obj.index] : null;
+      if (cur && isPromo(cur)) {
+        if (Array.isArray(obj.msgEntityList) && obj.msgEntityList.length) {
+          obj.msgEntityList = [];
+          ch = true;
+        }
+        if (Array.isArray(obj.msgAccountList) && obj.msgAccountList.length) {
+          obj.msgAccountList = [];
+          ch = true;
+        }
+        obj.cursor = null;
+      }
+    }
+    if (obj.activityCard) {
+      obj.activityCard = null;
+      ch = true;
+    }
+    if (obj.harmonyShowTabFeeds === true) {
+      obj.harmonyShowTabFeeds = false;
+      ch = true;
+    }
+    return ch;
+  }
+  // 点进「优惠」时右上角的「权益中心」按钮
+  function accountButton(obj) {
+    if (!Array.isArray(obj.button) || !obj.button.some((b) => b && (/rights\.m\.jd\.com/.test(String(b.landPageUrl || "")) || b.name === "权益中心"))) return false;
+    obj.button = null;
+    return true;
+  }
+  // 消息页抽屉不吸底、露出高度 0
+  function msgConfig(obj) {
+    const ab = obj.abtestResultMap;
+    let ch = false;
+    if (ab && ab.feedStickyBottom && ab.feedStickyBottom.result && ab.feedStickyBottom.result.hitFeedStickyBottom === "1") {
+      ab.feedStickyBottom.result.hitFeedStickyBottom = "0";
+      ch = true;
+    }
+    if (ab && ab.feedHeightTest && ab.feedHeightTest.result && ab.feedHeightTest.result.feedHeight !== "0") {
+      ab.feedHeightTest.result.feedHeight = "0";
+      ch = true;
+    }
+    return ch;
+  }
+  // 购物车：去「推荐榜单」、优惠福利券卡
+  function cart(obj) {
+    if (!obj.cartInfo || typeof obj.cartInfo !== "object") return false;
+    let ch = del(obj, ["emptyCartRecommendFloor"]);
+    if (obj.coupon && typeof obj.coupon === "object" && obj.coupon.couponId) {
+      delete obj.coupon;
+      ch = true;
+    }
+    if (obj.cartInfo.isShieldBottomRecommFlag === false) {
+      obj.cartInfo.isShieldBottomRecommFlag = true;
+      ch = true;
+    }
+    return ch;
+  }
+
+  // 原生活动页：所有页面去弹出浮层；特价页只留商品流楼层
+  function babelFloors(obj) {
+    let ch = false;
+    if (Array.isArray(obj.floatLayerList) && obj.floatLayerList.length) {
+      obj.floatLayerList = [];
+      ch = true;
+    }
+    if (isTejia(obj) && Array.isArray(obj.floorList)) {
+      const feeds = obj.floorList.filter((f) => f && f.template === "feeds");
+      if (feeds.length && feeds.length !== obj.floorList.length) {
+        obj.floorList = feeds;
+        ch = true;
+      }
+    }
+    return ch;
+  }
+  // 特价页顶部分栏（推荐 / 9.9包邮 / 今日特价 / 特价二手…）只留第一个「推荐」
+  function babelTabs(obj) {
+    const mt = obj.upgradeMultiTab;
+    if (!isTejia(obj) || !mt || !Array.isArray(mt.topTabList)) return false;
+    let ch = false;
+    if (mt.topTabList.length > 1) {
+      mt.topTabList = mt.topTabList.slice(0, 1);
+      mt.topTabIndex = 0;
+      ch = true;
+    }
+    if (mt.tabConfig && del(mt.tabConfig, ["beckonLayerConfig"])) ch = true; // 进页面 10 秒后飘出来的动图
+    return ch;
+  }
+
+  // 首页
+  function welcomeHome(obj) {
+    let ch = false;
+    const mt = obj.multipleTabs && obj.multipleTabs.content;
+    if (mt && Array.isArray(mt.data)) {
+      // 顶栏：首页、秒送一直在；特价、新品看开关
+      const keep = new Set(["首页", "秒送"]);
+      if (args.top_keep_tejia) keep.add("特价");
+      if (args.top_keep_new) keep.add("新品");
+      for (const tb of mt.data) {
+        if (tb && String(tb.tabName || "").trim() === "特价" && typeof tb.url === "string") {
+          const bc = tb.url.match(/[?&]babelChannel=([A-Za-z0-9_]+)/);
+          if (bc && bc[1] !== readStore("JDPure_tejia_channel")) writeStore(bc[1], "JDPure_tejia_channel");
+        }
+      }
+      const kept = mt.data.filter((tb) => tb && (keep.has(String(tb.tabName || "").trim()) || String(tb.tabType) === "0"));
+      if (kept.length && kept.length !== mt.data.length) {
+        mt.data = kept;
+        ch = true;
+      }
+      // v12：「特价」「新品」的链接去掉 mTabId，直接打开商品页，不再套顶部那排分栏（推荐 / 特价二手…）
+      for (const tb of mt.data) {
+        if (tb && /^(?:特价|新品)$/.test(String(tb.tabName || "").trim()) && typeof tb.url === "string" && /[?&]mTabId=/.test(tb.url)) {
+          tb.url = tb.url.replace(/([?&])mTabId=[^&#]*&?/, "$1").replace(/[?&]$/, "");
+          ch = true;
+        }
+      }
+    }
+    // 右上角轮播活动、活动日历引导、皮肤 / 浮层
+    if (del(obj, ["promotionTabs", "calender", "floatLayer", "topBgImgBig", "pullDownFloor", "skinConfig", "searchIcon"])) ch = true;
+    if (Array.isArray(obj.webViewFloorList) && obj.webViewFloorList.length) {
+      obj.webViewFloorList = [];
+      ch = true;
+    }
+    // 楼层：活动卡片（hybrid）、图标（dynamicIcon，v11 整排去掉）、各种浮层，只留搜索框和商品流
+    const DROP = new Set(["hybrid", "dynamicIcon", "bottomXview", "float", "photoCeiling", "ruleFloat", "searchIcon", "topRotate", "tabBarAtmosphere", "xview", "popWindow", "appcenter", "kingkong", "categoryTab", "category", "subTab", "navTab", "topTab", "headTab", "multiTab"]);
+    if (filt(obj, "floorList", (fl) => fl && !DROP.has(String(fl.type || "")) && !isAd(fl))) ch = true;
+    return ch;
+  }
+
+  // 支付完成页 / 订单 / 物流页里的广告楼层
+  function payFinish(obj) {
+    const AD = new Set(["pay_finish_waimai_rec_floor", "pay_finish_plus_prize_floor", "pay_finish_three_gift_floor", "pay_finish_pull_weed_floor", "pay_finish_nine_box_floor", "pay_finish_compress_nineBox_floor", "pay_finish_channel_flow_floor", "pay_finish_share_growth_floor", "recommendfloor", "recommendFloor", "bannerFloor"]);
+    const keep = (f) => f && !AD.has(String(f.mId || f.refId || f.moduleId || f.floorId || "")) && !isAd(f);
+    let ch = filt(obj, "floors", keep);
+    if (obj.data && filt(obj.data, "floors", keep)) ch = true;
+    if (obj.result && filt(obj.result, "floors", keep)) ch = true;
+    return ch;
+  }
+
+  function myOrderInfo(obj) {
+    const AD = new Set(["bannerFloor", "bpDynamicFloor", "plusFloor", "recommendfloor", "recommendFloor", "order_detail_plant_grass", "plantGrassFloor", "waimaiRecFloor"]);
+    return filt(obj, "floors", (f) => f && !AD.has(String(f.mId || f.refId || "")));
+  }
+
+  function deliverLayer(obj) {
+    const AD = new Set(["banner", "jdDeliveryBanner", "recommendfloor", "recommendFloor", "order_detail_plant_grass", "plantGrassFloor"]);
+    const a = del(obj, ["bannerInfo"]);
+    return filt(obj, "floors", (f) => f && !AD.has(String(f.mId || f.refId || ""))) || a;
+  }
+
+  // 我的页
+  function personinfo(obj) {
+    const DROP = new Set(["bigSaleFloor", "conciseBigSaleFloor", "conciseBigSaleTNFloor", "conciseBigSaleFloorTNLarge", "newBigSaleFloor", "newBigSaleFloorTN", "behaviorFloor", "behaviorFloor_v26", "jdmine_behavior_move", "buyOften", "newAttentionCard", "newStyleAttentionCard", "wmAttentionTN", "elder_attention", "newsFloor", "noticeFloor", "plusFloor", "recommendfloor", "recommendFloor", "recommendFloorTN", "iconToolFloor", "joyFloor", "gameFloor", "loanFloor", "financeFloor", "actionTNFloor", "simpleCardFloorTN"]);
+    if (args.keep_wallet) DROP.delete("simpleCardFloorTN");
+    const POP = ["commonPopup", "commonPopup_dynamic", "floatLayer", "equityTips", "equityWindows", "equityFloatLayer", "page_tips", "page_windows", "vpage_windows", "freqCardInfoList", "lottieFatigue", "lottieFatigueInfo", "sidebarXview", "dialogXview", "tipsXview", "newPlusBlackCard", "plusBlackCard", "studentCard", "titleBarIconBubble", "titleBarIconBubbleHeadGp", "serviceStripInfo"];
+    const TN = ["cardList", "cardListStatic", "giftInfo", "lottieList", "lottieFatigue", "redDotList", "bannerList", "tipsInfo", "newsInfo", "concisePlusInfo"];
+    if (!args.keep_wallet) TN.push("walletList");
+    let ch = false;
+    const clean = (floors) => {
+      if (!Array.isArray(floors)) return floors;
+      const out = [];
+      for (const f of floors) {
+        if (!f || typeof f !== "object") continue;
+        if (DROP.has(String(f.mId || "")) || DROP.has(String(f.refId || ""))) {
+          ch = true;
+          continue;
+        }
+        const d = f.data;
+        if (d && typeof d === "object") {
+          if (del(d, POP)) ch = true;
+          if (Array.isArray(d.commonTips) && d.commonTips.length) {
+            d.commonTips = [];
+            ch = true;
+          }
+          if (Array.isArray(d.commonWindows) && d.commonWindows.length) {
+            d.commonWindows = [];
+            ch = true;
+          }
+          if (d.commentRemindInfo && Array.isArray(d.commentRemindInfo.infos) && d.commentRemindInfo.infos.length) {
+            d.commentRemindInfo.infos = [];
+            ch = true;
+          }
+          const td = d.tnData;
+          if (td && typeof td === "object") {
+            if (del(td, TN)) ch = true;
+            // v11：资产栏里的「秒送」券入口
+            if (filt(td, "equityList", (q) => !(q && q.functionId === "couponMiaoSong"))) ch = true;
+          }
+          // v11：右上角「设置」上冒出来的「工具」气泡
+          const nav = d.topNavigationBar;
+          if (nav && Array.isArray(nav.settingInfos))
+            for (const s of nav.settingInfos)
+              if (s && s.redDot && s.redDot.bubbleText) {
+                delete s.redDot;
+                ch = true;
+              }
+        }
+        out.push(f);
+      }
+      return out;
+    };
+    if (Array.isArray(obj.floors)) obj.floors = clean(obj.floors);
+    if (obj.others && Array.isArray(obj.others.floors)) obj.others.floors = clean(obj.others.floors);
+    if (del(obj, ["titleBarIconBubble", "titleBarIconBubbleHeadGp", "equityTips", "equityWindows", "equityFloatLayer"])) ch = true;
+    return ch;
+  }
+
+  // 设置页：最上面加「去广告设置」入口；头像卡片里「我的生活 · 重要的人…」去掉
+  function myjdSet(obj) {
+    if (!Array.isArray(obj.floors)) return false;
+    let ch = false;
+    const menu = obj.floors.find((f) => f && f.data && Array.isArray(f.data.nodes) && f.data.nodes.some((n) => n && n.functionId === "tongyong")) ||
+      obj.floors.find((f) => f && f.tnConfig && /setting_menu/.test(String(f.tnConfig.templateId || "")) && f.data && Array.isArray(f.data.nodes));
+    if (menu && !menu.data.nodes.some((n) => n && n.functionId === "jdpureSetting")) {
+      const ref = menu.data.nodes.find((n) => n && n.functionId === "tongyong") || menu.data.nodes[0] || {};
+      menu.data.nodes.unshift({
+        functionId: "jdpureSetting",
+        icon: ref.icon || "",
+        iconDark: ref.iconDark || ref.icon || "",
+        title: {
+          color: (ref.title && ref.title.color) || "#2e2e2e",
+          value: "去广告设置"
+        },
+        subtitle: {
+          color: (ref.subtitle && ref.subtitle.color) || "#848484",
+          value: "JDPure 模块开关"
+        },
+        showRedDot: 0,
+        redDotType: 0,
+        updateRedDotTime: 0,
+        jumpStyle: 1,
+        jumpInfo: {
+          jumpType: 1,
+          needLogin: 0,
+          jumpUrl: "https://pro.m.jd.com/jdpure/settings"
+        }
+      });
+      ch = true;
+    }
+    for (const f of obj.floors) {
+      const nodes = f && f.data && Array.isArray(f.data.nodes) ? f.data.nodes : [];
+      for (const n of nodes)
+        if (n && typeof n === "object" && "lifeInfo" in n) {
+          delete n.lifeInfo;
+          ch = true;
+        }
+    }
+    return ch;
+  }
+
+  // 「逛」页只留「关注」分栏（底栏「逛」本身是主程序写死的，去不掉）
+  function discovery(obj) {
+    if (!Array.isArray(obj.indexBanner)) return false;
+    const kept = obj.indexBanner.filter((b) => b && String(b.title || "").trim() === "关注");
+    if (!kept.length || kept.length === obj.indexBanner.length) return false;
+    kept[0].redPointStatus = 0;
+    obj.indexBanner = kept;
+    obj.defaultTabId = String(kept[0].id);
+    obj.redShowTabId = "";
+    return true;
+  }
+
+  function newCustomerHb(obj) {
+    const d = obj.data;
+    if (!d || typeof d !== "object") return false;
+    del(d, ["popAlertInfo", "popSignInfo", "flipDownInfo", "layerConfigInfo", "layerGoldCoinCapsuleInfo", "newCustomerSignPopInfo", "popTipInfo", "guideDto", "interactiveInfoParam"]);
+    d.isShow = 0;
+    d.popHb = "0";
+    d.floatType = 0;
+    d.desktopWidgetFlag = false;
+    return true;
+  }
+
+  // v11：搜索页底部「京东热榜 / 今日热搜 / 数码极客…」榜单（京东和秒送的搜索页都是这个接口），「搜索发现」不动
+  function hotSearchTerms(obj) {
+    if (!Array.isArray(obj.data) || !obj.data.length) return false;
+    obj.data = [];
+    return true;
+  }
+
+  // v13：从 JSON 文本里剪掉 "key":{...}（连同一个逗号），只认对象值；找不到或结构不对就原样返回。
+  //      商品页底部「您有 1 个红包即将过期，快去使用吧」黄条 = tnOverlayDataMap.BottomTipBar
+  function cutKey(text, key) {
+    const m = new RegExp('"' + key + '"\\s*:\\s*\\{').exec(text);
+    if (!m) return text;
+    let i = m.index + m[0].length,
+      depth = 1,
+      inStr = false;
+    for (; i < text.length && depth; i++) {
+      const ch = text.charCodeAt(i);
+      if (inStr) {
+        if (ch === 92) i++;
+        else if (ch === 34) inStr = false;
+      } else if (ch === 34) inStr = true;
+      else if (ch === 123) depth++;
+      else if (ch === 125) depth--;
+    }
+    if (depth) return text;
+    let a = m.index,
+      b = i;
+    let j = b;
+    while (j < text.length && /\s/.test(text[j])) j++;
+    if (text[j] === ",") b = j + 1;
+    else {
+      let k = a - 1;
+      while (k >= 0 && /\s/.test(text[k])) k--;
+      if (text[k] === ",") a = k;
+      else if (!(text[k] === "{" && text[j] === "}")) return text;
+    }
+    return text.slice(0, a) + text.slice(b);
+  }
+  // v13：商品页右上角分享键上冒出来的「领福利」气泡（分享裂变活动），分享本身不受影响
+  function shareBubble(obj) {
+    const d = obj.data;
+    if (!d || typeof d !== "object" || !d.bubbleTextContent) return false;
+    d.bubbleTextContent = "";
+    d.redDotStatus = 0;
+    d.hitActivity = false;
+    d.isHitActivity = false;
+    return true;
+  }
+
+  // 秒送页（hours_home）
+  function hoursHome(obj) {
+    const r = obj.result;
+    if (!r) return false;
+    let ch = false;
+    const sf = r.config && r.config.searchFloor;
+    if (sf && Array.isArray(sf.data))
+      for (const s of sf.data)
+        if (s && "searchWords" in s) {
+          delete s.searchWords;
+          ch = true;
+        }
+    // 顶部图标（floorStyle 37）和运营标签横条整排去掉
+    if (filt(r, "data", (x) => x && String(x.floorStyle) !== "37" && !(x.tnConfigVO && x.tnConfigVO.businessCode === "nearby_HourlyGo_Operation_Tags") && !isAd(x))) ch = true;
+    // v11：独立秒送页顶部「常点 · 首页 · 购物」去掉「常点」
+    const tt = r.config && r.config.topTabFloor;
+    if (tt && Array.isArray(tt.data) && tt.data.length > 1) {
+      const kept = tt.data.filter((t) => !(t && String(t.tabName || t.name || "").trim() === "常点"));
+      if (kept.length && kept.length !== tt.data.length) {
+        if (!kept.some((t) => t && t.selectFlag)) {
+          const home = kept.find((t) => t && String(t.tabName) === "首页");
+          if (home && "selectFlag" in home) home.selectFlag = 1;
+        }
+        tt.data = kept;
+        ch = true;
+      }
+    }
+    return ch;
+  }
+  // 外卖首页信息流（hours_feeds_xxxx）
+  function hoursFeeds(obj) {
+    const r = obj.result;
+    if (!r) return false;
+    let ch = false;
+    // 「钓个外卖 · 再享6折 · 领券中心 · 签到领券」横条（92 / Operation_Tags）、「超级补贴」（38 / HotProductFloor）
+    const isAdFloor = (x) => {
+      const bc = String((x && x.tnConfigVO && x.tnConfigVO.businessCode) || "");
+      return !!x && (String(x.floorStyle) === "92" || bc === "nearby_HourlyGo_Operation_Tags" || bc === "HourlyGo_HotProductFloor");
+    };
+    // v16：京东外卖 App 里这两层原样保留（删空会让筛选栏盖住第一家店，留空壳又多一条白条）；京东 App 的秒送页照旧去掉
+    const hcf = r.homeChannelFloorVOS;
+    if (!/JDWaimai/i.test(ua) && Array.isArray(hcf) && hcf.some(isAdFloor)) {
+      r.homeChannelFloorVOS = hcf.filter((x) => x && !isAdFloor(x));
+      ch = true;
+    }
+    // v11：插在店铺中间的横幅（今日特价 / 偏好助手 = type 220 CMS_Banner）、超市穿插（type 210 Retail_Hot_Products）
+    if (Array.isArray(r.feedsDataList)) {
+      for (const tab of r.feedsDataList) {
+        if (!tab || !Array.isArray(tab.feedsDataVOList)) continue;
+        const before = tab.feedsDataVOList.length;
+        const kept = tab.feedsDataVOList.filter(isStoreItem);
+        if (kept.length && kept.length !== before) {
+          tab.feedsDataVOList = kept;
+          if ("feedsTabDataSize" in tab) tab.feedsTabDataSize = typeof tab.feedsTabDataSize === "number" ? kept.length : String(kept.length); // 条数和列表对上（原来是字符串）
+          ch = true;
+        }
+      }
+    }
+    return ch;
+  }
+  // 店铺流里插播的横幅（今日特价 / 偏好助手 = CMS_Banner）、超市穿插（Retail_Hot_Products）
+  function isStoreItem(x) {
+    return !!x && !/^HourlyGo_(?:CMS_Banner|Retail_Hot_Products\w*)$/.test(String((x.tnConfigVO && x.tnConfigVO.businessCode) || ""));
+  }
+  // v12：往下滑翻页（hours_feeds_page，第 2 页起）同样去插播；feedsTabDataSize 是累计条数，删几条就减几条
+  function hoursFeedsPage(obj) {
+    const r = obj.result;
+    if (!r || !Array.isArray(r.data)) return false;
+    const kept = r.data.filter(isStoreItem);
+    const n = r.data.length - kept.length;
+    if (!n || !kept.length) return false;
+    r.data = kept;
+    if (r.feedsTabDataSize != null && !isNaN(Number(r.feedsTabDataSize))) {
+      const v = Math.max(0, Number(r.feedsTabDataSize) - n);
+      r.feedsTabDataSize = typeof r.feedsTabDataSize === "number" ? v : String(v);
+    }
+    return true;
+  }
+
+  function wmHome(obj) {
+    if (!Array.isArray(obj.floors)) return false;
+    // v12：「每日赚钱 · 超级月卡 · 领券中心 · 亲密卡 · 签到领券」那一排 = newIconfloorTN
+    const keepWallet = !!args.keep_wallet;
+    obj.floors = obj.floors.filter((f) => f && (keepWallet || f.mId !== "newWalletIdFloor") && f.mId !== "recommendfloor" && f.refId !== "newIconfloorTN");
+    const TNW = keepWallet ? ["newsInfo", "cardList", "cardListStatic"] : ["newsInfo", "cardList", "cardListStatic", "walletList"];
+    for (const f of obj.floors)
+      if (f.data && f.data.tnData) del(f.data.tnData, TNW);
+    return true;
+  }
+
+  function dianping(obj) {
+    const d = obj.data;
+    if (!d || !(d.tabList || d.searchDTO || d.wishlistDTO)) return false;
+    let ch = false;
+    if (d.searchDTO && del(d.searchDTO, ["searchWords"])) ch = true;
+    if (d.wishlistDTO && del(d.wishlistDTO, ["bubbleTip"])) ch = true;
+    if (Array.isArray(d.tabList)) {
+      d.tabList = d.tabList.filter((t) => t && (t.code === "recommendation" || t.code === "find_food")).map((t) => {
+        if (t.code === "recommendation" && Array.isArray(t.dpHomeFeedTabResultDTOList)) t.dpHomeFeedTabResultDTOList = t.dpHomeFeedTabResultDTOList.slice(0, 2);
+        t.dpHomeBannerResultDTOList = [];
+        return t;
+      });
+      ch = true;
+    }
+    return ch;
+  }
+
+  function tabHomeInfo(obj) {
+    return obj.result ? del(obj.result, ["iconInfo", "roofTop"]) : false;
+  }
+
+  function floorDataForColor(obj) {
+    if (!obj.CHANNEL_FLOOR_RES || !obj.CHANNEL_FLOOR_RES.itemDataMap) return false;
+    obj.CHANNEL_FLOOR_RES.itemDataMap = {};
+    return true;
+  }
+
+  // ───────────────────────── 本地设置页 ─────────────────────────
+  // 京东「设置 → 去广告设置」打开 https://pro.m.jd.com/jdpure/settings：请求阶段直接返回页面，不连京东服务器；
+  // 保存 POST /jdpure/save 写进 Surge 本地存储 JDPure_settings，/jdpure/reset 删掉它，回到模块参数
+  function settingsPage() {
+    const ITEMS = [{
+        k: "top_keep_tejia",
+        n: "首页顶栏保留「特价」",
+        d: "关掉就没有特价页"
+      },
+      {
+        k: "top_keep_new",
+        n: "首页顶栏保留「新品」"
+      },
+      {
+        k: "keep_wallet",
+        n: "「我的」页保留钱包",
+        d: "白条、金条、银行卡、钱包那一栏，京东和京东外卖都算"
+      }
+    ];
+    const method = String(($request && $request.method) || "GET").toUpperCase();
+    const reply = (status, type, b) => $done({
+      response: {
+        status,
+        headers: {
+          "Content-Type": type,
+          "Cache-Control": "no-store"
+        },
+        body: b
+      }
+    });
+    if (/\/jdpure\/save/.test(url) && method === "POST") {
+      let inc;
+      try {
+        inc = JSON.parse(($request && $request.body) || "{}");
+      } catch (_) {
+        return reply(400, "application/json", '{"ok":false}');
+      }
+      const clean = {};
+      for (const it of ITEMS)
+        if (it.k in inc) clean[it.k] = Number(inc[it.k]) ? 1 : 0;
+      writeStore(JSON.stringify(clean), SETTINGS_KEY);
+      return reply(200, "application/json", '{"ok":true}');
+    }
+    if (/\/jdpure\/reset/.test(url)) {
+      writeStore("", SETTINGS_KEY);
+      return reply(200, "application/json", '{"ok":true}');
+    }
+    const data = JSON.stringify({
+      items: ITEMS,
+      cur: args,
+      saved: !!saved
+    }).replace(/</g, "\\u003c");
+    const html = '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover"><title>去广告设置</title><style>' +
+      ':root{--bg:#f2f2f7;--card:#fff;--fg:#1c1c1e;--sub:#8e8e93;--line:#e5e5ea;--acc:#ff3b30}' +
+      '@media(prefers-color-scheme:dark){:root{--bg:#000;--card:#1c1c1e;--fg:#f2f2f7;--line:#38383a}}' +
+      '*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}body{margin:0;background:var(--bg);color:var(--fg);font:16px -apple-system,"PingFang SC",sans-serif;padding:12px 16px calc(96px + env(safe-area-inset-bottom))}' +
+      '.card{background:var(--card);border-radius:12px;overflow:hidden;margin-top:8px}.row{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:12px 16px;border-top:1px solid var(--line)}.row:first-child{border-top:0}' +
+      '.d{font-size:12px;color:var(--sub);margin-top:3px}.sw{position:relative;width:51px;height:31px;flex:none}.sw input{display:none}' +
+      '.sw i{position:absolute;inset:0;border-radius:31px;background:var(--line)}.sw i:after{content:"";position:absolute;left:2px;top:2px;width:27px;height:27px;border-radius:50%;background:#fff;box-shadow:0 2px 4px rgba(0,0,0,.2);transition:transform .15s}' +
+      '.sw input:checked+i{background:#34c759}.sw input:checked+i:after{transform:translateX(20px)}' +
+      '.bar{position:fixed;left:0;right:0;bottom:0;display:flex;gap:10px;padding:10px 16px calc(10px + env(safe-area-inset-bottom));background:var(--bg)}' +
+      '.bar button{flex:1;height:46px;border:0;border-radius:12px;font-size:16px;font-weight:600;white-space:nowrap}.save{background:var(--acc);color:#fff}.reset{background:var(--card);color:var(--fg)}' +
+      '.note{font-size:12px;color:var(--sub);margin:8px 4px}#toast{position:fixed;left:50%;top:40%;transform:translateX(-50%);background:rgba(0,0,0,.8);color:#fff;padding:10px 18px;border-radius:10px;font-size:14px;display:none}' +
+      '</style></head><body><div class="note" id="src"></div><div class="card" id="app"></div>' +
+      '<div class="note">其余去广告功能一直开着。保存后把京东划掉重新打开生效；这里的设置优先于 Surge 里的模块参数，点「恢复默认」回到模块参数。</div>' +
+      '<div class="bar"><button class="reset" id="reset">恢复默认</button><button class="save" id="save">保存</button></div><div id="toast"></div>' +
+      '<script>var D=' + data + ';var V={};D.items.forEach(function(it){V[it.k]=D.cur[it.k]?1:0});' +
+      'var src=document.getElementById("src");src.textContent=D.saved?"当前用的是这里保存过的设置":"当前用的是 Surge 模块参数";' +
+      'var app=document.getElementById("app");D.items.forEach(function(it){var r=document.createElement("div");r.className="row";' +
+      'var t=document.createElement("div");t.textContent=it.n;if(it.d){var s=document.createElement("div");s.className="d";s.textContent=it.d;t.appendChild(s)}r.appendChild(t);' +
+      'var l=document.createElement("label");l.className="sw";var cb=document.createElement("input");cb.type="checkbox";cb.checked=!!V[it.k];cb.onchange=function(){V[it.k]=cb.checked?1:0};' +
+      'l.appendChild(cb);l.appendChild(document.createElement("i"));r.appendChild(l);app.appendChild(r)});' +
+      'function toast(m){var t=document.getElementById("toast");t.textContent=m;t.style.display="block";setTimeout(function(){t.style.display="none"},1600)}' +
+      'document.getElementById("save").onclick=function(){fetch("/jdpure/save",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(V)}).then(function(r){return r.json()}).then(function(j){toast(j.ok?"已保存，重开京东生效":"保存失败");if(j.ok)src.textContent="当前用的是这里保存过的设置"}).catch(function(){toast("保存失败：Surge 没接住请求")})};' +
+      'var armed=0;document.getElementById("reset").onclick=function(){var b=this;if(!armed){armed=1;b.textContent="再点一次确认";setTimeout(function(){armed=0;b.textContent="恢复默认"},2500);return}fetch("/jdpure/reset",{method:"POST"}).then(function(){toast("已恢复为模块参数");setTimeout(function(){location.reload()},900)})};' +
+      '</script></body></html>';
+    return reply(200, "text/html; charset=utf-8", html);
+  }
+}
+try {
+  jdpure();
+} catch (_) {
+  $done({});
+}
```
</details>
- Scripts/mirrors/Hey-sayiwanna/JDPure.v18.js · 新增成功 · +958 / -0

<details>
<summary>展开差异（+958 / -0）</summary>

```diff
@@ -0,0 +1,958 @@
+// JDPure.v18.js — 京东 16.2+ / 京东外卖 界面精简与去广告脚本 (Hey-sayiwanna)
+// v18：同一份脚本兼容 Quantumult X（JDPure.qx.conf）：本地存储走 $prefs，设置页 / 本地应答按 QX 的 $done 格式返回；
+//      Surge 里 Map Local 本地应答的几个弹窗 / 角标 / 搜索框推广接口，QX 里改由本脚本按同样内容应答。Surge 下行为不变
+// v17：新增开关「我的页保留钱包」（默认关）：打开后京东「我的」的钱包栏（白条 / 金条 / 银行卡 / 钱包）和京东外卖「我的」的钱包楼层原样保留
+// v16：京东外卖 App 首页顶部「钓个外卖」横条和「超级补贴」恢复原样（v15 的空楼层占位会多出一条白条），京东 App 秒送页照旧去掉
+// v15：修京东外卖 App 首页第一家店被筛选栏盖住（外卖首页顶部楼层删空后 App 排版算错，现在留一个内容为空的楼层占位）
+// v14：新品页连分页懒加载的楼层也一起藏（页面数据里的 paginationFlrs 名单）；外卖首页 / 翻页、搜索热榜先看有没有要去的东西，没有就不解析；
+//      模块里把商品曝光 / 广告点击上报（sh.jd.com、ccc-x.jd.com）本地回成功，jddebug.com 探测域名直接解析到 0.0.0.0，不再等 DNS 超时
+// v13：商品页去底部「您有 1 个红包即将过期」黄条（wareBusiness 的 BottomTipBar）和分享键上的「领福利」气泡（queryWechatDomainActivity_jsf）；
+//      新品页改成「只藏不删」：v12 把楼层从页面数据里删掉，和服务器先渲染好的页面对不上，商品流顶上的分类就只剩文字了；
+//      现在页面数据只去悬浮广告，其余楼层用样式藏起来；秒送购物页去右下角「下单返现」悬浮窗；
+//      商品详情请求去掉 available-dictionary 头（模块里），服务器就不会回 Surge 解不开的字典压缩（dcb），脚本才处理得到
+// v12：外卖「我的」去「每日赚钱 · 超级月卡 · 领券中心 · 亲密卡 · 签到领券」一排；
+//      首页顶栏「特价」「新品」直接打开商品页，不再套多分栏容器（顶部「推荐 / 特价二手」「新品推荐 / 新奇集市…」那排没了）；
+//      新品页只留商品流，去掉新发布 / 十点抢新 / 尖货抽签 / 天天领红包和悬浮广告；
+//      秒送翻页接口 hours_feeds_page 也去插播横幅；
+//      试关京东私有加密通道（basicConfig JDCronet 开关）：外卖往下滑时翻页请求先走私有通道被拒、要等十来秒才改走 HTTPS，就是「加载中」卡住的原因
+// v11：只剩两个开关（顶栏保留「特价」「新品」），首页图标、特价分栏、搜索热榜、秒送常点 / 购物页图标 / 外卖横条全去，按 functionId 分发
+// 整个脚本包在 try 里：任何意外都直接放行原响应，绝不让 Surge 干等到超时（那样 App 会卡住）
+function jdpure() {
+  const url = ($request && $request.url) || "";
+  const ua = (() => {
+    const h = ($request && $request.headers) || {};
+    for (const k of Object.keys(h))
+      if (k.toLowerCase() === "user-agent") return String(h[k]);
+    return "";
+  })();
+
+  // 1. 开关：Surge 参数 → 京东「设置 → 去广告设置」里保存的值（优先）
+  const args = {
+    top_keep_tejia: 1,
+    top_keep_new: 0,
+    keep_wallet: 0
+  };
+  const ARG_MAP = {
+    "顶栏保留特价": "top_keep_tejia",
+    "顶栏保留新品": "top_keep_new",
+    top_keep_tejia: "top_keep_tejia",
+    top_keep_new: "top_keep_new",
+    "我的保留钱包": "keep_wallet",
+    keep_wallet: "keep_wallet"
+  };
+  const IS_QX = typeof $task !== "undefined" || (typeof $prefs !== "undefined" && typeof $persistentStore === "undefined");
+  const store = typeof $persistentStore !== "undefined" ? $persistentStore :
+    typeof $prefs !== "undefined" ? {
+      read: (k) => $prefs.valueForKey(k),
+      write: (v, k) => (v === "" || v == null ? $prefs.removeValueForKey(k) : $prefs.setValueForKey(String(v), k))
+    } : null;
+  // 本地应答：Surge 用 {response:{status:200}}，QX 的 script-echo-response 用 {status:"HTTP/1.1 200 OK"}
+  const STATUS_TEXT = {
+    200: "OK",
+    400: "Bad Request"
+  };
+  const echo = (status, headers, b) => IS_QX ?
+    $done({
+      status: "HTTP/1.1 " + status + " " + (STATUS_TEXT[status] || "OK"),
+      headers,
+      body: b
+    }) :
+    $done({
+      response: {
+        status,
+        headers,
+        body: b
+      }
+    });
+  const readStore = (k) => {
+    try {
+      return store ? store.read(k) : null;
+    } catch (_) {
+      return null;
+    }
+  };
+  const writeStore = (v, k) => {
+    try {
+      if (store) store.write(v, k);
+    } catch (_) {}
+  };
+  if (typeof $argument === "string" && $argument) {
+    for (const pair of $argument.split("&")) {
+      const eq = pair.indexOf("=");
+      if (eq <= 0) continue;
+      let k = pair.slice(0, eq).trim(),
+        v = pair.slice(eq + 1).trim();
+      try {
+        k = decodeURIComponent(k);
+        v = decodeURIComponent(v);
+      } catch (_) {}
+      const key = ARG_MAP[k];
+      if (key && v !== "" && !v.startsWith("{{{")) args[key] = Number(v) ? 1 : 0;
+    }
+  }
+  const SETTINGS_KEY = "JDPure_settings";
+  let saved = null;
+  try {
+    const raw = readStore(SETTINGS_KEY);
+    if (raw) saved = JSON.parse(raw);
+  } catch (_) {
+    saved = null;
+  }
+  if (saved && typeof saved === "object")
+    for (const k of Object.keys(args))
+      if (k in saved) args[k] = Number(saved[k]) ? 1 : 0;
+
+  // 2. 请求阶段：本地设置页；以及（QX 用）Surge 里由 Map Local 本地应答的几个接口
+  if (typeof $response === "undefined") {
+    if (/^https?:\/\/pro\.m\.jd\.com\/jdpure\//.test(url)) return settingsPage();
+    const lm = url.match(/[?&]functionId=([^&#]+)/);
+    const lfid = lm ? lm[1] : "";
+    const LOCAL = [
+      [/^(?:queryPagePopWindow|babelGetGuideTips|getWidgetV\d+|stationPullService|pendant|videoRedPacket|hourOrder_entrance_bubble|discoverCorner\w*|bottomNavigationCorner\w*)$/, '{"code":"0","subCode":"0","isShow":"0","msg":"success","result":{},"success":true}'],
+      [/^cornerCarousel$/, '{"code":"0","bizCode":"0","message":"success","data":{"cornerInfoList":[]}}'],
+      [/^getBubbleInfo$/, '{"code":"0","result":[]}'],
+      [/^searchBoxWord$/, '{"code":"0","data":[],"list":[]}'],
+      [/^search_recommendRanking$/, '{"code":"0","result":[]}'],
+      [/^cfc_traces$/, '{"result":"请求成功","resultCode":"1"}']
+    ];
+    for (const [re, b] of LOCAL)
+      if (re.test(lfid)) return echo(200, {
+        "Content-Type": "application/json"
+      }, b);
+    return $done({});
+  }
+  const body = $response && typeof $response.body === "string" ? $response.body : "";
+  if (body.length < 10) return $done({});
+
+  // 3. H5 活动页（秒送「购物」页 / 新品页）
+  if (/\/mall\/active\/(?:3qiRpDyYgnnYFbuzuTatBgbKdtFr|3ejBfFZtaQMQ4RYpBxHekmm9vyrs)\//.test(url)) return h5Page();
+
+  const m = url.match(/[?&]functionId=([^&#]+)/);
+  let fid = m ? m[1] : "";
+  try {
+    fid = decodeURIComponent(fid);
+  } catch (_) {}
+  // 商品详情（约 200 KB，下单主流程）不整包解析再生成，只把「BottomTipBar」这一段原样剪掉，其余一个字节都不动
+  if (fid === "wareBusiness") {
+    const cut = cutKey(body, "BottomTipBar");
+    return $done(cut === body ? {} : {
+      body: cut
+    });
+  }
+  const H = handlers();
+  const handler = (Object.prototype.hasOwnProperty.call(H, fid) && H[fid]) || (/^uniformRecommend/.test(fid) ? recommend : /^hours_feeds_\d+$/.test(fid) ? hoursFeeds : /^queryMessages/.test(fid) ? queryMessages : /^(?:payFinish|getPayFinish)\w*$/.test(fid) ? payFinish : /^(?:dp|dianping)/.test(fid) ? dianping : null);
+  if (!handler) return $done({});
+  // 大响应先看一眼有没有要改的东西，没有就不解析
+  const NEED = {
+    queryWechatDomainActivity_jsf: /bubbleTextContent/,
+    hotSearchTerms: /"rankName"/,
+    hours_feeds_page: /CMS_Banner|Retail_Hot_Products/
+  };
+  const need = NEED[fid] || (/^hours_feeds_\d+$/.test(fid) ? /Operation_Tags|HotProductFloor|CMS_Banner|Retail_Hot_Products|"floorStyle":"?92\b/ : null);
+  if (need && !need.test(body)) return $done({});
+  const c = body.charAt(0) === "{" ? "{" : body.trimStart().charAt(0);
+  if (c !== "{") return $done({});
+  let obj;
+  try {
+    obj = JSON.parse(body);
+  } catch (_) {
+    return $done({});
+  }
+  if (!obj || typeof obj !== "object") return $done({});
+  let changed = false;
+  try {
+    changed = handler(obj) === true;
+  } catch (_) {
+    changed = false;
+  }
+  return $done(changed ? {
+    body: JSON.stringify(obj)
+  } : {});
+
+  // ───────────────────────── H5 页 ─────────────────────────
+  // 页面是服务器先渲染好再由页面脚本接管的，楼层不能从数据里删（删了对不上，样式会乱），只用样式藏：
+  //   购物页：顶部两排图标（class=quickLinks）；新品页：除商品流（providerData 里带 tabList 的那层）以外的楼层（class=module_楼层号）。
+  // 悬浮广告（「下单返现」「赢明星红包」）不在服务器渲染的页面里，可以安全地从数据里去掉
+  function h5Page() {
+    if (body.includes("jdpure-h5")) return $done({});
+    const shop = url.includes("3qiRpDyYgnnYFbuzuTatBgbKdtFr");
+    const hide = shop ? [".quickLinks"] : [];
+    let out = body;
+    const mark = "window.__react_data__ = ";
+    const st = body.indexOf(mark);
+    const a = st < 0 ? -1 : st + mark.length;
+    const b = a < 0 ? -1 : body.indexOf("\n", a);
+    if (b > a) {
+      let raw = body.slice(a, b).trimEnd();
+      const semi = raw.endsWith(";");
+      if (semi) raw = raw.slice(0, -1);
+      let d = null;
+      try {
+        d = JSON.parse(raw);
+      } catch (_) {
+        d = null;
+      }
+      const ad = d && d.activityData;
+      if (ad && Array.isArray(ad.floorList)) {
+        if (!shop) {
+          const isFeed = (f) => f && f.providerData && Array.isArray(f.providerData.tabList);
+          const feed = ad.floorList.find(isFeed);
+          if (feed) {
+            // 页面里已有的楼层 + 分页名单里往下滑才加载的楼层，除了商品流全藏
+            const ids = new Set();
+            for (const f of ad.floorList)
+              if (f && f !== feed && f.moduleId != null) ids.add(String(f.moduleId));
+            try {
+              for (const g of JSON.parse(ad.paginationFlrs || "[]"))
+                if (Array.isArray(g))
+                  for (const id of g) ids.add(String(id));
+            } catch (_) {}
+            ids.delete(String(feed.moduleId));
+            for (const id of ids)
+              if (/^\d+$/.test(id)) hide.push(".module_" + id);
+          }
+        }
+        const isFloat = (f) => f && f.template === "floatLayer";
+        if (ad.floorList.some(isFloat) || (Array.isArray(ad.floatLayerList) && ad.floatLayerList.length)) {
+          ad.floorList = ad.floorList.filter((f) => !isFloat(f));
+          if (Array.isArray(ad.orderedFloorList)) ad.orderedFloorList = ad.orderedFloorList.filter((f) => !isFloat(f));
+          ad.floatLayerList = [];
+          if ("haveFloatLayer" in ad) ad.haveFloatLayer = false;
+          // 写回同一行；</ 和 U+2028/2029 要转义，不然会截断页面里的 <script>
+          const json = JSON.stringify(d).replace(/<\//g, "<\\/").replace(/\u2028/g, "\\u2028").replace(/\u2029/g, "\\u2029");
+          out = body.slice(0, a) + json + (semi ? ";" : "") + body.slice(b);
+        }
+      }
+    }
+    const i = out.indexOf("</head>");
+    if (hide.length && i > 0) out = out.slice(0, i) + '<style id="jdpure-h5">' + hide.join(",") + "{display:none!important}</style>" + out.slice(i);
+    return $done(out === body ? {} : {
+      body: out
+    });
+  }
+
+  // ───────────────────────── 工具 ─────────────────────────
+  function isAd(it) {
+    if (!it || typeof it !== "object") return false;
+    if (it.isAd === 1 || it.isAd === true || it.isAd === "1" || it.adFlag === 1 || it.adFlag === true || it.adFlag === "1") return true;
+    if (it.ad_info || it.advertInfo || it.adInfo || it.adSource) return true;
+    if (typeof it.clickUrl === "string" && /(?:jzt|img-x|c-nfa|cm|bdsp(?:-x)?|dsp-x)\.jd\.com|ad\.3\.cn/i.test(it.clickUrl)) return true;
+    return /^(?:recommend_surveyPositive|recommend_surveyProfile|recommend_JDUR_interactive|recommend_ad_\w+)$/i.test(String(it.templateId || it.mId || it.refId || it.floorType || it.moduleId || ""));
+  }
+  // 删掉对象里存在的键，返回是否删过
+  function del(o, keys) {
+    let hit = false;
+    if (o && typeof o === "object")
+      for (const k of keys)
+        if (k in o) {
+          delete o[k];
+          hit = true;
+        }
+    return hit;
+  }
+  // 过滤数组字段，返回是否变了
+  function filt(o, k, keep) {
+    const a = o && o[k];
+    if (!Array.isArray(a)) return false;
+    const b = a.filter(keep);
+    if (b.length === a.length) return false;
+    o[k] = b;
+    return true;
+  }
+  // 特价页的 babelChannel：首页顶栏「特价」链接里带（16.2.0 是 ttt49），处理 welcomeHome 时记下来
+  function isTejia(o) {
+    const cp = o && o.channelPoint;
+    if (!cp || !cp.babelChannel) return false;
+    const ch = String(cp.babelChannel);
+    return ch === "ttt49" || String(readStore("JDPure_tejia_channel") || "").split(",").includes(ch);
+  }
+
+  // ───────────────────────── 各接口 ─────────────────────────
+  // functionId → 处理函数（函数声明会提升，上面分发时就能用）
+  function handlers() {
+    return {
+      basicConfig,
+      start,
+      queryMessagesV1326: queryMessages,
+      accountButtonV714: accountButton,
+      msgConfig,
+      cart,
+      qryAppBabelFloors: babelFloors,
+      queryUpgradeMultiTab: babelTabs,
+      welcomeHome,
+      payFinish: payFinish,
+      getPayFinish: payFinish,
+      myOrderInfo,
+      deliverLayer,
+      orderTrackBusiness: deliverLayer,
+      personinfoBusiness: personinfo,
+      myjdSetBusiness: myjdSet,
+      jdDiscoveryFloorWithList: discovery,
+      videoHb_newCustomerHbLayer: newCustomerHb,
+      hotSearchTerms,
+      queryWechatDomainActivity_jsf: shareBubble,
+      hours_home: hoursHome,
+      hours_feeds_page: hoursFeedsPage,
+      wmHome,
+      getTabHomeInfo: tabHomeInfo,
+      queryFloorDataForColor: floorDataForColor
+    };
+  }
+
+  function basicConfig(obj) {
+    const d = obj.data;
+    if (!d || typeof d !== "object") return false;
+    if (d.JDHttpToolKit && d.JDHttpToolKit.httpdns) {
+      d.JDHttpToolKit.httpdns.httpdns = "0";
+      d.JDHttpToolKit.httpdns.dnsvip = "";
+    }
+    if (d.JDHttpToolKit && d.JDHttpToolKit.dnsvipV6) d.JDHttpToolKit.dnsvipV6.dnsvip_v6 = "";
+    const fc = d.JDFoundationConfig;
+    if (fc && fc.NetworkConfig) {
+      fc.NetworkConfig.encryptTransmission = "0";
+      fc.NetworkConfig.encryptFailedThreshold = 1;
+    }
+    if (fc && fc.PhcEngineConfig) fc.PhcEngineConfig.phcEngineConfig = "0";
+    if (d.JDReact && d.JDReact.JDReactDNS) d.JDReact.JDReactDNS.switch = "0";
+    if (d.JDCart && d.JDCart.requestEncryption) d.JDCart.requestEncryption.isRequestBodyEncrypt = "0";
+    const s = d.JDSearch;
+    if (s && s.couponEncryptBodySwitcher) s.couponEncryptBodySwitcher.shouldOpenEncrypt = "0";
+    if (s && s.searchRequest) s.searchRequest.isEncryptBody = "0"; // 搜索请求不加密，走普通 HTTPS
+    // 消息页底部推荐抽屉（source 101）本地缓存张数改 0，不然接口回空了还显示上次的
+    const cc = d.JDUniformRecommend && d.JDUniformRecommend.cacheCardCount;
+    if (cc && cc.value && typeof cc.value === "object") cc.value["101"] = "0";
+    if (d.JDMyJd && d.JDMyJd.recommendPreloadSwitchV15110) d.JDMyJd.recommendPreloadSwitchV15110.value = "0";
+    const msg = d.JDMessage;
+    if (msg && msg.socketmonitor) {
+      msg.socketmonitor.isSocketEstablishedAhead = 0;
+      msg.socketmonitor.isSocketReport = 0;
+    }
+    if (msg && msg.pushguide) {
+      msg.pushguide.popUpTimes = "0";
+      msg.pushguide.requestTimes = "0";
+      msg.pushguide.pushDialogStyle4 = "0";
+    }
+    if (d.JDXView && d.JDXView.TejiaTabTip && d.JDXView.TejiaTabTip.config) d.JDXView.TejiaTabTip.config.disable = true;
+    if (d.JDXView && d.JDXView.xviewLaunchReqOptA2) d.JDXView.xviewLaunchReqOptA2.close = 1;
+    // v12：私有加密通道（抓包里首字节 16 5f 58 的连接，模块一直在拦）的开关和走它的接口名单都在 JDCronet 里（加密的），删掉让请求直接走 HTTPS，
+    //      省掉每次启动一百多次被拒的连接，也让秒送翻页不用先失败再等十来秒
+    if (d.JDCronet) del(d.JDCronet, ["enc_switch", "enc_businessTask"]);
+    return true;
+  }
+
+  // 开屏广告
+  function start(obj) {
+    let ch = false;
+    if (Array.isArray(obj.images) && obj.images.length) {
+      obj.images = [];
+      ch = true;
+    }
+    if (Array.isArray(obj.data) && obj.data.length) {
+      obj.data = [];
+      ch = true;
+    }
+    if ("showTimesDaily" in obj && obj.showTimesDaily !== 0) {
+      obj.showTimesDaily = 0;
+      ch = true;
+    }
+    return ch;
+  }
+
+  // 推荐接口：只动首页（9）/ 特价页（93）/ 购物车（6）/ 消息页抽屉（101），商品卡片流（38 等）原样放行
+  function recommend(obj) {
+    if (/[?&]appid=MessageCenter(?:&|$)/i.test(url)) {
+      for (const k of Object.keys(obj)) delete obj[k];
+      Object.assign(obj, {
+        code: "0",
+        hasNext: false,
+        wareInfoList: [],
+        floors: [],
+        data: [],
+        list: []
+      });
+      return true;
+    }
+    if (fid === "uniformRecommend") {
+      // 消息页抽屉：第 1 页带 recommend_message_tab，往下滑的每一页都带 userFlagInfo + isRetry + title（商品卡片流三个都没有）
+      const isMsg = (obj.tabTnInfo && JSON.stringify(obj.tabTnInfo).includes("recommend_message_tab")) || ("userFlagInfo" in obj && "isRetry" in obj && "title" in obj);
+      if (!isMsg) return false;
+      obj.wareInfoList = [];
+      obj.tabs = [];
+      obj.hasNext = false;
+      delete obj.interactiveTab;
+      return true;
+    }
+    if (fid === "uniformRecommend6") { // 购物车底部「快点来看看」
+      if (!Array.isArray(obj.wareInfoList)) return false;
+      obj.wareInfoList = [];
+      obj.hasNext = false;
+      if ("title" in obj) obj.title = "";
+      if ("dmTitle" in obj) obj.dmTitle = "";
+      return true;
+    }
+    const home = fid === "uniformRecommend9",
+      tejia = fid === "uniformRecommend93";
+    if (!home && !tejia) return false;
+    let ch = false;
+    // v11：特价页商品流上面那排分类（推荐 / 特价权益 / 数码 / 休闲食品…31 个）整排去掉，只看「推荐」
+    if (tejia && Array.isArray(obj.tabs) && obj.tabs.length) {
+      obj.tabs = [];
+      delete obj.tabTnInfo;
+      ch = true;
+    }
+    const list = obj.wareInfoList;
+    if (Array.isArray(list) && list.length) {
+      const kept = list.filter((it) => {
+        if (!it || isAd(it)) return false;
+        if (it.isMonetized === true || it.isMonetized === "true" || it.isMonetized === "True") return false;
+        if (String(it.itemType) === "66") return false; // 直播间卡片
+        if (home && String(it.isStoreGoods) === "1") return false; // 首页里的秒送外卖门店商品
+        return true;
+      });
+      if (kept.length && kept.length !== list.length) {
+        obj.wareInfoList = kept;
+        ch = true;
+      }
+      // 首页商品点开走完整商品详情页（去掉 rec_mini 沉浸式卡片跳转）
+      if (home)
+        for (const it of obj.wareInfoList)
+          if (it && it.jumpUrlType === "rec_mini") {
+            delete it.jumpUrlType;
+            delete it.jumpDesUrl;
+            delete it.isJumpApp;
+            ch = true;
+          }
+    }
+    return ch;
+  }
+
+  // 消息页：「优惠」「互动」照常显示，点进去是空的；红点清零，活动日历去掉
+  function queryMessages(obj) {
+    let ch = false;
+    const isPromo = (x) => x && (/^(?:Promotion|Interact)$/.test(String(x.tabName)) || String(x.accountType) === "2" || String(x.accountType) === "12" || x.tabId === "1_2" || x.tabId === "1_12");
+    if (Array.isArray(obj.topTabList)) {
+      for (const p of obj.topTabList.filter(isPromo)) {
+        if (p.bubblesCount || p.redPoint || p.oldBubblesCount || p.oldRedPoint) ch = true;
+        p.bubblesCount = 0;
+        p.oldBubblesCount = 0;
+        p.redPoint = false;
+        p.oldRedPoint = false;
+        if ("msgTitle" in p) p.msgTitle = "";
+      }
+      const cur = typeof obj.index === "number" ? obj.topTabList[obj.index] : null;
+      if (cur && isPromo(cur)) {
+        if (Array.isArray(obj.msgEntityList) && obj.msgEntityList.length) {
+          obj.msgEntityList = [];
+          ch = true;
+        }
+        if (Array.isArray(obj.msgAccountList) && obj.msgAccountList.length) {
+          obj.msgAccountList = [];
+          ch = true;
+        }
+        obj.cursor = null;
+      }
+    }
+    if (obj.activityCard) {
+      obj.activityCard = null;
+      ch = true;
+    }
+    if (obj.harmonyShowTabFeeds === true) {
+      obj.harmonyShowTabFeeds = false;
+      ch = true;
+    }
+    return ch;
+  }
+  // 点进「优惠」时右上角的「权益中心」按钮
+  function accountButton(obj) {
+    if (!Array.isArray(obj.button) || !obj.button.some((b) => b && (/rights\.m\.jd\.com/.test(String(b.landPageUrl || "")) || b.name === "权益中心"))) return false;
+    obj.button = null;
+    return true;
+  }
+  // 消息页抽屉不吸底、露出高度 0
+  function msgConfig(obj) {
+    const ab = obj.abtestResultMap;
+    let ch = false;
+    if (ab && ab.feedStickyBottom && ab.feedStickyBottom.result && ab.feedStickyBottom.result.hitFeedStickyBottom === "1") {
+      ab.feedStickyBottom.result.hitFeedStickyBottom = "0";
+      ch = true;
+    }
+    if (ab && ab.feedHeightTest && ab.feedHeightTest.result && ab.feedHeightTest.result.feedHeight !== "0") {
+      ab.feedHeightTest.result.feedHeight = "0";
+      ch = true;
+    }
+    return ch;
+  }
+  // 购物车：去「推荐榜单」、优惠福利券卡
+  function cart(obj) {
+    if (!obj.cartInfo || typeof obj.cartInfo !== "object") return false;
+    let ch = del(obj, ["emptyCartRecommendFloor"]);
+    if (obj.coupon && typeof obj.coupon === "object" && obj.coupon.couponId) {
+      delete obj.coupon;
+      ch = true;
+    }
+    if (obj.cartInfo.isShieldBottomRecommFlag === false) {
+      obj.cartInfo.isShieldBottomRecommFlag = true;
+      ch = true;
+    }
+    return ch;
+  }
+
+  // 原生活动页：所有页面去弹出浮层；特价页只留商品流楼层
+  function babelFloors(obj) {
+    let ch = false;
+    if (Array.isArray(obj.floatLayerList) && obj.floatLayerList.length) {
+      obj.floatLayerList = [];
+      ch = true;
+    }
+    if (isTejia(obj) && Array.isArray(obj.floorList)) {
+      const feeds = obj.floorList.filter((f) => f && f.template === "feeds");
+      if (feeds.length && feeds.length !== obj.floorList.length) {
+        obj.floorList = feeds;
+        ch = true;
+      }
+    }
+    return ch;
+  }
+  // 特价页顶部分栏（推荐 / 9.9包邮 / 今日特价 / 特价二手…）只留第一个「推荐」
+  function babelTabs(obj) {
+    const mt = obj.upgradeMultiTab;
+    if (!isTejia(obj) || !mt || !Array.isArray(mt.topTabList)) return false;
+    let ch = false;
+    if (mt.topTabList.length > 1) {
+      mt.topTabList = mt.topTabList.slice(0, 1);
+      mt.topTabIndex = 0;
+      ch = true;
+    }
+    if (mt.tabConfig && del(mt.tabConfig, ["beckonLayerConfig"])) ch = true; // 进页面 10 秒后飘出来的动图
+    return ch;
+  }
+
+  // 首页
+  function welcomeHome(obj) {
+    let ch = false;
+    const mt = obj.multipleTabs && obj.multipleTabs.content;
+    if (mt && Array.isArray(mt.data)) {
+      // 顶栏：首页、秒送一直在；特价、新品看开关
+      const keep = new Set(["首页", "秒送"]);
+      if (args.top_keep_tejia) keep.add("特价");
+      if (args.top_keep_new) keep.add("新品");
+      for (const tb of mt.data) {
+        if (tb && String(tb.tabName || "").trim() === "特价" && typeof tb.url === "string") {
+          const bc = tb.url.match(/[?&]babelChannel=([A-Za-z0-9_]+)/);
+          if (bc && bc[1] !== readStore("JDPure_tejia_channel")) writeStore(bc[1], "JDPure_tejia_channel");
+        }
+      }
+      const kept = mt.data.filter((tb) => tb && (keep.has(String(tb.tabName || "").trim()) || String(tb.tabType) === "0"));
+      if (kept.length && kept.length !== mt.data.length) {
+        mt.data = kept;
+        ch = true;
+      }
+      // v12：「特价」「新品」的链接去掉 mTabId，直接打开商品页，不再套顶部那排分栏（推荐 / 特价二手…）
+      for (const tb of mt.data) {
+        if (tb && /^(?:特价|新品)$/.test(String(tb.tabName || "").trim()) && typeof tb.url === "string" && /[?&]mTabId=/.test(tb.url)) {
+          tb.url = tb.url.replace(/([?&])mTabId=[^&#]*&?/, "$1").replace(/[?&]$/, "");
+          ch = true;
+        }
+      }
+    }
+    // 右上角轮播活动、活动日历引导、皮肤 / 浮层
+    if (del(obj, ["promotionTabs", "calender", "floatLayer", "topBgImgBig", "pullDownFloor", "skinConfig", "searchIcon"])) ch = true;
+    if (Array.isArray(obj.webViewFloorList) && obj.webViewFloorList.length) {
+      obj.webViewFloorList = [];
+      ch = true;
+    }
+    // 楼层：活动卡片（hybrid）、图标（dynamicIcon，v11 整排去掉）、各种浮层，只留搜索框和商品流
+    const DROP = new Set(["hybrid", "dynamicIcon", "bottomXview", "float", "photoCeiling", "ruleFloat", "searchIcon", "topRotate", "tabBarAtmosphere", "xview", "popWindow", "appcenter", "kingkong", "categoryTab", "category", "subTab", "navTab", "topTab", "headTab", "multiTab"]);
+    if (filt(obj, "floorList", (fl) => fl && !DROP.has(String(fl.type || "")) && !isAd(fl))) ch = true;
+    return ch;
+  }
+
+  // 支付完成页 / 订单 / 物流页里的广告楼层
+  function payFinish(obj) {
+    const AD = new Set(["pay_finish_waimai_rec_floor", "pay_finish_plus_prize_floor", "pay_finish_three_gift_floor", "pay_finish_pull_weed_floor", "pay_finish_nine_box_floor", "pay_finish_compress_nineBox_floor", "pay_finish_channel_flow_floor", "pay_finish_share_growth_floor", "recommendfloor", "recommendFloor", "bannerFloor"]);
+    const keep = (f) => f && !AD.has(String(f.mId || f.refId || f.moduleId || f.floorId || "")) && !isAd(f);
+    let ch = filt(obj, "floors", keep);
+    if (obj.data && filt(obj.data, "floors", keep)) ch = true;
+    if (obj.result && filt(obj.result, "floors", keep)) ch = true;
+    return ch;
+  }
+
+  function myOrderInfo(obj) {
+    const AD = new Set(["bannerFloor", "bpDynamicFloor", "plusFloor", "recommendfloor", "recommendFloor", "order_detail_plant_grass", "plantGrassFloor", "waimaiRecFloor"]);
+    return filt(obj, "floors", (f) => f && !AD.has(String(f.mId || f.refId || "")));
+  }
+
+  function deliverLayer(obj) {
+    const AD = new Set(["banner", "jdDeliveryBanner", "recommendfloor", "recommendFloor", "order_detail_plant_grass", "plantGrassFloor"]);
+    const a = del(obj, ["bannerInfo"]);
+    return filt(obj, "floors", (f) => f && !AD.has(String(f.mId || f.refId || ""))) || a;
+  }
+
+  // 我的页
+  function personinfo(obj) {
+    const DROP = new Set(["bigSaleFloor", "conciseBigSaleFloor", "conciseBigSaleTNFloor", "conciseBigSaleFloorTNLarge", "newBigSaleFloor", "newBigSaleFloorTN", "behaviorFloor", "behaviorFloor_v26", "jdmine_behavior_move", "buyOften", "newAttentionCard", "newStyleAttentionCard", "wmAttentionTN", "elder_attention", "newsFloor", "noticeFloor", "plusFloor", "recommendfloor", "recommendFloor", "recommendFloorTN", "iconToolFloor", "joyFloor", "gameFloor", "loanFloor", "financeFloor", "actionTNFloor", "simpleCardFloorTN"]);
+    if (args.keep_wallet) DROP.delete("simpleCardFloorTN");
+    const POP = ["commonPopup", "commonPopup_dynamic", "floatLayer", "equityTips", "equityWindows", "equityFloatLayer", "page_tips", "page_windows", "vpage_windows", "freqCardInfoList", "lottieFatigue", "lottieFatigueInfo", "sidebarXview", "dialogXview", "tipsXview", "newPlusBlackCard", "plusBlackCard", "studentCard", "titleBarIconBubble", "titleBarIconBubbleHeadGp", "serviceStripInfo"];
+    const TN = ["cardList", "cardListStatic", "giftInfo", "lottieList", "lottieFatigue", "redDotList", "bannerList", "tipsInfo", "newsInfo", "concisePlusInfo"];
+    if (!args.keep_wallet) TN.push("walletList");
+    let ch = false;
+    const clean = (floors) => {
+      if (!Array.isArray(floors)) return floors;
+      const out = [];
+      for (const f of floors) {
+        if (!f || typeof f !== "object") continue;
+        if (DROP.has(String(f.mId || "")) || DROP.has(String(f.refId || ""))) {
+          ch = true;
+          continue;
+        }
+        const d = f.data;
+        if (d && typeof d === "object") {
+          if (del(d, POP)) ch = true;
+          if (Array.isArray(d.commonTips) && d.commonTips.length) {
+            d.commonTips = [];
+            ch = true;
+          }
+          if (Array.isArray(d.commonWindows) && d.commonWindows.length) {
+            d.commonWindows = [];
+            ch = true;
+          }
+          if (d.commentRemindInfo && Array.isArray(d.commentRemindInfo.infos) && d.commentRemindInfo.infos.length) {
+            d.commentRemindInfo.infos = [];
+            ch = true;
+          }
+          const td = d.tnData;
+          if (td && typeof td === "object") {
+            if (del(td, TN)) ch = true;
+            // v11：资产栏里的「秒送」券入口
+            if (filt(td, "equityList", (q) => !(q && q.functionId === "couponMiaoSong"))) ch = true;
+          }
+          // v11：右上角「设置」上冒出来的「工具」气泡
+          const nav = d.topNavigationBar;
+          if (nav && Array.isArray(nav.settingInfos))
+            for (const s of nav.settingInfos)
+              if (s && s.redDot && s.redDot.bubbleText) {
+                delete s.redDot;
+                ch = true;
+              }
+        }
+        out.push(f);
+      }
+      return out;
+    };
+    if (Array.isArray(obj.floors)) obj.floors = clean(obj.floors);
+    if (obj.others && Array.isArray(obj.others.floors)) obj.others.floors = clean(obj.others.floors);
+    if (del(obj, ["titleBarIconBubble", "titleBarIconBubbleHeadGp", "equityTips", "equityWindows", "equityFloatLayer"])) ch = true;
+    return ch;
+  }
+
+  // 设置页：最上面加「去广告设置」入口；头像卡片里「我的生活 · 重要的人…」去掉
+  function myjdSet(obj) {
+    if (!Array.isArray(obj.floors)) return false;
+    let ch = false;
+    const menu = obj.floors.find((f) => f && f.data && Array.isArray(f.data.nodes) && f.data.nodes.some((n) => n && n.functionId === "tongyong")) ||
+      obj.floors.find((f) => f && f.tnConfig && /setting_menu/.test(String(f.tnConfig.templateId || "")) && f.data && Array.isArray(f.data.nodes));
+    if (menu && !menu.data.nodes.some((n) => n && n.functionId === "jdpureSetting")) {
+      const ref = menu.data.nodes.find((n) => n && n.functionId === "tongyong") || menu.data.nodes[0] || {};
+      menu.data.nodes.unshift({
+        functionId: "jdpureSetting",
+        icon: ref.icon || "",
+        iconDark: ref.iconDark || ref.icon || "",
+        title: {
+          color: (ref.title && ref.title.color) || "#2e2e2e",
+          value: "去广告设置"
+        },
+        subtitle: {
+          color: (ref.subtitle && ref.subtitle.color) || "#848484",
+          value: "JDPure 模块开关"
+        },
+        showRedDot: 0,
+        redDotType: 0,
+        updateRedDotTime: 0,
+        jumpStyle: 1,
+        jumpInfo: {
+          jumpType: 1,
+          needLogin: 0,
+          jumpUrl: "https://pro.m.jd.com/jdpure/settings"
+        }
+      });
+      ch = true;
+    }
+    for (const f of obj.floors) {
+      const nodes = f && f.data && Array.isArray(f.data.nodes) ? f.data.nodes : [];
+      for (const n of nodes)
+        if (n && typeof n === "object" && "lifeInfo" in n) {
+          delete n.lifeInfo;
+          ch = true;
+        }
+    }
+    return ch;
+  }
+
+  // 「逛」页只留「关注」分栏（底栏「逛」本身是主程序写死的，去不掉）
+  function discovery(obj) {
+    if (!Array.isArray(obj.indexBanner)) return false;
+    const kept = obj.indexBanner.filter((b) => b && String(b.title || "").trim() === "关注");
+    if (!kept.length || kept.length === obj.indexBanner.length) return false;
+    kept[0].redPointStatus = 0;
+    obj.indexBanner = kept;
+    obj.defaultTabId = String(kept[0].id);
+    obj.redShowTabId = "";
+    return true;
+  }
+
+  function newCustomerHb(obj) {
+    const d = obj.data;
+    if (!d || typeof d !== "object") return false;
+    del(d, ["popAlertInfo", "popSignInfo", "flipDownInfo", "layerConfigInfo", "layerGoldCoinCapsuleInfo", "newCustomerSignPopInfo", "popTipInfo", "guideDto", "interactiveInfoParam"]);
+    d.isShow = 0;
+    d.popHb = "0";
+    d.floatType = 0;
+    d.desktopWidgetFlag = false;
+    return true;
+  }
+
+  // v11：搜索页底部「京东热榜 / 今日热搜 / 数码极客…」榜单（京东和秒送的搜索页都是这个接口），「搜索发现」不动
+  function hotSearchTerms(obj) {
+    if (!Array.isArray(obj.data) || !obj.data.length) return false;
+    obj.data = [];
+    return true;
+  }
+
+  // v13：从 JSON 文本里剪掉 "key":{...}（连同一个逗号），只认对象值；找不到或结构不对就原样返回。
+  //      商品页底部「您有 1 个红包即将过期，快去使用吧」黄条 = tnOverlayDataMap.BottomTipBar
+  function cutKey(text, key) {
+    const m = new RegExp('"' + key + '"\\s*:\\s*\\{').exec(text);
+    if (!m) return text;
+    let i = m.index + m[0].length,
+      depth = 1,
+      inStr = false;
+    for (; i < text.length && depth; i++) {
+      const ch = text.charCodeAt(i);
+      if (inStr) {
+        if (ch === 92) i++;
+        else if (ch === 34) inStr = false;
+      } else if (ch === 34) inStr = true;
+      else if (ch === 123) depth++;
+      else if (ch === 125) depth--;
+    }
+    if (depth) return text;
+    let a = m.index,
+      b = i;
+    let j = b;
+    while (j < text.length && /\s/.test(text[j])) j++;
+    if (text[j] === ",") b = j + 1;
+    else {
+      let k = a - 1;
+      while (k >= 0 && /\s/.test(text[k])) k--;
+      if (text[k] === ",") a = k;
+      else if (!(text[k] === "{" && text[j] === "}")) return text;
+    }
+    return text.slice(0, a) + text.slice(b);
+  }
+  // v13：商品页右上角分享键上冒出来的「领福利」气泡（分享裂变活动），分享本身不受影响
+  function shareBubble(obj) {
+    const d = obj.data;
+    if (!d || typeof d !== "object" || !d.bubbleTextContent) return false;
+    d.bubbleTextContent = "";
+    d.redDotStatus = 0;
+    d.hitActivity = false;
+    d.isHitActivity = false;
+    return true;
+  }
+
+  // 秒送页（hours_home）
+  function hoursHome(obj) {
+    const r = obj.result;
+    if (!r) return false;
+    let ch = false;
+    const sf = r.config && r.config.searchFloor;
+    if (sf && Array.isArray(sf.data))
+      for (const s of sf.data)
+        if (s && "searchWords" in s) {
+          delete s.searchWords;
+          ch = true;
+        }
+    // 顶部图标（floorStyle 37）和运营标签横条整排去掉
+    if (filt(r, "data", (x) => x && String(x.floorStyle) !== "37" && !(x.tnConfigVO && x.tnConfigVO.businessCode === "nearby_HourlyGo_Operation_Tags") && !isAd(x))) ch = true;
+    // v11：独立秒送页顶部「常点 · 首页 · 购物」去掉「常点」
+    const tt = r.config && r.config.topTabFloor;
+    if (tt && Array.isArray(tt.data) && tt.data.length > 1) {
+      const kept = tt.data.filter((t) => !(t && String(t.tabName || t.name || "").trim() === "常点"));
+      if (kept.length && kept.length !== tt.data.length) {
+        if (!kept.some((t) => t && t.selectFlag)) {
+          const home = kept.find((t) => t && String(t.tabName) === "首页");
+          if (home && "selectFlag" in home) home.selectFlag = 1;
+        }
+        tt.data = kept;
+        ch = true;
+      }
+    }
+    return ch;
+  }
+  // 外卖首页信息流（hours_feeds_xxxx）
+  function hoursFeeds(obj) {
+    const r = obj.result;
+    if (!r) return false;
+    let ch = false;
+    // 「钓个外卖 · 再享6折 · 领券中心 · 签到领券」横条（92 / Operation_Tags）、「超级补贴」（38 / HotProductFloor）
+    const isAdFloor = (x) => {
+      const bc = String((x && x.tnConfigVO && x.tnConfigVO.businessCode) || "");
+      return !!x && (String(x.floorStyle) === "92" || bc === "nearby_HourlyGo_Operation_Tags" || bc === "HourlyGo_HotProductFloor");
+    };
+    // v16：京东外卖 App 里这两层原样保留（删空会让筛选栏盖住第一家店，留空壳又多一条白条）；京东 App 的秒送页照旧去掉
+    const hcf = r.homeChannelFloorVOS;
+    if (!/JDWaimai/i.test(ua) && Array.isArray(hcf) && hcf.some(isAdFloor)) {
+      r.homeChannelFloorVOS = hcf.filter((x) => x && !isAdFloor(x));
+      ch = true;
+    }
+    // v11：插在店铺中间的横幅（今日特价 / 偏好助手 = type 220 CMS_Banner）、超市穿插（type 210 Retail_Hot_Products）
+    if (Array.isArray(r.feedsDataList)) {
+      for (const tab of r.feedsDataList) {
+        if (!tab || !Array.isArray(tab.feedsDataVOList)) continue;
+        const before = tab.feedsDataVOList.length;
+        const kept = tab.feedsDataVOList.filter(isStoreItem);
+        if (kept.length && kept.length !== before) {
+          tab.feedsDataVOList = kept;
+          if ("feedsTabDataSize" in tab) tab.feedsTabDataSize = typeof tab.feedsTabDataSize === "number" ? kept.length : String(kept.length); // 条数和列表对上（原来是字符串）
+          ch = true;
+        }
+      }
+    }
+    return ch;
+  }
+  // 店铺流里插播的横幅（今日特价 / 偏好助手 = CMS_Banner）、超市穿插（Retail_Hot_Products）
+  function isStoreItem(x) {
+    return !!x && !/^HourlyGo_(?:CMS_Banner|Retail_Hot_Products\w*)$/.test(String((x.tnConfigVO && x.tnConfigVO.businessCode) || ""));
+  }
+  // v12：往下滑翻页（hours_feeds_page，第 2 页起）同样去插播；feedsTabDataSize 是累计条数，删几条就减几条
+  function hoursFeedsPage(obj) {
+    const r = obj.result;
+    if (!r || !Array.isArray(r.data)) return false;
+    const kept = r.data.filter(isStoreItem);
+    const n = r.data.length - kept.length;
+    if (!n || !kept.length) return false;
+    r.data = kept;
+    if (r.feedsTabDataSize != null && !isNaN(Number(r.feedsTabDataSize))) {
+      const v = Math.max(0, Number(r.feedsTabDataSize) - n);
+      r.feedsTabDataSize = typeof r.feedsTabDataSize === "number" ? v : String(v);
+    }
+    return true;
+  }
+
+  function wmHome(obj) {
+    if (!Array.isArray(obj.floors)) return false;
+    // v12：「每日赚钱 · 超级月卡 · 领券中心 · 亲密卡 · 签到领券」那一排 = newIconfloorTN
+    const keepWallet = !!args.keep_wallet;
+    obj.floors = obj.floors.filter((f) => f && (keepWallet || f.mId !== "newWalletIdFloor") && f.mId !== "recommendfloor" && f.refId !== "newIconfloorTN");
+    const TNW = keepWallet ? ["newsInfo", "cardList", "cardListStatic"] : ["newsInfo", "cardList", "cardListStatic", "walletList"];
+    for (const f of obj.floors)
+      if (f.data && f.data.tnData) del(f.data.tnData, TNW);
+    return true;
+  }
+
+  function dianping(obj) {
+    const d = obj.data;
+    if (!d || !(d.tabList || d.searchDTO || d.wishlistDTO)) return false;
+    let ch = false;
+    if (d.searchDTO && del(d.searchDTO, ["searchWords"])) ch = true;
+    if (d.wishlistDTO && del(d.wishlistDTO, ["bubbleTip"])) ch = true;
+    if (Array.isArray(d.tabList)) {
+      d.tabList = d.tabList.filter((t) => t && (t.code === "recommendation" || t.code === "find_food")).map((t) => {
+        if (t.code === "recommendation" && Array.isArray(t.dpHomeFeedTabResultDTOList)) t.dpHomeFeedTabResultDTOList = t.dpHomeFeedTabResultDTOList.slice(0, 2);
+        t.dpHomeBannerResultDTOList = [];
+        return t;
+      });
+      ch = true;
+    }
+    return ch;
+  }
+
+  function tabHomeInfo(obj) {
+    return obj.result ? del(obj.result, ["iconInfo", "roofTop"]) : false;
+  }
+
+  function floorDataForColor(obj) {
+    if (!obj.CHANNEL_FLOOR_RES || !obj.CHANNEL_FLOOR_RES.itemDataMap) return false;
+    obj.CHANNEL_FLOOR_RES.itemDataMap = {};
+    return true;
+  }
+
+  // ───────────────────────── 本地设置页 ─────────────────────────
+  // 京东「设置 → 去广告设置」打开 https://pro.m.jd.com/jdpure/settings：请求阶段直接返回页面，不连京东服务器；
+  // 保存 POST /jdpure/save 写进 Surge 本地存储 JDPure_settings，/jdpure/reset 删掉它，回到模块参数
+  function settingsPage() {
+    const ITEMS = [{
+        k: "top_keep_tejia",
+        n: "首页顶栏保留「特价」",
+        d: "关掉就没有特价页"
+      },
+      {
+        k: "top_keep_new",
+        n: "首页顶栏保留「新品」"
+      },
+      {
+        k: "keep_wallet",
+        n: "「我的」页保留钱包",
+        d: "白条、金条、银行卡、钱包那一栏，京东和京东外卖都算"
+      }
+    ];
+    const method = String(($request && $request.method) || "GET").toUpperCase();
+    const reply = (status, type, b) => echo(status, {
+      "Content-Type": type,
+      "Cache-Control": "no-store"
+    }, b);
+    if (/\/jdpure\/save/.test(url) && method === "POST") {
+      let inc;
+      try {
+        inc = JSON.parse(($request && $request.body) || "{}");
+      } catch (_) {
+        return reply(400, "application/json", '{"ok":false}');
+      }
+      const clean = {};
+      for (const it of ITEMS)
+        if (it.k in inc) clean[it.k] = Number(inc[it.k]) ? 1 : 0;
+      writeStore(JSON.stringify(clean), SETTINGS_KEY);
+      return reply(200, "application/json", '{"ok":true}');
+    }
+    if (/\/jdpure\/reset/.test(url)) {
+      writeStore("", SETTINGS_KEY);
+      return reply(200, "application/json", '{"ok":true}');
+    }
+    const data = JSON.stringify({
+      items: ITEMS,
+      cur: args,
+      saved: !!saved,
+      qx: IS_QX
+    }).replace(/</g, "\\u003c");
+    const html = '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover"><title>去广告设置</title><style>' +
+      ':root{--bg:#f2f2f7;--card:#fff;--fg:#1c1c1e;--sub:#8e8e93;--line:#e5e5ea;--acc:#ff3b30}' +
+      '@media(prefers-color-scheme:dark){:root{--bg:#000;--card:#1c1c1e;--fg:#f2f2f7;--line:#38383a}}' +
+      '*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}body{margin:0;background:var(--bg);color:var(--fg);font:16px -apple-system,"PingFang SC",sans-serif;padding:12px 16px calc(96px + env(safe-area-inset-bottom))}' +
+      '.card{background:var(--card);border-radius:12px;overflow:hidden;margin-top:8px}.row{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:12px 16px;border-top:1px solid var(--line)}.row:first-child{border-top:0}' +
+      '.d{font-size:12px;color:var(--sub);margin-top:3px}.sw{position:relative;width:51px;height:31px;flex:none}.sw input{display:none}' +
+      '.sw i{position:absolute;inset:0;border-radius:31px;background:var(--line)}.sw i:after{content:"";position:absolute;left:2px;top:2px;width:27px;height:27px;border-radius:50%;background:#fff;box-shadow:0 2px 4px rgba(0,0,0,.2);transition:transform .15s}' +
+      '.sw input:checked+i{background:#34c759}.sw input:checked+i:after{transform:translateX(20px)}' +
+      '.bar{position:fixed;left:0;right:0;bottom:0;display:flex;gap:10px;padding:10px 16px calc(10px + env(safe-area-inset-bottom));background:var(--bg)}' +
+      '.bar button{flex:1;height:46px;border:0;border-radius:12px;font-size:16px;font-weight:600;white-space:nowrap}.save{background:var(--acc);color:#fff}.reset{background:var(--card);color:var(--fg)}' +
+      '.note{font-size:12px;color:var(--sub);margin:8px 4px}#toast{position:fixed;left:50%;top:40%;transform:translateX(-50%);background:rgba(0,0,0,.8);color:#fff;padding:10px 18px;border-radius:10px;font-size:14px;display:none}' +
+      '</style></head><body><div class="note" id="src"></div><div class="card" id="app"></div>' +
+      '<div class="note">其余去广告功能一直开着。保存后把京东划掉重新打开生效；这里的设置优先于 Surge 里的模块参数，点「恢复默认」回到模块参数（Quantumult X 没有模块参数，回到默认）。</div>' +
+      '<div class="bar"><button class="reset" id="reset">恢复默认</button><button class="save" id="save">保存</button></div><div id="toast"></div>' +
+      '<script>var D=' + data + ';var V={};D.items.forEach(function(it){V[it.k]=D.cur[it.k]?1:0});' +
+      'var src=document.getElementById("src");src.textContent=D.saved?"当前用的是这里保存过的设置":(D.qx?"当前用的是默认设置":"当前用的是 Surge 模块参数");' +
+      'var app=document.getElementById("app");D.items.forEach(function(it){var r=document.createElement("div");r.className="row";' +
+      'var t=document.createElement("div");t.textContent=it.n;if(it.d){var s=document.createElement("div");s.className="d";s.textContent=it.d;t.appendChild(s)}r.appendChild(t);' +
+      'var l=document.createElement("label");l.className="sw";var cb=document.createElement("input");cb.type="checkbox";cb.checked=!!V[it.k];cb.onchange=function(){V[it.k]=cb.checked?1:0};' +
+      'l.appendChild(cb);l.appendChild(document.createElement("i"));r.appendChild(l);app.appendChild(r)});' +
+      'function toast(m){var t=document.getElementById("toast");t.textContent=m;t.style.display="block";setTimeout(function(){t.style.display="none"},1600)}' +
+      'document.getElementById("save").onclick=function(){fetch("/jdpure/save",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(V)}).then(function(r){return r.json()}).then(function(j){toast(j.ok?"已保存，重开京东生效":"保存失败");if(j.ok)src.textContent="当前用的是这里保存过的设置"}).catch(function(){toast("保存失败：代理软件没接住请求")})};' +
+      'var armed=0;document.getElementById("reset").onclick=function(){var b=this;if(!armed){armed=1;b.textContent="再点一次确认";setTimeout(function(){armed=0;b.textContent="恢复默认"},2500);return}fetch("/jdpure/reset",{method:"POST"}).then(function(){toast("已恢复默认");setTimeout(function(){location.reload()},900)})};' +
+      '</script></body></html>';
+    return reply(200, "text/html; charset=utf-8", html);
+  }
+}
+try {
+  jdpure();
+} catch (_) {
+  $done({});
+}
```
</details>
- Scripts/mirrors/Hey-sayiwanna/PDDPure.qx.conf · 新增成功 · +26 / -0

<details>
<summary>展开差异（+26 / -0）</summary>

```diff
@@ -0,0 +1,26 @@
+#!name=拼多多去广告与界面极致精简（Quantumult X 版）
+#!desc=Surge 模块 PDDPure v6 的 Quantumult X 版本，去广告内容与 Surge 版一样，只需添加这一个重写。参数用默认值；想改可在 QX 本地存储 PDDPure_args 里写（例如 隐藏商品页问一问=1）。
+#!author=Hey-sayiwanna
+#!homepage=https://github.com/Hey-sayiwanna/Surge-Modules
+#!date=2026-12-07
+
+hostname = api.pinduoduo.com, api.yangkeduo.com, mobile.yangkeduo.com, m.pinduoduo.net, th.pinduoduo.com, th-a.pinduoduo.com, th-b.pinduoduo.com, ta.pinduoduo.com, ta-a.pinduoduo.com, abtk.pinduoduo.com, apm.pinduoduo.com, apm-a.pinduoduo.com, xg.pinduoduo.com, titan.pinduoduo.com, titan-a.pinduoduo.com, titan-b.pinduoduo.com, titan-c.pinduoduo.com, titan-im.pinduoduo.com, titan-mt.pinduoduo.com, titan-v2.pinduoduo.com, longlink.pinduoduo.com, quic.pinduoduo.com, api-ipv6.pinduoduo.com, titan.yangkeduo.com, titan-im.yangkeduo.com, titan-mt.yangkeduo.com, api-ipv6.yangkeduo.com, cdl-1.pddpic.com, cdl-p2.pddpic.com, cd-1.pddpic.com
+
+# 一、拼多多私有 DNS（HTTPDNS）与 titan-gslb 加密通道：明文 HTTP，不用解密就能拦，拦掉后 App 改走系统 DNS 和标准 HTTPS 接口
+^http:\/\/(?:[0-9]+\.){3}[0-9]+(?::[0-9]+)?\/d[0-9]+(?:\?|$) url reject
+^http:\/\/(?:114\.110\.9[67]\.[0-9]+|101\.35\.204\.35|101\.35\.212\.35|81\.69\.130\.131|81\.69\.130\.121)(?::[0-9]+)?\/ url reject
+^http:\/\/(?:(?:[0-9]+\.){3}[0-9]+|xg\.pinduoduo\.com)(?::[0-9]+)?\/ngrtt\/ url reject
+
+# 二、私有长连接、埋点上报、性能日志与营销预推流
+^https?:\/\/(?:(?:th|th-a|th-b|ta|ta-a|abtk|apm|apm-a|xg|titan|titan-a|titan-b|titan-c|titan-im|titan-mt|titan-v2|longlink|quic|api-ipv6)\.pinduoduo\.com|(?:titan|titan-im|titan-mt|api-ipv6)\.yangkeduo\.com|(?:cdl-1|cdl-p2|cd-1)\.pddpic\.com)(?::[0-9]+)?\/ url reject
+
+# 三、开屏、弹窗、聊天页与个人中心推荐流等：本地回空（内容与 Surge 版 Map Local 一致；需要特定内容的三个由脚本给出）
+^https?:\/\/api\.(?:pinduoduo|yangkeduo)\.com\/api\/cappuccino\/splash(?:\?|$) url reject-dict
+^https?:\/\/api\.(?:pinduoduo|yangkeduo)\.com\/api\/growth\/nagato\/app\/index\/gather(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDDPure.v3.js
+^https?:\/\/api\.(?:pinduoduo|yangkeduo)\.com\/api\/light\/live_tab\/query\/live_red_dot(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDDPure.v3.js
+^https?:\/\/api\.(?:pinduoduo|yangkeduo)\.com\/api\/(?:aquarius|flow)\/hungary\/(?:window\/)?global\/ url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDDPure.v3.js
+^https?:\/\/m\.pinduoduo\.net\/(?:vlayer_tab_popup\.html|mhu_lucky_prefetch\.json) url reject-dict
+^https?:\/\/api\.(?:pinduoduo|yangkeduo)\.com\/(?:search_hotquery|api\/(?:zaire_biz\/chat\/resource\/get_list_data|caterham\/v\d+\/query\/(?:new_chat_group|personal|my_order_group|order_express_group|order_detail_group|likes)(?:_elder)?|aristotle\/(?:unrated_order_for_unreceived_tab|query_order_list_tabs_element)|engels\/(?:reviews\/require\/append|wait\/receive\/review)|brand-olay\/goods_detail\/bybt_guide|buffon\/nasus\/recommend|alexa\/goods\/back_up|phantom\/gbdbpdv\/extra|manufacturer\/cross\/shortcut\/list|tyrion\/arec_list|dunkirk\/liveactivity\/push\/create\/url\/report))(?:\?|$) url reject-dict
+
+# 四、首页、底栏、个人中心、商品页、订单与搜索净化（和 Surge 版同一个脚本）
+^https?:\/\/(?:api\.(?:pinduoduo|yangkeduo)\.com\/(?:api\/(?:alexa\/(?:homepage\/hub(?:\/[a-z0-9_]+)?|cells\/hub\/v\d+)|philo\/personal\/hub(?:\/[a-z0-9_]+)?|oak\/integration\/render|aristotle\/order_list_v\d+)|order\/|search(?:\?|$))|mobile\.yangkeduo\.com\/proxy\/api\/api\/express\/post\/waybill\/red_packet\/goods_list)(?:\?|$) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDDPure.v3.js
```
</details>
- Scripts/mirrors/Hey-sayiwanna/PDDPure.sgmodule · 新增成功 · +90 / -0

<details>
<summary>展开差异（+90 / -0）</summary>

```diff
@@ -0,0 +1,90 @@
+#!name=拼多多去广告与界面极致精简
+#!desc=v6：去掉个人中心底部「优惠券即将过期」红包横幅；新增参数「隐藏商品页问一问」（默认保留）；商品页没有要删的内容时直接放行，大响应更快（脚本 PDDPure.v3.js，同时兼容 Quantumult X）。v5：拦截 Titan 私有协议直连（裸 TCP 连拼多多网关 IP 的 80/443 端口，不是 HTTP/HTTPS），聊天页、个人中心的推荐商品流和横幅回到 HTTPS 接口由模块处理；只拦拼多多域名和拼多多网关 IP 上 80/443 端口的非 HTTP/HTTPS 连接，不影响其他 App。v4：修正 v3 一条拦截规则的写法（正则里的逗号让 Surge 报「未知策略」并丢掉了这条规则），补拦更多私有长连接 / IPv6 接口域名与 pinduoduo.net 的 QUIC。v3：拦截新版拼多多走裸 IP 的加密通道（http://IP/d5，titan-gslb），聊天页、个人中心底部推荐流与首页数据重新走标准 HTTPS，模块规则才能生效；同时接管标准版与长辈版首页（/homepage/hub 与 /homepage/hub/elder）：彻底去除首页顶部「多多买菜（明天达）」「百亿补贴」、双12大促领券横幅、限时秒杀金刚区与搜索框预填广告词；修复首页商品瀑布流误删普通竞价商品导致下拉刷新卡死的问题，恢复全量正常刷新与丝滑翻页；底栏仅留「首页·聊天·个人中心」，聊天页与个人中心底部商品推荐流及娱乐图标排彻底清空。
+#!author=Hey-sayiwanna
+#!category=Surge去广告
+#!date=2026-12-07
+#!version=6
+#!arguments=保留底栏聊天:1,保留底栏分类:0,精简首页顶栏:2,隐藏首页金刚区:1,隐藏大促横幅与补贴栏:1,保留百亿补贴入口:0,精简个人中心:1,去除信息流广告:1,隐藏商品页问一问:0,脚本引擎:jsc
+#!arguments-desc=1. 保留底栏聊天：1=底栏保留「首页·聊天·个人中心」3栏（默认），0=连「聊天」一并隐藏仅留「首页·个人中心」2栏（「多多视频」「点我领券」「多多买菜」一律去除）\n2. 保留底栏分类：0=不显示底栏「分类」（默认），1=恢复底栏「分类」入口\n3. 精简首页顶栏：2=保留「推荐·食品·水果·女装」等清爽文字分类并去除花哨促销图标（默认），1=去除全部子分类仅留「推荐」，0=保持原样\n4. 隐藏首页金刚区：1=隐藏首页「限时秒杀·多多买菜·9块9特卖·潮流好价·其他」一整排营销图标（默认），0=保留\n5. 隐藏大促横幅与补贴栏：1=去除首页「多多买菜」横卡、双12大促送券横幅、新人专区与搜索框预填广告词（默认），0=保留\n6. 保留百亿补贴入口：0=连同首页「百亿补贴」横卡一并隐藏让首屏直接出商品流（默认），1=保留首页「百亿补贴」卡片\n7. 精简个人中心：1=去除个人中心「省钱月卡」横幅、底部「优惠券即将过期」红包、多多果园/牧场/视频/消消乐/看短剧等娱乐栏、火车票营销条与底部推荐瀑布流（默认），0=仅去弹窗\n8. 去除信息流广告：1=仅剔除显式带广告角标与非商品活动横幅卡片、100%保留正常商品下拉刷新与翻页（默认），0=原样放行\n9. 隐藏商品页问一问：0=保留商品页右下角「问一问」AI 助手按钮（默认），1=去除\n10. 脚本引擎：jsc=极速低内存（默认推荐），webview=兼容备用
+
+[Rule]
+# 阻断 QUIC 与 Titan 私有长连接 / WebSocket 隧道（含裸 IP /ngrtt/ 升级），强制个人中心与订单接口回退标准 HTTPS
+AND,((DOMAIN-SUFFIX,pinduoduo.com,extended-matching),(PROTOCOL,QUIC)),REJECT
+AND,((DOMAIN-SUFFIX,yangkeduo.com,extended-matching),(PROTOCOL,QUIC)),REJECT
+AND,((DOMAIN-SUFFIX,pinduoduo.net,extended-matching),(PROTOCOL,QUIC)),REJECT
+DOMAIN,titan.pinduoduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,titan-mt.pinduoduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,titan.yangkeduo.com,REJECT-NO-DROP,extended-matching
+# v4：补齐其他私有长连接 / 私有 QUIC / IPv6 接口域名（拦掉后回落到 api.pinduoduo.com 的标准 HTTPS）
+DOMAIN,titan-a.pinduoduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,titan-b.pinduoduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,titan-c.pinduoduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,titan-im.pinduoduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,titan-v2.pinduoduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,titan-im.yangkeduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,titan-mt.yangkeduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,longlink.pinduoduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,quic.pinduoduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,api-ipv6.pinduoduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,api-ipv6.yangkeduo.com,REJECT-NO-DROP,extended-matching
+DOMAIN,xg.pinduoduo.com,REJECT-NO-DROP,extended-matching
+URL-REGEX,^http:\/\/(?:[0-9]+\.){3}[0-9]+\/ngrtt\/,REJECT-NO-DROP
+
+# 拼多多私有 HTTPDNS 秒拒（补齐 114.110.96.0/23 与 101.35.212.35 在 pre-matching 层 0ms 拦截，消除后台百次连接重试）
+IP-CIDR,114.110.96.0/23,REJECT-NO-DROP,no-resolve,pre-matching
+IP-CIDR,101.35.204.35/32,REJECT-NO-DROP,no-resolve,pre-matching
+IP-CIDR,101.35.212.35/32,REJECT-NO-DROP,no-resolve,pre-matching
+AND,((URL-REGEX,^http:\/\/(?:[0-9]+\.){3}[0-9]+(?:\/v?\d+)?\/d\d?\?,extended-matching),(USER-AGENT,*pinduoduo*)),REJECT-NO-DROP
+AND,((URL-REGEX,^http:\/\/\[[0-9a-fA-F:]+\](?:\/v?\d+)?\/d\d?\?,extended-matching),(USER-AGENT,*pinduoduo*)),REJECT-NO-DROP
+# v3：新版走裸 IP 的加密通道（POST http://IP/d5，服务器 titan-gslb，UA 不带 pinduoduo、URL 不带问号），不拦的话聊天页 / 个人中心推荐流和首页数据都绕过 MITM
+URL-REGEX,^http:\/\/(?:[0-9]+\.){3}[0-9]+(?::[0-9]+)?\/d[0-9]+(?:\?|$),REJECT-NO-DROP
+URL-REGEX,^http:\/\/\[[0-9a-fA-F:]+\](?::[0-9]+)?\/d[0-9]+(?:\?|$),REJECT-NO-DROP
+IP-CIDR,81.69.130.131/32,REJECT-NO-DROP,no-resolve,pre-matching
+IP-CIDR,81.69.130.121/32,REJECT-NO-DROP,no-resolve,pre-matching
+# v5：Titan 私有协议（裸 TCP，头部 000a0065，不是 HTTP/HTTPS）直连拼多多网关 IP 的 80/443 端口，聊天页 / 个人中心的推荐流和横幅都从这里下发、绕过 MITM
+# 只拦「拼多多域名或拼多多网关网段 + 80/443 端口 + 非 HTTP/HTTPS」的连接，正常的 HTTPS 接口照常走；拦掉后 App 回落到 api.pinduoduo.com 的 HTTPS
+AND,((DOMAIN-SUFFIX,pinduoduo.com,extended-matching),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((DOMAIN-SUFFIX,yangkeduo.com,extended-matching),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((DOMAIN-SUFFIX,pinduoduo.net,extended-matching),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((IP-CIDR,36.152.46.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((IP-CIDR,117.185.242.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((IP-CIDR,117.185.244.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((IP-CIDR,183.194.214.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+
+# 埋点、APM 性能日志与营销预推流秒断
+DOMAIN,th.pinduoduo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,th-a.pinduoduo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,th-b.pinduoduo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,ta.pinduoduo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,ta-a.pinduoduo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,abtk.pinduoduo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,apm.pinduoduo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,apm-a.pinduoduo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,cdl-1.pddpic.com,REJECT-NO-DROP,pre-matching
+DOMAIN,cdl-p2.pddpic.com,REJECT-NO-DROP,pre-matching
+DOMAIN,cd-1.pddpic.com,REJECT-NO-DROP,pre-matching
+
+# 核心接口与静态资源直连快速通道（跳过末尾 GEOIP CN 同步 DNS 解析锁）
+DOMAIN-SUFFIX,pinduoduo.com,DIRECT
+DOMAIN-SUFFIX,pinduoduo.net,DIRECT
+DOMAIN-SUFFIX,yangkeduo.com,DIRECT
+DOMAIN-SUFFIX,pddpic.com,DIRECT
+DOMAIN-SUFFIX,pddugc.com,DIRECT
+
+[Map Local]
+# 开屏广告、全屏弹窗层、首页底部悬浮领券条与多多视频红点轮询 0ms 秒空
+^https?:\/\/api\.(?:pinduoduo|yangkeduo)\.com\/api\/cappuccino\/splash(?:\?|$) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/api\.(?:pinduoduo|yangkeduo)\.com\/api\/growth\/nagato\/app\/index\/gather(?:\?|$) data-type=text data="{\"newer_index_banner\":{\"valid_data\":false},\"push_banner\":{\"valid_data\":false}}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/api\.(?:pinduoduo|yangkeduo)\.com\/api\/light\/live_tab\/query\/live_red_dot(?:\?|$) data-type=text data="{\"success\":true,\"error_code\":1000000,\"result\":{\"red_dot_result_list\":[]}}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/api\.(?:pinduoduo|yangkeduo)\.com\/api\/(?:aquarius|flow)\/hungary\/(?:window\/)?global\/ data-type=text data="{\"result\":{\"list\":[]},\"list\":[]}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/m\.pinduoduo\.net\/(?:vlayer_tab_popup\.html|mhu_lucky_prefetch\.json) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
+
+# 搜索热词推广、聊天页商品推荐、个人中心/订单/收藏底部商品推荐瀑布流与评价催促弹窗 0ms 秒空
+^https?:\/\/api\.(?:pinduoduo|yangkeduo)\.com\/(?:search_hotquery|api\/(?:zaire_biz\/chat\/resource\/get_list_data|caterham\/v\d+\/query\/(?:new_chat_group|personal|my_order_group|order_express_group|order_detail_group|likes)(?:_elder)?|aristotle\/(?:unrated_order_for_unreceived_tab|query_order_list_tabs_element)|engels\/(?:reviews\/require\/append|wait\/receive\/review)|brand-olay\/goods_detail\/bybt_guide|buffon\/nasus\/recommend|alexa\/goods\/back_up|phantom\/gbdbpdv\/extra|manufacturer\/cross\/shortcut\/list|tyrion\/arec_list|dunkirk\/liveactivity\/push\/create\/url\/report))(?:\?|$) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
+
+[Script]
+# 接管拼多多标准版与长辈版首页（/homepage/hub、/elder、/refresh）、底栏/顶栏、个人中心、商品流与订单页净化
+PDDPure-Core = type=http-response,pattern=^https?:\/\/(?:api\.(?:pinduoduo|yangkeduo)\.com\/(?:api\/(?:alexa\/(?:homepage\/hub(?:\/[a-z0-9_]+)?|cells\/hub\/v\d+)|philo\/personal\/hub(?:\/[a-z0-9_]+)?|oak\/integration\/render|aristotle\/order_list_v\d+)|order\/|search(?:\?|$))|mobile\.yangkeduo\.com\/proxy\/api\/api\/express\/post\/waybill\/red_packet\/goods_list)(?:\?|$),requires-body=1,max-size=2097152,timeout=8,engine={{{脚本引擎}}},argument="保留底栏聊天={{{保留底栏聊天}}}&保留底栏分类={{{保留底栏分类}}}&精简首页顶栏={{{精简首页顶栏}}}&隐藏首页金刚区={{{隐藏首页金刚区}}}&隐藏大促横幅与补贴栏={{{隐藏大促横幅与补贴栏}}}&保留百亿补贴入口={{{保留百亿补贴入口}}}&精简个人中心={{{精简个人中心}}}&去除信息流广告={{{去除信息流广告}}}&隐藏商品页问一问={{{隐藏商品页问一问}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDDPure.v3.js,script-update-interval=86400
+
+[MITM]
+hostname = %APPEND% api.pinduoduo.com, api.yangkeduo.com, mobile.yangkeduo.com, m.pinduoduo.net
```
</details>
- Scripts/mirrors/Hey-sayiwanna/PDDPure.v2.js · 新增成功 · +397 / -0

<details>
<summary>展开差异（+397 / -0）</summary>

```diff
@@ -0,0 +1,397 @@
+// PDDPure.v2.js — 拼多多去广告与底栏/首页(含长辈版)/个人中心极致精简脚本 (Hey-sayiwanna)
+(() => {
+  if (typeof $response === "undefined" || !$response || typeof $response.body !== "string" || $response.body.length < 2) {
+    return $done({});
+  }
+  const rawBody = $response.body;
+  const url = ($request && $request.url) || "";
+
+  // 1. 参数解析
+  const args = {
+    keep_chat: 1,
+    keep_cat_tab: 0,
+    clean_top_opts: 2,
+    hide_icon_set: 1,
+    hide_banners: 1,
+    keep_subsidy: 0,
+    clean_personal: 1,
+    clean_feed_ad: 1
+  };
+  const ARG_MAP = {
+    "保留底栏聊天": "keep_chat",
+    keep_chat: "keep_chat",
+    "保留底栏分类": "keep_cat_tab",
+    keep_cat_tab: "keep_cat_tab",
+    "精简首页顶栏": "clean_top_opts",
+    clean_top_opts: "clean_top_opts",
+    "隐藏首页金刚区": "hide_icon_set",
+    hide_icon_set: "hide_icon_set",
+    "隐藏大促横幅与补贴栏": "hide_banners",
+    hide_banners: "hide_banners",
+    "保留百亿补贴入口": "keep_subsidy",
+    keep_subsidy: "keep_subsidy",
+    "精简个人中心": "clean_personal",
+    clean_personal: "clean_personal",
+    "去除信息流广告": "clean_feed_ad",
+    clean_feed_ad: "clean_feed_ad"
+  };
+  if (typeof $argument === "string" && $argument.length > 0) {
+    for (const pair of $argument.split("&")) {
+      const eq = pair.indexOf("=");
+      if (eq <= 0) continue;
+      let k = pair.slice(0, eq).trim();
+      let v = pair.slice(eq + 1).trim();
+      try {
+        k = decodeURIComponent(k);
+      } catch (_) {}
+      try {
+        v = decodeURIComponent(v);
+      } catch (_) {}
+      const mapped = ARG_MAP[k];
+      if (mapped && v !== "" && !v.startsWith("{{{")) {
+        const n = Number(v);
+        args[mapped] = Number.isNaN(n) ? v : n;
+      }
+    }
+  }
+
+  // 2. 词法级 64 位长整数无损 JSON 解析与序列化（先跳过双引号字符串字面量，防止误改内嵌字符串中的长数字导致 JSON.parse 失败）
+  const JSON_TOKEN_BIGINT_RE = /"(?:\\.|[^"\\])*"|(-?\d{16,})(?!\s*[.eE\d])/g;
+  const BIGINT_UNQUOTE_RE = /"__PDD_BI_(-?\d{16,})__"/g;
+
+  function parseSafe(str) {
+    const safeStr = str.replace(JSON_TOKEN_BIGINT_RE, (match, num) => (num ? `"__PDD_BI_${num}__"` : match));
+    return JSON.parse(safeStr);
+  }
+
+  function stringifySafe(obj) {
+    return JSON.stringify(obj).replace(BIGINT_UNQUOTE_RE, "$1");
+  }
+
+  function cleanLinkPage(link) {
+    return String(link || "").split("?")[0].split("#")[0].replace(/^\/+/, "");
+  }
+
+  try {
+    // 快递包裹红包推广秒空
+    if (url.includes("/waybill/red_packet/goods_list")) {
+      return $done({
+        body: rawBody.replace(/"list"\s*:\s*\[[\s\S]*\]/, '"list":[]')
+      });
+    }
+
+    // 首页与分类瀑布流 (/api/alexa/cells/hub/v3) 极速直通预检：
+    // 拼多多首页 80%~90% 正常商品均带有内部归因字段 item.data.ad（无广告角标 need_ad_logo=false），
+    // 若误删会导致每次下拉刷新只剩 1~2 个历史常购商品、offset 错位卡死在「正在加载中」。
+    // 这里仅在存在显式广告角标 (need_ad_logo:true) 或非商品横幅卡片时才介入过滤，其余正常商品流 0ms 原样直通！
+    if (url.includes("/api/alexa/cells/hub/")) {
+      if (!args.clean_feed_ad) return $done({});
+      if (!rawBody.includes('"need_ad_logo":true') && !rawBody.includes('"card_type"')) {
+        const quickObj = parseSafe(rawBody);
+        const gl = quickObj && quickObj.data && quickObj.data.goods_list;
+        if (!Array.isArray(gl)) return $done({});
+        const hasNonGoodsBanner = gl.some(
+          (it) => !it || (it.type !== undefined && it.type !== 0 && !(it.data && it.data.goods_id))
+        );
+        if (!hasNonGoodsBanner) return $done({});
+        quickObj.data.goods_list = gl.filter(
+          (it) => it && (it.type === undefined || it.type === 0 || Boolean(it.data && it.data.goods_id))
+        );
+        return $done({
+          body: stringifySafe(quickObj)
+        });
+      }
+    }
+
+    const obj = parseSafe(rawBody);
+    if (!obj || typeof obj !== "object") return $done({});
+    let modified = false;
+
+    // 3. 首页核心布局与底栏/顶栏配置（同时覆盖标准版 /homepage/hub、长辈版 /homepage/hub/elder 与局部刷新 /homepage/hub/refresh）
+    if (url.includes("/api/alexa/homepage/hub")) {
+      const res = obj.result || obj;
+      if (res && typeof res === "object") {
+        // (a) 底栏精简：剔除「多多视频」「12.12点我领券」「多多买菜」等冗余项，清除大促底栏换皮与动图角标
+        const allowedLinks = new Set(["index.html", "personal.html"]);
+        if (args.keep_chat) allowedLinks.add("chat_list.html");
+        if (args.keep_cat_tab) allowedLinks.add("classification.html");
+
+        for (const tabKey of ["bottom_tabs", "buffer_bottom_tabs"]) {
+          if (Array.isArray(res[tabKey])) {
+            const nextTabs = res[tabKey]
+              .filter((t) => t && allowedLinks.has(cleanLinkPage(t.link)))
+              .map((t) => {
+                const copy = Object.assign({}, t);
+                copy.gif_image = "";
+                copy.gif_image_selected = "";
+                delete copy.badge;
+                delete copy.red_spot;
+                delete copy.corner_flag;
+                return copy;
+              });
+            if (nextTabs.length >= 2) {
+              res[tabKey] = nextTabs;
+              modified = true;
+            }
+          }
+        }
+
+        // 清除底栏与顶栏大促皮肤
+        for (const skinKey of ["bottom_skin", "selected_bottom_skin", "top_skin", "icon_set_skin", "home_screen_skin"]) {
+          if (skinKey in res) {
+            delete res[skinKey];
+            modified = true;
+          }
+        }
+        res.is_default_skin = true;
+
+        // (b) 首页顶部分类标签净化（默认 clean_top_opts=2：保留清爽纯文字分类、剥离花哨大促图片图标；设为 1 则仅留「推荐」）
+        if (Array.isArray(res.all_top_opts)) {
+          if (args.clean_top_opts === 1) {
+            const onlyRec = res.all_top_opts.filter(
+              (o) => o && (o.tab_id === 1 || o.id === 0 || o.opt_name === "推荐" || cleanLinkPage(o.url) === "index.html")
+            );
+            if (onlyRec.length > 0) {
+              for (const item of onlyRec) {
+                delete item.image;
+                delete item.selected_image;
+                delete item.width;
+                delete item.height;
+              }
+              res.all_top_opts = onlyRec;
+              res.preload_top_tab_id_list = [];
+              res.top_opt_preload_num = 0;
+              modified = true;
+            }
+          } else if (args.clean_top_opts === 2) {
+            for (const item of res.all_top_opts) {
+              if (item && typeof item === "object") {
+                if ("image" in item || "selected_image" in item) {
+                  delete item.image;
+                  delete item.selected_image;
+                  delete item.width;
+                  delete item.height;
+                  modified = true;
+                }
+              }
+            }
+          }
+        }
+
+        // (c) 首页中部十宫格金刚区去除
+        if (args.hide_icon_set) {
+          if ("icon_set" in res) {
+            delete res.icon_set;
+            modified = true;
+          }
+          if ("icon_fold_zone" in res) {
+            delete res.icon_fold_zone;
+            modified = true;
+          }
+        }
+
+        // (d) 彻底去除首页顶部「多多买菜（明天达）」「百亿补贴（大牌正品）」双横卡、双12大促横幅、新人专区与搜索框预填广告词
+        if (args.hide_banners) {
+          res.carousel_banner_visible = false;
+          if (res.template_ext && typeof res.template_ext === "object" && res.template_ext.is_show_mc) {
+            res.template_ext.is_show_mc = false;
+            modified = true;
+          }
+          for (const directKey of [
+              "recommend_fresh_info",
+              "recommend_fresh_info_lite",
+              "irregular_banner",
+              "irregular_banner_dy",
+              "new_user_zone",
+              "new_user_zone_dy",
+              "new_user_zone_v2",
+              "ad_module",
+              "timeline"
+            ]) {
+            if (directKey in res) {
+              delete res[directKey];
+              modified = true;
+            }
+          }
+          if (!args.keep_subsidy) {
+            for (const subKey of ["billion_subsidy_entrance", "billion_subsidy_entrance_dy", "billion_subsidy_entrance_lite"]) {
+              if (subKey in res) {
+                delete res[subKey];
+                modified = true;
+              }
+            }
+          }
+          if (res.dy_module && typeof res.dy_module === "object") {
+            for (const dk of Object.keys(res.dy_module)) {
+              if (args.keep_subsidy && dk.includes("billion_subsidy")) continue;
+              delete res.dy_module[dk];
+              modified = true;
+            }
+          }
+          if (Array.isArray(res.module_order)) {
+            const dropModules = new Set([
+              "irregular_banner_dy",
+              "irregular_banner",
+              "new_user_zone",
+              "new_user_zone_dy",
+              "new_user_zone_v2",
+              "ad_module",
+              "jiyun_entrance",
+              "community_goods",
+              "timeline",
+              "recommend_fresh_info",
+              "recommend_fresh_info_lite",
+              "fresh_info",
+              "maicai_entrance"
+            ]);
+            if (args.hide_icon_set) dropModules.add("icon_set");
+            if (!args.keep_subsidy) {
+              dropModules.add("billion_subsidy_entrance");
+              dropModules.add("billion_subsidy_entrance_dy");
+              dropModules.add("billion_subsidy_entrance_lite");
+            }
+            const beforeLen = res.module_order.length;
+            res.module_order = res.module_order.filter((m) => {
+              if (!m || !m.module_name) return false;
+              const mn = String(m.module_name);
+              if (dropModules.has(mn)) return false;
+              if (mn.includes("fresh_info") || mn.includes("maicai")) return false;
+              if (!args.keep_subsidy && mn.includes("billion_subsidy")) return false;
+              return true;
+            });
+            if (res.module_order.length !== beforeLen) modified = true;
+          }
+          if (res.search_bar_hot_query && typeof res.search_bar_hot_query === "object") {
+            res.search_bar_hot_query.hotqs = [];
+            res.search_bar_hot_query.items = [];
+            delete res.search_bar_hot_query.shade;
+            res.search_bar_hot_query.title = "搜索商品";
+            modified = true;
+          }
+        }
+      }
+    }
+
+    // 4. 首页信息流瀑布流精准去显式广告卡（保留所有正常商品，确保下拉刷新与翻页 100% 顺畅）
+    else if (url.includes("/api/alexa/cells/hub/")) {
+      if (args.clean_feed_ad && obj.data && Array.isArray(obj.data.goods_list)) {
+        const before = obj.data.goods_list.length;
+        obj.data.goods_list = obj.data.goods_list.filter((item) => {
+          if (!item) return false;
+          const d = item.data || {};
+          if (item.need_ad_logo === true || d.need_ad_logo === true) return false;
+          if (item.type !== undefined && item.type !== 0 && !d.goods_id) return false;
+          if (item.card_type && item.card_type !== "goods" && /ad|banner|subject|marketing/i.test(String(item.card_type))) return false;
+          return true;
+        });
+        if (obj.data.goods_list.length !== before) modified = true;
+      } else {
+        return $done({});
+      }
+    }
+
+    // 5. 个人中心精简 (/api/philo/personal/hub 及 /elder)
+    else if (url.includes("/api/philo/personal/hub")) {
+      if (args.clean_personal) {
+        for (const k of [
+            "monthly_card_entrance", "personal_center_style_v2_vo",
+            "activity_section", "floating_window", "marketing_banner_vo",
+            "irregular_banner", "new_user_zone", "recommend_header"
+          ]) {
+          if (k in obj) {
+            delete obj[k];
+            modified = true;
+          }
+          if (obj.result && k in obj.result) {
+            delete obj.result[k];
+            modified = true;
+          }
+        }
+        const target = obj.result || obj;
+        if (target.icon_set && typeof target.icon_set === "object") {
+          if ("icons" in target.icon_set) {
+            delete target.icon_set.icons;
+            modified = true;
+          }
+          if ("service_section" in target.icon_set) {
+            delete target.icon_set.service_section;
+            modified = true;
+          }
+          if (Array.isArray(target.icon_set.top_personal_icons)) {
+            const junkNames = /(果园|牧场|视频|消消乐|短剧|火车票|买菜|抽奖|领现金|省钱月卡|大转盘|免单)/;
+            target.icon_set.top_personal_icons = target.icon_set.top_personal_icons
+              .filter((ic) => ic && !junkNames.test(String(ic.title || ic.name || "")))
+              .map((ic) => {
+                const copy = Object.assign({}, ic);
+                delete copy.red_spot;
+                delete copy.corner_flag;
+                delete copy.sub_title;
+                delete copy.badge;
+                return copy;
+              });
+            modified = true;
+          }
+        }
+        if (target.order_section && typeof target.order_section === "object") {
+          for (const ok of ["banner", "order_banner", "promotion_banner", "marketing_tip", "foot_banner"]) {
+            if (ok in target.order_section) {
+              delete target.order_section[ok];
+              modified = true;
+            }
+          }
+        }
+      }
+    }
+
+    // 6. 商品详情页、搜索页与订单列表去冗余推荐
+    else if (url.includes("/api/oak/integration/render")) {
+      if ("bottom_section_list" in obj) {
+        delete obj.bottom_section_list;
+        modified = true;
+      }
+      if (obj.ui && typeof obj.ui === "object") {
+        if ("bottom_section" in obj.ui) {
+          delete obj.ui.bottom_section;
+          modified = true;
+        }
+        if (obj.ui.live_section && "float_info" in obj.ui.live_section) {
+          delete obj.ui.live_section.float_info;
+          modified = true;
+        }
+      }
+    } else if (url.includes("/api/aristotle/order_list_v")) {
+      if (Array.isArray(obj.orders)) {
+        for (const ord of obj.orders) {
+          if (ord && Array.isArray(ord.order_buttons)) {
+            for (const btn of ord.order_buttons) {
+              if (btn && "order_growth_tip" in btn) {
+                delete btn.order_growth_tip;
+                modified = true;
+              }
+            }
+          }
+        }
+      }
+    } else if (url.includes("/order/")) {
+      if ("marketing_banner_vo" in obj) {
+        delete obj.marketing_banner_vo;
+        modified = true;
+      }
+      if (obj.shipping && "banner_above_recommend" in obj.shipping) {
+        delete obj.shipping.banner_above_recommend;
+        modified = true;
+      }
+    } else if (url.includes("/search")) {
+      if ("expansion" in obj) {
+        delete obj.expansion;
+        modified = true;
+      }
+    }
+
+    return $done(modified ? {
+      body: stringifySafe(obj)
+    } : {});
+  } catch (_) {
+    return $done({});
+  }
+})();
```
</details>
- Scripts/mirrors/Hey-sayiwanna/PDDPure.v3.js · 新增成功 · +453 / -0

<details>
<summary>展开差异（+453 / -0）</summary>

```diff
@@ -0,0 +1,453 @@
+// PDDPure.v3.js — 拼多多去广告与底栏/首页(含长辈版)/个人中心极致精简脚本 (Hey-sayiwanna)
+// v3：去掉个人中心底部「优惠券即将过期」红包横幅（personal_banner）；商品页右下角「问一问」AI 按钮可选隐藏（默认保留）；
+//     商品页没有要删的内容时不解析、不重写（大响应更快）；同一份脚本兼容 Quantumult X（PDDPure.qx.conf），Surge 下其余行为不变
+(() => {
+  const url = (typeof $request !== "undefined" && $request && $request.url) || "";
+  const IS_QX = typeof $task !== "undefined" || (typeof $prefs !== "undefined" && typeof $persistentStore === "undefined");
+
+  // 0. 请求阶段：Quantumult X 没有 Map Local，这几个需要特定内容的本地应答由脚本直接给出（内容与 Surge 版 Map Local 一致）
+  if (typeof $response === "undefined") {
+    const LOCAL = [
+      [/\/api\/growth\/nagato\/app\/index\/gather(?:\?|$)/, '{"newer_index_banner":{"valid_data":false},"push_banner":{"valid_data":false}}'],
+      [/\/api\/light\/live_tab\/query\/live_red_dot(?:\?|$)/, '{"success":true,"error_code":1000000,"result":{"red_dot_result_list":[]}}'],
+      [/\/api\/(?:aquarius|flow)\/hungary\/(?:window\/)?global\//, '{"result":{"list":[]},"list":[]}']
+    ];
+    for (const [re, b] of LOCAL) {
+      if (re.test(url)) {
+        const headers = {
+          "Content-Type": "application/json"
+        };
+        return IS_QX ?
+          $done({
+            status: "HTTP/1.1 200 OK",
+            headers,
+            body: b
+          }) :
+          $done({
+            response: {
+              status: 200,
+              headers,
+              body: b
+            }
+          });
+      }
+    }
+    return $done({});
+  }
+  if (!$response || typeof $response.body !== "string" || $response.body.length < 2) {
+    return $done({});
+  }
+  const rawBody = $response.body;
+
+  // 1. 参数解析
+  const args = {
+    keep_chat: 1,
+    keep_cat_tab: 0,
+    clean_top_opts: 2,
+    hide_icon_set: 1,
+    hide_banners: 1,
+    keep_subsidy: 0,
+    clean_personal: 1,
+    clean_feed_ad: 1,
+    hide_ai: 0
+  };
+  const ARG_MAP = {
+    "保留底栏聊天": "keep_chat",
+    keep_chat: "keep_chat",
+    "保留底栏分类": "keep_cat_tab",
+    keep_cat_tab: "keep_cat_tab",
+    "精简首页顶栏": "clean_top_opts",
+    clean_top_opts: "clean_top_opts",
+    "隐藏首页金刚区": "hide_icon_set",
+    hide_icon_set: "hide_icon_set",
+    "隐藏大促横幅与补贴栏": "hide_banners",
+    hide_banners: "hide_banners",
+    "保留百亿补贴入口": "keep_subsidy",
+    keep_subsidy: "keep_subsidy",
+    "精简个人中心": "clean_personal",
+    clean_personal: "clean_personal",
+    "去除信息流广告": "clean_feed_ad",
+    clean_feed_ad: "clean_feed_ad",
+    "隐藏商品页问一问": "hide_ai",
+    hide_ai: "hide_ai"
+  };
+  // Surge 用模块参数；Quantumult X 没有模块参数，可在 QX 本地存储 PDDPure_args 里写同样格式（如 隐藏商品页问一问=1），不写就用默认值
+  let argStr = typeof $argument === "string" ? $argument : "";
+  if (!argStr && typeof $prefs !== "undefined") {
+    try {
+      argStr = $prefs.valueForKey("PDDPure_args") || "";
+    } catch (_) {}
+  }
+  if (argStr.length > 0) {
+    for (const pair of argStr.split("&")) {
+      const eq = pair.indexOf("=");
+      if (eq <= 0) continue;
+      let k = pair.slice(0, eq).trim();
+      let v = pair.slice(eq + 1).trim();
+      try {
+        k = decodeURIComponent(k);
+      } catch (_) {}
+      try {
+        v = decodeURIComponent(v);
+      } catch (_) {}
+      const mapped = ARG_MAP[k];
+      if (mapped && v !== "" && !v.startsWith("{{{")) {
+        const n = Number(v);
+        args[mapped] = Number.isNaN(n) ? v : n;
+      }
+    }
+  }
+
+  // 2. 词法级 64 位长整数无损 JSON 解析与序列化（先跳过双引号字符串字面量，防止误改内嵌字符串中的长数字导致 JSON.parse 失败）
+  const JSON_TOKEN_BIGINT_RE = /"(?:\\.|[^"\\])*"|(-?\d{16,})(?!\s*[.eE\d])/g;
+  const BIGINT_UNQUOTE_RE = /"__PDD_BI_(-?\d{16,})__"/g;
+
+  function parseSafe(str) {
+    const safeStr = str.replace(JSON_TOKEN_BIGINT_RE, (match, num) => (num ? `"__PDD_BI_${num}__"` : match));
+    return JSON.parse(safeStr);
+  }
+
+  function stringifySafe(obj) {
+    return JSON.stringify(obj).replace(BIGINT_UNQUOTE_RE, "$1");
+  }
+
+  function cleanLinkPage(link) {
+    return String(link || "").split("?")[0].split("#")[0].replace(/^\/+/, "");
+  }
+
+  try {
+    // 快递包裹红包推广秒空
+    if (url.includes("/waybill/red_packet/goods_list")) {
+      return $done({
+        body: rawBody.replace(/"list"\s*:\s*\[[\s\S]*\]/, '"list":[]')
+      });
+    }
+
+    // 首页与分类瀑布流 (/api/alexa/cells/hub/v3) 极速直通预检：
+    // 拼多多首页 80%~90% 正常商品均带有内部归因字段 item.data.ad（无广告角标 need_ad_logo=false），
+    // 若误删会导致每次下拉刷新只剩 1~2 个历史常购商品、offset 错位卡死在「正在加载中」。
+    // 这里仅在存在显式广告角标 (need_ad_logo:true) 或非商品横幅卡片时才介入过滤，其余正常商品流 0ms 原样直通！
+    if (url.includes("/api/alexa/cells/hub/")) {
+      if (!args.clean_feed_ad) return $done({});
+      if (!rawBody.includes('"need_ad_logo":true') && !rawBody.includes('"card_type"')) {
+        const quickObj = parseSafe(rawBody);
+        const gl = quickObj && quickObj.data && quickObj.data.goods_list;
+        if (!Array.isArray(gl)) return $done({});
+        const hasNonGoodsBanner = gl.some(
+          (it) => !it || (it.type !== undefined && it.type !== 0 && !(it.data && it.data.goods_id))
+        );
+        if (!hasNonGoodsBanner) return $done({});
+        quickObj.data.goods_list = gl.filter(
+          (it) => it && (it.type === undefined || it.type === 0 || Boolean(it.data && it.data.goods_id))
+        );
+        return $done({
+          body: stringifySafe(quickObj)
+        });
+      }
+    }
+
+    // 商品详情页响应动辄几百 KB：没有要删的字段时直接放行，不解析、不重写
+    if (url.includes("/api/oak/integration/render")) {
+      const needAi = args.hide_ai && rawBody.includes('"ai_entrance"');
+      if (!needAi && !/"(?:bottom_section_list|bottom_section|float_info)"/.test(rawBody)) return $done({});
+    }
+
+    const obj = parseSafe(rawBody);
+    if (!obj || typeof obj !== "object") return $done({});
+    let modified = false;
+
+    // 3. 首页核心布局与底栏/顶栏配置（同时覆盖标准版 /homepage/hub、长辈版 /homepage/hub/elder 与局部刷新 /homepage/hub/refresh）
+    if (url.includes("/api/alexa/homepage/hub")) {
+      const res = obj.result || obj;
+      if (res && typeof res === "object") {
+        // (a) 底栏精简：剔除「多多视频」「12.12点我领券」「多多买菜」等冗余项，清除大促底栏换皮与动图角标
+        const allowedLinks = new Set(["index.html", "personal.html"]);
+        if (args.keep_chat) allowedLinks.add("chat_list.html");
+        if (args.keep_cat_tab) allowedLinks.add("classification.html");
+
+        for (const tabKey of ["bottom_tabs", "buffer_bottom_tabs"]) {
+          if (Array.isArray(res[tabKey])) {
+            const nextTabs = res[tabKey]
+              .filter((t) => t && allowedLinks.has(cleanLinkPage(t.link)))
+              .map((t) => {
+                const copy = Object.assign({}, t);
+                copy.gif_image = "";
+                copy.gif_image_selected = "";
+                delete copy.badge;
+                delete copy.red_spot;
+                delete copy.corner_flag;
+                return copy;
+              });
+            if (nextTabs.length >= 2) {
+              res[tabKey] = nextTabs;
+              modified = true;
+            }
+          }
+        }
+
+        // 清除底栏与顶栏大促皮肤
+        for (const skinKey of ["bottom_skin", "selected_bottom_skin", "top_skin", "icon_set_skin", "home_screen_skin"]) {
+          if (skinKey in res) {
+            delete res[skinKey];
+            modified = true;
+          }
+        }
+        res.is_default_skin = true;
+
+        // (b) 首页顶部分类标签净化（默认 clean_top_opts=2：保留清爽纯文字分类、剥离花哨大促图片图标；设为 1 则仅留「推荐」）
+        if (Array.isArray(res.all_top_opts)) {
+          if (args.clean_top_opts === 1) {
+            const onlyRec = res.all_top_opts.filter(
+              (o) => o && (o.tab_id === 1 || o.id === 0 || o.opt_name === "推荐" || cleanLinkPage(o.url) === "index.html")
+            );
+            if (onlyRec.length > 0) {
+              for (const item of onlyRec) {
+                delete item.image;
+                delete item.selected_image;
+                delete item.width;
+                delete item.height;
+              }
+              res.all_top_opts = onlyRec;
+              res.preload_top_tab_id_list = [];
+              res.top_opt_preload_num = 0;
+              modified = true;
+            }
+          } else if (args.clean_top_opts === 2) {
+            for (const item of res.all_top_opts) {
+              if (item && typeof item === "object") {
+                if ("image" in item || "selected_image" in item) {
+                  delete item.image;
+                  delete item.selected_image;
+                  delete item.width;
+                  delete item.height;
+                  modified = true;
+                }
+              }
+            }
+          }
+        }
+
+        // (c) 首页中部十宫格金刚区去除
+        if (args.hide_icon_set) {
+          if ("icon_set" in res) {
+            delete res.icon_set;
+            modified = true;
+          }
+          if ("icon_fold_zone" in res) {
+            delete res.icon_fold_zone;
+            modified = true;
+          }
+        }
+
+        // (d) 彻底去除首页顶部「多多买菜（明天达）」「百亿补贴（大牌正品）」双横卡、双12大促横幅、新人专区与搜索框预填广告词
+        if (args.hide_banners) {
+          res.carousel_banner_visible = false;
+          if (res.template_ext && typeof res.template_ext === "object" && res.template_ext.is_show_mc) {
+            res.template_ext.is_show_mc = false;
+            modified = true;
+          }
+          for (const directKey of [
+              "recommend_fresh_info",
+              "recommend_fresh_info_lite",
+              "irregular_banner",
+              "irregular_banner_dy",
+              "new_user_zone",
+              "new_user_zone_dy",
+              "new_user_zone_v2",
+              "ad_module",
+              "timeline"
+            ]) {
+            if (directKey in res) {
+              delete res[directKey];
+              modified = true;
+            }
+          }
+          if (!args.keep_subsidy) {
+            for (const subKey of ["billion_subsidy_entrance", "billion_subsidy_entrance_dy", "billion_subsidy_entrance_lite"]) {
+              if (subKey in res) {
+                delete res[subKey];
+                modified = true;
+              }
+            }
+          }
+          if (res.dy_module && typeof res.dy_module === "object") {
+            for (const dk of Object.keys(res.dy_module)) {
+              if (args.keep_subsidy && dk.includes("billion_subsidy")) continue;
+              delete res.dy_module[dk];
+              modified = true;
+            }
+          }
+          if (Array.isArray(res.module_order)) {
+            const dropModules = new Set([
+              "irregular_banner_dy",
+              "irregular_banner",
+              "new_user_zone",
+              "new_user_zone_dy",
+              "new_user_zone_v2",
+              "ad_module",
+              "jiyun_entrance",
+              "community_goods",
+              "timeline",
+              "recommend_fresh_info",
+              "recommend_fresh_info_lite",
+              "fresh_info",
+              "maicai_entrance"
+            ]);
+            if (args.hide_icon_set) dropModules.add("icon_set");
+            if (!args.keep_subsidy) {
+              dropModules.add("billion_subsidy_entrance");
+              dropModules.add("billion_subsidy_entrance_dy");
+              dropModules.add("billion_subsidy_entrance_lite");
+            }
+            const beforeLen = res.module_order.length;
+            res.module_order = res.module_order.filter((m) => {
+              if (!m || !m.module_name) return false;
+              const mn = String(m.module_name);
+              if (dropModules.has(mn)) return false;
+              if (mn.includes("fresh_info") || mn.includes("maicai")) return false;
+              if (!args.keep_subsidy && mn.includes("billion_subsidy")) return false;
+              return true;
+            });
+            if (res.module_order.length !== beforeLen) modified = true;
+          }
+          if (res.search_bar_hot_query && typeof res.search_bar_hot_query === "object") {
+            res.search_bar_hot_query.hotqs = [];
+            res.search_bar_hot_query.items = [];
+            delete res.search_bar_hot_query.shade;
+            res.search_bar_hot_query.title = "搜索商品";
+            modified = true;
+          }
+        }
+      }
+    }
+
+    // 4. 首页信息流瀑布流精准去显式广告卡（保留所有正常商品，确保下拉刷新与翻页 100% 顺畅）
+    else if (url.includes("/api/alexa/cells/hub/")) {
+      if (args.clean_feed_ad && obj.data && Array.isArray(obj.data.goods_list)) {
+        const before = obj.data.goods_list.length;
+        obj.data.goods_list = obj.data.goods_list.filter((item) => {
+          if (!item) return false;
+          const d = item.data || {};
+          if (item.need_ad_logo === true || d.need_ad_logo === true) return false;
+          if (item.type !== undefined && item.type !== 0 && !d.goods_id) return false;
+          if (item.card_type && item.card_type !== "goods" && /ad|banner|subject|marketing/i.test(String(item.card_type))) return false;
+          return true;
+        });
+        if (obj.data.goods_list.length !== before) modified = true;
+      } else {
+        return $done({});
+      }
+    }
+
+    // 5. 个人中心精简 (/api/philo/personal/hub 及 /elder)
+    else if (url.includes("/api/philo/personal/hub")) {
+      if (args.clean_personal) {
+        for (const k of [
+            "monthly_card_entrance", "personal_center_style_v2_vo",
+            "activity_section", "floating_window", "marketing_banner_vo",
+            "irregular_banner", "new_user_zone", "recommend_header",
+            "personal_banner"
+          ]) {
+          if (k in obj) {
+            delete obj[k];
+            modified = true;
+          }
+          if (obj.result && k in obj.result) {
+            delete obj.result[k];
+            modified = true;
+          }
+        }
+        const target = obj.result || obj;
+        if (target.icon_set && typeof target.icon_set === "object") {
+          if ("icons" in target.icon_set) {
+            delete target.icon_set.icons;
+            modified = true;
+          }
+          if ("service_section" in target.icon_set) {
+            delete target.icon_set.service_section;
+            modified = true;
+          }
+          if (Array.isArray(target.icon_set.top_personal_icons) && target.icon_set.top_personal_icons.length > 0) {
+            const junkNames = /(果园|牧场|视频|消消乐|短剧|火车票|买菜|抽奖|领现金|省钱月卡|大转盘|免单)/;
+            target.icon_set.top_personal_icons = target.icon_set.top_personal_icons
+              .filter((ic) => ic && !junkNames.test(String(ic.title || ic.name || "")))
+              .map((ic) => {
+                const copy = Object.assign({}, ic);
+                delete copy.red_spot;
+                delete copy.corner_flag;
+                delete copy.sub_title;
+                delete copy.badge;
+                return copy;
+              });
+            modified = true;
+          }
+        }
+        if (target.order_section && typeof target.order_section === "object") {
+          for (const ok of ["banner", "order_banner", "promotion_banner", "marketing_tip", "foot_banner"]) {
+            if (ok in target.order_section) {
+              delete target.order_section[ok];
+              modified = true;
+            }
+          }
+        }
+      }
+    }
+
+    // 6. 商品详情页、搜索页与订单列表去冗余推荐
+    else if (url.includes("/api/oak/integration/render")) {
+      if ("bottom_section_list" in obj) {
+        delete obj.bottom_section_list;
+        modified = true;
+      }
+      if (obj.ui && typeof obj.ui === "object") {
+        if ("bottom_section" in obj.ui) {
+          delete obj.ui.bottom_section;
+          modified = true;
+        }
+        if (obj.ui.live_section && "float_info" in obj.ui.live_section) {
+          delete obj.ui.live_section.float_info;
+          modified = true;
+        }
+      }
+      // 商品页右下角「问一问」AI 助手按钮（及顶栏 / 浮层入口），参数开启才去掉
+      if (args.hide_ai && obj.control && typeof obj.control === "object" && "ai_entrance" in obj.control) {
+        delete obj.control.ai_entrance;
+        obj.control.ai_assistant_enable = false;
+        modified = true;
+      }
+    } else if (url.includes("/api/aristotle/order_list_v")) {
+      if (Array.isArray(obj.orders)) {
+        for (const ord of obj.orders) {
+          if (ord && Array.isArray(ord.order_buttons)) {
+            for (const btn of ord.order_buttons) {
+              if (btn && "order_growth_tip" in btn) {
+                delete btn.order_growth_tip;
+                modified = true;
+              }
+            }
+          }
+        }
+      }
+    } else if (url.includes("/order/")) {
+      if ("marketing_banner_vo" in obj) {
+        delete obj.marketing_banner_vo;
+        modified = true;
+      }
+      if (obj.shipping && "banner_above_recommend" in obj.shipping) {
+        delete obj.shipping.banner_above_recommend;
+        modified = true;
+      }
+    } else if (url.includes("/search")) {
+      if ("expansion" in obj) {
+        delete obj.expansion;
+        modified = true;
+      }
+    }
+
+    return $done(modified ? {
+      body: stringifySafe(obj)
+    } : {});
+  } catch (_) {
+    return $done({});
+  }
+})();
```
</details>
- Scripts/mirrors/Hey-sayiwanna/SanlianPure.sgmodule · 新增成功 · +25 / -0

<details>
<summary>展开差异（+25 / -0）</summary>

```diff
@@ -0,0 +1,25 @@
+#!name=SanlianPure
+#!version=14
+
+[Rule]
+DOMAIN-SUFFIX,growingio.com,REJECT-NO-DROP,pre-matching
+DOMAIN,sysdk.cl2009.com,REJECT-NO-DROP,pre-matching
+DOMAIN,sylogs.cl2009.com,REJECT-NO-DROP,pre-matching
+DOMAIN,api.ipify.org,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,lifeweek.com.cn,DIRECT
+DOMAIN-SUFFIX,zdline.cn,DIRECT
+DOMAIN,zhongdu.oss-cn-beijing.aliyuncs.com,DIRECT
+
+[Map Local]
+^https?:\/\/apis\.lifeweek\.com\.cn\/+user\/dialogs(?:\?|$) data-type=text data="{\"model\":[],\"extraInfoMap\":{},\"resultCode\":\"SUCCESS\",\"resultMsg\":\"\",\"resultId\":null,\"redirectUrl\":null,\"resultCodeBean\":\"SUCCESS\",\"pickParams\":{},\"success\":true}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/apis\.lifeweek\.com\.cn\/+(?:vip\/loadRenewGlobal|zhuanlan\/getSellCoursePackage)(?:\?|$) data-type=text data="{\"model\":{},\"extraInfoMap\":{},\"resultCode\":\"SUCCESS\",\"resultMsg\":\"\",\"resultId\":null,\"redirectUrl\":null,\"resultCodeBean\":\"SUCCESS\",\"pickParams\":{},\"success\":true}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/apis\.lifeweek\.com\.cn\/+index\/receiveExperienceVip(?:\?|$) data-type=text data="{\"model\":{\"receiveFailMes\":\"\",\"receiveResult\":false},\"extraInfoMap\":{},\"resultCode\":\"SUCCESS\",\"resultMsg\":\"\",\"resultId\":null,\"redirectUrl\":null,\"resultCodeBean\":\"SUCCESS\",\"pickParams\":{},\"success\":true}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/apis\.lifeweek\.com\.cn\/+api\/coupon\/lq(?:\?|$) data-type=text data="{\"model\":false,\"extraInfoMap\":{},\"resultCode\":\"SUCCESS\",\"resultMsg\":\"\",\"resultId\":null,\"redirectUrl\":null,\"resultCodeBean\":\"SUCCESS\",\"pickParams\":{},\"success\":true}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/apis\.lifeweek\.com\.cn\/+api\/intelligentRecommendationController\/getYouzanXiaoe(?:\?|$) data-type=text data="{\"model\":{\"youzan\":[],\"xiaoe\":[]},\"extraInfoMap\":{},\"resultCode\":\"SUCCESS\",\"resultMsg\":\"\",\"resultId\":null,\"redirectUrl\":null,\"resultCodeBean\":\"SUCCESS\",\"pickParams\":{},\"success\":true}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/apputentnp99646\.h5\.(?:xiaoeknow|xet\.pomoho)\.com\/xe\.more-terminal\.h5\.no-login\/get\.xiaoe\.domain\/ data-type=text data="{\"code\":0,\"msg\":\"\",\"data\":{}}" status-code=200 header="Content-Type:application/json"
+
+[Script]
+SanlianPure-Core = type=http-response,pattern=^https?:\/\/apis\.lifeweek\.com\.cn\/+(?:index\/home\.do|user\/newindex\.do|api\/(?:baseConfig\/getIosNewConfig|cueWord\/cueWordList|informationFlow\/V1|NewHomepage\/magazine))(?:\?|$),requires-body=1,max-size=1048576,timeout=6,engine=jsc,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/SanlianPure.v10.js,script-update-interval=86400
+
+[MITM]
+hostname = %APPEND% apis.lifeweek.com.cn, apputentnp99646.h5.xiaoeknow.com, apputentnp99646.h5.xet.pomoho.com
```
</details>
- Scripts/mirrors/Hey-sayiwanna/SanlianPure.v10.js · 新增成功 · +142 / -0

<details>
<summary>展开差异（+142 / -0）</summary>

```diff
@@ -0,0 +1,142 @@
+(() => {
+  if (typeof $response === "undefined" || !$response || typeof $response.body !== "string" || $response.body.length < 2) {
+    return $done({});
+  }
+  const url = ($request && $request.url) || "";
+  let obj;
+  try {
+    obj = JSON.parse($response.body);
+  } catch (_) {
+    return $done({});
+  }
+  if (!obj || typeof obj !== "object") return $done({});
+
+  function finish(noStore) {
+    if (!noStore) return $done({
+      body: JSON.stringify(obj)
+    });
+    const hdrs = Object.assign({}, ($response && $response.headers) || {});
+    for (const hk of Object.keys(hdrs)) {
+      if (/^(?:etag|last-modified|cache-control)$/i.test(hk)) delete hdrs[hk];
+    }
+    hdrs["Cache-Control"] = "no-store";
+    return $done({
+      headers: hdrs,
+      body: JSON.stringify(obj)
+    });
+  }
+
+  try {
+    if (url.includes("/api/baseConfig/getIosNewConfig")) {
+      if (obj.model && typeof obj.model === "object") {
+        if (Array.isArray(obj.model.list)) obj.model.list = [];
+        const am = obj.model.allMap;
+        if (am && typeof am === "object") {
+          delete am.IOS_FIVE_AD;
+          delete am.IOS_FIVE_TOP_AD;
+          delete am.IOS_MANG_VIP;
+          am.IOS_AI_SWITCH = "OFF";
+          am.IOS_SIFTCARD_SWITCH = "OFF";
+          am.IOS_DISTRIBUTION_SWITCH = "OFF";
+        }
+      }
+      return finish(false);
+    }
+
+    if (url.includes("/api/cueWord/cueWordList")) {
+      const m = obj.model;
+      if (m && Array.isArray(m.appBar) && m.appBar.length > 0) {
+        const orig = m.appBar;
+        let filtered = orig.filter((tab) => {
+          if (!tab) return false;
+          const link = String(tab.linkUrl || "");
+          if (
+            tab.barType === 15 ||
+            tab.barType === 23 ||
+            /(?:xiaoeknow\.com|youzan\.com|enterpriseWebSite)/i.test(link)
+          ) {
+            return false;
+          }
+          tab.pic = null;
+          return true;
+        });
+        if (filtered.length === 0) {
+          const fb = orig.find((t) => t && t.barType === 8) || orig[0];
+          if (fb) {
+            fb.pic = null;
+            filtered = [fb];
+          }
+        }
+        if (!filtered.some((t) => t.isSelected === true)) {
+          const first = filtered.find((t) => t.barType === 8) || filtered[0];
+          if (first) first.isSelected = true;
+        }
+        m.appBar = filtered;
+      }
+      return finish(true);
+    }
+
+    if (url.includes("/api/informationFlow/V1")) {
+      const flow = obj.model && obj.model.informationFlow;
+      if (flow && Array.isArray(flow.list)) {
+        flow.list = flow.list.filter((item) => {
+          if (!item) return false;
+          const ct = item.cardType;
+          if (ct === 9 || ct === 16 || ct === 17 || ct === 19 || ct === 27) return false;
+          return true;
+        });
+      }
+      return finish(false);
+    }
+
+    if (url.includes("/api/NewHomepage/magazine")) {
+      const m = obj.model;
+      if (m && Array.isArray(m.data)) {
+        m.data = m.data.filter((mod) => {
+          if (!mod) return false;
+          const st = mod.style;
+          if (st === 34 || st === 39 || st === 63) return false;
+          if (st === 65 && typeof mod.reserve === "string" && mod.reserve.includes("purchasing")) {
+            try {
+              const tabs = JSON.parse(mod.reserve);
+              if (Array.isArray(tabs)) {
+                for (const t of tabs)
+                  if (t && typeof t === "object") t.purchasing = "";
+                mod.reserve = JSON.stringify(tabs);
+              }
+            } catch (_) {}
+          }
+          return true;
+        });
+      }
+      return finish(false);
+    }
+
+    if (url.includes("/index/home.do")) {
+      const m = obj.model;
+      if (m && typeof m === "object") {
+        m.msgRed = 0;
+        m.buyMsgNum = 0;
+        m.arOpen = false;
+      }
+      return finish(false);
+    }
+
+    if (url.includes("/user/newindex.do")) {
+      const m = obj.model;
+      if (m && typeof m === "object") {
+        m.msgRed = 0;
+        m.followRed = 0;
+        m.exchangeOpen = false;
+        m.podcastUpdate = false;
+        m.couponNum = 0;
+        m.couponNumber = 0;
+      }
+      return finish(false);
+    }
+  } catch (_) {
+    return $done({});
+  }
+
+  return $done({});
+})();
```
</details>
- Scripts/mirrors/Hey-sayiwanna/SanlianPure.v9.js · 新增成功 · +142 / -0

<details>
<summary>展开差异（+142 / -0）</summary>

```diff
@@ -0,0 +1,142 @@
+(() => {
+  if (typeof $response === "undefined" || !$response || typeof $response.body !== "string" || $response.body.length < 2) {
+    return $done({});
+  }
+  const url = ($request && $request.url) || "";
+  let obj;
+  try {
+    obj = JSON.parse($response.body);
+  } catch (_) {
+    return $done({});
+  }
+  if (!obj || typeof obj !== "object") return $done({});
+
+  function finish(noStore) {
+    if (!noStore) return $done({
+      body: JSON.stringify(obj)
+    });
+    const hdrs = Object.assign({}, ($response && $response.headers) || {});
+    for (const hk of Object.keys(hdrs)) {
+      if (/^(?:etag|last-modified|cache-control)$/i.test(hk)) delete hdrs[hk];
+    }
+    hdrs["Cache-Control"] = "no-store";
+    return $done({
+      headers: hdrs,
+      body: JSON.stringify(obj)
+    });
+  }
+
+  try {
+    if (url.includes("/api/baseConfig/getIosNewConfig")) {
+      if (obj.model && typeof obj.model === "object") {
+        if (Array.isArray(obj.model.list)) obj.model.list = [];
+        const am = obj.model.allMap;
+        if (am && typeof am === "object") {
+          delete am.IOS_FIVE_AD;
+          delete am.IOS_FIVE_TOP_AD;
+          delete am.IOS_MANG_VIP;
+          am.IOS_AI_SWITCH = "OFF";
+          am.IOS_SIFTCARD_SWITCH = "OFF";
+          am.IOS_DISTRIBUTION_SWITCH = "OFF";
+        }
+      }
+      return finish(false);
+    }
+
+    if (url.includes("/api/cueWord/cueWordList")) {
+      const m = obj.model;
+      if (m && Array.isArray(m.appBar) && m.appBar.length > 0) {
+        const orig = m.appBar;
+        let filtered = orig.filter((tab) => {
+          if (!tab) return false;
+          const link = String(tab.linkUrl || "");
+          if (
+            tab.barType === 15 ||
+            tab.barType === 23 ||
+            /(?:xiaoeknow\.com|youzan\.com|enterpriseWebSite)/i.test(link)
+          ) {
+            return false;
+          }
+          tab.pic = null;
+          return true;
+        });
+        if (filtered.length === 0) {
+          const fb = orig.find((t) => t && t.barType === 8) || orig[0];
+          if (fb) {
+            fb.pic = null;
+            filtered = [fb];
+          }
+        }
+        if (!filtered.some((t) => t.isSelected === true)) {
+          const first = filtered.find((t) => t.barType === 8) || filtered[0];
+          if (first) first.isSelected = true;
+        }
+        m.appBar = filtered;
+      }
+      return finish(true);
+    }
+
+    if (url.includes("/api/informationFlow/V1")) {
+      const flow = obj.model && obj.model.informationFlow;
+      if (flow && Array.isArray(flow.list)) {
+        flow.list = flow.list.filter((item) => {
+          if (!item) return false;
+          const ct = item.cardType;
+          if (ct === 9 || ct === 16 || ct === 17 || ct === 19 || ct === 27) return false;
+          return true;
+        });
+      }
+      return finish(false);
+    }
+
+    if (url.includes("/api/NewHomepage/magazine")) {
+      const m = obj.model;
+      if (m && Array.isArray(m.data)) {
+        m.data = m.data.filter((mod) => {
+          if (!mod) return false;
+          const st = mod.style;
+          if (st === 34 || st === 39 || st === 63) return false;
+          if (st === 65 && typeof mod.reserve === "string" && mod.reserve.includes("purchasing")) {
+            try {
+              const tabs = JSON.parse(mod.reserve);
+              if (Array.isArray(tabs)) {
+                for (const t of tabs)
+                  if (t && typeof t === "object") t.purchasing = "";
+                mod.reserve = JSON.stringify(tabs);
+              }
+            } catch (_) {}
+          }
+          return true;
+        });
+      }
+      return finish(false);
+    }
+
+    if (url.includes("/index/home.do")) {
+      const m = obj.model;
+      if (m && typeof m === "object") {
+        m.msgRed = 0;
+        m.buyMsgNum = 0;
+        m.arOpen = false;
+      }
+      return finish(false);
+    }
+
+    if (url.includes("/user/newindex.do")) {
+      const m = obj.model;
+      if (m && typeof m === "object") {
+        m.msgRed = 0;
+        m.followRed = 0;
+        m.exchangeOpen = false;
+        m.podcastUpdate = false;
+        m.couponNum = 0;
+        m.couponNumber = 0;
+      }
+      return finish(false);
+    }
+  } catch (_) {
+    return $done({});
+  }
+
+  return $done({});
+})();
```
</details>
- Scripts/mirrors/Hey-sayiwanna/TaobaoFlashPure.sgmodule · 新增成功 · +99 / -0

<details>
<summary>展开差异（+99 / -0）</summary>

```diff
@@ -0,0 +1,99 @@
+#!name=淘宝闪购去广告与界面精简
+#!desc=v7：「全部去除」首页顶部按钮后不再出现「登录后查看更多商户」模糊卡片；平台消息去掉「红包助手」。v6：移除模块编辑参数，统一在淘宝闪购「我的 → 更多功能 → 去广告设置」可视化选择首页顶部按钮（默认精简 / 自选顺序 / 全部去除）；修复「全部去除」触发 homepagev1.static 静态容灾导致顶部按钮与首屏广告复活的问题；0ms 本地短路开屏、天降红包广告弹窗 (trigger.respond.v2)、冷启动弹窗模板预取 (carddatarecallfacade)、首页下拉二楼活动、底栏动效与购物车瀑布流；清理首页竞价店与横幅、消息中心推广、商超子底栏「领福利」、天天红包推销及我的页冗余模块。（注：12.1.8 首页左上角「常点」为客户端原生导航栏 ESPMultiTabViewController 写死结构，已从设置页移除无效开关）
+#!author=Hey-sayiwanna
+#!category=Surge去广告
+#!date=2026-12-06
+#!version=7
+
+[Rule]
+# 1. 阻断 QUIC (HTTP/3) 与已纳入 MITM 的核心网关 443 端口非 HTTPS 私有长连接（ACCS/TNET）
+# 严禁对整个 ele.me 域名后缀一刀切阻断非 HTTPS，否则日常关闭抓包 (MITM *) 时会误杀 tb.ele.me / h5.ele.me / help.ele.me 等未解密 Weex 订单与频道页导致白屏卡死
+AND,((DOMAIN-SUFFIX,ele.me,extended-matching),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN-SUFFIX,elemecdn.com,extended-matching),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN-SUFFIX,taobao.com,extended-matching),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN-SUFFIX,alicdn.com,extended-matching),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN-SUFFIX,aliyuncs.com,extended-matching),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN,waimai-guide.ele.me,extended-matching),(DEST-PORT,443),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((DOMAIN,mtop.ele.me,extended-matching),(DEST-PORT,443),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((DOMAIN,shopping.ele.me,extended-matching),(DEST-PORT,443),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((DOMAIN,alsc-buy2.ele.me,extended-matching),(DEST-PORT,443),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((DOMAIN,trade.ele.me,extended-matching),(DEST-PORT,443),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((DOMAIN,rsc-api.ele.me,extended-matching),(DEST-PORT,443),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((DOMAIN,alsc-config.ele.me,extended-matching),(DEST-PORT,443),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((DOMAIN,guide-acs.m.taobao.com,extended-matching),(DEST-PORT,443),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((DOMAIN,acs.m.taobao.com,extended-matching),(DEST-PORT,443),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+
+# 2. 阿里系 AMDC / HTTPDNS 私有调度、O2O 广告图 CDN 与联盟监控埋点秒断（不碰 cube.elemecdn.com 普通商品图与 ynuf/chengdun 风控）
+DOMAIN,o2oad.elemecdn.com,REJECT-NO-DROP,pre-matching
+DOMAIN,amdc.m.ele.me,REJECT-NO-DROP,extended-matching,pre-matching
+DOMAIN,amdc.m.taobao.com,REJECT-NO-DROP,extended-matching,pre-matching
+DOMAIN,amdc.alibabachengdun.com,REJECT-NO-DROP,extended-matching,pre-matching
+DOMAIN,httpdns.alicdn.com,REJECT-NO-DROP,extended-matching,pre-matching
+DOMAIN,ossgw.alicdn.com,REJECT-NO-DROP,pre-matching
+DOMAIN,ems.youku.com,REJECT-NO-DROP,pre-matching
+DOMAIN,hudong.alicdn.com,REJECT-NO-DROP,pre-matching
+DOMAIN,tunion-api.m.taobao.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,app-monitor.ele.me,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,client-api.ele.me,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,grand.ele.me,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,mobile-pubt.ele.me,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,newton-api.ele.me,REJECT-NO-DROP,pre-matching
+DOMAIN,h-adashx.ut.ele.me,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,ut.ele.me,REJECT-NO-DROP,pre-matching
+DOMAIN,wgo.mmstat.com,REJECT-NO-DROP,pre-matching
+DOMAIN,log.mmstat.com,REJECT-NO-DROP,pre-matching
+DOMAIN,loggw-ex.alipay.com,REJECT-NO-DROP,pre-matching
+DOMAIN,adashx.m.taobao.com,REJECT-NO-DROP,pre-matching
+DOMAIN,h-adashx.ut.taobao.com,REJECT-NO-DROP,pre-matching
+DOMAIN,adashbc.ut.taobao.com,REJECT-NO-DROP,pre-matching
+DOMAIN,adashxgc.ut.taobao.com,REJECT-NO-DROP,pre-matching
+DOMAIN,m-adash.m.taobao.com,REJECT-NO-DROP,pre-matching
+
+# 3. 业务、图片与阿里安全风控域名显式直连，跳过末尾 GEOIP CN 同步 DNS 解析锁
+DOMAIN-SUFFIX,ele.me,DIRECT
+DOMAIN-SUFFIX,elemecdn.com,DIRECT
+DOMAIN-SUFFIX,taobao.com,DIRECT
+DOMAIN-SUFFIX,alicdn.com,DIRECT
+DOMAIN-SUFFIX,aliyuncs.com,DIRECT
+DOMAIN-SUFFIX,aliapp.org,DIRECT
+DOMAIN-SUFFIX,alibabachengdun.com,DIRECT
+DOMAIN-SUFFIX,alipay.com,DIRECT
+DOMAIN-SUFFIX,alipayobjects.com,DIRECT
+
+[Header Rewrite]
+^https?:\/\/alsc-config\.ele\.me\/api\/config\/app\/route header-del if-none-match
+^https?:\/\/alsc-config\.ele\.me\/api\/config\/app\/route header-del If-None-Match
+^https?:\/\/ele-jarvis\.oss-cn-shanghai\.aliyuncs\.com\/jarvis-config\/client\/eleme\/expired-exp-config\.json header-del if-none-match
+^https?:\/\/ele-jarvis\.oss-cn-shanghai\.aliyuncs\.com\/jarvis-config\/client\/eleme\/expired-exp-config\.json header-del If-None-Match
+^https?:\/\/ele-jarvis\.oss-cn-shanghai\.aliyuncs\.com\/jarvis-config\/client\/eleme\/expired-exp-config\.json header-del if-modified-since
+^https?:\/\/ele-jarvis\.oss-cn-shanghai\.aliyuncs\.com\/jarvis-config\/client\/eleme\/expired-exp-config\.json header-del If-Modified-Since
+
+[URL Rewrite]
+# 仅拦截开屏配置路由、竖屏全屏尺寸开屏图与开屏视频（绝不触碰店铺与菜品方图）
+^https?:\/\/elemecdn\.com\/.+\/sitemap - reject
+^https?:\/\/fuss10\.elemecdn\.com\/.+\/w\/(?:640|750|1080|1125|1170|1179|1206|1290)\/h\/\d{3,4} - reject
+^https?:\/\/(?:nr-op|cube)\.elemecdn\.com\/[\w\/-]+\.(?:jpeg|jpg|png)\?x-oss-process=image\/resize,m_fill,w_(?:1\d{3}|6\d{2}|750),h_(?:1[2-9]\d{2}|2\d{3}|8\d{2})(?:\/|\/format,webp\/|$) - reject
+^https?:\/\/cube\.elemecdn\.com\/\w\/\w{2}\/\w+mp4\.mp4\? - reject
+
+[Map Local]
+# 本地 0ms 秒回：开屏清盘、天降红包弹窗决策、冷启动 730KB 弹窗卡片预取 (bizSource=app_popup)、首页下拉二楼互动活动、触点轮询、主底栏动效换皮、购物车瀑布流及广告上报
+^https?:\/\/fuss10\.elemecdn\.com\/.+?\.mp4(?:\?|$) data-type=tiny-gif status-code=200
+^https?:\/\/poplayer\.template\.alibaba\.com\/\w+\.json(?:\?|$) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.eleme\.bootup\.screen\.data\.get\/ data-type=text data="{\"data\":{\"code\":0,\"data\":{\"fields\":{\"cacheStrategy\":1,\"items\":[],\"ext\":{},\"content\":{\"compareThresholdValue\":0}},\"items\":[]},\"message\":\"SUCCESS\"},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.eleme\.trigger\.respond(?:\.v\d+)?\/ data-type=text data="{\"data\":{\"code\":\"500\",\"errorName\":\"TRIGGER_DECISION_EMPTY\",\"isSuccess\":false,\"msg\":\"触点供给决策空\"},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.eleme\.trigger\.opportunity\.query\/ data-type=text data="{\"data\":{\"code\":\"200\",\"data\":{\"events\":{},\"features\":[],\"opportunities\":[]},\"errorName\":\"SUCCESS\",\"isSuccess\":true,\"msg\":\"请求成功\"},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.card\.carddatarecallfacade\/.+?(?:%22|\")bizSource(?:%22|\")(?:%3A|:)(?:%22|\")app_popup(?:%22|\") data-type=text data="{\"data\":{\"data\":{},\"resulFlag\":true,\"resultMsg\":\"SUCCESS\"},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.eleme\.secondfloor\/ data-type=text data="{\"data\":{\"data\":{},\"structure\":{\"root\":[]}},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.eleme\.bottomtab\/ data-type=text data="{\"data\":{\"fields\":{},\"userTracks\":{}},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.eleme\.cart\.feeds\/ data-type=text data="{\"data\":{\"data\":{},\"structure\":{\"root\":[]}},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.(?:o2o\.ad(?:\.(?:exposure|click)\.get)?|life\.ad\.click\.get|alsc\.kbtcdp\.ele\.(?:feedback|batchfeedback)|alsc\.notify\.marketbanneruserfeedback|alsc\.playgame\.widget\.token\.query|alsc\.eleme\.miniapp\.popup|eleme\.bulletin|taobao\.upp\.service\.gateway)\/ data-type=text data="{\"data\":{},\"ret\":[\"SUCCESS::调用成功\"]}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:acs|guide-acs)\.m\.taobao\.com\/gw\/mtop\.(?:o2o\.ad\.gateway\.get|alibaba\.advertisementservice\.getadv|etao\.noah\.query\/.*tao_splash|fliggy\.crm\.screen\.(?:allresource|predict)|alimama\.etao\.config\.query\/.+?etao_advertise|film\.mtopadvertiseapi\.queryadvertise|taobao\.(?:wireless\.home\.splash|cloudvideo\.video\.query)) data-type=text data="{\"data\":{},\"ret\":[\"SUCCESS::调用成功\"]}" status-code=200 header="Content-Type:application/json"
+
+[Script]
+# 1. 淘宝闪购「我的 → 更多功能 → 去广告设置」本地可视化设置面板（不连服务器，直接读写 Surge 本地存储）
+TaobaoFlashPure-Settings = type=http-request,pattern=^https?:\/\/shopping\.ele\.me\/tbpure\/,requires-body=1,max-size=65536,timeout=8,engine=webview,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TaobaoFlashPure.v7.js,script-update-interval=86400
+# 2. 核心动态业务接口净化（同时覆盖 homepagev1 与 homepagev1.static 静态容灾通道，无广告页 0 序列化直通）
+TaobaoFlashPure-Core = type=http-response,pattern=^https?:\/\/(?:alsc-config\.ele\.me\/api\/config\/app\/route|ele-jarvis\.oss-cn-shanghai\.aliyuncs\.com\/jarvis-config\/client\/eleme\/expired-exp-config\.json|(?:[\w-]+\.)?ele\.me\/gw\/mtop\.(?:alsc\.(?:eleme\.(?:(?:collection\.)?homepagev\d+(?:\.static)?)|personal\.queryminecenter|homepage\.kingkong\.querykingkongs|waimai\.(?:victoria|jarvis)\.abtest\.app\.query|trade\.query\.bag|upp\.tbet\.send|notify\.(?:querymisthomecenterbyuserid|msgcenter(?:first|second)pageinfo))|hasee\.pizzaservice\.getresourcesdata|ele\.rights\.(?:page|component)\.recall|trade\.query\.bag))(?:\/|\?|$),requires-body=1,max-size=2097152,timeout=8,engine=jsc,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TaobaoFlashPure.v7.js,script-update-interval=86400
+
+[MITM]
+hostname = %APPEND% waimai-guide.ele.me, mtop.ele.me, shopping.ele.me, alsc-buy2.ele.me, trade.ele.me, rsc-api.ele.me, alsc-config.ele.me, ele-jarvis.oss-cn-shanghai.aliyuncs.com, cube.elemecdn.com, fuss10.elemecdn.com, nr-op.elemecdn.com, elemecdn.com, acs.m.taobao.com, guide-acs.m.taobao.com, poplayer.template.alibaba.com
```
</details>
- Scripts/mirrors/Hey-sayiwanna/TaobaoFlashPure.v7.js · 新增成功 · +908 / -0

<details>
<summary>展开差异（+908 / -0）</summary>

```diff
@@ -0,0 +1,908 @@
+// TaobaoFlashPure.v7.js — 淘宝闪购 / 饿了么 (12.1+) 去广告与界面精简 v7 (Hey-sayiwanna)
+// v7：「全部去除」首页顶部按钮时，v6 把按钮区换成的 63 号模板其实是「登录后查看更多商户」未登录占位卡（真机截图里那块模糊卡片），
+//     改用首页里本来就不显示内容的空磁贴模板（sync_magnetic_template 用的 32 号）；消息中心 / 平台消息去掉「红包助手」
+// 统一在「我的 → 更多功能 → 去广告设置」管理首页顶部按钮（默认精简 / 自选顺序 / 全部去除）；修复删除金刚区触发 homepagev1.static 静态容灾复活及丢失筛选栏的问题
+function tbpure() {
+  const url = (typeof $request !== "undefined" && $request && $request.url) || "";
+  const store = typeof $persistentStore !== "undefined" ? $persistentStore : null;
+  const rStore = (k) => {
+    try {
+      return store ? store.read(k) : null;
+    } catch (_) {
+      return null;
+    }
+  };
+  const wStore = (v, k) => {
+    try {
+      if (store) store.write(v, k);
+    } catch (_) {}
+  };
+  const SET_KEY = "TaobaoFlashPure_settings",
+    POOL_KEY = "TaobaoFlashPure_kk_pool",
+    FILT_KEY = "TaobaoFlashPure_filter_cache";
+  let _cfg = null;
+
+  if (typeof $response === "undefined") {
+    return url.includes("/tbpure/") ? settingsPage() : $done({});
+  }
+
+  let raw = $response && $response.body;
+  if (raw && typeof raw !== "string") {
+    try {
+      raw = new TextDecoder("utf-8").decode(raw);
+    } catch (_) {
+      return $done({});
+    }
+  }
+  if (typeof raw !== "string" || raw.length < 10) return $done({});
+
+  const del = (o, keys) => {
+    let hit = false;
+    if (o && typeof o === "object") {
+      for (const k of keys)
+        if (k in o && o[k] != null) {
+          delete o[k];
+          hit = true;
+        }
+    }
+    return hit;
+  };
+  const filt = (o, k, keep) => {
+    const a = o && o[k];
+    if (!Array.isArray(a)) return false;
+    const b = a.filter(keep);
+    if (b.length === a.length) return false;
+    o[k] = b;
+    return true;
+  };
+  const hasAny = (s, arr) => {
+    for (let i = 0; i < arr.length; i++)
+      if (s.includes(arr[i])) return true;
+    return false;
+  };
+
+  function getCfg() {
+    if (_cfg) return _cfg;
+    const c = {
+      kk_mode: "default",
+      kk_list: []
+    };
+    try {
+      const rawS = rStore(SET_KEY);
+      if (rawS) {
+        const sv = JSON.parse(rawS);
+        if (sv && (sv.kk_mode === "default" || sv.kk_mode === "none" || sv.kk_mode === "custom")) {
+          c.kk_mode = sv.kk_mode;
+          c.kk_list = Array.isArray(sv.kk_list) ? sv.kk_list.map((x) => String(x || "").trim()).filter(Boolean) : [];
+          if (c.kk_mode === "custom" && !c.kk_list.length) c.kk_mode = "none";
+        }
+      }
+    } catch (_) {}
+    return (_cfg = c);
+  }
+
+  function getBuiltinKk() {
+    const WX = "wh_weex=true&weex_mode=dom",
+      IMM = "&tms_force=true&_wx_statusbar_hidden=true&wx_navbar_hidden=true&disableNav=YES&status_bar_transparent=true";
+    const img = (id) => "https://nr-op.elemecdn.com/image/mussel-" + id + ".png";
+    const web = (u, ex) => "eleme://web?target_name=&navType=0&animation_type=1&title=&navColor=&url=" + encodeURIComponent(u) + (ex || "");
+    const ch = (col, spm, t, aid, cid, bc) =>
+      "eleme://wm_channel?globe_theme_color=" + col + "&theme_color=" + col + "&structure_type=1&title_bar_image_width=87&target_name=&spmB=" + spm +
+      "&navType=0&animation_type=1&title=" + encodeURIComponent(t) + "&theme_type=1&activityId=" + aid + "&category_id=" + cid +
+      "&entryName=" + encodeURIComponent(t) + "&navColor=&bizCode=" + encodeURIComponent(bc);
+    const nr = (tp) => "https://tb.ele.me/app/elenr/et-channel/home-eleme?" + WX + "&isIndependent=true" + IMM + "&iconBizType=" + tp;
+    return [{
+        title: "美食外卖",
+        herfUrl: img("1764730675612514"),
+        actionUrl: web("https://tb.ele.me/app/TBTakeout/et-scene-site/home?" + WX + IMM + "&isTab=false&iconBizType=meishi_channel&isIndependent=true&skiplocation=true")
+      },
+      {
+        title: "超市便利",
+        herfUrl: img("176472973261268"),
+        actionUrl: web("https://tb.ele.me/app/elenr/channel/uchannel?" + WX + "&_awlays_show_loading=false&_ms_immersive_container=true&wx_use_layoutng=true&page_name=supermarket&lifecycle=retail&componentCode=retail_supermarket_first_async&sceneCode=ELEME_RETAIL_SUPERMARKET_H5&_use_data_prefetch_=true&isInnerPage=false&from=kingkong")
+      },
+      {
+        title: "看病买药",
+        herfUrl: img("1770277608881304"),
+        actionUrl: "eleme://weex_page?weex_tpl=" + encodeURIComponent("https://tb.ele.me/app/elenr/health/health-channel?" + WX + "&show_bottom_tab=1") + "&lifecycle=retail&wx_use_layoutng=true&target_name=&page_name=ehealth-channel&navType=0&animation_type=1&title=&navColor="
+      },
+      {
+        title: "水果买菜",
+        herfUrl: img("1795070522285280"),
+        actionUrl: web(nr("nt_vb"))
+      },
+      {
+        title: "鲜花礼品",
+        herfUrl: img("1777540001309721"),
+        actionUrl: web(nr("nt_fw"))
+      },
+      {
+        title: "甜品饮品",
+        bizCode: "DJCY#2",
+        herfUrl: img("1721634164543223"),
+        actionUrl: ch("ff5773", "DessertDrinks", "甜品饮品", 2110048, 3110247, "DJCY#2")
+      },
+      {
+        title: "奶茶果汁",
+        bizCode: "DJCY#27",
+        herfUrl: img("1692777453010751"),
+        actionUrl: ch("009efe", "MilkTeaJuice", "奶茶果汁", 2110049, 3110255, "DJCY#27")
+      },
+      {
+        title: "汉堡西餐",
+        bizCode: "DJCY#4",
+        herfUrl: img("170062206923147"),
+        actionUrl: ch("009efe", "HamburgerWestFood", "汉堡西餐", 2110050, 3110256, "DJCY#4")
+      },
+      {
+        title: "炸卤小吃",
+        bizCode: "DJCY#10",
+        herfUrl: img("1700621140035491"),
+        actionUrl: ch("009efe", "LittleEat", "炸卤小吃", 2110051, 3110262, "DJCY#10")
+      },
+      {
+        title: "咖啡馆",
+        bizCode: "DJCY#21",
+        herfUrl: img("170062381737457"),
+        actionUrl: ch("009efe", "Coffee", "咖啡馆", 2110055, 3110287, "DJCY#21")
+      },
+      {
+        title: "跑腿",
+        bizCode: "WL#1",
+        herfUrl: img("1764902657139683"),
+        actionUrl: "eleme://miniapp?url=" + encodeURIComponent("https://m.duanqu.com?_ariver_appid=2021001139691483&query=entrance%3Dnewguide") + "&bizCode=WL%231"
+      },
+      {
+        title: "校园食堂",
+        bizCode: "XYST#1",
+        herfUrl: img("1792064219399946"),
+        actionUrl: web("https://tb.ele.me/wow/alsc/mod/7f3b7a9e3297365cd33aa5b2", "&bizCode=XYST%231")
+      },
+      {
+        title: "学生福利",
+        bizCode: "XSFL#99",
+        herfUrl: img("1770197642409705"),
+        actionUrl: web("https://tb.ele.me/app/alsc-user-growth/alsc-student-discount/?pha=true", "&bizCode=XSFL%2399")
+      },
+      {
+        title: "天天红包",
+        bizCode: "GN#1",
+        herfUrl: img("1765299656442511"),
+        actionUrl: web("https://tb.ele.me/app/conch-page/eat-coupon-center/home?" + WX + "&wx_use_layoutng=true&_wx_statusbar_hidden=true&wx_navbar_hidden=true&disableNav=YES&status_bar_transparent=true&sceneCode=ET_RIGHTS_CENTER&from=jgw&page_name=eat-coupon-center", "&bizCode=GN%231")
+      },
+      {
+        title: "爆品团",
+        bizCode: "YH#2",
+        herfUrl: img("1785834908467833"),
+        actionUrl: web("https://tb.ele.me/app/TBTakeout/et-pintuan/groupBuy?" + WX + IMM + "&forceThemis=true&weex_force_tms=true&hideNavbar=1&wx_navbar_transparent=true&ptScene=taobao_et_venue&ptChannel=kingkong", "&bizCode=YH%232")
+      },
+      {
+        title: "全部",
+        bizCode: "quanbu",
+        herfUrl: "https://cube.elemecdn.com/9/3a/c397c2c1967a3dc702e091686c2aepng.png",
+        actionUrl: "eleme://weex_page?weex_tpl=" + encodeURIComponent("https://tb.ele.me/app/mini-foundation/kingkongeditpage/kingkongeditpage?" + WX) + "&page_name=kingkongeditpage&sourceFrom=homepage&revisionAbCode=true"
+      }
+    ];
+  }
+
+  const KK_DROP = new Set(["0元领水果", "免费领水果", "天天抽奖", "天天赚现金", "天天夺宝", "赚吃货豆", "借钱", "信用卡", "数字藏品", "先享后付", "下单返"]);
+  const isDropKk = (n, bc) => KK_DROP.has(n) || bc.startsWith("JR#") || bc === "XXHF#1" || bc === "YH#1" || bc === "YH#4" || bc === "YH#7" || bc === "YH#9";
+
+  if (url.includes("expired-exp-config.json")) {
+    if (!hasAny(raw, ["globalTriggerEngine", "eleme_global_trigger_jgs_popup_template", "home_recommendList_refreshEnable_tianjiang"])) return $done({});
+    const next = raw
+      .replace(/"globalTriggerEngine"\s*:\s*"(?:\\.|[^"\\])*"/g, '"globalTriggerEngine":"{}"')
+      .replace(/"eleme_global_trigger_jgs_popup_template\\":\\"1\\"/g, '"eleme_global_trigger_jgs_popup_template\\":\\"0\\"')
+      .replace(/"home_recommendList_refreshEnable_tianjiang"\s*:\s*"(?:\\.|[^"\\])*"/g, '"home_recommendList_refreshEnable_tianjiang":"{\\"enable\\":\\"0\\"}"');
+    if (next === raw) return $done({});
+    const outH = Object.assign({}, $response.headers || {});
+    for (const hk of Object.keys(outH))
+      if (/^(?:content-length|etag|content-md5|x-oss-hash-crc64ecma|last-modified)$/i.test(hk)) delete outH[hk];
+    return $done({
+      headers: outH,
+      body: next
+    });
+  }
+
+  if (url.includes("notify.querymisthomecenterbyuserid")) {
+    if (!raw.includes('"activityMsgUnReadCount"')) return $done({});
+    const next = raw.replace(/"activityMsgUnReadCount"\s*:\s*"[1-9]\d*"/g, '"activityMsgUnReadCount":"0"');
+    return next !== raw ? $done({
+      body: next
+    }) : $done({});
+  }
+
+  if (url.includes("notify.msgcenterfirstpageinfo") || url.includes("notify.msgcentersecondpageinfo")) {
+    if (!hasAny(raw, ['"marketBanner"', '"热门活动"', '"accountId":349', '"subjectId":"130321"', '红包助手'])) return $done({});
+    const obj = JSON.parse(raw),
+      d = obj && obj.data;
+    if (!d || typeof d !== "object") return $done({});
+    let ch = del(d, ["marketBanner"]);
+    if (Array.isArray(d.exposureMsgAccountInfoList) && d.exposureMsgAccountInfoList.length) {
+      d.exposureMsgAccountInfoList = [];
+      ch = true;
+    }
+    if (filt(d, "notifyMsgs", (m) => m && m.accountName !== "热门活动" && String(m.accountId || "") !== "349" && String(m.subjectId || "") !== "130321")) ch = true;
+    // v7：「红包助手」（「xx 元红包已到账」那类）从平台消息和消息中心列表里去掉，不管它在哪个列表字段里
+    const isHb = (m) => !!m && typeof m === "object" && [m.accountName, m.name, m.nickName, m.title && m.accountId != null ? m.title : null].some((v) => v === "红包助手");
+    const dropHb = (o, depth) => {
+      if (!o || typeof o !== "object" || depth > 6) return;
+      for (const k of Object.keys(o)) {
+        const v = o[k];
+        if (Array.isArray(v)) {
+          const kept = v.filter((m) => !isHb(m));
+          if (kept.length !== v.length) {
+            o[k] = kept;
+            ch = true;
+          }
+          for (const m of o[k]) dropHb(m, depth + 1);
+        } else if (v && typeof v === "object") dropHb(v, depth + 1);
+      }
+    };
+    if (raw.includes("红包助手")) dropHb(d, 0);
+    return ch ? $done({
+      body: JSON.stringify(obj)
+    }) : $done({});
+  }
+
+  if (url.includes("alsc-config.ele.me/api/config/app/route")) {
+    const NS = ["popupWindow_globalConfig", "et_home_return", "ios_extlink_page", "extlink_page", "bootup_screen_config", "eleme_splash_config", "eleme_tabbar", "ele_tab_container", "eleme_iOS_H3", "lmagex_prepush_config_home", "lmagex_prepush_config"];
+    if (!hasAny(raw, NS)) return $done({});
+    const obj = JSON.parse(raw),
+      DROP_NS = new Set(NS);
+    if (!obj || !obj.data || !filt(obj.data, "allNamespaces", (it) => !DROP_NS.has(String((it && it.namespace) || "")))) return $done({});
+    const outH = Object.assign({}, $response.headers || {});
+    for (const hk of Object.keys(outH))
+      if (/^(?:content-length|etag)$/i.test(hk)) delete outH[hk];
+    return $done({
+      headers: outH,
+      body: JSON.stringify(obj)
+    });
+  }
+
+  if (url.includes("pizzaservice.getresourcesdata")) {
+    if (!raw.includes("retail_bottom_tab")) return $done({});
+    const obj = JSON.parse(raw),
+      inner = obj && obj.data && obj.data.data;
+    if (!inner || !filt(inner, "retail_bottom_tab", (t) => {
+        if (!t || typeof t !== "object") return false;
+        const n = String(t.tabName || "").trim(),
+          td = t.tabData || {},
+          pt = String(td.pageTitle || "").trim();
+        return !(n === "领福利" || pt === "领福利" || td.data === "retail_welfare" || n.includes("红包") || n.includes("福利"));
+      })) return $done({});
+    return $done({
+      body: JSON.stringify(obj)
+    });
+  }
+
+  if (url.includes("upp.tbet.send")) {
+    if (!(url.includes("_POP") || raw.includes("popupWindow") || raw.includes("ALSC_ELEPOPUP"))) return $done({});
+    const obj = JSON.parse(raw);
+    if (obj && obj.data && obj.data.resultObj && Object.keys(obj.data.resultObj).length) {
+      obj.data.resultObj = {};
+      obj.data.canRetry = false;
+      return $done({
+        body: JSON.stringify(obj)
+      });
+    }
+    return $done({});
+  }
+
+  if (url.includes("rights.page.recall") || url.includes("rights.component.recall")) {
+    const obj = JSON.parse(raw),
+      inner = obj && obj.data && obj.data.data;
+    if (!inner || typeof inner !== "object") return $done({});
+    const KEEP = new Set(["emod-eat-coupon-center-get-coupon", "emod-coupon-center-coupon-list"]);
+    let ch = false;
+    const tgt = url.includes("rights.page.recall") ? inner.componentListRecallResult : inner;
+    if (tgt && Array.isArray(tgt.componentData)) {
+      const kept = [],
+        ids = [];
+      for (const c of tgt.componentData) {
+        if (c && KEEP.has(String(c.componentName || ""))) {
+          const arr = c.componentName === "emod-eat-coupon-center-get-coupon" && c.resourceRecallDataMap && c.resourceRecallDataMap.item && c.resourceRecallDataMap.item.data;
+          if (Array.isArray(arr))
+            for (const e of arr) {
+              const rc = e && e.ET_RIGHTS_CENTER_PAGE && e.ET_RIGHTS_CENTER_PAGE.RC_RED_PACKET_DAILY_RIGHTS_CENTER;
+              if (del(rc, ["skuSellResult"])) ch = true;
+            }
+          kept.push(c);
+          if (c.spComponentId) ids.push(String(c.spComponentId));
+        } else ch = true;
+      }
+      if (kept.length !== tgt.componentData.length) {
+        tgt.componentData = kept;
+        if (url.includes("rights.page.recall")) {
+          if (Array.isArray(inner.recalledComponentIdList)) inner.recalledComponentIdList = ids;
+          inner.hasMoreComponents = false;
+        }
+        ch = true;
+      }
+    }
+    return ch ? $done({
+      body: JSON.stringify(obj)
+    }) : $done({});
+  }
+
+  if (url.includes("kingkong.querykingkongs")) {
+    const obj = JSON.parse(raw),
+      inner = obj && obj.data && obj.data.data;
+    return inner && filt(inner, "kingkongs", (it) => !isDropKk(String((it && (it.name || it.title)) || "").trim(), String((it && it.bizCode) || ""))) ?
+      $done({
+        body: JSON.stringify(obj)
+      }) : $done({});
+  }
+
+  if (url.includes("homepagev")) {
+    if (url.includes("collection.homepagev2") && !hasAny(raw, [
+        "main_kingkong_serverless_v2", "adShopExt", '"isAd":true', '"isAd":"true"', '"reason":"广告"',
+        '"bizCode":"banner"', '"cardType":"banner"', '"bizCode":"restaurant_', '"bizCode":"ele_smart_ui_ad_',
+        '"bizCode":"ele_smart_ui_creative_', '"bizCode":"coupons_plus_ad', '"bizCode":"retail_creative_ad',
+        '"bizCode":"cell_hot_pot_lover_ad'
+      ])) return $done({});
+    const cfg = getCfg(),
+      isStatic = url.includes(".static"),
+      isCol = url.includes("collection.");
+    const obj = JSON.parse(raw),
+      pd = obj && obj.data;
+    if (!pd || typeof pd !== "object") return $done({});
+    const dm = pd.data && typeof pd.data === "object" ? pd.data : null;
+    let ch = false;
+    const DROP = new Set([
+      "suspension_template", "homepage_floating_template", "anonymous_float_template", "flexible_jgs_float",
+      "flexible_jgs_float_popup", "home_float_redpacket_v1", "tab_guide_v1", "homepage_shake_action",
+      "magnetic_1t2_template_cdp", "sync_magnetic_template", "home_secondFloor_guide_template",
+      "home_navigation_atmosphere", "home_sceneCard_container_v3", "home_sceneCardV3_timelinerefresh",
+      "homepage_redpackage_use_banner_v1"
+    ]);
+    if (pd.structure && filt(pd.structure, "root", (n) => !DROP.has(String((n && n.code) || "")))) ch = true;
+    if (dm && del(dm, DROP)) ch = true;
+
+    if (dm && !isCol) {
+      if (!isStatic && cfg.kk_mode === "none" && dm.page_filter_recommend_mist && dm.page_filter_recommend_mist.fields) {
+        wStore(JSON.stringify(dm.page_filter_recommend_mist), FILT_KEY);
+      } else if (isStatic && (!dm.page_filter_recommend_mist || !dm.page_filter_recommend_mist.fields)) {
+        try {
+          const fc = rStore(FILT_KEY);
+          if (fc) {
+            const parsedFc = JSON.parse(fc);
+            if (parsedFc && parsedFc.fields) {
+              dm.page_filter_recommend_mist = parsedFc;
+              ch = true;
+            }
+          }
+        } catch (_) {}
+      }
+    }
+
+    const hw = dm && dm.home_hotplace_words && dm.home_hotplace_words.fields;
+    if (hw) {
+      for (const k of ["homeBgTextList", "homeHotTextList", "bgWordsCands", "homeCornerHotTextList"]) {
+        if (Array.isArray(hw[k]) && hw[k].length) {
+          hw[k] = [];
+          ch = true;
+        }
+      }
+      if (hw.extras && hw.extras.abConfigs && hw.extras.abConfigs.refreshSwitchPageHome) {
+        hw.extras.abConfigs.refreshSwitchPageHome = false;
+        ch = true;
+      }
+    }
+
+    const mkComp = dm && dm.main_kingkong_serverless_v2;
+    const mk = mkComp && mkComp.fields;
+    if (mk) {
+      const stripB = (it) => {
+        let h = del(it, ["alsc_ad_infos", "cdpFeedBackCode", "cdpFeedBackId", "label", "labelObjectId", "labelImgUrl", "labelImgUrlV2", "labelStyleInfo", "iconTag", "bubble", "superscript", "cornerMark", "badge"]);
+        if (it.empty) {
+          delete it.empty;
+          h = true;
+        }
+        if (it.isNeedCDPFeedBack === true || it.isNeedCDPFeedBack === "true") {
+          it.isNeedCDPFeedBack = false;
+          h = true;
+        }
+        return h;
+      };
+      const rawS = Array.isArray(mk.staticKingKong) ? mk.staticKingKong : [];
+      const rawD = Array.isArray(mk.dynamicKingKong) ? mk.dynamicKingKong : [];
+      let pool = [];
+      try {
+        const pr = rStore(POOL_KEY);
+        if (pr) pool = JSON.parse(pr);
+      } catch (_) {
+        pool = [];
+      }
+      const pMap = new Map();
+      for (const b of getBuiltinKk()) pMap.set(b.title, b);
+      if (Array.isArray(pool))
+        for (const p of pool)
+          if (p && p.title) pMap.set(String(p.title).trim(), p);
+      let dirty = false;
+      for (const it of rawS.concat(rawD)) {
+        if (!it || typeof it !== "object") continue;
+        const t = String(it.title || it.entryName || it.name || "").trim();
+        if (!t || isDropKk(t, String(it.bizCode || "")) || !it.herfUrl || !it.actionUrl) continue;
+        const pv = pMap.get(t);
+        if (!pv || pv.actionUrl !== it.actionUrl || pv.herfUrl !== it.herfUrl) {
+          pMap.set(t, {
+            title: t,
+            actionUrl: it.actionUrl,
+            herfUrl: it.herfUrl,
+            bizCode: it.bizCode,
+            id: it.id,
+            categoryId: it.categoryId,
+            categoryName: it.categoryName,
+            supportBiz: false,
+            isNeedCDPFeedBack: false
+          });
+          dirty = true;
+        }
+      }
+      if (dirty) wStore(JSON.stringify(Array.from(pMap.values()).slice(0, 32)), POOL_KEY);
+
+      const hideKk = () => {
+        if (isStatic) {
+          if (pd.structure) filt(pd.structure, "root", (n) => String((n && n.code) || "") !== "main_kingkong_serverless_v2");
+          delete dm.main_kingkong_serverless_v2;
+        } else {
+          // 空模板：首页里 sync_magnetic_template 节点用的那个（不显示任何内容），取不到就用 32 号 magnetic_combine_theme
+          let blankTid = "32";
+          if (pd.structure && Array.isArray(pd.structure.root)) {
+            for (const n of pd.structure.root)
+              if (n && n.code === "sync_magnetic_template" && n.templateId) {
+                blankTid = String(n.templateId);
+                break;
+              }
+            for (const n of pd.structure.root) {
+              if (n && n.code === "main_kingkong_serverless_v2") n.templateId = blankTid;
+            }
+          }
+          if (pd.template && typeof pd.template === "object" && !pd.template[blankTid] && blankTid === "32") {
+            pd.template["32"] = {
+              md5: "f1511e9ee168c4c0eb061960d49ebf9c",
+              name: "magnetic_combine_theme",
+              templateId: "32",
+              type: "mist",
+              url: "https://nr-op.elemecdn.com/eleme/transformer/templates/dcb2725c8ca9022300b8f9d2cf75fca5_magnetic_combine_theme.mist",
+              version: 100
+            };
+          }
+          mk.staticKingKong = [];
+          mk.dynamicKingKong = [];
+          mk.kingkongErrorObj = {
+            errorCodes: [],
+            needUseClientCache: "false"
+          };
+          if (!mkComp.props || typeof mkComp.props !== "object") mkComp.props = {};
+          mkComp.props.isOpenAb = true;
+          mkComp.props.isNoDataFilter = true;
+          mkComp.props.abPlatformType = mkComp.props.abPlatformType || "jarvis";
+          if (!mkComp.props.abInfo || !String(mkComp.props.abInfo).includes("690780")) {
+            mkComp.props.abInfo = '[{"expPrimaryId":690780,"expDefaultValue":"对照组","expDefaultId":2188788,"expPlatform":"victoria","expName":"24年金刚位改版实验","victoriaScene":{"sceneId":60,"moduleId":90004,"sceneName":null},"shuntIdType":"user_id","expBucketConfigs":[{"expBucketName":"对照组","expBucketId":2188788,"expBucketAction":"hide"},{"expBucketName":"AA组","expBucketId":2188796,"expBucketAction":"hide"},{"expBucketName":"实验组","expBucketId":2188804,"expBucketAction":"default"}]}]';
+          }
+          if (!pd.ext || typeof pd.ext !== "object") pd.ext = {};
+          const hideBucket = {
+            expBucketId: 2188788,
+            expBucketName: "对照组",
+            expBucketParams: '{"bucket_690780":"0","VICTORIA_AUTO_CLOSE_REPORT_SWITCH":"true"}',
+            expId: "690780",
+            expPlatform: "victoria",
+            expPrimaryId: "690780"
+          };
+          if (!pd.ext.ab_decision_result || typeof pd.ext.ab_decision_result !== "object") pd.ext.ab_decision_result = {};
+          if (!pd.ext.jarvis_ab_decision_result || typeof pd.ext.jarvis_ab_decision_result !== "object") pd.ext.jarvis_ab_decision_result = {};
+          pd.ext.ab_decision_result["690780"] = hideBucket;
+          pd.ext.jarvis_ab_decision_result["690780"] = hideBucket;
+        }
+        ch = true;
+      };
+
+      if (cfg.kk_mode === "none") {
+        hideKk();
+      } else if (cfg.kk_mode === "custom") {
+        const ALIAS = {
+          "买药": "看病买药",
+          "买菜": "水果买菜",
+          "鲜花": "鲜花礼品",
+          "水果鲜花": "鲜花礼品",
+          "天天爆红包": "天天红包",
+          "红包": "天天红包",
+          "更多": "全部"
+        };
+        const lMap = new Map();
+        for (const it of rawS.concat(rawD)) {
+          if (!it || typeof it !== "object") continue;
+          const t = String(it.title || it.entryName || it.name || "").trim();
+          if (t && !lMap.has(t)) {
+            const cp = Object.assign({}, it, {
+              title: t
+            });
+            stripB(cp);
+            lMap.set(t, cp);
+          }
+        }
+        const picked = [],
+          used = new Set();
+        for (const rn of cfg.kk_list) {
+          const tgt = ALIAS[rn] || rn,
+            cand = lMap.get(rn) || lMap.get(tgt) || pMap.get(rn) || pMap.get(tgt);
+          if (cand && !used.has(cand.title)) {
+            used.add(cand.title);
+            picked.push(Object.assign({}, cand));
+          }
+        }
+        if (!picked.length) {
+          hideKk();
+        } else {
+          mk.staticKingKong = picked.slice(0, 5).map((x) => Object.assign(x, {
+            type: "statickingkong"
+          }));
+          mk.dynamicKingKong = picked.slice(5, 20).map((x) => Object.assign(x, {
+            type: "dynamickingkong"
+          }));
+          mk.kingkongErrorObj = {
+            errorCodes: [],
+            needUseClientCache: "false"
+          };
+          ch = true;
+        }
+      } else {
+        const ns = [],
+          nd = [];
+        for (const it of rawS)
+          if (it && typeof it === "object") {
+            if (stripB(it)) ch = true;
+            ns.push(it);
+          }
+        for (const it of rawD) {
+          if (!it || typeof it !== "object") continue;
+          if (isDropKk(String(it.title || it.entryName || it.name || "").trim(), String(it.bizCode || ""))) {
+            ch = true;
+            continue;
+          }
+          if (stripB(it)) ch = true;
+          nd.push(it);
+        }
+        mk.staticKingKong = ns;
+        mk.dynamicKingKong = nd;
+        if (mk.kingkongErrorObj && mk.kingkongErrorObj.needUseClientCache !== "false") {
+          mk.kingkongErrorObj.needUseClientCache = "false";
+          ch = true;
+        }
+      }
+    }
+
+    const AD_RE = /(?:^banner$|_ad_(?:1tn|cell|magex)|ad_carousel|puzzle_ad|brand_1tN|coupons_plus_ad|creative_erect_ad|creative_extra_ad|newretail_ad|hot_pot_lover_ad)/i;
+    const isAd = (it) => {
+      if (!it || typeof it !== "object") return false;
+      const bc = String(it.bizCode || ""),
+        f = it.fields,
+        ct = String((f && f.cardType) || "");
+      if (bc === "banner" || ct === "banner" || AD_RE.test(bc) || AD_RE.test(ct)) return true;
+      const r = f && f.restaurant;
+      if (!r || typeof r !== "object") return false;
+      const ae = r.adShopExt,
+        rc = r.recommend,
+        ai = r.adInfo;
+      return !!((ae && (ae.isAd === true || ae.isAd === "true" || ae.expo || ae.o2o)) ||
+        (rc && (rc.isAd === true || rc.isAd === "true" || rc.reason === "广告")) ||
+        (ai && (ai.isAd === true || ai.isAd === "true")));
+    };
+    if (dm)
+      for (const k of Object.keys(dm))
+        if (dm[k] && dm[k].fields && filt(dm[k].fields, "items", (it) => !isAd(it))) ch = true;
+    return ch ? $done({
+      body: JSON.stringify(obj)
+    }) : $done({});
+  }
+
+  if (url.includes("personal.queryminecenter")) {
+    const obj = JSON.parse(raw),
+      pd = obj && obj.data;
+    if (!pd || typeof pd !== "object") return $done({});
+    const dm = pd.data && typeof pd.data === "object" ? pd.data : null;
+    let ch = false;
+    const MINE_DROP = new Set([
+      "personal_my_wallet", "eleme_personal_my_wallet", "eleme_person_new_feedlist", "new_eleme_personal_feed_list",
+      "eleme_personal_feed_header", "eleme_personal_activties_compoent", "eleme_personal_game_center_ab",
+      "eleme_personal_game_center", "personal_system_notice", "new_personal_page_background", "eleme_personal_my_shops_guide"
+    ]);
+    if (pd.structure && filt(pd.structure, "root", (n) => !MINE_DROP.has(String((n && n.code) || "")))) ch = true;
+    if (dm) {
+      if (del(dm, MINE_DROP)) ch = true;
+      for (const uk of ["eleme_personal_user_information_body_vic", "new_personal_user_information_float"]) {
+        const uc = dm[uk];
+        if (uc && uc.fields) {
+          if (del(uc.fields, ["vipRankInfo", "bodyBgIcon", "floatBgIcon", "smallBodyBgIcon"])) ch = true;
+          if (uc.props && uc.props.supportSkin === "true") {
+            uc.props.supportSkin = "false";
+            ch = true;
+          }
+        }
+      }
+      const rc = dm.three_eleme_personal_rights_compoent && dm.three_eleme_personal_rights_compoent.fields;
+      if (rc && Array.isArray(rc.items)) {
+        for (const it of rc.items)
+          if (it) {
+            if (del(it, ["badge", "cdpLogExtInfo", "cdpLogExtInfos"])) ch = true;
+            if (it.bizType === "vipCard" && typeof it.subTitle === "string" && it.subTitle.includes("购卡")) {
+              it.subTitle = "";
+              ch = true;
+            }
+          }
+      }
+      const mf = dm.personal_more_recommand && dm.personal_more_recommand.fields;
+      if (mf && typeof mf === "object") {
+        const DROP_M = new Set(["下单返", "天天赚现金", "天天夺宝", "天天抽奖", "免费领水果", "0元领水果", "邀友跑单", "合作开店", "先享后付", "小饿评审", "碳账户", "我的公益", "借钱", "信用卡"]);
+        const mkSet = (pos) => ({
+          bizId: "tbpure_settings",
+          entry: false,
+          needLogin: "0",
+          position: pos,
+          title: "去广告设置",
+          image: "https://nr-op.elemecdn.com/image/mussel-1776429866260677.png",
+          jumpUrl: "eleme://web?target_name=&navType=0&animation_type=1&title=%E5%8E%BB%E5%B9%BF%E5%91%8A%E8%AE%BE%E7%BD%AE&navColor=&url=https%3A%2F%2Fshopping.ele.me%2Ftbpure%2Fsettings"
+        });
+        if (Array.isArray(mf.items)) {
+          const kept = mf.items.filter((it) => it && it.title !== "去广告设置" && !DROP_M.has(String(it.title || "").trim()));
+          for (const it of kept) del(it, ["badge", "cdpLogExtInfo", "cdpLogExtInfos"]);
+          kept.unshift(mkSet(1));
+          kept.forEach((it, idx) => {
+            it.position = idx + 1;
+          });
+          mf.items = kept;
+          ch = true;
+        }
+        if (Array.isArray(mf.allFunctions)) {
+          const groups = [];
+          for (const g of mf.allFunctions) {
+            if (!g || typeof g !== "object") continue;
+            const gt = String(g.title || "").trim();
+            if (gt === "活动中心" || gt === "互动娱乐" || gt === "为你推荐") {
+              ch = true;
+              continue;
+            }
+            if (Array.isArray(g.items)) {
+              const ci = g.items.filter((it) => {
+                const t = String((it && it.title) || "").trim();
+                if (!t || t === "去广告设置" || DROP_M.has(t)) return false;
+                del(it, ["badge", "cdpLogExtInfo", "cdpLogExtInfos"]);
+                return true;
+              });
+              if (!groups.length) ci.unshift(mkSet(1));
+              if (ci.length) {
+                g.items = ci;
+                groups.push(g);
+              }
+            }
+          }
+          let pos = 1;
+          for (const g of groups)
+            for (const it of g.items || []) it.position = pos++;
+          mf.allFunctions = groups;
+          ch = true;
+        }
+      }
+    }
+    return ch ? $done({
+      body: JSON.stringify(obj)
+    }) : $done({});
+  }
+
+  if (url.includes("abtest.app.query")) {
+    if (!hasAny(raw, ["GlobalCartsFeeds", "popShow", "ASTRA_POP_TIMES", "浮层"])) return $done({});
+    const obj = JSON.parse(raw),
+      scenes = obj && obj.data && Array.isArray(obj.data.abScenes) ? obj.data.abScenes : null;
+    if (!scenes) return $done({});
+    let ch = false;
+    for (const sc of scenes) {
+      if (!sc || !Array.isArray(sc.abExperiments)) continue;
+      if (sc.sceneCode === "ELEME_HOME_PAGE" && filt(sc, "abExperiments", (e) => {
+          const bv = String((e && e.bucketValue) || ""),
+            bn = String((e && e.bucketName) || "");
+          return !(bv.includes("popShow") || bv.includes("ASTRA_POP_TIMES") || bn.includes("浮层"));
+        })) ch = true;
+      for (const exp of sc.abExperiments) {
+        if (exp && exp.experimentCode === "GlobalCartsFeeds" && exp.bucketValue !== '{"enable":"0"}') {
+          exp.bucketValue = '{"enable":"0"}';
+          ch = true;
+        }
+      }
+    }
+    return ch ? $done({
+      body: JSON.stringify(obj)
+    }) : $done({});
+  }
+
+  if (url.includes("trade.query.bag")) {
+    // 跳过仅在 container.data 模板清单里带 alscCart_oftenBuy_shop 的干净空购物车，仅当真实结构/节点含常买或推荐时解析
+    const OB_MARKERS = ["alscCart_oftenBuy_shop_", "alscCart_oftenBuy_title_", '"tag":"alscCart_oftenBuy', "oftenBuyData", "oftenBuyList", "oftenBuyShops", "frequent_buy", "frequentBuy", "changmai", "GlobalCartsFeeds", "global_carts_feeds", "cart_feeds", "cartFeeds", "cart_recommend", "recommend_shop", "recommendShops", "empty_recommend", "我常买", "常购门店", "isOftenBuy"];
+    if (!hasAny(raw, OB_MARKERS)) return $done({});
+    const OB_RE = /(?:often_?buy|frequent_?buy|changmai|global_carts_feeds|cart_feeds|cart_recommend|recommend_shop|empty_recommend)/i;
+    const obj = JSON.parse(raw),
+      bag = obj && obj.data;
+    if (!bag || typeof bag !== "object") return $done({});
+    const dm = bag.data && typeof bag.data === "object" ? bag.data : {};
+    const tplIds = new Set();
+    if (bag.template && typeof bag.template === "object") {
+      for (const [tid, tpl] of Object.entries(bag.template))
+        if (OB_RE.test(`${tid} ${(tpl && tpl.name) || ""} ${(tpl && tpl.url) || ""}`)) tplIds.add(String(tid));
+    }
+    if (bag.container && Array.isArray(bag.container.data)) {
+      for (const c of bag.container.data)
+        if (c && OB_RE.test(`${c.name || ""} ${c.url || ""}`)) {
+          if (c.name) tplIds.add(String(c.name));
+          if (Array.isArray(c.type))
+            for (const t of c.type) tplIds.add(String(t));
+        }
+    }
+    const isOb = (k, comp, meta) => {
+      if (OB_RE.test(String(k || ""))) return true;
+      if (meta && (OB_RE.test(String(meta.code || "")) || (meta.templateId && tplIds.has(String(meta.templateId))))) return true;
+      if (!comp || typeof comp !== "object") return false;
+      if (OB_RE.test(`${comp.tag || ""} ${comp.type || ""} ${comp.code || ""} ${comp.bizCode || ""} ${comp.containerType || ""}`) || (comp.type && tplIds.has(String(comp.type)))) return true;
+      const f = comp.fields;
+      return !!(f && (String(f.title || f.headTitle || f.mainTitle || "").trim() === "我常买" || String(f.subTitle || f.subtitle || f.desc || f.tips || "").includes("常购门店") || f.oftenBuy || f.oftenbuy || f.isOftenBuy === true || f.isOftenBuy === "true"));
+    };
+    let ch = del(bag, ["oftenBuy", "oftenbuy", "oftenBuyData", "oftenBuyList", "oftenBuyShops", "cartFeeds", "recommendShops"]);
+    const st = bag.hierarchy && bag.hierarchy.structure;
+    if (st && typeof st === "object") {
+      const drop = new Set();
+      const walk = (rk) => {
+        if (!drop.has(rk)) {
+          drop.add(rk);
+          if (Array.isArray(st[rk]))
+            for (const k of st[rk]) walk(String(k));
+        }
+      };
+      for (const k of Object.keys(dm))
+        if (isOb(k, dm[k], null)) walk(k);
+      for (const [pk, kids] of Object.entries(st)) {
+        if (OB_RE.test(pk)) {
+          walk(pk);
+          continue;
+        }
+        if (Array.isArray(kids))
+          for (const k of kids)
+            if (isOb(String(k), dm[String(k)], null)) walk(String(k));
+      }
+      if (drop.size) {
+        for (const pk of Object.keys(st)) {
+          if (drop.has(pk)) {
+            delete st[pk];
+            ch = true;
+          } else if (filt(st, pk, (k) => !drop.has(String(k)))) ch = true;
+        }
+        if (del(dm, drop)) ch = true;
+      }
+    }
+    if (bag.structure && filt(bag.structure, "root", (n) => {
+        const c = String((n && n.code) || "");
+        if (isOb(c, dm[c], n)) {
+          if (c) delete dm[c];
+          return false;
+        }
+        return true;
+      })) ch = true;
+    return ch ? $done({
+      body: JSON.stringify(obj)
+    }) : $done({});
+  }
+
+  return $done({});
+
+  function settingsPage() {
+    const reply = (status, type, b) => $done({
+      response: {
+        status,
+        headers: {
+          "Content-Type": type,
+          "Cache-Control": "no-store"
+        },
+        body: b
+      }
+    });
+    if (/\/tbpure\/reset/.test(url)) {
+      wStore("", SET_KEY);
+      return reply(200, "application/json; charset=utf-8", '{"ok":true}');
+    }
+    if (/\/tbpure\/save/.test(url)) {
+      let rawP = "";
+      const qm = url.match(/[?&]d=([^&#]+)/);
+      if (qm && qm[1]) {
+        try {
+          rawP = decodeURIComponent(qm[1]);
+        } catch (_) {}
+      }
+      if (!rawP && $request && typeof $request.body === "string") rawP = $request.body;
+      let inc;
+      try {
+        inc = JSON.parse(rawP || "{}");
+      } catch (_) {
+        return reply(400, "application/json; charset=utf-8", '{"ok":false}');
+      }
+      const mode = inc.kk_mode === "none" || inc.kk_mode === "custom" ? inc.kk_mode : "default";
+      const list = Array.isArray(inc.kk_list) ? Array.from(new Set(inc.kk_list.map((x) => String(x || "").trim()).filter(Boolean))) : [];
+      wStore(JSON.stringify({
+        kk_mode: mode === "custom" && !list.length ? "none" : mode,
+        kk_list: mode === "custom" ? list.slice(0, 20) : []
+      }), SET_KEY);
+      return reply(200, "application/json; charset=utf-8", '{"ok":true}');
+    }
+    const cfg = getCfg();
+    let pool = [];
+    try {
+      const pr = rStore(POOL_KEY);
+      if (pr) pool = JSON.parse(pr);
+    } catch (_) {
+      pool = [];
+    }
+    const names = [],
+      seen = new Set();
+    const addN = (t) => {
+      t = String(t || "").trim();
+      if (t && !seen.has(t)) {
+        seen.add(t);
+        names.push(t);
+      }
+    };
+    for (const b of getBuiltinKk()) addN(b.title);
+    if (Array.isArray(pool))
+      for (const p of pool) addN(p && p.title);
+    for (const t of cfg.kk_list) addN(t);
+    const D = JSON.stringify({
+      cur: cfg,
+      options: names
+    }).replace(/</g, "\\u003c");
+    const html = '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,maximum-scale=1,user-scalable=no,viewport-fit=cover"><title>去广告设置</title><style>' +
+      ':root{--bg:#f2f2f7;--card:#fff;--fg:#1c1c1e;--sub:#8e8e93;--line:#e5e5ea;--acc:#ff3b30;--pill:#f2f2f7;--sel:#ff6200}' +
+      '@media(prefers-color-scheme:dark){:root{--bg:#000;--card:#1c1c1e;--fg:#f2f2f7;--sub:#98989f;--line:#38383a;--pill:#2c2c2e}}' +
+      '*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}body{margin:0;background:var(--bg);color:var(--fg);font:16px -apple-system,"PingFang SC",sans-serif;padding:12px 16px calc(96px + env(safe-area-inset-bottom))}' +
+      '.sec{font-size:13px;color:var(--sub);margin:6px 4px 8px}.card{background:var(--card);border-radius:12px;overflow:hidden}' +
+      '.seg{display:flex;gap:6px;padding:12px 16px}.seg button{flex:1;height:38px;border:1px solid var(--line);border-radius:9px;background:var(--pill);color:var(--fg);font-size:14px;font-weight:500}' +
+      '.seg button.on{background:var(--sel);border-color:var(--sel);color:#fff;font-weight:600}#kkBox{padding:0 16px 14px;border-top:1px solid var(--line)}' +
+      '#modeDesc{font-size:13px;color:var(--sub);padding:0 16px 13px;line-height:1.45}#orderTip{font-size:12px;color:var(--sub);padding:10px 0 8px;line-height:1.45}.chips{display:flex;flex-wrap:wrap;gap:8px}' +
+      '.chip{padding:7px 11px;border-radius:8px;background:var(--pill);color:var(--fg);font-size:13px;border:1px solid transparent;display:inline-flex;align-items:center;gap:5px;user-select:none}' +
+      '.chip.on{background:rgba(255,98,0,.13);border-color:var(--sel);color:var(--sel);font-weight:600}.chip b{display:inline-flex;align-items:center;justify-content:center;min-width:16px;height:16px;padding:0 4px;border-radius:8px;background:var(--sel);color:#fff;font-size:11px}' +
+      '.tools{display:flex;gap:8px;margin-top:12px}.tools button{height:30px;padding:0 10px;border-radius:7px;border:1px solid var(--line);background:transparent;color:var(--sub);font-size:12px}' +
+      '.extra{width:100%;margin-top:10px;height:36px;padding:0 10px;border-radius:8px;border:1px solid var(--line);background:var(--pill);color:var(--fg);font-size:13px;outline:none}' +
+      '.bar{position:fixed;left:0;right:0;bottom:0;display:flex;gap:10px;padding:10px 16px calc(10px + env(safe-area-inset-bottom));background:var(--bg);border-top:.5px solid var(--line)}' +
+      '.bar button{flex:1;height:46px;border:0;border-radius:12px;font-size:16px;font-weight:600}.save{background:var(--acc);color:#fff}.reset{background:var(--card);color:var(--fg)}' +
+      '.note{font-size:12px;color:var(--sub);margin:10px 4px;line-height:1.5}#toast{position:fixed;left:50%;top:42%;transform:translateX(-50%);background:rgba(0,0,0,.82);color:#fff;padding:10px 18px;border-radius:10px;font-size:14px;display:none;z-index:99;white-space:nowrap}' +
+      '</style></head><body><div class="sec">首页顶部按钮</div>' +
+      '<div class="card"><div class="seg" id="seg">' +
+      '<button type="button" data-m="default">默认精简</button><button type="button" data-m="custom">自选显示</button><button type="button" data-m="none">全部去除</button>' +
+      '</div><div id="modeDesc"></div><div id="kkBox" style="display:none"><div id="orderTip"></div><div class="chips" id="chips"></div>' +
+      '<div class="tools"><button type="button" id="preset5">只留首排常用 5 项</button><button type="button" id="clearAll">清空重选</button></div>' +
+      '<input class="extra" id="extraIn" placeholder="补充其他按钮名（可选，逗号分隔）"></div></div>' +
+      '<div class="note">其余去广告与底栏精简一直开着。保存后把淘宝闪购从后台划掉重新打开生效；点「恢复默认」切回默认精简。</div>' +
+      '<div class="bar"><button type="button" class="reset" id="reset">恢复默认</button><button type="button" class="save" id="save">保存</button></div><div id="toast"></div>' +
+      '<script>var D=' + D + ',S={kk_mode:D.cur.kk_mode||"default",kk_list:(D.cur.kk_list||[]).slice()};' +
+      'var segs=document.querySelectorAll("#seg button"),descEl=document.getElementById("modeDesc"),kkBox=document.getElementById("kkBox"),chipsEl=document.getElementById("chips"),tipEl=document.getElementById("orderTip"),extraEl=document.getElementById("extraIn");' +
+      'function rSeg(){for(var i=0;i<segs.length;i++)segs[i].className=segs[i].getAttribute("data-m")===S.kk_mode?"on":"";' +
+      'if(S.kk_mode==="custom"){descEl.style.display="none";kkBox.style.display="block";rChips()}else{kkBox.style.display="none";descEl.style.display="block";descEl.textContent=S.kk_mode==="none"?"整块隐藏首页顶部按钮区，搜索框下方直接显示筛选栏与店铺列表。":"保留常用频道入口，自动剔除赚吃货豆、0元领水果、抽奖、借钱等推广杂项与角标。"}}' +
+      'function rChips(){chipsEl.innerHTML="";var n=S.kk_list.length;' +
+      'tipEl.textContent=n?("已按顺序选 "+n+" 项（"+(n<=5?"单排大图标":"前 5 个排首排大图标，其余排第二排")+"）："+S.kk_list.join(" → ")):"请按顺序点选要显示的按钮（不选直接保存将全部去除）";' +
+      'D.options.forEach(function(nm){var idx=S.kk_list.indexOf(nm),c=document.createElement("div");c.className=idx>=0?"chip on":"chip";' +
+      'if(idx>=0){var b=document.createElement("b");b.textContent=String(idx+1);c.appendChild(b)}var sp=document.createElement("span");sp.textContent=nm;c.appendChild(sp);' +
+      'c.onclick=function(){var p=S.kk_list.indexOf(nm);if(p>=0)S.kk_list.splice(p,1);else S.kk_list.push(nm);rChips()};chipsEl.appendChild(c)})}' +
+      'for(var i=0;i<segs.length;i++)segs[i].onclick=function(){S.kk_mode=this.getAttribute("data-m");if(S.kk_mode==="custom"&&!S.kk_list.length)S.kk_list=["美食外卖","超市便利","看病买药","水果买菜","甜品饮品"];rSeg()};' +
+      'document.getElementById("preset5").onclick=function(){S.kk_list=["美食外卖","超市便利","看病买药","水果买菜","甜品饮品"];rChips()};' +
+      'document.getElementById("clearAll").onclick=function(){S.kk_list=[];rChips()};' +
+      'function toast(m){var t=document.getElementById("toast");t.textContent=m;t.style.display="block";setTimeout(function(){t.style.display="none"},1700)}' +
+      'document.getElementById("save").onclick=function(){var list=S.kk_list.slice();if(S.kk_mode==="custom"&&extraEl.value.trim()){extraEl.value.split(/[,，、;\\s]+/).forEach(function(x){x=x.trim();if(x&&list.indexOf(x)<0){list.push(x);if(D.options.indexOf(x)<0)D.options.push(x)}});extraEl.value="";S.kk_list=list;rChips()}' +
+      'var p={kk_mode:S.kk_mode==="custom"&&!list.length?"none":S.kk_mode,kk_list:S.kk_mode==="custom"?list:[]};' +
+      'fetch("/tbpure/save?d="+encodeURIComponent(JSON.stringify(p))+"&t="+Date.now()).then(function(r){return r.json()}).then(function(j){toast(j.ok?"已保存，重开淘宝闪购生效":"保存失败");if(j.ok){S.kk_mode=p.kk_mode;rSeg()}}).catch(function(){toast("保存失败：Surge 未接管请求")})};' +
+      'var armed=0;document.getElementById("reset").onclick=function(){var b=this;if(!armed){armed=1;b.textContent="再点一次确认";setTimeout(function(){armed=0;b.textContent="恢复默认"},2500);return}' +
+      'fetch("/tbpure/reset?t="+Date.now()).then(function(){toast("已恢复为默认精简");setTimeout(function(){location.reload()},800)})};' +
+      'rSeg();</script></body></html>';
+    return reply(200, "text/html; charset=utf-8", html);
+  }
+}
+try {
+  tbpure();
+} catch (_) {
+  $done({});
+}
```
</details>
- Scripts/mirrors/Hey-sayiwanna/TencentVideoAdBlock.sgmodule · 新增成功 · +21 / -0

<details>
<summary>展开差异（+21 / -0）</summary>

```diff
@@ -0,0 +1,21 @@
+#!name=腾讯视频去广告（协议净化版）v1.21
+#!desc=基于 ZenmoFeiShi 协议逻辑适配 Surge 二进制接口（v1.21）：顶部频道栏不再被强推新剧 / 活动专题标签；去除开屏广告、前贴/中插/暂停广告、首页焦点与信息流广告、视频详情页横幅与双列推荐流广告及个人中心广告。默认保留底栏全部入口，可在模块参数中按需开启底栏精简。
+#!arguments=cut_tabs:0,drop_more:1
+#!arguments-desc=cut_tabs: 是否精简底部导航栏（0=保留全部底栏含短剧与消息，1=仅保留首页/会员专区/个人中心）\ndrop_more: 是否隐藏个人中心底部“更多功能”区域（1=隐藏，0=保留）
+
+[Rule]
+DOMAIN,iacc.stgw.qq.com,REJECT
+DOMAIN,tacc.video.qq.com,REJECT
+DOMAIN,v6-accvideo.wns.qq.com,REJECT
+DOMAIN,accvideo.wns.qq.com,REJECT
+DOMAIN,disp-qryapi.3g.qq.com,REJECT
+
+[Script]
+TxVideo-tRPC-Req = type=http-request,pattern=^https?:\/\/i\.video\.qq\.com\/(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=524288,timeout=10,argument="cut_tabs={{cut_tabs}}&drop_more={{drop_more}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Txvideoad.surge.v1.21.js,script-update-interval=86400
+TxVideo-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|config\.ab\.qq\.com\/tab\/GetTabRemoteConfig)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=2097152,timeout=10,argument="cut_tabs={{cut_tabs}}&drop_more={{drop_more}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Txvideoad.surge.v1.21.js,script-update-interval=86400
+TxVideo-RDelivery-Resp = type=http-response,pattern=^https:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get(?:\?.*)?$,requires-body=1,max-size=262144,timeout=10,argument="cut_tabs={{cut_tabs}}&drop_more={{drop_more}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Txvideoad.surge.v1.21.js,script-update-interval=86400
+
+[MITM]
+hostname = %APPEND% i.video.qq.com,iacc.qq.com,config.ab.qq.com,rdelivery.qq.com
+h2 = true
+auto-quic-block = true
```
</details>
- Scripts/mirrors/Hey-sayiwanna/TencentVideoHD-iPad.sgmodule · 新增成功 · +58 / -0

<details>
<summary>展开差异（+58 / -0）</summary>

```diff
@@ -0,0 +1,58 @@
+#!name=腾讯视频 HD 去广告（iPad 极速专享版）v1.21
+#!desc=专为 iPad 腾讯视频 HD (QQLiveHD) 极速定制（v1.21）：顶部频道栏不再被强推新剧 / 活动专题标签；彻底移除 i.video.qq.com 请求级脚本阻塞与 config.ab 冗余拦截，根治冷启动底栏白屏；遵循 VIP 极简提速原则跳过前贴片无效拆包，仅精准净化暂停广告、开屏超时与页面/二创广告；内置腾讯视频 API 与流媒体直连免 DNS 快速通道。手机端请使用 iOS 版模块。
+#!arguments=drop_more:1,engine:jsc
+#!arguments-desc=drop_more: 是否隐藏个人中心底部“更多功能”区域（1=隐藏，0=保留）\nengine: 脚本引擎（jsc=默认，最快，每个请求少排队约 0.2–0.4 秒；webview=稳妥。如果 Surge 提示脚本内存过多或去广告失效，改成 webview 即可，不用重新推送）
+
+[Rule]
+# 腾讯 HTTPDNS（119.29.29.98）：被拦截器频繁拒绝后会被 Surge 升级成“静默丢包”，App 要干等超时才回退系统 DNS；这里固定为立即拒绝，App 马上回退，不卡启动
+IP-CIDR,119.29.29.98/32,REJECT-NO-DROP,no-resolve,pre-matching
+# 私有旁路调度与日志实锤超时黑洞域名：使用 REJECT-NO-DROP 立即复位连接（0ms），防止升级为 REJECT-DROP 造成客户端 10 秒挂起等待
+DOMAIN,iacc.stgw.qq.com,REJECT-NO-DROP
+DOMAIN,tacc.video.qq.com,REJECT-NO-DROP
+DOMAIN,v6-accvideo.wns.qq.com,REJECT-NO-DROP
+DOMAIN,accvideo.wns.qq.com,REJECT-NO-DROP
+DOMAIN,disp-qryapi.3g.qq.com,REJECT-NO-DROP
+DOMAIN,omgid.qq.com,REJECT-NO-DROP
+DOMAIN,apd-pcdnvodstat.teg.tencent-cloud.net,REJECT-NO-DROP
+DOMAIN,iacc.rec.qq.com,REJECT-NO-DROP
+DOMAIN,trace.inlong.qq.com,REJECT-NO-DROP
+# 腾讯视频核心接口、鉴权起播与流媒体 CDN 免 DNS 直连快速通道（跳过 GEOIP CN 同步解析锁，消除并发排队）
+DOMAIN,i.video.qq.com,DIRECT
+DOMAIN,iacc.qq.com,DIRECT
+DOMAIN,bypass.video.qq.com,DIRECT
+DOMAIN,svv.video.qq.com,DIRECT
+DOMAIN,vv.video.qq.com,DIRECT
+DOMAIN,vv6.video.qq.com,DIRECT
+DOMAIN,h5vv.video.qq.com,DIRECT
+DOMAIN,defaultts.tc.qq.com,DIRECT
+DOMAIN,ltscsy.qq.com,DIRECT
+DOMAIN,rdelivery.qq.com,DIRECT
+DOMAIN,config.ab.qq.com,DIRECT
+DOMAIN,vip.video.qq.com,DIRECT
+DOMAIN,film.video.qq.com,DIRECT
+DOMAIN,v.qq.com,DIRECT
+DOMAIN,dm.video.qq.com,DIRECT
+DOMAIN,tab.video.qq.com,DIRECT
+DOMAIN,tv6.video.qq.com,DIRECT
+DOMAIN,tv6.ott.video.qq.com,DIRECT
+DOMAIN,vv6.play.ott.video.qq.com,DIRECT
+DOMAIN,playproxy.video.qq.com,DIRECT
+DOMAIN,persist-conn.video.qq.com,DIRECT
+DOMAIN,cache.wuji.qq.com,DIRECT
+DOMAIN,api.wuji.qq.com,DIRECT
+DOMAIN,vmall.gtimg.com,DIRECT
+DOMAIN,vpic.cms.qq.com,DIRECT
+DOMAIN,beacon.cdn.qq.com,DIRECT
+DOMAIN,galileotelemetry.tencent.com,DIRECT
+
+[Map Local]
+# 暂停/贴片广告 HTTP 直连兜底域名本地 0ms 返回空 JSON，无需唤醒 JS 引擎
+^https?:\/\/(?!fairplay\.)[^\/]+\.l\.qq\.com\/ data-type=text data="{}" status-code=200 header="Content-Type:application/json"
+
+[Script]
+TxVideoHD-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|bypass\.video\.qq\.com\/[^?]*)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=1048576,timeout=8,engine={{{engine}}},argument="drop_more={{{drop_more}}}&own_splash=0",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Txvideoad.ipad.v1.21.js,script-update-interval=86400
+
+[MITM]
+hostname = %INSERT% -fairplay.l.qq.com, i.video.qq.com, iacc.qq.com, bypass.video.qq.com, *.l.qq.com
+h2 = true
+auto-quic-block = true
```
</details>
- Scripts/mirrors/Hey-sayiwanna/Txvideoad.ipad.v1.21.js · 新增成功 · +1738 / -0

<details>
<summary>展开差异（+1738 / -0）</summary>

```diff
@@ -0,0 +1,1738 @@
+/* Txvideoad.ipad.v1.21.js（v1.21：删除顶部频道栏里被强推的新剧 / 活动专题标签；其余逻辑与 v1.20 相同） */
+(() => {
+  let _done = o => $done(o);
+
+  function _holdUntil(name, def, usedKey, fallback) {
+    const _now = Date.now();
+    const _m = new RegExp("(?:^|&)" + name + "=(\\d{1,5})(?:&|$)").exec(typeof $argument === "string" ? $argument : "");
+    const _hold = _m ? Math.min(6000, Number(_m[1])) : def;
+    if (!(_hold > 0) || typeof setTimeout !== "function") return;
+    let _lt = 0,
+      _used = "";
+    try {
+      _lt = Number($persistentStore.read("txhd_launch_ts") || 0);
+      _used = String($persistentStore.read(usedKey) || "");
+    } catch (err) {
+      return;
+    }
+    let _target = 0;
+    if (_lt > 0 && _now - _lt >= 0 && _now - _lt < 8000) {
+      if (_used === String(_lt)) return;
+      try {
+        $persistentStore.write(String(_lt), usedKey);
+      } catch (err) {}
+      _target = _lt + _hold;
+    } else if (fallback > 0) {
+      _target = _now + Math.max(0, _hold - fallback);
+    }
+    if (!(_target > _now)) return;
+    const _real = _done;
+    _done = o => setTimeout(() => _real(o), Math.max(0, _target - Date.now()));
+  }
+  if (typeof $request !== "undefined" && $request && /^https?:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get/.test($request.url || "")) {
+    const _rh = $request.headers || {};
+    let _rua = "";
+    for (const k in _rh)
+      if (k.toLowerCase() === "user-agent") {
+        _rua = String(_rh[k] || "");
+        break;
+      }
+    if (/live4iphone|qqlive/i.test(_rua)) {
+      try {
+        $persistentStore.write(String(Date.now()), "txhd_launch_ts");
+      } catch (err) {}
+    }
+    _done({});
+    return;
+  }
+  if (typeof $response === "undefined" || !$response) {
+    _done({});
+    return;
+  }
+  const _raw0 = $response.bodyBytes !== undefined ? $response.bodyBytes : $response.body;
+  if (!_raw0) {
+    _done({});
+    return;
+  }
+  const _b0 = _raw0 instanceof Uint8Array ? _raw0 : (_raw0 instanceof ArrayBuffer ? new Uint8Array(_raw0) : (ArrayBuffer.isView(_raw0) ? new Uint8Array(_raw0.buffer, _raw0.byteOffset, _raw0.byteLength) : null));
+  if (!_b0 || _b0.length < 100) {
+    _done({});
+    return;
+  }
+
+  function _hasAscii(b, s, e, str) {
+    const c0 = str.charCodeAt(0),
+      m = str.length,
+      lim = e - m;
+    if (lim < s) return false;
+    let i = s;
+    outer: while ((i = b.indexOf(c0, i)) >= 0 && i <= lim) {
+      for (let j = 1; j < m; j++)
+        if (b[i + j] !== str.charCodeAt(j)) {
+          i++;
+          continue outer;
+        }
+      return true;
+    }
+    return false;
+  }
+  const _url = (typeof $request !== "undefined" && $request && $request.url) || "";
+  const _host = (_url.split("/")[2] || "").split(":")[0];
+  if (_host === "i.video.qq.com") {
+    if (_b0[0] === 0x09 && _b0[1] === 0x30) {
+      const _hsP = 16 + ((_b0[8] << 8) | _b0[9]);
+      if (_b0.length > 300 && _hasAscii(_b0, _hsP, Math.min(_b0.length, _hsP + 6000), "ad_report_params") && _hasAscii(_b0, _hsP, _b0.length, "#aid:")) {
+        let _rp = null;
+        try {
+          _rp = onSplashPreload(_b0);
+        } catch (err) {
+          _rp = null;
+        }
+        if (!_rp) {
+          try {
+            _rp = ownSplashEmpty(_b0, _hsP);
+          } catch (err) {
+            _rp = null;
+          }
+          ownSplashMark(false);
+        }
+        if (!_rp) {
+          _done({});
+          return;
+        }
+        _done(typeof $task !== "undefined" ? {
+          bodyBytes: toBuf(_rp)
+        } : {
+          body: _rp
+        });
+        return;
+      }
+      const _hsC = 16 + ((_b0[8] << 8) | _b0[9]);
+      if (_b0.length > 4500 && isChanList(_b0, _hsC)) {
+        let _rc = null;
+        try {
+          _rc = txChanFrame(_b0);
+        } catch (err) {
+          _rc = null;
+        }
+        if (!_rc) {
+          _done({});
+          return;
+        }
+        _done(typeof $task !== "undefined" ? {
+          bodyBytes: toBuf(_rc)
+        } : {
+          body: _rc
+        });
+        return;
+      }
+      const _hs0 = 16 + ((_b0[8] << 8) | _b0[9]);
+      if (_b0.length > 50000 && _hasAscii(_b0, Math.max(_hs0, _b0.length - 40000), _b0.length, "ChannelTopBarInfo")) {
+        _holdUntil("home_hold", 0, "txhd_home_used", 0);
+      }
+      if (_b0.length < 4500) {
+        _done({});
+        return;
+      }
+      const _hl = (_b0[8] << 8) | _b0[9],
+        _hs = 16 + _hl;
+      if (_b0.length - _hs < 64) {
+        _done({});
+        return;
+      }
+      const _he = Math.min(_b0.length, _hs + 260);
+      if (_hasAscii(_b0, _hs, _he, "pb.GetTabListRsp") || _hasAscii(_b0, _hs, _he, "pb.PBChannelListResponse")) {
+        _done({});
+        return;
+      }
+      if (
+        !_hasAscii(_b0, _hs, _b0.length, "Ad") &&
+        !_hasAscii(_b0, _hs, _b0.length, "VIPActivityEntry") &&
+        !_hasAscii(_b0, _hs, _b0.length, "mod_trailer_ad") &&
+        !_hasAscii(_b0, _hs, _b0.length, "mod_recommend_ad") &&
+        !_hasAscii(_b0, _hs, _b0.length, "personal_center_page") &&
+        !_hasAscii(_b0, _hs, _b0.length, "ad_block_") &&
+        !_hasAscii(_b0, _hs, _b0.length, "mod_ad")
+      ) {
+        _done({});
+        return;
+      }
+    } else if (_b0[0] !== 0x1f || _b0[1] !== 0x8b) {
+      _done({});
+      return;
+    }
+  } else if (_host === "iacc.qq.com") {
+    if (_b0[0] !== 0x13 || _b0[_b0.length - 1] !== 0x03) {
+      _done({});
+      return;
+    }
+    const _cmd = (_b0[8] << 16) | (_b0[9] << 8) | _b0[10];
+    if (_cmd !== 129196 && _cmd !== 129513 && _cmd !== 129279) {
+      _done({});
+      return;
+    }
+  } else if (_host === "bypass.video.qq.com") {
+    if (_b0[0] !== 0x1f && _b0[0] !== 0x0a) {
+      _done({});
+      return;
+    }
+  } else if (_host === "config.ab.qq.com") {
+    if (!/\/tab\/GetTabRemoteConfig(?:\?|$)/.test(_url)) {
+      _done({});
+      return;
+    }
+    const _h = ($request && $request.headers) || {};
+    let _ua = "";
+    for (const k in _h)
+      if (k.toLowerCase() === "user-agent") {
+        _ua = String(_h[k] || "");
+        break;
+      }
+    if (!/live4iphone|qqlive/i.test(_ua)) {
+      _done({});
+      return;
+    }
+    _holdUntil("ab_hold", 0, "txhd_ab_used", 800);
+  } else {
+    _done({});
+    return;
+  }
+  const _argRaw = typeof $argument === "string" ? $argument : "";
+  const ENABLE_DROP_MORE = !/(?:^|&)drop_more=(?:0|false)(?:&|$)/.test(_argRaw);
+  const AD_ANY = [
+    "AdResponseInfo",
+    "InnerAdPromotionEventList",
+    "InnerAdCommonPromotionEventActivityList",
+    "InnerAdItem",
+    "InnerAdOperateCarouselExtraInfo",
+    "LoadingConfig",
+    "PreloadResourceInfo",
+    "AdFeedInfo",
+    "AdFocusPoster",
+    "AdFeedVideoPoster",
+    "AdFeedImagePoster",
+    "VIPActivityEntry"
+  ];
+  const DROP_MODULES = ENABLE_DROP_MORE ? ["user_center_more_function"] : [];
+  const MARKERS = [
+    "AdFeed",
+    "AdFocusPoster",
+    "AdResponseInfo",
+    "InnerAd",
+    "VIPActivityEntry",
+    "LoadingConfig",
+    "PreloadResourceInfo",
+    "mod_trailer_ad",
+    "mod_recommend_ad",
+    "_ad",
+    "adfeed",
+    "ad_block_",
+    "mod_ad"
+  ].concat(DROP_MODULES);
+  const DROP = {};
+  /* v1.21：顶部频道栏「强推专题标签」删除（新剧 / 活动专题频道被服务器标成默认频道后，App 会自动插进你的标签栏）。
+     判定（必须同时满足）：频道条目（带 navi_addchan_btn_）+ 字段5=1（默认放进标签栏）+ 字段7=2（网页频道）+ 字段13 的网址是 /s/topic/ 或 /magic-act/ 专题页。
+     只在 GetChannelList 响应（含 EditChannelListActivity）里生效；任何解析不确定都原样放行。 */
+  function txChanClean(b, s0, e0) {
+    const KEY = [110, 97, 118, 105, 95, 97, 100, 100, 99, 104, 97, 110, 95, 98, 116, 110, 95];
+
+    function hasKey(s, e) {
+      const lim = e - KEY.length;
+      for (let i = s;
+        (i = b.indexOf(110, i)) >= 0 && i <= lim; i++) {
+        let ok = true;
+        for (let j = 1; j < KEY.length; j++)
+          if (b[i + j] !== KEY[j]) {
+            ok = false;
+            break;
+          }
+        if (ok) return true;
+      }
+      return false;
+    }
+    let P = 0;
+
+    function rd(p, e) {
+      let x = 0,
+        m = 1,
+        c;
+      do {
+        if (p >= e || m > 72057594037927936) return -1;
+        c = b[p++];
+        x += (c & 127) * m;
+        m *= 128;
+      } while (c & 128);
+      P = p;
+      return x;
+    }
+
+    function fields(s, e) {
+      const out = [];
+      let p = s;
+      while (p < e) {
+        const ts = p,
+          k = rd(p, e);
+        if (k < 8) return null;
+        p = P;
+        const f = Math.floor(k / 8),
+          w = k % 8;
+        if (w === 0) {
+          const v = rd(p, e);
+          if (v < 0) return null;
+          out.push({
+            f: f,
+            w: w,
+            s: ts,
+            vs: p,
+            e: P,
+            v: v
+          });
+          p = P;
+        } else if (w === 2) {
+          const l = rd(p, e);
+          if (l < 0 || P + l > e) return null;
+          out.push({
+            f: f,
+            w: w,
+            s: ts,
+            vs: P,
+            e: P + l
+          });
+          p = P + l;
+        } else if (w === 1 || w === 5) {
+          const n = w === 1 ? 8 : 4;
+          if (p + n > e) return null;
+          out.push({
+            f: f,
+            w: w,
+            s: ts,
+            vs: p,
+            e: p + n
+          });
+          p += n;
+        } else return null;
+      }
+      return p === e ? out : null;
+    }
+
+    function enc(v) {
+      const a = [];
+      while (v >= 128) {
+        a.push((v % 128) | 128);
+        v = Math.floor(v / 128);
+      }
+      a.push(v);
+      return new Uint8Array(a);
+    }
+
+    function cat(parts) {
+      let n = 0;
+      for (const x of parts) n += x.length;
+      const o = new Uint8Array(n);
+      let k = 0;
+      for (const x of parts) {
+        o.set(x, k);
+        k += x.length;
+      }
+      return o;
+    }
+
+    function asc(s, e) {
+      let r = "";
+      for (let i = s; i < e; i++) {
+        const c = b[i];
+        if (c < 32 || c > 126) return null;
+        r += String.fromCharCode(c);
+      }
+      return r;
+    }
+
+    function pushedTab(x) {
+      const k = fields(x.vs, x.e);
+      if (!k) return false;
+      let f5 = -1,
+        f7 = -1,
+        url = "",
+        btn = false;
+      for (const z of k) {
+        if (z.f === 5 && z.w === 0) f5 = z.v;
+        else if (z.f === 7 && z.w === 0) f7 = z.v;
+        else if (z.f === 13 && z.w === 2) {
+          const q = fields(z.vs, z.e),
+            u = q && q.find(y => y.f === 2 && y.w === 2);
+          if (u) url = asc(u.vs, u.e) || "";
+        } else if (z.f === 17 && z.w === 2 && hasKey(z.vs, z.e)) btn = true;
+      }
+      return btn && f5 === 1 && f7 === 2 && /^https?:\/\/[^\/]+\/(?:s\/topic\/|magic-act\/)/.test(url);
+    }
+
+    function walk(s, e, d) {
+      if (d > 4 || !hasKey(s, e)) return null;
+      const fs = fields(s, e);
+      if (!fs) return null;
+      const parts = [];
+      let last = s,
+        changed = false;
+      for (const x of fs) {
+        if (x.w !== 2 || !hasKey(x.vs, x.e)) continue;
+        let rep;
+        if (pushedTab(x)) rep = new Uint8Array(0);
+        else {
+          const r = walk(x.vs, x.e, d + 1);
+          if (!r) continue;
+          rep = cat([enc(x.f * 8 + 2), enc(r.length), r]);
+        }
+        parts.push(b.subarray(last, x.s));
+        parts.push(rep);
+        last = x.e;
+        changed = true;
+      }
+      if (!changed) return null;
+      parts.push(b.subarray(last, e));
+      return cat(parts);
+    }
+    return walk(s0, e0, 0);
+  }
+
+  function txChanFrame(u8) {
+    if (u8.length < 200 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
+    const total = ((u8[4] << 24) >>> 0) + (u8[5] << 16) + (u8[6] << 8) + u8[7],
+      he = 16 + ((u8[8] << 8) | u8[9]);
+    if (total !== u8.length || he >= total) return null;
+    const body = txChanClean(u8, he, total);
+    if (!body) return null;
+    const out = new Uint8Array(he + body.length);
+    out.set(u8.subarray(0, he), 0);
+    out.set(body, he);
+    const n = out.length;
+    out[4] = (n >>> 24) & 255;
+    out[5] = (n >>> 16) & 255;
+    out[6] = (n >>> 8) & 255;
+    out[7] = n & 255;
+    return out;
+  }
+
+  function isChanList(u8, s) {
+    const m = [69, 100, 105, 116, 67, 104, 97, 110, 110, 101, 108, 76, 105, 115, 116, 65, 99, 116, 105, 118, 105, 116, 121];
+    const lim = u8.length - m.length;
+    for (let i = s;
+      (i = u8.indexOf(69, i)) >= 0 && i <= lim; i++) {
+      let ok = true;
+      for (let j = 1; j < m.length; j++)
+        if (u8[i + j] !== m[j]) {
+          ok = false;
+          break;
+        }
+      if (ok) return true;
+    }
+    return false;
+  }
+
+  function utf8(s) {
+    const n = s.length,
+      out = new Uint8Array(n * 3);
+    let p = 0;
+    for (let i = 0; i < n; i++) {
+      let c = s.charCodeAt(i);
+      if (c < 0x80) out[p++] = c;
+      else if (c < 0x800) {
+        out[p++] = 0xc0 | (c >> 6);
+        out[p++] = 0x80 | (c & 63);
+      } else if (c >= 0xd800 && c <= 0xdbff && i + 1 < n) {
+        const c2 = s.charCodeAt(i + 1);
+        if (c2 >= 0xdc00 && c2 <= 0xdfff) {
+          c = 0x10000 + (((c & 0x3ff) << 10) | (c2 & 0x3ff));
+          i++;
+          out[p++] = 0xf0 | (c >> 18);
+          out[p++] = 0x80 | ((c >> 12) & 63);
+          out[p++] = 0x80 | ((c >> 6) & 63);
+          out[p++] = 0x80 | (c & 63);
+        } else {
+          out[p++] = 0xe0 | (c >> 12);
+          out[p++] = 0x80 | ((c >> 6) & 63);
+          out[p++] = 0x80 | (c & 63);
+        }
+      } else {
+        out[p++] = 0xe0 | (c >> 12);
+        out[p++] = 0x80 | ((c >> 6) & 63);
+        out[p++] = 0x80 | (c & 63);
+      }
+    }
+    return out.subarray(0, p);
+  }
+
+  function text(b, s, e) {
+    const codes = [],
+      chunks = [];
+    let i = s;
+    while (i < e) {
+      const c0 = b[i++];
+      if (c0 < 0x80) codes.push(c0);
+      else if ((c0 & 0xe0) === 0xc0) {
+        if (i >= e) return null;
+        const c1 = b[i++];
+        if ((c1 & 0xc0) !== 0x80) return null;
+        codes.push(((c0 & 0x1f) << 6) | (c1 & 0x3f));
+      } else if ((c0 & 0xf0) === 0xe0) {
+        if (i + 1 >= e) return null;
+        const c1 = b[i++],
+          c2 = b[i++];
+        if ((c1 & 0xc0) !== 0x80 || (c2 & 0xc0) !== 0x80) return null;
+        codes.push(((c0 & 0x0f) << 12) | ((c1 & 0x3f) << 6) | (c2 & 0x3f));
+      } else if ((c0 & 0xf8) === 0xf0) {
+        if (i + 2 >= e) return null;
+        const c1 = b[i++],
+          c2 = b[i++],
+          c3 = b[i++];
+        if ((c1 & 0xc0) !== 0x80 || (c2 & 0xc0) !== 0x80 || (c3 & 0xc0) !== 0x80) return null;
+        const cp = (((c0 & 0x07) << 18) | ((c1 & 0x3f) << 12) | ((c2 & 0x3f) << 6) | (c3 & 0x3f)) - 0x10000;
+        codes.push(0xd800 | (cp >> 10), 0xdc00 | (cp & 0x3ff));
+      } else return null;
+      if (codes.length >= 2048) {
+        chunks.push(String.fromCharCode.apply(null, codes));
+        codes.length = 0;
+      }
+    }
+    if (codes.length) chunks.push(String.fromCharCode.apply(null, codes));
+    return chunks.length === 1 ? chunks[0] : chunks.join("");
+  }
+
+  function ascii(b, s, e) {
+    let r = "";
+    for (let i = s; i < e; i++) {
+      const c = b[i];
+      if (c < 32 || c > 126) return null;
+      r += String.fromCharCode(c);
+    }
+    return r;
+  }
+
+  function concat(parts) {
+    let n = 0;
+    for (let i = 0; i < parts.length; i++) n += parts[i].length;
+    const o = new Uint8Array(n);
+    let k = 0;
+    for (let i = 0; i < parts.length; i++) {
+      o.set(parts[i], k);
+      k += parts[i].length;
+    }
+    return o;
+  }
+
+  function find(h, n, s, e) {
+    const f = n[0],
+      m = n.length,
+      lim = e - m;
+    if (lim < s) return -1;
+    let i = s;
+    outer: while ((i = h.indexOf(f, i)) >= 0 && i <= lim) {
+      for (let j = 1; j < m; j++)
+        if (h[i + j] !== n[j]) {
+          i++;
+          continue outer;
+        }
+      return i;
+    }
+    return -1;
+  }
+
+  function u32(b, p) {
+    return ((b[p] << 24) >>> 0) + (b[p + 1] << 16) + (b[p + 2] << 8) + b[p + 3];
+  }
+
+  function put32(b, p, v) {
+    b[p] = (v >>> 24) & 255;
+    b[p + 1] = (v >>> 16) & 255;
+    b[p + 2] = (v >>> 8) & 255;
+    b[p + 3] = v & 255;
+  }
+
+  function toBuf(u) {
+    return u.buffer.slice(u.byteOffset, u.byteLength + u.byteOffset);
+  }
+  const LB = [3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43, 51, 59, 67, 83, 99, 115, 131, 163, 195, 227, 258];
+  const LE = [0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 0];
+  const DB = [1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257, 385, 513, 769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385, 24577];
+  const DE = [0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13];
+  const CLO = [16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15];
+
+  function huff(len, n) {
+    const count = new Uint16Array(16),
+      offs = new Uint16Array(16),
+      sym = new Uint16Array(n);
+    for (let i = 0; i < n; i++) count[len[i]]++;
+    count[0] = 0;
+    for (let i = 1; i < 16; i++) offs[i] = offs[i - 1] + count[i - 1];
+    for (let i = 0; i < n; i++)
+      if (len[i]) sym[offs[len[i]]++] = i;
+    const fast = new Uint16Array(512);
+    let code = 0,
+      idx = 0;
+    for (let l = 1; l <= 9; l++) {
+      const c = count[l];
+      for (let k = 0; k < c; k++) {
+        const s = sym[idx++];
+        let rev = 0,
+          tmp = code++;
+        for (let b = 0; b < l; b++) {
+          rev = (rev << 1) | (tmp & 1);
+          tmp >>= 1;
+        }
+        const entry = (l << 11) | s;
+        for (let fill = rev; fill < 512; fill += (1 << l)) fast[fill] = entry;
+      }
+      code <<= 1;
+    }
+    return {
+      count: count,
+      sym: sym,
+      fast: fast
+    };
+  }
+
+  function inflate(src, start) {
+    let ip = start,
+      bb = 0,
+      bc = 0,
+      op = 0,
+      out = new Uint8Array(src.length * 4 + 4096);
+
+    function room(n) {
+      if (op + n <= out.length) return;
+      let l = out.length * 2;
+      while (l < op + n) l *= 2;
+      const o = new Uint8Array(l);
+      o.set(out.subarray(0, op));
+      out = o;
+    }
+
+    function bits(n) {
+      while (bc < n) {
+        if (ip >= src.length) throw new Error("eof");
+        bb |= src[ip++] << bc;
+        bc += 8;
+      }
+      const v = bb & ((1 << n) - 1);
+      bb >>>= n;
+      bc -= n;
+      return v;
+    }
+
+    function dec(h) {
+      while (bc < 9 && ip < src.length) {
+        bb |= src[ip++] << bc;
+        bc += 8;
+      }
+      if (bc >= 9) {
+        const e = h.fast[bb & 511];
+        if (e) {
+          const l = e >>> 11;
+          bb >>>= l;
+          bc -= l;
+          return e & 2047;
+        }
+      }
+      let code = 0,
+        first = 0,
+        index = 0;
+      for (let l = 1; l < 16; l++) {
+        code |= bits(1);
+        const c = h.count[l];
+        if (code - c < first) return h.sym[index + (code - first)];
+        index += c;
+        first += c;
+        first <<= 1;
+        code <<= 1;
+      }
+      throw new Error("huff");
+    }
+    let fl = null,
+      fd = null;
+    for (;;) {
+      const last = bits(1),
+        type = bits(2);
+      if (type === 0) {
+        bb = 0;
+        bc = 0;
+        const n = src[ip] | (src[ip + 1] << 8);
+        ip += 4;
+        if (ip + n > src.length) throw new Error("stored");
+        room(n);
+        out.set(src.subarray(ip, ip + n), op);
+        op += n;
+        ip += n;
+      } else if (type === 1 || type === 2) {
+        let hl, hd;
+        if (type === 1) {
+          if (!fl) {
+            const l = new Uint8Array(288);
+            for (let i = 0; i < 288; i++) l[i] = i < 144 ? 8 : i < 256 ? 9 : i < 280 ? 7 : 8;
+            fl = huff(l, 288);
+            fd = huff(new Uint8Array(30).fill(5), 30);
+          }
+          hl = fl;
+          hd = fd;
+        } else {
+          const nl = bits(5) + 257,
+            nd = bits(5) + 1,
+            nc = bits(4) + 4,
+            cl = new Uint8Array(19);
+          for (let i = 0; i < nc; i++) cl[CLO[i]] = bits(3);
+          const ch = huff(cl, 19),
+            ls = new Uint8Array(nl + nd);
+          for (let i = 0; i < nl + nd;) {
+            const s = dec(ch);
+            if (s < 16) ls[i++] = s;
+            else {
+              let r, v = 0;
+              if (s === 16) {
+                v = ls[i - 1];
+                r = 3 + bits(2);
+              } else if (s === 17) r = 3 + bits(3);
+              else r = 11 + bits(7);
+              while (r--) ls[i++] = v;
+            }
+          }
+          hl = huff(ls.subarray(0, nl), nl);
+          hd = huff(ls.subarray(nl), nd);
+        }
+        for (;;) {
+          let s = dec(hl);
+          if (s < 256) {
+            room(1);
+            out[op++] = s;
+          } else if (s === 256) break;
+          else {
+            s -= 257;
+            const len = LB[s] + bits(LE[s]),
+              ds = dec(hd),
+              dist = DB[ds] + bits(DE[ds]);
+            room(len);
+            if (dist >= len) {
+              out.copyWithin(op, op - dist, op - dist + len);
+              op += len;
+            } else {
+              for (let i = 0; i < len; i++, op++) out[op] = out[op - dist];
+            }
+          }
+        }
+      } else throw new Error("type");
+      if (last) break;
+    }
+    return {
+      data: out.subarray(0, op),
+      end: ip
+    };
+  }
+
+  function gunzip(b) {
+    if (b[0] !== 0x1f || b[1] !== 0x8b || b[2] !== 8) throw new Error("gz");
+    const f = b[3];
+    let p = 10;
+    if (f & 4) p += 2 + (b[p] | (b[p + 1] << 8));
+    if (f & 8) {
+      while (b[p]) p++;
+      p++;
+    }
+    if (f & 16) {
+      while (b[p]) p++;
+      p++;
+    }
+    if (f & 2) p += 2;
+    return inflate(b, p).data;
+  }
+  let CRC = null;
+
+  function crc32(b) {
+    if (!CRC) {
+      CRC = new Uint32Array(256);
+      for (let n = 0; n < 256; n++) {
+        let c = n;
+        for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
+        CRC[n] = c >>> 0;
+      }
+    }
+    let c = 0xffffffff;
+    for (let i = 0; i < b.length; i++) c = CRC[(c ^ b[i]) & 255] ^ (c >>> 8);
+    return (c ^ 0xffffffff) >>> 0;
+  }
+
+  function gzip(d) {
+    const blocks = Math.max(1, Math.ceil(d.length / 65535));
+    const o = new Uint8Array(10 + blocks * 5 + d.length + 8);
+    o.set([0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 255]);
+    let p = 10;
+    for (let i = 0; i < blocks; i++) {
+      const s = i * 65535,
+        n = Math.min(65535, d.length - s);
+      o[p++] = i === blocks - 1 ? 1 : 0;
+      o[p++] = n & 255;
+      o[p++] = n >> 8;
+      o[p++] = ~n & 255;
+      o[p++] = (~n >> 8) & 255;
+      o.set(d.subarray(s, s + n), p);
+      p += n;
+    }
+    const c = crc32(d),
+      z = d.length >>> 0;
+    o[p++] = c & 255;
+    o[p++] = (c >>> 8) & 255;
+    o[p++] = (c >>> 16) & 255;
+    o[p++] = c >>> 24;
+    o[p++] = z & 255;
+    o[p++] = (z >>> 8) & 255;
+    o[p++] = (z >>> 16) & 255;
+    o[p++] = z >>> 24;
+    return o;
+  }
+  let VP = 0;
+
+  function rv(b, p, e) {
+    let x = 0,
+      m = 1,
+      c;
+    do {
+      if (p >= e || m > 72057594037927936) return -1;
+      c = b[p++];
+      x += (c & 127) * m;
+      m *= 128;
+    } while (c & 128);
+    VP = p;
+    return x;
+  }
+
+  function ev(v) {
+    const a = [];
+    while (v >= 128) {
+      a.push((v % 128) | 128);
+      v = Math.floor(v / 128);
+    }
+    a.push(v);
+    return new Uint8Array(a);
+  }
+
+  function lenField(f, d) {
+    return concat([ev(f * 8 + 2), ev(d.length), d]);
+  }
+
+  function parse(b, s, e) {
+    const out = [];
+    let p = s;
+    while (p < e) {
+      const ts = p,
+        k = rv(b, p, e);
+      if (k < 8) return null;
+      p = VP;
+      const f = k >>> 3,
+        w = k & 7;
+      if (w === 0) {
+        const v = rv(b, p, e);
+        if (v < 0) return null;
+        out.push({
+          f: f,
+          w: w,
+          s: ts,
+          vs: p,
+          e: VP,
+          v: v
+        });
+        p = VP;
+      } else if (w === 1 || w === 5) {
+        const n = w === 1 ? 8 : 4;
+        if (p + n > e) return null;
+        out.push({
+          f: f,
+          w: w,
+          s: ts,
+          vs: p,
+          e: p + n
+        });
+        p += n;
+      } else if (w === 2) {
+        const l = rv(b, p, e);
+        if (l < 0) return null;
+        p = VP;
+        if (p + l > e) return null;
+        out.push({
+          f: f,
+          w: w,
+          s: ts,
+          vs: p,
+          e: p + l
+        });
+        p += l;
+      } else return null;
+    }
+    return out;
+  }
+
+  function rebuild(b, s, e, fields, edits) {
+    const parts = [];
+    let last = s,
+      changed = false;
+    for (let i = 0; i < fields.length; i++) {
+      const x = fields[i];
+      if (!edits.has(x)) continue;
+      const r = edits.get(x);
+      parts.push(b.subarray(last, x.s));
+      if (r !== DROP) parts.push(r);
+      last = x.e;
+      changed = true;
+    }
+    if (!changed) return null;
+    parts.push(b.subarray(last, e));
+    return concat(parts);
+  }
+  let MARK = {},
+    ALL = [],
+    MARKER_BYTES = null;
+
+  function isIdentChar(c) {
+    return (c >= 97 && c <= 122) || (c >= 65 && c <= 90) || (c >= 48 && c <= 57) || c === 95;
+  }
+
+  function isIdentTail(c) {
+    return (c >= 97 && c <= 122) || (c >= 65 && c <= 90) || (c >= 48 && c <= 57);
+  }
+
+  function indexMarkers(b, s, e) {
+    if (!MARKER_BYTES) MARKER_BYTES = MARKERS.map(m => [m, utf8(m)]);
+    MARK = {};
+    ALL = [];
+    for (let k = 0; k < MARKER_BYTES.length; k++) {
+      const m = MARKER_BYTES[k][0],
+        nb = MARKER_BYTES[k][1],
+        arr = [];
+      if (m === "_ad") {
+        for (let q = s + 2;
+          (q = b.indexOf(0x64, q)) >= 0 && q < e; q++) {
+          if (b[q - 2] !== 0x5f || b[q - 1] !== 0x61) continue;
+          const p = q - 2,
+            nxt = p + 3 < e ? b[p + 3] : 0;
+          if (isIdentTail(nxt)) continue;
+          if (p >= s + 3 && b[p - 3] === 0x69 && b[p - 2] === 0x73 && b[p - 1] === 0x74) continue;
+          if (p >= s + 3 && b[p - 3] === 0x69 && b[p - 2] === 0x74 && b[p - 1] === 0x68) continue;
+          if (nxt === 0x5f && p + 7 < e && b[p + 4] === 0x73 && b[p + 5] === 0x73 && b[p + 6] === 0x70) continue;
+          let idStart = p;
+          while (idStart > s && p - idStart < 48 && isIdentChar(b[idStart - 1])) idStart--;
+          if (p - idStart >= 12 && _hasAscii(b, idStart, idStart + 12, "view_ad_ssp_")) continue;
+          arr.push(p);
+          ALL.push(p);
+          q += 2;
+        }
+      } else {
+        for (let p = s;
+          (p = find(b, nb, p, e)) >= 0; p += nb.length) {
+          arr.push(p);
+          ALL.push(p);
+        }
+      }
+      MARK[m] = arr;
+    }
+    if (ALL.length > 1) ALL.sort((x, y) => x - y);
+  }
+
+  function inRange(arr, s, e) {
+    let lo = 0,
+      hi = arr.length;
+    while (lo < hi) {
+      const mid = (lo + hi) >> 1;
+      if (arr[mid] < s) lo = mid + 1;
+      else hi = mid;
+    }
+    return lo < arr.length && arr[lo] < e;
+  }
+
+  function has(m, s, e) {
+    return inRange(m ? MARK[m] || [] : ALL, s, e);
+  }
+
+  function anyName(b, s, e) {
+    if (b[s] !== 0x0a) return null;
+    const l = rv(b, s + 1, e);
+    if (l < 21 || VP + l > e) return null;
+    const p = VP;
+    if (!_hasAscii(b, p, p + 20, "type.googleapis.com/")) return null;
+    const t = ascii(b, p, p + l);
+    return t ? t.slice(Math.max(t.lastIndexOf("."), t.lastIndexOf("/")) + 1) : null;
+  }
+
+  function kidsOf(b, recs, f) {
+    const r = [];
+    for (let i = 0; i < recs.length; i++) {
+      const x = recs[i];
+      if (x.f === f && x.w === 2) {
+        const k = parse(b, x.vs, x.e);
+        if (k) r.push(k);
+      }
+    }
+    return r;
+  }
+
+  function blocksAt(b, kids) {
+    let level = [kids];
+    for (const f of [2, 5, 1]) {
+      const next = [];
+      for (const k of level)
+        for (const c of kidsOf(b, k, f)) next.push(c);
+      level = next;
+      if (!level.length) break;
+    }
+    return level;
+  }
+
+  function wrapsAny(b, k) {
+    if (anyName(b, k.vs, k.e)) return true;
+    const w = parse(b, k.vs, k.e);
+    return !!w && w.some(z => z.f === 2 && z.w === 2 && anyName(b, z.vs, z.e));
+  }
+
+  function adBlock(b, k) {
+    return k.some(x =>
+      x.w === 2 && (
+        ((x.f === 3 || x.f === 4) && AD_ANY.indexOf(anyName(b, x.vs, x.e)) >= 0) ||
+        (x.f === 10 && has("AdFeed", x.vs, x.e) && wrapsAny(b, x))
+      )
+    );
+  }
+
+  function adAtPath(b, kids) {
+    return blocksAt(b, kids).some(k => adBlock(b, k));
+  }
+
+  function adOnlyAtPath(b, kids) {
+    const l = blocksAt(b, kids);
+    return l.length > 0 && l.every(k => adBlock(b, k));
+  }
+
+  function isAdElement(b, x, kids) {
+    for (let i = 0; i < kids.length; i++) {
+      const k = kids[i];
+      if (k.w !== 2 || (k.f !== 1 && k.f !== 2 && k.f !== 10)) continue;
+      if (k.f === 10 && has("AdFeed", k.vs, x.e) && wrapsAny(b, k)) return true;
+      const t = anyName(b, k.vs, k.e);
+      if (t) {
+        if (AD_ANY.indexOf(t) >= 0) return true;
+        if (x.f === 1 && k.f === 2 && t === "DetailSectionExtraInfo" && (_hasAscii(b, k.vs, k.e, "mod_trailer_ad") || _hasAscii(b, k.vs, k.e, "mod_recommend_ad"))) return true;
+      }
+    }
+    if (x.f === 2 && has("VIPActivityEntry", x.vs, x.e)) {
+      const f4 = kids.find(k => k.f === 4 && k.w === 2);
+      if (f4 && ascii(b, f4.vs, f4.e) === "vip_bar_section") return true;
+    }
+    if (x.f === 1 && has("InnerAd", x.vs, x.e) && _hasAscii(b, x.vs, x.e, "InnerAdOperateCarouselExtraInfo")) return true;
+    const f1 = kids.find(k => k.f === 1 && k.w === 2),
+      f2 = kids.find(k => k.f === 2 && k.w === 2);
+    if (f1 && f2) {
+      if (x.f === 1 && f1.e - f1.vs < 64 && !kids.some(z => z.f > 2)) {
+        const slotId = ascii(b, f1.vs, f1.e);
+        if (slotId && /(?:^ad_|_ad_|_ad$|^mod_ad)/.test(slotId)) return true;
+      }
+      if (f2.e - f2.vs > 3 && f2.e - f2.vs < 64) {
+        const t = ascii(b, f2.vs, f2.e),
+          id = ascii(b, f1.vs, f1.e);
+        if (t && id && DROP_MODULES.indexOf(t) >= 0 && /\.\d+\.\d+$/.test(id)) return true;
+        if (t && id !== null && /^[a-z0-9_]+$/.test(t) && /(^ad_|_ad_|_ad$|^mod_ad|adfeed$)/.test(t) && (id === "" || /\.\d+\.\d+$/.test(id) || /^(?:ad_block_|mod_ad)/.test(id))) return true;
+        if (id && /^(?:ad_block_\d+|mod_adfeed)$/.test(id) && (has("AdFeed", x.vs, x.e) || has("InnerAd", x.vs, x.e))) return true;
+        if (x.f === 1 && t && id !== null && /^[a-z0-9_]+$/i.test(t) && has("AdFeed", x.vs, x.e) && !kids.some(z => z.f === 4 && z.w === 2) && _hasAscii(b, x.vs, x.e, "type.googleapis.com/com.tencent.qqlive.protocol.pb.AdFeedInfo")) return true;
+      }
+    }
+    if ((!f1 || f1.e === f1.vs || ascii(b, f1.vs, f1.e) === "outerPaster") && (has("AdFeed", x.vs, x.e) || has("InnerAd", x.vs, x.e)) && adAtPath(b, kids)) return true;
+    if (adOnlyAtPath(b, kids)) return true;
+    if ((x.f === 1 || x.f === 3) && adBlock(b, kids)) return true;
+    return false;
+  }
+
+  function clean(b, s, e, depth, preFs) {
+    if (depth > 48 || !has(null, s, e)) return null;
+    const fs = preFs || parse(b, s, e);
+    if (!fs) return null;
+    const edits = new Map();
+    for (let i = 0; i < fs.length; i++) {
+      const x = fs[i];
+      if (x.w !== 2 || x.e - x.vs < 2 || !has(null, x.vs, x.e)) continue;
+      const kids = parse(b, x.vs, x.e);
+      if (!kids || !kids.length) continue;
+      if (isAdElement(b, x, kids)) {
+        edits.set(x, DROP);
+        continue;
+      }
+      const r = clean(b, x.vs, x.e, depth + 1, kids);
+      if (r) edits.set(x, lenField(x.f, r));
+    }
+    return rebuild(b, s, e, fs, edits);
+  }
+
+  function transform(b, s, e) {
+    const hasPc = _hasAscii(b, s, e, "personal_center_page");
+    if (!ALL.length && !hasPc) return null;
+    const top = parse(b, s, e);
+    if (!top) return null;
+    if (hasPc) {
+      const f5 = top.find(x => x.f === 5 && x.w === 2 && _hasAscii(b, x.vs, x.e, "personal_center_page"));
+      if (f5) {
+        const edits = new Map();
+        for (const x of top)
+          if (x.w === 2 && x !== f5 && _hasAscii(b, x.vs, x.e, "pb.AdFeed")) edits.set(x, DROP);
+        const cf5 = clean(b, f5.vs, f5.e, 1);
+        if (cf5) edits.set(f5, lenField(5, cf5));
+        if (edits.size) return rebuild(b, s, e, top, edits);
+      }
+    }
+    return clean(b, s, e, 0, top);
+  }
+
+  function onTrpcResponse(raw) {
+    let u8 = raw,
+      gz = false;
+    if (u8[0] === 0x1f && u8[1] === 0x8b) {
+      u8 = gunzip(u8);
+      gz = true;
+    }
+    if (u8.length < 16 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
+    const total = u32(u8, 4),
+      hl = (u8[8] << 8) | u8[9],
+      he = 16 + hl;
+    if (total !== u8.length || he > total || total - he < 64) return null;
+    if (isChanList(u8, he)) {
+      const rc = txChanFrame(u8);
+      return rc ? (gz ? gzip(rc) : rc) : null;
+    }
+    const headEnd = Math.min(total, he + 260);
+    if (_hasAscii(u8, he, headEnd, "pb.PBChannelListResponse") || _hasAscii(u8, he, headEnd, "pb.GetTabListRsp")) return null;
+    indexMarkers(u8, he, total);
+    const body = transform(u8, he, total);
+    if (!body) return null;
+    const out = concat([u8.subarray(0, he), body]);
+    put32(out, 4, out.length);
+    return gz ? gzip(out) : out;
+  }
+
+  function onRawPbResponse(raw) {
+    let u8 = raw,
+      gz = false;
+    if (u8[0] === 0x1f && u8[1] === 0x8b) {
+      u8 = gunzip(u8);
+      gz = true;
+    }
+    if (u8.length < 64 || u8[0] !== 0x0a) return null;
+    indexMarkers(u8, 0, u8.length);
+    const body = transform(u8, 0, u8.length);
+    if (!body) return null;
+    return gz ? gzip(body) : body;
+  }
+
+  function jHead(b, p) {
+    const c = b[p];
+    let tag = c >> 4;
+    const t = c & 15;
+    p++;
+    if (tag === 15) tag = b[p++];
+    VP = p;
+    return [tag, t];
+  }
+
+  function jInt(b, p) {
+    const h = jHead(b, p);
+    p = VP;
+    let v;
+    if (h[1] === 12) v = 0;
+    else if (h[1] === 0) {
+      v = (b[p] << 24) >> 24;
+      p += 1;
+    } else if (h[1] === 1) {
+      v = ((b[p] << 24) >> 16) | b[p + 1];
+      p += 2;
+    } else if (h[1] === 2) {
+      v = u32(b, p) | 0;
+      p += 4;
+    } else if (h[1] === 3) {
+      v = u32(b, p) * 4294967296 + u32(b, p + 4);
+      p += 8;
+    } else throw new Error("jint");
+    VP = p;
+    return v;
+  }
+
+  function jSkip(b, p, t, e) {
+    let q;
+    switch (t) {
+      case 0:
+        q = p + 1;
+        break;
+      case 1:
+        q = p + 2;
+        break;
+      case 2:
+      case 4:
+        q = p + 4;
+        break;
+      case 3:
+      case 5:
+        q = p + 8;
+        break;
+      case 6:
+        q = p + 1 + b[p];
+        break;
+      case 7:
+        q = p + 4 + u32(b, p);
+        break;
+      case 8:
+      case 9: {
+        const n = jInt(b, p) * (t === 8 ? 2 : 1);
+        q = VP;
+        for (let i = 0; i < n; i++) {
+          const h = jHead(b, q);
+          q = jSkip(b, VP, h[1], e);
+        }
+        break;
+      }
+      case 10: {
+        q = p;
+        for (;;) {
+          const h = jHead(b, q);
+          q = VP;
+          if (h[1] === 11) break;
+          q = jSkip(b, q, h[1], e);
+        }
+        break;
+      }
+      case 11:
+      case 12:
+        q = p;
+        break;
+      case 13: {
+        jHead(b, p);
+        const n = jInt(b, VP);
+        q = VP + n;
+        break;
+      }
+      default:
+        throw new Error("jtype");
+    }
+    if (q > e) throw new Error("jover");
+    return q;
+  }
+
+  function jFields(b, s, e) {
+    const out = [];
+    let p = s;
+    while (p < e) {
+      const h = jHead(b, p),
+        vs = VP;
+      if (h[1] === 11) throw new Error("jend");
+      const q = jSkip(b, vs, h[1], e);
+      out.push({
+        tag: h[0],
+        t: h[1],
+        s: p,
+        vs: vs,
+        e: q
+      });
+      p = q;
+    }
+    return out;
+  }
+
+  function jHeadEnc(tag, t) {
+    return tag < 15 ? [(tag << 4) | t] : [0xf0 | t, tag];
+  }
+
+  function jIntEnc(tag, v) {
+    if (v === 0) return new Uint8Array(jHeadEnc(tag, 12));
+    if (v >= -128 && v <= 127) return new Uint8Array(jHeadEnc(tag, 0).concat([v & 255]));
+    if (v >= -32768 && v <= 32767) return new Uint8Array(jHeadEnc(tag, 1).concat([(v >> 8) & 255, v & 255]));
+    return new Uint8Array(jHeadEnc(tag, 2).concat([(v >>> 24) & 255, (v >>> 16) & 255, (v >>> 8) & 255, v & 255]));
+  }
+
+  function jStrEnc(tag, d) {
+    if (d.length < 256) return concat([new Uint8Array(jHeadEnc(tag, 6).concat([d.length])), d]);
+    const h = new Uint8Array(jHeadEnc(tag, 7).concat([0, 0, 0, 0]));
+    put32(h, h.length - 4, d.length);
+    return concat([h, d]);
+  }
+
+  function jSimpleList(tag, d) {
+    return concat([new Uint8Array(jHeadEnc(tag, 13).concat([0])), jIntEnc(0, d.length), d]);
+  }
+
+  function jUtf8Str(b, x) {
+    return x.t === 6 ? text(b, x.vs + 1, x.e) : (x.t === 7 ? text(b, x.vs + 4, x.e) : null);
+  }
+
+  function jRebuild(b, s, e, fields, edits) {
+    const parts = [];
+    let last = s,
+      changed = false;
+    for (const x of fields) {
+      if (!edits.has(x)) continue;
+      parts.push(b.subarray(last, x.s));
+      const r = edits.get(x);
+      if (r !== DROP) parts.push(r);
+      last = x.e;
+      changed = true;
+    }
+    if (!changed) return null;
+    parts.push(b.subarray(last, e));
+    return concat(parts);
+  }
+
+  function fixPauseAd(b, s, e) {
+    const fs = jFields(b, s, e),
+      edits = new Map();
+    const w = fs.find(x => x.tag === 1 && x.t === 10 && b[x.e - 1] === 0x0b);
+    if (w) {
+      const ws = jFields(b, w.vs, w.e - 1),
+        l = ws.find(x => x.tag === 1 && x.t === 13);
+      if (l) {
+        jHead(b, l.vs);
+        const n = jInt(b, VP),
+          ds = VP;
+        if (ds + n === l.e && n > 0 && (_hasAscii(b, ds, l.e, "livemsg") || _hasAscii(b, ds, l.e, "ad_pause") || _hasAscii(b, ds, l.e, "pgdt"))) {
+          const we = new Map();
+          const c0 = ws.find(x => x.tag === 0 && (x.t === 0 || x.t === 1 || x.t === 2));
+          if (c0) we.set(c0, jIntEnc(0, 0));
+          let inner = null;
+          try {
+            inner = jFields(b, ds, l.e);
+          } catch (err) {
+            inner = null;
+          }
+          const list = inner && inner.find(x => x.tag === 0 && x.t === 9);
+          if (list && jInt(b, list.vs) > 0) {
+            we.set(l, jSimpleList(1, concat([new Uint8Array(jHeadEnc(0, 9)), jIntEnc(0, 0)])));
+          } else {
+            we.set(l, jSimpleList(1, new Uint8Array(0)));
+          }
+          edits.set(w, concat([b.subarray(w.s, w.vs), jRebuild(b, w.vs, w.e - 1, ws, we), new Uint8Array([0x0b])]));
+        }
+      }
+    }
+    const f8 = fs.find(x => x.tag === 8 && x.t === 10 && b[x.e - 1] === 0x0b);
+    if (f8 && _hasAscii(b, f8.vs, f8.e, '"aid"')) {
+      const f8s = jFields(b, f8.vs, f8.e - 1),
+        ordList = f8s.find(x => x.tag === 0 && x.t === 9);
+      if (ordList && jInt(b, ordList.vs) > 0) {
+        const e8 = new Map();
+        e8.set(ordList, concat([new Uint8Array(jHeadEnc(0, 9)), jIntEnc(0, 0)]));
+        edits.set(f8, concat([b.subarray(f8.s, f8.vs), jRebuild(b, f8.vs, f8.e - 1, f8s, e8), new Uint8Array([0x0b])]));
+      }
+    }
+    return edits.size ? jRebuild(b, s, e, fs, edits) : null;
+  }
+
+  function fixSplash(b, s, e) {
+    if (!_hasAscii(b, s, e, "ad_splash") && !_hasAscii(b, s, e, "SpaServerData")) return null;
+    const fs = jFields(b, s, e),
+      edits = new Map();
+    for (const x of fs)
+      if ((x.tag === 2 || x.tag === 3 || x.tag === 4) && x.t === 9 && jInt(b, x.vs) > 0) edits.set(x, concat([new Uint8Array(jHeadEnc(x.tag, 9)), jIntEnc(0, 0)]));
+    return edits.size ? jRebuild(b, s, e, fs, edits) : null;
+  }
+
+  function pbVar(b, p) {
+    let r = 0,
+      m = 1,
+      x;
+    do {
+      if (p >= b.length) throw new Error("pbvar");
+      x = b[p++];
+      r += (x & 127) * m;
+      m *= 128;
+    } while (x & 128 && m < 2 ** 63);
+    PV = p;
+    return r;
+  }
+  var PV = 0;
+
+  function pbFields(b, s, e) {
+    const out = [];
+    let p = s;
+    while (p < e) {
+      const fs = p,
+        k = pbVar(b, p);
+      p = PV;
+      const f = Math.floor(k / 8),
+        w = k % 8;
+      if (f === 0) throw new Error("pbf0");
+      let vs = p,
+        ve, val = null;
+      if (w === 0) {
+        val = pbVar(b, p);
+        p = PV;
+        ve = p;
+      } else if (w === 2) {
+        const l = pbVar(b, p);
+        vs = PV;
+        ve = vs + l;
+        if (ve > e) throw new Error("pblen");
+        p = ve;
+      } else if (w === 1) {
+        ve = p + 8;
+        p = ve;
+      } else if (w === 5) {
+        ve = p + 4;
+        p = ve;
+      } else throw new Error("pbw");
+      if (p > e) throw new Error("pbend");
+      out.push({
+        f,
+        w,
+        s: fs,
+        e: p,
+        vs,
+        ve,
+        val
+      });
+    }
+    if (p !== e) throw new Error("pbtrail");
+    return out;
+  }
+
+  function pbVarEnc(v) {
+    const o = [];
+    do {
+      let x = v % 128;
+      v = Math.floor(v / 128);
+      if (v > 0) x |= 128;
+      o.push(x);
+    } while (v > 0);
+    return new Uint8Array(o);
+  }
+
+  function pbLen(f, bytes) {
+    return concat([pbVarEnc(f * 8 + 2), pbVarEnc(bytes.length), bytes]);
+  }
+
+  function pbOne(b, list, f) {
+    const x = list.filter(z => z.f === f);
+    if (x.length !== 1) throw new Error("pbone" + f);
+    return x[0];
+  }
+
+  function pbStr(b, x) {
+    return ascii(b, x.vs, x.ve);
+  }
+
+  function pbRebuild(b, s, e, fn) {
+    const parts = [];
+    for (const x of pbFields(b, s, e)) {
+      const r = fn(x);
+      if (r === undefined) parts.push(b.subarray(x.s, x.e));
+      else if (r !== null) parts.push(r);
+    }
+    return concat(parts);
+  }
+
+  function ownSplashArg() {
+    return !/(?:^|&)own_splash=(?:0|false)(?:&|$)/.test(typeof $argument === "string" ? $argument : "");
+  }
+
+  function ownSplashReady() {
+    if (!ownSplashArg()) return false;
+    let t = 0;
+    try {
+      t = Number($persistentStore.read("txhd_own_splash_ts") || 0);
+    } catch (err) {
+      return false;
+    }
+    return t > 0 && Date.now() - t >= 0 && Date.now() - t < 6 * 86400000;
+  }
+
+  function ownSplashMark(ok) {
+    try {
+      $persistentStore.write(ok ? String(Date.now()) : "0", "txhd_own_splash_ts");
+    } catch (err) {}
+  }
+
+  function ownSplashOrder(b, o) {
+    const md5 = "8395b5f29fe4e2c62deccf51c736aa86",
+      sha = "039ab23e4fb8c3fb56fb2633e3b1e8c85079ce9c25428be60f1e94320710780c";
+    const url = "http://pgdt.gtimg.cn/141/20204/snscosdownload/SZ/reserved/7478686473706c6173686c6f676f31380000008d00004eec?ck=" + md5 + "&m=" + md5 + "&sha256=" + sha + "&md5=" + md5;
+    let hit = 0;
+    const out = pbRebuild(b, o.vs, o.ve, x => {
+      if (x.f !== 2 || x.w !== 2) return undefined;
+      return pbLen(2, pbRebuild(b, x.vs, x.ve, y => {
+        if (y.f !== 2 || y.w !== 2) return undefined;
+        return pbLen(2, pbRebuild(b, y.vs, y.ve, z => {
+          if (z.w !== 2) return undefined;
+          if (z.f === 3) return null;
+          if (z.f === 4) return pbLen(4, concat([pbLen(1, new Uint8Array(0)), pbLen(2, new Uint8Array(0))]));
+          if (z.f !== 2) return undefined;
+          return pbLen(2, pbRebuild(b, z.vs, z.ve, q => {
+            if (q.f !== 3 || q.w !== 2) return undefined;
+            return pbLen(3, pbRebuild(b, q.vs, q.ve, r => {
+              if (r.f !== 1 || r.w !== 2) return undefined;
+              if (!/^https?:\/\//.test(pbStr(b, r))) throw new Error("ourl");
+              hit++;
+              return pbLen(1, utf8(url));
+            }));
+          }));
+        }));
+      }));
+    });
+    if (hit !== 1) throw new Error("ohit" + hit);
+    return out;
+  }
+
+  function ownSplashL6(b, s6, e6) {
+    const l6 = pbFields(b, s6, e6);
+    const orders = l6.filter(x => x.f === 3 && x.w === 2),
+      days = l6.filter(x => x.f === 1 && x.w === 2),
+      sch = l6.filter(x => x.f === 2 && x.w === 2);
+    if (!orders.length || !days.length) throw new Error("o6");
+    const refIds = new Set();
+    const dayInfo = days.map(d => {
+      const fs = pbFields(b, d.vs, d.ve),
+        e4 = fs.filter(x => x.f === 4 && x.w === 2),
+        e5 = fs.filter(x => x.f === 5 && x.w === 2),
+        dt = pbOne(b, fs, 1);
+      const ids = e4.map(x => pbStr(b, pbOne(b, pbFields(b, x.vs, x.ve), 1)));
+      ids.forEach(i => refIds.add(i));
+      return {
+        d,
+        dt,
+        e4,
+        e5,
+        ids
+      };
+    });
+    let tpl = null,
+      tid = "";
+    for (const o of orders) {
+      const of = pbFields(b, o.vs, o.ve);
+      const id = pbStr(b, pbOne(b, pbFields(b, pbOne(b, of, 1).vs, pbOne(b, of, 1).ve), 1));
+      if (!refIds.has(id)) continue;
+      const c2 = of.find(x => x.f === 2 && x.w === 2);
+      if (!c2) continue;
+      const c22 = pbFields(b, c2.vs, c2.ve).find(x => x.f === 2 && x.w === 2);
+      if (!c22) continue;
+      const l22 = pbFields(b, c22.vs, c22.ve),
+        t = l22.find(x => x.f === 1 && x.w === 0),
+        cr = l22.find(x => x.f === 2 && x.w === 2);
+      if (!t || t.val !== 4 || !cr) continue;
+      const crl = pbFields(b, cr.vs, cr.ve),
+        kind = crl.find(x => x.f === 2 && x.w === 0);
+      if (!kind || kind.val !== 1 || !crl.find(x => x.f === 3 && x.w === 2)) continue;
+      tpl = o;
+      tid = id;
+      break;
+    }
+    if (!tpl) throw new Error("otpl");
+    let t4 = null,
+      t5 = null;
+    for (const di of dayInfo) {
+      const i = di.ids.indexOf(tid);
+      if (i >= 0 && di.e5.length === di.e4.length) {
+        t4 = di.e4[i];
+        t5 = di.e5[i];
+        break;
+      }
+    }
+    if (!t4 || !t5) throw new Error("ot45");
+    const parts = [];
+    for (const di of dayInfo) parts.push(pbLen(1, concat([b.subarray(di.dt.s, di.dt.e), b.subarray(t4.s, t4.e), b.subarray(t5.s, t5.e)])));
+    if (sch.length) parts.push(pbLen(2, pbRebuild(b, sch[0].vs, sch[0].ve, x => (x.f === 1 && x.w === 2) ? pbLen(1, utf8(tid)) : undefined)));
+    parts.push(pbLen(3, ownSplashOrder(b, tpl)));
+    for (const x of l6)
+      if (x.f !== 1 && x.f !== 2 && x.f !== 3) parts.push(b.subarray(x.s, x.e));
+    return concat(parts);
+  }
+
+  function onSplashPreload(u8) {
+    if (u8.length < 200 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
+    const total = u32(u8, 4),
+      he = 16 + ((u8[8] << 8) | u8[9]);
+    if (total !== u8.length || he >= total) return null;
+    const top = pbFields(u8, he, total);
+    if (top.length !== 1 || top[0].f !== 2 || top[0].w !== 2) return null;
+    const l2 = pbFields(u8, top[0].vs, top[0].ve),
+      f6 = l2.filter(x => x.f === 6 && x.w === 2);
+    if (f6.length !== 1) return null;
+    let n6 = null;
+    if (ownSplashArg()) {
+      try {
+        n6 = ownSplashL6(u8, f6[0].vs, f6[0].ve);
+      } catch (err) {
+        n6 = null;
+      }
+    }
+    const nl2 = concat(l2.filter(x => x.f !== 6 || n6).map(x => x.f === 6 ? pbLen(6, n6) : u8.subarray(x.s, x.e)));
+    const out = concat([u8.subarray(0, he), pbLen(2, nl2)]);
+    put32(out, 4, out.length);
+    ownSplashMark(!!n6);
+    return out;
+  }
+
+  function ownSplashEmpty(u8, he) {
+    const out = concat([u8.subarray(0, he), pbLen(2, new Uint8Array(0))]);
+    put32(out, 4, out.length);
+    return out;
+  }
+
+  function fixAdSdkConfig(b, s, e) {
+    const fs = jFields(b, s, e),
+      jf = fs.find(x => x.tag === 1 && (x.t === 6 || x.t === 7));
+    if (!jf) return null;
+    const js = jUtf8Str(b, jf);
+    if (!js) return null;
+    let o;
+    try {
+      o = JSON.parse(js);
+    } catch (err) {
+      return null;
+    }
+    if (!o || typeof o !== "object" || !o.splashConfig) return null;
+    const sp = o.splashConfig;
+    const _own = ownSplashReady();
+    sp.splashAdClose = false;
+    sp.coldLaunchAdTotalTimeoutIntervalMS = _own ? 1900 : 1000;
+    sp.hotLaunchAdTotalTimeoutIntervalMS = 0;
+    sp.splashRealtimePollTimeout = _own ? 300 : 0;
+    sp.hotSplashRealtimePollTimeout = 0;
+    sp.splashPreloadTimeout = 0;
+    sp.splashCpmMaxRetrytimes = 0;
+    sp.splashRealtimePollMaxRetryTimes = 0;
+    sp.splashPreloadRetryTimes = 0;
+    sp.enableHotLaunchSplashAd = false;
+    sp.isLandscapeHotStartSplashOpen = false;
+    sp.enableNoCacheOnlineSelect = false;
+    sp.isSupportOnlineSelectCPD = false;
+    sp.isSupportMergeLongTermSplashAd = false;
+    sp.disableLocalOrderSelection = !_own;
+    sp.isQuicNetworkFrame = false;
+    sp.splashQuicStrategy = 0;
+    if (o.richMediaConfig && typeof o.richMediaConfig === "object") o.richMediaConfig.splashRichAdTimeoutInterval = 0;
+    if (o.pendantAdConfig && typeof o.pendantAdConfig === "object") {
+      o.pendantAdConfig.openStatus = false;
+      o.pendantAdConfig.showTimesPerDay = 0;
+      o.pendantAdConfig.openPage = [];
+    }
+    if (o.feedAdConfig && typeof o.feedAdConfig === "object") o.feedAdConfig.enableFilterCachedFeedsAd = true;
+    if (o.insideVideoAdConfig && typeof o.insideVideoAdConfig === "object") {
+      o.insideVideoAdConfig.enableVideoCache = false;
+      o.insideVideoAdConfig.maxVideoCacheCount = 0;
+      o.insideVideoAdConfig.maxRewardAdCacheCount = 0;
+    }
+    if (o.wvpConfig && typeof o.wvpConfig === "object") o.wvpConfig.enableLandingPagePreload = false;
+    const edits = new Map();
+    edits.set(jf, jStrEnc(1, utf8(JSON.stringify(o))));
+    return jRebuild(b, s, e, fs, edits);
+  }
+
+  function onAbConfig(raw) {
+    let u8 = raw,
+      gz = false;
+    if (u8[0] === 0x1f && u8[1] === 0x8b) {
+      u8 = gunzip(u8);
+      gz = true;
+    }
+    const top = parse(u8, 0, u8.length);
+    if (!top || !top.some(x => x.f === 1 && x.w === 0 && x.v === 100) || !top.some(x => x.f === 3 && x.w === 2)) return null;
+    const KEY = "simple_mode_config",
+      kb = utf8(KEY);
+    let out = null,
+      found = false;
+    for (const x of top) {
+      if (x.f !== 3 || x.w !== 2 || find(u8, kb, x.vs, x.e) < 0) continue;
+      const ef = parse(u8, x.vs, x.e),
+        k = ef && ef.find(z => z.f === 1 && z.w === 2),
+        v = ef && ef.find(z => z.f === 2 && z.w === 2);
+      if (!k || !v || ascii(u8, k.vs, k.e) !== KEY) continue;
+      found = true;
+      const vf = parse(u8, v.vs, v.e),
+        j = vf && vf.find(z => z.f === 1 && z.w === 2);
+      if (!j) return null;
+      let o;
+      try {
+        o = JSON.parse(text(u8, j.vs, j.e));
+      } catch (err) {
+        return null;
+      }
+      if (!o || typeof o !== "object") return null;
+      const lc = o.launch_config && typeof o.launch_config === "object" ? o.launch_config : {};
+      if (o.enable === 1 && lc.enable === 1 && lc.delay_create_tab_enable === 1) return null;
+      o.enable = 1;
+      lc.enable = 1;
+      lc.delay_create_tab_enable = 1;
+      if (typeof lc.delay_create_tab_whitelist !== "string") lc.delay_create_tab_whitelist = "";
+      o.launch_config = lc;
+      const vm = new Map();
+      vm.set(j, lenField(1, utf8(JSON.stringify(o))));
+      const em = new Map();
+      em.set(v, lenField(2, rebuild(u8, v.vs, v.e, vf, vm)));
+      const ed = new Map();
+      ed.set(x, lenField(3, rebuild(u8, x.vs, x.e, ef, em)));
+      out = rebuild(u8, 0, u8.length, top, ed);
+      break;
+    }
+    if (!found) {
+      const js = JSON.stringify({
+        enable: 1,
+        launch_config: {
+          enable: 1,
+          delay_create_tab_enable: 1,
+          delay_create_tab_whitelist: ""
+        },
+        feature_config: {
+          enable: 0,
+          tab_bar_cut_enable: 0,
+          tab_bar_cut_whitelist: ""
+        }
+      });
+      out = concat([u8, lenField(3, concat([lenField(1, kb), lenField(2, concat([lenField(1, utf8(js)), ev(16), ev(11276), lenField(4, kb)]))]))]);
+    }
+    if (!out) return null;
+    return gz ? gzip(out) : out;
+  }
+
+  function onJce(b) {
+    const n = b.length;
+    if (n < 100 || b[0] !== 0x13 || u32(b, 1) !== n || b[n - 1] !== 0x03) return null;
+    const cmd = (b[8] << 16) | (b[9] << 8) | b[10];
+    const fix =
+      cmd === 129196 ? fixPauseAd :
+      cmd === 129513 ? fixAdSdkConfig :
+      cmd === 129279 ? fixSplash : null;
+    if (!fix) return null;
+    const gz = find(b, [0x1f, 0x8b, 0x08], 60, Math.min(n, 140));
+    if (gz < 4) return null;
+    const inner = gunzip(b.subarray(gz, n - 1)),
+      m = inner.length;
+    if (u32(b, gz - 4) !== m || m < 18 || inner[0] !== 0x26 || u32(inner, 1) !== m || inner[m - 1] !== 0x28) return null;
+    const top = jFields(inner, 16, m - 1),
+      body = top.find(x => x.tag === 1 && x.t === 13);
+    if (!body) return null;
+    jHead(inner, body.vs);
+    const bl = jInt(inner, VP),
+      bs = VP;
+    if (bs + bl !== body.e) return null;
+    const nb = fix(inner, bs, bs + bl);
+    if (!nb) return null;
+    const ni = concat([inner.subarray(0, body.s), jSimpleList(1, nb), inner.subarray(body.e, m)]);
+    put32(ni, 1, ni.length);
+    const head = b.slice(0, gz);
+    put32(head, gz - 4, ni.length);
+    const out = concat([head, gzip(ni), new Uint8Array([0x03])]);
+    put32(out, 1, out.length);
+    return out;
+  }
+  try {
+    let r = null;
+    if (_host === "i.video.qq.com") r = onTrpcResponse(_b0);
+    else if (_host === "iacc.qq.com") r = onJce(_b0);
+    else if (_host === "bypass.video.qq.com") r = onRawPbResponse(_b0);
+    else if (_host === "config.ab.qq.com") r = onAbConfig(_b0);
+    if (!r) {
+      _done({});
+      return;
+    }
+    _done(typeof $task !== "undefined" ? {
+      bodyBytes: toBuf(r)
+    } : {
+      body: r
+    });
+  } catch (e) {
+    _done({});
+  }
+})();
```
</details>
- Scripts/mirrors/Hey-sayiwanna/Txvideoad.surge.v1.21.js · 新增成功 · +1382 / -0

<details>
<summary>展开差异（+1382 / -0）</summary>

```diff
@@ -0,0 +1,1382 @@
+/*
+ * Txvideoad.surge.v1.21.js（v1.21：删除顶部频道栏里被强推的新剧 / 活动专题标签；其余逻辑与 Txvideoad.surge.js 相同）
+ * Upstream logic: TG@ZenMoFiShi (TxvideoAD.snippet / Txvideoad.js, 2026-11-03)
+ * Surge adaptation: Dual support for Surge ($request.body / $response.body Uint8Array)
+ * and Quantumult X (bodyBytes ArrayBuffer), plus Surge module arguments.
+ */
+(() => {
+  function parseArgs(raw) {
+    const out = {
+      cut_tabs: "0",
+      drop_more: "1"
+    };
+    if (typeof raw !== "string" || !raw) return out;
+    for (const part of raw.split("&")) {
+      const eq = part.indexOf("=");
+      if (eq > 0) out[decodeURIComponent(part.slice(0, eq).trim())] = decodeURIComponent(part.slice(eq + 1).trim());
+    }
+    return out;
+  }
+  const ARGS = parseArgs(typeof $argument !== "undefined" ? $argument : "");
+  const ENABLE_CUT_TABS = ARGS.cut_tabs === "1" || ARGS.cut_tabs === "true";
+  const ENABLE_DROP_MORE = ARGS.drop_more !== "0" && ARGS.drop_more !== "false";
+
+  const TAB_DROP_KEYS = ENABLE_CUT_TABS ? ["smallvideo_entrance", "goods_entrance"] : [];
+  const TAB_DROP_TITLES = ENABLE_CUT_TABS ? ["短剧", "好物"] : [];
+  const TAB_CUT_WHITELIST = "0;2;4";
+  const AD_ANY = ["AdResponseInfo", "InnerAdPromotionEventList", "InnerAdCommonPromotionEventActivityList", "LoadingConfig", "PreloadResourceInfo", "AdFeedInfo"];
+  const DROP_MODULES = ENABLE_DROP_MORE ? ["user_center_more_function"] : [];
+  const AD_MODULE_IDS = ["outerPaster"];
+  const FEED_MODULE_TAGS = ["waterfall_feeds_module_mergeid"];
+  const MARKERS = ["AdFeedInfo", "AdResponseInfo", "InnerAd", "LoadingConfig", "PreloadResourceInfo", "GetTabListRsp", "_ad", "teenager_popup_ctrl"].concat(DROP_MODULES);
+  const BLOCK_FUNCS = [
+    "/trpc.business_splash.ad_ssp_splash.splashService/GetSplashPreload",
+    "/trpc.business_splash.ad_ssp_splash.splashService/GetSplashRealtimePoll",
+    "/trpc.business_inside_video.ad_ssp_time_point.push_ad_point/GetPushAd",
+    "/trpc.business_inside_video.ad_ssp_time_point.push_ad_point/GetPushAdPoint",
+    "/trpc.business_inside_video.ad_ssp_widget.Widget/GetSpeedPanelAd",
+    "/trpc.business_feeds.video_ad_ssp_feeds.ServerAdFeedsVideo/GetSlotAdData",
+    "/trpc.business_feeds.video_ad_ssp_feeds.ServerAdFeedsVideo/GetSearchAdData",
+    "/trpc.business_feeds.video_ad_ssp_feeds.ServerAdFeedsVideo/GetDownloadAdData",
+    "/trpc.business_feeds.video_ad_ssp_feeds.Independent/GetAds",
+    "/trpc.business_feeds.video_ad_ssp_feeds.Independent/GetUnifiedRefreshAds",
+    "/trpc.vipcontent.promotional_slot.PromotionalSlot/InPlayTouchpoints",
+    "/trpc.vip_ad_promotion.promotion.PromotionHub/GetPromotionHub",
+    "/trpc.video_pay_ffgn.vipcenter.VCUpgradeDialogService/getUpgradeDialogData",
+    "/trpc.activity.memberExperience.ActivityTcp/getHomeGrowPopupUrl",
+    "/trpc.reward_ad_ssp.reward_judgment.pendant/GetRewardPendant",
+    "/trpc.business_feeds.video_ad_ssp_feeds.ServerAdFeedsVideo/GetPersonalCenterAdData"
+  ];
+  const JCE_TEEN_CONFIG = 89738;
+  const JCE_PLAY_TIPS = 126577;
+  // 播放器贴片广告(前贴/中插)，body tag2 为广告单列表
+  const JCE_ROLL_ADS = [129278, 130273];
+  // 暂停广告，body tag1.tag1 为包着广告单列表的 simple list
+  const JCE_PAUSE_AD = 129196;
+  const JCE_SPLASH = 129279;
+  const DROP = {};
+
+  function utf8(s) {
+    const e = encodeURIComponent(s),
+      a = [];
+    for (let i = 0; i < e.length; i++) {
+      if (e[i] === "%") {
+        a.push(parseInt(e.substr(i + 1, 2), 16));
+        i += 2;
+      } else a.push(e.charCodeAt(i));
+    }
+    return new Uint8Array(a);
+  }
+
+  function text(b, s, e) {
+    let r = "";
+    for (let i = s; i < e; i++) r += "%" + (b[i] < 16 ? "0" : "") + b[i].toString(16);
+    try {
+      return decodeURIComponent(r);
+    } catch (x) {
+      return null;
+    }
+  }
+
+  function ascii(b, s, e) {
+    let r = "";
+    for (let i = s; i < e; i++) {
+      if (b[i] < 32 || b[i] > 126) return null;
+      r += String.fromCharCode(b[i]);
+    }
+    return r;
+  }
+
+  function concat(parts) {
+    let n = 0;
+    for (const p of parts) n += p.length;
+    const o = new Uint8Array(n);
+    let k = 0;
+    for (const p of parts) {
+      o.set(p, k);
+      k += p.length;
+    }
+    return o;
+  }
+
+  function find(h, n, s, e) {
+    const f = n[0],
+      m = n.length;
+    outer: for (let i = s; i <= e - m; i++) {
+      if (h[i] !== f) continue;
+      for (let j = 1; j < m; j++)
+        if (h[i + j] !== n[j]) continue outer;
+      return i;
+    }
+    return -1;
+  }
+
+  function u32(b, p) {
+    return ((b[p] << 24) >>> 0) + (b[p + 1] << 16) + (b[p + 2] << 8) + b[p + 3];
+  }
+
+  function put32(b, p, v) {
+    b[p] = (v >>> 24) & 255;
+    b[p + 1] = (v >>> 16) & 255;
+    b[p + 2] = (v >>> 8) & 255;
+    b[p + 3] = v & 255;
+  }
+
+  function toU8(x) {
+    if (!x) return null;
+    const tag = Object.prototype.toString.call(x);
+    if (tag === "[object Uint8Array]") return x;
+    if (tag === "[object ArrayBuffer]") return new Uint8Array(x);
+    if (ArrayBuffer.isView(x)) return new Uint8Array(x.buffer, x.byteOffset, x.byteLength);
+    return null;
+  }
+
+  function toBuf(u) {
+    return u.buffer.slice(u.byteOffset, u.byteOffset + u.byteLength);
+  }
+
+  const LB = [3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43, 51, 59, 67, 83, 99, 115, 131, 163, 195, 227, 258];
+  const LE = [0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 0];
+  const DB = [1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257, 385, 513, 769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385, 24577];
+  const DE = [0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13];
+  const CLO = [16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15];
+
+  function huff(len, n) {
+    const count = new Uint16Array(16),
+      offs = new Uint16Array(16),
+      sym = new Uint16Array(n);
+    for (let i = 0; i < n; i++) count[len[i]]++;
+    count[0] = 0;
+    for (let i = 1; i < 16; i++) offs[i] = offs[i - 1] + count[i - 1];
+    for (let i = 0; i < n; i++)
+      if (len[i]) sym[offs[len[i]]++] = i;
+    return {
+      count: count,
+      sym: sym
+    };
+  }
+
+  function inflate(src, start) {
+    let ip = start,
+      bb = 0,
+      bc = 0,
+      op = 0,
+      out = new Uint8Array(src.length * 4 + 4096);
+
+    function room(n) {
+      if (op + n <= out.length) return;
+      let l = out.length * 2;
+      while (l < op + n) l *= 2;
+      const o = new Uint8Array(l);
+      o.set(out.subarray(0, op));
+      out = o;
+    }
+
+    function bits(n) {
+      while (bc < n) {
+        if (ip >= src.length) throw new Error("inflate eof");
+        bb |= src[ip++] << bc;
+        bc += 8;
+      }
+      const v = bb & ((1 << n) - 1);
+      bb >>>= n;
+      bc -= n;
+      return v;
+    }
+
+    function dec(h) {
+      let code = 0,
+        first = 0,
+        index = 0;
+      for (let l = 1; l < 16; l++) {
+        code |= bits(1);
+        const c = h.count[l];
+        if (code - c < first) return h.sym[index + (code - first)];
+        index += c;
+        first += c;
+        first <<= 1;
+        code <<= 1;
+      }
+      throw new Error("inflate code");
+    }
+    let fl = null,
+      fd = null;
+    for (;;) {
+      const last = bits(1),
+        type = bits(2);
+      if (type === 0) {
+        bb = 0;
+        bc = 0;
+        const n = src[ip] | (src[ip + 1] << 8);
+        ip += 4;
+        if (ip + n > src.length) throw new Error("inflate stored");
+        room(n);
+        out.set(src.subarray(ip, ip + n), op);
+        op += n;
+        ip += n;
+      } else if (type === 1 || type === 2) {
+        let hl, hd;
+        if (type === 1) {
+          if (!fl) {
+            const l = new Uint8Array(288);
+            for (let i = 0; i < 288; i++) l[i] = i < 144 ? 8 : i < 256 ? 9 : i < 280 ? 7 : 8;
+            fl = huff(l, 288);
+            const d = new Uint8Array(30).fill(5);
+            fd = huff(d, 30);
+          }
+          hl = fl;
+          hd = fd;
+        } else {
+          const nl = bits(5) + 257,
+            nd = bits(5) + 1,
+            nc = bits(4) + 4;
+          const cl = new Uint8Array(19);
+          for (let i = 0; i < nc; i++) cl[CLO[i]] = bits(3);
+          const ch = huff(cl, 19),
+            ls = new Uint8Array(nl + nd);
+          for (let i = 0; i < nl + nd;) {
+            const s = dec(ch);
+            if (s < 16) ls[i++] = s;
+            else {
+              let r, v = 0;
+              if (s === 16) {
+                if (!i) throw new Error("inflate rep");
+                v = ls[i - 1];
+                r = 3 + bits(2);
+              } else if (s === 17) r = 3 + bits(3);
+              else r = 11 + bits(7);
+              if (i + r > nl + nd) throw new Error("inflate rep");
+              while (r--) ls[i++] = v;
+            }
+          }
+          hl = huff(ls.subarray(0, nl), nl);
+          hd = huff(ls.subarray(nl), nd);
+        }
+        for (;;) {
+          let s = dec(hl);
+          if (s < 256) {
+            room(1);
+            out[op++] = s;
+          } else if (s === 256) break;
+          else {
+            s -= 257;
+            if (s >= 29) throw new Error("inflate len");
+            const len = LB[s] + bits(LE[s]),
+              ds = dec(hd);
+            if (ds >= 30) throw new Error("inflate dist");
+            const dist = DB[ds] + bits(DE[ds]);
+            if (dist > op) throw new Error("inflate back");
+            room(len);
+            for (let i = 0; i < len; i++, op++) out[op] = out[op - dist];
+          }
+        }
+      } else throw new Error("inflate type");
+      if (last) break;
+    }
+    return {
+      data: out.subarray(0, op),
+      end: ip
+    };
+  }
+
+  function gunzip(b) {
+    if (b[0] !== 0x1f || b[1] !== 0x8b || b[2] !== 8) throw new Error("not gzip");
+    const f = b[3];
+    let p = 10;
+    if (f & 4) p += 2 + (b[p] | (b[p + 1] << 8));
+    if (f & 8) {
+      while (b[p]) p++;
+      p++;
+    }
+    if (f & 16) {
+      while (b[p]) p++;
+      p++;
+    }
+    if (f & 2) p += 2;
+    const r = inflate(b, p);
+    if (r.end + 8 > b.length) throw new Error("gzip trailer");
+    const isize = (b[r.end + 4] | (b[r.end + 5] << 8) | (b[r.end + 6] << 16) | (b[r.end + 7] << 24)) >>> 0;
+    if (isize !== (r.data.length >>> 0)) throw new Error("gzip size");
+    return r.data;
+  }
+  let CRC = null;
+
+  function crc32(b) {
+    if (!CRC) {
+      CRC = new Uint32Array(256);
+      for (let n = 0; n < 256; n++) {
+        let c = n;
+        for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
+        CRC[n] = c >>> 0;
+      }
+    }
+    let c = 0xffffffff;
+    for (let i = 0; i < b.length; i++) c = CRC[(c ^ b[i]) & 255] ^ (c >>> 8);
+    return (c ^ 0xffffffff) >>> 0;
+  }
+
+  function gzip(d) {
+    const blocks = Math.max(1, Math.ceil(d.length / 65535));
+    const o = new Uint8Array(10 + blocks * 5 + d.length + 8);
+    o.set([0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 255]);
+    let p = 10;
+    for (let i = 0; i < blocks; i++) {
+      const s = i * 65535,
+        n = Math.min(65535, d.length - s);
+      o[p++] = i === blocks - 1 ? 1 : 0;
+      o[p++] = n & 255;
+      o[p++] = n >> 8;
+      o[p++] = ~n & 255;
+      o[p++] = (~n >> 8) & 255;
+      o.set(d.subarray(s, s + n), p);
+      p += n;
+    }
+    const c = crc32(d),
+      z = d.length >>> 0;
+    o[p++] = c & 255;
+    o[p++] = (c >>> 8) & 255;
+    o[p++] = (c >>> 16) & 255;
+    o[p++] = c >>> 24;
+    o[p++] = z & 255;
+    o[p++] = (z >>> 8) & 255;
+    o[p++] = (z >>> 16) & 255;
+    o[p++] = z >>> 24;
+    return o;
+  }
+
+  let VP = 0;
+
+  function rv(b, p, e) {
+    let x = 0,
+      m = 1,
+      c;
+    do {
+      if (p >= e || m > 72057594037927936) return -1;
+      c = b[p++];
+      x += (c & 127) * m;
+      m *= 128;
+    } while (c & 128);
+    VP = p;
+    return x;
+  }
+
+  function ev(v) {
+    const a = [];
+    while (v >= 128) {
+      a.push((v % 128) | 128);
+      v = Math.floor(v / 128);
+    }
+    a.push(v);
+    return new Uint8Array(a);
+  }
+
+  function lenField(f, d) {
+    return concat([ev(f * 8 + 2), ev(d.length), d]);
+  }
+
+  function parse(b, s, e) {
+    const out = [];
+    let p = s;
+    while (p < e) {
+      const ts = p,
+        k = rv(b, p, e);
+      if (k < 8) return null;
+      p = VP;
+      const f = Math.floor(k / 8),
+        w = k % 8;
+      if (w === 0) {
+        const v = rv(b, p, e);
+        if (v < 0) return null;
+        out.push({
+          f: f,
+          w: w,
+          s: ts,
+          vs: p,
+          e: VP,
+          v: v
+        });
+        p = VP;
+      } else if (w === 1 || w === 5) {
+        const n = w === 1 ? 8 : 4;
+        if (p + n > e) return null;
+        out.push({
+          f: f,
+          w: w,
+          s: ts,
+          vs: p,
+          e: p + n
+        });
+        p += n;
+      } else if (w === 2) {
+        const l = rv(b, p, e);
+        if (l < 0) return null;
+        p = VP;
+        if (p + l > e) return null;
+        out.push({
+          f: f,
+          w: w,
+          s: ts,
+          vs: p,
+          e: p + l
+        });
+        p += l;
+      } else return null;
+    }
+    return out;
+  }
+
+  function rebuild(b, s, e, fields, edits) {
+    const parts = [];
+    let last = s,
+      changed = false;
+    for (const x of fields) {
+      if (!edits.has(x)) continue;
+      const r = edits.get(x);
+      parts.push(b.subarray(last, x.s));
+      if (r !== DROP) parts.push(r);
+      last = x.e;
+      changed = true;
+    }
+    if (!changed) return null;
+    parts.push(b.subarray(last, e));
+    return concat(parts);
+  }
+
+  const TYPE = utf8("type.googleapis.com/");
+  let ANYV = 0;
+
+  function anyName(b, s, e) {
+    if (b[s] !== 0x0a) return null;
+    const l = rv(b, s + 1, e);
+    if (l < 21 || VP + l > e) return null;
+    const p = VP;
+    if (find(b, TYPE, p, p + TYPE.length) !== p) return null;
+    const t = ascii(b, p, p + l);
+    if (!t) return null;
+    ANYV = p + l;
+    return t.slice(Math.max(t.lastIndexOf("."), t.lastIndexOf("/")) + 1);
+  }
+
+  let MARK = {},
+    ALL = [];
+
+  function indexMarkers(b, s, e) {
+    MARK = {};
+    ALL = [];
+    for (const m of MARKERS) {
+      const nb = utf8(m),
+        arr = [];
+      for (let p = s;
+        (p = find(b, nb, p, e)) >= 0; p += nb.length) arr.push(p);
+      MARK[m] = arr;
+      ALL = ALL.concat(arr);
+    }
+    ALL.sort((x, y) => x - y);
+  }
+
+  function inRange(arr, s, e) {
+    let lo = 0,
+      hi = arr.length;
+    while (lo < hi) {
+      const mid = (lo + hi) >> 1;
+      if (arr[mid] < s) lo = mid + 1;
+      else hi = mid;
+    }
+    return lo < arr.length && arr[lo] < e;
+  }
+
+  function has(m, s, e) {
+    return inRange(m ? MARK[m] || [] : ALL, s, e);
+  }
+
+  function kidsOf(b, recs, f) {
+    const r = [];
+    for (const x of recs)
+      if (x.f === f && x.w === 2) {
+        const k = parse(b, x.vs, x.e);
+        if (k) r.push(k);
+      }
+    return r;
+  }
+
+  function blocksAt(b, kids) {
+    let level = [kids];
+    for (const f of [2, 5, 1]) {
+      const next = [];
+      for (const k of level)
+        for (const c of kidsOf(b, k, f)) next.push(c);
+      level = next;
+      if (!level.length) break;
+    }
+    return level;
+  }
+
+  function adBlock(b, k) {
+    return k.some(x => (x.f === 3 || x.f === 4) && x.w === 2 && AD_ANY.indexOf(anyName(b, x.vs, x.e)) >= 0);
+  }
+
+  function adAtPath(b, kids) {
+    return blocksAt(b, kids).some(k => adBlock(b, k));
+  }
+
+  function adOnlyAtPath(b, kids) {
+    const l = blocksAt(b, kids);
+    return l.length > 0 && l.every(k => adBlock(b, k));
+  }
+
+  function wrapsAny(b, k) {
+    if (anyName(b, k.vs, k.e)) return true;
+    const w = parse(b, k.vs, k.e);
+    return !!w && w.some(z => z.f === 2 && z.w === 2 && anyName(b, z.vs, z.e));
+  }
+
+  function isAdElement(b, x, kids) {
+    for (const k of kids) {
+      if (k.w !== 2 || (k.f !== 1 && k.f !== 2 && k.f !== 10)) continue;
+      if (k.f === 10 && has("AdFeedInfo", k.vs, k.e) && wrapsAny(b, k)) return true;
+      const t = anyName(b, k.vs, k.e);
+      if (t && AD_ANY.indexOf(t) >= 0) return true;
+    }
+    const f1 = kids.find(k => k.f === 1 && k.w === 2),
+      f2 = kids.find(k => k.f === 2 && k.w === 2);
+    if (f1 && f2 && f2.e - f2.vs > 3 && f2.e - f2.vs < 64) {
+      const t = ascii(b, f2.vs, f2.e),
+        id = ascii(b, f1.vs, f1.e);
+      if (t && id && DROP_MODULES.indexOf(t) >= 0 && /\.\d+\.\d+$/.test(id)) return true;
+      if (t && id !== null && /^[a-z0-9_]+$/.test(t) && /(^ad_|_ad_|_ad$|^mod_ad|adfeed$)/.test(t) && (id === "" || /\.\d+\.\d+$/.test(id) || /^(?:ad_block_|mod_ad)/.test(id))) return true;
+      if (id && /^(?:ad_block_\d+|mod_adfeed)$/.test(id) && has("AdFeedInfo", x.vs, x.e)) return true;
+    }
+    if ((!f1 || f1.e === f1.vs || AD_MODULE_IDS.indexOf(ascii(b, f1.vs, f1.e)) >= 0) && has("AdFeedInfo", x.vs, x.e) && adAtPath(b, kids)) return true;
+    if (adOnlyAtPath(b, kids)) return true;
+    if (x.f === 1 && adBlock(b, kids)) return true;
+    return false;
+  }
+
+  function tabFix(b, x) {
+    if (anyName(b, x.vs, x.e) !== "GetTabListRsp") return null;
+    const rest = parse(b, ANYV, x.e);
+    const v = rest && rest.find(r => r.f === 2 && r.w === 2);
+    if (!v) return null;
+    const vf = parse(b, v.vs, v.e);
+    if (!vf) return null;
+    const items = vf.filter(r => r.f === 1 && r.w === 2),
+      drop = new Set();
+    for (const it of items) {
+      const ik = parse(b, it.vs, it.e);
+      if (!ik) return null;
+      let key = "",
+        title = "";
+      for (const r of ik) {
+        if (r.f === 3 && r.w === 2) title = text(b, r.vs, r.e) || "";
+        if (r.f === 22 && r.w === 2) {
+          const rk = parse(b, r.vs, r.e),
+            k1 = rk && rk.find(z => z.f === 1 && z.w === 2);
+          if (k1) key = ascii(b, k1.vs, k1.e) || "";
+        }
+      }
+      if (TAB_DROP_KEYS.indexOf(key) >= 0 || TAB_DROP_TITLES.indexOf(title) >= 0) drop.add(it);
+    }
+    if (!drop.size) return null;
+    const edits = new Map();
+    let idx = 0;
+    for (const it of items) {
+      if (drop.has(it)) {
+        edits.set(it, DROP);
+        continue;
+      }
+      const ik = parse(b, it.vs, it.e),
+        parts = [];
+      if (idx > 0) parts.push(ev(16), ev(idx));
+      for (const r of ik)
+        if (!(r.f === 2 && r.w === 0)) parts.push(b.subarray(r.s, r.e));
+      edits.set(it, lenField(1, concat(parts)));
+      idx++;
+    }
+    const nv = rebuild(b, v.vs, v.e, vf, edits);
+    return lenField(x.f, concat([b.subarray(x.vs, v.s), lenField(2, nv), b.subarray(v.e, x.e)]));
+  }
+
+  function clean(b, s, e, depth) {
+    if (depth > 48 || !has(null, s, e)) return null;
+    const fs = parse(b, s, e);
+    if (!fs) return null;
+    const edits = new Map();
+    for (const x of fs) {
+      if (x.w !== 2 || x.e - x.vs < 2 || !has(null, x.vs, x.e)) continue;
+      const kids = parse(b, x.vs, x.e);
+      if (!kids || !kids.length) continue;
+      if (isAdElement(b, x, kids)) {
+        edits.set(x, DROP);
+        continue;
+      }
+      if (has("GetTabListRsp", x.vs, x.e)) {
+        const t = tabFix(b, x);
+        if (t) {
+          edits.set(x, t);
+          continue;
+        }
+      }
+      const r = clean(b, x.vs, x.e, depth + 1);
+      if (r) edits.set(x, lenField(x.f, r));
+    }
+    return rebuild(b, s, e, fs, edits);
+  }
+  const PC_PAGE = utf8("personal_center_page"),
+    AD_FEED = utf8("pb.AdFeed");
+
+  function transform(b, s, e) {
+    const top = parse(b, s, e);
+    if (!top) return null;
+    if (has("teenager_popup_ctrl", s, e)) {
+      const isCtrl = top.some(x => {
+        if (x.f !== 7 || x.w !== 2) return false;
+        const k = parse(b, x.vs, x.e),
+          v = k && k.find(z => z.f === 2 && z.w === 2);
+        return !!v && ascii(b, v.vs, v.e) === "teenager_popup_ctrl";
+      });
+      if (isCtrl) {
+        const edits = new Map();
+        for (const x of top)
+          if (x.f === 1) edits.set(x, DROP);
+        return rebuild(b, s, e, top, edits);
+      }
+    }
+    if (find(b, PC_PAGE, s, e) >= 0) {
+      const f5 = top.find(x => x.f === 5 && x.w === 2 && find(b, PC_PAGE, x.vs, x.e) >= 0);
+      if (f5) {
+        const edits = new Map();
+        for (const x of top)
+          if (x.w === 2 && x !== f5 && find(b, AD_FEED, x.vs, x.e) >= 0) edits.set(x, DROP);
+        const cf5 = clean(b, f5.vs, f5.e, 1);
+        if (cf5) edits.set(f5, lenField(5, cf5));
+        if (edits.size) return rebuild(b, s, e, top, edits);
+      }
+    }
+    return clean(b, s, e, 0);
+  }
+  /* v1.21：顶部频道栏「强推专题标签」删除（新剧 / 活动专题频道被服务器标成默认频道后，App 会自动插进你的标签栏）。
+     判定（必须同时满足）：频道条目（带 navi_addchan_btn_）+ 字段5=1（默认放进标签栏）+ 字段7=2（网页频道）+ 字段13 的网址是 /s/topic/ 或 /magic-act/ 专题页。
+     只在 GetChannelList 响应（含 EditChannelListActivity）里生效；任何解析不确定都原样放行。 */
+  function txChanClean(b, s0, e0) {
+    const KEY = [110, 97, 118, 105, 95, 97, 100, 100, 99, 104, 97, 110, 95, 98, 116, 110, 95];
+
+    function hasKey(s, e) {
+      const lim = e - KEY.length;
+      for (let i = s;
+        (i = b.indexOf(110, i)) >= 0 && i <= lim; i++) {
+        let ok = true;
+        for (let j = 1; j < KEY.length; j++)
+          if (b[i + j] !== KEY[j]) {
+            ok = false;
+            break;
+          }
+        if (ok) return true;
+      }
+      return false;
+    }
+    let P = 0;
+
+    function rd(p, e) {
+      let x = 0,
+        m = 1,
+        c;
+      do {
+        if (p >= e || m > 72057594037927936) return -1;
+        c = b[p++];
+        x += (c & 127) * m;
+        m *= 128;
+      } while (c & 128);
+      P = p;
+      return x;
+    }
+
+    function fields(s, e) {
+      const out = [];
+      let p = s;
+      while (p < e) {
+        const ts = p,
+          k = rd(p, e);
+        if (k < 8) return null;
+        p = P;
+        const f = Math.floor(k / 8),
+          w = k % 8;
+        if (w === 0) {
+          const v = rd(p, e);
+          if (v < 0) return null;
+          out.push({
+            f: f,
+            w: w,
+            s: ts,
+            vs: p,
+            e: P,
+            v: v
+          });
+          p = P;
+        } else if (w === 2) {
+          const l = rd(p, e);
+          if (l < 0 || P + l > e) return null;
+          out.push({
+            f: f,
+            w: w,
+            s: ts,
+            vs: P,
+            e: P + l
+          });
+          p = P + l;
+        } else if (w === 1 || w === 5) {
+          const n = w === 1 ? 8 : 4;
+          if (p + n > e) return null;
+          out.push({
+            f: f,
+            w: w,
+            s: ts,
+            vs: p,
+            e: p + n
+          });
+          p += n;
+        } else return null;
+      }
+      return p === e ? out : null;
+    }
+
+    function enc(v) {
+      const a = [];
+      while (v >= 128) {
+        a.push((v % 128) | 128);
+        v = Math.floor(v / 128);
+      }
+      a.push(v);
+      return new Uint8Array(a);
+    }
+
+    function cat(parts) {
+      let n = 0;
+      for (const x of parts) n += x.length;
+      const o = new Uint8Array(n);
+      let k = 0;
+      for (const x of parts) {
+        o.set(x, k);
+        k += x.length;
+      }
+      return o;
+    }
+
+    function asc(s, e) {
+      let r = "";
+      for (let i = s; i < e; i++) {
+        const c = b[i];
+        if (c < 32 || c > 126) return null;
+        r += String.fromCharCode(c);
+      }
+      return r;
+    }
+
+    function pushedTab(x) {
+      const k = fields(x.vs, x.e);
+      if (!k) return false;
+      let f5 = -1,
+        f7 = -1,
+        url = "",
+        btn = false;
+      for (const z of k) {
+        if (z.f === 5 && z.w === 0) f5 = z.v;
+        else if (z.f === 7 && z.w === 0) f7 = z.v;
+        else if (z.f === 13 && z.w === 2) {
+          const q = fields(z.vs, z.e),
+            u = q && q.find(y => y.f === 2 && y.w === 2);
+          if (u) url = asc(u.vs, u.e) || "";
+        } else if (z.f === 17 && z.w === 2 && hasKey(z.vs, z.e)) btn = true;
+      }
+      return btn && f5 === 1 && f7 === 2 && /^https?:\/\/[^\/]+\/(?:s\/topic\/|magic-act\/)/.test(url);
+    }
+
+    function walk(s, e, d) {
+      if (d > 4 || !hasKey(s, e)) return null;
+      const fs = fields(s, e);
+      if (!fs) return null;
+      const parts = [];
+      let last = s,
+        changed = false;
+      for (const x of fs) {
+        if (x.w !== 2 || !hasKey(x.vs, x.e)) continue;
+        let rep;
+        if (pushedTab(x)) rep = new Uint8Array(0);
+        else {
+          const r = walk(x.vs, x.e, d + 1);
+          if (!r) continue;
+          rep = cat([enc(x.f * 8 + 2), enc(r.length), r]);
+        }
+        parts.push(b.subarray(last, x.s));
+        parts.push(rep);
+        last = x.e;
+        changed = true;
+      }
+      if (!changed) return null;
+      parts.push(b.subarray(last, e));
+      return cat(parts);
+    }
+    return walk(s0, e0, 0);
+  }
+
+  function txChanFrame(u8) {
+    if (u8.length < 200 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
+    const total = ((u8[4] << 24) >>> 0) + (u8[5] << 16) + (u8[6] << 8) + u8[7],
+      he = 16 + ((u8[8] << 8) | u8[9]);
+    if (total !== u8.length || he >= total) return null;
+    const body = txChanClean(u8, he, total);
+    if (!body) return null;
+    const out = new Uint8Array(he + body.length);
+    out.set(u8.subarray(0, he), 0);
+    out.set(body, he);
+    const n = out.length;
+    out[4] = (n >>> 24) & 255;
+    out[5] = (n >>> 16) & 255;
+    out[6] = (n >>> 8) & 255;
+    out[7] = n & 255;
+    return out;
+  }
+
+  function isChanList(u8, s) {
+    const m = [69, 100, 105, 116, 67, 104, 97, 110, 110, 101, 108, 76, 105, 115, 116, 65, 99, 116, 105, 118, 105, 116, 121];
+    const lim = u8.length - m.length;
+    for (let i = s;
+      (i = u8.indexOf(69, i)) >= 0 && i <= lim; i++) {
+      let ok = true;
+      for (let j = 1; j < m.length; j++)
+        if (u8[i + j] !== m[j]) {
+          ok = false;
+          break;
+        }
+      if (ok) return true;
+    }
+    return false;
+  }
+
+  function trpcFrame(u8) {
+    if (u8.length < 16 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
+    const total = u32(u8, 4),
+      hl = (u8[8] << 8) | u8[9];
+    if (total !== u8.length || 16 + hl > total) return null;
+    return {
+      hs: 16,
+      he: 16 + hl
+    };
+  }
+
+  function onTrpcResponse(raw) {
+    let u8 = raw,
+      gz = false;
+    if (u8[0] === 0x1f && u8[1] === 0x8b) {
+      u8 = gunzip(u8);
+      gz = true;
+    }
+    const fr = trpcFrame(u8);
+    if (!fr) return null;
+    if (u8.length > 4500 && isChanList(u8, fr.he)) {
+      const rc = txChanFrame(u8);
+      return rc ? (gz ? gzip(rc) : rc) : null;
+    }
+    indexMarkers(u8, fr.he, u8.length);
+    const body = transform(u8, fr.he, u8.length);
+    if (!body) return null;
+    const out = concat([u8.subarray(0, fr.he), body]);
+    put32(out, 4, out.length);
+    return gz ? gzip(out) : out;
+  }
+
+  function onTrpcRequest(raw) {
+    let u8 = raw,
+      gz = false;
+    if (u8[0] === 0x1f && u8[1] === 0x8b) {
+      u8 = gunzip(u8);
+      gz = true;
+    }
+    const fr = trpcFrame(u8);
+    if (!fr) return null;
+    const hd = parse(u8, fr.hs, fr.he),
+      fn = hd && hd.find(x => x.f === 7 && x.w === 2);
+    const func = fn ? ascii(u8, fn.vs, fn.e) : null;
+    if (ENABLE_CUT_TABS && func && /\/getNaviPage$/.test(func) && find(u8, utf8("page_id"), fr.he, u8.length) >= 0 && find(u8, utf8("bottom"), fr.he, u8.length) >= 0) {
+      const key = utf8("data_identifier"),
+        kp = find(u8, key, fr.he, u8.length);
+      if (kp >= 0) {
+        const out = u8.slice();
+        let p = kp + key.length;
+        while (p < out.length && (out[p] < 48 || out[p] > 57)) p++;
+        const s = p;
+        while (p < out.length && out[p] >= 48 && out[p] <= 57) p++;
+        if (p > s) {
+          const id = utf8(("0000000000000000000" + Date.now()).slice(-(p - s)));
+          if (id.length === p - s) {
+            out.set(id, s);
+            return gz ? gzip(out) : out;
+          }
+        }
+      }
+    }
+    if (!func || BLOCK_FUNCS.indexOf(func) < 0) return null;
+    const nb = utf8(func.slice(func.lastIndexOf("/") + 1)),
+      out = u8.slice();
+    for (let p = fr.hs;
+      (p = find(out, nb, p, fr.he)) >= 0; p += nb.length) out[p] = out[p] === 0x58 ? 0x59 : 0x58;
+    return gz ? gzip(out) : out;
+  }
+
+  function jHead(b, p) {
+    const c = b[p];
+    let tag = c >> 4;
+    const t = c & 15;
+    p++;
+    if (tag === 15) tag = b[p++];
+    VP = p;
+    return [tag, t];
+  }
+
+  function jInt(b, p) {
+    const h = jHead(b, p);
+    p = VP;
+    let v;
+    if (h[1] === 12) v = 0;
+    else if (h[1] === 0) {
+      v = (b[p] << 24) >> 24;
+      p += 1;
+    } else if (h[1] === 1) {
+      v = ((b[p] << 24) >> 16) | b[p + 1];
+      p += 2;
+    } else if (h[1] === 2) {
+      v = u32(b, p) | 0;
+      p += 4;
+    } else if (h[1] === 3) {
+      v = u32(b, p) * 4294967296 + u32(b, p + 4);
+      p += 8;
+    } else throw new Error("jce int");
+    VP = p;
+    return v;
+  }
+
+  function jSkip(b, p, t, e) {
+    let q;
+    switch (t) {
+      case 0:
+        q = p + 1;
+        break;
+      case 1:
+        q = p + 2;
+        break;
+      case 2:
+      case 4:
+        q = p + 4;
+        break;
+      case 3:
+      case 5:
+        q = p + 8;
+        break;
+      case 6:
+        q = p + 1 + b[p];
+        break;
+      case 7:
+        q = p + 4 + u32(b, p);
+        break;
+      case 8:
+      case 9: {
+        const n = jInt(b, p) * (t === 8 ? 2 : 1);
+        q = VP;
+        if (n < 0) throw new Error("jce count");
+        for (let i = 0; i < n; i++) {
+          const h = jHead(b, q);
+          q = jSkip(b, VP, h[1], e);
+        }
+        break;
+      }
+      case 10: {
+        q = p;
+        for (;;) {
+          const h = jHead(b, q);
+          q = VP;
+          if (h[1] === 11) break;
+          q = jSkip(b, q, h[1], e);
+        }
+        break;
+      }
+      case 11:
+      case 12:
+        q = p;
+        break;
+      case 13: {
+        jHead(b, p);
+        const n = jInt(b, VP);
+        q = VP + n;
+        break;
+      }
+      default:
+        throw new Error("jce type " + t);
+    }
+    if (q > e) throw new Error("jce overflow");
+    return q;
+  }
+
+  function jFields(b, s, e) {
+    const out = [];
+    let p = s;
+    while (p < e) {
+      const h = jHead(b, p),
+        vs = VP;
+      if (h[1] === 11) throw new Error("jce end");
+      const q = jSkip(b, vs, h[1], e);
+      out.push({
+        tag: h[0],
+        t: h[1],
+        s: p,
+        vs: vs,
+        e: q
+      });
+      p = q;
+    }
+    if (p !== e) throw new Error("jce tail");
+    return out;
+  }
+
+  function jHeadEnc(tag, t) {
+    return tag < 15 ? [(tag << 4) | t] : [0xf0 | t, tag];
+  }
+
+  function jIntEnc(tag, v) {
+    if (v === 0) return new Uint8Array(jHeadEnc(tag, 12));
+    if (v >= -128 && v <= 127) return new Uint8Array(jHeadEnc(tag, 0).concat([v & 255]));
+    if (v >= -32768 && v <= 32767) return new Uint8Array(jHeadEnc(tag, 1).concat([(v >> 8) & 255, v & 255]));
+    return new Uint8Array(jHeadEnc(tag, 2).concat([(v >>> 24) & 255, (v >>> 16) & 255, (v >>> 8) & 255, v & 255]));
+  }
+
+  function jSimpleList(tag, d) {
+    return concat([new Uint8Array(jHeadEnc(tag, 13).concat([0])), jIntEnc(0, d.length), d]);
+  }
+
+  function jStr(b, x) {
+    if (x.t === 6) return ascii(b, x.vs + 1, x.e);
+    if (x.t === 7) return ascii(b, x.vs + 4, x.e);
+    return null;
+  }
+
+  function jRebuild(b, s, e, fields, edits) {
+    const parts = [];
+    let last = s,
+      changed = false;
+    for (const x of fields) {
+      if (!edits.has(x)) continue;
+      parts.push(b.subarray(last, x.s));
+      const r = edits.get(x);
+      if (r !== DROP) parts.push(r);
+      last = x.e;
+      changed = true;
+    }
+    if (!changed) return null;
+    parts.push(b.subarray(last, e));
+    return concat(parts);
+  }
+
+  function fixTeenConfig(b, s, e) {
+    const fs = jFields(b, s, e);
+    const code = fs.find(x => x.tag === 9);
+    const sc = code ? jStr(b, code) : null;
+    if (!sc || !/^[0-9A-F]{32,}$/.test(sc)) return null;
+    const edits = new Map();
+    for (const x of fs) {
+      if (x.tag === 4 && x.t !== 12) edits.set(x, jIntEnc(4, 0));
+      if ((x.tag === 6 || x.tag === 10) && x.t === 10) edits.set(x, DROP);
+    }
+    return jRebuild(b, s, e, fs, edits);
+  }
+
+  function fixPlayTips(b, s, e) {
+    const fs = jFields(b, s, e),
+      m = fs.find(x => x.tag === 1 && x.t === 8);
+    if (!m) return null;
+    const n = jInt(b, m.vs);
+    let q = VP;
+    const keep = [];
+    let dropped = 0;
+    for (let i = 0; i < n; i++) {
+      const st = q;
+      const hk = jHead(b, q),
+        kvs = VP,
+        ke = jSkip(b, kvs, hk[1], e);
+      const key = jStr(b, {
+        t: hk[1],
+        vs: kvs,
+        e: ke
+      });
+      const hv = jHead(b, ke),
+        ve = jSkip(b, VP, hv[1], e);
+      if (key === "4_operator_info") dropped++;
+      else keep.push(b.subarray(st, ve));
+      q = ve;
+    }
+    if (q !== m.e || !dropped) return null;
+    const enc = concat([new Uint8Array(jHeadEnc(1, 8)), jIntEnc(0, keep.length)].concat(keep));
+    const edits = new Map();
+    edits.set(m, enc);
+    return jRebuild(b, s, e, fs, edits);
+  }
+
+  function fixRollAds(b, s, e) {
+    const fs = jFields(b, s, e),
+      l = fs.find(x => x.tag === 2 && x.t === 9);
+    if (!l || jInt(b, l.vs) <= 0 || find(b, utf8("livemsg"), l.vs, l.e) < 0) return null;
+    const edits = new Map();
+    edits.set(l, concat([new Uint8Array(jHeadEnc(2, 9)), jIntEnc(0, 0)]));
+    return jRebuild(b, s, e, fs, edits);
+  }
+
+  function fixPauseAd(b, s, e) {
+    const fs = jFields(b, s, e),
+      w = fs.find(x => x.tag === 1 && x.t === 10);
+    if (!w || b[w.e - 1] !== 0x0b) return null;
+    const ws = jFields(b, w.vs, w.e - 1),
+      l = ws.find(x => x.tag === 1 && x.t === 13);
+    if (!l) return null;
+    jHead(b, l.vs);
+    const n = jInt(b, VP),
+      ds = VP;
+    if (ds + n !== l.e) return null;
+    const inner = jFields(b, ds, l.e),
+      list = inner.find(x => x.tag === 0 && x.t === 9);
+    if (!list || jInt(b, list.vs) <= 0 || find(b, utf8("livemsg"), list.vs, list.e) < 0) return null;
+    const le = new Map();
+    le.set(l, jSimpleList(1, concat([new Uint8Array(jHeadEnc(0, 9)), jIntEnc(0, 0)])));
+    const nw = concat([b.subarray(w.s, w.vs), jRebuild(b, w.vs, w.e - 1, ws, le), new Uint8Array([0x0b])]);
+    const edits = new Map();
+    edits.set(w, nw);
+    return jRebuild(b, s, e, fs, edits);
+  }
+
+  function fixSplash(b, s, e) {
+    if (find(b, utf8("ad_splash"), s, e) < 0 && find(b, utf8("SpaServerData"), s, e) < 0) return null;
+    const fs = jFields(b, s, e),
+      edits = new Map();
+    for (const x of fs) {
+      if ((x.tag === 2 || x.tag === 3 || x.tag === 4) && x.t === 9 && jInt(b, x.vs) > 0) edits.set(x, concat([new Uint8Array(jHeadEnc(x.tag, 9)), jIntEnc(0, 0)]));
+    }
+    return edits.size ? jRebuild(b, s, e, fs, edits) : null;
+  }
+
+  function onJce(raw) {
+    const b = raw,
+      n = b.length;
+    if (n < 100 || b[0] !== 0x13 || u32(b, 1) !== n || b[n - 1] !== 0x03) return null;
+    const cmd = (b[8] << 16) | (b[9] << 8) | b[10];
+    const fix = cmd === JCE_TEEN_CONFIG ? fixTeenConfig : cmd === JCE_PLAY_TIPS ? fixPlayTips : JCE_ROLL_ADS.indexOf(cmd) >= 0 ? fixRollAds : cmd === JCE_PAUSE_AD ? fixPauseAd : cmd === JCE_SPLASH ? fixSplash : null;
+    if (!fix) return null;
+    const gz = find(b, new Uint8Array([0x1f, 0x8b, 0x08]), 60, Math.min(n, 140));
+    if (gz < 4) return null;
+    const inner = gunzip(b.subarray(gz, n - 1));
+    const m = inner.length;
+    if (u32(b, gz - 4) !== m || m < 18 || inner[0] !== 0x26 || u32(inner, 1) !== m || inner[m - 1] !== 0x28) return null;
+    const top = jFields(inner, 16, m - 1),
+      body = top.find(x => x.tag === 1 && x.t === 13);
+    if (!body) return null;
+    jHead(inner, body.vs);
+    const bl = jInt(inner, VP),
+      bs = VP;
+    if (bs + bl !== body.e) return null;
+    const nb = fix(inner, bs, bs + bl);
+    if (!nb) return null;
+    const ni = concat([inner.subarray(0, body.s), jSimpleList(1, nb), inner.subarray(body.e, m)]);
+    put32(ni, 1, ni.length);
+    const head = b.slice(0, gz);
+    put32(head, gz - 4, ni.length);
+    const out = concat([head, gzip(ni), new Uint8Array([0x03])]);
+    put32(out, 1, out.length);
+    return out;
+  }
+
+  const SIMPLE_KEY = "simple_mode_config";
+
+  function patchSimpleMode(js) {
+    let o;
+    try {
+      o = JSON.parse(js);
+    } catch (x) {
+      return null;
+    }
+    if (!o || typeof o !== "object" || Array.isArray(o)) return null;
+    const fc = o.feature_config && typeof o.feature_config === "object" ? o.feature_config : {};
+    if (o.enable === 1 && fc.enable === 1 && fc.tab_bar_cut_enable === 1 && fc.tab_bar_cut_whitelist === TAB_CUT_WHITELIST) return null;
+    fc.enable = 1;
+    fc.tab_bar_cut_enable = 1;
+    fc.tab_bar_cut_whitelist = TAB_CUT_WHITELIST;
+    o.enable = 1;
+    o.feature_config = fc;
+    return JSON.stringify(o);
+  }
+
+  function simpleModeJson() {
+    return JSON.stringify({
+      enable: 1,
+      launch_config: {
+        enable: 1,
+        delay_create_tab_enable: 1,
+        delay_create_tab_whitelist: ""
+      },
+      feature_config: {
+        enable: 1,
+        tab_bar_cut_enable: 1,
+        tab_bar_cut_whitelist: TAB_CUT_WHITELIST
+      }
+    });
+  }
+
+  function simpleModeEntry() {
+    const v = concat([lenField(1, utf8(simpleModeJson())), ev(16), ev(11276), lenField(4, utf8(SIMPLE_KEY))]);
+    return concat([lenField(1, utf8(SIMPLE_KEY)), lenField(2, v)]);
+  }
+
+  function patchNoQuic(js) {
+    let o;
+    try {
+      o = JSON.parse(js);
+    } catch (x) {
+      return null;
+    }
+    const q = o && o.quic;
+    if (!q || typeof q !== "object" || (q.enabled === false && q.allPbReqEnabled === false && q.allJceReqEnabled === false)) return null;
+    q.enabled = false;
+    q.allPbReqEnabled = false;
+    q.allJceReqEnabled = false;
+    return JSON.stringify(o);
+  }
+
+  function patchNoPreResolve(js) {
+    let o;
+    try {
+      o = JSON.parse(js);
+    } catch (x) {
+      return null;
+    }
+    if (!o || typeof o !== "object" || Array.isArray(o) || (o.enablePreResolve === false && o.enableNac === false && o.enableHdns === false)) return null;
+    o.enablePreResolve = false;
+    o.enableNac = false;
+    o.enableHdns = false;
+    return JSON.stringify(o);
+  }
+  const AB_PATCH = ENABLE_CUT_TABS ?
+    {
+      simple_mode_config: patchSimpleMode,
+      ios_nx_netframework_compatible: patchNoQuic,
+      ios_nx_netframework_compatible_bbtf: patchNoQuic,
+      network_resolve_config: patchNoPreResolve
+    } :
+    {
+      ios_nx_netframework_compatible: patchNoQuic,
+      ios_nx_netframework_compatible_bbtf: patchNoQuic,
+      network_resolve_config: patchNoPreResolve
+    };
+  const AB_NEEDLES = [utf8(SIMPLE_KEY), utf8("ios_nx_netframework_compatible"), utf8("network_resolve_config")];
+
+  function onAbConfig(raw) {
+    let u8 = raw,
+      gz = false;
+    if (u8[0] === 0x1f && u8[1] === 0x8b) {
+      u8 = gunzip(u8);
+      gz = true;
+    }
+    const top = parse(u8, 0, u8.length);
+    if (!top) return null;
+    const edits = new Map();
+    let found = false;
+    for (const x of top) {
+      if (x.f !== 3 || x.w !== 2 || !AB_NEEDLES.some(kb => find(u8, kb, x.vs, x.e) >= 0)) continue;
+      const ef = parse(u8, x.vs, x.e);
+      const k = ef && ef.find(z => z.f === 1 && z.w === 2),
+        v = ef && ef.find(z => z.f === 2 && z.w === 2);
+      const key = k && v ? ascii(u8, k.vs, k.e) : null;
+      if (!key || !Object.prototype.hasOwnProperty.call(AB_PATCH, key)) continue;
+      const vf = parse(u8, v.vs, v.e),
+        j = vf && vf.find(z => z.f === 1 && z.w === 2);
+      if (!j) continue;
+      if (key === SIMPLE_KEY) found = true;
+      const js = text(u8, j.vs, j.e),
+        nj = js ? AB_PATCH[key](js) : null;
+      if (!nj) continue;
+      const vm = new Map();
+      vm.set(j, lenField(1, utf8(nj)));
+      const nv = rebuild(u8, v.vs, v.e, vf, vm);
+      const em = new Map();
+      em.set(v, lenField(2, nv));
+      edits.set(x, lenField(3, rebuild(u8, x.vs, x.e, ef, em)));
+    }
+    let out = rebuild(u8, 0, u8.length, top, edits);
+    if (ENABLE_CUT_TABS && !out && !found && top.some(x => x.f === 1 && x.w === 0 && x.v === 100) && top.some(x => x.f === 3 && x.w === 2)) out = concat([u8, lenField(3, simpleModeEntry())]);
+    if (!out) return null;
+    return gz ? gzip(out) : out;
+  }
+
+  function getHeaderCaseInsensitive(headers, target) {
+    if (!headers || typeof headers !== "object") return "";
+    const low = target.toLowerCase();
+    for (const k of Object.keys(headers)) {
+      if (k.toLowerCase() === low) return String(headers[k] || "");
+    }
+    return "";
+  }
+
+  function doneBinary(r) {
+    if (!r) {
+      $done({});
+      return;
+    }
+    const isQX = typeof $task !== "undefined";
+    $done(isQX ? {
+      bodyBytes: toBuf(r)
+    } : {
+      body: r
+    });
+  }
+
+  function main() {
+    const url = ($request && $request.url) || "",
+      host = (url.split("/")[2] || "").split(":")[0];
+    const isResp = typeof $response !== "undefined" && $response !== null;
+    try {
+      if (!isResp) {
+        const rawBody = $request ? ($request.bodyBytes !== undefined ? $request.bodyBytes : $request.body) : null;
+        const b = host === "i.video.qq.com" ? toU8(rawBody) : null;
+        const r = b && b.length ? onTrpcRequest(b) : null;
+        doneBinary(r);
+        return;
+      }
+      if (host === "rdelivery.qq.com") {
+        if (!ENABLE_CUT_TABS) {
+          $done({});
+          return;
+        }
+        let s = "";
+        if (typeof $response.body === "string") s = $response.body;
+        else {
+          const ub = toU8($response.bodyBytes !== undefined ? $response.bodyBytes : $response.body);
+          if (ub) s = text(ub, 0, ub.length) || "";
+        }
+        const o = /"tab_gray"\s*:\s*true/.test(s) ? s.replace(/("tab_gray"\s*:\s*)true/, "$1false") : null;
+        $done(o ? {
+          body: o
+        } : {});
+        return;
+      }
+      const rawResp = $response.bodyBytes !== undefined ? $response.bodyBytes : $response.body;
+      const b = toU8(rawResp);
+      let r = null;
+      if (b && b.length) {
+        if (host === "i.video.qq.com") r = onTrpcResponse(b);
+        else if (host === "iacc.qq.com") r = onJce(b);
+        else if (host === "config.ab.qq.com" && url.split("?")[0].endsWith("/tab/GetTabRemoteConfig")) {
+          const ua = getHeaderCaseInsensitive($request && $request.headers, "user-agent");
+          if (!ua || /live4iphone|qqlive/i.test(ua)) r = onAbConfig(b);
+        }
+      }
+      doneBinary(r);
+    } catch (e) {
+      console.log("txvideo-ad-clean: " + e);
+      $done({});
+    }
+  }
+  main();
+})();
```
</details>
- Scripts/mirrors/Hey-sayiwanna/WeiboPure.qx.conf · 新增成功 · +35 / -0

<details>
<summary>展开差异（+35 / -0）</summary>

```diff
@@ -0,0 +1,35 @@
+#!name=微博去广告与极致精简（Quantumult X 版）
+#!desc=Surge 模块 WeiboPure v20 的 Quantumult X 版本，同时接管「微博」与「微博轻享版」，去广告内容与 Surge 版一样，只需添加这一个重写。QX 没有模块参数，默认值与 Surge 版相同；想改可在 QX 本地存储 WeiboPure_args 里写（例如 默认进关注=0）。
+#!author=Hey-sayiwanna
+#!homepage=https://github.com/Hey-sayiwanna/Surge-Modules
+#!date=2026-12-07
+
+hostname = api.weibo.cn, mapi.weibo.com, weibointl.api.weibo.cn, dp.im.weibo.cn, *.uve.weibo.com, tqt.weibo.cn, new.vip.weibo.cn, ai.s.weibo.com, sdkmonitor.biz.weibo.com, dns.weibo.cn, spotlight.sinaimg.cn, huodong.weibo.cn, adstrategy.biz.weibo.com, kadmimage.biz.weibo.com, adimg.vue.weibo.com, zymo.mps.weibo.com, alitui.weibo.com, alitui.weibo.com.cn, wax.weibo.com, wax.weibo.com.cn, tui.weibo.com, adpinpai.video.weibocdn.com, game.weibo.com, game.weibo.cn, sbeacon.sina.com.cn, api.touch-moblie.com, *.api.touch-moblie.com
+
+# 一、微博私有 HTTPDNS（明文 HTTP，不用解密就能拦）：拦掉后 App 改走系统 DNS，重写才管得到
+^http:\/\/(?:[0-9]+\.){3}[0-9]+(?:\/v?\d+)?\/(?:sign_)?(?:(?:d|ss)[46]?|resolve)\?appkey= url reject
+
+# 二、纯广告图片、曝光监播、第三方开屏 SDK、Spotlight 词包与游戏推广域名（和 Surge 版分流里的拒绝规则相同）
+^https?:\/\/(?:dns\.weibo\.cn|spotlight\.sinaimg\.cn|huodong\.weibo\.cn|adstrategy\.biz\.weibo\.com|kadmimage\.biz\.weibo\.com|adimg\.uve\.weibo\.com|adimg\.vue\.weibo\.com|fastimage\.uve\.weibo\.com|click\.uve\.weibo\.com|datacollection\.uve\.weibo\.com|preload-click\.uve\.weibo\.com|preload-impression\.uve\.weibo\.com|zymo\.mps\.weibo\.com|alitui\.weibo\.com|alitui\.weibo\.com\.cn|wax\.weibo\.com|wax\.weibo\.com\.cn|tui\.weibo\.com|adpinpai\.video\.weibocdn\.com|game\.weibo\.com|game\.weibo\.cn|sbeacon\.sina\.com\.cn)(?::\d+)?\/ url reject
+^https?:\/\/(?:[^\/:]+\.)?(?:api\.touch-moblie\.com)(?::\d+)?\/ url reject
+
+# 三、开屏、AI 智搜预载、超话抽屉、直播横栏、任务红包、信息流广告与轻享版开屏 / 搜索推广：本地应答（内容与 Surge 版 Map Local 完全一致，放在脚本前面优先生效）
+^https?:\/\/sdkmonitor\.biz\.weibo\.com\/common-resource(?:\?|$) url reject-dict
+^https?:\/\/ai\.s\.weibo\.com\/api\/chat\/pm\/preload\.json url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/direct_messages\/ai_may_be_ask_(?:show|generate)(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/statuses\/container_timeline_topic\?(?:.*&)?(?:fid|flowId|fromlog)=232590_-_left_discovery url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/)?live\/media_homelist(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/task\/[\w\/]*|checkin\/(?:add|show|list|stream|popup|task|reward|info)|ug\/(?:checkin|task|gold|coin|incentive|welfare)\/[\w\/]*)(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:ad\/[\w\/]*|comments\/bullet_screens|statuses\/(?:container_positive|push_info|friends\/bubble)|ug\/(?:checkin\/(?:list|stream)|read\/redpacket\/config)|push\/(?:daily|info)|!\/multimedia\/video\/red_package\/[\w\/]*|video\/(?:redpacket|tiny_video_info_show)|photo\/info|vote\/get_vote_detail|account\/recommend_interesttags|profile\/recommend_popuser)(?:\?|$) url reject-dict
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/chaohua\/discovery\/home_bottom\/switch|!\/huati\/(?:discovery_home_bottom_getdotinfo|mobile_discovery_searchchange)|!\/wbox\/\w+\/(?:home_bottom_modal|home_bottom_toast|interest_category)|!\/(?:search\/finder_nav_polling|sug\/list\/finderchange|was\/finder\/searchbarchange)|search\/finder_nav_polling|hot\/hours_spotlight)(?:\?|$) url reject-dict
+^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_coopen_ads(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
+^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_searching_info(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
+^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?:hot_search_users|treehole)(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
+^https?:\/\/tqt\.weibo\.cn\/(?:api\/fortune\/decisionMaker|data\/collect\.php|sdk\/v\d+\/conf) url reject-dict
+^https?:\/\/bootrealtime\.uve\.weibo\.com\/v\d+\/ad\/realtime url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
+^https?:\/\/sdkapp\.uve\.weibo\.com\/interface\/sdk\/(?:get-lbs-cell-info\.php|sdkconfig\.php) url reject-dict
+
+# 四、开屏预下载清理、轻享版 portal 与 VIP 图标、主版全部页面净化（和 Surge 版同一个脚本）
+^https?:\/\/(?:bootpreload\.uve\.weibo\.com\/v\d+\/ad\/preload|sdkapp\.uve\.weibo\.com\/interface\/sdk\/sdkad\.php|wbapp\.uve\.weibo\.com\/(?:preload\/get_ad|wbapplua\/wbpullad\.lua))(?:\?|$) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
+^https?:\/\/(?:weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?!(?:get_coopen_ads|get_searching_info|hot_search_users|treehole|get_feedback|show|user_footprint_new|forbid_footprint)(?:&|$))\w+|new\.vip\.weibo\.cn\/(?:aj\/(?:appicon|iconstyle)\/\w+|littleskin\/preview)|dp\.im\.weibo\.cn\/entrance(?:\?|$)) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:push\/active|account\/login|device\/get|remind\/unread_count|client\/(?:publisher_list|abserver_list|get_grayfeature|interrupt)|!\/client\/light_skin|checkin\/[\w\/]*|groups\/(?:allgroups(?:\/v\d+)?|timeline)|cardlist|page|0?flowpage|flowlist|searchall|search\/(?:finder|container_discover|container_timeline)|!\/huati\/discovery_home_bottom_channels|container\/(?:asyn|get_item)|statuses\/(?:(?!.*[?&]c=weicoabroad)(?:container_detail(?=\?|$)|extend|show|longtext_show_batch)|container_detail_(?:comment|mix|forward)|container_timeline(?:_hot|_topic|_topicpage|_unread)?|unread_hot_timeline|unread_friends_timeline|unread_topic_timeline|friends\/timeline|friends_timeline|repost_timeline|video_mixtimeline)|\w{5}\/(?:statuses_unread_hot_timeline|timeline|cardlist)|comments\/(?:build_comments|mix_comments)|(?!.*[?&]c=weicoabroad)profile\/(?:me|userinfo|container_timeline|statuses\/tab|dealatt)|(?!.*[?&]c=weicoabroad)like\/set_like|friendships\/(?:create|destroy)|direct_messages\/user_list|messageflow\/notice|video\/(?:remind_info|home_channels|detail_frame|comment_half_screen|flow_video_list|flow_stream|flow_stream_cache|tiny_stream_video_list|full_screen_stream|tiny_stream_mid_detail|community_tab))(?:\?|$) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js
```
</details>
- Scripts/mirrors/Hey-sayiwanna/WeiboPure.sgmodule · 新增成功 · +94 / -0

<details>
<summary>展开差异（+94 / -0）</summary>

```diff
@@ -0,0 +1,94 @@
+#!name=微博去广告与极致精简
+#!desc=v20：脚本同时兼容 Quantumult X（另有 WeiboPure.qx.conf），Surge 下效果不变。单模块同时接管「微博」与「微博轻享版（原国际版）」，无需再挂其他微博去广告模块。内置开屏/信息流/评论区/视频流去广告与双端「微博投票」水帖屏蔽、阻断点赞与刷视频突发「领金币/现金红包/限时宝箱」任务弹窗及桌面图标/底栏皮肤解锁；双端将推荐频道自动刷新周期推迟至60年（防32位整数溢出）并精准剔除微博大赏·精选等官方强塞活动栏，自由增删新频道不受限；阻断首页左上角超话入口切换与抽屉内容，首次进入搜索页直接去除顶部「错过了什么热搜」，去除视频半屏评论区左下角 AI 智搜圆钮，「我」页面只去每日签到排与不可关推广并完整跟随「更多功能」自由显隐；轻享版完整解锁「极简模式」15项本地持久化开关、个性图标并清除全部会员皇冠角标。
+#!author=Hey-sayiwanna
+#!category=Surge去广告
+#!date=2026-12-07
+#!version=20
+#!arguments=默认进关注:1,隐藏顶栏推荐:0,锁定推荐频道:0,屏蔽投票微博:1,热搜改单列:0,精简评论区:1,我的页宫格:8,精简我的页:1,精简消息页:1,去除AI智搜:1,轻享消息动态:1,脚本引擎:jsc
+#!arguments-desc=1. 默认进关注：1=每次打开默认停在「关注」页且不自动跳回推荐（默认），0=保持官方默认\n2. 隐藏顶栏推荐：0=保留顶栏「推荐」二字（默认），1=主版顶栏彻底隐藏「推荐」仅留「关注」\n3. 锁定推荐频道：0=不锁定个人频道，你在App内可随时自由添加/删除/排序新频道，同时将频道自动刷新推迟60年并自动剔除微博大赏·精选等官方活动栏（默认推荐）；也可填 热门/实时/同城 强制固定\n4. 屏蔽投票微博：1=在主版与轻享版关注、推荐/热门/实时/同城、探索发现、搜索、超话与视频流中自动过滤带「微博投票」卡片的水帖（含转发投票帖，不误伤带 AI 观点总结的普通微博，默认），0=保留\n5. 热搜改单列：0=保留原版双列热搜样式（默认），1=改为单列显示完整长标题\n6. 精简评论区：1=主版评论区对齐轻享版极简样式，去掉「首评」角标与全部会员皇冠/等级挂件（默认），0=保留原样\n7. 我的页宫格：8=保留主版「我」页面完整两排8个图标（默认），4=仅留第一排4个图标（相册·赞收藏·浏览记录·草稿箱）\n8. 精简我的页：1=去除VIP横幅与「每日签到/做任务」横排等不可关推广，默认底部只留「更多功能」栏，你在「更多功能」里开启的任何模块（如超话·钱包等）均原样显示（默认），0=仅去广告\n9. 精简消息页：1=去掉消息页左上角「发现群」并隐藏钱包·活动·微博小秘书等营销通知夹（不影响动态页，默认），0=仅去广告\n10. 去除AI智搜：1=移除帖子详情·视频半屏评论区左下角·搜索里的微博智搜/罗伯特AI图标及预载（默认），0=保留\n11. 轻享消息动态：1=轻享版初始默认开启消息动态模式（后续你在轻享版「我->极简模式设置->极简模式」里拨动任意一项开关均由 Surge 本地持久化接管并实时生效，默认），0=初始默认关闭\n12. 脚本引擎：jsc=极速高并发无排队（默认推荐），webview=兼容备用
+
+[Rule]
+# 微博私有 HTTPDNS 与 Spotlight 词包秒拒：仅按域名与明文 HTTP appkey 路径精准秒断，严禁封禁共用网关 IP 以免误伤 m.weibo.cn / WBox 小程序
+DOMAIN,dns.weibo.cn,REJECT-NO-DROP,pre-matching
+DOMAIN,spotlight.sinaimg.cn,REJECT-NO-DROP,pre-matching
+URL-REGEX,^http:\/\/(?:[0-9]+\.){3}[0-9]+(?:\/v?\d+)?\/(?:sign_)?(?:(?:d|ss)[46]?|resolve)\?appkey=,REJECT-NO-DROP
+
+# 纯广告图片、曝光监播与第三方开屏 SDK 秒断（仅拦纯静态曝光/监播子域，不拦 sdkapp/bootrealtime 主域以防客户端重试卡顿）
+DOMAIN-SUFFIX,api.touch-moblie.com,REJECT-NO-DROP,pre-matching
+DOMAIN,huodong.weibo.cn,REJECT-NO-DROP,pre-matching
+DOMAIN,adstrategy.biz.weibo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,kadmimage.biz.weibo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,adimg.uve.weibo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,adimg.vue.weibo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,fastimage.uve.weibo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,click.uve.weibo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,datacollection.uve.weibo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,preload-click.uve.weibo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,preload-impression.uve.weibo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,zymo.mps.weibo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,alitui.weibo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,alitui.weibo.com.cn,REJECT-NO-DROP,pre-matching
+DOMAIN,wax.weibo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,wax.weibo.com.cn,REJECT-NO-DROP,pre-matching
+DOMAIN,tui.weibo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,adpinpai.video.weibocdn.com,REJECT-NO-DROP,pre-matching
+DOMAIN,game.weibo.com,REJECT-NO-DROP,pre-matching
+DOMAIN,game.weibo.cn,REJECT-NO-DROP,pre-matching
+DOMAIN,sbeacon.sina.com.cn,REJECT-NO-DROP,pre-matching
+
+# 关键流畅度保障：显式放行双端 API、WBox H5、图片视频 CDN 与互联 SDK 直连（跳过末尾 GEOIP CN 同步 DNS 解析锁）
+DOMAIN-SUFFIX,uve.weibo.com,DIRECT
+DOMAIN-SUFFIX,weibo.com,DIRECT
+DOMAIN-SUFFIX,weibocdn.com,DIRECT
+DOMAIN-SUFFIX,weibo.cn,DIRECT
+DOMAIN-SUFFIX,sinaimg.cn,DIRECT
+DOMAIN-SUFFIX,sina.cn,DIRECT
+DOMAIN-SUFFIX,sinajs.cn,DIRECT
+DOMAIN-SUFFIX,xdrun.com,DIRECT
+DOMAIN-SUFFIX,connect.qq.com,DIRECT
+
+[Map Local]
+# 屏蔽启动时 SDK 监控与动态动效广告资源包预拉取
+^https?:\/\/sdkmonitor\.biz\.weibo\.com\/common-resource(?:\?|$) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
+
+# 屏蔽每点开帖子后台自动预载的「微博智搜」AI 聊天卡片与追问词生成
+^https?:\/\/ai\.s\.weibo\.com\/api\/chat\/pm\/preload\.json data-type=text data="{\"code\":0,\"data\":{}}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/direct_messages\/ai_may_be_ask_(?:show|generate)(?:\?|$) data-type=text data="{\"code\":0,\"data\":{}}" status-code=200 header="Content-Type:application/json"
+
+# 阻断首页左上角「超话」侧边抽屉流预载与拉取（223KB -> 40B 本地 0ms 秒空，不影响正常点进单个超话社区）
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/statuses\/container_timeline_topic\?(?:.*&)?(?:fid|flowId|fromlog)=232590_-_left_discovery data-type=text data="{\"items\":[],\"moreInfo\":{\"noMore\":true}}" status-code=200 header="Content-Type:application/json"
+
+# 屏蔽首页关注流顶部整排直播头像横栏
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/)?live\/media_homelist(?:\?|$) data-type=text data="{\"code\":100000,\"data\":[],\"msg\":\"succ\"}" status-code=200 header="Content-Type:application/json"
+
+# 屏蔽点赞与刷视频突发「领金币 / +0.03元现金 / 限时宝箱红包」外部任务激励、自动签到弹窗及任务弹窗接口（1.7KB -> 本地 56B 0ms 秒空）
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/task\/[\w\/]*|checkin\/(?:add|show|list|stream|popup|task|reward|info)|ug\/(?:checkin|task|gold|coin|incentive|welfare)\/[\w\/]*)(?:\?|$) data-type=text data="{\"status\":40000,\"show\":0,\"show_time\":0,\"msg\":\"\",\"data\":{}}" status-code=200 header="Content-Type:application/json"
+
+# 屏蔽双端信息流广告拉取、评论弹幕、正向推荐流、好友气泡、每日弹窗与红包轮询（严禁拦 push/applet、messageflow 与 cardlist?v_f=2，确保联系人/个性图标/浏览记录/动态页 100% 正常）
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:ad\/[\w\/]*|comments\/bullet_screens|statuses\/(?:container_positive|push_info|friends\/bubble)|ug\/(?:checkin\/(?:list|stream)|read\/redpacket\/config)|push\/(?:daily|info)|!\/multimedia\/video\/red_package\/[\w\/]*|video\/(?:redpacket|tiny_video_info_show)|photo\/info|vote\/get_vote_detail|account\/recommend_interesttags|profile\/recommend_popuser)(?:\?|$) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
+
+# 屏蔽搜索框滚动热词轮询、超话底部红点与弹窗/Toast 挂件（保留 search/container_discover 正常发现流内容）
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/chaohua\/discovery\/home_bottom\/switch|!\/huati\/(?:discovery_home_bottom_getdotinfo|mobile_discovery_searchchange)|!\/wbox\/\w+\/(?:home_bottom_modal|home_bottom_toast|interest_category)|!\/(?:search\/finder_nav_polling|sug\/list\/finderchange|was\/finder\/searchbarchange)|search\/finder_nav_polling|hot\/hours_spotlight)(?:\?|$) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
+
+# 微博轻享版专属：本地 0ms 秒回开屏联投广告、搜索框默认推广填词、热搜推荐用户与私信绿洲树洞推荐位
+^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_coopen_ads(?:&|$) data-type=text data="{\"retcode\":0,\"info\":\"\",\"data\":{\"ad_list\":[],\"pic_ad\":[],\"gdt_video_ad_ios\":[],\"gdt_video_ad_android\":{},\"display_ad\":0,\"close_cyt\":1,\"ad_ios_id\":null,\"app_ad_ios_id\":null,\"reserve_ad_ios_id\":\"\",\"reserve_app_ad_ios_id\":\"\",\"ad_duration\":604800,\"ad_cd_interval\":604800}}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_searching_info(?:&|$) data-type=text data="{\"retcode\":0,\"info\":\"\",\"data\":{\"expiration_time\":\"86400\",\"cards\":[{\"tip\":\"搜索微博\",\"word\":\"\"}]}}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?:hot_search_users|treehole)(?:&|$) data-type=text data="{\"retcode\":0,\"info\":\"\",\"data\":[],\"ext\":{}}" status-code=200 header="Content-Type:application/json"
+
+# 微博轻享版 7.2.7+ 广点通/灵云开屏竞价与摇一摇广告决策接口 + 实时开屏快速跳过(4016)
+^https?:\/\/tqt\.weibo\.cn\/(?:api\/fortune\/decisionMaker|data\/collect\.php|sdk\/v\d+\/conf) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/bootrealtime\.uve\.weibo\.com\/v\d+\/ad\/realtime data-type=text data="{\"code\":4016}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/sdkapp\.uve\.weibo\.com\/interface\/sdk\/(?:get-lbs-cell-info\.php|sdkconfig\.php) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
+
+[Script]
+# 极速接管「微博」主版与双端共用核心流（轻享版 c=weicoabroad 自动豁免长文展开/帖子详情/主页等透传接口，零缓冲直通提速）
+WeiboPure-Main = type=http-response,pattern=^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:push\/active|account\/login|device\/get|remind\/unread_count|client\/(?:publisher_list|abserver_list|get_grayfeature|interrupt)|!\/client\/light_skin|checkin\/[\w\/]*|groups\/(?:allgroups(?:\/v\d+)?|timeline)|cardlist|page|0?flowpage|flowlist|searchall|search\/(?:finder|container_discover|container_timeline)|!\/huati\/discovery_home_bottom_channels|container\/(?:asyn|get_item)|statuses\/(?:(?!.*[?&]c=weicoabroad)(?:container_detail(?=\?|$)|extend|show|longtext_show_batch)|container_detail_(?:comment|mix|forward)|container_timeline(?:_hot|_topic|_topicpage|_unread)?|unread_hot_timeline|unread_friends_timeline|unread_topic_timeline|friends\/timeline|friends_timeline|repost_timeline|video_mixtimeline)|\w{5}\/(?:statuses_unread_hot_timeline|timeline|cardlist)|comments\/(?:build_comments|mix_comments)|(?!.*[?&]c=weicoabroad)profile\/(?:me|userinfo|container_timeline|statuses\/tab|dealatt)|(?!.*[?&]c=weicoabroad)like\/set_like|friendships\/(?:create|destroy)|direct_messages\/user_list|messageflow\/notice|video\/(?:remind_info|home_channels|detail_frame|comment_half_screen|flow_video_list|flow_stream|flow_stream_cache|tiny_stream_video_list|full_screen_stream|tiny_stream_mid_detail|community_tab))(?:\?|$),requires-body=1,max-size=1572864,timeout=5,engine={{{脚本引擎}}},argument="默认进关注={{{默认进关注}}}&隐藏顶栏推荐={{{隐藏顶栏推荐}}}&锁定推荐频道={{{锁定推荐频道}}}&屏蔽投票微博={{{屏蔽投票微博}}}&热搜改单列={{{热搜改单列}}}&精简评论区={{{精简评论区}}}&我的页宫格={{{我的页宫格}}}&精简我的页={{{精简我的页}}}&精简消息页={{{精简消息页}}}&去除AI智搜={{{去除AI智搜}}}&轻享消息动态={{{轻享消息动态}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js,script-update-interval=86400
+
+# 接管「微博轻享版」portal.php（含极简模式本地持久化、VIP专属设置去图标解锁、探索页/趋势页联动）、主版私信入口与桌面图标/皮肤解锁
+WeiboPure-IntlAndVip = type=http-response,pattern=^https?:\/\/(?:weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?!(?:get_coopen_ads|get_searching_info|hot_search_users|treehole|get_feedback|show|user_footprint_new|forbid_footprint)(?:&|$))\w+|new\.vip\.weibo\.cn\/(?:aj\/(?:appicon|iconstyle)\/\w+|littleskin\/preview)|dp\.im\.weibo\.cn\/entrance(?:\?|$)),requires-body=1,max-size=524288,timeout=5,engine={{{脚本引擎}}},argument="默认进关注={{{默认进关注}}}&隐藏顶栏推荐={{{隐藏顶栏推荐}}}&锁定推荐频道={{{锁定推荐频道}}}&屏蔽投票微博={{{屏蔽投票微博}}}&热搜改单列={{{热搜改单列}}}&精简评论区={{{精简评论区}}}&我的页宫格={{{我的页宫格}}}&精简我的页={{{精简我的页}}}&精简消息页={{{精简消息页}}}&去除AI智搜={{{去除AI智搜}}}&轻享消息动态={{{轻享消息动态}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js,script-update-interval=86400
+
+# 接管双端开屏广告预下载清理（清空本地缓存开屏订单）
+WeiboPure-Splash = type=http-response,pattern=^https?:\/\/(?:bootpreload\.uve\.weibo\.com\/v\d+\/ad\/preload|sdkapp\.uve\.weibo\.com\/interface\/sdk\/sdkad\.php|wbapp\.uve\.weibo\.com\/(?:preload\/get_ad|wbapplua\/wbpullad\.lua))(?:\?|$),requires-body=1,max-size=524288,timeout=5,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/WeiboPure.v20.js,script-update-interval=86400
+
+[MITM]
+hostname = %APPEND% api.weibo.cn, mapi.weibo.com, weibointl.api.weibo.cn, dp.im.weibo.cn, *.uve.weibo.com, tqt.weibo.cn, new.vip.weibo.cn, ai.s.weibo.com, sdkmonitor.biz.weibo.com
```
</details>
- Scripts/mirrors/Hey-sayiwanna/WeiboPure.v19.js · 新增成功 · +1976 / -0

<details>
<summary>展开差异（+1976 / -0）</summary>

```diff
@@ -0,0 +1,1976 @@
+// WeiboPure.v19.js — 微博 & 微博轻享版全合一极速去广告、双端屏蔽投票水帖、60年免溢出防刷新与精简脚本 (Hey-sayiwanna)
+(() => {
+  if (typeof $response === "undefined" || !$response || typeof $response.body !== "string" || $response.body.length < 2) {
+    return $done({});
+  }
+  const rawBody = $response.body;
+  const url = ($request && $request.url) || "";
+
+  // 0. 前置短路：首页左上角「超话」侧拉抽屉流直接返回空列表（与 Map Local 双保险，不影响正常进入具体超话）
+  if (url.includes("/2/statuses/container_timeline_topic") && url.includes("left_discovery")) {
+    return $done({
+      body: '{"items":[],"moreInfo":{"noMore":true}}'
+    });
+  }
+
+  // 1. 参数解析（前置轻量解析，兼容中英文键名与旧版参数）
+  const args = {
+    default_follow: 1,
+    hide_home_hot: 0,
+    lock_hot_channels: "0",
+    block_vote: 1,
+    single_col_hot: 0,
+    clean_comment: 1,
+    profile_grid: 8,
+    clean_profile: 1,
+    clean_message: 1,
+    clean_ai: 1,
+    intl_msg_trends: 1
+  };
+  const ARG_MAP = {
+    "默认进关注": "default_follow",
+    default_follow: "default_follow",
+    "隐藏顶栏推荐": "hide_home_hot",
+    hide_home_hot: "hide_home_hot",
+    "锁定推荐频道": "lock_hot_channels",
+    lock_hot_channels: "lock_hot_channels",
+    "屏蔽投票微博": "block_vote",
+    block_vote: "block_vote",
+    "热搜改单列": "single_col_hot",
+    single_col_hot: "single_col_hot",
+    "精简评论区": "clean_comment",
+    clean_comment: "clean_comment",
+    "我的页宫格": "profile_grid",
+    profile_grid: "profile_grid",
+    "精简我的页": "clean_profile",
+    "我的页模块": "clean_profile",
+    clean_profile: "clean_profile",
+    profile_cards: "clean_profile",
+    "精简消息页": "clean_message",
+    "精简私信夹": "clean_message",
+    clean_message: "clean_message",
+    "去除AI智搜": "clean_ai",
+    clean_ai: "clean_ai",
+    "轻享消息动态": "intl_msg_trends",
+    intl_msg_trends: "intl_msg_trends"
+  };
+  if (typeof $argument === "string" && $argument.length > 0) {
+    for (const pair of $argument.split("&")) {
+      const eq = pair.indexOf("=");
+      if (eq <= 0) continue;
+      let k = pair.slice(0, eq).trim();
+      let v = pair.slice(eq + 1).trim();
+      try {
+        k = decodeURIComponent(k);
+      } catch (_) {}
+      try {
+        v = decodeURIComponent(v);
+      } catch (_) {}
+      const mapped = ARG_MAP[k];
+      if (mapped && v !== "" && !v.startsWith("{{{")) {
+        const n = Number(v);
+        if (mapped === "lock_hot_channels") {
+          args.lock_hot_channels = v;
+        } else if (mapped === "clean_profile") {
+          args.clean_profile = (v === "0" || n === 0) ? 0 : 1;
+        } else {
+          args[mapped] = Number.isNaN(n) ? v : n;
+        }
+      }
+    }
+  }
+
+  // 2. 灰度开关零 JSON.parse 热补丁（阻断首页左上角超话、card217 错过了热搜、视频半屏评论左下角 AI 智搜 p_mm_half_ai_search_ios 与动态底栏）
+  if (url.includes("/2/client/abserver_list") || url.includes("/2/client/get_grayfeature")) {
+    const baseRe = /("(?:p_checkin_\w+|p_video_(?:checkin|box|reward|redpacket|task)_\w+|p_ug_box_\w+|p_sg_(?:new_home_\w+|newhome_\w+|page_new_home_\w+|home_\w+|top_super_group_\w+|v_supergroup_\w+|left_discover\w*|topleft_guide_\w+|side_pub_module_\w+|ugc_dot_view_\w+|ugc_animate_dot_\w+|entrance_lottie_\w+|pop_guide_\w+|checkin_\w+|one_checkin_\w+|lucky_bag_\w+|fans_packet_\w+|fans_envelope_\w+|comment_luck_bag_\w+)|p_supergroup_newbar_\w+|p_ug_navlottery_\w+|p_ad_\w+|wb_ad_\w+|p_search_card217_\w*|p_card_217_\w*|p_search_hot_widget_alert_\w*|p_hot_search_title_audio_bubble|p_video_hot_search_card_\w+|p_video_comment_hot_search_\w+|p_wbl_half_comment_float_\w+|p_wbl_sg_comment_redpacket_\w+|p_feed_(?:content_supertopic_enable|super_topic_forward_title_enable|vip_like_anim_enable)|p_msg_(?:noticeflow_supertopic_enable|super_topic_tags_enable)|p_hot_channel_bubble_enable_d94|p_hot_channel_\w+|p_feed_hot_channel_\w+|p_discover_tab_lottie_a_enable|p_task_(?:rp|time_box)_\w+|p_ug_(?:rp|signin)_\w+|p_search_gold_broadcast\w*|p_sg_(?:page_like_guide_\w+|pagestreamlikeguide_\w+)|p_feed_(?:push_taskrewards_like_enable|attitude_bar_show_reward_enable|content_show_reward_guide_enable)|[^"]*(?:[rR]ed[pP]ack(?:et)?|red_packet)(?![^"]*(?:disable|fix))[^"]*)"\s*:\s*)(true|"true"|"True")/g;
+    let patched = rawBody
+      .replace(baseRe, (_, pfx, val) => pfx + (val.charAt(0) === '"' ? '"false"' : "false"))
+      .replace(/("p_sg_pagev2_c82_enable"\s*:\s*)"1"/g, '$1"0"');
+    if (args.block_vote && !args.clean_ai) {
+      patched = patched.replace(/("p_feed_ruibin_enable_ai_vote"\s*:\s*)(true|"true"|"True")/g, (_, pfx, val) => pfx + (val.charAt(0) === '"' ? '"false"' : "false"));
+    }
+    if (args.clean_ai) {
+      const aiRe = /("(?:p_mm_half_ai_search_\w*|p_mm_chat_(?:log_)?ai_\w*|p_detail_dyna_\w*|p_ai_(?:anchor|bottom|comment|composer|image|preload|prload|search|share)\w*|p_aigc_\w*|p_sg_page_ai_\w*|p_feed_(?:detail_floating_ai_\w+|ai_\w+|detail_ai_\w+|detail_dyna_bottom_bar_\w+|footer_smart_search\w*|half_cmt_cp_ai_\w+|ruibin_enable_ai_vote)|p_enable_(?:ai_search_\w+|detail_dyna_btn_bar\w*|detail_page_dyna_btn_bar\w*)|p_msg_ai_\w*|p_search_(?:ai_\w+|footer_flota_\w+|result_ai_\w+)|p_searchall_half_zhisou|p_searchvc_add_ai_\w*|p_userinfo_ai\w*|p_video_ai_\w*|p_wbl_ai_\w*|wb_hot_ai_\w*)"\s*:\s*)(true|"true"|"True")/g;
+      patched = patched.replace(aiRe, (_, pfx, val) => pfx + (val.charAt(0) === '"' ? '"false"' : "false"));
+    }
+    if (url.includes("/2/client/get_grayfeature")) {
+      patched = patched.replace(/("ab_version"\s*:\s*)(\d+)/, (_, pfx, num) => pfx + String(Number(num) + 7));
+    }
+    return $done(patched === rawBody ? {} : {
+      body: patched
+    });
+  }
+
+  // 3. SDK 开屏广告（兼容尾部附带非标准 "OK" 字符串）
+  if (url.includes("/interface/sdk/sdkad.php")) {
+    try {
+      const s = rawBody.indexOf("{");
+      const e = rawBody.lastIndexOf("}");
+      if (s < 0 || e <= s) return $done({});
+      const o = JSON.parse(rawBody.slice(s, e + 1));
+      if (!o || typeof o !== "object" || Array.isArray(o)) return $done({});
+      Object.assign(o, {
+        needlocation: false,
+        show_push_splash_ad: false,
+        background_delay_display_time: 31536000,
+        lastAdShow_delay_display_time: 31536000,
+        realtime_ad_video_stall_time: 0,
+        realtime_ad_timeout_duration: 0
+      });
+      if (Array.isArray(o.ads)) o.ads = [];
+      if (o.cached_ad && Array.isArray(o.cached_ad.ads)) o.cached_ad.ads = [];
+      return $done({
+        body: JSON.stringify(o) + (/OK\s*$/.test(rawBody) ? "OK" : "")
+      });
+    } catch (_) {
+      return $done({});
+    }
+  }
+
+  // 识别是否为「微博轻享版（原国际版）」请求（兼顾 URL 参数与 POST 请求头 User-Agent: WeiboOverseas / com.weibo.international）
+  let reqUA = "";
+  const reqHeaders = $request && $request.headers;
+  if (reqHeaders && typeof reqHeaders === "object") {
+    reqUA = reqHeaders["User-Agent"] || reqHeaders["user-agent"] || "";
+    if (!reqUA) {
+      for (const hk of Object.keys(reqHeaders)) {
+        if (hk.toLowerCase() === "user-agent") {
+          reqUA = reqHeaders[hk] || "";
+          break;
+        }
+      }
+    }
+  }
+  const isIntl =
+    url.includes("c=weicoabroad") ||
+    url.includes("Weibo_intl") ||
+    url.includes("weibointl.") ||
+    /WeiboOverseas|Weibo_intl|Weibo(?:%20|\s)intl|com\.weibo\.international/i.test(String(reqUA));
+  if (
+    isIntl && (
+      (url.includes("/2/statuses/container_detail") && !url.includes("container_detail_")) ||
+      url.includes("/2/statuses/extend") ||
+      url.includes("/2/statuses/show") ||
+      url.includes("/2/statuses/longtext_show_batch") ||
+      url.includes("/2/profile/")
+    )
+  ) {
+    return $done({});
+  }
+
+  // 点赞接口零损耗快速放行：不含任务领金币/红包弹窗字段时 0ms 原样直通，绝不影响点赞落库与动效
+  if (url.includes("/2/like/set_like")) {
+    if (!/(?:"(?:task|task_info|external_task|t_token|ug_info|ug_task|redpacket|red_packet|hongbao|float_info|incentive_info)"|"金币"|"领现金")/i.test(rawBody)) {
+      return $done({});
+    }
+  }
+
+  let obj;
+  try {
+    obj = JSON.parse(rawBody);
+  } catch (_) {
+    return $done({});
+  }
+  if (!obj || typeof obj !== "object") return $done({});
+
+  const ALLOW_FOLLOW_GROUPS = new Set(["全部关注", "最新微博", "特别关注", "好友圈", "互相关注", "原创", "视频"]);
+  const COMMENT_AD_TYPES = new Set(["广告", "廣告", "相关内容", "推荐", "热推", "推薦", "荐读", "相关评论"]);
+  const DISCOVER_DROP_CARDS = new Set([22, 118, 206, 217, 247, 249, 261, 291]);
+  const TOP4_GRID_IDS = new Set(["100505_-_album", "100505_-_like", "100505_-_watchhistory", "100505_-_draft"]);
+  // 仅包含「更多功能」(mecard/revision) 内无法手动关闭的固定推广卡（凡 canEdit==="1" 的用户可自选模块一律保留）
+  const PROFILE_NON_REMOVABLE_DROP = new Set([
+    "100505_-_labelcard", "100505_-_newusertask", "100505_-_adphoto", "100505_-_advideo",
+    "100505_-_hongbao2022", "100505_-_hongrenjie2022", "100505_-_weibonight2023",
+    "mine_attent_title", "100505_-_meattent_pic"
+  ]);
+  const REMIND_JUNK_KEYS = [
+    "home_super_group", "supertopic_unread", "RedPackets", "qiandao", "daka", "sign_gift", "jifen",
+    "jieqian", "jieqian1", "jieqian2", "jieqian3", "licai", "licai1", "licai2", "licai3",
+    "xinyongka1", "xinyongka2", "xinyongka3", "jinrong1", "jinrong2", "jinrong3", "fafacredit",
+    "fenqi", "creditcard", "card_coupon", "card_privilegeone", "card_privilegetwo", "lucky_treasure",
+    "leguagua", "wccaipiao", "caipiao", "jingcai", "feed_remind_bubble", "thedot_test", "thedot_test02",
+    "featured_channel", "hot_channel", "hot_Rankinglist_icon"
+  ];
+  const MENU_DENY = new Set([
+    "creatortypeask", "creator_task", "mblog_menus_avatar_widget", "mblog_menus_card_bg",
+    "mblog_menus_custom", "mblog_menus_home", "mblog_menus_novelty", "mblog_menus_open_reward",
+    "mblog_menus_popularize", "mblog_menus_promote", "mblog_menus_video_feedback",
+    "mblog_menus_video_later", "vip_like_animation"
+  ]);
+  const DM_JUNK_NAMES = new Set([
+    "活动通知", "钱包通知", "热搜简报", "微博智搜", "创作者小助手", "上新通知",
+    "微博小秘书", "微博会员小秘书", "微博会员", "微博红包", "种草小星星",
+    "闪聊", "绿洲", "微博任务", "微博钱包", "超话小秘书"
+  ]);
+  const DM_JUNK_UIDS = new Set([
+    "1642909335", "4771252927990411", "4773092491265397", "5032082252763255", "7892270010",
+    "4773091677573953", "4891891982403966", "5743923782", "2715025067", "5136362277", "6571964646"
+  ]);
+
+  const del = (o, keys) => {
+    if (o && typeof o === "object")
+      for (const k of keys) delete o[k];
+  };
+  const delDirty = (o, keys) => {
+    let changed = false;
+    if (o && typeof o === "object") {
+      for (const k of keys) {
+        if (k in o) {
+          delete o[k];
+          changed = true;
+        }
+      }
+    }
+    return changed;
+  };
+  const finish = () => $done({
+    body: JSON.stringify(obj)
+  });
+
+  try {
+    // 4. 开屏预载清理
+    if (url.includes("/ad/preload") || url.includes("/wbapplua/wbpullad.lua") || url.includes("/preload/get_ad")) {
+      if (Array.isArray(obj.ads)) obj.ads = [];
+      if (obj.ads && Array.isArray(obj.ads.creatives)) obj.ads.creatives = [];
+      if (obj.cached_ad && Array.isArray(obj.cached_ad.ads)) obj.cached_ad.ads = [];
+      obj.last_ad_show_interval = 31536000;
+      if ("background_interval" in obj) obj.background_interval = 31536000;
+      if ("realtime_api_timeout" in obj) obj.realtime_api_timeout = 0;
+      if ("realtime_video_stall_time" in obj) obj.realtime_video_stall_time = 0;
+      if ("foreground_req_preload" in obj) obj.foreground_req_preload = 0;
+      return finish();
+    }
+
+    // 5. 私信长连接入口配置（去消息页左上角发现群、福袋与 AI 机器人）
+    if (url.includes("dp.im.weibo.cn/entrance")) {
+      if (args.clean_message) {
+        obj.enable_lucky_bag = 0;
+        del(obj.ext, ["discovery_group_scheme", "goldfans_scheme", "goldfans_icon_url"]);
+        if (obj.multilingualism) obj.multilingualism.discovery_group_label = "";
+      }
+      if (args.clean_ai) {
+        obj.chatbot_ids = [];
+        obj.chatbot = {};
+      }
+      return finish();
+    }
+
+    // 6. 微博轻享版 portal.php 全接口处理（未知只读接口零拷贝放行）
+    if (url.includes("weibointl.api.weibo.") && url.includes("/portal.php")) {
+      const modified = handleWeiboIntlPortal(url, obj);
+      return modified === false ? $done({}) : finish();
+    }
+
+    // 7. 桌面图标/个性挂件/底栏浅色皮肤解锁与客户端来源推广条清理
+    if (url.includes("/aj/appicon/")) {
+      if (obj.data && Array.isArray(obj.data.list)) {
+        for (const item of obj.data.list)
+          if (item && item.cardType) item.cardType = 2;
+      }
+      return finish();
+    }
+    if (url.includes("/aj/iconstyle/")) {
+      if (obj.data && Array.isArray(obj.data.list)) {
+        for (const item of obj.data.list) {
+          if (item && typeof item === "object") item.have = true;
+        }
+      }
+      return finish();
+    }
+    if (url.includes("/!/client/light_skin")) {
+      if (obj.data && typeof obj.data === "object") obj.data.canUse = 1;
+      return finish();
+    }
+    if (url.includes("/littleskin/preview")) {
+      if (obj.data && obj.data.skin_info) obj.data.skin_info.status = 1;
+      return finish();
+    }
+    if (url.includes("/2/device/get")) {
+      if (Array.isArray(obj.cards)) obj.cards = [];
+      return finish();
+    }
+
+    // 8. 登录、启动中断配置、全局激活与红点
+    if (url.includes("/2/account/login")) {
+      const intlHideHot = isIntl && readIntlSimpleSwitches()["1"] === 0;
+      if (args.default_follow || intlHideHot) {
+        if (typeof obj.tabbar === "string" && obj.tabbar.length > 2) {
+          try {
+            const tb = JSON.parse(obj.tabbar);
+            patchTabbarObject(tb);
+            obj.tabbar = JSON.stringify(tb);
+          } catch (_) {}
+        } else if (obj.tabbar) {
+          patchTabbarObject(obj.tabbar);
+        }
+      }
+      if (isIntl && obj.user && typeof obj.user === "object") {
+        Object.assign(obj.user, {
+          mbtype: 12,
+          mbrank: 7,
+          member_type: 1,
+          svip: 1,
+          vvip: 1
+        });
+        del(obj.user, ["icons", "avatargj_id", "avatar_extend_info", "cardid"]);
+      }
+      obj.interceptad_type = "";
+      return finish();
+    }
+
+    if (url.includes("/2/client/interrupt")) {
+      patchTabbarDefaultFollow(obj);
+      return finish();
+    }
+
+    if (url.includes("/2/push/active")) {
+      del(obj, [
+        "compose_add_guide", "floating_windows_force_show", "interceptad", "interceptad_cardlist",
+        "loginconfig", "profile_lotties", "ug_red_paper", "weibo_pic_banner", "pic_viewer_banner",
+        "surprise_config", "appointment_info", "vchannel_benefits", "free_traffic_config",
+        "evaluation_composer_data", "recom_interest_content"
+      ]);
+      Object.assign(obj, {
+        home_function: 0,
+        sg_show_type: false,
+        home_leftbar_icon: "",
+        navigate_extend: {
+          navigate_type: 0,
+          navigate_scheme: ""
+        },
+        disable_floating_window: "1",
+        floating_window_for_live_streaming: false,
+        floating_window_show_interval: 31536000,
+        floating_windows: [],
+        feed_bubbles: {
+          is_show: "0",
+          show_times: []
+        },
+        video_edit_button_list: [],
+        check_clipboard_switch: 0,
+        open_check_passcode: "0",
+        passcode_rules: [],
+        forbid_open_spotlight: 1,
+        feed_redpacket: {
+          type: "0",
+          icon: "",
+          icon_reverse: "",
+          pre_icon: "",
+          pre_icon_reverse: "",
+          finish_icon: "",
+          scheme: "",
+          pre_scheme: "",
+          guide: "",
+          ext: "",
+          interval: "31536000",
+          starttime: "2208960000",
+          endtime: "2209046399"
+        }
+      });
+      if (obj.refresh_config) delete obj.refresh_config.groups_interval;
+      obj.hot_group_update_time_interval = "525600";
+      obj.sys_channel = 0;
+      if (obj.video_config && typeof obj.video_config === "object") {
+        obj.video_config.red_packet = {
+          enable: "0"
+        };
+      }
+      del(obj, ["checkin_popup", "video_redpacket", "task_popup"]);
+      del(obj, ["hot_channel", "operate_channel", "force_channel"]);
+      if (typeof obj.abtest_version_number === "number") obj.abtest_version_number += 7;
+      if (typeof obj.abserver_version === "string" && obj.abserver_version && !obj.abserver_version.endsWith("_wp7")) {
+        obj.abserver_version = obj.abserver_version.replace(/_wp\d+$/, "") + "_wp7";
+      }
+      if (args.default_follow) obj.feedlist_change_group = [];
+      if (args.clean_ai) obj.ai_preload_config = {};
+      if (args.clean_message) delete obj.groupscheme;
+      if (obj.remind_list && Array.isArray(obj.remind_list.cards)) {
+        obj.remind_list.cards = obj.remind_list.cards.filter((c) => {
+          if (!c || c.id === "supertopic_unread") return false;
+          if (args.clean_message && c.id === "message") c.childnode = [];
+          if (c.id === "public_function_entrance" && Array.isArray(c.childnode)) {
+            c.childnode = c.childnode.filter((sub) => sub && sub.id !== "home_super_group");
+          }
+          return true;
+        });
+      }
+      if (obj.video_config) obj.video_config.red_packet = {
+        enable: "0"
+      };
+      patchTabbarDefaultFollow(obj);
+      return finish();
+    }
+
+    if (url.includes("/2/remind/unread_count")) {
+      obj.featured_channel = 0;
+      obj.is_show_hot_dot = 0;
+      obj.status_hot = 0;
+      obj.status_hot_home = 0;
+      if (obj.ext)
+        for (const k of REMIND_JUNK_KEYS)
+          if (k in obj.ext) obj.ext[k] = 0;
+      if (obj.ext_new) {
+        for (const k of REMIND_JUNK_KEYS) {
+          if (obj.ext_new[k] && typeof obj.ext_new[k] === "object") obj.ext_new[k] = {
+            count: 0
+          };
+        }
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/like/set_like")) {
+      del(obj, [
+        "task", "task_info", "external_task", "ug_info", "ug_task", "ug_red_paper",
+        "redpacket", "red_packet", "hongbao", "reward_info", "float_info",
+        "toast", "popup", "dialog", "alert", "incentive_info"
+      ]);
+      if (obj.status && typeof obj.status === "object") cleanMblog(obj.status);
+      return finish();
+    }
+
+    if (url.includes("/2/checkin/")) {
+      obj.status = 40000;
+      obj.show = 0;
+      obj.show_time = 0;
+      obj.msg = "";
+      obj.data = {};
+      del(obj, ["popup", "popup_new", "popup_202512", "button", "reward", "task"]);
+      return finish();
+    }
+
+    if (url.includes("/2/client/publisher_list")) {
+      const keepNames = new Set(["写微博", "图片", "相册", "视频", "拍摄", "图片/视频", "长文", "文章", "头条文章"]);
+      const allowedIds = new Set();
+      if (Array.isArray(obj.elements)) {
+        obj.elements = obj.elements.filter((el) => {
+          if (!el || !keepNames.has(el.app_name) || String(el.scheme || "").includes("content=#")) return false;
+          if (el.id) allowedIds.add(String(el.id));
+          return true;
+        });
+      }
+      if (obj.config && allowedIds.size > 0) {
+        for (const cfg of Object.values(obj.config)) {
+          if (cfg && Array.isArray(cfg.element_ids)) {
+            cfg.element_ids = cfg.element_ids.filter((id) => allowedIds.has(String(id)));
+          }
+        }
+      }
+      obj.tips = [];
+      return finish();
+    }
+
+    if (url.includes("/2/video/remind_info")) {
+      Object.assign(obj, {
+        bubble_dismiss_time: 0,
+        exist_remind: false,
+        image_dismiss_time: 0,
+        image: "",
+        tips: ""
+      });
+      return finish();
+    }
+
+    // 9. 首页顶栏标签、关注流分组与双端「推荐」子频道强力锁定（阻断微博大赏/精选等官方推送频道插入）
+    if (url.includes("/2/groups/allgroups")) {
+      const lockedHotTitles = parseLockedHotChannels(args.lock_hot_channels);
+      if (isIntl && !args.default_follow && lockedHotTitles.length === 0 && !url.includes("/allgroups/v")) {
+        return $done({});
+      }
+      if (url.includes("/allgroups/v")) {
+        const intlHideHot = isIntl && readIntlSimpleSwitches()["1"] === 0;
+        if (args.default_follow || intlHideHot) {
+          obj.defaultPageId = "homeFeed";
+          obj.feed_default = 0;
+        }
+        if (Array.isArray(obj.pageDatas)) {
+          obj.pageDatas = obj.pageDatas.filter((item) => {
+            if (!item || item.pageDataType === "homeExtend") return false;
+            const isHomeHot = item.pageDataType === "homeHot" || item.pageId === "homeHot";
+            if ((!isIntl && args.hide_home_hot && isHomeHot) || (intlHideHot && isHomeHot)) {
+              return false;
+            }
+            if (isHomeHot) {
+              del(item, ["operateCategory", "insertDatas", "recommendCategory", "guide", "bubble", "tips"]);
+              if (item.myCategory && Array.isArray(item.myCategory.pageDatas)) {
+                const optDatas = (item.optionCategory && Array.isArray(item.optionCategory.pageDatas)) ?
+                  item.optionCategory.pageDatas :
+                  [];
+                item.myCategory.pageDatas = lockHotChannelArray(
+                  item.myCategory.pageDatas,
+                  optDatas,
+                  lockedHotTitles,
+                  isIntl,
+                  true
+                );
+              }
+            }
+            if (args.default_follow && Array.isArray(item.categories)) {
+              for (const cate of item.categories) {
+                if (cate && cate.title === "默认分组" && Array.isArray(cate.pageDatas)) {
+                  cate.pageDatas = cate.pageDatas.filter((g) => ALLOW_FOLLOW_GROUPS.has(g && g.title));
+                }
+              }
+            }
+            return true;
+          });
+        }
+      } else {
+        if (args.default_follow) obj.feed_default = 0;
+        if (Array.isArray(obj.groups)) {
+          let myHotGrp = null;
+          let optHotGrp = null;
+          for (const grp of obj.groups) {
+            if (!grp) continue;
+            if (args.default_follow && grp.title === "默认分组" && Array.isArray(grp.group)) {
+              grp.group = grp.group.filter((g) => ALLOW_FOLLOW_GROUPS.has(g && g.title));
+            } else if (grp.title === "我的频道" && Array.isArray(grp.group)) {
+              myHotGrp = grp;
+            } else if ((grp.title === "频道推荐" || grp.title === "全部频道") && Array.isArray(grp.group)) {
+              optHotGrp = grp;
+            }
+          }
+          if (myHotGrp) {
+            myHotGrp.group = lockHotChannelArray(
+              myHotGrp.group,
+              optHotGrp ? optHotGrp.group : [],
+              lockedHotTitles,
+              isIntl,
+              false
+            );
+          }
+        }
+      }
+      return finish();
+    }
+
+    // 10. 主版长文展开、帖子详情、视频半屏评论区（去除左下角 detail_dynamic AI 智搜圆钮）与评论流
+    if (url.includes("/2/statuses/longtext_show_batch")) {
+      if (obj.longtexts && Array.isArray(obj.longtexts.data)) {
+        for (const lt of obj.longtexts.data) cleanMblog(lt);
+      }
+      return finish();
+    }
+
+    if (
+      (url.includes("/2/statuses/container_detail") && !url.includes("container_detail_")) ||
+      url.includes("/2/video/comment_half_screen")
+    ) {
+      if (obj.pageHeader && obj.pageHeader.data && Array.isArray(obj.pageHeader.data.items)) {
+        obj.pageHeader.data.items = obj.pageHeader.data.items.filter(
+          (i) => i && ((i.category === "detail" && i.type === "status") || (i.category === "cell" && i.type === "span"))
+        );
+      }
+      if (args.clean_ai) {
+        del(obj, ["bottom_bar_dyna", "ai_search_config"]);
+        // 核心：视频半屏评论区与帖子详情 pageFooter 从 detail_dynamic 降级为 detail_default，直接消除左下角 AI 智搜悬浮圆钮
+        if (obj.pageFooter && obj.pageFooter.type === "detail_dynamic") {
+          obj.pageFooter.type = "detail_default";
+        }
+        if (obj.pageTitle) {
+          if (obj.pageTitle.data) delete obj.pageTitle.data.hot_search_words;
+          if (obj.pageTitle.type === "video_detail_hotwords") {
+            obj.pageTitle.type = "detail_default";
+            obj.pageTitle.data = {};
+          }
+        }
+      }
+      if (obj.detailInfo) {
+        if (obj.detailInfo.status) cleanMblog(obj.detailInfo.status);
+        if (obj.detailInfo.extend) cleanDetailExtend(obj.detailInfo.extend);
+      }
+      if (obj.loadedInfo && obj.loadedInfo.serviceMap && obj.loadedInfo.serviceMap.shareData) {
+        Object.assign(obj.loadedInfo.serviceMap.shareData, {
+          rp_share_tip: "",
+          rp_alert_scheme: "",
+          rp_passcode: ""
+        });
+      }
+      del(obj, ["popup", "popup_new", "popup_202512", "redpacket", "red_packet", "hongbao", "reward_info", "task", "task_info"]);
+      return finish();
+    }
+
+    if (url.includes("/2/statuses/extend")) {
+      cleanDetailExtend(obj);
+      return finish();
+    }
+
+    if (url.includes("/2/statuses/show")) {
+      cleanMblog(obj);
+      if (obj.text && typeof obj.text === "object") cleanMblog(obj.text);
+      delete obj.reward_info;
+      return finish();
+    }
+
+    if (url.includes("/2/statuses/container_detail_comment") || url.includes("/2/statuses/container_detail_mix")) {
+      delete obj.tip_msg;
+      if (obj.pageHeader && obj.pageHeader.data && Array.isArray(obj.pageHeader.data.items)) {
+        obj.pageHeader.data.items = obj.pageHeader.data.items.filter((i) => i && i.category === "detail");
+      }
+      if (Array.isArray(obj.items)) {
+        obj.items = obj.items.filter((item) => {
+          if (!item || item.type === "trend" || item.commentAdType || item.type === "comment_header_tip") return false;
+          if (item.category === "card" || item.category === "wboxcard" || item.category === "group") return false;
+          const d = item.data;
+          if (d) {
+            if (!shouldKeepComment(d) || COMMENT_AD_TYPES.has(d.adType || "") || d.card_type === 6 || d.card_type === 236) return false;
+            if (!isIntl) cleanCommentItem(d);
+          }
+          return true;
+        });
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/statuses/container_detail_forward")) {
+      if (Array.isArray(obj.items)) {
+        obj.items = obj.items.filter((item) => item && item.type === "forward" && !isAd(item.data));
+        if (!isIntl)
+          for (const item of obj.items)
+            if (item.data) cleanMblog(item.data);
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/comments/build_comments") || url.includes("/2/comments/mix_comments")) {
+      let changed = !isIntl;
+      if (Array.isArray(obj.datas)) {
+        const origLen = obj.datas.length;
+        obj.datas = obj.datas.filter((item) => {
+          if (!item || COMMENT_AD_TYPES.has(item.adType || "") || item.type === 6 || item.type === 15 || item.type === 41) return false;
+          const d = item.data;
+          if (d && d.ad_from_comment) return false;
+          if (!shouldKeepComment(d)) return false;
+          if (!isIntl) cleanCommentItem(d);
+          return true;
+        });
+        if (obj.datas.length !== origLen) changed = true;
+      }
+      if (Array.isArray(obj.root_comments)) {
+        const origLen = obj.root_comments.length;
+        obj.root_comments = obj.root_comments.filter((item) => {
+          if (!shouldKeepComment(item)) return false;
+          if (!isIntl) cleanCommentItem(item);
+          return true;
+        });
+        if (obj.root_comments.length !== origLen) changed = true;
+      }
+      if (!isIntl) {
+        if (Array.isArray(obj.comments))
+          for (const item of obj.comments) cleanCommentItem(item);
+        if (obj.rootComment) cleanCommentItem(obj.rootComment);
+        if (obj.status) cleanMblog(obj.status);
+      }
+      if (isIntl && !changed) return $done({});
+      return finish();
+    }
+
+    if (url.includes("/2/statuses/repost_timeline")) {
+      for (const k of ["reposts", "hot_reposts"]) {
+        if (Array.isArray(obj[k])) obj[k] = filterFeedArray(obj[k]);
+      }
+      return finish();
+    }
+
+    // 11. 超话流、热门推荐流与关注流（轻享版仅去广告，不修改博文内部结构）
+    if (url.includes("/2/statuses/container_timeline_topicpage")) {
+      if (Array.isArray(obj.items)) obj.items = filterFeedArray(obj.items);
+      return finish();
+    }
+
+    if (url.includes("/2/statuses/unread_topic_timeline")) {
+      if (Array.isArray(obj.cards)) {
+        obj.cards = obj.cards.filter((c) => {
+          if (!c) return false;
+          if (c.mblog) {
+            if (shouldDropMblog(c.mblog)) return false;
+            if (!isIntl) cleanMblog(c.mblog);
+            return true;
+          }
+          if (c.itemid === "bottom_mix_activity" || (c.top && c.top.title === "正在活跃") || (c.card_type === 200 && c.group)) return false;
+          if (Array.isArray(c.card_group) && c.card_group.length > 0) {
+            const firstId = String((c.card_group[0] && c.card_group[0].itemid) || "");
+            if (["guess_like_title", "cats_top_title", "chaohua_home_readpost_samecity_title"].includes(firstId)) return false;
+            c.card_group = c.card_group.filter((n) => n && !["chaohua_discovery_banner_1", "bottom_mix_activity"].includes(String(n.itemid || "")));
+          }
+          return true;
+        });
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/statuses/container_timeline_topic")) {
+      if (obj.loadedInfo) delete obj.loadedInfo.headers;
+      if (obj.header && obj.header.data) delete obj.header.data.follow_guide_info;
+      if (Array.isArray(obj.items)) {
+        obj.items = obj.items.filter((item) => {
+          if (!item || shouldDropMblog(item.data)) return false;
+          if (item.category === "feed" && item.data && !isIntl) cleanMblog(item.data);
+          if (item.category === "group" && Array.isArray(item.items)) {
+            item.items = item.items.filter((sub) => {
+              const sd = (sub && sub.data) || {};
+              const sid = String(sd.itemid || "");
+              const aid = String((sub && sub.itemExt && sub.itemExt.anchorId) || "");
+              if (shouldDropMblog(sd) || sid.includes("banner") || aid === "chaohua_discovery_banner_1") return false;
+              if (sub.category === "feed" && !isIntl) cleanMblog(sd);
+              return true;
+            });
+            return item.items.length > 0;
+          }
+          return true;
+        });
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/!/huati/discovery_home_bottom_channels")) {
+      delete obj.button_configs;
+      return finish();
+    }
+
+    if (
+      url.includes("/2/statuses/container_timeline_hot") ||
+      url.includes("/2/statuses/unread_hot_timeline") ||
+      url.includes("statuses_unread_hot_timeline")
+    ) {
+      let changed = stripTimelineEnvelope(obj, false);
+      if (Array.isArray(obj.items)) {
+        const origLen = obj.items.length;
+        obj.items = obj.items.filter((item) => {
+          if (!item || item.category !== "feed") return false;
+          const src = item.data || item.status;
+          if (!src || shouldDropMblog(src)) return false;
+          const tText = src.title && src.title.text;
+          if (typeof tText === "string" && /(?:的人也关注|你可能感兴趣|热推)/.test(tText)) return false;
+          if (!isIntl) cleanMblog(src);
+          return true;
+        });
+        if (obj.items.length !== origLen || !isIntl) changed = true;
+      }
+      if (isIntl && !changed) return $done({});
+      return finish();
+    }
+
+    if (
+      url.includes("/2/statuses/container_timeline") ||
+      url.includes("/2/statuses/unread_friends_timeline") ||
+      url.includes("/2/statuses/friends/timeline") ||
+      url.includes("/2/statuses/friends_timeline") ||
+      url.includes("/2/groups/timeline") ||
+      /\/2\/\w{5}\/timeline/.test(url)
+    ) {
+      let changed = stripTimelineEnvelope(obj, !isIntl);
+      if (Array.isArray(obj.items)) {
+        const origLen = obj.items.length;
+        const out = [];
+        for (const item of obj.items) {
+          if (!item || isJunkFollowGroup(item)) continue;
+          if (item.category === "feed") {
+            const src = item.data || item.status;
+            if (!src || shouldDropMblog(src)) continue;
+            if (src.title && typeof src.title.text === "string" && /(?:为你推荐|热推)/.test(src.title.text)) continue;
+            if (!isIntl && src.user && src.user.following === false && !src.retweeted_status) continue;
+            if (!isIntl) cleanMblog(src);
+            out.push(item);
+          } else if (item.category === "feedBiz") {
+            out.push(item);
+          } else if (item.category === "group" && Array.isArray(item.items)) {
+            const subOrigLen = item.items.length;
+            item.items = item.items.filter((sub) => {
+              if (!sub || sub.category !== "feed") return false;
+              const sd = sub.data || sub.status;
+              if (!sd || shouldDropMblog(sd)) return false;
+              if (!isIntl) cleanMblog(sd);
+              return true;
+            });
+            if (item.items.length !== subOrigLen) changed = true;
+            if (item.items.length > 0) out.push(item);
+          }
+        }
+        if (out.length !== origLen || !isIntl) changed = true;
+        obj.items = out;
+      }
+      if (isIntl && !changed) return $done({});
+      return finish();
+    }
+
+    // 12. 搜索与发现页
+    if (url.includes("/2/search/finder")) {
+      del(obj, ["insert_data", "push_card"]);
+      if (obj.header) {
+        delete obj.header.insert_data;
+        if (obj.header.data) {
+          cleanDiscoverHeaderInfo(obj.header.data.loadedInfo);
+          if (Array.isArray(obj.header.data.items)) obj.header.data.items = filterDiscoverItems(obj.header.data.items);
+        }
+      }
+      if (obj.channelInfo && Array.isArray(obj.channelInfo.channels)) {
+        obj.channelInfo.channels = obj.channelInfo.channels.filter(
+          (ch) => ch && ch.key !== "star_product_channel" && ch.title !== "星品"
+        );
+        for (const ch of obj.channelInfo.channels) {
+          if (ch.params && typeof ch.params === "object") {
+            Object.assign(ch.params, {
+              hotSearchPushCard: 0,
+              squaretab_advideo_enable: 0,
+              channel_bigday: 0,
+              is_bigday_info: 0,
+              square_bigday_enable: 0,
+              square_new_bigday_enable: 0
+            });
+          }
+          if (ch.titleInfo && ch.titleInfo.style) delete ch.titleInfo.style.iconUrl;
+          if (ch.payload) {
+            cleanDiscoverHeaderInfo(ch.payload.loadedInfo);
+            if (ch.payload.moreInfo && ch.payload.moreInfo.params) ch.payload.moreInfo.params.hot_feed_push = 0;
+            if (Array.isArray(ch.payload.items)) ch.payload.items = filterDiscoverItems(ch.payload.items);
+          }
+        }
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/search/container_discover") || url.includes("/2/search/container_timeline")) {
+      cleanDiscoverHeaderInfo(obj.loadedInfo);
+      if (obj.moreInfo && obj.moreInfo.params) obj.moreInfo.params.hot_feed_push = 0;
+      if (obj.header && obj.header.data && Array.isArray(obj.header.data.items)) {
+        obj.header.data.items = filterDiscoverItems(obj.header.data.items);
+      }
+      if (Array.isArray(obj.items)) obj.items = filterDiscoverItems(obj.items);
+      return finish();
+    }
+
+    if (url.includes("/2/searchall")) {
+      if (obj.header && obj.header.data) del(obj.header.data, ["bg_img", "background_scheme", "background_url"]);
+      if (obj.loadedInfo && obj.loadedInfo.serviceMap) delete obj.loadedInfo.serviceMap.layer;
+      if (obj.footer && obj.footer.data) {
+        del(obj.footer.data, ["bg_lottie", "bg_lottie_dark", "discuss_avatars"]);
+        if (Array.isArray(obj.footer.data.menus) && args.clean_ai) {
+          obj.footer.data.menus = obj.footer.data.menus.filter(
+            (m) => m && !/\d+_ai\./.test(m.pic || "") && m.button_style !== "search_expand"
+          );
+        }
+      }
+      if (Array.isArray(obj.cards)) cleanCardlistAdOnly(obj);
+      if (Array.isArray(obj.items)) obj.items = filterDiscoverItems(obj.items);
+      return finish();
+    }
+
+    if (url.includes("/2/flowlist")) {
+      if (safeDecode(url).includes("heroProduct")) {
+        obj.items = [];
+      } else if (Array.isArray(obj.items)) {
+        obj.items = filterDiscoverItems(obj.items);
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/flowpage") || url.includes("/2/0flowpage") || url.includes("/cardlist") || url.includes("/2/page")) {
+      cleanCardlistAdOnly(obj);
+      if (Array.isArray(obj.items)) obj.items = filterDiscoverItems(obj.items);
+      return finish();
+    }
+
+    if (url.includes("/2/container/asyn") || url.includes("/2/container/get_item")) {
+      if (obj.card_type_name === "超话里的好友" || /infeed_may_interest_in|infeed_friends_recommend/.test(obj.itemid || "")) {
+        obj.card_group = [];
+      }
+      if (Array.isArray(obj.items)) {
+        obj.items = obj.items.filter((item) => {
+          if (!item || item.itemId === null || /infeed_may_interest_in/.test(item.itemId || "") || shouldDropMblog(item.data)) return false;
+          if (item.data && !isIntl) cleanMblog(item.data);
+          return true;
+        });
+      }
+      return finish();
+    }
+
+    // 13. 视频频道、视频流与详情顶栏
+    if (url.includes("/2/video/home_channels")) {
+      if (obj.loadedInfo) delete obj.loadedInfo.redPacketInfo;
+      if (obj.pageTitle && obj.pageTitle.data && obj.pageTitle.data.infos) {
+        for (const entry of Object.values(obj.pageTitle.data.infos)) {
+          if (entry && Array.isArray(entry.button_configs_right)) {
+            entry.button_configs_right = entry.button_configs_right.filter(
+              (btn) => btn && btn.mold !== 10 && !String(btn.scheme || "").includes("videoHome")
+            );
+          }
+        }
+      }
+      if (obj.channelInfo && Array.isArray(obj.channelInfo.channels)) {
+        obj.channelInfo.channels = obj.channelInfo.channels.filter(
+          (c) => c && !String(c.apiPath || "").includes("podcast") && c.title !== "短剧"
+        );
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/video/detail_frame")) {
+      if (obj.loadedInfo) del(obj.loadedInfo, ["redPacketInfo", "task_info", "reward_info", "popup"]);
+      del(obj, ["redPacketInfo", "redpacket", "red_packet", "hongbao", "task", "task_info", "reward_info", "popup", "popup_new", "popup_202512", "float_info", "incentive_info"]);
+      if (obj.pageTitle && obj.pageTitle.data && Array.isArray(obj.pageTitle.data.rightButtons)) {
+        obj.pageTitle.data.rightButtons = obj.pageTitle.data.rightButtons.filter(
+          (btn) => btn && btn.mold !== 10 && !String(btn.scheme || "").includes("videoHome")
+        );
+      }
+      return finish();
+    }
+
+    if (
+      url.includes("/2/video/flow_video_list") ||
+      url.includes("/2/video/flow_stream") ||
+      url.includes("/2/video/full_screen_stream") ||
+      url.includes("/2/video/tiny_stream_mid_detail") ||
+      url.includes("/2/video/community_tab") ||
+      url.includes("/2/video/tiny_stream_video_list") ||
+      url.includes("/2/statuses/video_mixtimeline")
+    ) {
+      if (obj.loadedInfo) del(obj.loadedInfo, ["headers", "redPacketInfo", "task_info", "reward_info", "popup"]);
+      del(obj, ["redPacketInfo", "redpacket", "red_packet", "hongbao", "task", "task_info", "reward_info", "popup", "popup_new", "popup_202512", "float_info", "incentive_info"]);
+      if (Array.isArray(obj.items)) obj.items = filterFeedArray(obj.items);
+      if (Array.isArray(obj.statuses)) obj.statuses = filterFeedArray(obj.statuses);
+      if (Array.isArray(obj.cards)) cleanCardlistAdOnly(obj);
+      return finish();
+    }
+
+    // 14. 「我」页面与个人主页（只去不可关推广，完全尊重用户在「更多功能」内的开关选择）
+    if (url.includes("/2/profile/me")) {
+      handleProfileMe(obj);
+      return finish();
+    }
+
+    if (url.includes("/2/profile/userinfo")) {
+      if (obj.header && obj.header.data && obj.header.data.userInfo) delete obj.header.data.userInfo.avatar_extend_info;
+      if (obj.profileSkin) delete obj.profileSkin.data;
+      if (obj.footer && obj.footer.data) cleanToolbarMenus(obj.footer.data.toolbar_menus_new);
+      return finish();
+    }
+
+    if (url.includes("/2/profile/container_timeline")) {
+      if (obj.loadedInfo) del(obj.loadedInfo, ["follow_guide_info", "headers"]);
+      if (Array.isArray(obj.items)) {
+        const out = [];
+        for (const item of obj.items) {
+          if (!item) continue;
+          if (item.category === "group") {
+            if ((item.itemId || "").includes("INTEREST_PEOPLE") || item.profile_type_id === "weibo_cardpics") continue;
+            if (item.items && item.items[0] && item.items[0].data && item.items[0].data.desc === "可能感兴趣的人") continue;
+            if (Array.isArray(item.items)) {
+              item.items = item.items.filter((sub) => {
+                if (!sub) return false;
+                if (sub.category === "feed") {
+                  if (shouldDropMblog(sub.data)) return false;
+                  if (!isIntl) cleanMblog(sub.data);
+                }
+                return true;
+              });
+            }
+            out.push(item);
+          } else if (item.category === "feed") {
+            if (shouldDropMblog(item.data)) continue;
+            if (!isIntl) cleanMblog(item.data);
+            out.push(item);
+          } else {
+            out.push(item);
+          }
+        }
+        obj.items = out;
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/profile/statuses/tab")) {
+      cleanCardlistAdOnly(obj);
+      return finish();
+    }
+
+    if (url.includes("/2/profile/dealatt") || url.includes("/2/friendships/")) {
+      if (Array.isArray(obj.cards)) obj.cards = [];
+      cleanToolbarMenus(obj.toolbar_menus_new);
+      return finish();
+    }
+
+    // 15. 消息私信与动态页（补齐「微博小秘书」过滤）
+    if (url.includes("/2/direct_messages/user_list")) {
+      if (args.clean_message) obj.show_clear_trash_button = 0;
+      if (Array.isArray(obj.user_list)) {
+        obj.user_list = obj.user_list.filter((entry) => {
+          const usr = entry && entry.user;
+          if (!usr) return true;
+          const name = String(usr.name || usr.screen_name || "");
+          const uid = String(usr.idstr || usr.id || "");
+          if (args.clean_message) return !DM_JUNK_NAMES.has(name) && !DM_JUNK_UIDS.has(uid);
+          return name !== "活动通知" && name !== "闪聊";
+        });
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/messageflow/notice")) {
+      if (Array.isArray(obj.messages)) {
+        obj.messages = obj.messages.filter((msg) => msg && !(msg.msg_card && msg.msg_card.ad_tag));
+      }
+      return finish();
+    }
+  } catch (_) {
+    return $done({});
+  }
+
+  return finish();
+
+  function handleProfileMe(root) {
+    delete root.vipHeaderBgImage;
+    if (!Array.isArray(root.items)) return;
+
+    const gridLimit = Number(args.profile_grid) === 4 ? 4 : 8;
+    const cleanProfile = Boolean(args.clean_profile);
+    const out = [];
+
+    for (const item of root.items) {
+      if (!item) continue;
+      const iid = String(item.itemId || "");
+      const dt = item.data || {};
+      const canEdit = String(item.canEdit || "");
+
+      if (iid === "profileme_mine") {
+        del(item.header, cleanProfile ? ["vipView", "vipCenter", "vipIcon", "social_status"] : ["vipView", "vipCenter", "vipIcon"]);
+        if (Array.isArray(item.items)) {
+          for (const d of item.items) {
+            const m0 = d && d.itemId === "mainnums_friends" && d.click && Array.isArray(d.click.modules) && d.click.modules[0];
+            if (m0 && typeof m0.scheme === "string") {
+              m0.scheme = m0.scheme.replace("231093_-_selfrecomm", "231093_-_selffollowed");
+            }
+          }
+        }
+        out.push(item);
+        continue;
+      }
+
+      if (iid === "100505_-_top8") {
+        if (Array.isArray(item.items)) {
+          if (gridLimit === 4) item.items = item.items.filter((sub) => sub && TOP4_GRID_IDS.has(sub.itemId));
+          if (cleanProfile)
+            for (const sub of item.items)
+              if (sub && sub.dot) delete sub.dot;
+        }
+        out.push(item);
+        continue;
+      }
+
+      // 广告横幅任何模式下均去除
+      if (/^100505_-_ad/.test(iid)) continue;
+
+      if (!cleanProfile) {
+        out.push(item);
+        continue;
+      }
+
+      // 仅去除「更多功能」(mecard/revision) 内无法关闭的固定推广位（如 card_type:236 每日签到/做任务排、新人任务、为你推荐等）
+      if (
+        (item.category === "card" && dt.card_type === 236) ||
+        (canEdit !== "1" && (
+          PROFILE_NON_REMOVABLE_DROP.has(iid) ||
+          /^100505_-_(?:meattent|hongbao|hongrenjie|weibonight)/.test(iid) ||
+          (iid === "100505_-_newcreator" && item.type !== "grid")
+        ))
+      ) {
+        continue;
+      }
+
+      // 「更多功能」入口：去掉下方未添加模块的推广预览 body 与橙色大按钮 footer，保留白底圆角 style 与右侧灰箭头 >
+      if (iid === "100505_-_manage" || iid === "100505_-_manage2") {
+        del(item, ["images", "body", "footer"]);
+        if (item.header && item.header.dot) {
+          item.header.dot.active = false;
+          item.header.dot.dotText = "";
+        }
+        out.push(item);
+        continue;
+      }
+
+      // 其余所有用户在「更多功能」里自行开启的模块（canEdit==="1"，如超话社区、我的钱包、超话大赏、最近访问等）100% 完整保留，仅消红点
+      if (item.header && item.header.dot) {
+        item.header.dot.active = false;
+        item.header.dot.dotText = "";
+      }
+      out.push(item);
+    }
+    root.items = out;
+  }
+
+  function readIntlSimpleSwitches() {
+    const defaults = {
+      "1": 1,
+      "32": 1,
+      "5": 1,
+      "29": 1,
+      "8": 0,
+      "2": 1,
+      "28": 0,
+      "6": 1,
+      "7": 1,
+      "33": 1,
+      "3": 1,
+      "9": 1,
+      "36": 1,
+      "35": args.intl_msg_trends ? 1 : 0,
+      "25": 0
+    };
+    try {
+      if (typeof $persistentStore !== "undefined" && $persistentStore && typeof $persistentStore.read === "function") {
+        const raw = $persistentStore.read("WeiboPure_IntlSimple_v1");
+        if (raw && raw.length > 2) {
+          const parsed = JSON.parse(raw);
+          if (parsed && typeof parsed === "object") {
+            for (const k of Object.keys(parsed)) {
+              const v = Number(parsed[k]);
+              if (v === 0 || v === 1) defaults[k] = v;
+            }
+          }
+        }
+      }
+    } catch (_) {}
+    return defaults;
+  }
+
+  function writeIntlSimpleSwitches(sw) {
+    try {
+      if (typeof $persistentStore !== "undefined" && $persistentStore && typeof $persistentStore.write === "function") {
+        $persistentStore.write(JSON.stringify(sw), "WeiboPure_IntlSimple_v1");
+      }
+    } catch (_) {}
+  }
+
+  function unlockIntlIconItems(node) {
+    if (!node || typeof node !== "object") return;
+    if (Array.isArray(node)) {
+      for (const el of node) unlockIntlIconItems(el);
+      return;
+    }
+    if ("icon_name" in node || "icon_id" in node) {
+      node.status = 0;
+      node.forbidden = 0;
+      if ("img" in node) node.img = "";
+    } else if ("status" in node && (node.status === "0" || node.status === 0)) {
+      node.status = "10";
+    }
+    if ("is_vip" in node) node.is_vip = 0;
+    if ("need_vip" in node) node.need_vip = 0;
+    if ("lock" in node) node.lock = 0;
+    if ("is_lock" in node) node.is_lock = 0;
+    if ("have" in node && node.have === false) node.have = true;
+    if ("img" in node && node.img === "ic_card_supervip") node.img = "";
+    for (const k of ["card", "cards", "items", "list", "icons", "data"]) {
+      if (node[k] && typeof node[k] === "object") unlockIntlIconItems(node[k]);
+    }
+  }
+
+  function handleWeiboIntlPortal(reqUrl, root) {
+    const d = root && root.data;
+    const sw = readIntlSimpleSwitches();
+
+    if (reqUrl.includes("a=open_app") && d && typeof d === "object" && !Array.isArray(d)) {
+      delete d.close_ad_setting;
+      const msgTrendsOn = sw["35"] ? 1 : 0;
+      const anyTrendCard = (sw["29"] || sw["8"] || sw["2"] || sw["28"] || sw["6"] || sw["7"]) ? 1 : 0;
+      Object.assign(d, {
+        detail_banner_ad: [],
+        uve_feed_ad: 0,
+        uve_hot_ad: 0,
+        uve_feed_ad_block: 1,
+        new_ad_uve_android: 0,
+        new_ad_status_timeline: 0,
+        new_ad_status_search: 0,
+        new_ad_status_hot: 0,
+        ad_cyt_regist_enable: 0,
+        cytad_show_max_count: 0,
+        httpdns_enable: 0,
+        httpdns_enable_ios: 0,
+        httpdns_weibo_enable: 0,
+        show_vipicon: 0,
+        feed_vipicon_level: 0,
+        vip_title_blog: "",
+        vip_title_ad: "",
+        vip_lead: 0,
+        intl_vip_lead: 0,
+        show_intl_vip: 0,
+        me_intlvip: 1,
+        me_not_intlvip: 0,
+        me_isvip: 1,
+        me_notvip: 0,
+        vip_chang_app_icon: 1,
+        show_pdf_button: 1,
+        vip_download_img_orignal: 1,
+        share_img_orignal: 1,
+        vip_lite_is_enabled: 1,
+        vip_lite_index_recommand: sw["1"] ? 1 : 0,
+        vip_lite_trend_recommand: anyTrendCard,
+        vip_lite_search_ent: sw["3"] ? 1 : 0,
+        vip_lite_search_city: sw["9"] ? 1 : 0,
+        new_browsing_history: 1,
+        history_tab: 1,
+        new_reload_duration_hot: 1892160000,
+        comment_liked_open: 1,
+        like_comment_need_vip_open: 0,
+        at_trends_mode: msgTrendsOn,
+        gray_trends_mode: msgTrendsOn
+      });
+      if (sw["25"] === 0) {
+        d.assistant_name = [];
+        d.assistant_url = [];
+      }
+      if (d.vip_info && typeof d.vip_info === "object") {
+        Object.assign(d.vip_info, {
+          is_intl_vip: 1,
+          is_vip: 1,
+          is_svip: 1,
+          is_at_vip: 1,
+          intl_vip_etime: 4102415999,
+          endtime: 4102415999,
+          svip_etime: 4102415999,
+          intl_vip_ctime: 1704067200,
+          intl_vip_ment: 1,
+          vipicon: {
+            icon: "",
+            scheme: "",
+            days: 3650,
+            text: "",
+            vip_code: 1,
+            level: 7,
+            svip_code: 1,
+            svip_level: 7
+          }
+        });
+      }
+      if (args.clean_ai) {
+        Object.assign(d, {
+          search_ai_tab_enable: 0,
+          search_ai_tab_scheme: "",
+          detail_top_card_to_ai_disable: 1,
+          detail_top_card_ai_menu_disable: 1
+        });
+        delete d.ai_search_tips;
+      }
+      return true;
+    }
+
+    if (reqUrl.includes("a=vip") && !reqUrl.includes("a=vip_") && d && typeof d === "object" && Array.isArray(d.cards)) {
+      delete d.footer;
+      d.cards = d.cards.filter((card) => {
+        if (!card || !Array.isArray(card.items)) return false;
+        card.items = card.items.filter((it) => {
+          if (!it) return false;
+          const sid = String(it.id || "");
+          // 直接移除冗余「屏蔽信息流广告」(14) 与云端校验无法本地解锁的「PDF备份」(15)
+          if (sid === "14" || sid === "15") return false;
+          it.status = "10";
+          it.img = "";
+          return true;
+        });
+        return card.items.length > 0;
+      });
+      return true;
+    }
+
+    if (reqUrl.includes("a=simple_setting")) {
+      const m = reqUrl.match(/[?&]content=([^&]+)/);
+      if (m && m[1]) {
+        const decoded = safeDecode(m[1]);
+        for (const pair of decoded.split(",")) {
+          const sep = pair.indexOf(":");
+          if (sep > 0) {
+            const k = pair.slice(0, sep).trim();
+            const v = Number(pair.slice(sep + 1).trim());
+            if (k && (v === 0 || v === 1)) sw[k] = v;
+          }
+        }
+        writeIntlSimpleSwitches(sw);
+      }
+      root.retcode = 0;
+      root.info = "操作成功";
+      root.data = [];
+      return true;
+    }
+
+    if (reqUrl.includes("a=simple") && d && typeof d === "object" && Array.isArray(d.cards)) {
+      d.title_text = "极简模式（已解锁，拨动即本地生效）";
+      d.btn_title = "";
+      delete d.footer;
+      for (const card of d.cards) {
+        if (!card || !Array.isArray(card.items)) continue;
+        for (const it of card.items) {
+          if (!it) continue;
+          it.status = "10";
+          it.img = "";
+          const sid = String(it.id || "");
+          if (sid === "29") it.title = "我常看的人";
+          else if (sid === "2") it.title = "榜单丨同城丨超话社区";
+          else if (sid === "33") it.title = "我的（探索页丨趋势）";
+          if (sid in sw) it.content = sw[sid];
+        }
+      }
+      return true;
+    }
+
+    if (reqUrl.includes("a=discover_all") && Array.isArray(d)) {
+      root.data = d.filter((x) => {
+        if (!x) return false;
+        if (x.type === "trends" && sw["33"] === 0) return false;
+        if (x.type === "native_topic" && sw["32"] === 0) return false;
+        if (x.type === "native_tl" && sw["5"] === 0) return false;
+        return true;
+      });
+      return true;
+    }
+
+    if (reqUrl.includes("a=trends") && d && typeof d === "object" && !Array.isArray(d)) {
+      const dropTrendKeys = new Set();
+      if (sw["29"] === 0) dropTrendKeys.add("user_footprint");
+      if (sw["8"] === 0) dropTrendKeys.add("banner");
+      if (sw["2"] === 0) dropTrendKeys.add("discover");
+      if (sw["28"] === 0) dropTrendKeys.add("profile_accessrecord");
+      if (sw["6"] === 0) dropTrendKeys.add("topics");
+      if (sw["7"] === 0) dropTrendKeys.add("native_content");
+      if (sw["33"] === 0 && sw["3"] === 0 && sw["9"] === 0 && sw["36"] === 0) {
+        dropTrendKeys.add("search_topic");
+      }
+      if (dropTrendKeys.size > 0) {
+        del(d, Array.from(dropTrendKeys));
+        if (Array.isArray(d.order)) d.order = d.order.filter((k) => !dropTrendKeys.has(k));
+      }
+      if (Array.isArray(d.discover)) {
+        d.discover = d.discover.filter((x) => x && x.schema !== "尊享会员");
+      }
+      if (d.search_topic && Array.isArray(d.search_topic.cards)) {
+        d.search_topic.cards = filterIntlHotAdOnly(d.search_topic.cards);
+      }
+      return true;
+    }
+
+    if (reqUrl.includes("a=search_topic")) {
+      if (Array.isArray(d)) root.data = filterIntlHotAdOnly(d);
+      else if (d && d.search_topic && Array.isArray(d.search_topic.cards)) {
+        d.search_topic.cards = filterIntlHotAdOnly(d.search_topic.cards);
+      }
+      return true;
+    }
+
+    if (reqUrl.includes("a=user_center") && d && Array.isArray(d.cards)) {
+      const dropTypes = args.clean_profile ?
+        new Set(["personal_vip", "personal_wallpaper", "personal_topic"]) :
+        new Set(["personal_vip"]);
+      if (sw["28"] === 0) dropTypes.add("personal_accessrecord");
+      d.cards = d.cards.filter((card) => {
+        if (!card || !Array.isArray(card.items)) return false;
+        card.items = card.items.filter((it) => {
+          if (!it || dropTypes.has(it.type || "")) return false;
+          if (it.type === "ic_profile_wallpaper") {
+            it.title = "极简模式设置";
+            it.sub_title = "";
+            it.right_type = "none";
+            it.right_text = "";
+            it.right_image = "";
+            if (it.icon_ext && it.icon_ext.merry) {
+              it.icon_ext.merry.icon = "https://h5.sinaimg.cn/upload/100/1378/2023/12/08/ic_profile_setting.png";
+            }
+          }
+          return true;
+        });
+        return card.items.length > 0;
+      });
+      return true;
+    }
+
+    if (reqUrl.includes("a=get_user_preference") && d && typeof d === "object") {
+      if (d.block) d.block.block_keyword_limit = 999;
+      if (d.block_limit) Object.assign(d.block_limit, {
+        keyword_limit: 999,
+        user_limit: 999,
+        topic_limit: 999
+      });
+      d.block_msg = "";
+      return true;
+    }
+
+    if (reqUrl.includes("a=get_coopen_ads")) {
+      root.data = {
+        ad_list: [],
+        pic_ad: [],
+        gdt_video_ad_ios: [],
+        gdt_video_ad_android: {},
+        display_ad: 0,
+        close_cyt: 1,
+        ad_ios_id: null,
+        app_ad_ios_id: null,
+        reserve_ad_ios_id: "",
+        reserve_app_ad_ios_id: "",
+        ad_duration: 604800,
+        ad_cd_interval: 604800
+      };
+      return true;
+    }
+
+    if (/[?&]a=[^&]*(?:icon|skin)/i.test(reqUrl)) {
+      root.retcode = 0;
+      unlockIntlIconItems(root);
+      return true;
+    }
+
+    if (/[?&]a=[^&]*(?:hot_search|search_cate|hot_cate)/i.test(reqUrl) && Array.isArray(d)) {
+      root.data = d.filter((tab) => {
+        if (!tab) return false;
+        const t = String(tab.title || tab.name || tab.category_name || "");
+        if (sw["33"] === 0 && t === "我的") return false;
+        if (sw["3"] === 0 && t.includes("文娱")) return false;
+        if (sw["9"] === 0 && t.includes("同城")) return false;
+        if (sw["36"] === 0 && /^(?:生活|社会|体育|ACG|科技)$/i.test(t)) return false;
+        return true;
+      });
+      return true;
+    }
+
+    return false;
+  }
+
+  function filterIntlHotAdOnly(cards) {
+    if (!Array.isArray(cards)) return [];
+    return cards.filter((c) => {
+      if (!c || c.type === "ad" || c.is_ad || c.promotion) return false;
+      const pic = String(c.pic || c.icon || "");
+      return !pic.includes("_ad.") && !pic.includes("_ad_");
+    });
+  }
+
+  function parseLockedHotChannels(raw) {
+    if (raw === undefined || raw === null) return [];
+    const s = String(raw).trim();
+    if (!s || s === "0" || /^(?:off|false|不锁定|关闭)$/i.test(s)) return [];
+    const seen = new Set();
+    const out = [];
+    for (const part of s.split(/[\/,，、·|\s]+/)) {
+      const t = part.trim();
+      if (t && !seen.has(t)) {
+        seen.add(t);
+        out.push(t);
+      }
+    }
+    return out;
+  }
+
+  function isForcedEventChannel(ch) {
+    if (!ch || typeof ch !== "object") return true;
+    if (ch.open_scheme === true || (typeof ch.scheme === "string" && ch.scheme.length > 0)) return true;
+    if (ch.pageDataType && ch.pageDataType !== "feedStream") return true;
+    const title = String(ch.title || "").trim();
+    if (!title) return true;
+    return /(?:大赏|之夜|盛典|红人节|精选|双11|双12|618|跨年|春晚|新春|红包|福利|活动|买买|种草)/.test(title);
+  }
+
+  function buildFallbackHotChannel(title, isLite, isV2) {
+    if (title === "热门") {
+      const id = isLite ? "102803" : "232968";
+      const base = {
+        gid: id,
+        fid: id,
+        containerid: id,
+        title: "热门",
+        navigation_title: "推荐",
+        type: "8888",
+        open_scheme: false,
+        frequency: 1,
+        count: 0,
+        sysgroup: 2,
+        can_edit: 0,
+        ad_scene: 3,
+        settings: {
+          remind: 0
+        }
+      };
+      if (isV2) {
+        base.pageDataType = "feedStream";
+        base.params = {
+          rec_channel_position: 1
+        };
+      }
+      return base;
+    }
+    if (title === "实时" && !isLite) {
+      const base = {
+        gid: "102803600343",
+        fid: "102803_ctg1_600343_-_ctg1_600343",
+        containerid: "102803_ctg1_600343_-_ctg1_600343",
+        title: "实时",
+        navigation_title: "推荐",
+        type: "8888",
+        open_scheme: false,
+        frequency: 1,
+        count: 0,
+        sysgroup: 2,
+        can_edit: 1,
+        ad_scene: 5,
+        settings: {
+          remind: 0
+        }
+      };
+      if (isV2) {
+        base.pageDataType = "feedStream";
+        base.params = {
+          rec_channel_position: 2
+        };
+      }
+      return base;
+    }
+    if (title === "同城") {
+      const base = {
+        gid: "1028032222",
+        fid: "102803_2222",
+        containerid: "102803_2222",
+        title: "同城",
+        navigation_title: "推荐",
+        type: "8890",
+        open_scheme: false,
+        frequency: 1,
+        count: 0,
+        sysgroup: 2,
+        can_edit: 1,
+        ad_scene: 5,
+        settings: {
+          remind: 0
+        }
+      };
+      if (isV2) {
+        base.pageDataType = "feedStream";
+        base.params = {
+          rec_channel_position: 3
+        };
+      }
+      return base;
+    }
+    return null;
+  }
+
+  function lockHotChannelArray(myList, optList, lockedTitles, isLite, isV2) {
+    if (!Array.isArray(myList)) return [];
+    if (!Array.isArray(lockedTitles) || lockedTitles.length === 0) {
+      return myList.filter((ch) => !isForcedEventChannel(ch));
+    }
+    const byTitle = new Map();
+    let sampleUid = "";
+    for (const src of [myList, Array.isArray(optList) ? optList : []]) {
+      for (const ch of src) {
+        if (!ch || typeof ch !== "object") continue;
+        if (!sampleUid && ch.uid) sampleUid = String(ch.uid);
+        if (ch.open_scheme === true || (typeof ch.scheme === "string" && ch.scheme.length > 0)) continue;
+        if (ch.pageDataType && ch.pageDataType !== "feedStream") continue;
+        const t = String(ch.title || "").trim();
+        if (t && !byTitle.has(t)) byTitle.set(t, ch);
+      }
+    }
+    const out = [];
+    for (const wantTitle of lockedTitles) {
+      let picked = byTitle.get(wantTitle);
+      if (!picked) {
+        // 微博轻享版的「实时」为客户端原生内置在「热门」右侧，服务端频道表本就不含该项，切勿重复塞入
+        picked = buildFallbackHotChannel(wantTitle, isLite, isV2);
+        if (picked && sampleUid) picked.uid = sampleUid;
+      }
+      if (picked) {
+        const clone = Object.assign({}, picked);
+        del(clone, ["icon", "icon_url", "dot", "bubble", "scheme"]);
+        clone.open_scheme = false;
+        if (isV2) {
+          clone.pageDataType = clone.pageDataType || "feedStream";
+          clone.params = Object.assign({}, clone.params || {}, {
+            rec_channel_position: out.length + 1
+          });
+        }
+        out.push(clone);
+      }
+    }
+    return out.length > 0 ? out : myList.filter((ch) => !isForcedEventChannel(ch));
+  }
+
+  function patchTabbarDefaultFollow(target) {
+    if (args.default_follow && target && target.tabbar) patchTabbarObject(target.tabbar);
+  }
+
+  function patchTabbarObject(tb) {
+    if (!tb || !Array.isArray(tb.uids)) return;
+    for (const u of tb.uids) {
+      if (u && u.feed) {
+        u.feed.homeDefaultPageId = "homeFeed";
+        u.feed.feedlistChangeGroup = [];
+      }
+      if (u && u.ug) {
+        u.ug.tab_selected_index = "";
+        u.ug.tab_selected_index_times = 0;
+      }
+    }
+  }
+
+  function cleanToolbarMenus(tb) {
+    if (!tb || typeof tb !== "object") return;
+    delete tb.lottie_guide;
+    if (tb.servicePopup) delete tb.servicePopup.subData;
+    if (Array.isArray(tb.items)) {
+      tb.items = tb.items.filter((i) => i && i.identifier !== "recommend" && i.identifier !== "urge" && !/^reward_/.test(i.identifier || ""));
+    }
+  }
+
+  function canFilterVote() {
+    return Boolean(args.block_vote) && !url.includes("v_f=2") && !url.includes("history");
+  }
+
+  // 精准识别「微博投票」帖子（匹配 page_info.hudongvote / 231716 投票容器 / vote.weibo.com 链接卡 / 转发投票帖；绝不误匹配普通热帖顶层自动挂载的评论罗伯特 ai_vote 与 232706 网页活动卡）
+  function isVotePost(mblog, depth) {
+    if (!mblog || typeof mblog !== "object" || (depth || 0) > 2) return false;
+    const pi = mblog.page_info;
+    if (pi && typeof pi === "object") {
+      const otype = String(pi.object_type || "").toLowerCase();
+      const ptype = String(pi.type || "").toLowerCase();
+      const pid = String(pi.page_id || "");
+      const oid = String(pi.object_id || "");
+      const purl = String(pi.page_url || pi.ori_url || pi.scheme || "");
+      const ppic = String(pi.page_pic || "");
+      if (
+        otype === "hudongvote" ||
+        otype === "vote" ||
+        ptype === "vote" ||
+        /^231716/.test(pid) ||
+        /(?:^|:)231716/.test(oid) ||
+        /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(purl) ||
+        /\/vote\.png(?:\?|$)/i.test(ppic)
+      ) {
+        return true;
+      }
+    }
+    if (Array.isArray(mblog.url_struct)) {
+      for (const u of mblog.url_struct) {
+        if (!u || typeof u !== "object") continue;
+        const uPid = String(u.page_id || "");
+        const uOtype = String(u.object_type || "").toLowerCase();
+        const uUrl = String(u.ori_url || u.long_url || u.short_url || "");
+        const uTitle = String(u.url_title || "").trim();
+        if (
+          uOtype === "hudongvote" ||
+          uOtype === "vote" ||
+          /^231716/.test(uPid) ||
+          /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(uUrl) ||
+          /微博投票$/.test(uTitle)
+        ) {
+          return true;
+        }
+      }
+    }
+    if (mblog.vote_info && typeof mblog.vote_info === "object" && Object.keys(mblog.vote_info).length > 0) {
+      return true;
+    }
+    if (Array.isArray(mblog.struct)) {
+      for (const st of mblog.struct) {
+        if (st && (st.type === "vote" || /^231716/.test(String(st.page_id || "")))) return true;
+      }
+    }
+    if (mblog.retweeted_status && isVotePost(mblog.retweeted_status, (depth || 0) + 1)) {
+      return true;
+    }
+    return false;
+  }
+
+  function shouldDropMblog(mblog) {
+    if (!mblog || typeof mblog !== "object") return false;
+    if (isAd(mblog)) return true;
+    if (canFilterVote() && isVotePost(mblog, 0)) return true;
+    return false;
+  }
+
+  function stripTimelineEnvelope(target, dropGroupStatus) {
+    let changed = delDirty(target, ["ad", "advertises", "trends", "headers", "ad_version_2_weibo"]);
+    if (target.loadedInfo && "headers" in target.loadedInfo) {
+      delete target.loadedInfo.headers;
+      changed = true;
+    }
+    if (Array.isArray(target.statuses)) {
+      const origLen = target.statuses.length;
+      target.statuses = target.statuses.filter((s) => {
+        if (!s || shouldDropMblog(s) || (dropGroupStatus && s.category === "group")) return false;
+        if (!isIntl) cleanMblog(s);
+        return true;
+      });
+      if (target.statuses.length !== origLen || !isIntl) changed = true;
+    }
+    return changed;
+  }
+
+  function filterFeedArray(items) {
+    return items.filter((item) => {
+      if (!item) return false;
+      const dt = item.data || item;
+      if (shouldDropMblog(dt)) return false;
+      if (!isIntl) cleanMblog(dt);
+      return true;
+    });
+  }
+
+  function isAd(data) {
+    if (!data || typeof data !== "object") return false;
+    if (data.is_ad === 1 || data.ad_marked === true || data.is_ad_card === 1) return true;
+    if (data.ad_state === 1 && !String(data.mark || "").includes("WeiboADNatural") && !(data.user && data.user.following === true)) {
+      return true;
+    }
+    if (typeof data.mblogtypename === "string" && /(?:广告|廣告|热推|熱推|推广)/.test(data.mblogtypename)) return true;
+    if (data.promotion && ((typeof data.promotion.type === "string" && data.promotion.type.includes("ad")) || data.promotion.adtype)) return true;
+    if (data.page_info && data.page_info.actionlog && data.page_info.actionlog.source === "ad") return true;
+    if (data.content_auth_info && typeof data.content_auth_info.content_auth_title === "string" && /(?:广告|廣告)/.test(data.content_auth_info.content_auth_title)) {
+      return true;
+    }
+    return Boolean(data.ads_material_info && data.ads_material_info.is_ads === true);
+  }
+
+  function isJunkFollowGroup(item) {
+    if (!item || item.category !== "group") return false;
+    if (item.trend_name === "super_topic_recommend_card" || item.trend_name === "recommend_video_card") return true;
+    const first = Array.isArray(item.items) && item.items[0] && item.items[0].data;
+    return Boolean(first && first.desc === "可能感兴趣的人");
+  }
+
+  function shouldKeepComment(d) {
+    return Boolean(d && typeof d === "object" && !isAd(d) && !isCommentBotOrOfficialJunk(d.user));
+  }
+
+  function isCommentBotOrOfficialJunk(user) {
+    if (!user || typeof user !== "object") return false;
+    const nm = String(user.name || user.screen_name || "");
+    if (/^(?:超话社区|微博视频|微博开新年|微博热搜)$/.test(nm)) return true;
+    return Boolean(args.clean_ai && (/(?:微博智搜|罗伯特)/.test(nm) || (user.extend && user.extend.ai_type === 1)));
+  }
+
+  function removeAvatarAndDecor(data) {
+    if (!data || typeof data !== "object") return;
+    del(data, [
+      "block_card_bg", "cardid", "icons", "icons_material", "like_video_animation",
+      "pic_bg_new", "pic_bg_type", "pic_bg_scheme", "pic_bg_biz", "action_button_icon_dic"
+    ]);
+    const u = data.user;
+    if (u && typeof u === "object") {
+      del(u, ["avatargj_id", "avatar_extend_info", "cardid", "icons"]);
+      if (u.unfollowing_recom_switch === 1) u.unfollowing_recom_switch = 0;
+      if (args.clean_comment) {
+        Object.assign(u, {
+          mbtype: 0,
+          mbrank: 0,
+          svip: 0,
+          vvip: 0,
+          hardfan_ability: 0,
+          vclub_member: 0
+        });
+        del(u, ["badge", "mb_like_privilege", "svip_verified_detail"]);
+      }
+    }
+  }
+
+  function cleanMblog(mblog) {
+    if (!mblog || typeof mblog !== "object") return;
+    removeAvatarAndDecor(mblog);
+    if (mblog.retweeted_status) cleanMblog(mblog.retweeted_status);
+    if (mblog.readtimetype === "adMblog") mblog.readtimetype = "mblog";
+    del(mblog, [
+      "ad_state", "common_struct", "title_source", "screen_name_suffix_new",
+      "semantic_brand_params", "reward_exhibition_type", "reward_scheme", "reward_info"
+    ]);
+    if (mblog.alchemy_params) mblog.alchemy_params.ug_red_envelope = false;
+    if (mblog.extend_info) {
+      del(mblog.extend_info, args.clean_ai ?
+        ["shopwindow_cards", "ad_semantic_brand", "video_summary", "ai_vote_info"] :
+        ["shopwindow_cards", "ad_semantic_brand"]);
+    }
+    if (args.clean_ai || args.block_vote) delete mblog.ai_vote;
+    if (args.clean_ai) del(mblog, ["bottom_bar_dyna", "voice", "ask_zhisou"]);
+    if (mblog.page_info) delete mblog.page_info.video_limit;
+    if (mblog.video_info) {
+      del(mblog.video_info, args.clean_ai ?
+        ["forward_redpacket_info", "shopping", "float_info", "video_reward", "hot_search_words"] :
+        ["forward_redpacket_info", "shopping", "float_info", "video_reward"]);
+    }
+  }
+
+  function cleanDetailExtend(ext) {
+    if (!ext || typeof ext !== "object") return;
+    del(ext, [
+      "bubble_guide_data", "button_extra_info", "display_info", "extend_info", "floating_button",
+      "follow_data", "head_cards", "highlight", "interaction_extra_info", "page_alerts",
+      "reward_info", "reward_scheme", "reward_exhibition_type", "top_cards", "trend",
+      "loyal_fans_guide_info", "hot_page_head_card", "comment_guide_placeholder",
+      "semantic_brand_params", "ad_tag_nature"
+    ]);
+    if (args.clean_ai) del(ext, ["voice", "ai_search_config", "bottom_bar_dyna", "ask_zhisou"]);
+    if (Array.isArray(ext.dynamic_share_items)) {
+      ext.dynamic_share_items = ext.dynamic_share_items.filter((x) => x && x.text !== "超话");
+    }
+    Object.assign(ext, {
+      has_common_struct: false,
+      enable_comment_guide: false,
+      forbid_bullet_screens: 1
+    });
+    if (ext.alchemy_params) ext.alchemy_params.ug_red_envelope = false;
+    if (Array.isArray(ext.custom_action_list)) {
+      const actions = [];
+      for (const item of ext.custom_action_list) {
+        if (!item || MENU_DENY.has(item.type)) continue;
+        if (item.type === "mblog_menus_copy_url") actions.unshift(item);
+        else actions.push(item);
+      }
+      ext.custom_action_list = actions;
+    }
+  }
+
+  function cleanCommentItem(c) {
+    if (!c || typeof c !== "object") return;
+    del(c, args.clean_comment ?
+      ["comment_bubble", "comment_bullet_screens_message", "vip_button", "comment_badge", "hot_icon", "title_tag", "comment_tag", "suffix_icons", "mark_type"] :
+      ["comment_bubble", "comment_bullet_screens_message", "vip_button", "comment_badge"]);
+    removeAvatarAndDecor(c);
+    if (c.reply_comment) cleanCommentItem(c.reply_comment);
+    if (Array.isArray(c.comments)) {
+      c.comments = c.comments.filter((sub) => sub && !isCommentBotOrOfficialJunk(sub.user));
+      for (const sub of c.comments) cleanCommentItem(sub);
+    }
+  }
+
+  function cleanDiscoverHeaderInfo(loadedInfo) {
+    if (!loadedInfo || typeof loadedInfo !== "object") return;
+    Object.assign(loadedInfo, {
+      searchBarContent: [],
+      bigDayMax: 0,
+      is_bigDay: 0
+    });
+    del(loadedInfo, ["searchBarStyleInfo", "headerBack"]);
+  }
+
+  function cleanHotSearchGroups(groups) {
+    if (!Array.isArray(groups)) return;
+    for (let i = groups.length - 1; i >= 0; i--) {
+      const g = groups[i];
+      if (!g) {
+        groups.splice(i, 1);
+        continue;
+      }
+      const iid = String(g.itemid || "");
+      if (g.promotion || iid.includes("is_ad_pos") || iid.includes("ads_word") || iid.includes("t:51") || iid.includes("c_type:51")) {
+        groups.splice(i, 1);
+      }
+    }
+  }
+
+  function filterDiscoverItems(items) {
+    if (!Array.isArray(items)) return [];
+    const out = [];
+    for (const item of items) {
+      if (!item || item.type === "picCard" || shouldDropMblog(item.data)) continue;
+      if (item.data && item.data.mblog && shouldDropMblog(item.data.mblog)) continue;
+      if (canFilterVote() && item.data && (/^231716/.test(String(item.data.itemid || item.itemId || "")) || /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(String(item.data.scheme || "")))) continue;
+      const cat = item.category;
+      const dt = item.data || {};
+      const ctype = dt.card_type;
+      const iid = String(dt.itemid || item.itemId || "");
+      const cate = String(dt.cate_id || item.cate_id || "");
+      const titleStr = String(dt.title || dt.desc || dt.title_sub || "");
+
+      if (
+        ctype === 217 ||
+        iid === "hot-search-push-notice" ||
+        iid.includes("missed_hot") ||
+        iid.includes("hot_search_push") ||
+        /错过了.*热[搜词]|你可能错过/.test(titleStr)
+      ) {
+        continue;
+      }
+      if (cate === "4009" || cate === "582") continue;
+      if (args.clean_ai && (cate === "647" || iid.includes("ai_summary") || ctype === 236)) continue;
+
+      if (cat === "feed") {
+        if (!isIntl) cleanMblog(dt);
+        out.push(item);
+      } else if (cat === "cell") {
+        out.push(item);
+      } else if (cat === "card" || !cat) {
+        if (DISCOVER_DROP_CARDS.has(ctype)) continue;
+        if (ctype === 42 && (dt.is_ads || dt.title_extra_text === "广告")) continue;
+        if ((ctype === 86 && iid === "ads_slide") || (ctype === 101 && cate === "1114")) continue;
+        if (iid === "finder_window" || iid === "ads_slide" || dt.is_ads === true || dt.title_extra_text === "广告") continue;
+        if (dt.promotion || iid.includes("c_type:51") || iid.includes("is_ad_pos")) continue;
+        if (ctype === 17) {
+          cleanHotSearchGroups(dt.group);
+          if (args.single_col_hot) dt.col = 1;
+        } else if (ctype === 235 && Array.isArray(dt.channel_list)) {
+          for (const ch of dt.channel_list)
+            if (ch) cleanHotSearchGroups(ch.group);
+        }
+        out.push(item);
+      } else if (cat === "group" && Array.isArray(item.items)) {
+        item.items = filterDiscoverItems(item.items);
+        if (item.items.length > 0) out.push(item);
+      } else {
+        if (Array.isArray(item.items)) item.items = filterDiscoverItems(item.items);
+        out.push(item);
+      }
+    }
+    return out;
+  }
+
+  function cleanCardlistAdOnly(target) {
+    if (!Array.isArray(target.cards)) return;
+    target.cards = target.cards.filter((card) => {
+      if (!card) return false;
+      const iid = String(card.itemid || "");
+      if (
+        card.card_type === 217 || iid === "hot-search-push-notice" ||
+        iid.includes("infeed_weibo_mall") || iid.includes("ads_word") ||
+        card.promotion || (card.card_type === 42 && card.title_extra_text === "广告")
+      ) {
+        return false;
+      }
+      if (canFilterVote() && (/^231716/.test(iid) || /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(String(card.scheme || "")))) {
+        return false;
+      }
+      if (card.mblog) {
+        if (shouldDropMblog(card.mblog)) return false;
+        if (!isIntl) cleanMblog(card.mblog);
+      }
+      if (Array.isArray(card.card_group)) {
+        card.card_group = card.card_group.filter((g) => {
+          if (!g || g.card_type === 217) return false;
+          const giid = String(g.itemid || "");
+          const ext = (g.actionlog && typeof g.actionlog.ext === "string" && g.actionlog.ext) || "";
+          if (g.card_type === 42 && g.title_extra_text === "广告") return false;
+          if (g.promotion || giid.includes("ads_word") || giid.includes("t:51") || ext.includes("ads_word") || ext.includes("res_from:ads")) {
+            return false;
+          }
+          if (canFilterVote() && (/^231716/.test(giid) || /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(String(g.scheme || "")))) {
+            return false;
+          }
+          if (g.mblog) {
+            if (shouldDropMblog(g.mblog)) return false;
+            if (!isIntl) cleanMblog(g.mblog);
+          }
+          return true;
+        });
+        return card.card_group.length > 0;
+      }
+      return true;
+    });
+  }
+
+  function safeDecode(str) {
+    let cur = str;
+    for (let i = 0; i < 2; i++) {
+      try {
+        const next = decodeURIComponent(cur);
+        if (next === cur) break;
+        cur = next;
+      } catch (_) {
+        break;
+      }
+    }
+    return cur;
+  }
+})();
```
</details>
- Scripts/mirrors/Hey-sayiwanna/WeiboPure.v20.js · 新增成功 · +2025 / -0

<details>
<summary>展开差异（+2025 / -0）</summary>

```diff
@@ -0,0 +1,2025 @@
+// WeiboPure.v20.js — 微博 & 微博轻享版全合一极速去广告、双端屏蔽投票水帖、60年免溢出防刷新与精简脚本 (Hey-sayiwanna)
+// v20：同一份脚本兼容 Quantumult X（WeiboPure.qx.conf）：本地存储走 $prefs，几个需要特定内容的 Map Local 改由请求阶段脚本本地应答；无模块参数时用默认值（可在 QX 存储 WeiboPure_args 自定义）。Surge 下行为不变
+(() => {
+  const url = (typeof $request !== "undefined" && $request && $request.url) || "";
+  const IS_QX = typeof $task !== "undefined" || (typeof $prefs !== "undefined" && typeof $persistentStore === "undefined");
+  const echoLocal = (b) => IS_QX ?
+    $done({
+      status: "HTTP/1.1 200 OK",
+      headers: {
+        "Content-Type": "application/json"
+      },
+      body: b
+    }) :
+    $done({
+      response: {
+        status: 200,
+        headers: {
+          "Content-Type": "application/json"
+        },
+        body: b
+      }
+    });
+
+  // 0-QX. 请求阶段：Quantumult X 没有 Map Local，几个需要特定内容的本地应答改由脚本给出（内容与 Surge 版 Map Local 完全一致；Surge 下脚本均为 http-response，不会进入本分支）
+  if (typeof $response === "undefined") {
+    const LOCAL = [
+      [/^https?:\/\/ai\.s\.weibo\.com\/api\/chat\/pm\/preload\.json/, "{\"code\":0,\"data\":{}}"],
+      [/^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/direct_messages\/ai_may_be_ask_(?:show|generate)(?:\?|$)/, "{\"code\":0,\"data\":{}}"],
+      [/^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/statuses\/container_timeline_topic\?(?:.*&)?(?:fid|flowId|fromlog)=232590_-_left_discovery/, "{\"items\":[],\"moreInfo\":{\"noMore\":true}}"],
+      [/^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/)?live\/media_homelist(?:\?|$)/, "{\"code\":100000,\"data\":[],\"msg\":\"succ\"}"],
+      [/^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/task\/[\w\/]*|checkin\/(?:add|show|list|stream|popup|task|reward|info)|ug\/(?:checkin|task|gold|coin|incentive|welfare)\/[\w\/]*)(?:\?|$)/, "{\"status\":40000,\"show\":0,\"show_time\":0,\"msg\":\"\",\"data\":{}}"],
+      [/^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_coopen_ads(?:&|$)/, "{\"retcode\":0,\"info\":\"\",\"data\":{\"ad_list\":[],\"pic_ad\":[],\"gdt_video_ad_ios\":[],\"gdt_video_ad_android\":{},\"display_ad\":0,\"close_cyt\":1,\"ad_ios_id\":null,\"app_ad_ios_id\":null,\"reserve_ad_ios_id\":\"\",\"reserve_app_ad_ios_id\":\"\",\"ad_duration\":604800,\"ad_cd_interval\":604800}}"],
+      [/^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_searching_info(?:&|$)/, "{\"retcode\":0,\"info\":\"\",\"data\":{\"expiration_time\":\"86400\",\"cards\":[{\"tip\":\"\u641c\u7d22\u5fae\u535a\",\"word\":\"\"}]}}"],
+      [/^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?:hot_search_users|treehole)(?:&|$)/, "{\"retcode\":0,\"info\":\"\",\"data\":[],\"ext\":{}}"],
+      [/^https?:\/\/bootrealtime\.uve\.weibo\.com\/v\d+\/ad\/realtime/, "{\"code\":4016}"],
+    ];
+    for (const [re, b] of LOCAL)
+      if (re.test(url)) return echoLocal(b);
+    return $done({});
+  }
+  if (!$response || typeof $response.body !== "string" || $response.body.length < 2) {
+    return $done({});
+  }
+  const rawBody = $response.body;
+
+  // 0. 前置短路：首页左上角「超话」侧拉抽屉流直接返回空列表（与 Map Local 双保险，不影响正常进入具体超话）
+  if (url.includes("/2/statuses/container_timeline_topic") && url.includes("left_discovery")) {
+    return $done({
+      body: '{"items":[],"moreInfo":{"noMore":true}}'
+    });
+  }
+
+  const store = typeof $persistentStore !== "undefined" ? $persistentStore :
+    typeof $prefs !== "undefined" ? {
+      read: (k) => $prefs.valueForKey(k),
+      write: (v, k) => (v === "" || v == null ? $prefs.removeValueForKey(k) : $prefs.setValueForKey(String(v), k))
+    } : null;
+
+  // 1. 参数解析（前置轻量解析，兼容中英文键名与旧版参数）
+  const args = {
+    default_follow: 1,
+    hide_home_hot: 0,
+    lock_hot_channels: "0",
+    block_vote: 1,
+    single_col_hot: 0,
+    clean_comment: 1,
+    profile_grid: 8,
+    clean_profile: 1,
+    clean_message: 1,
+    clean_ai: 1,
+    intl_msg_trends: 1
+  };
+  const ARG_MAP = {
+    "默认进关注": "default_follow",
+    default_follow: "default_follow",
+    "隐藏顶栏推荐": "hide_home_hot",
+    hide_home_hot: "hide_home_hot",
+    "锁定推荐频道": "lock_hot_channels",
+    lock_hot_channels: "lock_hot_channels",
+    "屏蔽投票微博": "block_vote",
+    block_vote: "block_vote",
+    "热搜改单列": "single_col_hot",
+    single_col_hot: "single_col_hot",
+    "精简评论区": "clean_comment",
+    clean_comment: "clean_comment",
+    "我的页宫格": "profile_grid",
+    profile_grid: "profile_grid",
+    "精简我的页": "clean_profile",
+    "我的页模块": "clean_profile",
+    clean_profile: "clean_profile",
+    profile_cards: "clean_profile",
+    "精简消息页": "clean_message",
+    "精简私信夹": "clean_message",
+    clean_message: "clean_message",
+    "去除AI智搜": "clean_ai",
+    clean_ai: "clean_ai",
+    "轻享消息动态": "intl_msg_trends",
+    intl_msg_trends: "intl_msg_trends"
+  };
+  let argStr = typeof $argument === "string" ? $argument : "";
+  if (!argStr && typeof $prefs !== "undefined") {
+    try {
+      argStr = $prefs.valueForKey("WeiboPure_args") || "";
+    } catch (_) {}
+  }
+  if (argStr.length > 0) {
+    for (const pair of argStr.split("&")) {
+      const eq = pair.indexOf("=");
+      if (eq <= 0) continue;
+      let k = pair.slice(0, eq).trim();
+      let v = pair.slice(eq + 1).trim();
+      try {
+        k = decodeURIComponent(k);
+      } catch (_) {}
+      try {
+        v = decodeURIComponent(v);
+      } catch (_) {}
+      const mapped = ARG_MAP[k];
+      if (mapped && v !== "" && !v.startsWith("{{{")) {
+        const n = Number(v);
+        if (mapped === "lock_hot_channels") {
+          args.lock_hot_channels = v;
+        } else if (mapped === "clean_profile") {
+          args.clean_profile = (v === "0" || n === 0) ? 0 : 1;
+        } else {
+          args[mapped] = Number.isNaN(n) ? v : n;
+        }
+      }
+    }
+  }
+
+  // 2. 灰度开关零 JSON.parse 热补丁（阻断首页左上角超话、card217 错过了热搜、视频半屏评论左下角 AI 智搜 p_mm_half_ai_search_ios 与动态底栏）
+  if (url.includes("/2/client/abserver_list") || url.includes("/2/client/get_grayfeature")) {
+    const baseRe = /("(?:p_checkin_\w+|p_video_(?:checkin|box|reward|redpacket|task)_\w+|p_ug_box_\w+|p_sg_(?:new_home_\w+|newhome_\w+|page_new_home_\w+|home_\w+|top_super_group_\w+|v_supergroup_\w+|left_discover\w*|topleft_guide_\w+|side_pub_module_\w+|ugc_dot_view_\w+|ugc_animate_dot_\w+|entrance_lottie_\w+|pop_guide_\w+|checkin_\w+|one_checkin_\w+|lucky_bag_\w+|fans_packet_\w+|fans_envelope_\w+|comment_luck_bag_\w+)|p_supergroup_newbar_\w+|p_ug_navlottery_\w+|p_ad_\w+|wb_ad_\w+|p_search_card217_\w*|p_card_217_\w*|p_search_hot_widget_alert_\w*|p_hot_search_title_audio_bubble|p_video_hot_search_card_\w+|p_video_comment_hot_search_\w+|p_wbl_half_comment_float_\w+|p_wbl_sg_comment_redpacket_\w+|p_feed_(?:content_supertopic_enable|super_topic_forward_title_enable|vip_like_anim_enable)|p_msg_(?:noticeflow_supertopic_enable|super_topic_tags_enable)|p_hot_channel_bubble_enable_d94|p_hot_channel_\w+|p_feed_hot_channel_\w+|p_discover_tab_lottie_a_enable|p_task_(?:rp|time_box)_\w+|p_ug_(?:rp|signin)_\w+|p_search_gold_broadcast\w*|p_sg_(?:page_like_guide_\w+|pagestreamlikeguide_\w+)|p_feed_(?:push_taskrewards_like_enable|attitude_bar_show_reward_enable|content_show_reward_guide_enable)|[^"]*(?:[rR]ed[pP]ack(?:et)?|red_packet)(?![^"]*(?:disable|fix))[^"]*)"\s*:\s*)(true|"true"|"True")/g;
+    let patched = rawBody
+      .replace(baseRe, (_, pfx, val) => pfx + (val.charAt(0) === '"' ? '"false"' : "false"))
+      .replace(/("p_sg_pagev2_c82_enable"\s*:\s*)"1"/g, '$1"0"');
+    if (args.block_vote && !args.clean_ai) {
+      patched = patched.replace(/("p_feed_ruibin_enable_ai_vote"\s*:\s*)(true|"true"|"True")/g, (_, pfx, val) => pfx + (val.charAt(0) === '"' ? '"false"' : "false"));
+    }
+    if (args.clean_ai) {
+      const aiRe = /("(?:p_mm_half_ai_search_\w*|p_mm_chat_(?:log_)?ai_\w*|p_detail_dyna_\w*|p_ai_(?:anchor|bottom|comment|composer|image|preload|prload|search|share)\w*|p_aigc_\w*|p_sg_page_ai_\w*|p_feed_(?:detail_floating_ai_\w+|ai_\w+|detail_ai_\w+|detail_dyna_bottom_bar_\w+|footer_smart_search\w*|half_cmt_cp_ai_\w+|ruibin_enable_ai_vote)|p_enable_(?:ai_search_\w+|detail_dyna_btn_bar\w*|detail_page_dyna_btn_bar\w*)|p_msg_ai_\w*|p_search_(?:ai_\w+|footer_flota_\w+|result_ai_\w+)|p_searchall_half_zhisou|p_searchvc_add_ai_\w*|p_userinfo_ai\w*|p_video_ai_\w*|p_wbl_ai_\w*|wb_hot_ai_\w*)"\s*:\s*)(true|"true"|"True")/g;
+      patched = patched.replace(aiRe, (_, pfx, val) => pfx + (val.charAt(0) === '"' ? '"false"' : "false"));
+    }
+    if (url.includes("/2/client/get_grayfeature")) {
+      patched = patched.replace(/("ab_version"\s*:\s*)(\d+)/, (_, pfx, num) => pfx + String(Number(num) + 7));
+    }
+    return $done(patched === rawBody ? {} : {
+      body: patched
+    });
+  }
+
+  // 3. SDK 开屏广告（兼容尾部附带非标准 "OK" 字符串）
+  if (url.includes("/interface/sdk/sdkad.php")) {
+    try {
+      const s = rawBody.indexOf("{");
+      const e = rawBody.lastIndexOf("}");
+      if (s < 0 || e <= s) return $done({});
+      const o = JSON.parse(rawBody.slice(s, e + 1));
+      if (!o || typeof o !== "object" || Array.isArray(o)) return $done({});
+      Object.assign(o, {
+        needlocation: false,
+        show_push_splash_ad: false,
+        background_delay_display_time: 31536000,
+        lastAdShow_delay_display_time: 31536000,
+        realtime_ad_video_stall_time: 0,
+        realtime_ad_timeout_duration: 0
+      });
+      if (Array.isArray(o.ads)) o.ads = [];
+      if (o.cached_ad && Array.isArray(o.cached_ad.ads)) o.cached_ad.ads = [];
+      return $done({
+        body: JSON.stringify(o) + (/OK\s*$/.test(rawBody) ? "OK" : "")
+      });
+    } catch (_) {
+      return $done({});
+    }
+  }
+
+  // 识别是否为「微博轻享版（原国际版）」请求（兼顾 URL 参数与 POST 请求头 User-Agent: WeiboOverseas / com.weibo.international）
+  let reqUA = "";
+  const reqHeaders = $request && $request.headers;
+  if (reqHeaders && typeof reqHeaders === "object") {
+    reqUA = reqHeaders["User-Agent"] || reqHeaders["user-agent"] || "";
+    if (!reqUA) {
+      for (const hk of Object.keys(reqHeaders)) {
+        if (hk.toLowerCase() === "user-agent") {
+          reqUA = reqHeaders[hk] || "";
+          break;
+        }
+      }
+    }
+  }
+  const isIntl =
+    url.includes("c=weicoabroad") ||
+    url.includes("Weibo_intl") ||
+    url.includes("weibointl.") ||
+    /WeiboOverseas|Weibo_intl|Weibo(?:%20|\s)intl|com\.weibo\.international/i.test(String(reqUA));
+  if (
+    isIntl && (
+      (url.includes("/2/statuses/container_detail") && !url.includes("container_detail_")) ||
+      url.includes("/2/statuses/extend") ||
+      url.includes("/2/statuses/show") ||
+      url.includes("/2/statuses/longtext_show_batch") ||
+      url.includes("/2/profile/")
+    )
+  ) {
+    return $done({});
+  }
+
+  // 点赞接口零损耗快速放行：不含任务领金币/红包弹窗字段时 0ms 原样直通，绝不影响点赞落库与动效
+  if (url.includes("/2/like/set_like")) {
+    if (!/(?:"(?:task|task_info|external_task|t_token|ug_info|ug_task|redpacket|red_packet|hongbao|float_info|incentive_info)"|"金币"|"领现金")/i.test(rawBody)) {
+      return $done({});
+    }
+  }
+
+  let obj;
+  try {
+    obj = JSON.parse(rawBody);
+  } catch (_) {
+    return $done({});
+  }
+  if (!obj || typeof obj !== "object") return $done({});
+
+  const ALLOW_FOLLOW_GROUPS = new Set(["全部关注", "最新微博", "特别关注", "好友圈", "互相关注", "原创", "视频"]);
+  const COMMENT_AD_TYPES = new Set(["广告", "廣告", "相关内容", "推荐", "热推", "推薦", "荐读", "相关评论"]);
+  const DISCOVER_DROP_CARDS = new Set([22, 118, 206, 217, 247, 249, 261, 291]);
+  const TOP4_GRID_IDS = new Set(["100505_-_album", "100505_-_like", "100505_-_watchhistory", "100505_-_draft"]);
+  // 仅包含「更多功能」(mecard/revision) 内无法手动关闭的固定推广卡（凡 canEdit==="1" 的用户可自选模块一律保留）
+  const PROFILE_NON_REMOVABLE_DROP = new Set([
+    "100505_-_labelcard", "100505_-_newusertask", "100505_-_adphoto", "100505_-_advideo",
+    "100505_-_hongbao2022", "100505_-_hongrenjie2022", "100505_-_weibonight2023",
+    "mine_attent_title", "100505_-_meattent_pic"
+  ]);
+  const REMIND_JUNK_KEYS = [
+    "home_super_group", "supertopic_unread", "RedPackets", "qiandao", "daka", "sign_gift", "jifen",
+    "jieqian", "jieqian1", "jieqian2", "jieqian3", "licai", "licai1", "licai2", "licai3",
+    "xinyongka1", "xinyongka2", "xinyongka3", "jinrong1", "jinrong2", "jinrong3", "fafacredit",
+    "fenqi", "creditcard", "card_coupon", "card_privilegeone", "card_privilegetwo", "lucky_treasure",
+    "leguagua", "wccaipiao", "caipiao", "jingcai", "feed_remind_bubble", "thedot_test", "thedot_test02",
+    "featured_channel", "hot_channel", "hot_Rankinglist_icon"
+  ];
+  const MENU_DENY = new Set([
+    "creatortypeask", "creator_task", "mblog_menus_avatar_widget", "mblog_menus_card_bg",
+    "mblog_menus_custom", "mblog_menus_home", "mblog_menus_novelty", "mblog_menus_open_reward",
+    "mblog_menus_popularize", "mblog_menus_promote", "mblog_menus_video_feedback",
+    "mblog_menus_video_later", "vip_like_animation"
+  ]);
+  const DM_JUNK_NAMES = new Set([
+    "活动通知", "钱包通知", "热搜简报", "微博智搜", "创作者小助手", "上新通知",
+    "微博小秘书", "微博会员小秘书", "微博会员", "微博红包", "种草小星星",
+    "闪聊", "绿洲", "微博任务", "微博钱包", "超话小秘书"
+  ]);
+  const DM_JUNK_UIDS = new Set([
+    "1642909335", "4771252927990411", "4773092491265397", "5032082252763255", "7892270010",
+    "4773091677573953", "4891891982403966", "5743923782", "2715025067", "5136362277", "6571964646"
+  ]);
+
+  const del = (o, keys) => {
+    if (o && typeof o === "object")
+      for (const k of keys) delete o[k];
+  };
+  const delDirty = (o, keys) => {
+    let changed = false;
+    if (o && typeof o === "object") {
+      for (const k of keys) {
+        if (k in o) {
+          delete o[k];
+          changed = true;
+        }
+      }
+    }
+    return changed;
+  };
+  const finish = () => $done({
+    body: JSON.stringify(obj)
+  });
+
+  try {
+    // 4. 开屏预载清理
+    if (url.includes("/ad/preload") || url.includes("/wbapplua/wbpullad.lua") || url.includes("/preload/get_ad")) {
+      if (Array.isArray(obj.ads)) obj.ads = [];
+      if (obj.ads && Array.isArray(obj.ads.creatives)) obj.ads.creatives = [];
+      if (obj.cached_ad && Array.isArray(obj.cached_ad.ads)) obj.cached_ad.ads = [];
+      obj.last_ad_show_interval = 31536000;
+      if ("background_interval" in obj) obj.background_interval = 31536000;
+      if ("realtime_api_timeout" in obj) obj.realtime_api_timeout = 0;
+      if ("realtime_video_stall_time" in obj) obj.realtime_video_stall_time = 0;
+      if ("foreground_req_preload" in obj) obj.foreground_req_preload = 0;
+      return finish();
+    }
+
+    // 5. 私信长连接入口配置（去消息页左上角发现群、福袋与 AI 机器人）
+    if (url.includes("dp.im.weibo.cn/entrance")) {
+      if (args.clean_message) {
+        obj.enable_lucky_bag = 0;
+        del(obj.ext, ["discovery_group_scheme", "goldfans_scheme", "goldfans_icon_url"]);
+        if (obj.multilingualism) obj.multilingualism.discovery_group_label = "";
+      }
+      if (args.clean_ai) {
+        obj.chatbot_ids = [];
+        obj.chatbot = {};
+      }
+      return finish();
+    }
+
+    // 6. 微博轻享版 portal.php 全接口处理（未知只读接口零拷贝放行）
+    if (url.includes("weibointl.api.weibo.") && url.includes("/portal.php")) {
+      const modified = handleWeiboIntlPortal(url, obj);
+      return modified === false ? $done({}) : finish();
+    }
+
+    // 7. 桌面图标/个性挂件/底栏浅色皮肤解锁与客户端来源推广条清理
+    if (url.includes("/aj/appicon/")) {
+      if (obj.data && Array.isArray(obj.data.list)) {
+        for (const item of obj.data.list)
+          if (item && item.cardType) item.cardType = 2;
+      }
+      return finish();
+    }
+    if (url.includes("/aj/iconstyle/")) {
+      if (obj.data && Array.isArray(obj.data.list)) {
+        for (const item of obj.data.list) {
+          if (item && typeof item === "object") item.have = true;
+        }
+      }
+      return finish();
+    }
+    if (url.includes("/!/client/light_skin")) {
+      if (obj.data && typeof obj.data === "object") obj.data.canUse = 1;
+      return finish();
+    }
+    if (url.includes("/littleskin/preview")) {
+      if (obj.data && obj.data.skin_info) obj.data.skin_info.status = 1;
+      return finish();
+    }
+    if (url.includes("/2/device/get")) {
+      if (Array.isArray(obj.cards)) obj.cards = [];
+      return finish();
+    }
+
+    // 8. 登录、启动中断配置、全局激活与红点
+    if (url.includes("/2/account/login")) {
+      const intlHideHot = isIntl && readIntlSimpleSwitches()["1"] === 0;
+      if (args.default_follow || intlHideHot) {
+        if (typeof obj.tabbar === "string" && obj.tabbar.length > 2) {
+          try {
+            const tb = JSON.parse(obj.tabbar);
+            patchTabbarObject(tb);
+            obj.tabbar = JSON.stringify(tb);
+          } catch (_) {}
+        } else if (obj.tabbar) {
+          patchTabbarObject(obj.tabbar);
+        }
+      }
+      if (isIntl && obj.user && typeof obj.user === "object") {
+        Object.assign(obj.user, {
+          mbtype: 12,
+          mbrank: 7,
+          member_type: 1,
+          svip: 1,
+          vvip: 1
+        });
+        del(obj.user, ["icons", "avatargj_id", "avatar_extend_info", "cardid"]);
+      }
+      obj.interceptad_type = "";
+      return finish();
+    }
+
+    if (url.includes("/2/client/interrupt")) {
+      patchTabbarDefaultFollow(obj);
+      return finish();
+    }
+
+    if (url.includes("/2/push/active")) {
+      del(obj, [
+        "compose_add_guide", "floating_windows_force_show", "interceptad", "interceptad_cardlist",
+        "loginconfig", "profile_lotties", "ug_red_paper", "weibo_pic_banner", "pic_viewer_banner",
+        "surprise_config", "appointment_info", "vchannel_benefits", "free_traffic_config",
+        "evaluation_composer_data", "recom_interest_content"
+      ]);
+      Object.assign(obj, {
+        home_function: 0,
+        sg_show_type: false,
+        home_leftbar_icon: "",
+        navigate_extend: {
+          navigate_type: 0,
+          navigate_scheme: ""
+        },
+        disable_floating_window: "1",
+        floating_window_for_live_streaming: false,
+        floating_window_show_interval: 31536000,
+        floating_windows: [],
+        feed_bubbles: {
+          is_show: "0",
+          show_times: []
+        },
+        video_edit_button_list: [],
+        check_clipboard_switch: 0,
+        open_check_passcode: "0",
+        passcode_rules: [],
+        forbid_open_spotlight: 1,
+        feed_redpacket: {
+          type: "0",
+          icon: "",
+          icon_reverse: "",
+          pre_icon: "",
+          pre_icon_reverse: "",
+          finish_icon: "",
+          scheme: "",
+          pre_scheme: "",
+          guide: "",
+          ext: "",
+          interval: "31536000",
+          starttime: "2208960000",
+          endtime: "2209046399"
+        }
+      });
+      if (obj.refresh_config) delete obj.refresh_config.groups_interval;
+      obj.hot_group_update_time_interval = "525600";
+      obj.sys_channel = 0;
+      if (obj.video_config && typeof obj.video_config === "object") {
+        obj.video_config.red_packet = {
+          enable: "0"
+        };
+      }
+      del(obj, ["checkin_popup", "video_redpacket", "task_popup"]);
+      del(obj, ["hot_channel", "operate_channel", "force_channel"]);
+      if (typeof obj.abtest_version_number === "number") obj.abtest_version_number += 7;
+      if (typeof obj.abserver_version === "string" && obj.abserver_version && !obj.abserver_version.endsWith("_wp7")) {
+        obj.abserver_version = obj.abserver_version.replace(/_wp\d+$/, "") + "_wp7";
+      }
+      if (args.default_follow) obj.feedlist_change_group = [];
+      if (args.clean_ai) obj.ai_preload_config = {};
+      if (args.clean_message) delete obj.groupscheme;
+      if (obj.remind_list && Array.isArray(obj.remind_list.cards)) {
+        obj.remind_list.cards = obj.remind_list.cards.filter((c) => {
+          if (!c || c.id === "supertopic_unread") return false;
+          if (args.clean_message && c.id === "message") c.childnode = [];
+          if (c.id === "public_function_entrance" && Array.isArray(c.childnode)) {
+            c.childnode = c.childnode.filter((sub) => sub && sub.id !== "home_super_group");
+          }
+          return true;
+        });
+      }
+      if (obj.video_config) obj.video_config.red_packet = {
+        enable: "0"
+      };
+      patchTabbarDefaultFollow(obj);
+      return finish();
+    }
+
+    if (url.includes("/2/remind/unread_count")) {
+      obj.featured_channel = 0;
+      obj.is_show_hot_dot = 0;
+      obj.status_hot = 0;
+      obj.status_hot_home = 0;
+      if (obj.ext)
+        for (const k of REMIND_JUNK_KEYS)
+          if (k in obj.ext) obj.ext[k] = 0;
+      if (obj.ext_new) {
+        for (const k of REMIND_JUNK_KEYS) {
+          if (obj.ext_new[k] && typeof obj.ext_new[k] === "object") obj.ext_new[k] = {
+            count: 0
+          };
+        }
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/like/set_like")) {
+      del(obj, [
+        "task", "task_info", "external_task", "ug_info", "ug_task", "ug_red_paper",
+        "redpacket", "red_packet", "hongbao", "reward_info", "float_info",
+        "toast", "popup", "dialog", "alert", "incentive_info"
+      ]);
+      if (obj.status && typeof obj.status === "object") cleanMblog(obj.status);
+      return finish();
+    }
+
+    if (url.includes("/2/checkin/")) {
+      obj.status = 40000;
+      obj.show = 0;
+      obj.show_time = 0;
+      obj.msg = "";
+      obj.data = {};
+      del(obj, ["popup", "popup_new", "popup_202512", "button", "reward", "task"]);
+      return finish();
+    }
+
+    if (url.includes("/2/client/publisher_list")) {
+      const keepNames = new Set(["写微博", "图片", "相册", "视频", "拍摄", "图片/视频", "长文", "文章", "头条文章"]);
+      const allowedIds = new Set();
+      if (Array.isArray(obj.elements)) {
+        obj.elements = obj.elements.filter((el) => {
+          if (!el || !keepNames.has(el.app_name) || String(el.scheme || "").includes("content=#")) return false;
+          if (el.id) allowedIds.add(String(el.id));
+          return true;
+        });
+      }
+      if (obj.config && allowedIds.size > 0) {
+        for (const cfg of Object.values(obj.config)) {
+          if (cfg && Array.isArray(cfg.element_ids)) {
+            cfg.element_ids = cfg.element_ids.filter((id) => allowedIds.has(String(id)));
+          }
+        }
+      }
+      obj.tips = [];
+      return finish();
+    }
+
+    if (url.includes("/2/video/remind_info")) {
+      Object.assign(obj, {
+        bubble_dismiss_time: 0,
+        exist_remind: false,
+        image_dismiss_time: 0,
+        image: "",
+        tips: ""
+      });
+      return finish();
+    }
+
+    // 9. 首页顶栏标签、关注流分组与双端「推荐」子频道强力锁定（阻断微博大赏/精选等官方推送频道插入）
+    if (url.includes("/2/groups/allgroups")) {
+      const lockedHotTitles = parseLockedHotChannels(args.lock_hot_channels);
+      if (isIntl && !args.default_follow && lockedHotTitles.length === 0 && !url.includes("/allgroups/v")) {
+        return $done({});
+      }
+      if (url.includes("/allgroups/v")) {
+        const intlHideHot = isIntl && readIntlSimpleSwitches()["1"] === 0;
+        if (args.default_follow || intlHideHot) {
+          obj.defaultPageId = "homeFeed";
+          obj.feed_default = 0;
+        }
+        if (Array.isArray(obj.pageDatas)) {
+          obj.pageDatas = obj.pageDatas.filter((item) => {
+            if (!item || item.pageDataType === "homeExtend") return false;
+            const isHomeHot = item.pageDataType === "homeHot" || item.pageId === "homeHot";
+            if ((!isIntl && args.hide_home_hot && isHomeHot) || (intlHideHot && isHomeHot)) {
+              return false;
+            }
+            if (isHomeHot) {
+              del(item, ["operateCategory", "insertDatas", "recommendCategory", "guide", "bubble", "tips"]);
+              if (item.myCategory && Array.isArray(item.myCategory.pageDatas)) {
+                const optDatas = (item.optionCategory && Array.isArray(item.optionCategory.pageDatas)) ?
+                  item.optionCategory.pageDatas :
+                  [];
+                item.myCategory.pageDatas = lockHotChannelArray(
+                  item.myCategory.pageDatas,
+                  optDatas,
+                  lockedHotTitles,
+                  isIntl,
+                  true
+                );
+              }
+            }
+            if (args.default_follow && Array.isArray(item.categories)) {
+              for (const cate of item.categories) {
+                if (cate && cate.title === "默认分组" && Array.isArray(cate.pageDatas)) {
+                  cate.pageDatas = cate.pageDatas.filter((g) => ALLOW_FOLLOW_GROUPS.has(g && g.title));
+                }
+              }
+            }
+            return true;
+          });
+        }
+      } else {
+        if (args.default_follow) obj.feed_default = 0;
+        if (Array.isArray(obj.groups)) {
+          let myHotGrp = null;
+          let optHotGrp = null;
+          for (const grp of obj.groups) {
+            if (!grp) continue;
+            if (args.default_follow && grp.title === "默认分组" && Array.isArray(grp.group)) {
+              grp.group = grp.group.filter((g) => ALLOW_FOLLOW_GROUPS.has(g && g.title));
+            } else if (grp.title === "我的频道" && Array.isArray(grp.group)) {
+              myHotGrp = grp;
+            } else if ((grp.title === "频道推荐" || grp.title === "全部频道") && Array.isArray(grp.group)) {
+              optHotGrp = grp;
+            }
+          }
+          if (myHotGrp) {
+            myHotGrp.group = lockHotChannelArray(
+              myHotGrp.group,
+              optHotGrp ? optHotGrp.group : [],
+              lockedHotTitles,
+              isIntl,
+              false
+            );
+          }
+        }
+      }
+      return finish();
+    }
+
+    // 10. 主版长文展开、帖子详情、视频半屏评论区（去除左下角 detail_dynamic AI 智搜圆钮）与评论流
+    if (url.includes("/2/statuses/longtext_show_batch")) {
+      if (obj.longtexts && Array.isArray(obj.longtexts.data)) {
+        for (const lt of obj.longtexts.data) cleanMblog(lt);
+      }
+      return finish();
+    }
+
+    if (
+      (url.includes("/2/statuses/container_detail") && !url.includes("container_detail_")) ||
+      url.includes("/2/video/comment_half_screen")
+    ) {
+      if (obj.pageHeader && obj.pageHeader.data && Array.isArray(obj.pageHeader.data.items)) {
+        obj.pageHeader.data.items = obj.pageHeader.data.items.filter(
+          (i) => i && ((i.category === "detail" && i.type === "status") || (i.category === "cell" && i.type === "span"))
+        );
+      }
+      if (args.clean_ai) {
+        del(obj, ["bottom_bar_dyna", "ai_search_config"]);
+        // 核心：视频半屏评论区与帖子详情 pageFooter 从 detail_dynamic 降级为 detail_default，直接消除左下角 AI 智搜悬浮圆钮
+        if (obj.pageFooter && obj.pageFooter.type === "detail_dynamic") {
+          obj.pageFooter.type = "detail_default";
+        }
+        if (obj.pageTitle) {
+          if (obj.pageTitle.data) delete obj.pageTitle.data.hot_search_words;
+          if (obj.pageTitle.type === "video_detail_hotwords") {
+            obj.pageTitle.type = "detail_default";
+            obj.pageTitle.data = {};
+          }
+        }
+      }
+      if (obj.detailInfo) {
+        if (obj.detailInfo.status) cleanMblog(obj.detailInfo.status);
+        if (obj.detailInfo.extend) cleanDetailExtend(obj.detailInfo.extend);
+      }
+      if (obj.loadedInfo && obj.loadedInfo.serviceMap && obj.loadedInfo.serviceMap.shareData) {
+        Object.assign(obj.loadedInfo.serviceMap.shareData, {
+          rp_share_tip: "",
+          rp_alert_scheme: "",
+          rp_passcode: ""
+        });
+      }
+      del(obj, ["popup", "popup_new", "popup_202512", "redpacket", "red_packet", "hongbao", "reward_info", "task", "task_info"]);
+      return finish();
+    }
+
+    if (url.includes("/2/statuses/extend")) {
+      cleanDetailExtend(obj);
+      return finish();
+    }
+
+    if (url.includes("/2/statuses/show")) {
+      cleanMblog(obj);
+      if (obj.text && typeof obj.text === "object") cleanMblog(obj.text);
+      delete obj.reward_info;
+      return finish();
+    }
+
+    if (url.includes("/2/statuses/container_detail_comment") || url.includes("/2/statuses/container_detail_mix")) {
+      delete obj.tip_msg;
+      if (obj.pageHeader && obj.pageHeader.data && Array.isArray(obj.pageHeader.data.items)) {
+        obj.pageHeader.data.items = obj.pageHeader.data.items.filter((i) => i && i.category === "detail");
+      }
+      if (Array.isArray(obj.items)) {
+        obj.items = obj.items.filter((item) => {
+          if (!item || item.type === "trend" || item.commentAdType || item.type === "comment_header_tip") return false;
+          if (item.category === "card" || item.category === "wboxcard" || item.category === "group") return false;
+          const d = item.data;
+          if (d) {
+            if (!shouldKeepComment(d) || COMMENT_AD_TYPES.has(d.adType || "") || d.card_type === 6 || d.card_type === 236) return false;
+            if (!isIntl) cleanCommentItem(d);
+          }
+          return true;
+        });
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/statuses/container_detail_forward")) {
+      if (Array.isArray(obj.items)) {
+        obj.items = obj.items.filter((item) => item && item.type === "forward" && !isAd(item.data));
+        if (!isIntl)
+          for (const item of obj.items)
+            if (item.data) cleanMblog(item.data);
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/comments/build_comments") || url.includes("/2/comments/mix_comments")) {
+      let changed = !isIntl;
+      if (Array.isArray(obj.datas)) {
+        const origLen = obj.datas.length;
+        obj.datas = obj.datas.filter((item) => {
+          if (!item || COMMENT_AD_TYPES.has(item.adType || "") || item.type === 6 || item.type === 15 || item.type === 41) return false;
+          const d = item.data;
+          if (d && d.ad_from_comment) return false;
+          if (!shouldKeepComment(d)) return false;
+          if (!isIntl) cleanCommentItem(d);
+          return true;
+        });
+        if (obj.datas.length !== origLen) changed = true;
+      }
+      if (Array.isArray(obj.root_comments)) {
+        const origLen = obj.root_comments.length;
+        obj.root_comments = obj.root_comments.filter((item) => {
+          if (!shouldKeepComment(item)) return false;
+          if (!isIntl) cleanCommentItem(item);
+          return true;
+        });
+        if (obj.root_comments.length !== origLen) changed = true;
+      }
+      if (!isIntl) {
+        if (Array.isArray(obj.comments))
+          for (const item of obj.comments) cleanCommentItem(item);
+        if (obj.rootComment) cleanCommentItem(obj.rootComment);
+        if (obj.status) cleanMblog(obj.status);
+      }
+      if (isIntl && !changed) return $done({});
+      return finish();
+    }
+
+    if (url.includes("/2/statuses/repost_timeline")) {
+      for (const k of ["reposts", "hot_reposts"]) {
+        if (Array.isArray(obj[k])) obj[k] = filterFeedArray(obj[k]);
+      }
+      return finish();
+    }
+
+    // 11. 超话流、热门推荐流与关注流（轻享版仅去广告，不修改博文内部结构）
+    if (url.includes("/2/statuses/container_timeline_topicpage")) {
+      if (Array.isArray(obj.items)) obj.items = filterFeedArray(obj.items);
+      return finish();
+    }
+
+    if (url.includes("/2/statuses/unread_topic_timeline")) {
+      if (Array.isArray(obj.cards)) {
+        obj.cards = obj.cards.filter((c) => {
+          if (!c) return false;
+          if (c.mblog) {
+            if (shouldDropMblog(c.mblog)) return false;
+            if (!isIntl) cleanMblog(c.mblog);
+            return true;
+          }
+          if (c.itemid === "bottom_mix_activity" || (c.top && c.top.title === "正在活跃") || (c.card_type === 200 && c.group)) return false;
+          if (Array.isArray(c.card_group) && c.card_group.length > 0) {
+            const firstId = String((c.card_group[0] && c.card_group[0].itemid) || "");
+            if (["guess_like_title", "cats_top_title", "chaohua_home_readpost_samecity_title"].includes(firstId)) return false;
+            c.card_group = c.card_group.filter((n) => n && !["chaohua_discovery_banner_1", "bottom_mix_activity"].includes(String(n.itemid || "")));
+          }
+          return true;
+        });
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/statuses/container_timeline_topic")) {
+      if (obj.loadedInfo) delete obj.loadedInfo.headers;
+      if (obj.header && obj.header.data) delete obj.header.data.follow_guide_info;
+      if (Array.isArray(obj.items)) {
+        obj.items = obj.items.filter((item) => {
+          if (!item || shouldDropMblog(item.data)) return false;
+          if (item.category === "feed" && item.data && !isIntl) cleanMblog(item.data);
+          if (item.category === "group" && Array.isArray(item.items)) {
+            item.items = item.items.filter((sub) => {
+              const sd = (sub && sub.data) || {};
+              const sid = String(sd.itemid || "");
+              const aid = String((sub && sub.itemExt && sub.itemExt.anchorId) || "");
+              if (shouldDropMblog(sd) || sid.includes("banner") || aid === "chaohua_discovery_banner_1") return false;
+              if (sub.category === "feed" && !isIntl) cleanMblog(sd);
+              return true;
+            });
+            return item.items.length > 0;
+          }
+          return true;
+        });
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/!/huati/discovery_home_bottom_channels")) {
+      delete obj.button_configs;
+      return finish();
+    }
+
+    if (
+      url.includes("/2/statuses/container_timeline_hot") ||
+      url.includes("/2/statuses/unread_hot_timeline") ||
+      url.includes("statuses_unread_hot_timeline")
+    ) {
+      let changed = stripTimelineEnvelope(obj, false);
+      if (Array.isArray(obj.items)) {
+        const origLen = obj.items.length;
+        obj.items = obj.items.filter((item) => {
+          if (!item || item.category !== "feed") return false;
+          const src = item.data || item.status;
+          if (!src || shouldDropMblog(src)) return false;
+          const tText = src.title && src.title.text;
+          if (typeof tText === "string" && /(?:的人也关注|你可能感兴趣|热推)/.test(tText)) return false;
+          if (!isIntl) cleanMblog(src);
+          return true;
+        });
+        if (obj.items.length !== origLen || !isIntl) changed = true;
+      }
+      if (isIntl && !changed) return $done({});
+      return finish();
+    }
+
+    if (
+      url.includes("/2/statuses/container_timeline") ||
+      url.includes("/2/statuses/unread_friends_timeline") ||
+      url.includes("/2/statuses/friends/timeline") ||
+      url.includes("/2/statuses/friends_timeline") ||
+      url.includes("/2/groups/timeline") ||
+      /\/2\/\w{5}\/timeline/.test(url)
+    ) {
+      let changed = stripTimelineEnvelope(obj, !isIntl);
+      if (Array.isArray(obj.items)) {
+        const origLen = obj.items.length;
+        const out = [];
+        for (const item of obj.items) {
+          if (!item || isJunkFollowGroup(item)) continue;
+          if (item.category === "feed") {
+            const src = item.data || item.status;
+            if (!src || shouldDropMblog(src)) continue;
+            if (src.title && typeof src.title.text === "string" && /(?:为你推荐|热推)/.test(src.title.text)) continue;
+            if (!isIntl && src.user && src.user.following === false && !src.retweeted_status) continue;
+            if (!isIntl) cleanMblog(src);
+            out.push(item);
+          } else if (item.category === "feedBiz") {
+            out.push(item);
+          } else if (item.category === "group" && Array.isArray(item.items)) {
+            const subOrigLen = item.items.length;
+            item.items = item.items.filter((sub) => {
+              if (!sub || sub.category !== "feed") return false;
+              const sd = sub.data || sub.status;
+              if (!sd || shouldDropMblog(sd)) return false;
+              if (!isIntl) cleanMblog(sd);
+              return true;
+            });
+            if (item.items.length !== subOrigLen) changed = true;
+            if (item.items.length > 0) out.push(item);
+          }
+        }
+        if (out.length !== origLen || !isIntl) changed = true;
+        obj.items = out;
+      }
+      if (isIntl && !changed) return $done({});
+      return finish();
+    }
+
+    // 12. 搜索与发现页
+    if (url.includes("/2/search/finder")) {
+      del(obj, ["insert_data", "push_card"]);
+      if (obj.header) {
+        delete obj.header.insert_data;
+        if (obj.header.data) {
+          cleanDiscoverHeaderInfo(obj.header.data.loadedInfo);
+          if (Array.isArray(obj.header.data.items)) obj.header.data.items = filterDiscoverItems(obj.header.data.items);
+        }
+      }
+      if (obj.channelInfo && Array.isArray(obj.channelInfo.channels)) {
+        obj.channelInfo.channels = obj.channelInfo.channels.filter(
+          (ch) => ch && ch.key !== "star_product_channel" && ch.title !== "星品"
+        );
+        for (const ch of obj.channelInfo.channels) {
+          if (ch.params && typeof ch.params === "object") {
+            Object.assign(ch.params, {
+              hotSearchPushCard: 0,
+              squaretab_advideo_enable: 0,
+              channel_bigday: 0,
+              is_bigday_info: 0,
+              square_bigday_enable: 0,
+              square_new_bigday_enable: 0
+            });
+          }
+          if (ch.titleInfo && ch.titleInfo.style) delete ch.titleInfo.style.iconUrl;
+          if (ch.payload) {
+            cleanDiscoverHeaderInfo(ch.payload.loadedInfo);
+            if (ch.payload.moreInfo && ch.payload.moreInfo.params) ch.payload.moreInfo.params.hot_feed_push = 0;
+            if (Array.isArray(ch.payload.items)) ch.payload.items = filterDiscoverItems(ch.payload.items);
+          }
+        }
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/search/container_discover") || url.includes("/2/search/container_timeline")) {
+      cleanDiscoverHeaderInfo(obj.loadedInfo);
+      if (obj.moreInfo && obj.moreInfo.params) obj.moreInfo.params.hot_feed_push = 0;
+      if (obj.header && obj.header.data && Array.isArray(obj.header.data.items)) {
+        obj.header.data.items = filterDiscoverItems(obj.header.data.items);
+      }
+      if (Array.isArray(obj.items)) obj.items = filterDiscoverItems(obj.items);
+      return finish();
+    }
+
+    if (url.includes("/2/searchall")) {
+      if (obj.header && obj.header.data) del(obj.header.data, ["bg_img", "background_scheme", "background_url"]);
+      if (obj.loadedInfo && obj.loadedInfo.serviceMap) delete obj.loadedInfo.serviceMap.layer;
+      if (obj.footer && obj.footer.data) {
+        del(obj.footer.data, ["bg_lottie", "bg_lottie_dark", "discuss_avatars"]);
+        if (Array.isArray(obj.footer.data.menus) && args.clean_ai) {
+          obj.footer.data.menus = obj.footer.data.menus.filter(
+            (m) => m && !/\d+_ai\./.test(m.pic || "") && m.button_style !== "search_expand"
+          );
+        }
+      }
+      if (Array.isArray(obj.cards)) cleanCardlistAdOnly(obj);
+      if (Array.isArray(obj.items)) obj.items = filterDiscoverItems(obj.items);
+      return finish();
+    }
+
+    if (url.includes("/2/flowlist")) {
+      if (safeDecode(url).includes("heroProduct")) {
+        obj.items = [];
+      } else if (Array.isArray(obj.items)) {
+        obj.items = filterDiscoverItems(obj.items);
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/flowpage") || url.includes("/2/0flowpage") || url.includes("/cardlist") || url.includes("/2/page")) {
+      cleanCardlistAdOnly(obj);
+      if (Array.isArray(obj.items)) obj.items = filterDiscoverItems(obj.items);
+      return finish();
+    }
+
+    if (url.includes("/2/container/asyn") || url.includes("/2/container/get_item")) {
+      if (obj.card_type_name === "超话里的好友" || /infeed_may_interest_in|infeed_friends_recommend/.test(obj.itemid || "")) {
+        obj.card_group = [];
+      }
+      if (Array.isArray(obj.items)) {
+        obj.items = obj.items.filter((item) => {
+          if (!item || item.itemId === null || /infeed_may_interest_in/.test(item.itemId || "") || shouldDropMblog(item.data)) return false;
+          if (item.data && !isIntl) cleanMblog(item.data);
+          return true;
+        });
+      }
+      return finish();
+    }
+
+    // 13. 视频频道、视频流与详情顶栏
+    if (url.includes("/2/video/home_channels")) {
+      if (obj.loadedInfo) delete obj.loadedInfo.redPacketInfo;
+      if (obj.pageTitle && obj.pageTitle.data && obj.pageTitle.data.infos) {
+        for (const entry of Object.values(obj.pageTitle.data.infos)) {
+          if (entry && Array.isArray(entry.button_configs_right)) {
+            entry.button_configs_right = entry.button_configs_right.filter(
+              (btn) => btn && btn.mold !== 10 && !String(btn.scheme || "").includes("videoHome")
+            );
+          }
+        }
+      }
+      if (obj.channelInfo && Array.isArray(obj.channelInfo.channels)) {
+        obj.channelInfo.channels = obj.channelInfo.channels.filter(
+          (c) => c && !String(c.apiPath || "").includes("podcast") && c.title !== "短剧"
+        );
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/video/detail_frame")) {
+      if (obj.loadedInfo) del(obj.loadedInfo, ["redPacketInfo", "task_info", "reward_info", "popup"]);
+      del(obj, ["redPacketInfo", "redpacket", "red_packet", "hongbao", "task", "task_info", "reward_info", "popup", "popup_new", "popup_202512", "float_info", "incentive_info"]);
+      if (obj.pageTitle && obj.pageTitle.data && Array.isArray(obj.pageTitle.data.rightButtons)) {
+        obj.pageTitle.data.rightButtons = obj.pageTitle.data.rightButtons.filter(
+          (btn) => btn && btn.mold !== 10 && !String(btn.scheme || "").includes("videoHome")
+        );
+      }
+      return finish();
+    }
+
+    if (
+      url.includes("/2/video/flow_video_list") ||
+      url.includes("/2/video/flow_stream") ||
+      url.includes("/2/video/full_screen_stream") ||
+      url.includes("/2/video/tiny_stream_mid_detail") ||
+      url.includes("/2/video/community_tab") ||
+      url.includes("/2/video/tiny_stream_video_list") ||
+      url.includes("/2/statuses/video_mixtimeline")
+    ) {
+      if (obj.loadedInfo) del(obj.loadedInfo, ["headers", "redPacketInfo", "task_info", "reward_info", "popup"]);
+      del(obj, ["redPacketInfo", "redpacket", "red_packet", "hongbao", "task", "task_info", "reward_info", "popup", "popup_new", "popup_202512", "float_info", "incentive_info"]);
+      if (Array.isArray(obj.items)) obj.items = filterFeedArray(obj.items);
+      if (Array.isArray(obj.statuses)) obj.statuses = filterFeedArray(obj.statuses);
+      if (Array.isArray(obj.cards)) cleanCardlistAdOnly(obj);
+      return finish();
+    }
+
+    // 14. 「我」页面与个人主页（只去不可关推广，完全尊重用户在「更多功能」内的开关选择）
+    if (url.includes("/2/profile/me")) {
+      handleProfileMe(obj);
+      return finish();
+    }
+
+    if (url.includes("/2/profile/userinfo")) {
+      if (obj.header && obj.header.data && obj.header.data.userInfo) delete obj.header.data.userInfo.avatar_extend_info;
+      if (obj.profileSkin) delete obj.profileSkin.data;
+      if (obj.footer && obj.footer.data) cleanToolbarMenus(obj.footer.data.toolbar_menus_new);
+      return finish();
+    }
+
+    if (url.includes("/2/profile/container_timeline")) {
+      if (obj.loadedInfo) del(obj.loadedInfo, ["follow_guide_info", "headers"]);
+      if (Array.isArray(obj.items)) {
+        const out = [];
+        for (const item of obj.items) {
+          if (!item) continue;
+          if (item.category === "group") {
+            if ((item.itemId || "").includes("INTEREST_PEOPLE") || item.profile_type_id === "weibo_cardpics") continue;
+            if (item.items && item.items[0] && item.items[0].data && item.items[0].data.desc === "可能感兴趣的人") continue;
+            if (Array.isArray(item.items)) {
+              item.items = item.items.filter((sub) => {
+                if (!sub) return false;
+                if (sub.category === "feed") {
+                  if (shouldDropMblog(sub.data)) return false;
+                  if (!isIntl) cleanMblog(sub.data);
+                }
+                return true;
+              });
+            }
+            out.push(item);
+          } else if (item.category === "feed") {
+            if (shouldDropMblog(item.data)) continue;
+            if (!isIntl) cleanMblog(item.data);
+            out.push(item);
+          } else {
+            out.push(item);
+          }
+        }
+        obj.items = out;
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/profile/statuses/tab")) {
+      cleanCardlistAdOnly(obj);
+      return finish();
+    }
+
+    if (url.includes("/2/profile/dealatt") || url.includes("/2/friendships/")) {
+      if (Array.isArray(obj.cards)) obj.cards = [];
+      cleanToolbarMenus(obj.toolbar_menus_new);
+      return finish();
+    }
+
+    // 15. 消息私信与动态页（补齐「微博小秘书」过滤）
+    if (url.includes("/2/direct_messages/user_list")) {
+      if (args.clean_message) obj.show_clear_trash_button = 0;
+      if (Array.isArray(obj.user_list)) {
+        obj.user_list = obj.user_list.filter((entry) => {
+          const usr = entry && entry.user;
+          if (!usr) return true;
+          const name = String(usr.name || usr.screen_name || "");
+          const uid = String(usr.idstr || usr.id || "");
+          if (args.clean_message) return !DM_JUNK_NAMES.has(name) && !DM_JUNK_UIDS.has(uid);
+          return name !== "活动通知" && name !== "闪聊";
+        });
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/messageflow/notice")) {
+      if (Array.isArray(obj.messages)) {
+        obj.messages = obj.messages.filter((msg) => msg && !(msg.msg_card && msg.msg_card.ad_tag));
+      }
+      return finish();
+    }
+  } catch (_) {
+    return $done({});
+  }
+
+  return finish();
+
+  function handleProfileMe(root) {
+    delete root.vipHeaderBgImage;
+    if (!Array.isArray(root.items)) return;
+
+    const gridLimit = Number(args.profile_grid) === 4 ? 4 : 8;
+    const cleanProfile = Boolean(args.clean_profile);
+    const out = [];
+
+    for (const item of root.items) {
+      if (!item) continue;
+      const iid = String(item.itemId || "");
+      const dt = item.data || {};
+      const canEdit = String(item.canEdit || "");
+
+      if (iid === "profileme_mine") {
+        del(item.header, cleanProfile ? ["vipView", "vipCenter", "vipIcon", "social_status"] : ["vipView", "vipCenter", "vipIcon"]);
+        if (Array.isArray(item.items)) {
+          for (const d of item.items) {
+            const m0 = d && d.itemId === "mainnums_friends" && d.click && Array.isArray(d.click.modules) && d.click.modules[0];
+            if (m0 && typeof m0.scheme === "string") {
+              m0.scheme = m0.scheme.replace("231093_-_selfrecomm", "231093_-_selffollowed");
+            }
+          }
+        }
+        out.push(item);
+        continue;
+      }
+
+      if (iid === "100505_-_top8") {
+        if (Array.isArray(item.items)) {
+          if (gridLimit === 4) item.items = item.items.filter((sub) => sub && TOP4_GRID_IDS.has(sub.itemId));
+          if (cleanProfile)
+            for (const sub of item.items)
+              if (sub && sub.dot) delete sub.dot;
+        }
+        out.push(item);
+        continue;
+      }
+
+      // 广告横幅任何模式下均去除
+      if (/^100505_-_ad/.test(iid)) continue;
+
+      if (!cleanProfile) {
+        out.push(item);
+        continue;
+      }
+
+      // 仅去除「更多功能」(mecard/revision) 内无法关闭的固定推广位（如 card_type:236 每日签到/做任务排、新人任务、为你推荐等）
+      if (
+        (item.category === "card" && dt.card_type === 236) ||
+        (canEdit !== "1" && (
+          PROFILE_NON_REMOVABLE_DROP.has(iid) ||
+          /^100505_-_(?:meattent|hongbao|hongrenjie|weibonight)/.test(iid) ||
+          (iid === "100505_-_newcreator" && item.type !== "grid")
+        ))
+      ) {
+        continue;
+      }
+
+      // 「更多功能」入口：去掉下方未添加模块的推广预览 body 与橙色大按钮 footer，保留白底圆角 style 与右侧灰箭头 >
+      if (iid === "100505_-_manage" || iid === "100505_-_manage2") {
+        del(item, ["images", "body", "footer"]);
+        if (item.header && item.header.dot) {
+          item.header.dot.active = false;
+          item.header.dot.dotText = "";
+        }
+        out.push(item);
+        continue;
+      }
+
+      // 其余所有用户在「更多功能」里自行开启的模块（canEdit==="1"，如超话社区、我的钱包、超话大赏、最近访问等）100% 完整保留，仅消红点
+      if (item.header && item.header.dot) {
+        item.header.dot.active = false;
+        item.header.dot.dotText = "";
+      }
+      out.push(item);
+    }
+    root.items = out;
+  }
+
+  function readIntlSimpleSwitches() {
+    const defaults = {
+      "1": 1,
+      "32": 1,
+      "5": 1,
+      "29": 1,
+      "8": 0,
+      "2": 1,
+      "28": 0,
+      "6": 1,
+      "7": 1,
+      "33": 1,
+      "3": 1,
+      "9": 1,
+      "36": 1,
+      "35": args.intl_msg_trends ? 1 : 0,
+      "25": 0
+    };
+    try {
+      if (store && typeof store.read === "function") {
+        const raw = store.read("WeiboPure_IntlSimple_v1");
+        if (raw && raw.length > 2) {
+          const parsed = JSON.parse(raw);
+          if (parsed && typeof parsed === "object") {
+            for (const k of Object.keys(parsed)) {
+              const v = Number(parsed[k]);
+              if (v === 0 || v === 1) defaults[k] = v;
+            }
+          }
+        }
+      }
+    } catch (_) {}
+    return defaults;
+  }
+
+  function writeIntlSimpleSwitches(sw) {
+    try {
+      if (store && typeof store.write === "function") {
+        store.write(JSON.stringify(sw), "WeiboPure_IntlSimple_v1");
+      }
+    } catch (_) {}
+  }
+
+  function unlockIntlIconItems(node) {
+    if (!node || typeof node !== "object") return;
+    if (Array.isArray(node)) {
+      for (const el of node) unlockIntlIconItems(el);
+      return;
+    }
+    if ("icon_name" in node || "icon_id" in node) {
+      node.status = 0;
+      node.forbidden = 0;
+      if ("img" in node) node.img = "";
+    } else if ("status" in node && (node.status === "0" || node.status === 0)) {
+      node.status = "10";
+    }
+    if ("is_vip" in node) node.is_vip = 0;
+    if ("need_vip" in node) node.need_vip = 0;
+    if ("lock" in node) node.lock = 0;
+    if ("is_lock" in node) node.is_lock = 0;
+    if ("have" in node && node.have === false) node.have = true;
+    if ("img" in node && node.img === "ic_card_supervip") node.img = "";
+    for (const k of ["card", "cards", "items", "list", "icons", "data"]) {
+      if (node[k] && typeof node[k] === "object") unlockIntlIconItems(node[k]);
+    }
+  }
+
+  function handleWeiboIntlPortal(reqUrl, root) {
+    const d = root && root.data;
+    const sw = readIntlSimpleSwitches();
+
+    if (reqUrl.includes("a=open_app") && d && typeof d === "object" && !Array.isArray(d)) {
+      delete d.close_ad_setting;
+      const msgTrendsOn = sw["35"] ? 1 : 0;
+      const anyTrendCard = (sw["29"] || sw["8"] || sw["2"] || sw["28"] || sw["6"] || sw["7"]) ? 1 : 0;
+      Object.assign(d, {
+        detail_banner_ad: [],
+        uve_feed_ad: 0,
+        uve_hot_ad: 0,
+        uve_feed_ad_block: 1,
+        new_ad_uve_android: 0,
+        new_ad_status_timeline: 0,
+        new_ad_status_search: 0,
+        new_ad_status_hot: 0,
+        ad_cyt_regist_enable: 0,
+        cytad_show_max_count: 0,
+        httpdns_enable: 0,
+        httpdns_enable_ios: 0,
+        httpdns_weibo_enable: 0,
+        show_vipicon: 0,
+        feed_vipicon_level: 0,
+        vip_title_blog: "",
+        vip_title_ad: "",
+        vip_lead: 0,
+        intl_vip_lead: 0,
+        show_intl_vip: 0,
+        me_intlvip: 1,
+        me_not_intlvip: 0,
+        me_isvip: 1,
+        me_notvip: 0,
+        vip_chang_app_icon: 1,
+        show_pdf_button: 1,
+        vip_download_img_orignal: 1,
+        share_img_orignal: 1,
+        vip_lite_is_enabled: 1,
+        vip_lite_index_recommand: sw["1"] ? 1 : 0,
+        vip_lite_trend_recommand: anyTrendCard,
+        vip_lite_search_ent: sw["3"] ? 1 : 0,
+        vip_lite_search_city: sw["9"] ? 1 : 0,
+        new_browsing_history: 1,
+        history_tab: 1,
+        new_reload_duration_hot: 1892160000,
+        comment_liked_open: 1,
+        like_comment_need_vip_open: 0,
+        at_trends_mode: msgTrendsOn,
+        gray_trends_mode: msgTrendsOn
+      });
+      if (sw["25"] === 0) {
+        d.assistant_name = [];
+        d.assistant_url = [];
+      }
+      if (d.vip_info && typeof d.vip_info === "object") {
+        Object.assign(d.vip_info, {
+          is_intl_vip: 1,
+          is_vip: 1,
+          is_svip: 1,
+          is_at_vip: 1,
+          intl_vip_etime: 4102415999,
+          endtime: 4102415999,
+          svip_etime: 4102415999,
+          intl_vip_ctime: 1704067200,
+          intl_vip_ment: 1,
+          vipicon: {
+            icon: "",
+            scheme: "",
+            days: 3650,
+            text: "",
+            vip_code: 1,
+            level: 7,
+            svip_code: 1,
+            svip_level: 7
+          }
+        });
+      }
+      if (args.clean_ai) {
+        Object.assign(d, {
+          search_ai_tab_enable: 0,
+          search_ai_tab_scheme: "",
+          detail_top_card_to_ai_disable: 1,
+          detail_top_card_ai_menu_disable: 1
+        });
+        delete d.ai_search_tips;
+      }
+      return true;
+    }
+
+    if (reqUrl.includes("a=vip") && !reqUrl.includes("a=vip_") && d && typeof d === "object" && Array.isArray(d.cards)) {
+      delete d.footer;
+      d.cards = d.cards.filter((card) => {
+        if (!card || !Array.isArray(card.items)) return false;
+        card.items = card.items.filter((it) => {
+          if (!it) return false;
+          const sid = String(it.id || "");
+          // 直接移除冗余「屏蔽信息流广告」(14) 与云端校验无法本地解锁的「PDF备份」(15)
+          if (sid === "14" || sid === "15") return false;
+          it.status = "10";
+          it.img = "";
+          return true;
+        });
+        return card.items.length > 0;
+      });
+      return true;
+    }
+
+    if (reqUrl.includes("a=simple_setting")) {
+      const m = reqUrl.match(/[?&]content=([^&]+)/);
+      if (m && m[1]) {
+        const decoded = safeDecode(m[1]);
+        for (const pair of decoded.split(",")) {
+          const sep = pair.indexOf(":");
+          if (sep > 0) {
+            const k = pair.slice(0, sep).trim();
+            const v = Number(pair.slice(sep + 1).trim());
+            if (k && (v === 0 || v === 1)) sw[k] = v;
+          }
+        }
+        writeIntlSimpleSwitches(sw);
+      }
+      root.retcode = 0;
+      root.info = "操作成功";
+      root.data = [];
+      return true;
+    }
+
+    if (reqUrl.includes("a=simple") && d && typeof d === "object" && Array.isArray(d.cards)) {
+      d.title_text = "极简模式（已解锁，拨动即本地生效）";
+      d.btn_title = "";
+      delete d.footer;
+      for (const card of d.cards) {
+        if (!card || !Array.isArray(card.items)) continue;
+        for (const it of card.items) {
+          if (!it) continue;
+          it.status = "10";
+          it.img = "";
+          const sid = String(it.id || "");
+          if (sid === "29") it.title = "我常看的人";
+          else if (sid === "2") it.title = "榜单丨同城丨超话社区";
+          else if (sid === "33") it.title = "我的（探索页丨趋势）";
+          if (sid in sw) it.content = sw[sid];
+        }
+      }
+      return true;
+    }
+
+    if (reqUrl.includes("a=discover_all") && Array.isArray(d)) {
+      root.data = d.filter((x) => {
+        if (!x) return false;
+        if (x.type === "trends" && sw["33"] === 0) return false;
+        if (x.type === "native_topic" && sw["32"] === 0) return false;
+        if (x.type === "native_tl" && sw["5"] === 0) return false;
+        return true;
+      });
+      return true;
+    }
+
+    if (reqUrl.includes("a=trends") && d && typeof d === "object" && !Array.isArray(d)) {
+      const dropTrendKeys = new Set();
+      if (sw["29"] === 0) dropTrendKeys.add("user_footprint");
+      if (sw["8"] === 0) dropTrendKeys.add("banner");
+      if (sw["2"] === 0) dropTrendKeys.add("discover");
+      if (sw["28"] === 0) dropTrendKeys.add("profile_accessrecord");
+      if (sw["6"] === 0) dropTrendKeys.add("topics");
+      if (sw["7"] === 0) dropTrendKeys.add("native_content");
+      if (sw["33"] === 0 && sw["3"] === 0 && sw["9"] === 0 && sw["36"] === 0) {
+        dropTrendKeys.add("search_topic");
+      }
+      if (dropTrendKeys.size > 0) {
+        del(d, Array.from(dropTrendKeys));
+        if (Array.isArray(d.order)) d.order = d.order.filter((k) => !dropTrendKeys.has(k));
+      }
+      if (Array.isArray(d.discover)) {
+        d.discover = d.discover.filter((x) => x && x.schema !== "尊享会员");
+      }
+      if (d.search_topic && Array.isArray(d.search_topic.cards)) {
+        d.search_topic.cards = filterIntlHotAdOnly(d.search_topic.cards);
+      }
+      return true;
+    }
+
+    if (reqUrl.includes("a=search_topic")) {
+      if (Array.isArray(d)) root.data = filterIntlHotAdOnly(d);
+      else if (d && d.search_topic && Array.isArray(d.search_topic.cards)) {
+        d.search_topic.cards = filterIntlHotAdOnly(d.search_topic.cards);
+      }
+      return true;
+    }
+
+    if (reqUrl.includes("a=user_center") && d && Array.isArray(d.cards)) {
+      const dropTypes = args.clean_profile ?
+        new Set(["personal_vip", "personal_wallpaper", "personal_topic"]) :
+        new Set(["personal_vip"]);
+      if (sw["28"] === 0) dropTypes.add("personal_accessrecord");
+      d.cards = d.cards.filter((card) => {
+        if (!card || !Array.isArray(card.items)) return false;
+        card.items = card.items.filter((it) => {
+          if (!it || dropTypes.has(it.type || "")) return false;
+          if (it.type === "ic_profile_wallpaper") {
+            it.title = "极简模式设置";
+            it.sub_title = "";
+            it.right_type = "none";
+            it.right_text = "";
+            it.right_image = "";
+            if (it.icon_ext && it.icon_ext.merry) {
+              it.icon_ext.merry.icon = "https://h5.sinaimg.cn/upload/100/1378/2023/12/08/ic_profile_setting.png";
+            }
+          }
+          return true;
+        });
+        return card.items.length > 0;
+      });
+      return true;
+    }
+
+    if (reqUrl.includes("a=get_user_preference") && d && typeof d === "object") {
+      if (d.block) d.block.block_keyword_limit = 999;
+      if (d.block_limit) Object.assign(d.block_limit, {
+        keyword_limit: 999,
+        user_limit: 999,
+        topic_limit: 999
+      });
+      d.block_msg = "";
+      return true;
+    }
+
+    if (reqUrl.includes("a=get_coopen_ads")) {
+      root.data = {
+        ad_list: [],
+        pic_ad: [],
+        gdt_video_ad_ios: [],
+        gdt_video_ad_android: {},
+        display_ad: 0,
+        close_cyt: 1,
+        ad_ios_id: null,
+        app_ad_ios_id: null,
+        reserve_ad_ios_id: "",
+        reserve_app_ad_ios_id: "",
+        ad_duration: 604800,
+        ad_cd_interval: 604800
+      };
+      return true;
+    }
+
+    if (/[?&]a=[^&]*(?:icon|skin)/i.test(reqUrl)) {
+      root.retcode = 0;
+      unlockIntlIconItems(root);
+      return true;
+    }
+
+    if (/[?&]a=[^&]*(?:hot_search|search_cate|hot_cate)/i.test(reqUrl) && Array.isArray(d)) {
+      root.data = d.filter((tab) => {
+        if (!tab) return false;
+        const t = String(tab.title || tab.name || tab.category_name || "");
+        if (sw["33"] === 0 && t === "我的") return false;
+        if (sw["3"] === 0 && t.includes("文娱")) return false;
+        if (sw["9"] === 0 && t.includes("同城")) return false;
+        if (sw["36"] === 0 && /^(?:生活|社会|体育|ACG|科技)$/i.test(t)) return false;
+        return true;
+      });
+      return true;
+    }
+
+    return false;
+  }
+
+  function filterIntlHotAdOnly(cards) {
+    if (!Array.isArray(cards)) return [];
+    return cards.filter((c) => {
+      if (!c || c.type === "ad" || c.is_ad || c.promotion) return false;
+      const pic = String(c.pic || c.icon || "");
+      return !pic.includes("_ad.") && !pic.includes("_ad_");
+    });
+  }
+
+  function parseLockedHotChannels(raw) {
+    if (raw === undefined || raw === null) return [];
+    const s = String(raw).trim();
+    if (!s || s === "0" || /^(?:off|false|不锁定|关闭)$/i.test(s)) return [];
+    const seen = new Set();
+    const out = [];
+    for (const part of s.split(/[\/,，、·|\s]+/)) {
+      const t = part.trim();
+      if (t && !seen.has(t)) {
+        seen.add(t);
+        out.push(t);
+      }
+    }
+    return out;
+  }
+
+  function isForcedEventChannel(ch) {
+    if (!ch || typeof ch !== "object") return true;
+    if (ch.open_scheme === true || (typeof ch.scheme === "string" && ch.scheme.length > 0)) return true;
+    if (ch.pageDataType && ch.pageDataType !== "feedStream") return true;
+    const title = String(ch.title || "").trim();
+    if (!title) return true;
+    return /(?:大赏|之夜|盛典|红人节|精选|双11|双12|618|跨年|春晚|新春|红包|福利|活动|买买|种草)/.test(title);
+  }
+
+  function buildFallbackHotChannel(title, isLite, isV2) {
+    if (title === "热门") {
+      const id = isLite ? "102803" : "232968";
+      const base = {
+        gid: id,
+        fid: id,
+        containerid: id,
+        title: "热门",
+        navigation_title: "推荐",
+        type: "8888",
+        open_scheme: false,
+        frequency: 1,
+        count: 0,
+        sysgroup: 2,
+        can_edit: 0,
+        ad_scene: 3,
+        settings: {
+          remind: 0
+        }
+      };
+      if (isV2) {
+        base.pageDataType = "feedStream";
+        base.params = {
+          rec_channel_position: 1
+        };
+      }
+      return base;
+    }
+    if (title === "实时" && !isLite) {
+      const base = {
+        gid: "102803600343",
+        fid: "102803_ctg1_600343_-_ctg1_600343",
+        containerid: "102803_ctg1_600343_-_ctg1_600343",
+        title: "实时",
+        navigation_title: "推荐",
+        type: "8888",
+        open_scheme: false,
+        frequency: 1,
+        count: 0,
+        sysgroup: 2,
+        can_edit: 1,
+        ad_scene: 5,
+        settings: {
+          remind: 0
+        }
+      };
+      if (isV2) {
+        base.pageDataType = "feedStream";
+        base.params = {
+          rec_channel_position: 2
+        };
+      }
+      return base;
+    }
+    if (title === "同城") {
+      const base = {
+        gid: "1028032222",
+        fid: "102803_2222",
+        containerid: "102803_2222",
+        title: "同城",
+        navigation_title: "推荐",
+        type: "8890",
+        open_scheme: false,
+        frequency: 1,
+        count: 0,
+        sysgroup: 2,
+        can_edit: 1,
+        ad_scene: 5,
+        settings: {
+          remind: 0
+        }
+      };
+      if (isV2) {
+        base.pageDataType = "feedStream";
+        base.params = {
+          rec_channel_position: 3
+        };
+      }
+      return base;
+    }
+    return null;
+  }
+
+  function lockHotChannelArray(myList, optList, lockedTitles, isLite, isV2) {
+    if (!Array.isArray(myList)) return [];
+    if (!Array.isArray(lockedTitles) || lockedTitles.length === 0) {
+      return myList.filter((ch) => !isForcedEventChannel(ch));
+    }
+    const byTitle = new Map();
+    let sampleUid = "";
+    for (const src of [myList, Array.isArray(optList) ? optList : []]) {
+      for (const ch of src) {
+        if (!ch || typeof ch !== "object") continue;
+        if (!sampleUid && ch.uid) sampleUid = String(ch.uid);
+        if (ch.open_scheme === true || (typeof ch.scheme === "string" && ch.scheme.length > 0)) continue;
+        if (ch.pageDataType && ch.pageDataType !== "feedStream") continue;
+        const t = String(ch.title || "").trim();
+        if (t && !byTitle.has(t)) byTitle.set(t, ch);
+      }
+    }
+    const out = [];
+    for (const wantTitle of lockedTitles) {
+      let picked = byTitle.get(wantTitle);
+      if (!picked) {
+        // 微博轻享版的「实时」为客户端原生内置在「热门」右侧，服务端频道表本就不含该项，切勿重复塞入
+        picked = buildFallbackHotChannel(wantTitle, isLite, isV2);
+        if (picked && sampleUid) picked.uid = sampleUid;
+      }
+      if (picked) {
+        const clone = Object.assign({}, picked);
+        del(clone, ["icon", "icon_url", "dot", "bubble", "scheme"]);
+        clone.open_scheme = false;
+        if (isV2) {
+          clone.pageDataType = clone.pageDataType || "feedStream";
+          clone.params = Object.assign({}, clone.params || {}, {
+            rec_channel_position: out.length + 1
+          });
+        }
+        out.push(clone);
+      }
+    }
+    return out.length > 0 ? out : myList.filter((ch) => !isForcedEventChannel(ch));
+  }
+
+  function patchTabbarDefaultFollow(target) {
+    if (args.default_follow && target && target.tabbar) patchTabbarObject(target.tabbar);
+  }
+
+  function patchTabbarObject(tb) {
+    if (!tb || !Array.isArray(tb.uids)) return;
+    for (const u of tb.uids) {
+      if (u && u.feed) {
+        u.feed.homeDefaultPageId = "homeFeed";
+        u.feed.feedlistChangeGroup = [];
+      }
+      if (u && u.ug) {
+        u.ug.tab_selected_index = "";
+        u.ug.tab_selected_index_times = 0;
+      }
+    }
+  }
+
+  function cleanToolbarMenus(tb) {
+    if (!tb || typeof tb !== "object") return;
+    delete tb.lottie_guide;
+    if (tb.servicePopup) delete tb.servicePopup.subData;
+    if (Array.isArray(tb.items)) {
+      tb.items = tb.items.filter((i) => i && i.identifier !== "recommend" && i.identifier !== "urge" && !/^reward_/.test(i.identifier || ""));
+    }
+  }
+
+  function canFilterVote() {
+    return Boolean(args.block_vote) && !url.includes("v_f=2") && !url.includes("history");
+  }
+
+  // 精准识别「微博投票」帖子（匹配 page_info.hudongvote / 231716 投票容器 / vote.weibo.com 链接卡 / 转发投票帖；绝不误匹配普通热帖顶层自动挂载的评论罗伯特 ai_vote 与 232706 网页活动卡）
+  function isVotePost(mblog, depth) {
+    if (!mblog || typeof mblog !== "object" || (depth || 0) > 2) return false;
+    const pi = mblog.page_info;
+    if (pi && typeof pi === "object") {
+      const otype = String(pi.object_type || "").toLowerCase();
+      const ptype = String(pi.type || "").toLowerCase();
+      const pid = String(pi.page_id || "");
+      const oid = String(pi.object_id || "");
+      const purl = String(pi.page_url || pi.ori_url || pi.scheme || "");
+      const ppic = String(pi.page_pic || "");
+      if (
+        otype === "hudongvote" ||
+        otype === "vote" ||
+        ptype === "vote" ||
+        /^231716/.test(pid) ||
+        /(?:^|:)231716/.test(oid) ||
+        /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(purl) ||
+        /\/vote\.png(?:\?|$)/i.test(ppic)
+      ) {
+        return true;
+      }
+    }
+    if (Array.isArray(mblog.url_struct)) {
+      for (const u of mblog.url_struct) {
+        if (!u || typeof u !== "object") continue;
+        const uPid = String(u.page_id || "");
+        const uOtype = String(u.object_type || "").toLowerCase();
+        const uUrl = String(u.ori_url || u.long_url || u.short_url || "");
+        const uTitle = String(u.url_title || "").trim();
+        if (
+          uOtype === "hudongvote" ||
+          uOtype === "vote" ||
+          /^231716/.test(uPid) ||
+          /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(uUrl) ||
+          /微博投票$/.test(uTitle)
+        ) {
+          return true;
+        }
+      }
+    }
+    if (mblog.vote_info && typeof mblog.vote_info === "object" && Object.keys(mblog.vote_info).length > 0) {
+      return true;
+    }
+    if (Array.isArray(mblog.struct)) {
+      for (const st of mblog.struct) {
+        if (st && (st.type === "vote" || /^231716/.test(String(st.page_id || "")))) return true;
+      }
+    }
+    if (mblog.retweeted_status && isVotePost(mblog.retweeted_status, (depth || 0) + 1)) {
+      return true;
+    }
+    return false;
+  }
+
+  function shouldDropMblog(mblog) {
+    if (!mblog || typeof mblog !== "object") return false;
+    if (isAd(mblog)) return true;
+    if (canFilterVote() && isVotePost(mblog, 0)) return true;
+    return false;
+  }
+
+  function stripTimelineEnvelope(target, dropGroupStatus) {
+    let changed = delDirty(target, ["ad", "advertises", "trends", "headers", "ad_version_2_weibo"]);
+    if (target.loadedInfo && "headers" in target.loadedInfo) {
+      delete target.loadedInfo.headers;
+      changed = true;
+    }
+    if (Array.isArray(target.statuses)) {
+      const origLen = target.statuses.length;
+      target.statuses = target.statuses.filter((s) => {
+        if (!s || shouldDropMblog(s) || (dropGroupStatus && s.category === "group")) return false;
+        if (!isIntl) cleanMblog(s);
+        return true;
+      });
+      if (target.statuses.length !== origLen || !isIntl) changed = true;
+    }
+    return changed;
+  }
+
+  function filterFeedArray(items) {
+    return items.filter((item) => {
+      if (!item) return false;
+      const dt = item.data || item;
+      if (shouldDropMblog(dt)) return false;
+      if (!isIntl) cleanMblog(dt);
+      return true;
+    });
+  }
+
+  function isAd(data) {
+    if (!data || typeof data !== "object") return false;
+    if (data.is_ad === 1 || data.ad_marked === true || data.is_ad_card === 1) return true;
+    if (data.ad_state === 1 && !String(data.mark || "").includes("WeiboADNatural") && !(data.user && data.user.following === true)) {
+      return true;
+    }
+    if (typeof data.mblogtypename === "string" && /(?:广告|廣告|热推|熱推|推广)/.test(data.mblogtypename)) return true;
+    if (data.promotion && ((typeof data.promotion.type === "string" && data.promotion.type.includes("ad")) || data.promotion.adtype)) return true;
+    if (data.page_info && data.page_info.actionlog && data.page_info.actionlog.source === "ad") return true;
+    if (data.content_auth_info && typeof data.content_auth_info.content_auth_title === "string" && /(?:广告|廣告)/.test(data.content_auth_info.content_auth_title)) {
+      return true;
+    }
+    return Boolean(data.ads_material_info && data.ads_material_info.is_ads === true);
+  }
+
+  function isJunkFollowGroup(item) {
+    if (!item || item.category !== "group") return false;
+    if (item.trend_name === "super_topic_recommend_card" || item.trend_name === "recommend_video_card") return true;
+    const first = Array.isArray(item.items) && item.items[0] && item.items[0].data;
+    return Boolean(first && first.desc === "可能感兴趣的人");
+  }
+
+  function shouldKeepComment(d) {
+    return Boolean(d && typeof d === "object" && !isAd(d) && !isCommentBotOrOfficialJunk(d.user));
+  }
+
+  function isCommentBotOrOfficialJunk(user) {
+    if (!user || typeof user !== "object") return false;
+    const nm = String(user.name || user.screen_name || "");
+    if (/^(?:超话社区|微博视频|微博开新年|微博热搜)$/.test(nm)) return true;
+    return Boolean(args.clean_ai && (/(?:微博智搜|罗伯特)/.test(nm) || (user.extend && user.extend.ai_type === 1)));
+  }
+
+  function removeAvatarAndDecor(data) {
+    if (!data || typeof data !== "object") return;
+    del(data, [
+      "block_card_bg", "cardid", "icons", "icons_material", "like_video_animation",
+      "pic_bg_new", "pic_bg_type", "pic_bg_scheme", "pic_bg_biz", "action_button_icon_dic"
+    ]);
+    const u = data.user;
+    if (u && typeof u === "object") {
+      del(u, ["avatargj_id", "avatar_extend_info", "cardid", "icons"]);
+      if (u.unfollowing_recom_switch === 1) u.unfollowing_recom_switch = 0;
+      if (args.clean_comment) {
+        Object.assign(u, {
+          mbtype: 0,
+          mbrank: 0,
+          svip: 0,
+          vvip: 0,
+          hardfan_ability: 0,
+          vclub_member: 0
+        });
+        del(u, ["badge", "mb_like_privilege", "svip_verified_detail"]);
+      }
+    }
+  }
+
+  function cleanMblog(mblog) {
+    if (!mblog || typeof mblog !== "object") return;
+    removeAvatarAndDecor(mblog);
+    if (mblog.retweeted_status) cleanMblog(mblog.retweeted_status);
+    if (mblog.readtimetype === "adMblog") mblog.readtimetype = "mblog";
+    del(mblog, [
+      "ad_state", "common_struct", "title_source", "screen_name_suffix_new",
+      "semantic_brand_params", "reward_exhibition_type", "reward_scheme", "reward_info"
+    ]);
+    if (mblog.alchemy_params) mblog.alchemy_params.ug_red_envelope = false;
+    if (mblog.extend_info) {
+      del(mblog.extend_info, args.clean_ai ?
+        ["shopwindow_cards", "ad_semantic_brand", "video_summary", "ai_vote_info"] :
+        ["shopwindow_cards", "ad_semantic_brand"]);
+    }
+    if (args.clean_ai || args.block_vote) delete mblog.ai_vote;
+    if (args.clean_ai) del(mblog, ["bottom_bar_dyna", "voice", "ask_zhisou"]);
+    if (mblog.page_info) delete mblog.page_info.video_limit;
+    if (mblog.video_info) {
+      del(mblog.video_info, args.clean_ai ?
+        ["forward_redpacket_info", "shopping", "float_info", "video_reward", "hot_search_words"] :
+        ["forward_redpacket_info", "shopping", "float_info", "video_reward"]);
+    }
+  }
+
+  function cleanDetailExtend(ext) {
+    if (!ext || typeof ext !== "object") return;
+    del(ext, [
+      "bubble_guide_data", "button_extra_info", "display_info", "extend_info", "floating_button",
+      "follow_data", "head_cards", "highlight", "interaction_extra_info", "page_alerts",
+      "reward_info", "reward_scheme", "reward_exhibition_type", "top_cards", "trend",
+      "loyal_fans_guide_info", "hot_page_head_card", "comment_guide_placeholder",
+      "semantic_brand_params", "ad_tag_nature"
+    ]);
+    if (args.clean_ai) del(ext, ["voice", "ai_search_config", "bottom_bar_dyna", "ask_zhisou"]);
+    if (Array.isArray(ext.dynamic_share_items)) {
+      ext.dynamic_share_items = ext.dynamic_share_items.filter((x) => x && x.text !== "超话");
+    }
+    Object.assign(ext, {
+      has_common_struct: false,
+      enable_comment_guide: false,
+      forbid_bullet_screens: 1
+    });
+    if (ext.alchemy_params) ext.alchemy_params.ug_red_envelope = false;
+    if (Array.isArray(ext.custom_action_list)) {
+      const actions = [];
+      for (const item of ext.custom_action_list) {
+        if (!item || MENU_DENY.has(item.type)) continue;
+        if (item.type === "mblog_menus_copy_url") actions.unshift(item);
+        else actions.push(item);
+      }
+      ext.custom_action_list = actions;
+    }
+  }
+
+  function cleanCommentItem(c) {
+    if (!c || typeof c !== "object") return;
+    del(c, args.clean_comment ?
+      ["comment_bubble", "comment_bullet_screens_message", "vip_button", "comment_badge", "hot_icon", "title_tag", "comment_tag", "suffix_icons", "mark_type"] :
+      ["comment_bubble", "comment_bullet_screens_message", "vip_button", "comment_badge"]);
+    removeAvatarAndDecor(c);
+    if (c.reply_comment) cleanCommentItem(c.reply_comment);
+    if (Array.isArray(c.comments)) {
+      c.comments = c.comments.filter((sub) => sub && !isCommentBotOrOfficialJunk(sub.user));
+      for (const sub of c.comments) cleanCommentItem(sub);
+    }
+  }
+
+  function cleanDiscoverHeaderInfo(loadedInfo) {
+    if (!loadedInfo || typeof loadedInfo !== "object") return;
+    Object.assign(loadedInfo, {
+      searchBarContent: [],
+      bigDayMax: 0,
+      is_bigDay: 0
+    });
+    del(loadedInfo, ["searchBarStyleInfo", "headerBack"]);
+  }
+
+  function cleanHotSearchGroups(groups) {
+    if (!Array.isArray(groups)) return;
+    for (let i = groups.length - 1; i >= 0; i--) {
+      const g = groups[i];
+      if (!g) {
+        groups.splice(i, 1);
+        continue;
+      }
+      const iid = String(g.itemid || "");
+      if (g.promotion || iid.includes("is_ad_pos") || iid.includes("ads_word") || iid.includes("t:51") || iid.includes("c_type:51")) {
+        groups.splice(i, 1);
+      }
+    }
+  }
+
+  function filterDiscoverItems(items) {
+    if (!Array.isArray(items)) return [];
+    const out = [];
+    for (const item of items) {
+      if (!item || item.type === "picCard" || shouldDropMblog(item.data)) continue;
+      if (item.data && item.data.mblog && shouldDropMblog(item.data.mblog)) continue;
+      if (canFilterVote() && item.data && (/^231716/.test(String(item.data.itemid || item.itemId || "")) || /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(String(item.data.scheme || "")))) continue;
+      const cat = item.category;
+      const dt = item.data || {};
+      const ctype = dt.card_type;
+      const iid = String(dt.itemid || item.itemId || "");
+      const cate = String(dt.cate_id || item.cate_id || "");
+      const titleStr = String(dt.title || dt.desc || dt.title_sub || "");
+
+      if (
+        ctype === 217 ||
+        iid === "hot-search-push-notice" ||
+        iid.includes("missed_hot") ||
+        iid.includes("hot_search_push") ||
+        /错过了.*热[搜词]|你可能错过/.test(titleStr)
+      ) {
+        continue;
+      }
+      if (cate === "4009" || cate === "582") continue;
+      if (args.clean_ai && (cate === "647" || iid.includes("ai_summary") || ctype === 236)) continue;
+
+      if (cat === "feed") {
+        if (!isIntl) cleanMblog(dt);
+        out.push(item);
+      } else if (cat === "cell") {
+        out.push(item);
+      } else if (cat === "card" || !cat) {
+        if (DISCOVER_DROP_CARDS.has(ctype)) continue;
+        if (ctype === 42 && (dt.is_ads || dt.title_extra_text === "广告")) continue;
+        if ((ctype === 86 && iid === "ads_slide") || (ctype === 101 && cate === "1114")) continue;
+        if (iid === "finder_window" || iid === "ads_slide" || dt.is_ads === true || dt.title_extra_text === "广告") continue;
+        if (dt.promotion || iid.includes("c_type:51") || iid.includes("is_ad_pos")) continue;
+        if (ctype === 17) {
+          cleanHotSearchGroups(dt.group);
+          if (args.single_col_hot) dt.col = 1;
+        } else if (ctype === 235 && Array.isArray(dt.channel_list)) {
+          for (const ch of dt.channel_list)
+            if (ch) cleanHotSearchGroups(ch.group);
+        }
+        out.push(item);
+      } else if (cat === "group" && Array.isArray(item.items)) {
+        item.items = filterDiscoverItems(item.items);
+        if (item.items.length > 0) out.push(item);
+      } else {
+        if (Array.isArray(item.items)) item.items = filterDiscoverItems(item.items);
+        out.push(item);
+      }
+    }
+    return out;
+  }
+
+  function cleanCardlistAdOnly(target) {
+    if (!Array.isArray(target.cards)) return;
+    target.cards = target.cards.filter((card) => {
+      if (!card) return false;
+      const iid = String(card.itemid || "");
+      if (
+        card.card_type === 217 || iid === "hot-search-push-notice" ||
+        iid.includes("infeed_weibo_mall") || iid.includes("ads_word") ||
+        card.promotion || (card.card_type === 42 && card.title_extra_text === "广告")
+      ) {
+        return false;
+      }
+      if (canFilterVote() && (/^231716/.test(iid) || /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(String(card.scheme || "")))) {
+        return false;
+      }
+      if (card.mblog) {
+        if (shouldDropMblog(card.mblog)) return false;
+        if (!isIntl) cleanMblog(card.mblog);
+      }
+      if (Array.isArray(card.card_group)) {
+        card.card_group = card.card_group.filter((g) => {
+          if (!g || g.card_type === 217) return false;
+          const giid = String(g.itemid || "");
+          const ext = (g.actionlog && typeof g.actionlog.ext === "string" && g.actionlog.ext) || "";
+          if (g.card_type === 42 && g.title_extra_text === "广告") return false;
+          if (g.promotion || giid.includes("ads_word") || giid.includes("t:51") || ext.includes("ads_word") || ext.includes("res_from:ads")) {
+            return false;
+          }
+          if (canFilterVote() && (/^231716/.test(giid) || /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(String(g.scheme || "")))) {
+            return false;
+          }
+          if (g.mblog) {
+            if (shouldDropMblog(g.mblog)) return false;
+            if (!isIntl) cleanMblog(g.mblog);
+          }
+          return true;
+        });
+        return card.card_group.length > 0;
+      }
+      return true;
+    });
+  }
+
+  function safeDecode(str) {
+    let cur = str;
+    for (let i = 0; i < 2; i++) {
+      try {
+        const next = decodeURIComponent(cur);
+        if (next === cur) break;
+        cur = next;
+      } catch (_) {
+        break;
+      }
+    }
+    return cur;
+  }
+})();
```
</details>

## 失败

无

## 统计

目录 15 · 资源 211 · 插件 22 · 脚本 159 · 其他 30
成功 211 · 新增 23 · 更新 0 · 无变化 188
下载失败 0 · 写入失败 0 · 格式化失败 0

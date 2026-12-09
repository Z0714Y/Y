## 更新

- Scripts/sources/Hey-sayiwanna/PDDPure.sgmodule · 更新成功 · +9 / -7

<details>
<summary>展开差异（+9 / -7）</summary>

```diff
@@ -1,11 +1,11 @@
 #!name=拼多多去广告与界面极致精简
+#!desc=v13：百亿补贴页新增三个开关（顶部活动大图、活动卡片横条、商品营销角标，默认都不显示），惊喜券悬浮挂件和页面弹窗直接去掉；所有开关都在 App 内「去广告设置」（个人中心 → 服务区最后一个），模块参数只留脚本引擎。v12：修好个人中心「去广告设置」点开显示「页面加载不成功」的问题。v11：新增 App 内「去广告设置」（个人中心 → 服务区最后一个），可开关首页顶部「百亿补贴」横栏（默认不显示），并说明广告复发时如何到仓库 Issues 上报。v10：补拦联通 Wi-Fi 下抓到的腾讯云长连接服务器 81.69.208.23（Surge 个人中心、消息页底部广告又出现）。v9：补拦 titan.pinduoduo.com 的腾讯云长连接服务器，以及电信、联通网络下的拼多多长连接网关，修复非移动网络用户首页广告去不掉、用一会儿又回来的问题（只拦不带域名的私有连接，正常 HTTPS 不受影响）。v8：补拦两段漏网的 Titan 私有长连接网段（114.110.98.0/23、49.235.102.0/24），修复用一会儿后首页又全是广告、过一阵又好了的问题。v7：修复 Egern 及日常非抓包状态下未解密 TLS 连接（meta.pinduoduo.com 动态组件网关、pinduoduo.com / yangkeduo.com 跳转入口与商品图）被 Titan 裸 TCP 规则误拦导致 Wi-Fi 下商品页显示不出、入口阻断的问题，放行 Volantis 页面组件 CDN（cdl-1 / cdl-p2）；同时继续 100% 封死老用户本地缓存的裸 IP Titan 私有通道（无域名 SNI 的裸 TCP）与新增 121.5.84.85 调度节点，补齐拼多多 8.34.0 首页横滑金刚区（slide_icon_set）、商品页 banner_popup 弹窗与 H5 代理接口净化（脚本 PDDPure.v4.js）。v6：去掉个人中心底部「优惠券即将过期」红包横幅；新增参数「隐藏商品页问一问」（默认保留）；商品页没有要删的内容时直接放行。
-#!desc=v12：修好个人中心「去广告设置」点开显示「页面加载不成功」的问题。v11：新增 App 内「去广告设置」（个人中心 → 服务区最后一个），可开关首页顶部「百亿补贴」横栏（默认不显示），并说明广告复发时如何到仓库 Issues 上报。v10：补拦联通 Wi-Fi 下抓到的腾讯云长连接服务器 81.69.208.23（Surge 个人中心、消息页底部广告又出现）。v9：补拦 titan.pinduoduo.com 的腾讯云长连接服务器，以及电信、联通网络下的拼多多长连接网关，修复非移动网络用户首页广告去不掉、用一会儿又回来的问题（只拦不带域名的私有连接，正常 HTTPS 不受影响）。v8：补拦两段漏网的 Titan 私有长连接网段（114.110.98.0/23、49.235.102.0/24），修复用一会儿后首页又全是广告、过一阵又好了的问题。v7：修复 Egern 及日常非抓包状态下未解密 TLS 连接（meta.pinduoduo.com 动态组件网关、pinduoduo.com / yangkeduo.com 跳转入口与商品图）被 Titan 裸 TCP 规则误拦导致 Wi-Fi 下商品页显示不出、入口阻断的问题，放行 Volantis 页面组件 CDN（cdl-1 / cdl-p2）；同时继续 100% 封死老用户本地缓存的裸 IP Titan 私有通道（无域名 SNI 的裸 TCP）与新增 121.5.84.85 调度节点，补齐拼多多 8.34.0 首页横滑金刚区（slide_icon_set）、商品页 banner_popup 弹窗与 H5 代理接口净化（脚本 PDDPure.v4.js）。v6：去掉个人中心底部「优惠券即将过期」红包横幅；新增参数「隐藏商品页问一问」（默认保留）；商品页没有要删的内容时直接放行。
 #!author=Hey-sayiwanna
 #!category=Surge去广告
 #!date=2026-12-09
+#!version=13
+#!arguments=脚本引擎:jsc
+#!arguments-desc=开关都在拼多多 App 里：个人中心 → 服务区最后一个「去广告设置」。\n脚本引擎：jsc=极速低内存（默认推荐），webview=兼容备用
-#!version=12
-#!arguments=保留底栏聊天:1,保留底栏分类:0,精简首页顶栏:2,隐藏首页金刚区:1,隐藏大促横幅与补贴栏:1,保留百亿补贴入口:0,精简个人中心:1,去除信息流广告:1,隐藏商品页问一问:0,脚本引擎:jsc
-#!arguments-desc=1. 保留底栏聊天：1=底栏保留「首页·聊天·个人中心」3栏（默认），0=连「聊天」一并隐藏仅留「首页·个人中心」2栏（「多多视频」「点我领券」「多多买菜」一律去除）\n2. 保留底栏分类：0=不显示底栏「分类」（默认），1=恢复底栏「分类」入口\n3. 精简首页顶栏：2=保留「推荐·食品·水果·女装」等清爽文字分类并去除花哨促销图标（默认），1=去除全部子分类仅留「推荐」，0=保持原样\n4. 隐藏首页金刚区：1=隐藏首页「限时秒杀·多多买菜·9块9特卖·潮流好价·其他」一整排营销图标（默认），0=保留\n5. 隐藏大促横幅与补贴栏：1=去除首页「多多买菜」横卡、双12大促送券横幅、新人专区与搜索框预填广告词（默认），0=保留\n6. 保留百亿补贴入口：0=连同首页「百亿补贴」横卡一并隐藏让首屏直接出商品流（默认），1=保留首页「百亿补贴」卡片\n7. 精简个人中心：1=去除个人中心「省钱月卡」横幅、底部「优惠券即将过期」红包、多多果园/牧场/视频/消消乐/看短剧等娱乐栏、火车票营销条与底部推荐瀑布流（默认），0=仅去弹窗\n8. 去除信息流广告：1=仅剔除显式带广告角标与非商品活动横幅卡片、100%保留正常商品下拉刷新与翻页（默认），0=原样放行\n9. 隐藏商品页问一问：0=保留商品页右下角「问一问」AI 助手按钮（默认），1=去除\n10. 脚本引擎：jsc=极速低内存（默认推荐），webview=兼容备用
 
 [Rule]
 # 阻断 QUIC 与 Titan 私有长连接 / WebSocket 隧道（含裸 IP /ngrtt/ 升级），强制个人中心、聊天页与首页接口回退标准 HTTPS
@@ -108,10 +108,12 @@
 ^https?:\/\/(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/(?:search_hotquery|api\/(?:zaire_biz\/chat\/resource\/get_list_data|caterham\/v\d+\/query\/(?:new_chat_group|personal|my_order_group|order_express_group|order_detail_group|likes)(?:_elder)?|aristotle\/(?:unrated_order_for_unreceived_tab|query_order_list_tabs_element)|engels\/(?:reviews\/require\/append|wait\/receive\/review)|brand-olay\/goods_detail\/bybt_guide|oak\/integration\/render\/banner_popup|goods_detail_lego_pages\/get_config\/banner_popup|buffon\/nasus\/recommend|alexa\/goods\/back_up|phantom\/gbdbpdv\/extra|manufacturer\/cross\/shortcut\/list|tyrion\/arec_list|dunkirk\/liveactivity\/push\/create\/url\/report))(?:\?|$) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
 
 [Script]
+# 接管拼多多标准版与长辈版首页（/homepage/hub、/elder、/refresh）、底栏/顶栏、个人中心、商品流与订单页净化；v13 加百亿补贴页挂件（widget/getall）与翻页商品（hermes）
-# 接管拼多多标准版与长辈版首页（/homepage/hub、/elder、/refresh）、底栏/顶栏、个人中心、商品流与订单页净化
 # App 内「去广告设置」页面（个人中心 → 去广告设置），本地生成，不经过拼多多服务器
+PDDPure-Settings = type=http-request,pattern=^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com)\/pddpure\/,requires-body=0,timeout=10,engine=webview,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v7.js
+PDDPure-Core = type=http-response,pattern=^https?:\/\/(?:(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/(?:api\/(?:alexa\/(?:homepage\/hub(?:\/[a-z0-9_]+)?|cells\/hub\/v\d+)|philo\/personal\/hub(?:\/[a-z0-9_]+)?|oak\/integration\/render|aristotle\/order_list_v\d+|express\/post\/waybill\/red_packet\/goods_list|brand-hermes-special-api\/widget\/getall|hermes\/(?!index\/report)[a-z_\/]+)|order\/[^?]*|search))(?:\?|$),requires-body=1,max-size=2097152,timeout=8,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v7.js,script-update-interval=86400
+# v13：百亿补贴页（服务端直出网页）按「去广告设置」去掉顶部活动大图、活动卡片横条、商品营销角标
+PDDPure-Subsidy = type=http-response,pattern=^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com)\/brand_activity_subsidy\.html,requires-body=1,max-size=4194304,timeout=8,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v7.js,script-update-interval=86400
-PDDPure-Settings = type=http-request,pattern=^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com)\/pddpure\/,requires-body=0,timeout=10,engine=webview,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v6.js
-PDDPure-Core = type=http-response,pattern=^https?:\/\/(?:(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/(?:api\/(?:alexa\/(?:homepage\/hub(?:\/[a-z0-9_]+)?|cells\/hub\/v\d+)|philo\/personal\/hub(?:\/[a-z0-9_]+)?|oak\/integration\/render|aristotle\/order_list_v\d+|express\/post\/waybill\/red_packet\/goods_list)|order\/[^?]*|search))(?:\?|$),requires-body=1,max-size=2097152,timeout=8,engine={{{脚本引擎}}},argument="保留底栏聊天={{{保留底栏聊天}}}&保留底栏分类={{{保留底栏分类}}}&精简首页顶栏={{{精简首页顶栏}}}&隐藏首页金刚区={{{隐藏首页金刚区}}}&隐藏大促横幅与补贴栏={{{隐藏大促横幅与补贴栏}}}&保留百亿补贴入口={{{保留百亿补贴入口}}}&精简个人中心={{{精简个人中心}}}&去除信息流广告={{{去除信息流广告}}}&隐藏商品页问一问={{{隐藏商品页问一问}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v6.js,script-update-interval=86400
 
 [MITM]
 hostname = %APPEND% api.pinduoduo.com, api.yangkeduo.com, mobile.yangkeduo.com, m.pinduoduo.net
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
成功 204 · 新增 0 · 更新 1 · 无变化 203
下载失败 6 · 写入失败 0 · 格式化失败 4

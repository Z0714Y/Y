## 更新

- 原始 Res/vendor/source/Hey-sayiwanna/PDDPure.sgmodule · 更新成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -1,9 +1,9 @@
 #!name=拼多多去广告与界面极致精简
-#!desc=拼多多去广告与界面精简。v15：去广告设置加了顶部横栏开关（个人中心 → 服务区最后一个「去广告设置」）。
+#!desc=拼多多去广告与界面精简。v16：去广告设置说明改写，补两个长连接 IP（个人中心 → 服务区最后一个「去广告设置」）。
 #!author=Hey-sayiwanna
 #!category=Surge去广告
 #!date=2026-12-10
-#!version=15
+#!version=16
 #!arguments=脚本引擎:jsc
 #!arguments-desc=开关都在拼多多 App 里：个人中心 → 服务区最后一个「去广告设置」。\n脚本引擎：jsc=极速低内存（默认推荐），webview=兼容备用
 
@@ -65,6 +65,9 @@
 AND,((IP-CIDR,111.231.130.223/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
 AND,((IP-CIDR,212.129.232.162/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
 AND,((IP-CIDR,81.69.208.23/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+# v16：移动宽带（Wi-Fi）下刷新首页又出广告时连的长连接服务器（用户反馈，加上后不再失效；逐个 IP）
+AND,((IP-CIDR,49.234.252.81/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,175.24.144.100/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
 # v9：电信网络下的拼多多接入网关（与 api / meta / m.pinduoduo 同一批机器）
 AND,((IP-CIDR,101.226.73.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
 AND,((IP-CIDR,101.226.147.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
@@ -110,8 +113,8 @@
 [Script]
 # 接管拼多多标准版与长辈版首页（/homepage/hub、/elder、/refresh）、底栏/顶栏、个人中心、商品流与订单页净化；百亿补贴页悬浮挂件与弹窗（widget/getall）
 # App 内「去广告设置」页面（个人中心 → 去广告设置），本地生成，不经过拼多多服务器
-PDDPure-Settings = type=http-request,pattern=^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com)\/pddpure\/,requires-body=0,timeout=10,engine=webview,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v11.js
-PDDPure-Core = type=http-response,pattern=^https?:\/\/(?:(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/(?:api\/(?:alexa\/(?:homepage\/hub(?:\/[a-z0-9_]+)?|cells\/hub\/v\d+)|philo\/personal\/hub(?:\/[a-z0-9_]+)?|oak\/integration\/render|aristotle\/order_list_v\d+|express\/post\/waybill\/red_packet\/goods_list|brand-hermes-special-api\/widget\/getall)|order\/[^?]*|search))(?:\?|$),requires-body=1,max-size=2097152,timeout=8,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v11.js,script-update-interval=86400
+PDDPure-Settings = type=http-request,pattern=^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com)\/pddpure\/,requires-body=0,timeout=10,engine=webview,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v13.js
+PDDPure-Core = type=http-response,pattern=^https?:\/\/(?:(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/(?:api\/(?:alexa\/(?:homepage\/hub(?:\/[a-z0-9_]+)?|cells\/hub\/v\d+)|philo\/personal\/hub(?:\/[a-z0-9_]+)?|oak\/integration\/render|aristotle\/order_list_v\d+|express\/post\/waybill\/red_packet\/goods_list|brand-hermes-special-api\/widget\/getall)|order\/[^?]*|search))(?:\?|$),requires-body=1,max-size=2097152,timeout=8,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v13.js,script-update-interval=86400
 
 [MITM]
 hostname = %APPEND% api.pinduoduo.com, api.yangkeduo.com, mobile.yangkeduo.com, m.pinduoduo.net

  ```
  </details>
- 处理 Res/vendor/parsed/Hey-sayiwanna/PDDPure.sgmodule · 更新成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -1,9 +1,9 @@
 #!name=拼多多去广告与界面极致精简
-#!desc=拼多多去广告与界面精简。v15：去广告设置加了顶部横栏开关（个人中心 → 服务区最后一个「去广告设置」）。
+#!desc=拼多多去广告与界面精简。v16：去广告设置说明改写，补两个长连接 IP（个人中心 → 服务区最后一个「去广告设置」）。
 #!author=Hey-sayiwanna
 #!category=Surge去广告
 #!date=2026-12-10
-#!version=15
+#!version=16
 #!arguments=脚本引擎:jsc
 #!arguments-desc=开关都在拼多多 App 里：个人中心 → 服务区最后一个「去广告设置」。\n脚本引擎：jsc=极速低内存（默认推荐），webview=兼容备用
 
@@ -65,6 +65,9 @@
 AND,((IP-CIDR,111.231.130.223/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
 AND,((IP-CIDR,212.129.232.162/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
 AND,((IP-CIDR,81.69.208.23/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+# v16：移动宽带（Wi-Fi）下刷新首页又出广告时连的长连接服务器（用户反馈，加上后不再失效；逐个 IP）
+AND,((IP-CIDR,49.234.252.81/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,175.24.144.100/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
 # v9：电信网络下的拼多多接入网关（与 api / meta / m.pinduoduo 同一批机器）
 AND,((IP-CIDR,101.226.73.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
 AND,((IP-CIDR,101.226.147.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
@@ -110,8 +113,8 @@
 [Script]
 # 接管拼多多标准版与长辈版首页（/homepage/hub、/elder、/refresh）、底栏/顶栏、个人中心、商品流与订单页净化；百亿补贴页悬浮挂件与弹窗（widget/getall）
 # App 内「去广告设置」页面（个人中心 → 去广告设置），本地生成，不经过拼多多服务器
-PDDPure-Settings = type=http-request,pattern=^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com)\/pddpure\/,requires-body=0,timeout=10,engine=webview,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v11.js
-PDDPure-Core = type=http-response,pattern=^https?:\/\/(?:(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/(?:api\/(?:alexa\/(?:homepage\/hub(?:\/[a-z0-9_]+)?|cells\/hub\/v\d+)|philo\/personal\/hub(?:\/[a-z0-9_]+)?|oak\/integration\/render|aristotle\/order_list_v\d+|express\/post\/waybill\/red_packet\/goods_list|brand-hermes-special-api\/widget\/getall)|order\/[^?]*|search))(?:\?|$),requires-body=1,max-size=2097152,timeout=8,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v11.js,script-update-interval=86400
+PDDPure-Settings = type=http-request,pattern=^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com)\/pddpure\/,requires-body=0,timeout=10,engine=webview,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v13.js
+PDDPure-Core = type=http-response,pattern=^https?:\/\/(?:(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/(?:api\/(?:alexa\/(?:homepage\/hub(?:\/[a-z0-9_]+)?|cells\/hub\/v\d+)|philo\/personal\/hub(?:\/[a-z0-9_]+)?|oak\/integration\/render|aristotle\/order_list_v\d+|express\/post\/waybill\/red_packet\/goods_list|brand-hermes-special-api\/widget\/getall)|order\/[^?]*|search))(?:\?|$),requires-body=1,max-size=2097152,timeout=8,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v13.js,script-update-interval=86400
 
 [MITM]
 hostname = %APPEND% api.pinduoduo.com, api.yangkeduo.com, mobile.yangkeduo.com, m.pinduoduo.net

  ```
  </details>
- 原始 Res/vendor/source/Hey-sayiwanna/PDDPure.v11.js · 删除成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -1,493 +0,0 @@
-// PDDPure.v11.js — 拼多多去广告与底栏/首页(含长辈版)/个人中心极致精简脚本 (Hey-sayiwanna)
-// v11：去广告设置加「顶部横栏」开关（搜索框下面「限时秒杀 · 9块9特卖…」那一排图标，即 icon_set / slide_icon_set / icon_fold_zone，默认不显示）；
-//      「百亿补贴」横栏开关照旧。v9、v10 的「多多买菜」开关没用（买菜只是这排图标里的一个），已撤掉
-// v8：去掉百亿补贴页的三个开关（页面保持原样），惊喜券悬浮挂件和弹窗照旧去掉
-// v7：百亿补贴页三个开关（顶部活动大图、活动卡片横条、商品营销角标，默认都不显示），惊喜券悬浮挂件与页面弹窗直接去掉；
-//     首页顶部分类栏、商品页「问一问」搬进 App 内「去广告设置」，其余开关固定为原默认值，不再读模块 / 插件参数（Loon 各版本参数写法不一，容易拨了没反应）
-// v6：修好「去广告设置」打不开：拼多多会把站内网页统一换到 m.pinduoduo.net 打开（抓包证实，原地址 mobile.yangkeduo.com 被换掉后由服务器 302 到错误页），入口和拦截地址都改成 m.pinduoduo.net
-// v5：新增 App 内「去广告设置」（个人中心 → 服务区最后一个），目前一个开关：首页顶部「百亿补贴」横栏（默认不显示）；页面里写明拼多多按 IP 拦截、广告复发请到仓库 Issues 上报
-// v4：适配拼多多 8.34.0 首页横向滑动金刚区（slide_icon_set）与老用户专区/拼小圈开关（old_user_zone*、timeline_visible），支持 H5 WebView 代理前缀（/proxy/api/），兼容 Surge / Egern / Loon / Quantumult X
-// v3（含 Loon 兼容）：新增 Loon 插件（PDDPure.plugin）原生兼容：支持 Loon 的对象型 $argument（含布尔开关与中文单选下拉项）及请求阶段本地秒回
-// v3：去掉个人中心底部「优惠券即将过期」红包横幅（personal_banner）；商品页右下角「问一问」AI 按钮可选隐藏（默认保留）；
-//     商品页没有要删的内容时不解析、不重写（大响应更快）；同一份脚本兼容 Quantumult X（PDDPure.qx.conf），Surge 下其余行为不变
-(() => {
-  const url = (typeof $request !== "undefined" && $request && $request.url) || "";
-  const IS_QX = typeof $task !== "undefined" || (typeof $prefs !== "undefined" && typeof $persistentStore === "undefined");
-  // v5：App 内「去广告设置」
-  const SET_KEY = "PDDPure_settings";
-  const SET_URL = "https://m.pinduoduo.net/pddpure/settings.html";  // 拼多多会把站内网页统一换到 m.pinduoduo.net 打开
-  const SET_ICON = "https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/pddpure-settings.png";
-  const REPO_URL = "https://github.com/Hey-sayiwanna/Surge-Modules";
-  const rStore = (k) => { try { return IS_QX ? $prefs.valueForKey(k) : $persistentStore.read(k); } catch (_) { return null; } };
-  const wStore = (v, k) => { try { return IS_QX ? $prefs.setValueForKey(v, k) : $persistentStore.write(v, k); } catch (_) { return false; } };
-  const getCfg = () => { try { const o = JSON.parse(rStore(SET_KEY) || "{}"); return o && typeof o === "object" ? o : {}; } catch (_) { return {}; } };
-  // 所有开关的默认值（show_* 为 true = 显示）
-  const DEFAULTS = { show_icons: false, show_subsidy: false, top_opts: 2, show_ai: true };
-  const normCfg = (o) => {
-    o = o && typeof o === "object" ? o : {};
-    const t = Number(o.top_opts);
-    return {
-      show_icons: o.show_icons === true,
-      show_subsidy: o.show_subsidy === true,
-      top_opts: t === 0 || t === 1 || t === 2 ? t : DEFAULTS.top_opts,
-      show_ai: o.show_ai !== false
-    };
-  };
-  const cfg = normCfg(getCfg());
-
-  // 0. 请求阶段：Quantumult X 没有 Map Local，这几个需要特定内容的本地应答由脚本直接给出（内容与 Surge 版 Map Local 一致）
-  if (typeof $response === "undefined") {
-    if (/^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com|mobile\.pinduoduo\.com)\/pddpure\//.test(url)) return settingsPage();
-    const LOCAL = [
-      [/\/api\/growth\/nagato\/app\/index\/gather(?:\?|$)/, '{"newer_index_banner":{"valid_data":false},"push_banner":{"valid_data":false}}'],
-      [/\/api\/light\/live_tab\/query\/live_red_dot(?:\?|$)/, '{"success":true,"error_code":1000000,"result":{"red_dot_result_list":[]}}'],
-      [/\/api\/(?:aquarius|flow)\/hungary\/(?:window\/)?global\//, '{"result":{"list":[]},"list":[]}'],
-      [/\/api\/(?:oak\/integration\/render\/banner_popup|goods_detail_lego_pages\/get_config\/banner_popup)(?:\?|$)/, '{}']
-    ];
-    for (const [re, b] of LOCAL) {
-      if (re.test(url)) {
-        const headers = { "Content-Type": "application/json" };
-        return IS_QX
-          ? $done({ status: "HTTP/1.1 200 OK", headers, body: b })
-          : $done({ response: { status: 200, headers, body: b } });
-      }
-    }
-    return $done({});
-  }
-  if (!$response || typeof $response.body !== "string" || $response.body.length < 2) {
-    return $done({});
-  }
-  const rawBody = $response.body;
-
-  // 1. 开关：全部来自 App 内「去广告设置」（v7 起不再读模块 / 插件参数，Surge、Loon 一样）
-  const args = {
-    keep_chat: 1,
-    keep_cat_tab: 0,
-    clean_top_opts: cfg.top_opts,
-    hide_icon_set: cfg.show_icons ? 0 : 1,
-    hide_banners: 1,
-    keep_subsidy: cfg.show_subsidy ? 1 : 0,
-    clean_personal: 1,
-    clean_feed_ad: 1,
-    hide_ai: cfg.show_ai ? 0 : 1
-  };
-
-  // 2. 词法级 64 位长整数无损 JSON 解析与序列化（先跳过双引号字符串字面量，防止误改内嵌字符串中的长数字导致 JSON.parse 失败）
-  const JSON_TOKEN_BIGINT_RE = /"(?:\\.|[^"\\])*"|(-?\d{16,})(?!\s*[.eE\d])/g;
-  const BIGINT_UNQUOTE_RE = /"__PDD_BI_(-?\d{16,})__"/g;
-  function parseSafe(str) {
-    const safeStr = str.replace(JSON_TOKEN_BIGINT_RE, (match, num) => (num ? `"__PDD_BI_${num}__"` : match));
-    return JSON.parse(safeStr);
-  }
-  function stringifySafe(obj) {
-    return JSON.stringify(obj).replace(BIGINT_UNQUOTE_RE, "$1");
-  }
-
-  function cleanLinkPage(link) {
-    return String(link || "").split("?")[0].split("#")[0].replace(/^\/+/, "");
-  }
-
-  try {
-    // v7：百亿补贴页的悬浮挂件（「低至5折 惊喜券」）、页面弹窗、退出挽留弹窗、底部条，一律去掉（服务器本来也常常回空）
-    if (url.includes("/api/brand-hermes-special-api/widget/getall")) {
-      const w = parseSafe(rawBody);
-      let hit = false;
-      if (w && w.result && typeof w.result === "object" && !Array.isArray(w.result)) {
-        for (const k of Object.keys(w.result)) {
-          // float_widgets 等挂件、弹窗、底部条；其它（如 external-data 的数据）不动
-          if (/widget|pop|float|bar|notify|atmosphere|group/i.test(k)) { delete w.result[k]; hit = true; }
-        }
-      }
-      return $done(hit ? { body: stringifySafe(w) } : {});
-    }
-    // 快递包裹红包推广秒空
-    if (url.includes("/waybill/red_packet/goods_list")) {
-      return $done({ body: rawBody.replace(/"list"\s*:\s*\[[\s\S]*\]/, '"list":[]') });
-    }
-
-    // 首页与分类瀑布流 (/api/alexa/cells/hub/v3) 极速直通预检：
-    // 拼多多首页 80%~90% 正常商品均带有内部归因字段 item.data.ad（无广告角标 need_ad_logo=false），
-    // 若误删会导致每次下拉刷新只剩 1~2 个历史常购商品、offset 错位卡死在「正在加载中」。
-    // 这里仅在存在显式广告角标 (need_ad_logo:true) 或非商品横幅卡片时才介入过滤，其余正常商品流 0ms 原样直通！
-    if (url.includes("/api/alexa/cells/hub/")) {
-      if (!args.clean_feed_ad) return $done({});
-      if (!rawBody.includes('"need_ad_logo":true') && !rawBody.includes('"card_type"')) {
-        const quickObj = parseSafe(rawBody);
-        const gl = quickObj && quickObj.data && quickObj.data.goods_list;
-        if (!Array.isArray(gl)) return $done({});
-        const hasNonGoodsBanner = gl.some(
-          (it) => !it || (it.type !== undefined && it.type !== 0 && !(it.data && it.data.goods_id))
-        );
-        if (!hasNonGoodsBanner) return $done({});
-        quickObj.data.goods_list = gl.filter(
-          (it) => it && (it.type === undefined || it.type === 0 || Boolean(it.data && it.data.goods_id))
-        );
-        return $done({ body: stringifySafe(quickObj) });
-      }
-    }
-
-    // 商品详情页响应动辄几百 KB：没有要删的字段时直接放行，不解析、不重写
-    if (url.includes("/api/oak/integration/render")) {
-      const needAi = args.hide_ai && rawBody.includes('"ai_entrance"');
-      if (!needAi && !/"(?:bottom_section_list|bottom_section|float_info)"/.test(rawBody)) return $done({});
-    }
-
-    const obj = parseSafe(rawBody);
-    if (!obj || typeof obj !== "object") return $done({});
-    let modified = false;
-
-    // 3. 首页核心布局与底栏/顶栏配置（同时覆盖标准版 /homepage/hub、长辈版 /homepage/hub/elder 与局部刷新 /homepage/hub/refresh）
-    if (url.includes("/api/alexa/homepage/hub")) {
-      const res = obj.result || obj;
-      if (res && typeof res === "object") {
-        // (a) 底栏精简：剔除「多多视频」「12.12点我领券」「多多买菜」等冗余项，清除大促底栏换皮与动图角标
-        const allowedLinks = new Set(["index.html", "personal.html"]);
-        if (args.keep_chat) allowedLinks.add("chat_list.html");
-        if (args.keep_cat_tab) allowedLinks.add("classification.html");
-
-        for (const tabKey of ["bottom_tabs", "buffer_bottom_tabs"]) {
-          if (Array.isArray(res[tabKey])) {
-            const nextTabs = res[tabKey]
-              .filter((t) => t && allowedLinks.has(cleanLinkPage(t.link)))
-              .map((t) => {
-                const copy = Object.assign({}, t);
-                copy.gif_image = "";
-                copy.gif_image_selected = "";
-                delete copy.badge;
-                delete copy.red_spot;
-                delete copy.corner_flag;
-                return copy;
-              });
-            if (nextTabs.length >= 2) {
-              res[tabKey] = nextTabs;
-              modified = true;
-            }
-          }
-        }
-
-        // 清除底栏与顶栏大促皮肤
-        for (const skinKey of ["bottom_skin", "selected_bottom_skin", "top_skin", "icon_set_skin", "home_screen_skin"]) {
-          if (skinKey in res) {
-            delete res[skinKey];
-            modified = true;
-          }
-        }
-        res.is_default_skin = true;
-
-        // (b) 首页顶部分类标签净化（默认 clean_top_opts=2：保留清爽纯文字分类、剥离花哨大促图片图标；设为 1 则仅留「推荐」）
-        if (Array.isArray(res.all_top_opts)) {
-          if (args.clean_top_opts === 1) {
-            const onlyRec = res.all_top_opts.filter(
-              (o) => o && (o.tab_id === 1 || o.id === 0 || o.opt_name === "推荐" || cleanLinkPage(o.url) === "index.html")
-            );
-            if (onlyRec.length > 0) {
-              for (const item of onlyRec) {
-                delete item.image;
-                delete item.selected_image;
-                delete item.width;
-                delete item.height;
-              }
-              res.all_top_opts = onlyRec;
-              res.preload_top_tab_id_list = [];
-              res.top_opt_preload_num = 0;
-              modified = true;
-            }
-          } else if (args.clean_top_opts === 2) {
-            for (const item of res.all_top_opts) {
-              if (item && typeof item === "object") {
-                if ("image" in item || "selected_image" in item) {
-                  delete item.image;
-                  delete item.selected_image;
-                  delete item.width;
-                  delete item.height;
-                  modified = true;
-                }
-              }
-            }
-          }
-        }
-
-        // (c) 首页中部十宫格与 8.34.0 横滑金刚区去除（icon_set / slide_icon_set / icon_fold_zone）
-        if (args.hide_icon_set) {
-          for (const ik of ["icon_set", "slide_icon_set", "icon_fold_zone"]) {
-            if (ik in res) { delete res[ik]; modified = true; }
-          }
-        }
-
-        // (d) 彻底去除首页顶部「多多买菜（明天达）」「百亿补贴（大牌正品）」双横卡、双12大促横幅、新人专区与搜索框预填广告词
-        if (args.hide_banners) {
-          res.carousel_banner_visible = false;
-          if (res.template_ext && typeof res.template_ext === "object" && res.template_ext.is_show_mc) {
-            res.template_ext.is_show_mc = false;
-            modified = true;
-          }
-          if (res.timeline_visible) {
-            res.timeline_visible = false;
-            modified = true;
-          }
-          for (const directKey of [
-            "recommend_fresh_info",
-            "recommend_fresh_info_lite",
-            "irregular_banner",
-            "irregular_banner_dy",
-            "new_user_zone",
-            "new_user_zone_dy",
-            "new_user_zone_v2",
-            "old_user_zone",
-            "old_user_zone_dy",
-            "old_user_zone_v2",
-            "ad_module",
-            "timeline"
-          ]) {
-            if (directKey in res) {
-              delete res[directKey];
-              modified = true;
-            }
-          }
-          if (!args.keep_subsidy) {
-            for (const subKey of ["billion_subsidy_entrance", "billion_subsidy_entrance_dy", "billion_subsidy_entrance_lite"]) {
-              if (subKey in res) {
-                delete res[subKey];
-                modified = true;
-              }
-            }
-          }
-          if (res.dy_module && typeof res.dy_module === "object") {
-            for (const dk of Object.keys(res.dy_module)) {
-              if (args.keep_subsidy && dk.includes("billion_subsidy")) continue;
-              delete res.dy_module[dk];
-              modified = true;
-            }
-          }
-          if (Array.isArray(res.module_order)) {
-            const dropModules = new Set([
-              "irregular_banner_dy",
-              "irregular_banner",
-              "new_user_zone",
-              "new_user_zone_dy",
-              "new_user_zone_v2",
-              "old_user_zone",
-              "old_user_zone_dy",
-              "old_user_zone_v2",
-              "ad_module",
-              "jiyun_entrance",
-              "community_goods",
-              "timeline",
-              "recommend_fresh_info",
-              "recommend_fresh_info_lite",
-              "fresh_info",
-              "maicai_entrance"
-            ]);
-            if (args.hide_icon_set) {
-              dropModules.add("icon_set");
-              dropModules.add("slide_icon_set");
-              dropModules.add("icon_fold_zone");
-            }
-            if (!args.keep_subsidy) {
-              dropModules.add("billion_subsidy_entrance");
-              dropModules.add("billion_subsidy_entrance_dy");
-              dropModules.add("billion_subsidy_entrance_lite");
-            }
-            const beforeLen = res.module_order.length;
-            res.module_order = res.module_order.filter((m) => {
-              if (!m || !m.module_name) return false;
-              const mn = String(m.module_name);
-              if (dropModules.has(mn)) return false;
-              if (mn.includes("fresh_info") || mn.includes("maicai")) return false;
-              if (!args.keep_subsidy && mn.includes("billion_subsidy")) return false;
-              return true;
-            });
-            if (res.module_order.length !== beforeLen) modified = true;
-          }
-          if (res.search_bar_hot_query && typeof res.search_bar_hot_query === "object") {
-            res.search_bar_hot_query.hotqs = [];
-            res.search_bar_hot_query.items = [];
-            delete res.search_bar_hot_query.shade;
-            res.search_bar_hot_query.title = "搜索商品";
-            modified = true;
-          }
-        }
-      }
-    }
-
-    // 4. 首页信息流瀑布流精准去显式广告卡（保留所有正常商品，确保下拉刷新与翻页 100% 顺畅）
-    else if (url.includes("/api/alexa/cells/hub/")) {
-      if (args.clean_feed_ad && obj.data && Array.isArray(obj.data.goods_list)) {
-        const before = obj.data.goods_list.length;
-        obj.data.goods_list = obj.data.goods_list.filter((item) => {
-          if (!item) return false;
-          const d = item.data || {};
-          if (item.need_ad_logo === true || d.need_ad_logo === true) return false;
-          if (item.type !== undefined && item.type !== 0 && !d.goods_id) return false;
-          if (item.card_type && item.card_type !== "goods" && /ad|banner|subject|marketing/i.test(String(item.card_type))) return false;
-          return true;
-        });
-        if (obj.data.goods_list.length !== before) modified = true;
-      } else {
-        return $done({});
-      }
-    }
-
-    // 5. 个人中心精简 (/api/philo/personal/hub 及 /elder)
-    else if (url.includes("/api/philo/personal/hub")) {
-      if (args.clean_personal) {
-        for (const k of [
-          "monthly_card_entrance", "personal_center_style_v2_vo",
-          "activity_section", "floating_window", "marketing_banner_vo",
-          "irregular_banner", "new_user_zone", "recommend_header",
-          "personal_banner"
-        ]) {
-          if (k in obj) { delete obj[k]; modified = true; }
-          if (obj.result && k in obj.result) { delete obj.result[k]; modified = true; }
-        }
-        const target = obj.result || obj;
-        if (target.icon_set && typeof target.icon_set === "object") {
-          if ("icons" in target.icon_set) {
-            delete target.icon_set.icons;
-            modified = true;
-          }
-          if ("service_section" in target.icon_set) {
-            delete target.icon_set.service_section;
-            modified = true;
-          }
-          if (Array.isArray(target.icon_set.top_personal_icons) && target.icon_set.top_personal_icons.length > 0) {
-            const junkNames = /(果园|牧场|视频|消消乐|短剧|火车票|买菜|抽奖|领现金|省钱月卡|大转盘|免单)/;
-            target.icon_set.top_personal_icons = target.icon_set.top_personal_icons
-              .filter((ic) => ic && !junkNames.test(String(ic.title || ic.name || "")))
-              .map((ic) => {
-                const copy = Object.assign({}, ic);
-                delete copy.red_spot;
-                delete copy.corner_flag;
-                delete copy.sub_title;
-                delete copy.badge;
-                return copy;
-              });
-            modified = true;
-          }
-        }
-        if (target.order_section && typeof target.order_section === "object") {
-          for (const ok of ["banner", "order_banner", "promotion_banner", "marketing_tip", "foot_banner"]) {
-            if (ok in target.order_section) {
-              delete target.order_section[ok];
-              modified = true;
-            }
-          }
-        }
-      }
-      // v5：服务区（专属客服 / 收货地址 / 设置）最后加一个「去广告设置」
-      const pt = obj.result || obj;
-      if (pt.icon_set && Array.isArray(pt.icon_set.third_personal_icons) &&
-          !pt.icon_set.third_personal_icons.some((ic) => ic && ic.app_name === "pddpure_settings")) {
-        pt.icon_set.third_personal_icons.push({
-          title: "去广告设置", image: SET_ICON, link: SET_URL, log_sn: 99981, app_name: "pddpure_settings"
-        });
-        modified = true;
-      }
-    }
-
-    // 6. 商品详情页、搜索页与订单列表去冗余推荐
-    else if (url.includes("/api/oak/integration/render")) {
-      if ("bottom_section_list" in obj) { delete obj.bottom_section_list; modified = true; }
-      if (obj.ui && typeof obj.ui === "object") {
-        if ("bottom_section" in obj.ui) { delete obj.ui.bottom_section; modified = true; }
-        if (obj.ui.live_section && "float_info" in obj.ui.live_section) {
-          delete obj.ui.live_section.float_info;
-          modified = true;
-        }
-      }
-      // 商品页右下角「问一问」AI 助手按钮（及顶栏 / 浮层入口），参数开启才去掉
-      if (args.hide_ai && obj.control && typeof obj.control === "object" && "ai_entrance" in obj.control) {
-        delete obj.control.ai_entrance;
-        obj.control.ai_assistant_enable = false;
-        modified = true;
-      }
-    } else if (url.includes("/api/aristotle/order_list_v")) {
-      if (Array.isArray(obj.orders)) {
-        for (const ord of obj.orders) {
-          if (ord && Array.isArray(ord.order_buttons)) {
-            for (const btn of ord.order_buttons) {
-              if (btn && "order_growth_tip" in btn) {
-                delete btn.order_growth_tip;
-                modified = true;
-              }
-            }
-          }
-        }
-      }
-    } else if (url.includes("/order/")) {
-      if ("marketing_banner_vo" in obj) { delete obj.marketing_banner_vo; modified = true; }
-      if (obj.shipping && "banner_above_recommend" in obj.shipping) {
-        delete obj.shipping.banner_above_recommend;
-        modified = true;
-      }
-    } else if (/\/search(?:\?|$)/.test(url)) {
-      if ("expansion" in obj) { delete obj.expansion; modified = true; }
-    }
-
-    return $done(modified ? { body: stringifySafe(obj) } : {});
-  } catch (_) {
-    return $done({});
-  }
-  // v5：App 内「去广告设置」页面（请求阶段本地应答，不经过拼多多服务器）
-  function settingsPage() {
-    const reply = (status, type, body) => {
-      const headers = { "Content-Type": type, "Cache-Control": "no-store" };
-      return IS_QX
-        ? $done({ status: "HTTP/1.1 " + status + " OK", headers, body })
-        : $done({ response: { status, headers, body } });
-    };
-    if (/\/pddpure\/reset/.test(url)) {
-      wStore("", SET_KEY);
-      return reply(200, "application/json; charset=utf-8", '{"ok":true}');
-    }
-    if (/\/pddpure\/save/.test(url)) {
-      const m = url.match(/[?&]d=([^&#]+)/);
-      let inc = {};
-      try { inc = JSON.parse(decodeURIComponent((m && m[1]) || "") || "{}"); } catch (_) { return reply(400, "application/json; charset=utf-8", '{"ok":false}'); }
-      wStore(JSON.stringify(normCfg(inc)), SET_KEY);
-      return reply(200, "application/json; charset=utf-8", '{"ok":true}');
-    }
-    const D = JSON.stringify(cfg);
-    const DF = JSON.stringify(DEFAULTS);
-    const issues = REPO_URL + "/issues";
-    const sw = (key, title, desc) => '<div class="row" data-k="' + key + '"><div><span>' + title + '</span><small>' + desc + '</small></div><div class="sw"></div></div>';
-    const html = '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,maximum-scale=1,user-scalable=no,viewport-fit=cover"><title>去广告设置</title><style>' +
-      ':root{--bg:#f2f2f7;--card:#fff;--fg:#1c1c1e;--sub:#8e8e93;--line:#e5e5ea;--seg:#e3e3e8;--segon:#fff;--acc:#e02e24}' +
-      '@media(prefers-color-scheme:dark){:root{--bg:#000;--card:#1c1c1e;--fg:#f2f2f7;--sub:#98989f;--line:#38383a;--seg:#2c2c2e;--segon:#636366}}' +
-      '*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}body{margin:0;background:var(--bg);color:var(--fg);font:16px -apple-system,"PingFang SC",sans-serif;padding:12px 16px calc(96px + env(safe-area-inset-bottom))}' +
-      '.sec{font-size:13px;color:var(--sub);margin:18px 4px 8px}.sec:first-child{margin-top:6px}.card{background:var(--card);border-radius:12px;overflow:hidden}' +
-      '.row{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:13px 16px}.row+.row,.row+.blk,.blk+.row{border-top:.5px solid var(--line)}.row span,.blk span{font-size:15px}.row small,.blk small{display:block;font-size:12px;color:var(--sub);margin-top:3px;line-height:1.4}' +
-      '.sw{position:relative;flex:none;width:51px;height:31px;border-radius:16px;background:var(--line);transition:background .2s}.sw:after{content:"";position:absolute;top:2px;left:2px;width:27px;height:27px;border-radius:50%;background:#fff;box-shadow:0 2px 4px rgba(0,0,0,.2);transition:transform .2s}.on .sw{background:#34c759}.on .sw:after{transform:translateX(20px)}' +
-      '.blk{padding:13px 16px}.seg{display:flex;margin-top:10px;padding:2px;border-radius:9px;background:var(--seg)}.seg button{flex:1;height:32px;border:0;border-radius:7px;background:transparent;color:var(--fg);font-size:13px;white-space:nowrap}.seg button.on{background:var(--segon);font-weight:600;box-shadow:0 1px 3px rgba(0,0,0,.12)}' +
-      '.tip{padding:13px 16px;font-size:14px;line-height:1.6}.tip a{color:var(--acc);word-break:break-all}.tip button{margin-top:10px;height:32px;padding:0 12px;border-radius:8px;border:1px solid var(--line);background:transparent;color:var(--fg);font-size:13px}' +
-      '.note{font-size:12px;color:var(--sub);margin:10px 4px;line-height:1.5}#toast{position:fixed;left:50%;top:42%;transform:translateX(-50%);background:rgba(0,0,0,.82);color:#fff;padding:10px 18px;border-radius:10px;font-size:14px;display:none;z-index:99;white-space:nowrap}' +
-      '.bar{position:fixed;left:0;right:0;bottom:0;display:flex;gap:10px;padding:10px 16px calc(10px + env(safe-area-inset-bottom));background:var(--bg);border-top:.5px solid var(--line)}' +
-      '.bar button{flex:1;height:46px;border:0;border-radius:12px;font-size:16px;font-weight:600}.save{background:var(--acc);color:#fff}.reset{background:var(--card);color:var(--fg)}' +
-      '</style></head><body>' +
-      '<div class="sec">首页</div><div class="card">' +
-      sw("show_icons", "顶部横栏", "搜索框下面「限时秒杀 · 9块9特卖 …」那一排图标。打开：显示；关闭（默认）：不显示") +
-      sw("show_subsidy", "「百亿补贴」专区", "横栏下面「百亿补贴 · 官方补贴 100%正品」那一块商品。打开：显示；关闭（默认）：不显示") +
-      '<div class="blk"><span>顶部分类栏</span><small>「推荐 · 食品 · 水果 · 女装」那一排</small><div class="seg" id="topSeg"><button type="button" data-v="2">去掉图标（默认）</button><button type="button" data-v="1">只留推荐</button><button type="button" data-v="0">原样</button></div></div>' +
-      '</div>' +
-      '<div class="sec">商品页</div><div class="card">' +
-      sw("show_ai", "右下角「问一问」按钮", "打开（默认）：显示 AI 助手按钮；关闭：不显示") +
-      '</div>' +
-      '<div class="sec">广告又出现了？</div><div class="card"><div class="tip">拼多多的广告有一部分走自己的加密长连接，本模块目前是<b>按 IP 拦截</b>的。如果又出现广告，请配合 AI 查一下没被拦住的加密连接（IP 或域名），写明用的是 Wi-Fi 还是流量、哪家运营商，上报到仓库的 Issues 栏：<br><a href="' + issues + '">' + issues + '</a><br>仓库地址：<a href="' + REPO_URL + '">' + REPO_URL + '</a><br><button type="button" id="copy">复制 Issues 地址</button></div></div>' +
-      '<div class="note">保存后把拼多多从后台划掉重新打开生效。Surge、Loon 都只认这一页的开关，模块 / 插件里不用再设参数。</div>' +
-      '<div class="bar"><button type="button" class="reset" id="reset">恢复默认</button><button type="button" class="save" id="save">保存</button></div><div id="toast"></div>' +
-      '<script>var S=' + D + ',DF=' + DF + ';' +
-      'var rows=document.querySelectorAll(".row[data-k]"),segs=document.querySelectorAll("#topSeg button");' +
-      'function r(){for(var i=0;i<rows.length;i++){rows[i].className=S[rows[i].getAttribute("data-k")]?"row on":"row"}for(var j=0;j<segs.length;j++){segs[j].className=String(S.top_opts)===segs[j].getAttribute("data-v")?"on":""}}' +
-      'for(var i=0;i<rows.length;i++){rows[i].onclick=function(){var k=this.getAttribute("data-k");S[k]=!S[k];r()}}' +
-      'for(var j=0;j<segs.length;j++){segs[j].onclick=function(){S.top_opts=Number(this.getAttribute("data-v"));r()}}r();' +
-      'function toast(m){var t=document.getElementById("toast");t.textContent=m;t.style.display="block";setTimeout(function(){t.style.display="none"},1700)}' +
-      'function req(u,cb){try{var x=new XMLHttpRequest();x.open("GET",u,true);x.timeout=8000;x.onload=function(){var j=null;try{j=JSON.parse(x.responseText)}catch(e){}cb(j)};x.onerror=x.ontimeout=function(){cb(null)};x.send()}catch(e){cb(null)}}' +
-      'document.getElementById("save").onclick=function(){req("/pddpure/save?d="+encodeURIComponent(JSON.stringify(S))+"&t="+Date.now(),function(j){toast(j&&j.ok?"已保存，重开拼多多生效":"保存失败：代理软件没接管这个页面")})};' +
-      'var armed=0;document.getElementById("reset").onclick=function(){var b=this;if(!armed){armed=1;b.textContent="再点一次确认";setTimeout(function(){armed=0;b.textContent="恢复默认"},2500);return}' +
-      'req("/pddpure/reset?t="+Date.now(),function(j){toast(j&&j.ok?"已恢复默认":"恢复失败：代理软件没接管这个页面");if(j&&j.ok){S=JSON.parse(JSON.stringify(DF));r()}})};' +
-      'document.getElementById("copy").onclick=function(){var u="' + issues + '";function ok(){toast("已复制")}function fb(){var ta=document.createElement("textarea");ta.value=u;document.body.appendChild(ta);ta.select();try{document.execCommand("copy");ok()}catch(e){toast("复制失败，长按上面的地址复制")}document.body.removeChild(ta)}' +
-      'if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(u).then(ok,fb)}else fb()};' +
-      '</script></body></html>';
-    return reply(200, "text/html; charset=utf-8", html);
-  }
-})();

  ```
  </details>
- 处理 Res/vendor/parsed/Hey-sayiwanna/PDDPure.v11.js · 删除成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -1,699 +0,0 @@
-// PDDPure.v11.js — 拼多多去广告与底栏/首页(含长辈版)/个人中心极致精简脚本 (Hey-sayiwanna)
-// v11：去广告设置加「顶部横栏」开关（搜索框下面「限时秒杀 · 9块9特卖…」那一排图标，即 icon_set / slide_icon_set / icon_fold_zone，默认不显示）；
-//      「百亿补贴」横栏开关照旧。v9、v10 的「多多买菜」开关没用（买菜只是这排图标里的一个），已撤掉
-// v8：去掉百亿补贴页的三个开关（页面保持原样），惊喜券悬浮挂件和弹窗照旧去掉
-// v7：百亿补贴页三个开关（顶部活动大图、活动卡片横条、商品营销角标，默认都不显示），惊喜券悬浮挂件与页面弹窗直接去掉；
-//     首页顶部分类栏、商品页「问一问」搬进 App 内「去广告设置」，其余开关固定为原默认值，不再读模块 / 插件参数（Loon 各版本参数写法不一，容易拨了没反应）
-// v6：修好「去广告设置」打不开：拼多多会把站内网页统一换到 m.pinduoduo.net 打开（抓包证实，原地址 mobile.yangkeduo.com 被换掉后由服务器 302 到错误页），入口和拦截地址都改成 m.pinduoduo.net
-// v5：新增 App 内「去广告设置」（个人中心 → 服务区最后一个），目前一个开关：首页顶部「百亿补贴」横栏（默认不显示）；页面里写明拼多多按 IP 拦截、广告复发请到仓库 Issues 上报
-// v4：适配拼多多 8.34.0 首页横向滑动金刚区（slide_icon_set）与老用户专区/拼小圈开关（old_user_zone*、timeline_visible），支持 H5 WebView 代理前缀（/proxy/api/），兼容 Surge / Egern / Loon / Quantumult X
-// v3（含 Loon 兼容）：新增 Loon 插件（PDDPure.plugin）原生兼容：支持 Loon 的对象型 $argument（含布尔开关与中文单选下拉项）及请求阶段本地秒回
-// v3：去掉个人中心底部「优惠券即将过期」红包横幅（personal_banner）；商品页右下角「问一问」AI 按钮可选隐藏（默认保留）；
-//     商品页没有要删的内容时不解析、不重写（大响应更快）；同一份脚本兼容 Quantumult X（PDDPure.qx.conf），Surge 下其余行为不变
-(() => {
-  const url =
-    (typeof $request !== "undefined" && $request && $request.url) || "";
-  const IS_QX =
-    typeof $task !== "undefined" ||
-    (typeof $prefs !== "undefined" && typeof $persistentStore === "undefined");
-  // v5：App 内「去广告设置」
-  const SET_KEY = "PDDPure_settings";
-  const SET_URL = "https://m.pinduoduo.net/pddpure/settings.html"; // 拼多多会把站内网页统一换到 m.pinduoduo.net 打开
-  const SET_ICON =
-    "https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/pddpure-settings.png";
-  const REPO_URL = "https://github.com/Hey-sayiwanna/Surge-Modules";
-  const rStore = (k) => {
-    try {
-      return IS_QX ? $prefs.valueForKey(k) : $persistentStore.read(k);
-    } catch (_) {
-      return null;
-    }
-  };
-  const wStore = (v, k) => {
-    try {
-      return IS_QX ? $prefs.setValueForKey(v, k) : $persistentStore.write(v, k);
-    } catch (_) {
-      return false;
-    }
-  };
-  const getCfg = () => {
-    try {
-      const o = JSON.parse(rStore(SET_KEY) || "{}");
-      return o && typeof o === "object" ? o : {};
-    } catch (_) {
-      return {};
-    }
-  };
-  // 所有开关的默认值（show_* 为 true = 显示）
-  const DEFAULTS = {
-    show_icons: false,
-    show_subsidy: false,
-    top_opts: 2,
-    show_ai: true
-  };
-  const normCfg = (o) => {
-    o = o && typeof o === "object" ? o : {};
-    const t = Number(o.top_opts);
-    return {
-      show_icons: o.show_icons === true,
-      show_subsidy: o.show_subsidy === true,
-      top_opts: t === 0 || t === 1 || t === 2 ? t : DEFAULTS.top_opts,
-      show_ai: o.show_ai !== false
-    };
-  };
-  const cfg = normCfg(getCfg());
-
-  // 0. 请求阶段：Quantumult X 没有 Map Local，这几个需要特定内容的本地应答由脚本直接给出（内容与 Surge 版 Map Local 一致）
-  if (typeof $response === "undefined") {
-    if (
-      /^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com|mobile\.pinduoduo\.com)\/pddpure\//.test(
-        url
-      )
-    )
-      return settingsPage();
-    const LOCAL = [
-      [
-        /\/api\/growth\/nagato\/app\/index\/gather(?:\?|$)/,
-        '{"newer_index_banner":{"valid_data":false},"push_banner":{"valid_data":false}}'
-      ],
-      [
-        /\/api\/light\/live_tab\/query\/live_red_dot(?:\?|$)/,
-        '{"success":true,"error_code":1000000,"result":{"red_dot_result_list":[]}}'
-      ],
-      [
-        /\/api\/(?:aquarius|flow)\/hungary\/(?:window\/)?global\//,
-        '{"result":{"list":[]},"list":[]}'
-      ],
-      [
-        /\/api\/(?:oak\/integration\/render\/banner_popup|goods_detail_lego_pages\/get_config\/banner_popup)(?:\?|$)/,
-        "{}"
-      ]
-    ];
-    for (const [re, b] of LOCAL) {
-      if (re.test(url)) {
-        const headers = { "Content-Type": "application/json" };
-        return IS_QX
-          ? $done({ status: "HTTP/1.1 200 OK", headers, body: b })
-          : $done({ response: { status: 200, headers, body: b } });
-      }
-    }
-    return $done({});
-  }
-  if (
-    !$response ||
-    typeof $response.body !== "string" ||
-    $response.body.length < 2
-  ) {
-    return $done({});
-  }
-  const rawBody = $response.body;
-
-  // 1. 开关：全部来自 App 内「去广告设置」（v7 起不再读模块 / 插件参数，Surge、Loon 一样）
-  const args = {
-    keep_chat: 1,
-    keep_cat_tab: 0,
-    clean_top_opts: cfg.top_opts,
-    hide_icon_set: cfg.show_icons ? 0 : 1,
-    hide_banners: 1,
-    keep_subsidy: cfg.show_subsidy ? 1 : 0,
-    clean_personal: 1,
-    clean_feed_ad: 1,
-    hide_ai: cfg.show_ai ? 0 : 1
-  };
-
-  // 2. 词法级 64 位长整数无损 JSON 解析与序列化（先跳过双引号字符串字面量，防止误改内嵌字符串中的长数字导致 JSON.parse 失败）
-  const JSON_TOKEN_BIGINT_RE = /"(?:\\.|[^"\\])*"|(-?\d{16,})(?!\s*[.eE\d])/g;
-  const BIGINT_UNQUOTE_RE = /"__PDD_BI_(-?\d{16,})__"/g;
-  function parseSafe(str) {
-    const safeStr = str.replace(JSON_TOKEN_BIGINT_RE, (match, num) =>
-      num ? `"__PDD_BI_${num}__"` : match
-    );
-    return JSON.parse(safeStr);
-  }
-  function stringifySafe(obj) {
-    return JSON.stringify(obj).replace(BIGINT_UNQUOTE_RE, "$1");
-  }
-
-  function cleanLinkPage(link) {
-    return String(link || "")
-      .split("?")[0]
-      .split("#")[0]
-      .replace(/^\/+/, "");
-  }
-
-  try {
-    // v7：百亿补贴页的悬浮挂件（「低至5折 惊喜券」）、页面弹窗、退出挽留弹窗、底部条，一律去掉（服务器本来也常常回空）
-    if (url.includes("/api/brand-hermes-special-api/widget/getall")) {
-      const w = parseSafe(rawBody);
-      let hit = false;
-      if (
-        w &&
-        w.result &&
-        typeof w.result === "object" &&
-        !Array.isArray(w.result)
-      ) {
-        for (const k of Object.keys(w.result)) {
-          // float_widgets 等挂件、弹窗、底部条；其它（如 external-data 的数据）不动
-          if (/widget|pop|float|bar|notify|atmosphere|group/i.test(k)) {
-            delete w.result[k];
-            hit = true;
-          }
-        }
-      }
-      return $done(hit ? { body: stringifySafe(w) } : {});
-    }
-    // 快递包裹红包推广秒空
-    if (url.includes("/waybill/red_packet/goods_list")) {
-      return $done({
-        body: rawBody.replace(/"list"\s*:\s*\[[\s\S]*\]/, '"list":[]')
-      });
-    }
-
-    // 首页与分类瀑布流 (/api/alexa/cells/hub/v3) 极速直通预检：
-    // 拼多多首页 80%~90% 正常商品均带有内部归因字段 item.data.ad（无广告角标 need_ad_logo=false），
-    // 若误删会导致每次下拉刷新只剩 1~2 个历史常购商品、offset 错位卡死在「正在加载中」。
-    // 这里仅在存在显式广告角标 (need_ad_logo:true) 或非商品横幅卡片时才介入过滤，其余正常商品流 0ms 原样直通！
-    if (url.includes("/api/alexa/cells/hub/")) {
-      if (!args.clean_feed_ad) return $done({});
-      if (
-        !rawBody.includes('"need_ad_logo":true') &&
-        !rawBody.includes('"card_type"')
-      ) {
-        const quickObj = parseSafe(rawBody);
-        const gl = quickObj && quickObj.data && quickObj.data.goods_list;
-        if (!Array.isArray(gl)) return $done({});
-        const hasNonGoodsBanner = gl.some(
-          (it) =>
-            !it ||
-            (it.type !== undefined &&
-              it.type !== 0 &&
-              !(it.data && it.data.goods_id))
-        );
-        if (!hasNonGoodsBanner) return $done({});
-        quickObj.data.goods_list = gl.filter(
-          (it) =>
-            it &&
-            (it.type === undefined ||
-              it.type === 0 ||
-              Boolean(it.data && it.data.goods_id))
-        );
-        return $done({ body: stringifySafe(quickObj) });
-      }
-    }
-
-    // 商品详情页响应动辄几百 KB：没有要删的字段时直接放行，不解析、不重写
-    if (url.includes("/api/oak/integration/render")) {
-      const needAi = args.hide_ai && rawBody.includes('"ai_entrance"');
-      if (
-        !needAi &&
-        !/"(?:bottom_section_list|bottom_section|float_info)"/.test(rawBody)
-      )
-        return $done({});
-    }
-
-    const obj = parseSafe(rawBody);
-    if (!obj || typeof obj !== "object") return $done({});
-    let modified = false;
-
-    // 3. 首页核心布局与底栏/顶栏配置（同时覆盖标准版 /homepage/hub、长辈版 /homepage/hub/elder 与局部刷新 /homepage/hub/refresh）
-    if (url.includes("/api/alexa/homepage/hub")) {
-      const res = obj.result || obj;
-      if (res && typeof res === "object") {
-        // (a) 底栏精简：剔除「多多视频」「12.12点我领券」「多多买菜」等冗余项，清除大促底栏换皮与动图角标
-        const allowedLinks = new Set(["index.html", "personal.html"]);
-        if (args.keep_chat) allowedLinks.add("chat_list.html");
-        if (args.keep_cat_tab) allowedLinks.add("classification.html");
-
-        for (const tabKey of ["bottom_tabs", "buffer_bottom_tabs"]) {
-          if (Array.isArray(res[tabKey])) {
-            const nextTabs = res[tabKey]
-              .filter((t) => t && allowedLinks.has(cleanLinkPage(t.link)))
-              .map((t) => {
-                const copy = Object.assign({}, t);
-                copy.gif_image = "";
-                copy.gif_image_selected = "";
-                delete copy.badge;
-                delete copy.red_spot;
-                delete copy.corner_flag;
-                return copy;
-              });
-            if (nextTabs.length >= 2) {
-              res[tabKey] = nextTabs;
-              modified = true;
-            }
-          }
-        }
-
-        // 清除底栏与顶栏大促皮肤
-        for (const skinKey of [
-          "bottom_skin",
-          "selected_bottom_skin",
-          "top_skin",
-          "icon_set_skin",
-          "home_screen_skin"
-        ]) {
-          if (skinKey in res) {
-            delete res[skinKey];
-            modified = true;
-          }
-        }
-        res.is_default_skin = true;
-
-        // (b) 首页顶部分类标签净化（默认 clean_top_opts=2：保留清爽纯文字分类、剥离花哨大促图片图标；设为 1 则仅留「推荐」）
-        if (Array.isArray(res.all_top_opts)) {
-          if (args.clean_top_opts === 1) {
-            const onlyRec = res.all_top_opts.filter(
-              (o) =>
-                o &&
-                (o.tab_id === 1 ||
-                  o.id === 0 ||
-                  o.opt_name === "推荐" ||
-                  cleanLinkPage(o.url) === "index.html")
-            );
-            if (onlyRec.length > 0) {
-              for (const item of onlyRec) {
-                delete item.image;
-                delete item.selected_image;
-                delete item.width;
-                delete item.height;
-              }
-              res.all_top_opts = onlyRec;
-              res.preload_top_tab_id_list = [];
-              res.top_opt_preload_num = 0;
-              modified = true;
-            }
-          } else if (args.clean_top_opts === 2) {
-            for (const item of res.all_top_opts) {
-              if (item && typeof item === "object") {
-                if ("image" in item || "selected_image" in item) {
-                  delete item.image;
-                  delete item.selected_image;
-                  delete item.width;
-                  delete item.height;
-                  modified = true;
-                }
-              }
-            }
-          }
-        }
-
-        // (c) 首页中部十宫格与 8.34.0 横滑金刚区去除（icon_set / slide_icon_set / icon_fold_zone）
-        if (args.hide_icon_set) {
-          for (const ik of ["icon_set", "slide_icon_set", "icon_fold_zone"]) {
-            if (ik in res) {
-              delete res[ik];
-              modified = true;
-            }
-          }
-        }
-
-        // (d) 彻底去除首页顶部「多多买菜（明天达）」「百亿补贴（大牌正品）」双横卡、双12大促横幅、新人专区与搜索框预填广告词
-        if (args.hide_banners) {
-          res.carousel_banner_visible = false;
-          if (
-            res.template_ext &&
-            typeof res.template_ext === "object" &&
-            res.template_ext.is_show_mc
-          ) {
-            res.template_ext.is_show_mc = false;
-            modified = true;
-          }
-          if (res.timeline_visible) {
-            res.timeline_visible = false;
-            modified = true;
-          }
-          for (const directKey of [
-            "recommend_fresh_info",
-            "recommend_fresh_info_lite",
-            "irregular_banner",
-            "irregular_banner_dy",
-            "new_user_zone",
-            "new_user_zone_dy",
-            "new_user_zone_v2",
-            "old_user_zone",
-            "old_user_zone_dy",
-            "old_user_zone_v2",
-            "ad_module",
-            "timeline"
-          ]) {
-            if (directKey in res) {
-              delete res[directKey];
-              modified = true;
-            }
-          }
-          if (!args.keep_subsidy) {
-            for (const subKey of [
-              "billion_subsidy_entrance",
-              "billion_subsidy_entrance_dy",
-              "billion_subsidy_entrance_lite"
-            ]) {
-              if (subKey in res) {
-                delete res[subKey];
-                modified = true;
-              }
-            }
-          }
-          if (res.dy_module && typeof res.dy_module === "object") {
-            for (const dk of Object.keys(res.dy_module)) {
-              if (args.keep_subsidy && dk.includes("billion_subsidy")) continue;
-              delete res.dy_module[dk];
-              modified = true;
-            }
-          }
-          if (Array.isArray(res.module_order)) {
-            const dropModules = new Set([
-              "irregular_banner_dy",
-              "irregular_banner",
-              "new_user_zone",
-              "new_user_zone_dy",
-              "new_user_zone_v2",
-              "old_user_zone",
-              "old_user_zone_dy",
-              "old_user_zone_v2",
-              "ad_module",
-              "jiyun_entrance",
-              "community_goods",
-              "timeline",
-              "recommend_fresh_info",
-              "recommend_fresh_info_lite",
-              "fresh_info",
-              "maicai_entrance"
-            ]);
-            if (args.hide_icon_set) {
-              dropModules.add("icon_set");
-              dropModules.add("slide_icon_set");
-              dropModules.add("icon_fold_zone");
-            }
-            if (!args.keep_subsidy) {
-              dropModules.add("billion_subsidy_entrance");
-              dropModules.add("billion_subsidy_entrance_dy");
-              dropModules.add("billion_subsidy_entrance_lite");
-            }
-            const beforeLen = res.module_order.length;
-            res.module_order = res.module_order.filter((m) => {
-              if (!m || !m.module_name) return false;
-              const mn = String(m.module_name);
-              if (dropModules.has(mn)) return false;
-              if (mn.includes("fresh_info") || mn.includes("maicai"))
-                return false;
-              if (!args.keep_subsidy && mn.includes("billion_subsidy"))
-                return false;
-              return true;
-            });
-            if (res.module_order.length !== beforeLen) modified = true;
-          }
-          if (
-            res.search_bar_hot_query &&
-            typeof res.search_bar_hot_query === "object"
-          ) {
-            res.search_bar_hot_query.hotqs = [];
-            res.search_bar_hot_query.items = [];
-            delete res.search_bar_hot_query.shade;
-            res.search_bar_hot_query.title = "搜索商品";
-            modified = true;
-          }
-        }
-      }
-    }
-
-    // 4. 首页信息流瀑布流精准去显式广告卡（保留所有正常商品，确保下拉刷新与翻页 100% 顺畅）
-    else if (url.includes("/api/alexa/cells/hub/")) {
-      if (
-        args.clean_feed_ad &&
-        obj.data &&
-        Array.isArray(obj.data.goods_list)
-      ) {
-        const before = obj.data.goods_list.length;
-        obj.data.goods_list = obj.data.goods_list.filter((item) => {
-          if (!item) return false;
-          const d = item.data || {};
-          if (item.need_ad_logo === true || d.need_ad_logo === true)
-            return false;
-          if (item.type !== undefined && item.type !== 0 && !d.goods_id)
-            return false;
-          if (
-            item.card_type &&
-            item.card_type !== "goods" &&
-            /ad|banner|subject|marketing/i.test(String(item.card_type))
-          )
-            return false;
-          return true;
-        });
-        if (obj.data.goods_list.length !== before) modified = true;
-      } else {
-        return $done({});
-      }
-    }
-
-    // 5. 个人中心精简 (/api/philo/personal/hub 及 /elder)
-    else if (url.includes("/api/philo/personal/hub")) {
-      if (args.clean_personal) {
-        for (const k of [
-          "monthly_card_entrance",
-          "personal_center_style_v2_vo",
-          "activity_section",
-          "floating_window",
-          "marketing_banner_vo",
-          "irregular_banner",
-          "new_user_zone",
-          "recommend_header",
-          "personal_banner"
-        ]) {
-          if (k in obj) {
-            delete obj[k];
-            modified = true;
-          }
-          if (obj.result && k in obj.result) {
-            delete obj.result[k];
-            modified = true;
-          }
-        }
-        const target = obj.result || obj;
-        if (target.icon_set && typeof target.icon_set === "object") {
-          if ("icons" in target.icon_set) {
-            delete target.icon_set.icons;
-            modified = true;
-          }
-          if ("service_section" in target.icon_set) {
-            delete target.icon_set.service_section;
-            modified = true;
-          }
-          if (
-            Array.isArray(target.icon_set.top_personal_icons) &&
-            target.icon_set.top_personal_icons.length > 0
-          ) {
-            const junkNames =
-              /(果园|牧场|视频|消消乐|短剧|火车票|买菜|抽奖|领现金|省钱月卡|大转盘|免单)/;
-            target.icon_set.top_personal_icons =
-              target.icon_set.top_personal_icons
-                .filter(
-                  (ic) =>
-                    ic && !junkNames.test(String(ic.title || ic.name || ""))
-                )
-                .map((ic) => {
-                  const copy = Object.assign({}, ic);
-                  delete copy.red_spot;
-                  delete copy.corner_flag;
-                  delete copy.sub_title;
-                  delete copy.badge;
-                  return copy;
-                });
-            modified = true;
-          }
-        }
-        if (target.order_section && typeof target.order_section === "object") {
-          for (const ok of [
-            "banner",
-            "order_banner",
-            "promotion_banner",
-            "marketing_tip",
-            "foot_banner"
-          ]) {
-            if (ok in target.order_section) {
-              delete target.order_section[ok];
-              modified = true;
-            }
-          }
-        }
-      }
-      // v5：服务区（专属客服 / 收货地址 / 设置）最后加一个「去广告设置」
-      const pt = obj.result || obj;
-      if (
-        pt.icon_set &&
-        Array.isArray(pt.icon_set.third_personal_icons) &&
-        !pt.icon_set.third_personal_icons.some(
-          (ic) => ic && ic.app_name === "pddpure_settings"
-        )
-      ) {
-        pt.icon_set.third_personal_icons.push({
-          title: "去广告设置",
-          image: SET_ICON,
-          link: SET_URL,
-          log_sn: 99981,
-          app_name: "pddpure_settings"
-        });
-        modified = true;
-      }
-    }
-
-    // 6. 商品详情页、搜索页与订单列表去冗余推荐
-    else if (url.includes("/api/oak/integration/render")) {
-      if ("bottom_section_list" in obj) {
-        delete obj.bottom_section_list;
-        modified = true;
-      }
-      if (obj.ui && typeof obj.ui === "object") {
-        if ("bottom_section" in obj.ui) {
-          delete obj.ui.bottom_section;
-          modified = true;
-        }
-        if (obj.ui.live_section && "float_info" in obj.ui.live_section) {
-          delete obj.ui.live_section.float_info;
-          modified = true;
-        }
-      }
-      // 商品页右下角「问一问」AI 助手按钮（及顶栏 / 浮层入口），参数开启才去掉
-      if (
-        args.hide_ai &&
-        obj.control &&
-        typeof obj.control === "object" &&
-        "ai_entrance" in obj.control
-      ) {
-        delete obj.control.ai_entrance;
-        obj.control.ai_assistant_enable = false;
-        modified = true;
-      }
-    } else if (url.includes("/api/aristotle/order_list_v")) {
-      if (Array.isArray(obj.orders)) {
-        for (const ord of obj.orders) {
-          if (ord && Array.isArray(ord.order_buttons)) {
-            for (const btn of ord.order_buttons) {
-              if (btn && "order_growth_tip" in btn) {
-                delete btn.order_growth_tip;
-                modified = true;
-              }
-            }
-          }
-        }
-      }
-    } else if (url.includes("/order/")) {
-      if ("marketing_banner_vo" in obj) {
-        delete obj.marketing_banner_vo;
-        modified = true;
-      }
-      if (obj.shipping && "banner_above_recommend" in obj.shipping) {
-        delete obj.shipping.banner_above_recommend;
-        modified = true;
-      }
-    } else if (/\/search(?:\?|$)/.test(url)) {
-      if ("expansion" in obj) {
-        delete obj.expansion;
-        modified = true;
-      }
-    }
-
-    return $done(modified ? { body: stringifySafe(obj) } : {});
-  } catch (_) {
-    return $done({});
-  }
-  // v5：App 内「去广告设置」页面（请求阶段本地应答，不经过拼多多服务器）
-  function settingsPage() {
-    const reply = (status, type, body) => {
-      const headers = { "Content-Type": type, "Cache-Control": "no-store" };
-      return IS_QX
-        ? $done({ status: "HTTP/1.1 " + status + " OK", headers, body })
-        : $done({ response: { status, headers, body } });
-    };
-    if (/\/pddpure\/reset/.test(url)) {
-      wStore("", SET_KEY);
-      return reply(200, "application/json; charset=utf-8", '{"ok":true}');
-    }
-    if (/\/pddpure\/save/.test(url)) {
-      const m = url.match(/[?&]d=([^&#]+)/);
-      let inc = {};
-      try {
-        inc = JSON.parse(decodeURIComponent((m && m[1]) || "") || "{}");
-      } catch (_) {
-        return reply(400, "application/json; charset=utf-8", '{"ok":false}');
-      }
-      wStore(JSON.stringify(normCfg(inc)), SET_KEY);
-      return reply(200, "application/json; charset=utf-8", '{"ok":true}');
-    }
-    const D = JSON.stringify(cfg);
-    const DF = JSON.stringify(DEFAULTS);
-    const issues = REPO_URL + "/issues";
-    const sw = (key, title, desc) =>
-      '<div class="row" data-k="' +
-      key +
-      '"><div><span>' +
-      title +
-      "</span><small>" +
-      desc +
-      '</small></div><div class="sw"></div></div>';
-    const html =
-      '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,maximum-scale=1,user-scalable=no,viewport-fit=cover"><title>去广告设置</title><style>' +
-      ":root{--bg:#f2f2f7;--card:#fff;--fg:#1c1c1e;--sub:#8e8e93;--line:#e5e5ea;--seg:#e3e3e8;--segon:#fff;--acc:#e02e24}" +
-      "@media(prefers-color-scheme:dark){:root{--bg:#000;--card:#1c1c1e;--fg:#f2f2f7;--sub:#98989f;--line:#38383a;--seg:#2c2c2e;--segon:#636366}}" +
-      '*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}body{margin:0;background:var(--bg);color:var(--fg);font:16px -apple-system,"PingFang SC",sans-serif;padding:12px 16px calc(96px + env(safe-area-inset-bottom))}' +
-      ".sec{font-size:13px;color:var(--sub);margin:18px 4px 8px}.sec:first-child{margin-top:6px}.card{background:var(--card);border-radius:12px;overflow:hidden}" +
-      ".row{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:13px 16px}.row+.row,.row+.blk,.blk+.row{border-top:.5px solid var(--line)}.row span,.blk span{font-size:15px}.row small,.blk small{display:block;font-size:12px;color:var(--sub);margin-top:3px;line-height:1.4}" +
-      '.sw{position:relative;flex:none;width:51px;height:31px;border-radius:16px;background:var(--line);transition:background .2s}.sw:after{content:"";position:absolute;top:2px;left:2px;width:27px;height:27px;border-radius:50%;background:#fff;box-shadow:0 2px 4px rgba(0,0,0,.2);transition:transform .2s}.on .sw{background:#34c759}.on .sw:after{transform:translateX(20px)}' +
-      ".blk{padding:13px 16px}.seg{display:flex;margin-top:10px;padding:2px;border-radius:9px;background:var(--seg)}.seg button{flex:1;height:32px;border:0;border-radius:7px;background:transparent;color:var(--fg);font-size:13px;white-space:nowrap}.seg button.on{background:var(--segon);font-weight:600;box-shadow:0 1px 3px rgba(0,0,0,.12)}" +
-      ".tip{padding:13px 16px;font-size:14px;line-height:1.6}.tip a{color:var(--acc);word-break:break-all}.tip button{margin-top:10px;height:32px;padding:0 12px;border-radius:8px;border:1px solid var(--line);background:transparent;color:var(--fg);font-size:13px}" +
-      ".note{font-size:12px;color:var(--sub);margin:10px 4px;line-height:1.5}#toast{position:fixed;left:50%;top:42%;transform:translateX(-50%);background:rgba(0,0,0,.82);color:#fff;padding:10px 18px;border-radius:10px;font-size:14px;display:none;z-index:99;white-space:nowrap}" +
-      ".bar{position:fixed;left:0;right:0;bottom:0;display:flex;gap:10px;padding:10px 16px calc(10px + env(safe-area-inset-bottom));background:var(--bg);border-top:.5px solid var(--line)}" +
-      ".bar button{flex:1;height:46px;border:0;border-radius:12px;font-size:16px;font-weight:600}.save{background:var(--acc);color:#fff}.reset{background:var(--card);color:var(--fg)}" +
-      "</style></head><body>" +
-      '<div class="sec">首页</div><div class="card">' +
-      sw(
-        "show_icons",
-        "顶部横栏",
-        "搜索框下面「限时秒杀 · 9块9特卖 …」那一排图标。打开：显示；关闭（默认）：不显示"
-      ) +
-      sw(
-        "show_subsidy",
-        "「百亿补贴」专区",
-        "横栏下面「百亿补贴 · 官方补贴 100%正品」那一块商品。打开：显示；关闭（默认）：不显示"
-      ) +
-      '<div class="blk"><span>顶部分类栏</span><small>「推荐 · 食品 · 水果 · 女装」那一排</small><div class="seg" id="topSeg"><button type="button" data-v="2">去掉图标（默认）</button><button type="button" data-v="1">只留推荐</button><button type="button" data-v="0">原样</button></div></div>' +
-      "</div>" +
-      '<div class="sec">商品页</div><div class="card">' +
-      sw(
-        "show_ai",
-        "右下角「问一问」按钮",
-        "打开（默认）：显示 AI 助手按钮；关闭：不显示"
-      ) +
-      "</div>" +
-      '<div class="sec">广告又出现了？</div><div class="card"><div class="tip">拼多多的广告有一部分走自己的加密长连接，本模块目前是<b>按 IP 拦截</b>的。如果又出现广告，请配合 AI 查一下没被拦住的加密连接（IP 或域名），写明用的是 Wi-Fi 还是流量、哪家运营商，上报到仓库的 Issues 栏：<br><a href="' +
-      issues +
-      '">' +
-      issues +
-      '</a><br>仓库地址：<a href="' +
-      REPO_URL +
-      '">' +
-      REPO_URL +
-      '</a><br><button type="button" id="copy">复制 Issues 地址</button></div></div>' +
-      '<div class="note">保存后把拼多多从后台划掉重新打开生效。Surge、Loon 都只认这一页的开关，模块 / 插件里不用再设参数。</div>' +
-      '<div class="bar"><button type="button" class="reset" id="reset">恢复默认</button><button type="button" class="save" id="save">保存</button></div><div id="toast"></div>' +
-      "<script>var S=" +
-      D +
-      ",DF=" +
-      DF +
-      ";" +
-      'var rows=document.querySelectorAll(".row[data-k]"),segs=document.querySelectorAll("#topSeg button");' +
-      'function r(){for(var i=0;i<rows.length;i++){rows[i].className=S[rows[i].getAttribute("data-k")]?"row on":"row"}for(var j=0;j<segs.length;j++){segs[j].className=String(S.top_opts)===segs[j].getAttribute("data-v")?"on":""}}' +
-      'for(var i=0;i<rows.length;i++){rows[i].onclick=function(){var k=this.getAttribute("data-k");S[k]=!S[k];r()}}' +
-      'for(var j=0;j<segs.length;j++){segs[j].onclick=function(){S.top_opts=Number(this.getAttribute("data-v"));r()}}r();' +
-      'function toast(m){var t=document.getElementById("toast");t.textContent=m;t.style.display="block";setTimeout(function(){t.style.display="none"},1700)}' +
-      'function req(u,cb){try{var x=new XMLHttpRequest();x.open("GET",u,true);x.timeout=8000;x.onload=function(){var j=null;try{j=JSON.parse(x.responseText)}catch(e){}cb(j)};x.onerror=x.ontimeout=function(){cb(null)};x.send()}catch(e){cb(null)}}' +
-      'document.getElementById("save").onclick=function(){req("/pddpure/save?d="+encodeURIComponent(JSON.stringify(S))+"&t="+Date.now(),function(j){toast(j&&j.ok?"已保存，重开拼多多生效":"保存失败：代理软件没接管这个页面")})};' +
-      'var armed=0;document.getElementById("reset").onclick=function(){var b=this;if(!armed){armed=1;b.textContent="再点一次确认";setTimeout(function(){armed=0;b.textContent="恢复默认"},2500);return}' +
-      'req("/pddpure/reset?t="+Date.now(),function(j){toast(j&&j.ok?"已恢复默认":"恢复失败：代理软件没接管这个页面");if(j&&j.ok){S=JSON.parse(JSON.stringify(DF));r()}})};' +
-      'document.getElementById("copy").onclick=function(){var u="' +
-      issues +
-      '";function ok(){toast("已复制")}function fb(){var ta=document.createElement("textarea");ta.value=u;document.body.appendChild(ta);ta.select();try{document.execCommand("copy");ok()}catch(e){toast("复制失败，长按上面的地址复制")}document.body.removeChild(ta)}' +
-      "if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(u).then(ok,fb)}else fb()};" +
-      "</script></body></html>";
-    return reply(200, "text/html; charset=utf-8", html);
-  }
-})();

  ```
  </details>
- 原始 Res/vendor/source/Hey-sayiwanna/PDDPure.v13.js · 新增成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -0,0 +1,492 @@
+// PDDPure.v13.js — 拼多多去广告与底栏/首页(含长辈版)/个人中心极致精简脚本 (Hey-sayiwanna)
+// v13：去广告设置去掉「给 AI 的话」和复制按钮，其余同 v12
+// v12：去广告设置底部说明改写：不再收 IP 名单，教大家借助 AI 排查、Fork 后自己增减 IP，附一句可直接复制给 AI 的话，只留仓库地址
+// v11：去广告设置加「顶部横栏」开关（搜索框下面「限时秒杀 · 9块9特卖…」那一排图标，即 icon_set / slide_icon_set / icon_fold_zone，默认不显示）；
+//      「百亿补贴」横栏开关照旧。v9、v10 的「多多买菜」开关没用（买菜只是这排图标里的一个），已撤掉
+// v8：去掉百亿补贴页的三个开关（页面保持原样），惊喜券悬浮挂件和弹窗照旧去掉
+// v7：百亿补贴页三个开关（顶部活动大图、活动卡片横条、商品营销角标，默认都不显示），惊喜券悬浮挂件与页面弹窗直接去掉；
+//     首页顶部分类栏、商品页「问一问」搬进 App 内「去广告设置」，其余开关固定为原默认值，不再读模块 / 插件参数（Loon 各版本参数写法不一，容易拨了没反应）
+// v6：修好「去广告设置」打不开：拼多多会把站内网页统一换到 m.pinduoduo.net 打开（抓包证实，原地址 mobile.yangkeduo.com 被换掉后由服务器 302 到错误页），入口和拦截地址都改成 m.pinduoduo.net
+// v5：新增 App 内「去广告设置」（个人中心 → 服务区最后一个），目前一个开关：首页顶部「百亿补贴」横栏（默认不显示）；页面里写明拼多多按 IP 拦截、广告复发请到仓库 Issues 上报
+// v4：适配拼多多 8.34.0 首页横向滑动金刚区（slide_icon_set）与老用户专区/拼小圈开关（old_user_zone*、timeline_visible），支持 H5 WebView 代理前缀（/proxy/api/），兼容 Surge / Egern / Loon / Quantumult X
+// v3（含 Loon 兼容）：新增 Loon 插件（PDDPure.plugin）原生兼容：支持 Loon 的对象型 $argument（含布尔开关与中文单选下拉项）及请求阶段本地秒回
+// v3：去掉个人中心底部「优惠券即将过期」红包横幅（personal_banner）；商品页右下角「问一问」AI 按钮可选隐藏（默认保留）；
+//     商品页没有要删的内容时不解析、不重写（大响应更快）；同一份脚本兼容 Quantumult X（PDDPure.qx.conf），Surge 下其余行为不变
+(() => {
+  const url = (typeof $request !== "undefined" && $request && $request.url) || "";
+  const IS_QX = typeof $task !== "undefined" || (typeof $prefs !== "undefined" && typeof $persistentStore === "undefined");
+  // v5：App 内「去广告设置」
+  const SET_KEY = "PDDPure_settings";
+  const SET_URL = "https://m.pinduoduo.net/pddpure/settings.html";  // 拼多多会把站内网页统一换到 m.pinduoduo.net 打开
+  const SET_ICON = "https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/pddpure-settings.png";
+  const REPO_URL = "https://github.com/Hey-sayiwanna/Surge-Modules";
+  const rStore = (k) => { try { return IS_QX ? $prefs.valueForKey(k) : $persistentStore.read(k); } catch (_) { return null; } };
+  const wStore = (v, k) => { try { return IS_QX ? $prefs.setValueForKey(v, k) : $persistentStore.write(v, k); } catch (_) { return false; } };
+  const getCfg = () => { try { const o = JSON.parse(rStore(SET_KEY) || "{}"); return o && typeof o === "object" ? o : {}; } catch (_) { return {}; } };
+  // 所有开关的默认值（show_* 为 true = 显示）
+  const DEFAULTS = { show_icons: false, show_subsidy: false, top_opts: 2, show_ai: true };
+  const normCfg = (o) => {
+    o = o && typeof o === "object" ? o : {};
+    const t = Number(o.top_opts);
+    return {
+      show_icons: o.show_icons === true,
+      show_subsidy: o.show_subsidy === true,
+      top_opts: t === 0 || t === 1 || t === 2 ? t : DEFAULTS.top_opts,
+      show_ai: o.show_ai !== false
+    };
+  };
+  const cfg = normCfg(getCfg());
+
+  // 0. 请求阶段：Quantumult X 没有 Map Local，这几个需要特定内容的本地应答由脚本直接给出（内容与 Surge 版 Map Local 一致）
+  if (typeof $response === "undefined") {
+    if (/^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com|mobile\.pinduoduo\.com)\/pddpure\//.test(url)) return settingsPage();
+    const LOCAL = [
+      [/\/api\/growth\/nagato\/app\/index\/gather(?:\?|$)/, '{"newer_index_banner":{"valid_data":false},"push_banner":{"valid_data":false}}'],
+      [/\/api\/light\/live_tab\/query\/live_red_dot(?:\?|$)/, '{"success":true,"error_code":1000000,"result":{"red_dot_result_list":[]}}'],
+      [/\/api\/(?:aquarius|flow)\/hungary\/(?:window\/)?global\//, '{"result":{"list":[]},"list":[]}'],
+      [/\/api\/(?:oak\/integration\/render\/banner_popup|goods_detail_lego_pages\/get_config\/banner_popup)(?:\?|$)/, '{}']
+    ];
+    for (const [re, b] of LOCAL) {
+      if (re.test(url)) {
+        const headers = { "Content-Type": "application/json" };
+        return IS_QX
+          ? $done({ status: "HTTP/1.1 200 OK", headers, body: b })
+          : $done({ response: { status: 200, headers, body: b } });
+      }
+    }
+    return $done({});
+  }
+  if (!$response || typeof $response.body !== "string" || $response.body.length < 2) {
+    return $done({});
+  }
+  const rawBody = $response.body;
+
+  // 1. 开关：全部来自 App 内「去广告设置」（v7 起不再读模块 / 插件参数，Surge、Loon 一样）
+  const args = {
+    keep_chat: 1,
+    keep_cat_tab: 0,
+    clean_top_opts: cfg.top_opts,
+    hide_icon_set: cfg.show_icons ? 0 : 1,
+    hide_banners: 1,
+    keep_subsidy: cfg.show_subsidy ? 1 : 0,
+    clean_personal: 1,
+    clean_feed_ad: 1,
+    hide_ai: cfg.show_ai ? 0 : 1
+  };
+
+  // 2. 词法级 64 位长整数无损 JSON 解析与序列化（先跳过双引号字符串字面量，防止误改内嵌字符串中的长数字导致 JSON.parse 失败）
+  const JSON_TOKEN_BIGINT_RE = /"(?:\\.|[^"\\])*"|(-?\d{16,})(?!\s*[.eE\d])/g;
+  const BIGINT_UNQUOTE_RE = /"__PDD_BI_(-?\d{16,})__"/g;
+  function parseSafe(str) {
+    const safeStr = str.replace(JSON_TOKEN_BIGINT_RE, (match, num) => (num ? `"__PDD_BI_${num}__"` : match));
+    return JSON.parse(safeStr);
+  }
+  function stringifySafe(obj) {
+    return JSON.stringify(obj).replace(BIGINT_UNQUOTE_RE, "$1");
+  }
+
+  function cleanLinkPage(link) {
+    return String(link || "").split("?")[0].split("#")[0].replace(/^\/+/, "");
+  }
+
+  try {
+    // v7：百亿补贴页的悬浮挂件（「低至5折 惊喜券」）、页面弹窗、退出挽留弹窗、底部条，一律去掉（服务器本来也常常回空）
+    if (url.includes("/api/brand-hermes-special-api/widget/getall")) {
+      const w = parseSafe(rawBody);
+      let hit = false;
+      if (w && w.result && typeof w.result === "object" && !Array.isArray(w.result)) {
+        for (const k of Object.keys(w.result)) {
+          // float_widgets 等挂件、弹窗、底部条；其它（如 external-data 的数据）不动
+          if (/widget|pop|float|bar|notify|atmosphere|group/i.test(k)) { delete w.result[k]; hit = true; }
+        }
+      }
+      return $done(hit ? { body: stringifySafe(w) } : {});
+    }
+    // 快递包裹红包推广秒空
+    if (url.includes("/waybill/red_packet/goods_list")) {
+      return $done({ body: rawBody.replace(/"list"\s*:\s*\[[\s\S]*\]/, '"list":[]') });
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
+        return $done({ body: stringifySafe(quickObj) });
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
+        // (c) 首页中部十宫格与 8.34.0 横滑金刚区去除（icon_set / slide_icon_set / icon_fold_zone）
+        if (args.hide_icon_set) {
+          for (const ik of ["icon_set", "slide_icon_set", "icon_fold_zone"]) {
+            if (ik in res) { delete res[ik]; modified = true; }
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
+          if (res.timeline_visible) {
+            res.timeline_visible = false;
+            modified = true;
+          }
+          for (const directKey of [
+            "recommend_fresh_info",
+            "recommend_fresh_info_lite",
+            "irregular_banner",
+            "irregular_banner_dy",
+            "new_user_zone",
+            "new_user_zone_dy",
+            "new_user_zone_v2",
+            "old_user_zone",
+            "old_user_zone_dy",
+            "old_user_zone_v2",
+            "ad_module",
+            "timeline"
+          ]) {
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
+              "old_user_zone",
+              "old_user_zone_dy",
+              "old_user_zone_v2",
+              "ad_module",
+              "jiyun_entrance",
+              "community_goods",
+              "timeline",
+              "recommend_fresh_info",
+              "recommend_fresh_info_lite",
+              "fresh_info",
+              "maicai_entrance"
+            ]);
+            if (args.hide_icon_set) {
+              dropModules.add("icon_set");
+              dropModules.add("slide_icon_set");
+              dropModules.add("icon_fold_zone");
+            }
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
+          "monthly_card_entrance", "personal_center_style_v2_vo",
+          "activity_section", "floating_window", "marketing_banner_vo",
+          "irregular_banner", "new_user_zone", "recommend_header",
+          "personal_banner"
+        ]) {
+          if (k in obj) { delete obj[k]; modified = true; }
+          if (obj.result && k in obj.result) { delete obj.result[k]; modified = true; }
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
+      // v5：服务区（专属客服 / 收货地址 / 设置）最后加一个「去广告设置」
+      const pt = obj.result || obj;
+      if (pt.icon_set && Array.isArray(pt.icon_set.third_personal_icons) &&
+          !pt.icon_set.third_personal_icons.some((ic) => ic && ic.app_name === "pddpure_settings")) {
+        pt.icon_set.third_personal_icons.push({
+          title: "去广告设置", image: SET_ICON, link: SET_URL, log_sn: 99981, app_name: "pddpure_settings"
+        });
+        modified = true;
+      }
+    }
+
+    // 6. 商品详情页、搜索页与订单列表去冗余推荐
+    else if (url.includes("/api/oak/integration/render")) {
+      if ("bottom_section_list" in obj) { delete obj.bottom_section_list; modified = true; }
+      if (obj.ui && typeof obj.ui === "object") {
+        if ("bottom_section" in obj.ui) { delete obj.ui.bottom_section; modified = true; }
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
+      if ("marketing_banner_vo" in obj) { delete obj.marketing_banner_vo; modified = true; }
+      if (obj.shipping && "banner_above_recommend" in obj.shipping) {
+        delete obj.shipping.banner_above_recommend;
+        modified = true;
+      }
+    } else if (/\/search(?:\?|$)/.test(url)) {
+      if ("expansion" in obj) { delete obj.expansion; modified = true; }
+    }
+
+    return $done(modified ? { body: stringifySafe(obj) } : {});
+  } catch (_) {
+    return $done({});
+  }
+  // v5：App 内「去广告设置」页面（请求阶段本地应答，不经过拼多多服务器）
+  function settingsPage() {
+    const reply = (status, type, body) => {
+      const headers = { "Content-Type": type, "Cache-Control": "no-store" };
+      return IS_QX
+        ? $done({ status: "HTTP/1.1 " + status + " OK", headers, body })
+        : $done({ response: { status, headers, body } });
+    };
+    if (/\/pddpure\/reset/.test(url)) {
+      wStore("", SET_KEY);
+      return reply(200, "application/json; charset=utf-8", '{"ok":true}');
+    }
+    if (/\/pddpure\/save/.test(url)) {
+      const m = url.match(/[?&]d=([^&#]+)/);
+      let inc = {};
+      try { inc = JSON.parse(decodeURIComponent((m && m[1]) || "") || "{}"); } catch (_) { return reply(400, "application/json; charset=utf-8", '{"ok":false}'); }
+      wStore(JSON.stringify(normCfg(inc)), SET_KEY);
+      return reply(200, "application/json; charset=utf-8", '{"ok":true}');
+    }
+    const D = JSON.stringify(cfg);
+    const DF = JSON.stringify(DEFAULTS);
+    const sw = (key, title, desc) => '<div class="row" data-k="' + key + '"><div><span>' + title + '</span><small>' + desc + '</small></div><div class="sw"></div></div>';
+    const html = '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,maximum-scale=1,user-scalable=no,viewport-fit=cover"><title>去广告设置</title><style>' +
+      ':root{--bg:#f2f2f7;--card:#fff;--fg:#1c1c1e;--sub:#8e8e93;--line:#e5e5ea;--seg:#e3e3e8;--segon:#fff;--acc:#e02e24}' +
+      '@media(prefers-color-scheme:dark){:root{--bg:#000;--card:#1c1c1e;--fg:#f2f2f7;--sub:#98989f;--line:#38383a;--seg:#2c2c2e;--segon:#636366}}' +
+      '*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}body{margin:0;background:var(--bg);color:var(--fg);font:16px -apple-system,"PingFang SC",sans-serif;padding:12px 16px calc(96px + env(safe-area-inset-bottom))}' +
+      '.sec{font-size:13px;color:var(--sub);margin:18px 4px 8px}.sec:first-child{margin-top:6px}.card{background:var(--card);border-radius:12px;overflow:hidden}' +
+      '.row{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:13px 16px}.row+.row,.row+.blk,.blk+.row{border-top:.5px solid var(--line)}.row span,.blk span{font-size:15px}.row small,.blk small{display:block;font-size:12px;color:var(--sub);margin-top:3px;line-height:1.4}' +
+      '.sw{position:relative;flex:none;width:51px;height:31px;border-radius:16px;background:var(--line);transition:background .2s}.sw:after{content:"";position:absolute;top:2px;left:2px;width:27px;height:27px;border-radius:50%;background:#fff;box-shadow:0 2px 4px rgba(0,0,0,.2);transition:transform .2s}.on .sw{background:#34c759}.on .sw:after{transform:translateX(20px)}' +
+      '.blk{padding:13px 16px}.seg{display:flex;margin-top:10px;padding:2px;border-radius:9px;background:var(--seg)}.seg button{flex:1;height:32px;border:0;border-radius:7px;background:transparent;color:var(--fg);font-size:13px;white-space:nowrap}.seg button.on{background:var(--segon);font-weight:600;box-shadow:0 1px 3px rgba(0,0,0,.12)}' +
+      '.tip{padding:13px 16px;font-size:14px;line-height:1.6}.tip a{color:var(--acc);word-break:break-all}.tip button{margin-top:10px;height:32px;padding:0 12px;border-radius:8px;border:1px solid var(--line);background:transparent;color:var(--fg);font-size:13px}' +
+      '.note{font-size:12px;color:var(--sub);margin:10px 4px;line-height:1.5}#toast{position:fixed;left:50%;top:42%;transform:translateX(-50%);background:rgba(0,0,0,.82);color:#fff;padding:10px 18px;border-radius:10px;font-size:14px;display:none;z-index:99;white-space:nowrap}' +
+      '.bar{position:fixed;left:0;right:0;bottom:0;display:flex;gap:10px;padding:10px 16px calc(10px + env(safe-area-inset-bottom));background:var(--bg);border-top:.5px solid var(--line)}' +
+      '.bar button{flex:1;height:46px;border:0;border-radius:12px;font-size:16px;font-weight:600}.save{background:var(--acc);color:#fff}.reset{background:var(--card);color:var(--fg)}' +
+      '</style></head><body>' +
+      '<div class="sec">首页</div><div class="card">' +
+      sw("show_icons", "顶部横栏", "搜索框下面「限时秒杀 · 9块9特卖 …」那一排图标。打开：显示；关闭（默认）：不显示") +
+      sw("show_subsidy", "「百亿补贴」专区", "横栏下面「百亿补贴 · 官方补贴 100%正品」那一块商品。打开：显示；关闭（默认）：不显示") +
+      '<div class="blk"><span>顶部分类栏</span><small>「推荐 · 食品 · 水果 · 女装」那一排</small><div class="seg" id="topSeg"><button type="button" data-v="2">去掉图标（默认）</button><button type="button" data-v="1">只留推荐</button><button type="button" data-v="0">原样</button></div></div>' +
+      '</div>' +
+      '<div class="sec">商品页</div><div class="card">' +
+      sw("show_ai", "右下角「问一问」按钮", "打开（默认）：显示 AI 助手按钮；关闭：不显示") +
+      '</div>' +
+      '<div class="sec">广告又出现了？</div><div class="card"><div class="tip">目前已知，盲目扩大封锁 IP 可能会导致某些软件的域名出错，因此<b>不再支持添加 IP 名单</b>。若发现拼多多有广告，可以借助 AI 排查没被拦截的加密域名，把仓库 Fork 到自己名下，自己增减 IP。<br><br>仓库地址：<a href="' + REPO_URL + '">' + REPO_URL + '</a></div></div>' +
+      '<div class="note">保存后把拼多多从后台划掉重新打开生效。Surge、Loon 都只认这一页的开关，模块 / 插件里不用再设参数。</div>' +
+      '<div class="bar"><button type="button" class="reset" id="reset">恢复默认</button><button type="button" class="save" id="save">保存</button></div><div id="toast"></div>' +
+      '<script>var S=' + D + ',DF=' + DF + ';' +
+      'var rows=document.querySelectorAll(".row[data-k]"),segs=document.querySelectorAll("#topSeg button");' +
+      'function r(){for(var i=0;i<rows.length;i++){rows[i].className=S[rows[i].getAttribute("data-k")]?"row on":"row"}for(var j=0;j<segs.length;j++){segs[j].className=String(S.top_opts)===segs[j].getAttribute("data-v")?"on":""}}' +
+      'for(var i=0;i<rows.length;i++){rows[i].onclick=function(){var k=this.getAttribute("data-k");S[k]=!S[k];r()}}' +
+      'for(var j=0;j<segs.length;j++){segs[j].onclick=function(){S.top_opts=Number(this.getAttribute("data-v"));r()}}r();' +
+      'function toast(m){var t=document.getElementById("toast");t.textContent=m;t.style.display="block";setTimeout(function(){t.style.display="none"},1700)}' +
+      'function req(u,cb){try{var x=new XMLHttpRequest();x.open("GET",u,true);x.timeout=8000;x.onload=function(){var j=null;try{j=JSON.parse(x.responseText)}catch(e){}cb(j)};x.onerror=x.ontimeout=function(){cb(null)};x.send()}catch(e){cb(null)}}' +
+      'document.getElementById("save").onclick=function(){req("/pddpure/save?d="+encodeURIComponent(JSON.stringify(S))+"&t="+Date.now(),function(j){toast(j&&j.ok?"已保存，重开拼多多生效":"保存失败：代理软件没接管这个页面")})};' +
+      'var armed=0;document.getElementById("reset").onclick=function(){var b=this;if(!armed){armed=1;b.textContent="再点一次确认";setTimeout(function(){armed=0;b.textContent="恢复默认"},2500);return}' +
+      'req("/pddpure/reset?t="+Date.now(),function(j){toast(j&&j.ok?"已恢复默认":"恢复失败：代理软件没接管这个页面");if(j&&j.ok){S=JSON.parse(JSON.stringify(DF));r()}})};' +
+      '</script></body></html>';
+    return reply(200, "text/html; charset=utf-8", html);
+  }
+})();

  ```
  </details>
- 处理 Res/vendor/parsed/Hey-sayiwanna/PDDPure.v13.js · 新增成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -0,0 +1,692 @@
+// PDDPure.v13.js — 拼多多去广告与底栏/首页(含长辈版)/个人中心极致精简脚本 (Hey-sayiwanna)
+// v13：去广告设置去掉「给 AI 的话」和复制按钮，其余同 v12
+// v12：去广告设置底部说明改写：不再收 IP 名单，教大家借助 AI 排查、Fork 后自己增减 IP，附一句可直接复制给 AI 的话，只留仓库地址
+// v11：去广告设置加「顶部横栏」开关（搜索框下面「限时秒杀 · 9块9特卖…」那一排图标，即 icon_set / slide_icon_set / icon_fold_zone，默认不显示）；
+//      「百亿补贴」横栏开关照旧。v9、v10 的「多多买菜」开关没用（买菜只是这排图标里的一个），已撤掉
+// v8：去掉百亿补贴页的三个开关（页面保持原样），惊喜券悬浮挂件和弹窗照旧去掉
+// v7：百亿补贴页三个开关（顶部活动大图、活动卡片横条、商品营销角标，默认都不显示），惊喜券悬浮挂件与页面弹窗直接去掉；
+//     首页顶部分类栏、商品页「问一问」搬进 App 内「去广告设置」，其余开关固定为原默认值，不再读模块 / 插件参数（Loon 各版本参数写法不一，容易拨了没反应）
+// v6：修好「去广告设置」打不开：拼多多会把站内网页统一换到 m.pinduoduo.net 打开（抓包证实，原地址 mobile.yangkeduo.com 被换掉后由服务器 302 到错误页），入口和拦截地址都改成 m.pinduoduo.net
+// v5：新增 App 内「去广告设置」（个人中心 → 服务区最后一个），目前一个开关：首页顶部「百亿补贴」横栏（默认不显示）；页面里写明拼多多按 IP 拦截、广告复发请到仓库 Issues 上报
+// v4：适配拼多多 8.34.0 首页横向滑动金刚区（slide_icon_set）与老用户专区/拼小圈开关（old_user_zone*、timeline_visible），支持 H5 WebView 代理前缀（/proxy/api/），兼容 Surge / Egern / Loon / Quantumult X
+// v3（含 Loon 兼容）：新增 Loon 插件（PDDPure.plugin）原生兼容：支持 Loon 的对象型 $argument（含布尔开关与中文单选下拉项）及请求阶段本地秒回
+// v3：去掉个人中心底部「优惠券即将过期」红包横幅（personal_banner）；商品页右下角「问一问」AI 按钮可选隐藏（默认保留）；
+//     商品页没有要删的内容时不解析、不重写（大响应更快）；同一份脚本兼容 Quantumult X（PDDPure.qx.conf），Surge 下其余行为不变
+(() => {
+  const url =
+    (typeof $request !== "undefined" && $request && $request.url) || "";
+  const IS_QX =
+    typeof $task !== "undefined" ||
+    (typeof $prefs !== "undefined" && typeof $persistentStore === "undefined");
+  // v5：App 内「去广告设置」
+  const SET_KEY = "PDDPure_settings";
+  const SET_URL = "https://m.pinduoduo.net/pddpure/settings.html"; // 拼多多会把站内网页统一换到 m.pinduoduo.net 打开
+  const SET_ICON =
+    "https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/pddpure-settings.png";
+  const REPO_URL = "https://github.com/Hey-sayiwanna/Surge-Modules";
+  const rStore = (k) => {
+    try {
+      return IS_QX ? $prefs.valueForKey(k) : $persistentStore.read(k);
+    } catch (_) {
+      return null;
+    }
+  };
+  const wStore = (v, k) => {
+    try {
+      return IS_QX ? $prefs.setValueForKey(v, k) : $persistentStore.write(v, k);
+    } catch (_) {
+      return false;
+    }
+  };
+  const getCfg = () => {
+    try {
+      const o = JSON.parse(rStore(SET_KEY) || "{}");
+      return o && typeof o === "object" ? o : {};
+    } catch (_) {
+      return {};
+    }
+  };
+  // 所有开关的默认值（show_* 为 true = 显示）
+  const DEFAULTS = {
+    show_icons: false,
+    show_subsidy: false,
+    top_opts: 2,
+    show_ai: true
+  };
+  const normCfg = (o) => {
+    o = o && typeof o === "object" ? o : {};
+    const t = Number(o.top_opts);
+    return {
+      show_icons: o.show_icons === true,
+      show_subsidy: o.show_subsidy === true,
+      top_opts: t === 0 || t === 1 || t === 2 ? t : DEFAULTS.top_opts,
+      show_ai: o.show_ai !== false
+    };
+  };
+  const cfg = normCfg(getCfg());
+
+  // 0. 请求阶段：Quantumult X 没有 Map Local，这几个需要特定内容的本地应答由脚本直接给出（内容与 Surge 版 Map Local 一致）
+  if (typeof $response === "undefined") {
+    if (
+      /^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com|mobile\.pinduoduo\.com)\/pddpure\//.test(
+        url
+      )
+    )
+      return settingsPage();
+    const LOCAL = [
+      [
+        /\/api\/growth\/nagato\/app\/index\/gather(?:\?|$)/,
+        '{"newer_index_banner":{"valid_data":false},"push_banner":{"valid_data":false}}'
+      ],
+      [
+        /\/api\/light\/live_tab\/query\/live_red_dot(?:\?|$)/,
+        '{"success":true,"error_code":1000000,"result":{"red_dot_result_list":[]}}'
+      ],
+      [
+        /\/api\/(?:aquarius|flow)\/hungary\/(?:window\/)?global\//,
+        '{"result":{"list":[]},"list":[]}'
+      ],
+      [
+        /\/api\/(?:oak\/integration\/render\/banner_popup|goods_detail_lego_pages\/get_config\/banner_popup)(?:\?|$)/,
+        "{}"
+      ]
+    ];
+    for (const [re, b] of LOCAL) {
+      if (re.test(url)) {
+        const headers = { "Content-Type": "application/json" };
+        return IS_QX
+          ? $done({ status: "HTTP/1.1 200 OK", headers, body: b })
+          : $done({ response: { status: 200, headers, body: b } });
+      }
+    }
+    return $done({});
+  }
+  if (
+    !$response ||
+    typeof $response.body !== "string" ||
+    $response.body.length < 2
+  ) {
+    return $done({});
+  }
+  const rawBody = $response.body;
+
+  // 1. 开关：全部来自 App 内「去广告设置」（v7 起不再读模块 / 插件参数，Surge、Loon 一样）
+  const args = {
+    keep_chat: 1,
+    keep_cat_tab: 0,
+    clean_top_opts: cfg.top_opts,
+    hide_icon_set: cfg.show_icons ? 0 : 1,
+    hide_banners: 1,
+    keep_subsidy: cfg.show_subsidy ? 1 : 0,
+    clean_personal: 1,
+    clean_feed_ad: 1,
+    hide_ai: cfg.show_ai ? 0 : 1
+  };
+
+  // 2. 词法级 64 位长整数无损 JSON 解析与序列化（先跳过双引号字符串字面量，防止误改内嵌字符串中的长数字导致 JSON.parse 失败）
+  const JSON_TOKEN_BIGINT_RE = /"(?:\\.|[^"\\])*"|(-?\d{16,})(?!\s*[.eE\d])/g;
+  const BIGINT_UNQUOTE_RE = /"__PDD_BI_(-?\d{16,})__"/g;
+  function parseSafe(str) {
+    const safeStr = str.replace(JSON_TOKEN_BIGINT_RE, (match, num) =>
+      num ? `"__PDD_BI_${num}__"` : match
+    );
+    return JSON.parse(safeStr);
+  }
+  function stringifySafe(obj) {
+    return JSON.stringify(obj).replace(BIGINT_UNQUOTE_RE, "$1");
+  }
+
+  function cleanLinkPage(link) {
+    return String(link || "")
+      .split("?")[0]
+      .split("#")[0]
+      .replace(/^\/+/, "");
+  }
+
+  try {
+    // v7：百亿补贴页的悬浮挂件（「低至5折 惊喜券」）、页面弹窗、退出挽留弹窗、底部条，一律去掉（服务器本来也常常回空）
+    if (url.includes("/api/brand-hermes-special-api/widget/getall")) {
+      const w = parseSafe(rawBody);
+      let hit = false;
+      if (
+        w &&
+        w.result &&
+        typeof w.result === "object" &&
+        !Array.isArray(w.result)
+      ) {
+        for (const k of Object.keys(w.result)) {
+          // float_widgets 等挂件、弹窗、底部条；其它（如 external-data 的数据）不动
+          if (/widget|pop|float|bar|notify|atmosphere|group/i.test(k)) {
+            delete w.result[k];
+            hit = true;
+          }
+        }
+      }
+      return $done(hit ? { body: stringifySafe(w) } : {});
+    }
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
+      if (
+        !rawBody.includes('"need_ad_logo":true') &&
+        !rawBody.includes('"card_type"')
+      ) {
+        const quickObj = parseSafe(rawBody);
+        const gl = quickObj && quickObj.data && quickObj.data.goods_list;
+        if (!Array.isArray(gl)) return $done({});
+        const hasNonGoodsBanner = gl.some(
+          (it) =>
+            !it ||
+            (it.type !== undefined &&
+              it.type !== 0 &&
+              !(it.data && it.data.goods_id))
+        );
+        if (!hasNonGoodsBanner) return $done({});
+        quickObj.data.goods_list = gl.filter(
+          (it) =>
+            it &&
+            (it.type === undefined ||
+              it.type === 0 ||
+              Boolean(it.data && it.data.goods_id))
+        );
+        return $done({ body: stringifySafe(quickObj) });
+      }
+    }
+
+    // 商品详情页响应动辄几百 KB：没有要删的字段时直接放行，不解析、不重写
+    if (url.includes("/api/oak/integration/render")) {
+      const needAi = args.hide_ai && rawBody.includes('"ai_entrance"');
+      if (
+        !needAi &&
+        !/"(?:bottom_section_list|bottom_section|float_info)"/.test(rawBody)
+      )
+        return $done({});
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
+        for (const skinKey of [
+          "bottom_skin",
+          "selected_bottom_skin",
+          "top_skin",
+          "icon_set_skin",
+          "home_screen_skin"
+        ]) {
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
+              (o) =>
+                o &&
+                (o.tab_id === 1 ||
+                  o.id === 0 ||
+                  o.opt_name === "推荐" ||
+                  cleanLinkPage(o.url) === "index.html")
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
+        // (c) 首页中部十宫格与 8.34.0 横滑金刚区去除（icon_set / slide_icon_set / icon_fold_zone）
+        if (args.hide_icon_set) {
+          for (const ik of ["icon_set", "slide_icon_set", "icon_fold_zone"]) {
+            if (ik in res) {
+              delete res[ik];
+              modified = true;
+            }
+          }
+        }
+
+        // (d) 彻底去除首页顶部「多多买菜（明天达）」「百亿补贴（大牌正品）」双横卡、双12大促横幅、新人专区与搜索框预填广告词
+        if (args.hide_banners) {
+          res.carousel_banner_visible = false;
+          if (
+            res.template_ext &&
+            typeof res.template_ext === "object" &&
+            res.template_ext.is_show_mc
+          ) {
+            res.template_ext.is_show_mc = false;
+            modified = true;
+          }
+          if (res.timeline_visible) {
+            res.timeline_visible = false;
+            modified = true;
+          }
+          for (const directKey of [
+            "recommend_fresh_info",
+            "recommend_fresh_info_lite",
+            "irregular_banner",
+            "irregular_banner_dy",
+            "new_user_zone",
+            "new_user_zone_dy",
+            "new_user_zone_v2",
+            "old_user_zone",
+            "old_user_zone_dy",
+            "old_user_zone_v2",
+            "ad_module",
+            "timeline"
+          ]) {
+            if (directKey in res) {
+              delete res[directKey];
+              modified = true;
+            }
+          }
+          if (!args.keep_subsidy) {
+            for (const subKey of [
+              "billion_subsidy_entrance",
+              "billion_subsidy_entrance_dy",
+              "billion_subsidy_entrance_lite"
+            ]) {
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
+              "old_user_zone",
+              "old_user_zone_dy",
+              "old_user_zone_v2",
+              "ad_module",
+              "jiyun_entrance",
+              "community_goods",
+              "timeline",
+              "recommend_fresh_info",
+              "recommend_fresh_info_lite",
+              "fresh_info",
+              "maicai_entrance"
+            ]);
+            if (args.hide_icon_set) {
+              dropModules.add("icon_set");
+              dropModules.add("slide_icon_set");
+              dropModules.add("icon_fold_zone");
+            }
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
+              if (mn.includes("fresh_info") || mn.includes("maicai"))
+                return false;
+              if (!args.keep_subsidy && mn.includes("billion_subsidy"))
+                return false;
+              return true;
+            });
+            if (res.module_order.length !== beforeLen) modified = true;
+          }
+          if (
+            res.search_bar_hot_query &&
+            typeof res.search_bar_hot_query === "object"
+          ) {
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
+      if (
+        args.clean_feed_ad &&
+        obj.data &&
+        Array.isArray(obj.data.goods_list)
+      ) {
+        const before = obj.data.goods_list.length;
+        obj.data.goods_list = obj.data.goods_list.filter((item) => {
+          if (!item) return false;
+          const d = item.data || {};
+          if (item.need_ad_logo === true || d.need_ad_logo === true)
+            return false;
+          if (item.type !== undefined && item.type !== 0 && !d.goods_id)
+            return false;
+          if (
+            item.card_type &&
+            item.card_type !== "goods" &&
+            /ad|banner|subject|marketing/i.test(String(item.card_type))
+          )
+            return false;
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
+          "monthly_card_entrance",
+          "personal_center_style_v2_vo",
+          "activity_section",
+          "floating_window",
+          "marketing_banner_vo",
+          "irregular_banner",
+          "new_user_zone",
+          "recommend_header",
+          "personal_banner"
+        ]) {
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
+          if (
+            Array.isArray(target.icon_set.top_personal_icons) &&
+            target.icon_set.top_personal_icons.length > 0
+          ) {
+            const junkNames =
+              /(果园|牧场|视频|消消乐|短剧|火车票|买菜|抽奖|领现金|省钱月卡|大转盘|免单)/;
+            target.icon_set.top_personal_icons =
+              target.icon_set.top_personal_icons
+                .filter(
+                  (ic) =>
+                    ic && !junkNames.test(String(ic.title || ic.name || ""))
+                )
+                .map((ic) => {
+                  const copy = Object.assign({}, ic);
+                  delete copy.red_spot;
+                  delete copy.corner_flag;
+                  delete copy.sub_title;
+                  delete copy.badge;
+                  return copy;
+                });
+            modified = true;
+          }
+        }
+        if (target.order_section && typeof target.order_section === "object") {
+          for (const ok of [
+            "banner",
+            "order_banner",
+            "promotion_banner",
+            "marketing_tip",
+            "foot_banner"
+          ]) {
+            if (ok in target.order_section) {
+              delete target.order_section[ok];
+              modified = true;
+            }
+          }
+        }
+      }
+      // v5：服务区（专属客服 / 收货地址 / 设置）最后加一个「去广告设置」
+      const pt = obj.result || obj;
+      if (
+        pt.icon_set &&
+        Array.isArray(pt.icon_set.third_personal_icons) &&
+        !pt.icon_set.third_personal_icons.some(
+          (ic) => ic && ic.app_name === "pddpure_settings"
+        )
+      ) {
+        pt.icon_set.third_personal_icons.push({
+          title: "去广告设置",
+          image: SET_ICON,
+          link: SET_URL,
+          log_sn: 99981,
+          app_name: "pddpure_settings"
+        });
+        modified = true;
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
+      if (
+        args.hide_ai &&
+        obj.control &&
+        typeof obj.control === "object" &&
+        "ai_entrance" in obj.control
+      ) {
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
+    } else if (/\/search(?:\?|$)/.test(url)) {
+      if ("expansion" in obj) {
+        delete obj.expansion;
+        modified = true;
+      }
+    }
+
+    return $done(modified ? { body: stringifySafe(obj) } : {});
+  } catch (_) {
+    return $done({});
+  }
+  // v5：App 内「去广告设置」页面（请求阶段本地应答，不经过拼多多服务器）
+  function settingsPage() {
+    const reply = (status, type, body) => {
+      const headers = { "Content-Type": type, "Cache-Control": "no-store" };
+      return IS_QX
+        ? $done({ status: "HTTP/1.1 " + status + " OK", headers, body })
+        : $done({ response: { status, headers, body } });
+    };
+    if (/\/pddpure\/reset/.test(url)) {
+      wStore("", SET_KEY);
+      return reply(200, "application/json; charset=utf-8", '{"ok":true}');
+    }
+    if (/\/pddpure\/save/.test(url)) {
+      const m = url.match(/[?&]d=([^&#]+)/);
+      let inc = {};
+      try {
+        inc = JSON.parse(decodeURIComponent((m && m[1]) || "") || "{}");
+      } catch (_) {
+        return reply(400, "application/json; charset=utf-8", '{"ok":false}');
+      }
+      wStore(JSON.stringify(normCfg(inc)), SET_KEY);
+      return reply(200, "application/json; charset=utf-8", '{"ok":true}');
+    }
+    const D = JSON.stringify(cfg);
+    const DF = JSON.stringify(DEFAULTS);
+    const sw = (key, title, desc) =>
+      '<div class="row" data-k="' +
+      key +
+      '"><div><span>' +
+      title +
+      "</span><small>" +
+      desc +
+      '</small></div><div class="sw"></div></div>';
+    const html =
+      '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,maximum-scale=1,user-scalable=no,viewport-fit=cover"><title>去广告设置</title><style>' +
+      ":root{--bg:#f2f2f7;--card:#fff;--fg:#1c1c1e;--sub:#8e8e93;--line:#e5e5ea;--seg:#e3e3e8;--segon:#fff;--acc:#e02e24}" +
+      "@media(prefers-color-scheme:dark){:root{--bg:#000;--card:#1c1c1e;--fg:#f2f2f7;--sub:#98989f;--line:#38383a;--seg:#2c2c2e;--segon:#636366}}" +
+      '*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}body{margin:0;background:var(--bg);color:var(--fg);font:16px -apple-system,"PingFang SC",sans-serif;padding:12px 16px calc(96px + env(safe-area-inset-bottom))}' +
+      ".sec{font-size:13px;color:var(--sub);margin:18px 4px 8px}.sec:first-child{margin-top:6px}.card{background:var(--card);border-radius:12px;overflow:hidden}" +
+      ".row{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:13px 16px}.row+.row,.row+.blk,.blk+.row{border-top:.5px solid var(--line)}.row span,.blk span{font-size:15px}.row small,.blk small{display:block;font-size:12px;color:var(--sub);margin-top:3px;line-height:1.4}" +
+      '.sw{position:relative;flex:none;width:51px;height:31px;border-radius:16px;background:var(--line);transition:background .2s}.sw:after{content:"";position:absolute;top:2px;left:2px;width:27px;height:27px;border-radius:50%;background:#fff;box-shadow:0 2px 4px rgba(0,0,0,.2);transition:transform .2s}.on .sw{background:#34c759}.on .sw:after{transform:translateX(20px)}' +
+      ".blk{padding:13px 16px}.seg{display:flex;margin-top:10px;padding:2px;border-radius:9px;background:var(--seg)}.seg button{flex:1;height:32px;border:0;border-radius:7px;background:transparent;color:var(--fg);font-size:13px;white-space:nowrap}.seg button.on{background:var(--segon);font-weight:600;box-shadow:0 1px 3px rgba(0,0,0,.12)}" +
+      ".tip{padding:13px 16px;font-size:14px;line-height:1.6}.tip a{color:var(--acc);word-break:break-all}.tip button{margin-top:10px;height:32px;padding:0 12px;border-radius:8px;border:1px solid var(--line);background:transparent;color:var(--fg);font-size:13px}" +
+      ".note{font-size:12px;color:var(--sub);margin:10px 4px;line-height:1.5}#toast{position:fixed;left:50%;top:42%;transform:translateX(-50%);background:rgba(0,0,0,.82);color:#fff;padding:10px 18px;border-radius:10px;font-size:14px;display:none;z-index:99;white-space:nowrap}" +
+      ".bar{position:fixed;left:0;right:0;bottom:0;display:flex;gap:10px;padding:10px 16px calc(10px + env(safe-area-inset-bottom));background:var(--bg);border-top:.5px solid var(--line)}" +
+      ".bar button{flex:1;height:46px;border:0;border-radius:12px;font-size:16px;font-weight:600}.save{background:var(--acc);color:#fff}.reset{background:var(--card);color:var(--fg)}" +
+      "</style></head><body>" +
+      '<div class="sec">首页</div><div class="card">' +
+      sw(
+        "show_icons",
+        "顶部横栏",
+        "搜索框下面「限时秒杀 · 9块9特卖 …」那一排图标。打开：显示；关闭（默认）：不显示"
+      ) +
+      sw(
+        "show_subsidy",
+        "「百亿补贴」专区",
+        "横栏下面「百亿补贴 · 官方补贴 100%正品」那一块商品。打开：显示；关闭（默认）：不显示"
+      ) +
+      '<div class="blk"><span>顶部分类栏</span><small>「推荐 · 食品 · 水果 · 女装」那一排</small><div class="seg" id="topSeg"><button type="button" data-v="2">去掉图标（默认）</button><button type="button" data-v="1">只留推荐</button><button type="button" data-v="0">原样</button></div></div>' +
+      "</div>" +
+      '<div class="sec">商品页</div><div class="card">' +
+      sw(
+        "show_ai",
+        "右下角「问一问」按钮",
+        "打开（默认）：显示 AI 助手按钮；关闭：不显示"
+      ) +
+      "</div>" +
+      '<div class="sec">广告又出现了？</div><div class="card"><div class="tip">目前已知，盲目扩大封锁 IP 可能会导致某些软件的域名出错，因此<b>不再支持添加 IP 名单</b>。若发现拼多多有广告，可以借助 AI 排查没被拦截的加密域名，把仓库 Fork 到自己名下，自己增减 IP。<br><br>仓库地址：<a href="' +
+      REPO_URL +
+      '">' +
+      REPO_URL +
+      "</a></div></div>" +
+      '<div class="note">保存后把拼多多从后台划掉重新打开生效。Surge、Loon 都只认这一页的开关，模块 / 插件里不用再设参数。</div>' +
+      '<div class="bar"><button type="button" class="reset" id="reset">恢复默认</button><button type="button" class="save" id="save">保存</button></div><div id="toast"></div>' +
+      "<script>var S=" +
+      D +
+      ",DF=" +
+      DF +
+      ";" +
+      'var rows=document.querySelectorAll(".row[data-k]"),segs=document.querySelectorAll("#topSeg button");' +
+      'function r(){for(var i=0;i<rows.length;i++){rows[i].className=S[rows[i].getAttribute("data-k")]?"row on":"row"}for(var j=0;j<segs.length;j++){segs[j].className=String(S.top_opts)===segs[j].getAttribute("data-v")?"on":""}}' +
+      'for(var i=0;i<rows.length;i++){rows[i].onclick=function(){var k=this.getAttribute("data-k");S[k]=!S[k];r()}}' +
+      'for(var j=0;j<segs.length;j++){segs[j].onclick=function(){S.top_opts=Number(this.getAttribute("data-v"));r()}}r();' +
+      'function toast(m){var t=document.getElementById("toast");t.textContent=m;t.style.display="block";setTimeout(function(){t.style.display="none"},1700)}' +
+      'function req(u,cb){try{var x=new XMLHttpRequest();x.open("GET",u,true);x.timeout=8000;x.onload=function(){var j=null;try{j=JSON.parse(x.responseText)}catch(e){}cb(j)};x.onerror=x.ontimeout=function(){cb(null)};x.send()}catch(e){cb(null)}}' +
+      'document.getElementById("save").onclick=function(){req("/pddpure/save?d="+encodeURIComponent(JSON.stringify(S))+"&t="+Date.now(),function(j){toast(j&&j.ok?"已保存，重开拼多多生效":"保存失败：代理软件没接管这个页面")})};' +
+      'var armed=0;document.getElementById("reset").onclick=function(){var b=this;if(!armed){armed=1;b.textContent="再点一次确认";setTimeout(function(){armed=0;b.textContent="恢复默认"},2500);return}' +
+      'req("/pddpure/reset?t="+Date.now(),function(j){toast(j&&j.ok?"已恢复默认":"恢复失败：代理软件没接管这个页面");if(j&&j.ok){S=JSON.parse(JSON.stringify(DF));r()}})};' +
+      "</script></body></html>";
+    return reply(200, "text/html; charset=utf-8", html);
+  }
+})();

  ```
  </details>
- 原始 Res/vendor/source/Hey-sayiwanna/TencentVideoAdBlock.sgmodule · 更新成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -1,7 +1,7 @@
-#!name=腾讯视频去广告（协议净化版）v1.21
-#!desc=基于 ZenmoFeiShi 协议逻辑适配 Surge 二进制接口（v1.21）：顶部频道栏不再被强推新剧 / 活动专题标签；去除开屏广告、前贴/中插/暂停广告、首页焦点与信息流广告、视频详情页横幅与双列推荐流广告及个人中心广告。默认保留底栏全部入口，可在模块参数中按需开启底栏精简。
-#!arguments=cut_tabs:0,drop_more:1
-#!arguments-desc=cut_tabs: 是否精简底部导航栏（0=保留全部底栏含短剧与消息，1=仅保留首页/会员专区/个人中心）\ndrop_more: 是否隐藏个人中心底部“更多功能”区域（1=隐藏，0=保留）
+#!name=腾讯视频去广告（协议净化版）v1.22
+#!desc=基于 ZenmoFeiShi 协议逻辑适配 Surge 二进制接口（v1.22）：顶部频道栏不再被强推新剧 / 活动专题标签；去除开屏广告、前贴/中插/暂停广告、首页焦点与信息流广告、视频详情页横幅与双列推荐流广告及个人中心广告。v1.22：底栏只留首页、会员中心、个人中心，想留哪几个在模块参数「底栏」里改。
+#!arguments=底栏:首页+会员中心+个人中心,更多功能:隐藏
+#!arguments-desc=底栏：要保留的底栏入口，用 + 连起来。可选：首页、短剧、会员中心、好物、个人中心（首页和个人中心总会保留，底栏最少 3 个）。\n例：首页+会员中心+个人中心（默认）、首页+短剧+个人中心（短剧换掉会员中心）、首页+好物+个人中心、首页+短剧+会员中心+个人中心；填「全部」= 底栏保持原样。\n\n更多功能：个人中心底部「更多功能」那一块，填「隐藏」（默认）或「保留」。
 
 [Rule]
 DOMAIN,iacc.stgw.qq.com,REJECT
@@ -11,9 +11,9 @@
 DOMAIN,disp-qryapi.3g.qq.com,REJECT
 
 [Script]
-TxVideo-tRPC-Req = type=http-request,pattern=^https?:\/\/i\.video\.qq\.com\/(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=524288,timeout=10,argument="cut_tabs={{cut_tabs}}&drop_more={{drop_more}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.21.js,script-update-interval=86400
-TxVideo-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|config\.ab\.qq\.com\/tab\/GetTabRemoteConfig)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=2097152,timeout=10,argument="cut_tabs={{cut_tabs}}&drop_more={{drop_more}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.21.js,script-update-interval=86400
-TxVideo-RDelivery-Resp = type=http-response,pattern=^https:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get(?:\?.*)?$,requires-body=1,max-size=262144,timeout=10,argument="cut_tabs={{cut_tabs}}&drop_more={{drop_more}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.21.js,script-update-interval=86400
+TxVideo-tRPC-Req = type=http-request,pattern=^https?:\/\/i\.video\.qq\.com\/(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=524288,timeout=10,argument="底栏={{{底栏}}}&更多功能={{{更多功能}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.22.js,script-update-interval=86400
+TxVideo-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|config\.ab\.qq\.com\/tab\/GetTabRemoteConfig)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=2097152,timeout=10,argument="底栏={{{底栏}}}&更多功能={{{更多功能}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.22.js,script-update-interval=86400
+TxVideo-RDelivery-Resp = type=http-response,pattern=^https:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get(?:\?.*)?$,requires-body=1,max-size=262144,timeout=10,argument="底栏={{{底栏}}}&更多功能={{{更多功能}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.22.js,script-update-interval=86400
 
 [MITM]
 hostname = %APPEND% i.video.qq.com,iacc.qq.com,config.ab.qq.com,rdelivery.qq.com

  ```
  </details>
- 处理 Res/vendor/parsed/Hey-sayiwanna/TencentVideoAdBlock.sgmodule · 更新成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -1,7 +1,7 @@
-#!name=腾讯视频去广告（协议净化版）v1.21
-#!desc=基于 ZenmoFeiShi 协议逻辑适配 Surge 二进制接口（v1.21）：顶部频道栏不再被强推新剧 / 活动专题标签；去除开屏广告、前贴/中插/暂停广告、首页焦点与信息流广告、视频详情页横幅与双列推荐流广告及个人中心广告。默认保留底栏全部入口，可在模块参数中按需开启底栏精简。
-#!arguments=cut_tabs:0,drop_more:1
-#!arguments-desc=cut_tabs: 是否精简底部导航栏（0=保留全部底栏含短剧与消息，1=仅保留首页/会员专区/个人中心）\ndrop_more: 是否隐藏个人中心底部“更多功能”区域（1=隐藏，0=保留）
+#!name=腾讯视频去广告（协议净化版）v1.22
+#!desc=基于 ZenmoFeiShi 协议逻辑适配 Surge 二进制接口（v1.22）：顶部频道栏不再被强推新剧 / 活动专题标签；去除开屏广告、前贴/中插/暂停广告、首页焦点与信息流广告、视频详情页横幅与双列推荐流广告及个人中心广告。v1.22：底栏只留首页、会员中心、个人中心，想留哪几个在模块参数「底栏」里改。
+#!arguments=底栏:首页+会员中心+个人中心,更多功能:隐藏
+#!arguments-desc=底栏：要保留的底栏入口，用 + 连起来。可选：首页、短剧、会员中心、好物、个人中心（首页和个人中心总会保留，底栏最少 3 个）。\n例：首页+会员中心+个人中心（默认）、首页+短剧+个人中心（短剧换掉会员中心）、首页+好物+个人中心、首页+短剧+会员中心+个人中心；填「全部」= 底栏保持原样。\n\n更多功能：个人中心底部「更多功能」那一块，填「隐藏」（默认）或「保留」。
 
 [Rule]
 DOMAIN,iacc.stgw.qq.com,REJECT
@@ -11,9 +11,9 @@
 DOMAIN,disp-qryapi.3g.qq.com,REJECT
 
 [Script]
-TxVideo-tRPC-Req = type=http-request,pattern=^https?:\/\/i\.video\.qq\.com\/(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=524288,timeout=10,argument="cut_tabs={{cut_tabs}}&drop_more={{drop_more}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.21.js,script-update-interval=86400
-TxVideo-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|config\.ab\.qq\.com\/tab\/GetTabRemoteConfig)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=2097152,timeout=10,argument="cut_tabs={{cut_tabs}}&drop_more={{drop_more}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.21.js,script-update-interval=86400
-TxVideo-RDelivery-Resp = type=http-response,pattern=^https:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get(?:\?.*)?$,requires-body=1,max-size=262144,timeout=10,argument="cut_tabs={{cut_tabs}}&drop_more={{drop_more}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.21.js,script-update-interval=86400
+TxVideo-tRPC-Req = type=http-request,pattern=^https?:\/\/i\.video\.qq\.com\/(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=524288,timeout=10,argument="底栏={{{底栏}}}&更多功能={{{更多功能}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.22.js,script-update-interval=86400
+TxVideo-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|config\.ab\.qq\.com\/tab\/GetTabRemoteConfig)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=2097152,timeout=10,argument="底栏={{{底栏}}}&更多功能={{{更多功能}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.22.js,script-update-interval=86400
+TxVideo-RDelivery-Resp = type=http-response,pattern=^https:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get(?:\?.*)?$,requires-body=1,max-size=262144,timeout=10,argument="底栏={{{底栏}}}&更多功能={{{更多功能}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.22.js,script-update-interval=86400
 
 [MITM]
 hostname = %APPEND% i.video.qq.com,iacc.qq.com,config.ab.qq.com,rdelivery.qq.com

  ```
  </details>
- 原始 Res/vendor/source/Hey-sayiwanna/Txvideoad.surge.v1.21.js · 删除成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -1,924 +0,0 @@
-/*
- * Txvideoad.surge.v1.21.js（v1.21：删除顶部频道栏里被强推的新剧 / 活动专题标签；其余逻辑与 Txvideoad.surge.js 相同）
- * Upstream logic: TG@ZenMoFiShi (TxvideoAD.snippet / Txvideoad.js, 2026-11-03)
- * Surge adaptation: Dual support for Surge ($request.body / $response.body Uint8Array)
- * and Quantumult X (bodyBytes ArrayBuffer), plus Surge module arguments.
- */
-(() => {
-  function parseArgs(raw) {
-    const out = { cut_tabs: "0", drop_more: "1" };
-    if (typeof raw !== "string" || !raw) return out;
-    for (const part of raw.split("&")) {
-      const eq = part.indexOf("=");
-      if (eq > 0) out[decodeURIComponent(part.slice(0, eq).trim())] = decodeURIComponent(part.slice(eq + 1).trim());
-    }
-    return out;
-  }
-  const ARGS = parseArgs(typeof $argument !== "undefined" ? $argument : "");
-  const ENABLE_CUT_TABS = ARGS.cut_tabs === "1" || ARGS.cut_tabs === "true";
-  const ENABLE_DROP_MORE = ARGS.drop_more !== "0" && ARGS.drop_more !== "false";
-
-  const TAB_DROP_KEYS = ENABLE_CUT_TABS ? ["smallvideo_entrance", "goods_entrance"] : [];
-  const TAB_DROP_TITLES = ENABLE_CUT_TABS ? ["短剧", "好物"] : [];
-  const TAB_CUT_WHITELIST = "0;2;4";
-  const AD_ANY = ["AdResponseInfo", "InnerAdPromotionEventList", "InnerAdCommonPromotionEventActivityList", "LoadingConfig", "PreloadResourceInfo", "AdFeedInfo"];
-  const DROP_MODULES = ENABLE_DROP_MORE ? ["user_center_more_function"] : [];
-  const AD_MODULE_IDS = ["outerPaster"];
-  const FEED_MODULE_TAGS = ["waterfall_feeds_module_mergeid"];
-  const MARKERS = ["AdFeedInfo", "AdResponseInfo", "InnerAd", "LoadingConfig", "PreloadResourceInfo", "GetTabListRsp", "_ad", "teenager_popup_ctrl"].concat(DROP_MODULES);
-  const BLOCK_FUNCS = [
-    "/trpc.business_splash.ad_ssp_splash.splashService/GetSplashPreload",
-    "/trpc.business_splash.ad_ssp_splash.splashService/GetSplashRealtimePoll",
-    "/trpc.business_inside_video.ad_ssp_time_point.push_ad_point/GetPushAd",
-    "/trpc.business_inside_video.ad_ssp_time_point.push_ad_point/GetPushAdPoint",
-    "/trpc.business_inside_video.ad_ssp_widget.Widget/GetSpeedPanelAd",
-    "/trpc.business_feeds.video_ad_ssp_feeds.ServerAdFeedsVideo/GetSlotAdData",
-    "/trpc.business_feeds.video_ad_ssp_feeds.ServerAdFeedsVideo/GetSearchAdData",
-    "/trpc.business_feeds.video_ad_ssp_feeds.ServerAdFeedsVideo/GetDownloadAdData",
-    "/trpc.business_feeds.video_ad_ssp_feeds.Independent/GetAds",
-    "/trpc.business_feeds.video_ad_ssp_feeds.Independent/GetUnifiedRefreshAds",
-    "/trpc.vipcontent.promotional_slot.PromotionalSlot/InPlayTouchpoints",
-    "/trpc.vip_ad_promotion.promotion.PromotionHub/GetPromotionHub",
-    "/trpc.video_pay_ffgn.vipcenter.VCUpgradeDialogService/getUpgradeDialogData",
-    "/trpc.activity.memberExperience.ActivityTcp/getHomeGrowPopupUrl",
-    "/trpc.reward_ad_ssp.reward_judgment.pendant/GetRewardPendant",
-    "/trpc.business_feeds.video_ad_ssp_feeds.ServerAdFeedsVideo/GetPersonalCenterAdData"
-  ];
-  const JCE_TEEN_CONFIG = 89738;
-  const JCE_PLAY_TIPS = 126577;
-  // 播放器贴片广告(前贴/中插)，body tag2 为广告单列表
-  const JCE_ROLL_ADS = [129278, 130273];
-  // 暂停广告，body tag1.tag1 为包着广告单列表的 simple list
-  const JCE_PAUSE_AD = 129196;
-  const JCE_SPLASH = 129279;
-  const DROP = {};
-
-  function utf8(s) {
-    const e = encodeURIComponent(s), a = [];
-    for (let i = 0; i < e.length; i++) {
-      if (e[i] === "%") { a.push(parseInt(e.substr(i + 1, 2), 16)); i += 2; }
-      else a.push(e.charCodeAt(i));
-    }
-    return new Uint8Array(a);
-  }
-  function text(b, s, e) {
-    let r = "";
-    for (let i = s; i < e; i++) r += "%" + (b[i] < 16 ? "0" : "") + b[i].toString(16);
-    try { return decodeURIComponent(r); } catch (x) { return null; }
-  }
-  function ascii(b, s, e) {
-    let r = "";
-    for (let i = s; i < e; i++) { if (b[i] < 32 || b[i] > 126) return null; r += String.fromCharCode(b[i]); }
-    return r;
-  }
-  function concat(parts) {
-    let n = 0;
-    for (const p of parts) n += p.length;
-    const o = new Uint8Array(n);
-    let k = 0;
-    for (const p of parts) { o.set(p, k); k += p.length; }
-    return o;
-  }
-  function find(h, n, s, e) {
-    const f = n[0], m = n.length;
-    outer: for (let i = s; i <= e - m; i++) {
-      if (h[i] !== f) continue;
-      for (let j = 1; j < m; j++) if (h[i + j] !== n[j]) continue outer;
-      return i;
-    }
-    return -1;
-  }
-  function u32(b, p) { return ((b[p] << 24) >>> 0) + (b[p + 1] << 16) + (b[p + 2] << 8) + b[p + 3]; }
-  function put32(b, p, v) { b[p] = (v >>> 24) & 255; b[p + 1] = (v >>> 16) & 255; b[p + 2] = (v >>> 8) & 255; b[p + 3] = v & 255; }
-  function toU8(x) {
-    if (!x) return null;
-    const tag = Object.prototype.toString.call(x);
-    if (tag === "[object Uint8Array]") return x;
-    if (tag === "[object ArrayBuffer]") return new Uint8Array(x);
-    if (ArrayBuffer.isView(x)) return new Uint8Array(x.buffer, x.byteOffset, x.byteLength);
-    return null;
-  }
-  function toBuf(u) { return u.buffer.slice(u.byteOffset, u.byteOffset + u.byteLength); }
-
-  const LB = [3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43, 51, 59, 67, 83, 99, 115, 131, 163, 195, 227, 258];
-  const LE = [0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 0];
-  const DB = [1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257, 385, 513, 769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385, 24577];
-  const DE = [0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13];
-  const CLO = [16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15];
-  function huff(len, n) {
-    const count = new Uint16Array(16), offs = new Uint16Array(16), sym = new Uint16Array(n);
-    for (let i = 0; i < n; i++) count[len[i]]++;
-    count[0] = 0;
-    for (let i = 1; i < 16; i++) offs[i] = offs[i - 1] + count[i - 1];
-    for (let i = 0; i < n; i++) if (len[i]) sym[offs[len[i]]++] = i;
-    return { count: count, sym: sym };
-  }
-  function inflate(src, start) {
-    let ip = start, bb = 0, bc = 0, op = 0, out = new Uint8Array(src.length * 4 + 4096);
-    function room(n) {
-      if (op + n <= out.length) return;
-      let l = out.length * 2;
-      while (l < op + n) l *= 2;
-      const o = new Uint8Array(l);
-      o.set(out.subarray(0, op));
-      out = o;
-    }
-    function bits(n) {
-      while (bc < n) { if (ip >= src.length) throw new Error("inflate eof"); bb |= src[ip++] << bc; bc += 8; }
-      const v = bb & ((1 << n) - 1);
-      bb >>>= n; bc -= n;
-      return v;
-    }
-    function dec(h) {
-      let code = 0, first = 0, index = 0;
-      for (let l = 1; l < 16; l++) {
-        code |= bits(1);
-        const c = h.count[l];
-        if (code - c < first) return h.sym[index + (code - first)];
-        index += c; first += c; first <<= 1; code <<= 1;
-      }
-      throw new Error("inflate code");
-    }
-    let fl = null, fd = null;
-    for (;;) {
-      const last = bits(1), type = bits(2);
-      if (type === 0) {
-        bb = 0; bc = 0;
-        const n = src[ip] | (src[ip + 1] << 8);
-        ip += 4;
-        if (ip + n > src.length) throw new Error("inflate stored");
-        room(n); out.set(src.subarray(ip, ip + n), op); op += n; ip += n;
-      } else if (type === 1 || type === 2) {
-        let hl, hd;
-        if (type === 1) {
-          if (!fl) {
-            const l = new Uint8Array(288);
-            for (let i = 0; i < 288; i++) l[i] = i < 144 ? 8 : i < 256 ? 9 : i < 280 ? 7 : 8;
-            fl = huff(l, 288);
-            const d = new Uint8Array(30).fill(5);
-            fd = huff(d, 30);
-          }
-          hl = fl; hd = fd;
-        } else {
-          const nl = bits(5) + 257, nd = bits(5) + 1, nc = bits(4) + 4;
-          const cl = new Uint8Array(19);
-          for (let i = 0; i < nc; i++) cl[CLO[i]] = bits(3);
-          const ch = huff(cl, 19), ls = new Uint8Array(nl + nd);
-          for (let i = 0; i < nl + nd;) {
-            const s = dec(ch);
-            if (s < 16) ls[i++] = s;
-            else {
-              let r, v = 0;
-              if (s === 16) { if (!i) throw new Error("inflate rep"); v = ls[i - 1]; r = 3 + bits(2); }
-              else if (s === 17) r = 3 + bits(3);
-              else r = 11 + bits(7);
-              if (i + r > nl + nd) throw new Error("inflate rep");
-              while (r--) ls[i++] = v;
-            }
-          }
-          hl = huff(ls.subarray(0, nl), nl); hd = huff(ls.subarray(nl), nd);
-        }
-        for (;;) {
-          let s = dec(hl);
-          if (s < 256) { room(1); out[op++] = s; }
-          else if (s === 256) break;
-          else {
-            s -= 257;
-            if (s >= 29) throw new Error("inflate len");
-            const len = LB[s] + bits(LE[s]), ds = dec(hd);
-            if (ds >= 30) throw new Error("inflate dist");
-            const dist = DB[ds] + bits(DE[ds]);
-            if (dist > op) throw new Error("inflate back");
-            room(len);
-            for (let i = 0; i < len; i++, op++) out[op] = out[op - dist];
-          }
-        }
-      } else throw new Error("inflate type");
-      if (last) break;
-    }
-    return { data: out.subarray(0, op), end: ip };
-  }
-  function gunzip(b) {
-    if (b[0] !== 0x1f || b[1] !== 0x8b || b[2] !== 8) throw new Error("not gzip");
-    const f = b[3];
-    let p = 10;
-    if (f & 4) p += 2 + (b[p] | (b[p + 1] << 8));
-    if (f & 8) { while (b[p]) p++; p++; }
-    if (f & 16) { while (b[p]) p++; p++; }
-    if (f & 2) p += 2;
-    const r = inflate(b, p);
-    if (r.end + 8 > b.length) throw new Error("gzip trailer");
-    const isize = (b[r.end + 4] | (b[r.end + 5] << 8) | (b[r.end + 6] << 16) | (b[r.end + 7] << 24)) >>> 0;
-    if (isize !== (r.data.length >>> 0)) throw new Error("gzip size");
-    return r.data;
-  }
-  let CRC = null;
-  function crc32(b) {
-    if (!CRC) {
-      CRC = new Uint32Array(256);
-      for (let n = 0; n < 256; n++) { let c = n; for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1; CRC[n] = c >>> 0; }
-    }
-    let c = 0xffffffff;
-    for (let i = 0; i < b.length; i++) c = CRC[(c ^ b[i]) & 255] ^ (c >>> 8);
-    return (c ^ 0xffffffff) >>> 0;
-  }
-  function gzip(d) {
-    const blocks = Math.max(1, Math.ceil(d.length / 65535));
-    const o = new Uint8Array(10 + blocks * 5 + d.length + 8);
-    o.set([0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 255]);
-    let p = 10;
-    for (let i = 0; i < blocks; i++) {
-      const s = i * 65535, n = Math.min(65535, d.length - s);
-      o[p++] = i === blocks - 1 ? 1 : 0;
-      o[p++] = n & 255; o[p++] = n >> 8; o[p++] = ~n & 255; o[p++] = (~n >> 8) & 255;
-      o.set(d.subarray(s, s + n), p); p += n;
-    }
-    const c = crc32(d), z = d.length >>> 0;
-    o[p++] = c & 255; o[p++] = (c >>> 8) & 255; o[p++] = (c >>> 16) & 255; o[p++] = c >>> 24;
-    o[p++] = z & 255; o[p++] = (z >>> 8) & 255; o[p++] = (z >>> 16) & 255; o[p++] = z >>> 24;
-    return o;
-  }
-
-  let VP = 0;
-  function rv(b, p, e) {
-    let x = 0, m = 1, c;
-    do {
-      if (p >= e || m > 72057594037927936) return -1;
-      c = b[p++];
-      x += (c & 127) * m;
-      m *= 128;
-    } while (c & 128);
-    VP = p;
-    return x;
-  }
-  function ev(v) {
-    const a = [];
-    while (v >= 128) { a.push((v % 128) | 128); v = Math.floor(v / 128); }
-    a.push(v);
-    return new Uint8Array(a);
-  }
-  function lenField(f, d) { return concat([ev(f * 8 + 2), ev(d.length), d]); }
-  function parse(b, s, e) {
-    const out = [];
-    let p = s;
-    while (p < e) {
-      const ts = p, k = rv(b, p, e);
-      if (k < 8) return null;
-      p = VP;
-      const f = Math.floor(k / 8), w = k % 8;
-      if (w === 0) {
-        const v = rv(b, p, e);
-        if (v < 0) return null;
-        out.push({ f: f, w: w, s: ts, vs: p, e: VP, v: v });
-        p = VP;
-      } else if (w === 1 || w === 5) {
-        const n = w === 1 ? 8 : 4;
-        if (p + n > e) return null;
-        out.push({ f: f, w: w, s: ts, vs: p, e: p + n });
-        p += n;
-      } else if (w === 2) {
-        const l = rv(b, p, e);
-        if (l < 0) return null;
-        p = VP;
-        if (p + l > e) return null;
-        out.push({ f: f, w: w, s: ts, vs: p, e: p + l });
-        p += l;
-      } else return null;
-    }
-    return out;
-  }
-  function rebuild(b, s, e, fields, edits) {
-    const parts = [];
-    let last = s, changed = false;
-    for (const x of fields) {
-      if (!edits.has(x)) continue;
-      const r = edits.get(x);
-      parts.push(b.subarray(last, x.s));
-      if (r !== DROP) parts.push(r);
-      last = x.e;
-      changed = true;
-    }
-    if (!changed) return null;
-    parts.push(b.subarray(last, e));
-    return concat(parts);
-  }
-
-  const TYPE = utf8("type.googleapis.com/");
-  let ANYV = 0;
-  function anyName(b, s, e) {
-    if (b[s] !== 0x0a) return null;
-    const l = rv(b, s + 1, e);
-    if (l < 21 || VP + l > e) return null;
-    const p = VP;
-    if (find(b, TYPE, p, p + TYPE.length) !== p) return null;
-    const t = ascii(b, p, p + l);
-    if (!t) return null;
-    ANYV = p + l;
-    return t.slice(Math.max(t.lastIndexOf("."), t.lastIndexOf("/")) + 1);
-  }
-
-  let MARK = {}, ALL = [];
-  function indexMarkers(b, s, e) {
-    MARK = {}; ALL = [];
-    for (const m of MARKERS) {
-      const nb = utf8(m), arr = [];
-      for (let p = s; (p = find(b, nb, p, e)) >= 0; p += nb.length) arr.push(p);
-      MARK[m] = arr;
-      ALL = ALL.concat(arr);
-    }
-    ALL.sort((x, y) => x - y);
-  }
-  function inRange(arr, s, e) {
-    let lo = 0, hi = arr.length;
-    while (lo < hi) { const mid = (lo + hi) >> 1; if (arr[mid] < s) lo = mid + 1; else hi = mid; }
-    return lo < arr.length && arr[lo] < e;
-  }
-  function has(m, s, e) { return inRange(m ? MARK[m] || [] : ALL, s, e); }
-
-  function kidsOf(b, recs, f) {
-    const r = [];
-    for (const x of recs) if (x.f === f && x.w === 2) { const k = parse(b, x.vs, x.e); if (k) r.push(k); }
-    return r;
-  }
-  function blocksAt(b, kids) {
-    let level = [kids];
-    for (const f of [2, 5, 1]) {
-      const next = [];
-      for (const k of level) for (const c of kidsOf(b, k, f)) next.push(c);
-      level = next;
-      if (!level.length) break;
-    }
-    return level;
-  }
-  function adBlock(b, k) { return k.some(x => (x.f === 3 || x.f === 4) && x.w === 2 && AD_ANY.indexOf(anyName(b, x.vs, x.e)) >= 0); }
-  function adAtPath(b, kids) { return blocksAt(b, kids).some(k => adBlock(b, k)); }
-  function adOnlyAtPath(b, kids) {
-    const l = blocksAt(b, kids);
-    return l.length > 0 && l.every(k => adBlock(b, k));
-  }
-  function wrapsAny(b, k) {
-    if (anyName(b, k.vs, k.e)) return true;
-    const w = parse(b, k.vs, k.e);
-    return !!w && w.some(z => z.f === 2 && z.w === 2 && anyName(b, z.vs, z.e));
-  }
-  function isAdElement(b, x, kids) {
-    for (const k of kids) {
-      if (k.w !== 2 || (k.f !== 1 && k.f !== 2 && k.f !== 10)) continue;
-      if (k.f === 10 && has("AdFeedInfo", k.vs, k.e) && wrapsAny(b, k)) return true;
-      const t = anyName(b, k.vs, k.e);
-      if (t && AD_ANY.indexOf(t) >= 0) return true;
-    }
-    const f1 = kids.find(k => k.f === 1 && k.w === 2), f2 = kids.find(k => k.f === 2 && k.w === 2);
-    if (f1 && f2 && f2.e - f2.vs > 3 && f2.e - f2.vs < 64) {
-      const t = ascii(b, f2.vs, f2.e), id = ascii(b, f1.vs, f1.e);
-      if (t && id && DROP_MODULES.indexOf(t) >= 0 && /\.\d+\.\d+$/.test(id)) return true;
-      if (t && id !== null && /^[a-z0-9_]+$/.test(t) && /(^ad_|_ad_|_ad$|^mod_ad|adfeed$)/.test(t) && (id === "" || /\.\d+\.\d+$/.test(id) || /^(?:ad_block_|mod_ad)/.test(id))) return true;
-      if (id && /^(?:ad_block_\d+|mod_adfeed)$/.test(id) && has("AdFeedInfo", x.vs, x.e)) return true;
-    }
-    if ((!f1 || f1.e === f1.vs || AD_MODULE_IDS.indexOf(ascii(b, f1.vs, f1.e)) >= 0) && has("AdFeedInfo", x.vs, x.e) && adAtPath(b, kids)) return true;
-    if (adOnlyAtPath(b, kids)) return true;
-    if (x.f === 1 && adBlock(b, kids)) return true;
-    return false;
-  }
-  function tabFix(b, x) {
-    if (anyName(b, x.vs, x.e) !== "GetTabListRsp") return null;
-    const rest = parse(b, ANYV, x.e);
-    const v = rest && rest.find(r => r.f === 2 && r.w === 2);
-    if (!v) return null;
-    const vf = parse(b, v.vs, v.e);
-    if (!vf) return null;
-    const items = vf.filter(r => r.f === 1 && r.w === 2), drop = new Set();
-    for (const it of items) {
-      const ik = parse(b, it.vs, it.e);
-      if (!ik) return null;
-      let key = "", title = "";
-      for (const r of ik) {
-        if (r.f === 3 && r.w === 2) title = text(b, r.vs, r.e) || "";
-        if (r.f === 22 && r.w === 2) {
-          const rk = parse(b, r.vs, r.e), k1 = rk && rk.find(z => z.f === 1 && z.w === 2);
-          if (k1) key = ascii(b, k1.vs, k1.e) || "";
-        }
-      }
-      if (TAB_DROP_KEYS.indexOf(key) >= 0 || TAB_DROP_TITLES.indexOf(title) >= 0) drop.add(it);
-    }
-    if (!drop.size) return null;
-    const edits = new Map();
-    let idx = 0;
-    for (const it of items) {
-      if (drop.has(it)) { edits.set(it, DROP); continue; }
-      const ik = parse(b, it.vs, it.e), parts = [];
-      if (idx > 0) parts.push(ev(16), ev(idx));
-      for (const r of ik) if (!(r.f === 2 && r.w === 0)) parts.push(b.subarray(r.s, r.e));
-      edits.set(it, lenField(1, concat(parts)));
-      idx++;
-    }
-    const nv = rebuild(b, v.vs, v.e, vf, edits);
-    return lenField(x.f, concat([b.subarray(x.vs, v.s), lenField(2, nv), b.subarray(v.e, x.e)]));
-  }
-  function clean(b, s, e, depth) {
-    if (depth > 48 || !has(null, s, e)) return null;
-    const fs = parse(b, s, e);
-    if (!fs) return null;
-    const edits = new Map();
-    for (const x of fs) {
-      if (x.w !== 2 || x.e - x.vs < 2 || !has(null, x.vs, x.e)) continue;
-      const kids = parse(b, x.vs, x.e);
-      if (!kids || !kids.length) continue;
-      if (isAdElement(b, x, kids)) { edits.set(x, DROP); continue; }
-      if (has("GetTabListRsp", x.vs, x.e)) {
-        const t = tabFix(b, x);
-        if (t) { edits.set(x, t); continue; }
-      }
-      const r = clean(b, x.vs, x.e, depth + 1);
-      if (r) edits.set(x, lenField(x.f, r));
-    }
-    return rebuild(b, s, e, fs, edits);
-  }
-  const PC_PAGE = utf8("personal_center_page"), AD_FEED = utf8("pb.AdFeed");
-  function transform(b, s, e) {
-    const top = parse(b, s, e);
-    if (!top) return null;
-    if (has("teenager_popup_ctrl", s, e)) {
-      const isCtrl = top.some(x => {
-        if (x.f !== 7 || x.w !== 2) return false;
-        const k = parse(b, x.vs, x.e), v = k && k.find(z => z.f === 2 && z.w === 2);
-        return !!v && ascii(b, v.vs, v.e) === "teenager_popup_ctrl";
-      });
-      if (isCtrl) {
-        const edits = new Map();
-        for (const x of top) if (x.f === 1) edits.set(x, DROP);
-        return rebuild(b, s, e, top, edits);
-      }
-    }
-    if (find(b, PC_PAGE, s, e) >= 0) {
-      const f5 = top.find(x => x.f === 5 && x.w === 2 && find(b, PC_PAGE, x.vs, x.e) >= 0);
-      if (f5) {
-        const edits = new Map();
-        for (const x of top) if (x.w === 2 && x !== f5 && find(b, AD_FEED, x.vs, x.e) >= 0) edits.set(x, DROP);
-        const cf5 = clean(b, f5.vs, f5.e, 1);
-        if (cf5) edits.set(f5, lenField(5, cf5));
-        if (edits.size) return rebuild(b, s, e, top, edits);
-      }
-    }
-    return clean(b, s, e, 0);
-  }
-  /* v1.21：顶部频道栏「强推专题标签」删除（新剧 / 活动专题频道被服务器标成默认频道后，App 会自动插进你的标签栏）。
-     判定（必须同时满足）：频道条目（带 navi_addchan_btn_）+ 字段5=1（默认放进标签栏）+ 字段7=2（网页频道）+ 字段13 的网址是 /s/topic/ 或 /magic-act/ 专题页。
-     只在 GetChannelList 响应（含 EditChannelListActivity）里生效；任何解析不确定都原样放行。 */
-  function txChanClean(b, s0, e0) {
-    const KEY = [110, 97, 118, 105, 95, 97, 100, 100, 99, 104, 97, 110, 95, 98, 116, 110, 95];
-    function hasKey(s, e) {
-      const lim = e - KEY.length;
-      for (let i = s; (i = b.indexOf(110, i)) >= 0 && i <= lim; i++) {
-        let ok = true;
-        for (let j = 1; j < KEY.length; j++) if (b[i + j] !== KEY[j]) { ok = false; break; }
-        if (ok) return true;
-      }
-      return false;
-    }
-    let P = 0;
-    function rd(p, e) {
-      let x = 0, m = 1, c;
-      do { if (p >= e || m > 72057594037927936) return -1; c = b[p++]; x += (c & 127) * m; m *= 128; } while (c & 128);
-      P = p; return x;
-    }
-    function fields(s, e) {
-      const out = []; let p = s;
-      while (p < e) {
-        const ts = p, k = rd(p, e); if (k < 8) return null; p = P;
-        const f = Math.floor(k / 8), w = k % 8;
-        if (w === 0) { const v = rd(p, e); if (v < 0) return null; out.push({ f: f, w: w, s: ts, vs: p, e: P, v: v }); p = P; }
-        else if (w === 2) { const l = rd(p, e); if (l < 0 || P + l > e) return null; out.push({ f: f, w: w, s: ts, vs: P, e: P + l }); p = P + l; }
-        else if (w === 1 || w === 5) { const n = w === 1 ? 8 : 4; if (p + n > e) return null; out.push({ f: f, w: w, s: ts, vs: p, e: p + n }); p += n; }
-        else return null;
-      }
-      return p === e ? out : null;
-    }
-    function enc(v) { const a = []; while (v >= 128) { a.push((v % 128) | 128); v = Math.floor(v / 128); } a.push(v); return new Uint8Array(a); }
-    function cat(parts) { let n = 0; for (const x of parts) n += x.length; const o = new Uint8Array(n); let k = 0; for (const x of parts) { o.set(x, k); k += x.length; } return o; }
-    function asc(s, e) { let r = ""; for (let i = s; i < e; i++) { const c = b[i]; if (c < 32 || c > 126) return null; r += String.fromCharCode(c); } return r; }
-    function pushedTab(x) {
-      const k = fields(x.vs, x.e);
-      if (!k) return false;
-      let f5 = -1, f7 = -1, url = "", btn = false;
-      for (const z of k) {
-        if (z.f === 5 && z.w === 0) f5 = z.v;
-        else if (z.f === 7 && z.w === 0) f7 = z.v;
-        else if (z.f === 13 && z.w === 2) { const q = fields(z.vs, z.e), u = q && q.find(y => y.f === 2 && y.w === 2); if (u) url = asc(u.vs, u.e) || ""; }
-        else if (z.f === 17 && z.w === 2 && hasKey(z.vs, z.e)) btn = true;
-      }
-      return btn && f5 === 1 && f7 === 2 && /^https?:\/\/[^\/]+\/(?:s\/topic\/|magic-act\/)/.test(url);
-    }
-    function walk(s, e, d) {
-      if (d > 4 || !hasKey(s, e)) return null;
-      const fs = fields(s, e);
-      if (!fs) return null;
-      const parts = []; let last = s, changed = false;
-      for (const x of fs) {
-        if (x.w !== 2 || !hasKey(x.vs, x.e)) continue;
-        let rep;
-        if (pushedTab(x)) rep = new Uint8Array(0);
-        else { const r = walk(x.vs, x.e, d + 1); if (!r) continue; rep = cat([enc(x.f * 8 + 2), enc(r.length), r]); }
-        parts.push(b.subarray(last, x.s)); parts.push(rep); last = x.e; changed = true;
-      }
-      if (!changed) return null;
-      parts.push(b.subarray(last, e));
-      return cat(parts);
-    }
-    return walk(s0, e0, 0);
-  }
-  function txChanFrame(u8) {
-    if (u8.length < 200 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
-    const total = ((u8[4] << 24) >>> 0) + (u8[5] << 16) + (u8[6] << 8) + u8[7], he = 16 + ((u8[8] << 8) | u8[9]);
-    if (total !== u8.length || he >= total) return null;
-    const body = txChanClean(u8, he, total);
-    if (!body) return null;
-    const out = new Uint8Array(he + body.length);
-    out.set(u8.subarray(0, he), 0); out.set(body, he);
-    const n = out.length; out[4] = (n >>> 24) & 255; out[5] = (n >>> 16) & 255; out[6] = (n >>> 8) & 255; out[7] = n & 255;
-    return out;
-  }
-  function isChanList(u8, s) {
-    const m = [69, 100, 105, 116, 67, 104, 97, 110, 110, 101, 108, 76, 105, 115, 116, 65, 99, 116, 105, 118, 105, 116, 121];
-    const lim = u8.length - m.length;
-    for (let i = s; (i = u8.indexOf(69, i)) >= 0 && i <= lim; i++) {
-      let ok = true;
-      for (let j = 1; j < m.length; j++) if (u8[i + j] !== m[j]) { ok = false; break; }
-      if (ok) return true;
-    }
-    return false;
-  }
-  function trpcFrame(u8) {
-    if (u8.length < 16 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
-    const total = u32(u8, 4), hl = (u8[8] << 8) | u8[9];
-    if (total !== u8.length || 16 + hl > total) return null;
-    return { hs: 16, he: 16 + hl };
-  }
-  function onTrpcResponse(raw) {
-    let u8 = raw, gz = false;
-    if (u8[0] === 0x1f && u8[1] === 0x8b) { u8 = gunzip(u8); gz = true; }
-    const fr = trpcFrame(u8);
-    if (!fr) return null;
-    if (u8.length > 4500 && isChanList(u8, fr.he)) { const rc = txChanFrame(u8); return rc ? (gz ? gzip(rc) : rc) : null; }
-    indexMarkers(u8, fr.he, u8.length);
-    const body = transform(u8, fr.he, u8.length);
-    if (!body) return null;
-    const out = concat([u8.subarray(0, fr.he), body]);
-    put32(out, 4, out.length);
-    return gz ? gzip(out) : out;
-  }
-  function onTrpcRequest(raw) {
-    let u8 = raw, gz = false;
-    if (u8[0] === 0x1f && u8[1] === 0x8b) { u8 = gunzip(u8); gz = true; }
-    const fr = trpcFrame(u8);
-    if (!fr) return null;
-    const hd = parse(u8, fr.hs, fr.he), fn = hd && hd.find(x => x.f === 7 && x.w === 2);
-    const func = fn ? ascii(u8, fn.vs, fn.e) : null;
-    if (ENABLE_CUT_TABS && func && /\/getNaviPage$/.test(func) && find(u8, utf8("page_id"), fr.he, u8.length) >= 0 && find(u8, utf8("bottom"), fr.he, u8.length) >= 0) {
-      const key = utf8("data_identifier"), kp = find(u8, key, fr.he, u8.length);
-      if (kp >= 0) {
-        const out = u8.slice();
-        let p = kp + key.length;
-        while (p < out.length && (out[p] < 48 || out[p] > 57)) p++;
-        const s = p;
-        while (p < out.length && out[p] >= 48 && out[p] <= 57) p++;
-        if (p > s) {
-          const id = utf8(("0000000000000000000" + Date.now()).slice(-(p - s)));
-          if (id.length === p - s) {
-            out.set(id, s);
-            return gz ? gzip(out) : out;
-          }
-        }
-      }
-    }
-    if (!func || BLOCK_FUNCS.indexOf(func) < 0) return null;
-    const nb = utf8(func.slice(func.lastIndexOf("/") + 1)), out = u8.slice();
-    for (let p = fr.hs; (p = find(out, nb, p, fr.he)) >= 0; p += nb.length) out[p] = out[p] === 0x58 ? 0x59 : 0x58;
-    return gz ? gzip(out) : out;
-  }
-
-  function jHead(b, p) {
-    const c = b[p];
-    let tag = c >> 4;
-    const t = c & 15;
-    p++;
-    if (tag === 15) tag = b[p++];
-    VP = p;
-    return [tag, t];
-  }
-  function jInt(b, p) {
-    const h = jHead(b, p);
-    p = VP;
-    let v;
-    if (h[1] === 12) v = 0;
-    else if (h[1] === 0) { v = (b[p] << 24) >> 24; p += 1; }
-    else if (h[1] === 1) { v = ((b[p] << 24) >> 16) | b[p + 1]; p += 2; }
-    else if (h[1] === 2) { v = u32(b, p) | 0; p += 4; }
-    else if (h[1] === 3) { v = u32(b, p) * 4294967296 + u32(b, p + 4); p += 8; }
-    else throw new Error("jce int");
-    VP = p;
-    return v;
-  }
-  function jSkip(b, p, t, e) {
-    let q;
-    switch (t) {
-      case 0: q = p + 1; break;
-      case 1: q = p + 2; break;
-      case 2: case 4: q = p + 4; break;
-      case 3: case 5: q = p + 8; break;
-      case 6: q = p + 1 + b[p]; break;
-      case 7: q = p + 4 + u32(b, p); break;
-      case 8: case 9: {
-        const n = jInt(b, p) * (t === 8 ? 2 : 1);
-        q = VP;
-        if (n < 0) throw new Error("jce count");
-        for (let i = 0; i < n; i++) { const h = jHead(b, q); q = jSkip(b, VP, h[1], e); }
-        break;
-      }
-      case 10: {
-        q = p;
-        for (;;) {
-          const h = jHead(b, q);
-          q = VP;
-          if (h[1] === 11) break;
-          q = jSkip(b, q, h[1], e);
-        }
-        break;
-      }
-      case 11: case 12: q = p; break;
-      case 13: {
-        jHead(b, p);
-        const n = jInt(b, VP);
-        q = VP + n;
-        break;
-      }
-      default: throw new Error("jce type " + t);
-    }
-    if (q > e) throw new Error("jce overflow");
-    return q;
-  }
-  function jFields(b, s, e) {
-    const out = [];
-    let p = s;
-    while (p < e) {
-      const h = jHead(b, p), vs = VP;
-      if (h[1] === 11) throw new Error("jce end");
-      const q = jSkip(b, vs, h[1], e);
-      out.push({ tag: h[0], t: h[1], s: p, vs: vs, e: q });
-      p = q;
-    }
-    if (p !== e) throw new Error("jce tail");
-    return out;
-  }
-  function jHeadEnc(tag, t) { return tag < 15 ? [(tag << 4) | t] : [0xf0 | t, tag]; }
-  function jIntEnc(tag, v) {
-    if (v === 0) return new Uint8Array(jHeadEnc(tag, 12));
-    if (v >= -128 && v <= 127) return new Uint8Array(jHeadEnc(tag, 0).concat([v & 255]));
-    if (v >= -32768 && v <= 32767) return new Uint8Array(jHeadEnc(tag, 1).concat([(v >> 8) & 255, v & 255]));
-    return new Uint8Array(jHeadEnc(tag, 2).concat([(v >>> 24) & 255, (v >>> 16) & 255, (v >>> 8) & 255, v & 255]));
-  }
-  function jSimpleList(tag, d) { return concat([new Uint8Array(jHeadEnc(tag, 13).concat([0])), jIntEnc(0, d.length), d]); }
-  function jStr(b, x) {
-    if (x.t === 6) return ascii(b, x.vs + 1, x.e);
-    if (x.t === 7) return ascii(b, x.vs + 4, x.e);
-    return null;
-  }
-  function jRebuild(b, s, e, fields, edits) {
-    const parts = [];
-    let last = s, changed = false;
-    for (const x of fields) {
-      if (!edits.has(x)) continue;
-      parts.push(b.subarray(last, x.s));
-      const r = edits.get(x);
-      if (r !== DROP) parts.push(r);
-      last = x.e;
-      changed = true;
-    }
-    if (!changed) return null;
-    parts.push(b.subarray(last, e));
-    return concat(parts);
-  }
-  function fixTeenConfig(b, s, e) {
-    const fs = jFields(b, s, e);
-    const code = fs.find(x => x.tag === 9);
-    const sc = code ? jStr(b, code) : null;
-    if (!sc || !/^[0-9A-F]{32,}$/.test(sc)) return null;
-    const edits = new Map();
-    for (const x of fs) {
-      if (x.tag === 4 && x.t !== 12) edits.set(x, jIntEnc(4, 0));
-      if ((x.tag === 6 || x.tag === 10) && x.t === 10) edits.set(x, DROP);
-    }
-    return jRebuild(b, s, e, fs, edits);
-  }
-  function fixPlayTips(b, s, e) {
-    const fs = jFields(b, s, e), m = fs.find(x => x.tag === 1 && x.t === 8);
-    if (!m) return null;
-    const n = jInt(b, m.vs);
-    let q = VP;
-    const keep = [];
-    let dropped = 0;
-    for (let i = 0; i < n; i++) {
-      const st = q;
-      const hk = jHead(b, q), kvs = VP, ke = jSkip(b, kvs, hk[1], e);
-      const key = jStr(b, { t: hk[1], vs: kvs, e: ke });
-      const hv = jHead(b, ke), ve = jSkip(b, VP, hv[1], e);
-      if (key === "4_operator_info") dropped++;
-      else keep.push(b.subarray(st, ve));
-      q = ve;
-    }
-    if (q !== m.e || !dropped) return null;
-    const enc = concat([new Uint8Array(jHeadEnc(1, 8)), jIntEnc(0, keep.length)].concat(keep));
-    const edits = new Map();
-    edits.set(m, enc);
-    return jRebuild(b, s, e, fs, edits);
-  }
-  function fixRollAds(b, s, e) {
-    const fs = jFields(b, s, e), l = fs.find(x => x.tag === 2 && x.t === 9);
-    if (!l || jInt(b, l.vs) <= 0 || find(b, utf8("livemsg"), l.vs, l.e) < 0) return null;
-    const edits = new Map();
-    edits.set(l, concat([new Uint8Array(jHeadEnc(2, 9)), jIntEnc(0, 0)]));
-    return jRebuild(b, s, e, fs, edits);
-  }
-  function fixPauseAd(b, s, e) {
-    const fs = jFields(b, s, e), w = fs.find(x => x.tag === 1 && x.t === 10);
-    if (!w || b[w.e - 1] !== 0x0b) return null;
-    const ws = jFields(b, w.vs, w.e - 1), l = ws.find(x => x.tag === 1 && x.t === 13);
-    if (!l) return null;
-    jHead(b, l.vs);
-    const n = jInt(b, VP), ds = VP;
-    if (ds + n !== l.e) return null;
-    const inner = jFields(b, ds, l.e), list = inner.find(x => x.tag === 0 && x.t === 9);
-    if (!list || jInt(b, list.vs) <= 0 || find(b, utf8("livemsg"), list.vs, list.e) < 0) return null;
-    const le = new Map();
-    le.set(l, jSimpleList(1, concat([new Uint8Array(jHeadEnc(0, 9)), jIntEnc(0, 0)])));
-    const nw = concat([b.subarray(w.s, w.vs), jRebuild(b, w.vs, w.e - 1, ws, le), new Uint8Array([0x0b])]);
-    const edits = new Map();
-    edits.set(w, nw);
-    return jRebuild(b, s, e, fs, edits);
-  }
-  function fixSplash(b, s, e) {
-    if (find(b, utf8("ad_splash"), s, e) < 0 && find(b, utf8("SpaServerData"), s, e) < 0) return null;
-    const fs = jFields(b, s, e), edits = new Map();
-    for (const x of fs) {
-      if ((x.tag === 2 || x.tag === 3 || x.tag === 4) && x.t === 9 && jInt(b, x.vs) > 0) edits.set(x, concat([new Uint8Array(jHeadEnc(x.tag, 9)), jIntEnc(0, 0)]));
-    }
-    return edits.size ? jRebuild(b, s, e, fs, edits) : null;
-  }
-  function onJce(raw) {
-    const b = raw, n = b.length;
-    if (n < 100 || b[0] !== 0x13 || u32(b, 1) !== n || b[n - 1] !== 0x03) return null;
-    const cmd = (b[8] << 16) | (b[9] << 8) | b[10];
-    const fix = cmd === JCE_TEEN_CONFIG ? fixTeenConfig : cmd === JCE_PLAY_TIPS ? fixPlayTips : JCE_ROLL_ADS.indexOf(cmd) >= 0 ? fixRollAds : cmd === JCE_PAUSE_AD ? fixPauseAd : cmd === JCE_SPLASH ? fixSplash : null;
-    if (!fix) return null;
-    const gz = find(b, new Uint8Array([0x1f, 0x8b, 0x08]), 60, Math.min(n, 140));
-    if (gz < 4) return null;
-    const inner = gunzip(b.subarray(gz, n - 1));
-    const m = inner.length;
-    if (u32(b, gz - 4) !== m || m < 18 || inner[0] !== 0x26 || u32(inner, 1) !== m || inner[m - 1] !== 0x28) return null;
-    const top = jFields(inner, 16, m - 1), body = top.find(x => x.tag === 1 && x.t === 13);
-    if (!body) return null;
-    jHead(inner, body.vs);
-    const bl = jInt(inner, VP), bs = VP;
-    if (bs + bl !== body.e) return null;
-    const nb = fix(inner, bs, bs + bl);
-    if (!nb) return null;
-    const ni = concat([inner.subarray(0, body.s), jSimpleList(1, nb), inner.subarray(body.e, m)]);
-    put32(ni, 1, ni.length);
-    const head = b.slice(0, gz);
-    put32(head, gz - 4, ni.length);
-    const out = concat([head, gzip(ni), new Uint8Array([0x03])]);
-    put32(out, 1, out.length);
-    return out;
-  }
-
-  const SIMPLE_KEY = "simple_mode_config";
-  function patchSimpleMode(js) {
-    let o;
-    try { o = JSON.parse(js); } catch (x) { return null; }
-    if (!o || typeof o !== "object" || Array.isArray(o)) return null;
-    const fc = o.feature_config && typeof o.feature_config === "object" ? o.feature_config : {};
-    if (o.enable === 1 && fc.enable === 1 && fc.tab_bar_cut_enable === 1 && fc.tab_bar_cut_whitelist === TAB_CUT_WHITELIST) return null;
-    fc.enable = 1;
-    fc.tab_bar_cut_enable = 1;
-    fc.tab_bar_cut_whitelist = TAB_CUT_WHITELIST;
-    o.enable = 1;
-    o.feature_config = fc;
-    return JSON.stringify(o);
-  }
-
-  function simpleModeJson() {
-    return JSON.stringify({ enable: 1, launch_config: { enable: 1, delay_create_tab_enable: 1, delay_create_tab_whitelist: "" }, feature_config: { enable: 1, tab_bar_cut_enable: 1, tab_bar_cut_whitelist: TAB_CUT_WHITELIST } });
-  }
-  function simpleModeEntry() {
-    const v = concat([lenField(1, utf8(simpleModeJson())), ev(16), ev(11276), lenField(4, utf8(SIMPLE_KEY))]);
-    return concat([lenField(1, utf8(SIMPLE_KEY)), lenField(2, v)]);
-  }
-  function patchNoQuic(js) {
-    let o;
-    try { o = JSON.parse(js); } catch (x) { return null; }
-    const q = o && o.quic;
-    if (!q || typeof q !== "object" || (q.enabled === false && q.allPbReqEnabled === false && q.allJceReqEnabled === false)) return null;
-    q.enabled = false;
-    q.allPbReqEnabled = false;
-    q.allJceReqEnabled = false;
-    return JSON.stringify(o);
-  }
-  function patchNoPreResolve(js) {
-    let o;
-    try { o = JSON.parse(js); } catch (x) { return null; }
-    if (!o || typeof o !== "object" || Array.isArray(o) || (o.enablePreResolve === false && o.enableNac === false && o.enableHdns === false)) return null;
-    o.enablePreResolve = false;
-    o.enableNac = false;
-    o.enableHdns = false;
-    return JSON.stringify(o);
-  }
-     const AB_PATCH = ENABLE_CUT_TABS
-    ? { simple_mode_config: patchSimpleMode, ios_nx_netframework_compatible: patchNoQuic, ios_nx_netframework_compatible_bbtf: patchNoQuic, network_resolve_config: patchNoPreResolve }
-    : { ios_nx_netframework_compatible: patchNoQuic, ios_nx_netframework_compatible_bbtf: patchNoQuic, network_resolve_config: patchNoPreResolve };
-  const AB_NEEDLES = [utf8(SIMPLE_KEY), utf8("ios_nx_netframework_compatible"), utf8("network_resolve_config")];
-  function onAbConfig(raw) {
-    let u8 = raw, gz = false;
-    if (u8[0] === 0x1f && u8[1] === 0x8b) { u8 = gunzip(u8); gz = true; }
-    const top = parse(u8, 0, u8.length);
-    if (!top) return null;
-    const edits = new Map();
-    let found = false;
-    for (const x of top) {
-      if (x.f !== 3 || x.w !== 2 || !AB_NEEDLES.some(kb => find(u8, kb, x.vs, x.e) >= 0)) continue;
-      const ef = parse(u8, x.vs, x.e);
-      const k = ef && ef.find(z => z.f === 1 && z.w === 2), v = ef && ef.find(z => z.f === 2 && z.w === 2);
-      const key = k && v ? ascii(u8, k.vs, k.e) : null;
-      if (!key || !Object.prototype.hasOwnProperty.call(AB_PATCH, key)) continue;
-      const vf = parse(u8, v.vs, v.e), j = vf && vf.find(z => z.f === 1 && z.w === 2);
-      if (!j) continue;
-      if (key === SIMPLE_KEY) found = true;
-      const js = text(u8, j.vs, j.e), nj = js ? AB_PATCH[key](js) : null;
-      if (!nj) continue;
-      const vm = new Map();
-      vm.set(j, lenField(1, utf8(nj)));
-      const nv = rebuild(u8, v.vs, v.e, vf, vm);
-      const em = new Map();
-      em.set(v, lenField(2, nv));
-      edits.set(x, lenField(3, rebuild(u8, x.vs, x.e, ef, em)));
-    }
-    let out = rebuild(u8, 0, u8.length, top, edits);
-    if (ENABLE_CUT_TABS && !out && !found && top.some(x => x.f === 1 && x.w === 0 && x.v === 100) && top.some(x => x.f === 3 && x.w === 2)) out = concat([u8, lenField(3, simpleModeEntry())]);
-    if (!out) return null;
-    return gz ? gzip(out) : out;
-  }
-
-  function getHeaderCaseInsensitive(headers, target) {
-    if (!headers || typeof headers !== "object") return "";
-    const low = target.toLowerCase();
-    for (const k of Object.keys(headers)) {
-      if (k.toLowerCase() === low) return String(headers[k] || "");
-    }
-    return "";
-  }
-  function doneBinary(r) {
-    if (!r) { $done({}); return; }
-    const isQX = typeof $task !== "undefined";
-    $done(isQX ? { bodyBytes: toBuf(r) } : { body: r });
-  }
-  function main() {
-    const url = ($request && $request.url) || "", host = (url.split("/")[2] || "").split(":")[0];
-    const isResp = typeof $response !== "undefined" && $response !== null;
-    try {
-      if (!isResp) {
-        const rawBody = $request ? ($request.bodyBytes !== undefined ? $request.bodyBytes : $request.body) : null;
-        const b = host === "i.video.qq.com" ? toU8(rawBody) : null;
-        const r = b && b.length ? onTrpcRequest(b) : null;
-        doneBinary(r);
-        return;
-      }
-      if (host === "rdelivery.qq.com") {
-        if (!ENABLE_CUT_TABS) { $done({}); return; }
-        let s = "";
-        if (typeof $response.body === "string") s = $response.body;
-        else {
-          const ub = toU8($response.bodyBytes !== undefined ? $response.bodyBytes : $response.body);
-          if (ub) s = text(ub, 0, ub.length) || "";
-        }
-        const o = /"tab_gray"\s*:\s*true/.test(s) ? s.replace(/("tab_gray"\s*:\s*)true/, "$1false") : null;
-        $done(o ? { body: o } : {});
-        return;
-      }
-      const rawResp = $response.bodyBytes !== undefined ? $response.bodyBytes : $response.body;
-      const b = toU8(rawResp);
-      let r = null;
-      if (b && b.length) {
-        if (host === "i.video.qq.com") r = onTrpcResponse(b);
-        else if (host === "iacc.qq.com") r = onJce(b);
-        else if (host === "config.ab.qq.com" && url.split("?")[0].endsWith("/tab/GetTabRemoteConfig")) {
-          const ua = getHeaderCaseInsensitive($request && $request.headers, "user-agent");
-          if (!ua || /live4iphone|qqlive/i.test(ua)) r = onAbConfig(b);
-        }
-      }
-      doneBinary(r);
-    } catch (e) {
-      console.log("txvideo-ad-clean: " + e);
-      $done({});
-    }
-  }
-  main();
-})();

  ```
  </details>
- 处理 Res/vendor/parsed/Hey-sayiwanna/Txvideoad.surge.v1.21.js · 删除成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -1,1477 +0,0 @@
-/*
- * Txvideoad.surge.v1.21.js（v1.21：删除顶部频道栏里被强推的新剧 / 活动专题标签；其余逻辑与 Txvideoad.surge.js 相同）
- * Upstream logic: TG@ZenMoFiShi (TxvideoAD.snippet / Txvideoad.js, 2026-11-03)
- * Surge adaptation: Dual support for Surge ($request.body / $response.body Uint8Array)
- * and Quantumult X (bodyBytes ArrayBuffer), plus Surge module arguments.
- */
-(() => {
-  function parseArgs(raw) {
-    const out = { cut_tabs: "0", drop_more: "1" };
-    if (typeof raw !== "string" || !raw) return out;
-    for (const part of raw.split("&")) {
-      const eq = part.indexOf("=");
-      if (eq > 0)
-        out[decodeURIComponent(part.slice(0, eq).trim())] = decodeURIComponent(
-          part.slice(eq + 1).trim()
-        );
-    }
-    return out;
-  }
-  const ARGS = parseArgs(typeof $argument !== "undefined" ? $argument : "");
-  const ENABLE_CUT_TABS = ARGS.cut_tabs === "1" || ARGS.cut_tabs === "true";
-  const ENABLE_DROP_MORE = ARGS.drop_more !== "0" && ARGS.drop_more !== "false";
-
-  const TAB_DROP_KEYS = ENABLE_CUT_TABS
-    ? ["smallvideo_entrance", "goods_entrance"]
-    : [];
-  const TAB_DROP_TITLES = ENABLE_CUT_TABS ? ["短剧", "好物"] : [];
-  const TAB_CUT_WHITELIST = "0;2;4";
-  const AD_ANY = [
-    "AdResponseInfo",
-    "InnerAdPromotionEventList",
-    "InnerAdCommonPromotionEventActivityList",
-    "LoadingConfig",
-    "PreloadResourceInfo",
-    "AdFeedInfo"
-  ];
-  const DROP_MODULES = ENABLE_DROP_MORE ? ["user_center_more_function"] : [];
-  const AD_MODULE_IDS = ["outerPaster"];
-  const FEED_MODULE_TAGS = ["waterfall_feeds_module_mergeid"];
-  const MARKERS = [
-    "AdFeedInfo",
-    "AdResponseInfo",
-    "InnerAd",
-    "LoadingConfig",
-    "PreloadResourceInfo",
-    "GetTabListRsp",
-    "_ad",
-    "teenager_popup_ctrl"
-  ].concat(DROP_MODULES);
-  const BLOCK_FUNCS = [
-    "/trpc.business_splash.ad_ssp_splash.splashService/GetSplashPreload",
-    "/trpc.business_splash.ad_ssp_splash.splashService/GetSplashRealtimePoll",
-    "/trpc.business_inside_video.ad_ssp_time_point.push_ad_point/GetPushAd",
-    "/trpc.business_inside_video.ad_ssp_time_point.push_ad_point/GetPushAdPoint",
-    "/trpc.business_inside_video.ad_ssp_widget.Widget/GetSpeedPanelAd",
-    "/trpc.business_feeds.video_ad_ssp_feeds.ServerAdFeedsVideo/GetSlotAdData",
-    "/trpc.business_feeds.video_ad_ssp_feeds.ServerAdFeedsVideo/GetSearchAdData",
-    "/trpc.business_feeds.video_ad_ssp_feeds.ServerAdFeedsVideo/GetDownloadAdData",
-    "/trpc.business_feeds.video_ad_ssp_feeds.Independent/GetAds",
-    "/trpc.business_feeds.video_ad_ssp_feeds.Independent/GetUnifiedRefreshAds",
-    "/trpc.vipcontent.promotional_slot.PromotionalSlot/InPlayTouchpoints",
-    "/trpc.vip_ad_promotion.promotion.PromotionHub/GetPromotionHub",
-    "/trpc.video_pay_ffgn.vipcenter.VCUpgradeDialogService/getUpgradeDialogData",
-    "/trpc.activity.memberExperience.ActivityTcp/getHomeGrowPopupUrl",
-    "/trpc.reward_ad_ssp.reward_judgment.pendant/GetRewardPendant",
-    "/trpc.business_feeds.video_ad_ssp_feeds.ServerAdFeedsVideo/GetPersonalCenterAdData"
-  ];
-  const JCE_TEEN_CONFIG = 89738;
-  const JCE_PLAY_TIPS = 126577;
-  // 播放器贴片广告(前贴/中插)，body tag2 为广告单列表
-  const JCE_ROLL_ADS = [129278, 130273];
-  // 暂停广告，body tag1.tag1 为包着广告单列表的 simple list
-  const JCE_PAUSE_AD = 129196;
-  const JCE_SPLASH = 129279;
-  const DROP = {};
-
-  function utf8(s) {
-    const e = encodeURIComponent(s),
-      a = [];
-    for (let i = 0; i < e.length; i++) {
-      if (e[i] === "%") {
-        a.push(parseInt(e.substr(i + 1, 2), 16));
-        i += 2;
-      } else a.push(e.charCodeAt(i));
-    }
-    return new Uint8Array(a);
-  }
-  function text(b, s, e) {
-    let r = "";
-    for (let i = s; i < e; i++)
-      r += "%" + (b[i] < 16 ? "0" : "") + b[i].toString(16);
-    try {
-      return decodeURIComponent(r);
-    } catch (x) {
-      return null;
-    }
-  }
-  function ascii(b, s, e) {
-    let r = "";
-    for (let i = s; i < e; i++) {
-      if (b[i] < 32 || b[i] > 126) return null;
-      r += String.fromCharCode(b[i]);
-    }
-    return r;
-  }
-  function concat(parts) {
-    let n = 0;
-    for (const p of parts) n += p.length;
-    const o = new Uint8Array(n);
-    let k = 0;
-    for (const p of parts) {
-      o.set(p, k);
-      k += p.length;
-    }
-    return o;
-  }
-  function find(h, n, s, e) {
-    const f = n[0],
-      m = n.length;
-    outer: for (let i = s; i <= e - m; i++) {
-      if (h[i] !== f) continue;
-      for (let j = 1; j < m; j++) if (h[i + j] !== n[j]) continue outer;
-      return i;
-    }
-    return -1;
-  }
-  function u32(b, p) {
-    return ((b[p] << 24) >>> 0) + (b[p + 1] << 16) + (b[p + 2] << 8) + b[p + 3];
-  }
-  function put32(b, p, v) {
-    b[p] = (v >>> 24) & 255;
-    b[p + 1] = (v >>> 16) & 255;
-    b[p + 2] = (v >>> 8) & 255;
-    b[p + 3] = v & 255;
-  }
-  function toU8(x) {
-    if (!x) return null;
-    const tag = Object.prototype.toString.call(x);
-    if (tag === "[object Uint8Array]") return x;
-    if (tag === "[object ArrayBuffer]") return new Uint8Array(x);
-    if (ArrayBuffer.isView(x))
-      return new Uint8Array(x.buffer, x.byteOffset, x.byteLength);
-    return null;
-  }
-  function toBuf(u) {
-    return u.buffer.slice(u.byteOffset, u.byteOffset + u.byteLength);
-  }
-
-  const LB = [
-    3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43, 51, 59, 67,
-    83, 99, 115, 131, 163, 195, 227, 258
-  ];
-  const LE = [
-    0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5,
-    5, 5, 5, 0
-  ];
-  const DB = [
-    1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257, 385, 513,
-    769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385, 24577
-  ];
-  const DE = [
-    0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10,
-    11, 11, 12, 12, 13, 13
-  ];
-  const CLO = [
-    16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15
-  ];
-  function huff(len, n) {
-    const count = new Uint16Array(16),
-      offs = new Uint16Array(16),
-      sym = new Uint16Array(n);
-    for (let i = 0; i < n; i++) count[len[i]]++;
-    count[0] = 0;
-    for (let i = 1; i < 16; i++) offs[i] = offs[i - 1] + count[i - 1];
-    for (let i = 0; i < n; i++) if (len[i]) sym[offs[len[i]]++] = i;
-    return { count: count, sym: sym };
-  }
-  function inflate(src, start) {
-    let ip = start,
-      bb = 0,
-      bc = 0,
-      op = 0,
-      out = new Uint8Array(src.length * 4 + 4096);
-    function room(n) {
-      if (op + n <= out.length) return;
-      let l = out.length * 2;
-      while (l < op + n) l *= 2;
-      const o = new Uint8Array(l);
-      o.set(out.subarray(0, op));
-      out = o;
-    }
-    function bits(n) {
-      while (bc < n) {
-        if (ip >= src.length) throw new Error("inflate eof");
-        bb |= src[ip++] << bc;
-        bc += 8;
-      }
-      const v = bb & ((1 << n) - 1);
-      bb >>>= n;
-      bc -= n;
-      return v;
-    }
-    function dec(h) {
-      let code = 0,
-        first = 0,
-        index = 0;
-      for (let l = 1; l < 16; l++) {
-        code |= bits(1);
-        const c = h.count[l];
-        if (code - c < first) return h.sym[index + (code - first)];
-        index += c;
-        first += c;
-        first <<= 1;
-        code <<= 1;
-      }
-      throw new Error("inflate code");
-    }
-    let fl = null,
-      fd = null;
-    for (;;) {
-      const last = bits(1),
-        type = bits(2);
-      if (type === 0) {
-        bb = 0;
-        bc = 0;
-        const n = src[ip] | (src[ip + 1] << 8);
-        ip += 4;
-        if (ip + n > src.length) throw new Error("inflate stored");
-        room(n);
-        out.set(src.subarray(ip, ip + n), op);
-        op += n;
-        ip += n;
-      } else if (type === 1 || type === 2) {
-        let hl, hd;
-        if (type === 1) {
-          if (!fl) {
-            const l = new Uint8Array(288);
-            for (let i = 0; i < 288; i++)
-              l[i] = i < 144 ? 8 : i < 256 ? 9 : i < 280 ? 7 : 8;
-            fl = huff(l, 288);
-            const d = new Uint8Array(30).fill(5);
-            fd = huff(d, 30);
-          }
-          hl = fl;
-          hd = fd;
-        } else {
-          const nl = bits(5) + 257,
-            nd = bits(5) + 1,
-            nc = bits(4) + 4;
-          const cl = new Uint8Array(19);
-          for (let i = 0; i < nc; i++) cl[CLO[i]] = bits(3);
-          const ch = huff(cl, 19),
-            ls = new Uint8Array(nl + nd);
-          for (let i = 0; i < nl + nd;) {
-            const s = dec(ch);
-            if (s < 16) ls[i++] = s;
-            else {
-              let r,
-                v = 0;
-              if (s === 16) {
-                if (!i) throw new Error("inflate rep");
-                v = ls[i - 1];
-                r = 3 + bits(2);
-              } else if (s === 17) r = 3 + bits(3);
-              else r = 11 + bits(7);
-              if (i + r > nl + nd) throw new Error("inflate rep");
-              while (r--) ls[i++] = v;
-            }
-          }
-          hl = huff(ls.subarray(0, nl), nl);
-          hd = huff(ls.subarray(nl), nd);
-        }
-        for (;;) {
-          let s = dec(hl);
-          if (s < 256) {
-            room(1);
-            out[op++] = s;
-          } else if (s === 256) break;
-          else {
-            s -= 257;
-            if (s >= 29) throw new Error("inflate len");
-            const len = LB[s] + bits(LE[s]),
-              ds = dec(hd);
-            if (ds >= 30) throw new Error("inflate dist");
-            const dist = DB[ds] + bits(DE[ds]);
-            if (dist > op) throw new Error("inflate back");
-            room(len);
-            for (let i = 0; i < len; i++, op++) out[op] = out[op - dist];
-          }
-        }
-      } else throw new Error("inflate type");
-      if (last) break;
-    }
-    return { data: out.subarray(0, op), end: ip };
-  }
-  function gunzip(b) {
-    if (b[0] !== 0x1f || b[1] !== 0x8b || b[2] !== 8)
-      throw new Error("not gzip");
-    const f = b[3];
-    let p = 10;
-    if (f & 4) p += 2 + (b[p] | (b[p + 1] << 8));
-    if (f & 8) {
-      while (b[p]) p++;
-      p++;
-    }
-    if (f & 16) {
-      while (b[p]) p++;
-      p++;
-    }
-    if (f & 2) p += 2;
-    const r = inflate(b, p);
-    if (r.end + 8 > b.length) throw new Error("gzip trailer");
-    const isize =
-      (b[r.end + 4] |
-        (b[r.end + 5] << 8) |
-        (b[r.end + 6] << 16) |
-        (b[r.end + 7] << 24)) >>>
-      0;
-    if (isize !== r.data.length >>> 0) throw new Error("gzip size");
-    return r.data;
-  }
-  let CRC = null;
-  function crc32(b) {
-    if (!CRC) {
-      CRC = new Uint32Array(256);
-      for (let n = 0; n < 256; n++) {
-        let c = n;
-        for (let k = 0; k < 8; k++)
-          c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
-        CRC[n] = c >>> 0;
-      }
-    }
-    let c = 0xffffffff;
-    for (let i = 0; i < b.length; i++) c = CRC[(c ^ b[i]) & 255] ^ (c >>> 8);
-    return (c ^ 0xffffffff) >>> 0;
-  }
-  function gzip(d) {
-    const blocks = Math.max(1, Math.ceil(d.length / 65535));
-    const o = new Uint8Array(10 + blocks * 5 + d.length + 8);
-    o.set([0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 255]);
-    let p = 10;
-    for (let i = 0; i < blocks; i++) {
-      const s = i * 65535,
-        n = Math.min(65535, d.length - s);
-      o[p++] = i === blocks - 1 ? 1 : 0;
-      o[p++] = n & 255;
-      o[p++] = n >> 8;
-      o[p++] = ~n & 255;
-      o[p++] = (~n >> 8) & 255;
-      o.set(d.subarray(s, s + n), p);
-      p += n;
-    }
-    const c = crc32(d),
-      z = d.length >>> 0;
-    o[p++] = c & 255;
-    o[p++] = (c >>> 8) & 255;
-    o[p++] = (c >>> 16) & 255;
-    o[p++] = c >>> 24;
-    o[p++] = z & 255;
-    o[p++] = (z >>> 8) & 255;
-    o[p++] = (z >>> 16) & 255;
-    o[p++] = z >>> 24;
-    return o;
-  }
-
-  let VP = 0;
-  function rv(b, p, e) {
-    let x = 0,
-      m = 1,
-      c;
-    do {
-      if (p >= e || m > 72057594037927936) return -1;
-      c = b[p++];
-      x += (c & 127) * m;
-      m *= 128;
-    } while (c & 128);
-    VP = p;
-    return x;
-  }
-  function ev(v) {
-    const a = [];
-    while (v >= 128) {
-      a.push((v % 128) | 128);
-      v = Math.floor(v / 128);
-    }
-    a.push(v);
-    return new Uint8Array(a);
-  }
-  function lenField(f, d) {
-    return concat([ev(f * 8 + 2), ev(d.length), d]);
-  }
-  function parse(b, s, e) {
-    const out = [];
-    let p = s;
-    while (p < e) {
-      const ts = p,
-        k = rv(b, p, e);
-      if (k < 8) return null;
-      p = VP;
-      const f = Math.floor(k / 8),
-        w = k % 8;
-      if (w === 0) {
-        const v = rv(b, p, e);
-        if (v < 0) return null;
-        out.push({ f: f, w: w, s: ts, vs: p, e: VP, v: v });
-        p = VP;
-      } else if (w === 1 || w === 5) {
-        const n = w === 1 ? 8 : 4;
-        if (p + n > e) return null;
-        out.push({ f: f, w: w, s: ts, vs: p, e: p + n });
-        p += n;
-      } else if (w === 2) {
-        const l = rv(b, p, e);
-        if (l < 0) return null;
-        p = VP;
-        if (p + l > e) return null;
-        out.push({ f: f, w: w, s: ts, vs: p, e: p + l });
-        p += l;
-      } else return null;
-    }
-    return out;
-  }
-  function rebuild(b, s, e, fields, edits) {
-    const parts = [];
-    let last = s,
-      changed = false;
-    for (const x of fields) {
-      if (!edits.has(x)) continue;
-      const r = edits.get(x);
-      parts.push(b.subarray(last, x.s));
-      if (r !== DROP) parts.push(r);
-      last = x.e;
-      changed = true;
-    }
-    if (!changed) return null;
-    parts.push(b.subarray(last, e));
-    return concat(parts);
-  }
-
-  const TYPE = utf8("type.googleapis.com/");
-  let ANYV = 0;
-  function anyName(b, s, e) {
-    if (b[s] !== 0x0a) return null;
-    const l = rv(b, s + 1, e);
-    if (l < 21 || VP + l > e) return null;
-    const p = VP;
-    if (find(b, TYPE, p, p + TYPE.length) !== p) return null;
-    const t = ascii(b, p, p + l);
-    if (!t) return null;
-    ANYV = p + l;
-    return t.slice(Math.max(t.lastIndexOf("."), t.lastIndexOf("/")) + 1);
-  }
-
-  let MARK = {},
-    ALL = [];
-  function indexMarkers(b, s, e) {
-    MARK = {};
-    ALL = [];
-    for (const m of MARKERS) {
-      const nb = utf8(m),
-        arr = [];
-      for (let p = s; (p = find(b, nb, p, e)) >= 0; p += nb.length) arr.push(p);
-      MARK[m] = arr;
-      ALL = ALL.concat(arr);
-    }
-    ALL.sort((x, y) => x - y);
-  }
-  function inRange(arr, s, e) {
-    let lo = 0,
-      hi = arr.length;
-    while (lo < hi) {
-      const mid = (lo + hi) >> 1;
-      if (arr[mid] < s) lo = mid + 1;
-      else hi = mid;
-    }
-    return lo < arr.length && arr[lo] < e;
-  }
-  function has(m, s, e) {
-    return inRange(m ? MARK[m] || [] : ALL, s, e);
-  }
-
-  function kidsOf(b, recs, f) {
-    const r = [];
-    for (const x of recs)
-      if (x.f === f && x.w === 2) {
-        const k = parse(b, x.vs, x.e);
-        if (k) r.push(k);
-      }
-    return r;
-  }
-  function blocksAt(b, kids) {
-    let level = [kids];
-    for (const f of [2, 5, 1]) {
-      const next = [];
-      for (const k of level) for (const c of kidsOf(b, k, f)) next.push(c);
-      level = next;
-      if (!level.length) break;
-    }
-    return level;
-  }
-  function adBlock(b, k) {
-    return k.some(
-      (x) =>
-        (x.f === 3 || x.f === 4) &&
-        x.w === 2 &&
-        AD_ANY.indexOf(anyName(b, x.vs, x.e)) >= 0
-    );
-  }
-  function adAtPath(b, kids) {
-    return blocksAt(b, kids).some((k) => adBlock(b, k));
-  }
-  function adOnlyAtPath(b, kids) {
-    const l = blocksAt(b, kids);
-    return l.length > 0 && l.every((k) => adBlock(b, k));
-  }
-  function wrapsAny(b, k) {
-    if (anyName(b, k.vs, k.e)) return true;
-    const w = parse(b, k.vs, k.e);
-    return (
-      !!w && w.some((z) => z.f === 2 && z.w === 2 && anyName(b, z.vs, z.e))
-    );
-  }
-  function isAdElement(b, x, kids) {
-    for (const k of kids) {
-      if (k.w !== 2 || (k.f !== 1 && k.f !== 2 && k.f !== 10)) continue;
-      if (k.f === 10 && has("AdFeedInfo", k.vs, k.e) && wrapsAny(b, k))
-        return true;
-      const t = anyName(b, k.vs, k.e);
-      if (t && AD_ANY.indexOf(t) >= 0) return true;
-    }
-    const f1 = kids.find((k) => k.f === 1 && k.w === 2),
-      f2 = kids.find((k) => k.f === 2 && k.w === 2);
-    if (f1 && f2 && f2.e - f2.vs > 3 && f2.e - f2.vs < 64) {
-      const t = ascii(b, f2.vs, f2.e),
-        id = ascii(b, f1.vs, f1.e);
-      if (t && id && DROP_MODULES.indexOf(t) >= 0 && /\.\d+\.\d+$/.test(id))
-        return true;
-      if (
-        t &&
-        id !== null &&
-        /^[a-z0-9_]+$/.test(t) &&
-        /(^ad_|_ad_|_ad$|^mod_ad|adfeed$)/.test(t) &&
-        (id === "" ||
-          /\.\d+\.\d+$/.test(id) ||
-          /^(?:ad_block_|mod_ad)/.test(id))
-      )
-        return true;
-      if (
-        id &&
-        /^(?:ad_block_\d+|mod_adfeed)$/.test(id) &&
-        has("AdFeedInfo", x.vs, x.e)
-      )
-        return true;
-    }
-    if (
-      (!f1 ||
-        f1.e === f1.vs ||
-        AD_MODULE_IDS.indexOf(ascii(b, f1.vs, f1.e)) >= 0) &&
-      has("AdFeedInfo", x.vs, x.e) &&
-      adAtPath(b, kids)
-    )
-      return true;
-    if (adOnlyAtPath(b, kids)) return true;
-    if (x.f === 1 && adBlock(b, kids)) return true;
-    return false;
-  }
-  function tabFix(b, x) {
-    if (anyName(b, x.vs, x.e) !== "GetTabListRsp") return null;
-    const rest = parse(b, ANYV, x.e);
-    const v = rest && rest.find((r) => r.f === 2 && r.w === 2);
-    if (!v) return null;
-    const vf = parse(b, v.vs, v.e);
-    if (!vf) return null;
-    const items = vf.filter((r) => r.f === 1 && r.w === 2),
-      drop = new Set();
-    for (const it of items) {
-      const ik = parse(b, it.vs, it.e);
-      if (!ik) return null;
-      let key = "",
-        title = "";
-      for (const r of ik) {
-        if (r.f === 3 && r.w === 2) title = text(b, r.vs, r.e) || "";
-        if (r.f === 22 && r.w === 2) {
-          const rk = parse(b, r.vs, r.e),
-            k1 = rk && rk.find((z) => z.f === 1 && z.w === 2);
-          if (k1) key = ascii(b, k1.vs, k1.e) || "";
-        }
-      }
-      if (
-        TAB_DROP_KEYS.indexOf(key) >= 0 ||
-        TAB_DROP_TITLES.indexOf(title) >= 0
-      )
-        drop.add(it);
-    }
-    if (!drop.size) return null;
-    const edits = new Map();
-    let idx = 0;
-    for (const it of items) {
-      if (drop.has(it)) {
-        edits.set(it, DROP);
-        continue;
-      }
-      const ik = parse(b, it.vs, it.e),
-        parts = [];
-      if (idx > 0) parts.push(ev(16), ev(idx));
-      for (const r of ik)
-        if (!(r.f === 2 && r.w === 0)) parts.push(b.subarray(r.s, r.e));
-      edits.set(it, lenField(1, concat(parts)));
-      idx++;
-    }
-    const nv = rebuild(b, v.vs, v.e, vf, edits);
-    return lenField(
-      x.f,
-      concat([b.subarray(x.vs, v.s), lenField(2, nv), b.subarray(v.e, x.e)])
-    );
-  }
-  function clean(b, s, e, depth) {
-    if (depth > 48 || !has(null, s, e)) return null;
-    const fs = parse(b, s, e);
-    if (!fs) return null;
-    const edits = new Map();
-    for (const x of fs) {
-      if (x.w !== 2 || x.e - x.vs < 2 || !has(null, x.vs, x.e)) continue;
-      const kids = parse(b, x.vs, x.e);
-      if (!kids || !kids.length) continue;
-      if (isAdElement(b, x, kids)) {
-        edits.set(x, DROP);
-        continue;
-      }
-      if (has("GetTabListRsp", x.vs, x.e)) {
-        const t = tabFix(b, x);
-        if (t) {
-          edits.set(x, t);
-          continue;
-        }
-      }
-      const r = clean(b, x.vs, x.e, depth + 1);
-      if (r) edits.set(x, lenField(x.f, r));
-    }
-    return rebuild(b, s, e, fs, edits);
-  }
-  const PC_PAGE = utf8("personal_center_page"),
-    AD_FEED = utf8("pb.AdFeed");
-  function transform(b, s, e) {
-    const top = parse(b, s, e);
-    if (!top) return null;
-    if (has("teenager_popup_ctrl", s, e)) {
-      const isCtrl = top.some((x) => {
-        if (x.f !== 7 || x.w !== 2) return false;
-        const k = parse(b, x.vs, x.e),
-          v = k && k.find((z) => z.f === 2 && z.w === 2);
-        return !!v && ascii(b, v.vs, v.e) === "teenager_popup_ctrl";
-      });
-      if (isCtrl) {
-        const edits = new Map();
-        for (const x of top) if (x.f === 1) edits.set(x, DROP);
-        return rebuild(b, s, e, top, edits);
-      }
-    }
-    if (find(b, PC_PAGE, s, e) >= 0) {
-      const f5 = top.find(
-        (x) => x.f === 5 && x.w === 2 && find(b, PC_PAGE, x.vs, x.e) >= 0
-      );
-      if (f5) {
-        const edits = new Map();
-        for (const x of top)
-          if (x.w === 2 && x !== f5 && find(b, AD_FEED, x.vs, x.e) >= 0)
-            edits.set(x, DROP);
-        const cf5 = clean(b, f5.vs, f5.e, 1);
-        if (cf5) edits.set(f5, lenField(5, cf5));
-        if (edits.size) return rebuild(b, s, e, top, edits);
-      }
-    }
-    return clean(b, s, e, 0);
-  }
-  /* v1.21：顶部频道栏「强推专题标签」删除（新剧 / 活动专题频道被服务器标成默认频道后，App 会自动插进你的标签栏）。
-     判定（必须同时满足）：频道条目（带 navi_addchan_btn_）+ 字段5=1（默认放进标签栏）+ 字段7=2（网页频道）+ 字段13 的网址是 /s/topic/ 或 /magic-act/ 专题页。
-     只在 GetChannelList 响应（含 EditChannelListActivity）里生效；任何解析不确定都原样放行。 */
-  function txChanClean(b, s0, e0) {
-    const KEY = [
-      110, 97, 118, 105, 95, 97, 100, 100, 99, 104, 97, 110, 95, 98, 116, 110,
-      95
-    ];
-    function hasKey(s, e) {
-      const lim = e - KEY.length;
-      for (let i = s; (i = b.indexOf(110, i)) >= 0 && i <= lim; i++) {
-        let ok = true;
-        for (let j = 1; j < KEY.length; j++)
-          if (b[i + j] !== KEY[j]) {
-            ok = false;
-            break;
-          }
-        if (ok) return true;
-      }
-      return false;
-    }
-    let P = 0;
-    function rd(p, e) {
-      let x = 0,
-        m = 1,
-        c;
-      do {
-        if (p >= e || m > 72057594037927936) return -1;
-        c = b[p++];
-        x += (c & 127) * m;
-        m *= 128;
-      } while (c & 128);
-      P = p;
-      return x;
-    }
-    function fields(s, e) {
-      const out = [];
-      let p = s;
-      while (p < e) {
-        const ts = p,
-          k = rd(p, e);
-        if (k < 8) return null;
-        p = P;
-        const f = Math.floor(k / 8),
-          w = k % 8;
-        if (w === 0) {
-          const v = rd(p, e);
-          if (v < 0) return null;
-          out.push({ f: f, w: w, s: ts, vs: p, e: P, v: v });
-          p = P;
-        } else if (w === 2) {
-          const l = rd(p, e);
-          if (l < 0 || P + l > e) return null;
-          out.push({ f: f, w: w, s: ts, vs: P, e: P + l });
-          p = P + l;
-        } else if (w === 1 || w === 5) {
-          const n = w === 1 ? 8 : 4;
-          if (p + n > e) return null;
-          out.push({ f: f, w: w, s: ts, vs: p, e: p + n });
-          p += n;
-        } else return null;
-      }
-      return p === e ? out : null;
-    }
-    function enc(v) {
-      const a = [];
-      while (v >= 128) {
-        a.push((v % 128) | 128);
-        v = Math.floor(v / 128);
-      }
-      a.push(v);
-      return new Uint8Array(a);
-    }
-    function cat(parts) {
-      let n = 0;
-      for (const x of parts) n += x.length;
-      const o = new Uint8Array(n);
-      let k = 0;
-      for (const x of parts) {
-        o.set(x, k);
-        k += x.length;
-      }
-      return o;
-    }
-    function asc(s, e) {
-      let r = "";
-      for (let i = s; i < e; i++) {
-        const c = b[i];
-        if (c < 32 || c > 126) return null;
-        r += String.fromCharCode(c);
-      }
-      return r;
-    }
-    function pushedTab(x) {
-      const k = fields(x.vs, x.e);
-      if (!k) return false;
-      let f5 = -1,
-        f7 = -1,
-        url = "",
-        btn = false;
-      for (const z of k) {
-        if (z.f === 5 && z.w === 0) f5 = z.v;
-        else if (z.f === 7 && z.w === 0) f7 = z.v;
-        else if (z.f === 13 && z.w === 2) {
-          const q = fields(z.vs, z.e),
-            u = q && q.find((y) => y.f === 2 && y.w === 2);
-          if (u) url = asc(u.vs, u.e) || "";
-        } else if (z.f === 17 && z.w === 2 && hasKey(z.vs, z.e)) btn = true;
-      }
-      return (
-        btn &&
-        f5 === 1 &&
-        f7 === 2 &&
-        /^https?:\/\/[^\/]+\/(?:s\/topic\/|magic-act\/)/.test(url)
-      );
-    }
-    function walk(s, e, d) {
-      if (d > 4 || !hasKey(s, e)) return null;
-      const fs = fields(s, e);
-      if (!fs) return null;
-      const parts = [];
-      let last = s,
-        changed = false;
-      for (const x of fs) {
-        if (x.w !== 2 || !hasKey(x.vs, x.e)) continue;
-        let rep;
-        if (pushedTab(x)) rep = new Uint8Array(0);
-        else {
-          const r = walk(x.vs, x.e, d + 1);
-          if (!r) continue;
-          rep = cat([enc(x.f * 8 + 2), enc(r.length), r]);
-        }
-        parts.push(b.subarray(last, x.s));
-        parts.push(rep);
-        last = x.e;
-        changed = true;
-      }
-      if (!changed) return null;
-      parts.push(b.subarray(last, e));
-      return cat(parts);
-    }
-    return walk(s0, e0, 0);
-  }
-  function txChanFrame(u8) {
-    if (u8.length < 200 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
-    const total = ((u8[4] << 24) >>> 0) + (u8[5] << 16) + (u8[6] << 8) + u8[7],
-      he = 16 + ((u8[8] << 8) | u8[9]);
-    if (total !== u8.length || he >= total) return null;
-    const body = txChanClean(u8, he, total);
-    if (!body) return null;
-    const out = new Uint8Array(he + body.length);
-    out.set(u8.subarray(0, he), 0);
-    out.set(body, he);
-    const n = out.length;
-    out[4] = (n >>> 24) & 255;
-    out[5] = (n >>> 16) & 255;
-    out[6] = (n >>> 8) & 255;
-    out[7] = n & 255;
-    return out;
-  }
-  function isChanList(u8, s) {
-    const m = [
-      69, 100, 105, 116, 67, 104, 97, 110, 110, 101, 108, 76, 105, 115, 116, 65,
-      99, 116, 105, 118, 105, 116, 121
-    ];
-    const lim = u8.length - m.length;
-    for (let i = s; (i = u8.indexOf(69, i)) >= 0 && i <= lim; i++) {
-      let ok = true;
-      for (let j = 1; j < m.length; j++)
-        if (u8[i + j] !== m[j]) {
-          ok = false;
-          break;
-        }
-      if (ok) return true;
-    }
-    return false;
-  }
-  function trpcFrame(u8) {
-    if (u8.length < 16 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
-    const total = u32(u8, 4),
-      hl = (u8[8] << 8) | u8[9];
-    if (total !== u8.length || 16 + hl > total) return null;
-    return { hs: 16, he: 16 + hl };
-  }
-  function onTrpcResponse(raw) {
-    let u8 = raw,
-      gz = false;
-    if (u8[0] === 0x1f && u8[1] === 0x8b) {
-      u8 = gunzip(u8);
-      gz = true;
-    }
-    const fr = trpcFrame(u8);
-    if (!fr) return null;
-    if (u8.length > 4500 && isChanList(u8, fr.he)) {
-      const rc = txChanFrame(u8);
-      return rc ? (gz ? gzip(rc) : rc) : null;
-    }
-    indexMarkers(u8, fr.he, u8.length);
-    const body = transform(u8, fr.he, u8.length);
-    if (!body) return null;
-    const out = concat([u8.subarray(0, fr.he), body]);
-    put32(out, 4, out.length);
-    return gz ? gzip(out) : out;
-  }
-  function onTrpcRequest(raw) {
-    let u8 = raw,
-      gz = false;
-    if (u8[0] === 0x1f && u8[1] === 0x8b) {
-      u8 = gunzip(u8);
-      gz = true;
-    }
-    const fr = trpcFrame(u8);
-    if (!fr) return null;
-    const hd = parse(u8, fr.hs, fr.he),
-      fn = hd && hd.find((x) => x.f === 7 && x.w === 2);
-    const func = fn ? ascii(u8, fn.vs, fn.e) : null;
-    if (
-      ENABLE_CUT_TABS &&
-      func &&
-      /\/getNaviPage$/.test(func) &&
-      find(u8, utf8("page_id"), fr.he, u8.length) >= 0 &&
-      find(u8, utf8("bottom"), fr.he, u8.length) >= 0
-    ) {
-      const key = utf8("data_identifier"),
-        kp = find(u8, key, fr.he, u8.length);
-      if (kp >= 0) {
-        const out = u8.slice();
-        let p = kp + key.length;
-        while (p < out.length && (out[p] < 48 || out[p] > 57)) p++;
-        const s = p;
-        while (p < out.length && out[p] >= 48 && out[p] <= 57) p++;
-        if (p > s) {
-          const id = utf8(("0000000000000000000" + Date.now()).slice(-(p - s)));
-          if (id.length === p - s) {
-            out.set(id, s);
-            return gz ? gzip(out) : out;
-          }
-        }
-      }
-    }
-    if (!func || BLOCK_FUNCS.indexOf(func) < 0) return null;
-    const nb = utf8(func.slice(func.lastIndexOf("/") + 1)),
-      out = u8.slice();
-    for (let p = fr.hs; (p = find(out, nb, p, fr.he)) >= 0; p += nb.length)
-      out[p] = out[p] === 0x58 ? 0x59 : 0x58;
-    return gz ? gzip(out) : out;
-  }
-
-  function jHead(b, p) {
-    const c = b[p];
-    let tag = c >> 4;
-    const t = c & 15;
-    p++;
-    if (tag === 15) tag = b[p++];
-    VP = p;
-    return [tag, t];
-  }
-  function jInt(b, p) {
-    const h = jHead(b, p);
-    p = VP;
-    let v;
-    if (h[1] === 12) v = 0;
-    else if (h[1] === 0) {
-      v = (b[p] << 24) >> 24;
-      p += 1;
-    } else if (h[1] === 1) {
-      v = ((b[p] << 24) >> 16) | b[p + 1];
-      p += 2;
-    } else if (h[1] === 2) {
-      v = u32(b, p) | 0;
-      p += 4;
-    } else if (h[1] === 3) {
-      v = u32(b, p) * 4294967296 + u32(b, p + 4);
-      p += 8;
-    } else throw new Error("jce int");
-    VP = p;
-    return v;
-  }
-  function jSkip(b, p, t, e) {
-    let q;
-    switch (t) {
-      case 0:
-        q = p + 1;
-        break;
-      case 1:
-        q = p + 2;
-        break;
-      case 2:
-      case 4:
-        q = p + 4;
-        break;
-      case 3:
-      case 5:
-        q = p + 8;
-        break;
-      case 6:
-        q = p + 1 + b[p];
-        break;
-      case 7:
-        q = p + 4 + u32(b, p);
-        break;
-      case 8:
-      case 9: {
-        const n = jInt(b, p) * (t === 8 ? 2 : 1);
-        q = VP;
-        if (n < 0) throw new Error("jce count");
-        for (let i = 0; i < n; i++) {
-          const h = jHead(b, q);
-          q = jSkip(b, VP, h[1], e);
-        }
-        break;
-      }
-      case 10: {
-        q = p;
-        for (;;) {
-          const h = jHead(b, q);
-          q = VP;
-          if (h[1] === 11) break;
-          q = jSkip(b, q, h[1], e);
-        }
-        break;
-      }
-      case 11:
-      case 12:
-        q = p;
-        break;
-      case 13: {
-        jHead(b, p);
-        const n = jInt(b, VP);
-        q = VP + n;
-        break;
-      }
-      default:
-        throw new Error("jce type " + t);
-    }
-    if (q > e) throw new Error("jce overflow");
-    return q;
-  }
-  function jFields(b, s, e) {
-    const out = [];
-    let p = s;
-    while (p < e) {
-      const h = jHead(b, p),
-        vs = VP;
-      if (h[1] === 11) throw new Error("jce end");
-      const q = jSkip(b, vs, h[1], e);
-      out.push({ tag: h[0], t: h[1], s: p, vs: vs, e: q });
-      p = q;
-    }
-    if (p !== e) throw new Error("jce tail");
-    return out;
-  }
-  function jHeadEnc(tag, t) {
-    return tag < 15 ? [(tag << 4) | t] : [0xf0 | t, tag];
-  }
-  function jIntEnc(tag, v) {
-    if (v === 0) return new Uint8Array(jHeadEnc(tag, 12));
-    if (v >= -128 && v <= 127)
-      return new Uint8Array(jHeadEnc(tag, 0).concat([v & 255]));
-    if (v >= -32768 && v <= 32767)
-      return new Uint8Array(jHeadEnc(tag, 1).concat([(v >> 8) & 255, v & 255]));
-    return new Uint8Array(
-      jHeadEnc(tag, 2).concat([
-        (v >>> 24) & 255,
-        (v >>> 16) & 255,
-        (v >>> 8) & 255,
-        v & 255
-      ])
-    );
-  }
-  function jSimpleList(tag, d) {
-    return concat([
-      new Uint8Array(jHeadEnc(tag, 13).concat([0])),
-      jIntEnc(0, d.length),
-      d
-    ]);
-  }
-  function jStr(b, x) {
-    if (x.t === 6) return ascii(b, x.vs + 1, x.e);
-    if (x.t === 7) return ascii(b, x.vs + 4, x.e);
-    return null;
-  }
-  function jRebuild(b, s, e, fields, edits) {
-    const parts = [];
-    let last = s,
-      changed = false;
-    for (const x of fields) {
-      if (!edits.has(x)) continue;
-      parts.push(b.subarray(last, x.s));
-      const r = edits.get(x);
-      if (r !== DROP) parts.push(r);
-      last = x.e;
-      changed = true;
-    }
-    if (!changed) return null;
-    parts.push(b.subarray(last, e));
-    return concat(parts);
-  }
-  function fixTeenConfig(b, s, e) {
-    const fs = jFields(b, s, e);
-    const code = fs.find((x) => x.tag === 9);
-    const sc = code ? jStr(b, code) : null;
-    if (!sc || !/^[0-9A-F]{32,}$/.test(sc)) return null;
-    const edits = new Map();
-    for (const x of fs) {
-      if (x.tag === 4 && x.t !== 12) edits.set(x, jIntEnc(4, 0));
-      if ((x.tag === 6 || x.tag === 10) && x.t === 10) edits.set(x, DROP);
-    }
-    return jRebuild(b, s, e, fs, edits);
-  }
-  function fixPlayTips(b, s, e) {
-    const fs = jFields(b, s, e),
-      m = fs.find((x) => x.tag === 1 && x.t === 8);
-    if (!m) return null;
-    const n = jInt(b, m.vs);
-    let q = VP;
-    const keep = [];
-    let dropped = 0;
-    for (let i = 0; i < n; i++) {
-      const st = q;
-      const hk = jHead(b, q),
-        kvs = VP,
-        ke = jSkip(b, kvs, hk[1], e);
-      const key = jStr(b, { t: hk[1], vs: kvs, e: ke });
-      const hv = jHead(b, ke),
-        ve = jSkip(b, VP, hv[1], e);
-      if (key === "4_operator_info") dropped++;
-      else keep.push(b.subarray(st, ve));
-      q = ve;
-    }
-    if (q !== m.e || !dropped) return null;
-    const enc = concat(
-      [new Uint8Array(jHeadEnc(1, 8)), jIntEnc(0, keep.length)].concat(keep)
-    );
-    const edits = new Map();
-    edits.set(m, enc);
-    return jRebuild(b, s, e, fs, edits);
-  }
-  function fixRollAds(b, s, e) {
-    const fs = jFields(b, s, e),
-      l = fs.find((x) => x.tag === 2 && x.t === 9);
-    if (!l || jInt(b, l.vs) <= 0 || find(b, utf8("livemsg"), l.vs, l.e) < 0)
-      return null;
-    const edits = new Map();
-    edits.set(l, concat([new Uint8Array(jHeadEnc(2, 9)), jIntEnc(0, 0)]));
-    return jRebuild(b, s, e, fs, edits);
-  }
-  function fixPauseAd(b, s, e) {
-    const fs = jFields(b, s, e),
-      w = fs.find((x) => x.tag === 1 && x.t === 10);
-    if (!w || b[w.e - 1] !== 0x0b) return null;
-    const ws = jFields(b, w.vs, w.e - 1),
-      l = ws.find((x) => x.tag === 1 && x.t === 13);
-    if (!l) return null;
-    jHead(b, l.vs);
-    const n = jInt(b, VP),
-      ds = VP;
-    if (ds + n !== l.e) return null;
-    const inner = jFields(b, ds, l.e),
-      list = inner.find((x) => x.tag === 0 && x.t === 9);
-    if (
-      !list ||
-      jInt(b, list.vs) <= 0 ||
-      find(b, utf8("livemsg"), list.vs, list.e) < 0
-    )
-      return null;
-    const le = new Map();
-    le.set(
-      l,
-      jSimpleList(1, concat([new Uint8Array(jHeadEnc(0, 9)), jIntEnc(0, 0)]))
-    );
-    const nw = concat([
-      b.subarray(w.s, w.vs),
-      jRebuild(b, w.vs, w.e - 1, ws, le),
-      new Uint8Array([0x0b])
-    ]);
-    const edits = new Map();
-    edits.set(w, nw);
-    return jRebuild(b, s, e, fs, edits);
-  }
-  function fixSplash(b, s, e) {
-    if (
-      find(b, utf8("ad_splash"), s, e) < 0 &&
-      find(b, utf8("SpaServerData"), s, e) < 0
-    )
-      return null;
-    const fs = jFields(b, s, e),
-      edits = new Map();
-    for (const x of fs) {
-      if (
-        (x.tag === 2 || x.tag === 3 || x.tag === 4) &&
-        x.t === 9 &&
-        jInt(b, x.vs) > 0
-      )
-        edits.set(
-          x,
-          concat([new Uint8Array(jHeadEnc(x.tag, 9)), jIntEnc(0, 0)])
-        );
-    }
-    return edits.size ? jRebuild(b, s, e, fs, edits) : null;
-  }
-  function onJce(raw) {
-    const b = raw,
-      n = b.length;
-    if (n < 100 || b[0] !== 0x13 || u32(b, 1) !== n || b[n - 1] !== 0x03)
-      return null;
-    const cmd = (b[8] << 16) | (b[9] << 8) | b[10];
-    const fix =
-      cmd === JCE_TEEN_CONFIG
-        ? fixTeenConfig
-        : cmd === JCE_PLAY_TIPS
-          ? fixPlayTips
-          : JCE_ROLL_ADS.indexOf(cmd) >= 0
-            ? fixRollAds
-            : cmd === JCE_PAUSE_AD
-              ? fixPauseAd
-              : cmd === JCE_SPLASH
-                ? fixSplash
-                : null;
-    if (!fix) return null;
-    const gz = find(
-      b,
-      new Uint8Array([0x1f, 0x8b, 0x08]),
-      60,
-      Math.min(n, 140)
-    );
-    if (gz < 4) return null;
-    const inner = gunzip(b.subarray(gz, n - 1));
-    const m = inner.length;
-    if (
-      u32(b, gz - 4) !== m ||
-      m < 18 ||
-      inner[0] !== 0x26 ||
-      u32(inner, 1) !== m ||
-      inner[m - 1] !== 0x28
-    )
-      return null;
-    const top = jFields(inner, 16, m - 1),
-      body = top.find((x) => x.tag === 1 && x.t === 13);
-    if (!body) return null;
-    jHead(inner, body.vs);
-    const bl = jInt(inner, VP),
-      bs = VP;
-    if (bs + bl !== body.e) return null;
-    const nb = fix(inner, bs, bs + bl);
-    if (!nb) return null;
-    const ni = concat([
-      inner.subarray(0, body.s),
-      jSimpleList(1, nb),
-      inner.subarray(body.e, m)
-    ]);
-    put32(ni, 1, ni.length);
-    const head = b.slice(0, gz);
-    put32(head, gz - 4, ni.length);
-    const out = concat([head, gzip(ni), new Uint8Array([0x03])]);
-    put32(out, 1, out.length);
-    return out;
-  }
-
-  const SIMPLE_KEY = "simple_mode_config";
-  function patchSimpleMode(js) {
-    let o;
-    try {
-      o = JSON.parse(js);
-    } catch (x) {
-      return null;
-    }
-    if (!o || typeof o !== "object" || Array.isArray(o)) return null;
-    const fc =
-      o.feature_config && typeof o.feature_config === "object"
-        ? o.feature_config
-        : {};
-    if (
-      o.enable === 1 &&
-      fc.enable === 1 &&
-      fc.tab_bar_cut_enable === 1 &&
-      fc.tab_bar_cut_whitelist === TAB_CUT_WHITELIST
-    )
-      return null;
-    fc.enable = 1;
-    fc.tab_bar_cut_enable = 1;
-    fc.tab_bar_cut_whitelist = TAB_CUT_WHITELIST;
-    o.enable = 1;
-    o.feature_config = fc;
-    return JSON.stringify(o);
-  }
-
-  function simpleModeJson() {
-    return JSON.stringify({
-      enable: 1,
-      launch_config: {
-        enable: 1,
-        delay_create_tab_enable: 1,
-        delay_create_tab_whitelist: ""
-      },
-      feature_config: {
-        enable: 1,
-        tab_bar_cut_enable: 1,
-        tab_bar_cut_whitelist: TAB_CUT_WHITELIST
-      }
-    });
-  }
-  function simpleModeEntry() {
-    const v = concat([
-      lenField(1, utf8(simpleModeJson())),
-      ev(16),
-      ev(11276),
-      lenField(4, utf8(SIMPLE_KEY))
-    ]);
-    return concat([lenField(1, utf8(SIMPLE_KEY)), lenField(2, v)]);
-  }
-  function patchNoQuic(js) {
-    let o;
-    try {
-      o = JSON.parse(js);
-    } catch (x) {
-      return null;
-    }
-    const q = o && o.quic;
-    if (
-      !q ||
-      typeof q !== "object" ||
-      (q.enabled === false &&
-        q.allPbReqEnabled === false &&
-        q.allJceReqEnabled === false)
-    )
-      return null;
-    q.enabled = false;
-    q.allPbReqEnabled = false;
-    q.allJceReqEnabled = false;
-    return JSON.stringify(o);
-  }
-  function patchNoPreResolve(js) {
-    let o;
-    try {
-      o = JSON.parse(js);
-    } catch (x) {
-      return null;
-    }
-    if (
-      !o ||
-      typeof o !== "object" ||
-      Array.isArray(o) ||
-      (o.enablePreResolve === false &&
-        o.enableNac === false &&
-        o.enableHdns === false)
-    )
-      return null;
-    o.enablePreResolve = false;
-    o.enableNac = false;
-    o.enableHdns = false;
-    return JSON.stringify(o);
-  }
-  const AB_PATCH = ENABLE_CUT_TABS
-    ? {
-        simple_mode_config: patchSimpleMode,
-        ios_nx_netframework_compatible: patchNoQuic,
-        ios_nx_netframework_compatible_bbtf: patchNoQuic,
-        network_resolve_config: patchNoPreResolve
-      }
-    : {
-        ios_nx_netframework_compatible: patchNoQuic,
-        ios_nx_netframework_compatible_bbtf: patchNoQuic,
-        network_resolve_config: patchNoPreResolve
-      };
-  const AB_NEEDLES = [
-    utf8(SIMPLE_KEY),
-    utf8("ios_nx_netframework_compatible"),
-    utf8("network_resolve_config")
-  ];
-  function onAbConfig(raw) {
-    let u8 = raw,
-      gz = false;
-    if (u8[0] === 0x1f && u8[1] === 0x8b) {
-      u8 = gunzip(u8);
-      gz = true;
-    }
-    const top = parse(u8, 0, u8.length);
-    if (!top) return null;
-    const edits = new Map();
-    let found = false;
-    for (const x of top) {
-      if (
-        x.f !== 3 ||
-        x.w !== 2 ||
-        !AB_NEEDLES.some((kb) => find(u8, kb, x.vs, x.e) >= 0)
-      )
-        continue;
-      const ef = parse(u8, x.vs, x.e);
-      const k = ef && ef.find((z) => z.f === 1 && z.w === 2),
-        v = ef && ef.find((z) => z.f === 2 && z.w === 2);
-      const key = k && v ? ascii(u8, k.vs, k.e) : null;
-      if (!key || !Object.prototype.hasOwnProperty.call(AB_PATCH, key))
-        continue;
-      const vf = parse(u8, v.vs, v.e),
-        j = vf && vf.find((z) => z.f === 1 && z.w === 2);
-      if (!j) continue;
-      if (key === SIMPLE_KEY) found = true;
-      const js = text(u8, j.vs, j.e),
-        nj = js ? AB_PATCH[key](js) : null;
-      if (!nj) continue;
-      const vm = new Map();
-      vm.set(j, lenField(1, utf8(nj)));
-      const nv = rebuild(u8, v.vs, v.e, vf, vm);
-      const em = new Map();
-      em.set(v, lenField(2, nv));
-      edits.set(x, lenField(3, rebuild(u8, x.vs, x.e, ef, em)));
-    }
-    let out = rebuild(u8, 0, u8.length, top, edits);
-    if (
-      ENABLE_CUT_TABS &&
-      !out &&
-      !found &&
-      top.some((x) => x.f === 1 && x.w === 0 && x.v === 100) &&
-      top.some((x) => x.f === 3 && x.w === 2)
-    )
-      out = concat([u8, lenField(3, simpleModeEntry())]);
-    if (!out) return null;
-    return gz ? gzip(out) : out;
-  }
-
-  function getHeaderCaseInsensitive(headers, target) {
-    if (!headers || typeof headers !== "object") return "";
-    const low = target.toLowerCase();
-    for (const k of Object.keys(headers)) {
-      if (k.toLowerCase() === low) return String(headers[k] || "");
-    }
-    return "";
-  }
-  function doneBinary(r) {
-    if (!r) {
-      $done({});
-      return;
-    }
-    const isQX = typeof $task !== "undefined";
-    $done(isQX ? { bodyBytes: toBuf(r) } : { body: r });
-  }
-  function main() {
-    const url = ($request && $request.url) || "",
-      host = (url.split("/")[2] || "").split(":")[0];
-    const isResp = typeof $response !== "undefined" && $response !== null;
-    try {
-      if (!isResp) {
-        const rawBody = $request
-          ? $request.bodyBytes !== undefined
-            ? $request.bodyBytes
-            : $request.body
-          : null;
-        const b = host === "i.video.qq.com" ? toU8(rawBody) : null;
-        const r = b && b.length ? onTrpcRequest(b) : null;
-        doneBinary(r);
-        return;
-      }
-      if (host === "rdelivery.qq.com") {
-        if (!ENABLE_CUT_TABS) {
-          $done({});
-          return;
-        }
-        let s = "";
-        if (typeof $response.body === "string") s = $response.body;
-        else {
-          const ub = toU8(
-            $response.bodyBytes !== undefined
-              ? $response.bodyBytes
-              : $response.body
-          );
-          if (ub) s = text(ub, 0, ub.length) || "";
-        }
-        const o = /"tab_gray"\s*:\s*true/.test(s)
-          ? s.replace(/("tab_gray"\s*:\s*)true/, "$1false")
-          : null;
-        $done(o ? { body: o } : {});
-        return;
-      }
-      const rawResp =
-        $response.bodyBytes !== undefined
-          ? $response.bodyBytes
-          : $response.body;
-      const b = toU8(rawResp);
-      let r = null;
-      if (b && b.length) {
-        if (host === "i.video.qq.com") r = onTrpcResponse(b);
-        else if (host === "iacc.qq.com") r = onJce(b);
-        else if (
-          host === "config.ab.qq.com" &&
-          url.split("?")[0].endsWith("/tab/GetTabRemoteConfig")
-        ) {
-          const ua = getHeaderCaseInsensitive(
-            $request && $request.headers,
-            "user-agent"
-          );
-          if (!ua || /live4iphone|qqlive/i.test(ua)) r = onAbConfig(b);
-        }
-      }
-      doneBinary(r);
-    } catch (e) {
-      console.log("txvideo-ad-clean: " + e);
-      $done({});
-    }
-  }
-  main();
-})();

  ```
  </details>
- 原始 Res/vendor/source/Hey-sayiwanna/Txvideoad.surge.v1.22.js · 新增成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -0,0 +1,953 @@
+/*
+ * Txvideoad.surge.v1.22.js（v1.22：底栏可选保留哪几个入口，默认「首页+会员中心+个人中心」；参数在 Surge 模块 / Loon 插件里改。
+ *   Surge 参数 底栏、Loon 参数 tabs：用 + 连接要保留的入口（首页、短剧、会员中心、好物、个人中心），填「全部」保持原样；
+ *   首页和个人中心总会保留，底栏最少 3 个（不够时补会员中心）。v1.21 起删除顶部频道栏里被强推的新剧 / 活动专题标签。）
+ * Upstream logic: TG@ZenMoFiShi (TxvideoAD.snippet / Txvideoad.js, 2026-11-03)
+ * Surge adaptation: Surge / Loon ($request.body / $response.body Uint8Array) and Quantumult X (bodyBytes ArrayBuffer).
+ */
+(() => {
+  // 参数：Surge 是 "底栏=…&更多功能=隐藏" 字符串；Loon 是对象 {tabs: "…"}
+  function parseArgs(raw) {
+    const out = {};
+    if (raw && typeof raw === "object") {
+      for (const k of Object.keys(raw)) if (raw[k] != null) out[k] = String(raw[k]);
+    } else if (typeof raw === "string") {
+      for (const part of raw.split("&")) {
+        const eq = part.indexOf("=");
+        if (eq <= 0) continue;
+        try { out[decodeURIComponent(part.slice(0, eq).trim())] = decodeURIComponent(part.slice(eq + 1).trim()); }
+        catch (_) { out[part.slice(0, eq).trim()] = part.slice(eq + 1).trim(); }
+      }
+    }
+    return out;
+  }
+  const ARGS = parseArgs(typeof $argument !== "undefined" ? $argument : "");
+  // 个人中心底部「更多功能」：Surge 参数「更多功能」（隐藏 / 保留），旧参数 drop_more（1 / 0）也认；默认隐藏
+  const MORE = String(ARGS["更多功能"] != null ? ARGS["更多功能"] : ARGS.drop_more != null ? ARGS.drop_more : "");
+  const ENABLE_DROP_MORE = !/^(?:0|false|保留|显示)$/.test(MORE.trim());
+
+  // 底栏：腾讯视频底栏固定顺序 首页(0) 短剧(1) 会员中心(2，接口里叫「会员专区」) 好物(3) 个人中心(4)
+  const TABS = [
+    { key: "main_entrance", names: ["首页"] },
+    { key: "smallvideo_entrance", names: ["短剧"] },
+    { key: "vip_entrance", names: ["会员中心", "会员专区", "会员"] },
+    { key: "goods_entrance", names: ["好物"] },
+    { key: "personal_entrance", names: ["个人中心", "我的"] }
+  ];
+  const KEEP = (() => {
+    let v = ARGS["底栏"] != null ? ARGS["底栏"] : ARGS.tabs;
+    if (v == null || /^\s*$/.test(v) || /[{}]/.test(v)) v = "首页+会员中心+个人中心";  // 没填或占位符没替换：用默认
+    if (/全部/.test(v)) return null;
+    const keep = new Set([0, 4]);  // 首页、个人中心总保留
+    for (const w of v.split(/[+＋,，、\s]+/)) {
+      const i = TABS.findIndex(t => t.names.indexOf(w) >= 0);
+      if (i >= 0) keep.add(i);
+    }
+    if (keep.size < 3) keep.add(2);  // 腾讯视频底栏最少 3 个：只填了首页 + 个人中心时补上会员中心
+    return keep.size === TABS.length ? null : keep;
+  })();
+  const ENABLE_CUT_TABS = KEEP !== null;
+  const TAB_DROP_KEYS = ENABLE_CUT_TABS ? TABS.filter((t, i) => !KEEP.has(i)).map(t => t.key) : [];
+  const TAB_DROP_TITLES = ENABLE_CUT_TABS ? [].concat(...TABS.filter((t, i) => !KEEP.has(i)).map(t => t.names)) : [];
+  const TAB_CUT_WHITELIST = ENABLE_CUT_TABS ? Array.from(KEEP).sort((a, b) => a - b).join(";") : "";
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
+    const e = encodeURIComponent(s), a = [];
+    for (let i = 0; i < e.length; i++) {
+      if (e[i] === "%") { a.push(parseInt(e.substr(i + 1, 2), 16)); i += 2; }
+      else a.push(e.charCodeAt(i));
+    }
+    return new Uint8Array(a);
+  }
+  function text(b, s, e) {
+    let r = "";
+    for (let i = s; i < e; i++) r += "%" + (b[i] < 16 ? "0" : "") + b[i].toString(16);
+    try { return decodeURIComponent(r); } catch (x) { return null; }
+  }
+  function ascii(b, s, e) {
+    let r = "";
+    for (let i = s; i < e; i++) { if (b[i] < 32 || b[i] > 126) return null; r += String.fromCharCode(b[i]); }
+    return r;
+  }
+  function concat(parts) {
+    let n = 0;
+    for (const p of parts) n += p.length;
+    const o = new Uint8Array(n);
+    let k = 0;
+    for (const p of parts) { o.set(p, k); k += p.length; }
+    return o;
+  }
+  function find(h, n, s, e) {
+    const f = n[0], m = n.length;
+    outer: for (let i = s; i <= e - m; i++) {
+      if (h[i] !== f) continue;
+      for (let j = 1; j < m; j++) if (h[i + j] !== n[j]) continue outer;
+      return i;
+    }
+    return -1;
+  }
+  function u32(b, p) { return ((b[p] << 24) >>> 0) + (b[p + 1] << 16) + (b[p + 2] << 8) + b[p + 3]; }
+  function put32(b, p, v) { b[p] = (v >>> 24) & 255; b[p + 1] = (v >>> 16) & 255; b[p + 2] = (v >>> 8) & 255; b[p + 3] = v & 255; }
+  function toU8(x) {
+    if (!x) return null;
+    const tag = Object.prototype.toString.call(x);
+    if (tag === "[object Uint8Array]") return x;
+    if (tag === "[object ArrayBuffer]") return new Uint8Array(x);
+    if (ArrayBuffer.isView(x)) return new Uint8Array(x.buffer, x.byteOffset, x.byteLength);
+    return null;
+  }
+  function toBuf(u) { return u.buffer.slice(u.byteOffset, u.byteOffset + u.byteLength); }
+
+  const LB = [3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43, 51, 59, 67, 83, 99, 115, 131, 163, 195, 227, 258];
+  const LE = [0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 0];
+  const DB = [1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257, 385, 513, 769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385, 24577];
+  const DE = [0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13];
+  const CLO = [16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15];
+  function huff(len, n) {
+    const count = new Uint16Array(16), offs = new Uint16Array(16), sym = new Uint16Array(n);
+    for (let i = 0; i < n; i++) count[len[i]]++;
+    count[0] = 0;
+    for (let i = 1; i < 16; i++) offs[i] = offs[i - 1] + count[i - 1];
+    for (let i = 0; i < n; i++) if (len[i]) sym[offs[len[i]]++] = i;
+    return { count: count, sym: sym };
+  }
+  function inflate(src, start) {
+    let ip = start, bb = 0, bc = 0, op = 0, out = new Uint8Array(src.length * 4 + 4096);
+    function room(n) {
+      if (op + n <= out.length) return;
+      let l = out.length * 2;
+      while (l < op + n) l *= 2;
+      const o = new Uint8Array(l);
+      o.set(out.subarray(0, op));
+      out = o;
+    }
+    function bits(n) {
+      while (bc < n) { if (ip >= src.length) throw new Error("inflate eof"); bb |= src[ip++] << bc; bc += 8; }
+      const v = bb & ((1 << n) - 1);
+      bb >>>= n; bc -= n;
+      return v;
+    }
+    function dec(h) {
+      let code = 0, first = 0, index = 0;
+      for (let l = 1; l < 16; l++) {
+        code |= bits(1);
+        const c = h.count[l];
+        if (code - c < first) return h.sym[index + (code - first)];
+        index += c; first += c; first <<= 1; code <<= 1;
+      }
+      throw new Error("inflate code");
+    }
+    let fl = null, fd = null;
+    for (;;) {
+      const last = bits(1), type = bits(2);
+      if (type === 0) {
+        bb = 0; bc = 0;
+        const n = src[ip] | (src[ip + 1] << 8);
+        ip += 4;
+        if (ip + n > src.length) throw new Error("inflate stored");
+        room(n); out.set(src.subarray(ip, ip + n), op); op += n; ip += n;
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
+          hl = fl; hd = fd;
+        } else {
+          const nl = bits(5) + 257, nd = bits(5) + 1, nc = bits(4) + 4;
+          const cl = new Uint8Array(19);
+          for (let i = 0; i < nc; i++) cl[CLO[i]] = bits(3);
+          const ch = huff(cl, 19), ls = new Uint8Array(nl + nd);
+          for (let i = 0; i < nl + nd;) {
+            const s = dec(ch);
+            if (s < 16) ls[i++] = s;
+            else {
+              let r, v = 0;
+              if (s === 16) { if (!i) throw new Error("inflate rep"); v = ls[i - 1]; r = 3 + bits(2); }
+              else if (s === 17) r = 3 + bits(3);
+              else r = 11 + bits(7);
+              if (i + r > nl + nd) throw new Error("inflate rep");
+              while (r--) ls[i++] = v;
+            }
+          }
+          hl = huff(ls.subarray(0, nl), nl); hd = huff(ls.subarray(nl), nd);
+        }
+        for (;;) {
+          let s = dec(hl);
+          if (s < 256) { room(1); out[op++] = s; }
+          else if (s === 256) break;
+          else {
+            s -= 257;
+            if (s >= 29) throw new Error("inflate len");
+            const len = LB[s] + bits(LE[s]), ds = dec(hd);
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
+    return { data: out.subarray(0, op), end: ip };
+  }
+  function gunzip(b) {
+    if (b[0] !== 0x1f || b[1] !== 0x8b || b[2] !== 8) throw new Error("not gzip");
+    const f = b[3];
+    let p = 10;
+    if (f & 4) p += 2 + (b[p] | (b[p + 1] << 8));
+    if (f & 8) { while (b[p]) p++; p++; }
+    if (f & 16) { while (b[p]) p++; p++; }
+    if (f & 2) p += 2;
+    const r = inflate(b, p);
+    if (r.end + 8 > b.length) throw new Error("gzip trailer");
+    const isize = (b[r.end + 4] | (b[r.end + 5] << 8) | (b[r.end + 6] << 16) | (b[r.end + 7] << 24)) >>> 0;
+    if (isize !== (r.data.length >>> 0)) throw new Error("gzip size");
+    return r.data;
+  }
+  let CRC = null;
+  function crc32(b) {
+    if (!CRC) {
+      CRC = new Uint32Array(256);
+      for (let n = 0; n < 256; n++) { let c = n; for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1; CRC[n] = c >>> 0; }
+    }
+    let c = 0xffffffff;
+    for (let i = 0; i < b.length; i++) c = CRC[(c ^ b[i]) & 255] ^ (c >>> 8);
+    return (c ^ 0xffffffff) >>> 0;
+  }
+  function gzip(d) {
+    const blocks = Math.max(1, Math.ceil(d.length / 65535));
+    const o = new Uint8Array(10 + blocks * 5 + d.length + 8);
+    o.set([0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 255]);
+    let p = 10;
+    for (let i = 0; i < blocks; i++) {
+      const s = i * 65535, n = Math.min(65535, d.length - s);
+      o[p++] = i === blocks - 1 ? 1 : 0;
+      o[p++] = n & 255; o[p++] = n >> 8; o[p++] = ~n & 255; o[p++] = (~n >> 8) & 255;
+      o.set(d.subarray(s, s + n), p); p += n;
+    }
+    const c = crc32(d), z = d.length >>> 0;
+    o[p++] = c & 255; o[p++] = (c >>> 8) & 255; o[p++] = (c >>> 16) & 255; o[p++] = c >>> 24;
+    o[p++] = z & 255; o[p++] = (z >>> 8) & 255; o[p++] = (z >>> 16) & 255; o[p++] = z >>> 24;
+    return o;
+  }
+
+  let VP = 0;
+  function rv(b, p, e) {
+    let x = 0, m = 1, c;
+    do {
+      if (p >= e || m > 72057594037927936) return -1;
+      c = b[p++];
+      x += (c & 127) * m;
+      m *= 128;
+    } while (c & 128);
+    VP = p;
+    return x;
+  }
+  function ev(v) {
+    const a = [];
+    while (v >= 128) { a.push((v % 128) | 128); v = Math.floor(v / 128); }
+    a.push(v);
+    return new Uint8Array(a);
+  }
+  function lenField(f, d) { return concat([ev(f * 8 + 2), ev(d.length), d]); }
+  function parse(b, s, e) {
+    const out = [];
+    let p = s;
+    while (p < e) {
+      const ts = p, k = rv(b, p, e);
+      if (k < 8) return null;
+      p = VP;
+      const f = Math.floor(k / 8), w = k % 8;
+      if (w === 0) {
+        const v = rv(b, p, e);
+        if (v < 0) return null;
+        out.push({ f: f, w: w, s: ts, vs: p, e: VP, v: v });
+        p = VP;
+      } else if (w === 1 || w === 5) {
+        const n = w === 1 ? 8 : 4;
+        if (p + n > e) return null;
+        out.push({ f: f, w: w, s: ts, vs: p, e: p + n });
+        p += n;
+      } else if (w === 2) {
+        const l = rv(b, p, e);
+        if (l < 0) return null;
+        p = VP;
+        if (p + l > e) return null;
+        out.push({ f: f, w: w, s: ts, vs: p, e: p + l });
+        p += l;
+      } else return null;
+    }
+    return out;
+  }
+  function rebuild(b, s, e, fields, edits) {
+    const parts = [];
+    let last = s, changed = false;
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
+  let MARK = {}, ALL = [];
+  function indexMarkers(b, s, e) {
+    MARK = {}; ALL = [];
+    for (const m of MARKERS) {
+      const nb = utf8(m), arr = [];
+      for (let p = s; (p = find(b, nb, p, e)) >= 0; p += nb.length) arr.push(p);
+      MARK[m] = arr;
+      ALL = ALL.concat(arr);
+    }
+    ALL.sort((x, y) => x - y);
+  }
+  function inRange(arr, s, e) {
+    let lo = 0, hi = arr.length;
+    while (lo < hi) { const mid = (lo + hi) >> 1; if (arr[mid] < s) lo = mid + 1; else hi = mid; }
+    return lo < arr.length && arr[lo] < e;
+  }
+  function has(m, s, e) { return inRange(m ? MARK[m] || [] : ALL, s, e); }
+
+  function kidsOf(b, recs, f) {
+    const r = [];
+    for (const x of recs) if (x.f === f && x.w === 2) { const k = parse(b, x.vs, x.e); if (k) r.push(k); }
+    return r;
+  }
+  function blocksAt(b, kids) {
+    let level = [kids];
+    for (const f of [2, 5, 1]) {
+      const next = [];
+      for (const k of level) for (const c of kidsOf(b, k, f)) next.push(c);
+      level = next;
+      if (!level.length) break;
+    }
+    return level;
+  }
+  function adBlock(b, k) { return k.some(x => (x.f === 3 || x.f === 4) && x.w === 2 && AD_ANY.indexOf(anyName(b, x.vs, x.e)) >= 0); }
+  function adAtPath(b, kids) { return blocksAt(b, kids).some(k => adBlock(b, k)); }
+  function adOnlyAtPath(b, kids) {
+    const l = blocksAt(b, kids);
+    return l.length > 0 && l.every(k => adBlock(b, k));
+  }
+  function wrapsAny(b, k) {
+    if (anyName(b, k.vs, k.e)) return true;
+    const w = parse(b, k.vs, k.e);
+    return !!w && w.some(z => z.f === 2 && z.w === 2 && anyName(b, z.vs, z.e));
+  }
+  function isAdElement(b, x, kids) {
+    for (const k of kids) {
+      if (k.w !== 2 || (k.f !== 1 && k.f !== 2 && k.f !== 10)) continue;
+      if (k.f === 10 && has("AdFeedInfo", k.vs, k.e) && wrapsAny(b, k)) return true;
+      const t = anyName(b, k.vs, k.e);
+      if (t && AD_ANY.indexOf(t) >= 0) return true;
+    }
+    const f1 = kids.find(k => k.f === 1 && k.w === 2), f2 = kids.find(k => k.f === 2 && k.w === 2);
+    if (f1 && f2 && f2.e - f2.vs > 3 && f2.e - f2.vs < 64) {
+      const t = ascii(b, f2.vs, f2.e), id = ascii(b, f1.vs, f1.e);
+      if (t && id && DROP_MODULES.indexOf(t) >= 0 && /\.\d+\.\d+$/.test(id)) return true;
+      if (t && id !== null && /^[a-z0-9_]+$/.test(t) && /(^ad_|_ad_|_ad$|^mod_ad|adfeed$)/.test(t) && (id === "" || /\.\d+\.\d+$/.test(id) || /^(?:ad_block_|mod_ad)/.test(id))) return true;
+      if (id && /^(?:ad_block_\d+|mod_adfeed)$/.test(id) && has("AdFeedInfo", x.vs, x.e)) return true;
+    }
+    if ((!f1 || f1.e === f1.vs || AD_MODULE_IDS.indexOf(ascii(b, f1.vs, f1.e)) >= 0) && has("AdFeedInfo", x.vs, x.e) && adAtPath(b, kids)) return true;
+    if (adOnlyAtPath(b, kids)) return true;
+    if (x.f === 1 && adBlock(b, kids)) return true;
+    return false;
+  }
+  function tabFix(b, x) {
+    if (anyName(b, x.vs, x.e) !== "GetTabListRsp") return null;
+    const rest = parse(b, ANYV, x.e);
+    const v = rest && rest.find(r => r.f === 2 && r.w === 2);
+    if (!v) return null;
+    const vf = parse(b, v.vs, v.e);
+    if (!vf) return null;
+    const items = vf.filter(r => r.f === 1 && r.w === 2), drop = new Set();
+    for (const it of items) {
+      const ik = parse(b, it.vs, it.e);
+      if (!ik) return null;
+      let key = "", title = "";
+      for (const r of ik) {
+        if (r.f === 3 && r.w === 2) title = text(b, r.vs, r.e) || "";
+        if (r.f === 22 && r.w === 2) {
+          const rk = parse(b, r.vs, r.e), k1 = rk && rk.find(z => z.f === 1 && z.w === 2);
+          if (k1) key = ascii(b, k1.vs, k1.e) || "";
+        }
+      }
+      if (TAB_DROP_KEYS.indexOf(key) >= 0 || TAB_DROP_TITLES.indexOf(title) >= 0) drop.add(it);
+    }
+    if (!drop.size) return null;
+    const edits = new Map();
+    let idx = 0;
+    for (const it of items) {
+      if (drop.has(it)) { edits.set(it, DROP); continue; }
+      const ik = parse(b, it.vs, it.e), parts = [];
+      if (idx > 0) parts.push(ev(16), ev(idx));
+      for (const r of ik) if (!(r.f === 2 && r.w === 0)) parts.push(b.subarray(r.s, r.e));
+      edits.set(it, lenField(1, concat(parts)));
+      idx++;
+    }
+    const nv = rebuild(b, v.vs, v.e, vf, edits);
+    return lenField(x.f, concat([b.subarray(x.vs, v.s), lenField(2, nv), b.subarray(v.e, x.e)]));
+  }
+  function clean(b, s, e, depth) {
+    if (depth > 48 || !has(null, s, e)) return null;
+    const fs = parse(b, s, e);
+    if (!fs) return null;
+    const edits = new Map();
+    for (const x of fs) {
+      if (x.w !== 2 || x.e - x.vs < 2 || !has(null, x.vs, x.e)) continue;
+      const kids = parse(b, x.vs, x.e);
+      if (!kids || !kids.length) continue;
+      if (isAdElement(b, x, kids)) { edits.set(x, DROP); continue; }
+      if (has("GetTabListRsp", x.vs, x.e)) {
+        const t = tabFix(b, x);
+        if (t) { edits.set(x, t); continue; }
+      }
+      const r = clean(b, x.vs, x.e, depth + 1);
+      if (r) edits.set(x, lenField(x.f, r));
+    }
+    return rebuild(b, s, e, fs, edits);
+  }
+  const PC_PAGE = utf8("personal_center_page"), AD_FEED = utf8("pb.AdFeed");
+  function transform(b, s, e) {
+    const top = parse(b, s, e);
+    if (!top) return null;
+    if (has("teenager_popup_ctrl", s, e)) {
+      const isCtrl = top.some(x => {
+        if (x.f !== 7 || x.w !== 2) return false;
+        const k = parse(b, x.vs, x.e), v = k && k.find(z => z.f === 2 && z.w === 2);
+        return !!v && ascii(b, v.vs, v.e) === "teenager_popup_ctrl";
+      });
+      if (isCtrl) {
+        const edits = new Map();
+        for (const x of top) if (x.f === 1) edits.set(x, DROP);
+        return rebuild(b, s, e, top, edits);
+      }
+    }
+    if (find(b, PC_PAGE, s, e) >= 0) {
+      const f5 = top.find(x => x.f === 5 && x.w === 2 && find(b, PC_PAGE, x.vs, x.e) >= 0);
+      if (f5) {
+        const edits = new Map();
+        for (const x of top) if (x.w === 2 && x !== f5 && find(b, AD_FEED, x.vs, x.e) >= 0) edits.set(x, DROP);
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
+    function hasKey(s, e) {
+      const lim = e - KEY.length;
+      for (let i = s; (i = b.indexOf(110, i)) >= 0 && i <= lim; i++) {
+        let ok = true;
+        for (let j = 1; j < KEY.length; j++) if (b[i + j] !== KEY[j]) { ok = false; break; }
+        if (ok) return true;
+      }
+      return false;
+    }
+    let P = 0;
+    function rd(p, e) {
+      let x = 0, m = 1, c;
+      do { if (p >= e || m > 72057594037927936) return -1; c = b[p++]; x += (c & 127) * m; m *= 128; } while (c & 128);
+      P = p; return x;
+    }
+    function fields(s, e) {
+      const out = []; let p = s;
+      while (p < e) {
+        const ts = p, k = rd(p, e); if (k < 8) return null; p = P;
+        const f = Math.floor(k / 8), w = k % 8;
+        if (w === 0) { const v = rd(p, e); if (v < 0) return null; out.push({ f: f, w: w, s: ts, vs: p, e: P, v: v }); p = P; }
+        else if (w === 2) { const l = rd(p, e); if (l < 0 || P + l > e) return null; out.push({ f: f, w: w, s: ts, vs: P, e: P + l }); p = P + l; }
+        else if (w === 1 || w === 5) { const n = w === 1 ? 8 : 4; if (p + n > e) return null; out.push({ f: f, w: w, s: ts, vs: p, e: p + n }); p += n; }
+        else return null;
+      }
+      return p === e ? out : null;
+    }
+    function enc(v) { const a = []; while (v >= 128) { a.push((v % 128) | 128); v = Math.floor(v / 128); } a.push(v); return new Uint8Array(a); }
+    function cat(parts) { let n = 0; for (const x of parts) n += x.length; const o = new Uint8Array(n); let k = 0; for (const x of parts) { o.set(x, k); k += x.length; } return o; }
+    function asc(s, e) { let r = ""; for (let i = s; i < e; i++) { const c = b[i]; if (c < 32 || c > 126) return null; r += String.fromCharCode(c); } return r; }
+    function pushedTab(x) {
+      const k = fields(x.vs, x.e);
+      if (!k) return false;
+      let f5 = -1, f7 = -1, url = "", btn = false;
+      for (const z of k) {
+        if (z.f === 5 && z.w === 0) f5 = z.v;
+        else if (z.f === 7 && z.w === 0) f7 = z.v;
+        else if (z.f === 13 && z.w === 2) { const q = fields(z.vs, z.e), u = q && q.find(y => y.f === 2 && y.w === 2); if (u) url = asc(u.vs, u.e) || ""; }
+        else if (z.f === 17 && z.w === 2 && hasKey(z.vs, z.e)) btn = true;
+      }
+      return btn && f5 === 1 && f7 === 2 && /^https?:\/\/[^\/]+\/(?:s\/topic\/|magic-act\/)/.test(url);
+    }
+    function walk(s, e, d) {
+      if (d > 4 || !hasKey(s, e)) return null;
+      const fs = fields(s, e);
+      if (!fs) return null;
+      const parts = []; let last = s, changed = false;
+      for (const x of fs) {
+        if (x.w !== 2 || !hasKey(x.vs, x.e)) continue;
+        let rep;
+        if (pushedTab(x)) rep = new Uint8Array(0);
+        else { const r = walk(x.vs, x.e, d + 1); if (!r) continue; rep = cat([enc(x.f * 8 + 2), enc(r.length), r]); }
+        parts.push(b.subarray(last, x.s)); parts.push(rep); last = x.e; changed = true;
+      }
+      if (!changed) return null;
+      parts.push(b.subarray(last, e));
+      return cat(parts);
+    }
+    return walk(s0, e0, 0);
+  }
+  function txChanFrame(u8) {
+    if (u8.length < 200 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
+    const total = ((u8[4] << 24) >>> 0) + (u8[5] << 16) + (u8[6] << 8) + u8[7], he = 16 + ((u8[8] << 8) | u8[9]);
+    if (total !== u8.length || he >= total) return null;
+    const body = txChanClean(u8, he, total);
+    if (!body) return null;
+    const out = new Uint8Array(he + body.length);
+    out.set(u8.subarray(0, he), 0); out.set(body, he);
+    const n = out.length; out[4] = (n >>> 24) & 255; out[5] = (n >>> 16) & 255; out[6] = (n >>> 8) & 255; out[7] = n & 255;
+    return out;
+  }
+  function isChanList(u8, s) {
+    const m = [69, 100, 105, 116, 67, 104, 97, 110, 110, 101, 108, 76, 105, 115, 116, 65, 99, 116, 105, 118, 105, 116, 121];
+    const lim = u8.length - m.length;
+    for (let i = s; (i = u8.indexOf(69, i)) >= 0 && i <= lim; i++) {
+      let ok = true;
+      for (let j = 1; j < m.length; j++) if (u8[i + j] !== m[j]) { ok = false; break; }
+      if (ok) return true;
+    }
+    return false;
+  }
+  function trpcFrame(u8) {
+    if (u8.length < 16 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
+    const total = u32(u8, 4), hl = (u8[8] << 8) | u8[9];
+    if (total !== u8.length || 16 + hl > total) return null;
+    return { hs: 16, he: 16 + hl };
+  }
+  function onTrpcResponse(raw) {
+    let u8 = raw, gz = false;
+    if (u8[0] === 0x1f && u8[1] === 0x8b) { u8 = gunzip(u8); gz = true; }
+    const fr = trpcFrame(u8);
+    if (!fr) return null;
+    if (u8.length > 4500 && isChanList(u8, fr.he)) { const rc = txChanFrame(u8); return rc ? (gz ? gzip(rc) : rc) : null; }
+    indexMarkers(u8, fr.he, u8.length);
+    const body = transform(u8, fr.he, u8.length);
+    if (!body) return null;
+    const out = concat([u8.subarray(0, fr.he), body]);
+    put32(out, 4, out.length);
+    return gz ? gzip(out) : out;
+  }
+  function onTrpcRequest(raw) {
+    let u8 = raw, gz = false;
+    if (u8[0] === 0x1f && u8[1] === 0x8b) { u8 = gunzip(u8); gz = true; }
+    const fr = trpcFrame(u8);
+    if (!fr) return null;
+    const hd = parse(u8, fr.hs, fr.he), fn = hd && hd.find(x => x.f === 7 && x.w === 2);
+    const func = fn ? ascii(u8, fn.vs, fn.e) : null;
+    if (ENABLE_CUT_TABS && func && /\/getNaviPage$/.test(func) && find(u8, utf8("page_id"), fr.he, u8.length) >= 0 && find(u8, utf8("bottom"), fr.he, u8.length) >= 0) {
+      const key = utf8("data_identifier"), kp = find(u8, key, fr.he, u8.length);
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
+    const nb = utf8(func.slice(func.lastIndexOf("/") + 1)), out = u8.slice();
+    for (let p = fr.hs; (p = find(out, nb, p, fr.he)) >= 0; p += nb.length) out[p] = out[p] === 0x58 ? 0x59 : 0x58;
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
+  function jInt(b, p) {
+    const h = jHead(b, p);
+    p = VP;
+    let v;
+    if (h[1] === 12) v = 0;
+    else if (h[1] === 0) { v = (b[p] << 24) >> 24; p += 1; }
+    else if (h[1] === 1) { v = ((b[p] << 24) >> 16) | b[p + 1]; p += 2; }
+    else if (h[1] === 2) { v = u32(b, p) | 0; p += 4; }
+    else if (h[1] === 3) { v = u32(b, p) * 4294967296 + u32(b, p + 4); p += 8; }
+    else throw new Error("jce int");
+    VP = p;
+    return v;
+  }
+  function jSkip(b, p, t, e) {
+    let q;
+    switch (t) {
+      case 0: q = p + 1; break;
+      case 1: q = p + 2; break;
+      case 2: case 4: q = p + 4; break;
+      case 3: case 5: q = p + 8; break;
+      case 6: q = p + 1 + b[p]; break;
+      case 7: q = p + 4 + u32(b, p); break;
+      case 8: case 9: {
+        const n = jInt(b, p) * (t === 8 ? 2 : 1);
+        q = VP;
+        if (n < 0) throw new Error("jce count");
+        for (let i = 0; i < n; i++) { const h = jHead(b, q); q = jSkip(b, VP, h[1], e); }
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
+      case 11: case 12: q = p; break;
+      case 13: {
+        jHead(b, p);
+        const n = jInt(b, VP);
+        q = VP + n;
+        break;
+      }
+      default: throw new Error("jce type " + t);
+    }
+    if (q > e) throw new Error("jce overflow");
+    return q;
+  }
+  function jFields(b, s, e) {
+    const out = [];
+    let p = s;
+    while (p < e) {
+      const h = jHead(b, p), vs = VP;
+      if (h[1] === 11) throw new Error("jce end");
+      const q = jSkip(b, vs, h[1], e);
+      out.push({ tag: h[0], t: h[1], s: p, vs: vs, e: q });
+      p = q;
+    }
+    if (p !== e) throw new Error("jce tail");
+    return out;
+  }
+  function jHeadEnc(tag, t) { return tag < 15 ? [(tag << 4) | t] : [0xf0 | t, tag]; }
+  function jIntEnc(tag, v) {
+    if (v === 0) return new Uint8Array(jHeadEnc(tag, 12));
+    if (v >= -128 && v <= 127) return new Uint8Array(jHeadEnc(tag, 0).concat([v & 255]));
+    if (v >= -32768 && v <= 32767) return new Uint8Array(jHeadEnc(tag, 1).concat([(v >> 8) & 255, v & 255]));
+    return new Uint8Array(jHeadEnc(tag, 2).concat([(v >>> 24) & 255, (v >>> 16) & 255, (v >>> 8) & 255, v & 255]));
+  }
+  function jSimpleList(tag, d) { return concat([new Uint8Array(jHeadEnc(tag, 13).concat([0])), jIntEnc(0, d.length), d]); }
+  function jStr(b, x) {
+    if (x.t === 6) return ascii(b, x.vs + 1, x.e);
+    if (x.t === 7) return ascii(b, x.vs + 4, x.e);
+    return null;
+  }
+  function jRebuild(b, s, e, fields, edits) {
+    const parts = [];
+    let last = s, changed = false;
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
+  function fixPlayTips(b, s, e) {
+    const fs = jFields(b, s, e), m = fs.find(x => x.tag === 1 && x.t === 8);
+    if (!m) return null;
+    const n = jInt(b, m.vs);
+    let q = VP;
+    const keep = [];
+    let dropped = 0;
+    for (let i = 0; i < n; i++) {
+      const st = q;
+      const hk = jHead(b, q), kvs = VP, ke = jSkip(b, kvs, hk[1], e);
+      const key = jStr(b, { t: hk[1], vs: kvs, e: ke });
+      const hv = jHead(b, ke), ve = jSkip(b, VP, hv[1], e);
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
+  function fixRollAds(b, s, e) {
+    const fs = jFields(b, s, e), l = fs.find(x => x.tag === 2 && x.t === 9);
+    if (!l || jInt(b, l.vs) <= 0 || find(b, utf8("livemsg"), l.vs, l.e) < 0) return null;
+    const edits = new Map();
+    edits.set(l, concat([new Uint8Array(jHeadEnc(2, 9)), jIntEnc(0, 0)]));
+    return jRebuild(b, s, e, fs, edits);
+  }
+  function fixPauseAd(b, s, e) {
+    const fs = jFields(b, s, e), w = fs.find(x => x.tag === 1 && x.t === 10);
+    if (!w || b[w.e - 1] !== 0x0b) return null;
+    const ws = jFields(b, w.vs, w.e - 1), l = ws.find(x => x.tag === 1 && x.t === 13);
+    if (!l) return null;
+    jHead(b, l.vs);
+    const n = jInt(b, VP), ds = VP;
+    if (ds + n !== l.e) return null;
+    const inner = jFields(b, ds, l.e), list = inner.find(x => x.tag === 0 && x.t === 9);
+    if (!list || jInt(b, list.vs) <= 0 || find(b, utf8("livemsg"), list.vs, list.e) < 0) return null;
+    const le = new Map();
+    le.set(l, jSimpleList(1, concat([new Uint8Array(jHeadEnc(0, 9)), jIntEnc(0, 0)])));
+    const nw = concat([b.subarray(w.s, w.vs), jRebuild(b, w.vs, w.e - 1, ws, le), new Uint8Array([0x0b])]);
+    const edits = new Map();
+    edits.set(w, nw);
+    return jRebuild(b, s, e, fs, edits);
+  }
+  function fixSplash(b, s, e) {
+    if (find(b, utf8("ad_splash"), s, e) < 0 && find(b, utf8("SpaServerData"), s, e) < 0) return null;
+    const fs = jFields(b, s, e), edits = new Map();
+    for (const x of fs) {
+      if ((x.tag === 2 || x.tag === 3 || x.tag === 4) && x.t === 9 && jInt(b, x.vs) > 0) edits.set(x, concat([new Uint8Array(jHeadEnc(x.tag, 9)), jIntEnc(0, 0)]));
+    }
+    return edits.size ? jRebuild(b, s, e, fs, edits) : null;
+  }
+  function onJce(raw) {
+    const b = raw, n = b.length;
+    if (n < 100 || b[0] !== 0x13 || u32(b, 1) !== n || b[n - 1] !== 0x03) return null;
+    const cmd = (b[8] << 16) | (b[9] << 8) | b[10];
+    const fix = cmd === JCE_TEEN_CONFIG ? fixTeenConfig : cmd === JCE_PLAY_TIPS ? fixPlayTips : JCE_ROLL_ADS.indexOf(cmd) >= 0 ? fixRollAds : cmd === JCE_PAUSE_AD ? fixPauseAd : cmd === JCE_SPLASH ? fixSplash : null;
+    if (!fix) return null;
+    const gz = find(b, new Uint8Array([0x1f, 0x8b, 0x08]), 60, Math.min(n, 140));
+    if (gz < 4) return null;
+    const inner = gunzip(b.subarray(gz, n - 1));
+    const m = inner.length;
+    if (u32(b, gz - 4) !== m || m < 18 || inner[0] !== 0x26 || u32(inner, 1) !== m || inner[m - 1] !== 0x28) return null;
+    const top = jFields(inner, 16, m - 1), body = top.find(x => x.tag === 1 && x.t === 13);
+    if (!body) return null;
+    jHead(inner, body.vs);
+    const bl = jInt(inner, VP), bs = VP;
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
+  function patchSimpleMode(js) {
+    let o;
+    try { o = JSON.parse(js); } catch (x) { return null; }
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
+    return JSON.stringify({ enable: 1, launch_config: { enable: 1, delay_create_tab_enable: 1, delay_create_tab_whitelist: "" }, feature_config: { enable: 1, tab_bar_cut_enable: 1, tab_bar_cut_whitelist: TAB_CUT_WHITELIST } });
+  }
+  function simpleModeEntry() {
+    const v = concat([lenField(1, utf8(simpleModeJson())), ev(16), ev(11276), lenField(4, utf8(SIMPLE_KEY))]);
+    return concat([lenField(1, utf8(SIMPLE_KEY)), lenField(2, v)]);
+  }
+  function patchNoQuic(js) {
+    let o;
+    try { o = JSON.parse(js); } catch (x) { return null; }
+    const q = o && o.quic;
+    if (!q || typeof q !== "object" || (q.enabled === false && q.allPbReqEnabled === false && q.allJceReqEnabled === false)) return null;
+    q.enabled = false;
+    q.allPbReqEnabled = false;
+    q.allJceReqEnabled = false;
+    return JSON.stringify(o);
+  }
+  function patchNoPreResolve(js) {
+    let o;
+    try { o = JSON.parse(js); } catch (x) { return null; }
+    if (!o || typeof o !== "object" || Array.isArray(o) || (o.enablePreResolve === false && o.enableNac === false && o.enableHdns === false)) return null;
+    o.enablePreResolve = false;
+    o.enableNac = false;
+    o.enableHdns = false;
+    return JSON.stringify(o);
+  }
+     const AB_PATCH = ENABLE_CUT_TABS
+    ? { simple_mode_config: patchSimpleMode, ios_nx_netframework_compatible: patchNoQuic, ios_nx_netframework_compatible_bbtf: patchNoQuic, network_resolve_config: patchNoPreResolve }
+    : { ios_nx_netframework_compatible: patchNoQuic, ios_nx_netframework_compatible_bbtf: patchNoQuic, network_resolve_config: patchNoPreResolve };
+  const AB_NEEDLES = [utf8(SIMPLE_KEY), utf8("ios_nx_netframework_compatible"), utf8("network_resolve_config")];
+  function onAbConfig(raw) {
+    let u8 = raw, gz = false;
+    if (u8[0] === 0x1f && u8[1] === 0x8b) { u8 = gunzip(u8); gz = true; }
+    const top = parse(u8, 0, u8.length);
+    if (!top) return null;
+    const edits = new Map();
+    let found = false;
+    for (const x of top) {
+      if (x.f !== 3 || x.w !== 2 || !AB_NEEDLES.some(kb => find(u8, kb, x.vs, x.e) >= 0)) continue;
+      const ef = parse(u8, x.vs, x.e);
+      const k = ef && ef.find(z => z.f === 1 && z.w === 2), v = ef && ef.find(z => z.f === 2 && z.w === 2);
+      const key = k && v ? ascii(u8, k.vs, k.e) : null;
+      if (!key || !Object.prototype.hasOwnProperty.call(AB_PATCH, key)) continue;
+      const vf = parse(u8, v.vs, v.e), j = vf && vf.find(z => z.f === 1 && z.w === 2);
+      if (!j) continue;
+      if (key === SIMPLE_KEY) found = true;
+      const js = text(u8, j.vs, j.e), nj = js ? AB_PATCH[key](js) : null;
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
+  function doneBinary(r) {
+    if (!r) { $done({}); return; }
+    const isQX = typeof $task !== "undefined";
+    $done(isQX ? { bodyBytes: toBuf(r) } : { body: r });
+  }
+  function main() {
+    const url = ($request && $request.url) || "", host = (url.split("/")[2] || "").split(":")[0];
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
+        if (!ENABLE_CUT_TABS) { $done({}); return; }
+        let s = "";
+        if (typeof $response.body === "string") s = $response.body;
+        else {
+          const ub = toU8($response.bodyBytes !== undefined ? $response.bodyBytes : $response.body);
+          if (ub) s = text(ub, 0, ub.length) || "";
+        }
+        const o = /"tab_gray"\s*:\s*true/.test(s) ? s.replace(/("tab_gray"\s*:\s*)true/, "$1false") : null;
+        $done(o ? { body: o } : {});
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
- 处理 Res/vendor/parsed/Hey-sayiwanna/Txvideoad.surge.v1.22.js · 新增成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -0,0 +1,1521 @@
+/*
+ * Txvideoad.surge.v1.22.js（v1.22：底栏可选保留哪几个入口，默认「首页+会员中心+个人中心」；参数在 Surge 模块 / Loon 插件里改。
+ *   Surge 参数 底栏、Loon 参数 tabs：用 + 连接要保留的入口（首页、短剧、会员中心、好物、个人中心），填「全部」保持原样；
+ *   首页和个人中心总会保留，底栏最少 3 个（不够时补会员中心）。v1.21 起删除顶部频道栏里被强推的新剧 / 活动专题标签。）
+ * Upstream logic: TG@ZenMoFiShi (TxvideoAD.snippet / Txvideoad.js, 2026-11-03)
+ * Surge adaptation: Surge / Loon ($request.body / $response.body Uint8Array) and Quantumult X (bodyBytes ArrayBuffer).
+ */
+(() => {
+  // 参数：Surge 是 "底栏=…&更多功能=隐藏" 字符串；Loon 是对象 {tabs: "…"}
+  function parseArgs(raw) {
+    const out = {};
+    if (raw && typeof raw === "object") {
+      for (const k of Object.keys(raw))
+        if (raw[k] != null) out[k] = String(raw[k]);
+    } else if (typeof raw === "string") {
+      for (const part of raw.split("&")) {
+        const eq = part.indexOf("=");
+        if (eq <= 0) continue;
+        try {
+          out[decodeURIComponent(part.slice(0, eq).trim())] =
+            decodeURIComponent(part.slice(eq + 1).trim());
+        } catch (_) {
+          out[part.slice(0, eq).trim()] = part.slice(eq + 1).trim();
+        }
+      }
+    }
+    return out;
+  }
+  const ARGS = parseArgs(typeof $argument !== "undefined" ? $argument : "");
+  // 个人中心底部「更多功能」：Surge 参数「更多功能」（隐藏 / 保留），旧参数 drop_more（1 / 0）也认；默认隐藏
+  const MORE = String(
+    ARGS["更多功能"] != null
+      ? ARGS["更多功能"]
+      : ARGS.drop_more != null
+        ? ARGS.drop_more
+        : ""
+  );
+  const ENABLE_DROP_MORE = !/^(?:0|false|保留|显示)$/.test(MORE.trim());
+
+  // 底栏：腾讯视频底栏固定顺序 首页(0) 短剧(1) 会员中心(2，接口里叫「会员专区」) 好物(3) 个人中心(4)
+  const TABS = [
+    { key: "main_entrance", names: ["首页"] },
+    { key: "smallvideo_entrance", names: ["短剧"] },
+    { key: "vip_entrance", names: ["会员中心", "会员专区", "会员"] },
+    { key: "goods_entrance", names: ["好物"] },
+    { key: "personal_entrance", names: ["个人中心", "我的"] }
+  ];
+  const KEEP = (() => {
+    let v = ARGS["底栏"] != null ? ARGS["底栏"] : ARGS.tabs;
+    if (v == null || /^\s*$/.test(v) || /[{}]/.test(v))
+      v = "首页+会员中心+个人中心"; // 没填或占位符没替换：用默认
+    if (/全部/.test(v)) return null;
+    const keep = new Set([0, 4]); // 首页、个人中心总保留
+    for (const w of v.split(/[+＋,，、\s]+/)) {
+      const i = TABS.findIndex((t) => t.names.indexOf(w) >= 0);
+      if (i >= 0) keep.add(i);
+    }
+    if (keep.size < 3) keep.add(2); // 腾讯视频底栏最少 3 个：只填了首页 + 个人中心时补上会员中心
+    return keep.size === TABS.length ? null : keep;
+  })();
+  const ENABLE_CUT_TABS = KEEP !== null;
+  const TAB_DROP_KEYS = ENABLE_CUT_TABS
+    ? TABS.filter((t, i) => !KEEP.has(i)).map((t) => t.key)
+    : [];
+  const TAB_DROP_TITLES = ENABLE_CUT_TABS
+    ? [].concat(...TABS.filter((t, i) => !KEEP.has(i)).map((t) => t.names))
+    : [];
+  const TAB_CUT_WHITELIST = ENABLE_CUT_TABS
+    ? Array.from(KEEP)
+        .sort((a, b) => a - b)
+        .join(";")
+    : "";
+  const AD_ANY = [
+    "AdResponseInfo",
+    "InnerAdPromotionEventList",
+    "InnerAdCommonPromotionEventActivityList",
+    "LoadingConfig",
+    "PreloadResourceInfo",
+    "AdFeedInfo"
+  ];
+  const DROP_MODULES = ENABLE_DROP_MORE ? ["user_center_more_function"] : [];
+  const AD_MODULE_IDS = ["outerPaster"];
+  const FEED_MODULE_TAGS = ["waterfall_feeds_module_mergeid"];
+  const MARKERS = [
+    "AdFeedInfo",
+    "AdResponseInfo",
+    "InnerAd",
+    "LoadingConfig",
+    "PreloadResourceInfo",
+    "GetTabListRsp",
+    "_ad",
+    "teenager_popup_ctrl"
+  ].concat(DROP_MODULES);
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
+  function text(b, s, e) {
+    let r = "";
+    for (let i = s; i < e; i++)
+      r += "%" + (b[i] < 16 ? "0" : "") + b[i].toString(16);
+    try {
+      return decodeURIComponent(r);
+    } catch (x) {
+      return null;
+    }
+  }
+  function ascii(b, s, e) {
+    let r = "";
+    for (let i = s; i < e; i++) {
+      if (b[i] < 32 || b[i] > 126) return null;
+      r += String.fromCharCode(b[i]);
+    }
+    return r;
+  }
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
+  function find(h, n, s, e) {
+    const f = n[0],
+      m = n.length;
+    outer: for (let i = s; i <= e - m; i++) {
+      if (h[i] !== f) continue;
+      for (let j = 1; j < m; j++) if (h[i + j] !== n[j]) continue outer;
+      return i;
+    }
+    return -1;
+  }
+  function u32(b, p) {
+    return ((b[p] << 24) >>> 0) + (b[p + 1] << 16) + (b[p + 2] << 8) + b[p + 3];
+  }
+  function put32(b, p, v) {
+    b[p] = (v >>> 24) & 255;
+    b[p + 1] = (v >>> 16) & 255;
+    b[p + 2] = (v >>> 8) & 255;
+    b[p + 3] = v & 255;
+  }
+  function toU8(x) {
+    if (!x) return null;
+    const tag = Object.prototype.toString.call(x);
+    if (tag === "[object Uint8Array]") return x;
+    if (tag === "[object ArrayBuffer]") return new Uint8Array(x);
+    if (ArrayBuffer.isView(x))
+      return new Uint8Array(x.buffer, x.byteOffset, x.byteLength);
+    return null;
+  }
+  function toBuf(u) {
+    return u.buffer.slice(u.byteOffset, u.byteOffset + u.byteLength);
+  }
+
+  const LB = [
+    3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43, 51, 59, 67,
+    83, 99, 115, 131, 163, 195, 227, 258
+  ];
+  const LE = [
+    0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5,
+    5, 5, 5, 0
+  ];
+  const DB = [
+    1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257, 385, 513,
+    769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385, 24577
+  ];
+  const DE = [
+    0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10,
+    11, 11, 12, 12, 13, 13
+  ];
+  const CLO = [
+    16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15
+  ];
+  function huff(len, n) {
+    const count = new Uint16Array(16),
+      offs = new Uint16Array(16),
+      sym = new Uint16Array(n);
+    for (let i = 0; i < n; i++) count[len[i]]++;
+    count[0] = 0;
+    for (let i = 1; i < 16; i++) offs[i] = offs[i - 1] + count[i - 1];
+    for (let i = 0; i < n; i++) if (len[i]) sym[offs[len[i]]++] = i;
+    return { count: count, sym: sym };
+  }
+  function inflate(src, start) {
+    let ip = start,
+      bb = 0,
+      bc = 0,
+      op = 0,
+      out = new Uint8Array(src.length * 4 + 4096);
+    function room(n) {
+      if (op + n <= out.length) return;
+      let l = out.length * 2;
+      while (l < op + n) l *= 2;
+      const o = new Uint8Array(l);
+      o.set(out.subarray(0, op));
+      out = o;
+    }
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
+            for (let i = 0; i < 288; i++)
+              l[i] = i < 144 ? 8 : i < 256 ? 9 : i < 280 ? 7 : 8;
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
+              let r,
+                v = 0;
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
+    return { data: out.subarray(0, op), end: ip };
+  }
+  function gunzip(b) {
+    if (b[0] !== 0x1f || b[1] !== 0x8b || b[2] !== 8)
+      throw new Error("not gzip");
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
+    const isize =
+      (b[r.end + 4] |
+        (b[r.end + 5] << 8) |
+        (b[r.end + 6] << 16) |
+        (b[r.end + 7] << 24)) >>>
+      0;
+    if (isize !== r.data.length >>> 0) throw new Error("gzip size");
+    return r.data;
+  }
+  let CRC = null;
+  function crc32(b) {
+    if (!CRC) {
+      CRC = new Uint32Array(256);
+      for (let n = 0; n < 256; n++) {
+        let c = n;
+        for (let k = 0; k < 8; k++)
+          c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
+        CRC[n] = c >>> 0;
+      }
+    }
+    let c = 0xffffffff;
+    for (let i = 0; i < b.length; i++) c = CRC[(c ^ b[i]) & 255] ^ (c >>> 8);
+    return (c ^ 0xffffffff) >>> 0;
+  }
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
+  function ev(v) {
+    const a = [];
+    while (v >= 128) {
+      a.push((v % 128) | 128);
+      v = Math.floor(v / 128);
+    }
+    a.push(v);
+    return new Uint8Array(a);
+  }
+  function lenField(f, d) {
+    return concat([ev(f * 8 + 2), ev(d.length), d]);
+  }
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
+        out.push({ f: f, w: w, s: ts, vs: p, e: VP, v: v });
+        p = VP;
+      } else if (w === 1 || w === 5) {
+        const n = w === 1 ? 8 : 4;
+        if (p + n > e) return null;
+        out.push({ f: f, w: w, s: ts, vs: p, e: p + n });
+        p += n;
+      } else if (w === 2) {
+        const l = rv(b, p, e);
+        if (l < 0) return null;
+        p = VP;
+        if (p + l > e) return null;
+        out.push({ f: f, w: w, s: ts, vs: p, e: p + l });
+        p += l;
+      } else return null;
+    }
+    return out;
+  }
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
+  function indexMarkers(b, s, e) {
+    MARK = {};
+    ALL = [];
+    for (const m of MARKERS) {
+      const nb = utf8(m),
+        arr = [];
+      for (let p = s; (p = find(b, nb, p, e)) >= 0; p += nb.length) arr.push(p);
+      MARK[m] = arr;
+      ALL = ALL.concat(arr);
+    }
+    ALL.sort((x, y) => x - y);
+  }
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
+  function blocksAt(b, kids) {
+    let level = [kids];
+    for (const f of [2, 5, 1]) {
+      const next = [];
+      for (const k of level) for (const c of kidsOf(b, k, f)) next.push(c);
+      level = next;
+      if (!level.length) break;
+    }
+    return level;
+  }
+  function adBlock(b, k) {
+    return k.some(
+      (x) =>
+        (x.f === 3 || x.f === 4) &&
+        x.w === 2 &&
+        AD_ANY.indexOf(anyName(b, x.vs, x.e)) >= 0
+    );
+  }
+  function adAtPath(b, kids) {
+    return blocksAt(b, kids).some((k) => adBlock(b, k));
+  }
+  function adOnlyAtPath(b, kids) {
+    const l = blocksAt(b, kids);
+    return l.length > 0 && l.every((k) => adBlock(b, k));
+  }
+  function wrapsAny(b, k) {
+    if (anyName(b, k.vs, k.e)) return true;
+    const w = parse(b, k.vs, k.e);
+    return (
+      !!w && w.some((z) => z.f === 2 && z.w === 2 && anyName(b, z.vs, z.e))
+    );
+  }
+  function isAdElement(b, x, kids) {
+    for (const k of kids) {
+      if (k.w !== 2 || (k.f !== 1 && k.f !== 2 && k.f !== 10)) continue;
+      if (k.f === 10 && has("AdFeedInfo", k.vs, k.e) && wrapsAny(b, k))
+        return true;
+      const t = anyName(b, k.vs, k.e);
+      if (t && AD_ANY.indexOf(t) >= 0) return true;
+    }
+    const f1 = kids.find((k) => k.f === 1 && k.w === 2),
+      f2 = kids.find((k) => k.f === 2 && k.w === 2);
+    if (f1 && f2 && f2.e - f2.vs > 3 && f2.e - f2.vs < 64) {
+      const t = ascii(b, f2.vs, f2.e),
+        id = ascii(b, f1.vs, f1.e);
+      if (t && id && DROP_MODULES.indexOf(t) >= 0 && /\.\d+\.\d+$/.test(id))
+        return true;
+      if (
+        t &&
+        id !== null &&
+        /^[a-z0-9_]+$/.test(t) &&
+        /(^ad_|_ad_|_ad$|^mod_ad|adfeed$)/.test(t) &&
+        (id === "" ||
+          /\.\d+\.\d+$/.test(id) ||
+          /^(?:ad_block_|mod_ad)/.test(id))
+      )
+        return true;
+      if (
+        id &&
+        /^(?:ad_block_\d+|mod_adfeed)$/.test(id) &&
+        has("AdFeedInfo", x.vs, x.e)
+      )
+        return true;
+    }
+    if (
+      (!f1 ||
+        f1.e === f1.vs ||
+        AD_MODULE_IDS.indexOf(ascii(b, f1.vs, f1.e)) >= 0) &&
+      has("AdFeedInfo", x.vs, x.e) &&
+      adAtPath(b, kids)
+    )
+      return true;
+    if (adOnlyAtPath(b, kids)) return true;
+    if (x.f === 1 && adBlock(b, kids)) return true;
+    return false;
+  }
+  function tabFix(b, x) {
+    if (anyName(b, x.vs, x.e) !== "GetTabListRsp") return null;
+    const rest = parse(b, ANYV, x.e);
+    const v = rest && rest.find((r) => r.f === 2 && r.w === 2);
+    if (!v) return null;
+    const vf = parse(b, v.vs, v.e);
+    if (!vf) return null;
+    const items = vf.filter((r) => r.f === 1 && r.w === 2),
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
+            k1 = rk && rk.find((z) => z.f === 1 && z.w === 2);
+          if (k1) key = ascii(b, k1.vs, k1.e) || "";
+        }
+      }
+      if (
+        TAB_DROP_KEYS.indexOf(key) >= 0 ||
+        TAB_DROP_TITLES.indexOf(title) >= 0
+      )
+        drop.add(it);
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
+    return lenField(
+      x.f,
+      concat([b.subarray(x.vs, v.s), lenField(2, nv), b.subarray(v.e, x.e)])
+    );
+  }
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
+  function transform(b, s, e) {
+    const top = parse(b, s, e);
+    if (!top) return null;
+    if (has("teenager_popup_ctrl", s, e)) {
+      const isCtrl = top.some((x) => {
+        if (x.f !== 7 || x.w !== 2) return false;
+        const k = parse(b, x.vs, x.e),
+          v = k && k.find((z) => z.f === 2 && z.w === 2);
+        return !!v && ascii(b, v.vs, v.e) === "teenager_popup_ctrl";
+      });
+      if (isCtrl) {
+        const edits = new Map();
+        for (const x of top) if (x.f === 1) edits.set(x, DROP);
+        return rebuild(b, s, e, top, edits);
+      }
+    }
+    if (find(b, PC_PAGE, s, e) >= 0) {
+      const f5 = top.find(
+        (x) => x.f === 5 && x.w === 2 && find(b, PC_PAGE, x.vs, x.e) >= 0
+      );
+      if (f5) {
+        const edits = new Map();
+        for (const x of top)
+          if (x.w === 2 && x !== f5 && find(b, AD_FEED, x.vs, x.e) >= 0)
+            edits.set(x, DROP);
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
+    const KEY = [
+      110, 97, 118, 105, 95, 97, 100, 100, 99, 104, 97, 110, 95, 98, 116, 110,
+      95
+    ];
+    function hasKey(s, e) {
+      const lim = e - KEY.length;
+      for (let i = s; (i = b.indexOf(110, i)) >= 0 && i <= lim; i++) {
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
+          out.push({ f: f, w: w, s: ts, vs: p, e: P, v: v });
+          p = P;
+        } else if (w === 2) {
+          const l = rd(p, e);
+          if (l < 0 || P + l > e) return null;
+          out.push({ f: f, w: w, s: ts, vs: P, e: P + l });
+          p = P + l;
+        } else if (w === 1 || w === 5) {
+          const n = w === 1 ? 8 : 4;
+          if (p + n > e) return null;
+          out.push({ f: f, w: w, s: ts, vs: p, e: p + n });
+          p += n;
+        } else return null;
+      }
+      return p === e ? out : null;
+    }
+    function enc(v) {
+      const a = [];
+      while (v >= 128) {
+        a.push((v % 128) | 128);
+        v = Math.floor(v / 128);
+      }
+      a.push(v);
+      return new Uint8Array(a);
+    }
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
+    function asc(s, e) {
+      let r = "";
+      for (let i = s; i < e; i++) {
+        const c = b[i];
+        if (c < 32 || c > 126) return null;
+        r += String.fromCharCode(c);
+      }
+      return r;
+    }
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
+            u = q && q.find((y) => y.f === 2 && y.w === 2);
+          if (u) url = asc(u.vs, u.e) || "";
+        } else if (z.f === 17 && z.w === 2 && hasKey(z.vs, z.e)) btn = true;
+      }
+      return (
+        btn &&
+        f5 === 1 &&
+        f7 === 2 &&
+        /^https?:\/\/[^\/]+\/(?:s\/topic\/|magic-act\/)/.test(url)
+      );
+    }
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
+  function isChanList(u8, s) {
+    const m = [
+      69, 100, 105, 116, 67, 104, 97, 110, 110, 101, 108, 76, 105, 115, 116, 65,
+      99, 116, 105, 118, 105, 116, 121
+    ];
+    const lim = u8.length - m.length;
+    for (let i = s; (i = u8.indexOf(69, i)) >= 0 && i <= lim; i++) {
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
+  function trpcFrame(u8) {
+    if (u8.length < 16 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
+    const total = u32(u8, 4),
+      hl = (u8[8] << 8) | u8[9];
+    if (total !== u8.length || 16 + hl > total) return null;
+    return { hs: 16, he: 16 + hl };
+  }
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
+      fn = hd && hd.find((x) => x.f === 7 && x.w === 2);
+    const func = fn ? ascii(u8, fn.vs, fn.e) : null;
+    if (
+      ENABLE_CUT_TABS &&
+      func &&
+      /\/getNaviPage$/.test(func) &&
+      find(u8, utf8("page_id"), fr.he, u8.length) >= 0 &&
+      find(u8, utf8("bottom"), fr.he, u8.length) >= 0
+    ) {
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
+    for (let p = fr.hs; (p = find(out, nb, p, fr.he)) >= 0; p += nb.length)
+      out[p] = out[p] === 0x58 ? 0x59 : 0x58;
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
+  function jFields(b, s, e) {
+    const out = [];
+    let p = s;
+    while (p < e) {
+      const h = jHead(b, p),
+        vs = VP;
+      if (h[1] === 11) throw new Error("jce end");
+      const q = jSkip(b, vs, h[1], e);
+      out.push({ tag: h[0], t: h[1], s: p, vs: vs, e: q });
+      p = q;
+    }
+    if (p !== e) throw new Error("jce tail");
+    return out;
+  }
+  function jHeadEnc(tag, t) {
+    return tag < 15 ? [(tag << 4) | t] : [0xf0 | t, tag];
+  }
+  function jIntEnc(tag, v) {
+    if (v === 0) return new Uint8Array(jHeadEnc(tag, 12));
+    if (v >= -128 && v <= 127)
+      return new Uint8Array(jHeadEnc(tag, 0).concat([v & 255]));
+    if (v >= -32768 && v <= 32767)
+      return new Uint8Array(jHeadEnc(tag, 1).concat([(v >> 8) & 255, v & 255]));
+    return new Uint8Array(
+      jHeadEnc(tag, 2).concat([
+        (v >>> 24) & 255,
+        (v >>> 16) & 255,
+        (v >>> 8) & 255,
+        v & 255
+      ])
+    );
+  }
+  function jSimpleList(tag, d) {
+    return concat([
+      new Uint8Array(jHeadEnc(tag, 13).concat([0])),
+      jIntEnc(0, d.length),
+      d
+    ]);
+  }
+  function jStr(b, x) {
+    if (x.t === 6) return ascii(b, x.vs + 1, x.e);
+    if (x.t === 7) return ascii(b, x.vs + 4, x.e);
+    return null;
+  }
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
+  function fixTeenConfig(b, s, e) {
+    const fs = jFields(b, s, e);
+    const code = fs.find((x) => x.tag === 9);
+    const sc = code ? jStr(b, code) : null;
+    if (!sc || !/^[0-9A-F]{32,}$/.test(sc)) return null;
+    const edits = new Map();
+    for (const x of fs) {
+      if (x.tag === 4 && x.t !== 12) edits.set(x, jIntEnc(4, 0));
+      if ((x.tag === 6 || x.tag === 10) && x.t === 10) edits.set(x, DROP);
+    }
+    return jRebuild(b, s, e, fs, edits);
+  }
+  function fixPlayTips(b, s, e) {
+    const fs = jFields(b, s, e),
+      m = fs.find((x) => x.tag === 1 && x.t === 8);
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
+      const key = jStr(b, { t: hk[1], vs: kvs, e: ke });
+      const hv = jHead(b, ke),
+        ve = jSkip(b, VP, hv[1], e);
+      if (key === "4_operator_info") dropped++;
+      else keep.push(b.subarray(st, ve));
+      q = ve;
+    }
+    if (q !== m.e || !dropped) return null;
+    const enc = concat(
+      [new Uint8Array(jHeadEnc(1, 8)), jIntEnc(0, keep.length)].concat(keep)
+    );
+    const edits = new Map();
+    edits.set(m, enc);
+    return jRebuild(b, s, e, fs, edits);
+  }
+  function fixRollAds(b, s, e) {
+    const fs = jFields(b, s, e),
+      l = fs.find((x) => x.tag === 2 && x.t === 9);
+    if (!l || jInt(b, l.vs) <= 0 || find(b, utf8("livemsg"), l.vs, l.e) < 0)
+      return null;
+    const edits = new Map();
+    edits.set(l, concat([new Uint8Array(jHeadEnc(2, 9)), jIntEnc(0, 0)]));
+    return jRebuild(b, s, e, fs, edits);
+  }
+  function fixPauseAd(b, s, e) {
+    const fs = jFields(b, s, e),
+      w = fs.find((x) => x.tag === 1 && x.t === 10);
+    if (!w || b[w.e - 1] !== 0x0b) return null;
+    const ws = jFields(b, w.vs, w.e - 1),
+      l = ws.find((x) => x.tag === 1 && x.t === 13);
+    if (!l) return null;
+    jHead(b, l.vs);
+    const n = jInt(b, VP),
+      ds = VP;
+    if (ds + n !== l.e) return null;
+    const inner = jFields(b, ds, l.e),
+      list = inner.find((x) => x.tag === 0 && x.t === 9);
+    if (
+      !list ||
+      jInt(b, list.vs) <= 0 ||
+      find(b, utf8("livemsg"), list.vs, list.e) < 0
+    )
+      return null;
+    const le = new Map();
+    le.set(
+      l,
+      jSimpleList(1, concat([new Uint8Array(jHeadEnc(0, 9)), jIntEnc(0, 0)]))
+    );
+    const nw = concat([
+      b.subarray(w.s, w.vs),
+      jRebuild(b, w.vs, w.e - 1, ws, le),
+      new Uint8Array([0x0b])
+    ]);
+    const edits = new Map();
+    edits.set(w, nw);
+    return jRebuild(b, s, e, fs, edits);
+  }
+  function fixSplash(b, s, e) {
+    if (
+      find(b, utf8("ad_splash"), s, e) < 0 &&
+      find(b, utf8("SpaServerData"), s, e) < 0
+    )
+      return null;
+    const fs = jFields(b, s, e),
+      edits = new Map();
+    for (const x of fs) {
+      if (
+        (x.tag === 2 || x.tag === 3 || x.tag === 4) &&
+        x.t === 9 &&
+        jInt(b, x.vs) > 0
+      )
+        edits.set(
+          x,
+          concat([new Uint8Array(jHeadEnc(x.tag, 9)), jIntEnc(0, 0)])
+        );
+    }
+    return edits.size ? jRebuild(b, s, e, fs, edits) : null;
+  }
+  function onJce(raw) {
+    const b = raw,
+      n = b.length;
+    if (n < 100 || b[0] !== 0x13 || u32(b, 1) !== n || b[n - 1] !== 0x03)
+      return null;
+    const cmd = (b[8] << 16) | (b[9] << 8) | b[10];
+    const fix =
+      cmd === JCE_TEEN_CONFIG
+        ? fixTeenConfig
+        : cmd === JCE_PLAY_TIPS
+          ? fixPlayTips
+          : JCE_ROLL_ADS.indexOf(cmd) >= 0
+            ? fixRollAds
+            : cmd === JCE_PAUSE_AD
+              ? fixPauseAd
+              : cmd === JCE_SPLASH
+                ? fixSplash
+                : null;
+    if (!fix) return null;
+    const gz = find(
+      b,
+      new Uint8Array([0x1f, 0x8b, 0x08]),
+      60,
+      Math.min(n, 140)
+    );
+    if (gz < 4) return null;
+    const inner = gunzip(b.subarray(gz, n - 1));
+    const m = inner.length;
+    if (
+      u32(b, gz - 4) !== m ||
+      m < 18 ||
+      inner[0] !== 0x26 ||
+      u32(inner, 1) !== m ||
+      inner[m - 1] !== 0x28
+    )
+      return null;
+    const top = jFields(inner, 16, m - 1),
+      body = top.find((x) => x.tag === 1 && x.t === 13);
+    if (!body) return null;
+    jHead(inner, body.vs);
+    const bl = jInt(inner, VP),
+      bs = VP;
+    if (bs + bl !== body.e) return null;
+    const nb = fix(inner, bs, bs + bl);
+    if (!nb) return null;
+    const ni = concat([
+      inner.subarray(0, body.s),
+      jSimpleList(1, nb),
+      inner.subarray(body.e, m)
+    ]);
+    put32(ni, 1, ni.length);
+    const head = b.slice(0, gz);
+    put32(head, gz - 4, ni.length);
+    const out = concat([head, gzip(ni), new Uint8Array([0x03])]);
+    put32(out, 1, out.length);
+    return out;
+  }
+
+  const SIMPLE_KEY = "simple_mode_config";
+  function patchSimpleMode(js) {
+    let o;
+    try {
+      o = JSON.parse(js);
+    } catch (x) {
+      return null;
+    }
+    if (!o || typeof o !== "object" || Array.isArray(o)) return null;
+    const fc =
+      o.feature_config && typeof o.feature_config === "object"
+        ? o.feature_config
+        : {};
+    if (
+      o.enable === 1 &&
+      fc.enable === 1 &&
+      fc.tab_bar_cut_enable === 1 &&
+      fc.tab_bar_cut_whitelist === TAB_CUT_WHITELIST
+    )
+      return null;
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
+  function simpleModeEntry() {
+    const v = concat([
+      lenField(1, utf8(simpleModeJson())),
+      ev(16),
+      ev(11276),
+      lenField(4, utf8(SIMPLE_KEY))
+    ]);
+    return concat([lenField(1, utf8(SIMPLE_KEY)), lenField(2, v)]);
+  }
+  function patchNoQuic(js) {
+    let o;
+    try {
+      o = JSON.parse(js);
+    } catch (x) {
+      return null;
+    }
+    const q = o && o.quic;
+    if (
+      !q ||
+      typeof q !== "object" ||
+      (q.enabled === false &&
+        q.allPbReqEnabled === false &&
+        q.allJceReqEnabled === false)
+    )
+      return null;
+    q.enabled = false;
+    q.allPbReqEnabled = false;
+    q.allJceReqEnabled = false;
+    return JSON.stringify(o);
+  }
+  function patchNoPreResolve(js) {
+    let o;
+    try {
+      o = JSON.parse(js);
+    } catch (x) {
+      return null;
+    }
+    if (
+      !o ||
+      typeof o !== "object" ||
+      Array.isArray(o) ||
+      (o.enablePreResolve === false &&
+        o.enableNac === false &&
+        o.enableHdns === false)
+    )
+      return null;
+    o.enablePreResolve = false;
+    o.enableNac = false;
+    o.enableHdns = false;
+    return JSON.stringify(o);
+  }
+  const AB_PATCH = ENABLE_CUT_TABS
+    ? {
+        simple_mode_config: patchSimpleMode,
+        ios_nx_netframework_compatible: patchNoQuic,
+        ios_nx_netframework_compatible_bbtf: patchNoQuic,
+        network_resolve_config: patchNoPreResolve
+      }
+    : {
+        ios_nx_netframework_compatible: patchNoQuic,
+        ios_nx_netframework_compatible_bbtf: patchNoQuic,
+        network_resolve_config: patchNoPreResolve
+      };
+  const AB_NEEDLES = [
+    utf8(SIMPLE_KEY),
+    utf8("ios_nx_netframework_compatible"),
+    utf8("network_resolve_config")
+  ];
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
+      if (
+        x.f !== 3 ||
+        x.w !== 2 ||
+        !AB_NEEDLES.some((kb) => find(u8, kb, x.vs, x.e) >= 0)
+      )
+        continue;
+      const ef = parse(u8, x.vs, x.e);
+      const k = ef && ef.find((z) => z.f === 1 && z.w === 2),
+        v = ef && ef.find((z) => z.f === 2 && z.w === 2);
+      const key = k && v ? ascii(u8, k.vs, k.e) : null;
+      if (!key || !Object.prototype.hasOwnProperty.call(AB_PATCH, key))
+        continue;
+      const vf = parse(u8, v.vs, v.e),
+        j = vf && vf.find((z) => z.f === 1 && z.w === 2);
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
+    if (
+      ENABLE_CUT_TABS &&
+      !out &&
+      !found &&
+      top.some((x) => x.f === 1 && x.w === 0 && x.v === 100) &&
+      top.some((x) => x.f === 3 && x.w === 2)
+    )
+      out = concat([u8, lenField(3, simpleModeEntry())]);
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
+  function doneBinary(r) {
+    if (!r) {
+      $done({});
+      return;
+    }
+    const isQX = typeof $task !== "undefined";
+    $done(isQX ? { bodyBytes: toBuf(r) } : { body: r });
+  }
+  function main() {
+    const url = ($request && $request.url) || "",
+      host = (url.split("/")[2] || "").split(":")[0];
+    const isResp = typeof $response !== "undefined" && $response !== null;
+    try {
+      if (!isResp) {
+        const rawBody = $request
+          ? $request.bodyBytes !== undefined
+            ? $request.bodyBytes
+            : $request.body
+          : null;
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
+          const ub = toU8(
+            $response.bodyBytes !== undefined
+              ? $response.bodyBytes
+              : $response.body
+          );
+          if (ub) s = text(ub, 0, ub.length) || "";
+        }
+        const o = /"tab_gray"\s*:\s*true/.test(s)
+          ? s.replace(/("tab_gray"\s*:\s*)true/, "$1false")
+          : null;
+        $done(o ? { body: o } : {});
+        return;
+      }
+      const rawResp =
+        $response.bodyBytes !== undefined
+          ? $response.bodyBytes
+          : $response.body;
+      const b = toU8(rawResp);
+      let r = null;
+      if (b && b.length) {
+        if (host === "i.video.qq.com") r = onTrpcResponse(b);
+        else if (host === "iacc.qq.com") r = onJce(b);
+        else if (
+          host === "config.ab.qq.com" &&
+          url.split("?")[0].endsWith("/tab/GetTabRemoteConfig")
+        ) {
+          const ua = getHeaderCaseInsensitive(
+            $request && $request.headers,
+            "user-agent"
+          );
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

## 失败

- Res/vendor/source/test/testA.js · 格式化失败，处理目录保留原始下载内容
- Res/vendor/source/test/testB.js · 格式化失败，处理目录保留原始下载内容

## 统计

目录 15 · 资源 206 · 插件 33 · 脚本 156 · 其他 17
新增 2 · 更新 2 · 删除 2 · 无变化 200
下载失败 0 · 写入失败 0 · 格式化失败 2

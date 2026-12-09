## 更新

- Scripts/sources/Hey-sayiwanna/PDDPure.sgmodule · 更新成功 · +5 / -7

<details>
<summary>展开差异（+5 / -7）</summary>

```diff
@@ -1,9 +1,9 @@
 #!name=拼多多去广告与界面极致精简
+#!desc=拼多多去广告与界面精简。v14：加了个去广告开关（个人中心 → 服务区最后一个「去广告设置」）。
-#!desc=v13：百亿补贴页新增三个开关（顶部活动大图、活动卡片横条、商品营销角标，默认都不显示），惊喜券悬浮挂件和页面弹窗直接去掉；所有开关都在 App 内「去广告设置」（个人中心 → 服务区最后一个），模块参数只留脚本引擎。v12：修好个人中心「去广告设置」点开显示「页面加载不成功」的问题。v11：新增 App 内「去广告设置」（个人中心 → 服务区最后一个），可开关首页顶部「百亿补贴」横栏（默认不显示），并说明广告复发时如何到仓库 Issues 上报。v10：补拦联通 Wi-Fi 下抓到的腾讯云长连接服务器 81.69.208.23（Surge 个人中心、消息页底部广告又出现）。v9：补拦 titan.pinduoduo.com 的腾讯云长连接服务器，以及电信、联通网络下的拼多多长连接网关，修复非移动网络用户首页广告去不掉、用一会儿又回来的问题（只拦不带域名的私有连接，正常 HTTPS 不受影响）。v8：补拦两段漏网的 Titan 私有长连接网段（114.110.98.0/23、49.235.102.0/24），修复用一会儿后首页又全是广告、过一阵又好了的问题。v7：修复 Egern 及日常非抓包状态下未解密 TLS 连接（meta.pinduoduo.com 动态组件网关、pinduoduo.com / yangkeduo.com 跳转入口与商品图）被 Titan 裸 TCP 规则误拦导致 Wi-Fi 下商品页显示不出、入口阻断的问题，放行 Volantis 页面组件 CDN（cdl-1 / cdl-p2）；同时继续 100% 封死老用户本地缓存的裸 IP Titan 私有通道（无域名 SNI 的裸 TCP）与新增 121.5.84.85 调度节点，补齐拼多多 8.34.0 首页横滑金刚区（slide_icon_set）、商品页 banner_popup 弹窗与 H5 代理接口净化（脚本 PDDPure.v4.js）。v6：去掉个人中心底部「优惠券即将过期」红包横幅；新增参数「隐藏商品页问一问」（默认保留）；商品页没有要删的内容时直接放行。
 #!author=Hey-sayiwanna
 #!category=Surge去广告
 #!date=2026-12-09
+#!version=14
-#!version=13
 #!arguments=脚本引擎:jsc
 #!arguments-desc=开关都在拼多多 App 里：个人中心 → 服务区最后一个「去广告设置」。\n脚本引擎：jsc=极速低内存（默认推荐），webview=兼容备用
 
@@ -108,12 +108,10 @@
 ^https?:\/\/(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/(?:search_hotquery|api\/(?:zaire_biz\/chat\/resource\/get_list_data|caterham\/v\d+\/query\/(?:new_chat_group|personal|my_order_group|order_express_group|order_detail_group|likes)(?:_elder)?|aristotle\/(?:unrated_order_for_unreceived_tab|query_order_list_tabs_element)|engels\/(?:reviews\/require\/append|wait\/receive\/review)|brand-olay\/goods_detail\/bybt_guide|oak\/integration\/render\/banner_popup|goods_detail_lego_pages\/get_config\/banner_popup|buffon\/nasus\/recommend|alexa\/goods\/back_up|phantom\/gbdbpdv\/extra|manufacturer\/cross\/shortcut\/list|tyrion\/arec_list|dunkirk\/liveactivity\/push\/create\/url\/report))(?:\?|$) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
 
 [Script]
+# 接管拼多多标准版与长辈版首页（/homepage/hub、/elder、/refresh）、底栏/顶栏、个人中心、商品流与订单页净化；百亿补贴页悬浮挂件与弹窗（widget/getall）
-# 接管拼多多标准版与长辈版首页（/homepage/hub、/elder、/refresh）、底栏/顶栏、个人中心、商品流与订单页净化；v13 加百亿补贴页挂件（widget/getall）与翻页商品（hermes）
 # App 内「去广告设置」页面（个人中心 → 去广告设置），本地生成，不经过拼多多服务器
+PDDPure-Settings = type=http-request,pattern=^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com)\/pddpure\/,requires-body=0,timeout=10,engine=webview,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v8.js
+PDDPure-Core = type=http-response,pattern=^https?:\/\/(?:(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/(?:api\/(?:alexa\/(?:homepage\/hub(?:\/[a-z0-9_]+)?|cells\/hub\/v\d+)|philo\/personal\/hub(?:\/[a-z0-9_]+)?|oak\/integration\/render|aristotle\/order_list_v\d+|express\/post\/waybill\/red_packet\/goods_list|brand-hermes-special-api\/widget\/getall)|order\/[^?]*|search))(?:\?|$),requires-body=1,max-size=2097152,timeout=8,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v8.js,script-update-interval=86400
-PDDPure-Settings = type=http-request,pattern=^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com)\/pddpure\/,requires-body=0,timeout=10,engine=webview,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v7.js
-PDDPure-Core = type=http-response,pattern=^https?:\/\/(?:(?:api\.(?:pinduoduo|yangkeduo)\.com|(?:mobile\.yangkeduo\.com|m\.pinduoduo\.net)\/proxy\/api)\/(?:api\/(?:alexa\/(?:homepage\/hub(?:\/[a-z0-9_]+)?|cells\/hub\/v\d+)|philo\/personal\/hub(?:\/[a-z0-9_]+)?|oak\/integration\/render|aristotle\/order_list_v\d+|express\/post\/waybill\/red_packet\/goods_list|brand-hermes-special-api\/widget\/getall|hermes\/(?!index\/report)[a-z_\/]+)|order\/[^?]*|search))(?:\?|$),requires-body=1,max-size=2097152,timeout=8,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v7.js,script-update-interval=86400
-# v13：百亿补贴页（服务端直出网页）按「去广告设置」去掉顶部活动大图、活动卡片横条、商品营销角标
-PDDPure-Subsidy = type=http-response,pattern=^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com)\/brand_activity_subsidy\.html,requires-body=1,max-size=4194304,timeout=8,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/PDDPure.v7.js,script-update-interval=86400
 
 [MITM]
 hostname = %APPEND% api.pinduoduo.com, api.yangkeduo.com, mobile.yangkeduo.com, m.pinduoduo.net
```
</details>
- Scripts/sources/Hey-sayiwanna/PDDPure.v8.js · 新增成功 · +686 / -0

<details>
<summary>展开差异（+686 / -0）</summary>

```diff
@@ -0,0 +1,686 @@
+// PDDPure.v8.js — 拼多多去广告与底栏/首页(含长辈版)/个人中心极致精简脚本 (Hey-sayiwanna)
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
+  const DEFAULTS = { show_subsidy: false, top_opts: 2, show_ai: true };
+  const normCfg = (o) => {
+    o = o && typeof o === "object" ? o : {};
+    const t = Number(o.top_opts);
+    return {
+      show_subsidy: o.show_subsidy === true,
+      top_opts: t === 0 || t === 1 || t === 2 ? t : DEFAULTS.top_opts,
+      show_ai: o.show_ai !== false,
+    };
+  };
+  const cfg = normCfg(getCfg());
+
+  // 0. 请求阶段：Quantumult X 没有 Map Local，这几个需要特定内容的本地应答由脚本直接给出（内容与 Surge 版 Map Local 一致）
+  if (typeof $response === "undefined") {
+    if (
+      /^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com|mobile\.pinduoduo\.com)\/pddpure\//.test(
+        url,
+      )
+    )
+      return settingsPage();
+    const LOCAL = [
+      [
+        /\/api\/growth\/nagato\/app\/index\/gather(?:\?|$)/,
+        '{"newer_index_banner":{"valid_data":false},"push_banner":{"valid_data":false}}',
+      ],
+      [
+        /\/api\/light\/live_tab\/query\/live_red_dot(?:\?|$)/,
+        '{"success":true,"error_code":1000000,"result":{"red_dot_result_list":[]}}',
+      ],
+      [
+        /\/api\/(?:aquarius|flow)\/hungary\/(?:window\/)?global\//,
+        '{"result":{"list":[]},"list":[]}',
+      ],
+      [
+        /\/api\/(?:oak\/integration\/render\/banner_popup|goods_detail_lego_pages\/get_config\/banner_popup)(?:\?|$)/,
+        "{}",
+      ],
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
+    hide_icon_set: 1,
+    hide_banners: 1,
+    keep_subsidy: cfg.show_subsidy ? 1 : 0,
+    clean_personal: 1,
+    clean_feed_ad: 1,
+    hide_ai: cfg.show_ai ? 0 : 1,
+  };
+
+  // 2. 词法级 64 位长整数无损 JSON 解析与序列化（先跳过双引号字符串字面量，防止误改内嵌字符串中的长数字导致 JSON.parse 失败）
+  const JSON_TOKEN_BIGINT_RE = /"(?:\\.|[^"\\])*"|(-?\d{16,})(?!\s*[.eE\d])/g;
+  const BIGINT_UNQUOTE_RE = /"__PDD_BI_(-?\d{16,})__"/g;
+  function parseSafe(str) {
+    const safeStr = str.replace(JSON_TOKEN_BIGINT_RE, (match, num) =>
+      num ? `"__PDD_BI_${num}__"` : match,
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
+        body: rawBody.replace(/"list"\s*:\s*\[[\s\S]*\]/, '"list":[]'),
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
+              !(it.data && it.data.goods_id)),
+        );
+        if (!hasNonGoodsBanner) return $done({});
+        quickObj.data.goods_list = gl.filter(
+          (it) =>
+            it &&
+            (it.type === undefined ||
+              it.type === 0 ||
+              Boolean(it.data && it.data.goods_id)),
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
+          "home_screen_skin",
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
+                  cleanLinkPage(o.url) === "index.html"),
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
+            "timeline",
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
+              "billion_subsidy_entrance_lite",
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
+              "maicai_entrance",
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
+          "personal_banner",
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
+                    ic && !junkNames.test(String(ic.title || ic.name || "")),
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
+            "foot_banner",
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
+          (ic) => ic && ic.app_name === "pddpure_settings",
+        )
+      ) {
+        pt.icon_set.third_personal_icons.push({
+          title: "去广告设置",
+          image: SET_ICON,
+          link: SET_URL,
+          log_sn: 99981,
+          app_name: "pddpure_settings",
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
+    const issues = REPO_URL + "/issues";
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
+        "show_subsidy",
+        "顶部「百亿补贴」横栏",
+        "打开：首页顶部显示百亿补贴横栏；关闭（默认）：不显示，首屏直接出商品",
+      ) +
+      '<div class="blk"><span>顶部分类栏</span><small>「推荐 · 食品 · 水果 · 女装」那一排</small><div class="seg" id="topSeg"><button type="button" data-v="2">去掉图标（默认）</button><button type="button" data-v="1">只留推荐</button><button type="button" data-v="0">原样</button></div></div>' +
+      "</div>" +
+      '<div class="sec">商品页</div><div class="card">' +
+      sw(
+        "show_ai",
+        "右下角「问一问」按钮",
+        "打开（默认）：显示 AI 助手按钮；关闭：不显示",
+      ) +
+      "</div>" +
+      '<div class="sec">广告又出现了？</div><div class="card"><div class="tip">拼多多的广告有一部分走自己的加密长连接，本模块目前是<b>按 IP 拦截</b>的。如果又出现广告，请配合 AI 查一下没被拦住的加密连接（IP 或域名），写明用的是 Wi-Fi 还是流量、哪家运营商，上报到仓库的 Issues 栏：<br><a href="' +
+      issues +
+      '">' +
+      issues +
+      '</a><br>仓库地址：<a href="' +
+      REPO_URL +
+      '">' +
+      REPO_URL +
+      '</a><br><button type="button" id="copy">复制 Issues 地址</button></div></div>' +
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
+      'document.getElementById("copy").onclick=function(){var u="' +
+      issues +
+      '";function ok(){toast("已复制")}function fb(){var ta=document.createElement("textarea");ta.value=u;document.body.appendChild(ta);ta.select();try{document.execCommand("copy");ok()}catch(e){toast("复制失败，长按上面的地址复制")}document.body.removeChild(ta)}' +
+      "if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(u).then(ok,fb)}else fb()};" +
+      "</script></body></html>";
+    return reply(200, "text/html; charset=utf-8", html);
+  }
+})();
```
</details>
- Scripts/sources/Hey-sayiwanna/TaobaoFlashPure.sgmodule · 更新成功 · +11 / -10

<details>
<summary>展开差异（+11 / -10）</summary>

```diff
@@ -1,11 +1,11 @@
 #!name=淘宝闪购去广告与界面精简
+#!desc=v20：淘宝闪购（饿了么 12.11+）去广告：开屏、弹窗、首页金刚区角标与营销卡、信息流广告店和横幅、搜索热词、「我的」页会员横幅与推荐流、消息页推广、订单页地图上的免单 / 开卡浮标、「本单限时福利」红包和底部商品推荐。首页顶部按钮、红包助手、悦享会员卡、我的关注 · 常点的店、搜索页推荐榜单，在「我的 → 更多功能 / 全部功能 → 去广告设置」里选。底栏中间是「AI 点外卖」的：开着本模块把淘宝闪购卸载重装一次，就会变回自带的「爆红包」。Egern 必须开启 MITM 并信任证书，否则淘宝闪购会连不上。
-#!desc=v9：淘宝闪购（饿了么 12.11+）去广告：开屏、弹窗、首页金刚区角标与营销卡、信息流广告店和横幅、搜索热词、「我的」页会员横幅与推荐流、消息页推广。首页顶部按钮在「我的 → 全部功能 → 去广告设置」里选。
 #!author=Hey-sayiwanna
+#!homepage=https://github.com/Hey-sayiwanna/Surge-Modules
+#!icon=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TaobaoFlash/icon.png
-#!homepage=https://github.com/Hey-sayiwanna/Surge-Modules/tree/main/%E6%B7%98%E5%AE%9D%E9%97%AA%E8%B4%AD
-#!icon=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/%E6%B7%98%E5%AE%9D%E9%97%AA%E8%B4%AD/icon.png
 #!category=Surge去广告
+#!date=2026-12-08
+#!version=20
-#!date=2026-12-07
-#!version=9
 
 [Rule]
 # 私有长连接与 QUIC：逼核心网关走 HTTPS（只拦这几个网关，不一刀切 ele.me）
@@ -23,6 +23,7 @@
 AND,((DOMAIN,alsc-config.ele.me,extended-matching),(DEST-PORT,443),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
 AND,((DOMAIN,guide-acs.m.taobao.com,extended-matching),(DEST-PORT,443),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
 AND,((DOMAIN,acs.m.taobao.com,extended-matching),(DEST-PORT,443),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
+AND,((DOMAIN,openacs.m.taobao.com,extended-matching),(DEST-PORT,443),(NOT,((PROTOCOL,HTTPS)))),REJECT-NO-DROP
 # 阿里 HTTPDNS（AMDC）、广告图 CDN、监控埋点
 DOMAIN,o2oad.elemecdn.com,REJECT-NO-DROP,pre-matching
 DOMAIN,amdc.m.ele.me,REJECT-NO-DROP,extended-matching,pre-matching
@@ -33,7 +34,6 @@
 DOMAIN,ems.youku.com,REJECT-NO-DROP,pre-matching
 DOMAIN,hudong.alicdn.com,REJECT-NO-DROP,pre-matching
 DOMAIN,tunion-api.m.taobao.com,REJECT-NO-DROP,pre-matching
-DOMAIN-SUFFIX,app-monitor.ele.me,REJECT-NO-DROP,pre-matching
 DOMAIN-SUFFIX,client-api.ele.me,REJECT-NO-DROP,pre-matching
 DOMAIN-SUFFIX,grand.ele.me,REJECT-NO-DROP,pre-matching
 DOMAIN-SUFFIX,mobile-pubt.ele.me,REJECT-NO-DROP,pre-matching
@@ -74,7 +74,8 @@
 
 [Map Local]
 ^https?:\/\/fuss10\.elemecdn\.com\/.+?\.mp4(?:\?|$) data-type=tiny-gif status-code=200
+^https?:\/\/poplayer\.template\.alibaba\.com\/.+\.json(?:\?|$) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:[\w-]+\.)?app-monitor\.ele\.me\/ data-type=text data="{}" status-code=200 header="Content-Type:application/json"
-^https?:\/\/poplayer\.template\.alibaba\.com\/\w+\.json(?:\?|$) data-type=text data="{}" status-code=200 header="Content-Type:application/json"
 ^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.eleme\.bootup\.screen\.data\.get\/ data-type=text data="{\"data\":{\"code\":0,\"data\":{\"fields\":{\"cacheStrategy\":1,\"items\":[],\"ext\":{},\"content\":{\"compareThresholdValue\":0}},\"items\":[]},\"message\":\"SUCCESS\"},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
 ^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.eleme\.trigger\.respond(?:\.v\d+)?\/ data-type=text data="{\"data\":{\"code\":\"500\",\"errorName\":\"TRIGGER_DECISION_EMPTY\",\"isSuccess\":false,\"msg\":\"触点供给决策空\"},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
 ^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.eleme\.trigger\.opportunity\.query\/ data-type=text data="{\"data\":{\"code\":\"200\",\"data\":{\"events\":{},\"features\":[],\"opportunities\":[]},\"errorName\":\"SUCCESS\",\"isSuccess\":true,\"msg\":\"请求成功\"},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
@@ -85,8 +86,8 @@
 ^https?:\/\/(?:acs|guide-acs)\.m\.taobao\.com\/gw\/mtop\.(?:o2o\.ad\.gateway\.get|alibaba\.advertisementservice\.getadv|etao\.noah\.query\/.*tao_splash|fliggy\.crm\.screen\.(?:allresource|predict)|alimama\.etao\.config\.query\/.+?etao_advertise|film\.mtopadvertiseapi\.queryadvertise|taobao\.(?:wireless\.home\.splash|cloudvideo\.video\.query)) data-type=text data="{\"data\":{},\"ret\":[\"SUCCESS::调用成功\"]}" status-code=200 header="Content-Type:application/json"
 
 [Script]
+TaobaoFlashPure-Settings = type=http-request,pattern=^https?:\/\/shopping\.ele\.me\/tbpure\/,requires-body=1,max-size=65536,timeout=8,engine=webview,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TaobaoFlash/TaobaoFlashPure.v20.js,script-update-interval=86400
+TaobaoFlashPure-Core = type=http-response,pattern=^https?:\/\/(?:alsc-config\.ele\.me\/api\/config\/app\/route|ele-jarvis\.oss-cn-shanghai\.aliyuncs\.com\/jarvis-config\/client\/eleme\/expired-exp-config\.json|(?:[\w-]+\.)?ele\.me\/gw\/mtop\.(?:alsc\.(?:eleme\.miniapp\.(?:collection\.)?homepagev\d+(?:\.static|\.meishi)?|eleme\.order\.detail\.(?:build|adjust|secondpage\.adjust|tb\.window)|personal\.(?:queryminecenter(?:feeds)?|collectminecenterfeeds)|homepage\.kingkong\.querykingkongs|waimai\.(?:victoria|jarvis)\.abtest\.app\.query|upp\.tbet\.send|notify\.(?:querymisthomecenterbyuserid|msgcenter(?:first|second)pageinfo))|hasee\.pizzaservice\.getresourcesdata|ele\.rights\.(?:page|component)\.recall|relationrecommend\.elemetinyapprecommend\.recommend))(?:\/|\?|$),requires-body=1,max-size=2097152,timeout=8,engine=jsc,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TaobaoFlash/TaobaoFlashPure.v20.js,script-update-interval=86400
-TaobaoFlashPure-Settings = type=http-request,pattern=^https?:\/\/shopping\.ele\.me\/tbpure\/,requires-body=1,max-size=65536,timeout=8,engine=webview,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/%E6%B7%98%E5%AE%9D%E9%97%AA%E8%B4%AD/TaobaoFlashPure.v9.js,script-update-interval=86400
-TaobaoFlashPure-Core = type=http-response,pattern=^https?:\/\/(?:alsc-config\.ele\.me\/api\/config\/app\/route|ele-jarvis\.oss-cn-shanghai\.aliyuncs\.com\/jarvis-config\/client\/eleme\/expired-exp-config\.json|(?:[\w-]+\.)?ele\.me\/gw\/mtop\.(?:alsc\.(?:eleme\.miniapp\.(?:collection\.)?homepagev\d+(?:\.static|\.meishi)?|personal\.(?:queryminecenter(?:feeds)?|collectminecenterfeeds)|homepage\.kingkong\.querykingkongs|waimai\.(?:victoria|jarvis)\.abtest\.app\.query|upp\.tbet\.send|notify\.(?:querymisthomecenterbyuserid|msgcenter(?:first|second)pageinfo))|hasee\.pizzaservice\.getresourcesdata|ele\.rights\.(?:page|component)\.recall))(?:\/|\?|$),requires-body=1,max-size=2097152,timeout=8,engine=jsc,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/%E6%B7%98%E5%AE%9D%E9%97%AA%E8%B4%AD/TaobaoFlashPure.v9.js,script-update-interval=86400
 
 [MITM]
+hostname = %APPEND% waimai-guide.ele.me, mtop.ele.me, shopping.ele.me, alsc-buy2.ele.me, trade.ele.me, rsc-api.ele.me, alsc-config.ele.me, ele-jarvis.oss-cn-shanghai.aliyuncs.com, cube.elemecdn.com, fuss10.elemecdn.com, nr-op.elemecdn.com, elemecdn.com, acs.m.taobao.com, guide-acs.m.taobao.com, poplayer.template.alibaba.com, app-monitor.ele.me, *.app-monitor.ele.me
-hostname = %APPEND% waimai-guide.ele.me, mtop.ele.me, shopping.ele.me, alsc-buy2.ele.me, trade.ele.me, rsc-api.ele.me, alsc-config.ele.me, ele-jarvis.oss-cn-shanghai.aliyuncs.com, cube.elemecdn.com, fuss10.elemecdn.com, nr-op.elemecdn.com, elemecdn.com, acs.m.taobao.com, guide-acs.m.taobao.com, poplayer.template.alibaba.com
```
</details>
- Scripts/sources/Hey-sayiwanna/TaobaoFlashPure.v20.js · 新增成功 · +1548 / -0

<details>
<summary>展开差异（+1548 / -0）</summary>

```diff
@@ -0,0 +1,1548 @@
+// TaobaoFlashPure.v20.js — 淘宝闪购（饿了么 12.11+）去广告与界面精简 v20 (Hey-sayiwanna)
+// 同一份脚本通用 Surge / Loon / Quantumult X；Surge 的 Map Local 在 Loon / QX 由请求阶段本地应答代替。
+// v20：订单详情页去三样：地图右下角「免单 / 开卡领取」浮标（ALSC_ELEMAP_GAMEWINDOW 广告位，在 header 的 triggerService 和
+//      afterPurchaseService 里）、「本单限时福利」跨频道红包（order.detail.tb.window）、页面底部商品推荐流（order_detail_feeds）。
+//      订单状态、地图、骑手、商品、客服 / 刷新 / 分享按钮、店铺集点返红包都不动。
+// v19：底栏 AI 点外卖查清了：服务器底栏接口把中间自带的「爆红包」换成 AI 点外卖，App 把它存在本地；
+//      模块一直本地回空这个接口，所以开着模块卸载重装一次，中间就变回爆红包。v16–v18 的实验开关、
+//      eleme_tabbar 改写、Surge 参数 tab_api 全部撤掉；设置页和模块说明里写明「卸载重装一次」。
+//      开过旧开关的手机：启动配置原样放行一次底栏开关，App 自己换回服务器原值。
+// v18：抓到底栏接口真实返回了：AI 点外卖是 fields.tab2rdConfig（第二栏换成 AICHAT）加 fields.AICHAT[].ifChange="true"。
+//      「去掉底栏 AI 点外卖」打开且模块参数 tab_api=off 时，删掉 tab2rdConfig、把 ifChange 改成 "false"；
+//      默认（tab_api=bottomtab）底栏接口照旧本地回空，和 v17 一样。
+// v17：AI 点外卖底栏实验第二步（只在 Surge 上、只对改了模块参数的人生效）：模块参数 tab_api 默认 bottomtab，
+//      底栏接口照旧本地回空，和 v16 完全一样；改成 off 后底栏接口放行到服务器，这里把返回里的 AI 那一栏删掉
+//      （「去掉底栏 AI 点外卖」开着时），并附上 _tbpure_diag（底栏原文和删了什么），方便抓包看格式。
+// v16：去广告设置新增「去掉底栏 AI 点外卖（实验）」：打开后把启动配置里的底栏开关 eleme_tabbar 换成
+//      eleme_tabbar_update=0（本地给出，md5 对得上），让 App 不再用服务器下发的底栏；默认关，行为和 v15 一样
+//      开过再关，会原样放行服务器的底栏开关，App 自己换回来。
+// v15：去广告设置新增两个开关：搜索页「搜索发现」和推荐榜单（专属好店 / 为你精选，默认显示）；
+//      「我的」页「我的关注 · 常点的店」卡片（AI 点外卖版排在更多功能上面，默认去掉）。
+// v14：会员页（悦享频道、超级吃货卡等）不管开关都原样放行，关着开关从「我的」页的「超级吃货卡」点进去也不再白屏；
+//      「悦享会员」开关只管「我的」页顶部会员卡和「购卡即享优惠」字样。「天天红包」领券中心一直只留领券和券列表。
+// v13：「悦享会员」开关（去广告设置 →「我的」页）。
+//      首页下拉露出的深蓝底是「二楼」互动中心：去掉 AB 实验里的二楼地址，下拉只剩普通刷新。
+//      精简：设置只读一次；网关本地应答的正则共用前缀；历史版本说明移到 git 提交记录
+function tbpure() {
+  const IS_LOON = typeof $loon !== "undefined";
+  const IS_QX =
+    !IS_LOON &&
+    (typeof $task !== "undefined" ||
+      (typeof $prefs !== "undefined" &&
+        typeof $persistentStore === "undefined"));
+  const url =
+    (typeof $request !== "undefined" && $request && $request.url) || "";
+  const rStore = (k) => {
+    try {
+      return IS_QX ? $prefs.valueForKey(k) : $persistentStore.read(k);
+    } catch (_) {
+      return null;
+    }
+  };
+  const wStore = (v, k) => {
+    try {
+      if (IS_QX)
+        return v ? $prefs.setValueForKey(v, k) : $prefs.removeValueForKey(k);
+      return $persistentStore.write(v, k);
+    } catch (_) {
+      return false;
+    }
+  };
+  const echo = (status, type, body) => {
+    const headers = { "Content-Type": type, "Cache-Control": "no-store" };
+    return IS_QX
+      ? $done({
+          status:
+            "HTTP/1.1 " + status + (status === 200 ? " OK" : " Bad Request"),
+          headers,
+          body,
+        })
+      : $done({ response: { status, headers, body } });
+  };
+  const SET_KEY = "TaobaoFlashPure_settings",
+    POOL_KEY = "TaobaoFlashPure_kk_pool",
+    FILT_KEY = "TaobaoFlashPure_filter_cache_mini";
+
+  // ── 请求阶段：去广告设置页；Loon / QX 的本地应答（Surge 用 Map Local，不会走到这里）──
+  if (typeof $response === "undefined") {
+    if (url.includes("/tbpure/")) return settingsPage();
+    const OK = '"ret":["SUCCESS::调用成功"]';
+    const EMPTY_PAGE =
+      '{"data":{"data":{},"structure":{"root":[]}},' + OK + ',"v":"1.0"}';
+    const GW = (p) =>
+      new RegExp("^https?:\\/\\/(?:[\\w-]+\\.)?ele\\.me\\/gw\\/mtop\\." + p);
+    const LOCAL = [
+      [
+        GW("alsc\\.eleme\\.bootup\\.screen\\.data\\.get\\/"),
+        '{"data":{"code":0,"data":{"fields":{"cacheStrategy":1,"items":[],"ext":{},"content":{"compareThresholdValue":0}},"items":[]},"message":"SUCCESS"},' +
+          OK +
+          ',"v":"1.0"}',
+      ],
+      [
+        GW("alsc\\.eleme\\.trigger\\.respond(?:\\.v\\d+)?\\/"),
+        '{"data":{"code":"500","errorName":"TRIGGER_DECISION_EMPTY","isSuccess":false,"msg":"触点供给决策空"},' +
+          OK +
+          ',"v":"1.0"}',
+      ],
+      [
+        GW("alsc\\.eleme\\.trigger\\.opportunity\\.query\\/"),
+        '{"data":{"code":"200","data":{"events":{},"features":[],"opportunities":[]},"errorName":"SUCCESS","isSuccess":true,"msg":"请求成功"},' +
+          OK +
+          ',"v":"1.0"}',
+      ],
+      [
+        GW(
+          "alsc\\.card\\.carddatarecallfacade\\/.+?%22bizSource%22%3A%22app_popup%22",
+        ),
+        '{"data":{"data":{},"resulFlag":true,"resultMsg":"SUCCESS"},' +
+          OK +
+          ',"v":"1.0"}',
+      ],
+      [GW("alsc\\.eleme\\.(?:secondfloor|cart\\.feeds)\\/"), EMPTY_PAGE],
+      [
+        GW("alsc\\.eleme\\.bottomtab\\/"),
+        '{"data":{"fields":{},"userTracks":{}},' + OK + ',"v":"1.0"}',
+      ],
+      [
+        GW(
+          "(?:o2o\\.ad(?:\\.(?:exposure|click)\\.get)?|life\\.ad\\.click\\.get|alsc\\.kbtcdp\\.ele\\.(?:feedback|batchfeedback)|alsc\\.notify\\.marketbanneruserfeedback|alsc\\.playgame\\.widget\\.token\\.query|alsc\\.eleme\\.miniapp\\.popup|eleme\\.bulletin|taobao\\.upp\\.service\\.gateway)\\/",
+        ),
+        '{"data":{},' + OK + "}",
+      ],
+      [
+        /^https?:\/\/(?:acs|guide-acs)\.m\.taobao\.com\/gw\/mtop\.(?:o2o\.ad\.gateway\.get|alibaba\.advertisementservice\.getadv|etao\.noah\.query\/.*tao_splash|fliggy\.crm\.screen\.(?:allresource|predict)|alimama\.etao\.config\.query\/.+?etao_advertise|film\.mtopadvertiseapi\.queryadvertise|taobao\.(?:wireless\.home\.splash|cloudvideo\.video\.query))/,
+        '{"data":{},' + OK + "}",
+      ],
+    ];
+    for (const [re, body] of LOCAL)
+      if (re.test(url))
+        return echo(
+          200,
+          body[0] === "{" ? "application/json" : "text/plain",
+          body,
+        );
+    return $done({});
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
+    if (o && typeof o === "object")
+      for (const k of keys)
+        if (k in o && o[k] != null) {
+          delete o[k];
+          hit = true;
+        }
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
+  const hasAny = (s, arr) => arr.some((x) => s.includes(x));
+  // 在 JSON 原文 [from, to) 范围里找 "key": 后面的对象 / 数组，返回 {k: 键的起点, start, end}（跳过字符串里的括号）
+  const span = (s, from, to, key) => {
+    const kq = '"' + key + '"';
+    let i = s.indexOf(kq, from);
+    while (i >= 0 && i < to) {
+      let j = i + kq.length;
+      while (s[j] === " ") j++;
+      if (s[j] === ":") {
+        j++;
+        while (s[j] === " ") j++;
+        if (s[j] === "{" || s[j] === "[") {
+          let depth = 0,
+            inStr = false;
+          for (let q = j; q < to; q++) {
+            const c = s[q];
+            if (inStr) {
+              if (c === "\\") q++;
+              else if (c === '"') inStr = false;
+              continue;
+            }
+            if (c === '"') inStr = true;
+            else if (c === "{" || c === "[") depth++;
+            else if (c === "}" || c === "]") {
+              if (--depth === 0) return { k: i, start: j, end: q + 1 };
+            }
+          }
+          return null;
+        }
+      }
+      i = s.indexOf(kq, i + kq.length);
+    }
+    return null;
+  };
+  // 数组原文 [start, end) 里每个元素的起止位置
+  const elems = (s, start, end) => {
+    const out = [];
+    let depth = 0,
+      inStr = false,
+      b = -1;
+    for (let q = start + 1; q < end - 1; q++) {
+      const c = s[q];
+      if (inStr) {
+        if (c === "\\") q++;
+        else if (c === '"') inStr = false;
+        continue;
+      }
+      if (c === " " || c === "\n" || c === "\r" || c === "\t") continue;
+      if (b < 0) b = q;
+      if (c === '"') inStr = true;
+      else if (c === "{" || c === "[") depth++;
+      else if (c === "}" || c === "]") depth--;
+      else if (c === "," && depth === 0) {
+        out.push([b, q]);
+        b = -1;
+      }
+    }
+    if (b >= 0) {
+      let e = end - 1;
+      while (e > b && /\s/.test(s[e - 1])) e--;
+      out.push([b, e]);
+    }
+    return out;
+  };
+  // 删掉一个 "key": 值 成员，连带它前面或后面的逗号
+  const dropMember = (s, sp) => {
+    let a = sp.k,
+      b = sp.end;
+    let r = b;
+    while (s[r] === " ") r++;
+    if (s[r] === ",") return s.slice(0, a) + s.slice(r + 1);
+    let l = a - 1;
+    while (l >= 0 && s[l] === " ") l--;
+    if (s[l] === ",") return s.slice(0, l) + s.slice(b);
+    return s.slice(0, a) + s.slice(b);
+  };
+  const send = (obj, dropHeaders) => {
+    const body = JSON.stringify(obj);
+    if (!dropHeaders) return $done({ body });
+    const headers = Object.assign({}, $response.headers || {});
+    for (const hk of Object.keys(headers))
+      if (dropHeaders.test(hk)) delete headers[hk];
+    return $done({ headers, body });
+  };
+  const KK_DROP = new Set([
+    "0元领水果",
+    "免费领水果",
+    "天天抽奖",
+    "天天赚现金",
+    "天天夺宝",
+    "赚吃货豆",
+    "借钱",
+    "信用卡",
+    "数字藏品",
+    "先享后付",
+    "下单返",
+  ]);
+  const isDropKk = (n, bc) =>
+    KK_DROP.has(n) ||
+    bc.startsWith("JR#") ||
+    ["XXHF#1", "YH#1", "YH#4", "YH#7", "YH#9"].includes(bc);
+  const DROP_FUNC = new Set([
+    "下单返",
+    "天天赚现金",
+    "天天夺宝",
+    "天天抽奖",
+    "免费领水果",
+    "0元领水果",
+    "邀友跑单",
+    "合作开店",
+    "先享后付",
+    "小饿评审",
+    "碳账户",
+    "我的公益",
+    "借钱",
+    "信用卡",
+  ]);
+
+  // ── 配置下发：全局弹窗引擎、天降红包刷新 ──
+  if (url.includes("expired-exp-config.json")) {
+    if (
+      !hasAny(raw, [
+        "globalTriggerEngine",
+        "eleme_global_trigger_jgs_popup_template",
+        "home_recommendList_refreshEnable_tianjiang",
+      ])
+    )
+      return $done({});
+    const next = raw
+      .replace(
+        /"globalTriggerEngine"\s*:\s*"(?:\\.|[^"\\])*"/g,
+        '"globalTriggerEngine":"{}"',
+      )
+      .replace(
+        /"eleme_global_trigger_jgs_popup_template\\":\\"1\\"/g,
+        '"eleme_global_trigger_jgs_popup_template\\":\\"0\\"',
+      )
+      .replace(
+        /"home_recommendList_refreshEnable_tianjiang"\s*:\s*"(?:\\.|[^"\\])*"/g,
+        '"home_recommendList_refreshEnable_tianjiang":"{\\"enable\\":\\"0\\"}"',
+      );
+    if (next === raw) return $done({});
+    const headers = Object.assign({}, $response.headers || {});
+    for (const hk of Object.keys(headers))
+      if (
+        /^(?:content-length|etag|content-md5|x-oss-hash-crc64ecma|last-modified)$/i.test(
+          hk,
+        )
+      )
+        delete headers[hk];
+    return $done({ headers, body: next });
+  }
+
+  if (url.includes("alsc-config.ele.me/api/config/app/route")) {
+    const NS = [
+      "popupWindow_globalConfig",
+      "et_home_return",
+      "ios_extlink_page",
+      "extlink_page",
+      "bootup_screen_config",
+      "eleme_splash_config",
+      "eleme_tabbar",
+      "ele_tab_container",
+      "eleme_iOS_H3",
+      "lmagex_prepush_config_home",
+      "lmagex_prepush_config",
+    ];
+    if (!hasAny(raw, NS)) return $done({});
+    const obj = JSON.parse(raw),
+      DROP_NS = new Set(NS);
+    if (!obj || !obj.data || !Array.isArray(obj.data.allNamespaces))
+      return $done({});
+    let ch = false;
+    // 开过 v16–v18 实验开关的手机：底栏开关原样放行，让 App 换回服务器原值（eleme_tabbar_update=1）
+    if (rStore("TaobaoFlashPure_tab_touched") === "1")
+      DROP_NS.delete("eleme_tabbar");
+    if (
+      filt(
+        obj.data,
+        "allNamespaces",
+        (it) => !DROP_NS.has(String((it && it.namespace) || "")),
+      )
+    )
+      ch = true;
+    return ch ? send(obj, /^(?:content-length|etag)$/i) : $done({});
+  }
+
+  // ── 订单详情页：地图上的免单 / 开卡浮标、「本单限时福利」红包、底部商品推荐流 ──
+  // 只在原文上精确删这几段，其余内容一个字节不动（整包重新序列化会把 1.0 写成 1，订单页数字多，不冒这个险）
+  if (url.includes("mtop.alsc.eleme.order.detail.")) {
+    const AD_MARK = "ALSC_ELEMAP_GAMEWINDOW";
+    let out = raw;
+    if (url.includes("order.detail.tb.window")) {
+      const sp = span(out, 0, out.length, "orderDetailTbWindow");
+      if (sp && out[sp.start] === "[" && sp.end - sp.start > 2)
+        out = out.slice(0, sp.start) + "[]" + out.slice(sp.end);
+    } else {
+      if (!hasAny(raw, [AD_MARK, '"order_detail_feeds"'])) return $done({});
+      // 页头里的地图浮标：triggerService 只删带浮标广告位的那几项；afterPurchaseService（购后浮标）带广告位才整段删
+      let svc = span(out, 0, out.length, "order_detail_services");
+      if (svc && out.slice(svc.start, svc.end).includes(AD_MARK)) {
+        const tr = span(out, svc.start, svc.end, "triggerService");
+        if (tr && out[tr.start] === "[") {
+          const els = elems(out, tr.start, tr.end);
+          const keep = els.filter(
+            (e) => !out.slice(e[0], e[1]).includes(AD_MARK),
+          );
+          if (keep.length !== els.length)
+            out =
+              out.slice(0, tr.start) +
+              "[" +
+              keep.map((e) => out.slice(e[0], e[1])).join(",") +
+              "]" +
+              out.slice(tr.end);
+        }
+        svc = span(out, 0, out.length, "order_detail_services");
+        const ap = svc && span(out, svc.start, svc.end, "afterPurchaseService");
+        if (ap && out.slice(ap.start, ap.end).includes(AD_MARK))
+          out = dropMember(out, ap);
+      }
+      // 页面底部商品推荐流：清空列表并告诉 App 没有下一页
+      const fd = span(out, 0, out.length, "order_detail_feeds");
+      if (fd) {
+        const it = span(out, fd.start, fd.end, "items");
+        if (it && out[it.start] === "[" && it.end - it.start > 2) {
+          out = out.slice(0, it.start) + "[]" + out.slice(it.end);
+          const fd2 = span(out, 0, out.length, "order_detail_feeds");
+          const eb = fd2 && span(out, fd2.start, fd2.end, "extendBlock");
+          if (eb) {
+            const seg = out.slice(eb.start, eb.end),
+              seg2 = seg.replace(/"hasMore":\s*true/, '"hasMore":false');
+            if (seg2 !== seg)
+              out = out.slice(0, eb.start) + seg2 + out.slice(eb.end);
+          }
+        }
+      }
+    }
+    if (out === raw) return $done({});
+    try {
+      JSON.parse(out);
+    } catch (_) {
+      return $done({});
+    }
+    return $done({ body: out });
+  }
+
+  // ── 消息：底栏红点、消息中心推广、红包助手 ──
+  if (url.includes("notify.querymisthomecenterbyuserid")) {
+    const next = raw.replace(
+      /"activityMsgUnReadCount"\s*:\s*"[1-9]\d*"/g,
+      '"activityMsgUnReadCount":"0"',
+    );
+    return next !== raw ? $done({ body: next }) : $done({});
+  }
+
+  if (
+    url.includes("notify.msgcenterfirstpageinfo") ||
+    url.includes("notify.msgcentersecondpageinfo")
+  ) {
+    const keepHb = getCfg().keep_hb;
+    if (
+      !hasAny(
+        raw,
+        [
+          '"marketBanner"',
+          '"热门活动"',
+          '"accountId":349',
+          '"subjectId":"130321"',
+          '"exposureMsgAccountInfoList":[{',
+        ].concat(keepHb ? [] : ["红包助手"]),
+      )
+    )
+      return $done({});
+    const obj = JSON.parse(raw),
+      d = obj && obj.data;
+    if (!d || typeof d !== "object") return $done({});
+    let ch = del(d, ["marketBanner"]);
+    if (
+      Array.isArray(d.exposureMsgAccountInfoList) &&
+      d.exposureMsgAccountInfoList.length
+    ) {
+      d.exposureMsgAccountInfoList = [];
+      ch = true;
+    }
+    if (
+      filt(
+        d,
+        "notifyMsgs",
+        (m) =>
+          m &&
+          m.accountName !== "热门活动" &&
+          String(m.accountId || "") !== "349" &&
+          String(m.subjectId || "") !== "130321",
+      )
+    )
+      ch = true;
+    const isHb = (m) =>
+      !!m &&
+      typeof m === "object" &&
+      [
+        m.accountName,
+        m.name,
+        m.nickName,
+        m.title && m.accountId != null ? m.title : null,
+      ].some((v) => v === "红包助手");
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
+    // 红包助手：设置里关掉「保留」才去掉（平台消息清空后 App 只会显示「暂无消息」空白）
+    if (!keepHb && raw.includes("红包助手")) dropHb(d, 0);
+    return ch ? send(obj) : $done({});
+  }
+
+  // ── 商超子底栏「领福利」、天天红包推销、首页弹窗投放 ──
+  if (url.includes("pizzaservice.getresourcesdata")) {
+    if (!raw.includes("retail_bottom_tab")) return $done({});
+    const obj = JSON.parse(raw),
+      inner = obj && obj.data && obj.data.data;
+    return inner &&
+      filt(inner, "retail_bottom_tab", (t) => {
+        if (!t || typeof t !== "object") return false;
+        const n = String(t.tabName || "").trim(),
+          td = t.tabData || {},
+          pt = String(td.pageTitle || "").trim();
+        return !(
+          n === "领福利" ||
+          pt === "领福利" ||
+          td.data === "retail_welfare" ||
+          n.includes("红包") ||
+          n.includes("福利")
+        );
+      })
+      ? send(obj)
+      : $done({});
+  }
+
+  if (url.includes("upp.tbet.send")) {
+    if (
+      !(
+        url.includes("_POP") ||
+        raw.includes("popupWindow") ||
+        raw.includes("ALSC_ELEPOPUP")
+      )
+    )
+      return $done({});
+    const obj = JSON.parse(raw);
+    if (
+      !(
+        obj &&
+        obj.data &&
+        obj.data.resultObj &&
+        Object.keys(obj.data.resultObj).length
+      )
+    )
+      return $done({});
+    obj.data.resultObj = {};
+    obj.data.canRetry = false;
+    return send(obj);
+  }
+
+  if (
+    url.includes("rights.page.recall") ||
+    url.includes("rights.component.recall")
+  ) {
+    const obj = JSON.parse(raw),
+      inner = obj && obj.data && obj.data.data;
+    if (!inner || typeof inner !== "object") return $done({});
+    const KEEP = new Set([
+      "emod-eat-coupon-center-get-coupon",
+      "emod-coupon-center-coupon-list",
+    ]);
+    const isPage = url.includes("rights.page.recall");
+    const tgt = isPage ? inner.componentListRecallResult : inner;
+    if (!tgt || !Array.isArray(tgt.componentData)) return $done({});
+    // 只净化「天天红包」领券中心；悦享频道（svip-vic）、超级吃货卡（svip-mall）等会员页原样放行，清空会白屏或显示「活动太火爆啦」
+    const rh = ($request && $request.headers) || {};
+    let pageUrl = "";
+    for (const hk of Object.keys(rh))
+      if (/^(?:x-page-url|referer)$/i.test(hk))
+        pageUrl += " " + String(rh[hk] || "");
+    try {
+      pageUrl = decodeURIComponent(pageUrl);
+    } catch (_) {}
+    const pageName = String((inner.pageConfig && inner.pageConfig.name) || "");
+    if (
+      !(
+        pageUrl.includes("eat-coupon-center") ||
+        pageName === "天天红包" ||
+        tgt.componentData.some(
+          (c) => c && KEEP.has(String(c.componentName || "")),
+        )
+      )
+    )
+      return $done({});
+    let ch = false;
+    const kept = [],
+      ids = [];
+    for (const c of tgt.componentData) {
+      if (!(c && KEEP.has(String(c.componentName || "")))) {
+        ch = true;
+        continue;
+      }
+      const arr =
+        c.componentName === "emod-eat-coupon-center-get-coupon" &&
+        c.resourceRecallDataMap &&
+        c.resourceRecallDataMap.item &&
+        c.resourceRecallDataMap.item.data;
+      if (Array.isArray(arr))
+        for (const e of arr) {
+          const rc =
+            e &&
+            e.ET_RIGHTS_CENTER_PAGE &&
+            e.ET_RIGHTS_CENTER_PAGE.RC_RED_PACKET_DAILY_RIGHTS_CENTER;
+          if (del(rc, ["skuSellResult"])) ch = true;
+        }
+      kept.push(c);
+      if (c.spComponentId) ids.push(String(c.spComponentId));
+    }
+    if (kept.length !== tgt.componentData.length) {
+      tgt.componentData = kept;
+      if (isPage) {
+        if (Array.isArray(inner.recalledComponentIdList))
+          inner.recalledComponentIdList = ids;
+        inner.hasMoreComponents = false;
+      }
+    }
+    return ch ? send(obj) : $done({});
+  }
+
+  // ── 搜索页（点搜索框后的中间页）：「搜索发现」热词和推荐榜单（专属好店 / 为你精选…），设置里关掉才去 ──
+  if (url.includes("elemetinyapprecommend.recommend")) {
+    if (
+      getCfg().show_search ||
+      !hasAny(raw, ['"SEARCH_HOT_WORDS"', '"HOT_BOARDS"'])
+    )
+      return $done({});
+    const obj = JSON.parse(raw),
+      res = obj && obj.data && obj.data.result;
+    if (!Array.isArray(res)) return $done({});
+    let ch = false;
+    for (const r of res)
+      if (
+        r &&
+        filt(
+          r,
+          "blocks",
+          (b) =>
+            !(b && (b.code === "SEARCH_HOT_WORDS" || b.code === "HOT_BOARDS")),
+        )
+      )
+        ch = true;
+    return ch ? send(obj) : $done({});
+  }
+
+  if (url.includes("kingkong.querykingkongs")) {
+    const obj = JSON.parse(raw),
+      inner = obj && obj.data && obj.data.data;
+    return inner &&
+      filt(
+        inner,
+        "kingkongs",
+        (it) =>
+          !isDropKk(
+            String((it && (it.name || it.title)) || "").trim(),
+            String((it && it.bizCode) || ""),
+          ),
+      )
+      ? send(obj)
+      : $done({});
+  }
+
+  if (url.includes("abtest.app.query")) {
+    if (
+      !hasAny(raw, [
+        "GlobalCartsFeeds",
+        "popShow",
+        "ASTRA_POP_TIMES",
+        "浮层",
+        "isSecondFloor",
+      ])
+    )
+      return $done({});
+    const obj = JSON.parse(raw),
+      scenes =
+        obj && obj.data && Array.isArray(obj.data.abScenes)
+          ? obj.data.abScenes
+          : null;
+    if (!scenes) return $done({});
+    let ch = false;
+    for (const sc of scenes) {
+      if (!sc || !Array.isArray(sc.abExperiments)) continue;
+      if (
+        sc.sceneCode === "ELEME_HOME_PAGE" &&
+        filt(sc, "abExperiments", (e) => {
+          const bv = String((e && e.bucketValue) || ""),
+            bn = String((e && e.bucketName) || "");
+          return !(
+            bv.includes("popShow") ||
+            bv.includes("ASTRA_POP_TIMES") ||
+            bn.includes("浮层")
+          );
+        })
+      )
+        ch = true;
+      // 首页「二楼」（互动中心）：下拉时露出的深蓝底就是它，去掉地址后下拉只剩普通刷新
+      if (
+        filt(
+          sc,
+          "abExperiments",
+          (e) =>
+            !String((e && e.bucketValue) || "").includes("isSecondFloor=true"),
+        )
+      )
+        ch = true;
+      for (const exp of sc.abExperiments) {
+        if (
+          exp &&
+          exp.experimentCode === "GlobalCartsFeeds" &&
+          exp.bucketValue !== '{"enable":"0"}'
+        ) {
+          exp.bucketValue = '{"enable":"0"}';
+          ch = true;
+        }
+      }
+    }
+    return ch ? send(obj) : $done({});
+  }
+
+  // ── 首页（miniapp.homepagev1 / .meishi / miniapp.collection.homepagev1）──
+  if (url.includes("homepagev")) {
+    const isFeed =
+      url.includes("collection.homepagev") || url.includes("homepagev1.meishi");
+    if (
+      isFeed &&
+      !hasAny(raw, [
+        '"isAd":true',
+        '"isAd":"true"',
+        '"reason":"广告"',
+        '"bizCode":"banner"',
+        '"cardType":"banner"',
+        "_ad_",
+        "ad_carousel",
+        "brand_1tN",
+      ])
+    )
+      return $done({});
+    const cfg = getCfg(),
+      isStatic = url.includes(".static");
+    const obj = JSON.parse(raw),
+      pd = obj && obj.data;
+    if (!pd || typeof pd !== "object") return $done({});
+    const dm = pd.data && typeof pd.data === "object" ? pd.data : null;
+    let ch = false;
+    const DROP = new Set([
+      "suspension_template",
+      "homepage_floating_template",
+      "anonymous_float_template",
+      "flexible_jgs_float",
+      "flexible_jgs_float_popup",
+      "home_float_redpacket_v1",
+      "tab_guide_v1",
+      "bottomTabGuideV2",
+      "homepage_shake_action",
+      "home_secondFloor_guide_template",
+      "top_magnetic_template",
+      "frontend_magnetic_template",
+      "magnetic_1t2_template_cdp",
+      "sync_magnetic_template",
+      "miniapp_xsd_super_subsidy_new",
+      "home_sceneCard_container_v3",
+      "home_sceneCardV3_timelinerefresh",
+      "homepage_redpackage_use_banner_v1",
+      "home_navigation_atmosphere",
+    ]);
+    if (
+      pd.structure &&
+      filt(pd.structure, "root", (n) => !DROP.has(String((n && n.code) || "")))
+    )
+      ch = true;
+    if (dm && del(dm, DROP)) ch = true;
+
+    if (dm && !isFeed) {
+      // 打开页面自带的下拉刷新头（二楼由 AB 实验那边关掉）
+      const ptr = pd.pageInfo && pd.pageInfo.pullToRefresh;
+      if (ptr && ptr.show !== true) {
+        ptr.show = true;
+        ch = true;
+      }
+
+      const FK = "frontend_page_filter_recommend";
+      if (!isStatic && cfg.kk_mode === "none" && dm[FK] && dm[FK].fields)
+        wStore(JSON.stringify(dm[FK]), FILT_KEY);
+      else if (isStatic && !(dm[FK] && dm[FK].fields)) {
+        try {
+          const fc = JSON.parse(rStore(FILT_KEY) || "null");
+          if (fc && fc.fields) {
+            dm[FK] = fc;
+            ch = true;
+          }
+        } catch (_) {}
+      }
+
+      const hwComp = dm.frontend_top_search_bar || dm.home_hotplace_words;
+      const hw = hwComp && hwComp.fields;
+      if (hw) {
+        for (const k of [
+          "homeBgTextList",
+          "homeHotTextList",
+          "bgWordsCands",
+          "homeCornerHotTextList",
+        ])
+          if (Array.isArray(hw[k]) && hw[k].length) {
+            hw[k] = [];
+            ch = true;
+          }
+        if (
+          hw.extras &&
+          hw.extras.abConfigs &&
+          hw.extras.abConfigs.refreshSwitchPageHome
+        ) {
+          hw.extras.abConfigs.refreshSwitchPageHome = false;
+          ch = true;
+        }
+      }
+
+      const KK = "miniapp_xsd_kingkong_new";
+      const mk = dm[KK] && dm[KK].fields;
+      if (mk) {
+        const stripB = (it) => {
+          let h = del(it, [
+            "alsc_ad_infos",
+            "cdpFeedBackCode",
+            "cdpFeedBackId",
+            "label",
+            "labelObjectId",
+            "labelImgUrl",
+            "labelImgUrlV2",
+            "labelStyleInfo",
+            "iconTag",
+            "bubble",
+            "superscript",
+            "cornerMark",
+            "badge",
+            "kingKongTag",
+          ]);
+          if (
+            it.isNeedCDPFeedBack === true ||
+            it.isNeedCDPFeedBack === "true"
+          ) {
+            it.isNeedCDPFeedBack = false;
+            h = true;
+          }
+          return h;
+        };
+        // 第一屏 5 个大图标 + 5 个小图标，第二屏其余小图标；数量变了要同步排版
+        const fixLayout = () => {
+          const s = (mk.staticKingKong || []).length,
+            d = (mk.dynamicKingKong || []).length;
+          const first = {
+            countPerRow: 5.0,
+            dynamicKingKongRange: [0, Math.min(d, 5)],
+            staticKingKongRange: [0, Math.min(s, 5)],
+          };
+          mk.splitScreenLayout =
+            d > 5
+              ? [
+                  first,
+                  {
+                    countPerRow: 5.0,
+                    dynamicKingKongRange: [5, Math.min(d, 15)],
+                  },
+                ]
+              : [first];
+        };
+        const rawS = Array.isArray(mk.staticKingKong) ? mk.staticKingKong : [];
+        const rawD = Array.isArray(mk.dynamicKingKong)
+          ? mk.dynamicKingKong
+          : [];
+        const titleOf = (it) =>
+          String(it.title || it.entryName || it.name || "").trim();
+        // 记下见过的按钮，给设置页「自选显示」当候选
+        let pool = [];
+        try {
+          pool = JSON.parse(rStore(POOL_KEY) || "[]");
+        } catch (_) {
+          pool = [];
+        }
+        const pMap = new Map();
+        for (const b of getBuiltinKk()) pMap.set(b.title, b);
+        if (Array.isArray(pool))
+          for (const p of pool)
+            if (p && p.title) pMap.set(String(p.title).trim(), p);
+        let dirty = false;
+        for (const it of rawS.concat(rawD)) {
+          if (!it || typeof it !== "object") continue;
+          const t = titleOf(it);
+          if (
+            !t ||
+            isDropKk(t, String(it.bizCode || "")) ||
+            !it.herfUrl ||
+            !it.actionUrl
+          )
+            continue;
+          const pv = pMap.get(t);
+          if (
+            !pv ||
+            pv.actionUrl !== it.actionUrl ||
+            pv.herfUrl !== it.herfUrl
+          ) {
+            pMap.set(t, {
+              title: t,
+              actionUrl: it.actionUrl,
+              herfUrl: it.herfUrl,
+              bizCode: it.bizCode,
+              id: it.id,
+            });
+            dirty = true;
+          }
+        }
+        if (dirty)
+          wStore(
+            JSON.stringify(Array.from(pMap.values()).slice(0, 32)),
+            POOL_KEY,
+          );
+
+        const hideKk = () => {
+          if (pd.structure)
+            filt(
+              pd.structure,
+              "root",
+              (n) => String((n && n.code) || "") !== KK,
+            );
+          delete dm[KK];
+          ch = true;
+        };
+        if (cfg.kk_mode === "none") hideKk();
+        else if (cfg.kk_mode === "custom") {
+          const ALIAS = {
+            买药: "看病买药",
+            买菜: "水果买菜",
+            鲜花: "鲜花礼品",
+            水果鲜花: "鲜花礼品",
+            天天爆红包: "天天红包",
+            红包: "天天红包",
+            更多: "全部",
+          };
+          const lMap = new Map();
+          for (const it of rawS.concat(rawD)) {
+            if (!it || typeof it !== "object") continue;
+            const t = titleOf(it);
+            if (t && !lMap.has(t)) {
+              const cp = Object.assign({}, it, { title: t });
+              stripB(cp);
+              lMap.set(t, cp);
+            }
+          }
+          const picked = [],
+            used = new Set();
+          for (const rn of cfg.kk_list) {
+            const tgt = ALIAS[rn] || rn,
+              cand =
+                lMap.get(rn) || lMap.get(tgt) || pMap.get(rn) || pMap.get(tgt);
+            if (cand && !used.has(cand.title)) {
+              used.add(cand.title);
+              picked.push(Object.assign({}, cand));
+            }
+          }
+          if (!picked.length) hideKk();
+          else {
+            mk.staticKingKong = picked
+              .slice(0, 5)
+              .map((x) => Object.assign(x, { type: "statickingkong" }));
+            mk.dynamicKingKong = picked
+              .slice(5, 20)
+              .map((x) => Object.assign(x, { type: "dynamickingkong" }));
+            mk.fallback = false;
+            fixLayout();
+            ch = true;
+          }
+        } else {
+          for (const it of rawS)
+            if (it && typeof it === "object" && stripB(it)) ch = true;
+          const nd = rawD.filter(
+            (it) =>
+              it &&
+              typeof it === "object" &&
+              !isDropKk(titleOf(it), String(it.bizCode || "")),
+          );
+          for (const it of nd) if (stripB(it)) ch = true;
+          if (nd.length !== rawD.length) {
+            mk.dynamicKingKong = nd;
+            fixLayout();
+            ch = true;
+          }
+        }
+      }
+    }
+
+    // 信息流：横幅、竞价广告店
+    const AD_RE =
+      /(?:^banner$|_ad_(?:1tn|cell|magex)|ad_carousel|puzzle_ad|brand_1tN|coupons_plus_ad|creative_erect_ad|creative_extra_ad|newretail_ad|hot_pot_lover_ad)/i;
+    const isTrue = (v) => v === true || v === "true";
+    const isAd = (it) => {
+      if (!it || typeof it !== "object") return false;
+      const bc = String(it.bizCode || ""),
+        f = it.fields,
+        ct = String((f && f.cardType) || "");
+      if (
+        bc === "banner" ||
+        ct === "banner" ||
+        AD_RE.test(bc) ||
+        AD_RE.test(ct)
+      )
+        return true;
+      const r = f && f.restaurant;
+      if (!r || typeof r !== "object") return false;
+      const ae = r.adShopExt,
+        rc = r.recommend,
+        ai = r.adInfo;
+      return !!(
+        (ae && (isTrue(ae.isAd) || ae.expo || ae.o2o)) ||
+        (rc && (isTrue(rc.isAd) || rc.reason === "广告")) ||
+        (ai && isTrue(ai.isAd))
+      );
+    };
+    if (dm)
+      for (const k of Object.keys(dm))
+        if (
+          dm[k] &&
+          dm[k].fields &&
+          filt(dm[k].fields, "items", (it) => !isAd(it))
+        )
+          ch = true;
+    return ch ? send(obj) : $done({});
+  }
+
+  // ── 「我的」页（queryminecenter）与推荐流翻页（queryminecenterfeeds / collectminecenterfeeds）──
+  if (
+    url.includes("personal.queryminecenter") ||
+    url.includes("personal.collectminecenterfeeds")
+  ) {
+    const obj = JSON.parse(raw),
+      pd = obj && obj.data;
+    if (!pd || typeof pd !== "object") return $done({});
+    const dm = pd.data && typeof pd.data === "object" ? pd.data : null;
+    const isFeedApi = url.includes("minecenterfeeds");
+    let ch = false;
+    const MINE_DROP = new Set([
+      "personal_my_wallet",
+      "eleme_personal_game_center",
+      "eat_personal_feeds",
+      "eat_personal_operation_strip",
+      "eat_personal_promotiona_popup",
+    ]);
+    // 「我的关注 · 常点的店」卡片（AI 点外卖版有内容、排在更多功能上面；普通版是空的不显示），设置里可打开
+    if (!getCfg().show_follow) MINE_DROP.add("eat_personal_myfollow");
+    // 翻页接口保留空的 eat_personal_feeds 节点（只清空内容），避免整页结构为空被 App 当成出错重试
+    if (
+      pd.structure &&
+      filt(pd.structure, "root", (n) => {
+        const c = String((n && n.code) || "");
+        return !MINE_DROP.has(c) || (isFeedApi && c === "eat_personal_feeds");
+      })
+    )
+      ch = true;
+    if (!dm) return ch ? send(obj) : $done({});
+
+    if (isFeedApi) {
+      const fd = dm.eat_personal_feeds;
+      if (fd && typeof fd === "object") {
+        if (
+          fd.fields &&
+          Array.isArray(fd.fields.items) &&
+          fd.fields.items.length
+        ) {
+          fd.fields.items = [];
+          ch = true;
+        }
+        if (fd.extendBlock && typeof fd.extendBlock === "object") {
+          if (fd.extendBlock.hasMore !== false) {
+            fd.extendBlock.hasMore = false;
+            ch = true;
+          }
+          if (del(fd.extendBlock, ["tasteProfileCard"])) ch = true;
+        }
+        if (fd.customized && fd.customized.hasNext !== false) {
+          fd.customized.hasNext = false;
+          ch = true;
+        }
+      }
+      for (const k of Object.keys(dm))
+        if (k !== "eat_personal_feeds" && MINE_DROP.has(k)) {
+          delete dm[k];
+          ch = true;
+        }
+      return ch ? send(obj) : $done({});
+    }
+
+    if (del(dm, MINE_DROP)) ch = true;
+    // 顶部会员区 = vipRankInfo：非会员是「闪购会员 高端权益全新上线 去看看」，悦享会员是「悦享SVIP」权益卡；「悦享会员」开关打开就保留
+    const keepVip = getCfg().keep_vip,
+      uc = dm.eat_personal_userinfo_multi;
+    if (uc && uc.fields && !keepVip) {
+      if (
+        del(uc.fields, [
+          "vipRankInfo",
+          "bodyBgIcon",
+          "floatBgIcon",
+          "smallBodyBgIcon",
+        ])
+      )
+        ch = true;
+      if (uc.props && uc.props.supportSkin === "true") {
+        uc.props.supportSkin = "false";
+        ch = true;
+      }
+    }
+    // 超级吃货卡「购卡即享优惠」（开关打开时保留）
+    const rc =
+      dm.eat_personal_cards_multi && dm.eat_personal_cards_multi.fields;
+    if (rc && Array.isArray(rc.items))
+      for (const it of rc.items) {
+        if (!it) continue;
+        if (del(it, ["badge", "cdpLogExtInfo", "cdpLogExtInfos"])) ch = true;
+        if (
+          !keepVip &&
+          it.bizType === "vipCard" &&
+          Array.isArray(it.subTitles) &&
+          filt(
+            it,
+            "subTitles",
+            (x) => !(x && String(x.title || "").includes("购卡")),
+          )
+        )
+          ch = true;
+      }
+    // 「全部功能」：去活动中心与推广项，第一个放「去广告设置」
+    const nf =
+      dm.eat_personal_more_functions && dm.eat_personal_more_functions.fields;
+    if (nf && typeof nf === "object") {
+      if (
+        Array.isArray(nf.items) &&
+        filt(
+          nf,
+          "items",
+          (it) =>
+            it &&
+            (it.allFunctionsEntry ||
+              !DROP_FUNC.has(String(it.title || "").trim())),
+        )
+      )
+        ch = true;
+      const setItem = {
+        bizId: "tbpure_settings",
+        entry: false,
+        needLogin: "0",
+        position: 1,
+        title: "去广告设置",
+        image: "https://nr-op.elemecdn.com/image/mussel-1776429866260677.png",
+        jumpUrl:
+          "eleme://web?target_name=&navType=0&animation_type=1&title=%E5%8E%BB%E5%B9%BF%E5%91%8A%E8%AE%BE%E7%BD%AE&navColor=&url=https%3A%2F%2Fshopping.ele.me%2Ftbpure%2Fsettings",
+        userTrack: {
+          bizParamMap: { groupName: "常用功能", realtitle: "去广告设置" },
+        },
+      };
+      // v10：翻页布局（moreFunctionsInlineMode 不是 true）直接显示 items 全部功能，没有「全部功能」入口，设置项放进 items 第一个
+      if (
+        nf.moreFunctionsInlineMode !== true &&
+        Array.isArray(nf.items) &&
+        !nf.items.some((it) => it && it.allFunctionsEntry)
+      ) {
+        const rest = nf.items.filter((it) => it && it.title !== "去广告设置");
+        nf.items = [Object.assign({}, setItem)].concat(rest);
+        nf.items.forEach((it, idx) => {
+          it.position = idx + 1;
+        });
+        ch = true;
+      }
+      if (Array.isArray(nf.allFunctions)) {
+        const groups = [];
+        for (const g of nf.allFunctions) {
+          if (!g || typeof g !== "object") continue;
+          const gt = String(g.title || "").trim();
+          if (
+            gt === "活动中心" ||
+            gt === "互动娱乐" ||
+            gt === "为你推荐" ||
+            !Array.isArray(g.items)
+          )
+            continue;
+          const ci = g.items.filter((it) => {
+            const t = String((it && it.title) || "").trim();
+            if (!t || t === "去广告设置" || DROP_FUNC.has(t)) return false;
+            del(it, ["badge"]);
+            return true;
+          });
+          if (!groups.length) ci.unshift(Object.assign({}, setItem));
+          if (ci.length) {
+            g.items = ci;
+            groups.push(g);
+          }
+        }
+        let pos = 1;
+        for (const g of groups) for (const it of g.items) it.position = pos++;
+        nf.allFunctions = groups;
+        ch = true;
+      }
+    }
+    return ch ? send(obj) : $done({});
+  }
+
+  return $done({});
+
+  function getBuiltinKk() {
+    const WX = "wh_weex=true&weex_mode=dom",
+      IMM =
+        "&tms_force=true&_wx_statusbar_hidden=true&wx_navbar_hidden=true&disableNav=YES&status_bar_transparent=true";
+    const img = (id) =>
+      "https://nr-op.elemecdn.com/image/mussel-" + id + ".png";
+    const web = (u, ex) =>
+      "eleme://web?target_name=&navType=0&animation_type=1&title=&navColor=&url=" +
+      encodeURIComponent(u) +
+      (ex || "");
+    const ch = (col, spm, t, aid, cid, bc) =>
+      "eleme://wm_channel?globe_theme_color=" +
+      col +
+      "&theme_color=" +
+      col +
+      "&structure_type=1&title_bar_image_width=87&target_name=&spmB=" +
+      spm +
+      "&navType=0&animation_type=1&title=" +
+      encodeURIComponent(t) +
+      "&theme_type=1&activityId=" +
+      aid +
+      "&category_id=" +
+      cid +
+      "&entryName=" +
+      encodeURIComponent(t) +
+      "&navColor=&bizCode=" +
+      encodeURIComponent(bc);
+    const nr = (tp) =>
+      "https://tb.ele.me/app/elenr/et-channel/home-eleme?" +
+      WX +
+      "&isIndependent=true" +
+      IMM +
+      "&iconBizType=" +
+      tp;
+    return [
+      {
+        title: "美食外卖",
+        herfUrl: img("1764730675612514"),
+        actionUrl: web(
+          "https://tb.ele.me/app/TBTakeout/et-scene-site/home?" +
+            WX +
+            IMM +
+            "&isTab=false&iconBizType=meishi_channel&isIndependent=true&skiplocation=true",
+        ),
+      },
+      {
+        title: "超市便利",
+        herfUrl: img("176472973261268"),
+        actionUrl: web(
+          "https://tb.ele.me/app/elenr/channel/uchannel?" +
+            WX +
+            "&_awlays_show_loading=false&_ms_immersive_container=true&wx_use_layoutng=true&page_name=supermarket&lifecycle=retail&componentCode=retail_supermarket_first_async&sceneCode=ELEME_RETAIL_SUPERMARKET_H5&_use_data_prefetch_=true&isInnerPage=false&from=kingkong",
+        ),
+      },
+      {
+        title: "看病买药",
+        herfUrl: img("1770277608881304"),
+        actionUrl:
+          "eleme://weex_page?weex_tpl=" +
+          encodeURIComponent(
+            "https://tb.ele.me/app/elenr/health/health-channel?" +
+              WX +
+              "&show_bottom_tab=1",
+          ) +
+          "&lifecycle=retail&wx_use_layoutng=true&target_name=&page_name=ehealth-channel&navType=0&animation_type=1&title=&navColor=",
+      },
+      {
+        title: "水果买菜",
+        herfUrl: img("1795070522285280"),
+        actionUrl: web(nr("nt_vb")),
+      },
+      {
+        title: "鲜花礼品",
+        herfUrl: img("1777540001309721"),
+        actionUrl: web(nr("nt_fw")),
+      },
+      {
+        title: "甜品饮品",
+        bizCode: "DJCY#2",
+        herfUrl: img("1721634164543223"),
+        actionUrl: ch(
+          "ff5773",
+          "DessertDrinks",
+          "甜品饮品",
+          2110048,
+          3110247,
+          "DJCY#2",
+        ),
+      },
+      {
+        title: "奶茶果汁",
+        bizCode: "DJCY#27",
+        herfUrl: img("1692777453010751"),
+        actionUrl: ch(
+          "009efe",
+          "MilkTeaJuice",
+          "奶茶果汁",
+          2110049,
+          3110255,
+          "DJCY#27",
+        ),
+      },
+      {
+        title: "汉堡西餐",
+        bizCode: "DJCY#4",
+        herfUrl: img("170062206923147"),
+        actionUrl: ch(
+          "009efe",
+          "HamburgerWestFood",
+          "汉堡西餐",
+          2110050,
+          3110256,
+          "DJCY#4",
+        ),
+      },
+      {
+        title: "炸卤小吃",
+        bizCode: "DJCY#10",
+        herfUrl: img("1700621140035491"),
+        actionUrl: ch(
+          "009efe",
+          "LittleEat",
+          "炸卤小吃",
+          2110051,
+          3110262,
+          "DJCY#10",
+        ),
+      },
+      {
+        title: "咖啡馆",
+        bizCode: "DJCY#21",
+        herfUrl: img("170062381737457"),
+        actionUrl: ch(
+          "009efe",
+          "Coffee",
+          "咖啡馆",
+          2110055,
+          3110287,
+          "DJCY#21",
+        ),
+      },
+      {
+        title: "跑腿",
+        bizCode: "WL#1",
+        herfUrl: img("1764902657139683"),
+        actionUrl:
+          "eleme://miniapp?url=" +
+          encodeURIComponent(
+            "https://m.duanqu.com?_ariver_appid=2021001139691483&query=entrance%3Dnewguide",
+          ) +
+          "&bizCode=WL%231",
+      },
+      {
+        title: "校园食堂",
+        bizCode: "XYST#1",
+        herfUrl: img("1792064219399946"),
+        actionUrl: web(
+          "https://tb.ele.me/wow/alsc/mod/7f3b7a9e3297365cd33aa5b2",
+          "&bizCode=XYST%231",
+        ),
+      },
+      {
+        title: "学生福利",
+        bizCode: "XSFL#99",
+        herfUrl: img("1770197642409705"),
+        actionUrl: web(
+          "https://tb.ele.me/app/alsc-user-growth/alsc-student-discount/?pha=true",
+          "&bizCode=XSFL%2399",
+        ),
+      },
+      {
+        title: "天天红包",
+        bizCode: "GN#1",
+        herfUrl: img("1765299656442511"),
+        actionUrl: web(
+          "https://tb.ele.me/app/conch-page/eat-coupon-center/home?" +
+            WX +
+            "&wx_use_layoutng=true&_wx_statusbar_hidden=true&wx_navbar_hidden=true&disableNav=YES&status_bar_transparent=true&sceneCode=ET_RIGHTS_CENTER&from=jgw&page_name=eat-coupon-center",
+          "&bizCode=GN%231",
+        ),
+      },
+      {
+        title: "爆品团",
+        bizCode: "YH#2",
+        herfUrl: img("1785834908467833"),
+        actionUrl: web(
+          "https://tb.ele.me/app/TBTakeout/et-pintuan/groupBuy?" +
+            WX +
+            IMM +
+            "&forceThemis=true&weex_force_tms=true&hideNavbar=1&wx_navbar_transparent=true&ptScene=taobao_et_venue&ptChannel=kingkong",
+          "&bizCode=YH%232",
+        ),
+      },
+      {
+        title: "全部",
+        bizCode: "quanbu",
+        herfUrl:
+          "https://cube.elemecdn.com/9/3a/c397c2c1967a3dc702e091686c2aepng.png",
+        actionUrl:
+          "eleme://weex_page?weex_tpl=" +
+          encodeURIComponent(
+            "https://tb.ele.me/app/mini-foundation/kingkongeditpage/kingkongeditpage?" +
+              WX,
+          ) +
+          "&page_name=kingkongeditpage&sourceFrom=homepage&revisionAbCode=true",
+      },
+    ];
+  }
+
+  function getCfg() {
+    if (getCfg.c) return getCfg.c;
+    const c = {
+      kk_mode: "default",
+      kk_list: [],
+      keep_hb: true,
+      keep_vip: false,
+      show_search: true,
+      show_follow: false,
+    };
+    try {
+      const sv = JSON.parse(rStore(SET_KEY) || "null");
+      if (sv && sv.keep_hb === false) c.keep_hb = false;
+      if (sv && sv.keep_vip === true) c.keep_vip = true;
+      if (sv && sv.show_search === false) c.show_search = false;
+      if (sv && sv.show_follow === true) c.show_follow = true;
+      if (sv && (sv.kk_mode === "none" || sv.kk_mode === "custom")) {
+        c.kk_mode = sv.kk_mode;
+        c.kk_list = Array.isArray(sv.kk_list)
+          ? sv.kk_list.map((x) => String(x || "").trim()).filter(Boolean)
+          : [];
+        if (c.kk_mode === "custom" && !c.kk_list.length) c.kk_mode = "none";
+      }
+    } catch (_) {}
+    return (getCfg.c = c);
+  }
+
+  function settingsPage() {
+    const reply = echo;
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
+      if (!rawP && $request && typeof $request.body === "string")
+        rawP = $request.body;
+      let inc;
+      try {
+        inc = JSON.parse(rawP || "{}");
+      } catch (_) {
+        return reply(400, "application/json; charset=utf-8", '{"ok":false}');
+      }
+      const mode =
+        inc.kk_mode === "none" || inc.kk_mode === "custom"
+          ? inc.kk_mode
+          : "default";
+      const list = Array.isArray(inc.kk_list)
+        ? Array.from(
+            new Set(
+              inc.kk_list.map((x) => String(x || "").trim()).filter(Boolean),
+            ),
+          )
+        : [];
+      wStore(
+        JSON.stringify({
+          kk_mode: mode === "custom" && !list.length ? "none" : mode,
+          kk_list: mode === "custom" ? list.slice(0, 20) : [],
+          keep_hb: inc.keep_hb !== false,
+          keep_vip: inc.keep_vip === true,
+          show_search: inc.show_search !== false,
+          show_follow: inc.show_follow === true,
+        }),
+        SET_KEY,
+      );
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
+    if (Array.isArray(pool)) for (const p of pool) addN(p && p.title);
+    for (const t of cfg.kk_list) addN(t);
+    const D = JSON.stringify({ cur: cfg, options: names }).replace(
+      /</g,
+      "\\u003c",
+    );
+    const html =
+      '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,maximum-scale=1,user-scalable=no,viewport-fit=cover"><title>去广告设置</title><style>' +
+      ":root{--bg:#f2f2f7;--card:#fff;--fg:#1c1c1e;--sub:#8e8e93;--line:#e5e5ea;--acc:#ff3b30;--pill:#f2f2f7;--sel:#ff6200}" +
+      "@media(prefers-color-scheme:dark){:root{--bg:#000;--card:#1c1c1e;--fg:#f2f2f7;--sub:#98989f;--line:#38383a;--pill:#2c2c2e}}" +
+      '*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}body{margin:0;background:var(--bg);color:var(--fg);font:16px -apple-system,"PingFang SC",sans-serif;padding:12px 16px calc(96px + env(safe-area-inset-bottom))}' +
+      ".sec{font-size:13px;color:var(--sub);margin:6px 4px 8px}.card{background:var(--card);border-radius:12px;overflow:hidden}" +
+      ".seg{display:flex;gap:6px;padding:12px 16px}.seg button{flex:1;height:38px;border:1px solid var(--line);border-radius:9px;background:var(--pill);color:var(--fg);font-size:14px;font-weight:500}" +
+      ".seg button.on{background:var(--sel);border-color:var(--sel);color:#fff;font-weight:600}#kkBox{padding:0 16px 14px;border-top:1px solid var(--line)}" +
+      "#modeDesc{font-size:13px;color:var(--sub);padding:0 16px 13px;line-height:1.45}#orderTip{font-size:12px;color:var(--sub);padding:10px 0 8px;line-height:1.45}.chips{display:flex;flex-wrap:wrap;gap:8px}" +
+      ".chip{padding:7px 11px;border-radius:8px;background:var(--pill);color:var(--fg);font-size:13px;border:1px solid transparent;display:inline-flex;align-items:center;gap:5px;user-select:none}" +
+      ".chip.on{background:rgba(255,98,0,.13);border-color:var(--sel);color:var(--sel);font-weight:600}.chip b{display:inline-flex;align-items:center;justify-content:center;min-width:16px;height:16px;padding:0 4px;border-radius:8px;background:var(--sel);color:#fff;font-size:11px}" +
+      ".tools{display:flex;gap:8px;margin-top:12px}.tools button{height:30px;padding:0 10px;border-radius:7px;border:1px solid var(--line);background:transparent;color:var(--sub);font-size:12px}" +
+      ".extra{width:100%;margin-top:10px;height:36px;padding:0 10px;border-radius:8px;border:1px solid var(--line);background:var(--pill);color:var(--fg);font-size:13px;outline:none}" +
+      ".bar{position:fixed;left:0;right:0;bottom:0;display:flex;gap:10px;padding:10px 16px calc(10px + env(safe-area-inset-bottom));background:var(--bg);border-top:.5px solid var(--line)}" +
+      ".bar button{flex:1;height:46px;border:0;border-radius:12px;font-size:16px;font-weight:600}.save{background:var(--acc);color:#fff}.reset{background:var(--card);color:var(--fg)}" +
+      ".row{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:13px 16px}.row span{font-size:15px}.row small{display:block;font-size:12px;color:var(--sub);margin-top:3px;line-height:1.4}" +
+      '.sw{position:relative;flex:none;width:51px;height:31px;border-radius:16px;background:var(--line);transition:background .2s}.sw:after{content:"";position:absolute;top:2px;left:2px;width:27px;height:27px;border-radius:50%;background:#fff;box-shadow:0 2px 4px rgba(0,0,0,.2);transition:transform .2s}.sw.on{background:#34c759}.sw.on:after{transform:translateX(20px)}' +
+      ".note{font-size:12px;color:var(--sub);margin:10px 4px;line-height:1.5}#toast{position:fixed;left:50%;top:42%;transform:translateX(-50%);background:rgba(0,0,0,.82);color:#fff;padding:10px 18px;border-radius:10px;font-size:14px;display:none;z-index:99;white-space:nowrap}" +
+      '</style></head><body><div class="sec">首页顶部按钮</div>' +
+      '<div class="card"><div class="seg" id="seg">' +
+      '<button type="button" data-m="default">默认精简</button><button type="button" data-m="custom">自选显示</button><button type="button" data-m="none">全部去除</button>' +
+      '</div><div id="modeDesc"></div><div id="kkBox" style="display:none"><div id="orderTip"></div><div class="chips" id="chips"></div>' +
+      '<div class="tools"><button type="button" id="preset5">只留首排常用 5 项</button><button type="button" id="clearAll">清空重选</button></div>' +
+      '<input class="extra" id="extraIn" placeholder="补充其他按钮名（可选，逗号分隔）"></div></div>' +
+      '<div class="sec" style="margin-top:18px">消息页</div><div class="card"><div class="row" id="hbRow"><div><span>平台消息保留「红包助手」</span><small>关掉会去掉红包到账提醒，但 App 会在那里留一块「暂无消息」空白</small></div><div class="sw" id="hbSw"></div></div></div>' +
+      '<div class="sec" style="margin-top:18px">「我的」页</div><div class="card"><div class="row" id="vipRow"><div><span>悦享会员</span><small>打开：显示顶部悦享会员卡和超级吃货卡「购卡即享优惠」；关闭：不显示。会员页（悦享频道、领红包）开关都能点进去</small></div><div class="sw" id="vipSw"></div></div>' +
+      '<div class="row" id="followRow" style="border-top:1px solid var(--line)"><div><span>我的关注 · 常点的店</span><small>AI 点外卖版排在更多功能上面的那块卡片，普通版本来就不显示</small></div><div class="sw" id="followSw"></div></div></div>' +
+      '<div class="sec" style="margin-top:18px">底栏</div><div class="card"><div class="row"><div><span>底栏中间是「AI 点外卖」？</span><small>这是服务器早先下发、App 存在手机里的。开着本模块把淘宝闪购卸载重装一次，打开后中间就变回自带的「爆红包」，之后不会再变回来</small></div></div></div>' +
+      '<div class="sec" style="margin-top:18px">搜索页</div><div class="card"><div class="row" id="searchRow"><div><span>搜索发现和推荐榜单</span><small>点搜索框后下面的热词和「专属好店 / 为你精选」榜单；历史搜索一直保留</small></div><div class="sw" id="searchSw"></div></div></div>' +
+      '<div class="note">其余去广告与底栏精简一直开着。保存后把淘宝闪购从后台划掉重新打开生效；点「恢复默认」切回默认精简。</div>' +
+      '<div class="bar"><button type="button" class="reset" id="reset">恢复默认</button><button type="button" class="save" id="save">保存</button></div><div id="toast"></div>' +
+      "<script>var D=" +
+      D +
+      ',S={kk_mode:D.cur.kk_mode||"default",kk_list:(D.cur.kk_list||[]).slice(),keep_hb:D.cur.keep_hb!==false,keep_vip:D.cur.keep_vip===true,show_search:D.cur.show_search!==false,show_follow:D.cur.show_follow===true};' +
+      'var segs=document.querySelectorAll("#seg button"),descEl=document.getElementById("modeDesc"),kkBox=document.getElementById("kkBox"),chipsEl=document.getElementById("chips"),tipEl=document.getElementById("orderTip"),extraEl=document.getElementById("extraIn");' +
+      'function rSeg(){for(var i=0;i<segs.length;i++)segs[i].className=segs[i].getAttribute("data-m")===S.kk_mode?"on":"";' +
+      'if(S.kk_mode==="custom"){descEl.style.display="none";kkBox.style.display="block";rChips()}else{kkBox.style.display="none";descEl.style.display="block";descEl.textContent=S.kk_mode==="none"?"整块隐藏首页顶部按钮区，搜索框下方直接显示筛选栏与店铺列表。":"保留常用频道入口，自动剔除赚吃货豆、0元领水果、抽奖、借钱等推广杂项与角标。"}}' +
+      'function rChips(){chipsEl.innerHTML="";var n=S.kk_list.length;' +
+      'tipEl.textContent=n?("已按顺序选 "+n+" 项（"+(n<=5?"单排大图标":"前 5 个排首排大图标，其余排第二排")+"）："+S.kk_list.join(" → ")):"请按顺序点选要显示的按钮（不选直接保存将全部去除）";' +
+      'D.options.forEach(function(nm){var idx=S.kk_list.indexOf(nm),c=document.createElement("div");c.className=idx>=0?"chip on":"chip";' +
+      'if(idx>=0){var b=document.createElement("b");b.textContent=String(idx+1);c.appendChild(b)}var sp=document.createElement("span");sp.textContent=nm;c.appendChild(sp);' +
+      "c.onclick=function(){var p=S.kk_list.indexOf(nm);if(p>=0)S.kk_list.splice(p,1);else S.kk_list.push(nm);rChips()};chipsEl.appendChild(c)})}" +
+      'for(var i=0;i<segs.length;i++)segs[i].onclick=function(){S.kk_mode=this.getAttribute("data-m");if(S.kk_mode==="custom"&&!S.kk_list.length)S.kk_list=["美食外卖","超市便利","看病买药","水果买菜","甜品饮品"];rSeg()};' +
+      'document.getElementById("preset5").onclick=function(){S.kk_list=["美食外卖","超市便利","看病买药","水果买菜","甜品饮品"];rChips()};' +
+      'document.getElementById("clearAll").onclick=function(){S.kk_list=[];rChips()};' +
+      'function tg(row,sw,k){var e=document.getElementById(sw);function r(){e.className=S[k]?"sw on":"sw"}document.getElementById(row).onclick=function(){S[k]=!S[k];r()};r()}' +
+      'tg("hbRow","hbSw","keep_hb");tg("vipRow","vipSw","keep_vip");tg("followRow","followSw","show_follow");tg("searchRow","searchSw","show_search");' +
+      'function toast(m){var t=document.getElementById("toast");t.textContent=m;t.style.display="block";setTimeout(function(){t.style.display="none"},1700)}' +
+      'document.getElementById("save").onclick=function(){var list=S.kk_list.slice();if(S.kk_mode==="custom"&&extraEl.value.trim()){extraEl.value.split(/[,，、;\\s]+/).forEach(function(x){x=x.trim();if(x&&list.indexOf(x)<0){list.push(x);if(D.options.indexOf(x)<0)D.options.push(x)}});extraEl.value="";S.kk_list=list;rChips()}' +
+      'var p={kk_mode:S.kk_mode==="custom"&&!list.length?"none":S.kk_mode,kk_list:S.kk_mode==="custom"?list:[],keep_hb:S.keep_hb,keep_vip:S.keep_vip,show_search:S.show_search,show_follow:S.show_follow};' +
+      'req("/tbpure/save?d="+encodeURIComponent(JSON.stringify(p))+"&t="+Date.now(),function(j){toast(j&&j.ok?"已保存，重开淘宝闪购生效":"保存失败：代理软件没接管这个页面");if(j&&j.ok){S.kk_mode=p.kk_mode;rSeg()}})};' +
+      // XMLHttpRequest 比 fetch 兼容性好（App 内置网页和 Safari 都能用）
+      'function req(u,cb){try{var x=new XMLHttpRequest();x.open("GET",u,true);x.timeout=8000;x.onload=function(){var j=null;try{j=JSON.parse(x.responseText)}catch(e){}cb(j)};x.onerror=x.ontimeout=function(){cb(null)};x.send()}catch(e){cb(null)}}' +
+      'var armed=0;document.getElementById("reset").onclick=function(){var b=this;if(!armed){armed=1;b.textContent="再点一次确认";setTimeout(function(){armed=0;b.textContent="恢复默认"},2500);return}' +
+      'req("/tbpure/reset?t="+Date.now(),function(j){toast(j&&j.ok?"已恢复默认":"恢复失败：代理软件没接管这个页面");if(j&&j.ok)setTimeout(function(){location.reload()},800)})};' +
+      "rSeg();</script></body></html>";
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
- Scripts/sources/Hey-sayiwanna/WeiboPure.v23.js · 新增成功 · +2747 / -0

<details>
<summary>展开差异（+2747 / -0）</summary>

```diff
@@ -0,0 +1,2747 @@
+// WeiboPure.v23.js — 微博 & 微博轻享版全合一极速去广告、双端屏蔽投票水帖、60年免溢出防刷新与精简脚本 (Hey-sayiwanna)
+// v23：点赞、评论后弹出的「完成点赞任务 获得 x 元 · 领取奖励」奖励弹窗不是普通接口下发，是 App 收到推送后自己弹的：在灰度开关里关掉 p_push_layer_reward_enable（推送奖励弹层），并把灰度版本标记 7 改成 8，让 App 下次启动重新拉一次开关；去掉「默认进关注」参数和功能，首页默认进哪页、关注分组都按官方来。
+// v22：修复轻享版 7.2.9 在「极简模式」关闭「首页推荐」后因 allgroups/v2 删掉 homeHot 导致首页空白不加载关注流的问题（保留完整 [homeFeed, homeHot] 交由 open_app 的 vip_lite_index_recommand=0 原生隐藏推荐）；「默认进关注」参数严格限定仅对微博主版生效，不再影响轻享版及轻享版关注默认分组。
+// v21：消息页「动态」里删掉「微博任务」发的「你完成了一项任务，快去领取奖励」这类领红包通知；任务中心（m.weibo.cn 签到页）去掉活动大弹窗、回归红包等弹窗，任务、积分和提现照常。
+// v20（含 Loon 兼容）：同一份脚本同时兼容 Surge、Loon（WeiboPure.plugin）与 Quantumult X（WeiboPure.qx.conf）：支持 Loon 对象型 $argument 图形参数、$persistentStore 标准持久化与请求阶段本地秒回。Surge 与 QX 行为不变
+(() => {
+  const url =
+    (typeof $request !== "undefined" && $request && $request.url) || "";
+  const IS_LOON = typeof $loon !== "undefined";
+  const IS_QX =
+    !IS_LOON &&
+    (typeof $task !== "undefined" ||
+      (typeof $prefs !== "undefined" &&
+        typeof $persistentStore === "undefined"));
+  const echoLocal = (b) =>
+    IS_QX
+      ? $done({
+          status: "HTTP/1.1 200 OK",
+          headers: { "Content-Type": "application/json" },
+          body: b,
+        })
+      : $done({
+          response: {
+            status: 200,
+            headers: { "Content-Type": "application/json" },
+            body: b,
+          },
+        });
+
+  // 0-QX. 请求阶段：Quantumult X 没有 Map Local，几个需要特定内容的本地应答改由脚本给出（内容与 Surge 版 Map Local 完全一致；Surge 下脚本均为 http-response，不会进入本分支）
+  if (typeof $response === "undefined") {
+    const LOCAL = [
+      [
+        /^https?:\/\/ai\.s\.weibo\.com\/api\/chat\/pm\/preload\.json/,
+        '{"code":0,"data":{}}',
+      ],
+      [
+        /^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/direct_messages\/ai_may_be_ask_(?:show|generate)(?:\?|$)/,
+        '{"code":0,"data":{}}',
+      ],
+      [
+        /^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/statuses\/container_timeline_topic\?(?:.*&)?(?:fid|flowId|fromlog)=232590_-_left_discovery/,
+        '{"items":[],"moreInfo":{"noMore":true}}',
+      ],
+      [
+        /^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/)?live\/media_homelist(?:\?|$)/,
+        '{"code":100000,"data":[],"msg":"succ"}',
+      ],
+      [
+        /^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/task\/[\w\/]*|checkin\/(?:add|show|list|stream|popup|task|reward|info)|ug\/(?:checkin|task|gold|coin|incentive|welfare)\/[\w\/]*)(?:\?|$)/,
+        '{"status":40000,"show":0,"show_time":0,"msg":"","data":{}}',
+      ],
+      [
+        /^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_coopen_ads(?:&|$)/,
+        '{"retcode":0,"info":"","data":{"ad_list":[],"pic_ad":[],"gdt_video_ad_ios":[],"gdt_video_ad_android":{},"display_ad":0,"close_cyt":1,"ad_ios_id":null,"app_ad_ios_id":null,"reserve_ad_ios_id":"","reserve_app_ad_ios_id":"","ad_duration":604800,"ad_cd_interval":604800}}',
+      ],
+      [
+        /^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_searching_info(?:&|$)/,
+        '{"retcode":0,"info":"","data":{"expiration_time":"86400","cards":[{"tip":"\u641c\u7d22\u5fae\u535a","word":""}]}}',
+      ],
+      [
+        /^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?:hot_search_users|treehole)(?:&|$)/,
+        '{"retcode":0,"info":"","data":[],"ext":{}}',
+      ],
+      [
+        /^https?:\/\/bootrealtime\.uve\.weibo\.com\/v\d+\/ad\/realtime/,
+        '{"code":4016}',
+      ],
+    ];
+    for (const [re, b] of LOCAL) if (re.test(url)) return echoLocal(b);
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
+  // 0. 前置短路：首页左上角「超话」侧拉抽屉流直接返回空列表（与 Map Local 双保险，不影响正常进入具体超话）
+  if (
+    url.includes("/2/statuses/container_timeline_topic") &&
+    url.includes("left_discovery")
+  ) {
+    return $done({ body: '{"items":[],"moreInfo":{"noMore":true}}' });
+  }
+
+  const store =
+    typeof $persistentStore !== "undefined"
+      ? {
+          read: (k) => $persistentStore.read(k),
+          write: (v, k) =>
+            $persistentStore.write(v === "" || v == null ? null : String(v), k),
+        }
+      : typeof $prefs !== "undefined"
+        ? {
+            read: (k) => $prefs.valueForKey(k),
+            write: (v, k) =>
+              v === "" || v == null
+                ? $prefs.removeValueForKey(k)
+                : $prefs.setValueForKey(String(v), k),
+          }
+        : null;
+
+  // 1. 参数解析（前置轻量解析，兼容 Surge 字符串参数、Loon 对象参数、QX 本地存储及中英文键名）
+  const args = {
+    hide_home_hot: 0,
+    lock_hot_channels: "0",
+    block_vote: 1,
+    single_col_hot: 0,
+    clean_comment: 1,
+    profile_grid: 8,
+    clean_profile: 1,
+    clean_message: 1,
+    clean_ai: 1,
+    intl_msg_trends: 1,
+  };
+  const ARG_MAP = {
+    隐藏顶栏推荐: "hide_home_hot",
+    hide_home_hot: "hide_home_hot",
+    锁定推荐频道: "lock_hot_channels",
+    lock_hot_channels: "lock_hot_channels",
+    屏蔽投票微博: "block_vote",
+    block_vote: "block_vote",
+    热搜改单列: "single_col_hot",
+    single_col_hot: "single_col_hot",
+    精简评论区: "clean_comment",
+    clean_comment: "clean_comment",
+    我的页宫格: "profile_grid",
+    profile_grid: "profile_grid",
+    精简我的页: "clean_profile",
+    我的页模块: "clean_profile",
+    clean_profile: "clean_profile",
+    profile_cards: "clean_profile",
+    精简消息页: "clean_message",
+    精简私信夹: "clean_message",
+    clean_message: "clean_message",
+    去除AI智搜: "clean_ai",
+    clean_ai: "clean_ai",
+    轻享消息动态: "intl_msg_trends",
+    intl_msg_trends: "intl_msg_trends",
+  };
+  const GRID_LABELS = {
+    保留两排8个图标: 8,
+    仅留首排4个图标: 4,
+  };
+  const applyWbArg = (rawK, rawV) => {
+    const mapped = ARG_MAP[rawK];
+    if (!mapped || rawV === undefined || rawV === null) return;
+    if (mapped === "lock_hot_channels") {
+      if (typeof rawV === "boolean") {
+        args.lock_hot_channels = rawV ? "1" : "0";
+      } else {
+        const sv = String(rawV).trim();
+        if (sv && !sv.startsWith("{{{")) args.lock_hot_channels = sv;
+      }
+      return;
+    }
+    if (typeof rawV === "boolean") {
+      args[mapped] = rawV ? 1 : 0;
+      return;
+    }
+    const v = String(rawV).trim();
+    if (!v || v.startsWith("{{{")) return;
+    if (v === "true") {
+      args[mapped] = 1;
+      return;
+    }
+    if (v === "false") {
+      args[mapped] = 0;
+      return;
+    }
+    if (
+      mapped === "profile_grid" &&
+      Object.prototype.hasOwnProperty.call(GRID_LABELS, v)
+    ) {
+      args.profile_grid = GRID_LABELS[v];
+      return;
+    }
+    const n = Number(v);
+    if (mapped === "clean_profile") {
+      args.clean_profile = v === "0" || n === 0 ? 0 : 1;
+    } else {
+      args[mapped] = Number.isNaN(n) ? v : n;
+    }
+  };
+  if (typeof $argument === "object" && $argument !== null) {
+    for (const k of Object.keys($argument)) applyWbArg(k, $argument[k]);
+  } else {
+    let argStr = typeof $argument === "string" ? $argument : "";
+    if (!argStr && typeof $prefs !== "undefined") {
+      try {
+        argStr = $prefs.valueForKey("WeiboPure_args") || "";
+      } catch (_) {}
+    }
+    const trimmed = argStr.trim();
+    if (trimmed.startsWith("{") && trimmed.endsWith("}")) {
+      try {
+        const parsedObj = JSON.parse(trimmed);
+        if (parsedObj && typeof parsedObj === "object") {
+          for (const k of Object.keys(parsedObj)) applyWbArg(k, parsedObj[k]);
+        }
+      } catch (_) {}
+    } else if (trimmed.length > 0) {
+      for (const pair of trimmed.split("&")) {
+        const eq = pair.indexOf("=");
+        if (eq <= 0) continue;
+        let k = pair.slice(0, eq).trim();
+        let v = pair.slice(eq + 1).trim();
+        try {
+          k = decodeURIComponent(k);
+        } catch (_) {}
+        try {
+          v = decodeURIComponent(v);
+        } catch (_) {}
+        applyWbArg(k, v);
+      }
+    }
+  }
+
+  // 2. 灰度开关零 JSON.parse 热补丁（阻断首页左上角超话、card217 错过了热搜、视频半屏评论左下角 AI 智搜 p_mm_half_ai_search_ios 与动态底栏）
+  if (
+    url.includes("/2/client/abserver_list") ||
+    url.includes("/2/client/get_grayfeature")
+  ) {
+    const baseRe =
+      /("(?:p_checkin_\w+|p_video_(?:checkin|box|reward|redpacket|task)_\w+|p_ug_box_\w+|p_sg_(?:new_home_\w+|newhome_\w+|page_new_home_\w+|home_\w+|top_super_group_\w+|v_supergroup_\w+|left_discover\w*|topleft_guide_\w+|side_pub_module_\w+|ugc_dot_view_\w+|ugc_animate_dot_\w+|entrance_lottie_\w+|pop_guide_\w+|checkin_\w+|one_checkin_\w+|lucky_bag_\w+|fans_packet_\w+|fans_envelope_\w+|comment_luck_bag_\w+)|p_supergroup_newbar_\w+|p_ug_navlottery_\w+|p_ad_\w+|wb_ad_\w+|p_search_card217_\w*|p_card_217_\w*|p_search_hot_widget_alert_\w*|p_hot_search_title_audio_bubble|p_video_hot_search_card_\w+|p_video_comment_hot_search_\w+|p_wbl_half_comment_float_\w+|p_wbl_sg_comment_redpacket_\w+|p_feed_(?:content_supertopic_enable|super_topic_forward_title_enable|vip_like_anim_enable)|p_msg_(?:noticeflow_supertopic_enable|super_topic_tags_enable)|p_hot_channel_bubble_enable_d94|p_hot_channel_\w+|p_feed_hot_channel_\w+|p_discover_tab_lottie_a_enable|p_task_(?:rp|time_box)_\w+|p_ug_(?:rp|signin)_\w+|p_search_gold_broadcast\w*|p_sg_(?:page_like_guide_\w+|pagestreamlikeguide_\w+)|p_feed_(?:push_taskrewards_like_enable|attitude_bar_show_reward_enable|content_show_reward_guide_enable)|[^"]*(?:[rR]ed[pP]ack(?:et)?|red_packet)(?![^"]*(?:disable|fix))[^"]*)"\s*:\s*)(true|"true"|"True")/g;
+    let patched = rawBody
+      .replace(
+        baseRe,
+        (_, pfx, val) => pfx + (val.charAt(0) === '"' ? '"false"' : "false"),
+      )
+      .replace(/("p_sg_pagev2_c82_enable"\s*:\s*)"1"/g, '$1"0"')
+      // v23：推送奖励弹层（点赞 / 评论后弹「完成点赞任务 获得 x 元」）。值是实验分组名（如 "g1"），清空即关
+      .replace(/("p_push_layer_reward_enable"\s*:\s*)"[^"]+"/g, '$1""');
+    if (args.block_vote && !args.clean_ai) {
+      patched = patched.replace(
+        /("p_feed_ruibin_enable_ai_vote"\s*:\s*)(true|"true"|"True")/g,
+        (_, pfx, val) => pfx + (val.charAt(0) === '"' ? '"false"' : "false"),
+      );
+    }
+    if (args.clean_ai) {
+      const aiRe =
+        /("(?:p_mm_half_ai_search_\w*|p_mm_chat_(?:log_)?ai_\w*|p_detail_dyna_\w*|p_ai_(?:anchor|bottom|comment|composer|image|preload|prload|search|share)\w*|p_aigc_\w*|p_sg_page_ai_\w*|p_feed_(?:detail_floating_ai_\w+|ai_\w+|detail_ai_\w+|detail_dyna_bottom_bar_\w+|footer_smart_search\w*|half_cmt_cp_ai_\w+|ruibin_enable_ai_vote)|p_enable_(?:ai_search_\w+|detail_dyna_btn_bar\w*|detail_page_dyna_btn_bar\w*)|p_msg_ai_\w*|p_search_(?:ai_\w+|footer_flota_\w+|result_ai_\w+)|p_searchall_half_zhisou|p_searchvc_add_ai_\w*|p_userinfo_ai\w*|p_video_ai_\w*|p_wbl_ai_\w*|wb_hot_ai_\w*)"\s*:\s*)(true|"true"|"True")/g;
+      patched = patched.replace(
+        aiRe,
+        (_, pfx, val) => pfx + (val.charAt(0) === '"' ? '"false"' : "false"),
+      );
+    }
+    if (url.includes("/2/client/get_grayfeature")) {
+      patched = patched.replace(
+        /("ab_version"\s*:\s*)(\d+)/,
+        (_, pfx, num) => pfx + String(Number(num) + 8),
+      );
+    }
+    return $done(patched === rawBody ? {} : { body: patched });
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
+        realtime_ad_timeout_duration: 0,
+      });
+      if (Array.isArray(o.ads)) o.ads = [];
+      if (o.cached_ad && Array.isArray(o.cached_ad.ads)) o.cached_ad.ads = [];
+      return $done({
+        body: JSON.stringify(o) + (/OK\s*$/.test(rawBody) ? "OK" : ""),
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
+    /WeiboOverseas|Weibo_intl|Weibo(?:%20|\s)intl|com\.weibo\.international/i.test(
+      String(reqUA),
+    );
+  if (
+    isIntl &&
+    ((url.includes("/2/statuses/container_detail") &&
+      !url.includes("container_detail_")) ||
+      url.includes("/2/statuses/extend") ||
+      url.includes("/2/statuses/show") ||
+      url.includes("/2/statuses/longtext_show_batch") ||
+      url.includes("/2/profile/"))
+  ) {
+    return $done({});
+  }
+
+  // 点赞接口零损耗快速放行：不含任务领金币/红包弹窗字段时 0ms 原样直通，绝不影响点赞落库与动效
+  if (url.includes("/2/like/set_like")) {
+    if (
+      !/(?:"(?:task|task_info|external_task|t_token|ug_info|ug_task|redpacket|red_packet|hongbao|float_info|incentive_info)"|"金币"|"领现金")/i.test(
+        rawBody,
+      )
+    ) {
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
+  const COMMENT_AD_TYPES = new Set([
+    "广告",
+    "廣告",
+    "相关内容",
+    "推荐",
+    "热推",
+    "推薦",
+    "荐读",
+    "相关评论",
+  ]);
+  const DISCOVER_DROP_CARDS = new Set([22, 118, 206, 217, 247, 249, 261, 291]);
+  const TOP4_GRID_IDS = new Set([
+    "100505_-_album",
+    "100505_-_like",
+    "100505_-_watchhistory",
+    "100505_-_draft",
+  ]);
+  // 仅包含「更多功能」(mecard/revision) 内无法手动关闭的固定推广卡（凡 canEdit==="1" 的用户可自选模块一律保留）
+  const PROFILE_NON_REMOVABLE_DROP = new Set([
+    "100505_-_labelcard",
+    "100505_-_newusertask",
+    "100505_-_adphoto",
+    "100505_-_advideo",
+    "100505_-_hongbao2022",
+    "100505_-_hongrenjie2022",
+    "100505_-_weibonight2023",
+    "mine_attent_title",
+    "100505_-_meattent_pic",
+  ]);
+  const REMIND_JUNK_KEYS = [
+    "home_super_group",
+    "supertopic_unread",
+    "RedPackets",
+    "qiandao",
+    "daka",
+    "sign_gift",
+    "jifen",
+    "jieqian",
+    "jieqian1",
+    "jieqian2",
+    "jieqian3",
+    "licai",
+    "licai1",
+    "licai2",
+    "licai3",
+    "xinyongka1",
+    "xinyongka2",
+    "xinyongka3",
+    "jinrong1",
+    "jinrong2",
+    "jinrong3",
+    "fafacredit",
+    "fenqi",
+    "creditcard",
+    "card_coupon",
+    "card_privilegeone",
+    "card_privilegetwo",
+    "lucky_treasure",
+    "leguagua",
+    "wccaipiao",
+    "caipiao",
+    "jingcai",
+    "feed_remind_bubble",
+    "thedot_test",
+    "thedot_test02",
+    "featured_channel",
+    "hot_channel",
+    "hot_Rankinglist_icon",
+  ];
+  const MENU_DENY = new Set([
+    "creatortypeask",
+    "creator_task",
+    "mblog_menus_avatar_widget",
+    "mblog_menus_card_bg",
+    "mblog_menus_custom",
+    "mblog_menus_home",
+    "mblog_menus_novelty",
+    "mblog_menus_open_reward",
+    "mblog_menus_popularize",
+    "mblog_menus_promote",
+    "mblog_menus_video_feedback",
+    "mblog_menus_video_later",
+    "vip_like_animation",
+  ]);
+  const DM_JUNK_NAMES = new Set([
+    "活动通知",
+    "钱包通知",
+    "热搜简报",
+    "微博智搜",
+    "创作者小助手",
+    "上新通知",
+    "微博小秘书",
+    "微博会员小秘书",
+    "微博会员",
+    "微博红包",
+    "种草小星星",
+    "闪聊",
+    "绿洲",
+    "微博任务",
+    "微博钱包",
+    "超话小秘书",
+  ]);
+  const DM_JUNK_UIDS = new Set([
+    "1642909335",
+    "4771252927990411",
+    "4773092491265397",
+    "5032082252763255",
+    "7892270010",
+    "4773091677573953",
+    "4891891982403966",
+    "5743923782",
+    "2715025067",
+    "5136362277",
+    "6571964646",
+  ]);
+
+  const del = (o, keys) => {
+    if (o && typeof o === "object") for (const k of keys) delete o[k];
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
+  const finish = () => $done({ body: JSON.stringify(obj) });
+
+  // v21：消息页「动态」里官方号推的领奖励 / 领红包通知（如「微博任务」：你完成了一项任务，快去领取奖励）
+  const TASK_MSG_UIDS = new Set(["6336710565"]);
+  const TASK_MSG_TITLE_RE =
+    /完成了?(?:一项|\d+项)?任务|领取奖励|领(?:取)?红包|领现金|抽红包|赢红包|红包到账|任务中心/;
+  const isTaskMsg = (msg) => {
+    const card = msg && msg.msg_card;
+    const title = card && card.title;
+    if (!title || typeof title !== "object") return false;
+    const mu = title.main_user || {};
+    if (TASK_MSG_UIDS.has(String(mu.idstr || mu.id || ""))) return true;
+    return TASK_MSG_TITLE_RE.test(String(title.text || ""));
+  };
+
+  // v21：任务中心签到页弹窗（字段名取自任务中心网页代码），只删弹窗，签到、任务、积分与提现数据全部保留
+  const TASK_CENTER_LAYERS = [
+    "activityLayer",
+    "business_layer",
+    "newback_popup",
+    "newback_layer",
+    "newback_redpacket_layer",
+    "channel_redpacket_layer",
+    "windfall_layer",
+    "guest_withdraw_layer",
+  ];
+
+  try {
+    if (
+      /^https?:\/\/m\.weibo\.cn\/c\/checkin\/ug\/v2\/signin\/signin/.test(url)
+    ) {
+      if (obj.data && typeof obj.data === "object" && !Array.isArray(obj.data))
+        del(obj.data, TASK_CENTER_LAYERS);
+      return finish();
+    }
+
+    // 4. 开屏预载清理
+    if (
+      url.includes("/ad/preload") ||
+      url.includes("/wbapplua/wbpullad.lua") ||
+      url.includes("/preload/get_ad")
+    ) {
+      if (Array.isArray(obj.ads)) obj.ads = [];
+      if (obj.ads && Array.isArray(obj.ads.creatives)) obj.ads.creatives = [];
+      if (obj.cached_ad && Array.isArray(obj.cached_ad.ads))
+        obj.cached_ad.ads = [];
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
+        del(obj.ext, [
+          "discovery_group_scheme",
+          "goldfans_scheme",
+          "goldfans_icon_url",
+        ]);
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
+      if (isIntl && obj.user && typeof obj.user === "object") {
+        Object.assign(obj.user, {
+          mbtype: 12,
+          mbrank: 7,
+          member_type: 1,
+          svip: 1,
+          vvip: 1,
+        });
+        del(obj.user, ["icons", "avatargj_id", "avatar_extend_info", "cardid"]);
+      }
+      obj.interceptad_type = "";
+      return finish();
+    }
+
+    if (url.includes("/2/client/interrupt")) {
+      // v23：不再改首页默认页，按官方原样放行
+      return $done({});
+    }
+
+    if (url.includes("/2/push/active")) {
+      del(obj, [
+        "compose_add_guide",
+        "floating_windows_force_show",
+        "interceptad",
+        "interceptad_cardlist",
+        "loginconfig",
+        "profile_lotties",
+        "ug_red_paper",
+        "weibo_pic_banner",
+        "pic_viewer_banner",
+        "surprise_config",
+        "appointment_info",
+        "vchannel_benefits",
+        "free_traffic_config",
+        "evaluation_composer_data",
+        "recom_interest_content",
+      ]);
+      Object.assign(obj, {
+        home_function: 0,
+        sg_show_type: false,
+        home_leftbar_icon: "",
+        navigate_extend: { navigate_type: 0, navigate_scheme: "" },
+        disable_floating_window: "1",
+        floating_window_for_live_streaming: false,
+        floating_window_show_interval: 31536000,
+        floating_windows: [],
+        feed_bubbles: { is_show: "0", show_times: [] },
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
+          endtime: "2209046399",
+        },
+      });
+      if (obj.refresh_config) delete obj.refresh_config.groups_interval;
+      obj.hot_group_update_time_interval = "525600";
+      obj.sys_channel = 0;
+      if (obj.video_config && typeof obj.video_config === "object") {
+        obj.video_config.red_packet = { enable: "0" };
+      }
+      del(obj, ["checkin_popup", "video_redpacket", "task_popup"]);
+      del(obj, ["hot_channel", "operate_channel", "force_channel"]);
+      if (typeof obj.abtest_version_number === "number")
+        obj.abtest_version_number += 8;
+      if (
+        typeof obj.abserver_version === "string" &&
+        obj.abserver_version &&
+        !obj.abserver_version.endsWith("_wp8")
+      ) {
+        obj.abserver_version =
+          obj.abserver_version.replace(/_wp\d+$/, "") + "_wp8";
+      }
+      if (args.clean_ai) obj.ai_preload_config = {};
+      if (args.clean_message) delete obj.groupscheme;
+      if (obj.remind_list && Array.isArray(obj.remind_list.cards)) {
+        obj.remind_list.cards = obj.remind_list.cards.filter((c) => {
+          if (!c || c.id === "supertopic_unread") return false;
+          if (args.clean_message && c.id === "message") c.childnode = [];
+          if (
+            c.id === "public_function_entrance" &&
+            Array.isArray(c.childnode)
+          ) {
+            c.childnode = c.childnode.filter(
+              (sub) => sub && sub.id !== "home_super_group",
+            );
+          }
+          return true;
+        });
+      }
+      if (obj.video_config) obj.video_config.red_packet = { enable: "0" };
+      return finish();
+    }
+
+    if (url.includes("/2/remind/unread_count")) {
+      obj.featured_channel = 0;
+      obj.is_show_hot_dot = 0;
+      obj.status_hot = 0;
+      obj.status_hot_home = 0;
+      if (obj.ext)
+        for (const k of REMIND_JUNK_KEYS) if (k in obj.ext) obj.ext[k] = 0;
+      if (obj.ext_new) {
+        for (const k of REMIND_JUNK_KEYS) {
+          if (obj.ext_new[k] && typeof obj.ext_new[k] === "object")
+            obj.ext_new[k] = { count: 0 };
+        }
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/like/set_like")) {
+      del(obj, [
+        "task",
+        "task_info",
+        "external_task",
+        "ug_info",
+        "ug_task",
+        "ug_red_paper",
+        "redpacket",
+        "red_packet",
+        "hongbao",
+        "reward_info",
+        "float_info",
+        "toast",
+        "popup",
+        "dialog",
+        "alert",
+        "incentive_info",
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
+      del(obj, [
+        "popup",
+        "popup_new",
+        "popup_202512",
+        "button",
+        "reward",
+        "task",
+      ]);
+      return finish();
+    }
+
+    if (url.includes("/2/client/publisher_list")) {
+      const keepNames = new Set([
+        "写微博",
+        "图片",
+        "相册",
+        "视频",
+        "拍摄",
+        "图片/视频",
+        "长文",
+        "文章",
+        "头条文章",
+      ]);
+      const allowedIds = new Set();
+      if (Array.isArray(obj.elements)) {
+        obj.elements = obj.elements.filter((el) => {
+          if (
+            !el ||
+            !keepNames.has(el.app_name) ||
+            String(el.scheme || "").includes("content=#")
+          )
+            return false;
+          if (el.id) allowedIds.add(String(el.id));
+          return true;
+        });
+      }
+      if (obj.config && allowedIds.size > 0) {
+        for (const cfg of Object.values(obj.config)) {
+          if (cfg && Array.isArray(cfg.element_ids)) {
+            cfg.element_ids = cfg.element_ids.filter((id) =>
+              allowedIds.has(String(id)),
+            );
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
+        tips: "",
+      });
+      return finish();
+    }
+
+    // 9. 首页顶栏标签、关注流分组与双端「推荐」子频道强力锁定（阻断微博大赏/精选等官方推送频道插入）
+    // 注意：轻享版（isIntl）必须保留 allgroups/v2 的完整 [homeFeed, homeHot] 双栏结构，由 open_app 的 vip_lite_index_recommand=0 原生隐藏推荐，否则轻享版 7.2.9 会卡在灰色「关注」空白页。
+    if (url.includes("/2/groups/allgroups")) {
+      const lockedHotTitles = parseLockedHotChannels(args.lock_hot_channels);
+      if (url.includes("/allgroups/v")) {
+        if (Array.isArray(obj.pageDatas)) {
+          obj.pageDatas = obj.pageDatas.filter((item) => {
+            if (!item || item.pageDataType === "homeExtend") return false;
+            const isHomeHot =
+              item.pageDataType === "homeHot" || item.pageId === "homeHot";
+            if (!isIntl && args.hide_home_hot && isHomeHot) {
+              return false;
+            }
+            if (isHomeHot) {
+              del(item, [
+                "operateCategory",
+                "insertDatas",
+                "recommendCategory",
+                "guide",
+                "bubble",
+                "tips",
+              ]);
+              if (item.myCategory && Array.isArray(item.myCategory.pageDatas)) {
+                const optDatas =
+                  item.optionCategory &&
+                  Array.isArray(item.optionCategory.pageDatas)
+                    ? item.optionCategory.pageDatas
+                    : [];
+                item.myCategory.pageDatas = lockHotChannelArray(
+                  item.myCategory.pageDatas,
+                  optDatas,
+                  lockedHotTitles,
+                  isIntl,
+                  true,
+                );
+              }
+            }
+            return true;
+          });
+        }
+      } else {
+        let v1Changed = false;
+        if (Array.isArray(obj.groups)) {
+          let myHotGrp = null;
+          let optHotGrp = null;
+          for (const grp of obj.groups) {
+            if (!grp) continue;
+            if (grp.title === "我的频道" && Array.isArray(grp.group)) {
+              myHotGrp = grp;
+            } else if (
+              (grp.title === "频道推荐" || grp.title === "全部频道") &&
+              Array.isArray(grp.group)
+            ) {
+              optHotGrp = grp;
+            }
+          }
+          if (myHotGrp) {
+            const origHotLen = myHotGrp.group.length;
+            const nextHot = lockHotChannelArray(
+              myHotGrp.group,
+              optHotGrp ? optHotGrp.group : [],
+              lockedHotTitles,
+              isIntl,
+              false,
+            );
+            if (lockedHotTitles.length > 0 || nextHot.length !== origHotLen) {
+              myHotGrp.group = nextHot;
+              v1Changed = true;
+            }
+          }
+        }
+        if (isIntl && !v1Changed) return $done({});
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
+      (url.includes("/2/statuses/container_detail") &&
+        !url.includes("container_detail_")) ||
+      url.includes("/2/video/comment_half_screen")
+    ) {
+      if (
+        obj.pageHeader &&
+        obj.pageHeader.data &&
+        Array.isArray(obj.pageHeader.data.items)
+      ) {
+        obj.pageHeader.data.items = obj.pageHeader.data.items.filter(
+          (i) =>
+            i &&
+            ((i.category === "detail" && i.type === "status") ||
+              (i.category === "cell" && i.type === "span")),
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
+      if (
+        obj.loadedInfo &&
+        obj.loadedInfo.serviceMap &&
+        obj.loadedInfo.serviceMap.shareData
+      ) {
+        Object.assign(obj.loadedInfo.serviceMap.shareData, {
+          rp_share_tip: "",
+          rp_alert_scheme: "",
+          rp_passcode: "",
+        });
+      }
+      del(obj, [
+        "popup",
+        "popup_new",
+        "popup_202512",
+        "redpacket",
+        "red_packet",
+        "hongbao",
+        "reward_info",
+        "task",
+        "task_info",
+      ]);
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
+    if (
+      url.includes("/2/statuses/container_detail_comment") ||
+      url.includes("/2/statuses/container_detail_mix")
+    ) {
+      delete obj.tip_msg;
+      if (
+        obj.pageHeader &&
+        obj.pageHeader.data &&
+        Array.isArray(obj.pageHeader.data.items)
+      ) {
+        obj.pageHeader.data.items = obj.pageHeader.data.items.filter(
+          (i) => i && i.category === "detail",
+        );
+      }
+      if (Array.isArray(obj.items)) {
+        obj.items = obj.items.filter((item) => {
+          if (
+            !item ||
+            item.type === "trend" ||
+            item.commentAdType ||
+            item.type === "comment_header_tip"
+          )
+            return false;
+          if (
+            item.category === "card" ||
+            item.category === "wboxcard" ||
+            item.category === "group"
+          )
+            return false;
+          const d = item.data;
+          if (d) {
+            if (
+              !shouldKeepComment(d) ||
+              COMMENT_AD_TYPES.has(d.adType || "") ||
+              d.card_type === 6 ||
+              d.card_type === 236
+            )
+              return false;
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
+        obj.items = obj.items.filter(
+          (item) => item && item.type === "forward" && !isAd(item.data),
+        );
+        if (!isIntl)
+          for (const item of obj.items) if (item.data) cleanMblog(item.data);
+      }
+      return finish();
+    }
+
+    if (
+      url.includes("/2/comments/build_comments") ||
+      url.includes("/2/comments/mix_comments")
+    ) {
+      let changed = !isIntl;
+      if (Array.isArray(obj.datas)) {
+        const origLen = obj.datas.length;
+        obj.datas = obj.datas.filter((item) => {
+          if (
+            !item ||
+            COMMENT_AD_TYPES.has(item.adType || "") ||
+            item.type === 6 ||
+            item.type === 15 ||
+            item.type === 41
+          )
+            return false;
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
+          if (
+            c.itemid === "bottom_mix_activity" ||
+            (c.top && c.top.title === "正在活跃") ||
+            (c.card_type === 200 && c.group)
+          )
+            return false;
+          if (Array.isArray(c.card_group) && c.card_group.length > 0) {
+            const firstId = String(
+              (c.card_group[0] && c.card_group[0].itemid) || "",
+            );
+            if (
+              [
+                "guess_like_title",
+                "cats_top_title",
+                "chaohua_home_readpost_samecity_title",
+              ].includes(firstId)
+            )
+              return false;
+            c.card_group = c.card_group.filter(
+              (n) =>
+                n &&
+                !["chaohua_discovery_banner_1", "bottom_mix_activity"].includes(
+                  String(n.itemid || ""),
+                ),
+            );
+          }
+          return true;
+        });
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/statuses/container_timeline_topic")) {
+      if (obj.loadedInfo) delete obj.loadedInfo.headers;
+      if (obj.header && obj.header.data)
+        delete obj.header.data.follow_guide_info;
+      if (Array.isArray(obj.items)) {
+        obj.items = obj.items.filter((item) => {
+          if (!item || shouldDropMblog(item.data)) return false;
+          if (item.category === "feed" && item.data && !isIntl)
+            cleanMblog(item.data);
+          if (item.category === "group" && Array.isArray(item.items)) {
+            item.items = item.items.filter((sub) => {
+              const sd = (sub && sub.data) || {};
+              const sid = String(sd.itemid || "");
+              const aid = String(
+                (sub && sub.itemExt && sub.itemExt.anchorId) || "",
+              );
+              if (
+                shouldDropMblog(sd) ||
+                sid.includes("banner") ||
+                aid === "chaohua_discovery_banner_1"
+              )
+                return false;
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
+          if (
+            typeof tText === "string" &&
+            /(?:的人也关注|你可能感兴趣|热推)/.test(tText)
+          )
+            return false;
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
+            if (
+              src.title &&
+              typeof src.title.text === "string" &&
+              /(?:为你推荐|热推)/.test(src.title.text)
+            )
+              continue;
+            if (
+              !isIntl &&
+              src.user &&
+              src.user.following === false &&
+              !src.retweeted_status
+            )
+              continue;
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
+          if (Array.isArray(obj.header.data.items))
+            obj.header.data.items = filterDiscoverItems(obj.header.data.items);
+        }
+      }
+      if (obj.channelInfo && Array.isArray(obj.channelInfo.channels)) {
+        obj.channelInfo.channels = obj.channelInfo.channels.filter(
+          (ch) =>
+            ch && ch.key !== "star_product_channel" && ch.title !== "星品",
+        );
+        for (const ch of obj.channelInfo.channels) {
+          if (ch.params && typeof ch.params === "object") {
+            Object.assign(ch.params, {
+              hotSearchPushCard: 0,
+              squaretab_advideo_enable: 0,
+              channel_bigday: 0,
+              is_bigday_info: 0,
+              square_bigday_enable: 0,
+              square_new_bigday_enable: 0,
+            });
+          }
+          if (ch.titleInfo && ch.titleInfo.style)
+            delete ch.titleInfo.style.iconUrl;
+          if (ch.payload) {
+            cleanDiscoverHeaderInfo(ch.payload.loadedInfo);
+            if (ch.payload.moreInfo && ch.payload.moreInfo.params)
+              ch.payload.moreInfo.params.hot_feed_push = 0;
+            if (Array.isArray(ch.payload.items))
+              ch.payload.items = filterDiscoverItems(ch.payload.items);
+          }
+        }
+      }
+      return finish();
+    }
+
+    if (
+      url.includes("/2/search/container_discover") ||
+      url.includes("/2/search/container_timeline")
+    ) {
+      cleanDiscoverHeaderInfo(obj.loadedInfo);
+      if (obj.moreInfo && obj.moreInfo.params)
+        obj.moreInfo.params.hot_feed_push = 0;
+      if (
+        obj.header &&
+        obj.header.data &&
+        Array.isArray(obj.header.data.items)
+      ) {
+        obj.header.data.items = filterDiscoverItems(obj.header.data.items);
+      }
+      if (Array.isArray(obj.items)) obj.items = filterDiscoverItems(obj.items);
+      return finish();
+    }
+
+    if (url.includes("/2/searchall")) {
+      if (obj.header && obj.header.data)
+        del(obj.header.data, ["bg_img", "background_scheme", "background_url"]);
+      if (obj.loadedInfo && obj.loadedInfo.serviceMap)
+        delete obj.loadedInfo.serviceMap.layer;
+      if (obj.footer && obj.footer.data) {
+        del(obj.footer.data, [
+          "bg_lottie",
+          "bg_lottie_dark",
+          "discuss_avatars",
+        ]);
+        if (Array.isArray(obj.footer.data.menus) && args.clean_ai) {
+          obj.footer.data.menus = obj.footer.data.menus.filter(
+            (m) =>
+              m &&
+              !/\d+_ai\./.test(m.pic || "") &&
+              m.button_style !== "search_expand",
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
+    if (
+      url.includes("/2/flowpage") ||
+      url.includes("/2/0flowpage") ||
+      url.includes("/cardlist") ||
+      url.includes("/2/page")
+    ) {
+      cleanCardlistAdOnly(obj);
+      if (Array.isArray(obj.items)) obj.items = filterDiscoverItems(obj.items);
+      return finish();
+    }
+
+    if (
+      url.includes("/2/container/asyn") ||
+      url.includes("/2/container/get_item")
+    ) {
+      if (
+        obj.card_type_name === "超话里的好友" ||
+        /infeed_may_interest_in|infeed_friends_recommend/.test(obj.itemid || "")
+      ) {
+        obj.card_group = [];
+      }
+      if (Array.isArray(obj.items)) {
+        obj.items = obj.items.filter((item) => {
+          if (
+            !item ||
+            item.itemId === null ||
+            /infeed_may_interest_in/.test(item.itemId || "") ||
+            shouldDropMblog(item.data)
+          )
+            return false;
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
+              (btn) =>
+                btn &&
+                btn.mold !== 10 &&
+                !String(btn.scheme || "").includes("videoHome"),
+            );
+          }
+        }
+      }
+      if (obj.channelInfo && Array.isArray(obj.channelInfo.channels)) {
+        obj.channelInfo.channels = obj.channelInfo.channels.filter(
+          (c) =>
+            c &&
+            !String(c.apiPath || "").includes("podcast") &&
+            c.title !== "短剧",
+        );
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/video/detail_frame")) {
+      if (obj.loadedInfo)
+        del(obj.loadedInfo, [
+          "redPacketInfo",
+          "task_info",
+          "reward_info",
+          "popup",
+        ]);
+      del(obj, [
+        "redPacketInfo",
+        "redpacket",
+        "red_packet",
+        "hongbao",
+        "task",
+        "task_info",
+        "reward_info",
+        "popup",
+        "popup_new",
+        "popup_202512",
+        "float_info",
+        "incentive_info",
+      ]);
+      if (
+        obj.pageTitle &&
+        obj.pageTitle.data &&
+        Array.isArray(obj.pageTitle.data.rightButtons)
+      ) {
+        obj.pageTitle.data.rightButtons =
+          obj.pageTitle.data.rightButtons.filter(
+            (btn) =>
+              btn &&
+              btn.mold !== 10 &&
+              !String(btn.scheme || "").includes("videoHome"),
+          );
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
+      if (obj.loadedInfo)
+        del(obj.loadedInfo, [
+          "headers",
+          "redPacketInfo",
+          "task_info",
+          "reward_info",
+          "popup",
+        ]);
+      del(obj, [
+        "redPacketInfo",
+        "redpacket",
+        "red_packet",
+        "hongbao",
+        "task",
+        "task_info",
+        "reward_info",
+        "popup",
+        "popup_new",
+        "popup_202512",
+        "float_info",
+        "incentive_info",
+      ]);
+      if (Array.isArray(obj.items)) obj.items = filterFeedArray(obj.items);
+      if (Array.isArray(obj.statuses))
+        obj.statuses = filterFeedArray(obj.statuses);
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
+      if (obj.header && obj.header.data && obj.header.data.userInfo)
+        delete obj.header.data.userInfo.avatar_extend_info;
+      if (obj.profileSkin) delete obj.profileSkin.data;
+      if (obj.footer && obj.footer.data)
+        cleanToolbarMenus(obj.footer.data.toolbar_menus_new);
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
+            if (
+              (item.itemId || "").includes("INTEREST_PEOPLE") ||
+              item.profile_type_id === "weibo_cardpics"
+            )
+              continue;
+            if (
+              item.items &&
+              item.items[0] &&
+              item.items[0].data &&
+              item.items[0].data.desc === "可能感兴趣的人"
+            )
+              continue;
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
+          if (args.clean_message)
+            return !DM_JUNK_NAMES.has(name) && !DM_JUNK_UIDS.has(uid);
+          return name !== "活动通知" && name !== "闪聊";
+        });
+      }
+      return finish();
+    }
+
+    if (url.includes("/2/messageflow/notice")) {
+      if (Array.isArray(obj.messages)) {
+        obj.messages = obj.messages.filter(
+          (msg) =>
+            msg && !(msg.msg_card && msg.msg_card.ad_tag) && !isTaskMsg(msg),
+        );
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
+        del(
+          item.header,
+          cleanProfile
+            ? ["vipView", "vipCenter", "vipIcon", "social_status"]
+            : ["vipView", "vipCenter", "vipIcon"],
+        );
+        if (Array.isArray(item.items)) {
+          for (const d of item.items) {
+            const m0 =
+              d &&
+              d.itemId === "mainnums_friends" &&
+              d.click &&
+              Array.isArray(d.click.modules) &&
+              d.click.modules[0];
+            if (m0 && typeof m0.scheme === "string") {
+              m0.scheme = m0.scheme.replace(
+                "231093_-_selfrecomm",
+                "231093_-_selffollowed",
+              );
+            }
+          }
+        }
+        out.push(item);
+        continue;
+      }
+
+      if (iid === "100505_-_top8") {
+        if (Array.isArray(item.items)) {
+          if (gridLimit === 4)
+            item.items = item.items.filter(
+              (sub) => sub && TOP4_GRID_IDS.has(sub.itemId),
+            );
+          if (cleanProfile)
+            for (const sub of item.items) if (sub && sub.dot) delete sub.dot;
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
+        (canEdit !== "1" &&
+          (PROFILE_NON_REMOVABLE_DROP.has(iid) ||
+            /^100505_-_(?:meattent|hongbao|hongrenjie|weibonight)/.test(iid) ||
+            (iid === "100505_-_newcreator" && item.type !== "grid")))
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
+      1: 1,
+      32: 1,
+      5: 1,
+      29: 1,
+      8: 0,
+      2: 1,
+      28: 0,
+      6: 1,
+      7: 1,
+      33: 1,
+      3: 1,
+      9: 1,
+      36: 1,
+      35: args.intl_msg_trends ? 1 : 0,
+      25: 0,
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
+    if (
+      reqUrl.includes("a=open_app") &&
+      d &&
+      typeof d === "object" &&
+      !Array.isArray(d)
+    ) {
+      delete d.close_ad_setting;
+      const msgTrendsOn = sw["35"] ? 1 : 0;
+      const anyTrendCard =
+        sw["29"] || sw["8"] || sw["2"] || sw["28"] || sw["6"] || sw["7"]
+          ? 1
+          : 0;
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
+        gray_trends_mode: msgTrendsOn,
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
+            svip_level: 7,
+          },
+        });
+      }
+      if (args.clean_ai) {
+        Object.assign(d, {
+          search_ai_tab_enable: 0,
+          search_ai_tab_scheme: "",
+          detail_top_card_to_ai_disable: 1,
+          detail_top_card_ai_menu_disable: 1,
+        });
+        delete d.ai_search_tips;
+      }
+      return true;
+    }
+
+    if (
+      reqUrl.includes("a=vip") &&
+      !reqUrl.includes("a=vip_") &&
+      d &&
+      typeof d === "object" &&
+      Array.isArray(d.cards)
+    ) {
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
+    if (
+      reqUrl.includes("a=simple") &&
+      d &&
+      typeof d === "object" &&
+      Array.isArray(d.cards)
+    ) {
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
+    if (
+      reqUrl.includes("a=trends") &&
+      d &&
+      typeof d === "object" &&
+      !Array.isArray(d)
+    ) {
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
+        if (Array.isArray(d.order))
+          d.order = d.order.filter((k) => !dropTrendKeys.has(k));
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
+      const dropTypes = args.clean_profile
+        ? new Set(["personal_vip", "personal_wallpaper", "personal_topic"])
+        : new Set(["personal_vip"]);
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
+              it.icon_ext.merry.icon =
+                "https://h5.sinaimg.cn/upload/100/1378/2023/12/08/ic_profile_setting.png";
+            }
+          }
+          return true;
+        });
+        return card.items.length > 0;
+      });
+      return true;
+    }
+
+    if (
+      reqUrl.includes("a=get_user_preference") &&
+      d &&
+      typeof d === "object"
+    ) {
+      if (d.block) d.block.block_keyword_limit = 999;
+      if (d.block_limit)
+        Object.assign(d.block_limit, {
+          keyword_limit: 999,
+          user_limit: 999,
+          topic_limit: 999,
+        });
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
+        ad_cd_interval: 604800,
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
+    if (
+      /[?&]a=[^&]*(?:hot_search|search_cate|hot_cate)/i.test(reqUrl) &&
+      Array.isArray(d)
+    ) {
+      root.data = d.filter((tab) => {
+        if (!tab) return false;
+        const t = String(tab.title || tab.name || tab.category_name || "");
+        if (sw["33"] === 0 && t === "我的") return false;
+        if (sw["3"] === 0 && t.includes("文娱")) return false;
+        if (sw["9"] === 0 && t.includes("同城")) return false;
+        if (sw["36"] === 0 && /^(?:生活|社会|体育|ACG|科技)$/i.test(t))
+          return false;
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
+    if (
+      ch.open_scheme === true ||
+      (typeof ch.scheme === "string" && ch.scheme.length > 0)
+    )
+      return true;
+    if (ch.pageDataType && ch.pageDataType !== "feedStream") return true;
+    const title = String(ch.title || "").trim();
+    if (!title) return true;
+    return /(?:大赏|之夜|盛典|红人节|精选|双11|双12|618|跨年|春晚|新春|红包|福利|活动|买买|种草)/.test(
+      title,
+    );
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
+        settings: { remind: 0 },
+      };
+      if (isV2) {
+        base.pageDataType = "feedStream";
+        base.params = { rec_channel_position: 1 };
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
+        settings: { remind: 0 },
+      };
+      if (isV2) {
+        base.pageDataType = "feedStream";
+        base.params = { rec_channel_position: 2 };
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
+        settings: { remind: 0 },
+      };
+      if (isV2) {
+        base.pageDataType = "feedStream";
+        base.params = { rec_channel_position: 3 };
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
+        if (
+          ch.open_scheme === true ||
+          (typeof ch.scheme === "string" && ch.scheme.length > 0)
+        )
+          continue;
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
+            rec_channel_position: out.length + 1,
+          });
+        }
+        out.push(clone);
+      }
+    }
+    return out.length > 0
+      ? out
+      : myList.filter((ch) => !isForcedEventChannel(ch));
+  }
+
+  function cleanToolbarMenus(tb) {
+    if (!tb || typeof tb !== "object") return;
+    delete tb.lottie_guide;
+    if (tb.servicePopup) delete tb.servicePopup.subData;
+    if (Array.isArray(tb.items)) {
+      tb.items = tb.items.filter(
+        (i) =>
+          i &&
+          i.identifier !== "recommend" &&
+          i.identifier !== "urge" &&
+          !/^reward_/.test(i.identifier || ""),
+      );
+    }
+  }
+
+  function canFilterVote() {
+    return (
+      Boolean(args.block_vote) &&
+      !url.includes("v_f=2") &&
+      !url.includes("history")
+    );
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
+    if (
+      mblog.vote_info &&
+      typeof mblog.vote_info === "object" &&
+      Object.keys(mblog.vote_info).length > 0
+    ) {
+      return true;
+    }
+    if (Array.isArray(mblog.struct)) {
+      for (const st of mblog.struct) {
+        if (
+          st &&
+          (st.type === "vote" || /^231716/.test(String(st.page_id || "")))
+        )
+          return true;
+      }
+    }
+    if (
+      mblog.retweeted_status &&
+      isVotePost(mblog.retweeted_status, (depth || 0) + 1)
+    ) {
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
+    let changed = delDirty(target, [
+      "ad",
+      "advertises",
+      "trends",
+      "headers",
+      "ad_version_2_weibo",
+    ]);
+    if (target.loadedInfo && "headers" in target.loadedInfo) {
+      delete target.loadedInfo.headers;
+      changed = true;
+    }
+    if (Array.isArray(target.statuses)) {
+      const origLen = target.statuses.length;
+      target.statuses = target.statuses.filter((s) => {
+        if (
+          !s ||
+          shouldDropMblog(s) ||
+          (dropGroupStatus && s.category === "group")
+        )
+          return false;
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
+    if (data.is_ad === 1 || data.ad_marked === true || data.is_ad_card === 1)
+      return true;
+    if (
+      data.ad_state === 1 &&
+      !String(data.mark || "").includes("WeiboADNatural") &&
+      !(data.user && data.user.following === true)
+    ) {
+      return true;
+    }
+    if (
+      typeof data.mblogtypename === "string" &&
+      /(?:广告|廣告|热推|熱推|推广)/.test(data.mblogtypename)
+    )
+      return true;
+    if (
+      data.promotion &&
+      ((typeof data.promotion.type === "string" &&
+        data.promotion.type.includes("ad")) ||
+        data.promotion.adtype)
+    )
+      return true;
+    if (
+      data.page_info &&
+      data.page_info.actionlog &&
+      data.page_info.actionlog.source === "ad"
+    )
+      return true;
+    if (
+      data.content_auth_info &&
+      typeof data.content_auth_info.content_auth_title === "string" &&
+      /(?:广告|廣告)/.test(data.content_auth_info.content_auth_title)
+    ) {
+      return true;
+    }
+    return Boolean(
+      data.ads_material_info && data.ads_material_info.is_ads === true,
+    );
+  }
+
+  function isJunkFollowGroup(item) {
+    if (!item || item.category !== "group") return false;
+    if (
+      item.trend_name === "super_topic_recommend_card" ||
+      item.trend_name === "recommend_video_card"
+    )
+      return true;
+    const first =
+      Array.isArray(item.items) && item.items[0] && item.items[0].data;
+    return Boolean(first && first.desc === "可能感兴趣的人");
+  }
+
+  function shouldKeepComment(d) {
+    return Boolean(
+      d &&
+        typeof d === "object" &&
+        !isAd(d) &&
+        !isCommentBotOrOfficialJunk(d.user),
+    );
+  }
+
+  function isCommentBotOrOfficialJunk(user) {
+    if (!user || typeof user !== "object") return false;
+    const nm = String(user.name || user.screen_name || "");
+    if (/^(?:超话社区|微博视频|微博开新年|微博热搜)$/.test(nm)) return true;
+    return Boolean(
+      args.clean_ai &&
+        (/(?:微博智搜|罗伯特)/.test(nm) ||
+          (user.extend && user.extend.ai_type === 1)),
+    );
+  }
+
+  function removeAvatarAndDecor(data) {
+    if (!data || typeof data !== "object") return;
+    del(data, [
+      "block_card_bg",
+      "cardid",
+      "icons",
+      "icons_material",
+      "like_video_animation",
+      "pic_bg_new",
+      "pic_bg_type",
+      "pic_bg_scheme",
+      "pic_bg_biz",
+      "action_button_icon_dic",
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
+          vclub_member: 0,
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
+      "ad_state",
+      "common_struct",
+      "title_source",
+      "screen_name_suffix_new",
+      "semantic_brand_params",
+      "reward_exhibition_type",
+      "reward_scheme",
+      "reward_info",
+    ]);
+    if (mblog.alchemy_params) mblog.alchemy_params.ug_red_envelope = false;
+    if (mblog.extend_info) {
+      del(
+        mblog.extend_info,
+        args.clean_ai
+          ? [
+              "shopwindow_cards",
+              "ad_semantic_brand",
+              "video_summary",
+              "ai_vote_info",
+            ]
+          : ["shopwindow_cards", "ad_semantic_brand"],
+      );
+    }
+    if (args.clean_ai || args.block_vote) delete mblog.ai_vote;
+    if (args.clean_ai) del(mblog, ["bottom_bar_dyna", "voice", "ask_zhisou"]);
+    if (mblog.page_info) delete mblog.page_info.video_limit;
+    if (mblog.video_info) {
+      del(
+        mblog.video_info,
+        args.clean_ai
+          ? [
+              "forward_redpacket_info",
+              "shopping",
+              "float_info",
+              "video_reward",
+              "hot_search_words",
+            ]
+          : [
+              "forward_redpacket_info",
+              "shopping",
+              "float_info",
+              "video_reward",
+            ],
+      );
+    }
+  }
+
+  function cleanDetailExtend(ext) {
+    if (!ext || typeof ext !== "object") return;
+    del(ext, [
+      "bubble_guide_data",
+      "button_extra_info",
+      "display_info",
+      "extend_info",
+      "floating_button",
+      "follow_data",
+      "head_cards",
+      "highlight",
+      "interaction_extra_info",
+      "page_alerts",
+      "reward_info",
+      "reward_scheme",
+      "reward_exhibition_type",
+      "top_cards",
+      "trend",
+      "loyal_fans_guide_info",
+      "hot_page_head_card",
+      "comment_guide_placeholder",
+      "semantic_brand_params",
+      "ad_tag_nature",
+    ]);
+    if (args.clean_ai)
+      del(ext, ["voice", "ai_search_config", "bottom_bar_dyna", "ask_zhisou"]);
+    if (Array.isArray(ext.dynamic_share_items)) {
+      ext.dynamic_share_items = ext.dynamic_share_items.filter(
+        (x) => x && x.text !== "超话",
+      );
+    }
+    Object.assign(ext, {
+      has_common_struct: false,
+      enable_comment_guide: false,
+      forbid_bullet_screens: 1,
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
+    del(
+      c,
+      args.clean_comment
+        ? [
+            "comment_bubble",
+            "comment_bullet_screens_message",
+            "vip_button",
+            "comment_badge",
+            "hot_icon",
+            "title_tag",
+            "comment_tag",
+            "suffix_icons",
+            "mark_type",
+          ]
+        : [
+            "comment_bubble",
+            "comment_bullet_screens_message",
+            "vip_button",
+            "comment_badge",
+          ],
+    );
+    removeAvatarAndDecor(c);
+    if (c.reply_comment) cleanCommentItem(c.reply_comment);
+    if (Array.isArray(c.comments)) {
+      c.comments = c.comments.filter(
+        (sub) => sub && !isCommentBotOrOfficialJunk(sub.user),
+      );
+      for (const sub of c.comments) cleanCommentItem(sub);
+    }
+  }
+
+  function cleanDiscoverHeaderInfo(loadedInfo) {
+    if (!loadedInfo || typeof loadedInfo !== "object") return;
+    Object.assign(loadedInfo, {
+      searchBarContent: [],
+      bigDayMax: 0,
+      is_bigDay: 0,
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
+      if (
+        g.promotion ||
+        iid.includes("is_ad_pos") ||
+        iid.includes("ads_word") ||
+        iid.includes("t:51") ||
+        iid.includes("c_type:51")
+      ) {
+        groups.splice(i, 1);
+      }
+    }
+  }
+
+  function filterDiscoverItems(items) {
+    if (!Array.isArray(items)) return [];
+    const out = [];
+    for (const item of items) {
+      if (!item || item.type === "picCard" || shouldDropMblog(item.data))
+        continue;
+      if (item.data && item.data.mblog && shouldDropMblog(item.data.mblog))
+        continue;
+      if (
+        canFilterVote() &&
+        item.data &&
+        (/^231716/.test(String(item.data.itemid || item.itemId || "")) ||
+          /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(
+            String(item.data.scheme || ""),
+          ))
+      )
+        continue;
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
+      if (
+        args.clean_ai &&
+        (cate === "647" || iid.includes("ai_summary") || ctype === 236)
+      )
+        continue;
+
+      if (cat === "feed") {
+        if (!isIntl) cleanMblog(dt);
+        out.push(item);
+      } else if (cat === "cell") {
+        out.push(item);
+      } else if (cat === "card" || !cat) {
+        if (DISCOVER_DROP_CARDS.has(ctype)) continue;
+        if (ctype === 42 && (dt.is_ads || dt.title_extra_text === "广告"))
+          continue;
+        if (
+          (ctype === 86 && iid === "ads_slide") ||
+          (ctype === 101 && cate === "1114")
+        )
+          continue;
+        if (
+          iid === "finder_window" ||
+          iid === "ads_slide" ||
+          dt.is_ads === true ||
+          dt.title_extra_text === "广告"
+        )
+          continue;
+        if (
+          dt.promotion ||
+          iid.includes("c_type:51") ||
+          iid.includes("is_ad_pos")
+        )
+          continue;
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
+        if (Array.isArray(item.items))
+          item.items = filterDiscoverItems(item.items);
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
+        card.card_type === 217 ||
+        iid === "hot-search-push-notice" ||
+        iid.includes("infeed_weibo_mall") ||
+        iid.includes("ads_word") ||
+        card.promotion ||
+        (card.card_type === 42 && card.title_extra_text === "广告")
+      ) {
+        return false;
+      }
+      if (
+        canFilterVote() &&
+        (/^231716/.test(iid) ||
+          /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(
+            String(card.scheme || ""),
+          ))
+      ) {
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
+          const ext =
+            (g.actionlog &&
+              typeof g.actionlog.ext === "string" &&
+              g.actionlog.ext) ||
+            "";
+          if (g.card_type === 42 && g.title_extra_text === "广告") return false;
+          if (
+            g.promotion ||
+            giid.includes("ads_word") ||
+            giid.includes("t:51") ||
+            ext.includes("ads_word") ||
+            ext.includes("res_from:ads")
+          ) {
+            return false;
+          }
+          if (
+            canFilterVote() &&
+            (/^231716/.test(giid) ||
+              /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(
+                String(g.scheme || ""),
+              ))
+          ) {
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

- Scripts/sources/ddgksf2013/Scripts/dongqiudi.js · 格式化失败，保留原始下载内容
- Scripts/sources/ddgksf2013/Scripts/nicegram_body.js · 格式化失败，保留原始下载内容
- Scripts/sources/test/testA.js · 格式化失败，保留原始下载内容
- Scripts/sources/test/testB.js · 格式化失败，保留原始下载内容

## 统计

目录 15 · 资源 207 · 插件 22 · 脚本 157 · 其他 28
成功 207 · 新增 3 · 更新 2 · 无变化 202
下载失败 0 · 写入失败 0 · 格式化失败 4

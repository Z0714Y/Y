## 更新

- Scripts/mirrors/Hey-sayiwanna/TaobaoFlashPure.sgmodule · 更新成功 · +6 / -6

<details>
<summary>展开差异（+6 / -6）</summary>

```diff
@@ -1,9 +1,9 @@
 #!name=淘宝闪购去广告与界面精简
+#!desc=v8：适配淘宝闪购 12.11 新版（首页、我的页接口和组件全部改名，v7 的规则大多对不上了）：首页金刚区角标、爆品团 / 超抢手卡、信息流广告店和横幅、搜索框热词、下拉二楼引导；我的页闪购会员横幅、超级吃货卡「购卡即享优惠」、商品推荐流与口味档案卡、活动中心；冷启动弹窗卡片预取（app_popup）的本地短路改成只按网址里的 %22 写法匹配（抓包里这条一直没命中）。「去广告设置」入口改到「我的 → 全部功能」第一个。v7：「全部去除」首页顶部按钮后不再出现「登录后查看更多商户」模糊卡片；平台消息去掉「红包助手」。v6：移除模块编辑参数，统一在淘宝闪购「我的 → 更多功能 → 去广告设置」可视化选择首页顶部按钮（默认精简 / 自选顺序 / 全部去除）；修复「全部去除」触发 homepagev1.static 静态容灾导致顶部按钮与首屏广告复活的问题；0ms 本地短路开屏、天降红包广告弹窗 (trigger.respond.v2)、冷启动弹窗模板预取 (carddatarecallfacade)、首页下拉二楼活动、底栏动效与购物车瀑布流；清理首页竞价店与横幅、消息中心推广、商超子底栏「领福利」、天天红包推销及我的页冗余模块。（注：12.1.8 首页左上角「常点」为客户端原生导航栏 ESPMultiTabViewController 写死结构，已从设置页移除无效开关）
-#!desc=v7：「全部去除」首页顶部按钮后不再出现「登录后查看更多商户」模糊卡片；平台消息去掉「红包助手」。v6：移除模块编辑参数，统一在淘宝闪购「我的 → 更多功能 → 去广告设置」可视化选择首页顶部按钮（默认精简 / 自选顺序 / 全部去除）；修复「全部去除」触发 homepagev1.static 静态容灾导致顶部按钮与首屏广告复活的问题；0ms 本地短路开屏、天降红包广告弹窗 (trigger.respond.v2)、冷启动弹窗模板预取 (carddatarecallfacade)、首页下拉二楼活动、底栏动效与购物车瀑布流；清理首页竞价店与横幅、消息中心推广、商超子底栏「领福利」、天天红包推销及我的页冗余模块。（注：12.1.8 首页左上角「常点」为客户端原生导航栏 ESPMultiTabViewController 写死结构，已从设置页移除无效开关）
 #!author=Hey-sayiwanna
 #!category=Surge去广告
+#!date=2026-12-07
+#!version=8
-#!date=2026-12-06
-#!version=7
 
 [Rule]
 # 1. 阻断 QUIC (HTTP/3) 与已纳入 MITM 的核心网关 443 端口非 HTTPS 私有长连接（ACCS/TNET）
@@ -82,7 +82,7 @@
 ^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.eleme\.bootup\.screen\.data\.get\/ data-type=text data="{\"data\":{\"code\":0,\"data\":{\"fields\":{\"cacheStrategy\":1,\"items\":[],\"ext\":{},\"content\":{\"compareThresholdValue\":0}},\"items\":[]},\"message\":\"SUCCESS\"},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
 ^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.eleme\.trigger\.respond(?:\.v\d+)?\/ data-type=text data="{\"data\":{\"code\":\"500\",\"errorName\":\"TRIGGER_DECISION_EMPTY\",\"isSuccess\":false,\"msg\":\"触点供给决策空\"},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
 ^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.eleme\.trigger\.opportunity\.query\/ data-type=text data="{\"data\":{\"code\":\"200\",\"data\":{\"events\":{},\"features\":[],\"opportunities\":[]},\"errorName\":\"SUCCESS\",\"isSuccess\":true,\"msg\":\"请求成功\"},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
+^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.card\.carddatarecallfacade\/.+?%22bizSource%22%3A%22app_popup%22 data-type=text data="{\"data\":{\"data\":{},\"resulFlag\":true,\"resultMsg\":\"SUCCESS\"},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
-^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.card\.carddatarecallfacade\/.+?(?:%22|\")bizSource(?:%22|\")(?:%3A|:)(?:%22|\")app_popup(?:%22|\") data-type=text data="{\"data\":{\"data\":{},\"resulFlag\":true,\"resultMsg\":\"SUCCESS\"},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
 ^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.eleme\.secondfloor\/ data-type=text data="{\"data\":{\"data\":{},\"structure\":{\"root\":[]}},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
 ^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.eleme\.bottomtab\/ data-type=text data="{\"data\":{\"fields\":{},\"userTracks\":{}},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
 ^https?:\/\/(?:[\w-]+\.)?ele\.me\/gw\/mtop\.alsc\.eleme\.cart\.feeds\/ data-type=text data="{\"data\":{\"data\":{},\"structure\":{\"root\":[]}},\"ret\":[\"SUCCESS::调用成功\"],\"v\":\"1.0\"}" status-code=200 header="Content-Type:application/json"
@@ -91,9 +91,9 @@
 
 [Script]
 # 1. 淘宝闪购「我的 → 更多功能 → 去广告设置」本地可视化设置面板（不连服务器，直接读写 Surge 本地存储）
+TaobaoFlashPure-Settings = type=http-request,pattern=^https?:\/\/shopping\.ele\.me\/tbpure\/,requires-body=1,max-size=65536,timeout=8,engine=webview,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TaobaoFlashPure.v8.js,script-update-interval=86400
-TaobaoFlashPure-Settings = type=http-request,pattern=^https?:\/\/shopping\.ele\.me\/tbpure\/,requires-body=1,max-size=65536,timeout=8,engine=webview,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TaobaoFlashPure.v7.js,script-update-interval=86400
 # 2. 核心动态业务接口净化（同时覆盖 homepagev1 与 homepagev1.static 静态容灾通道，无广告页 0 序列化直通）
+TaobaoFlashPure-Core = type=http-response,pattern=^https?:\/\/(?:alsc-config\.ele\.me\/api\/config\/app\/route|ele-jarvis\.oss-cn-shanghai\.aliyuncs\.com\/jarvis-config\/client\/eleme\/expired-exp-config\.json|(?:[\w-]+\.)?ele\.me\/gw\/mtop\.(?:alsc\.(?:eleme\.(?:(?:miniapp\.)?(?:collection\.)?homepagev\d+(?:\.static|\.meishi)?)|personal\.(?:queryminecenter(?:feeds)?|collectminecenterfeeds)|homepage\.kingkong\.querykingkongs|waimai\.(?:victoria|jarvis)\.abtest\.app\.query|trade\.query\.bag|upp\.tbet\.send|notify\.(?:querymisthomecenterbyuserid|msgcenter(?:first|second)pageinfo))|hasee\.pizzaservice\.getresourcesdata|ele\.rights\.(?:page|component)\.recall|trade\.query\.bag))(?:\/|\?|$),requires-body=1,max-size=2097152,timeout=8,engine=jsc,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TaobaoFlashPure.v8.js,script-update-interval=86400
-TaobaoFlashPure-Core = type=http-response,pattern=^https?:\/\/(?:alsc-config\.ele\.me\/api\/config\/app\/route|ele-jarvis\.oss-cn-shanghai\.aliyuncs\.com\/jarvis-config\/client\/eleme\/expired-exp-config\.json|(?:[\w-]+\.)?ele\.me\/gw\/mtop\.(?:alsc\.(?:eleme\.(?:(?:collection\.)?homepagev\d+(?:\.static)?)|personal\.queryminecenter|homepage\.kingkong\.querykingkongs|waimai\.(?:victoria|jarvis)\.abtest\.app\.query|trade\.query\.bag|upp\.tbet\.send|notify\.(?:querymisthomecenterbyuserid|msgcenter(?:first|second)pageinfo))|hasee\.pizzaservice\.getresourcesdata|ele\.rights\.(?:page|component)\.recall|trade\.query\.bag))(?:\/|\?|$),requires-body=1,max-size=2097152,timeout=8,engine=jsc,script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TaobaoFlashPure.v7.js,script-update-interval=86400
 
 [MITM]
 hostname = %APPEND% waimai-guide.ele.me, mtop.ele.me, shopping.ele.me, alsc-buy2.ele.me, trade.ele.me, rsc-api.ele.me, alsc-config.ele.me, ele-jarvis.oss-cn-shanghai.aliyuncs.com, cube.elemecdn.com, fuss10.elemecdn.com, nr-op.elemecdn.com, elemecdn.com, acs.m.taobao.com, guide-acs.m.taobao.com, poplayer.template.alibaba.com
```
</details>
- Scripts/mirrors/Hey-sayiwanna/Txvideoad.ipad.v1.21.js · 更新成功 · +39 / -7

<details>
<summary>展开差异（+39 / -7）</summary>

```diff
@@ -1,12 +1,27 @@
+/* Txvideoad.ipad.v1.21.js（v1.21：删除顶部频道栏里被强推的新剧 / 活动专题标签；原位兼容 Loon 插件对象参数与二进制 Uint8Array 响应，Surge 下行为完全不变） */
-/* Txvideoad.ipad.v1.21.js（v1.21：删除顶部频道栏里被强推的新剧 / 活动专题标签；其余逻辑与 v1.20 相同） */
 (() => {
+  const _normU8 = (u) =>
+    u && u.byteOffset === 0 && u.byteLength === u.buffer.byteLength
+      ? u
+      : new Uint8Array(u);
+  let _done = (o) =>
+    $done(o && o.body instanceof Uint8Array ? { body: _normU8(o.body) } : o);
-  let _done = (o) => $done(o);
   function _holdUntil(name, def, usedKey, fallback) {
     const _now = Date.now();
+    let _hold = def;
+    if (
+      typeof $argument === "object" &&
+      $argument !== null &&
+      name in $argument
+    ) {
+      const _n = Number($argument[name]);
+      if (!Number.isNaN(_n)) _hold = Math.min(6000, _n);
+    } else if (typeof $argument === "string") {
+      const _m = new RegExp("(?:^|&)" + name + "=(\\d{1,5})(?:&|$)").exec(
+        $argument,
+      );
+      if (_m) _hold = Math.min(6000, Number(_m[1]));
+    }
-    const _m = new RegExp("(?:^|&)" + name + "=(\\d{1,5})(?:&|$)").exec(
-      typeof $argument === "string" ? $argument : "",
-    );
-    const _hold = _m ? Math.min(6000, Number(_m[1])) : def;
     if (!(_hold > 0) || typeof setTimeout !== "function") return;
     let _lt = 0,
       _used = "";
@@ -234,7 +249,17 @@
     return;
   }
   const _argRaw = typeof $argument === "string" ? $argument : "";
+  const ENABLE_DROP_MORE =
+    typeof $argument === "object" &&
+    $argument !== null &&
+    "drop_more" in $argument
+      ? !(
+          $argument.drop_more === false ||
+          $argument.drop_more === 0 ||
+          $argument.drop_more === "0" ||
+          $argument.drop_more === "false"
+        )
+      : !/(?:^|&)drop_more=(?:0|false)(?:&|$)/.test(_argRaw);
-  const ENABLE_DROP_MORE = !/(?:^|&)drop_more=(?:0|false)(?:&|$)/.test(_argRaw);
   const AD_ANY = [
     "AdResponseInfo",
     "InnerAdPromotionEventList",
@@ -1520,6 +1545,13 @@
     return concat(parts);
   }
   function ownSplashArg() {
+    if (typeof $argument === "object" && $argument !== null) {
+      return Boolean(
+        $argument.own_splash &&
+        $argument.own_splash !== "0" &&
+        $argument.own_splash !== "false",
+      );
+    }
     return !/(?:^|&)own_splash=(?:0|false)(?:&|$)/.test(
       typeof $argument === "string" ? $argument : "",
     );
```
</details>
- Scripts/mirrors/Hey-sayiwanna/WeiboPure.v20.js · 更新成功 · +82 / -29

<details>
<summary>展开差异（+82 / -29）</summary>

```diff
@@ -1,11 +1,14 @@
 // WeiboPure.v20.js — 微博 & 微博轻享版全合一极速去广告、双端屏蔽投票水帖、60年免溢出防刷新与精简脚本 (Hey-sayiwanna)
+// v20（含 Loon 兼容）：同一份脚本同时兼容 Surge、Loon（WeiboPure.plugin）与 Quantumult X（WeiboPure.qx.conf）：支持 Loon 对象型 $argument 图形参数、$persistentStore 标准持久化与请求阶段本地秒回。Surge 与 QX 行为不变
-// v20：同一份脚本兼容 Quantumult X（WeiboPure.qx.conf）：本地存储走 $prefs，几个需要特定内容的 Map Local 改由请求阶段脚本本地应答；无模块参数时用默认值（可在 QX 存储 WeiboPure_args 自定义）。Surge 下行为不变
 (() => {
   const url =
     (typeof $request !== "undefined" && $request && $request.url) || "";
+  const IS_LOON = typeof $loon !== "undefined";
   const IS_QX =
+    !IS_LOON &&
+    (typeof $task !== "undefined" ||
+      (typeof $prefs !== "undefined" &&
+        typeof $persistentStore === "undefined"));
-    typeof $task !== "undefined" ||
-    (typeof $prefs !== "undefined" && typeof $persistentStore === "undefined");
   const echoLocal = (b) =>
     IS_QX
       ? $done({
@@ -83,7 +86,11 @@
 
   const store =
     typeof $persistentStore !== "undefined"
+      ? {
+          read: (k) => $persistentStore.read(k),
+          write: (v, k) =>
+            $persistentStore.write(v === "" || v == null ? null : String(v), k),
+        }
-      ? $persistentStore
       : typeof $prefs !== "undefined"
         ? {
             read: (k) => $prefs.valueForKey(k),
@@ -94,7 +101,7 @@
           }
         : null;
 
+  // 1. 参数解析（前置轻量解析，兼容 Surge 字符串参数、Loon 对象参数、QX 本地存储及中英文键名）
-  // 1. 参数解析（前置轻量解析，兼容中英文键名与旧版参数）
   const args = {
     default_follow: 1,
     hide_home_hot: 0,
@@ -135,34 +142,80 @@
     轻享消息动态: "intl_msg_trends",
     intl_msg_trends: "intl_msg_trends",
   };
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
-  let argStr = typeof $argument === "string" ? $argument : "";
-  if (!argStr && typeof $prefs !== "undefined") {
-    try {
-      argStr = $prefs.valueForKey("WeiboPure_args") || "";
-    } catch (_) {}
-  }
-  if (argStr.length > 0) {
-    for (const pair of argStr.split("&")) {
-      const eq = pair.indexOf("=");
-      if (eq <= 0) continue;
-      let k = pair.slice(0, eq).trim();
-      let v = pair.slice(eq + 1).trim();
       try {
+        argStr = $prefs.valueForKey("WeiboPure_args") || "";
-        k = decodeURIComponent(k);
       } catch (_) {}
+    }
+    const trimmed = argStr.trim();
+    if (trimmed.startsWith("{") && trimmed.endsWith("}")) {
       try {
+        const parsedObj = JSON.parse(trimmed);
+        if (parsedObj && typeof parsedObj === "object") {
+          for (const k of Object.keys(parsedObj)) applyWbArg(k, parsedObj[k]);
-        v = decodeURIComponent(v);
-      } catch (_) {}
-      const mapped = ARG_MAP[k];
-      if (mapped && v !== "" && !v.startsWith("{{{")) {
-        const n = Number(v);
-        if (mapped === "lock_hot_channels") {
-          args.lock_hot_channels = v;
-        } else if (mapped === "clean_profile") {
-          args.clean_profile = v === "0" || n === 0 ? 0 : 1;
-        } else {
-          args[mapped] = Number.isNaN(n) ? v : n;
         }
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
       }
     }
   }
```
</details>

## 失败

- Scripts/mirrors/ddgksf2013/Scripts/dongqiudi.js · 格式化失败，保留原始下载内容
- Scripts/mirrors/ddgksf2013/Scripts/nicegram_body.js · 格式化失败，保留原始下载内容
- Scripts/mirrors/test/testA.js · 格式化失败，保留原始下载内容
- Scripts/mirrors/test/testB.js · 格式化失败，保留原始下载内容

## 统计

目录 15 · 资源 210 · 插件 22 · 脚本 159 · 其他 29
成功 210 · 新增 0 · 更新 3 · 无变化 207
下载失败 0 · 写入失败 0 · 格式化失败 4

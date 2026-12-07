## 更新

- Scripts/mirrors/Hey-sayiwanna/JDPure.v18.js · 更新成功 · +56 / -18

<details>
<summary>展开差异（+56 / -18）</summary>

```diff
@@ -1,4 +1,5 @@
 // JDPure.v18.js — 京东 16.2+ / 京东外卖 界面精简与去广告脚本 (Hey-sayiwanna)
+// v18（含 Loon 兼容）：新增 Loon 插件（JDPure.plugin）与 Quantumult X 原生兼容：支持 Loon 的对象型 $argument 开关绑定、$loon 平台识别与 $persistentStore.write(null, key) 标准重置删除；Surge 与 Quantumult X 行为不变
 // v18：同一份脚本兼容 Quantumult X（JDPure.qx.conf）：本地存储走 $prefs，设置页 / 本地应答按 QX 的 $done 格式返回；
 //      Surge 里 Map Local 本地应答的几个弹窗 / 角标 / 搜索框推广接口，QX 里改由本脚本按同样内容应答。Surge 下行为不变
 // v17：新增开关「我的页保留钱包」（默认关）：打开后京东「我的」的钱包栏（白条 / 金条 / 银行卡 / 钱包）和京东外卖「我的」的钱包楼层原样保留
@@ -36,12 +37,19 @@
     我的保留钱包: "keep_wallet",
     keep_wallet: "keep_wallet",
   };
+  const IS_LOON = typeof $loon !== "undefined";
   const IS_QX =
+    !IS_LOON &&
+    (typeof $task !== "undefined" ||
+      (typeof $prefs !== "undefined" &&
+        typeof $persistentStore === "undefined"));
-    typeof $task !== "undefined" ||
-    (typeof $prefs !== "undefined" && typeof $persistentStore === "undefined");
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
@@ -51,7 +59,7 @@
                 : $prefs.setValueForKey(String(v), k),
           }
         : null;
+  // 本地应答：Surge / Loon 用 {response:{status:200}}，QX 的 script-echo-response 用 {status:"HTTP/1.1 200 OK"}
-  // 本地应答：Surge 用 {response:{status:200}}，QX 的 script-echo-response 用 {status:"HTTP/1.1 200 OK"}
   const STATUS_TEXT = { 200: "OK", 400: "Bad Request" };
   const echo = (status, headers, b) =>
     IS_QX
@@ -73,19 +81,48 @@
       if (store) store.write(v, k);
     } catch (_) {}
   };
+  const applyArgVal = (rawK, rawV) => {
+    const key = ARG_MAP[rawK];
+    if (!key || rawV === undefined || rawV === null || rawV === "") return;
+    if (typeof rawV === "boolean") {
+      args[key] = rawV ? 1 : 0;
+      return;
+    }
+    const s = String(rawV).trim();
+    if (!s || s.startsWith("{{{")) return;
+    if (s === "true") {
+      args[key] = 1;
+      return;
+    }
+    if (s === "false") {
+      args[key] = 0;
+      return;
+    }
+    args[key] = Number(s) ? 1 : 0;
+  };
+  if (typeof $argument === "object" && $argument !== null) {
+    for (const k of Object.keys($argument)) applyArgVal(k, $argument[k]);
+  } else if (typeof $argument === "string" && $argument) {
+    const trimmed = $argument.trim();
+    if (trimmed.startsWith("{") && trimmed.endsWith("}")) {
-  if (typeof $argument === "string" && $argument) {
-    for (const pair of $argument.split("&")) {
-      const eq = pair.indexOf("=");
-      if (eq <= 0) continue;
-      let k = pair.slice(0, eq).trim(),
-        v = pair.slice(eq + 1).trim();
       try {
+        const parsedArg = JSON.parse(trimmed);
+        if (parsedArg && typeof parsedArg === "object") {
+          for (const k of Object.keys(parsedArg)) applyArgVal(k, parsedArg[k]);
+        }
-        k = decodeURIComponent(k);
-        v = decodeURIComponent(v);
       } catch (_) {}
+    } else {
+      for (const pair of $argument.split("&")) {
+        const eq = pair.indexOf("=");
+        if (eq <= 0) continue;
+        let k = pair.slice(0, eq).trim(),
+          v = pair.slice(eq + 1).trim();
+        try {
+          k = decodeURIComponent(k);
+          v = decodeURIComponent(v);
+        } catch (_) {}
+        applyArgVal(k, v);
+      }
-      const key = ARG_MAP[k];
-      if (key && v !== "" && !v.startsWith("{{{"))
-        args[key] = Number(v) ? 1 : 0;
     }
   }
   const SETTINGS_KEY = "JDPure_settings";
@@ -1269,7 +1306,7 @@
       return reply(200, "application/json", '{"ok":true}');
     }
     if (/\/jdpure\/reset/.test(url)) {
+      writeStore(null, SETTINGS_KEY);
-      writeStore("", SETTINGS_KEY);
       return reply(200, "application/json", '{"ok":true}');
     }
     const data = JSON.stringify({
@@ -1277,6 +1314,7 @@
       cur: args,
       saved: !!saved,
       qx: IS_QX,
+      loon: IS_LOON,
     }).replace(/</g, "\\u003c");
     const html =
       '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover"><title>去广告设置</title><style>' +
@@ -1291,12 +1329,12 @@
       ".bar button{flex:1;height:46px;border:0;border-radius:12px;font-size:16px;font-weight:600;white-space:nowrap}.save{background:var(--acc);color:#fff}.reset{background:var(--card);color:var(--fg)}" +
       ".note{font-size:12px;color:var(--sub);margin:8px 4px}#toast{position:fixed;left:50%;top:40%;transform:translateX(-50%);background:rgba(0,0,0,.8);color:#fff;padding:10px 18px;border-radius:10px;font-size:14px;display:none}" +
       '</style></head><body><div class="note" id="src"></div><div class="card" id="app"></div>' +
+      '<div class="note">其余去广告功能一直开着。保存后把京东划掉重新打开生效；这里的设置优先于 Surge / Loon 里的参数，点「恢复默认」回到模块或插件参数（Quantumult X 没有模块参数，回到默认）。</div>' +
-      '<div class="note">其余去广告功能一直开着。保存后把京东划掉重新打开生效；这里的设置优先于 Surge 里的模块参数，点「恢复默认」回到模块参数（Quantumult X 没有模块参数，回到默认）。</div>' +
       '<div class="bar"><button class="reset" id="reset">恢复默认</button><button class="save" id="save">保存</button></div><div id="toast"></div>' +
       "<script>var D=" +
       data +
       ";var V={};D.items.forEach(function(it){V[it.k]=D.cur[it.k]?1:0});" +
+      'var src=document.getElementById("src");src.textContent=D.saved?"当前用的是这里保存过的设置":(D.qx?"当前用的是默认设置":(D.loon?"当前用的是 Loon 插件参数":"当前用的是 Surge 模块参数"));' +
-      'var src=document.getElementById("src");src.textContent=D.saved?"当前用的是这里保存过的设置":(D.qx?"当前用的是默认设置":"当前用的是 Surge 模块参数");' +
       'var app=document.getElementById("app");D.items.forEach(function(it){var r=document.createElement("div");r.className="row";' +
       'var t=document.createElement("div");t.textContent=it.n;if(it.d){var s=document.createElement("div");s.className="d";s.textContent=it.d;t.appendChild(s)}r.appendChild(t);' +
       'var l=document.createElement("label");l.className="sw";var cb=document.createElement("input");cb.type="checkbox";cb.checked=!!V[it.k];cb.onchange=function(){V[it.k]=cb.checked?1:0};' +
```
</details>
- Scripts/mirrors/Hey-sayiwanna/PDDPure.v3.js · 更新成功 · +60 / -19

<details>
<summary>展开差异（+60 / -19）</summary>

```diff
@@ -1,4 +1,5 @@
 // PDDPure.v3.js — 拼多多去广告与底栏/首页(含长辈版)/个人中心极致精简脚本 (Hey-sayiwanna)
+// v3（含 Loon 兼容）：新增 Loon 插件（PDDPure.plugin）原生兼容：支持 Loon 的对象型 $argument（含布尔开关与中文单选下拉项）及请求阶段本地秒回；Surge 下行为完全不变
 // v3：去掉个人中心底部「优惠券即将过期」红包横幅（personal_banner）；商品页右下角「问一问」AI 按钮可选隐藏（默认保留）；
 //     商品页没有要删的内容时不解析、不重写（大响应更快）；同一份脚本兼容 Quantumult X（PDDPure.qx.conf），Surge 下其余行为不变
 (() => {
@@ -75,29 +76,69 @@
     隐藏商品页问一问: "hide_ai",
     hide_ai: "hide_ai",
   };
+  // Surge 用字符串模块参数；Loon 插件用对象型 $argument（含布尔开关与中文下拉选项）
+  const TOP_OPT_LABELS = {
+    保留文字分类去图标: 2,
+    仅留推荐: 1,
+    保持原样: 0,
+  };
+  const applyPddArg = (rawK, rawV) => {
+    const mapped = ARG_MAP[rawK];
+    if (!mapped || rawV === undefined || rawV === null || rawV === "") return;
+    if (typeof rawV === "boolean") {
+      args[mapped] = rawV ? 1 : 0;
+      return;
+    }
+    const s = String(rawV).trim();
+    if (!s || s.startsWith("{{{")) return;
+    if (s === "true") {
+      args[mapped] = 1;
+      return;
+    }
+    if (s === "false") {
+      args[mapped] = 0;
+      return;
+    }
+    if (
+      mapped === "clean_top_opts" &&
+      Object.prototype.hasOwnProperty.call(TOP_OPT_LABELS, s)
+    ) {
+      args[mapped] = TOP_OPT_LABELS[s];
+      return;
+    }
+    const n = Number(s);
+    args[mapped] = Number.isNaN(n) ? s : n;
+  };
+  if (typeof $argument === "object" && $argument !== null) {
+    for (const k of Object.keys($argument)) applyPddArg(k, $argument[k]);
+  } else {
+    let argStr = typeof $argument === "string" ? $argument : "";
+    if (!argStr && typeof $prefs !== "undefined") {
-  // Surge 用模块参数；Quantumult X 没有模块参数，可在 QX 本地存储 PDDPure_args 里写同样格式（如 隐藏商品页问一问=1），不写就用默认值
-  let argStr = typeof $argument === "string" ? $argument : "";
-  if (!argStr && typeof $prefs !== "undefined") {
-    try {
-      argStr = $prefs.valueForKey("PDDPure_args") || "";
-    } catch (_) {}
-  }
-  if (argStr.length > 0) {
-    for (const pair of argStr.split("&")) {
-      const eq = pair.indexOf("=");
-      if (eq <= 0) continue;
-      let k = pair.slice(0, eq).trim();
-      let v = pair.slice(eq + 1).trim();
       try {
+        argStr = $prefs.valueForKey("PDDPure_args") || "";
-        k = decodeURIComponent(k);
       } catch (_) {}
+    }
+    const trimmed = argStr.trim();
+    if (trimmed.startsWith("{") && trimmed.endsWith("}")) {
       try {
+        const parsedObj = JSON.parse(trimmed);
+        if (parsedObj && typeof parsedObj === "object") {
+          for (const k of Object.keys(parsedObj)) applyPddArg(k, parsedObj[k]);
+        }
-        v = decodeURIComponent(v);
       } catch (_) {}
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
+        applyPddArg(k, v);
-      const mapped = ARG_MAP[k];
-      if (mapped && v !== "" && !v.startsWith("{{{")) {
-        const n = Number(v);
-        args[mapped] = Number.isNaN(n) ? v : n;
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
成功 210 · 新增 0 · 更新 2 · 无变化 208
下载失败 0 · 写入失败 0 · 格式化失败 4

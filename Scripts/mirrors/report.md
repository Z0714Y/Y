## 更新

- Scripts/mirrors/Hey-sayiwanna/JDPure.qx.conf · 更新成功 · +1 / -1

<details>
<summary>展开差异（+1 / -1）</summary>

```diff
@@ -8,7 +8,7 @@
 
 # 一、去广告设置页（本地网页，不连京东服务器；保存要读请求内容，所以单独用 analyze 版）
 ^https?:\/\/pro\.m\.jd\.com\/jdpure\/save url script-analyze-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
+^https?:\/\/pro\.m\.jd\.com\/jdpure\/(?!save) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
-^https?:\/\/pro\.m\.jd\.com\/jdpure\/ url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
 
 # 二、弹窗、引导气泡、底栏角标、直播红包雨气泡、搜索框推广词：本地应答（内容和 Surge 版 Map Local 一样，由脚本给出）
 ^https?:\/\/(?:(?:beta-)?api\.m\.jd\.com|api-ai\.jd\.com)\/client\.action\?(?:.*&)?functionId=(?:queryPagePopWindow|babelGetGuideTips|getWidgetV\d+|stationPullService|pendant|videoRedPacket|hourOrder_entrance_bubble|discoverCorner\w*|bottomNavigationCorner\w*|cornerCarousel|getBubbleInfo|searchBoxWord|cfc_traces)(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/JDPure.v18.js
```
</details>
- Scripts/mirrors/Hey-sayiwanna/JDPure.v18.js · 更新成功 · +150 / -20

<details>
<summary>展开差异（+150 / -20）</summary>

```diff
@@ -1,4 +1,6 @@
 // JDPure.v18.js — 京东 16.2+ / 京东外卖 界面精简与去广告脚本 (Hey-sayiwanna)
+// v18（钱包开关修复）：补齐京东 16.2 新架构三合一钱包楼层（threeInOneFloor_v26 / jdmine_threeInOneFloor_v26）识别与本地楼层缓存关闭；
+//      设置页保存与恢复默认改为 URL 参数 + 请求体双通道（兼容 QX bodyBytes 与 echo-response）并校验读写回显，彻底解决钱包开了关不掉的问题
 // v18（含 Loon 兼容）：新增 Loon 插件（JDPure.plugin）与 Quantumult X 原生兼容：支持 Loon 的对象型 $argument 开关绑定、$loon 平台识别与 $persistentStore.write(null, key) 标准重置删除；Surge 与 Quantumult X 行为不变
 // v18：同一份脚本兼容 Quantumult X（JDPure.qx.conf）：本地存储走 $prefs，设置页 / 本地应答按 QX 的 $done 格式返回；
 //      Surge 里 Map Local 本地应答的几个弹窗 / 角标 / 搜索框推广接口，QX 里改由本脚本按同样内容应答。Surge 下行为不变
@@ -53,10 +55,19 @@
       : typeof $prefs !== "undefined"
         ? {
             read: (k) => $prefs.valueForKey(k),
+            write: (v, k) => {
+              if (v === "" || v == null) {
+                try {
+                  $prefs.setValueForKey("", k);
+                } catch (_) {}
+                try {
+                  return $prefs.removeValueForKey(k);
+                } catch (_) {
+                  return true;
+                }
+              }
+              return $prefs.setValueForKey(String(v), k);
+            },
-            write: (v, k) =>
-              v === "" || v == null
-                ? $prefs.removeValueForKey(k)
-                : $prefs.setValueForKey(String(v), k),
           }
         : null;
   // 本地应答：Surge / Loon 用 {response:{status:200}}，QX 的 script-echo-response 用 {status:"HTTP/1.1 200 OK"}
@@ -427,6 +438,23 @@
     if (cc && cc.value && typeof cc.value === "object") cc.value["101"] = "0";
     if (d.JDMyJd && d.JDMyJd.recommendPreloadSwitchV15110)
       d.JDMyJd.recommendPreloadSwitchV15110.value = "0";
+    const ptn = d.JDPersonalTN;
+    if (ptn && ptn.TNOtherFloorPerfOptKeys) {
+      if (typeof ptn.TNOtherFloorPerfOptKeys === "object")
+        ptn.TNOtherFloorPerfOptKeys.threeInOneFloorCacheOpt = "0";
+      else if (
+        typeof ptn.TNOtherFloorPerfOptKeys === "string" &&
+        ptn.TNOtherFloorPerfOptKeys.includes("threeInOneFloorCacheOpt")
+      ) {
+        try {
+          const o = JSON.parse(ptn.TNOtherFloorPerfOptKeys);
+          if (o && typeof o === "object") {
+            o.threeInOneFloorCacheOpt = "0";
+            ptn.TNOtherFloorPerfOptKeys = JSON.stringify(o);
+          }
+        } catch (_) {}
+      }
+    }
     const msg = d.JDMessage;
     if (msg && msg.socketmonitor) {
       msg.socketmonitor.isSocketEstablishedAhead = 0;
@@ -855,9 +883,19 @@
       "loanFloor",
       "financeFloor",
       "actionTNFloor",
+    ]);
+    const WALLET_FLOORS = new Set([
       "simpleCardFloorTN",
+      "simpleCardFloor_v26",
+      "threeInOneFloor",
+      "threeInOneFloor_v26",
+      "jdmine_threeInOneFloor_v26",
+      "newWalletIdFloor",
+      "walletFloor",
+      "walletFloor_v26",
     ]);
+    const WALLET_TPL_RE = /(?:threeInOneFloor|simpleCardFloor|walletFloor)/i;
+    const hideWallet = !args.keep_wallet;
-    if (args.keep_wallet) DROP.delete("simpleCardFloorTN");
     const POP = [
       "commonPopup",
       "commonPopup_dynamic",
@@ -893,8 +931,22 @@
       "newsInfo",
       "concisePlusInfo",
     ];
+    if (hideWallet) TN.push("walletList");
-    if (!args.keep_wallet) TN.push("walletList");
     let ch = false;
+    const isWalletFloor = (f) => {
+      const mid = String(f.mId || ""),
+        rid = String(f.refId || "");
+      if (WALLET_FLOORS.has(mid) || WALLET_FLOORS.has(rid)) return true;
+      const tc = (f.data && f.data.tnConfig) || f.tnConfig;
+      if (
+        tc &&
+        typeof tc === "object" &&
+        (WALLET_TPL_RE.test(String(tc.templateId || "")) ||
+          WALLET_TPL_RE.test(String(tc.url || "")))
+      )
+        return true;
+      return false;
+    };
     const clean = (floors) => {
       if (!Array.isArray(floors)) return floors;
       const out = [];
@@ -904,6 +956,10 @@
           ch = true;
           continue;
         }
+        if (hideWallet && isWalletFloor(f)) {
+          ch = true;
+          continue;
+        }
         const d = f.data;
         if (d && typeof d === "object") {
           if (del(d, POP)) ch = true;
@@ -926,6 +982,11 @@
           const td = d.tnData;
           if (td && typeof td === "object") {
             if (del(td, TN)) ch = true;
+            if (
+              hideWallet &&
+              filt(td, "nodes", (n) => !(n && Array.isArray(n.walletList)))
+            )
+              ch = true;
             // v11：资产栏里的「秒送」券入口
             if (
               filt(
@@ -1225,10 +1286,16 @@
     if (!Array.isArray(obj.floors)) return false;
     // v12：「每日赚钱 · 超级月卡 · 领券中心 · 亲密卡 · 签到领券」那一排 = newIconfloorTN
     const keepWallet = !!args.keep_wallet;
+    const isWmWallet = (f) =>
+      f.mId === "newWalletIdFloor" ||
+      f.refId === "newWalletIdFloor" ||
+      /walletFloor|threeInOneFloor|simpleCardFloor/i.test(
+        String((f.data && f.data.tnConfig && f.data.tnConfig.templateId) || ""),
+      );
     obj.floors = obj.floors.filter(
       (f) =>
         f &&
+        (keepWallet || !isWmWallet(f)) &&
-        (keepWallet || f.mId !== "newWalletIdFloor") &&
         f.mId !== "recommendfloor" &&
         f.refId !== "newIconfloorTN",
     );
@@ -1289,23 +1356,86 @@
         d: "白条、金条、银行卡、钱包那一栏，京东和京东外卖都算",
       },
     ];
-    const method = String(($request && $request.method) || "GET").toUpperCase();
     const reply = (status, type, b) =>
+      echo(
+        status,
+        {
+          "Content-Type": type,
+          "Cache-Control": "no-store, no-cache, must-revalidate",
+        },
+        b,
+      );
+    const readReqJson = () => {
+      if (!$request) return null;
+      let raw = typeof $request.body === "string" ? $request.body : "";
+      if (!raw && $request.bodyBytes) {
+        try {
+          const u8 =
+            $request.bodyBytes instanceof Uint8Array
+              ? $request.bodyBytes
+              : new Uint8Array($request.bodyBytes);
+          if (typeof TextDecoder !== "undefined")
+            raw = new TextDecoder("utf-8").decode(u8);
+          else {
+            let s = "";
+            for (let i = 0; i < u8.length; i++) s += String.fromCharCode(u8[i]);
+            raw = decodeURIComponent(escape(s));
+          }
+        } catch (_) {
+          raw = "";
+        }
+      }
+      if (!raw) return null;
-      echo(status, { "Content-Type": type, "Cache-Control": "no-store" }, b);
-    if (/\/jdpure\/save/.test(url) && method === "POST") {
-      let inc;
       try {
+        const o = JSON.parse(raw);
+        return o && typeof o === "object" ? o : null;
-        inc = JSON.parse(($request && $request.body) || "{}");
       } catch (_) {
+        return null;
+      }
+    };
+    if (/\/jdpure\/save(?:\?|$)/.test(url)) {
+      const inc = readReqJson() || {};
+      const qIdx = url.indexOf("?");
+      if (qIdx >= 0) {
+        for (const pair of url.slice(qIdx + 1).split("&")) {
+          const eq = pair.indexOf("=");
+          if (eq <= 0) continue;
+          let k = pair.slice(0, eq),
+            v = pair.slice(eq + 1);
+          try {
+            k = decodeURIComponent(k);
+            v = decodeURIComponent(v);
+          } catch (_) {}
+          if (k && v !== "") inc[k] = Number(v) ? 1 : 0;
+        }
-        return reply(400, "application/json", '{"ok":false}');
       }
       const clean = {};
       for (const it of ITEMS)
         if (it.k in inc) clean[it.k] = Number(inc[it.k]) ? 1 : 0;
+      if (!Object.keys(clean).length)
+        return reply(400, "application/json", '{"ok":false}');
+      const payload = JSON.stringify(clean);
+      writeStore(payload, SETTINGS_KEY);
+      let ok = true;
+      if (store) {
+        try {
+          const check = JSON.parse(readStore(SETTINGS_KEY) || "null");
+          ok =
+            !!check &&
+            ITEMS.every(
+              (it) => !(it.k in clean) || Number(check[it.k]) === clean[it.k],
+            );
+        } catch (_) {
+          ok = false;
+        }
+      }
+      return reply(
+        ok ? 200 : 400,
+        "application/json",
+        JSON.stringify({ ok, cur: clean }),
+      );
-      writeStore(JSON.stringify(clean), SETTINGS_KEY);
-      return reply(200, "application/json", '{"ok":true}');
     }
+    if (/\/jdpure\/reset(?:\?|$)/.test(url)) {
-    if (/\/jdpure\/reset/.test(url)) {
       writeStore(null, SETTINGS_KEY);
       return reply(200, "application/json", '{"ok":true}');
     }
@@ -1333,15 +1463,15 @@
       '<div class="bar"><button class="reset" id="reset">恢复默认</button><button class="save" id="save">保存</button></div><div id="toast"></div>' +
       "<script>var D=" +
       data +
+      ";var V={};var CBS={};D.items.forEach(function(it){V[it.k]=D.cur[it.k]?1:0});" +
-      ";var V={};D.items.forEach(function(it){V[it.k]=D.cur[it.k]?1:0});" +
       'var src=document.getElementById("src");src.textContent=D.saved?"当前用的是这里保存过的设置":(D.qx?"当前用的是默认设置":(D.loon?"当前用的是 Loon 插件参数":"当前用的是 Surge 模块参数"));' +
       'var app=document.getElementById("app");D.items.forEach(function(it){var r=document.createElement("div");r.className="row";' +
       'var t=document.createElement("div");t.textContent=it.n;if(it.d){var s=document.createElement("div");s.className="d";s.textContent=it.d;t.appendChild(s)}r.appendChild(t);' +
+      'var l=document.createElement("label");l.className="sw";var cb=document.createElement("input");cb.type="checkbox";cb.checked=!!V[it.k];CBS[it.k]=cb;cb.onchange=function(){V[it.k]=cb.checked?1:0};' +
-      'var l=document.createElement("label");l.className="sw";var cb=document.createElement("input");cb.type="checkbox";cb.checked=!!V[it.k];cb.onchange=function(){V[it.k]=cb.checked?1:0};' +
       'l.appendChild(cb);l.appendChild(document.createElement("i"));r.appendChild(l);app.appendChild(r)});' +
       'function toast(m){var t=document.getElementById("toast");t.textContent=m;t.style.display="block";setTimeout(function(){t.style.display="none"},1600)}' +
+      'document.getElementById("save").onclick=function(){D.items.forEach(function(it){if(CBS[it.k])V[it.k]=CBS[it.k].checked?1:0});var qs=D.items.map(function(it){return encodeURIComponent(it.k)+"="+(V[it.k]?1:0)}).join("&")+"&_t="+Date.now();fetch("/jdpure/save?"+qs,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(V)}).then(function(r){return r.json()}).then(function(j){if(j&&j.ok){if(j.cur)D.items.forEach(function(it){if(it.k in j.cur){V[it.k]=j.cur[it.k]?1:0;if(CBS[it.k])CBS[it.k].checked=!!V[it.k]}});toast("已保存，重开京东生效");src.textContent="当前用的是这里保存过的设置"}else{toast("保存失败")}}).catch(function(){toast("保存失败：代理软件没接住请求")})};' +
+      'var armed=0;document.getElementById("reset").onclick=function(){var b=this;if(!armed){armed=1;b.textContent="再点一次确认";setTimeout(function(){armed=0;b.textContent="恢复默认"},2500);return}fetch("/jdpure/reset?_t="+Date.now()).then(function(r){return r.json()}).then(function(j){if(j&&j.ok){toast("已恢复默认，重开京东生效");setTimeout(function(){location.replace("/jdpure/settings?_t="+Date.now())},700)}else{toast("恢复默认失败")}}).catch(function(){toast("恢复默认失败：代理软件没接住请求")})};' +
-      'document.getElementById("save").onclick=function(){fetch("/jdpure/save",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(V)}).then(function(r){return r.json()}).then(function(j){toast(j.ok?"已保存，重开京东生效":"保存失败");if(j.ok)src.textContent="当前用的是这里保存过的设置"}).catch(function(){toast("保存失败：代理软件没接住请求")})};' +
-      'var armed=0;document.getElementById("reset").onclick=function(){var b=this;if(!armed){armed=1;b.textContent="再点一次确认";setTimeout(function(){armed=0;b.textContent="恢复默认"},2500);return}fetch("/jdpure/reset",{method:"POST"}).then(function(){toast("已恢复默认");setTimeout(function(){location.reload()},900)})};' +
       "</script></body></html>";
     return reply(200, "text/html; charset=utf-8", html);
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

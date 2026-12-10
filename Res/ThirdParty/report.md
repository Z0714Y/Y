## 更新

- 处理 Res/ThirdParty/parsed/Hey-sayiwanna/JDPure.v18.js · 更新成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -22,41 +22,93 @@
 // 整个脚本包在 try 里：任何意外都直接放行原响应，绝不让 Surge 干等到超时（那样 App 会卡住）
 function jdpure() {
   const url = ($request && $request.url) || "";
-  const ua = (() => { const h = ($request && $request.headers) || {}; for (const k of Object.keys(h)) if (k.toLowerCase() === "user-agent") return String(h[k]); return ""; })();
+  const ua = (() => {
+    const h = ($request && $request.headers) || {};
+    for (const k of Object.keys(h))
+      if (k.toLowerCase() === "user-agent") return String(h[k]);
+    return "";
+  })();
 
   // 1. 开关：Surge 参数 → 京东「设置 → 去广告设置」里保存的值（优先）
   const args = { top_keep_tejia: 1, top_keep_new: 0, keep_wallet: 0 };
-  const ARG_MAP = { "顶栏保留特价": "top_keep_tejia", "顶栏保留新品": "top_keep_new", top_keep_tejia: "top_keep_tejia", top_keep_new: "top_keep_new", "我的保留钱包": "keep_wallet", keep_wallet: "keep_wallet" };
+  const ARG_MAP = {
+    顶栏保留特价: "top_keep_tejia",
+    顶栏保留新品: "top_keep_new",
+    top_keep_tejia: "top_keep_tejia",
+    top_keep_new: "top_keep_new",
+    我的保留钱包: "keep_wallet",
+    keep_wallet: "keep_wallet",
+  };
   const IS_LOON = typeof $loon !== "undefined";
-  const IS_QX = !IS_LOON && (typeof $task !== "undefined" || (typeof $prefs !== "undefined" && typeof $persistentStore === "undefined"));
-  const store = typeof $persistentStore !== "undefined" ? {
-    read: (k) => $persistentStore.read(k),
-    write: (v, k) => $persistentStore.write(v === "" || v == null ? null : String(v), k)
-  } : typeof $prefs !== "undefined" ? {
-    read: (k) => $prefs.valueForKey(k),
-    write: (v, k) => {
-      if (v === "" || v == null) {
-        try { $prefs.setValueForKey("", k); } catch (_) {}
-        try { return $prefs.removeValueForKey(k); } catch (_) { return true; }
-      }
-      return $prefs.setValueForKey(String(v), k);
-    }
-  } : null;
+  const IS_QX =
+    !IS_LOON &&
+    (typeof $task !== "undefined" ||
+      (typeof $prefs !== "undefined" &&
+        typeof $persistentStore === "undefined"));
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
+          }
+        : null;
   // 本地应答：Surge / Loon 用 {response:{status:200}}，QX 的 script-echo-response 用 {status:"HTTP/1.1 200 OK"}
   const STATUS_TEXT = { 200: "OK", 400: "Bad Request" };
-  const echo = (status, headers, b) => IS_QX
-    ? $done({ status: "HTTP/1.1 " + status + " " + (STATUS_TEXT[status] || "OK"), headers, body: b })
-    : $done({ response: { status, headers, body: b } });
-  const readStore = (k) => { try { return store ? store.read(k) : null; } catch (_) { return null; } };
-  const writeStore = (v, k) => { try { if (store) store.write(v, k); } catch (_) {} };
+  const echo = (status, headers, b) =>
+    IS_QX
+      ? $done({
+          status: "HTTP/1.1 " + status + " " + (STATUS_TEXT[status] || "OK"),
+          headers,
+          body: b,
+        })
+      : $done({ response: { status, headers, body: b } });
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
   const applyArgVal = (rawK, rawV) => {
     const key = ARG_MAP[rawK];
     if (!key || rawV === undefined || rawV === null || rawV === "") return;
-    if (typeof rawV === "boolean") { args[key] = rawV ? 1 : 0; return; }
+    if (typeof rawV === "boolean") {
+      args[key] = rawV ? 1 : 0;
+      return;
+    }
     const s = String(rawV).trim();
     if (!s || s.startsWith("{{{")) return;
-    if (s === "true") { args[key] = 1; return; }
-    if (s === "false") { args[key] = 0; return; }
+    if (s === "true") {
+      args[key] = 1;
+      return;
+    }
+    if (s === "false") {
+      args[key] = 0;
+      return;
+    }
     args[key] = Number(s) ? 1 : 0;
   };
   if (typeof $argument === "object" && $argument !== null) {
@@ -74,65 +126,117 @@
       for (const pair of $argument.split("&")) {
         const eq = pair.indexOf("=");
         if (eq <= 0) continue;
-        let k = pair.slice(0, eq).trim(), v = pair.slice(eq + 1).trim();
-        try { k = decodeURIComponent(k); v = decodeURIComponent(v); } catch (_) {}
+        let k = pair.slice(0, eq).trim(),
+          v = pair.slice(eq + 1).trim();
+        try {
+          k = decodeURIComponent(k);
+          v = decodeURIComponent(v);
+        } catch (_) {}
         applyArgVal(k, v);
       }
     }
   }
   const SETTINGS_KEY = "JDPure_settings";
   let saved = null;
-  try { const raw = readStore(SETTINGS_KEY); if (raw) saved = JSON.parse(raw); } catch (_) { saved = null; }
-  if (saved && typeof saved === "object") for (const k of Object.keys(args)) if (k in saved) args[k] = Number(saved[k]) ? 1 : 0;
+  try {
+    const raw = readStore(SETTINGS_KEY);
+    if (raw) saved = JSON.parse(raw);
+  } catch (_) {
+    saved = null;
+  }
+  if (saved && typeof saved === "object")
+    for (const k of Object.keys(args))
+      if (k in saved) args[k] = Number(saved[k]) ? 1 : 0;
 
   // 2. 请求阶段：本地设置页；以及（QX 用）Surge 里由 Map Local 本地应答的几个接口
   if (typeof $response === "undefined") {
-    if (/^https?:\/\/pro\.m\.jd\.com\/jdpure\//.test(url)) return settingsPage();
+    if (/^https?:\/\/pro\.m\.jd\.com\/jdpure\//.test(url))
+      return settingsPage();
     const lm = url.match(/[?&]functionId=([^&#]+)/);
     const lfid = lm ? lm[1] : "";
     const LOCAL = [
-      [/^(?:queryPagePopWindow|babelGetGuideTips|getWidgetV\d+|stationPullService|pendant|videoRedPacket|hourOrder_entrance_bubble|discoverCorner\w*|bottomNavigationCorner\w*)$/, '{"code":"0","subCode":"0","isShow":"0","msg":"success","result":{},"success":true}'],
-      [/^cornerCarousel$/, '{"code":"0","bizCode":"0","message":"success","data":{"cornerInfoList":[]}}'],
+      [
+        /^(?:queryPagePopWindow|babelGetGuideTips|getWidgetV\d+|stationPullService|pendant|videoRedPacket|hourOrder_entrance_bubble|discoverCorner\w*|bottomNavigationCorner\w*)$/,
+        '{"code":"0","subCode":"0","isShow":"0","msg":"success","result":{},"success":true}',
+      ],
+      [
+        /^cornerCarousel$/,
+        '{"code":"0","bizCode":"0","message":"success","data":{"cornerInfoList":[]}}',
+      ],
       [/^getBubbleInfo$/, '{"code":"0","result":[]}'],
       [/^searchBoxWord$/, '{"code":"0","data":[],"list":[]}'],
       [/^search_recommendRanking$/, '{"code":"0","result":[]}'],
-      [/^cfc_traces$/, '{"result":"请求成功","resultCode":"1"}']
+      [/^cfc_traces$/, '{"result":"请求成功","resultCode":"1"}'],
     ];
-    for (const [re, b] of LOCAL) if (re.test(lfid)) return echo(200, { "Content-Type": "application/json" }, b);
+    for (const [re, b] of LOCAL)
+      if (re.test(lfid))
+        return echo(200, { "Content-Type": "application/json" }, b);
     return $done({});
   }
-  const body = $response && typeof $response.body === "string" ? $response.body : "";
+  const body =
+    $response && typeof $response.body === "string" ? $response.body : "";
   if (body.length < 10) return $done({});
 
   // 3. H5 活动页（秒送「购物」页 / 新品页）
-  if (/\/mall\/active\/(?:3qiRpDyYgnnYFbuzuTatBgbKdtFr|3ejBfFZtaQMQ4RYpBxHekmm9vyrs)\//.test(url)) return h5Page();
+  if (
+    /\/mall\/active\/(?:3qiRpDyYgnnYFbuzuTatBgbKdtFr|3ejBfFZtaQMQ4RYpBxHekmm9vyrs)\//.test(
+      url,
+    )
+  )
+    return h5Page();
 
   const m = url.match(/[?&]functionId=([^&#]+)/);
   let fid = m ? m[1] : "";
-  try { fid = decodeURIComponent(fid); } catch (_) {}
+  try {
+    fid = decodeURIComponent(fid);
+  } catch (_) {}
   // 商品详情（约 200 KB，下单主流程）不整包解析再生成，只把「BottomTipBar」这一段原样剪掉，其余一个字节都不动
   if (fid === "wareBusiness") {
     const cut = cutKey(body, "BottomTipBar");
     return $done(cut === body ? {} : { body: cut });
   }
   const H = handlers();
-  const handler = (Object.prototype.hasOwnProperty.call(H, fid) && H[fid]) || (/^uniformRecommend/.test(fid) ? recommend : /^hours_feeds_\d+$/.test(fid) ? hoursFeeds : /^queryMessages/.test(fid) ? queryMessages : /^(?:payFinish|getPayFinish)\w*$/.test(fid) ? payFinish : /^(?:dp|dianping)/.test(fid) ? dianping : null);
+  const handler =
+    (Object.prototype.hasOwnProperty.call(H, fid) && H[fid]) ||
+    (/^uniformRecommend/.test(fid)
+      ? recommend
+      : /^hours_feeds_\d+$/.test(fid)
+        ? hoursFeeds
+        : /^queryMessages/.test(fid)
+          ? queryMessages
+          : /^(?:payFinish|getPayFinish)\w*$/.test(fid)
+            ? payFinish
+            : /^(?:dp|dianping)/.test(fid)
+              ? dianping
+              : null);
   if (!handler) return $done({});
   // 大响应先看一眼有没有要改的东西，没有就不解析
   const NEED = {
     queryWechatDomainActivity_jsf: /bubbleTextContent/,
     hotSearchTerms: /"rankName"/,
-    hours_feeds_page: /CMS_Banner|Retail_Hot_Products/
+    hours_feeds_page: /CMS_Banner|Retail_Hot_Products/,
   };
-  const need = NEED[fid] || (/^hours_feeds_\d+$/.test(fid) ? /Operation_Tags|HotProductFloor|CMS_Banner|Retail_Hot_Products|"floorStyle":"?92\b/ : null);
+  const need =
+    NEED[fid] ||
+    (/^hours_feeds_\d+$/.test(fid)
+      ? /Operation_Tags|HotProductFloor|CMS_Banner|Retail_Hot_Products|"floorStyle":"?92\b/
+      : null);
   if (need && !need.test(body)) return $done({});
   const c = body.charAt(0) === "{" ? "{" : body.trimStart().charAt(0);
   if (c !== "{") return $done({});
   let obj;
-  try { obj = JSON.parse(body); } catch (_) { return $done({}); }
+  try {
+    obj = JSON.parse(body);
+  } catch (_) {
+    return $done({});
+  }
   if (!obj || typeof obj !== "object") return $done({});
   let changed = false;
-  try { changed = handler(obj) === true; } catch (_) { changed = false; }
+  try {
+    changed = handler(obj) === true;
+  } catch (_) {
+    changed = false;
+  }
   return $done(changed ? { body: JSON.stringify(obj) } : {});
 
   // ───────────────────────── H5 页 ─────────────────────────
@@ -153,50 +257,104 @@
       const semi = raw.endsWith(";");
       if (semi) raw = raw.slice(0, -1);
       let d = null;
-      try { d = JSON.parse(raw); } catch (_) { d = null; }
+      try {
+        d = JSON.parse(raw);
+      } catch (_) {
+        d = null;
+      }
       const ad = d && d.activityData;
       if (ad && Array.isArray(ad.floorList)) {
         if (!shop) {
-          const isFeed = (f) => f && f.providerData && Array.isArray(f.providerData.tabList);
+          const isFeed = (f) =>
+            f && f.providerData && Array.isArray(f.providerData.tabList);
           const feed = ad.floorList.find(isFeed);
           if (feed) {
             // 页面里已有的楼层 + 分页名单里往下滑才加载的楼层，除了商品流全藏
             const ids = new Set();
-            for (const f of ad.floorList) if (f && f !== feed && f.moduleId != null) ids.add(String(f.moduleId));
-            try { for (const g of JSON.parse(ad.paginationFlrs || "[]")) if (Array.isArray(g)) for (const id of g) ids.add(String(id)); } catch (_) {}
+            for (const f of ad.floorList)
+              if (f && f !== feed && f.moduleId != null)
+                ids.add(String(f.moduleId));
+            try {
+              for (const g of JSON.parse(ad.paginationFlrs || "[]"))
+                if (Array.isArray(g)) for (const id of g) ids.add(String(id));
+            } catch (_) {}
             ids.delete(String(feed.moduleId));
-            for (const id of ids) if (/^\d+$/.test(id)) hide.push(".module_" + id);
+            for (const id of ids)
+              if (/^\d+$/.test(id)) hide.push(".module_" + id);
           }
         }
         const isFloat = (f) => f && f.template === "floatLayer";
-        if (ad.floorList.some(isFloat) || (Array.isArray(ad.floatLayerList) && ad.floatLayerList.length)) {
+        if (
+          ad.floorList.some(isFloat) ||
+          (Array.isArray(ad.floatLayerList) && ad.floatLayerList.length)
+        ) {
           ad.floorList = ad.floorList.filter((f) => !isFloat(f));
-          if (Array.isArray(ad.orderedFloorList)) ad.orderedFloorList = ad.orderedFloorList.filter((f) => !isFloat(f));
+          if (Array.isArray(ad.orderedFloorList))
+            ad.orderedFloorList = ad.orderedFloorList.filter(
+              (f) => !isFloat(f),
+            );
           ad.floatLayerList = [];
           if ("haveFloatLayer" in ad) ad.haveFloatLayer = false;
           // 写回同一行；</ 和 U+2028/2029 要转义，不然会截断页面里的 <script>
-          const json = JSON.stringify(d).replace(/<\//g, "<\\/").replace(/\u2028/g, "\\u2028").replace(/\u2029/g, "\\u2029");
+          const json = JSON.stringify(d)
+            .replace(/<\//g, "<\\/")
+            .replace(/\u2028/g, "\\u2028")
+            .replace(/\u2029/g, "\\u2029");
           out = body.slice(0, a) + json + (semi ? ";" : "") + body.slice(b);
         }
       }
     }
     const i = out.indexOf("</head>");
-    if (hide.length && i > 0) out = out.slice(0, i) + '<style id="jdpure-h5">' + hide.join(",") + "{display:none!important}</style>" + out.slice(i);
+    if (hide.length && i > 0)
+      out =
+        out.slice(0, i) +
+        '<style id="jdpure-h5">' +
+        hide.join(",") +
+        "{display:none!important}</style>" +
+        out.slice(i);
     return $done(out === body ? {} : { body: out });
   }
 
   // ───────────────────────── 工具 ─────────────────────────
   function isAd(it) {
     if (!it || typeof it !== "object") return false;
-    if (it.isAd === 1 || it.isAd === true || it.isAd === "1" || it.adFlag === 1 || it.adFlag === true || it.adFlag === "1") return true;
+    if (
+      it.isAd === 1 ||
+      it.isAd === true ||
+      it.isAd === "1" ||
+      it.adFlag === 1 ||
+      it.adFlag === true ||
+      it.adFlag === "1"
+    )
+      return true;
     if (it.ad_info || it.advertInfo || it.adInfo || it.adSource) return true;
-    if (typeof it.clickUrl === "string" && /(?:jzt|img-x|c-nfa|cm|bdsp(?:-x)?|dsp-x)\.jd\.com|ad\.3\.cn/i.test(it.clickUrl)) return true;
-    return /^(?:recommend_surveyPositive|recommend_surveyProfile|recommend_JDUR_interactive|recommend_ad_\w+)$/i.test(String(it.templateId || it.mId || it.refId || it.floorType || it.moduleId || ""));
+    if (
+      typeof it.clickUrl === "string" &&
+      /(?:jzt|img-x|c-nfa|cm|bdsp(?:-x)?|dsp-x)\.jd\.com|ad\.3\.cn/i.test(
+        it.clickUrl,
+      )
+    )
+      return true;
+    return /^(?:recommend_surveyPositive|recommend_surveyProfile|recommend_JDUR_interactive|recommend_ad_\w+)$/i.test(
+      String(
+        it.templateId ||
+          it.mId ||
+          it.refId ||
+          it.floorType ||
+          it.moduleId ||
+          "",
+      ),
+    );
   }
   // 删掉对象里存在的键，返回是否删过
   function del(o, keys) {
     let hit = false;
-    if (o && typeof o === "object") for (const k of keys) if (k in o) { delete o[k]; hit = true; }
+    if (o && typeof o === "object")
+      for (const k of keys)
+        if (k in o) {
+          delete o[k];
+          hit = true;
+        }
     return hit;
   }
   // 过滤数组字段，返回是否变了
@@ -213,50 +371,104 @@
     const cp = o && o.channelPoint;
     if (!cp || !cp.babelChannel) return false;
     const ch = String(cp.babelChannel);
-    return ch === "ttt49" || String(readStore("JDPure_tejia_channel") || "").split(",").includes(ch);
+    return (
+      ch === "ttt49" ||
+      String(readStore("JDPure_tejia_channel") || "")
+        .split(",")
+        .includes(ch)
+    );
   }
 
   // ───────────────────────── 各接口 ─────────────────────────
   // functionId → 处理函数（函数声明会提升，上面分发时就能用）
   function handlers() {
     return {
-      basicConfig, start, queryMessagesV1326: queryMessages, accountButtonV714: accountButton, msgConfig, cart,
-      qryAppBabelFloors: babelFloors, queryUpgradeMultiTab: babelTabs, welcomeHome,
-      payFinish: payFinish, getPayFinish: payFinish, myOrderInfo, deliverLayer, orderTrackBusiness: deliverLayer,
-      personinfoBusiness: personinfo, myjdSetBusiness: myjdSet, jdDiscoveryFloorWithList: discovery, videoHb_newCustomerHbLayer: newCustomerHb,
-      hotSearchTerms, queryWechatDomainActivity_jsf: shareBubble, hours_home: hoursHome, hours_feeds_page: hoursFeedsPage, wmHome, getTabHomeInfo: tabHomeInfo, queryFloorDataForColor: floorDataForColor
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
+      queryFloorDataForColor: floorDataForColor,
     };
   }
 
   function basicConfig(obj) {
     const d = obj.data;
     if (!d || typeof d !== "object") return false;
-    if (d.JDHttpToolKit && d.JDHttpToolKit.httpdns) { d.JDHttpToolKit.httpdns.httpdns = "0"; d.JDHttpToolKit.httpdns.dnsvip = ""; }
-    if (d.JDHttpToolKit && d.JDHttpToolKit.dnsvipV6) d.JDHttpToolKit.dnsvipV6.dnsvip_v6 = "";
+    if (d.JDHttpToolKit && d.JDHttpToolKit.httpdns) {
+      d.JDHttpToolKit.httpdns.httpdns = "0";
+      d.JDHttpToolKit.httpdns.dnsvip = "";
+    }
+    if (d.JDHttpToolKit && d.JDHttpToolKit.dnsvipV6)
+      d.JDHttpToolKit.dnsvipV6.dnsvip_v6 = "";
     const fc = d.JDFoundationConfig;
-    if (fc && fc.NetworkConfig) { fc.NetworkConfig.encryptTransmission = "0"; fc.NetworkConfig.encryptFailedThreshold = 1; }
+    if (fc && fc.NetworkConfig) {
+      fc.NetworkConfig.encryptTransmission = "0";
+      fc.NetworkConfig.encryptFailedThreshold = 1;
+    }
     if (fc && fc.PhcEngineConfig) fc.PhcEngineConfig.phcEngineConfig = "0";
     if (d.JDReact && d.JDReact.JDReactDNS) d.JDReact.JDReactDNS.switch = "0";
-    if (d.JDCart && d.JDCart.requestEncryption) d.JDCart.requestEncryption.isRequestBodyEncrypt = "0";
+    if (d.JDCart && d.JDCart.requestEncryption)
+      d.JDCart.requestEncryption.isRequestBodyEncrypt = "0";
     const s = d.JDSearch;
-    if (s && s.couponEncryptBodySwitcher) s.couponEncryptBodySwitcher.shouldOpenEncrypt = "0";
+    if (s && s.couponEncryptBodySwitcher)
+      s.couponEncryptBodySwitcher.shouldOpenEncrypt = "0";
     if (s && s.searchRequest) s.searchRequest.isEncryptBody = "0"; // 搜索请求不加密，走普通 HTTPS
     // 消息页底部推荐抽屉（source 101）本地缓存张数改 0，不然接口回空了还显示上次的
     const cc = d.JDUniformRecommend && d.JDUniformRecommend.cacheCardCount;
     if (cc && cc.value && typeof cc.value === "object") cc.value["101"] = "0";
-    if (d.JDMyJd && d.JDMyJd.recommendPreloadSwitchV15110) d.JDMyJd.recommendPreloadSwitchV15110.value = "0";
+    if (d.JDMyJd && d.JDMyJd.recommendPreloadSwitchV15110)
+      d.JDMyJd.recommendPreloadSwitchV15110.value = "0";
     const ptn = d.JDPersonalTN;
     if (ptn && ptn.TNOtherFloorPerfOptKeys) {
-      if (typeof ptn.TNOtherFloorPerfOptKeys === "object") ptn.TNOtherFloorPerfOptKeys.threeInOneFloorCacheOpt = "0";
-      else if (typeof ptn.TNOtherFloorPerfOptKeys === "string" && ptn.TNOtherFloorPerfOptKeys.includes("threeInOneFloorCacheOpt")) {
-        try { const o = JSON.parse(ptn.TNOtherFloorPerfOptKeys); if (o && typeof o === "object") { o.threeInOneFloorCacheOpt = "0"; ptn.TNOtherFloorPerfOptKeys = JSON.stringify(o); } } catch (_) {}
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
       }
     }
     const msg = d.JDMessage;
-    if (msg && msg.socketmonitor) { msg.socketmonitor.isSocketEstablishedAhead = 0; msg.socketmonitor.isSocketReport = 0; }
-    if (msg && msg.pushguide) { msg.pushguide.popUpTimes = "0"; msg.pushguide.requestTimes = "0"; msg.pushguide.pushDialogStyle4 = "0"; }
-    if (d.JDXView && d.JDXView.TejiaTabTip && d.JDXView.TejiaTabTip.config) d.JDXView.TejiaTabTip.config.disable = true;
-    if (d.JDXView && d.JDXView.xviewLaunchReqOptA2) d.JDXView.xviewLaunchReqOptA2.close = 1;
+    if (msg && msg.socketmonitor) {
+      msg.socketmonitor.isSocketEstablishedAhead = 0;
+      msg.socketmonitor.isSocketReport = 0;
+    }
+    if (msg && msg.pushguide) {
+      msg.pushguide.popUpTimes = "0";
+      msg.pushguide.requestTimes = "0";
+      msg.pushguide.pushDialogStyle4 = "0";
+    }
+    if (d.JDXView && d.JDXView.TejiaTabTip && d.JDXView.TejiaTabTip.config)
+      d.JDXView.TejiaTabTip.config.disable = true;
+    if (d.JDXView && d.JDXView.xviewLaunchReqOptA2)
+      d.JDXView.xviewLaunchReqOptA2.close = 1;
     // v12：私有加密通道（抓包里首字节 16 5f 58 的连接，模块一直在拦）的开关和走它的接口名单都在 JDCronet 里（加密的），删掉让请求直接走 HTTPS，
     //      省掉每次启动一百多次被拒的连接，也让秒送翻页不用先失败再等十来秒
     if (d.JDCronet) del(d.JDCronet, ["enc_switch", "enc_businessTask"]);
@@ -266,9 +478,18 @@
   // 开屏广告
   function start(obj) {
     let ch = false;
-    if (Array.isArray(obj.images) && obj.images.length) { obj.images = []; ch = true; }
-    if (Array.isArray(obj.data) && obj.data.length) { obj.data = []; ch = true; }
-    if ("showTimesDaily" in obj && obj.showTimesDaily !== 0) { obj.showTimesDaily = 0; ch = true; }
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
     return ch;
   }
 
@@ -276,40 +497,75 @@
   function recommend(obj) {
     if (/[?&]appid=MessageCenter(?:&|$)/i.test(url)) {
       for (const k of Object.keys(obj)) delete obj[k];
-      Object.assign(obj, { code: "0", hasNext: false, wareInfoList: [], floors: [], data: [], list: [] });
+      Object.assign(obj, {
+        code: "0",
+        hasNext: false,
+        wareInfoList: [],
+        floors: [],
+        data: [],
+        list: [],
+      });
       return true;
     }
     if (fid === "uniformRecommend") {
       // 消息页抽屉：第 1 页带 recommend_message_tab，往下滑的每一页都带 userFlagInfo + isRetry + title（商品卡片流三个都没有）
-      const isMsg = (obj.tabTnInfo && JSON.stringify(obj.tabTnInfo).includes("recommend_message_tab")) || ("userFlagInfo" in obj && "isRetry" in obj && "title" in obj);
+      const isMsg =
+        (obj.tabTnInfo &&
+          JSON.stringify(obj.tabTnInfo).includes("recommend_message_tab")) ||
+        ("userFlagInfo" in obj && "isRetry" in obj && "title" in obj);
       if (!isMsg) return false;
-      obj.wareInfoList = []; obj.tabs = []; obj.hasNext = false; delete obj.interactiveTab;
+      obj.wareInfoList = [];
+      obj.tabs = [];
+      obj.hasNext = false;
+      delete obj.interactiveTab;
       return true;
     }
-    if (fid === "uniformRecommend6") { // 购物车底部「快点来看看」
+    if (fid === "uniformRecommend6") {
+      // 购物车底部「快点来看看」
       if (!Array.isArray(obj.wareInfoList)) return false;
-      obj.wareInfoList = []; obj.hasNext = false;
+      obj.wareInfoList = [];
+      obj.hasNext = false;
       if ("title" in obj) obj.title = "";
       if ("dmTitle" in obj) obj.dmTitle = "";
       return true;
     }
-    const home = fid === "uniformRecommend9", tejia = fid === "uniformRecommend93";
+    const home = fid === "uniformRecommend9",
+      tejia = fid === "uniformRecommend93";
     if (!home && !tejia) return false;
     let ch = false;
     // v11：特价页商品流上面那排分类（推荐 / 特价权益 / 数码 / 休闲食品…31 个）整排去掉，只看「推荐」
-    if (tejia && Array.isArray(obj.tabs) && obj.tabs.length) { obj.tabs = []; delete obj.tabTnInfo; ch = true; }
+    if (tejia && Array.isArray(obj.tabs) && obj.tabs.length) {
+      obj.tabs = [];
+      delete obj.tabTnInfo;
+      ch = true;
+    }
     const list = obj.wareInfoList;
     if (Array.isArray(list) && list.length) {
       const kept = list.filter((it) => {
         if (!it || isAd(it)) return false;
-        if (it.isMonetized === true || it.isMonetized === "true" || it.isMonetized === "True") return false;
-        if (String(it.itemType) === "66") return false;          // 直播间卡片
+        if (
+          it.isMonetized === true ||
+          it.isMonetized === "true" ||
+          it.isMonetized === "True"
+        )
+          return false;
+        if (String(it.itemType) === "66") return false; // 直播间卡片
         if (home && String(it.isStoreGoods) === "1") return false; // 首页里的秒送外卖门店商品
         return true;
       });
-      if (kept.length && kept.length !== list.length) { obj.wareInfoList = kept; ch = true; }
+      if (kept.length && kept.length !== list.length) {
+        obj.wareInfoList = kept;
+        ch = true;
+      }
       // 首页商品点开走完整商品详情页（去掉 rec_mini 沉浸式卡片跳转）
-      if (home) for (const it of obj.wareInfoList) if (it && it.jumpUrlType === "rec_mini") { delete it.jumpUrlType; delete it.jumpDesUrl; delete it.isJumpApp; ch = true; }
+      if (home)
+        for (const it of obj.wareInfoList)
+          if (it && it.jumpUrlType === "rec_mini") {
+            delete it.jumpUrlType;
+            delete it.jumpDesUrl;
+            delete it.isJumpApp;
+            ch = true;
+          }
     }
     return ch;
   }
@@ -317,27 +573,59 @@
   // 消息页：「优惠」「互动」照常显示，点进去是空的；红点清零，活动日历去掉
   function queryMessages(obj) {
     let ch = false;
-    const isPromo = (x) => x && (/^(?:Promotion|Interact)$/.test(String(x.tabName)) || String(x.accountType) === "2" || String(x.accountType) === "12" || x.tabId === "1_2" || x.tabId === "1_12");
+    const isPromo = (x) =>
+      x &&
+      (/^(?:Promotion|Interact)$/.test(String(x.tabName)) ||
+        String(x.accountType) === "2" ||
+        String(x.accountType) === "12" ||
+        x.tabId === "1_2" ||
+        x.tabId === "1_12");
     if (Array.isArray(obj.topTabList)) {
       for (const p of obj.topTabList.filter(isPromo)) {
-        if (p.bubblesCount || p.redPoint || p.oldBubblesCount || p.oldRedPoint) ch = true;
-        p.bubblesCount = 0; p.oldBubblesCount = 0; p.redPoint = false; p.oldRedPoint = false;
+        if (p.bubblesCount || p.redPoint || p.oldBubblesCount || p.oldRedPoint)
+          ch = true;
+        p.bubblesCount = 0;
+        p.oldBubblesCount = 0;
+        p.redPoint = false;
+        p.oldRedPoint = false;
         if ("msgTitle" in p) p.msgTitle = "";
       }
-      const cur = typeof obj.index === "number" ? obj.topTabList[obj.index] : null;
+      const cur =
+        typeof obj.index === "number" ? obj.topTabList[obj.index] : null;
       if (cur && isPromo(cur)) {
-        if (Array.isArray(obj.msgEntityList) && obj.msgEntityList.length) { obj.msgEntityList = []; ch = true; }
-        if (Array.isArray(obj.msgAccountList) && obj.msgAccountList.length) { obj.msgAccountList = []; ch = true; }
+        if (Array.isArray(obj.msgEntityList) && obj.msgEntityList.length) {
+          obj.msgEntityList = [];
+          ch = true;
+        }
+        if (Array.isArray(obj.msgAccountList) && obj.msgAccountList.length) {
+          obj.msgAccountList = [];
+          ch = true;
+        }
         obj.cursor = null;
       }
     }
-    if (obj.activityCard) { obj.activityCard = null; ch = true; }
-    if (obj.harmonyShowTabFeeds === true) { obj.harmonyShowTabFeeds = false; ch = true; }
+    if (obj.activityCard) {
+      obj.activityCard = null;
+      ch = true;
+    }
+    if (obj.harmonyShowTabFeeds === true) {
+      obj.harmonyShowTabFeeds = false;
+      ch = true;
+    }
     return ch;
   }
   // 点进「优惠」时右上角的「权益中心」按钮
   function accountButton(obj) {
-    if (!Array.isArray(obj.button) || !obj.button.some((b) => b && (/rights\.m\.jd\.com/.test(String(b.landPageUrl || "")) || b.name === "权益中心"))) return false;
+    if (
+      !Array.isArray(obj.button) ||
+      !obj.button.some(
+        (b) =>
+          b &&
+          (/rights\.m\.jd\.com/.test(String(b.landPageUrl || "")) ||
+            b.name === "权益中心"),
+      )
+    )
+      return false;
     obj.button = null;
     return true;
   }
@@ -345,26 +633,54 @@
   function msgConfig(obj) {
     const ab = obj.abtestResultMap;
     let ch = false;
-    if (ab && ab.feedStickyBottom && ab.feedStickyBottom.result && ab.feedStickyBottom.result.hitFeedStickyBottom === "1") { ab.feedStickyBottom.result.hitFeedStickyBottom = "0"; ch = true; }
-    if (ab && ab.feedHeightTest && ab.feedHeightTest.result && ab.feedHeightTest.result.feedHeight !== "0") { ab.feedHeightTest.result.feedHeight = "0"; ch = true; }
+    if (
+      ab &&
+      ab.feedStickyBottom &&
+      ab.feedStickyBottom.result &&
+      ab.feedStickyBottom.result.hitFeedStickyBottom === "1"
+    ) {
+      ab.feedStickyBottom.result.hitFeedStickyBottom = "0";
+      ch = true;
+    }
+    if (
+      ab &&
+      ab.feedHeightTest &&
+      ab.feedHeightTest.result &&
+      ab.feedHeightTest.result.feedHeight !== "0"
+    ) {
+      ab.feedHeightTest.result.feedHeight = "0";
+      ch = true;
+    }
     return ch;
   }
   // 购物车：去「推荐榜单」、优惠福利券卡
   function cart(obj) {
     if (!obj.cartInfo || typeof obj.cartInfo !== "object") return false;
     let ch = del(obj, ["emptyCartRecommendFloor"]);
-    if (obj.coupon && typeof obj.coupon === "object" && obj.coupon.couponId) { delete obj.coupon; ch = true; }
-    if (obj.cartInfo.isShieldBottomRecommFlag === false) { obj.cartInfo.isShieldBottomRecommFlag = true; ch = true; }
+    if (obj.coupon && typeof obj.coupon === "object" && obj.coupon.couponId) {
+      delete obj.coupon;
+      ch = true;
+    }
+    if (obj.cartInfo.isShieldBottomRecommFlag === false) {
+      obj.cartInfo.isShieldBottomRecommFlag = true;
+      ch = true;
+    }
     return ch;
   }
 
   // 原生活动页：所有页面去弹出浮层；特价页只留商品流楼层
   function babelFloors(obj) {
     let ch = false;
-    if (Array.isArray(obj.floatLayerList) && obj.floatLayerList.length) { obj.floatLayerList = []; ch = true; }
+    if (Array.isArray(obj.floatLayerList) && obj.floatLayerList.length) {
+      obj.floatLayerList = [];
+      ch = true;
+    }
     if (isTejia(obj) && Array.isArray(obj.floorList)) {
       const feeds = obj.floorList.filter((f) => f && f.template === "feeds");
-      if (feeds.length && feeds.length !== obj.floorList.length) { obj.floorList = feeds; ch = true; }
+      if (feeds.length && feeds.length !== obj.floorList.length) {
+        obj.floorList = feeds;
+        ch = true;
+      }
     }
     return ch;
   }
@@ -373,7 +689,11 @@
     const mt = obj.upgradeMultiTab;
     if (!isTejia(obj) || !mt || !Array.isArray(mt.topTabList)) return false;
     let ch = false;
-    if (mt.topTabList.length > 1) { mt.topTabList = mt.topTabList.slice(0, 1); mt.topTabIndex = 0; ch = true; }
+    if (mt.topTabList.length > 1) {
+      mt.topTabList = mt.topTabList.slice(0, 1);
+      mt.topTabIndex = 0;
+      ch = true;
+    }
     if (mt.tabConfig && del(mt.tabConfig, ["beckonLayerConfig"])) ch = true; // 进页面 10 秒后飘出来的动图
     return ch;
   }
@@ -388,64 +708,243 @@
       if (args.top_keep_tejia) keep.add("特价");
       if (args.top_keep_new) keep.add("新品");
       for (const tb of mt.data) {
-        if (tb && String(tb.tabName || "").trim() === "特价" && typeof tb.url === "string") {
+        if (
+          tb &&
+          String(tb.tabName || "").trim() === "特价" &&
+          typeof tb.url === "string"
+        ) {
           const bc = tb.url.match(/[?&]babelChannel=([A-Za-z0-9_]+)/);
-          if (bc && bc[1] !== readStore("JDPure_tejia_channel")) writeStore(bc[1], "JDPure_tejia_channel");
+          if (bc && bc[1] !== readStore("JDPure_tejia_channel"))
+            writeStore(bc[1], "JDPure_tejia_channel");
         }
       }
-      const kept = mt.data.filter((tb) => tb && (keep.has(String(tb.tabName || "").trim()) || String(tb.tabType) === "0"));
-      if (kept.length && kept.length !== mt.data.length) { mt.data = kept; ch = true; }
+      const kept = mt.data.filter(
+        (tb) =>
+          tb &&
+          (keep.has(String(tb.tabName || "").trim()) ||
+            String(tb.tabType) === "0"),
+      );
+      if (kept.length && kept.length !== mt.data.length) {
+        mt.data = kept;
+        ch = true;
+      }
       // v12：「特价」「新品」的链接去掉 mTabId，直接打开商品页，不再套顶部那排分栏（推荐 / 特价二手…）
       for (const tb of mt.data) {
-        if (tb && /^(?:特价|新品)$/.test(String(tb.tabName || "").trim()) && typeof tb.url === "string" && /[?&]mTabId=/.test(tb.url)) {
-          tb.url = tb.url.replace(/([?&])mTabId=[^&#]*&?/, "$1").replace(/[?&]$/, "");
+        if (
+          tb &&
+          /^(?:特价|新品)$/.test(String(tb.tabName || "").trim()) &&
+          typeof tb.url === "string" &&
+          /[?&]mTabId=/.test(tb.url)
+        ) {
+          tb.url = tb.url
+            .replace(/([?&])mTabId=[^&#]*&?/, "$1")
+            .replace(/[?&]$/, "");
           ch = true;
         }
       }
     }
     // 右上角轮播活动、活动日历引导、皮肤 / 浮层
-    if (del(obj, ["promotionTabs", "calender", "floatLayer", "topBgImgBig", "pullDownFloor", "skinConfig", "searchIcon"])) ch = true;
-    if (Array.isArray(obj.webViewFloorList) && obj.webViewFloorList.length) { obj.webViewFloorList = []; ch = true; }
+    if (
+      del(obj, [
+        "promotionTabs",
+        "calender",
+        "floatLayer",
+        "topBgImgBig",
+        "pullDownFloor",
+        "skinConfig",
+        "searchIcon",
+      ])
+    )
+      ch = true;
+    if (Array.isArray(obj.webViewFloorList) && obj.webViewFloorList.length) {
+      obj.webViewFloorList = [];
+      ch = true;
+    }
     // 楼层：活动卡片（hybrid）、图标（dynamicIcon，v11 整排去掉）、各种浮层，只留搜索框和商品流
-    const DROP = new Set(["hybrid", "dynamicIcon", "bottomXview", "float", "photoCeiling", "ruleFloat", "searchIcon", "topRotate", "tabBarAtmosphere", "xview", "popWindow", "appcenter", "kingkong", "categoryTab", "category", "subTab", "navTab", "topTab", "headTab", "multiTab"]);
-    if (filt(obj, "floorList", (fl) => fl && !DROP.has(String(fl.type || "")) && !isAd(fl))) ch = true;
+    const DROP = new Set([
+      "hybrid",
+      "dynamicIcon",
+      "bottomXview",
+      "float",
+      "photoCeiling",
+      "ruleFloat",
+      "searchIcon",
+      "topRotate",
+      "tabBarAtmosphere",
+      "xview",
+      "popWindow",
+      "appcenter",
+      "kingkong",
+      "categoryTab",
+      "category",
+      "subTab",
+      "navTab",
+      "topTab",
+      "headTab",
+      "multiTab",
+    ]);
+    if (
+      filt(
+        obj,
+        "floorList",
+        (fl) => fl && !DROP.has(String(fl.type || "")) && !isAd(fl),
+      )
+    )
+      ch = true;
     return ch;
   }
 
   // 支付完成页 / 订单 / 物流页里的广告楼层
   function payFinish(obj) {
-    const AD = new Set(["pay_finish_waimai_rec_floor", "pay_finish_plus_prize_floor", "pay_finish_three_gift_floor", "pay_finish_pull_weed_floor", "pay_finish_nine_box_floor", "pay_finish_compress_nineBox_floor", "pay_finish_channel_flow_floor", "pay_finish_share_growth_floor", "recommendfloor", "recommendFloor", "bannerFloor"]);
-    const keep = (f) => f && !AD.has(String(f.mId || f.refId || f.moduleId || f.floorId || "")) && !isAd(f);
+    const AD = new Set([
+      "pay_finish_waimai_rec_floor",
+      "pay_finish_plus_prize_floor",
+      "pay_finish_three_gift_floor",
+      "pay_finish_pull_weed_floor",
+      "pay_finish_nine_box_floor",
+      "pay_finish_compress_nineBox_floor",
+      "pay_finish_channel_flow_floor",
+      "pay_finish_share_growth_floor",
+      "recommendfloor",
+      "recommendFloor",
+      "bannerFloor",
+    ]);
+    const keep = (f) =>
+      f &&
+      !AD.has(String(f.mId || f.refId || f.moduleId || f.floorId || "")) &&
+      !isAd(f);
     let ch = filt(obj, "floors", keep);
     if (obj.data && filt(obj.data, "floors", keep)) ch = true;
     if (obj.result && filt(obj.result, "floors", keep)) ch = true;
     return ch;
   }
   function myOrderInfo(obj) {
-    const AD = new Set(["bannerFloor", "bpDynamicFloor", "plusFloor", "recommendfloor", "recommendFloor", "order_detail_plant_grass", "plantGrassFloor", "waimaiRecFloor"]);
-    return filt(obj, "floors", (f) => f && !AD.has(String(f.mId || f.refId || "")));
+    const AD = new Set([
+      "bannerFloor",
+      "bpDynamicFloor",
+      "plusFloor",
+      "recommendfloor",
+      "recommendFloor",
+      "order_detail_plant_grass",
+      "plantGrassFloor",
+      "waimaiRecFloor",
+    ]);
+    return filt(
+      obj,
+      "floors",
+      (f) => f && !AD.has(String(f.mId || f.refId || "")),
+    );
   }
   function deliverLayer(obj) {
-    const AD = new Set(["banner", "jdDeliveryBanner", "recommendfloor", "recommendFloor", "order_detail_plant_grass", "plantGrassFloor"]);
+    const AD = new Set([
+      "banner",
+      "jdDeliveryBanner",
+      "recommendfloor",
+      "recommendFloor",
+      "order_detail_plant_grass",
+      "plantGrassFloor",
+    ]);
     const a = del(obj, ["bannerInfo"]);
-    return filt(obj, "floors", (f) => f && !AD.has(String(f.mId || f.refId || ""))) || a;
+    return (
+      filt(
+        obj,
+        "floors",
+        (f) => f && !AD.has(String(f.mId || f.refId || "")),
+      ) || a
+    );
   }
 
   // 我的页
   function personinfo(obj) {
-    const DROP = new Set(["bigSaleFloor", "conciseBigSaleFloor", "conciseBigSaleTNFloor", "conciseBigSaleFloorTNLarge", "newBigSaleFloor", "newBigSaleFloorTN", "behaviorFloor", "behaviorFloor_v26", "jdmine_behavior_move", "buyOften", "newAttentionCard", "newStyleAttentionCard", "wmAttentionTN", "elder_attention", "newsFloor", "noticeFloor", "plusFloor", "recommendfloor", "recommendFloor", "recommendFloorTN", "iconToolFloor", "joyFloor", "gameFloor", "loanFloor", "financeFloor", "actionTNFloor"]);
-    const WALLET_FLOORS = new Set(["simpleCardFloorTN", "simpleCardFloor_v26", "threeInOneFloor", "threeInOneFloor_v26", "jdmine_threeInOneFloor_v26", "newWalletIdFloor", "walletFloor", "walletFloor_v26"]);
+    const DROP = new Set([
+      "bigSaleFloor",
+      "conciseBigSaleFloor",
+      "conciseBigSaleTNFloor",
+      "conciseBigSaleFloorTNLarge",
+      "newBigSaleFloor",
+      "newBigSaleFloorTN",
+      "behaviorFloor",
+      "behaviorFloor_v26",
+      "jdmine_behavior_move",
+      "buyOften",
+      "newAttentionCard",
+      "newStyleAttentionCard",
+      "wmAttentionTN",
+      "elder_attention",
+      "newsFloor",
+      "noticeFloor",
+      "plusFloor",
+      "recommendfloor",
+      "recommendFloor",
+      "recommendFloorTN",
+      "iconToolFloor",
+      "joyFloor",
+      "gameFloor",
+      "loanFloor",
+      "financeFloor",
+      "actionTNFloor",
+    ]);
+    const WALLET_FLOORS = new Set([
+      "simpleCardFloorTN",
+      "simpleCardFloor_v26",
+      "threeInOneFloor",
+      "threeInOneFloor_v26",
+      "jdmine_threeInOneFloor_v26",
+      "newWalletIdFloor",
+      "walletFloor",
+      "walletFloor_v26",
+    ]);
     const WALLET_TPL_RE = /(?:threeInOneFloor|simpleCardFloor|walletFloor)/i;
     const hideWallet = !args.keep_wallet;
-    const POP = ["commonPopup", "commonPopup_dynamic", "floatLayer", "equityTips", "equityWindows", "equityFloatLayer", "page_tips", "page_windows", "vpage_windows", "freqCardInfoList", "lottieFatigue", "lottieFatigueInfo", "sidebarXview", "dialogXview", "tipsXview", "newPlusBlackCard", "plusBlackCard", "studentCard", "titleBarIconBubble", "titleBarIconBubbleHeadGp", "serviceStripInfo"];
-    const TN = ["cardList", "cardListStatic", "giftInfo", "lottieList", "lottieFatigue", "redDotList", "bannerList", "tipsInfo", "newsInfo", "concisePlusInfo"];
+    const POP = [
+      "commonPopup",
+      "commonPopup_dynamic",
+      "floatLayer",
+      "equityTips",
+      "equityWindows",
+      "equityFloatLayer",
+      "page_tips",
+      "page_windows",
+      "vpage_windows",
+      "freqCardInfoList",
+      "lottieFatigue",
+      "lottieFatigueInfo",
+      "sidebarXview",
+      "dialogXview",
+      "tipsXview",
+      "newPlusBlackCard",
+      "plusBlackCard",
+      "studentCard",
+      "titleBarIconBubble",
+      "titleBarIconBubbleHeadGp",
+      "serviceStripInfo",
+    ];
+    const TN = [
+      "cardList",
+      "cardListStatic",
+      "giftInfo",
+      "lottieList",
+      "lottieFatigue",
+      "redDotList",
+      "bannerList",
+      "tipsInfo",
+      "newsInfo",
+      "concisePlusInfo",
+    ];
     if (hideWallet) TN.push("walletList");
     let ch = false;
     const isWalletFloor = (f) => {
-      const mid = String(f.mId || ""), rid = String(f.refId || "");
+      const mid = String(f.mId || ""),
+        rid = String(f.refId || "");
       if (WALLET_FLOORS.has(mid) || WALLET_FLOORS.has(rid)) return true;
       const tc = (f.data && f.data.tnConfig) || f.tnConfig;
-      if (tc && typeof tc === "object" && (WALLET_TPL_RE.test(String(tc.templateId || "")) || WALLET_TPL_RE.test(String(tc.url || "")))) return true;
+      if (
+        tc &&
+        typeof tc === "object" &&
+        (WALLET_TPL_RE.test(String(tc.templateId || "")) ||
+          WALLET_TPL_RE.test(String(tc.url || "")))
+      )
+        return true;
       return false;
     };
     const clean = (floors) => {
@@ -453,32 +952,77 @@
       const out = [];
       for (const f of floors) {
         if (!f || typeof f !== "object") continue;
-        if (DROP.has(String(f.mId || "")) || DROP.has(String(f.refId || ""))) { ch = true; continue; }
-        if (hideWallet && isWalletFloor(f)) { ch = true; continue; }
+        if (DROP.has(String(f.mId || "")) || DROP.has(String(f.refId || ""))) {
+          ch = true;
+          continue;
+        }
+        if (hideWallet && isWalletFloor(f)) {
+          ch = true;
+          continue;
+        }
         const d = f.data;
         if (d && typeof d === "object") {
           if (del(d, POP)) ch = true;
-          if (Array.isArray(d.commonTips) && d.commonTips.length) { d.commonTips = []; ch = true; }
-          if (Array.isArray(d.commonWindows) && d.commonWindows.length) { d.commonWindows = []; ch = true; }
-          if (d.commentRemindInfo && Array.isArray(d.commentRemindInfo.infos) && d.commentRemindInfo.infos.length) { d.commentRemindInfo.infos = []; ch = true; }
+          if (Array.isArray(d.commonTips) && d.commonTips.length) {
+            d.commonTips = [];
+            ch = true;
+          }
+          if (Array.isArray(d.commonWindows) && d.commonWindows.length) {
+            d.commonWindows = [];
+            ch = true;
+          }
+          if (
+            d.commentRemindInfo &&
+            Array.isArray(d.commentRemindInfo.infos) &&
+            d.commentRemindInfo.infos.length
+          ) {
+            d.commentRemindInfo.infos = [];
+            ch = true;
+          }
           const td = d.tnData;
           if (td && typeof td === "object") {
             if (del(td, TN)) ch = true;
-            if (hideWallet && filt(td, "nodes", (n) => !(n && Array.isArray(n.walletList)))) ch = true;
+            if (
+              hideWallet &&
+              filt(td, "nodes", (n) => !(n && Array.isArray(n.walletList)))
+            )
+              ch = true;
             // v11：资产栏里的「秒送」券入口
-            if (filt(td, "equityList", (q) => !(q && q.functionId === "couponMiaoSong"))) ch = true;
+            if (
+              filt(
+                td,
+                "equityList",
+                (q) => !(q && q.functionId === "couponMiaoSong"),
+              )
+            )
+              ch = true;
           }
           // v11：右上角「设置」上冒出来的「工具」气泡
           const nav = d.topNavigationBar;
-          if (nav && Array.isArray(nav.settingInfos)) for (const s of nav.settingInfos) if (s && s.redDot && s.redDot.bubbleText) { delete s.redDot; ch = true; }
+          if (nav && Array.isArray(nav.settingInfos))
+            for (const s of nav.settingInfos)
+              if (s && s.redDot && s.redDot.bubbleText) {
+                delete s.redDot;
+                ch = true;
+              }
         }
         out.push(f);
       }
       return out;
     };
     if (Array.isArray(obj.floors)) obj.floors = clean(obj.floors);
-    if (obj.others && Array.isArray(obj.others.floors)) obj.others.floors = clean(obj.others.floors);
-    if (del(obj, ["titleBarIconBubble", "titleBarIconBubbleHeadGp", "equityTips", "equityWindows", "equityFloatLayer"])) ch = true;
+    if (obj.others && Array.isArray(obj.others.floors))
+      obj.others.floors = clean(obj.others.floors);
+    if (
+      del(obj, [
+        "titleBarIconBubble",
+        "titleBarIconBubbleHeadGp",
+        "equityTips",
+        "equityWindows",
+        "equityFloatLayer",
+      ])
+    )
+      ch = true;
     return ch;
   }
 
@@ -486,22 +1030,62 @@
   function myjdSet(obj) {
     if (!Array.isArray(obj.floors)) return false;
     let ch = false;
-    const menu = obj.floors.find((f) => f && f.data && Array.isArray(f.data.nodes) && f.data.nodes.some((n) => n && n.functionId === "tongyong")) ||
-      obj.floors.find((f) => f && f.tnConfig && /setting_menu/.test(String(f.tnConfig.templateId || "")) && f.data && Array.isArray(f.data.nodes));
-    if (menu && !menu.data.nodes.some((n) => n && n.functionId === "jdpureSetting")) {
-      const ref = menu.data.nodes.find((n) => n && n.functionId === "tongyong") || menu.data.nodes[0] || {};
+    const menu =
+      obj.floors.find(
+        (f) =>
+          f &&
+          f.data &&
+          Array.isArray(f.data.nodes) &&
+          f.data.nodes.some((n) => n && n.functionId === "tongyong"),
+      ) ||
+      obj.floors.find(
+        (f) =>
+          f &&
+          f.tnConfig &&
+          /setting_menu/.test(String(f.tnConfig.templateId || "")) &&
+          f.data &&
+          Array.isArray(f.data.nodes),
+      );
+    if (
+      menu &&
+      !menu.data.nodes.some((n) => n && n.functionId === "jdpureSetting")
+    ) {
+      const ref =
+        menu.data.nodes.find((n) => n && n.functionId === "tongyong") ||
+        menu.data.nodes[0] ||
+        {};
       menu.data.nodes.unshift({
-        functionId: "jdpureSetting", icon: ref.icon || "", iconDark: ref.iconDark || ref.icon || "",
-        title: { color: (ref.title && ref.title.color) || "#2e2e2e", value: "去广告设置" },
-        subtitle: { color: (ref.subtitle && ref.subtitle.color) || "#848484", value: "JDPure 模块开关" },
-        showRedDot: 0, redDotType: 0, updateRedDotTime: 0, jumpStyle: 1,
-        jumpInfo: { jumpType: 1, needLogin: 0, jumpUrl: "https://pro.m.jd.com/jdpure/settings" }
+        functionId: "jdpureSetting",
+        icon: ref.icon || "",
+        iconDark: ref.iconDark || ref.icon || "",
+        title: {
+          color: (ref.title && ref.title.color) || "#2e2e2e",
+          value: "去广告设置",
+        },
+        subtitle: {
+          color: (ref.subtitle && ref.subtitle.color) || "#848484",
+          value: "JDPure 模块开关",
+        },
+        showRedDot: 0,
+        redDotType: 0,
+        updateRedDotTime: 0,
+        jumpStyle: 1,
+        jumpInfo: {
+          jumpType: 1,
+          needLogin: 0,
+          jumpUrl: "https://pro.m.jd.com/jdpure/settings",
+        },
       });
       ch = true;
     }
     for (const f of obj.floors) {
-      const nodes = f && f.data && Array.isArray(f.data.nodes) ? f.data.nodes : [];
-      for (const n of nodes) if (n && typeof n === "object" && "lifeInfo" in n) { delete n.lifeInfo; ch = true; }
+      const nodes =
+        f && f.data && Array.isArray(f.data.nodes) ? f.data.nodes : [];
+      for (const n of nodes)
+        if (n && typeof n === "object" && "lifeInfo" in n) {
+          delete n.lifeInfo;
+          ch = true;
+        }
     }
     return ch;
   }
@@ -509,17 +1093,34 @@
   // 「逛」页只留「关注」分栏（底栏「逛」本身是主程序写死的，去不掉）
   function discovery(obj) {
     if (!Array.isArray(obj.indexBanner)) return false;
-    const kept = obj.indexBanner.filter((b) => b && String(b.title || "").trim() === "关注");
+    const kept = obj.indexBanner.filter(
+      (b) => b && String(b.title || "").trim() === "关注",
+    );
     if (!kept.length || kept.length === obj.indexBanner.length) return false;
     kept[0].redPointStatus = 0;
-    obj.indexBanner = kept; obj.defaultTabId = String(kept[0].id); obj.redShowTabId = "";
+    obj.indexBanner = kept;
+    obj.defaultTabId = String(kept[0].id);
+    obj.redShowTabId = "";
     return true;
   }
   function newCustomerHb(obj) {
     const d = obj.data;
     if (!d || typeof d !== "object") return false;
-    del(d, ["popAlertInfo", "popSignInfo", "flipDownInfo", "layerConfigInfo", "layerGoldCoinCapsuleInfo", "newCustomerSignPopInfo", "popTipInfo", "guideDto", "interactiveInfoParam"]);
-    d.isShow = 0; d.popHb = "0"; d.floatType = 0; d.desktopWidgetFlag = false;
+    del(d, [
+      "popAlertInfo",
+      "popSignInfo",
+      "flipDownInfo",
+      "layerConfigInfo",
+      "layerGoldCoinCapsuleInfo",
+      "newCustomerSignPopInfo",
+      "popTipInfo",
+      "guideDto",
+      "interactiveInfoParam",
+    ]);
+    d.isShow = 0;
+    d.popHb = "0";
+    d.floatType = 0;
+    d.desktopWidgetFlag = false;
     return true;
   }
 
@@ -535,26 +1136,40 @@
   function cutKey(text, key) {
     const m = new RegExp('"' + key + '"\\s*:\\s*\\{').exec(text);
     if (!m) return text;
-    let i = m.index + m[0].length, depth = 1, inStr = false;
+    let i = m.index + m[0].length,
+      depth = 1,
+      inStr = false;
     for (; i < text.length && depth; i++) {
       const ch = text.charCodeAt(i);
-      if (inStr) { if (ch === 92) i++; else if (ch === 34) inStr = false; }
-      else if (ch === 34) inStr = true;
+      if (inStr) {
+        if (ch === 92) i++;
+        else if (ch === 34) inStr = false;
+      } else if (ch === 34) inStr = true;
       else if (ch === 123) depth++;
       else if (ch === 125) depth--;
     }
     if (depth) return text;
-    let a = m.index, b = i;
-    let j = b; while (j < text.length && /\s/.test(text[j])) j++;
+    let a = m.index,
+      b = i;
+    let j = b;
+    while (j < text.length && /\s/.test(text[j])) j++;
     if (text[j] === ",") b = j + 1;
-    else { let k = a - 1; while (k >= 0 && /\s/.test(text[k])) k--; if (text[k] === ",") a = k; else if (!(text[k] === "{" && text[j] === "}")) return text; }
+    else {
+      let k = a - 1;
+      while (k >= 0 && /\s/.test(text[k])) k--;
+      if (text[k] === ",") a = k;
+      else if (!(text[k] === "{" && text[j] === "}")) return text;
+    }
     return text.slice(0, a) + text.slice(b);
   }
   // v13：商品页右上角分享键上冒出来的「领福利」气泡（分享裂变活动），分享本身不受影响
   function shareBubble(obj) {
     const d = obj.data;
     if (!d || typeof d !== "object" || !d.bubbleTextContent) return false;
-    d.bubbleTextContent = ""; d.redDotStatus = 0; d.hitActivity = false; d.isHitActivity = false;
+    d.bubbleTextContent = "";
+    d.redDotStatus = 0;
+    d.hitActivity = false;
+    d.isHitActivity = false;
     return true;
   }
 
@@ -564,16 +1179,41 @@
     if (!r) return false;
     let ch = false;
     const sf = r.config && r.config.searchFloor;
-    if (sf && Array.isArray(sf.data)) for (const s of sf.data) if (s && "searchWords" in s) { delete s.searchWords; ch = true; }
+    if (sf && Array.isArray(sf.data))
+      for (const s of sf.data)
+        if (s && "searchWords" in s) {
+          delete s.searchWords;
+          ch = true;
+        }
     // 顶部图标（floorStyle 37）和运营标签横条整排去掉
-    if (filt(r, "data", (x) => x && String(x.floorStyle) !== "37" && !(x.tnConfigVO && x.tnConfigVO.businessCode === "nearby_HourlyGo_Operation_Tags") && !isAd(x))) ch = true;
+    if (
+      filt(
+        r,
+        "data",
+        (x) =>
+          x &&
+          String(x.floorStyle) !== "37" &&
+          !(
+            x.tnConfigVO &&
+            x.tnConfigVO.businessCode === "nearby_HourlyGo_Operation_Tags"
+          ) &&
+          !isAd(x),
+      )
+    )
+      ch = true;
     // v11：独立秒送页顶部「常点 · 首页 · 购物」去掉「常点」
     const tt = r.config && r.config.topTabFloor;
     if (tt && Array.isArray(tt.data) && tt.data.length > 1) {
-      const kept = tt.data.filter((t) => !(t && String(t.tabName || t.name || "").trim() === "常点"));
+      const kept = tt.data.filter(
+        (t) => !(t && String(t.tabName || t.name || "").trim() === "常点"),
+      );
       if (kept.length && kept.length !== tt.data.length) {
-        if (!kept.some((t) => t && t.selectFlag)) { const home = kept.find((t) => t && String(t.tabName) === "首页"); if (home && "selectFlag" in home) home.selectFlag = 1; }
-        tt.data = kept; ch = true;
+        if (!kept.some((t) => t && t.selectFlag)) {
+          const home = kept.find((t) => t && String(t.tabName) === "首页");
+          if (home && "selectFlag" in home) home.selectFlag = 1;
+        }
+        tt.data = kept;
+        ch = true;
       }
     }
     return ch;
@@ -586,7 +1226,12 @@
     // 「钓个外卖 · 再享6折 · 领券中心 · 签到领券」横条（92 / Operation_Tags）、「超级补贴」（38 / HotProductFloor）
     const isAdFloor = (x) => {
       const bc = String((x && x.tnConfigVO && x.tnConfigVO.businessCode) || "");
-      return !!x && (String(x.floorStyle) === "92" || bc === "nearby_HourlyGo_Operation_Tags" || bc === "HourlyGo_HotProductFloor");
+      return (
+        !!x &&
+        (String(x.floorStyle) === "92" ||
+          bc === "nearby_HourlyGo_Operation_Tags" ||
+          bc === "HourlyGo_HotProductFloor")
+      );
     };
     // v16：京东外卖 App 里这两层原样保留（删空会让筛选栏盖住第一家店，留空壳又多一条白条）；京东 App 的秒送页照旧去掉
     const hcf = r.homeChannelFloorVOS;
@@ -602,7 +1247,11 @@
         const kept = tab.feedsDataVOList.filter(isStoreItem);
         if (kept.length && kept.length !== before) {
           tab.feedsDataVOList = kept;
-          if ("feedsTabDataSize" in tab) tab.feedsTabDataSize = typeof tab.feedsTabDataSize === "number" ? kept.length : String(kept.length); // 条数和列表对上（原来是字符串）
+          if ("feedsTabDataSize" in tab)
+            tab.feedsTabDataSize =
+              typeof tab.feedsTabDataSize === "number"
+                ? kept.length
+                : String(kept.length); // 条数和列表对上（原来是字符串）
           ch = true;
         }
       }
@@ -611,7 +1260,12 @@
   }
   // 店铺流里插播的横幅（今日特价 / 偏好助手 = CMS_Banner）、超市穿插（Retail_Hot_Products）
   function isStoreItem(x) {
-    return !!x && !/^HourlyGo_(?:CMS_Banner|Retail_Hot_Products\w*)$/.test(String((x.tnConfigVO && x.tnConfigVO.businessCode) || ""));
+    return (
+      !!x &&
+      !/^HourlyGo_(?:CMS_Banner|Retail_Hot_Products\w*)$/.test(
+        String((x.tnConfigVO && x.tnConfigVO.businessCode) || ""),
+      )
+    );
   }
   // v12：往下滑翻页（hours_feeds_page，第 2 页起）同样去插播；feedsTabDataSize 是累计条数，删几条就减几条
   function hoursFeedsPage(obj) {
@@ -623,7 +1277,8 @@
     r.data = kept;
     if (r.feedsTabDataSize != null && !isNaN(Number(r.feedsTabDataSize))) {
       const v = Math.max(0, Number(r.feedsTabDataSize) - n);
-      r.feedsTabDataSize = typeof r.feedsTabDataSize === "number" ? v : String(v);
+      r.feedsTabDataSize =
+        typeof r.feedsTabDataSize === "number" ? v : String(v);
     }
     return true;
   }
@@ -631,10 +1286,24 @@
     if (!Array.isArray(obj.floors)) return false;
     // v12：「每日赚钱 · 超级月卡 · 领券中心 · 亲密卡 · 签到领券」那一排 = newIconfloorTN
     const keepWallet = !!args.keep_wallet;
-    const isWmWallet = (f) => f.mId === "newWalletIdFloor" || f.refId === "newWalletIdFloor" || /walletFloor|threeInOneFloor|simpleCardFloor/i.test(String((f.data && f.data.tnConfig && f.data.tnConfig.templateId) || ""));
-    obj.floors = obj.floors.filter((f) => f && (keepWallet || !isWmWallet(f)) && f.mId !== "recommendfloor" && f.refId !== "newIconfloorTN");
-    const TNW = keepWallet ? ["newsInfo", "cardList", "cardListStatic"] : ["newsInfo", "cardList", "cardListStatic", "walletList"];
-    for (const f of obj.floors) if (f.data && f.data.tnData) del(f.data.tnData, TNW);
+    const isWmWallet = (f) =>
+      f.mId === "newWalletIdFloor" ||
+      f.refId === "newWalletIdFloor" ||
+      /walletFloor|threeInOneFloor|simpleCardFloor/i.test(
+        String((f.data && f.data.tnConfig && f.data.tnConfig.templateId) || ""),
+      );
+    obj.floors = obj.floors.filter(
+      (f) =>
+        f &&
+        (keepWallet || !isWmWallet(f)) &&
+        f.mId !== "recommendfloor" &&
+        f.refId !== "newIconfloorTN",
+    );
+    const TNW = keepWallet
+      ? ["newsInfo", "cardList", "cardListStatic"]
+      : ["newsInfo", "cardList", "cardListStatic", "walletList"];
+    for (const f of obj.floors)
+      if (f.data && f.data.tnData) del(f.data.tnData, TNW);
     return true;
   }
   function dianping(obj) {
@@ -644,18 +1313,32 @@
     if (d.searchDTO && del(d.searchDTO, ["searchWords"])) ch = true;
     if (d.wishlistDTO && del(d.wishlistDTO, ["bubbleTip"])) ch = true;
     if (Array.isArray(d.tabList)) {
-      d.tabList = d.tabList.filter((t) => t && (t.code === "recommendation" || t.code === "find_food")).map((t) => {
-        if (t.code === "recommendation" && Array.isArray(t.dpHomeFeedTabResultDTOList)) t.dpHomeFeedTabResultDTOList = t.dpHomeFeedTabResultDTOList.slice(0, 2);
-        t.dpHomeBannerResultDTOList = [];
-        return t;
-      });
+      d.tabList = d.tabList
+        .filter(
+          (t) => t && (t.code === "recommendation" || t.code === "find_food"),
+        )
+        .map((t) => {
+          if (
+            t.code === "recommendation" &&
+            Array.isArray(t.dpHomeFeedTabResultDTOList)
+          )
+            t.dpHomeFeedTabResultDTOList = t.dpHomeFeedTabResultDTOList.slice(
+              0,
+              2,
+            );
+          t.dpHomeBannerResultDTOList = [];
+          return t;
+        });
       ch = true;
     }
     return ch;
   }
-  function tabHomeInfo(obj) { return obj.result ? del(obj.result, ["iconInfo", "roofTop"]) : false; }
+  function tabHomeInfo(obj) {
+    return obj.result ? del(obj.result, ["iconInfo", "roofTop"]) : false;
+  }
   function floorDataForColor(obj) {
-    if (!obj.CHANNEL_FLOOR_RES || !obj.CHANNEL_FLOOR_RES.itemDataMap) return false;
+    if (!obj.CHANNEL_FLOOR_RES || !obj.CHANNEL_FLOOR_RES.itemDataMap)
+      return false;
     obj.CHANNEL_FLOOR_RES.itemDataMap = {};
     return true;
   }
@@ -667,21 +1350,48 @@
     const ITEMS = [
       { k: "top_keep_tejia", n: "首页顶栏保留「特价」", d: "关掉就没有特价页" },
       { k: "top_keep_new", n: "首页顶栏保留「新品」" },
-      { k: "keep_wallet", n: "「我的」页保留钱包", d: "白条、金条、银行卡、钱包那一栏，京东和京东外卖都算" }
+      {
+        k: "keep_wallet",
+        n: "「我的」页保留钱包",
+        d: "白条、金条、银行卡、钱包那一栏，京东和京东外卖都算",
+      },
     ];
-    const reply = (status, type, b) => echo(status, { "Content-Type": type, "Cache-Control": "no-store, no-cache, must-revalidate" }, b);
+    const reply = (status, type, b) =>
+      echo(
+        status,
+        {
+          "Content-Type": type,
+          "Cache-Control": "no-store, no-cache, must-revalidate",
+        },
+        b,
+      );
     const readReqJson = () => {
       if (!$request) return null;
       let raw = typeof $request.body === "string" ? $request.body : "";
       if (!raw && $request.bodyBytes) {
         try {
-          const u8 = $request.bodyBytes instanceof Uint8Array ? $request.bodyBytes : new Uint8Array($request.bodyBytes);
-          if (typeof TextDecoder !== "undefined") raw = new TextDecoder("utf-8").decode(u8);
-          else { let s = ""; for (let i = 0; i < u8.length; i++) s += String.fromCharCode(u8[i]); raw = decodeURIComponent(escape(s)); }
-        } catch (_) { raw = ""; }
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
       }
       if (!raw) return null;
-      try { const o = JSON.parse(raw); return o && typeof o === "object" ? o : null; } catch (_) { return null; }
+      try {
+        const o = JSON.parse(raw);
+        return o && typeof o === "object" ? o : null;
+      } catch (_) {
+        return null;
+      }
     };
     if (/\/jdpure\/save(?:\?|$)/.test(url)) {
       const inc = readReqJson() || {};
@@ -690,42 +1400,70 @@
         for (const pair of url.slice(qIdx + 1).split("&")) {
           const eq = pair.indexOf("=");
           if (eq <= 0) continue;
-          let k = pair.slice(0, eq), v = pair.slice(eq + 1);
-          try { k = decodeURIComponent(k); v = decodeURIComponent(v); } catch (_) {}
+          let k = pair.slice(0, eq),
+            v = pair.slice(eq + 1);
+          try {
+            k = decodeURIComponent(k);
+            v = decodeURIComponent(v);
+          } catch (_) {}
           if (k && v !== "") inc[k] = Number(v) ? 1 : 0;
         }
       }
       const clean = {};
-      for (const it of ITEMS) if (it.k in inc) clean[it.k] = Number(inc[it.k]) ? 1 : 0;
-      if (!Object.keys(clean).length) return reply(400, "application/json", '{"ok":false}');
+      for (const it of ITEMS)
+        if (it.k in inc) clean[it.k] = Number(inc[it.k]) ? 1 : 0;
+      if (!Object.keys(clean).length)
+        return reply(400, "application/json", '{"ok":false}');
       const payload = JSON.stringify(clean);
       writeStore(payload, SETTINGS_KEY);
       let ok = true;
       if (store) {
         try {
           const check = JSON.parse(readStore(SETTINGS_KEY) || "null");
-          ok = !!check && ITEMS.every((it) => !(it.k in clean) || Number(check[it.k]) === clean[it.k]);
-        } catch (_) { ok = false; }
+          ok =
+            !!check &&
+            ITEMS.every(
+              (it) => !(it.k in clean) || Number(check[it.k]) === clean[it.k],
+            );
+        } catch (_) {
+          ok = false;
+        }
       }
-      return reply(ok ? 200 : 400, "application/json", JSON.stringify({ ok, cur: clean }));
+      return reply(
+        ok ? 200 : 400,
+        "application/json",
+        JSON.stringify({ ok, cur: clean }),
+      );
     }
-    if (/\/jdpure\/reset(?:\?|$)/.test(url)) { writeStore(null, SETTINGS_KEY); return reply(200, "application/json", '{"ok":true}'); }
-    const data = JSON.stringify({ items: ITEMS, cur: args, saved: !!saved, qx: IS_QX, loon: IS_LOON }).replace(/</g, "\\u003c");
-    const html = '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover"><title>去广告设置</title><style>' +
-      ':root{--bg:#f2f2f7;--card:#fff;--fg:#1c1c1e;--sub:#8e8e93;--line:#e5e5ea;--acc:#ff3b30}' +
-      '@media(prefers-color-scheme:dark){:root{--bg:#000;--card:#1c1c1e;--fg:#f2f2f7;--line:#38383a}}' +
+    if (/\/jdpure\/reset(?:\?|$)/.test(url)) {
+      writeStore(null, SETTINGS_KEY);
+      return reply(200, "application/json", '{"ok":true}');
+    }
+    const data = JSON.stringify({
+      items: ITEMS,
+      cur: args,
+      saved: !!saved,
+      qx: IS_QX,
+      loon: IS_LOON,
+    }).replace(/</g, "\\u003c");
+    const html =
+      '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover"><title>去广告设置</title><style>' +
+      ":root{--bg:#f2f2f7;--card:#fff;--fg:#1c1c1e;--sub:#8e8e93;--line:#e5e5ea;--acc:#ff3b30}" +
+      "@media(prefers-color-scheme:dark){:root{--bg:#000;--card:#1c1c1e;--fg:#f2f2f7;--line:#38383a}}" +
       '*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}body{margin:0;background:var(--bg);color:var(--fg);font:16px -apple-system,"PingFang SC",sans-serif;padding:12px 16px calc(96px + env(safe-area-inset-bottom))}' +
-      '.card{background:var(--card);border-radius:12px;overflow:hidden;margin-top:8px}.row{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:12px 16px;border-top:1px solid var(--line)}.row:first-child{border-top:0}' +
-      '.d{font-size:12px;color:var(--sub);margin-top:3px}.sw{position:relative;width:51px;height:31px;flex:none}.sw input{display:none}' +
+      ".card{background:var(--card);border-radius:12px;overflow:hidden;margin-top:8px}.row{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:12px 16px;border-top:1px solid var(--line)}.row:first-child{border-top:0}" +
+      ".d{font-size:12px;color:var(--sub);margin-top:3px}.sw{position:relative;width:51px;height:31px;flex:none}.sw input{display:none}" +
       '.sw i{position:absolute;inset:0;border-radius:31px;background:var(--line)}.sw i:after{content:"";position:absolute;left:2px;top:2px;width:27px;height:27px;border-radius:50%;background:#fff;box-shadow:0 2px 4px rgba(0,0,0,.2);transition:transform .15s}' +
-      '.sw input:checked+i{background:#34c759}.sw input:checked+i:after{transform:translateX(20px)}' +
-      '.bar{position:fixed;left:0;right:0;bottom:0;display:flex;gap:10px;padding:10px 16px calc(10px + env(safe-area-inset-bottom));background:var(--bg)}' +
-      '.bar button{flex:1;height:46px;border:0;border-radius:12px;font-size:16px;font-weight:600;white-space:nowrap}.save{background:var(--acc);color:#fff}.reset{background:var(--card);color:var(--fg)}' +
-      '.note{font-size:12px;color:var(--sub);margin:8px 4px}#toast{position:fixed;left:50%;top:40%;transform:translateX(-50%);background:rgba(0,0,0,.8);color:#fff;padding:10px 18px;border-radius:10px;font-size:14px;display:none}' +
+      ".sw input:checked+i{background:#34c759}.sw input:checked+i:after{transform:translateX(20px)}" +
+      ".bar{position:fixed;left:0;right:0;bottom:0;display:flex;gap:10px;padding:10px 16px calc(10px + env(safe-area-inset-bottom));background:var(--bg)}" +
+      ".bar button{flex:1;height:46px;border:0;border-radius:12px;font-size:16px;font-weight:600;white-space:nowrap}.save{background:var(--acc);color:#fff}.reset{background:var(--card);color:var(--fg)}" +
+      ".note{font-size:12px;color:var(--sub);margin:8px 4px}#toast{position:fixed;left:50%;top:40%;transform:translateX(-50%);background:rgba(0,0,0,.8);color:#fff;padding:10px 18px;border-radius:10px;font-size:14px;display:none}" +
       '</style></head><body><div class="note" id="src"></div><div class="card" id="app"></div>' +
       '<div class="note">其余去广告功能一直开着。保存后把京东划掉重新打开生效；这里的设置优先于 Surge / Loon 里的参数，点「恢复默认」回到模块或插件参数（Quantumult X 没有模块参数，回到默认）。</div>' +
       '<div class="bar"><button class="reset" id="reset">恢复默认</button><button class="save" id="save">保存</button></div><div id="toast"></div>' +
-      '<script>var D=' + data + ';var V={};var CBS={};D.items.forEach(function(it){V[it.k]=D.cur[it.k]?1:0});' +
+      "<script>var D=" +
+      data +
+      ";var V={};var CBS={};D.items.forEach(function(it){V[it.k]=D.cur[it.k]?1:0});" +
       'var src=document.getElementById("src");src.textContent=D.saved?"当前用的是这里保存过的设置":(D.qx?"当前用的是默认设置":(D.loon?"当前用的是 Loon 插件参数":"当前用的是 Surge 模块参数"));' +
       'var app=document.getElementById("app");D.items.forEach(function(it){var r=document.createElement("div");r.className="row";' +
       'var t=document.createElement("div");t.textContent=it.n;if(it.d){var s=document.createElement("div");s.className="d";s.textContent=it.d;t.appendChild(s)}r.appendChild(t);' +
@@ -734,8 +1472,12 @@
       'function toast(m){var t=document.getElementById("toast");t.textContent=m;t.style.display="block";setTimeout(function(){t.style.display="none"},1600)}' +
       'document.getElementById("save").onclick=function(){D.items.forEach(function(it){if(CBS[it.k])V[it.k]=CBS[it.k].checked?1:0});var qs=D.items.map(function(it){return encodeURIComponent(it.k)+"="+(V[it.k]?1:0)}).join("&")+"&_t="+Date.now();fetch("/jdpure/save?"+qs,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(V)}).then(function(r){return r.json()}).then(function(j){if(j&&j.ok){if(j.cur)D.items.forEach(function(it){if(it.k in j.cur){V[it.k]=j.cur[it.k]?1:0;if(CBS[it.k])CBS[it.k].checked=!!V[it.k]}});toast("已保存，重开京东生效");src.textContent="当前用的是这里保存过的设置"}else{toast("保存失败")}}).catch(function(){toast("保存失败：代理软件没接住请求")})};' +
       'var armed=0;document.getElementById("reset").onclick=function(){var b=this;if(!armed){armed=1;b.textContent="再点一次确认";setTimeout(function(){armed=0;b.textContent="恢复默认"},2500);return}fetch("/jdpure/reset?_t="+Date.now()).then(function(r){return r.json()}).then(function(j){if(j&&j.ok){toast("已恢复默认，重开京东生效");setTimeout(function(){location.replace("/jdpure/settings?_t="+Date.now())},700)}else{toast("恢复默认失败")}}).catch(function(){toast("恢复默认失败：代理软件没接住请求")})};' +
-      '</script></body></html>';
+      "</script></body></html>";
     return reply(200, "text/html; charset=utf-8", html);
   }
 }
-try { jdpure(); } catch (_) { $done({}); }
+try {
+  jdpure();
+} catch (_) {
+  $done({});
+}

  ```
  </details>
- 处理 Res/ThirdParty/parsed/Hey-sayiwanna/PDDPure.v11.js · 更新成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -11,18 +11,46 @@
 // v3：去掉个人中心底部「优惠券即将过期」红包横幅（personal_banner）；商品页右下角「问一问」AI 按钮可选隐藏（默认保留）；
 //     商品页没有要删的内容时不解析、不重写（大响应更快）；同一份脚本兼容 Quantumult X（PDDPure.qx.conf），Surge 下其余行为不变
 (() => {
-  const url = (typeof $request !== "undefined" && $request && $request.url) || "";
-  const IS_QX = typeof $task !== "undefined" || (typeof $prefs !== "undefined" && typeof $persistentStore === "undefined");
+  const url =
+    (typeof $request !== "undefined" && $request && $request.url) || "";
+  const IS_QX =
+    typeof $task !== "undefined" ||
+    (typeof $prefs !== "undefined" && typeof $persistentStore === "undefined");
   // v5：App 内「去广告设置」
   const SET_KEY = "PDDPure_settings";
-  const SET_URL = "https://m.pinduoduo.net/pddpure/settings.html";  // 拼多多会把站内网页统一换到 m.pinduoduo.net 打开
-  const SET_ICON = "https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/pddpure-settings.png";
+  const SET_URL = "https://m.pinduoduo.net/pddpure/settings.html"; // 拼多多会把站内网页统一换到 m.pinduoduo.net 打开
+  const SET_ICON =
+    "https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/PDD/pddpure-settings.png";
   const REPO_URL = "https://github.com/Hey-sayiwanna/Surge-Modules";
-  const rStore = (k) => { try { return IS_QX ? $prefs.valueForKey(k) : $persistentStore.read(k); } catch (_) { return null; } };
-  const wStore = (v, k) => { try { return IS_QX ? $prefs.setValueForKey(v, k) : $persistentStore.write(v, k); } catch (_) { return false; } };
-  const getCfg = () => { try { const o = JSON.parse(rStore(SET_KEY) || "{}"); return o && typeof o === "object" ? o : {}; } catch (_) { return {}; } };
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
   // 所有开关的默认值（show_* 为 true = 显示）
-  const DEFAULTS = { show_icons: false, show_subsidy: false, top_opts: 2, show_ai: true };
+  const DEFAULTS = {
+    show_icons: false,
+    show_subsidy: false,
+    top_opts: 2,
+    show_ai: true,
+  };
   const normCfg = (o) => {
     o = o && typeof o === "object" ? o : {};
     const t = Number(o.top_opts);
@@ -30,19 +58,36 @@
       show_icons: o.show_icons === true,
       show_subsidy: o.show_subsidy === true,
       top_opts: t === 0 || t === 1 || t === 2 ? t : DEFAULTS.top_opts,
-      show_ai: o.show_ai !== false
+      show_ai: o.show_ai !== false,
     };
   };
   const cfg = normCfg(getCfg());
 
   // 0. 请求阶段：Quantumult X 没有 Map Local，这几个需要特定内容的本地应答由脚本直接给出（内容与 Surge 版 Map Local 一致）
   if (typeof $response === "undefined") {
-    if (/^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com|mobile\.pinduoduo\.com)\/pddpure\//.test(url)) return settingsPage();
+    if (
+      /^https?:\/\/(?:m\.pinduoduo\.net|mobile\.yangkeduo\.com|mobile\.pinduoduo\.com)\/pddpure\//.test(
+        url,
+      )
+    )
+      return settingsPage();
     const LOCAL = [
-      [/\/api\/growth\/nagato\/app\/index\/gather(?:\?|$)/, '{"newer_index_banner":{"valid_data":false},"push_banner":{"valid_data":false}}'],
-      [/\/api\/light\/live_tab\/query\/live_red_dot(?:\?|$)/, '{"success":true,"error_code":1000000,"result":{"red_dot_result_list":[]}}'],
-      [/\/api\/(?:aquarius|flow)\/hungary\/(?:window\/)?global\//, '{"result":{"list":[]},"list":[]}'],
-      [/\/api\/(?:oak\/integration\/render\/banner_popup|goods_detail_lego_pages\/get_config\/banner_popup)(?:\?|$)/, '{}']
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
     ];
     for (const [re, b] of LOCAL) {
       if (re.test(url)) {
@@ -54,7 +99,11 @@
     }
     return $done({});
   }
-  if (!$response || typeof $response.body !== "string" || $response.body.length < 2) {
+  if (
+    !$response ||
+    typeof $response.body !== "string" ||
+    $response.body.length < 2
+  ) {
     return $done({});
   }
   const rawBody = $response.body;
@@ -69,14 +118,16 @@
     keep_subsidy: cfg.show_subsidy ? 1 : 0,
     clean_personal: 1,
     clean_feed_ad: 1,
-    hide_ai: cfg.show_ai ? 0 : 1
+    hide_ai: cfg.show_ai ? 0 : 1,
   };
 
   // 2. 词法级 64 位长整数无损 JSON 解析与序列化（先跳过双引号字符串字面量，防止误改内嵌字符串中的长数字导致 JSON.parse 失败）
   const JSON_TOKEN_BIGINT_RE = /"(?:\\.|[^"\\])*"|(-?\d{16,})(?!\s*[.eE\d])/g;
   const BIGINT_UNQUOTE_RE = /"__PDD_BI_(-?\d{16,})__"/g;
   function parseSafe(str) {
-    const safeStr = str.replace(JSON_TOKEN_BIGINT_RE, (match, num) => (num ? `"__PDD_BI_${num}__"` : match));
+    const safeStr = str.replace(JSON_TOKEN_BIGINT_RE, (match, num) =>
+      num ? `"__PDD_BI_${num}__"` : match,
+    );
     return JSON.parse(safeStr);
   }
   function stringifySafe(obj) {
@@ -84,7 +135,10 @@
   }
 
   function cleanLinkPage(link) {
-    return String(link || "").split("?")[0].split("#")[0].replace(/^\/+/, "");
+    return String(link || "")
+      .split("?")[0]
+      .split("#")[0]
+      .replace(/^\/+/, "");
   }
 
   try {
@@ -92,17 +146,27 @@
     if (url.includes("/api/brand-hermes-special-api/widget/getall")) {
       const w = parseSafe(rawBody);
       let hit = false;
-      if (w && w.result && typeof w.result === "object" && !Array.isArray(w.result)) {
+      if (
+        w &&
+        w.result &&
+        typeof w.result === "object" &&
+        !Array.isArray(w.result)
+      ) {
         for (const k of Object.keys(w.result)) {
           // float_widgets 等挂件、弹窗、底部条；其它（如 external-data 的数据）不动
-          if (/widget|pop|float|bar|notify|atmosphere|group/i.test(k)) { delete w.result[k]; hit = true; }
+          if (/widget|pop|float|bar|notify|atmosphere|group/i.test(k)) {
+            delete w.result[k];
+            hit = true;
+          }
         }
       }
       return $done(hit ? { body: stringifySafe(w) } : {});
     }
     // 快递包裹红包推广秒空
     if (url.includes("/waybill/red_packet/goods_list")) {
-      return $done({ body: rawBody.replace(/"list"\s*:\s*\[[\s\S]*\]/, '"list":[]') });
+      return $done({
+        body: rawBody.replace(/"list"\s*:\s*\[[\s\S]*\]/, '"list":[]'),
+      });
     }
 
     // 首页与分类瀑布流 (/api/alexa/cells/hub/v3) 极速直通预检：
@@ -111,16 +175,27 @@
     // 这里仅在存在显式广告角标 (need_ad_logo:true) 或非商品横幅卡片时才介入过滤，其余正常商品流 0ms 原样直通！
     if (url.includes("/api/alexa/cells/hub/")) {
       if (!args.clean_feed_ad) return $done({});
-      if (!rawBody.includes('"need_ad_logo":true') && !rawBody.includes('"card_type"')) {
+      if (
+        !rawBody.includes('"need_ad_logo":true') &&
+        !rawBody.includes('"card_type"')
+      ) {
         const quickObj = parseSafe(rawBody);
         const gl = quickObj && quickObj.data && quickObj.data.goods_list;
         if (!Array.isArray(gl)) return $done({});
         const hasNonGoodsBanner = gl.some(
-          (it) => !it || (it.type !== undefined && it.type !== 0 && !(it.data && it.data.goods_id))
+          (it) =>
+            !it ||
+            (it.type !== undefined &&
+              it.type !== 0 &&
+              !(it.data && it.data.goods_id)),
         );
         if (!hasNonGoodsBanner) return $done({});
         quickObj.data.goods_list = gl.filter(
-          (it) => it && (it.type === undefined || it.type === 0 || Boolean(it.data && it.data.goods_id))
+          (it) =>
+            it &&
+            (it.type === undefined ||
+              it.type === 0 ||
+              Boolean(it.data && it.data.goods_id)),
         );
         return $done({ body: stringifySafe(quickObj) });
       }
@@ -129,7 +204,11 @@
     // 商品详情页响应动辄几百 KB：没有要删的字段时直接放行，不解析、不重写
     if (url.includes("/api/oak/integration/render")) {
       const needAi = args.hide_ai && rawBody.includes('"ai_entrance"');
-      if (!needAi && !/"(?:bottom_section_list|bottom_section|float_info)"/.test(rawBody)) return $done({});
+      if (
+        !needAi &&
+        !/"(?:bottom_section_list|bottom_section|float_info)"/.test(rawBody)
+      )
+        return $done({});
     }
 
     const obj = parseSafe(rawBody);
@@ -166,7 +245,13 @@
         }
 
         // 清除底栏与顶栏大促皮肤
-        for (const skinKey of ["bottom_skin", "selected_bottom_skin", "top_skin", "icon_set_skin", "home_screen_skin"]) {
+        for (const skinKey of [
+          "bottom_skin",
+          "selected_bottom_skin",
+          "top_skin",
+          "icon_set_skin",
+          "home_screen_skin",
+        ]) {
           if (skinKey in res) {
             delete res[skinKey];
             modified = true;
@@ -178,7 +263,12 @@
         if (Array.isArray(res.all_top_opts)) {
           if (args.clean_top_opts === 1) {
             const onlyRec = res.all_top_opts.filter(
-              (o) => o && (o.tab_id === 1 || o.id === 0 || o.opt_name === "推荐" || cleanLinkPage(o.url) === "index.html")
+              (o) =>
+                o &&
+                (o.tab_id === 1 ||
+                  o.id === 0 ||
+                  o.opt_name === "推荐" ||
+                  cleanLinkPage(o.url) === "index.html"),
             );
             if (onlyRec.length > 0) {
               for (const item of onlyRec) {
@@ -210,14 +300,21 @@
         // (c) 首页中部十宫格与 8.34.0 横滑金刚区去除（icon_set / slide_icon_set / icon_fold_zone）
         if (args.hide_icon_set) {
           for (const ik of ["icon_set", "slide_icon_set", "icon_fold_zone"]) {
-            if (ik in res) { delete res[ik]; modified = true; }
+            if (ik in res) {
+              delete res[ik];
+              modified = true;
+            }
           }
         }
 
         // (d) 彻底去除首页顶部「多多买菜（明天达）」「百亿补贴（大牌正品）」双横卡、双12大促横幅、新人专区与搜索框预填广告词
         if (args.hide_banners) {
           res.carousel_banner_visible = false;
-          if (res.template_ext && typeof res.template_ext === "object" && res.template_ext.is_show_mc) {
+          if (
+            res.template_ext &&
+            typeof res.template_ext === "object" &&
+            res.template_ext.is_show_mc
+          ) {
             res.template_ext.is_show_mc = false;
             modified = true;
           }
@@ -237,7 +334,7 @@
             "old_user_zone_dy",
             "old_user_zone_v2",
             "ad_module",
-            "timeline"
+            "timeline",
           ]) {
             if (directKey in res) {
               delete res[directKey];
@@ -245,7 +342,11 @@
             }
           }
           if (!args.keep_subsidy) {
-            for (const subKey of ["billion_subsidy_entrance", "billion_subsidy_entrance_dy", "billion_subsidy_entrance_lite"]) {
+            for (const subKey of [
+              "billion_subsidy_entrance",
+              "billion_subsidy_entrance_dy",
+              "billion_subsidy_entrance_lite",
+            ]) {
               if (subKey in res) {
                 delete res[subKey];
                 modified = true;
@@ -276,7 +377,7 @@
               "recommend_fresh_info",
               "recommend_fresh_info_lite",
               "fresh_info",
-              "maicai_entrance"
+              "maicai_entrance",
             ]);
             if (args.hide_icon_set) {
               dropModules.add("icon_set");
@@ -293,13 +394,18 @@
               if (!m || !m.module_name) return false;
               const mn = String(m.module_name);
               if (dropModules.has(mn)) return false;
-              if (mn.includes("fresh_info") || mn.includes("maicai")) return false;
-              if (!args.keep_subsidy && mn.includes("billion_subsidy")) return false;
+              if (mn.includes("fresh_info") || mn.includes("maicai"))
+                return false;
+              if (!args.keep_subsidy && mn.includes("billion_subsidy"))
+                return false;
               return true;
             });
             if (res.module_order.length !== beforeLen) modified = true;
           }
-          if (res.search_bar_hot_query && typeof res.search_bar_hot_query === "object") {
+          if (
+            res.search_bar_hot_query &&
+            typeof res.search_bar_hot_query === "object"
+          ) {
             res.search_bar_hot_query.hotqs = [];
             res.search_bar_hot_query.items = [];
             delete res.search_bar_hot_query.shade;
@@ -312,14 +418,25 @@
 
     // 4. 首页信息流瀑布流精准去显式广告卡（保留所有正常商品，确保下拉刷新与翻页 100% 顺畅）
     else if (url.includes("/api/alexa/cells/hub/")) {
-      if (args.clean_feed_ad && obj.data && Array.isArray(obj.data.goods_list)) {
+      if (
+        args.clean_feed_ad &&
+        obj.data &&
+        Array.isArray(obj.data.goods_list)
+      ) {
         const before = obj.data.goods_list.length;
         obj.data.goods_list = obj.data.goods_list.filter((item) => {
           if (!item) return false;
           const d = item.data || {};
-          if (item.need_ad_logo === true || d.need_ad_logo === true) return false;
-          if (item.type !== undefined && item.type !== 0 && !d.goods_id) return false;
-          if (item.card_type && item.card_type !== "goods" && /ad|banner|subject|marketing/i.test(String(item.card_type))) return false;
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
           return true;
         });
         if (obj.data.goods_list.length !== before) modified = true;
@@ -332,13 +449,24 @@
     else if (url.includes("/api/philo/personal/hub")) {
       if (args.clean_personal) {
         for (const k of [
-          "monthly_card_entrance", "personal_center_style_v2_vo",
-          "activity_section", "floating_window", "marketing_banner_vo",
-          "irregular_banner", "new_user_zone", "recommend_header",
-          "personal_banner"
+          "monthly_card_entrance",
+          "personal_center_style_v2_vo",
+          "activity_section",
+          "floating_window",
+          "marketing_banner_vo",
+          "irregular_banner",
+          "new_user_zone",
+          "recommend_header",
+          "personal_banner",
         ]) {
-          if (k in obj) { delete obj[k]; modified = true; }
-          if (obj.result && k in obj.result) { delete obj.result[k]; modified = true; }
+          if (k in obj) {
+            delete obj[k];
+            modified = true;
+          }
+          if (obj.result && k in obj.result) {
+            delete obj.result[k];
+            modified = true;
+          }
         }
         const target = obj.result || obj;
         if (target.icon_set && typeof target.icon_set === "object") {
@@ -350,23 +478,37 @@
             delete target.icon_set.service_section;
             modified = true;
           }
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
             modified = true;
           }
         }
         if (target.order_section && typeof target.order_section === "object") {
-          for (const ok of ["banner", "order_banner", "promotion_banner", "marketing_tip", "foot_banner"]) {
+          for (const ok of [
+            "banner",
+            "order_banner",
+            "promotion_banner",
+            "marketing_tip",
+            "foot_banner",
+          ]) {
             if (ok in target.order_section) {
               delete target.order_section[ok];
               modified = true;
@@ -376,10 +518,19 @@
       }
       // v5：服务区（专属客服 / 收货地址 / 设置）最后加一个「去广告设置」
       const pt = obj.result || obj;
-      if (pt.icon_set && Array.isArray(pt.icon_set.third_personal_icons) &&
-          !pt.icon_set.third_personal_icons.some((ic) => ic && ic.app_name === "pddpure_settings")) {
+      if (
+        pt.icon_set &&
+        Array.isArray(pt.icon_set.third_personal_icons) &&
+        !pt.icon_set.third_personal_icons.some(
+          (ic) => ic && ic.app_name === "pddpure_settings",
+        )
+      ) {
         pt.icon_set.third_personal_icons.push({
-          title: "去广告设置", image: SET_ICON, link: SET_URL, log_sn: 99981, app_name: "pddpure_settings"
+          title: "去广告设置",
+          image: SET_ICON,
+          link: SET_URL,
+          log_sn: 99981,
+          app_name: "pddpure_settings",
         });
         modified = true;
       }
@@ -387,16 +538,27 @@
 
     // 6. 商品详情页、搜索页与订单列表去冗余推荐
     else if (url.includes("/api/oak/integration/render")) {
-      if ("bottom_section_list" in obj) { delete obj.bottom_section_list; modified = true; }
+      if ("bottom_section_list" in obj) {
+        delete obj.bottom_section_list;
+        modified = true;
+      }
       if (obj.ui && typeof obj.ui === "object") {
-        if ("bottom_section" in obj.ui) { delete obj.ui.bottom_section; modified = true; }
+        if ("bottom_section" in obj.ui) {
+          delete obj.ui.bottom_section;
+          modified = true;
+        }
         if (obj.ui.live_section && "float_info" in obj.ui.live_section) {
           delete obj.ui.live_section.float_info;
           modified = true;
         }
       }
       // 商品页右下角「问一问」AI 助手按钮（及顶栏 / 浮层入口），参数开启才去掉
-      if (args.hide_ai && obj.control && typeof obj.control === "object" && "ai_entrance" in obj.control) {
+      if (
+        args.hide_ai &&
+        obj.control &&
+        typeof obj.control === "object" &&
+        "ai_entrance" in obj.control
+      ) {
         delete obj.control.ai_entrance;
         obj.control.ai_assistant_enable = false;
         modified = true;
@@ -415,13 +577,19 @@
         }
       }
     } else if (url.includes("/order/")) {
-      if ("marketing_banner_vo" in obj) { delete obj.marketing_banner_vo; modified = true; }
+      if ("marketing_banner_vo" in obj) {
+        delete obj.marketing_banner_vo;
+        modified = true;
+      }
       if (obj.shipping && "banner_above_recommend" in obj.shipping) {
         delete obj.shipping.banner_above_recommend;
         modified = true;
       }
     } else if (/\/search(?:\?|$)/.test(url)) {
-      if ("expansion" in obj) { delete obj.expansion; modified = true; }
+      if ("expansion" in obj) {
+        delete obj.expansion;
+        modified = true;
+      }
     }
 
     return $done(modified ? { body: stringifySafe(obj) } : {});
@@ -443,39 +611,75 @@
     if (/\/pddpure\/save/.test(url)) {
       const m = url.match(/[?&]d=([^&#]+)/);
       let inc = {};
-      try { inc = JSON.parse(decodeURIComponent((m && m[1]) || "") || "{}"); } catch (_) { return reply(400, "application/json; charset=utf-8", '{"ok":false}'); }
+      try {
+        inc = JSON.parse(decodeURIComponent((m && m[1]) || "") || "{}");
+      } catch (_) {
+        return reply(400, "application/json; charset=utf-8", '{"ok":false}');
+      }
       wStore(JSON.stringify(normCfg(inc)), SET_KEY);
       return reply(200, "application/json; charset=utf-8", '{"ok":true}');
     }
     const D = JSON.stringify(cfg);
     const DF = JSON.stringify(DEFAULTS);
     const issues = REPO_URL + "/issues";
-    const sw = (key, title, desc) => '<div class="row" data-k="' + key + '"><div><span>' + title + '</span><small>' + desc + '</small></div><div class="sw"></div></div>';
-    const html = '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,maximum-scale=1,user-scalable=no,viewport-fit=cover"><title>去广告设置</title><style>' +
-      ':root{--bg:#f2f2f7;--card:#fff;--fg:#1c1c1e;--sub:#8e8e93;--line:#e5e5ea;--seg:#e3e3e8;--segon:#fff;--acc:#e02e24}' +
-      '@media(prefers-color-scheme:dark){:root{--bg:#000;--card:#1c1c1e;--fg:#f2f2f7;--sub:#98989f;--line:#38383a;--seg:#2c2c2e;--segon:#636366}}' +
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
       '*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}body{margin:0;background:var(--bg);color:var(--fg);font:16px -apple-system,"PingFang SC",sans-serif;padding:12px 16px calc(96px + env(safe-area-inset-bottom))}' +
-      '.sec{font-size:13px;color:var(--sub);margin:18px 4px 8px}.sec:first-child{margin-top:6px}.card{background:var(--card);border-radius:12px;overflow:hidden}' +
-      '.row{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:13px 16px}.row+.row,.row+.blk,.blk+.row{border-top:.5px solid var(--line)}.row span,.blk span{font-size:15px}.row small,.blk small{display:block;font-size:12px;color:var(--sub);margin-top:3px;line-height:1.4}' +
+      ".sec{font-size:13px;color:var(--sub);margin:18px 4px 8px}.sec:first-child{margin-top:6px}.card{background:var(--card);border-radius:12px;overflow:hidden}" +
+      ".row{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:13px 16px}.row+.row,.row+.blk,.blk+.row{border-top:.5px solid var(--line)}.row span,.blk span{font-size:15px}.row small,.blk small{display:block;font-size:12px;color:var(--sub);margin-top:3px;line-height:1.4}" +
       '.sw{position:relative;flex:none;width:51px;height:31px;border-radius:16px;background:var(--line);transition:background .2s}.sw:after{content:"";position:absolute;top:2px;left:2px;width:27px;height:27px;border-radius:50%;background:#fff;box-shadow:0 2px 4px rgba(0,0,0,.2);transition:transform .2s}.on .sw{background:#34c759}.on .sw:after{transform:translateX(20px)}' +
-      '.blk{padding:13px 16px}.seg{display:flex;margin-top:10px;padding:2px;border-radius:9px;background:var(--seg)}.seg button{flex:1;height:32px;border:0;border-radius:7px;background:transparent;color:var(--fg);font-size:13px;white-space:nowrap}.seg button.on{background:var(--segon);font-weight:600;box-shadow:0 1px 3px rgba(0,0,0,.12)}' +
-      '.tip{padding:13px 16px;font-size:14px;line-height:1.6}.tip a{color:var(--acc);word-break:break-all}.tip button{margin-top:10px;height:32px;padding:0 12px;border-radius:8px;border:1px solid var(--line);background:transparent;color:var(--fg);font-size:13px}' +
-      '.note{font-size:12px;color:var(--sub);margin:10px 4px;line-height:1.5}#toast{position:fixed;left:50%;top:42%;transform:translateX(-50%);background:rgba(0,0,0,.82);color:#fff;padding:10px 18px;border-radius:10px;font-size:14px;display:none;z-index:99;white-space:nowrap}' +
-      '.bar{position:fixed;left:0;right:0;bottom:0;display:flex;gap:10px;padding:10px 16px calc(10px + env(safe-area-inset-bottom));background:var(--bg);border-top:.5px solid var(--line)}' +
-      '.bar button{flex:1;height:46px;border:0;border-radius:12px;font-size:16px;font-weight:600}.save{background:var(--acc);color:#fff}.reset{background:var(--card);color:var(--fg)}' +
-      '</style></head><body>' +
+      ".blk{padding:13px 16px}.seg{display:flex;margin-top:10px;padding:2px;border-radius:9px;background:var(--seg)}.seg button{flex:1;height:32px;border:0;border-radius:7px;background:transparent;color:var(--fg);font-size:13px;white-space:nowrap}.seg button.on{background:var(--segon);font-weight:600;box-shadow:0 1px 3px rgba(0,0,0,.12)}" +
+      ".tip{padding:13px 16px;font-size:14px;line-height:1.6}.tip a{color:var(--acc);word-break:break-all}.tip button{margin-top:10px;height:32px;padding:0 12px;border-radius:8px;border:1px solid var(--line);background:transparent;color:var(--fg);font-size:13px}" +
+      ".note{font-size:12px;color:var(--sub);margin:10px 4px;line-height:1.5}#toast{position:fixed;left:50%;top:42%;transform:translateX(-50%);background:rgba(0,0,0,.82);color:#fff;padding:10px 18px;border-radius:10px;font-size:14px;display:none;z-index:99;white-space:nowrap}" +
+      ".bar{position:fixed;left:0;right:0;bottom:0;display:flex;gap:10px;padding:10px 16px calc(10px + env(safe-area-inset-bottom));background:var(--bg);border-top:.5px solid var(--line)}" +
+      ".bar button{flex:1;height:46px;border:0;border-radius:12px;font-size:16px;font-weight:600}.save{background:var(--acc);color:#fff}.reset{background:var(--card);color:var(--fg)}" +
+      "</style></head><body>" +
       '<div class="sec">首页</div><div class="card">' +
-      sw("show_icons", "顶部横栏", "搜索框下面「限时秒杀 · 9块9特卖 …」那一排图标。打开：显示；关闭（默认）：不显示") +
-      sw("show_subsidy", "「百亿补贴」专区", "横栏下面「百亿补贴 · 官方补贴 100%正品」那一块商品。打开：显示；关闭（默认）：不显示") +
+      sw(
+        "show_icons",
+        "顶部横栏",
+        "搜索框下面「限时秒杀 · 9块9特卖 …」那一排图标。打开：显示；关闭（默认）：不显示",
+      ) +
+      sw(
+        "show_subsidy",
+        "「百亿补贴」专区",
+        "横栏下面「百亿补贴 · 官方补贴 100%正品」那一块商品。打开：显示；关闭（默认）：不显示",
+      ) +
       '<div class="blk"><span>顶部分类栏</span><small>「推荐 · 食品 · 水果 · 女装」那一排</small><div class="seg" id="topSeg"><button type="button" data-v="2">去掉图标（默认）</button><button type="button" data-v="1">只留推荐</button><button type="button" data-v="0">原样</button></div></div>' +
-      '</div>' +
+      "</div>" +
       '<div class="sec">商品页</div><div class="card">' +
-      sw("show_ai", "右下角「问一问」按钮", "打开（默认）：显示 AI 助手按钮；关闭：不显示") +
-      '</div>' +
-      '<div class="sec">广告又出现了？</div><div class="card"><div class="tip">拼多多的广告有一部分走自己的加密长连接，本模块目前是<b>按 IP 拦截</b>的。如果又出现广告，请配合 AI 查一下没被拦住的加密连接（IP 或域名），写明用的是 Wi-Fi 还是流量、哪家运营商，上报到仓库的 Issues 栏：<br><a href="' + issues + '">' + issues + '</a><br>仓库地址：<a href="' + REPO_URL + '">' + REPO_URL + '</a><br><button type="button" id="copy">复制 Issues 地址</button></div></div>' +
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
       '<div class="note">保存后把拼多多从后台划掉重新打开生效。Surge、Loon 都只认这一页的开关，模块 / 插件里不用再设参数。</div>' +
       '<div class="bar"><button type="button" class="reset" id="reset">恢复默认</button><button type="button" class="save" id="save">保存</button></div><div id="toast"></div>' +
-      '<script>var S=' + D + ',DF=' + DF + ';' +
+      "<script>var S=" +
+      D +
+      ",DF=" +
+      DF +
+      ";" +
       'var rows=document.querySelectorAll(".row[data-k]"),segs=document.querySelectorAll("#topSeg button");' +
       'function r(){for(var i=0;i<rows.length;i++){rows[i].className=S[rows[i].getAttribute("data-k")]?"row on":"row"}for(var j=0;j<segs.length;j++){segs[j].className=String(S.top_opts)===segs[j].getAttribute("data-v")?"on":""}}' +
       'for(var i=0;i<rows.length;i++){rows[i].onclick=function(){var k=this.getAttribute("data-k");S[k]=!S[k];r()}}' +
@@ -485,9 +689,11 @@
       'document.getElementById("save").onclick=function(){req("/pddpure/save?d="+encodeURIComponent(JSON.stringify(S))+"&t="+Date.now(),function(j){toast(j&&j.ok?"已保存，重开拼多多生效":"保存失败：代理软件没接管这个页面")})};' +
       'var armed=0;document.getElementById("reset").onclick=function(){var b=this;if(!armed){armed=1;b.textContent="再点一次确认";setTimeout(function(){armed=0;b.textContent="恢复默认"},2500);return}' +
       'req("/pddpure/reset?t="+Date.now(),function(j){toast(j&&j.ok?"已恢复默认":"恢复失败：代理软件没接管这个页面");if(j&&j.ok){S=JSON.parse(JSON.stringify(DF));r()}})};' +
-      'document.getElementById("copy").onclick=function(){var u="' + issues + '";function ok(){toast("已复制")}function fb(){var ta=document.createElement("textarea");ta.value=u;document.body.appendChild(ta);ta.select();try{document.execCommand("copy");ok()}catch(e){toast("复制失败，长按上面的地址复制")}document.body.removeChild(ta)}' +
-      'if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(u).then(ok,fb)}else fb()};' +
-      '</script></body></html>';
+      'document.getElementById("copy").onclick=function(){var u="' +
+      issues +
+      '";function ok(){toast("已复制")}function fb(){var ta=document.createElement("textarea");ta.value=u;document.body.appendChild(ta);ta.select();try{document.execCommand("copy");ok()}catch(e){toast("复制失败，长按上面的地址复制")}document.body.removeChild(ta)}' +
+      "if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(u).then(ok,fb)}else fb()};" +
+      "</script></body></html>";
     return reply(200, "text/html; charset=utf-8", html);
   }
 })();

  ```
  </details>
- 处理 Res/ThirdParty/parsed/Hey-sayiwanna/TaobaoFlashPure.v20.js · 更新成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -25,51 +25,123 @@
 //      精简：设置只读一次；网关本地应答的正则共用前缀；历史版本说明移到 git 提交记录
 function tbpure() {
   const IS_LOON = typeof $loon !== "undefined";
-  const IS_QX = !IS_LOON && (typeof $task !== "undefined" || (typeof $prefs !== "undefined" && typeof $persistentStore === "undefined"));
-  const url = (typeof $request !== "undefined" && $request && $request.url) || "";
-  const rStore = (k) => { try { return IS_QX ? $prefs.valueForKey(k) : $persistentStore.read(k); } catch (_) { return null; } };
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
   const wStore = (v, k) => {
     try {
-      if (IS_QX) return v ? $prefs.setValueForKey(v, k) : $prefs.removeValueForKey(k);
+      if (IS_QX)
+        return v ? $prefs.setValueForKey(v, k) : $prefs.removeValueForKey(k);
       return $persistentStore.write(v, k);
-    } catch (_) { return false; }
+    } catch (_) {
+      return false;
+    }
   };
   const echo = (status, type, body) => {
     const headers = { "Content-Type": type, "Cache-Control": "no-store" };
-    return IS_QX ? $done({ status: "HTTP/1.1 " + status + (status === 200 ? " OK" : " Bad Request"), headers, body })
-                 : $done({ response: { status, headers, body } });
+    return IS_QX
+      ? $done({
+          status:
+            "HTTP/1.1 " + status + (status === 200 ? " OK" : " Bad Request"),
+          headers,
+          body,
+        })
+      : $done({ response: { status, headers, body } });
   };
-  const SET_KEY = "TaobaoFlashPure_settings", POOL_KEY = "TaobaoFlashPure_kk_pool", FILT_KEY = "TaobaoFlashPure_filter_cache_mini";
+  const SET_KEY = "TaobaoFlashPure_settings",
+    POOL_KEY = "TaobaoFlashPure_kk_pool",
+    FILT_KEY = "TaobaoFlashPure_filter_cache_mini";
 
   // ── 请求阶段：去广告设置页；Loon / QX 的本地应答（Surge 用 Map Local，不会走到这里）──
   if (typeof $response === "undefined") {
     if (url.includes("/tbpure/")) return settingsPage();
     const OK = '"ret":["SUCCESS::调用成功"]';
-    const EMPTY_PAGE = '{"data":{"data":{},"structure":{"root":[]}},' + OK + ',"v":"1.0"}';
-    const GW = (p) => new RegExp("^https?:\\/\\/(?:[\\w-]+\\.)?ele\\.me\\/gw\\/mtop\\." + p);
+    const EMPTY_PAGE =
+      '{"data":{"data":{},"structure":{"root":[]}},' + OK + ',"v":"1.0"}';
+    const GW = (p) =>
+      new RegExp("^https?:\\/\\/(?:[\\w-]+\\.)?ele\\.me\\/gw\\/mtop\\." + p);
     const LOCAL = [
-      [GW("alsc\\.eleme\\.bootup\\.screen\\.data\\.get\\/"), '{"data":{"code":0,"data":{"fields":{"cacheStrategy":1,"items":[],"ext":{},"content":{"compareThresholdValue":0}},"items":[]},"message":"SUCCESS"},' + OK + ',"v":"1.0"}'],
-      [GW("alsc\\.eleme\\.trigger\\.respond(?:\\.v\\d+)?\\/"), '{"data":{"code":"500","errorName":"TRIGGER_DECISION_EMPTY","isSuccess":false,"msg":"触点供给决策空"},' + OK + ',"v":"1.0"}'],
-      [GW("alsc\\.eleme\\.trigger\\.opportunity\\.query\\/"), '{"data":{"code":"200","data":{"events":{},"features":[],"opportunities":[]},"errorName":"SUCCESS","isSuccess":true,"msg":"请求成功"},' + OK + ',"v":"1.0"}'],
-      [GW("alsc\\.card\\.carddatarecallfacade\\/.+?%22bizSource%22%3A%22app_popup%22"), '{"data":{"data":{},"resulFlag":true,"resultMsg":"SUCCESS"},' + OK + ',"v":"1.0"}'],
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
       [GW("alsc\\.eleme\\.(?:secondfloor|cart\\.feeds)\\/"), EMPTY_PAGE],
-      [GW("alsc\\.eleme\\.bottomtab\\/"), '{"data":{"fields":{},"userTracks":{}},' + OK + ',"v":"1.0"}'],
-      [GW("(?:o2o\\.ad(?:\\.(?:exposure|click)\\.get)?|life\\.ad\\.click\\.get|alsc\\.kbtcdp\\.ele\\.(?:feedback|batchfeedback)|alsc\\.notify\\.marketbanneruserfeedback|alsc\\.playgame\\.widget\\.token\\.query|alsc\\.eleme\\.miniapp\\.popup|eleme\\.bulletin|taobao\\.upp\\.service\\.gateway)\\/"), '{"data":{},' + OK + '}'],
-      [/^https?:\/\/(?:acs|guide-acs)\.m\.taobao\.com\/gw\/mtop\.(?:o2o\.ad\.gateway\.get|alibaba\.advertisementservice\.getadv|etao\.noah\.query\/.*tao_splash|fliggy\.crm\.screen\.(?:allresource|predict)|alimama\.etao\.config\.query\/.+?etao_advertise|film\.mtopadvertiseapi\.queryadvertise|taobao\.(?:wireless\.home\.splash|cloudvideo\.video\.query))/, '{"data":{},' + OK + '}']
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
     ];
-    for (const [re, body] of LOCAL) if (re.test(url)) return echo(200, body[0] === "{" ? "application/json" : "text/plain", body);
+    for (const [re, body] of LOCAL)
+      if (re.test(url))
+        return echo(
+          200,
+          body[0] === "{" ? "application/json" : "text/plain",
+          body,
+        );
     return $done({});
   }
 
   let raw = $response && $response.body;
   if (raw && typeof raw !== "string") {
-    try { raw = new TextDecoder("utf-8").decode(raw); } catch (_) { return $done({}); }
+    try {
+      raw = new TextDecoder("utf-8").decode(raw);
+    } catch (_) {
+      return $done({});
+    }
   }
   if (typeof raw !== "string" || raw.length < 10) return $done({});
 
   const del = (o, keys) => {
     let hit = false;
-    if (o && typeof o === "object") for (const k of keys) if (k in o && o[k] != null) { delete o[k]; hit = true; }
+    if (o && typeof o === "object")
+      for (const k of keys)
+        if (k in o && o[k] != null) {
+          delete o[k];
+          hit = true;
+        }
     return hit;
   };
   const filt = (o, k, keep) => {
@@ -92,13 +164,20 @@
         j++;
         while (s[j] === " ") j++;
         if (s[j] === "{" || s[j] === "[") {
-          let depth = 0, inStr = false;
+          let depth = 0,
+            inStr = false;
           for (let q = j; q < to; q++) {
             const c = s[q];
-            if (inStr) { if (c === "\\") q++; else if (c === '"') inStr = false; continue; }
+            if (inStr) {
+              if (c === "\\") q++;
+              else if (c === '"') inStr = false;
+              continue;
+            }
             if (c === '"') inStr = true;
             else if (c === "{" || c === "[") depth++;
-            else if (c === "}" || c === "]") { if (--depth === 0) return { k: i, start: j, end: q + 1 }; }
+            else if (c === "}" || c === "]") {
+              if (--depth === 0) return { k: i, start: j, end: q + 1 };
+            }
           }
           return null;
         }
@@ -110,26 +189,42 @@
   // 数组原文 [start, end) 里每个元素的起止位置
   const elems = (s, start, end) => {
     const out = [];
-    let depth = 0, inStr = false, b = -1;
+    let depth = 0,
+      inStr = false,
+      b = -1;
     for (let q = start + 1; q < end - 1; q++) {
       const c = s[q];
-      if (inStr) { if (c === "\\") q++; else if (c === '"') inStr = false; continue; }
+      if (inStr) {
+        if (c === "\\") q++;
+        else if (c === '"') inStr = false;
+        continue;
+      }
       if (c === " " || c === "\n" || c === "\r" || c === "\t") continue;
       if (b < 0) b = q;
       if (c === '"') inStr = true;
       else if (c === "{" || c === "[") depth++;
       else if (c === "}" || c === "]") depth--;
-      else if (c === "," && depth === 0) { out.push([b, q]); b = -1; }
+      else if (c === "," && depth === 0) {
+        out.push([b, q]);
+        b = -1;
+      }
+    }
+    if (b >= 0) {
+      let e = end - 1;
+      while (e > b && /\s/.test(s[e - 1])) e--;
+      out.push([b, e]);
     }
-    if (b >= 0) { let e = end - 1; while (e > b && /\s/.test(s[e - 1])) e--; out.push([b, e]); }
     return out;
   };
   // 删掉一个 "key": 值 成员，连带它前面或后面的逗号
   const dropMember = (s, sp) => {
-    let a = sp.k, b = sp.end;
-    let r = b; while (s[r] === " ") r++;
+    let a = sp.k,
+      b = sp.end;
+    let r = b;
+    while (s[r] === " ") r++;
     if (s[r] === ",") return s.slice(0, a) + s.slice(r + 1);
-    let l = a - 1; while (l >= 0 && s[l] === " ") l--;
+    let l = a - 1;
+    while (l >= 0 && s[l] === " ") l--;
     if (s[l] === ",") return s.slice(0, l) + s.slice(b);
     return s.slice(0, a) + s.slice(b);
   };
@@ -137,35 +232,110 @@
     const body = JSON.stringify(obj);
     if (!dropHeaders) return $done({ body });
     const headers = Object.assign({}, $response.headers || {});
-    for (const hk of Object.keys(headers)) if (dropHeaders.test(hk)) delete headers[hk];
+    for (const hk of Object.keys(headers))
+      if (dropHeaders.test(hk)) delete headers[hk];
     return $done({ headers, body });
   };
-  const KK_DROP = new Set(["0元领水果", "免费领水果", "天天抽奖", "天天赚现金", "天天夺宝", "赚吃货豆", "借钱", "信用卡", "数字藏品", "先享后付", "下单返"]);
-  const isDropKk = (n, bc) => KK_DROP.has(n) || bc.startsWith("JR#") || ["XXHF#1", "YH#1", "YH#4", "YH#7", "YH#9"].includes(bc);
-  const DROP_FUNC = new Set(["下单返", "天天赚现金", "天天夺宝", "天天抽奖", "免费领水果", "0元领水果", "邀友跑单", "合作开店", "先享后付", "小饿评审", "碳账户", "我的公益", "借钱", "信用卡"]);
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
 
   // ── 配置下发：全局弹窗引擎、天降红包刷新 ──
   if (url.includes("expired-exp-config.json")) {
-    if (!hasAny(raw, ["globalTriggerEngine", "eleme_global_trigger_jgs_popup_template", "home_recommendList_refreshEnable_tianjiang"])) return $done({});
+    if (
+      !hasAny(raw, [
+        "globalTriggerEngine",
+        "eleme_global_trigger_jgs_popup_template",
+        "home_recommendList_refreshEnable_tianjiang",
+      ])
+    )
+      return $done({});
     const next = raw
-      .replace(/"globalTriggerEngine"\s*:\s*"(?:\\.|[^"\\])*"/g, '"globalTriggerEngine":"{}"')
-      .replace(/"eleme_global_trigger_jgs_popup_template\\":\\"1\\"/g, '"eleme_global_trigger_jgs_popup_template\\":\\"0\\"')
-      .replace(/"home_recommendList_refreshEnable_tianjiang"\s*:\s*"(?:\\.|[^"\\])*"/g, '"home_recommendList_refreshEnable_tianjiang":"{\\"enable\\":\\"0\\"}"');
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
     if (next === raw) return $done({});
     const headers = Object.assign({}, $response.headers || {});
-    for (const hk of Object.keys(headers)) if (/^(?:content-length|etag|content-md5|x-oss-hash-crc64ecma|last-modified)$/i.test(hk)) delete headers[hk];
+    for (const hk of Object.keys(headers))
+      if (
+        /^(?:content-length|etag|content-md5|x-oss-hash-crc64ecma|last-modified)$/i.test(
+          hk,
+        )
+      )
+        delete headers[hk];
     return $done({ headers, body: next });
   }
 
   if (url.includes("alsc-config.ele.me/api/config/app/route")) {
-    const NS = ["popupWindow_globalConfig", "et_home_return", "ios_extlink_page", "extlink_page", "bootup_screen_config", "eleme_splash_config", "eleme_tabbar", "ele_tab_container", "eleme_iOS_H3", "lmagex_prepush_config_home", "lmagex_prepush_config"];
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
     if (!hasAny(raw, NS)) return $done({});
-    const obj = JSON.parse(raw), DROP_NS = new Set(NS);
-    if (!obj || !obj.data || !Array.isArray(obj.data.allNamespaces)) return $done({});
+    const obj = JSON.parse(raw),
+      DROP_NS = new Set(NS);
+    if (!obj || !obj.data || !Array.isArray(obj.data.allNamespaces))
+      return $done({});
     let ch = false;
     // 开过 v16–v18 实验开关的手机：底栏开关原样放行，让 App 换回服务器原值（eleme_tabbar_update=1）
-    if (rStore("TaobaoFlashPure_tab_touched") === "1") DROP_NS.delete("eleme_tabbar");
-    if (filt(obj.data, "allNamespaces", (it) => !DROP_NS.has(String((it && it.namespace) || "")))) ch = true;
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
     return ch ? send(obj, /^(?:content-length|etag)$/i) : $done({});
   }
 
@@ -176,7 +346,8 @@
     let out = raw;
     if (url.includes("order.detail.tb.window")) {
       const sp = span(out, 0, out.length, "orderDetailTbWindow");
-      if (sp && out[sp.start] === "[" && sp.end - sp.start > 2) out = out.slice(0, sp.start) + "[]" + out.slice(sp.end);
+      if (sp && out[sp.start] === "[" && sp.end - sp.start > 2)
+        out = out.slice(0, sp.start) + "[]" + out.slice(sp.end);
     } else {
       if (!hasAny(raw, [AD_MARK, '"order_detail_feeds"'])) return $done({});
       // 页头里的地图浮标：triggerService 只删带浮标广告位的那几项；afterPurchaseService（购后浮标）带广告位才整段删
@@ -185,12 +356,21 @@
         const tr = span(out, svc.start, svc.end, "triggerService");
         if (tr && out[tr.start] === "[") {
           const els = elems(out, tr.start, tr.end);
-          const keep = els.filter((e) => !out.slice(e[0], e[1]).includes(AD_MARK));
-          if (keep.length !== els.length) out = out.slice(0, tr.start) + "[" + keep.map((e) => out.slice(e[0], e[1])).join(",") + "]" + out.slice(tr.end);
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
         }
         svc = span(out, 0, out.length, "order_detail_services");
         const ap = svc && span(out, svc.start, svc.end, "afterPurchaseService");
-        if (ap && out.slice(ap.start, ap.end).includes(AD_MARK)) out = dropMember(out, ap);
+        if (ap && out.slice(ap.start, ap.end).includes(AD_MARK))
+          out = dropMember(out, ap);
       }
       // 页面底部商品推荐流：清空列表并告诉 App 没有下一页
       const fd = span(out, 0, out.length, "order_detail_feeds");
@@ -201,39 +381,92 @@
           const fd2 = span(out, 0, out.length, "order_detail_feeds");
           const eb = fd2 && span(out, fd2.start, fd2.end, "extendBlock");
           if (eb) {
-            const seg = out.slice(eb.start, eb.end), seg2 = seg.replace(/"hasMore":\s*true/, '"hasMore":false');
-            if (seg2 !== seg) out = out.slice(0, eb.start) + seg2 + out.slice(eb.end);
+            const seg = out.slice(eb.start, eb.end),
+              seg2 = seg.replace(/"hasMore":\s*true/, '"hasMore":false');
+            if (seg2 !== seg)
+              out = out.slice(0, eb.start) + seg2 + out.slice(eb.end);
           }
         }
       }
     }
     if (out === raw) return $done({});
-    try { JSON.parse(out); } catch (_) { return $done({}); }
+    try {
+      JSON.parse(out);
+    } catch (_) {
+      return $done({});
+    }
     return $done({ body: out });
   }
 
   // ── 消息：底栏红点、消息中心推广、红包助手 ──
   if (url.includes("notify.querymisthomecenterbyuserid")) {
-    const next = raw.replace(/"activityMsgUnReadCount"\s*:\s*"[1-9]\d*"/g, '"activityMsgUnReadCount":"0"');
+    const next = raw.replace(
+      /"activityMsgUnReadCount"\s*:\s*"[1-9]\d*"/g,
+      '"activityMsgUnReadCount":"0"',
+    );
     return next !== raw ? $done({ body: next }) : $done({});
   }
 
-  if (url.includes("notify.msgcenterfirstpageinfo") || url.includes("notify.msgcentersecondpageinfo")) {
+  if (
+    url.includes("notify.msgcenterfirstpageinfo") ||
+    url.includes("notify.msgcentersecondpageinfo")
+  ) {
     const keepHb = getCfg().keep_hb;
-    if (!hasAny(raw, ['"marketBanner"', '"热门活动"', '"accountId":349', '"subjectId":"130321"', '"exposureMsgAccountInfoList":[{'].concat(keepHb ? [] : ["红包助手"]))) return $done({});
-    const obj = JSON.parse(raw), d = obj && obj.data;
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
     if (!d || typeof d !== "object") return $done({});
     let ch = del(d, ["marketBanner"]);
-    if (Array.isArray(d.exposureMsgAccountInfoList) && d.exposureMsgAccountInfoList.length) { d.exposureMsgAccountInfoList = []; ch = true; }
-    if (filt(d, "notifyMsgs", (m) => m && m.accountName !== "热门活动" && String(m.accountId || "") !== "349" && String(m.subjectId || "") !== "130321")) ch = true;
-    const isHb = (m) => !!m && typeof m === "object" && [m.accountName, m.name, m.nickName, m.title && m.accountId != null ? m.title : null].some((v) => v === "红包助手");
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
     const dropHb = (o, depth) => {
       if (!o || typeof o !== "object" || depth > 6) return;
       for (const k of Object.keys(o)) {
         const v = o[k];
         if (Array.isArray(v)) {
           const kept = v.filter((m) => !isHb(m));
-          if (kept.length !== v.length) { o[k] = kept; ch = true; }
+          if (kept.length !== v.length) {
+            o[k] = kept;
+            ch = true;
+          }
           for (const m of o[k]) dropHb(m, depth + 1);
         } else if (v && typeof v === "object") dropHb(v, depth + 1);
       }
@@ -246,52 +479,107 @@
   // ── 商超子底栏「领福利」、天天红包推销、首页弹窗投放 ──
   if (url.includes("pizzaservice.getresourcesdata")) {
     if (!raw.includes("retail_bottom_tab")) return $done({});
-    const obj = JSON.parse(raw), inner = obj && obj.data && obj.data.data;
-    return inner && filt(inner, "retail_bottom_tab", (t) => {
-      if (!t || typeof t !== "object") return false;
-      const n = String(t.tabName || "").trim(), td = t.tabData || {}, pt = String(td.pageTitle || "").trim();
-      return !(n === "领福利" || pt === "领福利" || td.data === "retail_welfare" || n.includes("红包") || n.includes("福利"));
-    }) ? send(obj) : $done({});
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
   }
 
   if (url.includes("upp.tbet.send")) {
-    if (!(url.includes("_POP") || raw.includes("popupWindow") || raw.includes("ALSC_ELEPOPUP"))) return $done({});
+    if (!(
+      url.includes("_POP") ||
+      raw.includes("popupWindow") ||
+      raw.includes("ALSC_ELEPOPUP")
+    ))
+      return $done({});
     const obj = JSON.parse(raw);
-    if (!(obj && obj.data && obj.data.resultObj && Object.keys(obj.data.resultObj).length)) return $done({});
-    obj.data.resultObj = {}; obj.data.canRetry = false;
+    if (!(
+      obj &&
+      obj.data &&
+      obj.data.resultObj &&
+      Object.keys(obj.data.resultObj).length
+    ))
+      return $done({});
+    obj.data.resultObj = {};
+    obj.data.canRetry = false;
     return send(obj);
   }
 
-  if (url.includes("rights.page.recall") || url.includes("rights.component.recall")) {
-    const obj = JSON.parse(raw), inner = obj && obj.data && obj.data.data;
+  if (
+    url.includes("rights.page.recall") ||
+    url.includes("rights.component.recall")
+  ) {
+    const obj = JSON.parse(raw),
+      inner = obj && obj.data && obj.data.data;
     if (!inner || typeof inner !== "object") return $done({});
-    const KEEP = new Set(["emod-eat-coupon-center-get-coupon", "emod-coupon-center-coupon-list"]);
+    const KEEP = new Set([
+      "emod-eat-coupon-center-get-coupon",
+      "emod-coupon-center-coupon-list",
+    ]);
     const isPage = url.includes("rights.page.recall");
     const tgt = isPage ? inner.componentListRecallResult : inner;
     if (!tgt || !Array.isArray(tgt.componentData)) return $done({});
     // 只净化「天天红包」领券中心；悦享频道（svip-vic）、超级吃货卡（svip-mall）等会员页原样放行，清空会白屏或显示「活动太火爆啦」
     const rh = ($request && $request.headers) || {};
     let pageUrl = "";
-    for (const hk of Object.keys(rh)) if (/^(?:x-page-url|referer)$/i.test(hk)) pageUrl += " " + String(rh[hk] || "");
-    try { pageUrl = decodeURIComponent(pageUrl); } catch (_) {}
+    for (const hk of Object.keys(rh))
+      if (/^(?:x-page-url|referer)$/i.test(hk))
+        pageUrl += " " + String(rh[hk] || "");
+    try {
+      pageUrl = decodeURIComponent(pageUrl);
+    } catch (_) {}
     const pageName = String((inner.pageConfig && inner.pageConfig.name) || "");
-    if (!(pageUrl.includes("eat-coupon-center") || pageName === "天天红包" || tgt.componentData.some((c) => c && KEEP.has(String(c.componentName || ""))))) return $done({});
+    if (!(
+      pageUrl.includes("eat-coupon-center") ||
+      pageName === "天天红包" ||
+      tgt.componentData.some(
+        (c) => c && KEEP.has(String(c.componentName || "")),
+      )
+    ))
+      return $done({});
     let ch = false;
-    const kept = [], ids = [];
+    const kept = [],
+      ids = [];
     for (const c of tgt.componentData) {
-      if (!(c && KEEP.has(String(c.componentName || "")))) { ch = true; continue; }
-      const arr = c.componentName === "emod-eat-coupon-center-get-coupon" && c.resourceRecallDataMap && c.resourceRecallDataMap.item && c.resourceRecallDataMap.item.data;
-      if (Array.isArray(arr)) for (const e of arr) {
-        const rc = e && e.ET_RIGHTS_CENTER_PAGE && e.ET_RIGHTS_CENTER_PAGE.RC_RED_PACKET_DAILY_RIGHTS_CENTER;
-        if (del(rc, ["skuSellResult"])) ch = true;
+      if (!(c && KEEP.has(String(c.componentName || "")))) {
+        ch = true;
+        continue;
       }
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
       kept.push(c);
       if (c.spComponentId) ids.push(String(c.spComponentId));
     }
     if (kept.length !== tgt.componentData.length) {
       tgt.componentData = kept;
       if (isPage) {
-        if (Array.isArray(inner.recalledComponentIdList)) inner.recalledComponentIdList = ids;
+        if (Array.isArray(inner.recalledComponentIdList))
+          inner.recalledComponentIdList = ids;
         inner.hasMoreComponents = false;
       }
     }
@@ -300,34 +588,98 @@
 
   // ── 搜索页（点搜索框后的中间页）：「搜索发现」热词和推荐榜单（专属好店 / 为你精选…），设置里关掉才去 ──
   if (url.includes("elemetinyapprecommend.recommend")) {
-    if (getCfg().show_search || !hasAny(raw, ['"SEARCH_HOT_WORDS"', '"HOT_BOARDS"'])) return $done({});
-    const obj = JSON.parse(raw), res = obj && obj.data && obj.data.result;
+    if (
+      getCfg().show_search ||
+      !hasAny(raw, ['"SEARCH_HOT_WORDS"', '"HOT_BOARDS"'])
+    )
+      return $done({});
+    const obj = JSON.parse(raw),
+      res = obj && obj.data && obj.data.result;
     if (!Array.isArray(res)) return $done({});
     let ch = false;
-    for (const r of res) if (r && filt(r, "blocks", (b) => !(b && (b.code === "SEARCH_HOT_WORDS" || b.code === "HOT_BOARDS")))) ch = true;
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
     return ch ? send(obj) : $done({});
   }
 
   if (url.includes("kingkong.querykingkongs")) {
-    const obj = JSON.parse(raw), inner = obj && obj.data && obj.data.data;
-    return inner && filt(inner, "kingkongs", (it) => !isDropKk(String((it && (it.name || it.title)) || "").trim(), String((it && it.bizCode) || ""))) ? send(obj) : $done({});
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
   }
 
   if (url.includes("abtest.app.query")) {
-    if (!hasAny(raw, ["GlobalCartsFeeds", "popShow", "ASTRA_POP_TIMES", "浮层", "isSecondFloor"])) return $done({});
-    const obj = JSON.parse(raw), scenes = obj && obj.data && Array.isArray(obj.data.abScenes) ? obj.data.abScenes : null;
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
     if (!scenes) return $done({});
     let ch = false;
     for (const sc of scenes) {
       if (!sc || !Array.isArray(sc.abExperiments)) continue;
-      if (sc.sceneCode === "ELEME_HOME_PAGE" && filt(sc, "abExperiments", (e) => {
-        const bv = String((e && e.bucketValue) || ""), bn = String((e && e.bucketName) || "");
-        return !(bv.includes("popShow") || bv.includes("ASTRA_POP_TIMES") || bn.includes("浮层"));
-      })) ch = true;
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
       // 首页「二楼」（互动中心）：下拉时露出的深蓝底就是它，去掉地址后下拉只剩普通刷新
-      if (filt(sc, "abExperiments", (e) => !String((e && e.bucketValue) || "").includes("isSecondFloor=true"))) ch = true;
+      if (
+        filt(
+          sc,
+          "abExperiments",
+          (e) =>
+            !String((e && e.bucketValue) || "").includes("isSecondFloor=true"),
+        )
+      )
+        ch = true;
       for (const exp of sc.abExperiments) {
-        if (exp && exp.experimentCode === "GlobalCartsFeeds" && exp.bucketValue !== '{"enable":"0"}') { exp.bucketValue = '{"enable":"0"}'; ch = true; }
+        if (
+          exp &&
+          exp.experimentCode === "GlobalCartsFeeds" &&
+          exp.bucketValue !== '{"enable":"0"}'
+        ) {
+          exp.bucketValue = '{"enable":"0"}';
+          ch = true;
+        }
       }
     }
     return ch ? send(obj) : $done({});
@@ -335,189 +687,452 @@
 
   // ── 首页（miniapp.homepagev1 / .meishi / miniapp.collection.homepagev1）──
   if (url.includes("homepagev")) {
-    const isFeed = url.includes("collection.homepagev") || url.includes("homepagev1.meishi");
-    if (isFeed && !hasAny(raw, ['"isAd":true', '"isAd":"true"', '"reason":"广告"', '"bizCode":"banner"', '"cardType":"banner"', "_ad_", "ad_carousel", "brand_1tN"])) return $done({});
-    const cfg = getCfg(), isStatic = url.includes(".static");
-    const obj = JSON.parse(raw), pd = obj && obj.data;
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
     if (!pd || typeof pd !== "object") return $done({});
     const dm = pd.data && typeof pd.data === "object" ? pd.data : null;
     let ch = false;
     const DROP = new Set([
-      "suspension_template", "homepage_floating_template", "anonymous_float_template", "flexible_jgs_float", "flexible_jgs_float_popup",
-      "home_float_redpacket_v1", "tab_guide_v1", "bottomTabGuideV2", "homepage_shake_action", "home_secondFloor_guide_template",
-      "top_magnetic_template", "frontend_magnetic_template", "magnetic_1t2_template_cdp", "sync_magnetic_template",
-      "miniapp_xsd_super_subsidy_new", "home_sceneCard_container_v3", "home_sceneCardV3_timelinerefresh", "homepage_redpackage_use_banner_v1",
-      "home_navigation_atmosphere"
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
     ]);
-    if (pd.structure && filt(pd.structure, "root", (n) => !DROP.has(String((n && n.code) || "")))) ch = true;
+    if (
+      pd.structure &&
+      filt(pd.structure, "root", (n) => !DROP.has(String((n && n.code) || "")))
+    )
+      ch = true;
     if (dm && del(dm, DROP)) ch = true;
 
     if (dm && !isFeed) {
       // 打开页面自带的下拉刷新头（二楼由 AB 实验那边关掉）
       const ptr = pd.pageInfo && pd.pageInfo.pullToRefresh;
-      if (ptr && ptr.show !== true) { ptr.show = true; ch = true; }
+      if (ptr && ptr.show !== true) {
+        ptr.show = true;
+        ch = true;
+      }
 
       const FK = "frontend_page_filter_recommend";
-      if (!isStatic && cfg.kk_mode === "none" && dm[FK] && dm[FK].fields) wStore(JSON.stringify(dm[FK]), FILT_KEY);
+      if (!isStatic && cfg.kk_mode === "none" && dm[FK] && dm[FK].fields)
+        wStore(JSON.stringify(dm[FK]), FILT_KEY);
       else if (isStatic && !(dm[FK] && dm[FK].fields)) {
-        try { const fc = JSON.parse(rStore(FILT_KEY) || "null"); if (fc && fc.fields) { dm[FK] = fc; ch = true; } } catch (_) {}
+        try {
+          const fc = JSON.parse(rStore(FILT_KEY) || "null");
+          if (fc && fc.fields) {
+            dm[FK] = fc;
+            ch = true;
+          }
+        } catch (_) {}
       }
 
       const hwComp = dm.frontend_top_search_bar || dm.home_hotplace_words;
       const hw = hwComp && hwComp.fields;
       if (hw) {
-        for (const k of ["homeBgTextList", "homeHotTextList", "bgWordsCands", "homeCornerHotTextList"]) if (Array.isArray(hw[k]) && hw[k].length) { hw[k] = []; ch = true; }
-        if (hw.extras && hw.extras.abConfigs && hw.extras.abConfigs.refreshSwitchPageHome) { hw.extras.abConfigs.refreshSwitchPageHome = false; ch = true; }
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
       }
 
       const KK = "miniapp_xsd_kingkong_new";
       const mk = dm[KK] && dm[KK].fields;
       if (mk) {
         const stripB = (it) => {
-          let h = del(it, ["alsc_ad_infos", "cdpFeedBackCode", "cdpFeedBackId", "label", "labelObjectId", "labelImgUrl", "labelImgUrlV2", "labelStyleInfo", "iconTag", "bubble", "superscript", "cornerMark", "badge", "kingKongTag"]);
-          if (it.isNeedCDPFeedBack === true || it.isNeedCDPFeedBack === "true") { it.isNeedCDPFeedBack = false; h = true; }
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
           return h;
         };
         // 第一屏 5 个大图标 + 5 个小图标，第二屏其余小图标；数量变了要同步排版
         const fixLayout = () => {
-          const s = (mk.staticKingKong || []).length, d = (mk.dynamicKingKong || []).length;
-          const first = { countPerRow: 5.0, dynamicKingKongRange: [0, Math.min(d, 5)], staticKingKongRange: [0, Math.min(s, 5)] };
-          mk.splitScreenLayout = d > 5 ? [first, { countPerRow: 5.0, dynamicKingKongRange: [5, Math.min(d, 15)] }] : [first];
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
         };
         const rawS = Array.isArray(mk.staticKingKong) ? mk.staticKingKong : [];
-        const rawD = Array.isArray(mk.dynamicKingKong) ? mk.dynamicKingKong : [];
-        const titleOf = (it) => String(it.title || it.entryName || it.name || "").trim();
+        const rawD = Array.isArray(mk.dynamicKingKong)
+          ? mk.dynamicKingKong
+          : [];
+        const titleOf = (it) =>
+          String(it.title || it.entryName || it.name || "").trim();
         // 记下见过的按钮，给设置页「自选显示」当候选
         let pool = [];
-        try { pool = JSON.parse(rStore(POOL_KEY) || "[]"); } catch (_) { pool = []; }
+        try {
+          pool = JSON.parse(rStore(POOL_KEY) || "[]");
+        } catch (_) {
+          pool = [];
+        }
         const pMap = new Map();
         for (const b of getBuiltinKk()) pMap.set(b.title, b);
-        if (Array.isArray(pool)) for (const p of pool) if (p && p.title) pMap.set(String(p.title).trim(), p);
+        if (Array.isArray(pool))
+          for (const p of pool)
+            if (p && p.title) pMap.set(String(p.title).trim(), p);
         let dirty = false;
         for (const it of rawS.concat(rawD)) {
           if (!it || typeof it !== "object") continue;
           const t = titleOf(it);
-          if (!t || isDropKk(t, String(it.bizCode || "")) || !it.herfUrl || !it.actionUrl) continue;
+          if (
+            !t ||
+            isDropKk(t, String(it.bizCode || "")) ||
+            !it.herfUrl ||
+            !it.actionUrl
+          )
+            continue;
           const pv = pMap.get(t);
-          if (!pv || pv.actionUrl !== it.actionUrl || pv.herfUrl !== it.herfUrl) {
-            pMap.set(t, { title: t, actionUrl: it.actionUrl, herfUrl: it.herfUrl, bizCode: it.bizCode, id: it.id });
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
             dirty = true;
           }
         }
-        if (dirty) wStore(JSON.stringify(Array.from(pMap.values()).slice(0, 32)), POOL_KEY);
+        if (dirty)
+          wStore(
+            JSON.stringify(Array.from(pMap.values()).slice(0, 32)),
+            POOL_KEY,
+          );
 
         const hideKk = () => {
-          if (pd.structure) filt(pd.structure, "root", (n) => String((n && n.code) || "") !== KK);
+          if (pd.structure)
+            filt(
+              pd.structure,
+              "root",
+              (n) => String((n && n.code) || "") !== KK,
+            );
           delete dm[KK];
           ch = true;
         };
         if (cfg.kk_mode === "none") hideKk();
         else if (cfg.kk_mode === "custom") {
-          const ALIAS = { "买药": "看病买药", "买菜": "水果买菜", "鲜花": "鲜花礼品", "水果鲜花": "鲜花礼品", "天天爆红包": "天天红包", "红包": "天天红包", "更多": "全部" };
+          const ALIAS = {
+            买药: "看病买药",
+            买菜: "水果买菜",
+            鲜花: "鲜花礼品",
+            水果鲜花: "鲜花礼品",
+            天天爆红包: "天天红包",
+            红包: "天天红包",
+            更多: "全部",
+          };
           const lMap = new Map();
           for (const it of rawS.concat(rawD)) {
             if (!it || typeof it !== "object") continue;
             const t = titleOf(it);
-            if (t && !lMap.has(t)) { const cp = Object.assign({}, it, { title: t }); stripB(cp); lMap.set(t, cp); }
+            if (t && !lMap.has(t)) {
+              const cp = Object.assign({}, it, { title: t });
+              stripB(cp);
+              lMap.set(t, cp);
+            }
           }
-          const picked = [], used = new Set();
+          const picked = [],
+            used = new Set();
           for (const rn of cfg.kk_list) {
-            const tgt = ALIAS[rn] || rn, cand = lMap.get(rn) || lMap.get(tgt) || pMap.get(rn) || pMap.get(tgt);
-            if (cand && !used.has(cand.title)) { used.add(cand.title); picked.push(Object.assign({}, cand)); }
+            const tgt = ALIAS[rn] || rn,
+              cand =
+                lMap.get(rn) || lMap.get(tgt) || pMap.get(rn) || pMap.get(tgt);
+            if (cand && !used.has(cand.title)) {
+              used.add(cand.title);
+              picked.push(Object.assign({}, cand));
+            }
           }
           if (!picked.length) hideKk();
           else {
-            mk.staticKingKong = picked.slice(0, 5).map((x) => Object.assign(x, { type: "statickingkong" }));
-            mk.dynamicKingKong = picked.slice(5, 20).map((x) => Object.assign(x, { type: "dynamickingkong" }));
+            mk.staticKingKong = picked
+              .slice(0, 5)
+              .map((x) => Object.assign(x, { type: "statickingkong" }));
+            mk.dynamicKingKong = picked
+              .slice(5, 20)
+              .map((x) => Object.assign(x, { type: "dynamickingkong" }));
             mk.fallback = false;
             fixLayout();
             ch = true;
           }
         } else {
-          for (const it of rawS) if (it && typeof it === "object" && stripB(it)) ch = true;
-          const nd = rawD.filter((it) => it && typeof it === "object" && !isDropKk(titleOf(it), String(it.bizCode || "")));
+          for (const it of rawS)
+            if (it && typeof it === "object" && stripB(it)) ch = true;
+          const nd = rawD.filter(
+            (it) =>
+              it &&
+              typeof it === "object" &&
+              !isDropKk(titleOf(it), String(it.bizCode || "")),
+          );
           for (const it of nd) if (stripB(it)) ch = true;
-          if (nd.length !== rawD.length) { mk.dynamicKingKong = nd; fixLayout(); ch = true; }
+          if (nd.length !== rawD.length) {
+            mk.dynamicKingKong = nd;
+            fixLayout();
+            ch = true;
+          }
         }
       }
     }
 
     // 信息流：横幅、竞价广告店
-    const AD_RE = /(?:^banner$|_ad_(?:1tn|cell|magex)|ad_carousel|puzzle_ad|brand_1tN|coupons_plus_ad|creative_erect_ad|creative_extra_ad|newretail_ad|hot_pot_lover_ad)/i;
+    const AD_RE =
+      /(?:^banner$|_ad_(?:1tn|cell|magex)|ad_carousel|puzzle_ad|brand_1tN|coupons_plus_ad|creative_erect_ad|creative_extra_ad|newretail_ad|hot_pot_lover_ad)/i;
     const isTrue = (v) => v === true || v === "true";
     const isAd = (it) => {
       if (!it || typeof it !== "object") return false;
-      const bc = String(it.bizCode || ""), f = it.fields, ct = String((f && f.cardType) || "");
-      if (bc === "banner" || ct === "banner" || AD_RE.test(bc) || AD_RE.test(ct)) return true;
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
       const r = f && f.restaurant;
       if (!r || typeof r !== "object") return false;
-      const ae = r.adShopExt, rc = r.recommend, ai = r.adInfo;
-      return !!((ae && (isTrue(ae.isAd) || ae.expo || ae.o2o)) || (rc && (isTrue(rc.isAd) || rc.reason === "广告")) || (ai && isTrue(ai.isAd)));
+      const ae = r.adShopExt,
+        rc = r.recommend,
+        ai = r.adInfo;
+      return !!(
+        (ae && (isTrue(ae.isAd) || ae.expo || ae.o2o)) ||
+        (rc && (isTrue(rc.isAd) || rc.reason === "广告")) ||
+        (ai && isTrue(ai.isAd))
+      );
     };
-    if (dm) for (const k of Object.keys(dm)) if (dm[k] && dm[k].fields && filt(dm[k].fields, "items", (it) => !isAd(it))) ch = true;
+    if (dm)
+      for (const k of Object.keys(dm))
+        if (
+          dm[k] &&
+          dm[k].fields &&
+          filt(dm[k].fields, "items", (it) => !isAd(it))
+        )
+          ch = true;
     return ch ? send(obj) : $done({});
   }
 
   // ── 「我的」页（queryminecenter）与推荐流翻页（queryminecenterfeeds / collectminecenterfeeds）──
-  if (url.includes("personal.queryminecenter") || url.includes("personal.collectminecenterfeeds")) {
-    const obj = JSON.parse(raw), pd = obj && obj.data;
+  if (
+    url.includes("personal.queryminecenter") ||
+    url.includes("personal.collectminecenterfeeds")
+  ) {
+    const obj = JSON.parse(raw),
+      pd = obj && obj.data;
     if (!pd || typeof pd !== "object") return $done({});
     const dm = pd.data && typeof pd.data === "object" ? pd.data : null;
     const isFeedApi = url.includes("minecenterfeeds");
     let ch = false;
-    const MINE_DROP = new Set(["personal_my_wallet", "eleme_personal_game_center", "eat_personal_feeds", "eat_personal_operation_strip", "eat_personal_promotiona_popup"]);
+    const MINE_DROP = new Set([
+      "personal_my_wallet",
+      "eleme_personal_game_center",
+      "eat_personal_feeds",
+      "eat_personal_operation_strip",
+      "eat_personal_promotiona_popup",
+    ]);
     // 「我的关注 · 常点的店」卡片（AI 点外卖版有内容、排在更多功能上面；普通版是空的不显示），设置里可打开
     if (!getCfg().show_follow) MINE_DROP.add("eat_personal_myfollow");
     // 翻页接口保留空的 eat_personal_feeds 节点（只清空内容），避免整页结构为空被 App 当成出错重试
-    if (pd.structure && filt(pd.structure, "root", (n) => {
-      const c = String((n && n.code) || "");
-      return !MINE_DROP.has(c) || (isFeedApi && c === "eat_personal_feeds");
-    })) ch = true;
+    if (
+      pd.structure &&
+      filt(pd.structure, "root", (n) => {
+        const c = String((n && n.code) || "");
+        return !MINE_DROP.has(c) || (isFeedApi && c === "eat_personal_feeds");
+      })
+    )
+      ch = true;
     if (!dm) return ch ? send(obj) : $done({});
 
     if (isFeedApi) {
       const fd = dm.eat_personal_feeds;
       if (fd && typeof fd === "object") {
-        if (fd.fields && Array.isArray(fd.fields.items) && fd.fields.items.length) { fd.fields.items = []; ch = true; }
+        if (
+          fd.fields &&
+          Array.isArray(fd.fields.items) &&
+          fd.fields.items.length
+        ) {
+          fd.fields.items = [];
+          ch = true;
+        }
         if (fd.extendBlock && typeof fd.extendBlock === "object") {
-          if (fd.extendBlock.hasMore !== false) { fd.extendBlock.hasMore = false; ch = true; }
+          if (fd.extendBlock.hasMore !== false) {
+            fd.extendBlock.hasMore = false;
+            ch = true;
+          }
           if (del(fd.extendBlock, ["tasteProfileCard"])) ch = true;
         }
-        if (fd.customized && fd.customized.hasNext !== false) { fd.customized.hasNext = false; ch = true; }
+        if (fd.customized && fd.customized.hasNext !== false) {
+          fd.customized.hasNext = false;
+          ch = true;
+        }
       }
-      for (const k of Object.keys(dm)) if (k !== "eat_personal_feeds" && MINE_DROP.has(k)) { delete dm[k]; ch = true; }
+      for (const k of Object.keys(dm))
+        if (k !== "eat_personal_feeds" && MINE_DROP.has(k)) {
+          delete dm[k];
+          ch = true;
+        }
       return ch ? send(obj) : $done({});
     }
 
     if (del(dm, MINE_DROP)) ch = true;
     // 顶部会员区 = vipRankInfo：非会员是「闪购会员 高端权益全新上线 去看看」，悦享会员是「悦享SVIP」权益卡；「悦享会员」开关打开就保留
-    const keepVip = getCfg().keep_vip, uc = dm.eat_personal_userinfo_multi;
+    const keepVip = getCfg().keep_vip,
+      uc = dm.eat_personal_userinfo_multi;
     if (uc && uc.fields && !keepVip) {
-      if (del(uc.fields, ["vipRankInfo", "bodyBgIcon", "floatBgIcon", "smallBodyBgIcon"])) ch = true;
-      if (uc.props && uc.props.supportSkin === "true") { uc.props.supportSkin = "false"; ch = true; }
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
     }
     // 超级吃货卡「购卡即享优惠」（开关打开时保留）
-    const rc = dm.eat_personal_cards_multi && dm.eat_personal_cards_multi.fields;
-    if (rc && Array.isArray(rc.items)) for (const it of rc.items) {
-      if (!it) continue;
-      if (del(it, ["badge", "cdpLogExtInfo", "cdpLogExtInfos"])) ch = true;
-      if (!keepVip && it.bizType === "vipCard" && Array.isArray(it.subTitles) && filt(it, "subTitles", (x) => !(x && String(x.title || "").includes("购卡")))) ch = true;
-    }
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
     // 「全部功能」：去活动中心与推广项，第一个放「去广告设置」
-    const nf = dm.eat_personal_more_functions && dm.eat_personal_more_functions.fields;
+    const nf =
+      dm.eat_personal_more_functions && dm.eat_personal_more_functions.fields;
     if (nf && typeof nf === "object") {
-      if (Array.isArray(nf.items) && filt(nf, "items", (it) => it && (it.allFunctionsEntry || !DROP_FUNC.has(String(it.title || "").trim())))) ch = true;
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
       const setItem = {
-          bizId: "tbpure_settings", entry: false, needLogin: "0", position: 1, title: "去广告设置",
-          image: "https://nr-op.elemecdn.com/image/mussel-1776429866260677.png",
-          jumpUrl: "eleme://web?target_name=&navType=0&animation_type=1&title=%E5%8E%BB%E5%B9%BF%E5%91%8A%E8%AE%BE%E7%BD%AE&navColor=&url=https%3A%2F%2Fshopping.ele.me%2Ftbpure%2Fsettings",
-          userTrack: { bizParamMap: { groupName: "常用功能", realtitle: "去广告设置" } }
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
       };
       // v10：翻页布局（moreFunctionsInlineMode 不是 true）直接显示 items 全部功能，没有「全部功能」入口，设置项放进 items 第一个
-      if (nf.moreFunctionsInlineMode !== true && Array.isArray(nf.items) && !nf.items.some((it) => it && it.allFunctionsEntry)) {
+      if (
+        nf.moreFunctionsInlineMode !== true &&
+        Array.isArray(nf.items) &&
+        !nf.items.some((it) => it && it.allFunctionsEntry)
+      ) {
         const rest = nf.items.filter((it) => it && it.title !== "去广告设置");
         nf.items = [Object.assign({}, setItem)].concat(rest);
-        nf.items.forEach((it, idx) => { it.position = idx + 1; });
+        nf.items.forEach((it, idx) => {
+          it.position = idx + 1;
+        });
         ch = true;
       }
       if (Array.isArray(nf.allFunctions)) {
@@ -525,7 +1140,13 @@
         for (const g of nf.allFunctions) {
           if (!g || typeof g !== "object") continue;
           const gt = String(g.title || "").trim();
-          if (gt === "活动中心" || gt === "互动娱乐" || gt === "为你推荐" || !Array.isArray(g.items)) continue;
+          if (
+            gt === "活动中心" ||
+            gt === "互动娱乐" ||
+            gt === "为你推荐" ||
+            !Array.isArray(g.items)
+          )
+            continue;
           const ci = g.items.filter((it) => {
             const t = String((it && it.title) || "").trim();
             if (!t || t === "去广告设置" || DROP_FUNC.has(t)) return false;
@@ -533,11 +1154,15 @@
             return true;
           });
           if (!groups.length) ci.unshift(Object.assign({}, setItem));
-          if (ci.length) { g.items = ci; groups.push(g); }
+          if (ci.length) {
+            g.items = ci;
+            groups.push(g);
+          }
         }
         let pos = 1;
         for (const g of groups) for (const it of g.items) it.position = pos++;
-        nf.allFunctions = groups; ch = true;
+        nf.allFunctions = groups;
+        ch = true;
       }
     }
     return ch ? send(obj) : $done({});
@@ -546,37 +1171,224 @@
   return $done({});
 
   function getBuiltinKk() {
-    const WX = "wh_weex=true&weex_mode=dom", IMM = "&tms_force=true&_wx_statusbar_hidden=true&wx_navbar_hidden=true&disableNav=YES&status_bar_transparent=true";
-    const img = (id) => "https://nr-op.elemecdn.com/image/mussel-" + id + ".png";
-    const web = (u, ex) => "eleme://web?target_name=&navType=0&animation_type=1&title=&navColor=&url=" + encodeURIComponent(u) + (ex || "");
+    const WX = "wh_weex=true&weex_mode=dom",
+      IMM =
+        "&tms_force=true&_wx_statusbar_hidden=true&wx_navbar_hidden=true&disableNav=YES&status_bar_transparent=true";
+    const img = (id) =>
+      "https://nr-op.elemecdn.com/image/mussel-" + id + ".png";
+    const web = (u, ex) =>
+      "eleme://web?target_name=&navType=0&animation_type=1&title=&navColor=&url=" +
+      encodeURIComponent(u) +
+      (ex || "");
     const ch = (col, spm, t, aid, cid, bc) =>
-      "eleme://wm_channel?globe_theme_color=" + col + "&theme_color=" + col + "&structure_type=1&title_bar_image_width=87&target_name=&spmB=" + spm +
-      "&navType=0&animation_type=1&title=" + encodeURIComponent(t) + "&theme_type=1&activityId=" + aid + "&category_id=" + cid +
-      "&entryName=" + encodeURIComponent(t) + "&navColor=&bizCode=" + encodeURIComponent(bc);
-    const nr = (tp) => "https://tb.ele.me/app/elenr/et-channel/home-eleme?" + WX + "&isIndependent=true" + IMM + "&iconBizType=" + tp;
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
     return [
-      { title: "美食外卖", herfUrl: img("1764730675612514"), actionUrl: web("https://tb.ele.me/app/TBTakeout/et-scene-site/home?" + WX + IMM + "&isTab=false&iconBizType=meishi_channel&isIndependent=true&skiplocation=true") },
-      { title: "超市便利", herfUrl: img("176472973261268"), actionUrl: web("https://tb.ele.me/app/elenr/channel/uchannel?" + WX + "&_awlays_show_loading=false&_ms_immersive_container=true&wx_use_layoutng=true&page_name=supermarket&lifecycle=retail&componentCode=retail_supermarket_first_async&sceneCode=ELEME_RETAIL_SUPERMARKET_H5&_use_data_prefetch_=true&isInnerPage=false&from=kingkong") },
-      { title: "看病买药", herfUrl: img("1770277608881304"), actionUrl: "eleme://weex_page?weex_tpl=" + encodeURIComponent("https://tb.ele.me/app/elenr/health/health-channel?" + WX + "&show_bottom_tab=1") + "&lifecycle=retail&wx_use_layoutng=true&target_name=&page_name=ehealth-channel&navType=0&animation_type=1&title=&navColor=" },
-      { title: "水果买菜", herfUrl: img("1795070522285280"), actionUrl: web(nr("nt_vb")) },
-      { title: "鲜花礼品", herfUrl: img("1777540001309721"), actionUrl: web(nr("nt_fw")) },
-      { title: "甜品饮品", bizCode: "DJCY#2", herfUrl: img("1721634164543223"), actionUrl: ch("ff5773", "DessertDrinks", "甜品饮品", 2110048, 3110247, "DJCY#2") },
-      { title: "奶茶果汁", bizCode: "DJCY#27", herfUrl: img("1692777453010751"), actionUrl: ch("009efe", "MilkTeaJuice", "奶茶果汁", 2110049, 3110255, "DJCY#27") },
-      { title: "汉堡西餐", bizCode: "DJCY#4", herfUrl: img("170062206923147"), actionUrl: ch("009efe", "HamburgerWestFood", "汉堡西餐", 2110050, 3110256, "DJCY#4") },
-      { title: "炸卤小吃", bizCode: "DJCY#10", herfUrl: img("1700621140035491"), actionUrl: ch("009efe", "LittleEat", "炸卤小吃", 2110051, 3110262, "DJCY#10") },
-      { title: "咖啡馆", bizCode: "DJCY#21", herfUrl: img("170062381737457"), actionUrl: ch("009efe", "Coffee", "咖啡馆", 2110055, 3110287, "DJCY#21") },
-      { title: "跑腿", bizCode: "WL#1", herfUrl: img("1764902657139683"), actionUrl: "eleme://miniapp?url=" + encodeURIComponent("https://m.duanqu.com?_ariver_appid=2021001139691483&query=entrance%3Dnewguide") + "&bizCode=WL%231" },
-      { title: "校园食堂", bizCode: "XYST#1", herfUrl: img("1792064219399946"), actionUrl: web("https://tb.ele.me/wow/alsc/mod/7f3b7a9e3297365cd33aa5b2", "&bizCode=XYST%231") },
-      { title: "学生福利", bizCode: "XSFL#99", herfUrl: img("1770197642409705"), actionUrl: web("https://tb.ele.me/app/alsc-user-growth/alsc-student-discount/?pha=true", "&bizCode=XSFL%2399") },
-      { title: "天天红包", bizCode: "GN#1", herfUrl: img("1765299656442511"), actionUrl: web("https://tb.ele.me/app/conch-page/eat-coupon-center/home?" + WX + "&wx_use_layoutng=true&_wx_statusbar_hidden=true&wx_navbar_hidden=true&disableNav=YES&status_bar_transparent=true&sceneCode=ET_RIGHTS_CENTER&from=jgw&page_name=eat-coupon-center", "&bizCode=GN%231") },
-      { title: "爆品团", bizCode: "YH#2", herfUrl: img("1785834908467833"), actionUrl: web("https://tb.ele.me/app/TBTakeout/et-pintuan/groupBuy?" + WX + IMM + "&forceThemis=true&weex_force_tms=true&hideNavbar=1&wx_navbar_transparent=true&ptScene=taobao_et_venue&ptChannel=kingkong", "&bizCode=YH%232") },
-      { title: "全部", bizCode: "quanbu", herfUrl: "https://cube.elemecdn.com/9/3a/c397c2c1967a3dc702e091686c2aepng.png", actionUrl: "eleme://weex_page?weex_tpl=" + encodeURIComponent("https://tb.ele.me/app/mini-foundation/kingkongeditpage/kingkongeditpage?" + WX) + "&page_name=kingkongeditpage&sourceFrom=homepage&revisionAbCode=true" }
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
     ];
   }
 
   function getCfg() {
     if (getCfg.c) return getCfg.c;
-    const c = { kk_mode: "default", kk_list: [], keep_hb: true, keep_vip: false, show_search: true, show_follow: false };
+    const c = {
+      kk_mode: "default",
+      kk_list: [],
+      keep_hb: true,
+      keep_vip: false,
+      show_search: true,
+      show_follow: false,
+    };
     try {
       const sv = JSON.parse(rStore(SET_KEY) || "null");
       if (sv && sv.keep_hb === false) c.keep_hb = false;
@@ -585,7 +1397,9 @@
       if (sv && sv.show_follow === true) c.show_follow = true;
       if (sv && (sv.kk_mode === "none" || sv.kk_mode === "custom")) {
         c.kk_mode = sv.kk_mode;
-        c.kk_list = Array.isArray(sv.kk_list) ? sv.kk_list.map((x) => String(x || "").trim()).filter(Boolean) : [];
+        c.kk_list = Array.isArray(sv.kk_list)
+          ? sv.kk_list.map((x) => String(x || "").trim()).filter(Boolean)
+          : [];
         if (c.kk_mode === "custom" && !c.kk_list.length) c.kk_mode = "none";
       }
     } catch (_) {}
@@ -601,48 +1415,85 @@
     if (/\/tbpure\/save/.test(url)) {
       let rawP = "";
       const qm = url.match(/[?&]d=([^&#]+)/);
-      if (qm && qm[1]) { try { rawP = decodeURIComponent(qm[1]); } catch (_) {} }
-      if (!rawP && $request && typeof $request.body === "string") rawP = $request.body;
+      if (qm && qm[1]) {
+        try {
+          rawP = decodeURIComponent(qm[1]);
+        } catch (_) {}
+      }
+      if (!rawP && $request && typeof $request.body === "string")
+        rawP = $request.body;
       let inc;
-      try { inc = JSON.parse(rawP || "{}"); } catch (_) { return reply(400, "application/json; charset=utf-8", '{"ok":false}'); }
-      const mode = inc.kk_mode === "none" || inc.kk_mode === "custom" ? inc.kk_mode : "default";
-      const list = Array.isArray(inc.kk_list) ? Array.from(new Set(inc.kk_list.map((x) => String(x || "").trim()).filter(Boolean))) : [];
-      wStore(JSON.stringify({
-        kk_mode: mode === "custom" && !list.length ? "none" : mode,
-        kk_list: mode === "custom" ? list.slice(0, 20) : [],
-        keep_hb: inc.keep_hb !== false,
-        keep_vip: inc.keep_vip === true,
-        show_search: inc.show_search !== false,
-        show_follow: inc.show_follow === true
-      }), SET_KEY);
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
       return reply(200, "application/json; charset=utf-8", '{"ok":true}');
     }
     const cfg = getCfg();
     let pool = [];
-    try { const pr = rStore(POOL_KEY); if (pr) pool = JSON.parse(pr); } catch (_) { pool = []; }
-    const names = [], seen = new Set();
-    const addN = (t) => { t = String(t || "").trim(); if (t && !seen.has(t)) { seen.add(t); names.push(t); } };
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
     for (const b of getBuiltinKk()) addN(b.title);
     if (Array.isArray(pool)) for (const p of pool) addN(p && p.title);
     for (const t of cfg.kk_list) addN(t);
-    const D = JSON.stringify({ cur: cfg, options: names }).replace(/</g, "\\u003c");
-    const html = '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,maximum-scale=1,user-scalable=no,viewport-fit=cover"><title>去广告设置</title><style>' +
-      ':root{--bg:#f2f2f7;--card:#fff;--fg:#1c1c1e;--sub:#8e8e93;--line:#e5e5ea;--acc:#ff3b30;--pill:#f2f2f7;--sel:#ff6200}' +
-      '@media(prefers-color-scheme:dark){:root{--bg:#000;--card:#1c1c1e;--fg:#f2f2f7;--sub:#98989f;--line:#38383a;--pill:#2c2c2e}}' +
+    const D = JSON.stringify({ cur: cfg, options: names }).replace(
+      /</g,
+      "\\u003c",
+    );
+    const html =
+      '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,maximum-scale=1,user-scalable=no,viewport-fit=cover"><title>去广告设置</title><style>' +
+      ":root{--bg:#f2f2f7;--card:#fff;--fg:#1c1c1e;--sub:#8e8e93;--line:#e5e5ea;--acc:#ff3b30;--pill:#f2f2f7;--sel:#ff6200}" +
+      "@media(prefers-color-scheme:dark){:root{--bg:#000;--card:#1c1c1e;--fg:#f2f2f7;--sub:#98989f;--line:#38383a;--pill:#2c2c2e}}" +
       '*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}body{margin:0;background:var(--bg);color:var(--fg);font:16px -apple-system,"PingFang SC",sans-serif;padding:12px 16px calc(96px + env(safe-area-inset-bottom))}' +
-      '.sec{font-size:13px;color:var(--sub);margin:6px 4px 8px}.card{background:var(--card);border-radius:12px;overflow:hidden}' +
-      '.seg{display:flex;gap:6px;padding:12px 16px}.seg button{flex:1;height:38px;border:1px solid var(--line);border-radius:9px;background:var(--pill);color:var(--fg);font-size:14px;font-weight:500}' +
-      '.seg button.on{background:var(--sel);border-color:var(--sel);color:#fff;font-weight:600}#kkBox{padding:0 16px 14px;border-top:1px solid var(--line)}' +
-      '#modeDesc{font-size:13px;color:var(--sub);padding:0 16px 13px;line-height:1.45}#orderTip{font-size:12px;color:var(--sub);padding:10px 0 8px;line-height:1.45}.chips{display:flex;flex-wrap:wrap;gap:8px}' +
-      '.chip{padding:7px 11px;border-radius:8px;background:var(--pill);color:var(--fg);font-size:13px;border:1px solid transparent;display:inline-flex;align-items:center;gap:5px;user-select:none}' +
-      '.chip.on{background:rgba(255,98,0,.13);border-color:var(--sel);color:var(--sel);font-weight:600}.chip b{display:inline-flex;align-items:center;justify-content:center;min-width:16px;height:16px;padding:0 4px;border-radius:8px;background:var(--sel);color:#fff;font-size:11px}' +
-      '.tools{display:flex;gap:8px;margin-top:12px}.tools button{height:30px;padding:0 10px;border-radius:7px;border:1px solid var(--line);background:transparent;color:var(--sub);font-size:12px}' +
-      '.extra{width:100%;margin-top:10px;height:36px;padding:0 10px;border-radius:8px;border:1px solid var(--line);background:var(--pill);color:var(--fg);font-size:13px;outline:none}' +
-      '.bar{position:fixed;left:0;right:0;bottom:0;display:flex;gap:10px;padding:10px 16px calc(10px + env(safe-area-inset-bottom));background:var(--bg);border-top:.5px solid var(--line)}' +
-      '.bar button{flex:1;height:46px;border:0;border-radius:12px;font-size:16px;font-weight:600}.save{background:var(--acc);color:#fff}.reset{background:var(--card);color:var(--fg)}' +
-      '.row{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:13px 16px}.row span{font-size:15px}.row small{display:block;font-size:12px;color:var(--sub);margin-top:3px;line-height:1.4}' +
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
       '.sw{position:relative;flex:none;width:51px;height:31px;border-radius:16px;background:var(--line);transition:background .2s}.sw:after{content:"";position:absolute;top:2px;left:2px;width:27px;height:27px;border-radius:50%;background:#fff;box-shadow:0 2px 4px rgba(0,0,0,.2);transition:transform .2s}.sw.on{background:#34c759}.sw.on:after{transform:translateX(20px)}' +
-      '.note{font-size:12px;color:var(--sub);margin:10px 4px;line-height:1.5}#toast{position:fixed;left:50%;top:42%;transform:translateX(-50%);background:rgba(0,0,0,.82);color:#fff;padding:10px 18px;border-radius:10px;font-size:14px;display:none;z-index:99;white-space:nowrap}' +
+      ".note{font-size:12px;color:var(--sub);margin:10px 4px;line-height:1.5}#toast{position:fixed;left:50%;top:42%;transform:translateX(-50%);background:rgba(0,0,0,.82);color:#fff;padding:10px 18px;border-radius:10px;font-size:14px;display:none;z-index:99;white-space:nowrap}" +
       '</style></head><body><div class="sec">首页顶部按钮</div>' +
       '<div class="card"><div class="seg" id="seg">' +
       '<button type="button" data-m="default">默认精简</button><button type="button" data-m="custom">自选显示</button><button type="button" data-m="none">全部去除</button>' +
@@ -656,7 +1507,9 @@
       '<div class="sec" style="margin-top:18px">搜索页</div><div class="card"><div class="row" id="searchRow"><div><span>搜索发现和推荐榜单</span><small>点搜索框后下面的热词和「专属好店 / 为你精选」榜单；历史搜索一直保留</small></div><div class="sw" id="searchSw"></div></div></div>' +
       '<div class="note">其余去广告与底栏精简一直开着。保存后把淘宝闪购从后台划掉重新打开生效；点「恢复默认」切回默认精简。</div>' +
       '<div class="bar"><button type="button" class="reset" id="reset">恢复默认</button><button type="button" class="save" id="save">保存</button></div><div id="toast"></div>' +
-      '<script>var D=' + D + ',S={kk_mode:D.cur.kk_mode||"default",kk_list:(D.cur.kk_list||[]).slice(),keep_hb:D.cur.keep_hb!==false,keep_vip:D.cur.keep_vip===true,show_search:D.cur.show_search!==false,show_follow:D.cur.show_follow===true};' +
+      "<script>var D=" +
+      D +
+      ',S={kk_mode:D.cur.kk_mode||"default",kk_list:(D.cur.kk_list||[]).slice(),keep_hb:D.cur.keep_hb!==false,keep_vip:D.cur.keep_vip===true,show_search:D.cur.show_search!==false,show_follow:D.cur.show_follow===true};' +
       'var segs=document.querySelectorAll("#seg button"),descEl=document.getElementById("modeDesc"),kkBox=document.getElementById("kkBox"),chipsEl=document.getElementById("chips"),tipEl=document.getElementById("orderTip"),extraEl=document.getElementById("extraIn");' +
       'function rSeg(){for(var i=0;i<segs.length;i++)segs[i].className=segs[i].getAttribute("data-m")===S.kk_mode?"on":"";' +
       'if(S.kk_mode==="custom"){descEl.style.display="none";kkBox.style.display="block";rChips()}else{kkBox.style.display="none";descEl.style.display="block";descEl.textContent=S.kk_mode==="none"?"整块隐藏首页顶部按钮区，搜索框下方直接显示筛选栏与店铺列表。":"保留常用频道入口，自动剔除赚吃货豆、0元领水果、抽奖、借钱等推广杂项与角标。"}}' +
@@ -664,7 +1517,7 @@
       'tipEl.textContent=n?("已按顺序选 "+n+" 项（"+(n<=5?"单排大图标":"前 5 个排首排大图标，其余排第二排")+"）："+S.kk_list.join(" → ")):"请按顺序点选要显示的按钮（不选直接保存将全部去除）";' +
       'D.options.forEach(function(nm){var idx=S.kk_list.indexOf(nm),c=document.createElement("div");c.className=idx>=0?"chip on":"chip";' +
       'if(idx>=0){var b=document.createElement("b");b.textContent=String(idx+1);c.appendChild(b)}var sp=document.createElement("span");sp.textContent=nm;c.appendChild(sp);' +
-      'c.onclick=function(){var p=S.kk_list.indexOf(nm);if(p>=0)S.kk_list.splice(p,1);else S.kk_list.push(nm);rChips()};chipsEl.appendChild(c)})}' +
+      "c.onclick=function(){var p=S.kk_list.indexOf(nm);if(p>=0)S.kk_list.splice(p,1);else S.kk_list.push(nm);rChips()};chipsEl.appendChild(c)})}" +
       'for(var i=0;i<segs.length;i++)segs[i].onclick=function(){S.kk_mode=this.getAttribute("data-m");if(S.kk_mode==="custom"&&!S.kk_list.length)S.kk_list=["美食外卖","超市便利","看病买药","水果买菜","甜品饮品"];rSeg()};' +
       'document.getElementById("preset5").onclick=function(){S.kk_list=["美食外卖","超市便利","看病买药","水果买菜","甜品饮品"];rChips()};' +
       'document.getElementById("clearAll").onclick=function(){S.kk_list=[];rChips()};' +
@@ -678,8 +1531,12 @@
       'function req(u,cb){try{var x=new XMLHttpRequest();x.open("GET",u,true);x.timeout=8000;x.onload=function(){var j=null;try{j=JSON.parse(x.responseText)}catch(e){}cb(j)};x.onerror=x.ontimeout=function(){cb(null)};x.send()}catch(e){cb(null)}}' +
       'var armed=0;document.getElementById("reset").onclick=function(){var b=this;if(!armed){armed=1;b.textContent="再点一次确认";setTimeout(function(){armed=0;b.textContent="恢复默认"},2500);return}' +
       'req("/tbpure/reset?t="+Date.now(),function(j){toast(j&&j.ok?"已恢复默认":"恢复失败：代理软件没接管这个页面");if(j&&j.ok)setTimeout(function(){location.reload()},800)})};' +
-      'rSeg();</script></body></html>';
+      "rSeg();</script></body></html>";
     return reply(200, "text/html; charset=utf-8", html);
   }
 }
-try { tbpure(); } catch (_) { $done({}); }
+try {
+  tbpure();
+} catch (_) {
+  $done({});
+}

  ```
  </details>
- 处理 Res/ThirdParty/parsed/Hey-sayiwanna/Txvideoad.ipad.v1.21.js · 更新成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -1,1005 +1,1951 @@
 /* Txvideoad.ipad.v1.21.js（v1.21：删除顶部频道栏里被强推的新剧 / 活动专题标签；原位兼容 Loon 插件对象参数与二进制 Uint8Array 响应，Surge 下行为完全不变） */
 (() => {
-const _normU8 = u => (u && u.byteOffset === 0 && u.byteLength === u.buffer.byteLength) ? u : new Uint8Array(u);
-let _done = o => $done((o && o.body instanceof Uint8Array) ? { body: _normU8(o.body) } : o);
-function _holdUntil(name, def, usedKey, fallback) {
-const _now = Date.now();
-let _hold = def;
-if (typeof $argument === "object" && $argument !== null && name in $argument) {
-const _n = Number($argument[name]);
-if (!Number.isNaN(_n)) _hold = Math.min(6000, _n);
-} else if (typeof $argument === "string") {
-const _m = new RegExp("(?:^|&)" + name + "=(\\d{1,5})(?:&|$)").exec($argument);
-if (_m) _hold = Math.min(6000, Number(_m[1]));
-}
-if (!(_hold > 0) || typeof setTimeout !== "function") return;
-let _lt = 0, _used = "";
-try { _lt = Number($persistentStore.read("txhd_launch_ts") || 0); _used = String($persistentStore.read(usedKey) || ""); } catch (err) { return; }
-let _target = 0;
-if (_lt > 0 && _now - _lt >= 0 && _now - _lt < 8000) {
-if (_used === String(_lt)) return;
-try { $persistentStore.write(String(_lt), usedKey); } catch (err) {}
-_target = _lt + _hold;
-} else if (fallback > 0) {
-_target = _now + Math.max(0, _hold - fallback);
-}
-if (!(_target > _now)) return;
-const _real = _done;
-_done = o => setTimeout(() => _real(o), Math.max(0, _target - Date.now()));
-}
-if (typeof $request !== "undefined" && $request && /^https?:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get/.test($request.url || "")) {
-const _rh = $request.headers || {};
-let _rua = "";
-for (const k in _rh) if (k.toLowerCase() === "user-agent") { _rua = String(_rh[k] || ""); break; }
-if (/live4iphone|qqlive/i.test(_rua)) { try { $persistentStore.write(String(Date.now()), "txhd_launch_ts"); } catch (err) {} }
-_done({}); return;
-}
-if (typeof $response === "undefined" || !$response) { _done({}); return; }
-const _raw0 = $response.bodyBytes !== undefined ? $response.bodyBytes : $response.body;
-if (!_raw0) { _done({}); return; }
-const _b0 = _raw0 instanceof Uint8Array ? _raw0 : (_raw0 instanceof ArrayBuffer ? new Uint8Array(_raw0) : (ArrayBuffer.isView(_raw0) ? new Uint8Array(_raw0.buffer, _raw0.byteOffset, _raw0.byteLength) : null));
-if (!_b0 || _b0.length < 100) { _done({}); return; }
-function _hasAscii(b, s, e, str) {
-const c0 = str.charCodeAt(0), m = str.length, lim = e - m;
-if (lim < s) return false;
-let i = s;
-outer: while ((i = b.indexOf(c0, i)) >= 0 && i <= lim) {
-for (let j = 1; j < m; j++) if (b[i + j] !== str.charCodeAt(j)) { i++; continue outer; }
-return true;
-}
-return false;
-}
-const _url = (typeof $request !== "undefined" && $request && $request.url) || "";
-const _host = (_url.split("/")[2] || "").split(":")[0];
-if (_host === "i.video.qq.com") {
-if (_b0[0] === 0x09 && _b0[1] === 0x30) {
-const _hsP = 16 + ((_b0[8] << 8) | _b0[9]);
-if (_b0.length > 300 && _hasAscii(_b0, _hsP, Math.min(_b0.length, _hsP + 6000), "ad_report_params") && _hasAscii(_b0, _hsP, _b0.length, "#aid:")) {
-let _rp = null;
-try { _rp = onSplashPreload(_b0); } catch (err) { _rp = null; }
-if (!_rp) { try { _rp = ownSplashEmpty(_b0, _hsP); } catch (err) { _rp = null; } ownSplashMark(false); }
-if (!_rp) { _done({}); return; }
-_done(typeof $task !== "undefined" ? { bodyBytes: toBuf(_rp) } : { body: _rp }); return;
-}
-const _hsC = 16 + ((_b0[8] << 8) | _b0[9]);
-if (_b0.length > 4500 && isChanList(_b0, _hsC)) {
-let _rc = null;
-try { _rc = txChanFrame(_b0); } catch (err) { _rc = null; }
-if (!_rc) { _done({}); return; }
-_done(typeof $task !== "undefined" ? { bodyBytes: toBuf(_rc) } : { body: _rc }); return;
-}
-const _hs0 = 16 + ((_b0[8] << 8) | _b0[9]);
-if (_b0.length > 50000 && _hasAscii(_b0, Math.max(_hs0, _b0.length - 40000), _b0.length, "ChannelTopBarInfo")) {
-_holdUntil("home_hold", 0, "txhd_home_used", 0);
-}
-if (_b0.length < 4500) { _done({}); return; }
-const _hl = (_b0[8] << 8) | _b0[9], _hs = 16 + _hl;
-if (_b0.length - _hs < 64) { _done({}); return; }
-const _he = Math.min(_b0.length, _hs + 260);
-if (_hasAscii(_b0, _hs, _he, "pb.GetTabListRsp") || _hasAscii(_b0, _hs, _he, "pb.PBChannelListResponse")) {
-_done({}); return;
-}
-if (
-!_hasAscii(_b0, _hs, _b0.length, "Ad") &&
-!_hasAscii(_b0, _hs, _b0.length, "VIPActivityEntry") &&
-!_hasAscii(_b0, _hs, _b0.length, "mod_trailer_ad") &&
-!_hasAscii(_b0, _hs, _b0.length, "mod_recommend_ad") &&
-!_hasAscii(_b0, _hs, _b0.length, "personal_center_page") &&
-!_hasAscii(_b0, _hs, _b0.length, "ad_block_") &&
-!_hasAscii(_b0, _hs, _b0.length, "mod_ad")
-) {
-_done({}); return;
-}
-} else if (_b0[0] !== 0x1f || _b0[1] !== 0x8b) {
-_done({}); return;
-}
-} else if (_host === "iacc.qq.com") {
-if (_b0[0] !== 0x13 || _b0[_b0.length - 1] !== 0x03) { _done({}); return; }
-const _cmd = (_b0[8] << 16) | (_b0[9] << 8) | _b0[10];
-if (_cmd !== 129196 && _cmd !== 129513 && _cmd !== 129279) {
-_done({}); return;
-}
-} else if (_host === "bypass.video.qq.com") {
-if (_b0[0] !== 0x1f && _b0[0] !== 0x0a) { _done({}); return; }
-} else if (_host === "config.ab.qq.com") {
-if (!/\/tab\/GetTabRemoteConfig(?:\?|$)/.test(_url)) { _done({}); return; }
-const _h = ($request && $request.headers) || {};
-let _ua = "";
-for (const k in _h) if (k.toLowerCase() === "user-agent") { _ua = String(_h[k] || ""); break; }
-if (!/live4iphone|qqlive/i.test(_ua)) { _done({}); return; }
-_holdUntil("ab_hold", 0, "txhd_ab_used", 800);
-} else {
-_done({}); return;
-}
-const _argRaw = typeof $argument === "string" ? $argument : "";
-const ENABLE_DROP_MORE = (typeof $argument === "object" && $argument !== null && "drop_more" in $argument)
-  ? !($argument.drop_more === false || $argument.drop_more === 0 || $argument.drop_more === "0" || $argument.drop_more === "false")
-  : !/(?:^|&)drop_more=(?:0|false)(?:&|$)/.test(_argRaw);
-const AD_ANY = [
-"AdResponseInfo",
-"InnerAdPromotionEventList",
-"InnerAdCommonPromotionEventActivityList",
-"InnerAdItem",
-"InnerAdOperateCarouselExtraInfo",
-"LoadingConfig",
-"PreloadResourceInfo",
-"AdFeedInfo",
-"AdFocusPoster",
-"AdFeedVideoPoster",
-"AdFeedImagePoster",
-"VIPActivityEntry"
-];
-const DROP_MODULES = ENABLE_DROP_MORE ? ["user_center_more_function"] : [];
-const MARKERS = [
-"AdFeed",
-"AdFocusPoster",
-"AdResponseInfo",
-"InnerAd",
-"VIPActivityEntry",
-"LoadingConfig",
-"PreloadResourceInfo",
-"mod_trailer_ad",
-"mod_recommend_ad",
-"_ad",
-"adfeed",
-"ad_block_",
-"mod_ad"
-].concat(DROP_MODULES);
-const DROP = {};
-/* v1.21：顶部频道栏「强推专题标签」删除（新剧 / 活动专题频道被服务器标成默认频道后，App 会自动插进你的标签栏）。
+  const _normU8 = (u) =>
+    u && u.byteOffset === 0 && u.byteLength === u.buffer.byteLength
+      ? u
+      : new Uint8Array(u);
+  let _done = (o) =>
+    $done(o && o.body instanceof Uint8Array ? { body: _normU8(o.body) } : o);
+  function _holdUntil(name, def, usedKey, fallback) {
+    const _now = Date.now();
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
+    _done = (o) =>
+      setTimeout(() => _real(o), Math.max(0, _target - Date.now()));
+  }
+  if (
+    typeof $request !== "undefined" &&
+    $request &&
+    /^https?:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get/.test(
+      $request.url || "",
+    )
+  ) {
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
+  const _raw0 =
+    $response.bodyBytes !== undefined ? $response.bodyBytes : $response.body;
+  if (!_raw0) {
+    _done({});
+    return;
+  }
+  const _b0 =
+    _raw0 instanceof Uint8Array
+      ? _raw0
+      : _raw0 instanceof ArrayBuffer
+        ? new Uint8Array(_raw0)
+        : ArrayBuffer.isView(_raw0)
+          ? new Uint8Array(_raw0.buffer, _raw0.byteOffset, _raw0.byteLength)
+          : null;
+  if (!_b0 || _b0.length < 100) {
+    _done({});
+    return;
+  }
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
+  const _url =
+    (typeof $request !== "undefined" && $request && $request.url) || "";
+  const _host = (_url.split("/")[2] || "").split(":")[0];
+  if (_host === "i.video.qq.com") {
+    if (_b0[0] === 0x09 && _b0[1] === 0x30) {
+      const _hsP = 16 + ((_b0[8] << 8) | _b0[9]);
+      if (
+        _b0.length > 300 &&
+        _hasAscii(
+          _b0,
+          _hsP,
+          Math.min(_b0.length, _hsP + 6000),
+          "ad_report_params",
+        ) &&
+        _hasAscii(_b0, _hsP, _b0.length, "#aid:")
+      ) {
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
+        _done(
+          typeof $task !== "undefined"
+            ? { bodyBytes: toBuf(_rp) }
+            : { body: _rp },
+        );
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
+        _done(
+          typeof $task !== "undefined"
+            ? { bodyBytes: toBuf(_rc) }
+            : { body: _rc },
+        );
+        return;
+      }
+      const _hs0 = 16 + ((_b0[8] << 8) | _b0[9]);
+      if (
+        _b0.length > 50000 &&
+        _hasAscii(
+          _b0,
+          Math.max(_hs0, _b0.length - 40000),
+          _b0.length,
+          "ChannelTopBarInfo",
+        )
+      ) {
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
+      if (
+        _hasAscii(_b0, _hs, _he, "pb.GetTabListRsp") ||
+        _hasAscii(_b0, _hs, _he, "pb.PBChannelListResponse")
+      ) {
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
+    "VIPActivityEntry",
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
+    "mod_ad",
+  ].concat(DROP_MODULES);
+  const DROP = {};
+  /* v1.21：顶部频道栏「强推专题标签」删除（新剧 / 活动专题频道被服务器标成默认频道后，App 会自动插进你的标签栏）。
    判定（必须同时满足）：频道条目（带 navi_addchan_btn_）+ 字段5=1（默认放进标签栏）+ 字段7=2（网页频道）+ 字段13 的网址是 /s/topic/ 或 /magic-act/ 专题页。
    只在 GetChannelList 响应（含 EditChannelListActivity）里生效；任何解析不确定都原样放行。 */
-function txChanClean(b, s0, e0) {
-  const KEY = [110, 97, 118, 105, 95, 97, 100, 100, 99, 104, 97, 110, 95, 98, 116, 110, 95];
-  function hasKey(s, e) {
-    const lim = e - KEY.length;
-    for (let i = s; (i = b.indexOf(110, i)) >= 0 && i <= lim; i++) {
+  function txChanClean(b, s0, e0) {
+    const KEY = [
+      110, 97, 118, 105, 95, 97, 100, 100, 99, 104, 97, 110, 95, 98, 116, 110,
+      95,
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
+      99, 116, 105, 118, 105, 116, 121,
+    ];
+    const lim = u8.length - m.length;
+    for (let i = s; (i = u8.indexOf(69, i)) >= 0 && i <= lim; i++) {
       let ok = true;
-      for (let j = 1; j < KEY.length; j++) if (b[i + j] !== KEY[j]) { ok = false; break; }
+      for (let j = 1; j < m.length; j++)
+        if (u8[i + j] !== m[j]) {
+          ok = false;
+          break;
+        }
       if (ok) return true;
     }
     return false;
   }
-  let P = 0;
-  function rd(p, e) {
-    let x = 0, m = 1, c;
-    do { if (p >= e || m > 72057594037927936) return -1; c = b[p++]; x += (c & 127) * m; m *= 128; } while (c & 128);
-    P = p; return x;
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
+        if (
+          (c1 & 0xc0) !== 0x80 ||
+          (c2 & 0xc0) !== 0x80 ||
+          (c3 & 0xc0) !== 0x80
+        )
+          return null;
+        const cp =
+          (((c0 & 0x07) << 18) |
+            ((c1 & 0x3f) << 12) |
+            ((c2 & 0x3f) << 6) |
+            (c3 & 0x3f)) -
+          0x10000;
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
+  function ascii(b, s, e) {
+    let r = "";
+    for (let i = s; i < e; i++) {
+      const c = b[i];
+      if (c < 32 || c > 126) return null;
+      r += String.fromCharCode(c);
+    }
+    return r;
+  }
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
+  function u32(b, p) {
+    return ((b[p] << 24) >>> 0) + (b[p + 1] << 16) + (b[p + 2] << 8) + b[p + 3];
+  }
+  function put32(b, p, v) {
+    b[p] = (v >>> 24) & 255;
+    b[p + 1] = (v >>> 16) & 255;
+    b[p + 2] = (v >>> 8) & 255;
+    b[p + 3] = v & 255;
+  }
+  function toBuf(u) {
+    return u.buffer.slice(u.byteOffset, u.byteLength + u.byteOffset);
+  }
+  const LB = [
+    3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43, 51, 59, 67,
+    83, 99, 115, 131, 163, 195, 227, 258,
+  ];
+  const LE = [
+    0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5,
+    5, 5, 5, 0,
+  ];
+  const DB = [
+    1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257, 385, 513,
+    769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385, 24577,
+  ];
+  const DE = [
+    0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10,
+    11, 11, 12, 12, 13, 13,
+  ];
+  const CLO = [
+    16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15,
+  ];
+  function huff(len, n) {
+    const count = new Uint16Array(16),
+      offs = new Uint16Array(16),
+      sym = new Uint16Array(n);
+    for (let i = 0; i < n; i++) count[len[i]]++;
+    count[0] = 0;
+    for (let i = 1; i < 16; i++) offs[i] = offs[i - 1] + count[i - 1];
+    for (let i = 0; i < n; i++) if (len[i]) sym[offs[len[i]]++] = i;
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
+        for (let fill = rev; fill < 512; fill += 1 << l) fast[fill] = entry;
+      }
+      code <<= 1;
+    }
+    return { count: count, sym: sym, fast: fast };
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
+        if (ip >= src.length) throw new Error("eof");
+        bb |= src[ip++] << bc;
+        bc += 8;
+      }
+      const v = bb & ((1 << n) - 1);
+      bb >>>= n;
+      bc -= n;
+      return v;
+    }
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
+            for (let i = 0; i < 288; i++)
+              l[i] = i < 144 ? 8 : i < 256 ? 9 : i < 280 ? 7 : 8;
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
+              let r,
+                v = 0;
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
+    return { data: out.subarray(0, op), end: ip };
+  }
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
   }
-  function fields(s, e) {
-    const out = []; let p = s;
+  function parse(b, s, e) {
+    const out = [];
+    let p = s;
     while (p < e) {
-      const ts = p, k = rd(p, e); if (k < 8) return null; p = P;
-      const f = Math.floor(k / 8), w = k % 8;
-      if (w === 0) { const v = rd(p, e); if (v < 0) return null; out.push({ f: f, w: w, s: ts, vs: p, e: P, v: v }); p = P; }
-      else if (w === 2) { const l = rd(p, e); if (l < 0 || P + l > e) return null; out.push({ f: f, w: w, s: ts, vs: P, e: P + l }); p = P + l; }
-      else if (w === 1 || w === 5) { const n = w === 1 ? 8 : 4; if (p + n > e) return null; out.push({ f: f, w: w, s: ts, vs: p, e: p + n }); p += n; }
-      else return null;
-    }
-    return p === e ? out : null;
-  }
-  function enc(v) { const a = []; while (v >= 128) { a.push((v % 128) | 128); v = Math.floor(v / 128); } a.push(v); return new Uint8Array(a); }
-  function cat(parts) { let n = 0; for (const x of parts) n += x.length; const o = new Uint8Array(n); let k = 0; for (const x of parts) { o.set(x, k); k += x.length; } return o; }
-  function asc(s, e) { let r = ""; for (let i = s; i < e; i++) { const c = b[i]; if (c < 32 || c > 126) return null; r += String.fromCharCode(c); } return r; }
-  function pushedTab(x) {
-    const k = fields(x.vs, x.e);
-    if (!k) return false;
-    let f5 = -1, f7 = -1, url = "", btn = false;
-    for (const z of k) {
-      if (z.f === 5 && z.w === 0) f5 = z.v;
-      else if (z.f === 7 && z.w === 0) f7 = z.v;
-      else if (z.f === 13 && z.w === 2) { const q = fields(z.vs, z.e), u = q && q.find(y => y.f === 2 && y.w === 2); if (u) url = asc(u.vs, u.e) || ""; }
-      else if (z.f === 17 && z.w === 2 && hasKey(z.vs, z.e)) btn = true;
-    }
-    return btn && f5 === 1 && f7 === 2 && /^https?:\/\/[^\/]+\/(?:s\/topic\/|magic-act\/)/.test(url);
-  }
-  function walk(s, e, d) {
-    if (d > 4 || !hasKey(s, e)) return null;
-    const fs = fields(s, e);
+      const ts = p,
+        k = rv(b, p, e);
+      if (k < 8) return null;
+      p = VP;
+      const f = k >>> 3,
+        w = k & 7;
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
+  function isIdentChar(c) {
+    return (
+      (c >= 97 && c <= 122) ||
+      (c >= 65 && c <= 90) ||
+      (c >= 48 && c <= 57) ||
+      c === 95
+    );
+  }
+  function isIdentTail(c) {
+    return (
+      (c >= 97 && c <= 122) || (c >= 65 && c <= 90) || (c >= 48 && c <= 57)
+    );
+  }
+  function indexMarkers(b, s, e) {
+    if (!MARKER_BYTES) MARKER_BYTES = MARKERS.map((m) => [m, utf8(m)]);
+    MARK = {};
+    ALL = [];
+    for (let k = 0; k < MARKER_BYTES.length; k++) {
+      const m = MARKER_BYTES[k][0],
+        nb = MARKER_BYTES[k][1],
+        arr = [];
+      if (m === "_ad") {
+        for (let q = s + 2; (q = b.indexOf(0x64, q)) >= 0 && q < e; q++) {
+          if (b[q - 2] !== 0x5f || b[q - 1] !== 0x61) continue;
+          const p = q - 2,
+            nxt = p + 3 < e ? b[p + 3] : 0;
+          if (isIdentTail(nxt)) continue;
+          if (
+            p >= s + 3 &&
+            b[p - 3] === 0x69 &&
+            b[p - 2] === 0x73 &&
+            b[p - 1] === 0x74
+          )
+            continue;
+          if (
+            p >= s + 3 &&
+            b[p - 3] === 0x69 &&
+            b[p - 2] === 0x74 &&
+            b[p - 1] === 0x68
+          )
+            continue;
+          if (
+            nxt === 0x5f &&
+            p + 7 < e &&
+            b[p + 4] === 0x73 &&
+            b[p + 5] === 0x73 &&
+            b[p + 6] === 0x70
+          )
+            continue;
+          let idStart = p;
+          while (idStart > s && p - idStart < 48 && isIdentChar(b[idStart - 1]))
+            idStart--;
+          if (
+            p - idStart >= 12 &&
+            _hasAscii(b, idStart, idStart + 12, "view_ad_ssp_")
+          )
+            continue;
+          arr.push(p);
+          ALL.push(p);
+          q += 2;
+        }
+      } else {
+        for (let p = s; (p = find(b, nb, p, e)) >= 0; p += nb.length) {
+          arr.push(p);
+          ALL.push(p);
+        }
+      }
+      MARK[m] = arr;
+    }
+    if (ALL.length > 1) ALL.sort((x, y) => x - y);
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
+  function anyName(b, s, e) {
+    if (b[s] !== 0x0a) return null;
+    const l = rv(b, s + 1, e);
+    if (l < 21 || VP + l > e) return null;
+    const p = VP;
+    if (!_hasAscii(b, p, p + 20, "type.googleapis.com/")) return null;
+    const t = ascii(b, p, p + l);
+    return t
+      ? t.slice(Math.max(t.lastIndexOf("."), t.lastIndexOf("/")) + 1)
+      : null;
+  }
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
+  function wrapsAny(b, k) {
+    if (anyName(b, k.vs, k.e)) return true;
+    const w = parse(b, k.vs, k.e);
+    return (
+      !!w && w.some((z) => z.f === 2 && z.w === 2 && anyName(b, z.vs, z.e))
+    );
+  }
+  function adBlock(b, k) {
+    return k.some(
+      (x) =>
+        x.w === 2 &&
+        (((x.f === 3 || x.f === 4) &&
+          AD_ANY.indexOf(anyName(b, x.vs, x.e)) >= 0) ||
+          (x.f === 10 && has("AdFeed", x.vs, x.e) && wrapsAny(b, x))),
+    );
+  }
+  function adAtPath(b, kids) {
+    return blocksAt(b, kids).some((k) => adBlock(b, k));
+  }
+  function adOnlyAtPath(b, kids) {
+    const l = blocksAt(b, kids);
+    return l.length > 0 && l.every((k) => adBlock(b, k));
+  }
+  function isAdElement(b, x, kids) {
+    for (let i = 0; i < kids.length; i++) {
+      const k = kids[i];
+      if (k.w !== 2 || (k.f !== 1 && k.f !== 2 && k.f !== 10)) continue;
+      if (k.f === 10 && has("AdFeed", k.vs, x.e) && wrapsAny(b, k)) return true;
+      const t = anyName(b, k.vs, k.e);
+      if (t) {
+        if (AD_ANY.indexOf(t) >= 0) return true;
+        if (
+          x.f === 1 &&
+          k.f === 2 &&
+          t === "DetailSectionExtraInfo" &&
+          (_hasAscii(b, k.vs, k.e, "mod_trailer_ad") ||
+            _hasAscii(b, k.vs, k.e, "mod_recommend_ad"))
+        )
+          return true;
+      }
+    }
+    if (x.f === 2 && has("VIPActivityEntry", x.vs, x.e)) {
+      const f4 = kids.find((k) => k.f === 4 && k.w === 2);
+      if (f4 && ascii(b, f4.vs, f4.e) === "vip_bar_section") return true;
+    }
+    if (
+      x.f === 1 &&
+      has("InnerAd", x.vs, x.e) &&
+      _hasAscii(b, x.vs, x.e, "InnerAdOperateCarouselExtraInfo")
+    )
+      return true;
+    const f1 = kids.find((k) => k.f === 1 && k.w === 2),
+      f2 = kids.find((k) => k.f === 2 && k.w === 2);
+    if (f1 && f2) {
+      if (x.f === 1 && f1.e - f1.vs < 64 && !kids.some((z) => z.f > 2)) {
+        const slotId = ascii(b, f1.vs, f1.e);
+        if (slotId && /(?:^ad_|_ad_|_ad$|^mod_ad)/.test(slotId)) return true;
+      }
+      if (f2.e - f2.vs > 3 && f2.e - f2.vs < 64) {
+        const t = ascii(b, f2.vs, f2.e),
+          id = ascii(b, f1.vs, f1.e);
+        if (t && id && DROP_MODULES.indexOf(t) >= 0 && /\.\d+\.\d+$/.test(id))
+          return true;
+        if (
+          t &&
+          id !== null &&
+          /^[a-z0-9_]+$/.test(t) &&
+          /(^ad_|_ad_|_ad$|^mod_ad|adfeed$)/.test(t) &&
+          (id === "" ||
+            /\.\d+\.\d+$/.test(id) ||
+            /^(?:ad_block_|mod_ad)/.test(id))
+        )
+          return true;
+        if (
+          id &&
+          /^(?:ad_block_\d+|mod_adfeed)$/.test(id) &&
+          (has("AdFeed", x.vs, x.e) || has("InnerAd", x.vs, x.e))
+        )
+          return true;
+        if (
+          x.f === 1 &&
+          t &&
+          id !== null &&
+          /^[a-z0-9_]+$/i.test(t) &&
+          has("AdFeed", x.vs, x.e) &&
+          !kids.some((z) => z.f === 4 && z.w === 2) &&
+          _hasAscii(
+            b,
+            x.vs,
+            x.e,
+            "type.googleapis.com/com.tencent.qqlive.protocol.pb.AdFeedInfo",
+          )
+        )
+          return true;
+      }
+    }
+    if (
+      (!f1 || f1.e === f1.vs || ascii(b, f1.vs, f1.e) === "outerPaster") &&
+      (has("AdFeed", x.vs, x.e) || has("InnerAd", x.vs, x.e)) &&
+      adAtPath(b, kids)
+    )
+      return true;
+    if (adOnlyAtPath(b, kids)) return true;
+    if ((x.f === 1 || x.f === 3) && adBlock(b, kids)) return true;
+    return false;
+  }
+  function clean(b, s, e, depth, preFs) {
+    if (depth > 48 || !has(null, s, e)) return null;
+    const fs = preFs || parse(b, s, e);
     if (!fs) return null;
-    const parts = []; let last = s, changed = false;
-    for (const x of fs) {
-      if (x.w !== 2 || !hasKey(x.vs, x.e)) continue;
-      let rep;
-      if (pushedTab(x)) rep = new Uint8Array(0);
-      else { const r = walk(x.vs, x.e, d + 1); if (!r) continue; rep = cat([enc(x.f * 8 + 2), enc(r.length), r]); }
-      parts.push(b.subarray(last, x.s)); parts.push(rep); last = x.e; changed = true;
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
+  function transform(b, s, e) {
+    const hasPc = _hasAscii(b, s, e, "personal_center_page");
+    if (!ALL.length && !hasPc) return null;
+    const top = parse(b, s, e);
+    if (!top) return null;
+    if (hasPc) {
+      const f5 = top.find(
+        (x) =>
+          x.f === 5 &&
+          x.w === 2 &&
+          _hasAscii(b, x.vs, x.e, "personal_center_page"),
+      );
+      if (f5) {
+        const edits = new Map();
+        for (const x of top)
+          if (x.w === 2 && x !== f5 && _hasAscii(b, x.vs, x.e, "pb.AdFeed"))
+            edits.set(x, DROP);
+        const cf5 = clean(b, f5.vs, f5.e, 1);
+        if (cf5) edits.set(f5, lenField(5, cf5));
+        if (edits.size) return rebuild(b, s, e, top, edits);
+      }
+    }
+    return clean(b, s, e, 0, top);
+  }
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
+    if (
+      _hasAscii(u8, he, headEnd, "pb.PBChannelListResponse") ||
+      _hasAscii(u8, he, headEnd, "pb.GetTabListRsp")
+    )
+      return null;
+    indexMarkers(u8, he, total);
+    const body = transform(u8, he, total);
+    if (!body) return null;
+    const out = concat([u8.subarray(0, he), body]);
+    put32(out, 4, out.length);
+    return gz ? gzip(out) : out;
+  }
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
+    } else throw new Error("jint");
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
+  function jFields(b, s, e) {
+    const out = [];
+    let p = s;
+    while (p < e) {
+      const h = jHead(b, p),
+        vs = VP;
+      if (h[1] === 11) throw new Error("jend");
+      const q = jSkip(b, vs, h[1], e);
+      out.push({ tag: h[0], t: h[1], s: p, vs: vs, e: q });
+      p = q;
+    }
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
+        v & 255,
+      ]),
+    );
+  }
+  function jStrEnc(tag, d) {
+    if (d.length < 256)
+      return concat([new Uint8Array(jHeadEnc(tag, 6).concat([d.length])), d]);
+    const h = new Uint8Array(jHeadEnc(tag, 7).concat([0, 0, 0, 0]));
+    put32(h, h.length - 4, d.length);
+    return concat([h, d]);
+  }
+  function jSimpleList(tag, d) {
+    return concat([
+      new Uint8Array(jHeadEnc(tag, 13).concat([0])),
+      jIntEnc(0, d.length),
+      d,
+    ]);
+  }
+  function jUtf8Str(b, x) {
+    return x.t === 6
+      ? text(b, x.vs + 1, x.e)
+      : x.t === 7
+        ? text(b, x.vs + 4, x.e)
+        : null;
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
     }
     if (!changed) return null;
     parts.push(b.subarray(last, e));
-    return cat(parts);
+    return concat(parts);
+  }
+  function fixPauseAd(b, s, e) {
+    const fs = jFields(b, s, e),
+      edits = new Map();
+    const w = fs.find((x) => x.tag === 1 && x.t === 10 && b[x.e - 1] === 0x0b);
+    if (w) {
+      const ws = jFields(b, w.vs, w.e - 1),
+        l = ws.find((x) => x.tag === 1 && x.t === 13);
+      if (l) {
+        jHead(b, l.vs);
+        const n = jInt(b, VP),
+          ds = VP;
+        if (
+          ds + n === l.e &&
+          n > 0 &&
+          (_hasAscii(b, ds, l.e, "livemsg") ||
+            _hasAscii(b, ds, l.e, "ad_pause") ||
+            _hasAscii(b, ds, l.e, "pgdt"))
+        ) {
+          const we = new Map();
+          const c0 = ws.find(
+            (x) => x.tag === 0 && (x.t === 0 || x.t === 1 || x.t === 2),
+          );
+          if (c0) we.set(c0, jIntEnc(0, 0));
+          let inner = null;
+          try {
+            inner = jFields(b, ds, l.e);
+          } catch (err) {
+            inner = null;
+          }
+          const list = inner && inner.find((x) => x.tag === 0 && x.t === 9);
+          if (list && jInt(b, list.vs) > 0) {
+            we.set(
+              l,
+              jSimpleList(
+                1,
+                concat([new Uint8Array(jHeadEnc(0, 9)), jIntEnc(0, 0)]),
+              ),
+            );
+          } else {
+            we.set(l, jSimpleList(1, new Uint8Array(0)));
+          }
+          edits.set(
+            w,
+            concat([
+              b.subarray(w.s, w.vs),
+              jRebuild(b, w.vs, w.e - 1, ws, we),
+              new Uint8Array([0x0b]),
+            ]),
+          );
+        }
+      }
+    }
+    const f8 = fs.find((x) => x.tag === 8 && x.t === 10 && b[x.e - 1] === 0x0b);
+    if (f8 && _hasAscii(b, f8.vs, f8.e, '"aid"')) {
+      const f8s = jFields(b, f8.vs, f8.e - 1),
+        ordList = f8s.find((x) => x.tag === 0 && x.t === 9);
+      if (ordList && jInt(b, ordList.vs) > 0) {
+        const e8 = new Map();
+        e8.set(
+          ordList,
+          concat([new Uint8Array(jHeadEnc(0, 9)), jIntEnc(0, 0)]),
+        );
+        edits.set(
+          f8,
+          concat([
+            b.subarray(f8.s, f8.vs),
+            jRebuild(b, f8.vs, f8.e - 1, f8s, e8),
+            new Uint8Array([0x0b]),
+          ]),
+        );
+      }
+    }
+    return edits.size ? jRebuild(b, s, e, fs, edits) : null;
+  }
+  function fixSplash(b, s, e) {
+    if (
+      !_hasAscii(b, s, e, "ad_splash") &&
+      !_hasAscii(b, s, e, "SpaServerData")
+    )
+      return null;
+    const fs = jFields(b, s, e),
+      edits = new Map();
+    for (const x of fs)
+      if (
+        (x.tag === 2 || x.tag === 3 || x.tag === 4) &&
+        x.t === 9 &&
+        jInt(b, x.vs) > 0
+      )
+        edits.set(
+          x,
+          concat([new Uint8Array(jHeadEnc(x.tag, 9)), jIntEnc(0, 0)]),
+        );
+    return edits.size ? jRebuild(b, s, e, fs, edits) : null;
+  }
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
+        ve,
+        val = null;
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
+      out.push({ f, w, s: fs, e: p, vs, ve, val });
+    }
+    if (p !== e) throw new Error("pbtrail");
+    return out;
+  }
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
+  function pbLen(f, bytes) {
+    return concat([pbVarEnc(f * 8 + 2), pbVarEnc(bytes.length), bytes]);
+  }
+  function pbOne(b, list, f) {
+    const x = list.filter((z) => z.f === f);
+    if (x.length !== 1) throw new Error("pbone" + f);
+    return x[0];
+  }
+  function pbStr(b, x) {
+    return ascii(b, x.vs, x.ve);
+  }
+  function pbRebuild(b, s, e, fn) {
+    const parts = [];
+    for (const x of pbFields(b, s, e)) {
+      const r = fn(x);
+      if (r === undefined) parts.push(b.subarray(x.s, x.e));
+      else if (r !== null) parts.push(r);
+    }
+    return concat(parts);
+  }
+  function ownSplashArg() {
+    if (typeof $argument === "object" && $argument !== null) {
+      return Boolean(
+        $argument.own_splash &&
+        $argument.own_splash !== "0" &&
+        $argument.own_splash !== "false",
+      );
+    }
+    return !/(?:^|&)own_splash=(?:0|false)(?:&|$)/.test(
+      typeof $argument === "string" ? $argument : "",
+    );
+  }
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
+  function ownSplashMark(ok) {
+    try {
+      $persistentStore.write(
+        ok ? String(Date.now()) : "0",
+        "txhd_own_splash_ts",
+      );
+    } catch (err) {}
+  }
+  function ownSplashOrder(b, o) {
+    const md5 = "8395b5f29fe4e2c62deccf51c736aa86",
+      sha = "039ab23e4fb8c3fb56fb2633e3b1e8c85079ce9c25428be60f1e94320710780c";
+    const url =
+      "http://pgdt.gtimg.cn/141/20204/snscosdownload/SZ/reserved/7478686473706c6173686c6f676f31380000008d00004eec?ck=" +
+      md5 +
+      "&m=" +
+      md5 +
+      "&sha256=" +
+      sha +
+      "&md5=" +
+      md5;
+    let hit = 0;
+    const out = pbRebuild(b, o.vs, o.ve, (x) => {
+      if (x.f !== 2 || x.w !== 2) return undefined;
+      return pbLen(
+        2,
+        pbRebuild(b, x.vs, x.ve, (y) => {
+          if (y.f !== 2 || y.w !== 2) return undefined;
+          return pbLen(
+            2,
+            pbRebuild(b, y.vs, y.ve, (z) => {
+              if (z.w !== 2) return undefined;
+              if (z.f === 3) return null;
+              if (z.f === 4)
+                return pbLen(
+                  4,
+                  concat([
+                    pbLen(1, new Uint8Array(0)),
+                    pbLen(2, new Uint8Array(0)),
+                  ]),
+                );
+              if (z.f !== 2) return undefined;
+              return pbLen(
+                2,
+                pbRebuild(b, z.vs, z.ve, (q) => {
+                  if (q.f !== 3 || q.w !== 2) return undefined;
+                  return pbLen(
+                    3,
+                    pbRebuild(b, q.vs, q.ve, (r) => {
+                      if (r.f !== 1 || r.w !== 2) return undefined;
+                      if (!/^https?:\/\//.test(pbStr(b, r)))
+                        throw new Error("ourl");
+                      hit++;
+                      return pbLen(1, utf8(url));
+                    }),
+                  );
+                }),
+              );
+            }),
+          );
+        }),
+      );
+    });
+    if (hit !== 1) throw new Error("ohit" + hit);
+    return out;
+  }
+  function ownSplashL6(b, s6, e6) {
+    const l6 = pbFields(b, s6, e6);
+    const orders = l6.filter((x) => x.f === 3 && x.w === 2),
+      days = l6.filter((x) => x.f === 1 && x.w === 2),
+      sch = l6.filter((x) => x.f === 2 && x.w === 2);
+    if (!orders.length || !days.length) throw new Error("o6");
+    const refIds = new Set();
+    const dayInfo = days.map((d) => {
+      const fs = pbFields(b, d.vs, d.ve),
+        e4 = fs.filter((x) => x.f === 4 && x.w === 2),
+        e5 = fs.filter((x) => x.f === 5 && x.w === 2),
+        dt = pbOne(b, fs, 1);
+      const ids = e4.map((x) => pbStr(b, pbOne(b, pbFields(b, x.vs, x.ve), 1)));
+      ids.forEach((i) => refIds.add(i));
+      return { d, dt, e4, e5, ids };
+    });
+    let tpl = null,
+      tid = "";
+    for (const o of orders) {
+      const of = pbFields(b, o.vs, o.ve);
+      const id = pbStr(
+        b,
+        pbOne(b, pbFields(b, pbOne(b, of, 1).vs, pbOne(b, of, 1).ve), 1),
+      );
+      if (!refIds.has(id)) continue;
+      const c2 = of.find((x) => x.f === 2 && x.w === 2);
+      if (!c2) continue;
+      const c22 = pbFields(b, c2.vs, c2.ve).find((x) => x.f === 2 && x.w === 2);
+      if (!c22) continue;
+      const l22 = pbFields(b, c22.vs, c22.ve),
+        t = l22.find((x) => x.f === 1 && x.w === 0),
+        cr = l22.find((x) => x.f === 2 && x.w === 2);
+      if (!t || t.val !== 4 || !cr) continue;
+      const crl = pbFields(b, cr.vs, cr.ve),
+        kind = crl.find((x) => x.f === 2 && x.w === 0);
+      if (!kind || kind.val !== 1 || !crl.find((x) => x.f === 3 && x.w === 2))
+        continue;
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
+    for (const di of dayInfo)
+      parts.push(
+        pbLen(
+          1,
+          concat([
+            b.subarray(di.dt.s, di.dt.e),
+            b.subarray(t4.s, t4.e),
+            b.subarray(t5.s, t5.e),
+          ]),
+        ),
+      );
+    if (sch.length)
+      parts.push(
+        pbLen(
+          2,
+          pbRebuild(b, sch[0].vs, sch[0].ve, (x) =>
+            x.f === 1 && x.w === 2 ? pbLen(1, utf8(tid)) : undefined,
+          ),
+        ),
+      );
+    parts.push(pbLen(3, ownSplashOrder(b, tpl)));
+    for (const x of l6)
+      if (x.f !== 1 && x.f !== 2 && x.f !== 3) parts.push(b.subarray(x.s, x.e));
+    return concat(parts);
+  }
+  function onSplashPreload(u8) {
+    if (u8.length < 200 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
+    const total = u32(u8, 4),
+      he = 16 + ((u8[8] << 8) | u8[9]);
+    if (total !== u8.length || he >= total) return null;
+    const top = pbFields(u8, he, total);
+    if (top.length !== 1 || top[0].f !== 2 || top[0].w !== 2) return null;
+    const l2 = pbFields(u8, top[0].vs, top[0].ve),
+      f6 = l2.filter((x) => x.f === 6 && x.w === 2);
+    if (f6.length !== 1) return null;
+    let n6 = null;
+    if (ownSplashArg()) {
+      try {
+        n6 = ownSplashL6(u8, f6[0].vs, f6[0].ve);
+      } catch (err) {
+        n6 = null;
+      }
+    }
+    const nl2 = concat(
+      l2
+        .filter((x) => x.f !== 6 || n6)
+        .map((x) => (x.f === 6 ? pbLen(6, n6) : u8.subarray(x.s, x.e))),
+    );
+    const out = concat([u8.subarray(0, he), pbLen(2, nl2)]);
+    put32(out, 4, out.length);
+    ownSplashMark(!!n6);
+    return out;
+  }
+  function ownSplashEmpty(u8, he) {
+    const out = concat([u8.subarray(0, he), pbLen(2, new Uint8Array(0))]);
+    put32(out, 4, out.length);
+    return out;
+  }
+  function fixAdSdkConfig(b, s, e) {
+    const fs = jFields(b, s, e),
+      jf = fs.find((x) => x.tag === 1 && (x.t === 6 || x.t === 7));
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
+    if (o.richMediaConfig && typeof o.richMediaConfig === "object")
+      o.richMediaConfig.splashRichAdTimeoutInterval = 0;
+    if (o.pendantAdConfig && typeof o.pendantAdConfig === "object") {
+      o.pendantAdConfig.openStatus = false;
+      o.pendantAdConfig.showTimesPerDay = 0;
+      o.pendantAdConfig.openPage = [];
+    }
+    if (o.feedAdConfig && typeof o.feedAdConfig === "object")
+      o.feedAdConfig.enableFilterCachedFeedsAd = true;
+    if (o.insideVideoAdConfig && typeof o.insideVideoAdConfig === "object") {
+      o.insideVideoAdConfig.enableVideoCache = false;
+      o.insideVideoAdConfig.maxVideoCacheCount = 0;
+      o.insideVideoAdConfig.maxRewardAdCacheCount = 0;
+    }
+    if (o.wvpConfig && typeof o.wvpConfig === "object")
+      o.wvpConfig.enableLandingPagePreload = false;
+    const edits = new Map();
+    edits.set(jf, jStrEnc(1, utf8(JSON.stringify(o))));
+    return jRebuild(b, s, e, fs, edits);
+  }
+  function onAbConfig(raw) {
+    let u8 = raw,
+      gz = false;
+    if (u8[0] === 0x1f && u8[1] === 0x8b) {
+      u8 = gunzip(u8);
+      gz = true;
+    }
+    const top = parse(u8, 0, u8.length);
+    if (
+      !top ||
+      !top.some((x) => x.f === 1 && x.w === 0 && x.v === 100) ||
+      !top.some((x) => x.f === 3 && x.w === 2)
+    )
+      return null;
+    const KEY = "simple_mode_config",
+      kb = utf8(KEY);
+    let out = null,
+      found = false;
+    for (const x of top) {
+      if (x.f !== 3 || x.w !== 2 || find(u8, kb, x.vs, x.e) < 0) continue;
+      const ef = parse(u8, x.vs, x.e),
+        k = ef && ef.find((z) => z.f === 1 && z.w === 2),
+        v = ef && ef.find((z) => z.f === 2 && z.w === 2);
+      if (!k || !v || ascii(u8, k.vs, k.e) !== KEY) continue;
+      found = true;
+      const vf = parse(u8, v.vs, v.e),
+        j = vf && vf.find((z) => z.f === 1 && z.w === 2);
+      if (!j) return null;
+      let o;
+      try {
+        o = JSON.parse(text(u8, j.vs, j.e));
+      } catch (err) {
+        return null;
+      }
+      if (!o || typeof o !== "object") return null;
+      const lc =
+        o.launch_config && typeof o.launch_config === "object"
+          ? o.launch_config
+          : {};
+      if (o.enable === 1 && lc.enable === 1 && lc.delay_create_tab_enable === 1)
+        return null;
+      o.enable = 1;
+      lc.enable = 1;
+      lc.delay_create_tab_enable = 1;
+      if (typeof lc.delay_create_tab_whitelist !== "string")
+        lc.delay_create_tab_whitelist = "";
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
+          delay_create_tab_whitelist: "",
+        },
+        feature_config: {
+          enable: 0,
+          tab_bar_cut_enable: 0,
+          tab_bar_cut_whitelist: "",
+        },
+      });
+      out = concat([
+        u8,
+        lenField(
+          3,
+          concat([
+            lenField(1, kb),
+            lenField(
+              2,
+              concat([
+                lenField(1, utf8(js)),
+                ev(16),
+                ev(11276),
+                lenField(4, kb),
+              ]),
+            ),
+          ]),
+        ),
+      ]);
+    }
+    if (!out) return null;
+    return gz ? gzip(out) : out;
+  }
+  function onJce(b) {
+    const n = b.length;
+    if (n < 100 || b[0] !== 0x13 || u32(b, 1) !== n || b[n - 1] !== 0x03)
+      return null;
+    const cmd = (b[8] << 16) | (b[9] << 8) | b[10];
+    const fix =
+      cmd === 129196
+        ? fixPauseAd
+        : cmd === 129513
+          ? fixAdSdkConfig
+          : cmd === 129279
+            ? fixSplash
+            : null;
+    if (!fix) return null;
+    const gz = find(b, [0x1f, 0x8b, 0x08], 60, Math.min(n, 140));
+    if (gz < 4) return null;
+    const inner = gunzip(b.subarray(gz, n - 1)),
+      m = inner.length;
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
+      inner.subarray(body.e, m),
+    ]);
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
+    _done(typeof $task !== "undefined" ? { bodyBytes: toBuf(r) } : { body: r });
+  } catch (e) {
+    _done({});
   }
-  return walk(s0, e0, 0);
-}
-function txChanFrame(u8) {
-  if (u8.length < 200 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
-  const total = ((u8[4] << 24) >>> 0) + (u8[5] << 16) + (u8[6] << 8) + u8[7], he = 16 + ((u8[8] << 8) | u8[9]);
-  if (total !== u8.length || he >= total) return null;
-  const body = txChanClean(u8, he, total);
-  if (!body) return null;
-  const out = new Uint8Array(he + body.length);
-  out.set(u8.subarray(0, he), 0); out.set(body, he);
-  const n = out.length; out[4] = (n >>> 24) & 255; out[5] = (n >>> 16) & 255; out[6] = (n >>> 8) & 255; out[7] = n & 255;
-  return out;
-}
-function isChanList(u8, s) {
-  const m = [69, 100, 105, 116, 67, 104, 97, 110, 110, 101, 108, 76, 105, 115, 116, 65, 99, 116, 105, 118, 105, 116, 121];
-  const lim = u8.length - m.length;
-  for (let i = s; (i = u8.indexOf(69, i)) >= 0 && i <= lim; i++) {
-    let ok = true;
-    for (let j = 1; j < m.length; j++) if (u8[i + j] !== m[j]) { ok = false; break; }
-    if (ok) return true;
-  }
-  return false;
-}
-function utf8(s) {
-const n = s.length, out = new Uint8Array(n * 3);
-let p = 0;
-for (let i = 0; i < n; i++) {
-let c = s.charCodeAt(i);
-if (c < 0x80) out[p++] = c;
-else if (c < 0x800) { out[p++] = 0xc0 | (c >> 6); out[p++] = 0x80 | (c & 63); }
-else if (c >= 0xd800 && c <= 0xdbff && i + 1 < n) {
-const c2 = s.charCodeAt(i + 1);
-if (c2 >= 0xdc00 && c2 <= 0xdfff) {
-c = 0x10000 + (((c & 0x3ff) << 10) | (c2 & 0x3ff)); i++;
-out[p++] = 0xf0 | (c >> 18); out[p++] = 0x80 | ((c >> 12) & 63); out[p++] = 0x80 | ((c >> 6) & 63); out[p++] = 0x80 | (c & 63);
-} else { out[p++] = 0xe0 | (c >> 12); out[p++] = 0x80 | ((c >> 6) & 63); out[p++] = 0x80 | (c & 63); }
-} else { out[p++] = 0xe0 | (c >> 12); out[p++] = 0x80 | ((c >> 6) & 63); out[p++] = 0x80 | (c & 63); }
-}
-return out.subarray(0, p);
-}
-function text(b, s, e) {
-const codes = [], chunks = [];
-let i = s;
-while (i < e) {
-const c0 = b[i++];
-if (c0 < 0x80) codes.push(c0);
-else if ((c0 & 0xe0) === 0xc0) {
-if (i >= e) return null;
-const c1 = b[i++]; if ((c1 & 0xc0) !== 0x80) return null;
-codes.push(((c0 & 0x1f) << 6) | (c1 & 0x3f));
-} else if ((c0 & 0xf0) === 0xe0) {
-if (i + 1 >= e) return null;
-const c1 = b[i++], c2 = b[i++]; if ((c1 & 0xc0) !== 0x80 || (c2 & 0xc0) !== 0x80) return null;
-codes.push(((c0 & 0x0f) << 12) | ((c1 & 0x3f) << 6) | (c2 & 0x3f));
-} else if ((c0 & 0xf8) === 0xf0) {
-if (i + 2 >= e) return null;
-const c1 = b[i++], c2 = b[i++], c3 = b[i++];
-if ((c1 & 0xc0) !== 0x80 || (c2 & 0xc0) !== 0x80 || (c3 & 0xc0) !== 0x80) return null;
-const cp = (((c0 & 0x07) << 18) | ((c1 & 0x3f) << 12) | ((c2 & 0x3f) << 6) | (c3 & 0x3f)) - 0x10000;
-codes.push(0xd800 | (cp >> 10), 0xdc00 | (cp & 0x3ff));
-} else return null;
-if (codes.length >= 2048) { chunks.push(String.fromCharCode.apply(null, codes)); codes.length = 0; }
-}
-if (codes.length) chunks.push(String.fromCharCode.apply(null, codes));
-return chunks.length === 1 ? chunks[0] : chunks.join("");
-}
-function ascii(b, s, e) {
-let r = "";
-for (let i = s; i < e; i++) { const c = b[i]; if (c < 32 || c > 126) return null; r += String.fromCharCode(c); }
-return r;
-}
-function concat(parts) {
-let n = 0;
-for (let i = 0; i < parts.length; i++) n += parts[i].length;
-const o = new Uint8Array(n);
-let k = 0;
-for (let i = 0; i < parts.length; i++) { o.set(parts[i], k); k += parts[i].length; }
-return o;
-}
-function find(h, n, s, e) {
-const f = n[0], m = n.length, lim = e - m;
-if (lim < s) return -1;
-let i = s;
-outer: while ((i = h.indexOf(f, i)) >= 0 && i <= lim) {
-for (let j = 1; j < m; j++) if (h[i + j] !== n[j]) { i++; continue outer; }
-return i;
-}
-return -1;
-}
-function u32(b, p) { return ((b[p] << 24) >>> 0) + (b[p + 1] << 16) + (b[p + 2] << 8) + b[p + 3]; }
-function put32(b, p, v) { b[p] = (v >>> 24) & 255; b[p + 1] = (v >>> 16) & 255; b[p + 2] = (v >>> 8) & 255; b[p + 3] = v & 255; }
-function toBuf(u) { return u.buffer.slice(u.byteOffset, u.byteLength + u.byteOffset); }
-const LB = [3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43, 51, 59, 67, 83, 99, 115, 131, 163, 195, 227, 258];
-const LE = [0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 0];
-const DB = [1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257, 385, 513, 769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385, 24577];
-const DE = [0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13];
-const CLO = [16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15];
-function huff(len, n) {
-const count = new Uint16Array(16), offs = new Uint16Array(16), sym = new Uint16Array(n);
-for (let i = 0; i < n; i++) count[len[i]]++;
-count[0] = 0;
-for (let i = 1; i < 16; i++) offs[i] = offs[i - 1] + count[i - 1];
-for (let i = 0; i < n; i++) if (len[i]) sym[offs[len[i]]++] = i;
-const fast = new Uint16Array(512);
-let code = 0, idx = 0;
-for (let l = 1; l <= 9; l++) {
-const c = count[l];
-for (let k = 0; k < c; k++) {
-const s = sym[idx++];
-let rev = 0, tmp = code++;
-for (let b = 0; b < l; b++) { rev = (rev << 1) | (tmp & 1); tmp >>= 1; }
-const entry = (l << 11) | s;
-for (let fill = rev; fill < 512; fill += (1 << l)) fast[fill] = entry;
-}
-code <<= 1;
-}
-return { count: count, sym: sym, fast: fast };
-}
-function inflate(src, start) {
-let ip = start, bb = 0, bc = 0, op = 0, out = new Uint8Array(src.length * 4 + 4096);
-function room(n) {
-if (op + n <= out.length) return;
-let l = out.length * 2;
-while (l < op + n) l *= 2;
-const o = new Uint8Array(l); o.set(out.subarray(0, op)); out = o;
-}
-function bits(n) {
-while (bc < n) { if (ip >= src.length) throw new Error("eof"); bb |= src[ip++] << bc; bc += 8; }
-const v = bb & ((1 << n) - 1); bb >>>= n; bc -= n; return v;
-}
-function dec(h) {
-while (bc < 9 && ip < src.length) { bb |= src[ip++] << bc; bc += 8; }
-if (bc >= 9) { const e = h.fast[bb & 511]; if (e) { const l = e >>> 11; bb >>>= l; bc -= l; return e & 2047; } }
-let code = 0, first = 0, index = 0;
-for (let l = 1; l < 16; l++) {
-code |= bits(1);
-const c = h.count[l];
-if (code - c < first) return h.sym[index + (code - first)];
-index += c; first += c; first <<= 1; code <<= 1;
-}
-throw new Error("huff");
-}
-let fl = null, fd = null;
-for (;;) {
-const last = bits(1), type = bits(2);
-if (type === 0) {
-bb = 0; bc = 0;
-const n = src[ip] | (src[ip + 1] << 8); ip += 4;
-if (ip + n > src.length) throw new Error("stored");
-room(n); out.set(src.subarray(ip, ip + n), op); op += n; ip += n;
-} else if (type === 1 || type === 2) {
-let hl, hd;
-if (type === 1) {
-if (!fl) {
-const l = new Uint8Array(288);
-for (let i = 0; i < 288; i++) l[i] = i < 144 ? 8 : i < 256 ? 9 : i < 280 ? 7 : 8;
-fl = huff(l, 288); fd = huff(new Uint8Array(30).fill(5), 30);
-}
-hl = fl; hd = fd;
-} else {
-const nl = bits(5) + 257, nd = bits(5) + 1, nc = bits(4) + 4, cl = new Uint8Array(19);
-for (let i = 0; i < nc; i++) cl[CLO[i]] = bits(3);
-const ch = huff(cl, 19), ls = new Uint8Array(nl + nd);
-for (let i = 0; i < nl + nd;) {
-const s = dec(ch);
-if (s < 16) ls[i++] = s;
-else {
-let r, v = 0;
-if (s === 16) { v = ls[i - 1]; r = 3 + bits(2); }
-else if (s === 17) r = 3 + bits(3);
-else r = 11 + bits(7);
-while (r--) ls[i++] = v;
-}
-}
-hl = huff(ls.subarray(0, nl), nl); hd = huff(ls.subarray(nl), nd);
-}
-for (;;) {
-let s = dec(hl);
-if (s < 256) { room(1); out[op++] = s; }
-else if (s === 256) break;
-else {
-s -= 257;
-const len = LB[s] + bits(LE[s]), ds = dec(hd), dist = DB[ds] + bits(DE[ds]);
-room(len);
-if (dist >= len) { out.copyWithin(op, op - dist, op - dist + len); op += len; }
-else { for (let i = 0; i < len; i++, op++) out[op] = out[op - dist]; }
-}
-}
-} else throw new Error("type");
-if (last) break;
-}
-return { data: out.subarray(0, op), end: ip };
-}
-function gunzip(b) {
-if (b[0] !== 0x1f || b[1] !== 0x8b || b[2] !== 8) throw new Error("gz");
-const f = b[3]; let p = 10;
-if (f & 4) p += 2 + (b[p] | (b[p + 1] << 8));
-if (f & 8) { while (b[p]) p++; p++; }
-if (f & 16) { while (b[p]) p++; p++; }
-if (f & 2) p += 2;
-return inflate(b, p).data;
-}
-let CRC = null;
-function crc32(b) {
-if (!CRC) {
-CRC = new Uint32Array(256);
-for (let n = 0; n < 256; n++) { let c = n; for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1; CRC[n] = c >>> 0; }
-}
-let c = 0xffffffff;
-for (let i = 0; i < b.length; i++) c = CRC[(c ^ b[i]) & 255] ^ (c >>> 8);
-return (c ^ 0xffffffff) >>> 0;
-}
-function gzip(d) {
-const blocks = Math.max(1, Math.ceil(d.length / 65535));
-const o = new Uint8Array(10 + blocks * 5 + d.length + 8);
-o.set([0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 255]);
-let p = 10;
-for (let i = 0; i < blocks; i++) {
-const s = i * 65535, n = Math.min(65535, d.length - s);
-o[p++] = i === blocks - 1 ? 1 : 0;
-o[p++] = n & 255; o[p++] = n >> 8; o[p++] = ~n & 255; o[p++] = (~n >> 8) & 255;
-o.set(d.subarray(s, s + n), p); p += n;
-}
-const c = crc32(d), z = d.length >>> 0;
-o[p++] = c & 255; o[p++] = (c >>> 8) & 255; o[p++] = (c >>> 16) & 255; o[p++] = c >>> 24;
-o[p++] = z & 255; o[p++] = (z >>> 8) & 255; o[p++] = (z >>> 16) & 255; o[p++] = z >>> 24;
-return o;
-}
-let VP = 0;
-function rv(b, p, e) {
-let x = 0, m = 1, c;
-do { if (p >= e || m > 72057594037927936) return -1; c = b[p++]; x += (c & 127) * m; m *= 128; } while (c & 128);
-VP = p; return x;
-}
-function ev(v) {
-const a = [];
-while (v >= 128) { a.push((v % 128) | 128); v = Math.floor(v / 128); }
-a.push(v); return new Uint8Array(a);
-}
-function lenField(f, d) { return concat([ev(f * 8 + 2), ev(d.length), d]); }
-function parse(b, s, e) {
-const out = []; let p = s;
-while (p < e) {
-const ts = p, k = rv(b, p, e);
-if (k < 8) return null;
-p = VP;
-const f = k >>> 3, w = k & 7;
-if (w === 0) {
-const v = rv(b, p, e); if (v < 0) return null;
-out.push({ f: f, w: w, s: ts, vs: p, e: VP, v: v }); p = VP;
-} else if (w === 1 || w === 5) {
-const n = w === 1 ? 8 : 4; if (p + n > e) return null;
-out.push({ f: f, w: w, s: ts, vs: p, e: p + n }); p += n;
-} else if (w === 2) {
-const l = rv(b, p, e); if (l < 0) return null;
-p = VP; if (p + l > e) return null;
-out.push({ f: f, w: w, s: ts, vs: p, e: p + l }); p += l;
-} else return null;
-}
-return out;
-}
-function rebuild(b, s, e, fields, edits) {
-const parts = []; let last = s, changed = false;
-for (let i = 0; i < fields.length; i++) {
-const x = fields[i];
-if (!edits.has(x)) continue;
-const r = edits.get(x);
-parts.push(b.subarray(last, x.s));
-if (r !== DROP) parts.push(r);
-last = x.e; changed = true;
-}
-if (!changed) return null;
-parts.push(b.subarray(last, e));
-return concat(parts);
-}
-let MARK = {}, ALL = [], MARKER_BYTES = null;
-function isIdentChar(c) { return (c >= 97 && c <= 122) || (c >= 65 && c <= 90) || (c >= 48 && c <= 57) || c === 95; }
-function isIdentTail(c) { return (c >= 97 && c <= 122) || (c >= 65 && c <= 90) || (c >= 48 && c <= 57); }
-function indexMarkers(b, s, e) {
-if (!MARKER_BYTES) MARKER_BYTES = MARKERS.map(m => [m, utf8(m)]);
-MARK = {}; ALL = [];
-for (let k = 0; k < MARKER_BYTES.length; k++) {
-const m = MARKER_BYTES[k][0], nb = MARKER_BYTES[k][1], arr = [];
-if (m === "_ad") {
-for (let q = s + 2; (q = b.indexOf(0x64, q)) >= 0 && q < e; q++) {
-if (b[q - 2] !== 0x5f || b[q - 1] !== 0x61) continue;
-const p = q - 2, nxt = p + 3 < e ? b[p + 3] : 0;
-if (isIdentTail(nxt)) continue;
-if (p >= s + 3 && b[p - 3] === 0x69 && b[p - 2] === 0x73 && b[p - 1] === 0x74) continue;
-if (p >= s + 3 && b[p - 3] === 0x69 && b[p - 2] === 0x74 && b[p - 1] === 0x68) continue;
-if (nxt === 0x5f && p + 7 < e && b[p + 4] === 0x73 && b[p + 5] === 0x73 && b[p + 6] === 0x70) continue;
-let idStart = p;
-while (idStart > s && p - idStart < 48 && isIdentChar(b[idStart - 1])) idStart--;
-if (p - idStart >= 12 && _hasAscii(b, idStart, idStart + 12, "view_ad_ssp_")) continue;
-arr.push(p); ALL.push(p); q += 2;
-}
-} else {
-for (let p = s; (p = find(b, nb, p, e)) >= 0; p += nb.length) { arr.push(p); ALL.push(p); }
-}
-MARK[m] = arr;
-}
-if (ALL.length > 1) ALL.sort((x, y) => x - y);
-}
-function inRange(arr, s, e) {
-let lo = 0, hi = arr.length;
-while (lo < hi) { const mid = (lo + hi) >> 1; if (arr[mid] < s) lo = mid + 1; else hi = mid; }
-return lo < arr.length && arr[lo] < e;
-}
-function has(m, s, e) { return inRange(m ? MARK[m] || [] : ALL, s, e); }
-function anyName(b, s, e) {
-if (b[s] !== 0x0a) return null;
-const l = rv(b, s + 1, e);
-if (l < 21 || VP + l > e) return null;
-const p = VP;
-if (!_hasAscii(b, p, p + 20, "type.googleapis.com/")) return null;
-const t = ascii(b, p, p + l);
-return t ? t.slice(Math.max(t.lastIndexOf("."), t.lastIndexOf("/")) + 1) : null;
-}
-function kidsOf(b, recs, f) {
-const r = [];
-for (let i = 0; i < recs.length; i++) {
-const x = recs[i];
-if (x.f === f && x.w === 2) { const k = parse(b, x.vs, x.e); if (k) r.push(k); }
-}
-return r;
-}
-function blocksAt(b, kids) {
-let level = [kids];
-for (const f of [2, 5, 1]) {
-const next = [];
-for (const k of level) for (const c of kidsOf(b, k, f)) next.push(c);
-level = next; if (!level.length) break;
-}
-return level;
-}
-function wrapsAny(b, k) {
-if (anyName(b, k.vs, k.e)) return true;
-const w = parse(b, k.vs, k.e);
-return !!w && w.some(z => z.f === 2 && z.w === 2 && anyName(b, z.vs, z.e));
-}
-function adBlock(b, k) {
-return k.some(x =>
-x.w === 2 && (
-((x.f === 3 || x.f === 4) && AD_ANY.indexOf(anyName(b, x.vs, x.e)) >= 0) ||
-(x.f === 10 && has("AdFeed", x.vs, x.e) && wrapsAny(b, x))
-)
-);
-}
-function adAtPath(b, kids) { return blocksAt(b, kids).some(k => adBlock(b, k)); }
-function adOnlyAtPath(b, kids) {
-const l = blocksAt(b, kids);
-return l.length > 0 && l.every(k => adBlock(b, k));
-}
-function isAdElement(b, x, kids) {
-for (let i = 0; i < kids.length; i++) {
-const k = kids[i];
-if (k.w !== 2 || (k.f !== 1 && k.f !== 2 && k.f !== 10)) continue;
-if (k.f === 10 && has("AdFeed", k.vs, x.e) && wrapsAny(b, k)) return true;
-const t = anyName(b, k.vs, k.e);
-if (t) {
-if (AD_ANY.indexOf(t) >= 0) return true;
-if (x.f === 1 && k.f === 2 && t === "DetailSectionExtraInfo" && (_hasAscii(b, k.vs, k.e, "mod_trailer_ad") || _hasAscii(b, k.vs, k.e, "mod_recommend_ad"))) return true;
-}
-}
-if (x.f === 2 && has("VIPActivityEntry", x.vs, x.e)) {
-const f4 = kids.find(k => k.f === 4 && k.w === 2);
-if (f4 && ascii(b, f4.vs, f4.e) === "vip_bar_section") return true;
-}
-if (x.f === 1 && has("InnerAd", x.vs, x.e) && _hasAscii(b, x.vs, x.e, "InnerAdOperateCarouselExtraInfo")) return true;
-const f1 = kids.find(k => k.f === 1 && k.w === 2), f2 = kids.find(k => k.f === 2 && k.w === 2);
-if (f1 && f2) {
-if (x.f === 1 && f1.e - f1.vs < 64 && !kids.some(z => z.f > 2)) {
-const slotId = ascii(b, f1.vs, f1.e);
-if (slotId && /(?:^ad_|_ad_|_ad$|^mod_ad)/.test(slotId)) return true;
-}
-if (f2.e - f2.vs > 3 && f2.e - f2.vs < 64) {
-const t = ascii(b, f2.vs, f2.e), id = ascii(b, f1.vs, f1.e);
-if (t && id && DROP_MODULES.indexOf(t) >= 0 && /\.\d+\.\d+$/.test(id)) return true;
-if (t && id !== null && /^[a-z0-9_]+$/.test(t) && /(^ad_|_ad_|_ad$|^mod_ad|adfeed$)/.test(t) && (id === "" || /\.\d+\.\d+$/.test(id) || /^(?:ad_block_|mod_ad)/.test(id))) return true;
-if (id && /^(?:ad_block_\d+|mod_adfeed)$/.test(id) && (has("AdFeed", x.vs, x.e) || has("InnerAd", x.vs, x.e))) return true;
-if (x.f === 1 && t && id !== null && /^[a-z0-9_]+$/i.test(t) && has("AdFeed", x.vs, x.e) && !kids.some(z => z.f === 4 && z.w === 2) && _hasAscii(b, x.vs, x.e, "type.googleapis.com/com.tencent.qqlive.protocol.pb.AdFeedInfo")) return true;
-}
-}
-if ((!f1 || f1.e === f1.vs || ascii(b, f1.vs, f1.e) === "outerPaster") && (has("AdFeed", x.vs, x.e) || has("InnerAd", x.vs, x.e)) && adAtPath(b, kids)) return true;
-if (adOnlyAtPath(b, kids)) return true;
-if ((x.f === 1 || x.f === 3) && adBlock(b, kids)) return true;
-return false;
-}
-function clean(b, s, e, depth, preFs) {
-if (depth > 48 || !has(null, s, e)) return null;
-const fs = preFs || parse(b, s, e);
-if (!fs) return null;
-const edits = new Map();
-for (let i = 0; i < fs.length; i++) {
-const x = fs[i];
-if (x.w !== 2 || x.e - x.vs < 2 || !has(null, x.vs, x.e)) continue;
-const kids = parse(b, x.vs, x.e);
-if (!kids || !kids.length) continue;
-if (isAdElement(b, x, kids)) { edits.set(x, DROP); continue; }
-const r = clean(b, x.vs, x.e, depth + 1, kids);
-if (r) edits.set(x, lenField(x.f, r));
-}
-return rebuild(b, s, e, fs, edits);
-}
-function transform(b, s, e) {
-const hasPc = _hasAscii(b, s, e, "personal_center_page");
-if (!ALL.length && !hasPc) return null;
-const top = parse(b, s, e);
-if (!top) return null;
-if (hasPc) {
-const f5 = top.find(x => x.f === 5 && x.w === 2 && _hasAscii(b, x.vs, x.e, "personal_center_page"));
-if (f5) {
-const edits = new Map();
-for (const x of top) if (x.w === 2 && x !== f5 && _hasAscii(b, x.vs, x.e, "pb.AdFeed")) edits.set(x, DROP);
-const cf5 = clean(b, f5.vs, f5.e, 1);
-if (cf5) edits.set(f5, lenField(5, cf5));
-if (edits.size) return rebuild(b, s, e, top, edits);
-}
-}
-return clean(b, s, e, 0, top);
-}
-function onTrpcResponse(raw) {
-let u8 = raw, gz = false;
-if (u8[0] === 0x1f && u8[1] === 0x8b) { u8 = gunzip(u8); gz = true; }
-if (u8.length < 16 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
-const total = u32(u8, 4), hl = (u8[8] << 8) | u8[9], he = 16 + hl;
-if (total !== u8.length || he > total || total - he < 64) return null;
-if (isChanList(u8, he)) { const rc = txChanFrame(u8); return rc ? (gz ? gzip(rc) : rc) : null; }
-const headEnd = Math.min(total, he + 260);
-if (_hasAscii(u8, he, headEnd, "pb.PBChannelListResponse") || _hasAscii(u8, he, headEnd, "pb.GetTabListRsp")) return null;
-indexMarkers(u8, he, total);
-const body = transform(u8, he, total);
-if (!body) return null;
-const out = concat([u8.subarray(0, he), body]);
-put32(out, 4, out.length);
-return gz ? gzip(out) : out;
-}
-function onRawPbResponse(raw) {
-let u8 = raw, gz = false;
-if (u8[0] === 0x1f && u8[1] === 0x8b) { u8 = gunzip(u8); gz = true; }
-if (u8.length < 64 || u8[0] !== 0x0a) return null;
-indexMarkers(u8, 0, u8.length);
-const body = transform(u8, 0, u8.length);
-if (!body) return null;
-return gz ? gzip(body) : body;
-}
-function jHead(b, p) {
-const c = b[p]; let tag = c >> 4; const t = c & 15; p++;
-if (tag === 15) tag = b[p++];
-VP = p; return [tag, t];
-}
-function jInt(b, p) {
-const h = jHead(b, p); p = VP; let v;
-if (h[1] === 12) v = 0;
-else if (h[1] === 0) { v = (b[p] << 24) >> 24; p += 1; }
-else if (h[1] === 1) { v = ((b[p] << 24) >> 16) | b[p + 1]; p += 2; }
-else if (h[1] === 2) { v = u32(b, p) | 0; p += 4; }
-else if (h[1] === 3) { v = u32(b, p) * 4294967296 + u32(b, p + 4); p += 8; }
-else throw new Error("jint");
-VP = p; return v;
-}
-function jSkip(b, p, t, e) {
-let q;
-switch (t) {
-case 0: q = p + 1; break;
-case 1: q = p + 2; break;
-case 2: case 4: q = p + 4; break;
-case 3: case 5: q = p + 8; break;
-case 6: q = p + 1 + b[p]; break;
-case 7: q = p + 4 + u32(b, p); break;
-case 8: case 9: {
-const n = jInt(b, p) * (t === 8 ? 2 : 1); q = VP;
-for (let i = 0; i < n; i++) { const h = jHead(b, q); q = jSkip(b, VP, h[1], e); }
-break;
-}
-case 10: {
-q = p;
-for (;;) { const h = jHead(b, q); q = VP; if (h[1] === 11) break; q = jSkip(b, q, h[1], e); }
-break;
-}
-case 11: case 12: q = p; break;
-case 13: { jHead(b, p); const n = jInt(b, VP); q = VP + n; break; }
-default: throw new Error("jtype");
-}
-if (q > e) throw new Error("jover");
-return q;
-}
-function jFields(b, s, e) {
-const out = []; let p = s;
-while (p < e) {
-const h = jHead(b, p), vs = VP;
-if (h[1] === 11) throw new Error("jend");
-const q = jSkip(b, vs, h[1], e);
-out.push({ tag: h[0], t: h[1], s: p, vs: vs, e: q }); p = q;
-}
-return out;
-}
-function jHeadEnc(tag, t) { return tag < 15 ? [(tag << 4) | t] : [0xf0 | t, tag]; }
-function jIntEnc(tag, v) {
-if (v === 0) return new Uint8Array(jHeadEnc(tag, 12));
-if (v >= -128 && v <= 127) return new Uint8Array(jHeadEnc(tag, 0).concat([v & 255]));
-if (v >= -32768 && v <= 32767) return new Uint8Array(jHeadEnc(tag, 1).concat([(v >> 8) & 255, v & 255]));
-return new Uint8Array(jHeadEnc(tag, 2).concat([(v >>> 24) & 255, (v >>> 16) & 255, (v >>> 8) & 255, v & 255]));
-}
-function jStrEnc(tag, d) {
-if (d.length < 256) return concat([new Uint8Array(jHeadEnc(tag, 6).concat([d.length])), d]);
-const h = new Uint8Array(jHeadEnc(tag, 7).concat([0, 0, 0, 0]));
-put32(h, h.length - 4, d.length);
-return concat([h, d]);
-}
-function jSimpleList(tag, d) { return concat([new Uint8Array(jHeadEnc(tag, 13).concat([0])), jIntEnc(0, d.length), d]); }
-function jUtf8Str(b, x) { return x.t === 6 ? text(b, x.vs + 1, x.e) : (x.t === 7 ? text(b, x.vs + 4, x.e) : null); }
-function jRebuild(b, s, e, fields, edits) {
-const parts = []; let last = s, changed = false;
-for (const x of fields) {
-if (!edits.has(x)) continue;
-parts.push(b.subarray(last, x.s));
-const r = edits.get(x); if (r !== DROP) parts.push(r);
-last = x.e; changed = true;
-}
-if (!changed) return null;
-parts.push(b.subarray(last, e));
-return concat(parts);
-}
-function fixPauseAd(b, s, e) {
-const fs = jFields(b, s, e), edits = new Map();
-const w = fs.find(x => x.tag === 1 && x.t === 10 && b[x.e - 1] === 0x0b);
-if (w) {
-const ws = jFields(b, w.vs, w.e - 1), l = ws.find(x => x.tag === 1 && x.t === 13);
-if (l) {
-jHead(b, l.vs); const n = jInt(b, VP), ds = VP;
-if (ds + n === l.e && n > 0 && (_hasAscii(b, ds, l.e, "livemsg") || _hasAscii(b, ds, l.e, "ad_pause") || _hasAscii(b, ds, l.e, "pgdt"))) {
-const we = new Map();
-const c0 = ws.find(x => x.tag === 0 && (x.t === 0 || x.t === 1 || x.t === 2));
-if (c0) we.set(c0, jIntEnc(0, 0));
-let inner = null;
-try { inner = jFields(b, ds, l.e); } catch (err) { inner = null; }
-const list = inner && inner.find(x => x.tag === 0 && x.t === 9);
-if (list && jInt(b, list.vs) > 0) {
-we.set(l, jSimpleList(1, concat([new Uint8Array(jHeadEnc(0, 9)), jIntEnc(0, 0)])));
-} else {
-we.set(l, jSimpleList(1, new Uint8Array(0)));
-}
-edits.set(w, concat([b.subarray(w.s, w.vs), jRebuild(b, w.vs, w.e - 1, ws, we), new Uint8Array([0x0b])]));
-}
-}
-}
-const f8 = fs.find(x => x.tag === 8 && x.t === 10 && b[x.e - 1] === 0x0b);
-if (f8 && _hasAscii(b, f8.vs, f8.e, '"aid"')) {
-const f8s = jFields(b, f8.vs, f8.e - 1), ordList = f8s.find(x => x.tag === 0 && x.t === 9);
-if (ordList && jInt(b, ordList.vs) > 0) {
-const e8 = new Map(); e8.set(ordList, concat([new Uint8Array(jHeadEnc(0, 9)), jIntEnc(0, 0)]));
-edits.set(f8, concat([b.subarray(f8.s, f8.vs), jRebuild(b, f8.vs, f8.e - 1, f8s, e8), new Uint8Array([0x0b])]));
-}
-}
-return edits.size ? jRebuild(b, s, e, fs, edits) : null;
-}
-function fixSplash(b, s, e) {
-if (!_hasAscii(b, s, e, "ad_splash") && !_hasAscii(b, s, e, "SpaServerData")) return null;
-const fs = jFields(b, s, e), edits = new Map();
-for (const x of fs) if ((x.tag === 2 || x.tag === 3 || x.tag === 4) && x.t === 9 && jInt(b, x.vs) > 0) edits.set(x, concat([new Uint8Array(jHeadEnc(x.tag, 9)), jIntEnc(0, 0)]));
-return edits.size ? jRebuild(b, s, e, fs, edits) : null;
-}
-function pbVar(b, p) {
-let r = 0, m = 1, x;
-do { if (p >= b.length) throw new Error("pbvar"); x = b[p++]; r += (x & 127) * m; m *= 128; } while (x & 128 && m < 2 ** 63);
-PV = p; return r;
-}
-var PV = 0;
-function pbFields(b, s, e) {
-const out = []; let p = s;
-while (p < e) {
-const fs = p, k = pbVar(b, p); p = PV; const f = Math.floor(k / 8), w = k % 8;
-if (f === 0) throw new Error("pbf0");
-let vs = p, ve, val = null;
-if (w === 0) { val = pbVar(b, p); p = PV; ve = p; }
-else if (w === 2) { const l = pbVar(b, p); vs = PV; ve = vs + l; if (ve > e) throw new Error("pblen"); p = ve; }
-else if (w === 1) { ve = p + 8; p = ve; }
-else if (w === 5) { ve = p + 4; p = ve; }
-else throw new Error("pbw");
-if (p > e) throw new Error("pbend");
-out.push({ f, w, s: fs, e: p, vs, ve, val });
-}
-if (p !== e) throw new Error("pbtrail");
-return out;
-}
-function pbVarEnc(v) { const o = []; do { let x = v % 128; v = Math.floor(v / 128); if (v > 0) x |= 128; o.push(x); } while (v > 0); return new Uint8Array(o); }
-function pbLen(f, bytes) { return concat([pbVarEnc(f * 8 + 2), pbVarEnc(bytes.length), bytes]); }
-function pbOne(b, list, f) { const x = list.filter(z => z.f === f); if (x.length !== 1) throw new Error("pbone" + f); return x[0]; }
-function pbStr(b, x) { return ascii(b, x.vs, x.ve); }
-function pbRebuild(b, s, e, fn) {
-const parts = [];
-for (const x of pbFields(b, s, e)) { const r = fn(x); if (r === undefined) parts.push(b.subarray(x.s, x.e)); else if (r !== null) parts.push(r); }
-return concat(parts);
-}
-function ownSplashArg() {
-if (typeof $argument === "object" && $argument !== null) {
-return Boolean($argument.own_splash && $argument.own_splash !== "0" && $argument.own_splash !== "false");
-}
-return !/(?:^|&)own_splash=(?:0|false)(?:&|$)/.test(typeof $argument === "string" ? $argument : "");
-}
-function ownSplashReady() {
-if (!ownSplashArg()) return false;
-let t = 0; try { t = Number($persistentStore.read("txhd_own_splash_ts") || 0); } catch (err) { return false; }
-return t > 0 && Date.now() - t >= 0 && Date.now() - t < 6 * 86400000;
-}
-function ownSplashMark(ok) { try { $persistentStore.write(ok ? String(Date.now()) : "0", "txhd_own_splash_ts"); } catch (err) {} }
-function ownSplashOrder(b, o) {
-const md5 = "8395b5f29fe4e2c62deccf51c736aa86", sha = "039ab23e4fb8c3fb56fb2633e3b1e8c85079ce9c25428be60f1e94320710780c";
-const url = "http://pgdt.gtimg.cn/141/20204/snscosdownload/SZ/reserved/7478686473706c6173686c6f676f31380000008d00004eec?ck=" + md5 + "&m=" + md5 + "&sha256=" + sha + "&md5=" + md5;
-let hit = 0;
-const out = pbRebuild(b, o.vs, o.ve, x => {
-if (x.f !== 2 || x.w !== 2) return undefined;
-return pbLen(2, pbRebuild(b, x.vs, x.ve, y => {
-if (y.f !== 2 || y.w !== 2) return undefined;
-return pbLen(2, pbRebuild(b, y.vs, y.ve, z => {
-if (z.w !== 2) return undefined;
-if (z.f === 3) return null;
-if (z.f === 4) return pbLen(4, concat([pbLen(1, new Uint8Array(0)), pbLen(2, new Uint8Array(0))]));
-if (z.f !== 2) return undefined;
-return pbLen(2, pbRebuild(b, z.vs, z.ve, q => {
-if (q.f !== 3 || q.w !== 2) return undefined;
-return pbLen(3, pbRebuild(b, q.vs, q.ve, r => {
-if (r.f !== 1 || r.w !== 2) return undefined;
-if (!/^https?:\/\//.test(pbStr(b, r))) throw new Error("ourl");
-hit++; return pbLen(1, utf8(url));
-}));
-}));
-}));
-}));
-});
-if (hit !== 1) throw new Error("ohit" + hit);
-return out;
-}
-function ownSplashL6(b, s6, e6) {
-const l6 = pbFields(b, s6, e6);
-const orders = l6.filter(x => x.f === 3 && x.w === 2), days = l6.filter(x => x.f === 1 && x.w === 2), sch = l6.filter(x => x.f === 2 && x.w === 2);
-if (!orders.length || !days.length) throw new Error("o6");
-const refIds = new Set();
-const dayInfo = days.map(d => {
-const fs = pbFields(b, d.vs, d.ve), e4 = fs.filter(x => x.f === 4 && x.w === 2), e5 = fs.filter(x => x.f === 5 && x.w === 2), dt = pbOne(b, fs, 1);
-const ids = e4.map(x => pbStr(b, pbOne(b, pbFields(b, x.vs, x.ve), 1)));
-ids.forEach(i => refIds.add(i));
-return { d, dt, e4, e5, ids };
-});
-let tpl = null, tid = "";
-for (const o of orders) {
-const of = pbFields(b, o.vs, o.ve);
-const id = pbStr(b, pbOne(b, pbFields(b, pbOne(b, of, 1).vs, pbOne(b, of, 1).ve), 1));
-if (!refIds.has(id)) continue;
-const c2 = of.find(x => x.f === 2 && x.w === 2); if (!c2) continue;
-const c22 = pbFields(b, c2.vs, c2.ve).find(x => x.f === 2 && x.w === 2); if (!c22) continue;
-const l22 = pbFields(b, c22.vs, c22.ve), t = l22.find(x => x.f === 1 && x.w === 0), cr = l22.find(x => x.f === 2 && x.w === 2);
-if (!t || t.val !== 4 || !cr) continue;
-const crl = pbFields(b, cr.vs, cr.ve), kind = crl.find(x => x.f === 2 && x.w === 0);
-if (!kind || kind.val !== 1 || !crl.find(x => x.f === 3 && x.w === 2)) continue;
-tpl = o; tid = id; break;
-}
-if (!tpl) throw new Error("otpl");
-let t4 = null, t5 = null;
-for (const di of dayInfo) { const i = di.ids.indexOf(tid); if (i >= 0 && di.e5.length === di.e4.length) { t4 = di.e4[i]; t5 = di.e5[i]; break; } }
-if (!t4 || !t5) throw new Error("ot45");
-const parts = [];
-for (const di of dayInfo) parts.push(pbLen(1, concat([b.subarray(di.dt.s, di.dt.e), b.subarray(t4.s, t4.e), b.subarray(t5.s, t5.e)])));
-if (sch.length) parts.push(pbLen(2, pbRebuild(b, sch[0].vs, sch[0].ve, x => (x.f === 1 && x.w === 2) ? pbLen(1, utf8(tid)) : undefined)));
-parts.push(pbLen(3, ownSplashOrder(b, tpl)));
-for (const x of l6) if (x.f !== 1 && x.f !== 2 && x.f !== 3) parts.push(b.subarray(x.s, x.e));
-return concat(parts);
-}
-function onSplashPreload(u8) {
-if (u8.length < 200 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
-const total = u32(u8, 4), he = 16 + ((u8[8] << 8) | u8[9]);
-if (total !== u8.length || he >= total) return null;
-const top = pbFields(u8, he, total);
-if (top.length !== 1 || top[0].f !== 2 || top[0].w !== 2) return null;
-const l2 = pbFields(u8, top[0].vs, top[0].ve), f6 = l2.filter(x => x.f === 6 && x.w === 2);
-if (f6.length !== 1) return null;
-let n6 = null;
-if (ownSplashArg()) { try { n6 = ownSplashL6(u8, f6[0].vs, f6[0].ve); } catch (err) { n6 = null; } }
-const nl2 = concat(l2.filter(x => x.f !== 6 || n6).map(x => x.f === 6 ? pbLen(6, n6) : u8.subarray(x.s, x.e)));
-const out = concat([u8.subarray(0, he), pbLen(2, nl2)]);
-put32(out, 4, out.length);
-ownSplashMark(!!n6);
-return out;
-}
-function ownSplashEmpty(u8, he) {
-const out = concat([u8.subarray(0, he), pbLen(2, new Uint8Array(0))]);
-put32(out, 4, out.length);
-return out;
-}
-function fixAdSdkConfig(b, s, e) {
-const fs = jFields(b, s, e), jf = fs.find(x => x.tag === 1 && (x.t === 6 || x.t === 7));
-if (!jf) return null;
-const js = jUtf8Str(b, jf); if (!js) return null;
-let o; try { o = JSON.parse(js); } catch (err) { return null; }
-if (!o || typeof o !== "object" || !o.splashConfig) return null;
-const sp = o.splashConfig;
-const _own = ownSplashReady();
-sp.splashAdClose = false;
-sp.coldLaunchAdTotalTimeoutIntervalMS = _own ? 1900 : 1000;
-sp.hotLaunchAdTotalTimeoutIntervalMS = 0;
-sp.splashRealtimePollTimeout = _own ? 300 : 0;
-sp.hotSplashRealtimePollTimeout = 0;
-sp.splashPreloadTimeout = 0;
-sp.splashCpmMaxRetrytimes = 0;
-sp.splashRealtimePollMaxRetryTimes = 0;
-sp.splashPreloadRetryTimes = 0;
-sp.enableHotLaunchSplashAd = false;
-sp.isLandscapeHotStartSplashOpen = false;
-sp.enableNoCacheOnlineSelect = false;
-sp.isSupportOnlineSelectCPD = false;
-sp.isSupportMergeLongTermSplashAd = false;
-sp.disableLocalOrderSelection = !_own;
-sp.isQuicNetworkFrame = false;
-sp.splashQuicStrategy = 0;
-if (o.richMediaConfig && typeof o.richMediaConfig === "object") o.richMediaConfig.splashRichAdTimeoutInterval = 0;
-if (o.pendantAdConfig && typeof o.pendantAdConfig === "object") { o.pendantAdConfig.openStatus = false; o.pendantAdConfig.showTimesPerDay = 0; o.pendantAdConfig.openPage = []; }
-if (o.feedAdConfig && typeof o.feedAdConfig === "object") o.feedAdConfig.enableFilterCachedFeedsAd = true;
-if (o.insideVideoAdConfig && typeof o.insideVideoAdConfig === "object") { o.insideVideoAdConfig.enableVideoCache = false; o.insideVideoAdConfig.maxVideoCacheCount = 0; o.insideVideoAdConfig.maxRewardAdCacheCount = 0; }
-if (o.wvpConfig && typeof o.wvpConfig === "object") o.wvpConfig.enableLandingPagePreload = false;
-const edits = new Map(); edits.set(jf, jStrEnc(1, utf8(JSON.stringify(o))));
-return jRebuild(b, s, e, fs, edits);
-}
-function onAbConfig(raw) {
-let u8 = raw, gz = false;
-if (u8[0] === 0x1f && u8[1] === 0x8b) { u8 = gunzip(u8); gz = true; }
-const top = parse(u8, 0, u8.length);
-if (!top || !top.some(x => x.f === 1 && x.w === 0 && x.v === 100) || !top.some(x => x.f === 3 && x.w === 2)) return null;
-const KEY = "simple_mode_config", kb = utf8(KEY);
-let out = null, found = false;
-for (const x of top) {
-if (x.f !== 3 || x.w !== 2 || find(u8, kb, x.vs, x.e) < 0) continue;
-const ef = parse(u8, x.vs, x.e), k = ef && ef.find(z => z.f === 1 && z.w === 2), v = ef && ef.find(z => z.f === 2 && z.w === 2);
-if (!k || !v || ascii(u8, k.vs, k.e) !== KEY) continue;
-found = true;
-const vf = parse(u8, v.vs, v.e), j = vf && vf.find(z => z.f === 1 && z.w === 2);
-if (!j) return null;
-let o; try { o = JSON.parse(text(u8, j.vs, j.e)); } catch (err) { return null; }
-if (!o || typeof o !== "object") return null;
-const lc = o.launch_config && typeof o.launch_config === "object" ? o.launch_config : {};
-if (o.enable === 1 && lc.enable === 1 && lc.delay_create_tab_enable === 1) return null;
-o.enable = 1; lc.enable = 1; lc.delay_create_tab_enable = 1;
-if (typeof lc.delay_create_tab_whitelist !== "string") lc.delay_create_tab_whitelist = "";
-o.launch_config = lc;
-const vm = new Map(); vm.set(j, lenField(1, utf8(JSON.stringify(o))));
-const em = new Map(); em.set(v, lenField(2, rebuild(u8, v.vs, v.e, vf, vm)));
-const ed = new Map(); ed.set(x, lenField(3, rebuild(u8, x.vs, x.e, ef, em)));
-out = rebuild(u8, 0, u8.length, top, ed);
-break;
-}
-if (!found) {
-const js = JSON.stringify({ enable: 1, launch_config: { enable: 1, delay_create_tab_enable: 1, delay_create_tab_whitelist: "" }, feature_config: { enable: 0, tab_bar_cut_enable: 0, tab_bar_cut_whitelist: "" } });
-out = concat([u8, lenField(3, concat([lenField(1, kb), lenField(2, concat([lenField(1, utf8(js)), ev(16), ev(11276), lenField(4, kb)]))]))]);
-}
-if (!out) return null;
-return gz ? gzip(out) : out;
-}
-function onJce(b) {
-const n = b.length;
-if (n < 100 || b[0] !== 0x13 || u32(b, 1) !== n || b[n - 1] !== 0x03) return null;
-const cmd = (b[8] << 16) | (b[9] << 8) | b[10];
-const fix =
-cmd === 129196 ? fixPauseAd :
-cmd === 129513 ? fixAdSdkConfig :
-cmd === 129279 ? fixSplash : null;
-if (!fix) return null;
-const gz = find(b, [0x1f, 0x8b, 0x08], 60, Math.min(n, 140));
-if (gz < 4) return null;
-const inner = gunzip(b.subarray(gz, n - 1)), m = inner.length;
-if (u32(b, gz - 4) !== m || m < 18 || inner[0] !== 0x26 || u32(inner, 1) !== m || inner[m - 1] !== 0x28) return null;
-const top = jFields(inner, 16, m - 1), body = top.find(x => x.tag === 1 && x.t === 13);
-if (!body) return null;
-jHead(inner, body.vs); const bl = jInt(inner, VP), bs = VP;
-if (bs + bl !== body.e) return null;
-const nb = fix(inner, bs, bs + bl); if (!nb) return null;
-const ni = concat([inner.subarray(0, body.s), jSimpleList(1, nb), inner.subarray(body.e, m)]);
-put32(ni, 1, ni.length);
-const head = b.slice(0, gz); put32(head, gz - 4, ni.length);
-const out = concat([head, gzip(ni), new Uint8Array([0x03])]);
-put32(out, 1, out.length);
-return out;
-}
-try {
-let r = null;
-if (_host === "i.video.qq.com") r = onTrpcResponse(_b0);
-else if (_host === "iacc.qq.com") r = onJce(_b0);
-else if (_host === "bypass.video.qq.com") r = onRawPbResponse(_b0);
-else if (_host === "config.ab.qq.com") r = onAbConfig(_b0);
-if (!r) { _done({}); return; }
-_done(typeof $task !== "undefined" ? { bodyBytes: toBuf(r) } : { body: r });
-} catch (e) {
-_done({});
-}
 })();

  ```
  </details>
- 处理 Res/ThirdParty/parsed/Hey-sayiwanna/Txvideoad.surge.v1.21.js · 更新成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -10,7 +10,10 @@
     if (typeof raw !== "string" || !raw) return out;
     for (const part of raw.split("&")) {
       const eq = part.indexOf("=");
-      if (eq > 0) out[decodeURIComponent(part.slice(0, eq).trim())] = decodeURIComponent(part.slice(eq + 1).trim());
+      if (eq > 0)
+        out[decodeURIComponent(part.slice(0, eq).trim())] = decodeURIComponent(
+          part.slice(eq + 1).trim(),
+        );
     }
     return out;
   }
@@ -18,14 +21,32 @@
   const ENABLE_CUT_TABS = ARGS.cut_tabs === "1" || ARGS.cut_tabs === "true";
   const ENABLE_DROP_MORE = ARGS.drop_more !== "0" && ARGS.drop_more !== "false";
 
-  const TAB_DROP_KEYS = ENABLE_CUT_TABS ? ["smallvideo_entrance", "goods_entrance"] : [];
+  const TAB_DROP_KEYS = ENABLE_CUT_TABS
+    ? ["smallvideo_entrance", "goods_entrance"]
+    : [];
   const TAB_DROP_TITLES = ENABLE_CUT_TABS ? ["短剧", "好物"] : [];
   const TAB_CUT_WHITELIST = "0;2;4";
-  const AD_ANY = ["AdResponseInfo", "InnerAdPromotionEventList", "InnerAdCommonPromotionEventActivityList", "LoadingConfig", "PreloadResourceInfo", "AdFeedInfo"];
+  const AD_ANY = [
+    "AdResponseInfo",
+    "InnerAdPromotionEventList",
+    "InnerAdCommonPromotionEventActivityList",
+    "LoadingConfig",
+    "PreloadResourceInfo",
+    "AdFeedInfo",
+  ];
   const DROP_MODULES = ENABLE_DROP_MORE ? ["user_center_more_function"] : [];
   const AD_MODULE_IDS = ["outerPaster"];
   const FEED_MODULE_TAGS = ["waterfall_feeds_module_mergeid"];
-  const MARKERS = ["AdFeedInfo", "AdResponseInfo", "InnerAd", "LoadingConfig", "PreloadResourceInfo", "GetTabListRsp", "_ad", "teenager_popup_ctrl"].concat(DROP_MODULES);
+  const MARKERS = [
+    "AdFeedInfo",
+    "AdResponseInfo",
+    "InnerAd",
+    "LoadingConfig",
+    "PreloadResourceInfo",
+    "GetTabListRsp",
+    "_ad",
+    "teenager_popup_ctrl",
+  ].concat(DROP_MODULES);
   const BLOCK_FUNCS = [
     "/trpc.business_splash.ad_ssp_splash.splashService/GetSplashPreload",
     "/trpc.business_splash.ad_ssp_splash.splashService/GetSplashRealtimePoll",
@@ -42,7 +63,7 @@
     "/trpc.video_pay_ffgn.vipcenter.VCUpgradeDialogService/getUpgradeDialogData",
     "/trpc.activity.memberExperience.ActivityTcp/getHomeGrowPopupUrl",
     "/trpc.reward_ad_ssp.reward_judgment.pendant/GetRewardPendant",
-    "/trpc.business_feeds.video_ad_ssp_feeds.ServerAdFeedsVideo/GetPersonalCenterAdData"
+    "/trpc.business_feeds.video_ad_ssp_feeds.ServerAdFeedsVideo/GetPersonalCenterAdData",
   ];
   const JCE_TEEN_CONFIG = 89738;
   const JCE_PLAY_TIPS = 126577;
@@ -54,21 +75,32 @@
   const DROP = {};
 
   function utf8(s) {
-    const e = encodeURIComponent(s), a = [];
+    const e = encodeURIComponent(s),
+      a = [];
     for (let i = 0; i < e.length; i++) {
-      if (e[i] === "%") { a.push(parseInt(e.substr(i + 1, 2), 16)); i += 2; }
-      else a.push(e.charCodeAt(i));
+      if (e[i] === "%") {
+        a.push(parseInt(e.substr(i + 1, 2), 16));
+        i += 2;
+      } else a.push(e.charCodeAt(i));
     }
     return new Uint8Array(a);
   }
   function text(b, s, e) {
     let r = "";
-    for (let i = s; i < e; i++) r += "%" + (b[i] < 16 ? "0" : "") + b[i].toString(16);
-    try { return decodeURIComponent(r); } catch (x) { return null; }
+    for (let i = s; i < e; i++)
+      r += "%" + (b[i] < 16 ? "0" : "") + b[i].toString(16);
+    try {
+      return decodeURIComponent(r);
+    } catch (x) {
+      return null;
+    }
   }
   function ascii(b, s, e) {
     let r = "";
-    for (let i = s; i < e; i++) { if (b[i] < 32 || b[i] > 126) return null; r += String.fromCharCode(b[i]); }
+    for (let i = s; i < e; i++) {
+      if (b[i] < 32 || b[i] > 126) return null;
+      r += String.fromCharCode(b[i]);
+    }
     return r;
   }
   function concat(parts) {
@@ -76,11 +108,15 @@
     for (const p of parts) n += p.length;
     const o = new Uint8Array(n);
     let k = 0;
-    for (const p of parts) { o.set(p, k); k += p.length; }
+    for (const p of parts) {
+      o.set(p, k);
+      k += p.length;
+    }
     return o;
   }
   function find(h, n, s, e) {
-    const f = n[0], m = n.length;
+    const f = n[0],
+      m = n.length;
     outer: for (let i = s; i <= e - m; i++) {
       if (h[i] !== f) continue;
       for (let j = 1; j < m; j++) if (h[i + j] !== n[j]) continue outer;
@@ -88,25 +124,51 @@
     }
     return -1;
   }
-  function u32(b, p) { return ((b[p] << 24) >>> 0) + (b[p + 1] << 16) + (b[p + 2] << 8) + b[p + 3]; }
-  function put32(b, p, v) { b[p] = (v >>> 24) & 255; b[p + 1] = (v >>> 16) & 255; b[p + 2] = (v >>> 8) & 255; b[p + 3] = v & 255; }
+  function u32(b, p) {
+    return ((b[p] << 24) >>> 0) + (b[p + 1] << 16) + (b[p + 2] << 8) + b[p + 3];
+  }
+  function put32(b, p, v) {
+    b[p] = (v >>> 24) & 255;
+    b[p + 1] = (v >>> 16) & 255;
+    b[p + 2] = (v >>> 8) & 255;
+    b[p + 3] = v & 255;
+  }
   function toU8(x) {
     if (!x) return null;
     const tag = Object.prototype.toString.call(x);
     if (tag === "[object Uint8Array]") return x;
     if (tag === "[object ArrayBuffer]") return new Uint8Array(x);
-    if (ArrayBuffer.isView(x)) return new Uint8Array(x.buffer, x.byteOffset, x.byteLength);
+    if (ArrayBuffer.isView(x))
+      return new Uint8Array(x.buffer, x.byteOffset, x.byteLength);
     return null;
   }
-  function toBuf(u) { return u.buffer.slice(u.byteOffset, u.byteOffset + u.byteLength); }
+  function toBuf(u) {
+    return u.buffer.slice(u.byteOffset, u.byteOffset + u.byteLength);
+  }
 
-  const LB = [3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43, 51, 59, 67, 83, 99, 115, 131, 163, 195, 227, 258];
-  const LE = [0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 0];
-  const DB = [1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257, 385, 513, 769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385, 24577];
-  const DE = [0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13];
-  const CLO = [16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15];
+  const LB = [
+    3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43, 51, 59, 67,
+    83, 99, 115, 131, 163, 195, 227, 258,
+  ];
+  const LE = [
+    0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5,
+    5, 5, 5, 0,
+  ];
+  const DB = [
+    1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257, 385, 513,
+    769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385, 24577,
+  ];
+  const DE = [
+    0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10,
+    11, 11, 12, 12, 13, 13,
+  ];
+  const CLO = [
+    16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15,
+  ];
   function huff(len, n) {
-    const count = new Uint16Array(16), offs = new Uint16Array(16), sym = new Uint16Array(n);
+    const count = new Uint16Array(16),
+      offs = new Uint16Array(16),
+      sym = new Uint16Array(n);
     for (let i = 0; i < n; i++) count[len[i]]++;
     count[0] = 0;
     for (let i = 1; i < 16; i++) offs[i] = offs[i - 1] + count[i - 1];
@@ -114,7 +176,11 @@
     return { count: count, sym: sym };
   }
   function inflate(src, start) {
-    let ip = start, bb = 0, bc = 0, op = 0, out = new Uint8Array(src.length * 4 + 4096);
+    let ip = start,
+      bb = 0,
+      bc = 0,
+      op = 0,
+      out = new Uint8Array(src.length * 4 + 4096);
     function room(n) {
       if (op + n <= out.length) return;
       let l = out.length * 2;
@@ -124,68 +190,97 @@
       out = o;
     }
     function bits(n) {
-      while (bc < n) { if (ip >= src.length) throw new Error("inflate eof"); bb |= src[ip++] << bc; bc += 8; }
+      while (bc < n) {
+        if (ip >= src.length) throw new Error("inflate eof");
+        bb |= src[ip++] << bc;
+        bc += 8;
+      }
       const v = bb & ((1 << n) - 1);
-      bb >>>= n; bc -= n;
+      bb >>>= n;
+      bc -= n;
       return v;
     }
     function dec(h) {
-      let code = 0, first = 0, index = 0;
+      let code = 0,
+        first = 0,
+        index = 0;
       for (let l = 1; l < 16; l++) {
         code |= bits(1);
         const c = h.count[l];
         if (code - c < first) return h.sym[index + (code - first)];
-        index += c; first += c; first <<= 1; code <<= 1;
+        index += c;
+        first += c;
+        first <<= 1;
+        code <<= 1;
       }
       throw new Error("inflate code");
     }
-    let fl = null, fd = null;
+    let fl = null,
+      fd = null;
     for (;;) {
-      const last = bits(1), type = bits(2);
+      const last = bits(1),
+        type = bits(2);
       if (type === 0) {
-        bb = 0; bc = 0;
+        bb = 0;
+        bc = 0;
         const n = src[ip] | (src[ip + 1] << 8);
         ip += 4;
         if (ip + n > src.length) throw new Error("inflate stored");
-        room(n); out.set(src.subarray(ip, ip + n), op); op += n; ip += n;
+        room(n);
+        out.set(src.subarray(ip, ip + n), op);
+        op += n;
+        ip += n;
       } else if (type === 1 || type === 2) {
         let hl, hd;
         if (type === 1) {
           if (!fl) {
             const l = new Uint8Array(288);
-            for (let i = 0; i < 288; i++) l[i] = i < 144 ? 8 : i < 256 ? 9 : i < 280 ? 7 : 8;
+            for (let i = 0; i < 288; i++)
+              l[i] = i < 144 ? 8 : i < 256 ? 9 : i < 280 ? 7 : 8;
             fl = huff(l, 288);
             const d = new Uint8Array(30).fill(5);
             fd = huff(d, 30);
           }
-          hl = fl; hd = fd;
+          hl = fl;
+          hd = fd;
         } else {
-          const nl = bits(5) + 257, nd = bits(5) + 1, nc = bits(4) + 4;
+          const nl = bits(5) + 257,
+            nd = bits(5) + 1,
+            nc = bits(4) + 4;
           const cl = new Uint8Array(19);
           for (let i = 0; i < nc; i++) cl[CLO[i]] = bits(3);
-          const ch = huff(cl, 19), ls = new Uint8Array(nl + nd);
+          const ch = huff(cl, 19),
+            ls = new Uint8Array(nl + nd);
           for (let i = 0; i < nl + nd;) {
             const s = dec(ch);
             if (s < 16) ls[i++] = s;
             else {
-              let r, v = 0;
-              if (s === 16) { if (!i) throw new Error("inflate rep"); v = ls[i - 1]; r = 3 + bits(2); }
-              else if (s === 17) r = 3 + bits(3);
+              let r,
+                v = 0;
+              if (s === 16) {
+                if (!i) throw new Error("inflate rep");
+                v = ls[i - 1];
+                r = 3 + bits(2);
+              } else if (s === 17) r = 3 + bits(3);
               else r = 11 + bits(7);
               if (i + r > nl + nd) throw new Error("inflate rep");
               while (r--) ls[i++] = v;
             }
           }
-          hl = huff(ls.subarray(0, nl), nl); hd = huff(ls.subarray(nl), nd);
+          hl = huff(ls.subarray(0, nl), nl);
+          hd = huff(ls.subarray(nl), nd);
         }
         for (;;) {
           let s = dec(hl);
-          if (s < 256) { room(1); out[op++] = s; }
-          else if (s === 256) break;
+          if (s < 256) {
+            room(1);
+            out[op++] = s;
+          } else if (s === 256) break;
           else {
             s -= 257;
             if (s >= 29) throw new Error("inflate len");
-            const len = LB[s] + bits(LE[s]), ds = dec(hd);
+            const len = LB[s] + bits(LE[s]),
+              ds = dec(hd);
             if (ds >= 30) throw new Error("inflate dist");
             const dist = DB[ds] + bits(DE[ds]);
             if (dist > op) throw new Error("inflate back");
@@ -199,24 +294,41 @@
     return { data: out.subarray(0, op), end: ip };
   }
   function gunzip(b) {
-    if (b[0] !== 0x1f || b[1] !== 0x8b || b[2] !== 8) throw new Error("not gzip");
+    if (b[0] !== 0x1f || b[1] !== 0x8b || b[2] !== 8)
+      throw new Error("not gzip");
     const f = b[3];
     let p = 10;
     if (f & 4) p += 2 + (b[p] | (b[p + 1] << 8));
-    if (f & 8) { while (b[p]) p++; p++; }
-    if (f & 16) { while (b[p]) p++; p++; }
+    if (f & 8) {
+      while (b[p]) p++;
+      p++;
+    }
+    if (f & 16) {
+      while (b[p]) p++;
+      p++;
+    }
     if (f & 2) p += 2;
     const r = inflate(b, p);
     if (r.end + 8 > b.length) throw new Error("gzip trailer");
-    const isize = (b[r.end + 4] | (b[r.end + 5] << 8) | (b[r.end + 6] << 16) | (b[r.end + 7] << 24)) >>> 0;
-    if (isize !== (r.data.length >>> 0)) throw new Error("gzip size");
+    const isize =
+      (b[r.end + 4] |
+        (b[r.end + 5] << 8) |
+        (b[r.end + 6] << 16) |
+        (b[r.end + 7] << 24)) >>>
+      0;
+    if (isize !== r.data.length >>> 0) throw new Error("gzip size");
     return r.data;
   }
   let CRC = null;
   function crc32(b) {
     if (!CRC) {
       CRC = new Uint32Array(256);
-      for (let n = 0; n < 256; n++) { let c = n; for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1; CRC[n] = c >>> 0; }
+      for (let n = 0; n < 256; n++) {
+        let c = n;
+        for (let k = 0; k < 8; k++)
+          c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
+        CRC[n] = c >>> 0;
+      }
     }
     let c = 0xffffffff;
     for (let i = 0; i < b.length; i++) c = CRC[(c ^ b[i]) & 255] ^ (c >>> 8);
@@ -228,20 +340,34 @@
     o.set([0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 255]);
     let p = 10;
     for (let i = 0; i < blocks; i++) {
-      const s = i * 65535, n = Math.min(65535, d.length - s);
+      const s = i * 65535,
+        n = Math.min(65535, d.length - s);
       o[p++] = i === blocks - 1 ? 1 : 0;
-      o[p++] = n & 255; o[p++] = n >> 8; o[p++] = ~n & 255; o[p++] = (~n >> 8) & 255;
-      o.set(d.subarray(s, s + n), p); p += n;
-    }
-    const c = crc32(d), z = d.length >>> 0;
-    o[p++] = c & 255; o[p++] = (c >>> 8) & 255; o[p++] = (c >>> 16) & 255; o[p++] = c >>> 24;
-    o[p++] = z & 255; o[p++] = (z >>> 8) & 255; o[p++] = (z >>> 16) & 255; o[p++] = z >>> 24;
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
     return o;
   }
 
   let VP = 0;
   function rv(b, p, e) {
-    let x = 0, m = 1, c;
+    let x = 0,
+      m = 1,
+      c;
     do {
       if (p >= e || m > 72057594037927936) return -1;
       c = b[p++];
@@ -253,19 +379,26 @@
   }
   function ev(v) {
     const a = [];
-    while (v >= 128) { a.push((v % 128) | 128); v = Math.floor(v / 128); }
+    while (v >= 128) {
+      a.push((v % 128) | 128);
+      v = Math.floor(v / 128);
+    }
     a.push(v);
     return new Uint8Array(a);
   }
-  function lenField(f, d) { return concat([ev(f * 8 + 2), ev(d.length), d]); }
+  function lenField(f, d) {
+    return concat([ev(f * 8 + 2), ev(d.length), d]);
+  }
   function parse(b, s, e) {
     const out = [];
     let p = s;
     while (p < e) {
-      const ts = p, k = rv(b, p, e);
+      const ts = p,
+        k = rv(b, p, e);
       if (k < 8) return null;
       p = VP;
-      const f = Math.floor(k / 8), w = k % 8;
+      const f = Math.floor(k / 8),
+        w = k % 8;
       if (w === 0) {
         const v = rv(b, p, e);
         if (v < 0) return null;
@@ -289,7 +422,8 @@
   }
   function rebuild(b, s, e, fields, edits) {
     const parts = [];
-    let last = s, changed = false;
+    let last = s,
+      changed = false;
     for (const x of fields) {
       if (!edits.has(x)) continue;
       const r = edits.get(x);
@@ -317,11 +451,14 @@
     return t.slice(Math.max(t.lastIndexOf("."), t.lastIndexOf("/")) + 1);
   }
 
-  let MARK = {}, ALL = [];
+  let MARK = {},
+    ALL = [];
   function indexMarkers(b, s, e) {
-    MARK = {}; ALL = [];
+    MARK = {};
+    ALL = [];
     for (const m of MARKERS) {
-      const nb = utf8(m), arr = [];
+      const nb = utf8(m),
+        arr = [];
       for (let p = s; (p = find(b, nb, p, e)) >= 0; p += nb.length) arr.push(p);
       MARK[m] = arr;
       ALL = ALL.concat(arr);
@@ -329,15 +466,26 @@
     ALL.sort((x, y) => x - y);
   }
   function inRange(arr, s, e) {
-    let lo = 0, hi = arr.length;
-    while (lo < hi) { const mid = (lo + hi) >> 1; if (arr[mid] < s) lo = mid + 1; else hi = mid; }
+    let lo = 0,
+      hi = arr.length;
+    while (lo < hi) {
+      const mid = (lo + hi) >> 1;
+      if (arr[mid] < s) lo = mid + 1;
+      else hi = mid;
+    }
     return lo < arr.length && arr[lo] < e;
   }
-  function has(m, s, e) { return inRange(m ? MARK[m] || [] : ALL, s, e); }
+  function has(m, s, e) {
+    return inRange(m ? MARK[m] || [] : ALL, s, e);
+  }
 
   function kidsOf(b, recs, f) {
     const r = [];
-    for (const x of recs) if (x.f === f && x.w === 2) { const k = parse(b, x.vs, x.e); if (k) r.push(k); }
+    for (const x of recs)
+      if (x.f === f && x.w === 2) {
+        const k = parse(b, x.vs, x.e);
+        if (k) r.push(k);
+      }
     return r;
   }
   function blocksAt(b, kids) {
@@ -350,32 +498,68 @@
     }
     return level;
   }
-  function adBlock(b, k) { return k.some(x => (x.f === 3 || x.f === 4) && x.w === 2 && AD_ANY.indexOf(anyName(b, x.vs, x.e)) >= 0); }
-  function adAtPath(b, kids) { return blocksAt(b, kids).some(k => adBlock(b, k)); }
+  function adBlock(b, k) {
+    return k.some(
+      (x) =>
+        (x.f === 3 || x.f === 4) &&
+        x.w === 2 &&
+        AD_ANY.indexOf(anyName(b, x.vs, x.e)) >= 0,
+    );
+  }
+  function adAtPath(b, kids) {
+    return blocksAt(b, kids).some((k) => adBlock(b, k));
+  }
   function adOnlyAtPath(b, kids) {
     const l = blocksAt(b, kids);
-    return l.length > 0 && l.every(k => adBlock(b, k));
+    return l.length > 0 && l.every((k) => adBlock(b, k));
   }
   function wrapsAny(b, k) {
     if (anyName(b, k.vs, k.e)) return true;
     const w = parse(b, k.vs, k.e);
-    return !!w && w.some(z => z.f === 2 && z.w === 2 && anyName(b, z.vs, z.e));
+    return (
+      !!w && w.some((z) => z.f === 2 && z.w === 2 && anyName(b, z.vs, z.e))
+    );
   }
   function isAdElement(b, x, kids) {
     for (const k of kids) {
       if (k.w !== 2 || (k.f !== 1 && k.f !== 2 && k.f !== 10)) continue;
-      if (k.f === 10 && has("AdFeedInfo", k.vs, k.e) && wrapsAny(b, k)) return true;
+      if (k.f === 10 && has("AdFeedInfo", k.vs, k.e) && wrapsAny(b, k))
+        return true;
       const t = anyName(b, k.vs, k.e);
       if (t && AD_ANY.indexOf(t) >= 0) return true;
     }
-    const f1 = kids.find(k => k.f === 1 && k.w === 2), f2 = kids.find(k => k.f === 2 && k.w === 2);
+    const f1 = kids.find((k) => k.f === 1 && k.w === 2),
+      f2 = kids.find((k) => k.f === 2 && k.w === 2);
     if (f1 && f2 && f2.e - f2.vs > 3 && f2.e - f2.vs < 64) {
-      const t = ascii(b, f2.vs, f2.e), id = ascii(b, f1.vs, f1.e);
-      if (t && id && DROP_MODULES.indexOf(t) >= 0 && /\.\d+\.\d+$/.test(id)) return true;
-      if (t && id !== null && /^[a-z0-9_]+$/.test(t) && /(^ad_|_ad_|_ad$|^mod_ad|adfeed$)/.test(t) && (id === "" || /\.\d+\.\d+$/.test(id) || /^(?:ad_block_|mod_ad)/.test(id))) return true;
-      if (id && /^(?:ad_block_\d+|mod_adfeed)$/.test(id) && has("AdFeedInfo", x.vs, x.e)) return true;
-    }
-    if ((!f1 || f1.e === f1.vs || AD_MODULE_IDS.indexOf(ascii(b, f1.vs, f1.e)) >= 0) && has("AdFeedInfo", x.vs, x.e) && adAtPath(b, kids)) return true;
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
     if (adOnlyAtPath(b, kids)) return true;
     if (x.f === 1 && adBlock(b, kids)) return true;
     return false;
@@ -383,37 +567,52 @@
   function tabFix(b, x) {
     if (anyName(b, x.vs, x.e) !== "GetTabListRsp") return null;
     const rest = parse(b, ANYV, x.e);
-    const v = rest && rest.find(r => r.f === 2 && r.w === 2);
+    const v = rest && rest.find((r) => r.f === 2 && r.w === 2);
     if (!v) return null;
     const vf = parse(b, v.vs, v.e);
     if (!vf) return null;
-    const items = vf.filter(r => r.f === 1 && r.w === 2), drop = new Set();
+    const items = vf.filter((r) => r.f === 1 && r.w === 2),
+      drop = new Set();
     for (const it of items) {
       const ik = parse(b, it.vs, it.e);
       if (!ik) return null;
-      let key = "", title = "";
+      let key = "",
+        title = "";
       for (const r of ik) {
         if (r.f === 3 && r.w === 2) title = text(b, r.vs, r.e) || "";
         if (r.f === 22 && r.w === 2) {
-          const rk = parse(b, r.vs, r.e), k1 = rk && rk.find(z => z.f === 1 && z.w === 2);
+          const rk = parse(b, r.vs, r.e),
+            k1 = rk && rk.find((z) => z.f === 1 && z.w === 2);
           if (k1) key = ascii(b, k1.vs, k1.e) || "";
         }
       }
-      if (TAB_DROP_KEYS.indexOf(key) >= 0 || TAB_DROP_TITLES.indexOf(title) >= 0) drop.add(it);
+      if (
+        TAB_DROP_KEYS.indexOf(key) >= 0 ||
+        TAB_DROP_TITLES.indexOf(title) >= 0
+      )
+        drop.add(it);
     }
     if (!drop.size) return null;
     const edits = new Map();
     let idx = 0;
     for (const it of items) {
-      if (drop.has(it)) { edits.set(it, DROP); continue; }
-      const ik = parse(b, it.vs, it.e), parts = [];
+      if (drop.has(it)) {
+        edits.set(it, DROP);
+        continue;
+      }
+      const ik = parse(b, it.vs, it.e),
+        parts = [];
       if (idx > 0) parts.push(ev(16), ev(idx));
-      for (const r of ik) if (!(r.f === 2 && r.w === 0)) parts.push(b.subarray(r.s, r.e));
+      for (const r of ik)
+        if (!(r.f === 2 && r.w === 0)) parts.push(b.subarray(r.s, r.e));
       edits.set(it, lenField(1, concat(parts)));
       idx++;
     }
     const nv = rebuild(b, v.vs, v.e, vf, edits);
-    return lenField(x.f, concat([b.subarray(x.vs, v.s), lenField(2, nv), b.subarray(v.e, x.e)]));
+    return lenField(
+      x.f,
+      concat([b.subarray(x.vs, v.s), lenField(2, nv), b.subarray(v.e, x.e)]),
+    );
   }
   function clean(b, s, e, depth) {
     if (depth > 48 || !has(null, s, e)) return null;
@@ -424,24 +623,32 @@
       if (x.w !== 2 || x.e - x.vs < 2 || !has(null, x.vs, x.e)) continue;
       const kids = parse(b, x.vs, x.e);
       if (!kids || !kids.length) continue;
-      if (isAdElement(b, x, kids)) { edits.set(x, DROP); continue; }
+      if (isAdElement(b, x, kids)) {
+        edits.set(x, DROP);
+        continue;
+      }
       if (has("GetTabListRsp", x.vs, x.e)) {
         const t = tabFix(b, x);
-        if (t) { edits.set(x, t); continue; }
+        if (t) {
+          edits.set(x, t);
+          continue;
+        }
       }
       const r = clean(b, x.vs, x.e, depth + 1);
       if (r) edits.set(x, lenField(x.f, r));
     }
     return rebuild(b, s, e, fs, edits);
   }
-  const PC_PAGE = utf8("personal_center_page"), AD_FEED = utf8("pb.AdFeed");
+  const PC_PAGE = utf8("personal_center_page"),
+    AD_FEED = utf8("pb.AdFeed");
   function transform(b, s, e) {
     const top = parse(b, s, e);
     if (!top) return null;
     if (has("teenager_popup_ctrl", s, e)) {
-      const isCtrl = top.some(x => {
+      const isCtrl = top.some((x) => {
         if (x.f !== 7 || x.w !== 2) return false;
-        const k = parse(b, x.vs, x.e), v = k && k.find(z => z.f === 2 && z.w === 2);
+        const k = parse(b, x.vs, x.e),
+          v = k && k.find((z) => z.f === 2 && z.w === 2);
         return !!v && ascii(b, v.vs, v.e) === "teenager_popup_ctrl";
       });
       if (isCtrl) {
@@ -451,10 +658,14 @@
       }
     }
     if (find(b, PC_PAGE, s, e) >= 0) {
-      const f5 = top.find(x => x.f === 5 && x.w === 2 && find(b, PC_PAGE, x.vs, x.e) >= 0);
+      const f5 = top.find(
+        (x) => x.f === 5 && x.w === 2 && find(b, PC_PAGE, x.vs, x.e) >= 0,
+      );
       if (f5) {
         const edits = new Map();
-        for (const x of top) if (x.w === 2 && x !== f5 && find(b, AD_FEED, x.vs, x.e) >= 0) edits.set(x, DROP);
+        for (const x of top)
+          if (x.w === 2 && x !== f5 && find(b, AD_FEED, x.vs, x.e) >= 0)
+            edits.set(x, DROP);
         const cf5 = clean(b, f5.vs, f5.e, 1);
         if (cf5) edits.set(f5, lenField(5, cf5));
         if (edits.size) return rebuild(b, s, e, top, edits);
@@ -466,60 +677,138 @@
      判定（必须同时满足）：频道条目（带 navi_addchan_btn_）+ 字段5=1（默认放进标签栏）+ 字段7=2（网页频道）+ 字段13 的网址是 /s/topic/ 或 /magic-act/ 专题页。
      只在 GetChannelList 响应（含 EditChannelListActivity）里生效；任何解析不确定都原样放行。 */
   function txChanClean(b, s0, e0) {
-    const KEY = [110, 97, 118, 105, 95, 97, 100, 100, 99, 104, 97, 110, 95, 98, 116, 110, 95];
+    const KEY = [
+      110, 97, 118, 105, 95, 97, 100, 100, 99, 104, 97, 110, 95, 98, 116, 110,
+      95,
+    ];
     function hasKey(s, e) {
       const lim = e - KEY.length;
       for (let i = s; (i = b.indexOf(110, i)) >= 0 && i <= lim; i++) {
         let ok = true;
-        for (let j = 1; j < KEY.length; j++) if (b[i + j] !== KEY[j]) { ok = false; break; }
+        for (let j = 1; j < KEY.length; j++)
+          if (b[i + j] !== KEY[j]) {
+            ok = false;
+            break;
+          }
         if (ok) return true;
       }
       return false;
     }
     let P = 0;
     function rd(p, e) {
-      let x = 0, m = 1, c;
-      do { if (p >= e || m > 72057594037927936) return -1; c = b[p++]; x += (c & 127) * m; m *= 128; } while (c & 128);
-      P = p; return x;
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
     }
     function fields(s, e) {
-      const out = []; let p = s;
+      const out = [];
+      let p = s;
       while (p < e) {
-        const ts = p, k = rd(p, e); if (k < 8) return null; p = P;
-        const f = Math.floor(k / 8), w = k % 8;
-        if (w === 0) { const v = rd(p, e); if (v < 0) return null; out.push({ f: f, w: w, s: ts, vs: p, e: P, v: v }); p = P; }
-        else if (w === 2) { const l = rd(p, e); if (l < 0 || P + l > e) return null; out.push({ f: f, w: w, s: ts, vs: P, e: P + l }); p = P + l; }
-        else if (w === 1 || w === 5) { const n = w === 1 ? 8 : 4; if (p + n > e) return null; out.push({ f: f, w: w, s: ts, vs: p, e: p + n }); p += n; }
-        else return null;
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
       }
       return p === e ? out : null;
     }
-    function enc(v) { const a = []; while (v >= 128) { a.push((v % 128) | 128); v = Math.floor(v / 128); } a.push(v); return new Uint8Array(a); }
-    function cat(parts) { let n = 0; for (const x of parts) n += x.length; const o = new Uint8Array(n); let k = 0; for (const x of parts) { o.set(x, k); k += x.length; } return o; }
-    function asc(s, e) { let r = ""; for (let i = s; i < e; i++) { const c = b[i]; if (c < 32 || c > 126) return null; r += String.fromCharCode(c); } return r; }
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
     function pushedTab(x) {
       const k = fields(x.vs, x.e);
       if (!k) return false;
-      let f5 = -1, f7 = -1, url = "", btn = false;
+      let f5 = -1,
+        f7 = -1,
+        url = "",
+        btn = false;
       for (const z of k) {
         if (z.f === 5 && z.w === 0) f5 = z.v;
         else if (z.f === 7 && z.w === 0) f7 = z.v;
-        else if (z.f === 13 && z.w === 2) { const q = fields(z.vs, z.e), u = q && q.find(y => y.f === 2 && y.w === 2); if (u) url = asc(u.vs, u.e) || ""; }
-        else if (z.f === 17 && z.w === 2 && hasKey(z.vs, z.e)) btn = true;
+        else if (z.f === 13 && z.w === 2) {
+          const q = fields(z.vs, z.e),
+            u = q && q.find((y) => y.f === 2 && y.w === 2);
+          if (u) url = asc(u.vs, u.e) || "";
+        } else if (z.f === 17 && z.w === 2 && hasKey(z.vs, z.e)) btn = true;
       }
-      return btn && f5 === 1 && f7 === 2 && /^https?:\/\/[^\/]+\/(?:s\/topic\/|magic-act\/)/.test(url);
+      return (
+        btn &&
+        f5 === 1 &&
+        f7 === 2 &&
+        /^https?:\/\/[^\/]+\/(?:s\/topic\/|magic-act\/)/.test(url)
+      );
     }
     function walk(s, e, d) {
       if (d > 4 || !hasKey(s, e)) return null;
       const fs = fields(s, e);
       if (!fs) return null;
-      const parts = []; let last = s, changed = false;
+      const parts = [];
+      let last = s,
+        changed = false;
       for (const x of fs) {
         if (x.w !== 2 || !hasKey(x.vs, x.e)) continue;
         let rep;
         if (pushedTab(x)) rep = new Uint8Array(0);
-        else { const r = walk(x.vs, x.e, d + 1); if (!r) continue; rep = cat([enc(x.f * 8 + 2), enc(r.length), r]); }
-        parts.push(b.subarray(last, x.s)); parts.push(rep); last = x.e; changed = true;
+        else {
+          const r = walk(x.vs, x.e, d + 1);
+          if (!r) continue;
+          rep = cat([enc(x.f * 8 + 2), enc(r.length), r]);
+        }
+        parts.push(b.subarray(last, x.s));
+        parts.push(rep);
+        last = x.e;
+        changed = true;
       }
       if (!changed) return null;
       parts.push(b.subarray(last, e));
@@ -529,37 +818,58 @@
   }
   function txChanFrame(u8) {
     if (u8.length < 200 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
-    const total = ((u8[4] << 24) >>> 0) + (u8[5] << 16) + (u8[6] << 8) + u8[7], he = 16 + ((u8[8] << 8) | u8[9]);
+    const total = ((u8[4] << 24) >>> 0) + (u8[5] << 16) + (u8[6] << 8) + u8[7],
+      he = 16 + ((u8[8] << 8) | u8[9]);
     if (total !== u8.length || he >= total) return null;
     const body = txChanClean(u8, he, total);
     if (!body) return null;
     const out = new Uint8Array(he + body.length);
-    out.set(u8.subarray(0, he), 0); out.set(body, he);
-    const n = out.length; out[4] = (n >>> 24) & 255; out[5] = (n >>> 16) & 255; out[6] = (n >>> 8) & 255; out[7] = n & 255;
+    out.set(u8.subarray(0, he), 0);
+    out.set(body, he);
+    const n = out.length;
+    out[4] = (n >>> 24) & 255;
+    out[5] = (n >>> 16) & 255;
+    out[6] = (n >>> 8) & 255;
+    out[7] = n & 255;
     return out;
   }
   function isChanList(u8, s) {
-    const m = [69, 100, 105, 116, 67, 104, 97, 110, 110, 101, 108, 76, 105, 115, 116, 65, 99, 116, 105, 118, 105, 116, 121];
+    const m = [
+      69, 100, 105, 116, 67, 104, 97, 110, 110, 101, 108, 76, 105, 115, 116, 65,
+      99, 116, 105, 118, 105, 116, 121,
+    ];
     const lim = u8.length - m.length;
     for (let i = s; (i = u8.indexOf(69, i)) >= 0 && i <= lim; i++) {
       let ok = true;
-      for (let j = 1; j < m.length; j++) if (u8[i + j] !== m[j]) { ok = false; break; }
+      for (let j = 1; j < m.length; j++)
+        if (u8[i + j] !== m[j]) {
+          ok = false;
+          break;
+        }
       if (ok) return true;
     }
     return false;
   }
   function trpcFrame(u8) {
     if (u8.length < 16 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
-    const total = u32(u8, 4), hl = (u8[8] << 8) | u8[9];
+    const total = u32(u8, 4),
+      hl = (u8[8] << 8) | u8[9];
     if (total !== u8.length || 16 + hl > total) return null;
     return { hs: 16, he: 16 + hl };
   }
   function onTrpcResponse(raw) {
-    let u8 = raw, gz = false;
-    if (u8[0] === 0x1f && u8[1] === 0x8b) { u8 = gunzip(u8); gz = true; }
+    let u8 = raw,
+      gz = false;
+    if (u8[0] === 0x1f && u8[1] === 0x8b) {
+      u8 = gunzip(u8);
+      gz = true;
+    }
     const fr = trpcFrame(u8);
     if (!fr) return null;
-    if (u8.length > 4500 && isChanList(u8, fr.he)) { const rc = txChanFrame(u8); return rc ? (gz ? gzip(rc) : rc) : null; }
+    if (u8.length > 4500 && isChanList(u8, fr.he)) {
+      const rc = txChanFrame(u8);
+      return rc ? (gz ? gzip(rc) : rc) : null;
+    }
     indexMarkers(u8, fr.he, u8.length);
     const body = transform(u8, fr.he, u8.length);
     if (!body) return null;
@@ -568,14 +878,26 @@
     return gz ? gzip(out) : out;
   }
   function onTrpcRequest(raw) {
-    let u8 = raw, gz = false;
-    if (u8[0] === 0x1f && u8[1] === 0x8b) { u8 = gunzip(u8); gz = true; }
+    let u8 = raw,
+      gz = false;
+    if (u8[0] === 0x1f && u8[1] === 0x8b) {
+      u8 = gunzip(u8);
+      gz = true;
+    }
     const fr = trpcFrame(u8);
     if (!fr) return null;
-    const hd = parse(u8, fr.hs, fr.he), fn = hd && hd.find(x => x.f === 7 && x.w === 2);
+    const hd = parse(u8, fr.hs, fr.he),
+      fn = hd && hd.find((x) => x.f === 7 && x.w === 2);
     const func = fn ? ascii(u8, fn.vs, fn.e) : null;
-    if (ENABLE_CUT_TABS && func && /\/getNaviPage$/.test(func) && find(u8, utf8("page_id"), fr.he, u8.length) >= 0 && find(u8, utf8("bottom"), fr.he, u8.length) >= 0) {
-      const key = utf8("data_identifier"), kp = find(u8, key, fr.he, u8.length);
+    if (
+      ENABLE_CUT_TABS &&
+      func &&
+      /\/getNaviPage$/.test(func) &&
+      find(u8, utf8("page_id"), fr.he, u8.length) >= 0 &&
+      find(u8, utf8("bottom"), fr.he, u8.length) >= 0
+    ) {
+      const key = utf8("data_identifier"),
+        kp = find(u8, key, fr.he, u8.length);
       if (kp >= 0) {
         const out = u8.slice();
         let p = kp + key.length;
@@ -592,8 +914,10 @@
       }
     }
     if (!func || BLOCK_FUNCS.indexOf(func) < 0) return null;
-    const nb = utf8(func.slice(func.lastIndexOf("/") + 1)), out = u8.slice();
-    for (let p = fr.hs; (p = find(out, nb, p, fr.he)) >= 0; p += nb.length) out[p] = out[p] === 0x58 ? 0x59 : 0x58;
+    const nb = utf8(func.slice(func.lastIndexOf("/") + 1)),
+      out = u8.slice();
+    for (let p = fr.hs; (p = find(out, nb, p, fr.he)) >= 0; p += nb.length)
+      out[p] = out[p] === 0x58 ? 0x59 : 0x58;
     return gz ? gzip(out) : out;
   }
 
@@ -611,28 +935,54 @@
     p = VP;
     let v;
     if (h[1] === 12) v = 0;
-    else if (h[1] === 0) { v = (b[p] << 24) >> 24; p += 1; }
-    else if (h[1] === 1) { v = ((b[p] << 24) >> 16) | b[p + 1]; p += 2; }
-    else if (h[1] === 2) { v = u32(b, p) | 0; p += 4; }
-    else if (h[1] === 3) { v = u32(b, p) * 4294967296 + u32(b, p + 4); p += 8; }
-    else throw new Error("jce int");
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
     VP = p;
     return v;
   }
   function jSkip(b, p, t, e) {
     let q;
     switch (t) {
-      case 0: q = p + 1; break;
-      case 1: q = p + 2; break;
-      case 2: case 4: q = p + 4; break;
-      case 3: case 5: q = p + 8; break;
-      case 6: q = p + 1 + b[p]; break;
-      case 7: q = p + 4 + u32(b, p); break;
-      case 8: case 9: {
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
         const n = jInt(b, p) * (t === 8 ? 2 : 1);
         q = VP;
         if (n < 0) throw new Error("jce count");
-        for (let i = 0; i < n; i++) { const h = jHead(b, q); q = jSkip(b, VP, h[1], e); }
+        for (let i = 0; i < n; i++) {
+          const h = jHead(b, q);
+          q = jSkip(b, VP, h[1], e);
+        }
         break;
       }
       case 10: {
@@ -645,14 +995,18 @@
         }
         break;
       }
-      case 11: case 12: q = p; break;
+      case 11:
+      case 12:
+        q = p;
+        break;
       case 13: {
         jHead(b, p);
         const n = jInt(b, VP);
         q = VP + n;
         break;
       }
-      default: throw new Error("jce type " + t);
+      default:
+        throw new Error("jce type " + t);
     }
     if (q > e) throw new Error("jce overflow");
     return q;
@@ -661,7 +1015,8 @@
     const out = [];
     let p = s;
     while (p < e) {
-      const h = jHead(b, p), vs = VP;
+      const h = jHead(b, p),
+        vs = VP;
       if (h[1] === 11) throw new Error("jce end");
       const q = jSkip(b, vs, h[1], e);
       out.push({ tag: h[0], t: h[1], s: p, vs: vs, e: q });
@@ -670,14 +1025,31 @@
     if (p !== e) throw new Error("jce tail");
     return out;
   }
-  function jHeadEnc(tag, t) { return tag < 15 ? [(tag << 4) | t] : [0xf0 | t, tag]; }
+  function jHeadEnc(tag, t) {
+    return tag < 15 ? [(tag << 4) | t] : [0xf0 | t, tag];
+  }
   function jIntEnc(tag, v) {
     if (v === 0) return new Uint8Array(jHeadEnc(tag, 12));
-    if (v >= -128 && v <= 127) return new Uint8Array(jHeadEnc(tag, 0).concat([v & 255]));
-    if (v >= -32768 && v <= 32767) return new Uint8Array(jHeadEnc(tag, 1).concat([(v >> 8) & 255, v & 255]));
-    return new Uint8Array(jHeadEnc(tag, 2).concat([(v >>> 24) & 255, (v >>> 16) & 255, (v >>> 8) & 255, v & 255]));
+    if (v >= -128 && v <= 127)
+      return new Uint8Array(jHeadEnc(tag, 0).concat([v & 255]));
+    if (v >= -32768 && v <= 32767)
+      return new Uint8Array(jHeadEnc(tag, 1).concat([(v >> 8) & 255, v & 255]));
+    return new Uint8Array(
+      jHeadEnc(tag, 2).concat([
+        (v >>> 24) & 255,
+        (v >>> 16) & 255,
+        (v >>> 8) & 255,
+        v & 255,
+      ]),
+    );
+  }
+  function jSimpleList(tag, d) {
+    return concat([
+      new Uint8Array(jHeadEnc(tag, 13).concat([0])),
+      jIntEnc(0, d.length),
+      d,
+    ]);
   }
-  function jSimpleList(tag, d) { return concat([new Uint8Array(jHeadEnc(tag, 13).concat([0])), jIntEnc(0, d.length), d]); }
   function jStr(b, x) {
     if (x.t === 6) return ascii(b, x.vs + 1, x.e);
     if (x.t === 7) return ascii(b, x.vs + 4, x.e);
@@ -685,7 +1057,8 @@
   }
   function jRebuild(b, s, e, fields, edits) {
     const parts = [];
-    let last = s, changed = false;
+    let last = s,
+      changed = false;
     for (const x of fields) {
       if (!edits.has(x)) continue;
       parts.push(b.subarray(last, x.s));
@@ -700,7 +1073,7 @@
   }
   function fixTeenConfig(b, s, e) {
     const fs = jFields(b, s, e);
-    const code = fs.find(x => x.tag === 9);
+    const code = fs.find((x) => x.tag === 9);
     const sc = code ? jStr(b, code) : null;
     if (!sc || !/^[0-9A-F]{32,}$/.test(sc)) return null;
     const edits = new Map();
@@ -711,7 +1084,8 @@
     return jRebuild(b, s, e, fs, edits);
   }
   function fixPlayTips(b, s, e) {
-    const fs = jFields(b, s, e), m = fs.find(x => x.tag === 1 && x.t === 8);
+    const fs = jFields(b, s, e),
+      m = fs.find((x) => x.tag === 1 && x.t === 8);
     if (!m) return null;
     const n = jInt(b, m.vs);
     let q = VP;
@@ -719,70 +1093,137 @@
     let dropped = 0;
     for (let i = 0; i < n; i++) {
       const st = q;
-      const hk = jHead(b, q), kvs = VP, ke = jSkip(b, kvs, hk[1], e);
+      const hk = jHead(b, q),
+        kvs = VP,
+        ke = jSkip(b, kvs, hk[1], e);
       const key = jStr(b, { t: hk[1], vs: kvs, e: ke });
-      const hv = jHead(b, ke), ve = jSkip(b, VP, hv[1], e);
+      const hv = jHead(b, ke),
+        ve = jSkip(b, VP, hv[1], e);
       if (key === "4_operator_info") dropped++;
       else keep.push(b.subarray(st, ve));
       q = ve;
     }
     if (q !== m.e || !dropped) return null;
-    const enc = concat([new Uint8Array(jHeadEnc(1, 8)), jIntEnc(0, keep.length)].concat(keep));
+    const enc = concat(
+      [new Uint8Array(jHeadEnc(1, 8)), jIntEnc(0, keep.length)].concat(keep),
+    );
     const edits = new Map();
     edits.set(m, enc);
     return jRebuild(b, s, e, fs, edits);
   }
   function fixRollAds(b, s, e) {
-    const fs = jFields(b, s, e), l = fs.find(x => x.tag === 2 && x.t === 9);
-    if (!l || jInt(b, l.vs) <= 0 || find(b, utf8("livemsg"), l.vs, l.e) < 0) return null;
+    const fs = jFields(b, s, e),
+      l = fs.find((x) => x.tag === 2 && x.t === 9);
+    if (!l || jInt(b, l.vs) <= 0 || find(b, utf8("livemsg"), l.vs, l.e) < 0)
+      return null;
     const edits = new Map();
     edits.set(l, concat([new Uint8Array(jHeadEnc(2, 9)), jIntEnc(0, 0)]));
     return jRebuild(b, s, e, fs, edits);
   }
   function fixPauseAd(b, s, e) {
-    const fs = jFields(b, s, e), w = fs.find(x => x.tag === 1 && x.t === 10);
+    const fs = jFields(b, s, e),
+      w = fs.find((x) => x.tag === 1 && x.t === 10);
     if (!w || b[w.e - 1] !== 0x0b) return null;
-    const ws = jFields(b, w.vs, w.e - 1), l = ws.find(x => x.tag === 1 && x.t === 13);
+    const ws = jFields(b, w.vs, w.e - 1),
+      l = ws.find((x) => x.tag === 1 && x.t === 13);
     if (!l) return null;
     jHead(b, l.vs);
-    const n = jInt(b, VP), ds = VP;
+    const n = jInt(b, VP),
+      ds = VP;
     if (ds + n !== l.e) return null;
-    const inner = jFields(b, ds, l.e), list = inner.find(x => x.tag === 0 && x.t === 9);
-    if (!list || jInt(b, list.vs) <= 0 || find(b, utf8("livemsg"), list.vs, list.e) < 0) return null;
+    const inner = jFields(b, ds, l.e),
+      list = inner.find((x) => x.tag === 0 && x.t === 9);
+    if (
+      !list ||
+      jInt(b, list.vs) <= 0 ||
+      find(b, utf8("livemsg"), list.vs, list.e) < 0
+    )
+      return null;
     const le = new Map();
-    le.set(l, jSimpleList(1, concat([new Uint8Array(jHeadEnc(0, 9)), jIntEnc(0, 0)])));
-    const nw = concat([b.subarray(w.s, w.vs), jRebuild(b, w.vs, w.e - 1, ws, le), new Uint8Array([0x0b])]);
+    le.set(
+      l,
+      jSimpleList(1, concat([new Uint8Array(jHeadEnc(0, 9)), jIntEnc(0, 0)])),
+    );
+    const nw = concat([
+      b.subarray(w.s, w.vs),
+      jRebuild(b, w.vs, w.e - 1, ws, le),
+      new Uint8Array([0x0b]),
+    ]);
     const edits = new Map();
     edits.set(w, nw);
     return jRebuild(b, s, e, fs, edits);
   }
   function fixSplash(b, s, e) {
-    if (find(b, utf8("ad_splash"), s, e) < 0 && find(b, utf8("SpaServerData"), s, e) < 0) return null;
-    const fs = jFields(b, s, e), edits = new Map();
+    if (
+      find(b, utf8("ad_splash"), s, e) < 0 &&
+      find(b, utf8("SpaServerData"), s, e) < 0
+    )
+      return null;
+    const fs = jFields(b, s, e),
+      edits = new Map();
     for (const x of fs) {
-      if ((x.tag === 2 || x.tag === 3 || x.tag === 4) && x.t === 9 && jInt(b, x.vs) > 0) edits.set(x, concat([new Uint8Array(jHeadEnc(x.tag, 9)), jIntEnc(0, 0)]));
+      if (
+        (x.tag === 2 || x.tag === 3 || x.tag === 4) &&
+        x.t === 9 &&
+        jInt(b, x.vs) > 0
+      )
+        edits.set(
+          x,
+          concat([new Uint8Array(jHeadEnc(x.tag, 9)), jIntEnc(0, 0)]),
+        );
     }
     return edits.size ? jRebuild(b, s, e, fs, edits) : null;
   }
   function onJce(raw) {
-    const b = raw, n = b.length;
-    if (n < 100 || b[0] !== 0x13 || u32(b, 1) !== n || b[n - 1] !== 0x03) return null;
+    const b = raw,
+      n = b.length;
+    if (n < 100 || b[0] !== 0x13 || u32(b, 1) !== n || b[n - 1] !== 0x03)
+      return null;
     const cmd = (b[8] << 16) | (b[9] << 8) | b[10];
-    const fix = cmd === JCE_TEEN_CONFIG ? fixTeenConfig : cmd === JCE_PLAY_TIPS ? fixPlayTips : JCE_ROLL_ADS.indexOf(cmd) >= 0 ? fixRollAds : cmd === JCE_PAUSE_AD ? fixPauseAd : cmd === JCE_SPLASH ? fixSplash : null;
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
     if (!fix) return null;
-    const gz = find(b, new Uint8Array([0x1f, 0x8b, 0x08]), 60, Math.min(n, 140));
+    const gz = find(
+      b,
+      new Uint8Array([0x1f, 0x8b, 0x08]),
+      60,
+      Math.min(n, 140),
+    );
     if (gz < 4) return null;
     const inner = gunzip(b.subarray(gz, n - 1));
     const m = inner.length;
-    if (u32(b, gz - 4) !== m || m < 18 || inner[0] !== 0x26 || u32(inner, 1) !== m || inner[m - 1] !== 0x28) return null;
-    const top = jFields(inner, 16, m - 1), body = top.find(x => x.tag === 1 && x.t === 13);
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
     if (!body) return null;
     jHead(inner, body.vs);
-    const bl = jInt(inner, VP), bs = VP;
+    const bl = jInt(inner, VP),
+      bs = VP;
     if (bs + bl !== body.e) return null;
     const nb = fix(inner, bs, bs + bl);
     if (!nb) return null;
-    const ni = concat([inner.subarray(0, body.s), jSimpleList(1, nb), inner.subarray(body.e, m)]);
+    const ni = concat([
+      inner.subarray(0, body.s),
+      jSimpleList(1, nb),
+      inner.subarray(body.e, m),
+    ]);
     put32(ni, 1, ni.length);
     const head = b.slice(0, gz);
     put32(head, gz - 4, ni.length);
@@ -794,10 +1235,23 @@
   const SIMPLE_KEY = "simple_mode_config";
   function patchSimpleMode(js) {
     let o;
-    try { o = JSON.parse(js); } catch (x) { return null; }
+    try {
+      o = JSON.parse(js);
+    } catch (x) {
+      return null;
+    }
     if (!o || typeof o !== "object" || Array.isArray(o)) return null;
-    const fc = o.feature_config && typeof o.feature_config === "object" ? o.feature_config : {};
-    if (o.enable === 1 && fc.enable === 1 && fc.tab_bar_cut_enable === 1 && fc.tab_bar_cut_whitelist === TAB_CUT_WHITELIST) return null;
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
     fc.enable = 1;
     fc.tab_bar_cut_enable = 1;
     fc.tab_bar_cut_whitelist = TAB_CUT_WHITELIST;
@@ -807,17 +1261,45 @@
   }
 
   function simpleModeJson() {
-    return JSON.stringify({ enable: 1, launch_config: { enable: 1, delay_create_tab_enable: 1, delay_create_tab_whitelist: "" }, feature_config: { enable: 1, tab_bar_cut_enable: 1, tab_bar_cut_whitelist: TAB_CUT_WHITELIST } });
+    return JSON.stringify({
+      enable: 1,
+      launch_config: {
+        enable: 1,
+        delay_create_tab_enable: 1,
+        delay_create_tab_whitelist: "",
+      },
+      feature_config: {
+        enable: 1,
+        tab_bar_cut_enable: 1,
+        tab_bar_cut_whitelist: TAB_CUT_WHITELIST,
+      },
+    });
   }
   function simpleModeEntry() {
-    const v = concat([lenField(1, utf8(simpleModeJson())), ev(16), ev(11276), lenField(4, utf8(SIMPLE_KEY))]);
+    const v = concat([
+      lenField(1, utf8(simpleModeJson())),
+      ev(16),
+      ev(11276),
+      lenField(4, utf8(SIMPLE_KEY)),
+    ]);
     return concat([lenField(1, utf8(SIMPLE_KEY)), lenField(2, v)]);
   }
   function patchNoQuic(js) {
     let o;
-    try { o = JSON.parse(js); } catch (x) { return null; }
+    try {
+      o = JSON.parse(js);
+    } catch (x) {
+      return null;
+    }
     const q = o && o.quic;
-    if (!q || typeof q !== "object" || (q.enabled === false && q.allPbReqEnabled === false && q.allJceReqEnabled === false)) return null;
+    if (
+      !q ||
+      typeof q !== "object" ||
+      (q.enabled === false &&
+        q.allPbReqEnabled === false &&
+        q.allJceReqEnabled === false)
+    )
+      return null;
     q.enabled = false;
     q.allPbReqEnabled = false;
     q.allJceReqEnabled = false;
@@ -825,34 +1307,72 @@
   }
   function patchNoPreResolve(js) {
     let o;
-    try { o = JSON.parse(js); } catch (x) { return null; }
-    if (!o || typeof o !== "object" || Array.isArray(o) || (o.enablePreResolve === false && o.enableNac === false && o.enableHdns === false)) return null;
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
     o.enablePreResolve = false;
     o.enableNac = false;
     o.enableHdns = false;
     return JSON.stringify(o);
   }
-     const AB_PATCH = ENABLE_CUT_TABS
-    ? { simple_mode_config: patchSimpleMode, ios_nx_netframework_compatible: patchNoQuic, ios_nx_netframework_compatible_bbtf: patchNoQuic, network_resolve_config: patchNoPreResolve }
-    : { ios_nx_netframework_compatible: patchNoQuic, ios_nx_netframework_compatible_bbtf: patchNoQuic, network_resolve_config: patchNoPreResolve };
-  const AB_NEEDLES = [utf8(SIMPLE_KEY), utf8("ios_nx_netframework_compatible"), utf8("network_resolve_config")];
+  const AB_PATCH = ENABLE_CUT_TABS
+    ? {
+        simple_mode_config: patchSimpleMode,
+        ios_nx_netframework_compatible: patchNoQuic,
+        ios_nx_netframework_compatible_bbtf: patchNoQuic,
+        network_resolve_config: patchNoPreResolve,
+      }
+    : {
+        ios_nx_netframework_compatible: patchNoQuic,
+        ios_nx_netframework_compatible_bbtf: patchNoQuic,
+        network_resolve_config: patchNoPreResolve,
+      };
+  const AB_NEEDLES = [
+    utf8(SIMPLE_KEY),
+    utf8("ios_nx_netframework_compatible"),
+    utf8("network_resolve_config"),
+  ];
   function onAbConfig(raw) {
-    let u8 = raw, gz = false;
-    if (u8[0] === 0x1f && u8[1] === 0x8b) { u8 = gunzip(u8); gz = true; }
+    let u8 = raw,
+      gz = false;
+    if (u8[0] === 0x1f && u8[1] === 0x8b) {
+      u8 = gunzip(u8);
+      gz = true;
+    }
     const top = parse(u8, 0, u8.length);
     if (!top) return null;
     const edits = new Map();
     let found = false;
     for (const x of top) {
-      if (x.f !== 3 || x.w !== 2 || !AB_NEEDLES.some(kb => find(u8, kb, x.vs, x.e) >= 0)) continue;
+      if (
+        x.f !== 3 ||
+        x.w !== 2 ||
+        !AB_NEEDLES.some((kb) => find(u8, kb, x.vs, x.e) >= 0)
+      )
+        continue;
       const ef = parse(u8, x.vs, x.e);
-      const k = ef && ef.find(z => z.f === 1 && z.w === 2), v = ef && ef.find(z => z.f === 2 && z.w === 2);
+      const k = ef && ef.find((z) => z.f === 1 && z.w === 2),
+        v = ef && ef.find((z) => z.f === 2 && z.w === 2);
       const key = k && v ? ascii(u8, k.vs, k.e) : null;
-      if (!key || !Object.prototype.hasOwnProperty.call(AB_PATCH, key)) continue;
-      const vf = parse(u8, v.vs, v.e), j = vf && vf.find(z => z.f === 1 && z.w === 2);
+      if (!key || !Object.prototype.hasOwnProperty.call(AB_PATCH, key))
+        continue;
+      const vf = parse(u8, v.vs, v.e),
+        j = vf && vf.find((z) => z.f === 1 && z.w === 2);
       if (!j) continue;
       if (key === SIMPLE_KEY) found = true;
-      const js = text(u8, j.vs, j.e), nj = js ? AB_PATCH[key](js) : null;
+      const js = text(u8, j.vs, j.e),
+        nj = js ? AB_PATCH[key](js) : null;
       if (!nj) continue;
       const vm = new Map();
       vm.set(j, lenField(1, utf8(nj)));
@@ -862,7 +1382,14 @@
       edits.set(x, lenField(3, rebuild(u8, x.vs, x.e, ef, em)));
     }
     let out = rebuild(u8, 0, u8.length, top, edits);
-    if (ENABLE_CUT_TABS && !out && !found && top.some(x => x.f === 1 && x.w === 0 && x.v === 100) && top.some(x => x.f === 3 && x.w === 2)) out = concat([u8, lenField(3, simpleModeEntry())]);
+    if (
+      ENABLE_CUT_TABS &&
+      !out &&
+      !found &&
+      top.some((x) => x.f === 1 && x.w === 0 && x.v === 100) &&
+      top.some((x) => x.f === 3 && x.w === 2)
+    )
+      out = concat([u8, lenField(3, simpleModeEntry())]);
     if (!out) return null;
     return gz ? gzip(out) : out;
   }
@@ -876,41 +1403,67 @@
     return "";
   }
   function doneBinary(r) {
-    if (!r) { $done({}); return; }
+    if (!r) {
+      $done({});
+      return;
+    }
     const isQX = typeof $task !== "undefined";
     $done(isQX ? { bodyBytes: toBuf(r) } : { body: r });
   }
   function main() {
-    const url = ($request && $request.url) || "", host = (url.split("/")[2] || "").split(":")[0];
+    const url = ($request && $request.url) || "",
+      host = (url.split("/")[2] || "").split(":")[0];
     const isResp = typeof $response !== "undefined" && $response !== null;
     try {
       if (!isResp) {
-        const rawBody = $request ? ($request.bodyBytes !== undefined ? $request.bodyBytes : $request.body) : null;
+        const rawBody = $request
+          ? $request.bodyBytes !== undefined
+            ? $request.bodyBytes
+            : $request.body
+          : null;
         const b = host === "i.video.qq.com" ? toU8(rawBody) : null;
         const r = b && b.length ? onTrpcRequest(b) : null;
         doneBinary(r);
         return;
       }
       if (host === "rdelivery.qq.com") {
-        if (!ENABLE_CUT_TABS) { $done({}); return; }
+        if (!ENABLE_CUT_TABS) {
+          $done({});
+          return;
+        }
         let s = "";
         if (typeof $response.body === "string") s = $response.body;
         else {
-          const ub = toU8($response.bodyBytes !== undefined ? $response.bodyBytes : $response.body);
+          const ub = toU8(
+            $response.bodyBytes !== undefined
+              ? $response.bodyBytes
+              : $response.body,
+          );
           if (ub) s = text(ub, 0, ub.length) || "";
         }
-        const o = /"tab_gray"\s*:\s*true/.test(s) ? s.replace(/("tab_gray"\s*:\s*)true/, "$1false") : null;
+        const o = /"tab_gray"\s*:\s*true/.test(s)
+          ? s.replace(/("tab_gray"\s*:\s*)true/, "$1false")
+          : null;
         $done(o ? { body: o } : {});
         return;
       }
-      const rawResp = $response.bodyBytes !== undefined ? $response.bodyBytes : $response.body;
+      const rawResp =
+        $response.bodyBytes !== undefined
+          ? $response.bodyBytes
+          : $response.body;
       const b = toU8(rawResp);
       let r = null;
       if (b && b.length) {
         if (host === "i.video.qq.com") r = onTrpcResponse(b);
         else if (host === "iacc.qq.com") r = onJce(b);
-        else if (host === "config.ab.qq.com" && url.split("?")[0].endsWith("/tab/GetTabRemoteConfig")) {
-          const ua = getHeaderCaseInsensitive($request && $request.headers, "user-agent");
+        else if (
+          host === "config.ab.qq.com" &&
+          url.split("?")[0].endsWith("/tab/GetTabRemoteConfig")
+        ) {
+          const ua = getHeaderCaseInsensitive(
+            $request && $request.headers,
+            "user-agent",
+          );
           if (!ua || /live4iphone|qqlive/i.test(ua)) r = onAbConfig(b);
         }
       }

  ```
  </details>
- 处理 Res/ThirdParty/parsed/Hey-sayiwanna/WeiboPure.v23.js · 更新成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -4,69 +4,147 @@
 // v21：消息页「动态」里删掉「微博任务」发的「你完成了一项任务，快去领取奖励」这类领红包通知；任务中心（m.weibo.cn 签到页）去掉活动大弹窗、回归红包等弹窗，任务、积分和提现照常。
 // v20（含 Loon 兼容）：同一份脚本同时兼容 Surge、Loon（WeiboPure.plugin）与 Quantumult X（WeiboPure.qx.conf）：支持 Loon 对象型 $argument 图形参数、$persistentStore 标准持久化与请求阶段本地秒回。Surge 与 QX 行为不变
 (() => {
-  const url = (typeof $request !== "undefined" && $request && $request.url) || "";
+  const url =
+    (typeof $request !== "undefined" && $request && $request.url) || "";
   const IS_LOON = typeof $loon !== "undefined";
-  const IS_QX = !IS_LOON && (typeof $task !== "undefined" || (typeof $prefs !== "undefined" && typeof $persistentStore === "undefined"));
-  const echoLocal = (b) => IS_QX
-    ? $done({ status: "HTTP/1.1 200 OK", headers: { "Content-Type": "application/json" }, body: b })
-    : $done({ response: { status: 200, headers: { "Content-Type": "application/json" }, body: b } });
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
 
   // 0-QX. 请求阶段：Quantumult X 没有 Map Local，几个需要特定内容的本地应答改由脚本给出（内容与 Surge 版 Map Local 完全一致；Surge 下脚本均为 http-response，不会进入本分支）
   if (typeof $response === "undefined") {
     const LOCAL = [
-      [/^https?:\/\/ai\.s\.weibo\.com\/api\/chat\/pm\/preload\.json/, "{\"code\":0,\"data\":{}}"],
-      [/^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/direct_messages\/ai_may_be_ask_(?:show|generate)(?:\?|$)/, "{\"code\":0,\"data\":{}}"],
-      [/^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/statuses\/container_timeline_topic\?(?:.*&)?(?:fid|flowId|fromlog)=232590_-_left_discovery/, "{\"items\":[],\"moreInfo\":{\"noMore\":true}}"],
-      [/^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/)?live\/media_homelist(?:\?|$)/, "{\"code\":100000,\"data\":[],\"msg\":\"succ\"}"],
-      [/^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/task\/[\w\/]*|checkin\/(?:add|show|list|stream|popup|task|reward|info)|ug\/(?:checkin|task|gold|coin|incentive|welfare)\/[\w\/]*)(?:\?|$)/, "{\"status\":40000,\"show\":0,\"show_time\":0,\"msg\":\"\",\"data\":{}}"],
-      [/^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_coopen_ads(?:&|$)/, "{\"retcode\":0,\"info\":\"\",\"data\":{\"ad_list\":[],\"pic_ad\":[],\"gdt_video_ad_ios\":[],\"gdt_video_ad_android\":{},\"display_ad\":0,\"close_cyt\":1,\"ad_ios_id\":null,\"app_ad_ios_id\":null,\"reserve_ad_ios_id\":\"\",\"reserve_app_ad_ios_id\":\"\",\"ad_duration\":604800,\"ad_cd_interval\":604800}}"],
-      [/^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_searching_info(?:&|$)/, "{\"retcode\":0,\"info\":\"\",\"data\":{\"expiration_time\":\"86400\",\"cards\":[{\"tip\":\"\u641c\u7d22\u5fae\u535a\",\"word\":\"\"}]}}"],
-      [/^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?:hot_search_users|treehole)(?:&|$)/, "{\"retcode\":0,\"info\":\"\",\"data\":[],\"ext\":{}}"],
-      [/^https?:\/\/bootrealtime\.uve\.weibo\.com\/v\d+\/ad\/realtime/, "{\"code\":4016}"],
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
     ];
     for (const [re, b] of LOCAL) if (re.test(url)) return echoLocal(b);
     return $done({});
   }
-  if (!$response || typeof $response.body !== "string" || $response.body.length < 2) {
+  if (
+    !$response ||
+    typeof $response.body !== "string" ||
+    $response.body.length < 2
+  ) {
     return $done({});
   }
   const rawBody = $response.body;
 
   // 0. 前置短路：首页左上角「超话」侧拉抽屉流直接返回空列表（与 Map Local 双保险，不影响正常进入具体超话）
-  if (url.includes("/2/statuses/container_timeline_topic") && url.includes("left_discovery")) {
+  if (
+    url.includes("/2/statuses/container_timeline_topic") &&
+    url.includes("left_discovery")
+  ) {
     return $done({ body: '{"items":[],"moreInfo":{"noMore":true}}' });
   }
 
-  const store = typeof $persistentStore !== "undefined" ? {
-      read: (k) => $persistentStore.read(k),
-      write: (v, k) => $persistentStore.write(v === "" || v == null ? null : String(v), k)
-    }
-    : typeof $prefs !== "undefined" ? {
-        read: (k) => $prefs.valueForKey(k),
-        write: (v, k) => (v === "" || v == null ? $prefs.removeValueForKey(k) : $prefs.setValueForKey(String(v), k))
-      } : null;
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
 
   // 1. 参数解析（前置轻量解析，兼容 Surge 字符串参数、Loon 对象参数、QX 本地存储及中英文键名）
   const args = {
-    hide_home_hot: 0, lock_hot_channels: "0", block_vote: 1,
-    single_col_hot: 0, clean_comment: 1, profile_grid: 8,
-    clean_profile: 1, clean_message: 1, clean_ai: 1, intl_msg_trends: 1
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
   };
   const ARG_MAP = {
-    "隐藏顶栏推荐": "hide_home_hot", hide_home_hot: "hide_home_hot",
-    "锁定推荐频道": "lock_hot_channels", lock_hot_channels: "lock_hot_channels",
-    "屏蔽投票微博": "block_vote", block_vote: "block_vote",
-    "热搜改单列": "single_col_hot", single_col_hot: "single_col_hot",
-    "精简评论区": "clean_comment", clean_comment: "clean_comment",
-    "我的页宫格": "profile_grid", profile_grid: "profile_grid",
-    "精简我的页": "clean_profile", "我的页模块": "clean_profile", clean_profile: "clean_profile", profile_cards: "clean_profile",
-    "精简消息页": "clean_message", "精简私信夹": "clean_message", clean_message: "clean_message",
-    "去除AI智搜": "clean_ai", clean_ai: "clean_ai",
-    "轻享消息动态": "intl_msg_trends", intl_msg_trends: "intl_msg_trends"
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
   };
   const GRID_LABELS = {
-    "保留两排8个图标": 8,
-    "仅留首排4个图标": 4
+    保留两排8个图标: 8,
+    仅留首排4个图标: 4,
   };
   const applyWbArg = (rawK, rawV) => {
     const mapped = ARG_MAP[rawK];
@@ -86,15 +164,24 @@
     }
     const v = String(rawV).trim();
     if (!v || v.startsWith("{{{")) return;
-    if (v === "true") { args[mapped] = 1; return; }
-    if (v === "false") { args[mapped] = 0; return; }
-    if (mapped === "profile_grid" && Object.prototype.hasOwnProperty.call(GRID_LABELS, v)) {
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
       args.profile_grid = GRID_LABELS[v];
       return;
     }
     const n = Number(v);
     if (mapped === "clean_profile") {
-      args.clean_profile = (v === "0" || n === 0) ? 0 : 1;
+      args.clean_profile = v === "0" || n === 0 ? 0 : 1;
     } else {
       args[mapped] = Number.isNaN(n) ? v : n;
     }
@@ -104,7 +191,9 @@
   } else {
     let argStr = typeof $argument === "string" ? $argument : "";
     if (!argStr && typeof $prefs !== "undefined") {
-      try { argStr = $prefs.valueForKey("WeiboPure_args") || ""; } catch (_) {}
+      try {
+        argStr = $prefs.valueForKey("WeiboPure_args") || "";
+      } catch (_) {}
     }
     const trimmed = argStr.trim();
     if (trimmed.startsWith("{") && trimmed.endsWith("}")) {
@@ -120,30 +209,51 @@
         if (eq <= 0) continue;
         let k = pair.slice(0, eq).trim();
         let v = pair.slice(eq + 1).trim();
-        try { k = decodeURIComponent(k); } catch (_) {}
-        try { v = decodeURIComponent(v); } catch (_) {}
+        try {
+          k = decodeURIComponent(k);
+        } catch (_) {}
+        try {
+          v = decodeURIComponent(v);
+        } catch (_) {}
         applyWbArg(k, v);
       }
     }
   }
 
   // 2. 灰度开关零 JSON.parse 热补丁（阻断首页左上角超话、card217 错过了热搜、视频半屏评论左下角 AI 智搜 p_mm_half_ai_search_ios 与动态底栏）
-  if (url.includes("/2/client/abserver_list") || url.includes("/2/client/get_grayfeature")) {
-    const baseRe = /("(?:p_checkin_\w+|p_video_(?:checkin|box|reward|redpacket|task)_\w+|p_ug_box_\w+|p_sg_(?:new_home_\w+|newhome_\w+|page_new_home_\w+|home_\w+|top_super_group_\w+|v_supergroup_\w+|left_discover\w*|topleft_guide_\w+|side_pub_module_\w+|ugc_dot_view_\w+|ugc_animate_dot_\w+|entrance_lottie_\w+|pop_guide_\w+|checkin_\w+|one_checkin_\w+|lucky_bag_\w+|fans_packet_\w+|fans_envelope_\w+|comment_luck_bag_\w+)|p_supergroup_newbar_\w+|p_ug_navlottery_\w+|p_ad_\w+|wb_ad_\w+|p_search_card217_\w*|p_card_217_\w*|p_search_hot_widget_alert_\w*|p_hot_search_title_audio_bubble|p_video_hot_search_card_\w+|p_video_comment_hot_search_\w+|p_wbl_half_comment_float_\w+|p_wbl_sg_comment_redpacket_\w+|p_feed_(?:content_supertopic_enable|super_topic_forward_title_enable|vip_like_anim_enable)|p_msg_(?:noticeflow_supertopic_enable|super_topic_tags_enable)|p_hot_channel_bubble_enable_d94|p_hot_channel_\w+|p_feed_hot_channel_\w+|p_discover_tab_lottie_a_enable|p_task_(?:rp|time_box)_\w+|p_ug_(?:rp|signin)_\w+|p_search_gold_broadcast\w*|p_sg_(?:page_like_guide_\w+|pagestreamlikeguide_\w+)|p_feed_(?:push_taskrewards_like_enable|attitude_bar_show_reward_enable|content_show_reward_guide_enable)|[^"]*(?:[rR]ed[pP]ack(?:et)?|red_packet)(?![^"]*(?:disable|fix))[^"]*)"\s*:\s*)(true|"true"|"True")/g;
+  if (
+    url.includes("/2/client/abserver_list") ||
+    url.includes("/2/client/get_grayfeature")
+  ) {
+    const baseRe =
+      /("(?:p_checkin_\w+|p_video_(?:checkin|box|reward|redpacket|task)_\w+|p_ug_box_\w+|p_sg_(?:new_home_\w+|newhome_\w+|page_new_home_\w+|home_\w+|top_super_group_\w+|v_supergroup_\w+|left_discover\w*|topleft_guide_\w+|side_pub_module_\w+|ugc_dot_view_\w+|ugc_animate_dot_\w+|entrance_lottie_\w+|pop_guide_\w+|checkin_\w+|one_checkin_\w+|lucky_bag_\w+|fans_packet_\w+|fans_envelope_\w+|comment_luck_bag_\w+)|p_supergroup_newbar_\w+|p_ug_navlottery_\w+|p_ad_\w+|wb_ad_\w+|p_search_card217_\w*|p_card_217_\w*|p_search_hot_widget_alert_\w*|p_hot_search_title_audio_bubble|p_video_hot_search_card_\w+|p_video_comment_hot_search_\w+|p_wbl_half_comment_float_\w+|p_wbl_sg_comment_redpacket_\w+|p_feed_(?:content_supertopic_enable|super_topic_forward_title_enable|vip_like_anim_enable)|p_msg_(?:noticeflow_supertopic_enable|super_topic_tags_enable)|p_hot_channel_bubble_enable_d94|p_hot_channel_\w+|p_feed_hot_channel_\w+|p_discover_tab_lottie_a_enable|p_task_(?:rp|time_box)_\w+|p_ug_(?:rp|signin)_\w+|p_search_gold_broadcast\w*|p_sg_(?:page_like_guide_\w+|pagestreamlikeguide_\w+)|p_feed_(?:push_taskrewards_like_enable|attitude_bar_show_reward_enable|content_show_reward_guide_enable)|[^"]*(?:[rR]ed[pP]ack(?:et)?|red_packet)(?![^"]*(?:disable|fix))[^"]*)"\s*:\s*)(true|"true"|"True")/g;
     let patched = rawBody
-      .replace(baseRe, (_, pfx, val) => pfx + (val.charAt(0) === '"' ? '"false"' : "false"))
+      .replace(
+        baseRe,
+        (_, pfx, val) => pfx + (val.charAt(0) === '"' ? '"false"' : "false"),
+      )
       .replace(/("p_sg_pagev2_c82_enable"\s*:\s*)"1"/g, '$1"0"')
       // v23：推送奖励弹层（点赞 / 评论后弹「完成点赞任务 获得 x 元」）。值是实验分组名（如 "g1"），清空即关
       .replace(/("p_push_layer_reward_enable"\s*:\s*)"[^"]+"/g, '$1""');
     if (args.block_vote && !args.clean_ai) {
-      patched = patched.replace(/("p_feed_ruibin_enable_ai_vote"\s*:\s*)(true|"true"|"True")/g, (_, pfx, val) => pfx + (val.charAt(0) === '"' ? '"false"' : "false"));
+      patched = patched.replace(
+        /("p_feed_ruibin_enable_ai_vote"\s*:\s*)(true|"true"|"True")/g,
+        (_, pfx, val) => pfx + (val.charAt(0) === '"' ? '"false"' : "false"),
+      );
     }
     if (args.clean_ai) {
-      const aiRe = /("(?:p_mm_half_ai_search_\w*|p_mm_chat_(?:log_)?ai_\w*|p_detail_dyna_\w*|p_ai_(?:anchor|bottom|comment|composer|image|preload|prload|search|share)\w*|p_aigc_\w*|p_sg_page_ai_\w*|p_feed_(?:detail_floating_ai_\w+|ai_\w+|detail_ai_\w+|detail_dyna_bottom_bar_\w+|footer_smart_search\w*|half_cmt_cp_ai_\w+|ruibin_enable_ai_vote)|p_enable_(?:ai_search_\w+|detail_dyna_btn_bar\w*|detail_page_dyna_btn_bar\w*)|p_msg_ai_\w*|p_search_(?:ai_\w+|footer_flota_\w+|result_ai_\w+)|p_searchall_half_zhisou|p_searchvc_add_ai_\w*|p_userinfo_ai\w*|p_video_ai_\w*|p_wbl_ai_\w*|wb_hot_ai_\w*)"\s*:\s*)(true|"true"|"True")/g;
-      patched = patched.replace(aiRe, (_, pfx, val) => pfx + (val.charAt(0) === '"' ? '"false"' : "false"));
+      const aiRe =
+        /("(?:p_mm_half_ai_search_\w*|p_mm_chat_(?:log_)?ai_\w*|p_detail_dyna_\w*|p_ai_(?:anchor|bottom|comment|composer|image|preload|prload|search|share)\w*|p_aigc_\w*|p_sg_page_ai_\w*|p_feed_(?:detail_floating_ai_\w+|ai_\w+|detail_ai_\w+|detail_dyna_bottom_bar_\w+|footer_smart_search\w*|half_cmt_cp_ai_\w+|ruibin_enable_ai_vote)|p_enable_(?:ai_search_\w+|detail_dyna_btn_bar\w*|detail_page_dyna_btn_bar\w*)|p_msg_ai_\w*|p_search_(?:ai_\w+|footer_flota_\w+|result_ai_\w+)|p_searchall_half_zhisou|p_searchvc_add_ai_\w*|p_userinfo_ai\w*|p_video_ai_\w*|p_wbl_ai_\w*|wb_hot_ai_\w*)"\s*:\s*)(true|"true"|"True")/g;
+      patched = patched.replace(
+        aiRe,
+        (_, pfx, val) => pfx + (val.charAt(0) === '"' ? '"false"' : "false"),
+      );
     }
     if (url.includes("/2/client/get_grayfeature")) {
-      patched = patched.replace(/("ab_version"\s*:\s*)(\d+)/, (_, pfx, num) => pfx + String(Number(num) + 8));
+      patched = patched.replace(
+        /("ab_version"\s*:\s*)(\d+)/,
+        (_, pfx, num) => pfx + String(Number(num) + 8),
+      );
     }
     return $done(patched === rawBody ? {} : { body: patched });
   }
@@ -157,13 +267,18 @@
       const o = JSON.parse(rawBody.slice(s, e + 1));
       if (!o || typeof o !== "object" || Array.isArray(o)) return $done({});
       Object.assign(o, {
-        needlocation: false, show_push_splash_ad: false,
-        background_delay_display_time: 31536000, lastAdShow_delay_display_time: 31536000,
-        realtime_ad_video_stall_time: 0, realtime_ad_timeout_duration: 0
+        needlocation: false,
+        show_push_splash_ad: false,
+        background_delay_display_time: 31536000,
+        lastAdShow_delay_display_time: 31536000,
+        realtime_ad_video_stall_time: 0,
+        realtime_ad_timeout_duration: 0,
       });
       if (Array.isArray(o.ads)) o.ads = [];
       if (o.cached_ad && Array.isArray(o.cached_ad.ads)) o.cached_ad.ads = [];
-      return $done({ body: JSON.stringify(o) + (/OK\s*$/.test(rawBody) ? "OK" : "") });
+      return $done({
+        body: JSON.stringify(o) + (/OK\s*$/.test(rawBody) ? "OK" : ""),
+      });
     } catch (_) {
       return $done({});
     }
@@ -187,22 +302,28 @@
     url.includes("c=weicoabroad") ||
     url.includes("Weibo_intl") ||
     url.includes("weibointl.") ||
-    /WeiboOverseas|Weibo_intl|Weibo(?:%20|\s)intl|com\.weibo\.international/i.test(String(reqUA));
+    /WeiboOverseas|Weibo_intl|Weibo(?:%20|\s)intl|com\.weibo\.international/i.test(
+      String(reqUA),
+    );
   if (
-    isIntl && (
-      (url.includes("/2/statuses/container_detail") && !url.includes("container_detail_")) ||
+    isIntl &&
+    ((url.includes("/2/statuses/container_detail") &&
+      !url.includes("container_detail_")) ||
       url.includes("/2/statuses/extend") ||
       url.includes("/2/statuses/show") ||
       url.includes("/2/statuses/longtext_show_batch") ||
-      url.includes("/2/profile/")
-    )
+      url.includes("/2/profile/"))
   ) {
     return $done({});
   }
 
   // 点赞接口零损耗快速放行：不含任务领金币/红包弹窗字段时 0ms 原样直通，绝不影响点赞落库与动效
   if (url.includes("/2/like/set_like")) {
-    if (!/(?:"(?:task|task_info|external_task|t_token|ug_info|ug_task|redpacket|red_packet|hongbao|float_info|incentive_info)"|"金币"|"领现金")/i.test(rawBody)) {
+    if (
+      !/(?:"(?:task|task_info|external_task|t_token|ug_info|ug_task|redpacket|red_packet|hongbao|float_info|incentive_info)"|"金币"|"领现金")/i.test(
+        rawBody,
+      )
+    ) {
       return $done({});
     }
   }
@@ -215,37 +336,120 @@
   }
   if (!obj || typeof obj !== "object") return $done({});
 
-  const COMMENT_AD_TYPES = new Set(["广告", "廣告", "相关内容", "推荐", "热推", "推薦", "荐读", "相关评论"]);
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
   const DISCOVER_DROP_CARDS = new Set([22, 118, 206, 217, 247, 249, 261, 291]);
-  const TOP4_GRID_IDS = new Set(["100505_-_album", "100505_-_like", "100505_-_watchhistory", "100505_-_draft"]);
+  const TOP4_GRID_IDS = new Set([
+    "100505_-_album",
+    "100505_-_like",
+    "100505_-_watchhistory",
+    "100505_-_draft",
+  ]);
   // 仅包含「更多功能」(mecard/revision) 内无法手动关闭的固定推广卡（凡 canEdit==="1" 的用户可自选模块一律保留）
   const PROFILE_NON_REMOVABLE_DROP = new Set([
-    "100505_-_labelcard", "100505_-_newusertask", "100505_-_adphoto", "100505_-_advideo",
-    "100505_-_hongbao2022", "100505_-_hongrenjie2022", "100505_-_weibonight2023",
-    "mine_attent_title", "100505_-_meattent_pic"
+    "100505_-_labelcard",
+    "100505_-_newusertask",
+    "100505_-_adphoto",
+    "100505_-_advideo",
+    "100505_-_hongbao2022",
+    "100505_-_hongrenjie2022",
+    "100505_-_weibonight2023",
+    "mine_attent_title",
+    "100505_-_meattent_pic",
   ]);
   const REMIND_JUNK_KEYS = [
-    "home_super_group", "supertopic_unread", "RedPackets", "qiandao", "daka", "sign_gift", "jifen",
-    "jieqian", "jieqian1", "jieqian2", "jieqian3", "licai", "licai1", "licai2", "licai3",
-    "xinyongka1", "xinyongka2", "xinyongka3", "jinrong1", "jinrong2", "jinrong3", "fafacredit",
-    "fenqi", "creditcard", "card_coupon", "card_privilegeone", "card_privilegetwo", "lucky_treasure",
-    "leguagua", "wccaipiao", "caipiao", "jingcai", "feed_remind_bubble", "thedot_test", "thedot_test02",
-    "featured_channel", "hot_channel", "hot_Rankinglist_icon"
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
   ];
   const MENU_DENY = new Set([
-    "creatortypeask", "creator_task", "mblog_menus_avatar_widget", "mblog_menus_card_bg",
-    "mblog_menus_custom", "mblog_menus_home", "mblog_menus_novelty", "mblog_menus_open_reward",
-    "mblog_menus_popularize", "mblog_menus_promote", "mblog_menus_video_feedback",
-    "mblog_menus_video_later", "vip_like_animation"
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
   ]);
   const DM_JUNK_NAMES = new Set([
-    "活动通知", "钱包通知", "热搜简报", "微博智搜", "创作者小助手", "上新通知",
-    "微博小秘书", "微博会员小秘书", "微博会员", "微博红包", "种草小星星",
-    "闪聊", "绿洲", "微博任务", "微博钱包", "超话小秘书"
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
   ]);
   const DM_JUNK_UIDS = new Set([
-    "1642909335", "4771252927990411", "4773092491265397", "5032082252763255", "7892270010",
-    "4773091677573953", "4891891982403966", "5743923782", "2715025067", "5136362277", "6571964646"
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
   ]);
 
   const del = (o, keys) => {
@@ -267,7 +471,8 @@
 
   // v21：消息页「动态」里官方号推的领奖励 / 领红包通知（如「微博任务」：你完成了一项任务，快去领取奖励）
   const TASK_MSG_UIDS = new Set(["6336710565"]);
-  const TASK_MSG_TITLE_RE = /完成了?(?:一项|\d+项)?任务|领取奖励|领(?:取)?红包|领现金|抽红包|赢红包|红包到账|任务中心/;
+  const TASK_MSG_TITLE_RE =
+    /完成了?(?:一项|\d+项)?任务|领取奖励|领(?:取)?红包|领现金|抽红包|赢红包|红包到账|任务中心/;
   const isTaskMsg = (msg) => {
     const card = msg && msg.msg_card;
     const title = card && card.title;
@@ -279,21 +484,35 @@
 
   // v21：任务中心签到页弹窗（字段名取自任务中心网页代码），只删弹窗，签到、任务、积分与提现数据全部保留
   const TASK_CENTER_LAYERS = [
-    "activityLayer", "business_layer", "newback_popup", "newback_layer", "newback_redpacket_layer",
-    "channel_redpacket_layer", "windfall_layer", "guest_withdraw_layer"
+    "activityLayer",
+    "business_layer",
+    "newback_popup",
+    "newback_layer",
+    "newback_redpacket_layer",
+    "channel_redpacket_layer",
+    "windfall_layer",
+    "guest_withdraw_layer",
   ];
 
   try {
-    if (/^https?:\/\/m\.weibo\.cn\/c\/checkin\/ug\/v2\/signin\/signin/.test(url)) {
-      if (obj.data && typeof obj.data === "object" && !Array.isArray(obj.data)) del(obj.data, TASK_CENTER_LAYERS);
+    if (
+      /^https?:\/\/m\.weibo\.cn\/c\/checkin\/ug\/v2\/signin\/signin/.test(url)
+    ) {
+      if (obj.data && typeof obj.data === "object" && !Array.isArray(obj.data))
+        del(obj.data, TASK_CENTER_LAYERS);
       return finish();
     }
 
     // 4. 开屏预载清理
-    if (url.includes("/ad/preload") || url.includes("/wbapplua/wbpullad.lua") || url.includes("/preload/get_ad")) {
+    if (
+      url.includes("/ad/preload") ||
+      url.includes("/wbapplua/wbpullad.lua") ||
+      url.includes("/preload/get_ad")
+    ) {
       if (Array.isArray(obj.ads)) obj.ads = [];
       if (obj.ads && Array.isArray(obj.ads.creatives)) obj.ads.creatives = [];
-      if (obj.cached_ad && Array.isArray(obj.cached_ad.ads)) obj.cached_ad.ads = [];
+      if (obj.cached_ad && Array.isArray(obj.cached_ad.ads))
+        obj.cached_ad.ads = [];
       obj.last_ad_show_interval = 31536000;
       if ("background_interval" in obj) obj.background_interval = 31536000;
       if ("realtime_api_timeout" in obj) obj.realtime_api_timeout = 0;
@@ -306,7 +525,11 @@
     if (url.includes("dp.im.weibo.cn/entrance")) {
       if (args.clean_message) {
         obj.enable_lucky_bag = 0;
-        del(obj.ext, ["discovery_group_scheme", "goldfans_scheme", "goldfans_icon_url"]);
+        del(obj.ext, [
+          "discovery_group_scheme",
+          "goldfans_scheme",
+          "goldfans_icon_url",
+        ]);
         if (obj.multilingualism) obj.multilingualism.discovery_group_label = "";
       }
       if (args.clean_ai) {
@@ -325,7 +548,8 @@
     // 7. 桌面图标/个性挂件/底栏浅色皮肤解锁与客户端来源推广条清理
     if (url.includes("/aj/appicon/")) {
       if (obj.data && Array.isArray(obj.data.list)) {
-        for (const item of obj.data.list) if (item && item.cardType) item.cardType = 2;
+        for (const item of obj.data.list)
+          if (item && item.cardType) item.cardType = 2;
       }
       return finish();
     }
@@ -353,7 +577,13 @@
     // 8. 登录、启动中断配置、全局激活与红点
     if (url.includes("/2/account/login")) {
       if (isIntl && obj.user && typeof obj.user === "object") {
-        Object.assign(obj.user, { mbtype: 12, mbrank: 7, member_type: 1, svip: 1, vvip: 1 });
+        Object.assign(obj.user, {
+          mbtype: 12,
+          mbrank: 7,
+          member_type: 1,
+          svip: 1,
+          vvip: 1,
+        });
         del(obj.user, ["icons", "avatargj_id", "avatar_extend_info", "cardid"]);
       }
       obj.interceptad_type = "";
@@ -367,24 +597,52 @@
 
     if (url.includes("/2/push/active")) {
       del(obj, [
-        "compose_add_guide", "floating_windows_force_show", "interceptad", "interceptad_cardlist",
-        "loginconfig", "profile_lotties", "ug_red_paper", "weibo_pic_banner", "pic_viewer_banner",
-        "surprise_config", "appointment_info", "vchannel_benefits", "free_traffic_config",
-        "evaluation_composer_data", "recom_interest_content"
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
       ]);
       Object.assign(obj, {
-        home_function: 0, sg_show_type: false, home_leftbar_icon: "",
+        home_function: 0,
+        sg_show_type: false,
+        home_leftbar_icon: "",
         navigate_extend: { navigate_type: 0, navigate_scheme: "" },
-        disable_floating_window: "1", floating_window_for_live_streaming: false,
-        floating_window_show_interval: 31536000, floating_windows: [],
-        feed_bubbles: { is_show: "0", show_times: [] }, video_edit_button_list: [],
-        check_clipboard_switch: 0, open_check_passcode: "0", passcode_rules: [],
+        disable_floating_window: "1",
+        floating_window_for_live_streaming: false,
+        floating_window_show_interval: 31536000,
+        floating_windows: [],
+        feed_bubbles: { is_show: "0", show_times: [] },
+        video_edit_button_list: [],
+        check_clipboard_switch: 0,
+        open_check_passcode: "0",
+        passcode_rules: [],
         forbid_open_spotlight: 1,
         feed_redpacket: {
-          type: "0", icon: "", icon_reverse: "", pre_icon: "", pre_icon_reverse: "", finish_icon: "",
-          scheme: "", pre_scheme: "", guide: "", ext: "",
-          interval: "31536000", starttime: "2208960000", endtime: "2209046399"
-        }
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
       });
       if (obj.refresh_config) delete obj.refresh_config.groups_interval;
       obj.hot_group_update_time_interval = "525600";
@@ -394,9 +652,15 @@
       }
       del(obj, ["checkin_popup", "video_redpacket", "task_popup"]);
       del(obj, ["hot_channel", "operate_channel", "force_channel"]);
-      if (typeof obj.abtest_version_number === "number") obj.abtest_version_number += 8;
-      if (typeof obj.abserver_version === "string" && obj.abserver_version && !obj.abserver_version.endsWith("_wp8")) {
-        obj.abserver_version = obj.abserver_version.replace(/_wp\d+$/, "") + "_wp8";
+      if (typeof obj.abtest_version_number === "number")
+        obj.abtest_version_number += 8;
+      if (
+        typeof obj.abserver_version === "string" &&
+        obj.abserver_version &&
+        !obj.abserver_version.endsWith("_wp8")
+      ) {
+        obj.abserver_version =
+          obj.abserver_version.replace(/_wp\d+$/, "") + "_wp8";
       }
       if (args.clean_ai) obj.ai_preload_config = {};
       if (args.clean_message) delete obj.groupscheme;
@@ -404,8 +668,13 @@
         obj.remind_list.cards = obj.remind_list.cards.filter((c) => {
           if (!c || c.id === "supertopic_unread") return false;
           if (args.clean_message && c.id === "message") c.childnode = [];
-          if (c.id === "public_function_entrance" && Array.isArray(c.childnode)) {
-            c.childnode = c.childnode.filter((sub) => sub && sub.id !== "home_super_group");
+          if (
+            c.id === "public_function_entrance" &&
+            Array.isArray(c.childnode)
+          ) {
+            c.childnode = c.childnode.filter(
+              (sub) => sub && sub.id !== "home_super_group",
+            );
           }
           return true;
         });
@@ -419,10 +688,12 @@
       obj.is_show_hot_dot = 0;
       obj.status_hot = 0;
       obj.status_hot_home = 0;
-      if (obj.ext) for (const k of REMIND_JUNK_KEYS) if (k in obj.ext) obj.ext[k] = 0;
+      if (obj.ext)
+        for (const k of REMIND_JUNK_KEYS) if (k in obj.ext) obj.ext[k] = 0;
       if (obj.ext_new) {
         for (const k of REMIND_JUNK_KEYS) {
-          if (obj.ext_new[k] && typeof obj.ext_new[k] === "object") obj.ext_new[k] = { count: 0 };
+          if (obj.ext_new[k] && typeof obj.ext_new[k] === "object")
+            obj.ext_new[k] = { count: 0 };
         }
       }
       return finish();
@@ -430,9 +701,22 @@
 
     if (url.includes("/2/like/set_like")) {
       del(obj, [
-        "task", "task_info", "external_task", "ug_info", "ug_task", "ug_red_paper",
-        "redpacket", "red_packet", "hongbao", "reward_info", "float_info",
-        "toast", "popup", "dialog", "alert", "incentive_info"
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
       ]);
       if (obj.status && typeof obj.status === "object") cleanMblog(obj.status);
       return finish();
@@ -444,16 +728,38 @@
       obj.show_time = 0;
       obj.msg = "";
       obj.data = {};
-      del(obj, ["popup", "popup_new", "popup_202512", "button", "reward", "task"]);
+      del(obj, [
+        "popup",
+        "popup_new",
+        "popup_202512",
+        "button",
+        "reward",
+        "task",
+      ]);
       return finish();
     }
 
     if (url.includes("/2/client/publisher_list")) {
-      const keepNames = new Set(["写微博", "图片", "相册", "视频", "拍摄", "图片/视频", "长文", "文章", "头条文章"]);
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
       const allowedIds = new Set();
       if (Array.isArray(obj.elements)) {
         obj.elements = obj.elements.filter((el) => {
-          if (!el || !keepNames.has(el.app_name) || String(el.scheme || "").includes("content=#")) return false;
+          if (
+            !el ||
+            !keepNames.has(el.app_name) ||
+            String(el.scheme || "").includes("content=#")
+          )
+            return false;
           if (el.id) allowedIds.add(String(el.id));
           return true;
         });
@@ -461,7 +767,9 @@
       if (obj.config && allowedIds.size > 0) {
         for (const cfg of Object.values(obj.config)) {
           if (cfg && Array.isArray(cfg.element_ids)) {
-            cfg.element_ids = cfg.element_ids.filter((id) => allowedIds.has(String(id)));
+            cfg.element_ids = cfg.element_ids.filter((id) =>
+              allowedIds.has(String(id)),
+            );
           }
         }
       }
@@ -470,7 +778,13 @@
     }
 
     if (url.includes("/2/video/remind_info")) {
-      Object.assign(obj, { bubble_dismiss_time: 0, exist_remind: false, image_dismiss_time: 0, image: "", tips: "" });
+      Object.assign(obj, {
+        bubble_dismiss_time: 0,
+        exist_remind: false,
+        image_dismiss_time: 0,
+        image: "",
+        tips: "",
+      });
       return finish();
     }
 
@@ -482,22 +796,32 @@
         if (Array.isArray(obj.pageDatas)) {
           obj.pageDatas = obj.pageDatas.filter((item) => {
             if (!item || item.pageDataType === "homeExtend") return false;
-            const isHomeHot = item.pageDataType === "homeHot" || item.pageId === "homeHot";
+            const isHomeHot =
+              item.pageDataType === "homeHot" || item.pageId === "homeHot";
             if (!isIntl && args.hide_home_hot && isHomeHot) {
               return false;
             }
             if (isHomeHot) {
-              del(item, ["operateCategory", "insertDatas", "recommendCategory", "guide", "bubble", "tips"]);
+              del(item, [
+                "operateCategory",
+                "insertDatas",
+                "recommendCategory",
+                "guide",
+                "bubble",
+                "tips",
+              ]);
               if (item.myCategory && Array.isArray(item.myCategory.pageDatas)) {
-                const optDatas = (item.optionCategory && Array.isArray(item.optionCategory.pageDatas))
-                  ? item.optionCategory.pageDatas
-                  : [];
+                const optDatas =
+                  item.optionCategory &&
+                  Array.isArray(item.optionCategory.pageDatas)
+                    ? item.optionCategory.pageDatas
+                    : [];
                 item.myCategory.pageDatas = lockHotChannelArray(
                   item.myCategory.pageDatas,
                   optDatas,
                   lockedHotTitles,
                   isIntl,
-                  true
+                  true,
                 );
               }
             }
@@ -513,7 +837,10 @@
             if (!grp) continue;
             if (grp.title === "我的频道" && Array.isArray(grp.group)) {
               myHotGrp = grp;
-            } else if ((grp.title === "频道推荐" || grp.title === "全部频道") && Array.isArray(grp.group)) {
+            } else if (
+              (grp.title === "频道推荐" || grp.title === "全部频道") &&
+              Array.isArray(grp.group)
+            ) {
               optHotGrp = grp;
             }
           }
@@ -524,7 +851,7 @@
               optHotGrp ? optHotGrp.group : [],
               lockedHotTitles,
               isIntl,
-              false
+              false,
             );
             if (lockedHotTitles.length > 0 || nextHot.length !== origHotLen) {
               myHotGrp.group = nextHot;
@@ -546,12 +873,20 @@
     }
 
     if (
-      (url.includes("/2/statuses/container_detail") && !url.includes("container_detail_")) ||
+      (url.includes("/2/statuses/container_detail") &&
+        !url.includes("container_detail_")) ||
       url.includes("/2/video/comment_half_screen")
     ) {
-      if (obj.pageHeader && obj.pageHeader.data && Array.isArray(obj.pageHeader.data.items)) {
+      if (
+        obj.pageHeader &&
+        obj.pageHeader.data &&
+        Array.isArray(obj.pageHeader.data.items)
+      ) {
         obj.pageHeader.data.items = obj.pageHeader.data.items.filter(
-          (i) => i && ((i.category === "detail" && i.type === "status") || (i.category === "cell" && i.type === "span"))
+          (i) =>
+            i &&
+            ((i.category === "detail" && i.type === "status") ||
+              (i.category === "cell" && i.type === "span")),
         );
       }
       if (args.clean_ai) {
@@ -572,10 +907,28 @@
         if (obj.detailInfo.status) cleanMblog(obj.detailInfo.status);
         if (obj.detailInfo.extend) cleanDetailExtend(obj.detailInfo.extend);
       }
-      if (obj.loadedInfo && obj.loadedInfo.serviceMap && obj.loadedInfo.serviceMap.shareData) {
-        Object.assign(obj.loadedInfo.serviceMap.shareData, { rp_share_tip: "", rp_alert_scheme: "", rp_passcode: "" });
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
       }
-      del(obj, ["popup", "popup_new", "popup_202512", "redpacket", "red_packet", "hongbao", "reward_info", "task", "task_info"]);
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
       return finish();
     }
 
@@ -591,18 +944,44 @@
       return finish();
     }
 
-    if (url.includes("/2/statuses/container_detail_comment") || url.includes("/2/statuses/container_detail_mix")) {
+    if (
+      url.includes("/2/statuses/container_detail_comment") ||
+      url.includes("/2/statuses/container_detail_mix")
+    ) {
       delete obj.tip_msg;
-      if (obj.pageHeader && obj.pageHeader.data && Array.isArray(obj.pageHeader.data.items)) {
-        obj.pageHeader.data.items = obj.pageHeader.data.items.filter((i) => i && i.category === "detail");
+      if (
+        obj.pageHeader &&
+        obj.pageHeader.data &&
+        Array.isArray(obj.pageHeader.data.items)
+      ) {
+        obj.pageHeader.data.items = obj.pageHeader.data.items.filter(
+          (i) => i && i.category === "detail",
+        );
       }
       if (Array.isArray(obj.items)) {
         obj.items = obj.items.filter((item) => {
-          if (!item || item.type === "trend" || item.commentAdType || item.type === "comment_header_tip") return false;
-          if (item.category === "card" || item.category === "wboxcard" || item.category === "group") return false;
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
           const d = item.data;
           if (d) {
-            if (!shouldKeepComment(d) || COMMENT_AD_TYPES.has(d.adType || "") || d.card_type === 6 || d.card_type === 236) return false;
+            if (
+              !shouldKeepComment(d) ||
+              COMMENT_AD_TYPES.has(d.adType || "") ||
+              d.card_type === 6 ||
+              d.card_type === 236
+            )
+              return false;
             if (!isIntl) cleanCommentItem(d);
           }
           return true;
@@ -613,18 +992,31 @@
 
     if (url.includes("/2/statuses/container_detail_forward")) {
       if (Array.isArray(obj.items)) {
-        obj.items = obj.items.filter((item) => item && item.type === "forward" && !isAd(item.data));
-        if (!isIntl) for (const item of obj.items) if (item.data) cleanMblog(item.data);
+        obj.items = obj.items.filter(
+          (item) => item && item.type === "forward" && !isAd(item.data),
+        );
+        if (!isIntl)
+          for (const item of obj.items) if (item.data) cleanMblog(item.data);
       }
       return finish();
     }
 
-    if (url.includes("/2/comments/build_comments") || url.includes("/2/comments/mix_comments")) {
+    if (
+      url.includes("/2/comments/build_comments") ||
+      url.includes("/2/comments/mix_comments")
+    ) {
       let changed = !isIntl;
       if (Array.isArray(obj.datas)) {
         const origLen = obj.datas.length;
         obj.datas = obj.datas.filter((item) => {
-          if (!item || COMMENT_AD_TYPES.has(item.adType || "") || item.type === 6 || item.type === 15 || item.type === 41) return false;
+          if (
+            !item ||
+            COMMENT_AD_TYPES.has(item.adType || "") ||
+            item.type === 6 ||
+            item.type === 15 ||
+            item.type === 41
+          )
+            return false;
           const d = item.data;
           if (d && d.ad_from_comment) return false;
           if (!shouldKeepComment(d)) return false;
@@ -643,7 +1035,8 @@
         if (obj.root_comments.length !== origLen) changed = true;
       }
       if (!isIntl) {
-        if (Array.isArray(obj.comments)) for (const item of obj.comments) cleanCommentItem(item);
+        if (Array.isArray(obj.comments))
+          for (const item of obj.comments) cleanCommentItem(item);
         if (obj.rootComment) cleanCommentItem(obj.rootComment);
         if (obj.status) cleanMblog(obj.status);
       }
@@ -673,11 +1066,31 @@
             if (!isIntl) cleanMblog(c.mblog);
             return true;
           }
-          if (c.itemid === "bottom_mix_activity" || (c.top && c.top.title === "正在活跃") || (c.card_type === 200 && c.group)) return false;
+          if (
+            c.itemid === "bottom_mix_activity" ||
+            (c.top && c.top.title === "正在活跃") ||
+            (c.card_type === 200 && c.group)
+          )
+            return false;
           if (Array.isArray(c.card_group) && c.card_group.length > 0) {
-            const firstId = String((c.card_group[0] && c.card_group[0].itemid) || "");
-            if (["guess_like_title", "cats_top_title", "chaohua_home_readpost_samecity_title"].includes(firstId)) return false;
-            c.card_group = c.card_group.filter((n) => n && !["chaohua_discovery_banner_1", "bottom_mix_activity"].includes(String(n.itemid || "")));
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
           }
           return true;
         });
@@ -687,17 +1100,26 @@
 
     if (url.includes("/2/statuses/container_timeline_topic")) {
       if (obj.loadedInfo) delete obj.loadedInfo.headers;
-      if (obj.header && obj.header.data) delete obj.header.data.follow_guide_info;
+      if (obj.header && obj.header.data)
+        delete obj.header.data.follow_guide_info;
       if (Array.isArray(obj.items)) {
         obj.items = obj.items.filter((item) => {
           if (!item || shouldDropMblog(item.data)) return false;
-          if (item.category === "feed" && item.data && !isIntl) cleanMblog(item.data);
+          if (item.category === "feed" && item.data && !isIntl)
+            cleanMblog(item.data);
           if (item.category === "group" && Array.isArray(item.items)) {
             item.items = item.items.filter((sub) => {
               const sd = (sub && sub.data) || {};
               const sid = String(sd.itemid || "");
-              const aid = String((sub && sub.itemExt && sub.itemExt.anchorId) || "");
-              if (shouldDropMblog(sd) || sid.includes("banner") || aid === "chaohua_discovery_banner_1") return false;
+              const aid = String(
+                (sub && sub.itemExt && sub.itemExt.anchorId) || "",
+              );
+              if (
+                shouldDropMblog(sd) ||
+                sid.includes("banner") ||
+                aid === "chaohua_discovery_banner_1"
+              )
+                return false;
               if (sub.category === "feed" && !isIntl) cleanMblog(sd);
               return true;
             });
@@ -727,7 +1149,11 @@
           const src = item.data || item.status;
           if (!src || shouldDropMblog(src)) return false;
           const tText = src.title && src.title.text;
-          if (typeof tText === "string" && /(?:的人也关注|你可能感兴趣|热推)/.test(tText)) return false;
+          if (
+            typeof tText === "string" &&
+            /(?:的人也关注|你可能感兴趣|热推)/.test(tText)
+          )
+            return false;
           if (!isIntl) cleanMblog(src);
           return true;
         });
@@ -754,8 +1180,19 @@
           if (item.category === "feed") {
             const src = item.data || item.status;
             if (!src || shouldDropMblog(src)) continue;
-            if (src.title && typeof src.title.text === "string" && /(?:为你推荐|热推)/.test(src.title.text)) continue;
-            if (!isIntl && src.user && src.user.following === false && !src.retweeted_status) continue;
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
             if (!isIntl) cleanMblog(src);
             out.push(item);
           } else if (item.category === "feedBiz") {
@@ -787,35 +1224,52 @@
         delete obj.header.insert_data;
         if (obj.header.data) {
           cleanDiscoverHeaderInfo(obj.header.data.loadedInfo);
-          if (Array.isArray(obj.header.data.items)) obj.header.data.items = filterDiscoverItems(obj.header.data.items);
+          if (Array.isArray(obj.header.data.items))
+            obj.header.data.items = filterDiscoverItems(obj.header.data.items);
         }
       }
       if (obj.channelInfo && Array.isArray(obj.channelInfo.channels)) {
         obj.channelInfo.channels = obj.channelInfo.channels.filter(
-          (ch) => ch && ch.key !== "star_product_channel" && ch.title !== "星品"
+          (ch) =>
+            ch && ch.key !== "star_product_channel" && ch.title !== "星品",
         );
         for (const ch of obj.channelInfo.channels) {
           if (ch.params && typeof ch.params === "object") {
             Object.assign(ch.params, {
-              hotSearchPushCard: 0, squaretab_advideo_enable: 0, channel_bigday: 0,
-              is_bigday_info: 0, square_bigday_enable: 0, square_new_bigday_enable: 0
+              hotSearchPushCard: 0,
+              squaretab_advideo_enable: 0,
+              channel_bigday: 0,
+              is_bigday_info: 0,
+              square_bigday_enable: 0,
+              square_new_bigday_enable: 0,
             });
           }
-          if (ch.titleInfo && ch.titleInfo.style) delete ch.titleInfo.style.iconUrl;
+          if (ch.titleInfo && ch.titleInfo.style)
+            delete ch.titleInfo.style.iconUrl;
           if (ch.payload) {
             cleanDiscoverHeaderInfo(ch.payload.loadedInfo);
-            if (ch.payload.moreInfo && ch.payload.moreInfo.params) ch.payload.moreInfo.params.hot_feed_push = 0;
-            if (Array.isArray(ch.payload.items)) ch.payload.items = filterDiscoverItems(ch.payload.items);
+            if (ch.payload.moreInfo && ch.payload.moreInfo.params)
+              ch.payload.moreInfo.params.hot_feed_push = 0;
+            if (Array.isArray(ch.payload.items))
+              ch.payload.items = filterDiscoverItems(ch.payload.items);
           }
         }
       }
       return finish();
     }
 
-    if (url.includes("/2/search/container_discover") || url.includes("/2/search/container_timeline")) {
+    if (
+      url.includes("/2/search/container_discover") ||
+      url.includes("/2/search/container_timeline")
+    ) {
       cleanDiscoverHeaderInfo(obj.loadedInfo);
-      if (obj.moreInfo && obj.moreInfo.params) obj.moreInfo.params.hot_feed_push = 0;
-      if (obj.header && obj.header.data && Array.isArray(obj.header.data.items)) {
+      if (obj.moreInfo && obj.moreInfo.params)
+        obj.moreInfo.params.hot_feed_push = 0;
+      if (
+        obj.header &&
+        obj.header.data &&
+        Array.isArray(obj.header.data.items)
+      ) {
         obj.header.data.items = filterDiscoverItems(obj.header.data.items);
       }
       if (Array.isArray(obj.items)) obj.items = filterDiscoverItems(obj.items);
@@ -823,13 +1277,22 @@
     }
 
     if (url.includes("/2/searchall")) {
-      if (obj.header && obj.header.data) del(obj.header.data, ["bg_img", "background_scheme", "background_url"]);
-      if (obj.loadedInfo && obj.loadedInfo.serviceMap) delete obj.loadedInfo.serviceMap.layer;
+      if (obj.header && obj.header.data)
+        del(obj.header.data, ["bg_img", "background_scheme", "background_url"]);
+      if (obj.loadedInfo && obj.loadedInfo.serviceMap)
+        delete obj.loadedInfo.serviceMap.layer;
       if (obj.footer && obj.footer.data) {
-        del(obj.footer.data, ["bg_lottie", "bg_lottie_dark", "discuss_avatars"]);
+        del(obj.footer.data, [
+          "bg_lottie",
+          "bg_lottie_dark",
+          "discuss_avatars",
+        ]);
         if (Array.isArray(obj.footer.data.menus) && args.clean_ai) {
           obj.footer.data.menus = obj.footer.data.menus.filter(
-            (m) => m && !/\d+_ai\./.test(m.pic || "") && m.button_style !== "search_expand"
+            (m) =>
+              m &&
+              !/\d+_ai\./.test(m.pic || "") &&
+              m.button_style !== "search_expand",
           );
         }
       }
@@ -847,19 +1310,36 @@
       return finish();
     }
 
-    if (url.includes("/2/flowpage") || url.includes("/2/0flowpage") || url.includes("/cardlist") || url.includes("/2/page")) {
+    if (
+      url.includes("/2/flowpage") ||
+      url.includes("/2/0flowpage") ||
+      url.includes("/cardlist") ||
+      url.includes("/2/page")
+    ) {
       cleanCardlistAdOnly(obj);
       if (Array.isArray(obj.items)) obj.items = filterDiscoverItems(obj.items);
       return finish();
     }
 
-    if (url.includes("/2/container/asyn") || url.includes("/2/container/get_item")) {
-      if (obj.card_type_name === "超话里的好友" || /infeed_may_interest_in|infeed_friends_recommend/.test(obj.itemid || "")) {
+    if (
+      url.includes("/2/container/asyn") ||
+      url.includes("/2/container/get_item")
+    ) {
+      if (
+        obj.card_type_name === "超话里的好友" ||
+        /infeed_may_interest_in|infeed_friends_recommend/.test(obj.itemid || "")
+      ) {
         obj.card_group = [];
       }
       if (Array.isArray(obj.items)) {
         obj.items = obj.items.filter((item) => {
-          if (!item || item.itemId === null || /infeed_may_interest_in/.test(item.itemId || "") || shouldDropMblog(item.data)) return false;
+          if (
+            !item ||
+            item.itemId === null ||
+            /infeed_may_interest_in/.test(item.itemId || "") ||
+            shouldDropMblog(item.data)
+          )
+            return false;
           if (item.data && !isIntl) cleanMblog(item.data);
           return true;
         });
@@ -874,26 +1354,59 @@
         for (const entry of Object.values(obj.pageTitle.data.infos)) {
           if (entry && Array.isArray(entry.button_configs_right)) {
             entry.button_configs_right = entry.button_configs_right.filter(
-              (btn) => btn && btn.mold !== 10 && !String(btn.scheme || "").includes("videoHome")
+              (btn) =>
+                btn &&
+                btn.mold !== 10 &&
+                !String(btn.scheme || "").includes("videoHome"),
             );
           }
         }
       }
       if (obj.channelInfo && Array.isArray(obj.channelInfo.channels)) {
         obj.channelInfo.channels = obj.channelInfo.channels.filter(
-          (c) => c && !String(c.apiPath || "").includes("podcast") && c.title !== "短剧"
+          (c) =>
+            c &&
+            !String(c.apiPath || "").includes("podcast") &&
+            c.title !== "短剧",
         );
       }
       return finish();
     }
 
     if (url.includes("/2/video/detail_frame")) {
-      if (obj.loadedInfo) del(obj.loadedInfo, ["redPacketInfo", "task_info", "reward_info", "popup"]);
-      del(obj, ["redPacketInfo", "redpacket", "red_packet", "hongbao", "task", "task_info", "reward_info", "popup", "popup_new", "popup_202512", "float_info", "incentive_info"]);
-      if (obj.pageTitle && obj.pageTitle.data && Array.isArray(obj.pageTitle.data.rightButtons)) {
-        obj.pageTitle.data.rightButtons = obj.pageTitle.data.rightButtons.filter(
-          (btn) => btn && btn.mold !== 10 && !String(btn.scheme || "").includes("videoHome")
-        );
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
       }
       return finish();
     }
@@ -907,10 +1420,31 @@
       url.includes("/2/video/tiny_stream_video_list") ||
       url.includes("/2/statuses/video_mixtimeline")
     ) {
-      if (obj.loadedInfo) del(obj.loadedInfo, ["headers", "redPacketInfo", "task_info", "reward_info", "popup"]);
-      del(obj, ["redPacketInfo", "redpacket", "red_packet", "hongbao", "task", "task_info", "reward_info", "popup", "popup_new", "popup_202512", "float_info", "incentive_info"]);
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
       if (Array.isArray(obj.items)) obj.items = filterFeedArray(obj.items);
-      if (Array.isArray(obj.statuses)) obj.statuses = filterFeedArray(obj.statuses);
+      if (Array.isArray(obj.statuses))
+        obj.statuses = filterFeedArray(obj.statuses);
       if (Array.isArray(obj.cards)) cleanCardlistAdOnly(obj);
       return finish();
     }
@@ -922,9 +1456,11 @@
     }
 
     if (url.includes("/2/profile/userinfo")) {
-      if (obj.header && obj.header.data && obj.header.data.userInfo) delete obj.header.data.userInfo.avatar_extend_info;
+      if (obj.header && obj.header.data && obj.header.data.userInfo)
+        delete obj.header.data.userInfo.avatar_extend_info;
       if (obj.profileSkin) delete obj.profileSkin.data;
-      if (obj.footer && obj.footer.data) cleanToolbarMenus(obj.footer.data.toolbar_menus_new);
+      if (obj.footer && obj.footer.data)
+        cleanToolbarMenus(obj.footer.data.toolbar_menus_new);
       return finish();
     }
 
@@ -935,8 +1471,18 @@
         for (const item of obj.items) {
           if (!item) continue;
           if (item.category === "group") {
-            if ((item.itemId || "").includes("INTEREST_PEOPLE") || item.profile_type_id === "weibo_cardpics") continue;
-            if (item.items && item.items[0] && item.items[0].data && item.items[0].data.desc === "可能感兴趣的人") continue;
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
             if (Array.isArray(item.items)) {
               item.items = item.items.filter((sub) => {
                 if (!sub) return false;
@@ -981,7 +1527,8 @@
           if (!usr) return true;
           const name = String(usr.name || usr.screen_name || "");
           const uid = String(usr.idstr || usr.id || "");
-          if (args.clean_message) return !DM_JUNK_NAMES.has(name) && !DM_JUNK_UIDS.has(uid);
+          if (args.clean_message)
+            return !DM_JUNK_NAMES.has(name) && !DM_JUNK_UIDS.has(uid);
           return name !== "活动通知" && name !== "闪聊";
         });
       }
@@ -990,7 +1537,10 @@
 
     if (url.includes("/2/messageflow/notice")) {
       if (Array.isArray(obj.messages)) {
-        obj.messages = obj.messages.filter((msg) => msg && !(msg.msg_card && msg.msg_card.ad_tag) && !isTaskMsg(msg));
+        obj.messages = obj.messages.filter(
+          (msg) =>
+            msg && !(msg.msg_card && msg.msg_card.ad_tag) && !isTaskMsg(msg),
+        );
       }
       return finish();
     }
@@ -1015,12 +1565,25 @@
       const canEdit = String(item.canEdit || "");
 
       if (iid === "profileme_mine") {
-        del(item.header, cleanProfile ? ["vipView", "vipCenter", "vipIcon", "social_status"] : ["vipView", "vipCenter", "vipIcon"]);
+        del(
+          item.header,
+          cleanProfile
+            ? ["vipView", "vipCenter", "vipIcon", "social_status"]
+            : ["vipView", "vipCenter", "vipIcon"],
+        );
         if (Array.isArray(item.items)) {
           for (const d of item.items) {
-            const m0 = d && d.itemId === "mainnums_friends" && d.click && Array.isArray(d.click.modules) && d.click.modules[0];
+            const m0 =
+              d &&
+              d.itemId === "mainnums_friends" &&
+              d.click &&
+              Array.isArray(d.click.modules) &&
+              d.click.modules[0];
             if (m0 && typeof m0.scheme === "string") {
-              m0.scheme = m0.scheme.replace("231093_-_selfrecomm", "231093_-_selffollowed");
+              m0.scheme = m0.scheme.replace(
+                "231093_-_selfrecomm",
+                "231093_-_selffollowed",
+              );
             }
           }
         }
@@ -1030,8 +1593,12 @@
 
       if (iid === "100505_-_top8") {
         if (Array.isArray(item.items)) {
-          if (gridLimit === 4) item.items = item.items.filter((sub) => sub && TOP4_GRID_IDS.has(sub.itemId));
-          if (cleanProfile) for (const sub of item.items) if (sub && sub.dot) delete sub.dot;
+          if (gridLimit === 4)
+            item.items = item.items.filter(
+              (sub) => sub && TOP4_GRID_IDS.has(sub.itemId),
+            );
+          if (cleanProfile)
+            for (const sub of item.items) if (sub && sub.dot) delete sub.dot;
         }
         out.push(item);
         continue;
@@ -1048,11 +1615,10 @@
       // 仅去除「更多功能」(mecard/revision) 内无法关闭的固定推广位（如 card_type:236 每日签到/做任务排、新人任务、为你推荐等）
       if (
         (item.category === "card" && dt.card_type === 236) ||
-        (canEdit !== "1" && (
-          PROFILE_NON_REMOVABLE_DROP.has(iid) ||
-          /^100505_-_(?:meattent|hongbao|hongrenjie|weibonight)/.test(iid) ||
-          (iid === "100505_-_newcreator" && item.type !== "grid")
-        ))
+        (canEdit !== "1" &&
+          (PROFILE_NON_REMOVABLE_DROP.has(iid) ||
+            /^100505_-_(?:meattent|hongbao|hongrenjie|weibonight)/.test(iid) ||
+            (iid === "100505_-_newcreator" && item.type !== "grid")))
       ) {
         continue;
       }
@@ -1080,8 +1646,21 @@
 
   function readIntlSimpleSwitches() {
     const defaults = {
-      "1": 1, "32": 1, "5": 1, "29": 1, "8": 0, "2": 1, "28": 0, "6": 1, "7": 1,
-      "33": 1, "3": 1, "9": 1, "36": 1, "35": args.intl_msg_trends ? 1 : 0, "25": 0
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
     };
     try {
       if (store && typeof store.read === "function") {
@@ -1136,27 +1715,59 @@
     const d = root && root.data;
     const sw = readIntlSimpleSwitches();
 
-    if (reqUrl.includes("a=open_app") && d && typeof d === "object" && !Array.isArray(d)) {
+    if (
+      reqUrl.includes("a=open_app") &&
+      d &&
+      typeof d === "object" &&
+      !Array.isArray(d)
+    ) {
       delete d.close_ad_setting;
       const msgTrendsOn = sw["35"] ? 1 : 0;
-      const anyTrendCard = (sw["29"] || sw["8"] || sw["2"] || sw["28"] || sw["6"] || sw["7"]) ? 1 : 0;
+      const anyTrendCard =
+        sw["29"] || sw["8"] || sw["2"] || sw["28"] || sw["6"] || sw["7"]
+          ? 1
+          : 0;
       Object.assign(d, {
-        detail_banner_ad: [], uve_feed_ad: 0, uve_hot_ad: 0, uve_feed_ad_block: 1,
-        new_ad_uve_android: 0, new_ad_status_timeline: 0, new_ad_status_search: 0, new_ad_status_hot: 0,
-        ad_cyt_regist_enable: 0, cytad_show_max_count: 0, httpdns_enable: 0, httpdns_enable_ios: 0,
-        httpdns_weibo_enable: 0, show_vipicon: 0, feed_vipicon_level: 0, vip_title_blog: "", vip_title_ad: "",
-        vip_lead: 0, intl_vip_lead: 0, show_intl_vip: 0,
-        me_intlvip: 1, me_not_intlvip: 0, me_isvip: 1, me_notvip: 0,
-        vip_chang_app_icon: 1, show_pdf_button: 1,
-        vip_download_img_orignal: 1, share_img_orignal: 1,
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
         vip_lite_is_enabled: 1,
         vip_lite_index_recommand: sw["1"] ? 1 : 0,
         vip_lite_trend_recommand: anyTrendCard,
         vip_lite_search_ent: sw["3"] ? 1 : 0,
         vip_lite_search_city: sw["9"] ? 1 : 0,
-        new_browsing_history: 1, history_tab: 1, new_reload_duration_hot: 1892160000,
-        comment_liked_open: 1, like_comment_need_vip_open: 0,
-        at_trends_mode: msgTrendsOn, gray_trends_mode: msgTrendsOn
+        new_browsing_history: 1,
+        history_tab: 1,
+        new_reload_duration_hot: 1892160000,
+        comment_liked_open: 1,
+        like_comment_need_vip_open: 0,
+        at_trends_mode: msgTrendsOn,
+        gray_trends_mode: msgTrendsOn,
       });
       if (sw["25"] === 0) {
         d.assistant_name = [];
@@ -1164,23 +1775,46 @@
       }
       if (d.vip_info && typeof d.vip_info === "object") {
         Object.assign(d.vip_info, {
-          is_intl_vip: 1, is_vip: 1, is_svip: 1, is_at_vip: 1,
-          intl_vip_etime: 4102415999, endtime: 4102415999, svip_etime: 4102415999,
-          intl_vip_ctime: 1704067200, intl_vip_ment: 1,
-          vipicon: { icon: "", scheme: "", days: 3650, text: "", vip_code: 1, level: 7, svip_code: 1, svip_level: 7 }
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
         });
       }
       if (args.clean_ai) {
         Object.assign(d, {
-          search_ai_tab_enable: 0, search_ai_tab_scheme: "",
-          detail_top_card_to_ai_disable: 1, detail_top_card_ai_menu_disable: 1
+          search_ai_tab_enable: 0,
+          search_ai_tab_scheme: "",
+          detail_top_card_to_ai_disable: 1,
+          detail_top_card_ai_menu_disable: 1,
         });
         delete d.ai_search_tips;
       }
       return true;
     }
 
-    if (reqUrl.includes("a=vip") && !reqUrl.includes("a=vip_") && d && typeof d === "object" && Array.isArray(d.cards)) {
+    if (
+      reqUrl.includes("a=vip") &&
+      !reqUrl.includes("a=vip_") &&
+      d &&
+      typeof d === "object" &&
+      Array.isArray(d.cards)
+    ) {
       delete d.footer;
       d.cards = d.cards.filter((card) => {
         if (!card || !Array.isArray(card.items)) return false;
@@ -1218,7 +1852,12 @@
       return true;
     }
 
-    if (reqUrl.includes("a=simple") && d && typeof d === "object" && Array.isArray(d.cards)) {
+    if (
+      reqUrl.includes("a=simple") &&
+      d &&
+      typeof d === "object" &&
+      Array.isArray(d.cards)
+    ) {
       d.title_text = "极简模式（已解锁，拨动即本地生效）";
       d.btn_title = "";
       delete d.footer;
@@ -1249,7 +1888,12 @@
       return true;
     }
 
-    if (reqUrl.includes("a=trends") && d && typeof d === "object" && !Array.isArray(d)) {
+    if (
+      reqUrl.includes("a=trends") &&
+      d &&
+      typeof d === "object" &&
+      !Array.isArray(d)
+    ) {
       const dropTrendKeys = new Set();
       if (sw["29"] === 0) dropTrendKeys.add("user_footprint");
       if (sw["8"] === 0) dropTrendKeys.add("banner");
@@ -1262,7 +1906,8 @@
       }
       if (dropTrendKeys.size > 0) {
         del(d, Array.from(dropTrendKeys));
-        if (Array.isArray(d.order)) d.order = d.order.filter((k) => !dropTrendKeys.has(k));
+        if (Array.isArray(d.order))
+          d.order = d.order.filter((k) => !dropTrendKeys.has(k));
       }
       if (Array.isArray(d.discover)) {
         d.discover = d.discover.filter((x) => x && x.schema !== "尊享会员");
@@ -1297,7 +1942,8 @@
             it.right_text = "";
             it.right_image = "";
             if (it.icon_ext && it.icon_ext.merry) {
-              it.icon_ext.merry.icon = "https://h5.sinaimg.cn/upload/100/1378/2023/12/08/ic_profile_setting.png";
+              it.icon_ext.merry.icon =
+                "https://h5.sinaimg.cn/upload/100/1378/2023/12/08/ic_profile_setting.png";
             }
           }
           return true;
@@ -1307,18 +1953,36 @@
       return true;
     }
 
-    if (reqUrl.includes("a=get_user_preference") && d && typeof d === "object") {
+    if (
+      reqUrl.includes("a=get_user_preference") &&
+      d &&
+      typeof d === "object"
+    ) {
       if (d.block) d.block.block_keyword_limit = 999;
-      if (d.block_limit) Object.assign(d.block_limit, { keyword_limit: 999, user_limit: 999, topic_limit: 999 });
+      if (d.block_limit)
+        Object.assign(d.block_limit, {
+          keyword_limit: 999,
+          user_limit: 999,
+          topic_limit: 999,
+        });
       d.block_msg = "";
       return true;
     }
 
     if (reqUrl.includes("a=get_coopen_ads")) {
       root.data = {
-        ad_list: [], pic_ad: [], gdt_video_ad_ios: [], gdt_video_ad_android: {},
-        display_ad: 0, close_cyt: 1, ad_ios_id: null, app_ad_ios_id: null,
-        reserve_ad_ios_id: "", reserve_app_ad_ios_id: "", ad_duration: 604800, ad_cd_interval: 604800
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
       };
       return true;
     }
@@ -1329,14 +1993,18 @@
       return true;
     }
 
-    if (/[?&]a=[^&]*(?:hot_search|search_cate|hot_cate)/i.test(reqUrl) && Array.isArray(d)) {
+    if (
+      /[?&]a=[^&]*(?:hot_search|search_cate|hot_cate)/i.test(reqUrl) &&
+      Array.isArray(d)
+    ) {
       root.data = d.filter((tab) => {
         if (!tab) return false;
         const t = String(tab.title || tab.name || tab.category_name || "");
         if (sw["33"] === 0 && t === "我的") return false;
         if (sw["3"] === 0 && t.includes("文娱")) return false;
         if (sw["9"] === 0 && t.includes("同城")) return false;
-        if (sw["36"] === 0 && /^(?:生活|社会|体育|ACG|科技)$/i.test(t)) return false;
+        if (sw["36"] === 0 && /^(?:生活|社会|体育|ACG|科技)$/i.test(t))
+          return false;
         return true;
       });
       return true;
@@ -1372,20 +2040,36 @@
 
   function isForcedEventChannel(ch) {
     if (!ch || typeof ch !== "object") return true;
-    if (ch.open_scheme === true || (typeof ch.scheme === "string" && ch.scheme.length > 0)) return true;
+    if (
+      ch.open_scheme === true ||
+      (typeof ch.scheme === "string" && ch.scheme.length > 0)
+    )
+      return true;
     if (ch.pageDataType && ch.pageDataType !== "feedStream") return true;
     const title = String(ch.title || "").trim();
     if (!title) return true;
-    return /(?:大赏|之夜|盛典|红人节|精选|双11|双12|618|跨年|春晚|新春|红包|福利|活动|买买|种草)/.test(title);
+    return /(?:大赏|之夜|盛典|红人节|精选|双11|双12|618|跨年|春晚|新春|红包|福利|活动|买买|种草)/.test(
+      title,
+    );
   }
 
   function buildFallbackHotChannel(title, isLite, isV2) {
     if (title === "热门") {
       const id = isLite ? "102803" : "232968";
       const base = {
-        gid: id, fid: id, containerid: id, title: "热门", navigation_title: "推荐",
-        type: "8888", open_scheme: false, frequency: 1, count: 0, sysgroup: 2, can_edit: 0, ad_scene: 3,
-        settings: { remind: 0 }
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
       };
       if (isV2) {
         base.pageDataType = "feedStream";
@@ -1398,9 +2082,16 @@
         gid: "102803600343",
         fid: "102803_ctg1_600343_-_ctg1_600343",
         containerid: "102803_ctg1_600343_-_ctg1_600343",
-        title: "实时", navigation_title: "推荐",
-        type: "8888", open_scheme: false, frequency: 1, count: 0, sysgroup: 2, can_edit: 1, ad_scene: 5,
-        settings: { remind: 0 }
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
       };
       if (isV2) {
         base.pageDataType = "feedStream";
@@ -1410,10 +2101,19 @@
     }
     if (title === "同城") {
       const base = {
-        gid: "1028032222", fid: "102803_2222", containerid: "102803_2222",
-        title: "同城", navigation_title: "推荐",
-        type: "8890", open_scheme: false, frequency: 1, count: 0, sysgroup: 2, can_edit: 1, ad_scene: 5,
-        settings: { remind: 0 }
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
       };
       if (isV2) {
         base.pageDataType = "feedStream";
@@ -1435,7 +2135,11 @@
       for (const ch of src) {
         if (!ch || typeof ch !== "object") continue;
         if (!sampleUid && ch.uid) sampleUid = String(ch.uid);
-        if (ch.open_scheme === true || (typeof ch.scheme === "string" && ch.scheme.length > 0)) continue;
+        if (
+          ch.open_scheme === true ||
+          (typeof ch.scheme === "string" && ch.scheme.length > 0)
+        )
+          continue;
         if (ch.pageDataType && ch.pageDataType !== "feedStream") continue;
         const t = String(ch.title || "").trim();
         if (t && !byTitle.has(t)) byTitle.set(t, ch);
@@ -1455,12 +2159,16 @@
         clone.open_scheme = false;
         if (isV2) {
           clone.pageDataType = clone.pageDataType || "feedStream";
-          clone.params = Object.assign({}, clone.params || {}, { rec_channel_position: out.length + 1 });
+          clone.params = Object.assign({}, clone.params || {}, {
+            rec_channel_position: out.length + 1,
+          });
         }
         out.push(clone);
       }
     }
-    return out.length > 0 ? out : myList.filter((ch) => !isForcedEventChannel(ch));
+    return out.length > 0
+      ? out
+      : myList.filter((ch) => !isForcedEventChannel(ch));
   }
 
   function cleanToolbarMenus(tb) {
@@ -1468,12 +2176,22 @@
     delete tb.lottie_guide;
     if (tb.servicePopup) delete tb.servicePopup.subData;
     if (Array.isArray(tb.items)) {
-      tb.items = tb.items.filter((i) => i && i.identifier !== "recommend" && i.identifier !== "urge" && !/^reward_/.test(i.identifier || ""));
+      tb.items = tb.items.filter(
+        (i) =>
+          i &&
+          i.identifier !== "recommend" &&
+          i.identifier !== "urge" &&
+          !/^reward_/.test(i.identifier || ""),
+      );
     }
   }
 
   function canFilterVote() {
-    return Boolean(args.block_vote) && !url.includes("v_f=2") && !url.includes("history");
+    return (
+      Boolean(args.block_vote) &&
+      !url.includes("v_f=2") &&
+      !url.includes("history")
+    );
   }
 
   // 精准识别「微博投票」帖子（匹配 page_info.hudongvote / 231716 投票容器 / vote.weibo.com 链接卡 / 转发投票帖；绝不误匹配普通热帖顶层自动挂载的评论罗伯特 ai_vote 与 232706 网页活动卡）
@@ -1517,15 +2235,26 @@
         }
       }
     }
-    if (mblog.vote_info && typeof mblog.vote_info === "object" && Object.keys(mblog.vote_info).length > 0) {
+    if (
+      mblog.vote_info &&
+      typeof mblog.vote_info === "object" &&
+      Object.keys(mblog.vote_info).length > 0
+    ) {
       return true;
     }
     if (Array.isArray(mblog.struct)) {
       for (const st of mblog.struct) {
-        if (st && (st.type === "vote" || /^231716/.test(String(st.page_id || "")))) return true;
+        if (
+          st &&
+          (st.type === "vote" || /^231716/.test(String(st.page_id || "")))
+        )
+          return true;
       }
     }
-    if (mblog.retweeted_status && isVotePost(mblog.retweeted_status, (depth || 0) + 1)) {
+    if (
+      mblog.retweeted_status &&
+      isVotePost(mblog.retweeted_status, (depth || 0) + 1)
+    ) {
       return true;
     }
     return false;
@@ -1539,7 +2268,13 @@
   }
 
   function stripTimelineEnvelope(target, dropGroupStatus) {
-    let changed = delDirty(target, ["ad", "advertises", "trends", "headers", "ad_version_2_weibo"]);
+    let changed = delDirty(target, [
+      "ad",
+      "advertises",
+      "trends",
+      "headers",
+      "ad_version_2_weibo",
+    ]);
     if (target.loadedInfo && "headers" in target.loadedInfo) {
       delete target.loadedInfo.headers;
       changed = true;
@@ -1547,7 +2282,12 @@
     if (Array.isArray(target.statuses)) {
       const origLen = target.statuses.length;
       target.statuses = target.statuses.filter((s) => {
-        if (!s || shouldDropMblog(s) || (dropGroupStatus && s.category === "group")) return false;
+        if (
+          !s ||
+          shouldDropMblog(s) ||
+          (dropGroupStatus && s.category === "group")
+        )
+          return false;
         if (!isIntl) cleanMblog(s);
         return true;
       });
@@ -1568,49 +2308,104 @@
 
   function isAd(data) {
     if (!data || typeof data !== "object") return false;
-    if (data.is_ad === 1 || data.ad_marked === true || data.is_ad_card === 1) return true;
-    if (data.ad_state === 1 && !String(data.mark || "").includes("WeiboADNatural") && !(data.user && data.user.following === true)) {
+    if (data.is_ad === 1 || data.ad_marked === true || data.is_ad_card === 1)
+      return true;
+    if (
+      data.ad_state === 1 &&
+      !String(data.mark || "").includes("WeiboADNatural") &&
+      !(data.user && data.user.following === true)
+    ) {
       return true;
     }
-    if (typeof data.mblogtypename === "string" && /(?:广告|廣告|热推|熱推|推广)/.test(data.mblogtypename)) return true;
-    if (data.promotion && ((typeof data.promotion.type === "string" && data.promotion.type.includes("ad")) || data.promotion.adtype)) return true;
-    if (data.page_info && data.page_info.actionlog && data.page_info.actionlog.source === "ad") return true;
-    if (data.content_auth_info && typeof data.content_auth_info.content_auth_title === "string" && /(?:广告|廣告)/.test(data.content_auth_info.content_auth_title)) {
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
       return true;
     }
-    return Boolean(data.ads_material_info && data.ads_material_info.is_ads === true);
+    return Boolean(
+      data.ads_material_info && data.ads_material_info.is_ads === true,
+    );
   }
 
   function isJunkFollowGroup(item) {
     if (!item || item.category !== "group") return false;
-    if (item.trend_name === "super_topic_recommend_card" || item.trend_name === "recommend_video_card") return true;
-    const first = Array.isArray(item.items) && item.items[0] && item.items[0].data;
+    if (
+      item.trend_name === "super_topic_recommend_card" ||
+      item.trend_name === "recommend_video_card"
+    )
+      return true;
+    const first =
+      Array.isArray(item.items) && item.items[0] && item.items[0].data;
     return Boolean(first && first.desc === "可能感兴趣的人");
   }
 
   function shouldKeepComment(d) {
-    return Boolean(d && typeof d === "object" && !isAd(d) && !isCommentBotOrOfficialJunk(d.user));
+    return Boolean(
+      d &&
+      typeof d === "object" &&
+      !isAd(d) &&
+      !isCommentBotOrOfficialJunk(d.user),
+    );
   }
 
   function isCommentBotOrOfficialJunk(user) {
     if (!user || typeof user !== "object") return false;
     const nm = String(user.name || user.screen_name || "");
     if (/^(?:超话社区|微博视频|微博开新年|微博热搜)$/.test(nm)) return true;
-    return Boolean(args.clean_ai && (/(?:微博智搜|罗伯特)/.test(nm) || (user.extend && user.extend.ai_type === 1)));
+    return Boolean(
+      args.clean_ai &&
+      (/(?:微博智搜|罗伯特)/.test(nm) ||
+        (user.extend && user.extend.ai_type === 1)),
+    );
   }
 
   function removeAvatarAndDecor(data) {
     if (!data || typeof data !== "object") return;
     del(data, [
-      "block_card_bg", "cardid", "icons", "icons_material", "like_video_animation",
-      "pic_bg_new", "pic_bg_type", "pic_bg_scheme", "pic_bg_biz", "action_button_icon_dic"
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
     ]);
     const u = data.user;
     if (u && typeof u === "object") {
       del(u, ["avatargj_id", "avatar_extend_info", "cardid", "icons"]);
       if (u.unfollowing_recom_switch === 1) u.unfollowing_recom_switch = 0;
       if (args.clean_comment) {
-        Object.assign(u, { mbtype: 0, mbrank: 0, svip: 0, vvip: 0, hardfan_ability: 0, vclub_member: 0 });
+        Object.assign(u, {
+          mbtype: 0,
+          mbrank: 0,
+          svip: 0,
+          vvip: 0,
+          hardfan_ability: 0,
+          vclub_member: 0,
+        });
         del(u, ["badge", "mb_like_privilege", "svip_verified_detail"]);
       }
     }
@@ -1622,39 +2417,89 @@
     if (mblog.retweeted_status) cleanMblog(mblog.retweeted_status);
     if (mblog.readtimetype === "adMblog") mblog.readtimetype = "mblog";
     del(mblog, [
-      "ad_state", "common_struct", "title_source", "screen_name_suffix_new",
-      "semantic_brand_params", "reward_exhibition_type", "reward_scheme", "reward_info"
+      "ad_state",
+      "common_struct",
+      "title_source",
+      "screen_name_suffix_new",
+      "semantic_brand_params",
+      "reward_exhibition_type",
+      "reward_scheme",
+      "reward_info",
     ]);
     if (mblog.alchemy_params) mblog.alchemy_params.ug_red_envelope = false;
     if (mblog.extend_info) {
-      del(mblog.extend_info, args.clean_ai
-        ? ["shopwindow_cards", "ad_semantic_brand", "video_summary", "ai_vote_info"]
-        : ["shopwindow_cards", "ad_semantic_brand"]);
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
     }
     if (args.clean_ai || args.block_vote) delete mblog.ai_vote;
     if (args.clean_ai) del(mblog, ["bottom_bar_dyna", "voice", "ask_zhisou"]);
     if (mblog.page_info) delete mblog.page_info.video_limit;
     if (mblog.video_info) {
-      del(mblog.video_info, args.clean_ai
-        ? ["forward_redpacket_info", "shopping", "float_info", "video_reward", "hot_search_words"]
-        : ["forward_redpacket_info", "shopping", "float_info", "video_reward"]);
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
     }
   }
 
   function cleanDetailExtend(ext) {
     if (!ext || typeof ext !== "object") return;
     del(ext, [
-      "bubble_guide_data", "button_extra_info", "display_info", "extend_info", "floating_button",
-      "follow_data", "head_cards", "highlight", "interaction_extra_info", "page_alerts",
-      "reward_info", "reward_scheme", "reward_exhibition_type", "top_cards", "trend",
-      "loyal_fans_guide_info", "hot_page_head_card", "comment_guide_placeholder",
-      "semantic_brand_params", "ad_tag_nature"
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
     ]);
-    if (args.clean_ai) del(ext, ["voice", "ai_search_config", "bottom_bar_dyna", "ask_zhisou"]);
+    if (args.clean_ai)
+      del(ext, ["voice", "ai_search_config", "bottom_bar_dyna", "ask_zhisou"]);
     if (Array.isArray(ext.dynamic_share_items)) {
-      ext.dynamic_share_items = ext.dynamic_share_items.filter((x) => x && x.text !== "超话");
-    }
-    Object.assign(ext, { has_common_struct: false, enable_comment_guide: false, forbid_bullet_screens: 1 });
+      ext.dynamic_share_items = ext.dynamic_share_items.filter(
+        (x) => x && x.text !== "超话",
+      );
+    }
+    Object.assign(ext, {
+      has_common_struct: false,
+      enable_comment_guide: false,
+      forbid_bullet_screens: 1,
+    });
     if (ext.alchemy_params) ext.alchemy_params.ug_red_envelope = false;
     if (Array.isArray(ext.custom_action_list)) {
       const actions = [];
@@ -1669,20 +2514,44 @@
 
   function cleanCommentItem(c) {
     if (!c || typeof c !== "object") return;
-    del(c, args.clean_comment
-      ? ["comment_bubble", "comment_bullet_screens_message", "vip_button", "comment_badge", "hot_icon", "title_tag", "comment_tag", "suffix_icons", "mark_type"]
-      : ["comment_bubble", "comment_bullet_screens_message", "vip_button", "comment_badge"]);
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
     removeAvatarAndDecor(c);
     if (c.reply_comment) cleanCommentItem(c.reply_comment);
     if (Array.isArray(c.comments)) {
-      c.comments = c.comments.filter((sub) => sub && !isCommentBotOrOfficialJunk(sub.user));
+      c.comments = c.comments.filter(
+        (sub) => sub && !isCommentBotOrOfficialJunk(sub.user),
+      );
       for (const sub of c.comments) cleanCommentItem(sub);
     }
   }
 
   function cleanDiscoverHeaderInfo(loadedInfo) {
     if (!loadedInfo || typeof loadedInfo !== "object") return;
-    Object.assign(loadedInfo, { searchBarContent: [], bigDayMax: 0, is_bigDay: 0 });
+    Object.assign(loadedInfo, {
+      searchBarContent: [],
+      bigDayMax: 0,
+      is_bigDay: 0,
+    });
     del(loadedInfo, ["searchBarStyleInfo", "headerBack"]);
   }
 
@@ -1695,7 +2564,13 @@
         continue;
       }
       const iid = String(g.itemid || "");
-      if (g.promotion || iid.includes("is_ad_pos") || iid.includes("ads_word") || iid.includes("t:51") || iid.includes("c_type:51")) {
+      if (
+        g.promotion ||
+        iid.includes("is_ad_pos") ||
+        iid.includes("ads_word") ||
+        iid.includes("t:51") ||
+        iid.includes("c_type:51")
+      ) {
         groups.splice(i, 1);
       }
     }
@@ -1705,9 +2580,19 @@
     if (!Array.isArray(items)) return [];
     const out = [];
     for (const item of items) {
-      if (!item || item.type === "picCard" || shouldDropMblog(item.data)) continue;
-      if (item.data && item.data.mblog && shouldDropMblog(item.data.mblog)) continue;
-      if (canFilterVote() && item.data && (/^231716/.test(String(item.data.itemid || item.itemId || "")) || /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(String(item.data.scheme || "")))) continue;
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
       const cat = item.category;
       const dt = item.data || {};
       const ctype = dt.card_type;
@@ -1725,7 +2610,11 @@
         continue;
       }
       if (cate === "4009" || cate === "582") continue;
-      if (args.clean_ai && (cate === "647" || iid.includes("ai_summary") || ctype === 236)) continue;
+      if (
+        args.clean_ai &&
+        (cate === "647" || iid.includes("ai_summary") || ctype === 236)
+      )
+        continue;
 
       if (cat === "feed") {
         if (!isIntl) cleanMblog(dt);
@@ -1734,22 +2623,40 @@
         out.push(item);
       } else if (cat === "card" || !cat) {
         if (DISCOVER_DROP_CARDS.has(ctype)) continue;
-        if (ctype === 42 && (dt.is_ads || dt.title_extra_text === "广告")) continue;
-        if ((ctype === 86 && iid === "ads_slide") || (ctype === 101 && cate === "1114")) continue;
-        if (iid === "finder_window" || iid === "ads_slide" || dt.is_ads === true || dt.title_extra_text === "广告") continue;
-        if (dt.promotion || iid.includes("c_type:51") || iid.includes("is_ad_pos")) continue;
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
         if (ctype === 17) {
           cleanHotSearchGroups(dt.group);
           if (args.single_col_hot) dt.col = 1;
         } else if (ctype === 235 && Array.isArray(dt.channel_list)) {
-          for (const ch of dt.channel_list) if (ch) cleanHotSearchGroups(ch.group);
+          for (const ch of dt.channel_list)
+            if (ch) cleanHotSearchGroups(ch.group);
         }
         out.push(item);
       } else if (cat === "group" && Array.isArray(item.items)) {
         item.items = filterDiscoverItems(item.items);
         if (item.items.length > 0) out.push(item);
       } else {
-        if (Array.isArray(item.items)) item.items = filterDiscoverItems(item.items);
+        if (Array.isArray(item.items))
+          item.items = filterDiscoverItems(item.items);
         out.push(item);
       }
     }
@@ -1762,13 +2669,22 @@
       if (!card) return false;
       const iid = String(card.itemid || "");
       if (
-        card.card_type === 217 || iid === "hot-search-push-notice" ||
-        iid.includes("infeed_weibo_mall") || iid.includes("ads_word") ||
-        card.promotion || (card.card_type === 42 && card.title_extra_text === "广告")
+        card.card_type === 217 ||
+        iid === "hot-search-push-notice" ||
+        iid.includes("infeed_weibo_mall") ||
+        iid.includes("ads_word") ||
+        card.promotion ||
+        (card.card_type === 42 && card.title_extra_text === "广告")
       ) {
         return false;
       }
-      if (canFilterVote() && (/^231716/.test(iid) || /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(String(card.scheme || "")))) {
+      if (
+        canFilterVote() &&
+        (/^231716/.test(iid) ||
+          /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(
+            String(card.scheme || ""),
+          ))
+      ) {
         return false;
       }
       if (card.mblog) {
@@ -1779,12 +2695,28 @@
         card.card_group = card.card_group.filter((g) => {
           if (!g || g.card_type === 217) return false;
           const giid = String(g.itemid || "");
-          const ext = (g.actionlog && typeof g.actionlog.ext === "string" && g.actionlog.ext) || "";
+          const ext =
+            (g.actionlog &&
+              typeof g.actionlog.ext === "string" &&
+              g.actionlog.ext) ||
+            "";
           if (g.card_type === 42 && g.title_extra_text === "广告") return false;
-          if (g.promotion || giid.includes("ads_word") || giid.includes("t:51") || ext.includes("ads_word") || ext.includes("res_from:ads")) {
+          if (
+            g.promotion ||
+            giid.includes("ads_word") ||
+            giid.includes("t:51") ||
+            ext.includes("ads_word") ||
+            ext.includes("res_from:ads")
+          ) {
             return false;
           }
-          if (canFilterVote() && (/^231716/.test(giid) || /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(String(g.scheme || "")))) {
+          if (
+            canFilterVote() &&
+            (/^231716/.test(giid) ||
+              /(?:vote\.weibo\.com|sinaweibo:\/\/vote)/i.test(
+                String(g.scheme || ""),
+              ))
+          ) {
             return false;
           }
           if (g.mblog) {

  ```
  </details>
- 处理 Res/ThirdParty/parsed/ddgksf2013/Scripts/dongqiudi.js · 更新成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -1 +1 @@
-{"sdk":[],"addata":[]}
+{ "sdk": [], "addata": [] }

  ```
  </details>

## 失败

- Res/ThirdParty/source/test/testA.js · 格式化失败，处理目录保留原始下载内容
- Res/ThirdParty/source/test/testB.js · 格式化失败，处理目录保留原始下载内容

## 统计

目录 15 · 资源 204 · 插件 33 · 脚本 154 · 其他 17
新增 0 · 更新 7 · 删除 0 · 无变化 197
下载失败 0 · 写入失败 0 · 格式化失败 2

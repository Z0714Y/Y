生成时间：2026-12-12 01:59:55（北京时间 UTC+8）

## 统计

目录 25 · 资源 1335 · 插件 268 · 脚本 831 · 其他 236
新增 0 · 更新 2 · 删除 0 · 无变化 1331
下载失败 2 · 写入失败 0 · 格式化失败 0 · 上游空文件 0

## 异常

### 下载失败

- Res/vendor/source/chavyleung/js/wanda.cookie.js · HTTP 404 · HTTP 404
- Res/vendor/source/chavyleung/js/wanda.js · HTTP 404 · HTTP 404


## 更新

- 原始 Res/vendor/source/RuCu6/config/bilibili.lpx · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -2,7 +2,7 @@
 #!desc=没有广告的哔哩哔哩更值得干杯。
 #!author=RuCu6[https://github.com/RuCu6], kokoryh[https://github.com/kokoryh], 可莉🅥[https://gitlab.com/lodepuly/vpn_tool]
 #!icon=https://rucu6.pages.dev/Icons/app/bilibili.png
-#!date=2026-12-09 02:40
+#!date=2026-12-12 00:55
 #!loon_version=3.5.1(978)
 
 [Argument]
@@ -115,7 +115,7 @@
 request if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.view(unite)?\.v1\.View\/ViewProgress|community\.service\.dm\.v1\.DM\/DmSegMobile)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/request.js", {${bsbHost}, ${bsbPolicy}, ${logLevel}}) with enable=${bsb}, tag="bilibili_airborne", requires_body=true, binary_body_mode=true
 request if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.viewunite\.v1\.View\/View|main\.community\.reply\.v1\.Reply\/MainList)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/request.js", {${purifyComment}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with enable=${optimizeRequest}, tag="bilibili_request", requires_body=true, binary_body_mode=true
 response if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.(?:dynamic\.v2\.Dynamic\/DynAll|playerunite\.v1\.Player\/PlayViewUnite|playurl\.v1\.PlayURL\/PlayView|show\.v1\.Popular\/Index|view(unite)?\.v1\.View\/(?:AIRelateAsync|RelatesFeed|View|ViewProgress))|community\.service\.dm\.v1\.DM\/DmView|main\.community\.reply\.v1\.Reply\/MainList|pgc\.gateway\.player\.v2\.PlayURL\/PlayView|polymer\.app\.search\.v1\.Search\/SearchAll)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/response.js", {${displayUpList}, ${purifyComment}, ${bsb}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with tag="bilibili_protobuf", requires_body=true, binary_body_mode=true
-response if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.app\.(?:dynamic\.v2\.Dynamic\/Dyn(?:AllPersonal|Video(?:Personal))|interface\.v1\.History\/CursorV2)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/response.js", {${cdnHost}, ${logLevel}}) with enable=${optimizeCdn}, tag="bilibili_cdn", requires_body=true, binary_body_mode=true
+response if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.app\.(?:dynamic\.v2\.Dynamic\/Dyn(?:AllPersonal|Video(?:Personal)?)|interface\.v1\.History\/CursorV2)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/response.js", {${cdnHost}, ${logLevel}}) with enable=${optimizeCdn}, tag="bilibili_cdn", requires_body=true, binary_body_mode=true
 
 # 以上为 Proto 处理, 以下为 JSON 处理
 

```
</details>
- 处理 Res/vendor/parsed/RuCu6/config/bilibili.lpx · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -2,7 +2,7 @@
 #!desc=没有广告的哔哩哔哩更值得干杯。
 #!author=RuCu6[https://github.com/RuCu6], kokoryh[https://github.com/kokoryh], 可莉🅥[https://gitlab.com/lodepuly/vpn_tool]
 #!icon=https://rucu6.pages.dev/Icons/app/bilibili.png
-#!date=2026-12-09 02:40
+#!date=2026-12-12 00:55
 #!loon_version=3.5.1(978)
 
 [Argument]
@@ -115,7 +115,7 @@
 request if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.view(unite)?\.v1\.View\/ViewProgress|community\.service\.dm\.v1\.DM\/DmSegMobile)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/request.js", {${bsbHost}, ${bsbPolicy}, ${logLevel}}) with enable=${bsb}, tag="bilibili_airborne", requires_body=true, binary_body_mode=true
 request if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.viewunite\.v1\.View\/View|main\.community\.reply\.v1\.Reply\/MainList)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/request.js", {${purifyComment}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with enable=${optimizeRequest}, tag="bilibili_request", requires_body=true, binary_body_mode=true
 response if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.(?:dynamic\.v2\.Dynamic\/DynAll|playerunite\.v1\.Player\/PlayViewUnite|playurl\.v1\.PlayURL\/PlayView|show\.v1\.Popular\/Index|view(unite)?\.v1\.View\/(?:AIRelateAsync|RelatesFeed|View|ViewProgress))|community\.service\.dm\.v1\.DM\/DmView|main\.community\.reply\.v1\.Reply\/MainList|pgc\.gateway\.player\.v2\.PlayURL\/PlayView|polymer\.app\.search\.v1\.Search\/SearchAll)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/response.js", {${displayUpList}, ${purifyComment}, ${bsb}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with tag="bilibili_protobuf", requires_body=true, binary_body_mode=true
-response if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.app\.(?:dynamic\.v2\.Dynamic\/Dyn(?:AllPersonal|Video(?:Personal))|interface\.v1\.History\/CursorV2)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/response.js", {${cdnHost}, ${logLevel}}) with enable=${optimizeCdn}, tag="bilibili_cdn", requires_body=true, binary_body_mode=true
+response if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.app\.(?:dynamic\.v2\.Dynamic\/Dyn(?:AllPersonal|Video(?:Personal)?)|interface\.v1\.History\/CursorV2)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/response.js", {${cdnHost}, ${logLevel}}) with enable=${optimizeCdn}, tag="bilibili_cdn", requires_body=true, binary_body_mode=true
 
 # 以上为 Proto 处理, 以下为 JSON 处理
 

```
</details>
- 原始 Res/vendor/source/RuCu6/js/youtube.response.js · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -165,10 +165,7 @@
       [3, "subSettings", "SubSetting", true],
       [4, "categoryId", "uint"],
     ],
-    SubSetting: [
-      [61331416, "settingBooleanRenderer", "SettingBooleanRenderer"],
-      [76886494, "settingActionRenderer", "bytes"],
-    ],
+    SubSetting: [[61331416, "settingBooleanRenderer", "SettingBooleanRenderer"]],
     SettingBooleanRenderer: [
       [5, "enableServiceEndpoint", "ServiceEndpoint"],
       [6, "disableServiceEndpoint", "ServiceEndpoint"],
@@ -1457,128 +1454,6 @@
     return true;
   }
 
-  // Client-side ChangeAppIconCommand (YTICommand ext 2266) via inline Elements sheet.
-  const APP_ICON_ITEM_ID = 581;
-  const APP_ICON_BASE = "https://www.gstatic.com/youtube/img/premium/app_icon/app_icon_";
-  const APP_ICON_CHOICES = [
-    [1, "default_v2", "Default"],
-    [3, "icon2_v2", "Icon 2"],
-    [2, "icon1", "Icon 3"],
-    [4, "icon3_v3", "Icon 4"],
-  ];
-  function nativeFloat(no, value) {
-    const data = new Uint8Array(4);
-    new DataView(data.buffer).setFloat32(0, value, true);
-    return concatBytes([varint(no * 8 + 5), data]);
-  }
-  function elmPoints(value) {
-    return concatBytes([nativeFloat(1, value), nativeField(2, 1)]);
-  }
-  function elmText(text, size, weight, margin) {
-    const attributed = concatBytes([
-      nativeField(1, text),
-      nativeField(3, 3),
-      nativeField(
-        6,
-        concatBytes([
-          nativeField(1, 0),
-          nativeField(2, text.length),
-          nativeFloat(4, size),
-          nativeField(5, 0xff8e8e93),
-          nativeField(8, weight),
-        ]),
-      ),
-    ]);
-    return concatBytes([nativePath([1, 158796380, 1], attributed), nativePath([2, 168772996, 8], margin)]);
-  }
-  function elmAppIconOption(iconId, asset, label) {
-    const image = concatBytes([
-      nativeField(
-        1,
-        concatBytes([nativeField(1, APP_ICON_BASE + asset + "_256x256.png"), nativeField(4, 256), nativeField(5, 256)]),
-      ),
-      nativeField(
-        1,
-        concatBytes([nativeField(1, APP_ICON_BASE + asset + "_128x128.png"), nativeField(4, 128), nativeField(5, 128)]),
-      ),
-      nativeField(2, 2),
-      nativePath([3, 154604025], nativeFloat(3, 16)),
-    ]);
-    const imageElement = concatBytes([
-      nativePath([1, 158796345, 1], image),
-      nativePath(
-        [2, 168772996],
-        concatBytes([nativeField(2, elmPoints(64)), nativeField(3, elmPoints(64)), nativeField(16, 4)]),
-      ),
-    ]);
-    const onTap = nativeField(
-      170382688,
-      concatBytes([nativePath([1, 225399221, 1], 1), nativePath([1, 169495254, 2266, 1], iconId)]),
-    );
-    return concatBytes([
-      nativePath([1, 160982084], new Uint8Array()),
-      nativeField(
-        2,
-        concatBytes([
-          nativeField(
-            168772996,
-            concatBytes([
-              nativePath([8, 7], elmPoints(8)),
-              nativePath([9, 8], elmPoints(8)),
-              nativeField(10, 3),
-              nativeField(12, 4),
-            ]),
-          ),
-          nativePath([168774585, 1], onTap),
-        ]),
-      ),
-      nativeField(3, imageElement),
-      nativeField(3, elmText(label, 12, 5, nativeField(1, elmPoints(8)))),
-    ]);
-  }
-  function hasAppIconSetting(subSettings) {
-    return subSettings.some((sub) => {
-      const raw = sub.settingActionRenderer;
-      if (!raw) return false;
-      try {
-        return wireFields(raw, 13).some((field) => field.wire === 0 && numberValue(field.data) === APP_ICON_ITEM_ID);
-      } catch {
-        return false;
-      }
-    });
-  }
-  function makeAppIconSetting() {
-    const iconRow = concatBytes([
-      nativePath([1, 160982084], new Uint8Array()),
-      nativePath([2, 168772996], concatBytes([nativeField(10, 1), nativeField(11, 5), nativeField(12, 4)])),
-      ...APP_ICON_CHOICES.map(([id, asset, label]) => nativeField(3, elmAppIconOption(id, asset, label))),
-    ]);
-    const rootElement = concatBytes([
-      nativePath([1, 160982084], new Uint8Array()),
-      nativePath(
-        [2, 168772996],
-        concatBytes([
-          nativeField(
-            9,
-            concatBytes([nativeField(1, elmPoints(20)), nativeField(3, elmPoints(32)), nativeField(7, elmPoints(16))]),
-          ),
-          nativeField(10, 3),
-          nativeField(12, 4),
-        ]),
-      ),
-      nativeField(3, elmText("App icon", 18, 6, nativeField(3, elmPoints(16)))),
-      nativeField(3, iconRow),
-    ]);
-    const showSheet = concatBytes([nativePath([1, 1, 441573002, 4, 153515154, 172660663], rootElement), nativeField(4, 1)]);
-    return concatBytes([
-      nativePath([1, 1, 1], "App icon"),
-      nativePath([3, 1, 1], "Customize your app icon"),
-      nativePath([4, 443434441], showSheet),
-      nativePath([8, 1], 221),
-      nativeField(13, APP_ICON_ITEM_ID),
-    ]);
-  }
-
   function visitObjects(root, callback) {
     const stack = [root];
     while (stack.length) {
@@ -1652,16 +1527,16 @@
     for (const item of message.settingItems) {
       const category = item.settingCategoryCollectionRenderer;
       if (!category || (category.categoryId !== 10135 && category.categoryId !== 10005)) continue;
-      let subSettings = category.subSettings;
       if (
-        !subSettings.some(
+        !category.subSettings.some(
           (sub) =>
             sub.settingBooleanRenderer?.enableServiceEndpoint?.setClientSettingEndpoint?.settingData?.clientSettingEnum
               ?.item === 151,
         )
       ) {
-        subSettings = [
-          ...subSettings,
+        changed = true;
+        setField(category, "subSettings", [
+          ...category.subSettings,
           {
             settingBooleanRenderer: {
               itemId: 0,
@@ -1669,14 +1544,7 @@
               disableServiceEndpoint: endpoint(false),
             },
           },
-        ];
-      }
-      if (category.categoryId === 10005 && !hasAppIconSetting(subSettings)) {
-        subSettings = [...subSettings, { settingActionRenderer: makeAppIconSetting() }];
-      }
-      if (subSettings !== category.subSettings) {
-        changed = true;
-        setField(category, "subSettings", subSettings);
+        ]);
       }
     }
     for (const key of ["settingItems", "collectionItems"]) {

```
</details>
- 处理 Res/vendor/parsed/RuCu6/js/youtube.response.js · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -266,8 +266,7 @@
       [4, "categoryId", "uint"],
     ],
     SubSetting: [
-      [61331416, "settingBooleanRenderer", "SettingBooleanRenderer"],
-      [76886494, "settingActionRenderer", "bytes"],
+      [61331416, "settingBooleanRenderer", "SettingBooleanRenderer"]
     ],
     SettingBooleanRenderer: [
       [5, "enableServiceEndpoint", "ServiceEndpoint"],
@@ -1814,149 +1813,6 @@
     return true;
   }
 
-  // Client-side ChangeAppIconCommand (YTICommand ext 2266) via inline Elements sheet.
-  const APP_ICON_ITEM_ID = 581;
-  const APP_ICON_BASE =
-    "https://www.gstatic.com/youtube/img/premium/app_icon/app_icon_";
-  const APP_ICON_CHOICES = [
-    [1, "default_v2", "Default"],
-    [3, "icon2_v2", "Icon 2"],
-    [2, "icon1", "Icon 3"],
-    [4, "icon3_v3", "Icon 4"],
-  ];
-
-  function nativeFloat(no, value) {
-    const data = new Uint8Array(4);
-    new DataView(data.buffer).setFloat32(0, value, true);
-    return concatBytes([varint(no * 8 + 5), data]);
-  }
-
-  function elmPoints(value) {
-    return concatBytes([nativeFloat(1, value), nativeField(2, 1)]);
-  }
-
-  function elmText(text, size, weight, margin) {
-    const attributed = concatBytes([
-      nativeField(1, text),
-      nativeField(3, 3),
-      nativeField(
-        6,
-        concatBytes([
-          nativeField(1, 0),
-          nativeField(2, text.length),
-          nativeFloat(4, size),
-          nativeField(5, 0xff8e8e93),
-          nativeField(8, weight),
-        ]),
-      ),
-    ]);
-    return concatBytes([nativePath([1, 158796380, 1], attributed), nativePath(
-      [2, 168772996, 8], margin)]);
-  }
-
-  function elmAppIconOption(iconId, asset, label) {
-    const image = concatBytes([
-      nativeField(
-        1,
-        concatBytes([nativeField(1, APP_ICON_BASE + asset +
-          "_256x256.png"), nativeField(4, 256), nativeField(5, 256)]),
-      ),
-      nativeField(
-        1,
-        concatBytes([nativeField(1, APP_ICON_BASE + asset +
-          "_128x128.png"), nativeField(4, 128), nativeField(5, 128)]),
-      ),
-      nativeField(2, 2),
-      nativePath([3, 154604025], nativeFloat(3, 16)),
-    ]);
-    const imageElement = concatBytes([
-      nativePath([1, 158796345, 1], image),
-      nativePath(
-        [2, 168772996],
-        concatBytes([nativeField(2, elmPoints(64)), nativeField(3,
-          elmPoints(64)), nativeField(16, 4)]),
-      ),
-    ]);
-    const onTap = nativeField(
-      170382688,
-      concatBytes([nativePath([1, 225399221, 1], 1), nativePath([1,
-        169495254, 2266, 1
-      ], iconId)]),
-    );
-    return concatBytes([
-      nativePath([1, 160982084], new Uint8Array()),
-      nativeField(
-        2,
-        concatBytes([
-          nativeField(
-            168772996,
-            concatBytes([
-              nativePath([8, 7], elmPoints(8)),
-              nativePath([9, 8], elmPoints(8)),
-              nativeField(10, 3),
-              nativeField(12, 4),
-            ]),
-          ),
-          nativePath([168774585, 1], onTap),
-        ]),
-      ),
-      nativeField(3, imageElement),
-      nativeField(3, elmText(label, 12, 5, nativeField(1, elmPoints(8)))),
-    ]);
-  }
-
-  function hasAppIconSetting(subSettings) {
-    return subSettings.some((sub) => {
-      const raw = sub.settingActionRenderer;
-      if (!raw) return false;
-      try {
-        return wireFields(raw, 13).some((field) => field.wire === 0 &&
-          numberValue(field.data) === APP_ICON_ITEM_ID);
-      } catch {
-        return false;
-      }
-    });
-  }
-
-  function makeAppIconSetting() {
-    const iconRow = concatBytes([
-      nativePath([1, 160982084], new Uint8Array()),
-      nativePath([2, 168772996], concatBytes([nativeField(10, 1),
-        nativeField(11, 5), nativeField(12, 4)
-      ])),
-      ...APP_ICON_CHOICES.map(([id, asset, label]) => nativeField(3,
-        elmAppIconOption(id, asset, label))),
-    ]);
-    const rootElement = concatBytes([
-      nativePath([1, 160982084], new Uint8Array()),
-      nativePath(
-        [2, 168772996],
-        concatBytes([
-          nativeField(
-            9,
-            concatBytes([nativeField(1, elmPoints(20)), nativeField(3,
-              elmPoints(32)), nativeField(7, elmPoints(16))]),
-          ),
-          nativeField(10, 3),
-          nativeField(12, 4),
-        ]),
-      ),
-      nativeField(3, elmText("App icon", 18, 6, nativeField(3, elmPoints(
-        16)))),
-      nativeField(3, iconRow),
-    ]);
-    const showSheet = concatBytes([nativePath([1, 1, 441573002, 4, 153515154,
-      172660663
-    ], rootElement), nativeField(4, 1)]);
-    return concatBytes([
-      nativePath([1, 1, 1], "App icon"),
-      nativePath([3, 1, 1], "Customize your app icon"),
-      nativePath([4, 443434441], showSheet),
-      nativePath([8, 1], 221),
-      nativeField(13, APP_ICON_ITEM_ID),
-    ]);
-  }
-
   function visitObjects(root, callback) {
     const stack = [root];
     while (stack.length) {
@@ -2042,17 +1898,17 @@
       const category = item.settingCategoryCollectionRenderer;
       if (!category || (category.categoryId !== 10135 && category
           .categoryId !== 10005)) continue;
-      let subSettings = category.subSettings;
       if (
-        !subSettings.some(
+        !category.subSettings.some(
           (sub) =>
           sub.settingBooleanRenderer?.enableServiceEndpoint
           ?.setClientSettingEndpoint?.settingData?.clientSettingEnum
           ?.item === 151,
         )
       ) {
-        subSettings = [
-          ...subSettings,
+        changed = true;
+        setField(category, "subSettings", [
+          ...category.subSettings,
           {
             settingBooleanRenderer: {
               itemId: 0,
@@ -2060,16 +1916,7 @@
               disableServiceEndpoint: endpoint(false),
             },
           },
-        ];
-      }
-      if (category.categoryId === 10005 && !hasAppIconSetting(subSettings)) {
-        subSettings = [...subSettings, {
-          settingActionRenderer: makeAppIconSetting()
-        }];
-      }
-      if (subSettings !== category.subSettings) {
-        changed = true;
-        setField(category, "subSettings", subSettings);
+        ]);
       }
     }
     for (const key of ["settingItems", "collectionItems"]) {

```
</details>

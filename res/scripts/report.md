生成时间：2026-12-18 16:13:21（北京时间 UTC+8）

## 统计

目录 22 · 资源 913 · 插件 194 · 脚本 515 · 其他 204
新增 0 · 更新 1 · 删除 0 · 无变化 903
下载失败 9 · 写入失败 0 · 格式化失败 0 · 上游空文件 0

## 异常

### 下载失败

- res/source/fmz200/config/XWebAds.snippet · HTTP 404 · HTTP 404
- res/source/fmz200/config/weibo.snippet · HTTP 404 · HTTP 404
- res/source/ZenmoFeiShi/config/Yt-zh.snippet · HTTP 404 · HTTP 404
- res/source/ZenmoFeiShi/js/pingme.js · HTTP 404 · HTTP 404
- res/source/ZenmoFeiShi/js/qqmusic.js · HTTP 404 · HTTP 404
- res/source/ZenmoFeiShi/js/wetalk.js · HTTP 404 · HTTP 404
- res/source/ZenmoFeiShi/js/youtube.response.js · HTTP 404 · HTTP 404
- res/source/ZenmoFeiShi/js/yt-sub-clean.js · HTTP 404 · HTTP 404
- res/source/ZenmoFeiShi/js/yt-zh-sub.js · HTTP 404 · HTTP 404


## 更新

- 原始 res/source/Hey-sayiwanna/config/AppleDirect.sgmodule · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,22 +1,9 @@
 #!name=Hey苹果直连！
-#!desc=v8：支持 iPadOS 17.4（只给 iPad 用）。主要功能：App Store、Apple Music、图书和云上贵州 iCloud 直连提速，拦掉苹果搜索广告。
+#!desc=v9：支持 iPadOS 17.4（只给 iPad 用）。主要功能：App Store、Apple Music、图书和云上贵州 iCloud 纯白名单直连提速。
 
 [Rule]
-# 1. 苹果无解析记录联邦学习域名、搜索广告归因与内置 iAd 广告秒断（零 DNS 查询、省掉 650ms DNS 与挂死等待）
+# 1. 苹果无解析记录联邦学习空域名秒断（零 DNS 查询、省掉 650ms 空解析等待；全部去广告与 iAd 规则已移交 Hey News！）
 DOMAIN,fides-pol.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN,api-adservices.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN-SUFFIX,qwapi.com,REJECT-NO-DROP,pre-matching
-DOMAIN,qwapi.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN-SUFFIX,iadsdk.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN-SUFFIX,iad.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN,prd-usw2-requestattribution-iad.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN-SUFFIX,iad-apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN-SUFFIX,advp.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN,iadcontent.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN,iadmoo.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN,iadworkbench.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN,banners.itunes.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN,apple.comscoreresearch.com,REJECT-NO-DROP,pre-matching
 
 # 2. App Store 与商店资源下载直连（严格按精确子域名放行，不写宽泛 apple.com / itunes.apple.com 后缀）
 DOMAIN-SUFFIX,apps.apple.com,DIRECT

```
</details>
- 处理 res/parsed/Hey-sayiwanna/config/AppleDirect.sgmodule · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,22 +1,9 @@
 #!name=Hey苹果直连！
-#!desc=v8：支持 iPadOS 17.4（只给 iPad 用）。主要功能：App Store、Apple Music、图书和云上贵州 iCloud 直连提速，拦掉苹果搜索广告。
+#!desc=v9：支持 iPadOS 17.4（只给 iPad 用）。主要功能：App Store、Apple Music、图书和云上贵州 iCloud 纯白名单直连提速。
 
 [Rule]
-# 1. 苹果无解析记录联邦学习域名、搜索广告归因与内置 iAd 广告秒断（零 DNS 查询、省掉 650ms DNS 与挂死等待）
+# 1. 苹果无解析记录联邦学习空域名秒断（零 DNS 查询、省掉 650ms 空解析等待；全部去广告与 iAd 规则已移交 Hey News！）
 DOMAIN,fides-pol.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN,api-adservices.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN-SUFFIX,qwapi.com,REJECT-NO-DROP,pre-matching
-DOMAIN,qwapi.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN-SUFFIX,iadsdk.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN-SUFFIX,iad.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN,prd-usw2-requestattribution-iad.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN-SUFFIX,iad-apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN-SUFFIX,advp.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN,iadcontent.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN,iadmoo.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN,iadworkbench.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN,banners.itunes.apple.com,REJECT-NO-DROP,pre-matching
-DOMAIN,apple.comscoreresearch.com,REJECT-NO-DROP,pre-matching
 
 # 2. App Store 与商店资源下载直连（严格按精确子域名放行，不写宽泛 apple.com / itunes.apple.com 后缀）
 DOMAIN-SUFFIX,apps.apple.com,DIRECT

```
</details>

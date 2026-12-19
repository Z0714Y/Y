生成时间：2026-12-19 19:00:03（北京时间 UTC+8）

## 统计

目录 22 · 资源 915 · 插件 194 · 脚本 517 · 其他 204
新增 2 · 更新 11 · 删除 2 · 无变化 891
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

- 原始 res/source/Hey-sayiwanna/config/TencentVideoAdBlock.plugin · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,27 +1,46 @@
 #!name = Hey腾讯视频！
-#!desc = v1.21：支持腾讯视频 9.04.90，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。主要功能：去除开屏、片头和暂停广告及首页信息流广告，精简详情页和个人中心。
+#!desc = v1.33：支持腾讯视频 9.05.06，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。修复：开屏预下载超时为 0 导致本地旧开屏缓存未自动覆盖清空、新版随心看激励广告挂件漏拦及 Loon 底栏参数漏传。自定义：插件参数。
 #!author = Hey-sayiwanna
 #!homepage = https://github.com/Hey-sayiwanna/Surge-Modules
 #!system = iOS
-#!date = 2026-12-07
+#!loon_version = 3.2.1(734)
+#!date = 2026-12-19
 #!tag = 去广告
 
+[Argument]
+tabbar = select,"自动","好片","首页+会员+我的","全部",tag=底栏样式,desc=自动（默认）：9.04.66 及以前精简为三格，之后的版本把「好物」换成「好片」
+
 [Rule]
-# 阻断需解密接口的 QUIC，防止 HTTP/3 绕过 MitM
-AND,((DOMAIN,i.video.qq.com),(PROTOCOL,QUIC)),REJECT
-AND,((DOMAIN,iacc.qq.com),(PROTOCOL,QUIC)),REJECT
-AND,((DOMAIN,config.ab.qq.com),(PROTOCOL,QUIC)),REJECT
-
-# 私有旁路调度域名（和 Surge 版相同）
-DOMAIN,iacc.stgw.qq.com,REJECT
-DOMAIN,tacc.video.qq.com,REJECT
-DOMAIN,v6-accvideo.wns.qq.com,REJECT
-DOMAIN,accvideo.wns.qq.com,REJECT
-DOMAIN,disp-qryapi.3g.qq.com,REJECT
+# 1. 阻断需解密接口的 QUIC，防止 HTTP/3 绕过 MitM（统一用 REJECT-NO-DROP 防高频降级干等）
+AND,((DOMAIN,i.video.qq.com),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN,iacc.qq.com),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN,config.ab.qq.com),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN,rdelivery.qq.com),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN-SUFFIX,l.qq.com),(NOT,((DOMAIN,fairplay.l.qq.com))),(PROTOCOL,QUIC)),REJECT-NO-DROP
+
+# 2. 腾讯 HTTPDNS、私有旁路调度、广点通开屏素材与第三方曝光监测秒断
+IP-CIDR,119.29.29.98/32,REJECT-NO-DROP,no-resolve
+DOMAIN,iacc.stgw.qq.com,REJECT-NO-DROP
+DOMAIN,tacc.video.qq.com,REJECT-NO-DROP
+DOMAIN,v6-accvideo.wns.qq.com,REJECT-NO-DROP
+DOMAIN,accvideo.wns.qq.com,REJECT-NO-DROP
+DOMAIN,disp-qryapi.3g.qq.com,REJECT-NO-DROP
+DOMAIN,pgdt.gtimg.cn,REJECT-NO-DROP
+DOMAIN,pgdt.ugdtimg.com,REJECT-NO-DROP
+DOMAIN,adsmind.gdtimg.com,REJECT-NO-DROP
+DOMAIN,adsmind.ugdtimg.com,REJECT-NO-DROP
+DOMAIN,qzs.gdtimg.com,REJECT-NO-DROP
+DOMAIN-SUFFIX,reachmax.cn,REJECT-NO-DROP
+DOMAIN-SUFFIX,miaozhen.com,REJECT-NO-DROP
+
+[Rewrite]
+^http:\/\/119\.29\.29\.98(?::[0-9]+)?\/ reject
+^https?:\/\/(?!fairplay\.)[^\/]+\.l\.qq\.com\/ reject-dict
 
 [Script]
-http-request ^https?:\/\/i\.video\.qq\.com\/(?:\?.*)?$ script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.21.js, requires-body=true, binary-body-mode=true, timeout=10, tag=腾讯视频请求去广告
-http-response ^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|config\.ab\.qq\.com\/tab\/GetTabRemoteConfig)(?:\?.*)?$ script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.21.js, requires-body=true, binary-body-mode=true, timeout=10, tag=腾讯视频二进制去广告
+http-request ^https?:\/\/i\.video\.qq\.com\/(?:\?.*)?$ script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.33.js, requires-body=true, binary-body-mode=true, timeout=10, argument=[{tabbar}], tag=腾讯视频请求去广告
+http-response ^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|config\.ab\.qq\.com\/tab\/GetTabRemoteConfig)(?:\?.*)?$ script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.33.js, requires-body=true, binary-body-mode=true, timeout=10, argument=[{tabbar}], tag=腾讯视频二进制去广告
+http-response ^https:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get(?:\?.*)?$ script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.33.js, requires-body=true, timeout=10, argument=[{tabbar}], tag=腾讯视频配置去广告
 
 [Mitm]
-hostname = i.video.qq.com, iacc.qq.com, config.ab.qq.com
+hostname = i.video.qq.com, iacc.qq.com, config.ab.qq.com, rdelivery.qq.com, *.l.qq.com, -fairplay.l.qq.com

```
</details>
- 处理 res/parsed/Hey-sayiwanna/config/TencentVideoAdBlock.plugin · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,27 +1,46 @@
 #!name = Hey腾讯视频！
-#!desc = v1.21：支持腾讯视频 9.04.90，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。主要功能：去除开屏、片头和暂停广告及首页信息流广告，精简详情页和个人中心。
+#!desc = v1.33：支持腾讯视频 9.05.06，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。修复：开屏预下载超时为 0 导致本地旧开屏缓存未自动覆盖清空、新版随心看激励广告挂件漏拦及 Loon 底栏参数漏传。自定义：插件参数。
 #!author = Hey-sayiwanna
 #!homepage = https://github.com/Hey-sayiwanna/Surge-Modules
 #!system = iOS
-#!date = 2026-12-07
+#!loon_version = 3.2.1(734)
+#!date = 2026-12-19
 #!tag = 去广告
 
+[Argument]
+tabbar = select,"自动","好片","首页+会员+我的","全部",tag=底栏样式,desc=自动（默认）：9.04.66 及以前精简为三格，之后的版本把「好物」换成「好片」
+
 [Rule]
-# 阻断需解密接口的 QUIC，防止 HTTP/3 绕过 MitM
-AND,((DOMAIN,i.video.qq.com),(PROTOCOL,QUIC)),REJECT
-AND,((DOMAIN,iacc.qq.com),(PROTOCOL,QUIC)),REJECT
-AND,((DOMAIN,config.ab.qq.com),(PROTOCOL,QUIC)),REJECT
-
-# 私有旁路调度域名（和 Surge 版相同）
-DOMAIN,iacc.stgw.qq.com,REJECT
-DOMAIN,tacc.video.qq.com,REJECT
-DOMAIN,v6-accvideo.wns.qq.com,REJECT
-DOMAIN,accvideo.wns.qq.com,REJECT
-DOMAIN,disp-qryapi.3g.qq.com,REJECT
+# 1. 阻断需解密接口的 QUIC，防止 HTTP/3 绕过 MitM（统一用 REJECT-NO-DROP 防高频降级干等）
+AND,((DOMAIN,i.video.qq.com),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN,iacc.qq.com),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN,config.ab.qq.com),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN,rdelivery.qq.com),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN-SUFFIX,l.qq.com),(NOT,((DOMAIN,fairplay.l.qq.com))),(PROTOCOL,QUIC)),REJECT-NO-DROP
+
+# 2. 腾讯 HTTPDNS、私有旁路调度、广点通开屏素材与第三方曝光监测秒断
+IP-CIDR,119.29.29.98/32,REJECT-NO-DROP,no-resolve
+DOMAIN,iacc.stgw.qq.com,REJECT-NO-DROP
+DOMAIN,tacc.video.qq.com,REJECT-NO-DROP
+DOMAIN,v6-accvideo.wns.qq.com,REJECT-NO-DROP
+DOMAIN,accvideo.wns.qq.com,REJECT-NO-DROP
+DOMAIN,disp-qryapi.3g.qq.com,REJECT-NO-DROP
+DOMAIN,pgdt.gtimg.cn,REJECT-NO-DROP
+DOMAIN,pgdt.ugdtimg.com,REJECT-NO-DROP
+DOMAIN,adsmind.gdtimg.com,REJECT-NO-DROP
+DOMAIN,adsmind.ugdtimg.com,REJECT-NO-DROP
+DOMAIN,qzs.gdtimg.com,REJECT-NO-DROP
+DOMAIN-SUFFIX,reachmax.cn,REJECT-NO-DROP
+DOMAIN-SUFFIX,miaozhen.com,REJECT-NO-DROP
+
+[Rewrite]
+^http:\/\/119\.29\.29\.98(?::[0-9]+)?\/ reject
+^https?:\/\/(?!fairplay\.)[^\/]+\.l\.qq\.com\/ reject-dict
 
 [Script]
-http-request ^https?:\/\/i\.video\.qq\.com\/(?:\?.*)?$ script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.21.js, requires-body=true, binary-body-mode=true, timeout=10, tag=腾讯视频请求去广告
-http-response ^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|config\.ab\.qq\.com\/tab\/GetTabRemoteConfig)(?:\?.*)?$ script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.21.js, requires-body=true, binary-body-mode=true, timeout=10, tag=腾讯视频二进制去广告
+http-request ^https?:\/\/i\.video\.qq\.com\/(?:\?.*)?$ script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.33.js, requires-body=true, binary-body-mode=true, timeout=10, argument=[{tabbar}], tag=腾讯视频请求去广告
+http-response ^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|config\.ab\.qq\.com\/tab\/GetTabRemoteConfig)(?:\?.*)?$ script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.33.js, requires-body=true, binary-body-mode=true, timeout=10, argument=[{tabbar}], tag=腾讯视频二进制去广告
+http-response ^https:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get(?:\?.*)?$ script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.33.js, requires-body=true, timeout=10, argument=[{tabbar}], tag=腾讯视频配置去广告
 
 [Mitm]
-hostname = i.video.qq.com, iacc.qq.com, config.ab.qq.com
+hostname = i.video.qq.com, iacc.qq.com, config.ab.qq.com, rdelivery.qq.com, *.l.qq.com, -fairplay.l.qq.com

```
</details>
- 原始 res/source/Hey-sayiwanna/config/TencentVideoAdBlock.sgmodule · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,5 +1,5 @@
 #!name=Hey腾讯视频！
-#!desc=v1.31：支持腾讯视频 9.04.90，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。主要功能：去除开屏、片头和暂停广告及首页信息流广告，精简详情页和个人中心（去掉「更多功能」），按版本自动改底栏：9.04.66 及以前开着模块冷启动两次，底栏只有首页、会员、我的三个图标；之后的版本把「好物」换成「好片」。自定义：模块参数 tabbar。
+#!desc=v1.33：支持腾讯视频 9.05.06，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。修复：开屏预下载超时为 0 导致本地旧开屏缓存未自动覆盖清空、新版随心看激励广告挂件漏拦。自定义：模块参数 tabbar。
 #!arguments=tabbar:自动
 #!arguments-desc=tabbar＝底栏：\n· 自动（默认）：按腾讯视频版本自动选——9.04.66 及以前冷启动两次后，底栏只有「首页 · 会员 · 我的」三个图标，之后的版本把「好物」换成「好片」；\n· 好片：只把「好物」换成「好片」；\n· 首页+会员+我的：底栏只有这三个图标（只在 9.04.66 及以前有效）；\n· 全部：底栏原样。\n（参数名只能用英文，这是 Surge 的规定，值照样写中文。）
 
@@ -12,13 +12,25 @@
 DOMAIN,v6-accvideo.wns.qq.com,REJECT-NO-DROP
 DOMAIN,accvideo.wns.qq.com,REJECT-NO-DROP
 DOMAIN,disp-qryapi.3g.qq.com,REJECT-NO-DROP
+# 广点通开屏图片与视频素材及第三方开屏曝光监测秒断
+DOMAIN,pgdt.gtimg.cn,REJECT-NO-DROP,pre-matching
+DOMAIN,pgdt.ugdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN,adsmind.gdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN,adsmind.ugdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN,qzs.gdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,reachmax.cn,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,miaozhen.com,REJECT-NO-DROP,pre-matching
+
+[Map Local]
+# 暂停/贴片/开屏兜底上报域名本地 0ms 返回空 JSON（严格豁免 fairplay.l.qq.com 会员 DRM 授权）
+^https?:\/\/(?!fairplay\.)[^\/]+\.l\.qq\.com\/ data-type=text data="{}" status-code=200 header="Content-Type:application/json"
 
 [Script]
-TxVideo-tRPC-Req = type=http-request,pattern=^https?:\/\/i\.video\.qq\.com\/(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=524288,timeout=10,argument="tabbar={{{tabbar}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.31.js,script-update-interval=86400
-TxVideo-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|config\.ab\.qq\.com\/tab\/GetTabRemoteConfig)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=2097152,timeout=10,argument="tabbar={{{tabbar}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.31.js,script-update-interval=86400
-TxVideo-RDelivery-Resp = type=http-response,pattern=^https:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get(?:\?.*)?$,requires-body=1,max-size=262144,timeout=10,argument="tabbar={{{tabbar}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.31.js,script-update-interval=86400
+TxVideo-tRPC-Req = type=http-request,pattern=^https?:\/\/i\.video\.qq\.com\/(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=524288,timeout=10,argument="tabbar={{{tabbar}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.33.js,script-update-interval=86400
+TxVideo-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|config\.ab\.qq\.com\/tab\/GetTabRemoteConfig)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=2097152,timeout=10,argument="tabbar={{{tabbar}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.33.js,script-update-interval=86400
+TxVideo-RDelivery-Resp = type=http-response,pattern=^https:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get(?:\?.*)?$,requires-body=1,max-size=262144,timeout=10,argument="tabbar={{{tabbar}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.33.js,script-update-interval=86400
 
 [MITM]
-hostname = %APPEND% i.video.qq.com,iacc.qq.com,config.ab.qq.com,rdelivery.qq.com
+hostname = %APPEND% -fairplay.l.qq.com,i.video.qq.com,iacc.qq.com,config.ab.qq.com,rdelivery.qq.com,*.l.qq.com
 h2 = true
 auto-quic-block = true

```
</details>
- 处理 res/parsed/Hey-sayiwanna/config/TencentVideoAdBlock.sgmodule · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,5 +1,5 @@
 #!name=Hey腾讯视频！
-#!desc=v1.31：支持腾讯视频 9.04.90，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。主要功能：去除开屏、片头和暂停广告及首页信息流广告，精简详情页和个人中心（去掉「更多功能」），按版本自动改底栏：9.04.66 及以前开着模块冷启动两次，底栏只有首页、会员、我的三个图标；之后的版本把「好物」换成「好片」。自定义：模块参数 tabbar。
+#!desc=v1.33：支持腾讯视频 9.05.06，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。修复：开屏预下载超时为 0 导致本地旧开屏缓存未自动覆盖清空、新版随心看激励广告挂件漏拦。自定义：模块参数 tabbar。
 #!arguments=tabbar:自动
 #!arguments-desc=tabbar＝底栏：\n· 自动（默认）：按腾讯视频版本自动选——9.04.66 及以前冷启动两次后，底栏只有「首页 · 会员 · 我的」三个图标，之后的版本把「好物」换成「好片」；\n· 好片：只把「好物」换成「好片」；\n· 首页+会员+我的：底栏只有这三个图标（只在 9.04.66 及以前有效）；\n· 全部：底栏原样。\n（参数名只能用英文，这是 Surge 的规定，值照样写中文。）
 
@@ -12,13 +12,25 @@
 DOMAIN,v6-accvideo.wns.qq.com,REJECT-NO-DROP
 DOMAIN,accvideo.wns.qq.com,REJECT-NO-DROP
 DOMAIN,disp-qryapi.3g.qq.com,REJECT-NO-DROP
+# 广点通开屏图片与视频素材及第三方开屏曝光监测秒断
+DOMAIN,pgdt.gtimg.cn,REJECT-NO-DROP,pre-matching
+DOMAIN,pgdt.ugdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN,adsmind.gdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN,adsmind.ugdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN,qzs.gdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,reachmax.cn,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,miaozhen.com,REJECT-NO-DROP,pre-matching
+
+[Map Local]
+# 暂停/贴片/开屏兜底上报域名本地 0ms 返回空 JSON（严格豁免 fairplay.l.qq.com 会员 DRM 授权）
+^https?:\/\/(?!fairplay\.)[^\/]+\.l\.qq\.com\/ data-type=text data="{}" status-code=200 header="Content-Type:application/json"
 
 [Script]
-TxVideo-tRPC-Req = type=http-request,pattern=^https?:\/\/i\.video\.qq\.com\/(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=524288,timeout=10,argument="tabbar={{{tabbar}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.31.js,script-update-interval=86400
-TxVideo-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|config\.ab\.qq\.com\/tab\/GetTabRemoteConfig)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=2097152,timeout=10,argument="tabbar={{{tabbar}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.31.js,script-update-interval=86400
-TxVideo-RDelivery-Resp = type=http-response,pattern=^https:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get(?:\?.*)?$,requires-body=1,max-size=262144,timeout=10,argument="tabbar={{{tabbar}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.31.js,script-update-interval=86400
+TxVideo-tRPC-Req = type=http-request,pattern=^https?:\/\/i\.video\.qq\.com\/(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=524288,timeout=10,argument="tabbar={{{tabbar}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.33.js,script-update-interval=86400
+TxVideo-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|config\.ab\.qq\.com\/tab\/GetTabRemoteConfig)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=2097152,timeout=10,argument="tabbar={{{tabbar}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.33.js,script-update-interval=86400
+TxVideo-RDelivery-Resp = type=http-response,pattern=^https:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get(?:\?.*)?$,requires-body=1,max-size=262144,timeout=10,argument="tabbar={{{tabbar}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.surge.v1.33.js,script-update-interval=86400
 
 [MITM]
-hostname = %APPEND% i.video.qq.com,iacc.qq.com,config.ab.qq.com,rdelivery.qq.com
+hostname = %APPEND% -fairplay.l.qq.com,i.video.qq.com,iacc.qq.com,config.ab.qq.com,rdelivery.qq.com,*.l.qq.com
 h2 = true
 auto-quic-block = true

```
</details>
- 原始 res/source/Hey-sayiwanna/config/TencentVideoHD-iPad.plugin · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,10 +1,10 @@
 #!name = Hey腾讯视频HD！
-#!desc = v1.21：支持腾讯视频 HD（iPad）9.04.90，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。主要功能：去除开屏、暂停和页面广告，加快冷启动。自定义：插件参数里可隐藏个人中心「更多功能」。
+#!desc = v1.23：支持腾讯视频 HD（iPad）9.04.90，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。修复：开屏预下载超时为 0 导致本地旧开屏缓存未自动覆盖清空、随心看激励广告挂件漏拦。自定义：插件参数里可隐藏个人中心「更多功能」。
 #!author = Hey-sayiwanna
 #!homepage = https://github.com/Hey-sayiwanna/Surge-Modules
 #!system = iPadOS
 #!loon_version = 3.2.1(734)
-#!date = 2026-12-07
+#!date = 2026-12-19
 #!tag = 去广告
 
 [Argument]
@@ -12,22 +12,29 @@
 
 [Rule]
 # 阻断需解密接口的 QUIC（防止 HTTP/3 绕过 MitM，同时显式豁免 fairplay.l.qq.com 会员视频 DRM 授权）
-AND,((DOMAIN,i.video.qq.com),(PROTOCOL,QUIC)),REJECT
-AND,((DOMAIN,iacc.qq.com),(PROTOCOL,QUIC)),REJECT
-AND,((DOMAIN,bypass.video.qq.com),(PROTOCOL,QUIC)),REJECT
-AND,((DOMAIN-SUFFIX,l.qq.com),(NOT,((DOMAIN,fairplay.l.qq.com))),(PROTOCOL,QUIC)),REJECT
+AND,((DOMAIN,i.video.qq.com),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN,iacc.qq.com),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN,bypass.video.qq.com),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN-SUFFIX,l.qq.com),(NOT,((DOMAIN,fairplay.l.qq.com))),(PROTOCOL,QUIC)),REJECT-NO-DROP
 
 # 腾讯私有 HTTPDNS（119.29.29.98）与私有旁路调度 / 超时黑洞域名拦截
-IP-CIDR,119.29.29.98/32,REJECT,no-resolve
-DOMAIN,iacc.stgw.qq.com,REJECT
-DOMAIN,tacc.video.qq.com,REJECT
-DOMAIN,v6-accvideo.wns.qq.com,REJECT
-DOMAIN,accvideo.wns.qq.com,REJECT
-DOMAIN,disp-qryapi.3g.qq.com,REJECT
-DOMAIN,omgid.qq.com,REJECT
-DOMAIN,apd-pcdnvodstat.teg.tencent-cloud.net,REJECT
-DOMAIN,iacc.rec.qq.com,REJECT
-DOMAIN,trace.inlong.qq.com,REJECT
+IP-CIDR,119.29.29.98/32,REJECT-NO-DROP,no-resolve
+DOMAIN,iacc.stgw.qq.com,REJECT-NO-DROP
+DOMAIN,tacc.video.qq.com,REJECT-NO-DROP
+DOMAIN,v6-accvideo.wns.qq.com,REJECT-NO-DROP
+DOMAIN,accvideo.wns.qq.com,REJECT-NO-DROP
+DOMAIN,disp-qryapi.3g.qq.com,REJECT-NO-DROP
+DOMAIN,omgid.qq.com,REJECT-NO-DROP
+DOMAIN,apd-pcdnvodstat.teg.tencent-cloud.net,REJECT-NO-DROP
+DOMAIN,iacc.rec.qq.com,REJECT-NO-DROP
+DOMAIN,trace.inlong.qq.com,REJECT-NO-DROP
+DOMAIN,pgdt.gtimg.cn,REJECT-NO-DROP
+DOMAIN,pgdt.ugdtimg.com,REJECT-NO-DROP
+DOMAIN,adsmind.gdtimg.com,REJECT-NO-DROP
+DOMAIN,adsmind.ugdtimg.com,REJECT-NO-DROP
+DOMAIN,qzs.gdtimg.com,REJECT-NO-DROP
+DOMAIN-SUFFIX,reachmax.cn,REJECT-NO-DROP
+DOMAIN-SUFFIX,miaozhen.com,REJECT-NO-DROP
 
 # 腾讯视频核心接口、鉴权起播与流媒体 CDN 直连快速通道
 DOMAIN,i.video.qq.com,DIRECT
@@ -64,7 +71,7 @@
 ^https?:\/\/(?!fairplay\.)[^\/]+\.l\.qq\.com\/ reject-dict
 
 [Script]
-http-response ^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|bypass\.video\.qq\.com\/[^?]*)(?:\?.*)?$ script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.ipad.v1.21.js, requires-body=true, binary-body-mode=true, timeout=10, argument=[{drop_more}], tag=腾讯视频HD二进制去广告
+http-response ^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|bypass\.video\.qq\.com\/[^?]*)(?:\?.*)?$ script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.ipad.v1.23.js, requires-body=true, binary-body-mode=true, timeout=10, argument=[{drop_more}], tag=腾讯视频HD二进制去广告
 
 [Mitm]
 hostname = i.video.qq.com, iacc.qq.com, bypass.video.qq.com, *.l.qq.com, -fairplay.l.qq.com

```
</details>
- 处理 res/parsed/Hey-sayiwanna/config/TencentVideoHD-iPad.plugin · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,10 +1,10 @@
 #!name = Hey腾讯视频HD！
-#!desc = v1.21：支持腾讯视频 HD（iPad）9.04.90，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。主要功能：去除开屏、暂停和页面广告，加快冷启动。自定义：插件参数里可隐藏个人中心「更多功能」。
+#!desc = v1.23：支持腾讯视频 HD（iPad）9.04.90，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。修复：开屏预下载超时为 0 导致本地旧开屏缓存未自动覆盖清空、随心看激励广告挂件漏拦。自定义：插件参数里可隐藏个人中心「更多功能」。
 #!author = Hey-sayiwanna
 #!homepage = https://github.com/Hey-sayiwanna/Surge-Modules
 #!system = iPadOS
 #!loon_version = 3.2.1(734)
-#!date = 2026-12-07
+#!date = 2026-12-19
 #!tag = 去广告
 
 [Argument]
@@ -12,22 +12,29 @@
 
 [Rule]
 # 阻断需解密接口的 QUIC（防止 HTTP/3 绕过 MitM，同时显式豁免 fairplay.l.qq.com 会员视频 DRM 授权）
-AND,((DOMAIN,i.video.qq.com),(PROTOCOL,QUIC)),REJECT
-AND,((DOMAIN,iacc.qq.com),(PROTOCOL,QUIC)),REJECT
-AND,((DOMAIN,bypass.video.qq.com),(PROTOCOL,QUIC)),REJECT
-AND,((DOMAIN-SUFFIX,l.qq.com),(NOT,((DOMAIN,fairplay.l.qq.com))),(PROTOCOL,QUIC)),REJECT
+AND,((DOMAIN,i.video.qq.com),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN,iacc.qq.com),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN,bypass.video.qq.com),(PROTOCOL,QUIC)),REJECT-NO-DROP
+AND,((DOMAIN-SUFFIX,l.qq.com),(NOT,((DOMAIN,fairplay.l.qq.com))),(PROTOCOL,QUIC)),REJECT-NO-DROP
 
 # 腾讯私有 HTTPDNS（119.29.29.98）与私有旁路调度 / 超时黑洞域名拦截
-IP-CIDR,119.29.29.98/32,REJECT,no-resolve
-DOMAIN,iacc.stgw.qq.com,REJECT
-DOMAIN,tacc.video.qq.com,REJECT
-DOMAIN,v6-accvideo.wns.qq.com,REJECT
-DOMAIN,accvideo.wns.qq.com,REJECT
-DOMAIN,disp-qryapi.3g.qq.com,REJECT
-DOMAIN,omgid.qq.com,REJECT
-DOMAIN,apd-pcdnvodstat.teg.tencent-cloud.net,REJECT
-DOMAIN,iacc.rec.qq.com,REJECT
-DOMAIN,trace.inlong.qq.com,REJECT
+IP-CIDR,119.29.29.98/32,REJECT-NO-DROP,no-resolve
+DOMAIN,iacc.stgw.qq.com,REJECT-NO-DROP
+DOMAIN,tacc.video.qq.com,REJECT-NO-DROP
+DOMAIN,v6-accvideo.wns.qq.com,REJECT-NO-DROP
+DOMAIN,accvideo.wns.qq.com,REJECT-NO-DROP
+DOMAIN,disp-qryapi.3g.qq.com,REJECT-NO-DROP
+DOMAIN,omgid.qq.com,REJECT-NO-DROP
+DOMAIN,apd-pcdnvodstat.teg.tencent-cloud.net,REJECT-NO-DROP
+DOMAIN,iacc.rec.qq.com,REJECT-NO-DROP
+DOMAIN,trace.inlong.qq.com,REJECT-NO-DROP
+DOMAIN,pgdt.gtimg.cn,REJECT-NO-DROP
+DOMAIN,pgdt.ugdtimg.com,REJECT-NO-DROP
+DOMAIN,adsmind.gdtimg.com,REJECT-NO-DROP
+DOMAIN,adsmind.ugdtimg.com,REJECT-NO-DROP
+DOMAIN,qzs.gdtimg.com,REJECT-NO-DROP
+DOMAIN-SUFFIX,reachmax.cn,REJECT-NO-DROP
+DOMAIN-SUFFIX,miaozhen.com,REJECT-NO-DROP
 
 # 腾讯视频核心接口、鉴权起播与流媒体 CDN 直连快速通道
 DOMAIN,i.video.qq.com,DIRECT
@@ -64,7 +71,7 @@
 ^https?:\/\/(?!fairplay\.)[^\/]+\.l\.qq\.com\/ reject-dict
 
 [Script]
-http-response ^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|bypass\.video\.qq\.com\/[^?]*)(?:\?.*)?$ script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.ipad.v1.21.js, requires-body=true, binary-body-mode=true, timeout=10, argument=[{drop_more}], tag=腾讯视频HD二进制去广告
+http-response ^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|bypass\.video\.qq\.com\/[^?]*)(?:\?.*)?$ script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.ipad.v1.23.js, requires-body=true, binary-body-mode=true, timeout=10, argument=[{drop_more}], tag=腾讯视频HD二进制去广告
 
 [Mitm]
 hostname = i.video.qq.com, iacc.qq.com, bypass.video.qq.com, *.l.qq.com, -fairplay.l.qq.com

```
</details>
- 原始 res/source/Hey-sayiwanna/config/TencentVideoHD-iPad.sgmodule · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,5 +1,5 @@
 #!name=Hey腾讯视频HD！
-#!desc=v1.21：支持腾讯视频 HD（iPad）9.04.90，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。主要功能：去除开屏、暂停和页面广告，加快冷启动。自定义：模块参数里可隐藏个人中心「更多功能」、切换脚本引擎。
+#!desc=v1.23：支持腾讯视频 HD（iPad）9.04.90，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。修复：开屏预下载超时为 0 导致本地旧开屏缓存未自动覆盖清空、随心看激励广告挂件漏拦。自定义：模块参数里可隐藏个人中心「更多功能」、切换脚本引擎。
 #!arguments=drop_more:1,engine:jsc
 #!arguments-desc=drop_more: 是否隐藏个人中心底部“更多功能”区域（1=隐藏，0=保留）\nengine: 脚本引擎（jsc=默认，最快，每个请求少排队约 0.2–0.4 秒；webview=稳妥。如果 Surge 提示脚本内存过多或去广告失效，改成 webview 即可，不用重新推送）
 
@@ -16,6 +16,13 @@
 DOMAIN,apd-pcdnvodstat.teg.tencent-cloud.net,REJECT-NO-DROP
 DOMAIN,iacc.rec.qq.com,REJECT-NO-DROP
 DOMAIN,trace.inlong.qq.com,REJECT-NO-DROP
+DOMAIN,pgdt.gtimg.cn,REJECT-NO-DROP,pre-matching
+DOMAIN,pgdt.ugdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN,adsmind.gdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN,adsmind.ugdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN,qzs.gdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,reachmax.cn,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,miaozhen.com,REJECT-NO-DROP,pre-matching
 # 腾讯视频核心接口、鉴权起播与流媒体 CDN 免 DNS 直连快速通道（跳过 GEOIP CN 同步解析锁，消除并发排队）
 DOMAIN,i.video.qq.com,DIRECT
 DOMAIN,iacc.qq.com,DIRECT
@@ -50,7 +57,7 @@
 ^https?:\/\/(?!fairplay\.)[^\/]+\.l\.qq\.com\/ data-type=text data="{}" status-code=200 header="Content-Type:application/json"
 
 [Script]
-TxVideoHD-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|bypass\.video\.qq\.com\/[^?]*)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=1048576,timeout=8,engine={{{engine}}},argument="drop_more={{{drop_more}}}&own_splash=0",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.ipad.v1.21.js,script-update-interval=86400
+TxVideoHD-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|bypass\.video\.qq\.com\/[^?]*)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=1048576,timeout=8,engine={{{engine}}},argument="drop_more={{{drop_more}}}&own_splash=0",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.ipad.v1.23.js,script-update-interval=86400
 
 [MITM]
 hostname = %INSERT% -fairplay.l.qq.com, i.video.qq.com, iacc.qq.com, bypass.video.qq.com, *.l.qq.com

```
</details>
- 处理 res/parsed/Hey-sayiwanna/config/TencentVideoHD-iPad.sgmodule · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,5 +1,5 @@
 #!name=Hey腾讯视频HD！
-#!desc=v1.21：支持腾讯视频 HD（iPad）9.04.90，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。主要功能：去除开屏、暂停和页面广告，加快冷启动。自定义：模块参数里可隐藏个人中心「更多功能」、切换脚本引擎。
+#!desc=v1.23：支持腾讯视频 HD（iPad）9.04.90，基于 TG@ZenMoFiShi 的腾讯视频去广告修改。修复：开屏预下载超时为 0 导致本地旧开屏缓存未自动覆盖清空、随心看激励广告挂件漏拦。自定义：模块参数里可隐藏个人中心「更多功能」、切换脚本引擎。
 #!arguments=drop_more:1,engine:jsc
 #!arguments-desc=drop_more: 是否隐藏个人中心底部“更多功能”区域（1=隐藏，0=保留）\nengine: 脚本引擎（jsc=默认，最快，每个请求少排队约 0.2–0.4 秒；webview=稳妥。如果 Surge 提示脚本内存过多或去广告失效，改成 webview 即可，不用重新推送）
 
@@ -16,6 +16,13 @@
 DOMAIN,apd-pcdnvodstat.teg.tencent-cloud.net,REJECT-NO-DROP
 DOMAIN,iacc.rec.qq.com,REJECT-NO-DROP
 DOMAIN,trace.inlong.qq.com,REJECT-NO-DROP
+DOMAIN,pgdt.gtimg.cn,REJECT-NO-DROP,pre-matching
+DOMAIN,pgdt.ugdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN,adsmind.gdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN,adsmind.ugdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN,qzs.gdtimg.com,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,reachmax.cn,REJECT-NO-DROP,pre-matching
+DOMAIN-SUFFIX,miaozhen.com,REJECT-NO-DROP,pre-matching
 # 腾讯视频核心接口、鉴权起播与流媒体 CDN 免 DNS 直连快速通道（跳过 GEOIP CN 同步解析锁，消除并发排队）
 DOMAIN,i.video.qq.com,DIRECT
 DOMAIN,iacc.qq.com,DIRECT
@@ -50,7 +57,7 @@
 ^https?:\/\/(?!fairplay\.)[^\/]+\.l\.qq\.com\/ data-type=text data="{}" status-code=200 header="Content-Type:application/json"
 
 [Script]
-TxVideoHD-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|bypass\.video\.qq\.com\/[^?]*)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=1048576,timeout=8,engine={{{engine}}},argument="drop_more={{{drop_more}}}&own_splash=0",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.ipad.v1.21.js,script-update-interval=86400
+TxVideoHD-Binary-Resp = type=http-response,pattern=^https?:\/\/(?:i\.video\.qq\.com\/|iacc\.qq\.com\/|bypass\.video\.qq\.com\/[^?]*)(?:\?.*)?$,requires-body=1,binary-body-mode=1,max-size=1048576,timeout=8,engine={{{engine}}},argument="drop_more={{{drop_more}}}&own_splash=0",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/Txvideoad.ipad.v1.23.js,script-update-interval=86400
 
 [MITM]
 hostname = %INSERT% -fairplay.l.qq.com, i.video.qq.com, iacc.qq.com, bypass.video.qq.com, *.l.qq.com

```
</details>
- 原始 res/source/Hey-sayiwanna/js/Txvideoad.ipad.v1.21.js · 删除成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,1005 +0,0 @@
-/* Txvideoad.ipad.v1.21.js（v1.21：删除顶部频道栏里被强推的新剧 / 活动专题标签；原位兼容 Loon 插件对象参数与二进制 Uint8Array 响应，Surge 下行为完全不变） */
-(() => {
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
-   判定（必须同时满足）：频道条目（带 navi_addchan_btn_）+ 字段5=1（默认放进标签栏）+ 字段7=2（网页频道）+ 字段13 的网址是 /s/topic/ 或 /magic-act/ 专题页。
-   只在 GetChannelList 响应（含 EditChannelListActivity）里生效；任何解析不确定都原样放行。 */
-function txChanClean(b, s0, e0) {
-  const KEY = [110, 97, 118, 105, 95, 97, 100, 100, 99, 104, 97, 110, 95, 98, 116, 110, 95];
-  function hasKey(s, e) {
-    const lim = e - KEY.length;
-    for (let i = s; (i = b.indexOf(110, i)) >= 0 && i <= lim; i++) {
-      let ok = true;
-      for (let j = 1; j < KEY.length; j++) if (b[i + j] !== KEY[j]) { ok = false; break; }
-      if (ok) return true;
-    }
-    return false;
-  }
-  let P = 0;
-  function rd(p, e) {
-    let x = 0, m = 1, c;
-    do { if (p >= e || m > 72057594037927936) return -1; c = b[p++]; x += (c & 127) * m; m *= 128; } while (c & 128);
-    P = p; return x;
-  }
-  function fields(s, e) {
-    const out = []; let p = s;
-    while (p < e) {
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
-    if (!fs) return null;
-    const parts = []; let last = s, changed = false;
-    for (const x of fs) {
-      if (x.w !== 2 || !hasKey(x.vs, x.e)) continue;
-      let rep;
-      if (pushedTab(x)) rep = new Uint8Array(0);
-      else { const r = walk(x.vs, x.e, d + 1); if (!r) continue; rep = cat([enc(x.f * 8 + 2), enc(r.length), r]); }
-      parts.push(b.subarray(last, x.s)); parts.push(rep); last = x.e; changed = true;
-    }
-    if (!changed) return null;
-    parts.push(b.subarray(last, e));
-    return cat(parts);
-  }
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
-})();

```
</details>
- 处理 res/parsed/Hey-sayiwanna/js/Txvideoad.ipad.v1.21.js · 删除成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,1871 +0,0 @@
-/* Txvideoad.ipad.v1.21.js（v1.21：删除顶部频道栏里被强推的新剧 / 活动专题标签；原位兼容 Loon 插件对象参数与二进制 Uint8Array 响应，Surge 下行为完全不变） */
-(() => {
-  const _normU8 = u => (u && u.byteOffset === 0 && u.byteLength === u.buffer
-    .byteLength) ? u : new Uint8Array(u);
-  let _done = o => $done((o && o.body instanceof Uint8Array) ? {
-    body: _normU8(o.body)
-  } : o);
-
-  function _holdUntil(name, def, usedKey, fallback) {
-    const _now = Date.now();
-    let _hold = def;
-    if (typeof $argument === "object" && $argument !== null && name in
-      $argument) {
-      const _n = Number($argument[name]);
-      if (!Number.isNaN(_n)) _hold = Math.min(6000, _n);
-    } else if (typeof $argument === "string") {
-      const _m = new RegExp("(?:^|&)" + name + "=(\\d{1,5})(?:&|$)").exec(
-        $argument);
-      if (_m) _hold = Math.min(6000, Number(_m[1]));
-    }
-    if (!(_hold > 0) || typeof setTimeout !== "function") return;
-    let _lt = 0,
-      _used = "";
-    try {
-      _lt = Number($persistentStore.read("txhd_launch_ts") || 0);
-      _used = String($persistentStore.read(usedKey) || "");
-    } catch (err) {
-      return;
-    }
-    let _target = 0;
-    if (_lt > 0 && _now - _lt >= 0 && _now - _lt < 8000) {
-      if (_used === String(_lt)) return;
-      try {
-        $persistentStore.write(String(_lt), usedKey);
-      } catch (err) {}
-      _target = _lt + _hold;
-    } else if (fallback > 0) {
-      _target = _now + Math.max(0, _hold - fallback);
-    }
-    if (!(_target > _now)) return;
-    const _real = _done;
-    _done = o => setTimeout(() => _real(o), Math.max(0, _target - Date
-  .now()));
-  }
-  if (typeof $request !== "undefined" && $request &&
-    /^https?:\/\/rdelivery\.qq\.com\/v1\/sdkconfig\/get/.test($request.url ||
-      "")) {
-    const _rh = $request.headers || {};
-    let _rua = "";
-    for (const k in _rh)
-      if (k.toLowerCase() === "user-agent") {
-        _rua = String(_rh[k] || "");
-        break;
-      }
-    if (/live4iphone|qqlive/i.test(_rua)) {
-      try {
-        $persistentStore.write(String(Date.now()), "txhd_launch_ts");
-      } catch (err) {}
-    }
-    _done({});
-    return;
-  }
-  if (typeof $response === "undefined" || !$response) {
-    _done({});
-    return;
-  }
-  const _raw0 = $response.bodyBytes !== undefined ? $response.bodyBytes :
-    $response.body;
-  if (!_raw0) {
-    _done({});
-    return;
-  }
-  const _b0 = _raw0 instanceof Uint8Array ? _raw0 : (
-    _raw0 instanceof ArrayBuffer ? new Uint8Array(_raw0) : (ArrayBuffer
-      .isView(_raw0) ? new Uint8Array(_raw0.buffer, _raw0.byteOffset, _raw0
-        .byteLength) : null));
-  if (!_b0 || _b0.length < 100) {
-    _done({});
-    return;
-  }
-
-  function _hasAscii(b, s, e, str) {
-    const c0 = str.charCodeAt(0),
-      m = str.length,
-      lim = e - m;
-    if (lim < s) return false;
-    let i = s;
-    outer: while ((i = b.indexOf(c0, i)) >= 0 && i <= lim) {
-      for (let j = 1; j < m; j++)
-        if (b[i + j] !== str.charCodeAt(j)) {
-          i++;
-          continue outer;
-        }
-      return true;
-    }
-    return false;
-  }
-  const _url = (typeof $request !== "undefined" && $request && $request
-    .url) || "";
-  const _host = (_url.split("/")[2] || "").split(":")[0];
-  if (_host === "i.video.qq.com") {
-    if (_b0[0] === 0x09 && _b0[1] === 0x30) {
-      const _hsP = 16 + ((_b0[8] << 8) | _b0[9]);
-      if (_b0.length > 300 && _hasAscii(_b0, _hsP, Math.min(_b0.length, _hsP +
-          6000), "ad_report_params") && _hasAscii(_b0, _hsP, _b0.length,
-          "#aid:")) {
-        let _rp = null;
-        try {
-          _rp = onSplashPreload(_b0);
-        } catch (err) {
-          _rp = null;
-        }
-        if (!_rp) {
-          try {
-            _rp = ownSplashEmpty(_b0, _hsP);
-          } catch (err) {
-            _rp = null;
-          }
-          ownSplashMark(false);
-        }
-        if (!_rp) {
-          _done({});
-          return;
-        }
-        _done(typeof $task !== "undefined" ? {
-          bodyBytes: toBuf(_rp)
-        } : {
-          body: _rp
-        });
-        return;
-      }
-      const _hsC = 16 + ((_b0[8] << 8) | _b0[9]);
-      if (_b0.length > 4500 && isChanList(_b0, _hsC)) {
-        let _rc = null;
-        try {
-          _rc = txChanFrame(_b0);
-        } catch (err) {
-          _rc = null;
-        }
-        if (!_rc) {
-          _done({});
-          return;
-        }
-        _done(typeof $task !== "undefined" ? {
-          bodyBytes: toBuf(_rc)
-        } : {
-          body: _rc
-        });
-        return;
-      }
-      const _hs0 = 16 + ((_b0[8] << 8) | _b0[9]);
-      if (_b0.length > 50000 && _hasAscii(_b0, Math.max(_hs0, _b0.length -
-          40000), _b0.length, "ChannelTopBarInfo")) {
-        _holdUntil("home_hold", 0, "txhd_home_used", 0);
-      }
-      if (_b0.length < 4500) {
-        _done({});
-        return;
-      }
-      const _hl = (_b0[8] << 8) | _b0[9],
-        _hs = 16 + _hl;
-      if (_b0.length - _hs < 64) {
-        _done({});
-        return;
-      }
-      const _he = Math.min(_b0.length, _hs + 260);
-      if (_hasAscii(_b0, _hs, _he, "pb.GetTabListRsp") || _hasAscii(_b0, _hs,
-          _he, "pb.PBChannelListResponse")) {
-        _done({});
-        return;
-      }
-      if (
-        !_hasAscii(_b0, _hs, _b0.length, "Ad") &&
-        !_hasAscii(_b0, _hs, _b0.length, "VIPActivityEntry") &&
-        !_hasAscii(_b0, _hs, _b0.length, "mod_trailer_ad") &&
-        !_hasAscii(_b0, _hs, _b0.length, "mod_recommend_ad") &&
-        !_hasAscii(_b0, _hs, _b0.length, "personal_center_page") &&
-        !_hasAscii(_b0, _hs, _b0.length, "ad_block_") &&
-        !_hasAscii(_b0, _hs, _b0.length, "mod_ad")
-      ) {
-        _done({});
-        return;
-      }
-    } else if (_b0[0] !== 0x1f || _b0[1] !== 0x8b) {
-      _done({});
-      return;
-    }
-  } else if (_host === "iacc.qq.com") {
-    if (_b0[0] !== 0x13 || _b0[_b0.length - 1] !== 0x03) {
-      _done({});
-      return;
-    }
-    const _cmd = (_b0[8] << 16) | (_b0[9] << 8) | _b0[10];
-    if (_cmd !== 129196 && _cmd !== 129513 && _cmd !== 129279) {
-      _done({});
-      return;
-    }
-  } else if (_host === "bypass.video.qq.com") {
-    if (_b0[0] !== 0x1f && _b0[0] !== 0x0a) {
-      _done({});
-      return;
-    }
-  } else if (_host === "config.ab.qq.com") {
-    if (!/\/tab\/GetTabRemoteConfig(?:\?|$)/.test(_url)) {
-      _done({});
-      return;
-    }
-    const _h = ($request && $request.headers) || {};
-    let _ua = "";
-    for (const k in _h)
-      if (k.toLowerCase() === "user-agent") {
-        _ua = String(_h[k] || "");
-        break;
-      }
-    if (!/live4iphone|qqlive/i.test(_ua)) {
-      _done({});
-      return;
-    }
-    _holdUntil("ab_hold", 0, "txhd_ab_used", 800);
-  } else {
-    _done({});
-    return;
-  }
-  const _argRaw = typeof $argument === "string" ? $argument : "";
-  const ENABLE_DROP_MORE = (typeof $argument === "object" && $argument !==
-      null && "drop_more" in $argument) ?
-    !($argument.drop_more === false || $argument.drop_more === 0 || $argument
-      .drop_more === "0" || $argument.drop_more === "false") :
-    !/(?:^|&)drop_more=(?:0|false)(?:&|$)/.test(_argRaw);
-  const AD_ANY = [
-    "AdResponseInfo",
-    "InnerAdPromotionEventList",
-    "InnerAdCommonPromotionEventActivityList",
-    "InnerAdItem",
-    "InnerAdOperateCarouselExtraInfo",
-    "LoadingConfig",
-    "PreloadResourceInfo",
-    "AdFeedInfo",
-    "AdFocusPoster",
-    "AdFeedVideoPoster",
-    "AdFeedImagePoster",
-    "VIPActivityEntry"
-  ];
-  const DROP_MODULES = ENABLE_DROP_MORE ? ["user_center_more_function"] : [];
-  const MARKERS = [
-    "AdFeed",
-    "AdFocusPoster",
-    "AdResponseInfo",
-    "InnerAd",
-    "VIPActivityEntry",
-    "LoadingConfig",
-    "PreloadResourceInfo",
-    "mod_trailer_ad",
-    "mod_recommend_ad",
-    "_ad",
-    "adfeed",
-    "ad_block_",
-    "mod_ad"
-  ].concat(DROP_MODULES);
-  const DROP = {};
-  /* v1.21：顶部频道栏「强推专题标签」删除（新剧 / 活动专题频道被服务器标成默认频道后，App 会自动插进你的标签栏）。
-     判定（必须同时满足）：频道条目（带 navi_addchan_btn_）+ 字段5=1（默认放进标签栏）+ 字段7=2（网页频道）+ 字段13 的网址是 /s/topic/ 或 /magic-act/ 专题页。
-     只在 GetChannelList 响应（含 EditChannelListActivity）里生效；任何解析不确定都原样放行。 */
-  function txChanClean(b, s0, e0) {
-    const KEY = [110, 97, 118, 105, 95, 97, 100, 100, 99, 104, 97, 110, 95,
-      98, 116, 110, 95
-    ];
-
-    function hasKey(s, e) {
-      const lim = e - KEY.length;
-      for (let i = s;
-        (i = b.indexOf(110, i)) >= 0 && i <= lim; i++) {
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
-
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
-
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
-          out.push({
-            f: f,
-            w: w,
-            s: ts,
-            vs: p,
-            e: P,
-            v: v
-          });
-          p = P;
-        } else if (w === 2) {
-          const l = rd(p, e);
-          if (l < 0 || P + l > e) return null;
-          out.push({
-            f: f,
-            w: w,
-            s: ts,
-            vs: P,
-            e: P + l
-          });
-          p = P + l;
-        } else if (w === 1 || w === 5) {
-          const n = w === 1 ? 8 : 4;
-          if (p + n > e) return null;
-          out.push({
-            f: f,
-            w: w,
-            s: ts,
-            vs: p,
-            e: p + n
-          });
-          p += n;
-        } else return null;
-      }
-      return p === e ? out : null;
-    }
-
-    function enc(v) {
-      const a = [];
-      while (v >= 128) {
-        a.push((v % 128) | 128);
-        v = Math.floor(v / 128);
-      }
-      a.push(v);
-      return new Uint8Array(a);
-    }
-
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
-
-    function asc(s, e) {
-      let r = "";
-      for (let i = s; i < e; i++) {
-        const c = b[i];
-        if (c < 32 || c > 126) return null;
-        r += String.fromCharCode(c);
-      }
-      return r;
-    }
-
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
-            u = q && q.find(y => y.f === 2 && y.w === 2);
-          if (u) url = asc(u.vs, u.e) || "";
-        } else if (z.f === 17 && z.w === 2 && hasKey(z.vs, z.e)) btn = true;
-      }
-      return btn && f5 === 1 && f7 === 2 &&
-        /^https?:\/\/[^\/]+\/(?:s\/topic\/|magic-act\/)/.test(url);
-    }
-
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
-
-  function txChanFrame(u8) {
-    if (u8.length < 200 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
-    const total = ((u8[4] << 24) >>> 0) + (u8[5] << 16) + (u8[6] << 8) + u8[
-      7],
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
-
-  function isChanList(u8, s) {
-    const m = [69, 100, 105, 116, 67, 104, 97, 110, 110, 101, 108, 76, 105,
-      115, 116, 65, 99, 116, 105, 118, 105, 116, 121
-    ];
-    const lim = u8.length - m.length;
-    for (let i = s;
-      (i = u8.indexOf(69, i)) >= 0 && i <= lim; i++) {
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
-
-  function utf8(s) {
-    const n = s.length,
-      out = new Uint8Array(n * 3);
-    let p = 0;
-    for (let i = 0; i < n; i++) {
-      let c = s.charCodeAt(i);
-      if (c < 0x80) out[p++] = c;
-      else if (c < 0x800) {
-        out[p++] = 0xc0 | (c >> 6);
-        out[p++] = 0x80 | (c & 63);
-      } else if (c >= 0xd800 && c <= 0xdbff && i + 1 < n) {
-        const c2 = s.charCodeAt(i + 1);
-        if (c2 >= 0xdc00 && c2 <= 0xdfff) {
-          c = 0x10000 + (((c & 0x3ff) << 10) | (c2 & 0x3ff));
-          i++;
-          out[p++] = 0xf0 | (c >> 18);
-          out[p++] = 0x80 | ((c >> 12) & 63);
-          out[p++] = 0x80 | ((c >> 6) & 63);
-          out[p++] = 0x80 | (c & 63);
-        } else {
-          out[p++] = 0xe0 | (c >> 12);
-          out[p++] = 0x80 | ((c >> 6) & 63);
-          out[p++] = 0x80 | (c & 63);
-        }
-      } else {
-        out[p++] = 0xe0 | (c >> 12);
-        out[p++] = 0x80 | ((c >> 6) & 63);
-        out[p++] = 0x80 | (c & 63);
-      }
-    }
-    return out.subarray(0, p);
-  }
-
-  function text(b, s, e) {
-    const codes = [],
-      chunks = [];
-    let i = s;
-    while (i < e) {
-      const c0 = b[i++];
-      if (c0 < 0x80) codes.push(c0);
-      else if ((c0 & 0xe0) === 0xc0) {
-        if (i >= e) return null;
-        const c1 = b[i++];
-        if ((c1 & 0xc0) !== 0x80) return null;
-        codes.push(((c0 & 0x1f) << 6) | (c1 & 0x3f));
-      } else if ((c0 & 0xf0) === 0xe0) {
-        if (i + 1 >= e) return null;
-        const c1 = b[i++],
-          c2 = b[i++];
-        if ((c1 & 0xc0) !== 0x80 || (c2 & 0xc0) !== 0x80) return null;
-        codes.push(((c0 & 0x0f) << 12) | ((c1 & 0x3f) << 6) | (c2 & 0x3f));
-      } else if ((c0 & 0xf8) === 0xf0) {
-        if (i + 2 >= e) return null;
-        const c1 = b[i++],
-          c2 = b[i++],
-          c3 = b[i++];
-        if ((c1 & 0xc0) !== 0x80 || (c2 & 0xc0) !== 0x80 || (c3 & 0xc0) !==
-          0x80) return null;
-        const cp = (((c0 & 0x07) << 18) | ((c1 & 0x3f) << 12) | ((c2 &
-          0x3f) << 6) | (c3 & 0x3f)) - 0x10000;
-        codes.push(0xd800 | (cp >> 10), 0xdc00 | (cp & 0x3ff));
-      } else return null;
-      if (codes.length >= 2048) {
-        chunks.push(String.fromCharCode.apply(null, codes));
-        codes.length = 0;
-      }
-    }
-    if (codes.length) chunks.push(String.fromCharCode.apply(null, codes));
-    return chunks.length === 1 ? chunks[0] : chunks.join("");
-  }
-
-  function ascii(b, s, e) {
-    let r = "";
-    for (let i = s; i < e; i++) {
-      const c = b[i];
-      if (c < 32 || c > 126) return null;
-      r += String.fromCharCode(c);
-    }
-    return r;
-  }
-
-  function concat(parts) {
-    let n = 0;
-    for (let i = 0; i < parts.length; i++) n += parts[i].length;
-    const o = new Uint8Array(n);
-    let k = 0;
-    for (let i = 0; i < parts.length; i++) {
-      o.set(parts[i], k);
-      k += parts[i].length;
-    }
-    return o;
-  }
-
-  function find(h, n, s, e) {
-    const f = n[0],
-      m = n.length,
-      lim = e - m;
-    if (lim < s) return -1;
-    let i = s;
-    outer: while ((i = h.indexOf(f, i)) >= 0 && i <= lim) {
-      for (let j = 1; j < m; j++)
-        if (h[i + j] !== n[j]) {
-          i++;
-          continue outer;
-        }
-      return i;
-    }
-    return -1;
-  }
-
-  function u32(b, p) {
-    return ((b[p] << 24) >>> 0) + (b[p + 1] << 16) + (b[p + 2] << 8) + b[p +
-      3];
-  }
-
-  function put32(b, p, v) {
-    b[p] = (v >>> 24) & 255;
-    b[p + 1] = (v >>> 16) & 255;
-    b[p + 2] = (v >>> 8) & 255;
-    b[p + 3] = v & 255;
-  }
-
-  function toBuf(u) {
-    return u.buffer.slice(u.byteOffset, u.byteLength + u.byteOffset);
-  }
-  const LB = [3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43,
-    51, 59, 67, 83, 99, 115, 131, 163, 195, 227, 258
-  ];
-  const LE = [0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4,
-    4, 4, 4, 5, 5, 5, 5, 0
-  ];
-  const DB = [1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257,
-    385, 513, 769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385,
-    24577
-  ];
-  const DE = [0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9,
-    9, 10, 10, 11, 11, 12, 12, 13, 13
-  ];
-  const CLO = [16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1,
-    15
-  ];
-
-  function huff(len, n) {
-    const count = new Uint16Array(16),
-      offs = new Uint16Array(16),
-      sym = new Uint16Array(n);
-    for (let i = 0; i < n; i++) count[len[i]]++;
-    count[0] = 0;
-    for (let i = 1; i < 16; i++) offs[i] = offs[i - 1] + count[i - 1];
-    for (let i = 0; i < n; i++)
-      if (len[i]) sym[offs[len[i]]++] = i;
-    const fast = new Uint16Array(512);
-    let code = 0,
-      idx = 0;
-    for (let l = 1; l <= 9; l++) {
-      const c = count[l];
-      for (let k = 0; k < c; k++) {
-        const s = sym[idx++];
-        let rev = 0,
-          tmp = code++;
-        for (let b = 0; b < l; b++) {
-          rev = (rev << 1) | (tmp & 1);
-          tmp >>= 1;
-        }
-        const entry = (l << 11) | s;
-        for (let fill = rev; fill < 512; fill += (1 << l)) fast[fill] = entry;
-      }
-      code <<= 1;
-    }
-    return {
-      count: count,
-      sym: sym,
-      fast: fast
-    };
-  }
-
-  function inflate(src, start) {
-    let ip = start,
-      bb = 0,
-      bc = 0,
-      op = 0,
-      out = new Uint8Array(src.length * 4 + 4096);
-
-    function room(n) {
-      if (op + n <= out.length) return;
-      let l = out.length * 2;
-      while (l < op + n) l *= 2;
-      const o = new Uint8Array(l);
-      o.set(out.subarray(0, op));
-      out = o;
-    }
-
-    function bits(n) {
-      while (bc < n) {
-        if (ip >= src.length) throw new Error("eof");
-        bb |= src[ip++] << bc;
-        bc += 8;
-      }
-      const v = bb & ((1 << n) - 1);
-      bb >>>= n;
-      bc -= n;
-      return v;
-    }
-
-    function dec(h) {
-      while (bc < 9 && ip < src.length) {
-        bb |= src[ip++] << bc;
-        bc += 8;
-      }
-      if (bc >= 9) {
-        const e = h.fast[bb & 511];
-        if (e) {
-          const l = e >>> 11;
-          bb >>>= l;
-          bc -= l;
-          return e & 2047;
-        }
-      }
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
-      throw new Error("huff");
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
-        if (ip + n > src.length) throw new Error("stored");
-        room(n);
-        out.set(src.subarray(ip, ip + n), op);
-        op += n;
-        ip += n;
-      } else if (type === 1 || type === 2) {
-        let hl, hd;
-        if (type === 1) {
-          if (!fl) {
-            const l = new Uint8Array(288);
-            for (let i = 0; i < 288; i++) l[i] = i < 144 ? 8 : i < 256 ? 9 :
-              i < 280 ? 7 : 8;
-            fl = huff(l, 288);
-            fd = huff(new Uint8Array(30).fill(5), 30);
-          }
-          hl = fl;
-          hd = fd;
-        } else {
-          const nl = bits(5) + 257,
-            nd = bits(5) + 1,
-            nc = bits(4) + 4,
-            cl = new Uint8Array(19);
-          for (let i = 0; i < nc; i++) cl[CLO[i]] = bits(3);
-          const ch = huff(cl, 19),
-            ls = new Uint8Array(nl + nd);
-          for (let i = 0; i < nl + nd;) {
-            const s = dec(ch);
-            if (s < 16) ls[i++] = s;
-            else {
-              let r, v = 0;
-              if (s === 16) {
-                v = ls[i - 1];
-                r = 3 + bits(2);
-              } else if (s === 17) r = 3 + bits(3);
-              else r = 11 + bits(7);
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
-            const len = LB[s] + bits(LE[s]),
-              ds = dec(hd),
-              dist = DB[ds] + bits(DE[ds]);
-            room(len);
-            if (dist >= len) {
-              out.copyWithin(op, op - dist, op - dist + len);
-              op += len;
-            } else {
-              for (let i = 0; i < len; i++, op++) out[op] = out[op - dist];
-            }
-          }
-        }
-      } else throw new Error("type");
-      if (last) break;
-    }
-    return {
-      data: out.subarray(0, op),
-      end: ip
-    };
-  }
-
-  function gunzip(b) {
-    if (b[0] !== 0x1f || b[1] !== 0x8b || b[2] !== 8) throw new Error("gz");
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
-    return inflate(b, p).data;
-  }
-  let CRC = null;
-
-  function crc32(b) {
-    if (!CRC) {
-      CRC = new Uint32Array(256);
-      for (let n = 0; n < 256; n++) {
-        let c = n;
-        for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>>
-          1;
-        CRC[n] = c >>> 0;
-      }
-    }
-    let c = 0xffffffff;
-    for (let i = 0; i < b.length; i++) c = CRC[(c ^ b[i]) & 255] ^ (c >>> 8);
-    return (c ^ 0xffffffff) >>> 0;
-  }
-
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
-  let VP = 0;
-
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
-
-  function ev(v) {
-    const a = [];
-    while (v >= 128) {
-      a.push((v % 128) | 128);
-      v = Math.floor(v / 128);
-    }
-    a.push(v);
-    return new Uint8Array(a);
-  }
-
-  function lenField(f, d) {
-    return concat([ev(f * 8 + 2), ev(d.length), d]);
-  }
-
-  function parse(b, s, e) {
-    const out = [];
-    let p = s;
-    while (p < e) {
-      const ts = p,
-        k = rv(b, p, e);
-      if (k < 8) return null;
-      p = VP;
-      const f = k >>> 3,
-        w = k & 7;
-      if (w === 0) {
-        const v = rv(b, p, e);
-        if (v < 0) return null;
-        out.push({
-          f: f,
-          w: w,
-          s: ts,
-          vs: p,
-          e: VP,
-          v: v
-        });
-        p = VP;
-      } else if (w === 1 || w === 5) {
-        const n = w === 1 ? 8 : 4;
-        if (p + n > e) return null;
-        out.push({
-          f: f,
-          w: w,
-          s: ts,
-          vs: p,
-          e: p + n
-        });
-        p += n;
-      } else if (w === 2) {
-        const l = rv(b, p, e);
-        if (l < 0) return null;
-        p = VP;
-        if (p + l > e) return null;
-        out.push({
-          f: f,
-          w: w,
-          s: ts,
-          vs: p,
-          e: p + l
-        });
-        p += l;
-      } else return null;
-    }
-    return out;
-  }
-
-  function rebuild(b, s, e, fields, edits) {
-    const parts = [];
-    let last = s,
-      changed = false;
-    for (let i = 0; i < fields.length; i++) {
-      const x = fields[i];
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
-  let MARK = {},
-    ALL = [],
-    MARKER_BYTES = null;
-
-  function isIdentChar(c) {
-    return (c >= 97 && c <= 122) || (c >= 65 && c <= 90) || (c >= 48 && c <=
-      57) || c === 95;
-  }
-
-  function isIdentTail(c) {
-    return (c >= 97 && c <= 122) || (c >= 65 && c <= 90) || (c >= 48 && c <=
-      57);
-  }
-
-  function indexMarkers(b, s, e) {
-    if (!MARKER_BYTES) MARKER_BYTES = MARKERS.map(m => [m, utf8(m)]);
-    MARK = {};
-    ALL = [];
-    for (let k = 0; k < MARKER_BYTES.length; k++) {
-      const m = MARKER_BYTES[k][0],
-        nb = MARKER_BYTES[k][1],
-        arr = [];
-      if (m === "_ad") {
-        for (let q = s + 2;
-          (q = b.indexOf(0x64, q)) >= 0 && q < e; q++) {
-          if (b[q - 2] !== 0x5f || b[q - 1] !== 0x61) continue;
-          const p = q - 2,
-            nxt = p + 3 < e ? b[p + 3] : 0;
-          if (isIdentTail(nxt)) continue;
-          if (p >= s + 3 && b[p - 3] === 0x69 && b[p - 2] === 0x73 && b[p -
-            1] === 0x74) continue;
-          if (p >= s + 3 && b[p - 3] === 0x69 && b[p - 2] === 0x74 && b[p -
-            1] === 0x68) continue;
-          if (nxt === 0x5f && p + 7 < e && b[p + 4] === 0x73 && b[p + 5] ===
-            0x73 && b[p + 6] === 0x70) continue;
-          let idStart = p;
-          while (idStart > s && p - idStart < 48 && isIdentChar(b[idStart -
-              1])) idStart--;
-          if (p - idStart >= 12 && _hasAscii(b, idStart, idStart + 12,
-              "view_ad_ssp_")) continue;
-          arr.push(p);
-          ALL.push(p);
-          q += 2;
-        }
-      } else {
-        for (let p = s;
-          (p = find(b, nb, p, e)) >= 0; p += nb.length) {
-          arr.push(p);
-          ALL.push(p);
-        }
-      }
-      MARK[m] = arr;
-    }
-    if (ALL.length > 1) ALL.sort((x, y) => x - y);
-  }
-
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
-
-  function has(m, s, e) {
-    return inRange(m ? MARK[m] || [] : ALL, s, e);
-  }
-
-  function anyName(b, s, e) {
-    if (b[s] !== 0x0a) return null;
-    const l = rv(b, s + 1, e);
-    if (l < 21 || VP + l > e) return null;
-    const p = VP;
-    if (!_hasAscii(b, p, p + 20, "type.googleapis.com/")) return null;
-    const t = ascii(b, p, p + l);
-    return t ? t.slice(Math.max(t.lastIndexOf("."), t.lastIndexOf("/")) + 1) :
-      null;
-  }
-
-  function kidsOf(b, recs, f) {
-    const r = [];
-    for (let i = 0; i < recs.length; i++) {
-      const x = recs[i];
-      if (x.f === f && x.w === 2) {
-        const k = parse(b, x.vs, x.e);
-        if (k) r.push(k);
-      }
-    }
-    return r;
-  }
-
-  function blocksAt(b, kids) {
-    let level = [kids];
-    for (const f of [2, 5, 1]) {
-      const next = [];
-      for (const k of level)
-        for (const c of kidsOf(b, k, f)) next.push(c);
-      level = next;
-      if (!level.length) break;
-    }
-    return level;
-  }
-
-  function wrapsAny(b, k) {
-    if (anyName(b, k.vs, k.e)) return true;
-    const w = parse(b, k.vs, k.e);
-    return !!w && w.some(z => z.f === 2 && z.w === 2 && anyName(b, z.vs, z
-    .e));
-  }
-
-  function adBlock(b, k) {
-    return k.some(x =>
-      x.w === 2 && (
-        ((x.f === 3 || x.f === 4) && AD_ANY.indexOf(anyName(b, x.vs, x
-          .e)) >= 0) ||
-        (x.f === 10 && has("AdFeed", x.vs, x.e) && wrapsAny(b, x))
-      )
-    );
-  }
-
-  function adAtPath(b, kids) {
-    return blocksAt(b, kids).some(k => adBlock(b, k));
-  }
-
-  function adOnlyAtPath(b, kids) {
-    const l = blocksAt(b, kids);
-    return l.length > 0 && l.every(k => adBlock(b, k));
-  }
-
-  function isAdElement(b, x, kids) {
-    for (let i = 0; i < kids.length; i++) {
-      const k = kids[i];
-      if (k.w !== 2 || (k.f !== 1 && k.f !== 2 && k.f !== 10)) continue;
-      if (k.f === 10 && has("AdFeed", k.vs, x.e) && wrapsAny(b, k))
-      return true;
-      const t = anyName(b, k.vs, k.e);
-      if (t) {
-        if (AD_ANY.indexOf(t) >= 0) return true;
-        if (x.f === 1 && k.f === 2 && t === "DetailSectionExtraInfo" && (
-            _hasAscii(b, k.vs, k.e, "mod_trailer_ad") || _hasAscii(b, k.vs, k
-              .e, "mod_recommend_ad"))) return true;
-      }
-    }
-    if (x.f === 2 && has("VIPActivityEntry", x.vs, x.e)) {
-      const f4 = kids.find(k => k.f === 4 && k.w === 2);
-      if (f4 && ascii(b, f4.vs, f4.e) === "vip_bar_section") return true;
-    }
-    if (x.f === 1 && has("InnerAd", x.vs, x.e) && _hasAscii(b, x.vs, x.e,
-        "InnerAdOperateCarouselExtraInfo")) return true;
-    const f1 = kids.find(k => k.f === 1 && k.w === 2),
-      f2 = kids.find(k => k.f === 2 && k.w === 2);
-    if (f1 && f2) {
-      if (x.f === 1 && f1.e - f1.vs < 64 && !kids.some(z => z.f > 2)) {
-        const slotId = ascii(b, f1.vs, f1.e);
-        if (slotId && /(?:^ad_|_ad_|_ad$|^mod_ad)/.test(slotId)) return true;
-      }
-      if (f2.e - f2.vs > 3 && f2.e - f2.vs < 64) {
-        const t = ascii(b, f2.vs, f2.e),
-          id = ascii(b, f1.vs, f1.e);
-        if (t && id && DROP_MODULES.indexOf(t) >= 0 && /\.\d+\.\d+$/.test(id))
-          return true;
-        if (t && id !== null && /^[a-z0-9_]+$/.test(t) &&
-          /(^ad_|_ad_|_ad$|^mod_ad|adfeed$)/.test(t) && (id === "" ||
-            /\.\d+\.\d+$/.test(id) || /^(?:ad_block_|mod_ad)/.test(id)))
-          return true;
-        if (id && /^(?:ad_block_\d+|mod_adfeed)$/.test(id) && (has("AdFeed", x
-            .vs, x.e) || has("InnerAd", x.vs, x.e))) return true;
-        if (x.f === 1 && t && id !== null && /^[a-z0-9_]+$/i.test(t) && has(
-            "AdFeed", x.vs, x.e) && !kids.some(z => z.f === 4 && z.w === 2) &&
-          _hasAscii(b, x.vs, x.e,
-            "type.googleapis.com/com.tencent.qqlive.protocol.pb.AdFeedInfo"))
-          return true;
-      }
-    }
-    if ((!f1 || f1.e === f1.vs || ascii(b, f1.vs, f1.e) === "outerPaster") &&
-      (has("AdFeed", x.vs, x.e) || has("InnerAd", x.vs, x.e)) && adAtPath(b,
-        kids)) return true;
-    if (adOnlyAtPath(b, kids)) return true;
-    if ((x.f === 1 || x.f === 3) && adBlock(b, kids)) return true;
-    return false;
-  }
-
-  function clean(b, s, e, depth, preFs) {
-    if (depth > 48 || !has(null, s, e)) return null;
-    const fs = preFs || parse(b, s, e);
-    if (!fs) return null;
-    const edits = new Map();
-    for (let i = 0; i < fs.length; i++) {
-      const x = fs[i];
-      if (x.w !== 2 || x.e - x.vs < 2 || !has(null, x.vs, x.e)) continue;
-      const kids = parse(b, x.vs, x.e);
-      if (!kids || !kids.length) continue;
-      if (isAdElement(b, x, kids)) {
-        edits.set(x, DROP);
-        continue;
-      }
-      const r = clean(b, x.vs, x.e, depth + 1, kids);
-      if (r) edits.set(x, lenField(x.f, r));
-    }
-    return rebuild(b, s, e, fs, edits);
-  }
-
-  function transform(b, s, e) {
-    const hasPc = _hasAscii(b, s, e, "personal_center_page");
-    if (!ALL.length && !hasPc) return null;
-    const top = parse(b, s, e);
-    if (!top) return null;
-    if (hasPc) {
-      const f5 = top.find(x => x.f === 5 && x.w === 2 && _hasAscii(b, x.vs, x
-        .e, "personal_center_page"));
-      if (f5) {
-        const edits = new Map();
-        for (const x of top)
-          if (x.w === 2 && x !== f5 && _hasAscii(b, x.vs, x.e, "pb.AdFeed"))
-            edits.set(x, DROP);
-        const cf5 = clean(b, f5.vs, f5.e, 1);
-        if (cf5) edits.set(f5, lenField(5, cf5));
-        if (edits.size) return rebuild(b, s, e, top, edits);
-      }
-    }
-    return clean(b, s, e, 0, top);
-  }
-
-  function onTrpcResponse(raw) {
-    let u8 = raw,
-      gz = false;
-    if (u8[0] === 0x1f && u8[1] === 0x8b) {
-      u8 = gunzip(u8);
-      gz = true;
-    }
-    if (u8.length < 16 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
-    const total = u32(u8, 4),
-      hl = (u8[8] << 8) | u8[9],
-      he = 16 + hl;
-    if (total !== u8.length || he > total || total - he < 64) return null;
-    if (isChanList(u8, he)) {
-      const rc = txChanFrame(u8);
-      return rc ? (gz ? gzip(rc) : rc) : null;
-    }
-    const headEnd = Math.min(total, he + 260);
-    if (_hasAscii(u8, he, headEnd, "pb.PBChannelListResponse") || _hasAscii(
-        u8, he, headEnd, "pb.GetTabListRsp")) return null;
-    indexMarkers(u8, he, total);
-    const body = transform(u8, he, total);
-    if (!body) return null;
-    const out = concat([u8.subarray(0, he), body]);
-    put32(out, 4, out.length);
-    return gz ? gzip(out) : out;
-  }
-
-  function onRawPbResponse(raw) {
-    let u8 = raw,
-      gz = false;
-    if (u8[0] === 0x1f && u8[1] === 0x8b) {
-      u8 = gunzip(u8);
-      gz = true;
-    }
-    if (u8.length < 64 || u8[0] !== 0x0a) return null;
-    indexMarkers(u8, 0, u8.length);
-    const body = transform(u8, 0, u8.length);
-    if (!body) return null;
-    return gz ? gzip(body) : body;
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
-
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
-    } else throw new Error("jint");
-    VP = p;
-    return v;
-  }
-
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
-        throw new Error("jtype");
-    }
-    if (q > e) throw new Error("jover");
-    return q;
-  }
-
-  function jFields(b, s, e) {
-    const out = [];
-    let p = s;
-    while (p < e) {
-      const h = jHead(b, p),
-        vs = VP;
-      if (h[1] === 11) throw new Error("jend");
-      const q = jSkip(b, vs, h[1], e);
-      out.push({
-        tag: h[0],
-        t: h[1],
-        s: p,
-        vs: vs,
-        e: q
-      });
-      p = q;
-    }
-    return out;
-  }
-
-  function jHeadEnc(tag, t) {
-    return tag < 15 ? [(tag << 4) | t] : [0xf0 | t, tag];
-  }
-
-  function jIntEnc(tag, v) {
-    if (v === 0) return new Uint8Array(jHeadEnc(tag, 12));
-    if (v >= -128 && v <= 127) return new Uint8Array(jHeadEnc(tag, 0).concat([
-      v & 255
-    ]));
-    if (v >= -32768 && v <= 32767) return new Uint8Array(jHeadEnc(tag, 1)
-      .concat([(v >> 8) & 255, v & 255]));
-    return new Uint8Array(jHeadEnc(tag, 2).concat([(v >>> 24) & 255, (v >>>
-      16) & 255, (v >>> 8) & 255, v & 255]));
-  }
-
-  function jStrEnc(tag, d) {
-    if (d.length < 256) return concat([new Uint8Array(jHeadEnc(tag, 6).concat(
-      [d.length])), d]);
-    const h = new Uint8Array(jHeadEnc(tag, 7).concat([0, 0, 0, 0]));
-    put32(h, h.length - 4, d.length);
-    return concat([h, d]);
-  }
-
-  function jSimpleList(tag, d) {
-    return concat([new Uint8Array(jHeadEnc(tag, 13).concat([0])), jIntEnc(0, d
-      .length), d]);
-  }
-
-  function jUtf8Str(b, x) {
-    return x.t === 6 ? text(b, x.vs + 1, x.e) : (x.t === 7 ? text(b, x.vs + 4,
-      x.e) : null);
-  }
-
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
-
-  function fixPauseAd(b, s, e) {
-    const fs = jFields(b, s, e),
-      edits = new Map();
-    const w = fs.find(x => x.tag === 1 && x.t === 10 && b[x.e - 1] === 0x0b);
-    if (w) {
-      const ws = jFields(b, w.vs, w.e - 1),
-        l = ws.find(x => x.tag === 1 && x.t === 13);
-      if (l) {
-        jHead(b, l.vs);
-        const n = jInt(b, VP),
-          ds = VP;
-        if (ds + n === l.e && n > 0 && (_hasAscii(b, ds, l.e, "livemsg") ||
-            _hasAscii(b, ds, l.e, "ad_pause") || _hasAscii(b, ds, l.e, "pgdt")
-            )) {
-          const we = new Map();
-          const c0 = ws.find(x => x.tag === 0 && (x.t === 0 || x.t === 1 || x
-            .t === 2));
-          if (c0) we.set(c0, jIntEnc(0, 0));
-          let inner = null;
-          try {
-            inner = jFields(b, ds, l.e);
-          } catch (err) {
-            inner = null;
-          }
-          const list = inner && inner.find(x => x.tag === 0 && x.t === 9);
-          if (list && jInt(b, list.vs) > 0) {
-            we.set(l, jSimpleList(1, concat([new Uint8Array(jHeadEnc(0, 9)),
-              jIntEnc(0, 0)
-            ])));
-          } else {
-            we.set(l, jSimpleList(1, new Uint8Array(0)));
-          }
-          edits.set(w, concat([b.subarray(w.s, w.vs), jRebuild(b, w.vs, w.e -
-            1, ws, we), new Uint8Array([0x0b])]));
-        }
-      }
-    }
-    const f8 = fs.find(x => x.tag === 8 && x.t === 10 && b[x.e - 1] === 0x0b);
-    if (f8 && _hasAscii(b, f8.vs, f8.e, '"aid"')) {
-      const f8s = jFields(b, f8.vs, f8.e - 1),
-        ordList = f8s.find(x => x.tag === 0 && x.t === 9);
-      if (ordList && jInt(b, ordList.vs) > 0) {
-        const e8 = new Map();
-        e8.set(ordList, concat([new Uint8Array(jHeadEnc(0, 9)), jIntEnc(0,
-          0)]));
-        edits.set(f8, concat([b.subarray(f8.s, f8.vs), jRebuild(b, f8.vs, f8
-          .e - 1, f8s, e8), new Uint8Array([0x0b])]));
-      }
-    }
-    return edits.size ? jRebuild(b, s, e, fs, edits) : null;
-  }
-
-  function fixSplash(b, s, e) {
-    if (!_hasAscii(b, s, e, "ad_splash") && !_hasAscii(b, s, e,
-        "SpaServerData")) return null;
-    const fs = jFields(b, s, e),
-      edits = new Map();
-    for (const x of fs)
-      if ((x.tag === 2 || x.tag === 3 || x.tag === 4) && x.t === 9 && jInt(b,
-          x.vs) > 0) edits.set(x, concat([new Uint8Array(jHeadEnc(x.tag, 9)),
-        jIntEnc(0, 0)
-      ]));
-    return edits.size ? jRebuild(b, s, e, fs, edits) : null;
-  }
-
-  function pbVar(b, p) {
-    let r = 0,
-      m = 1,
-      x;
-    do {
-      if (p >= b.length) throw new Error("pbvar");
-      x = b[p++];
-      r += (x & 127) * m;
-      m *= 128;
-    } while (x & 128 && m < 2 ** 63);
-    PV = p;
-    return r;
-  }
-  var PV = 0;
-
-  function pbFields(b, s, e) {
-    const out = [];
-    let p = s;
-    while (p < e) {
-      const fs = p,
-        k = pbVar(b, p);
-      p = PV;
-      const f = Math.floor(k / 8),
-        w = k % 8;
-      if (f === 0) throw new Error("pbf0");
-      let vs = p,
-        ve, val = null;
-      if (w === 0) {
-        val = pbVar(b, p);
-        p = PV;
-        ve = p;
-      } else if (w === 2) {
-        const l = pbVar(b, p);
-        vs = PV;
-        ve = vs + l;
-        if (ve > e) throw new Error("pblen");
-        p = ve;
-      } else if (w === 1) {
-        ve = p + 8;
-        p = ve;
-      } else if (w === 5) {
-        ve = p + 4;
-        p = ve;
-      } else throw new Error("pbw");
-      if (p > e) throw new Error("pbend");
-      out.push({
-        f,
-        w,
-        s: fs,
-        e: p,
-        vs,
-        ve,
-        val
-      });
-    }
-    if (p !== e) throw new Error("pbtrail");
-    return out;
-  }
-
-  function pbVarEnc(v) {
-    const o = [];
-    do {
-      let x = v % 128;
-      v = Math.floor(v / 128);
-      if (v > 0) x |= 128;
-      o.push(x);
-    } while (v > 0);
-    return new Uint8Array(o);
-  }
-
-  function pbLen(f, bytes) {
-    return concat([pbVarEnc(f * 8 + 2), pbVarEnc(bytes.length), bytes]);
-  }
-
-  function pbOne(b, list, f) {
-    const x = list.filter(z => z.f === f);
-    if (x.length !== 1) throw new Error("pbone" + f);
-    return x[0];
-  }
-
-  function pbStr(b, x) {
-    return ascii(b, x.vs, x.ve);
-  }
-
-  function pbRebuild(b, s, e, fn) {
-    const parts = [];
-    for (const x of pbFields(b, s, e)) {
-      const r = fn(x);
-      if (r === undefined) parts.push(b.subarray(x.s, x.e));
-      else if (r !== null) parts.push(r);
-    }
-    return concat(parts);
-  }
-
-  function ownSplashArg() {
-    if (typeof $argument === "object" && $argument !== null) {
-      return Boolean($argument.own_splash && $argument.own_splash !== "0" &&
-        $argument.own_splash !== "false");
-    }
-    return !/(?:^|&)own_splash=(?:0|false)(?:&|$)/.test(typeof $argument ===
-      "string" ? $argument : "");
-  }
-
-  function ownSplashReady() {
-    if (!ownSplashArg()) return false;
-    let t = 0;
-    try {
-      t = Number($persistentStore.read("txhd_own_splash_ts") || 0);
-    } catch (err) {
-      return false;
-    }
-    return t > 0 && Date.now() - t >= 0 && Date.now() - t < 6 * 86400000;
-  }
-
-  function ownSplashMark(ok) {
-    try {
-      $persistentStore.write(ok ? String(Date.now()) : "0",
-        "txhd_own_splash_ts");
-    } catch (err) {}
-  }
-
-  function ownSplashOrder(b, o) {
-    const md5 = "8395b5f29fe4e2c62deccf51c736aa86",
-      sha =
-      "039ab23e4fb8c3fb56fb2633e3b1e8c85079ce9c25428be60f1e94320710780c";
-    const url =
-      "http://pgdt.gtimg.cn/141/20204/snscosdownload/SZ/reserved/7478686473706c6173686c6f676f31380000008d00004eec?ck=" +
-      md5 + "&m=" + md5 + "&sha256=" + sha + "&md5=" + md5;
-    let hit = 0;
-    const out = pbRebuild(b, o.vs, o.ve, x => {
-      if (x.f !== 2 || x.w !== 2) return undefined;
-      return pbLen(2, pbRebuild(b, x.vs, x.ve, y => {
-        if (y.f !== 2 || y.w !== 2) return undefined;
-        return pbLen(2, pbRebuild(b, y.vs, y.ve, z => {
-          if (z.w !== 2) return undefined;
-          if (z.f === 3) return null;
-          if (z.f === 4) return pbLen(4, concat([pbLen(1,
-            new Uint8Array(0)), pbLen(2,
-            new Uint8Array(0))]));
-          if (z.f !== 2) return undefined;
-          return pbLen(2, pbRebuild(b, z.vs, z.ve, q => {
-            if (q.f !== 3 || q.w !== 2)
-          return undefined;
-            return pbLen(3, pbRebuild(b, q.vs, q.ve,
-              r => {
-                if (r.f !== 1 || r.w !== 2)
-                return undefined;
-                if (!/^https?:\/\//.test(pbStr(b,
-                    r))) throw new Error("ourl");
-                hit++;
-                return pbLen(1, utf8(url));
-              }));
-          }));
-        }));
-      }));
-    });
-    if (hit !== 1) throw new Error("ohit" + hit);
-    return out;
-  }
-
-  function ownSplashL6(b, s6, e6) {
-    const l6 = pbFields(b, s6, e6);
-    const orders = l6.filter(x => x.f === 3 && x.w === 2),
-      days = l6.filter(x => x.f === 1 && x.w === 2),
-      sch = l6.filter(x => x.f === 2 && x.w === 2);
-    if (!orders.length || !days.length) throw new Error("o6");
-    const refIds = new Set();
-    const dayInfo = days.map(d => {
-      const fs = pbFields(b, d.vs, d.ve),
-        e4 = fs.filter(x => x.f === 4 && x.w === 2),
-        e5 = fs.filter(x => x.f === 5 && x.w === 2),
-        dt = pbOne(b, fs, 1);
-      const ids = e4.map(x => pbStr(b, pbOne(b, pbFields(b, x.vs, x.ve),
-        1)));
-      ids.forEach(i => refIds.add(i));
-      return {
-        d,
-        dt,
-        e4,
-        e5,
-        ids
-      };
-    });
-    let tpl = null,
-      tid = "";
-    for (const o of orders) {
-      const of = pbFields(b, o.vs, o.ve);
-      const id = pbStr(b, pbOne(b, pbFields(b, pbOne(b, of, 1).vs, pbOne(b,
-        of, 1).ve), 1));
-      if (!refIds.has(id)) continue;
-      const c2 = of.find(x => x.f === 2 && x.w === 2);
-      if (!c2) continue;
-      const c22 = pbFields(b, c2.vs, c2.ve).find(x => x.f === 2 && x.w === 2);
-      if (!c22) continue;
-      const l22 = pbFields(b, c22.vs, c22.ve),
-        t = l22.find(x => x.f === 1 && x.w === 0),
-        cr = l22.find(x => x.f === 2 && x.w === 2);
-      if (!t || t.val !== 4 || !cr) continue;
-      const crl = pbFields(b, cr.vs, cr.ve),
-        kind = crl.find(x => x.f === 2 && x.w === 0);
-      if (!kind || kind.val !== 1 || !crl.find(x => x.f === 3 && x.w === 2))
-        continue;
-      tpl = o;
-      tid = id;
-      break;
-    }
-    if (!tpl) throw new Error("otpl");
-    let t4 = null,
-      t5 = null;
-    for (const di of dayInfo) {
-      const i = di.ids.indexOf(tid);
-      if (i >= 0 && di.e5.length === di.e4.length) {
-        t4 = di.e4[i];
-        t5 = di.e5[i];
-        break;
-      }
-    }
-    if (!t4 || !t5) throw new Error("ot45");
-    const parts = [];
-    for (const di of dayInfo) parts.push(pbLen(1, concat([b.subarray(di.dt.s,
-      di.dt.e), b.subarray(t4.s, t4.e), b.subarray(t5.s, t5.e)])));
-    if (sch.length) parts.push(pbLen(2, pbRebuild(b, sch[0].vs, sch[0].ve,
-      x => (x.f === 1 && x.w === 2) ? pbLen(1, utf8(tid)) : undefined)));
-    parts.push(pbLen(3, ownSplashOrder(b, tpl)));
-    for (const x of l6)
-      if (x.f !== 1 && x.f !== 2 && x.f !== 3) parts.push(b.subarray(x.s, x
-        .e));
-    return concat(parts);
-  }
-
-  function onSplashPreload(u8) {
-    if (u8.length < 200 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
-    const total = u32(u8, 4),
-      he = 16 + ((u8[8] << 8) | u8[9]);
-    if (total !== u8.length || he >= total) return null;
-    const top = pbFields(u8, he, total);
-    if (top.length !== 1 || top[0].f !== 2 || top[0].w !== 2) return null;
-    const l2 = pbFields(u8, top[0].vs, top[0].ve),
-      f6 = l2.filter(x => x.f === 6 && x.w === 2);
-    if (f6.length !== 1) return null;
-    let n6 = null;
-    if (ownSplashArg()) {
-      try {
-        n6 = ownSplashL6(u8, f6[0].vs, f6[0].ve);
-      } catch (err) {
-        n6 = null;
-      }
-    }
-    const nl2 = concat(l2.filter(x => x.f !== 6 || n6).map(x => x.f === 6 ?
-      pbLen(6, n6) : u8.subarray(x.s, x.e)));
-    const out = concat([u8.subarray(0, he), pbLen(2, nl2)]);
-    put32(out, 4, out.length);
-    ownSplashMark(!!n6);
-    return out;
-  }
-
-  function ownSplashEmpty(u8, he) {
-    const out = concat([u8.subarray(0, he), pbLen(2, new Uint8Array(0))]);
-    put32(out, 4, out.length);
-    return out;
-  }
-
-  function fixAdSdkConfig(b, s, e) {
-    const fs = jFields(b, s, e),
-      jf = fs.find(x => x.tag === 1 && (x.t === 6 || x.t === 7));
-    if (!jf) return null;
-    const js = jUtf8Str(b, jf);
-    if (!js) return null;
-    let o;
-    try {
-      o = JSON.parse(js);
-    } catch (err) {
-      return null;
-    }
-    if (!o || typeof o !== "object" || !o.splashConfig) return null;
-    const sp = o.splashConfig;
-    const _own = ownSplashReady();
-    sp.splashAdClose = false;
-    sp.coldLaunchAdTotalTimeoutIntervalMS = _own ? 1900 : 1000;
-    sp.hotLaunchAdTotalTimeoutIntervalMS = 0;
-    sp.splashRealtimePollTimeout = _own ? 300 : 0;
-    sp.hotSplashRealtimePollTimeout = 0;
-    sp.splashPreloadTimeout = 0;
-    sp.splashCpmMaxRetrytimes = 0;
-    sp.splashRealtimePollMaxRetryTimes = 0;
-    sp.splashPreloadRetryTimes = 0;
-    sp.enableHotLaunchSplashAd = false;
-    sp.isLandscapeHotStartSplashOpen = false;
-    sp.enableNoCacheOnlineSelect = false;
-    sp.isSupportOnlineSelectCPD = false;
-    sp.isSupportMergeLongTermSplashAd = false;
-    sp.disableLocalOrderSelection = !_own;
-    sp.isQuicNetworkFrame = false;
-    sp.splashQuicStrategy = 0;
-    if (o.richMediaConfig && typeof o.richMediaConfig === "object") o
-      .richMediaConfig.splashRichAdTimeoutInterval = 0;
-    if (o.pendantAdConfig && typeof o.pendantAdConfig === "object") {
-      o.pendantAdConfig.openStatus = false;
-      o.pendantAdConfig.showTimesPerDay = 0;
-      o.pendantAdConfig.openPage = [];
-    }
-    if (o.feedAdConfig && typeof o.feedAdConfig === "object") o.feedAdConfig
-      .enableFilterCachedFeedsAd = true;
-    if (o.insideVideoAdConfig && typeof o.insideVideoAdConfig === "object") {
-      o.insideVideoAdConfig.enableVideoCache = false;
-      o.insideVideoAdConfig.maxVideoCacheCount = 0;
-      o.insideVideoAdConfig.maxRewardAdCacheCount = 0;
-    }
-    if (o.wvpConfig && typeof o.wvpConfig === "object") o.wvpConfig
-      .enableLandingPagePreload = false;
-    const edits = new Map();
-    edits.set(jf, jStrEnc(1, utf8(JSON.stringify(o))));
-    return jRebuild(b, s, e, fs, edits);
-  }
-
-  function onAbConfig(raw) {
-    let u8 = raw,
-      gz = false;
-    if (u8[0] === 0x1f && u8[1] === 0x8b) {
-      u8 = gunzip(u8);
-      gz = true;
-    }
-    const top = parse(u8, 0, u8.length);
-    if (!top || !top.some(x => x.f === 1 && x.w === 0 && x.v === 100) || !top
-      .some(x => x.f === 3 && x.w === 2)) return null;
-    const KEY = "simple_mode_config",
-      kb = utf8(KEY);
-    let out = null,
-      found = false;
-    for (const x of top) {
-      if (x.f !== 3 || x.w !== 2 || find(u8, kb, x.vs, x.e) < 0) continue;
-      const ef = parse(u8, x.vs, x.e),
-        k = ef && ef.find(z => z.f === 1 && z.w === 2),
-        v = ef && ef.find(z => z.f === 2 && z.w === 2);
-      if (!k || !v || ascii(u8, k.vs, k.e) !== KEY) continue;
-      found = true;
-      const vf = parse(u8, v.vs, v.e),
-        j = vf && vf.find(z => z.f === 1 && z.w === 2);
-      if (!j) return null;
-      let o;
-      try {
-        o = JSON.parse(text(u8, j.vs, j.e));
-      } catch (err) {
-        return null;
-      }
-      if (!o || typeof o !== "object") return null;
-      const lc = o.launch_config && typeof o.launch_config === "object" ? o
-        .launch_config : {};
-      if (o.enable === 1 && lc.enable === 1 && lc.delay_create_tab_enable ===
-        1) return null;
-      o.enable = 1;
-      lc.enable = 1;
-      lc.delay_create_tab_enable = 1;
-      if (typeof lc.delay_create_tab_whitelist !== "string") lc
-        .delay_create_tab_whitelist = "";
-      o.launch_config = lc;
-      const vm = new Map();
-      vm.set(j, lenField(1, utf8(JSON.stringify(o))));
-      const em = new Map();
-      em.set(v, lenField(2, rebuild(u8, v.vs, v.e, vf, vm)));
-      const ed = new Map();
-      ed.set(x, lenField(3, rebuild(u8, x.vs, x.e, ef, em)));
-      out = rebuild(u8, 0, u8.length, top, ed);
-      break;
-    }
-    if (!found) {
-      const js = JSON.stringify({
-        enable: 1,
-        launch_config: {
-          enable: 1,
-          delay_create_tab_enable: 1,
-          delay_create_tab_whitelist: ""
-        },
-        feature_config: {
-          enable: 0,
-          tab_bar_cut_enable: 0,
-          tab_bar_cut_whitelist: ""
-        }
-      });
-      out = concat([u8, lenField(3, concat([lenField(1, kb), lenField(2,
-        concat([lenField(1, utf8(js)), ev(16), ev(11276),
-          lenField(4, kb)
-        ]))]))]);
-    }
-    if (!out) return null;
-    return gz ? gzip(out) : out;
-  }
-
-  function onJce(b) {
-    const n = b.length;
-    if (n < 100 || b[0] !== 0x13 || u32(b, 1) !== n || b[n - 1] !== 0x03)
-      return null;
-    const cmd = (b[8] << 16) | (b[9] << 8) | b[10];
-    const fix =
-      cmd === 129196 ? fixPauseAd :
-      cmd === 129513 ? fixAdSdkConfig :
-      cmd === 129279 ? fixSplash : null;
-    if (!fix) return null;
-    const gz = find(b, [0x1f, 0x8b, 0x08], 60, Math.min(n, 140));
-    if (gz < 4) return null;
-    const inner = gunzip(b.subarray(gz, n - 1)),
-      m = inner.length;
-    if (u32(b, gz - 4) !== m || m < 18 || inner[0] !== 0x26 || u32(inner,
-      1) !== m || inner[m - 1] !== 0x28) return null;
-    const top = jFields(inner, 16, m - 1),
-      body = top.find(x => x.tag === 1 && x.t === 13);
-    if (!body) return null;
-    jHead(inner, body.vs);
-    const bl = jInt(inner, VP),
-      bs = VP;
-    if (bs + bl !== body.e) return null;
-    const nb = fix(inner, bs, bs + bl);
-    if (!nb) return null;
-    const ni = concat([inner.subarray(0, body.s), jSimpleList(1, nb), inner
-      .subarray(body.e, m)
-    ]);
-    put32(ni, 1, ni.length);
-    const head = b.slice(0, gz);
-    put32(head, gz - 4, ni.length);
-    const out = concat([head, gzip(ni), new Uint8Array([0x03])]);
-    put32(out, 1, out.length);
-    return out;
-  }
-  try {
-    let r = null;
-    if (_host === "i.video.qq.com") r = onTrpcResponse(_b0);
-    else if (_host === "iacc.qq.com") r = onJce(_b0);
-    else if (_host === "bypass.video.qq.com") r = onRawPbResponse(_b0);
-    else if (_host === "config.ab.qq.com") r = onAbConfig(_b0);
-    if (!r) {
-      _done({});
-      return;
-    }
-    _done(typeof $task !== "undefined" ? {
-      bodyBytes: toBuf(r)
-    } : {
-      body: r
-    });
-  } catch (e) {
-    _done({});
-  }
-})();

```
</details>
- 原始 res/source/Hey-sayiwanna/js/Txvideoad.ipad.v1.23.js · 新增成功
- 处理 res/parsed/Hey-sayiwanna/js/Txvideoad.ipad.v1.23.js · 新增成功
- 原始 res/source/Hey-sayiwanna/js/Txvideoad.surge.v1.31.js · 删除成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,1128 +0,0 @@
-/*
- * Txvideoad.surge.v1.31.js（Hey腾讯视频！v1.30 的第二版脚本：设置入口只叫「界面功能设置」；模块里响应脚本改用 jsc 引擎、拦截规则改 REJECT-NO-DROP 提速，脚本逻辑不变）
- * v1.30：把 tabbar 分支的底栏功能并回主线，按 App 版本自动选（看请求头里的版本号），模块参数 tabbar 可以改：
- *   · 自动（默认）：9.04.66 及以前 = 首页+会员+我的；之后的版本 = 好片。
- *   · 好片：底栏「好物」那格换成「好片」——页面编号 18（App 自带的「榜单 / 筛选」片库页），名字「好片」，
- *     图标是仓库里自己画的 👍（TencentVideo/icons/haopian_off.png / haopian_on.png，黑色，App 按主题自动上色），去掉好物的动画图标。
- *     9.04.80 / 9.04.90 实测：App 认得的底栏编号只有 0～10、16、18、21，能打开内容的只有 18，其余空白；底栏个数写死 5 个。
- *   · 首页+会员+我的（或编号 1+3+5）：只留三格。只在 9.04.66 及更早版本有效——这些版本的远程开关走明文 config.ab，
- *     脚本补上 simple_mode_config（setting_enable + 底栏裁剪白名单），设置页最上面加「界面功能设置」入口，选「精简模式」后底栏变三格；
- *     9.04.80 起远程开关改走加密的 rdelivery v3，改不了。
- *   · 全部：底栏原样。
- *   个人中心底部「更多功能」一直隐藏（不再给参数）。
- * 去广告部分基于 TG@ZenMoFiShi (TxvideoAD.snippet / Txvideoad.js, 2026-11-03)
- */
-(() => {
-  function parseArgs(raw) {
-    const out = {};
-    if (typeof raw !== "string" || !raw) return out;
-    for (const part of raw.split("&")) {
-      const eq = part.indexOf("=");
-      if (eq <= 0) continue;
-      let k = part.slice(0, eq).trim(), v = part.slice(eq + 1).trim();
-      try { k = decodeURIComponent(k); v = decodeURIComponent(v); } catch (x) {}
-      if (v.indexOf("{{") >= 0) continue; // Surge 没替换的占位符当作没填
-      out[k] = v;
-    }
-    return out;
-  }
-  const ARGS = parseArgs(typeof $argument !== "undefined" ? $argument : "");
-
-  // 底栏入口（9.04.90 接口）：type＝底栏数据里每个入口的 1 号字段，no＝给用户的编号
-  const TABBAR = [
-    { no: 1, pos: 0, type: 0, key: "main_entrance", names: ["首页"], must: true },
-    { no: 2, pos: 1, type: 1, key: "smallvideo_entrance", names: ["短剧"] },
-    { no: 3, pos: 2, type: 2, key: "vip_entrance", names: ["会员", "会员专区", "会员中心", "vip"] },
-    { no: 4, pos: 3, type: 21, key: "goods_entrance", names: ["好物"] },
-    { no: 5, pos: 4, type: 4, key: "personal_entrance", names: ["我的", "个人中心"], must: true }
-  ];
-  // App 版本：请求头 UA 里有「live4iphoneRel/9.04.66 (…)」；rdelivery 的请求只有构建号「live4iphoneRel/25187 CFNetwork…」或「qqlive4iphone」，
-  // 所以见到带版本号的就记下来（$persistentStore：HeyTV_app_ver），没有的时候用记下的。9.04.66 的构建号是 25187、9.04.80 是 25262。
-  const OLD_MAX = 90466, OLD_BUILD_MAX = 25187, VER_KEY = "HeyTV_app_ver";
-  function appVersion() {
-    let ua = "";
-    try {
-      const h = (typeof $request !== "undefined" && $request && $request.headers) || {};
-      for (const k of Object.keys(h)) if (k.toLowerCase() === "user-agent") ua = String(h[k] || "");
-    } catch (e) {}
-    const m = /live4iphone\w*\/(\d+)\.(\d+)\.(\d+)/i.exec(ua);
-    let saved = null;
-    try { saved = typeof $persistentStore !== "undefined" ? $persistentStore.read(VER_KEY) : (typeof $prefs !== "undefined" ? $prefs.valueForKey(VER_KEY) : null); } catch (e) {}
-    if (m) {
-      const v = (+m[1]) * 10000 + (+m[2]) * 100 + (+m[3]);
-      if (String(v) !== saved) { try { if (typeof $persistentStore !== "undefined") $persistentStore.write(String(v), VER_KEY); else if (typeof $prefs !== "undefined") $prefs.setValueForKey(String(v), VER_KEY); } catch (e) {} }
-      return v;
-    }
-    const b = /live4iphone\w*\/(\d{5,})\s+CFNetwork/i.exec(ua);
-    if (b) return +b[1] <= OLD_BUILD_MAX ? OLD_MAX : OLD_MAX + 14;
-    return saved && /^\d+$/.test(saved) ? +saved : 0;
-  }
-  const APP_VER = appVersion();
-  const IS_OLD_APP = APP_VER > 0 && APP_VER <= OLD_MAX;
-  // tabbar 没填 / 填「自动」：9.04.66 及以前 → 首页+会员+我的（精简模式）；之后的版本 → 好片
-  const TAB_ARG = (ARGS.tabbar == null || /^\s*(?:自动|auto)?\s*$/i.test(ARGS.tabbar)) ? (IS_OLD_APP ? "首页+会员+我的" : "好片") : String(ARGS.tabbar);
-  const TAB_HAOPIAN = /好片/.test(TAB_ARG);
-  const HAOPIAN_TYPE = 18;
-  const HAOPIAN_ICON = "https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/icons/haopian_";
-  function pickTabs() {
-    if (TAB_HAOPIAN) return null; // 「好片」不是「留哪几格」，别误开精简模式那一套
-    const v = TAB_ARG;
-    if (typeof v !== "string" || !v.trim() || /全部/.test(v)) return null;
-    const words = v.toLowerCase().split(/[+＋,，、;；\/\s]+/).filter(Boolean);
-    const keep = TABBAR.filter(t => t.must || words.some(w => w === String(t.no) || t.names.indexOf(w) >= 0));
-    return keep.length < TABBAR.length ? keep : null;
-  }
-  const TAB_KEEP = pickTabs();
-  const ENABLE_CUT_TABS = TAB_KEEP !== null;
-  const TAB_KEEP_TYPES = ENABLE_CUT_TABS ? TAB_KEEP.map(t => t.type) : [];
-  const TAB_KEEP_KEYS = ENABLE_CUT_TABS ? TAB_KEEP.map(t => t.key) : [];
-  const TAB_SIGN = TAB_KEEP_TYPES.join("-");
-  // 底栏裁剪白名单：入口类型和原始位置都写上（好物类型 21、位置 3），不管 App 按哪种认都对得上
-  const TAB_CUT_LIST = ENABLE_CUT_TABS ? Array.from(new Set([].concat(...TAB_KEEP.map(t => [t.type, t.pos])))).sort((a, b) => a - b).join(";") : "";
-  function isOn(v, dflt) {
-    if (typeof v !== "string" || !v) return dflt;
-    return !/^(?:0|false|否|关|不|保留|显示)/.test(v);
-  }
-  const ENABLE_DROP_MORE = true; // 个人中心「更多功能」一直隐藏（v1.30 起不再给参数）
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
-  // 底栏：GetTabListRsp 里 2 号字段是底栏数据，其中每个 1 号字段是一个入口（1 号＝类型、2 号＝位置、22 号里 1 号＝入口名），
-  // 4 号字段是这份底栏的版本号。删掉不要的入口、把剩下的位置重新排成 0,1,2…，再换一个版本号，App 才不会接着用本地缓存的旧底栏。
-  function tabEntryKind(b, it) {
-    const ik = parse(b, it.vs, it.e);
-    if (!ik) return null;
-    let type = 0, key = "";
-    for (const r of ik) {
-      if (r.f === 1 && r.w === 0) type = r.v;
-      if (r.f === 22 && r.w === 2) {
-        const rk = parse(b, r.vs, r.e), k1 = rk && rk.find(z => z.f === 1 && z.w === 2);
-        if (k1) key = ascii(b, k1.vs, k1.e) || "";
-      }
-    }
-    return { ik, type, key };
-  }
-  // 好物 → 好片：1 号字段（页面编号）换 18，3 号名字，4 / 5 号图标（未选中 / 选中），8 / 9 号 = 1（让 App 按主题上色），
-  // 去掉 6 / 7 号（深色模式图标）和 10～15 号（动画图标），别的字段（位置、上报信息）原样留着
-  function tabHaopian(b, x) {
-    if (anyName(b, x.vs, x.e) !== "GetTabListRsp") return null;
-    const rest = parse(b, ANYV, x.e);
-    const v = rest && rest.find(r => r.f === 2 && r.w === 2);
-    const vf = v && parse(b, v.vs, v.e);
-    if (!vf) return null;
-    const edits = new Map();
-    for (const it of vf.filter(r => r.f === 1 && r.w === 2)) {
-      const k = tabEntryKind(b, it);
-      if (!k || k.key !== "goods_entrance") continue;
-      const parts = [ev(8), ev(HAOPIAN_TYPE)];
-      let added = false;
-      for (const r of k.ik) {
-        if (r.f === 1 && r.w === 0) continue;
-        if (r.f >= 3 && r.f <= 15) {
-          if (!added) {
-            parts.push(lenField(3, utf8("好片")), lenField(4, utf8(HAOPIAN_ICON + "off.png")), lenField(5, utf8(HAOPIAN_ICON + "on.png")), ev(64), ev(1), ev(72), ev(1));
-            added = true;
-          }
-          continue;
-        }
-        parts.push(b.subarray(r.s, r.e));
-      }
-      if (!added) parts.push(lenField(3, utf8("好片")), lenField(4, utf8(HAOPIAN_ICON + "off.png")), lenField(5, utf8(HAOPIAN_ICON + "on.png")), ev(64), ev(1), ev(72), ev(1));
-      edits.set(it, lenField(1, concat(parts)));
-    }
-    if (!edits.size) return null;
-    const ver = vf.find(r => r.f === 4 && r.w === 2), old = ver ? ascii(b, ver.vs, ver.e) : null;
-    if (old && /^\d{6,}$/.test(old)) edits.set(ver, lenField(4, utf8(old.slice(0, -5) + "18181")));
-    const nvf = rebuild(b, v.vs, v.e, vf, edits);
-    return nvf ? lenField(x.f, concat([b.subarray(x.vs, v.s), lenField(2, nvf), b.subarray(v.e, x.e)])) : null;
-  }
-  function tabFix(b, x) {
-    if (TAB_HAOPIAN) return tabHaopian(b, x);
-    if (!ENABLE_CUT_TABS || anyName(b, x.vs, x.e) !== "GetTabListRsp") return null;
-    const rest = parse(b, ANYV, x.e);
-    const v = rest && rest.find(r => r.f === 2 && r.w === 2);
-    const vf = v && parse(b, v.vs, v.e);
-    if (!vf) return null;
-    const entries = vf.filter(r => r.f === 1 && r.w === 2);
-    const edits = new Map();
-    let pos = 0, removed = 0;
-    for (const it of entries) {
-      const k = tabEntryKind(b, it);
-      if (!k) return null;
-      const known = TABBAR.some(t => t.key === k.key || (!k.key && t.type === k.type));
-      const keep = !known || TAB_KEEP_KEYS.indexOf(k.key) >= 0 || (!k.key && TAB_KEEP_TYPES.indexOf(k.type) >= 0);
-      if (!keep) { edits.set(it, DROP); removed++; continue; }
-      const parts = [];
-      for (const r of k.ik) if (!(r.f === 2 && r.w === 0)) parts.push(b.subarray(r.s, r.e));
-      if (pos > 0) parts.splice(1, 0, ev(16), ev(pos)); // 位置 0 按 protobuf 惯例省略不写
-      edits.set(it, lenField(1, concat(parts)));
-      pos++;
-    }
-    if (!removed || pos < 2) return null;
-    const ver = vf.find(r => r.f === 4 && r.w === 2), old = ver ? ascii(b, ver.vs, ver.e) : null;
-    if (old && /^\d{6,}$/.test(old)) {
-      let h = 17;
-      for (const c of TAB_SIGN) h = (h * 131 + c.charCodeAt(0)) % 99991;
-      let nv = old.slice(0, -5) + String(100000 + h).slice(-5);
-      if (nv === old) nv = old.slice(0, -1) + (old.slice(-1) === "7" ? "3" : "7");
-      edits.set(ver, lenField(4, utf8(nv)));
-    }
-    const nvf = rebuild(b, v.vs, v.e, vf, edits);
-    return nvf ? lenField(x.f, concat([b.subarray(x.vs, v.s), lenField(2, nvf), b.subarray(v.e, x.e)])) : null;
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
-  // 设置主页（MVLSecondPageService/getMVLPage，page_setting）：里面有「存储空间管理」「播放设置」
-  const SET_MARK_A = utf8("clear_system_cache"), SET_MARK_B = utf8("playing_setting");
-  const SIMPLE_CHOICE_KEY = "simple_mode_choice";
-  // 选项值猜的：App 处理这个复选框时会核对值，对不上只记日志「value is not matched」，不会出错
-  const SIMPLE_CHOICES = [
-    ["simple", "精简模式（值 simple）"],
-    ["standard", "标准模式（值 standard）"],
-    ["normal", "标准模式（值 normal）"],
-    ["simple_mode", "精简模式（值 simple_mode）"],
-    ["1", "精简模式（值 1）"],
-    ["0", "标准模式（值 0）"]
-  ];
-  function kv(k, v) { return concat([lenField(1, utf8(k)), lenField(2, utf8(v))]); }
-  function settingItem(id, type, kvs, report, ops) {
-    return lenField(1, concat([
-      lenField(1, utf8(id)), lenField(2, utf8(type)),
-      concat(kvs.map(([k, v]) => lenField(3, kv(k, v)))),
-      lenField(5, concat([lenField(1, utf8("report_all")), lenField(2, concat([lenField(1, utf8(report)), lenField(2, kv("eid", report))]))])),
-      lenField(6, concat([lenField(1, utf8("all")), lenField(2, concat([
-        lenField(1, kv("key", "")), lenField(1, kv("op_checkbox_key", ops.checkbox || "")),
-        lenField(1, kv("op_switch_key", "")), lenField(1, kv("url", ops.url || ""))].concat(ops.checkbox ? [ev(40), ev(80)] : []))) ])),
-      lenField(8, new Uint8Array(0))
-    ]));
-  }
-  function settingGroup(id, title, items) {
-    return concat([lenField(1, utf8(id)), lenField(2, utf8("setting_group")), lenField(3, kv("title", title)),
-      lenField(4, concat([lenField(1, utf8("list")), lenField(2, concat(items))]))]);
-  }
-  // 设置主页：最上面加一个直达「界面功能设置」的入口
-  function uiPathEntryGroup() {
-    return settingGroup("hey_simple_mode_test", "", [settingItem("hey_simple_mode_test.list.0", "item_scheme",
-      [["title", "界面功能设置"]], "ui_path_opt_setting", { url: "txvideo://v.qq.com/UIPathOptSettingActivity" })]);
-  }
-  // 「界面功能设置」页（page_ui_path_opt_setting）：服务器给的是空页（帧头里带错误 bypass conf list is empty），
-  // 脚本换成正常页面：一组「模式选择」，选项值猜的（App 会核对值，对不上只记日志）
-  const UIPATH_EMPTY = utf8("page_id=page_ui_path_opt_setting");
-  function uiPathPage(u8) {
-    const hl = (u8[8] << 8) | u8[9], hs = 16, he = 16 + hl;
-    if (he !== u8.length) return null; // 只处理没有正文的空页
-    const hd = parse(u8, hs, he);
-    if (!hd) return null;
-    const keepHd = concat(hd.filter(x => x.f !== 5 && x.f !== 6).map(x => u8.subarray(x.s, x.e)));
-    const items = SIMPLE_CHOICES.map(([val, title], i) => settingItem("hey_mode_choice.list." + i, "item_checkbox",
-      [["item_key", val], ["title", title], ["subtitle", i ? "[]" : '[{"content":"Hey腾讯视频！补的选项。挨个点，点中对的那个 App 会提示「请上划退出腾讯视频App后重启进入」。","op_key":"","color_token":"C2"}]']],
-      SIMPLE_CHOICE_KEY, { checkbox: SIMPLE_CHOICE_KEY }));
-    const body = lenField(1, concat([lenField(1, utf8("normal")), lenField(2, lenField(1, settingGroup("hey_mode_choice", "模式选择", items)))]));
-    const out = concat([u8.subarray(0, 16), keepHd, body]);
-    put32(out, 4, out.length);
-    out[8] = (keepHd.length >> 8) & 255; out[9] = keepHd.length & 255;
-    return out;
-  }
-  // 结构：{1:{1:"normal", 2:{1:分组, 1:分组, …}}}，把我们的分组放到第一个
-  function addSimpleModeGroup(u8, bs) {
-    if (find(u8, utf8("hey_simple_mode_test"), bs, u8.length) >= 0) return null;
-    const top = parse(u8, bs, u8.length);
-    if (!top) return null;
-    for (const t of top) {
-      if (t.f !== 1 || t.w !== 2) continue;
-      const tf = parse(u8, t.vs, t.e);
-      const nm = tf && tf.find(z => z.f === 1 && z.w === 2), box = tf && tf.find(z => z.f === 2 && z.w === 2);
-      if (!nm || !box || ascii(u8, nm.vs, nm.e) !== "normal") continue;
-      const bf = parse(u8, box.vs, box.e);
-      if (!bf || !bf.some(z => z.f === 1 && z.w === 2)) continue;
-      const nbox = lenField(2, concat([lenField(1, uiPathEntryGroup()), u8.subarray(box.vs, box.e)]));
-      const m1 = new Map(); m1.set(box, nbox);
-      const nt = lenField(1, rebuild(u8, t.vs, t.e, tf, m1));
-      const m0 = new Map(); m0.set(t, nt);
-      return concat([u8.subarray(0, bs), rebuild(u8, bs, u8.length, top, m0)]);
-    }
-    return null;
-  }
-  function onTrpcResponse(raw) {
-    let u8 = raw, gz = false;
-    if (u8[0] === 0x1f && u8[1] === 0x8b) { u8 = gunzip(u8); gz = true; }
-    const fr = trpcFrame(u8);
-    if (!fr) return null;
-    if (ENABLE_CUT_TABS && fr.he === u8.length && find(u8, UIPATH_EMPTY, fr.hs, fr.he) >= 0) {
-      const up = uiPathPage(u8);
-      if (up) return gz ? gzip(up) : up;
-    }
-    if (ENABLE_CUT_TABS && find(u8, SET_MARK_A, fr.he, u8.length) >= 0 && find(u8, SET_MARK_B, fr.he, u8.length) >= 0) {
-      const so = addSimpleModeGroup(u8, fr.he);
-      if (so) { put32(so, 4, so.length); return gz ? gzip(so) : so; }
-    }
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
-    if ((ENABLE_CUT_TABS || TAB_HAOPIAN) && func && /\/getNaviPage$/.test(func) && find(u8, utf8("page_id"), fr.he, u8.length) >= 0 && find(u8, utf8("bottom"), fr.he, u8.length) >= 0) {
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
-  const AB_PATCH = { ios_nx_netframework_compatible: patchNoQuic, ios_nx_netframework_compatible_bbtf: patchNoQuic, network_resolve_config: patchNoPreResolve };
-  const AB_NEEDLES = [utf8("ios_nx_netframework_compatible"), utf8("network_resolve_config")];
-  // App 远程开关里的「简洁模式」带一个底栏裁剪功能：开关列表里没有就补一条，有就改成我们的白名单。
-  const TAB_CUT_KEY = "simple_mode_config";
-  function tabCutJson(js) {
-    let o = {};
-    try { if (js) o = JSON.parse(js) || {}; } catch (x) { o = {}; }
-    if (typeof o !== "object" || Array.isArray(o)) o = {};
-    const lc = o.launch_config && typeof o.launch_config === "object" ? o.launch_config : {};
-    lc.enable = 1;
-    lc.delay_create_tab_enable = 1;
-    if (typeof lc.delay_create_tab_whitelist !== "string") lc.delay_create_tab_whitelist = "";
-    const fc = o.feature_config && typeof o.feature_config === "object" ? o.feature_config : {};
-    fc.enable = 1;
-    fc.tab_bar_cut_enable = 1;
-    fc.tab_bar_cut_whitelist = TAB_CUT_LIST;
-    const out = { enable: 1, setting_enable: 1, launch_config: lc, feature_config: fc };
-    for (const k of Object.keys(o)) if (!(k in out)) out[k] = o[k];
-    return JSON.stringify(out);
-  }
-  function addTabCut(u8) {
-    const top = parse(u8, 0, u8.length);
-    if (!top) return null;
-    const keyB = utf8(TAB_CUT_KEY);
-    for (const x of top) {
-      if (x.f !== 3 || x.w !== 2 || find(u8, keyB, x.vs, x.e) < 0) continue;
-      const ef = parse(u8, x.vs, x.e);
-      const k = ef && ef.find(z => z.f === 1 && z.w === 2), v = ef && ef.find(z => z.f === 2 && z.w === 2);
-      if (!k || !v || ascii(u8, k.vs, k.e) !== TAB_CUT_KEY) continue;
-      const vf = parse(u8, v.vs, v.e), j = vf && vf.find(z => z.f === 1 && z.w === 2);
-      const nj = tabCutJson(j ? text(u8, j.vs, j.e) : "");
-      const vm = new Map();
-      if (j) vm.set(j, lenField(1, utf8(nj)));
-      const nv = j ? rebuild(u8, v.vs, v.e, vf, vm) : concat([lenField(1, utf8(nj)), u8.subarray(v.vs, v.e)]);
-      const em = new Map(); em.set(v, lenField(2, nv));
-      const ex = new Map(); ex.set(x, lenField(3, rebuild(u8, x.vs, x.e, ef, em)));
-      return rebuild(u8, 0, u8.length, top, ex);
-    }
-    const TAB_CUT_EXP_ID = 11276; // 这个开关在服务器上的实验编号
-    const entry = concat([lenField(1, keyB), lenField(2, concat([lenField(1, utf8(tabCutJson(""))), ev(16), ev(TAB_CUT_EXP_ID), lenField(4, keyB)]))]);
-    return concat([u8, lenField(3, entry)]);
-  }
-  function onAbConfig(raw) {
-    let u8 = raw, gz = false;
-    if (u8[0] === 0x1f && u8[1] === 0x8b) { u8 = gunzip(u8); gz = true; }
-    const top = parse(u8, 0, u8.length);
-    if (!top) return null;
-    const edits = new Map();
-    for (const x of top) {
-      if (x.f !== 3 || x.w !== 2 || !AB_NEEDLES.some(kb => find(u8, kb, x.vs, x.e) >= 0)) continue;
-      const ef = parse(u8, x.vs, x.e);
-      const k = ef && ef.find(z => z.f === 1 && z.w === 2), v = ef && ef.find(z => z.f === 2 && z.w === 2);
-      const key = k && v ? ascii(u8, k.vs, k.e) : null;
-      if (!key || !Object.prototype.hasOwnProperty.call(AB_PATCH, key)) continue;
-      const vf = parse(u8, v.vs, v.e), j = vf && vf.find(z => z.f === 1 && z.w === 2);
-      if (!j) continue;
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
-    if (ENABLE_CUT_TABS && top.some(x => x.f === 1 && x.w === 0)) out = addTabCut(out || u8);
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
- 处理 res/parsed/Hey-sayiwanna/js/Txvideoad.surge.v1.31.js · 删除成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,1786 +0,0 @@
-/*
- * Txvideoad.surge.v1.31.js（Hey腾讯视频！v1.30 的第二版脚本：设置入口只叫「界面功能设置」；模块里响应脚本改用 jsc 引擎、拦截规则改 REJECT-NO-DROP 提速，脚本逻辑不变）
- * v1.30：把 tabbar 分支的底栏功能并回主线，按 App 版本自动选（看请求头里的版本号），模块参数 tabbar 可以改：
- *   · 自动（默认）：9.04.66 及以前 = 首页+会员+我的；之后的版本 = 好片。
- *   · 好片：底栏「好物」那格换成「好片」——页面编号 18（App 自带的「榜单 / 筛选」片库页），名字「好片」，
- *     图标是仓库里自己画的 👍（TencentVideo/icons/haopian_off.png / haopian_on.png，黑色，App 按主题自动上色），去掉好物的动画图标。
- *     9.04.80 / 9.04.90 实测：App 认得的底栏编号只有 0～10、16、18、21，能打开内容的只有 18，其余空白；底栏个数写死 5 个。
- *   · 首页+会员+我的（或编号 1+3+5）：只留三格。只在 9.04.66 及更早版本有效——这些版本的远程开关走明文 config.ab，
- *     脚本补上 simple_mode_config（setting_enable + 底栏裁剪白名单），设置页最上面加「界面功能设置」入口，选「精简模式」后底栏变三格；
- *     9.04.80 起远程开关改走加密的 rdelivery v3，改不了。
- *   · 全部：底栏原样。
- *   个人中心底部「更多功能」一直隐藏（不再给参数）。
- * 去广告部分基于 TG@ZenMoFiShi (TxvideoAD.snippet / Txvideoad.js, 2026-11-03)
- */
-(() => {
-  function parseArgs(raw) {
-    const out = {};
-    if (typeof raw !== "string" || !raw) return out;
-    for (const part of raw.split("&")) {
-      const eq = part.indexOf("=");
-      if (eq <= 0) continue;
-      let k = part.slice(0, eq).trim(),
-        v = part.slice(eq + 1).trim();
-      try {
-        k = decodeURIComponent(k);
-        v = decodeURIComponent(v);
-      } catch (x) {}
-      if (v.indexOf("{{") >= 0) continue; // Surge 没替换的占位符当作没填
-      out[k] = v;
-    }
-    return out;
-  }
-  const ARGS = parseArgs(typeof $argument !== "undefined" ? $argument : "");
-
-  // 底栏入口（9.04.90 接口）：type＝底栏数据里每个入口的 1 号字段，no＝给用户的编号
-  const TABBAR = [{
-      no: 1,
-      pos: 0,
-      type: 0,
-      key: "main_entrance",
-      names: ["首页"],
-      must: true
-    },
-    {
-      no: 2,
-      pos: 1,
-      type: 1,
-      key: "smallvideo_entrance",
-      names: ["短剧"]
-    },
-    {
-      no: 3,
-      pos: 2,
-      type: 2,
-      key: "vip_entrance",
-      names: ["会员", "会员专区", "会员中心", "vip"]
-    },
-    {
-      no: 4,
-      pos: 3,
-      type: 21,
-      key: "goods_entrance",
-      names: ["好物"]
-    },
-    {
-      no: 5,
-      pos: 4,
-      type: 4,
-      key: "personal_entrance",
-      names: ["我的", "个人中心"],
-      must: true
-    }
-  ];
-  // App 版本：请求头 UA 里有「live4iphoneRel/9.04.66 (…)」；rdelivery 的请求只有构建号「live4iphoneRel/25187 CFNetwork…」或「qqlive4iphone」，
-  // 所以见到带版本号的就记下来（$persistentStore：HeyTV_app_ver），没有的时候用记下的。9.04.66 的构建号是 25187、9.04.80 是 25262。
-  const OLD_MAX = 90466,
-    OLD_BUILD_MAX = 25187,
-    VER_KEY = "HeyTV_app_ver";
-
-  function appVersion() {
-    let ua = "";
-    try {
-      const h = (typeof $request !== "undefined" && $request && $request
-        .headers) || {};
-      for (const k of Object.keys(h))
-        if (k.toLowerCase() === "user-agent") ua = String(h[k] || "");
-    } catch (e) {}
-    const m = /live4iphone\w*\/(\d+)\.(\d+)\.(\d+)/i.exec(ua);
-    let saved = null;
-    try {
-      saved = typeof $persistentStore !== "undefined" ? $persistentStore.read(
-        VER_KEY) : (typeof $prefs !== "undefined" ? $prefs.valueForKey(
-        VER_KEY) : null);
-    } catch (e) {}
-    if (m) {
-      const v = (+m[1]) * 10000 + (+m[2]) * 100 + (+m[3]);
-      if (String(v) !== saved) {
-        try {
-          if (typeof $persistentStore !== "undefined") $persistentStore.write(
-            String(v), VER_KEY);
-          else if (typeof $prefs !== "undefined") $prefs.setValueForKey(
-            String(v), VER_KEY);
-        } catch (e) {}
-      }
-      return v;
-    }
-    const b = /live4iphone\w*\/(\d{5,})\s+CFNetwork/i.exec(ua);
-    if (b) return +b[1] <= OLD_BUILD_MAX ? OLD_MAX : OLD_MAX + 14;
-    return saved && /^\d+$/.test(saved) ? +saved : 0;
-  }
-  const APP_VER = appVersion();
-  const IS_OLD_APP = APP_VER > 0 && APP_VER <= OLD_MAX;
-  // tabbar 没填 / 填「自动」：9.04.66 及以前 → 首页+会员+我的（精简模式）；之后的版本 → 好片
-  const TAB_ARG = (ARGS.tabbar == null || /^\s*(?:自动|auto)?\s*$/i.test(ARGS
-    .tabbar)) ? (IS_OLD_APP ? "首页+会员+我的" : "好片") : String(ARGS.tabbar);
-  const TAB_HAOPIAN = /好片/.test(TAB_ARG);
-  const HAOPIAN_TYPE = 18;
-  const HAOPIAN_ICON =
-    "https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/TencentVideo/icons/haopian_";
-
-  function pickTabs() {
-    if (TAB_HAOPIAN) return null; // 「好片」不是「留哪几格」，别误开精简模式那一套
-    const v = TAB_ARG;
-    if (typeof v !== "string" || !v.trim() || /全部/.test(v)) return null;
-    const words = v.toLowerCase().split(/[+＋,，、;；\/\s]+/).filter(Boolean);
-    const keep = TABBAR.filter(t => t.must || words.some(w => w === String(t
-      .no) || t.names.indexOf(w) >= 0));
-    return keep.length < TABBAR.length ? keep : null;
-  }
-  const TAB_KEEP = pickTabs();
-  const ENABLE_CUT_TABS = TAB_KEEP !== null;
-  const TAB_KEEP_TYPES = ENABLE_CUT_TABS ? TAB_KEEP.map(t => t.type) : [];
-  const TAB_KEEP_KEYS = ENABLE_CUT_TABS ? TAB_KEEP.map(t => t.key) : [];
-  const TAB_SIGN = TAB_KEEP_TYPES.join("-");
-  // 底栏裁剪白名单：入口类型和原始位置都写上（好物类型 21、位置 3），不管 App 按哪种认都对得上
-  const TAB_CUT_LIST = ENABLE_CUT_TABS ? Array.from(new Set([].concat(...
-      TAB_KEEP.map(t => [t.type, t.pos])))).sort((a, b) => a - b).join(";") :
-    "";
-
-  function isOn(v, dflt) {
-    if (typeof v !== "string" || !v) return dflt;
-    return !/^(?:0|false|否|关|不|保留|显示)/.test(v);
-  }
-  const ENABLE_DROP_MORE = true; // 个人中心「更多功能」一直隐藏（v1.30 起不再给参数）
-  const AD_ANY = ["AdResponseInfo", "InnerAdPromotionEventList",
-    "InnerAdCommonPromotionEventActivityList", "LoadingConfig",
-    "PreloadResourceInfo", "AdFeedInfo"
-  ];
-  const DROP_MODULES = ENABLE_DROP_MORE ? ["user_center_more_function"] : [];
-  const AD_MODULE_IDS = ["outerPaster"];
-  const FEED_MODULE_TAGS = ["waterfall_feeds_module_mergeid"];
-  const MARKERS = ["AdFeedInfo", "AdResponseInfo", "InnerAd", "LoadingConfig",
-    "PreloadResourceInfo", "GetTabListRsp", "_ad", "teenager_popup_ctrl"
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
-
-  function text(b, s, e) {
-    let r = "";
-    for (let i = s; i < e; i++) r += "%" + (b[i] < 16 ? "0" : "") + b[i]
-      .toString(16);
-    try {
-      return decodeURIComponent(r);
-    } catch (x) {
-      return null;
-    }
-  }
-
-  function ascii(b, s, e) {
-    let r = "";
-    for (let i = s; i < e; i++) {
-      if (b[i] < 32 || b[i] > 126) return null;
-      r += String.fromCharCode(b[i]);
-    }
-    return r;
-  }
-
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
-
-  function find(h, n, s, e) {
-    const f = n[0],
-      m = n.length;
-    outer: for (let i = s; i <= e - m; i++) {
-      if (h[i] !== f) continue;
-      for (let j = 1; j < m; j++)
-        if (h[i + j] !== n[j]) continue outer;
-      return i;
-    }
-    return -1;
-  }
-
-  function u32(b, p) {
-    return ((b[p] << 24) >>> 0) + (b[p + 1] << 16) + (b[p + 2] << 8) + b[p +
-      3];
-  }
-
-  function put32(b, p, v) {
-    b[p] = (v >>> 24) & 255;
-    b[p + 1] = (v >>> 16) & 255;
-    b[p + 2] = (v >>> 8) & 255;
-    b[p + 3] = v & 255;
-  }
-
-  function toU8(x) {
-    if (!x) return null;
-    const tag = Object.prototype.toString.call(x);
-    if (tag === "[object Uint8Array]") return x;
-    if (tag === "[object ArrayBuffer]") return new Uint8Array(x);
-    if (ArrayBuffer.isView(x)) return new Uint8Array(x.buffer, x.byteOffset, x
-      .byteLength);
-    return null;
-  }
-
-  function toBuf(u) {
-    return u.buffer.slice(u.byteOffset, u.byteOffset + u.byteLength);
-  }
-
-  const LB = [3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43,
-    51, 59, 67, 83, 99, 115, 131, 163, 195, 227, 258
-  ];
-  const LE = [0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4,
-    4, 4, 4, 5, 5, 5, 5, 0
-  ];
-  const DB = [1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257,
-    385, 513, 769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385,
-    24577
-  ];
-  const DE = [0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9,
-    9, 10, 10, 11, 11, 12, 12, 13, 13
-  ];
-  const CLO = [16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1,
-    15
-  ];
-
-  function huff(len, n) {
-    const count = new Uint16Array(16),
-      offs = new Uint16Array(16),
-      sym = new Uint16Array(n);
-    for (let i = 0; i < n; i++) count[len[i]]++;
-    count[0] = 0;
-    for (let i = 1; i < 16; i++) offs[i] = offs[i - 1] + count[i - 1];
-    for (let i = 0; i < n; i++)
-      if (len[i]) sym[offs[len[i]]++] = i;
-    return {
-      count: count,
-      sym: sym
-    };
-  }
-
-  function inflate(src, start) {
-    let ip = start,
-      bb = 0,
-      bc = 0,
-      op = 0,
-      out = new Uint8Array(src.length * 4 + 4096);
-
-    function room(n) {
-      if (op + n <= out.length) return;
-      let l = out.length * 2;
-      while (l < op + n) l *= 2;
-      const o = new Uint8Array(l);
-      o.set(out.subarray(0, op));
-      out = o;
-    }
-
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
-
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
-            for (let i = 0; i < 288; i++) l[i] = i < 144 ? 8 : i < 256 ? 9 :
-              i < 280 ? 7 : 8;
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
-              let r, v = 0;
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
-    return {
-      data: out.subarray(0, op),
-      end: ip
-    };
-  }
-
-  function gunzip(b) {
-    if (b[0] !== 0x1f || b[1] !== 0x8b || b[2] !== 8) throw new Error(
-      "not gzip");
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
-    const isize = (b[r.end + 4] | (b[r.end + 5] << 8) | (b[r.end + 6] << 16) |
-      (b[r.end + 7] << 24)) >>> 0;
-    if (isize !== (r.data.length >>> 0)) throw new Error("gzip size");
-    return r.data;
-  }
-  let CRC = null;
-
-  function crc32(b) {
-    if (!CRC) {
-      CRC = new Uint32Array(256);
-      for (let n = 0; n < 256; n++) {
-        let c = n;
-        for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>>
-          1;
-        CRC[n] = c >>> 0;
-      }
-    }
-    let c = 0xffffffff;
-    for (let i = 0; i < b.length; i++) c = CRC[(c ^ b[i]) & 255] ^ (c >>> 8);
-    return (c ^ 0xffffffff) >>> 0;
-  }
-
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
-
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
-
-  function ev(v) {
-    const a = [];
-    while (v >= 128) {
-      a.push((v % 128) | 128);
-      v = Math.floor(v / 128);
-    }
-    a.push(v);
-    return new Uint8Array(a);
-  }
-
-  function lenField(f, d) {
-    return concat([ev(f * 8 + 2), ev(d.length), d]);
-  }
-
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
-        out.push({
-          f: f,
-          w: w,
-          s: ts,
-          vs: p,
-          e: VP,
-          v: v
-        });
-        p = VP;
-      } else if (w === 1 || w === 5) {
-        const n = w === 1 ? 8 : 4;
-        if (p + n > e) return null;
-        out.push({
-          f: f,
-          w: w,
-          s: ts,
-          vs: p,
-          e: p + n
-        });
-        p += n;
-      } else if (w === 2) {
-        const l = rv(b, p, e);
-        if (l < 0) return null;
-        p = VP;
-        if (p + l > e) return null;
-        out.push({
-          f: f,
-          w: w,
-          s: ts,
-          vs: p,
-          e: p + l
-        });
-        p += l;
-      } else return null;
-    }
-    return out;
-  }
-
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
-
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
-
-  function indexMarkers(b, s, e) {
-    MARK = {};
-    ALL = [];
-    for (const m of MARKERS) {
-      const nb = utf8(m),
-        arr = [];
-      for (let p = s;
-        (p = find(b, nb, p, e)) >= 0; p += nb.length) arr.push(p);
-      MARK[m] = arr;
-      ALL = ALL.concat(arr);
-    }
-    ALL.sort((x, y) => x - y);
-  }
-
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
-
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
-
-  function blocksAt(b, kids) {
-    let level = [kids];
-    for (const f of [2, 5, 1]) {
-      const next = [];
-      for (const k of level)
-        for (const c of kidsOf(b, k, f)) next.push(c);
-      level = next;
-      if (!level.length) break;
-    }
-    return level;
-  }
-
-  function adBlock(b, k) {
-    return k.some(x => (x.f === 3 || x.f === 4) && x.w === 2 && AD_ANY
-      .indexOf(anyName(b, x.vs, x.e)) >= 0);
-  }
-
-  function adAtPath(b, kids) {
-    return blocksAt(b, kids).some(k => adBlock(b, k));
-  }
-
-  function adOnlyAtPath(b, kids) {
-    const l = blocksAt(b, kids);
-    return l.length > 0 && l.every(k => adBlock(b, k));
-  }
-
-  function wrapsAny(b, k) {
-    if (anyName(b, k.vs, k.e)) return true;
-    const w = parse(b, k.vs, k.e);
-    return !!w && w.some(z => z.f === 2 && z.w === 2 && anyName(b, z.vs, z
-    .e));
-  }
-
-  function isAdElement(b, x, kids) {
-    for (const k of kids) {
-      if (k.w !== 2 || (k.f !== 1 && k.f !== 2 && k.f !== 10)) continue;
-      if (k.f === 10 && has("AdFeedInfo", k.vs, k.e) && wrapsAny(b, k))
-      return true;
-      const t = anyName(b, k.vs, k.e);
-      if (t && AD_ANY.indexOf(t) >= 0) return true;
-    }
-    const f1 = kids.find(k => k.f === 1 && k.w === 2),
-      f2 = kids.find(k => k.f === 2 && k.w === 2);
-    if (f1 && f2 && f2.e - f2.vs > 3 && f2.e - f2.vs < 64) {
-      const t = ascii(b, f2.vs, f2.e),
-        id = ascii(b, f1.vs, f1.e);
-      if (t && id && DROP_MODULES.indexOf(t) >= 0 && /\.\d+\.\d+$/.test(id))
-        return true;
-      if (t && id !== null && /^[a-z0-9_]+$/.test(t) &&
-        /(^ad_|_ad_|_ad$|^mod_ad|adfeed$)/.test(t) && (id === "" ||
-          /\.\d+\.\d+$/.test(id) || /^(?:ad_block_|mod_ad)/.test(id)))
-      return true;
-      if (id && /^(?:ad_block_\d+|mod_adfeed)$/.test(id) && has("AdFeedInfo",
-          x.vs, x.e)) return true;
-    }
-    if ((!f1 || f1.e === f1.vs || AD_MODULE_IDS.indexOf(ascii(b, f1.vs, f1
-        .e)) >= 0) && has("AdFeedInfo", x.vs, x.e) && adAtPath(b, kids))
-      return true;
-    if (adOnlyAtPath(b, kids)) return true;
-    if (x.f === 1 && adBlock(b, kids)) return true;
-    return false;
-  }
-  // 底栏：GetTabListRsp 里 2 号字段是底栏数据，其中每个 1 号字段是一个入口（1 号＝类型、2 号＝位置、22 号里 1 号＝入口名），
-  // 4 号字段是这份底栏的版本号。删掉不要的入口、把剩下的位置重新排成 0,1,2…，再换一个版本号，App 才不会接着用本地缓存的旧底栏。
-  function tabEntryKind(b, it) {
-    const ik = parse(b, it.vs, it.e);
-    if (!ik) return null;
-    let type = 0,
-      key = "";
-    for (const r of ik) {
-      if (r.f === 1 && r.w === 0) type = r.v;
-      if (r.f === 22 && r.w === 2) {
-        const rk = parse(b, r.vs, r.e),
-          k1 = rk && rk.find(z => z.f === 1 && z.w === 2);
-        if (k1) key = ascii(b, k1.vs, k1.e) || "";
-      }
-    }
-    return {
-      ik,
-      type,
-      key
-    };
-  }
-  // 好物 → 好片：1 号字段（页面编号）换 18，3 号名字，4 / 5 号图标（未选中 / 选中），8 / 9 号 = 1（让 App 按主题上色），
-  // 去掉 6 / 7 号（深色模式图标）和 10～15 号（动画图标），别的字段（位置、上报信息）原样留着
-  function tabHaopian(b, x) {
-    if (anyName(b, x.vs, x.e) !== "GetTabListRsp") return null;
-    const rest = parse(b, ANYV, x.e);
-    const v = rest && rest.find(r => r.f === 2 && r.w === 2);
-    const vf = v && parse(b, v.vs, v.e);
-    if (!vf) return null;
-    const edits = new Map();
-    for (const it of vf.filter(r => r.f === 1 && r.w === 2)) {
-      const k = tabEntryKind(b, it);
-      if (!k || k.key !== "goods_entrance") continue;
-      const parts = [ev(8), ev(HAOPIAN_TYPE)];
-      let added = false;
-      for (const r of k.ik) {
-        if (r.f === 1 && r.w === 0) continue;
-        if (r.f >= 3 && r.f <= 15) {
-          if (!added) {
-            parts.push(lenField(3, utf8("好片")), lenField(4, utf8(
-              HAOPIAN_ICON + "off.png")), lenField(5, utf8(HAOPIAN_ICON +
-              "on.png")), ev(64), ev(1), ev(72), ev(1));
-            added = true;
-          }
-          continue;
-        }
-        parts.push(b.subarray(r.s, r.e));
-      }
-      if (!added) parts.push(lenField(3, utf8("好片")), lenField(4, utf8(
-        HAOPIAN_ICON + "off.png")), lenField(5, utf8(HAOPIAN_ICON +
-        "on.png")), ev(64), ev(1), ev(72), ev(1));
-      edits.set(it, lenField(1, concat(parts)));
-    }
-    if (!edits.size) return null;
-    const ver = vf.find(r => r.f === 4 && r.w === 2),
-      old = ver ? ascii(b, ver.vs, ver.e) : null;
-    if (old && /^\d{6,}$/.test(old)) edits.set(ver, lenField(4, utf8(old
-      .slice(0, -5) + "18181")));
-    const nvf = rebuild(b, v.vs, v.e, vf, edits);
-    return nvf ? lenField(x.f, concat([b.subarray(x.vs, v.s), lenField(2,
-      nvf), b.subarray(v.e, x.e)
-    ])) : null;
-  }
-
-  function tabFix(b, x) {
-    if (TAB_HAOPIAN) return tabHaopian(b, x);
-    if (!ENABLE_CUT_TABS || anyName(b, x.vs, x.e) !== "GetTabListRsp")
-    return null;
-    const rest = parse(b, ANYV, x.e);
-    const v = rest && rest.find(r => r.f === 2 && r.w === 2);
-    const vf = v && parse(b, v.vs, v.e);
-    if (!vf) return null;
-    const entries = vf.filter(r => r.f === 1 && r.w === 2);
-    const edits = new Map();
-    let pos = 0,
-      removed = 0;
-    for (const it of entries) {
-      const k = tabEntryKind(b, it);
-      if (!k) return null;
-      const known = TABBAR.some(t => t.key === k.key || (!k.key && t.type ===
-        k.type));
-      const keep = !known || TAB_KEEP_KEYS.indexOf(k.key) >= 0 || (!k.key &&
-        TAB_KEEP_TYPES.indexOf(k.type) >= 0);
-      if (!keep) {
-        edits.set(it, DROP);
-        removed++;
-        continue;
-      }
-      const parts = [];
-      for (const r of k.ik)
-        if (!(r.f === 2 && r.w === 0)) parts.push(b.subarray(r.s, r.e));
-      if (pos > 0) parts.splice(1, 0, ev(16), ev(
-      pos)); // 位置 0 按 protobuf 惯例省略不写
-      edits.set(it, lenField(1, concat(parts)));
-      pos++;
-    }
-    if (!removed || pos < 2) return null;
-    const ver = vf.find(r => r.f === 4 && r.w === 2),
-      old = ver ? ascii(b, ver.vs, ver.e) : null;
-    if (old && /^\d{6,}$/.test(old)) {
-      let h = 17;
-      for (const c of TAB_SIGN) h = (h * 131 + c.charCodeAt(0)) % 99991;
-      let nv = old.slice(0, -5) + String(100000 + h).slice(-5);
-      if (nv === old) nv = old.slice(0, -1) + (old.slice(-1) === "7" ? "3" :
-        "7");
-      edits.set(ver, lenField(4, utf8(nv)));
-    }
-    const nvf = rebuild(b, v.vs, v.e, vf, edits);
-    return nvf ? lenField(x.f, concat([b.subarray(x.vs, v.s), lenField(2,
-      nvf), b.subarray(v.e, x.e)
-    ])) : null;
-  }
-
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
-
-  function transform(b, s, e) {
-    const top = parse(b, s, e);
-    if (!top) return null;
-    if (has("teenager_popup_ctrl", s, e)) {
-      const isCtrl = top.some(x => {
-        if (x.f !== 7 || x.w !== 2) return false;
-        const k = parse(b, x.vs, x.e),
-          v = k && k.find(z => z.f === 2 && z.w === 2);
-        return !!v && ascii(b, v.vs, v.e) === "teenager_popup_ctrl";
-      });
-      if (isCtrl) {
-        const edits = new Map();
-        for (const x of top)
-          if (x.f === 1) edits.set(x, DROP);
-        return rebuild(b, s, e, top, edits);
-      }
-    }
-    if (find(b, PC_PAGE, s, e) >= 0) {
-      const f5 = top.find(x => x.f === 5 && x.w === 2 && find(b, PC_PAGE, x
-        .vs, x.e) >= 0);
-      if (f5) {
-        const edits = new Map();
-        for (const x of top)
-          if (x.w === 2 && x !== f5 && find(b, AD_FEED, x.vs, x.e) >= 0) edits
-            .set(x, DROP);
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
-    const KEY = [110, 97, 118, 105, 95, 97, 100, 100, 99, 104, 97, 110, 95,
-      98, 116, 110, 95
-    ];
-
-    function hasKey(s, e) {
-      const lim = e - KEY.length;
-      for (let i = s;
-        (i = b.indexOf(110, i)) >= 0 && i <= lim; i++) {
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
-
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
-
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
-          out.push({
-            f: f,
-            w: w,
-            s: ts,
-            vs: p,
-            e: P,
-            v: v
-          });
-          p = P;
-        } else if (w === 2) {
-          const l = rd(p, e);
-          if (l < 0 || P + l > e) return null;
-          out.push({
-            f: f,
-            w: w,
-            s: ts,
-            vs: P,
-            e: P + l
-          });
-          p = P + l;
-        } else if (w === 1 || w === 5) {
-          const n = w === 1 ? 8 : 4;
-          if (p + n > e) return null;
-          out.push({
-            f: f,
-            w: w,
-            s: ts,
-            vs: p,
-            e: p + n
-          });
-          p += n;
-        } else return null;
-      }
-      return p === e ? out : null;
-    }
-
-    function enc(v) {
-      const a = [];
-      while (v >= 128) {
-        a.push((v % 128) | 128);
-        v = Math.floor(v / 128);
-      }
-      a.push(v);
-      return new Uint8Array(a);
-    }
-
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
-
-    function asc(s, e) {
-      let r = "";
-      for (let i = s; i < e; i++) {
-        const c = b[i];
-        if (c < 32 || c > 126) return null;
-        r += String.fromCharCode(c);
-      }
-      return r;
-    }
-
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
-            u = q && q.find(y => y.f === 2 && y.w === 2);
-          if (u) url = asc(u.vs, u.e) || "";
-        } else if (z.f === 17 && z.w === 2 && hasKey(z.vs, z.e)) btn = true;
-      }
-      return btn && f5 === 1 && f7 === 2 &&
-        /^https?:\/\/[^\/]+\/(?:s\/topic\/|magic-act\/)/.test(url);
-    }
-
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
-
-  function txChanFrame(u8) {
-    if (u8.length < 200 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
-    const total = ((u8[4] << 24) >>> 0) + (u8[5] << 16) + (u8[6] << 8) + u8[
-      7],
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
-
-  function isChanList(u8, s) {
-    const m = [69, 100, 105, 116, 67, 104, 97, 110, 110, 101, 108, 76, 105,
-      115, 116, 65, 99, 116, 105, 118, 105, 116, 121
-    ];
-    const lim = u8.length - m.length;
-    for (let i = s;
-      (i = u8.indexOf(69, i)) >= 0 && i <= lim; i++) {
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
-
-  function trpcFrame(u8) {
-    if (u8.length < 16 || u8[0] !== 0x09 || u8[1] !== 0x30) return null;
-    const total = u32(u8, 4),
-      hl = (u8[8] << 8) | u8[9];
-    if (total !== u8.length || 16 + hl > total) return null;
-    return {
-      hs: 16,
-      he: 16 + hl
-    };
-  }
-  // 设置主页（MVLSecondPageService/getMVLPage，page_setting）：里面有「存储空间管理」「播放设置」
-  const SET_MARK_A = utf8("clear_system_cache"),
-    SET_MARK_B = utf8("playing_setting");
-  const SIMPLE_CHOICE_KEY = "simple_mode_choice";
-  // 选项值猜的：App 处理这个复选框时会核对值，对不上只记日志「value is not matched」，不会出错
-  const SIMPLE_CHOICES = [
-    ["simple", "精简模式（值 simple）"],
-    ["standard", "标准模式（值 standard）"],
-    ["normal", "标准模式（值 normal）"],
-    ["simple_mode", "精简模式（值 simple_mode）"],
-    ["1", "精简模式（值 1）"],
-    ["0", "标准模式（值 0）"]
-  ];
-
-  function kv(k, v) {
-    return concat([lenField(1, utf8(k)), lenField(2, utf8(v))]);
-  }
-
-  function settingItem(id, type, kvs, report, ops) {
-    return lenField(1, concat([
-      lenField(1, utf8(id)), lenField(2, utf8(type)),
-      concat(kvs.map(([k, v]) => lenField(3, kv(k, v)))),
-      lenField(5, concat([lenField(1, utf8("report_all")), lenField(2,
-        concat([lenField(1, utf8(report)), lenField(2, kv("eid",
-          report))]))])),
-      lenField(6, concat([lenField(1, utf8("all")), lenField(2, concat([
-        lenField(1, kv("key", "")), lenField(1, kv(
-          "op_checkbox_key", ops.checkbox || "")),
-        lenField(1, kv("op_switch_key", "")), lenField(1, kv(
-          "url", ops.url || ""))
-      ].concat(ops.checkbox ? [ev(40), ev(80)] : [])))])),
-      lenField(8, new Uint8Array(0))
-    ]));
-  }
-
-  function settingGroup(id, title, items) {
-    return concat([lenField(1, utf8(id)), lenField(2, utf8("setting_group")),
-      lenField(3, kv("title", title)),
-      lenField(4, concat([lenField(1, utf8("list")), lenField(2, concat(
-        items))]))
-    ]);
-  }
-  // 设置主页：最上面加一个直达「界面功能设置」的入口
-  function uiPathEntryGroup() {
-    return settingGroup("hey_simple_mode_test", "", [settingItem(
-      "hey_simple_mode_test.list.0", "item_scheme",
-      [
-        ["title", "界面功能设置"]
-      ], "ui_path_opt_setting", {
-        url: "txvideo://v.qq.com/UIPathOptSettingActivity"
-      })]);
-  }
-  // 「界面功能设置」页（page_ui_path_opt_setting）：服务器给的是空页（帧头里带错误 bypass conf list is empty），
-  // 脚本换成正常页面：一组「模式选择」，选项值猜的（App 会核对值，对不上只记日志）
-  const UIPATH_EMPTY = utf8("page_id=page_ui_path_opt_setting");
-
-  function uiPathPage(u8) {
-    const hl = (u8[8] << 8) | u8[9],
-      hs = 16,
-      he = 16 + hl;
-    if (he !== u8.length) return null; // 只处理没有正文的空页
-    const hd = parse(u8, hs, he);
-    if (!hd) return null;
-    const keepHd = concat(hd.filter(x => x.f !== 5 && x.f !== 6).map(x => u8
-      .subarray(x.s, x.e)));
-    const items = SIMPLE_CHOICES.map(([val, title], i) => settingItem(
-      "hey_mode_choice.list." + i, "item_checkbox",
-      [
-        ["item_key", val],
-        ["title", title],
-        ["subtitle", i ? "[]" :
-          '[{"content":"Hey腾讯视频！补的选项。挨个点，点中对的那个 App 会提示「请上划退出腾讯视频App后重启进入」。","op_key":"","color_token":"C2"}]'
-        ]
-      ],
-      SIMPLE_CHOICE_KEY, {
-        checkbox: SIMPLE_CHOICE_KEY
-      }));
-    const body = lenField(1, concat([lenField(1, utf8("normal")), lenField(2,
-      lenField(1, settingGroup("hey_mode_choice", "模式选择", items)))]));
-    const out = concat([u8.subarray(0, 16), keepHd, body]);
-    put32(out, 4, out.length);
-    out[8] = (keepHd.length >> 8) & 255;
-    out[9] = keepHd.length & 255;
-    return out;
-  }
-  // 结构：{1:{1:"normal", 2:{1:分组, 1:分组, …}}}，把我们的分组放到第一个
-  function addSimpleModeGroup(u8, bs) {
-    if (find(u8, utf8("hey_simple_mode_test"), bs, u8.length) >= 0)
-    return null;
-    const top = parse(u8, bs, u8.length);
-    if (!top) return null;
-    for (const t of top) {
-      if (t.f !== 1 || t.w !== 2) continue;
-      const tf = parse(u8, t.vs, t.e);
-      const nm = tf && tf.find(z => z.f === 1 && z.w === 2),
-        box = tf && tf.find(z => z.f === 2 && z.w === 2);
-      if (!nm || !box || ascii(u8, nm.vs, nm.e) !== "normal") continue;
-      const bf = parse(u8, box.vs, box.e);
-      if (!bf || !bf.some(z => z.f === 1 && z.w === 2)) continue;
-      const nbox = lenField(2, concat([lenField(1, uiPathEntryGroup()), u8
-        .subarray(box.vs, box.e)
-      ]));
-      const m1 = new Map();
-      m1.set(box, nbox);
-      const nt = lenField(1, rebuild(u8, t.vs, t.e, tf, m1));
-      const m0 = new Map();
-      m0.set(t, nt);
-      return concat([u8.subarray(0, bs), rebuild(u8, bs, u8.length, top,
-      m0)]);
-    }
-    return null;
-  }
-
-  function onTrpcResponse(raw) {
-    let u8 = raw,
-      gz = false;
-    if (u8[0] === 0x1f && u8[1] === 0x8b) {
-      u8 = gunzip(u8);
-      gz = true;
-    }
-    const fr = trpcFrame(u8);
-    if (!fr) return null;
-    if (ENABLE_CUT_TABS && fr.he === u8.length && find(u8, UIPATH_EMPTY, fr
-        .hs, fr.he) >= 0) {
-      const up = uiPathPage(u8);
-      if (up) return gz ? gzip(up) : up;
-    }
-    if (ENABLE_CUT_TABS && find(u8, SET_MARK_A, fr.he, u8.length) >= 0 &&
-      find(u8, SET_MARK_B, fr.he, u8.length) >= 0) {
-      const so = addSimpleModeGroup(u8, fr.he);
-      if (so) {
-        put32(so, 4, so.length);
-        return gz ? gzip(so) : so;
-      }
-    }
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
-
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
-      fn = hd && hd.find(x => x.f === 7 && x.w === 2);
-    const func = fn ? ascii(u8, fn.vs, fn.e) : null;
-    if ((ENABLE_CUT_TABS || TAB_HAOPIAN) && func && /\/getNaviPage$/.test(
-        func) && find(u8, utf8("page_id"), fr.he, u8.length) >= 0 && find(u8,
-        utf8("bottom"), fr.he, u8.length) >= 0) {
-      const key = utf8("data_identifier"),
-        kp = find(u8, key, fr.he, u8.length);
-      if (kp >= 0) {
-        const out = u8.slice();
-        let p = kp + key.length;
-        while (p < out.length && (out[p] < 48 || out[p] > 57)) p++;
-        const s = p;
-        while (p < out.length && out[p] >= 48 && out[p] <= 57) p++;
-        if (p > s) {
-          const id = utf8(("0000000000000000000" + Date.now()).slice(-(p -
-            s)));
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
-    for (let p = fr.hs;
-      (p = find(out, nb, p, fr.he)) >= 0; p += nb.length) out[p] = out[p] ===
-      0x58 ? 0x59 : 0x58;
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
-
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
-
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
-
-  function jFields(b, s, e) {
-    const out = [];
-    let p = s;
-    while (p < e) {
-      const h = jHead(b, p),
-        vs = VP;
-      if (h[1] === 11) throw new Error("jce end");
-      const q = jSkip(b, vs, h[1], e);
-      out.push({
-        tag: h[0],
-        t: h[1],
-        s: p,
-        vs: vs,
-        e: q
-      });
-      p = q;
-    }
-    if (p !== e) throw new Error("jce tail");
-    return out;
-  }
-
-  function jHeadEnc(tag, t) {
-    return tag < 15 ? [(tag << 4) | t] : [0xf0 | t, tag];
-  }
-
-  function jIntEnc(tag, v) {
-    if (v === 0) return new Uint8Array(jHeadEnc(tag, 12));
-    if (v >= -128 && v <= 127) return new Uint8Array(jHeadEnc(tag, 0).concat([
-      v & 255
-    ]));
-    if (v >= -32768 && v <= 32767) return new Uint8Array(jHeadEnc(tag, 1)
-      .concat([(v >> 8) & 255, v & 255]));
-    return new Uint8Array(jHeadEnc(tag, 2).concat([(v >>> 24) & 255, (v >>>
-      16) & 255, (v >>> 8) & 255, v & 255]));
-  }
-
-  function jSimpleList(tag, d) {
-    return concat([new Uint8Array(jHeadEnc(tag, 13).concat([0])), jIntEnc(0, d
-      .length), d]);
-  }
-
-  function jStr(b, x) {
-    if (x.t === 6) return ascii(b, x.vs + 1, x.e);
-    if (x.t === 7) return ascii(b, x.vs + 4, x.e);
-    return null;
-  }
-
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
-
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
-
-  function fixPlayTips(b, s, e) {
-    const fs = jFields(b, s, e),
-      m = fs.find(x => x.tag === 1 && x.t === 8);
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
-      const key = jStr(b, {
-        t: hk[1],
-        vs: kvs,
-        e: ke
-      });
-      const hv = jHead(b, ke),
-        ve = jSkip(b, VP, hv[1], e);
-      if (key === "4_operator_info") dropped++;
-      else keep.push(b.subarray(st, ve));
-      q = ve;
-    }
-    if (q !== m.e || !dropped) return null;
-    const enc = concat([new Uint8Array(jHeadEnc(1, 8)), jIntEnc(0, keep
-      .length)].concat(keep));
-    const edits = new Map();
-    edits.set(m, enc);
-    return jRebuild(b, s, e, fs, edits);
-  }
-
-  function fixRollAds(b, s, e) {
-    const fs = jFields(b, s, e),
-      l = fs.find(x => x.tag === 2 && x.t === 9);
-    if (!l || jInt(b, l.vs) <= 0 || find(b, utf8("livemsg"), l.vs, l.e) < 0)
-      return null;
-    const edits = new Map();
-    edits.set(l, concat([new Uint8Array(jHeadEnc(2, 9)), jIntEnc(0, 0)]));
-    return jRebuild(b, s, e, fs, edits);
-  }
-
-  function fixPauseAd(b, s, e) {
-    const fs = jFields(b, s, e),
-      w = fs.find(x => x.tag === 1 && x.t === 10);
-    if (!w || b[w.e - 1] !== 0x0b) return null;
-    const ws = jFields(b, w.vs, w.e - 1),
-      l = ws.find(x => x.tag === 1 && x.t === 13);
-    if (!l) return null;
-    jHead(b, l.vs);
-    const n = jInt(b, VP),
-      ds = VP;
-    if (ds + n !== l.e) return null;
-    const inner = jFields(b, ds, l.e),
-      list = inner.find(x => x.tag === 0 && x.t === 9);
-    if (!list || jInt(b, list.vs) <= 0 || find(b, utf8("livemsg"), list.vs,
-        list.e) < 0) return null;
-    const le = new Map();
-    le.set(l, jSimpleList(1, concat([new Uint8Array(jHeadEnc(0, 9)), jIntEnc(
-      0, 0)])));
-    const nw = concat([b.subarray(w.s, w.vs), jRebuild(b, w.vs, w.e - 1, ws,
-      le), new Uint8Array([0x0b])]);
-    const edits = new Map();
-    edits.set(w, nw);
-    return jRebuild(b, s, e, fs, edits);
-  }
-
-  function fixSplash(b, s, e) {
-    if (find(b, utf8("ad_splash"), s, e) < 0 && find(b, utf8("SpaServerData"),
-        s, e) < 0) return null;
-    const fs = jFields(b, s, e),
-      edits = new Map();
-    for (const x of fs) {
-      if ((x.tag === 2 || x.tag === 3 || x.tag === 4) && x.t === 9 && jInt(b,
-          x.vs) > 0) edits.set(x, concat([new Uint8Array(jHeadEnc(x.tag, 9)),
-        jIntEnc(0, 0)
-      ]));
-    }
-    return edits.size ? jRebuild(b, s, e, fs, edits) : null;
-  }
-
-  function onJce(raw) {
-    const b = raw,
-      n = b.length;
-    if (n < 100 || b[0] !== 0x13 || u32(b, 1) !== n || b[n - 1] !== 0x03)
-      return null;
-    const cmd = (b[8] << 16) | (b[9] << 8) | b[10];
-    const fix = cmd === JCE_TEEN_CONFIG ? fixTeenConfig : cmd ===
-      JCE_PLAY_TIPS ? fixPlayTips : JCE_ROLL_ADS.indexOf(cmd) >= 0 ?
-      fixRollAds : cmd === JCE_PAUSE_AD ? fixPauseAd : cmd === JCE_SPLASH ?
-      fixSplash : null;
-    if (!fix) return null;
-    const gz = find(b, new Uint8Array([0x1f, 0x8b, 0x08]), 60, Math.min(n,
-      140));
-    if (gz < 4) return null;
-    const inner = gunzip(b.subarray(gz, n - 1));
-    const m = inner.length;
-    if (u32(b, gz - 4) !== m || m < 18 || inner[0] !== 0x26 || u32(inner,
-      1) !== m || inner[m - 1] !== 0x28) return null;
-    const top = jFields(inner, 16, m - 1),
-      body = top.find(x => x.tag === 1 && x.t === 13);
-    if (!body) return null;
-    jHead(inner, body.vs);
-    const bl = jInt(inner, VP),
-      bs = VP;
-    if (bs + bl !== body.e) return null;
-    const nb = fix(inner, bs, bs + bl);
-    if (!nb) return null;
-    const ni = concat([inner.subarray(0, body.s), jSimpleList(1, nb), inner
-      .subarray(body.e, m)
-    ]);
-    put32(ni, 1, ni.length);
-    const head = b.slice(0, gz);
-    put32(head, gz - 4, ni.length);
-    const out = concat([head, gzip(ni), new Uint8Array([0x03])]);
-    put32(out, 1, out.length);
-    return out;
-  }
-
-  function patchNoQuic(js) {
-    let o;
-    try {
-      o = JSON.parse(js);
-    } catch (x) {
-      return null;
-    }
-    const q = o && o.quic;
-    if (!q || typeof q !== "object" || (q.enabled === false && q
-        .allPbReqEnabled === false && q.allJceReqEnabled === false))
-    return null;
-    q.enabled = false;
-    q.allPbReqEnabled = false;
-    q.allJceReqEnabled = false;
-    return JSON.stringify(o);
-  }
-
-  function patchNoPreResolve(js) {
-    let o;
-    try {
-      o = JSON.parse(js);
-    } catch (x) {
-      return null;
-    }
-    if (!o || typeof o !== "object" || Array.isArray(o) || (o
-        .enablePreResolve === false && o.enableNac === false && o
-        .enableHdns === false)) return null;
-    o.enablePreResolve = false;
-    o.enableNac = false;
-    o.enableHdns = false;
-    return JSON.stringify(o);
-  }
-  const AB_PATCH = {
-    ios_nx_netframework_compatible: patchNoQuic,
-    ios_nx_netframework_compatible_bbtf: patchNoQuic,
-    network_resolve_config: patchNoPreResolve
-  };
-  const AB_NEEDLES = [utf8("ios_nx_netframework_compatible"), utf8(
-    "network_resolve_config")];
-  // App 远程开关里的「简洁模式」带一个底栏裁剪功能：开关列表里没有就补一条，有就改成我们的白名单。
-  const TAB_CUT_KEY = "simple_mode_config";
-
-  function tabCutJson(js) {
-    let o = {};
-    try {
-      if (js) o = JSON.parse(js) || {};
-    } catch (x) {
-      o = {};
-    }
-    if (typeof o !== "object" || Array.isArray(o)) o = {};
-    const lc = o.launch_config && typeof o.launch_config === "object" ? o
-      .launch_config : {};
-    lc.enable = 1;
-    lc.delay_create_tab_enable = 1;
-    if (typeof lc.delay_create_tab_whitelist !== "string") lc
-      .delay_create_tab_whitelist = "";
-    const fc = o.feature_config && typeof o.feature_config === "object" ? o
-      .feature_config : {};
-    fc.enable = 1;
-    fc.tab_bar_cut_enable = 1;
-    fc.tab_bar_cut_whitelist = TAB_CUT_LIST;
-    const out = {
-      enable: 1,
-      setting_enable: 1,
-      launch_config: lc,
-      feature_config: fc
-    };
-    for (const k of Object.keys(o))
-      if (!(k in out)) out[k] = o[k];
-    return JSON.stringify(out);
-  }
-
-  function addTabCut(u8) {
-    const top = parse(u8, 0, u8.length);
-    if (!top) return null;
-    const keyB = utf8(TAB_CUT_KEY);
-    for (const x of top) {
-      if (x.f !== 3 || x.w !== 2 || find(u8, keyB, x.vs, x.e) < 0) continue;
-      const ef = parse(u8, x.vs, x.e);
-      const k = ef && ef.find(z => z.f === 1 && z.w === 2),
-        v = ef && ef.find(z => z.f === 2 && z.w === 2);
-      if (!k || !v || ascii(u8, k.vs, k.e) !== TAB_CUT_KEY) continue;
-      const vf = parse(u8, v.vs, v.e),
-        j = vf && vf.find(z => z.f === 1 && z.w === 2);
-      const nj = tabCutJson(j ? text(u8, j.vs, j.e) : "");
-      const vm = new Map();
-      if (j) vm.set(j, lenField(1, utf8(nj)));
-      const nv = j ? rebuild(u8, v.vs, v.e, vf, vm) : concat([lenField(1,
-        utf8(nj)), u8.subarray(v.vs, v.e)]);
-      const em = new Map();
-      em.set(v, lenField(2, nv));
-      const ex = new Map();
-      ex.set(x, lenField(3, rebuild(u8, x.vs, x.e, ef, em)));
-      return rebuild(u8, 0, u8.length, top, ex);
-    }
-    const TAB_CUT_EXP_ID = 11276; // 这个开关在服务器上的实验编号
-    const entry = concat([lenField(1, keyB), lenField(2, concat([lenField(1,
-      utf8(tabCutJson(""))), ev(16), ev(TAB_CUT_EXP_ID), lenField(
-      4, keyB)]))]);
-    return concat([u8, lenField(3, entry)]);
-  }
-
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
-    for (const x of top) {
-      if (x.f !== 3 || x.w !== 2 || !AB_NEEDLES.some(kb => find(u8, kb, x.vs,
-          x.e) >= 0)) continue;
-      const ef = parse(u8, x.vs, x.e);
-      const k = ef && ef.find(z => z.f === 1 && z.w === 2),
-        v = ef && ef.find(z => z.f === 2 && z.w === 2);
-      const key = k && v ? ascii(u8, k.vs, k.e) : null;
-      if (!key || !Object.prototype.hasOwnProperty.call(AB_PATCH, key))
-        continue;
-      const vf = parse(u8, v.vs, v.e),
-        j = vf && vf.find(z => z.f === 1 && z.w === 2);
-      if (!j) continue;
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
-    if (ENABLE_CUT_TABS && top.some(x => x.f === 1 && x.w === 0)) out =
-      addTabCut(out || u8);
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
-
-  function doneBinary(r) {
-    if (!r) {
-      $done({});
-      return;
-    }
-    const isQX = typeof $task !== "undefined";
-    $done(isQX ? {
-      bodyBytes: toBuf(r)
-    } : {
-      body: r
-    });
-  }
-
-  function main() {
-    const url = ($request && $request.url) || "",
-      host = (url.split("/")[2] || "").split(":")[0];
-    const isResp = typeof $response !== "undefined" && $response !== null;
-    try {
-      if (!isResp) {
-        const rawBody = $request ? ($request.bodyBytes !== undefined ?
-          $request.bodyBytes : $request.body) : null;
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
-          const ub = toU8($response.bodyBytes !== undefined ? $response
-            .bodyBytes : $response.body);
-          if (ub) s = text(ub, 0, ub.length) || "";
-        }
-        const o = /"tab_gray"\s*:\s*true/.test(s) ? s.replace(
-          /("tab_gray"\s*:\s*)true/, "$1false") : null;
-        $done(o ? {
-          body: o
-        } : {});
-        return;
-      }
-      const rawResp = $response.bodyBytes !== undefined ? $response
-        .bodyBytes : $response.body;
-      const b = toU8(rawResp);
-      let r = null;
-      if (b && b.length) {
-        if (host === "i.video.qq.com") r = onTrpcResponse(b);
-        else if (host === "iacc.qq.com") r = onJce(b);
-        else if (host === "config.ab.qq.com" && url.split("?")[0].endsWith(
-            "/tab/GetTabRemoteConfig")) {
-          const ua = getHeaderCaseInsensitive($request && $request.headers,
-            "user-agent");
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
- 原始 res/source/Hey-sayiwanna/js/Txvideoad.surge.v1.33.js · 新增成功
- 处理 res/parsed/Hey-sayiwanna/js/Txvideoad.surge.v1.33.js · 新增成功
- 原始 res/source/RuCu6/config/amap.lpx · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -2,7 +2,7 @@
 #!desc=缺德地图有治了。
 #!author=RuCu6[https://github.com/RuCu6], kokoryh[https://github.com/kokoryh]
 #!icon=https://rucu6.pages.dev/Icons/app/amap.png
-#!date=2026-08-30 10:10
+#!date=2026-12-19 15:57
 #!loon_version=3.5.1(978)
 
 [Rule]
@@ -18,8 +18,8 @@
 request if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/faas\/amap-navigation\/card-service-(?:car-end|route-plan)/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/shield\/search_poi\/tips_adv\?/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/oss\.amap\.com\/ws\/banner\/lists\/\?/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/shield\/search_business\/process\/marketingOperationStructured\?/i then response.json.delete(["data.commonMaterial", "data.tipsOperationLocation", "data.resourcePlacement"])
-response if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/shield\/search_poi\/homepage\?/i then response.json.delete("history_tags")
+response if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/shield\/search_business\/process\/marketingOperationStructured\?/i then response.json.delete([`data.commonMaterial`, `data.tipsOperationLocation`, `data.resourcePlacement`])
+response if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/shield\/search_poi\/homepage\?/i then response.json.delete(`history_tags`)
 
 # 首页 - 推广卡片、红点角标、右上角动图、搜索框热词、左下角天气、消息横幅
 request if ${url} ~= /^https:\/\/ai\.amap\.com\/v1\/ai_rec\//i then reject_dict(200)
@@ -34,7 +34,7 @@
 request if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/c3frontend\/af-comment\/contentNearbyCard\?/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/m5-zb\.amap\.com\/ws\/boss\/(?:order\/car\/(?:feedback\/get_card_questions|feedback\/viptips|king_toolbox_car_bubble|remark\/satisfactionConf|rights_information)|tips\/onscene_visual_optimization)/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/m5-zb\.amap\.com\/ws\/boss\/(?:pay\/web\/paySuccess\/info\/request|transportation\/diversion\/resource\/driving)/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/m5-zb\.amap\.com\/ws\/sharedtrip\/taxi\/order_detail_car_tips\?/i then response.json.delete("data.carTips.data.popupInfo")
+response if ${url} ~= /^https:\/\/m5-zb\.amap\.com\/ws\/sharedtrip\/taxi\/order_detail_car_tips\?/i then response.json.delete(`data.carTips.data.popupInfo`)
 
 [Script]
 response if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/aos\/perception\/publicTravel\/beforeNavi\?/i then script("https://rucu6.pages.dev/Scripts/amap.js") with tag="移除路线规划推广", requires_body=true

```
</details>
- 处理 res/parsed/RuCu6/config/amap.lpx · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -2,7 +2,7 @@
 #!desc=缺德地图有治了。
 #!author=RuCu6[https://github.com/RuCu6], kokoryh[https://github.com/kokoryh]
 #!icon=https://rucu6.pages.dev/Icons/app/amap.png
-#!date=2026-08-30 10:10
+#!date=2026-12-19 15:57
 #!loon_version=3.5.1(978)
 
 [Rule]
@@ -18,8 +18,8 @@
 request if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/faas\/amap-navigation\/card-service-(?:car-end|route-plan)/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/shield\/search_poi\/tips_adv\?/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/oss\.amap\.com\/ws\/banner\/lists\/\?/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/shield\/search_business\/process\/marketingOperationStructured\?/i then response.json.delete(["data.commonMaterial", "data.tipsOperationLocation", "data.resourcePlacement"])
-response if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/shield\/search_poi\/homepage\?/i then response.json.delete("history_tags")
+response if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/shield\/search_business\/process\/marketingOperationStructured\?/i then response.json.delete([`data.commonMaterial`, `data.tipsOperationLocation`, `data.resourcePlacement`])
+response if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/shield\/search_poi\/homepage\?/i then response.json.delete(`history_tags`)
 
 # 首页 - 推广卡片、红点角标、右上角动图、搜索框热词、左下角天气、消息横幅
 request if ${url} ~= /^https:\/\/ai\.amap\.com\/v1\/ai_rec\//i then reject_dict(200)
@@ -34,7 +34,7 @@
 request if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/c3frontend\/af-comment\/contentNearbyCard\?/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/m5-zb\.amap\.com\/ws\/boss\/(?:order\/car\/(?:feedback\/get_card_questions|feedback\/viptips|king_toolbox_car_bubble|remark\/satisfactionConf|rights_information)|tips\/onscene_visual_optimization)/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/m5-zb\.amap\.com\/ws\/boss\/(?:pay\/web\/paySuccess\/info\/request|transportation\/diversion\/resource\/driving)/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/m5-zb\.amap\.com\/ws\/sharedtrip\/taxi\/order_detail_car_tips\?/i then response.json.delete("data.carTips.data.popupInfo")
+response if ${url} ~= /^https:\/\/m5-zb\.amap\.com\/ws\/sharedtrip\/taxi\/order_detail_car_tips\?/i then response.json.delete(`data.carTips.data.popupInfo`)
 
 [Script]
 response if ${url} ~= /^https:\/\/m5\.amap\.com\/ws\/aos\/perception\/publicTravel\/beforeNavi\?/i then script("https://rucu6.pages.dev/Scripts/amap.js") with tag="移除路线规划推广", requires_body=true

```
</details>
- 原始 res/source/RuCu6/config/myblockads.lpx · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -2,7 +2,7 @@
 #!desc=Walalala 自用去广告大合集。
 #!author=RuCu6[https://github.com/RuCu6]
 #!icon=https://rucu6.pages.dev/Icons/app/walalala.png
-#!date=2026-12-18 17:17
+#!date=2026-12-19 15:57
 #!loon_version=3.5.1(978)
 
 [Rule]
@@ -367,33 +367,33 @@
 request if ${url} ~= /^https:\/\/member\.alipan\.com\/v2\/activity\/sign_in_luckyBottle/i then reject_dict(200)
 
 # 阿里巴巴 //acs.m.taobao.com, heic.alicdn.com, guide-acs.m.taobao.com, poplayer.template.alibaba.com
-request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.fliggy\.crm\.screen\.(?:allresource|predict)/i then reject_dict(200)
+request if ${url} ~= /^https:\/\/(?:gw|heic)\.alicdn\.com\/imgextra\/i\d\/\d*\/?[\w!]+-\d-(?:octopus|tps)-(?:1080|1125)-\d{4}\.(?:jpg|png)_(?:1\d{3}|9\d{2})x(?:\d|1\d{3}|9\d{2})q[59]0/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.alibaba\.advertisementservice\.getadv/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.alimama\.etao\.config\.query\/.+?etao_advertise/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.alimusic\.common\.mobileservice\.startinit/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.etao\.noah\.query\/.+tao_splash/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.film\.mtopadvertiseapi\.queryadvertise/i then reject_dict(200)
+request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.fliggy\.crm\.screen\.(?:allresource|predict)/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.o2o\.ad\.gateway\.get/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.trip\.activity\.querytmsresources/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/guide-acs\.m\.taobao\.com\/gw\/mtop\.cainiao\.adx\.flyad\.getad/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/guide-acs\.m\.taobao\.com\/gw\/mtop\.relationrecommend\.pailitaorecommend\.recommend/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/guide-acs\.m\.taobao\.com\/gw\/mtop\.taobao\.(?:volvo\.secondfloor\.getconfig|shot\.resources\.load|wireless\.home\.(newface|splash)\.awesome\.get)/i then reject_dict(200)
-request if ${url} ~= /^https:\/\/(?:gw|heic)\.alicdn\.com\/imgextra\/i\d\/\d*\/?[\w!]+-\d-(?:octopus|tps)-(?:1080|1125)-\d{4}\.(?:jpg|png)_(?:1\d{3}|9\d{2})x(?:\d|1\d{3}|9\d{2})q[59]0/i then reject_dict(200)
 
 # 百度云 //pan.baidu.com
 request if ${url} ~= /^https:\/\/pan\.baidu\.com\/(?:act\/|aipic\/|aisearch\/|api\/getsyscfg\?|buy\/adx?\/|rest\/)/i then reject_dict(200)
 
 # 昌原云充 五代十路 //www.washpayer.com
-response if ${url} ~= /^http:\/\/ad\.5tao5ai\.com\/common\/getReceipt\?/i then response.json.delete("payload.adInfo")
 request if ${url} ~= /^https:\/\/www\.washpayer\.com\/(?:ad\/getBannerAd|ad\/user-adword|user\/getBannerList)/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/www\.washpayer\.com\/common\/getReceipt/i then response.json.delete("payload.adInfo")
+response if ${url} ~= /^http:\/\/ad\.5tao5ai\.com\/common\/getReceipt\?/i then response.json.delete(`payload.adInfo`)
+response if ${url} ~= /^https:\/\/www\.washpayer\.com\/common\/getReceipt/i then response.json.delete(`payload.adInfo`)
 
 # 东风日产 //oneapph5.dongfeng-nissan.com.cn
 request if ${url} ~= /^https:\/\/oneapph5\.dongfeng-nissan\.com\.cn\/mb-gw\/(?:dndc-gateway\/nissan\/platform\/api\/advertisement\/app\/ad-content|ly-mp-iov-forwarding-service\/iov\/login\/advertapp\/listByCarSeries)/i then reject_dict(200)
 
 # 豆瓣 //api.douban.com, img3.doubanio.com, qnmob3.doubanio.com
-request if ${url} ~= /^https:\/\/api\.douban\.com\/v2\/app_ads\/splash\w+/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/(?:img|qnmob)3\.doubanio\.com\/view\/dale-online\/dale_ad\/public\/\w+/i then reject_dict(200)
+request if ${url} ~= /^https:\/\/api\.douban\.com\/v2\/app_ads\/splash\w+/i then reject_dict(200)
 
 # 工商银行 //image.mybank.icbc.com.cn
 
@@ -413,12 +413,12 @@
 request if ${url} ~= /^https:\/\/api\.coolapk\.com\/v6\/search\?.*type=hotSearch/i then reject_dict(200)
 
 # 猫眼 //p0.pipi.cn
-request if ${url} ~= /^https:\/\/p0\.pipi\.cn\/(?:adAdmin|mediaplus\/maoyantong_ads_fe)\/\w+\.jpe?g\?imageMogr2\/quality\//i then reject_dict(200)
 request if ${url} ~= /^https:\/\/p0\.pipi\.cn\/(?:adAdmin|mediaplus\/maoyantong_ads_fe)\/\w+\.(?:jpe?g|png)\?imageMogr2\/thumbnail\/(?:860x0|880x0|!165x165|!1049x1169)/i then reject_dict(200)
+request if ${url} ~= /^https:\/\/p0\.pipi\.cn\/(?:adAdmin|mediaplus\/maoyantong_ads_fe)\/\w+\.jpe?g\?imageMogr2\/quality\//i then reject_dict(200)
 
 # 墨迹天气 //mme.api.moji.com, sns.api.moji.com
-response if ${url} ~= /^https:\/\/mme\.api\.moji\.com\/json\/entrance\/list$/i then response.json.jq("del(.entrance_region_res_list[] | select(.region_name == \"皇冠区域\" or .region_name == \"banner区\")) | .entrance_region_res_list[].entrance_res_list |= if . then map(select(.entrance_name | . != \"墨迹钱包\" and . != \"墨圈\")) else . end")
 request if ${url} ~= /^https:\/\/sns\.api\.moji\.com\/(?:forum|user\/dynamic_v[89]\/json)\//i then reject_dict(200)
+response if ${url} ~= /^https:\/\/mme\.api\.moji\.com\/json\/entrance\/list$/i then response.json.jq(`del(.entrance_region_res_list[] | select(.region_name == "皇冠区域" or .region_name == "banner区")) | .entrance_region_res_list[].entrance_res_list |= if . then map(select(.entrance_name | . != "墨迹钱包" and . != "墨圈")) else . end`)
 
 # 每日万年历
 request if ${url} ~= /^http:\/\/app-cdn\.2q10\.com\/app\/ical\/honored\?/i then reject_dict(200)
@@ -435,7 +435,7 @@
 request if ${url} ~= /^https:\/\/home\.mi\.com\/cgi-op\/api\/v1\/recommendation\/(?:banner|carousel\/banners|myTab|openingBanner)/i then reject_dict(200)
 
 # Reddit //gql.reddit.com, gql-fed.reddit.com
-response if ${url} ~= /^https:\/\/gql(-fed)?\.reddit\.com/i then response.json.jq("jq-path=https://rucu6.pages.dev/JQLang/reddit.jq")
+response if ${url} ~= /^https:\/\/gql(-fed)?\.reddit\.com/i then response.json.jq(`jq-path=https://rucu6.pages.dev/JQLang/reddit.jq`)
 
 # 太平洋寿险 //a.cpiccdn.com
 request if ${url} ~= /^https:\/\/a\.cpiccdn\.com\/config-center\/api\/configfile\/images\/\d{8}\/\d{13}_(?:(?:630|945|1035)_\d{2,4}|123_48|136_136|207_210|408_408|750_750|1125_\d{4})\.(gif|jpg|png)$/i then reject_dict(200)
@@ -445,7 +445,7 @@
 
 # 下厨房 //api.xiachufang.com
 request if ${url} ~= /^https:\/\/api\.xiachufang\.com\/v2\/ad\//i then reject_dict(200)
-response if ${url} ~= /^https:\/\/api\.xiachufang\.com\/v2\/homepage\/paged_waterfall_recommendations\.json/i then response.json.jq(".multiplex_cells |= map(select(.recommendation_cell.label != \"广告\"))")
+response if ${url} ~= /^https:\/\/api\.xiachufang\.com\/v2\/homepage\/paged_waterfall_recommendations\.json/i then response.json.jq(`.multiplex_cells |= map(select(.recommendation_cell.label != "广告"))`)
 
 # 微信 //mp.weixin.qq.com
 request if ${url} ~= /^https:\/\/mp\.weixin\.qq\.com\/mp\/(?:cps_product_info|getappmsgad|getbizbanner|jsmonitor|masonryfeed|relatedarticle|relatedsearchword)/i then reject_dict(200)
@@ -454,16 +454,20 @@
 request if ${url} ~= /^https:\/\/marketing-aibox\.v\.mitvos\.com\/(?:advertise|payGuide\/halfScreenMulti)\//i then reject_dict(200)
 
 # 小米商城 //api.m.mi.com, shop-api.retail.mi.com, xiaomishop.retail.mi.com
-response if ${url} ~= /^https:\/\/api\.m\.mi\.com\/v1\/order\/expressView/i then response.json.delete("data.bottom.ad_info")
 request if ${url} ~= /^https:\/\/api\.m\.mi\.com\/(?:v1\/(?:app\/popup_info|home\/page_feed|home\/recommendBlank|misearch\/search_input|product\/recommendv2)|v2\/search\/search_default)/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/act\/mishopSearch\/mainSearch/i then response.json.replace("data.recProductList", `[]`)
-response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/mf\/home\/v1\/index/i then response.json.delete(["data.floors[0].data.left_icon_config", "data.floors[0].data.right_icon_config"])
-response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/mf\/usercenter\/personalHome/i then response.json.delete("data.carouselAD")
 request if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/mf\/(?:cart|home|personal)\/recommend/i then reject_dict(200)
-request if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/(?:act\/mishopSearch\/searchInput|mf\/home\/v1\/feed)/i then reject_dict(200)
+request if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/mf\/home\/v1\/feed/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/navi\/(?:rec\/merge\/|skywheel\/(?:homePage\/bottomFloatLayer|mishop\/splash|shop\/resourceAms|ucenter\/pendant|ucenter\/popup))/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/xiaomishop\.retail\.mi\.com\/mtop\/xiaomishop\/product\/compose/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/xiaomishop\.retail\.mi\.com\/mtop\/xiaomishop\/product\/info/i then response.json.delete(["data.carouselAdInfo", "data.product.floatWindow"])
+response if ${url} ~= /^https:\/\/api\.m\.mi\.com\/v1\/order\/expressView/i then response.json.delete(`data.bottom.ad_info`)
+response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/act\/mishopSearch\/(?:discovery|getBeforePageBanners)/i then response.json.jq(`.data = []`)
+response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/act\/mishopSearch\/getHotSearchRank/i then response.json.jq(`.data.tabs = []`)
+response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/act\/mishopSearch\/getSearchBeforePageConfig/i then response.json.jq(`.data = {aiSearchNewStyle: false, aiSearchTabEnable: false}`)
+response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/act\/mishopSearch\/mainSearch/i then response.json.jq(`.data.recProductList = []`)
+response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/act\/mishopSearch\/searchInput/i then response.json.jq(`.data = [{jumpType: 5, width: 0, cornerMarker: "", params: {shadingWordId: "0"}, searchTitle: "", jumpUrl: "", height: 0}]`)
+response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/mf\/home\/v1\/index/i then response.json.delete([`data.floors[0].data.left_icon_config`, `data.floors[0].data.right_icon_config`])
+response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/mf\/usercenter\/personalHome/i then response.json.delete(`data.carouselAD`)
+response if ${url} ~= /^https:\/\/xiaomishop\.retail\.mi\.com\/mtop\/xiaomishop\/product\/info/i then response.json.delete([`data.carouselAdInfo`, `data.product.floatWindow`])
 
 # 星星充电 //gateway.sccncdn.com, gateway.starcharge.com
 request if ${url} ~= /^https:\/\/gateway\.sccncdn\.com\/app\/v2\/apiV2\/advertisement\/marke\/list\//i then reject_dict(200)
@@ -471,7 +475,7 @@
 
 # 迅雷 //api-shoulei-ssl.xunlei.com, conf-m-ssl.xunlei.com
 request if ${url} ~= /^https:\/\/api-shoulei-ssl\.xunlei\.com\/flowhub\/v1\/slots:batchGet/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/conf-m-ssl\.xunlei\.com\/external\/[0-9-a-z]+\?/i then response.json.delete("values.me_config.common_service_list")
+response if ${url} ~= /^https:\/\/conf-m-ssl\.xunlei\.com\/external\/[0-9-a-z]+\?/i then response.json.delete(`values.me_config.common_service_list`)
 
 # 邮储银行 //login-service.mobile-bank.psbc.com
 request if ${url} ~= /^https:\/\/login-service\.mobile-bank\.psbc\.com\/sn10\/api\/public\/v1\/(?:getStartUpAdvPicture|qryPopInfo)\//i then reject_dict(200)

```
</details>
- 处理 res/parsed/RuCu6/config/myblockads.lpx · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -2,7 +2,7 @@
 #!desc=Walalala 自用去广告大合集。
 #!author=RuCu6[https://github.com/RuCu6]
 #!icon=https://rucu6.pages.dev/Icons/app/walalala.png
-#!date=2026-12-18 17:17
+#!date=2026-12-19 15:57
 #!loon_version=3.5.1(978)
 
 [Rule]
@@ -367,33 +367,33 @@
 request if ${url} ~= /^https:\/\/member\.alipan\.com\/v2\/activity\/sign_in_luckyBottle/i then reject_dict(200)
 
 # 阿里巴巴 //acs.m.taobao.com, heic.alicdn.com, guide-acs.m.taobao.com, poplayer.template.alibaba.com
-request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.fliggy\.crm\.screen\.(?:allresource|predict)/i then reject_dict(200)
+request if ${url} ~= /^https:\/\/(?:gw|heic)\.alicdn\.com\/imgextra\/i\d\/\d*\/?[\w!]+-\d-(?:octopus|tps)-(?:1080|1125)-\d{4}\.(?:jpg|png)_(?:1\d{3}|9\d{2})x(?:\d|1\d{3}|9\d{2})q[59]0/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.alibaba\.advertisementservice\.getadv/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.alimama\.etao\.config\.query\/.+?etao_advertise/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.alimusic\.common\.mobileservice\.startinit/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.etao\.noah\.query\/.+tao_splash/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.film\.mtopadvertiseapi\.queryadvertise/i then reject_dict(200)
+request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.fliggy\.crm\.screen\.(?:allresource|predict)/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.o2o\.ad\.gateway\.get/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/acs\.m\.taobao\.com\/gw\/mtop\.trip\.activity\.querytmsresources/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/guide-acs\.m\.taobao\.com\/gw\/mtop\.cainiao\.adx\.flyad\.getad/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/guide-acs\.m\.taobao\.com\/gw\/mtop\.relationrecommend\.pailitaorecommend\.recommend/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/guide-acs\.m\.taobao\.com\/gw\/mtop\.taobao\.(?:volvo\.secondfloor\.getconfig|shot\.resources\.load|wireless\.home\.(newface|splash)\.awesome\.get)/i then reject_dict(200)
-request if ${url} ~= /^https:\/\/(?:gw|heic)\.alicdn\.com\/imgextra\/i\d\/\d*\/?[\w!]+-\d-(?:octopus|tps)-(?:1080|1125)-\d{4}\.(?:jpg|png)_(?:1\d{3}|9\d{2})x(?:\d|1\d{3}|9\d{2})q[59]0/i then reject_dict(200)
 
 # 百度云 //pan.baidu.com
 request if ${url} ~= /^https:\/\/pan\.baidu\.com\/(?:act\/|aipic\/|aisearch\/|api\/getsyscfg\?|buy\/adx?\/|rest\/)/i then reject_dict(200)
 
 # 昌原云充 五代十路 //www.washpayer.com
-response if ${url} ~= /^http:\/\/ad\.5tao5ai\.com\/common\/getReceipt\?/i then response.json.delete("payload.adInfo")
 request if ${url} ~= /^https:\/\/www\.washpayer\.com\/(?:ad\/getBannerAd|ad\/user-adword|user\/getBannerList)/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/www\.washpayer\.com\/common\/getReceipt/i then response.json.delete("payload.adInfo")
+response if ${url} ~= /^http:\/\/ad\.5tao5ai\.com\/common\/getReceipt\?/i then response.json.delete(`payload.adInfo`)
+response if ${url} ~= /^https:\/\/www\.washpayer\.com\/common\/getReceipt/i then response.json.delete(`payload.adInfo`)
 
 # 东风日产 //oneapph5.dongfeng-nissan.com.cn
 request if ${url} ~= /^https:\/\/oneapph5\.dongfeng-nissan\.com\.cn\/mb-gw\/(?:dndc-gateway\/nissan\/platform\/api\/advertisement\/app\/ad-content|ly-mp-iov-forwarding-service\/iov\/login\/advertapp\/listByCarSeries)/i then reject_dict(200)
 
 # 豆瓣 //api.douban.com, img3.doubanio.com, qnmob3.doubanio.com
-request if ${url} ~= /^https:\/\/api\.douban\.com\/v2\/app_ads\/splash\w+/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/(?:img|qnmob)3\.doubanio\.com\/view\/dale-online\/dale_ad\/public\/\w+/i then reject_dict(200)
+request if ${url} ~= /^https:\/\/api\.douban\.com\/v2\/app_ads\/splash\w+/i then reject_dict(200)
 
 # 工商银行 //image.mybank.icbc.com.cn
 
@@ -413,12 +413,12 @@
 request if ${url} ~= /^https:\/\/api\.coolapk\.com\/v6\/search\?.*type=hotSearch/i then reject_dict(200)
 
 # 猫眼 //p0.pipi.cn
-request if ${url} ~= /^https:\/\/p0\.pipi\.cn\/(?:adAdmin|mediaplus\/maoyantong_ads_fe)\/\w+\.jpe?g\?imageMogr2\/quality\//i then reject_dict(200)
 request if ${url} ~= /^https:\/\/p0\.pipi\.cn\/(?:adAdmin|mediaplus\/maoyantong_ads_fe)\/\w+\.(?:jpe?g|png)\?imageMogr2\/thumbnail\/(?:860x0|880x0|!165x165|!1049x1169)/i then reject_dict(200)
+request if ${url} ~= /^https:\/\/p0\.pipi\.cn\/(?:adAdmin|mediaplus\/maoyantong_ads_fe)\/\w+\.jpe?g\?imageMogr2\/quality\//i then reject_dict(200)
 
 # 墨迹天气 //mme.api.moji.com, sns.api.moji.com
-response if ${url} ~= /^https:\/\/mme\.api\.moji\.com\/json\/entrance\/list$/i then response.json.jq("del(.entrance_region_res_list[] | select(.region_name == \"皇冠区域\" or .region_name == \"banner区\")) | .entrance_region_res_list[].entrance_res_list |= if . then map(select(.entrance_name | . != \"墨迹钱包\" and . != \"墨圈\")) else . end")
 request if ${url} ~= /^https:\/\/sns\.api\.moji\.com\/(?:forum|user\/dynamic_v[89]\/json)\//i then reject_dict(200)
+response if ${url} ~= /^https:\/\/mme\.api\.moji\.com\/json\/entrance\/list$/i then response.json.jq(`del(.entrance_region_res_list[] | select(.region_name == "皇冠区域" or .region_name == "banner区")) | .entrance_region_res_list[].entrance_res_list |= if . then map(select(.entrance_name | . != "墨迹钱包" and . != "墨圈")) else . end`)
 
 # 每日万年历
 request if ${url} ~= /^http:\/\/app-cdn\.2q10\.com\/app\/ical\/honored\?/i then reject_dict(200)
@@ -435,7 +435,7 @@
 request if ${url} ~= /^https:\/\/home\.mi\.com\/cgi-op\/api\/v1\/recommendation\/(?:banner|carousel\/banners|myTab|openingBanner)/i then reject_dict(200)
 
 # Reddit //gql.reddit.com, gql-fed.reddit.com
-response if ${url} ~= /^https:\/\/gql(-fed)?\.reddit\.com/i then response.json.jq("jq-path=https://rucu6.pages.dev/JQLang/reddit.jq")
+response if ${url} ~= /^https:\/\/gql(-fed)?\.reddit\.com/i then response.json.jq(`jq-path=https://rucu6.pages.dev/JQLang/reddit.jq`)
 
 # 太平洋寿险 //a.cpiccdn.com
 request if ${url} ~= /^https:\/\/a\.cpiccdn\.com\/config-center\/api\/configfile\/images\/\d{8}\/\d{13}_(?:(?:630|945|1035)_\d{2,4}|123_48|136_136|207_210|408_408|750_750|1125_\d{4})\.(gif|jpg|png)$/i then reject_dict(200)
@@ -445,7 +445,7 @@
 
 # 下厨房 //api.xiachufang.com
 request if ${url} ~= /^https:\/\/api\.xiachufang\.com\/v2\/ad\//i then reject_dict(200)
-response if ${url} ~= /^https:\/\/api\.xiachufang\.com\/v2\/homepage\/paged_waterfall_recommendations\.json/i then response.json.jq(".multiplex_cells |= map(select(.recommendation_cell.label != \"广告\"))")
+response if ${url} ~= /^https:\/\/api\.xiachufang\.com\/v2\/homepage\/paged_waterfall_recommendations\.json/i then response.json.jq(`.multiplex_cells |= map(select(.recommendation_cell.label != "广告"))`)
 
 # 微信 //mp.weixin.qq.com
 request if ${url} ~= /^https:\/\/mp\.weixin\.qq\.com\/mp\/(?:cps_product_info|getappmsgad|getbizbanner|jsmonitor|masonryfeed|relatedarticle|relatedsearchword)/i then reject_dict(200)
@@ -454,16 +454,20 @@
 request if ${url} ~= /^https:\/\/marketing-aibox\.v\.mitvos\.com\/(?:advertise|payGuide\/halfScreenMulti)\//i then reject_dict(200)
 
 # 小米商城 //api.m.mi.com, shop-api.retail.mi.com, xiaomishop.retail.mi.com
-response if ${url} ~= /^https:\/\/api\.m\.mi\.com\/v1\/order\/expressView/i then response.json.delete("data.bottom.ad_info")
 request if ${url} ~= /^https:\/\/api\.m\.mi\.com\/(?:v1\/(?:app\/popup_info|home\/page_feed|home\/recommendBlank|misearch\/search_input|product\/recommendv2)|v2\/search\/search_default)/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/act\/mishopSearch\/mainSearch/i then response.json.replace("data.recProductList", `[]`)
-response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/mf\/home\/v1\/index/i then response.json.delete(["data.floors[0].data.left_icon_config", "data.floors[0].data.right_icon_config"])
-response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/mf\/usercenter\/personalHome/i then response.json.delete("data.carouselAD")
 request if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/mf\/(?:cart|home|personal)\/recommend/i then reject_dict(200)
-request if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/(?:act\/mishopSearch\/searchInput|mf\/home\/v1\/feed)/i then reject_dict(200)
+request if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/mf\/home\/v1\/feed/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/navi\/(?:rec\/merge\/|skywheel\/(?:homePage\/bottomFloatLayer|mishop\/splash|shop\/resourceAms|ucenter\/pendant|ucenter\/popup))/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/xiaomishop\.retail\.mi\.com\/mtop\/xiaomishop\/product\/compose/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/xiaomishop\.retail\.mi\.com\/mtop\/xiaomishop\/product\/info/i then response.json.delete(["data.carouselAdInfo", "data.product.floatWindow"])
+response if ${url} ~= /^https:\/\/api\.m\.mi\.com\/v1\/order\/expressView/i then response.json.delete(`data.bottom.ad_info`)
+response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/act\/mishopSearch\/(?:discovery|getBeforePageBanners)/i then response.json.jq(`.data = []`)
+response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/act\/mishopSearch\/getHotSearchRank/i then response.json.jq(`.data.tabs = []`)
+response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/act\/mishopSearch\/getSearchBeforePageConfig/i then response.json.jq(`.data = {aiSearchNewStyle: false, aiSearchTabEnable: false}`)
+response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/act\/mishopSearch\/mainSearch/i then response.json.jq(`.data.recProductList = []`)
+response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/act\/mishopSearch\/searchInput/i then response.json.jq(`.data = [{jumpType: 5, width: 0, cornerMarker: "", params: {shadingWordId: "0"}, searchTitle: "", jumpUrl: "", height: 0}]`)
+response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/mf\/home\/v1\/index/i then response.json.delete([`data.floors[0].data.left_icon_config`, `data.floors[0].data.right_icon_config`])
+response if ${url} ~= /^https:\/\/shop-api\.retail\.mi\.com\/mtop\/mf\/usercenter\/personalHome/i then response.json.delete(`data.carouselAD`)
+response if ${url} ~= /^https:\/\/xiaomishop\.retail\.mi\.com\/mtop\/xiaomishop\/product\/info/i then response.json.delete([`data.carouselAdInfo`, `data.product.floatWindow`])
 
 # 星星充电 //gateway.sccncdn.com, gateway.starcharge.com
 request if ${url} ~= /^https:\/\/gateway\.sccncdn\.com\/app\/v2\/apiV2\/advertisement\/marke\/list\//i then reject_dict(200)
@@ -471,7 +475,7 @@
 
 # 迅雷 //api-shoulei-ssl.xunlei.com, conf-m-ssl.xunlei.com
 request if ${url} ~= /^https:\/\/api-shoulei-ssl\.xunlei\.com\/flowhub\/v1\/slots:batchGet/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/conf-m-ssl\.xunlei\.com\/external\/[0-9-a-z]+\?/i then response.json.delete("values.me_config.common_service_list")
+response if ${url} ~= /^https:\/\/conf-m-ssl\.xunlei\.com\/external\/[0-9-a-z]+\?/i then response.json.delete(`values.me_config.common_service_list`)
 
 # 邮储银行 //login-service.mobile-bank.psbc.com
 request if ${url} ~= /^https:\/\/login-service\.mobile-bank\.psbc\.com\/sn10\/api\/public\/v1\/(?:getStartUpAdvPicture|qryPopInfo)\//i then reject_dict(200)

```
</details>
- 原始 res/source/RuCu6/config/xiaohongshu.lpx · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -2,7 +2,7 @@
 #!desc=集美们都在这里当女菩萨。
 #!author=RuCu6[https://github.com/RuCu6], fmz200[https://github.com/fmz200]
 #!icon=https://rucu6.pages.dev/Icons/app/xiaohongshu.png
-#!date=2026-09-14 11:00
+#!date=2026-12-19 15:43
 #!loon_version=3.5.1(978)
 
 [Rule]
@@ -25,10 +25,10 @@
 request if ${url} ~= /^https:\/\/www\.xiaohongshu\.com\/api\/sns\/(?:v1\/ads\/resource|v2\/hey\/\w+\/hey_gallery)/i then reject_dict(200)
 
 # 搜索页
-response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v1\/search\/banner_list$/i then response.json.replace("data", `{}`)
-response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v1\/search\/hot_list$/i then response.json.replace("data.items", `[]`)
-response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v4\/search\/hint/i then response.json.replace("data.hint_words", `[]`)
-response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v4\/search\/trending\?/i then response.json.replace(["data.queries", "data.hint_word"], [`[]`, `{}`])
+response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v1\/search\/banner_list$/i then response.json.jq(`.data = {}`)
+response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v1\/search\/hot_list$/i then response.json.jq(`.data.items = []`)
+response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v4\/search\/hint/i then response.json.jq(`.data.hint_words = []`)
+response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v4\/search\/trending\?/i then response.json.jq(`.data.queries = [] | .data.hint_word = {}`)
 
 [Script]
 response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v1\/note\/(?:imagefeed|live_photo\/save)/i then script("https://rucu6.pages.dev/Scripts/xiaohongshu.js") with tag="移除图片和实况照片水印", requires_body=true

```
</details>
- 处理 res/parsed/RuCu6/config/xiaohongshu.lpx · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -2,7 +2,7 @@
 #!desc=集美们都在这里当女菩萨。
 #!author=RuCu6[https://github.com/RuCu6], fmz200[https://github.com/fmz200]
 #!icon=https://rucu6.pages.dev/Icons/app/xiaohongshu.png
-#!date=2026-09-14 11:00
+#!date=2026-12-19 15:43
 #!loon_version=3.5.1(978)
 
 [Rule]
@@ -25,10 +25,10 @@
 request if ${url} ~= /^https:\/\/www\.xiaohongshu\.com\/api\/sns\/(?:v1\/ads\/resource|v2\/hey\/\w+\/hey_gallery)/i then reject_dict(200)
 
 # 搜索页
-response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v1\/search\/banner_list$/i then response.json.replace("data", `{}`)
-response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v1\/search\/hot_list$/i then response.json.replace("data.items", `[]`)
-response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v4\/search\/hint/i then response.json.replace("data.hint_words", `[]`)
-response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v4\/search\/trending\?/i then response.json.replace(["data.queries", "data.hint_word"], [`[]`, `{}`])
+response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v1\/search\/banner_list$/i then response.json.jq(`.data = {}`)
+response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v1\/search\/hot_list$/i then response.json.jq(`.data.items = []`)
+response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v4\/search\/hint/i then response.json.jq(`.data.hint_words = []`)
+response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v4\/search\/trending\?/i then response.json.jq(`.data.queries = [] | .data.hint_word = {}`)
 
 [Script]
 response if ${url} ~= /^https:\/\/edith\.xiaohongshu\.com\/api\/sns\/v1\/note\/(?:imagefeed|live_photo\/save)/i then script("https://rucu6.pages.dev/Scripts/xiaohongshu.js") with tag="移除图片和实况照片水印", requires_body=true

```
</details>
- 原始 res/source/RuCu6/config/zhihu.lpx · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -2,7 +2,7 @@
 #!desc=上逼乎, 与世界分享你的装逼故事。
 #!author=RuCu6[https://github.com/RuCu6], blackmatrix7[https://github.com/blackmatrix7]
 #!icon=https://rucu6.pages.dev/Icons/app/zhihu.png
-#!date=2026-08-30 10:10
+#!date=2026-12-19 15:57
 #!loon_version=3.5.1(978)
 
 [Rule]
@@ -28,7 +28,7 @@
 
 # 会员页面 - 弹窗、悬浮动图
 request if ${url} ~= /^https:\/\/api\.zhihu\.com\/(?:bazaar\/float_window|market\/popovers_v2)/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/api\.zhihu\.com\/bazaar\/vip_tab\/header\?/i then response.json.delete(["activity_banner", "activity_window", "vip_tip"])
+response if ${url} ~= /^https:\/\/api\.zhihu\.com\/bazaar\/vip_tab\/header\?/i then response.json.delete([`activity_banner`, `activity_window`, `vip_tip`])
 
 # 我的页面 - 项目列表、会员卡片
 request if ${url} ~= /^https:\/\/api\.zhihu\.com\/me\/guides/i then reject_dict(200)
@@ -47,8 +47,8 @@
 request if ${url} ~= /^https:\/\/api\.zhihu\.com\/prague\/related_suggestion_native\/feed\?/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/api\.zhihu\.com\/related_recommend\/feed\/waterfall\?/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/api\.zhihu\.com\/v5\.1\/topics\/answer\/\d+\/relation/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/api\.zhihu\.com\/comment_v5\/(pins\/)?\d+\/root_comment\?/i then response.json.delete("atmosphere_voting_config")
-response if ${url} ~= /^https:\/\/api\.zhihu\.com\/questions\/\d+(?:\/answers|\/feeds|\?include=)/i then response.json.jq("del(.ad_info, .data.ad_info?, .query_info) | if (.data | type) == \"array\" then .data |= map(select(.target?.answer_type? // \"\" | tostring | contains(\"paid\") | not)) else . end")
+response if ${url} ~= /^https:\/\/api\.zhihu\.com\/comment_v5\/(pins\/)?\d+\/root_comment\?/i then response.json.delete(`atmosphere_voting_config`)
+response if ${url} ~= /^https:\/\/api\.zhihu\.com\/questions\/\d+(?:\/answers|\/feeds|\?include=)/i then response.json.jq(`del(.ad_info, .data.ad_info?, .query_info) | if (.data | type) == "array" then .data |= map(select(.target?.answer_type? // "" | tostring | contains("paid") | not)) else . end`)
 
 # 其他 - 服务器推送配置
 request if ${url} ~= /^https:\/\/api\.zhihu\.com\/ab\/api\/v1\/products\/zhihu\/platforms\/ios\/config/i then reject_dict(200)

```
</details>
- 处理 res/parsed/RuCu6/config/zhihu.lpx · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -2,7 +2,7 @@
 #!desc=上逼乎, 与世界分享你的装逼故事。
 #!author=RuCu6[https://github.com/RuCu6], blackmatrix7[https://github.com/blackmatrix7]
 #!icon=https://rucu6.pages.dev/Icons/app/zhihu.png
-#!date=2026-08-30 10:10
+#!date=2026-12-19 15:57
 #!loon_version=3.5.1(978)
 
 [Rule]
@@ -28,7 +28,7 @@
 
 # 会员页面 - 弹窗、悬浮动图
 request if ${url} ~= /^https:\/\/api\.zhihu\.com\/(?:bazaar\/float_window|market\/popovers_v2)/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/api\.zhihu\.com\/bazaar\/vip_tab\/header\?/i then response.json.delete(["activity_banner", "activity_window", "vip_tip"])
+response if ${url} ~= /^https:\/\/api\.zhihu\.com\/bazaar\/vip_tab\/header\?/i then response.json.delete([`activity_banner`, `activity_window`, `vip_tip`])
 
 # 我的页面 - 项目列表、会员卡片
 request if ${url} ~= /^https:\/\/api\.zhihu\.com\/me\/guides/i then reject_dict(200)
@@ -47,8 +47,8 @@
 request if ${url} ~= /^https:\/\/api\.zhihu\.com\/prague\/related_suggestion_native\/feed\?/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/api\.zhihu\.com\/related_recommend\/feed\/waterfall\?/i then reject_dict(200)
 request if ${url} ~= /^https:\/\/api\.zhihu\.com\/v5\.1\/topics\/answer\/\d+\/relation/i then reject_dict(200)
-response if ${url} ~= /^https:\/\/api\.zhihu\.com\/comment_v5\/(pins\/)?\d+\/root_comment\?/i then response.json.delete("atmosphere_voting_config")
-response if ${url} ~= /^https:\/\/api\.zhihu\.com\/questions\/\d+(?:\/answers|\/feeds|\?include=)/i then response.json.jq("del(.ad_info, .data.ad_info?, .query_info) | if (.data | type) == \"array\" then .data |= map(select(.target?.answer_type? // \"\" | tostring | contains(\"paid\") | not)) else . end")
+response if ${url} ~= /^https:\/\/api\.zhihu\.com\/comment_v5\/(pins\/)?\d+\/root_comment\?/i then response.json.delete(`atmosphere_voting_config`)
+response if ${url} ~= /^https:\/\/api\.zhihu\.com\/questions\/\d+(?:\/answers|\/feeds|\?include=)/i then response.json.jq(`del(.ad_info, .data.ad_info?, .query_info) | if (.data | type) == "array" then .data |= map(select(.target?.answer_type? // "" | tostring | contains("paid") | not)) else . end`)
 
 # 其他 - 服务器推送配置
 request if ${url} ~= /^https:\/\/api\.zhihu\.com\/ab\/api\/v1\/products\/zhihu\/platforms\/ios\/config/i then reject_dict(200)

```
</details>
- 原始 res/source/kokoryh/config/bilibili.lpx · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -7,10 +7,12 @@
 #!system_version=15
 #!loon_version=3.5.1(992)
 #!icon=https://raw.githubusercontent.com/luestr/IconResource/main/App_icon/120px/Bilibili.png
-#!date=2026-12-15
+#!date=2026-12-18
 
 [Argument]
 displayUpList=select,"show","hide","auto",tag=动态最常访问,desc=show: 显示；hide: 隐藏；auto: 仅当列表中存在直播状态时显示
+blockTrending=switch,true,tag=屏蔽热搜
+showCreatorHub=switch,false,tag=创作中心
 purifyComment=switch,true,tag=过滤置顶评论广告
 optimizeRequest=switch,true,tag=优化评论区加载
 bsb=switch,true,tag=空降助手
@@ -36,7 +38,8 @@
 request if ${url} ~= /^https:\/\/line3-h5-mobile-api\.biligame\.com\/game\/live\/large_card_material\?/ then reject_dict(200)
 
 response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/splash\/list\?/ then response.body.mock("json", `{"code":0,"message":"OK","ttl":1,"data":{"max_time":0,"min_interval":31536000,"pull_interval":31536000,"keep_ids":[],"show":[],"list":[{}],"splash_request_id":""}}`, 200)
-response if ${url} ~= /^https:\/\/ap[ip]\.bilibili\.com\/x\/(?:resource\/(?:top\/activity|patch\/tab(?:\/v2)?)|v2\/search\/square|vip\/ads\/materials)\?/ then response.body.mock("json", `{"code":-404,"message":"-404","ttl":1,"data":null}`, 200)
+response if ${blockTrending} == true && ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/search\/square\?/ then response.body.mock("json", `{"code":-404,"message":"-404","ttl":1,"data":null}`, 200)
+response if ${url} ~= /^https:\/\/ap[ip]\.bilibili\.com\/x\/(?:resource\/(?:top\/activity|patch\/tab(?:\/v2)?)|vip\/ads\/materials)\?/ then response.body.mock("json", `{"code":-404,"message":"-404","ttl":1,"data":null}`, 200)
 response if ${url} ~= /^https:\/\/api\.bilibili\.com\/pgc\/activity\/deliver\/material\/receive\?/ then response.body.mock("json", `{"code":0,"data":{"closeType":"close_win","container":[],"showTime":""},"message":"success"}`, 200)
 
 response if ${url} == "https://grpc.biliapi.net/bilibili.app.interface.v1.Teenagers/ModeStatus" then response.body.mock("text", "AAAAABMKEQgCEgl0ZWVuYWdlcnMgAioA", 200, true) | response.header.set("grpc-status", "0")
@@ -51,15 +54,10 @@
 
 response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/resource\/show\/skin\?/ then response.json.delete("data.common_equip")
 
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/resource\/show\/tab\/v2\?/ then response.json.jq_file("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/jq/bilibili.tab.jq")
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/splash\/(?:show|event\/list2)\?/ then response.json.jq(`.data |= with_entries(if .key | IN("show", "event_list") then .value = [] else . end)`)
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/account\/mine(?:\/ipad)?\?/ then response.json.jq_file("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/jq/bilibili.mine.jq")
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/account\/myinfo\?/ then response.json.jq(`.data.vip |= if . != null and .status == 0 then . + { status: 1, type: 2, due_date: 9005270400000, role: 15 } else . end`)
-
 [Script]
 request if ${url} ~= /^https:\/\/grpc\.biliapi\.net\/bilibili\.(?:app\.viewunite\.v1\.View\/View|main\.community\.reply\.v1\.Reply\/MainList)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js", {${purifyComment}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, binary_body_mode=true, timeout=10, enable=${optimizeRequest}, tag="bilibili.request"
 request if ${url} ~= /^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:community\.service\.dm\.v1\.DM\/DmSegMobile|app\.view(?:unite)?\.v1\.View\/ViewProgress)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js", {${bsbHost}, ${bsbPolicy}, ${logLevel}}) with requires_body=true, binary_body_mode=true, timeout=10, enable=${bsb}, tag="bilibili.airborne"
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/feed\/index(?:\/story)?\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js", {${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, tag="bilibili.json"
+response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/(?:resource\/show\/tab\/v2|v2\/(?:splash\/(?:show|event\/list2)|feed\/index(?:\/story)?|account\/(?:mine(?:\/ipad)?|myinfo)))\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js", {${showCreatorHub}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, tag="bilibili.json"
 response if ${url} ~= /^https:\/\/api\.live\.bilibili\.com\/xlive\/(?:app-interface\/v2\/index\/feed|app-room\/v1\/index\/getInfoBy(?:Room|User))\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js") with requires_body=true, tag="bilibili.live"
 response if ${url} ~= /^https:\/\/www\.bilibili\.com\/blackboard\/era\/[^?]+\.html\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/webpage.bilibili.js") with requires_body=true, tag="bilibili.webpage"
 response if ${url} ~= /^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:app\.(?:show\.v1\.Popular\/Index|dynamic\.v2\.Dynamic\/DynAll|view(?:unite)?\.v1\.View\/(?:View|ViewProgress|RelatesFeed|AIRelateAsync)|playurl\.v1\.PlayURL\/PlayView|playerunite\.v1\.Player\/PlayViewUnite)|polymer\.app\.search\.v1\.Search\/SearchAll|community\.service\.dm\.v1\.DM\/DmView|main\.community\.reply\.v1\.Reply\/MainList|pgc\.gateway\.player\.v2\.PlayURL\/PlayView)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.response.js", {${displayUpList}, ${purifyComment}, ${bsb}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, binary_body_mode=true, tag="bilibili.protobuf"

```
</details>
- 处理 res/parsed/kokoryh/config/bilibili.lpx · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -7,10 +7,12 @@
 #!system_version=15
 #!loon_version=3.5.1(992)
 #!icon=https://raw.githubusercontent.com/luestr/IconResource/main/App_icon/120px/Bilibili.png
-#!date=2026-12-15
+#!date=2026-12-18
 
 [Argument]
 displayUpList=select,"show","hide","auto",tag=动态最常访问,desc=show: 显示；hide: 隐藏；auto: 仅当列表中存在直播状态时显示
+blockTrending=switch,true,tag=屏蔽热搜
+showCreatorHub=switch,false,tag=创作中心
 purifyComment=switch,true,tag=过滤置顶评论广告
 optimizeRequest=switch,true,tag=优化评论区加载
 bsb=switch,true,tag=空降助手
@@ -36,7 +38,8 @@
 request if ${url} ~= /^https:\/\/line3-h5-mobile-api\.biligame\.com\/game\/live\/large_card_material\?/ then reject_dict(200)
 
 response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/splash\/list\?/ then response.body.mock("json", `{"code":0,"message":"OK","ttl":1,"data":{"max_time":0,"min_interval":31536000,"pull_interval":31536000,"keep_ids":[],"show":[],"list":[{}],"splash_request_id":""}}`, 200)
-response if ${url} ~= /^https:\/\/ap[ip]\.bilibili\.com\/x\/(?:resource\/(?:top\/activity|patch\/tab(?:\/v2)?)|v2\/search\/square|vip\/ads\/materials)\?/ then response.body.mock("json", `{"code":-404,"message":"-404","ttl":1,"data":null}`, 200)
+response if ${blockTrending} == true && ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/search\/square\?/ then response.body.mock("json", `{"code":-404,"message":"-404","ttl":1,"data":null}`, 200)
+response if ${url} ~= /^https:\/\/ap[ip]\.bilibili\.com\/x\/(?:resource\/(?:top\/activity|patch\/tab(?:\/v2)?)|vip\/ads\/materials)\?/ then response.body.mock("json", `{"code":-404,"message":"-404","ttl":1,"data":null}`, 200)
 response if ${url} ~= /^https:\/\/api\.bilibili\.com\/pgc\/activity\/deliver\/material\/receive\?/ then response.body.mock("json", `{"code":0,"data":{"closeType":"close_win","container":[],"showTime":""},"message":"success"}`, 200)
 
 response if ${url} == "https://grpc.biliapi.net/bilibili.app.interface.v1.Teenagers/ModeStatus" then response.body.mock("text", "AAAAABMKEQgCEgl0ZWVuYWdlcnMgAioA", 200, true) | response.header.set("grpc-status", "0")
@@ -51,15 +54,10 @@
 
 response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/resource\/show\/skin\?/ then response.json.delete("data.common_equip")
 
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/resource\/show\/tab\/v2\?/ then response.json.jq_file("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/jq/bilibili.tab.jq")
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/splash\/(?:show|event\/list2)\?/ then response.json.jq(`.data |= with_entries(if .key | IN("show", "event_list") then .value = [] else . end)`)
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/account\/mine(?:\/ipad)?\?/ then response.json.jq_file("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/jq/bilibili.mine.jq")
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/account\/myinfo\?/ then response.json.jq(`.data.vip |= if . != null and .status == 0 then . + { status: 1, type: 2, due_date: 9005270400000, role: 15 } else . end`)
-
 [Script]
 request if ${url} ~= /^https:\/\/grpc\.biliapi\.net\/bilibili\.(?:app\.viewunite\.v1\.View\/View|main\.community\.reply\.v1\.Reply\/MainList)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js", {${purifyComment}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, binary_body_mode=true, timeout=10, enable=${optimizeRequest}, tag="bilibili.request"
 request if ${url} ~= /^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:community\.service\.dm\.v1\.DM\/DmSegMobile|app\.view(?:unite)?\.v1\.View\/ViewProgress)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js", {${bsbHost}, ${bsbPolicy}, ${logLevel}}) with requires_body=true, binary_body_mode=true, timeout=10, enable=${bsb}, tag="bilibili.airborne"
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/feed\/index(?:\/story)?\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js", {${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, tag="bilibili.json"
+response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/(?:resource\/show\/tab\/v2|v2\/(?:splash\/(?:show|event\/list2)|feed\/index(?:\/story)?|account\/(?:mine(?:\/ipad)?|myinfo)))\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js", {${showCreatorHub}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, tag="bilibili.json"
 response if ${url} ~= /^https:\/\/api\.live\.bilibili\.com\/xlive\/(?:app-interface\/v2\/index\/feed|app-room\/v1\/index\/getInfoBy(?:Room|User))\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js") with requires_body=true, tag="bilibili.live"
 response if ${url} ~= /^https:\/\/www\.bilibili\.com\/blackboard\/era\/[^?]+\.html\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/webpage.bilibili.js") with requires_body=true, tag="bilibili.webpage"
 response if ${url} ~= /^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:app\.(?:show\.v1\.Popular\/Index|dynamic\.v2\.Dynamic\/DynAll|view(?:unite)?\.v1\.View\/(?:View|ViewProgress|RelatesFeed|AIRelateAsync)|playurl\.v1\.PlayURL\/PlayView|playerunite\.v1\.Player\/PlayViewUnite)|polymer\.app\.search\.v1\.Search\/SearchAll|community\.service\.dm\.v1\.DM\/DmView|main\.community\.reply\.v1\.Reply\/MainList|pgc\.gateway\.player\.v2\.PlayURL\/PlayView)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.response.js", {${displayUpList}, ${purifyComment}, ${bsb}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, binary_body_mode=true, tag="bilibili.protobuf"

```
</details>
- 原始 res/source/kokoryh/config/bilibili.sgmodule · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,8 +1,8 @@
 #!name=哔哩哔哩增强
 #!desc=拜托，没有广告的哔哩哔哩真的超酷的
 #!category=Enhancement
-#!arguments=动态最常访问:auto,创作中心:0,过滤置顶评论广告:1,优化评论区加载:bilibili.request,空降助手:bilibili.airborne,空降助手域名:bsb.prts.cc,空降助手策略:DIRECT,优化CDN:bilibili.cdn,自定义CDN:upos-sz-mirrorcos.bilivideo.com,屏蔽P2P:DEST-PORT,日志等级:4
-#!arguments-desc=动态最常访问\n- auto: 仅当列表中存在直播状态时显示\n- show: 显示\n- hide: 隐藏\n\n创作中心\n- 0: 隐藏\n- 1: 显示\n\n过滤置顶评论广告\n- 0: 关闭\n- 1: 开启\n\n优化评论区加载: 默认开启，配置为"#"时关闭\n\n空降助手: 默认开启，配置为"#"时关闭\n空降助手策略: 默认直连，建议配置为代理策略\n\n优化CDN: 默认开启，配置为"#"时关闭\nupos-sz-mirrorcos.bilivideo.com (腾讯云)\nupos-sz-mirrorali.bilivideo.com (阿里云)\nupos-sz-mirrorcosov.bilivideo.com (腾讯云海外)\nupos-sz-mirroraliov.bilivideo.com (阿里云海外)\n\n屏蔽P2P: 默认开启，配置为"#"时关闭\n\n日志等级\n- 1: DEBUG\n- 2: INFO\n- 3: WARN\n- 4: ERROR\n- 5: OFF
+#!arguments=动态最常访问:auto,屏蔽热搜:^,创作中心:0,过滤置顶评论广告:1,优化评论区加载:bilibili.request,空降助手:bilibili.airborne,空降助手域名:bsb.prts.cc,空降助手策略:DIRECT,优化CDN:bilibili.cdn,自定义CDN:upos-sz-mirrorcos.bilivideo.com,屏蔽P2P:DEST-PORT,日志等级:4
+#!arguments-desc=动态最常访问\n- auto: 仅当列表中存在直播状态时显示\n- show: 显示\n- hide: 隐藏\n\n屏蔽热搜: 默认开启，配置为"#"时关闭\n\n创作中心\n- 0: 隐藏\n- 1: 显示\n\n过滤置顶评论广告\n- 0: 关闭\n- 1: 开启\n\n优化评论区加载: 默认开启，配置为"#"时关闭\n\n空降助手: 默认开启，配置为"#"时关闭\n空降助手策略: 默认直连，建议配置为代理策略\n\n优化CDN: 默认开启，配置为"#"时关闭\nupos-sz-mirrorcos.bilivideo.com (腾讯云)\nupos-sz-mirrorali.bilivideo.com (阿里云)\nupos-sz-mirrorcosov.bilivideo.com (腾讯云海外)\nupos-sz-mirroraliov.bilivideo.com (阿里云海外)\n\n屏蔽P2P: 默认开启，配置为"#"时关闭\n\n日志等级\n- 1: DEBUG\n- 2: INFO\n- 3: WARN\n- 4: ERROR\n- 5: OFF
 
 [Rule]
 DOMAIN,dns.google,REJECT,pre-matching,extended-matching
@@ -17,7 +17,8 @@
 
 [Map Local]
 ^https:\/\/app\.bilibili\.com\/x\/v2\/splash\/list\? header="content-type: application/json" data-type=text data="{"code":0,"message":"OK","ttl":1,"data":{"max_time":0,"min_interval":31536000,"pull_interval":31536000,"keep_ids":[],"show":[],"list":[{}],"splash_request_id":""}}"
-^https:\/\/ap[ip]\.bilibili\.com\/x\/(?:resource\/(?:top\/activity|patch\/tab(?:\/v2)?)|v2\/search\/square|vip\/ads\/materials)\? header="content-type: application/json" data-type=text data="{"code":-404,"message":"-404","ttl":1,"data":null}"
+{{{屏蔽热搜}}}https:\/\/app\.bilibili\.com\/x\/v2\/search\/square\? header="content-type: application/json" data-type=text data="{"code":-404,"message":"-404","ttl":1,"data":null}"
+^https:\/\/ap[ip]\.bilibili\.com\/x\/(?:resource\/(?:top\/activity|patch\/tab(?:\/v2)?)|vip\/ads\/materials)\? header="content-type: application/json" data-type=text data="{"code":-404,"message":"-404","ttl":1,"data":null}"
 ^https:\/\/api\.bilibili\.com\/pgc\/activity\/deliver\/material\/receive\? header="content-type: application/json" data-type=text data="{"code":0,"data":{"closeType":"close_win","container":[],"showTime":""},"message":"success"}"
 ^https:\/\/api\.live\.bilibili\.com\/xlive\/e-commerce-interface\/v1\/ecommerce-user\/get_shopping_info\? header="content-type: application/json" data-type=text data="{}"
 ^https:\/\/line3-h5-mobile-api\.biligame\.com\/game\/live\/large_card_material\? header="content-type: application/json" data-type=text data="{"code":0,"message":"success"}"

```
</details>
- 处理 res/parsed/kokoryh/config/bilibili.sgmodule · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,8 +1,8 @@
 #!name=哔哩哔哩增强
 #!desc=拜托，没有广告的哔哩哔哩真的超酷的
 #!category=Enhancement
-#!arguments=动态最常访问:auto,创作中心:0,过滤置顶评论广告:1,优化评论区加载:bilibili.request,空降助手:bilibili.airborne,空降助手域名:bsb.prts.cc,空降助手策略:DIRECT,优化CDN:bilibili.cdn,自定义CDN:upos-sz-mirrorcos.bilivideo.com,屏蔽P2P:DEST-PORT,日志等级:4
-#!arguments-desc=动态最常访问\n- auto: 仅当列表中存在直播状态时显示\n- show: 显示\n- hide: 隐藏\n\n创作中心\n- 0: 隐藏\n- 1: 显示\n\n过滤置顶评论广告\n- 0: 关闭\n- 1: 开启\n\n优化评论区加载: 默认开启，配置为"#"时关闭\n\n空降助手: 默认开启，配置为"#"时关闭\n空降助手策略: 默认直连，建议配置为代理策略\n\n优化CDN: 默认开启，配置为"#"时关闭\nupos-sz-mirrorcos.bilivideo.com (腾讯云)\nupos-sz-mirrorali.bilivideo.com (阿里云)\nupos-sz-mirrorcosov.bilivideo.com (腾讯云海外)\nupos-sz-mirroraliov.bilivideo.com (阿里云海外)\n\n屏蔽P2P: 默认开启，配置为"#"时关闭\n\n日志等级\n- 1: DEBUG\n- 2: INFO\n- 3: WARN\n- 4: ERROR\n- 5: OFF
+#!arguments=动态最常访问:auto,屏蔽热搜:^,创作中心:0,过滤置顶评论广告:1,优化评论区加载:bilibili.request,空降助手:bilibili.airborne,空降助手域名:bsb.prts.cc,空降助手策略:DIRECT,优化CDN:bilibili.cdn,自定义CDN:upos-sz-mirrorcos.bilivideo.com,屏蔽P2P:DEST-PORT,日志等级:4
+#!arguments-desc=动态最常访问\n- auto: 仅当列表中存在直播状态时显示\n- show: 显示\n- hide: 隐藏\n\n屏蔽热搜: 默认开启，配置为"#"时关闭\n\n创作中心\n- 0: 隐藏\n- 1: 显示\n\n过滤置顶评论广告\n- 0: 关闭\n- 1: 开启\n\n优化评论区加载: 默认开启，配置为"#"时关闭\n\n空降助手: 默认开启，配置为"#"时关闭\n空降助手策略: 默认直连，建议配置为代理策略\n\n优化CDN: 默认开启，配置为"#"时关闭\nupos-sz-mirrorcos.bilivideo.com (腾讯云)\nupos-sz-mirrorali.bilivideo.com (阿里云)\nupos-sz-mirrorcosov.bilivideo.com (腾讯云海外)\nupos-sz-mirroraliov.bilivideo.com (阿里云海外)\n\n屏蔽P2P: 默认开启，配置为"#"时关闭\n\n日志等级\n- 1: DEBUG\n- 2: INFO\n- 3: WARN\n- 4: ERROR\n- 5: OFF
 
 [Rule]
 DOMAIN,dns.google,REJECT,pre-matching,extended-matching
@@ -17,7 +17,8 @@
 
 [Map Local]
 ^https:\/\/app\.bilibili\.com\/x\/v2\/splash\/list\? header="content-type: application/json" data-type=text data="{"code":0,"message":"OK","ttl":1,"data":{"max_time":0,"min_interval":31536000,"pull_interval":31536000,"keep_ids":[],"show":[],"list":[{}],"splash_request_id":""}}"
-^https:\/\/ap[ip]\.bilibili\.com\/x\/(?:resource\/(?:top\/activity|patch\/tab(?:\/v2)?)|v2\/search\/square|vip\/ads\/materials)\? header="content-type: application/json" data-type=text data="{"code":-404,"message":"-404","ttl":1,"data":null}"
+{{{屏蔽热搜}}}https:\/\/app\.bilibili\.com\/x\/v2\/search\/square\? header="content-type: application/json" data-type=text data="{"code":-404,"message":"-404","ttl":1,"data":null}"
+^https:\/\/ap[ip]\.bilibili\.com\/x\/(?:resource\/(?:top\/activity|patch\/tab(?:\/v2)?)|vip\/ads\/materials)\? header="content-type: application/json" data-type=text data="{"code":-404,"message":"-404","ttl":1,"data":null}"
 ^https:\/\/api\.bilibili\.com\/pgc\/activity\/deliver\/material\/receive\? header="content-type: application/json" data-type=text data="{"code":0,"data":{"closeType":"close_win","container":[],"showTime":""},"message":"success"}"
 ^https:\/\/api\.live\.bilibili\.com\/xlive\/e-commerce-interface\/v1\/ecommerce-user\/get_shopping_info\? header="content-type: application/json" data-type=text data="{}"
 ^https:\/\/line3-h5-mobile-api\.biligame\.com\/game\/live\/large_card_material\? header="content-type: application/json" data-type=text data="{"code":0,"message":"success"}"

```
</details>
- 原始 res/source/kokoryh/js/sparkle.bilibili.json.js · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,2 +1,2 @@
-// Built at: 2026/12/6 20:24:25
-var xe=Object.defineProperty;var S=(t,e,r)=>()=>{if(r)throw r[0];try{return t&&(e=t(t=0)),e}catch(i){throw r=[i],i}};var O=(t,e)=>{for(var r in e)xe(t,r,{get:e[r],enumerable:!0})};var X={};O(X,{default:()=>Ae});var Ae,K=S(()=>{"use strict";Ae={live:"\u76F4\u64AD",for_you:"\u63A8\u8350",trending:"\u70ED\u95E8",anime:"\u52A8\u753B",film:"\u5F71\u89C6",messages:"\u6D88\u606F",home:"\u9996\u9875",following:"\u52A8\u6001",me:"\u6211\u7684",downloads:"\u79BB\u7EBF\u7F13\u5B58",history:"\u5386\u53F2\u8BB0\u5F55",my_favorites:"\u6211\u7684\u6536\u85CF",watch_later:"\u7A0D\u540E\u518D\u770B",creator_hub:"\u521B\u4F5C\u4E2D\u5FC3",data_center:"\u6570\u636E\u4E2D\u5FC3",host_center:"\u4E3B\u64AD\u4E2D\u5FC3",live_data:"\u76F4\u64AD\u6570\u636E",upload:"\u53D1\u5E03",recommended_services:"\u63A8\u8350\u670D\u52A1",customization:"\u4E2A\u6027\u88C5\u626E",mall:"\u4F1A\u5458\u8D2D",my_wallet:"\u6211\u7684\u94B1\u5305",live_studio:"\u6211\u7684\u76F4\u64AD",more_services:"\u66F4\u591A\u670D\u52A1",help_center:"\u8054\u7CFB\u5BA2\u670D",settings:"\u8BBE\u7F6E"}});var G={};O(G,{default:()=>Me});var Me,Q=S(()=>{"use strict";Me={live:"\u76F4\u64AD",for_you:"\u63A8\u85A6",trending:"\u71B1\u9580",anime:"\u52D5\u756B",film:"\u5F71\u8996",messages:"\u8A0A\u606F",home:"\u9996\u9801",following:"\u95DC\u6CE8",me:"\u6211\u7684",downloads:"\u96E2\u7DDA\u5FEB\u53D6",history:"\u6B77\u53F2\u8A18\u9304",my_favorites:"\u6211\u7684\u6536\u85CF",watch_later:"\u7A0D\u5F8C\u518D\u770B",creator_hub:"\u5275\u4F5C\u4E2D\u5FC3",data_center:"\u8CC7\u6599\u4E2D\u5FC3",host_center:"\u4E3B\u64AD\u4E2D\u5FC3",live_data:"\u76F4\u64AD\u8CC7\u6599",upload:"\u767C\u4F48",recommended_services:"\u6211\u7684\u670D\u52D9",customization:"\u500B\u6027\u88DD\u626E",mall:"\u6703\u54E1\u8CFC",my_wallet:"\u6211\u7684\u9322\u5305",live_studio:"\u6211\u7684\u76F4\u64AD",more_services:"\u66F4\u591A\u670D\u52D9",help_center:"\u806F\u7D61\u5BA2\u670D",settings:"\u8A2D\u5B9A"}});var Y={};O(Y,{default:()=>Se});var Se,Z=S(()=>{"use strict";Se={live:"Live",for_you:"For You",trending:"Trending",anime:"Anime",film:"Film & TV",messages:"Messages",home:"Home",following:"Following",me:"Me",downloads:"Downloads",my_favorites:"My Favorites",history:"History",watch_later:"Watch Later",creator_hub:"Creator Hub",data_center:"Data Center",host_center:"Host Center",live_data:"Live Data",upload:"Upload",recommended_services:"Recommended Services",customization:"Customization",mall:"Mall",my_wallet:"My Wallet",live_studio:"Live Studio",more_services:"More Services",help_center:"Help Center",settings:"Settings"}});var ee={};O(ee,{default:()=>Oe});var Oe,te=S(()=>{"use strict";Oe={live:"\u30E9\u30A4\u30D6",for_you:"\u304A\u3059\u3059\u3081",trending:"\u6025\u4E0A\u6607",anime:"\u30A2\u30CB\u30E1",film:"\u6620\u753B\u30FB\u30C9\u30E9\u30DE",messages:"\u30E1\u30C3\u30BB\u30FC\u30B8",home:"\u30DB\u30FC\u30E0",following:"\u30D5\u30A9\u30ED\u30FC",me:"\u30DE\u30A4\u30DA\u30FC\u30B8",downloads:"\u30AA\u30D5\u30E9\u30A4\u30F3\u4FDD\u5B58",history:"\u5C65\u6B74",my_favorites:"\u304A\u6C17\u306B\u5165\u308A",watch_later:"\u5F8C\u3067\u898B\u308B",creator_hub:"\u30AF\u30EA\u30A8\u30A4\u30BF\u30FC\u30BB\u30F3\u30BF\u30FC",data_center:"\u30C7\u30FC\u30BF\u30BB\u30F3\u30BF\u30FC",host_center:"\u914D\u4FE1\u8005\u30BB\u30F3\u30BF\u30FC",live_data:"\u30E9\u30A4\u30D6\u30C7\u30FC\u30BF",upload:"\u6295\u7A3F",recommended_services:"\u30DE\u30A4\u30B5\u30FC\u30D3\u30B9",customization:"\u30AB\u30B9\u30BF\u30DE\u30A4\u30BA",mall:"\u30E2\u30FC\u30EB",my_wallet:"\u30A6\u30A9\u30EC\u30C3\u30C8",live_studio:"\u914D\u4FE1\u30B9\u30BF\u30B8\u30AA",more_services:"\u305D\u306E\u4ED6\u306E\u30B5\u30FC\u30D3\u30B9",help_center:"\u30D8\u30EB\u30D7\u30BB\u30F3\u30BF\u30FC",settings:"\u8A2D\u5B9A"}});var C=t=>async(e,r)=>{let i=o=>async()=>{let s=o===t.length?r:t[o];if(s)return await s(e,i(o+1))};return i(0)()};function k(t){return t instanceof Uint8Array}function z(t){return typeof t!="object"||t===null?String(t):t instanceof Error?`${t.toString()} ${JSON.stringify({stack:t.stack})}`:Array.isArray(t)?JSON.stringify(t):typeof t.toString=="function"&&t.toString!==Object.prototype.toString?t.toString():JSON.stringify(t)}var j=(s=>(s[s.DEBUG=1]="DEBUG",s[s.INFO=2]="INFO",s[s.WARN=3]="WARN",s[s.ERROR=4]="ERROR",s[s.OFF=5]="OFF",s))(j||{}),d=class{static level=4;static setLevel(e){this.level=Number(e)||j[e.toUpperCase()]||4}static log(...e){console.log(e.map(r=>z(r)).join(" "))}static debug(...e){this.level>1||this.log("[DEBUG]",...e)}static info(...e){this.level>2||this.log("[INFO]",...e)}static warn(...e){this.level>3||this.log("[WARN]",...e)}static error(...e){this.level>4||this.log("[ERROR]",...e)}};var w=class extends Error{constructor(r,i=`Process exited with code ${r}`){super(i);this.code=r}code;name="Exit";toString(){return`[${this.name}] ${this.message}`}},P=class extends Error{name="Abort"};function q(t=0){throw new w(t)}var A=class{static createInstance(){if(typeof $loon<"u")return new E;if(typeof $task<"u")throw new Error("QuantumultX is not supported");return new I}request;response;state={};argument={};#e;get url(){return this.#e||(this.#e=new URL(this.request.url)),this.#e}get path(){return this.url.pathname}get method(){return this.request.method}constructor(){this.request=this.createRequest(typeof $request<"u"?$request:null),this.response=this.createResponse(typeof $response<"u"?$response:null)}getJSON(e){let r=this.getVal(e);return r?JSON.parse(r):null}setJSON(e,r){this.setVal(e,JSON.stringify(r))}exit(){$done({})}onerror(e){if(e instanceof P){this.state.type="abort";return}if(this.state.type="exit",e instanceof w){e.code!==0&&d.error(e.toString());return}d.error(e,this.toString())}end(){let e=this.state.type;e==="response"?this.done(this.response):e==="fakeResponse"?this.done({response:this.response}):e==="request"?this.done(this.request):e==="abort"?this.abort():this.exit()}toString(){let{method:e,url:r}=this.request,{status:i,body:o}=this.response;return JSON.stringify({method:e,url:r,status:i,body:o})}},I=class extends A{createRequest(e){return Object.create(e,{bodyBytes:{get(){return this.body},set(r){this.body=r}}})}createResponse(e){return Object.create(e,{bodyBytes:{get(){return this.body},set(r){this.body=r}}})}setupArgument(e){if(Object.assign(this.argument,e),typeof $argument=="string")try{Object.assign(this.argument,JSON.parse($argument))}catch(r){d.log(r)}}getVal(e){return $persistentStore.read(e)}setVal(e,r){$persistentStore.write(r,e)}fetch(e){let{method:r,body:i,timeout:o=5,...s}=e;return new Promise((a,g)=>{$httpClient[r.toLowerCase()]({...s,body:i,"binary-mode":k(i),timeout:o},(m,y,_)=>{if(m)return g(m);a(this.createResponse({...y,body:_}))})})}notify(e="",r="",i="",o={}){let{openUrl:s,clipboard:a,mediaUrl:g,dismiss:m,sound:y=!0}=o,_={url:s,text:a,"media-url":g,"auto-dismiss":m,sound:y};s?_.action="open-url":a&&(_.action="clipboard"),$notification.post(e,r,i,_)}done(e){$done({...e})}abort(){$done({abort:!0})}},E=class extends I{createResponse(e){return Object.create(e,{bodyBytes:{get(){return this.body},set(r){this.body=r}},trailers:{get(){return this.h2_trailers},set(r){this.h2_trailers=r}}})}setupArgument(e){super.setupArgument(e),typeof $argument=="object"&&Object.assign(this.argument,$argument)}fetch(e){return e.timeout=(e.timeout??5)*1e3,e.alpn="h2",e.policy&&(e.node=e.policy),super.fetch(e)}notify(e="",r="",i="",o={}){let{openUrl:s,mediaUrl:a,clipboard:g,delay:m}=o,y={openUrl:s,mediaUrl:a,clipboard:g};$notification.post(e,r,i,y,m)}abort(){$done()}};var U=class{middleware=[];use(e){return this.middleware.push(e),this}run(){let e=A.createInstance();C(this.middleware)(e).catch(r=>e.onerror(r)).finally(()=>e.end())}};var V=(t,e)=>e().then(()=>{t.state.type="response"});var J=async(t,e)=>{t.state.message=JSON.parse(t.response.body),await e(),t.response.body=JSON.stringify(t.state.message)};var W=(t,e)=>(r,i)=>(r.setupArgument(t),e?.switchKeys&&e.switchKeys.forEach(o=>{r.argument[o]=!!(r.argument[o]&&r.argument[o]!=="#")}),d.setLevel(String(r.argument.logLevel)),d.debug("[Argument]",r.argument),i());function re(t){let e={"zh-Hans_CN":()=>Promise.resolve().then(()=>(K(),X)),"zh-Hant_HK":()=>Promise.resolve().then(()=>(Q(),G)),en:()=>Promise.resolve().then(()=>(Z(),Y)),ja:()=>Promise.resolve().then(()=>(te(),ee))};return(e[t]||e["zh-Hans_CN"])().then(r=>r.default)}var N=W({showCreatorHub:!1,optimizeCdn:!1,cdnHost:""},{switchKeys:["optimizeCdn"]}),F=async(t,e)=>{let r=t.url.searchParams.get("s_locale")||"";return t.state.i18n=await re(r),e()},ie=(t,e)=>(t.response.headers["bili-status-code"]!=="0"&&q(),e());var M=class{path;methods;stack;constructor(e,r,i){this.path=e,this.methods=r,this.stack=i}};var Ce=(t,e)=>e.path===t.path;var oe=(t,e)=>e.path.endsWith(t.path),T=class{stack=[];matchPath;constructor(e={}){this.matchPath=e.matchPath||Ce}use(...e){return this.register("",[],e)}get(e,...r){return this.register(e,["GET"],r)}post(e,...r){return this.register(e,["POST"],r)}routes(){return(e,r)=>{let i=this.match(e);if(!i.route)return r();e.state.route=!0;let o=i.pathAndMethod.flatMap(s=>s.stack);return C(o)(e,r)}}notFound(){return(e,r)=>r().then(()=>{if(!e.state.route)throw new Error("Unexpected request")})}match(e){let r={path:[],pathAndMethod:[],route:!1};for(let i of this.stack)(i.path===""||this.matchPath(i,e))&&(r.path.push(i),(i.methods.length===0||i.methods.includes(e.method))&&(r.pathAndMethod.push(i),i.methods.length>0&&(r.route=!0)));return r}register(e,r,i){if(Array.isArray(e))for(let o of e)this.stack.push(new M(o,r,i));else this.stack.push(new M(e,r,i));return this}};var ne;function H(t,e){return ne??=Pe(),ne.optimizeMediaUri(t,e||"upos-sz-mirrorcos.bilivideo.com")}function Pe(){let t=["upos-sz-mirror14b.bilivideo.com"],e=[".mountaintoys.cn"],r=["mcdn","302ppio","bcache"],i=/^https?:\/\/(?:upos-\w+-(?!302)[^/]+|(?:upos|proxy)-tf-[^/]+)\.(?:bilivideo|akamaized)\.(?:com|net)\/upgcxcode/,o=/^https?:\/\/(?:(?:\d{1,3}\.){3}\d{1,3}|[^/]+\.mcdn\.bilivideo\.(?:cn|com|net))(?::\d{1,5})?\/v\d\/resource/,s=/^upos-\w+-mirror(?!cos|ali)/,a={MIRROR:1,PCDN:2,OS:3,MCDN:4,UNKNOWN:5};function g(n){let c=n.hostname,u=n.pathname,h=n.href;if(u.startsWith("/upgcxcode/")){let f=n.searchParams.get("os")||"";return t.includes(c)||r.includes(f)?"PCDN":i.test(h)?c.includes("mirror")?"MIRROR":"OS":"PCDN"}return o.test(h)?"MCDN":e.some(f=>c.endsWith(f))&&u.startsWith("/v1/resource/")?(d.info(`[Bilibili] Forcing proxy for CDN url: ${n}`),"MCDN"):(d.info(`[Bilibili] Unknown CDN type, url: ${n}`),"UNKNOWN")}function m(n,c){return n.protocol="http:",n.port="",n.host=c,n.href}function y(n){let c=new URL("http://proxy-tf-all-ws.bilivideo.com/");return c.searchParams.set("url",n.href),c.href}function _(n,c,u){return c==="PCDN"||c==="MIRROR"&&s.test(n.hostname)?m(n,u):c==="MCDN"?y(n):n.href}function x(n,c){let u="base_url"in n,h=u?[n.base_url,...n.backup_url]:[n.baseUrl,...n.backupUrl],[f,...R]=h.map(b=>{let v=new URL(b),p=g(v);return{url:_(v,p,c),priority:a[p]}}).sort((b,v)=>b.priority-v.priority).map(({url:b})=>b);u?(n.base_url=f,n.backup_url=R):(n.baseUrl=f,n.backupUrl=R)}function ye(n){let c=n.searchParams.get("player_preload");if(!c)return null;try{return JSON.parse(c)}catch{return null}}function _e(n,c){if(!n?.startsWith("bilibili:"))return n;let u=new URL(n),h=ye(u);if(!h?.dash)return n;let{video:f,audio:R,dolby:b,solution:v}=h.dash;return Array.isArray(f)&&f.forEach(p=>x(p,c)),Array.isArray(R)&&R.forEach(p=>x(p,c)),Array.isArray(b?.audio)&&b.audio.forEach(p=>x(p,c)),v&&Object.values(v).forEach(p=>{Array.isArray(p?.video)&&p.video.forEach(ve=>x(ve,c))}),u.searchParams.set("player_preload",JSON.stringify(h)),u.href}return{optimizeMediaUri:_e,optimizeMediaResource:x}}var se=t=>({tab:[{pos:1,id:731,name:t.live,tab_id:"\u76F4\u64ADtab",uri:"bilibili://live/home"},{pos:2,id:477,name:t.for_you,tab_id:"\u63A8\u8350tab",uri:"bilibili://pegasus/promo",default_selected:1},{pos:3,id:478,name:t.trending,tab_id:"\u70ED\u95E8tab",uri:"bilibili://pegasus/hottopic"},{pos:4,id:3502,name:t.anime,tab_id:"bangumi",uri:"bilibili://pgc/bangumi_v2"},{pos:5,id:3503,name:t.film,tab_id:"film",uri:"bilibili://pgc/cinema_v2"}],top:[{pos:1,id:176,name:t.messages,tab_id:"\u6D88\u606FTop",uri:"bilibili://link/im_home",icon:"http://i0.hdslb.com/bfs/archive/d43047538e72c9ed8fd8e4e34415fbe3a4f632cb.png"}],bottom:[{pos:1,id:177,name:t.home,tab_id:"home",uri:"bilibili://main/home/",icon:"http://i0.hdslb.com/bfs/archive/63d7ee88d471786c1af45af86e8cb7f607edf91b.png",icon_selected:"http://i0.hdslb.com/bfs/archive/e5106aa688dc729e7f0eafcbb80317feb54a43bd.png"},{pos:2,id:179,name:t.following,tab_id:"dynamic",uri:"bilibili://following/home/",icon:"http://i0.hdslb.com/bfs/archive/86dfbe5fa32f11a8588b9ae0fccb77d3c27cedf6.png",icon_selected:"http://i0.hdslb.com/bfs/archive/25b658e1f6b6da57eecba328556101dbdcb4b53f.png"},{pos:5,id:181,name:t.me,tab_id:"\u6211\u7684Bottom",uri:"bilibili://user_center/",icon:"http://i0.hdslb.com/bfs/archive/4b0b2c49ffeb4f0c2e6a4cceebeef0aab1c53fe1.png",icon_selected:"http://i0.hdslb.com/bfs/archive/a54a8009116cb896e64ef14dcf50e5cade401e00.png"}]}),ae=t=>({sections_v2:[{items:[{id:396,title:t.downloads,uri:"bilibili://user_center/download",icon:"http://i0.hdslb.com/bfs/archive/5fc84565ab73e716d20cd2f65e0e1de9495d56f8.png",common_op_item:{}},{id:397,title:t.history,uri:"bilibili://user_center/history",icon:"http://i0.hdslb.com/bfs/archive/8385323c6acde52e9cd52514ae13c8b9481c1a16.png",common_op_item:{}},{id:3072,title:t.my_favorites,uri:"bilibili://user_center/favourite?version=2",icon:"http://i0.hdslb.com/bfs/archive/d79b19d983067a1b91614e830a7100c05204a821.png",common_op_item:{}},{id:2830,title:t.watch_later,uri:"bilibili://user_center/watch_later_v2",icon:"http://i0.hdslb.com/bfs/archive/63bb768caa02a68cb566a838f6f2415f0d1d02d6.png",need_login:1,common_op_item:{}}],style:1,button:{}},{title:t.recommended_services,items:[{id:402,title:t.customization,uri:"https://www.bilibili.com/h5/mall/home?navhide=1&f_source=shop&from=myservice",icon:"http://i0.hdslb.com/bfs/archive/0bcad10661b50f583969b5a188c12e5f0731628c.png",common_op_item:{}},{id:622,title:t.mall,uri:"bilibili://mall/home",icon:"http://i0.hdslb.com/bfs/archive/19c794f01def1a267b894be84427d6a8f67081a9.png",common_op_item:{}},{id:404,title:t.my_wallet,uri:"bilibili://bilipay/mine_wallet",icon:"http://i0.hdslb.com/bfs/archive/f416634e361824e74a855332b6ff14e2e7c2e082.png",common_op_item:{}},{id:406,title:t.live_studio,uri:"bilibili://user_center/live_center",icon:"http://i0.hdslb.com/bfs/archive/1db5791746a0112890b77a0236baf263d71ecb27.png",common_op_item:{}}],style:1,button:{}},{title:t.more_services,items:[{id:407,title:t.help_center,uri:"bilibili://user_center/feedback",icon:"http://i0.hdslb.com/bfs/archive/7ca840cf1d887a45ee1ef441ab57845bf26ef5fa.png",common_op_item:{}},{id:410,title:t.settings,uri:"bilibili://user_center/setting",icon:"http://i0.hdslb.com/bfs/archive/e932404f2ee62e075a772920019e9fbdb4b5656a.png",common_op_item:{}}],style:2,button:{}}],ipad_sections:[{id:747,title:"\u79BB\u7EBF\u7F13\u5B58",uri:"bilibili://user_center/download",icon:"http://i0.hdslb.com/bfs/feed-admin/9bd72251f7366c491cfe78818d453455473a9678.png",mng_resource:{icon_id:0,icon:""}},{id:748,title:"\u5386\u53F2\u8BB0\u5F55",uri:"bilibili://user_center/history",icon:"http://i0.hdslb.com/bfs/feed-admin/83862e10685f34e16a10cfe1f89dbd7b2884d272.png",mng_resource:{icon_id:0,icon:""}},{id:749,title:"\u6211\u7684\u6536\u85CF",uri:"bilibili://user_center/favourite",icon:"http://i0.hdslb.com/bfs/feed-admin/6ae7eff6af627590fc4ed80c905e9e0a6f0e8188.png",mng_resource:{icon_id:0,icon:""}},{id:750,title:"\u7A0D\u540E\u518D\u770B",uri:"bilibili://user_center/watch_later",icon:"http://i0.hdslb.com/bfs/feed-admin/928ba9f559b02129e51993efc8afe95014edec94.png",mng_resource:{icon_id:0,icon:""}}],ipad_upper_sections:[{id:752,title:"\u521B\u4F5C\u9996\u9875",uri:"/uper/homevc",icon:"http://i0.hdslb.com/bfs/feed-admin/d20dfed3b403c895506b1c92ecd5874abb700c01.png",mng_resource:{icon_id:0,icon:""}}],ipad_recommend_sections:[{id:755,title:"\u6211\u7684\u5173\u6CE8",uri:"bilibili://user_center/myfollows",icon:"http://i0.hdslb.com/bfs/feed-admin/fdd7f676030c6996d36763a078442a210fc5a8c0.png",mng_resource:{icon_id:0,icon:""}},{id:756,title:"\u6211\u7684\u6D88\u606F",uri:"bilibili://link/im_home",icon:"http://i0.hdslb.com/bfs/feed-admin/e1471740130a08a48b02a4ab29ed9d5f2281e3bf.png",mng_resource:{icon_id:0,icon:""}}],ipad_more_sections:[{id:763,title:"\u6211\u7684\u5BA2\u670D",uri:"bilibili://user_center/feedback",icon:"http://i0.hdslb.com/bfs/feed-admin/7801a6180fb67cf5f8ee05a66a4668e49fb38788.png",mng_resource:{icon_id:0,icon:""}},{id:764,title:"\u8BBE\u7F6E",uri:"bilibili://user_center/setting",icon:"http://i0.hdslb.com/bfs/feed-admin/34e8faea00b3dd78977266b58d77398b0ac9410b.png",mng_resource:{icon_id:0,icon:""}}]}),ce=t=>({title:t.creator_hub,items:[{id:171,title:t.creator_hub,uri:"bilibili://uper/homevc",icon:"http://i0.hdslb.com/bfs/archive/d3aad2d07538d2d43805f1fa14a412d7a45cc861.png",need_login:1,global_red_dot:0,display:1,is_up_anchor:!0},{id:533,title:t.data_center,uri:"https://member.bilibili.com/york/data-center?navhide=1&from=profile",icon:"http://i0.hdslb.com/bfs/feed-admin/367204ba56004b1a78211ba27eefbf5b4cc53a35.png",need_login:1,global_red_dot:0,display:1},{id:707,title:t.host_center,uri:"https://live.bilibili.com/p/html/live-app-anchor-center/index.html?is_live_webview=1#/",icon:"http://i0.hdslb.com/bfs/feed-admin/48e17ccd0ce0cfc9c7826422d5e47ce98f064c2a.png",need_login:1,display:1},{id:2647,title:t.live_data,uri:"https://live.bilibili.com/p/html/live-app-data/index.html?source_tag=0&foreground=pink&is_live_webview=1&hybrid_set_header=2#/",icon:"https://i0.hdslb.com/bfs/legacy/0566b128c51d85b7ec545f318e1fd437d172dfea.png",display:1}],style:1,button:{text:t.upload,url:"bilibili://uper/user_center/archive_selection",icon:"http://i0.hdslb.com/bfs/archive/205f47675eaaca7912111e0e9b1ac94cb985901f.png",style:1},type:1,up_title:t.creator_hub});function L(){let t=Ie();return{status:1,type:2,vip_pay_type:0,due_date:90052704e5,tv_vip_status:1,tv_vip_pay_type:0,tv_due_date:90052704e5,role:15,theme_type:0,nickname_color:"#FB7299",avatar_subscript:1,avatar_subscript_url:"",avatar_icon:{icon_resource:{}},label:{path:"",text:"\u767E\u5E74\u5927\u4F1A\u5458",label_theme:"hundred_annual_vip",text_color:"#FFFFFF",bg_style:1,bg_color:"#FB7299",border_color:"",use_img_label:!0,image:t,img_label_uri_hans:"",img_label_uri_hant:"",img_label_uri_hans_static:t,img_label_uri_hant_static:t}}}function Ie(){let t=new Date,e=t.getMonth()+1,r=t.getDate();return`${e}/${r}`==="6/1"?"https://i0.hdslb.com/bfs/bangumi/kt/d2d09af98bd5aaead93493df9a20a73b474672f7.png":"https://i0.hdslb.com/bfs/vip/52f60c8bdae8d4440edbb96dad72916022adf126.png"}var de=(t,e)=>{let{data:r}=t.state.message;return D(r,se(t.state.i18n)),e()},le=(t,e)=>{let{data:r}=t.state.message;return D(r,{account:void 0,event_list:void 0,preload:void 0,show:void 0,max_time:0,min_interval:31536e3,pull_interval:31536e3}),Array.isArray(r.list)&&D(r.list,{duration:0,begin_time:2524579200,end_time:2524665599,enable_pre_download:!1}),e()},ue=(t,e)=>{let{optimizeCdn:r,cdnHost:i}=t.argument,{data:o}=t.state.message;if(Array.isArray(o.items)){let s=["small_cover_v2","large_cover_single_v9","large_cover_v1"];o.items=o.items.filter(a=>a.banner_item||a.ad_info||a.card_goto!=="av"||!s.includes(a.card_type)?!1:(r&&(a.uri=H(a.uri,i)),!0))}return e()},pe=(t,e)=>{let{optimizeCdn:r,cdnHost:i}=t.argument,{data:o}=t.state.message;if(Array.isArray(o.items)){let s=["vertical_ad_av","vertical_ad_live","vertical_ad_picture"];o.items=o.items.filter(a=>a.ad_info||!a.card_goto||s.includes(a.card_goto)?!1:(r&&(a.uri=H(a.uri,i)),a.story_cart_icon=void 0,a.free_flow_toast=void 0,a.image_infos=void 0,a.course_info=void 0,a.game_info=void 0,!0),[])}return e()},fe=(t,e)=>{let{showCreatorHub:r}=t.argument,{data:i}=t.state.message,{i18n:o}=t.state;return D(i,ae(o)),r&&i.sections_v2&&i.sections_v2.splice(1,0,ce(o)),i.vip=L(),i.vip_type=2,i.answer=void 0,i.live_tip=void 0,i.vip_section=void 0,i.vip_section_v2=void 0,i.modular_vip_section=void 0,e()},me=(t,e)=>{let{data:r}=t.state.message;return r.vip=L(),e()},he=(t,e)=>{let{data:r}=t.state.message;if(Array.isArray(r.card_list)){let i=["banner_v2","activity_card_v1"];r.card_list=r.card_list.filter(o=>!i.includes(o.card_type))}return e()},be=(t,e)=>{let{data:r}=t.state.message;if(r.big_card_info=null,r.show_reserve_status=!1,r.reserve_info&&(r.reserve_info.show_reserve_status=!1),r.shopping_info&&(r.shopping_info.is_show=0),r.activity_banner_info&&$(r.activity_banner_info),r.function_card&&$(r.function_card),r.new_tab_info){let i=r.new_tab_info;if(Array.isArray(i.outer_list)&&(i.outer_list=i.outer_list.filter(o=>o.biz_id!==33)),Array.isArray(i.candidate_list)&&Array.isArray(i.v2_outer_list)){let o=[33,36,162,186];i.candidate_list=i.candidate_list.filter(s=>!o.includes(s.biz_id)),i.v2_outer_list.forEach(s=>{s.indices=s.indices.filter(a=>!o.includes(a))})}}return r.room_info.short_id===255&&(r.room_info.background_render_type=0,r.room_info.app_background="https://i0.hdslb.com/bfs/new_dyn/2dd8a4aa9fde3587b1a716957a07337013999324.png"),e()},ge=(t,e)=>{let{data:r}=t.state.message;return r.play_together_info=void 0,r.play_together_info_v2=void 0,r.function_card&&$(r.function_card),e()};function D(t,e){let r=Object.keys(e);for(let i of Array.isArray(t)?t:[t])for(let o of r)Object.hasOwn(i,o)&&(i[o]=e[o])}function $(t){Object.keys(t).forEach(e=>t[e]=null)}var l=new T({matchPath:oe});l.get("/show/tab/v2",F,de);l.get(["/splash/list","/splash/show","/splash/event/list2"],le);l.get("/feed/index",N,ue);l.get("/feed/index/story",N,pe);l.get(["/account/mine","/account/mine/ipad"],N,F,fe);l.get("/account/myinfo",me);l.get("/index/feed",he);l.get("/index/getInfoByRoom",be);l.get("/index/getInfoByUser",ge);var B=new U;B.use(V).use(ie).use(J).use(l.routes()).use(l.notFound());B.run();
+// Built at: 2026/12/18 22:12:03
+var we=Object.defineProperty;var O=(t,e,i)=>()=>{if(i)throw i[0];try{return t&&(e=t(t=0)),e}catch(r){throw i=[r],r}};var I=(t,e)=>{for(var i in e)we(t,i,{get:e[i],enumerable:!0})};var K={};I(K,{default:()=>Oe});var Oe,G=O(()=>{"use strict";Oe={live:"\u76F4\u64AD",for_you:"\u63A8\u8350",trending:"\u70ED\u95E8",anime:"\u52A8\u753B",film:"\u5F71\u89C6",messages:"\u6D88\u606F",home:"\u9996\u9875",following:"\u52A8\u6001",me:"\u6211\u7684",downloads:"\u79BB\u7EBF\u7F13\u5B58",history:"\u5386\u53F2\u8BB0\u5F55",my_favorites:"\u6211\u7684\u6536\u85CF",watch_later:"\u7A0D\u540E\u518D\u770B",creator_hub:"\u521B\u4F5C\u4E2D\u5FC3",data_center:"\u6570\u636E\u4E2D\u5FC3",host_center:"\u4E3B\u64AD\u4E2D\u5FC3",live_data:"\u76F4\u64AD\u6570\u636E",upload:"\u53D1\u5E03",recommended_services:"\u63A8\u8350\u670D\u52A1",customization:"\u4E2A\u6027\u88C5\u626E",mall:"\u4F1A\u5458\u8D2D",my_wallet:"\u6211\u7684\u94B1\u5305",live_studio:"\u6211\u7684\u76F4\u64AD",more_services:"\u66F4\u591A\u670D\u52A1",help_center:"\u8054\u7CFB\u5BA2\u670D",settings:"\u8BBE\u7F6E"}});var Q={};I(Q,{default:()=>Ie});var Ie,Y=O(()=>{"use strict";Ie={live:"\u76F4\u64AD",for_you:"\u63A8\u85A6",trending:"\u71B1\u9580",anime:"\u52D5\u756B",film:"\u5F71\u8996",messages:"\u8A0A\u606F",home:"\u9996\u9801",following:"\u95DC\u6CE8",me:"\u6211\u7684",downloads:"\u96E2\u7DDA\u5FEB\u53D6",history:"\u6B77\u53F2\u8A18\u9304",my_favorites:"\u6211\u7684\u6536\u85CF",watch_later:"\u7A0D\u5F8C\u518D\u770B",creator_hub:"\u5275\u4F5C\u4E2D\u5FC3",data_center:"\u8CC7\u6599\u4E2D\u5FC3",host_center:"\u4E3B\u64AD\u4E2D\u5FC3",live_data:"\u76F4\u64AD\u8CC7\u6599",upload:"\u767C\u4F48",recommended_services:"\u6211\u7684\u670D\u52D9",customization:"\u500B\u6027\u88DD\u626E",mall:"\u6703\u54E1\u8CFC",my_wallet:"\u6211\u7684\u9322\u5305",live_studio:"\u6211\u7684\u76F4\u64AD",more_services:"\u66F4\u591A\u670D\u52D9",help_center:"\u806F\u7D61\u5BA2\u670D",settings:"\u8A2D\u5B9A"}});var Z={};I(Z,{default:()=>Se});var Se,ee=O(()=>{"use strict";Se={live:"Live",for_you:"For You",trending:"Trending",anime:"Anime",film:"Film & TV",messages:"Messages",home:"Home",following:"Following",me:"Me",downloads:"Downloads",my_favorites:"My Favorites",history:"History",watch_later:"Watch Later",creator_hub:"Creator Hub",data_center:"Data Center",host_center:"Host Center",live_data:"Live Data",upload:"Upload",recommended_services:"Recommended Services",customization:"Customization",mall:"Mall",my_wallet:"My Wallet",live_studio:"Live Studio",more_services:"More Services",help_center:"Help Center",settings:"Settings"}});var te={};I(te,{default:()=>Ce});var Ce,ie=O(()=>{"use strict";Ce={live:"\u30E9\u30A4\u30D6",for_you:"\u304A\u3059\u3059\u3081",trending:"\u6025\u4E0A\u6607",anime:"\u30A2\u30CB\u30E1",film:"\u6620\u753B\u30FB\u30C9\u30E9\u30DE",messages:"\u30E1\u30C3\u30BB\u30FC\u30B8",home:"\u30DB\u30FC\u30E0",following:"\u30D5\u30A9\u30ED\u30FC",me:"\u30DE\u30A4\u30DA\u30FC\u30B8",downloads:"\u30AA\u30D5\u30E9\u30A4\u30F3\u4FDD\u5B58",history:"\u5C65\u6B74",my_favorites:"\u304A\u6C17\u306B\u5165\u308A",watch_later:"\u5F8C\u3067\u898B\u308B",creator_hub:"\u30AF\u30EA\u30A8\u30A4\u30BF\u30FC\u30BB\u30F3\u30BF\u30FC",data_center:"\u30C7\u30FC\u30BF\u30BB\u30F3\u30BF\u30FC",host_center:"\u914D\u4FE1\u8005\u30BB\u30F3\u30BF\u30FC",live_data:"\u30E9\u30A4\u30D6\u30C7\u30FC\u30BF",upload:"\u6295\u7A3F",recommended_services:"\u30DE\u30A4\u30B5\u30FC\u30D3\u30B9",customization:"\u30AB\u30B9\u30BF\u30DE\u30A4\u30BA",mall:"\u30E2\u30FC\u30EB",my_wallet:"\u30A6\u30A9\u30EC\u30C3\u30C8",live_studio:"\u914D\u4FE1\u30B9\u30BF\u30B8\u30AA",more_services:"\u305D\u306E\u4ED6\u306E\u30B5\u30FC\u30D3\u30B9",help_center:"\u30D8\u30EB\u30D7\u30BB\u30F3\u30BF\u30FC",settings:"\u8A2D\u5B9A"}});var S=t=>async(e,i)=>{let r=o=>async()=>{let s=o===t.length?i:t[o];if(s)return await s(e,r(o+1))};return r(0)()};function k(t){return t instanceof Uint8Array}function z(t){return typeof t!="object"||t===null?String(t):t instanceof Error?`${t.toString()} ${JSON.stringify({stack:t.stack})}`:Array.isArray(t)?JSON.stringify(t):typeof t.toString=="function"&&t.toString!==Object.prototype.toString?t.toString():JSON.stringify(t)}function j(){let t="";return typeof $environment<"u"&&$environment["device-model"]?t=$environment["device-model"]:typeof $loon<"u"&&(t=$loon),t}var q=(s=>(s[s.DEBUG=1]="DEBUG",s[s.INFO=2]="INFO",s[s.WARN=3]="WARN",s[s.ERROR=4]="ERROR",s[s.OFF=5]="OFF",s))(q||{}),d=class{static level=4;static setLevel(e){this.level=Number(e)||q[e.toUpperCase()]||4}static log(...e){console.log(e.map(i=>z(i)).join(" "))}static debug(...e){this.level>1||this.log("[DEBUG]",...e)}static info(...e){this.level>2||this.log("[INFO]",...e)}static warn(...e){this.level>3||this.log("[WARN]",...e)}static error(...e){this.level>4||this.log("[ERROR]",...e)}};var w=class extends Error{constructor(i,r=`Process exited with code ${i}`){super(r);this.code=i}code;name="Exit";toString(){return`[${this.name}] ${this.message}`}},C=class extends Error{name="Abort"};function V(t=0){throw new w(t)}var A=class{static createInstance(){if(typeof $loon<"u")return new E;if(typeof $task<"u")throw new Error("QuantumultX is not supported");return new P}request;response;state={};argument={};#e;get url(){return this.#e||(this.#e=new URL(this.request.url)),this.#e}get path(){return this.url.pathname}get method(){return this.request.method}constructor(){this.request=this.createRequest(typeof $request<"u"?$request:null),this.response=this.createResponse(typeof $response<"u"?$response:null)}getJSON(e){let i=this.getVal(e);return i?JSON.parse(i):null}setJSON(e,i){this.setVal(e,JSON.stringify(i))}exit(){$done({})}onerror(e){if(e instanceof C){this.state.type="abort";return}if(this.state.type="exit",e instanceof w){e.code!==0&&d.error(e.toString());return}d.error(e,this.toString())}end(){let e=this.state.type;e==="response"?this.done(this.response):e==="fakeResponse"?this.done({response:this.response}):e==="request"?this.done(this.request):e==="abort"?this.abort():this.exit()}toString(){let{method:e,url:i}=this.request,{status:r,body:o}=this.response;return JSON.stringify({method:e,url:i,status:r,body:o})}},P=class extends A{createRequest(e){return Object.create(e,{bodyBytes:{get(){return this.body},set(i){this.body=i}}})}createResponse(e){return Object.create(e,{bodyBytes:{get(){return this.body},set(i){this.body=i}}})}setupArgument(e){if(Object.assign(this.argument,e),typeof $argument=="string")try{Object.assign(this.argument,JSON.parse($argument))}catch(i){d.log(i)}}getVal(e){return $persistentStore.read(e)}setVal(e,i){$persistentStore.write(i,e)}fetch(e){let{method:i,body:r,timeout:o=5,...s}=e;return new Promise((a,g)=>{$httpClient[i.toLowerCase()]({...s,body:r,"binary-mode":k(r),timeout:o},(m,_,y)=>{if(m)return g(m);a(this.createResponse({..._,body:y}))})})}notify(e="",i="",r="",o={}){let{openUrl:s,clipboard:a,mediaUrl:g,dismiss:m,sound:_=!0}=o,y={url:s,text:a,"media-url":g,"auto-dismiss":m,sound:_};s?y.action="open-url":a&&(y.action="clipboard"),$notification.post(e,i,r,y)}done(e){$done({...e})}abort(){$done({abort:!0})}},E=class extends P{createResponse(e){return Object.create(e,{bodyBytes:{get(){return this.body},set(i){this.body=i}},trailers:{get(){return this.h2_trailers},set(i){this.h2_trailers=i}}})}setupArgument(e){super.setupArgument(e),typeof $argument=="object"&&Object.assign(this.argument,$argument)}fetch(e){return e.timeout=(e.timeout??5)*1e3,e.alpn="h2",e.policy&&(e.node=e.policy),super.fetch(e)}notify(e="",i="",r="",o={}){let{openUrl:s,mediaUrl:a,clipboard:g,delay:m}=o,_={openUrl:s,mediaUrl:a,clipboard:g};$notification.post(e,i,r,_,m)}abort(){$done()}};var U=class{middleware=[];use(e){return this.middleware.push(e),this}run(){let e=A.createInstance();S(this.middleware)(e).catch(i=>e.onerror(i)).finally(()=>e.end())}};var J=(t,e)=>e().then(()=>{t.state.type="response"});var W=async(t,e)=>{t.state.message=JSON.parse(t.response.body),await e(),t.response.body=JSON.stringify(t.state.message)};var X=(t,e)=>(i,r)=>(i.setupArgument(t),e?.switchKeys&&e.switchKeys.forEach(o=>{i.argument[o]=!!(i.argument[o]&&i.argument[o]!=="#")}),d.setLevel(String(i.argument.logLevel)),d.debug("[Argument]",i.argument),r());function re(t){let e={"zh-Hans_CN":()=>Promise.resolve().then(()=>(G(),K)),"zh-Hant_HK":()=>Promise.resolve().then(()=>(Y(),Q)),en:()=>Promise.resolve().then(()=>(ee(),Z)),ja:()=>Promise.resolve().then(()=>(ie(),te))};return(e[t]||e["zh-Hans_CN"])().then(i=>i.default)}var D=X({showCreatorHub:!1,optimizeCdn:!1,cdnHost:""},{switchKeys:["optimizeCdn"]}),F=async(t,e)=>{let i=t.url.searchParams.get("s_locale")||"";return t.state.i18n=await re(i),e()},oe=(t,e)=>(t.response.headers["bili-status-code"]!=="0"&&V(),e());var M=class{path;methods;stack;constructor(e,i,r){this.path=e,this.methods=i,this.stack=r}};var Pe=(t,e)=>e.path===t.path;var ne=(t,e)=>e.path.endsWith(t.path),N=class{stack=[];matchPath;constructor(e={}){this.matchPath=e.matchPath||Pe}use(...e){return this.register("",[],e)}get(e,...i){return this.register(e,["GET"],i)}post(e,...i){return this.register(e,["POST"],i)}routes(){return(e,i)=>{let r=this.match(e);if(!r.route)return i();e.state.route=!0;let o=r.pathAndMethod.flatMap(s=>s.stack);return S(o)(e,i)}}notFound(){return(e,i)=>i().then(()=>{if(!e.state.route)throw new Error("Unexpected request")})}match(e){let i={path:[],pathAndMethod:[],route:!1};for(let r of this.stack)(r.path===""||this.matchPath(r,e))&&(i.path.push(r),(r.methods.length===0||r.methods.includes(e.method))&&(i.pathAndMethod.push(r),r.methods.length>0&&(i.route=!0)));return i}register(e,i,r){if(Array.isArray(e))for(let o of e)this.stack.push(new M(o,i,r));else this.stack.push(new M(e,i,r));return this}};var se;function L(t,e){return se??=Ue(),se.optimizeMediaUri(t,e||"upos-sz-mirrorcos.bilivideo.com")}function Ue(){let t=["upos-sz-mirror14b.bilivideo.com"],e=[".mountaintoys.cn"],i=["mcdn","302ppio","bcache"],r=/^https?:\/\/(?:upos-\w+-(?!302)[^/]+|(?:upos|proxy)-tf-[^/]+)\.(?:bilivideo|akamaized)\.(?:com|net)\/upgcxcode/,o=/^https?:\/\/(?:(?:\d{1,3}\.){3}\d{1,3}|[^/]+\.mcdn\.bilivideo\.(?:cn|com|net))(?::\d{1,5})?\/v\d\/resource/,s=/^upos-\w+-mirror(?!cos|ali)/,a={MIRROR:1,PCDN:2,OS:3,MCDN:4,UNKNOWN:5};function g(n){let c=n.hostname,u=n.pathname,h=n.href;if(u.startsWith("/upgcxcode/")){let f=n.searchParams.get("os")||"";return t.includes(c)||i.includes(f)?"PCDN":r.test(h)?c.includes("mirror")?"MIRROR":"OS":"PCDN"}return o.test(h)?"MCDN":e.some(f=>c.endsWith(f))&&u.startsWith("/v1/resource/")?(d.info(`[Bilibili] Forcing proxy for CDN url: ${n}`),"MCDN"):(d.info(`[Bilibili] Unknown CDN type, url: ${n}`),"UNKNOWN")}function m(n,c){return n.protocol="http:",n.port="",n.host=c,n.href}function _(n){let c=new URL("http://proxy-tf-all-ws.bilivideo.com/");return c.searchParams.set("url",n.href),c.href}function y(n,c,u){return c==="PCDN"||c==="MIRROR"&&s.test(n.hostname)?m(n,u):c==="MCDN"?_(n):n.href}function x(n,c){let u="base_url"in n,h=u?[n.base_url,...n.backup_url]:[n.baseUrl,...n.backupUrl],[f,...R]=h.map(b=>{let v=new URL(b),p=g(v);return{url:y(v,p,c),priority:a[p]}}).sort((b,v)=>b.priority-v.priority).map(({url:b})=>b);u?(n.base_url=f,n.backup_url=R):(n.baseUrl=f,n.backupUrl=R)}function ve(n){let c=n.searchParams.get("player_preload");if(!c)return null;try{return JSON.parse(c)}catch{return null}}function xe(n,c){if(!n?.startsWith("bilibili:"))return n;let u=new URL(n),h=ve(u);if(!h?.dash)return n;let{video:f,audio:R,dolby:b,solution:v}=h.dash;return Array.isArray(f)&&f.forEach(p=>x(p,c)),Array.isArray(R)&&R.forEach(p=>x(p,c)),Array.isArray(b?.audio)&&b.audio.forEach(p=>x(p,c)),v&&Object.values(v).forEach(p=>{Array.isArray(p?.video)&&p.video.forEach(Re=>x(Re,c))}),u.searchParams.set("player_preload",JSON.stringify(h)),u.href}return{optimizeMediaUri:xe,optimizeMediaResource:x}}var ae=t=>({tab:[{pos:1,id:731,name:t.live,tab_id:"\u76F4\u64ADtab",uri:"bilibili://live/home"},{pos:2,id:477,name:t.for_you,tab_id:"\u63A8\u8350tab",uri:"bilibili://pegasus/promo",default_selected:1},{pos:3,id:478,name:t.trending,tab_id:"\u70ED\u95E8tab",uri:"bilibili://pegasus/hottopic"},{pos:4,id:3502,name:t.anime,tab_id:"bangumi",uri:"bilibili://pgc/bangumi_v2"},{pos:5,id:3503,name:t.film,tab_id:"film",uri:"bilibili://pgc/cinema_v2"}],top:[{pos:1,id:176,name:t.messages,tab_id:"\u6D88\u606FTop",uri:"bilibili://link/im_home",icon:"http://i0.hdslb.com/bfs/archive/d43047538e72c9ed8fd8e4e34415fbe3a4f632cb.png"}],bottom:[{pos:1,id:177,name:t.home,tab_id:"home",uri:"bilibili://main/home/",icon:"http://i0.hdslb.com/bfs/archive/63d7ee88d471786c1af45af86e8cb7f607edf91b.png",icon_selected:"http://i0.hdslb.com/bfs/archive/e5106aa688dc729e7f0eafcbb80317feb54a43bd.png"},{pos:2,id:179,name:t.following,tab_id:"dynamic",uri:"bilibili://following/home/",icon:"http://i0.hdslb.com/bfs/archive/86dfbe5fa32f11a8588b9ae0fccb77d3c27cedf6.png",icon_selected:"http://i0.hdslb.com/bfs/archive/25b658e1f6b6da57eecba328556101dbdcb4b53f.png"},{pos:5,id:181,name:t.me,tab_id:"\u6211\u7684Bottom",uri:"bilibili://user_center/",icon:"http://i0.hdslb.com/bfs/archive/4b0b2c49ffeb4f0c2e6a4cceebeef0aab1c53fe1.png",icon_selected:"http://i0.hdslb.com/bfs/archive/a54a8009116cb896e64ef14dcf50e5cade401e00.png"}]}),ce=t=>({tab:[{pos:1,id:4175,name:t.live,tab_id:"\u76F4\u64ADtab",uri:"bilibili://live/home"},{pos:2,id:4176,name:t.for_you,tab_id:"\u63A8\u8350tab",uri:"bilibili://pegasus/promo",default_selected:1},{pos:3,id:4177,name:t.trending,tab_id:"hottopic",uri:"bilibili://pegasus/hottopic"},{pos:4,id:4178,name:"\u756A\u5267",tab_id:"bangumi",uri:"bilibili://pgc/home"},{pos:5,id:4179,name:t.film,tab_id:"bilibili://pgc/cinema-tab",uri:"bilibili://pgc/cinema"}],bottom:[{pos:1,id:4180,name:t.home,tab_id:"home",uri:"bilibili://main/home/",icon:"http://i0.hdslb.com/bfs/archive/1ab5459ccb18c7a996315327257375be3da19886.png",icon_selected:"http://i0.hdslb.com/bfs/archive/d6a45f06684562dd9cb6914007658c0cdb17bbff.png"},{pos:2,id:4181,name:"\u5206\u533A",tab_id:"region",uri:"bilibili://pegasus/channel/",icon:"http://i0.hdslb.com/bfs/archive/b4f621f268c1f9eda501805135f132aa9498b0ba.png",icon_selected:"http://i0.hdslb.com/bfs/archive/94539249e59621214f7dc1226cf38a2b8fe4c64f.png"},{pos:3,id:4182,name:t.following,tab_id:"dynamic",uri:"bilibili://following/home/",icon:"http://i0.hdslb.com/bfs/archive/0f15d5f5be25af29eec6f002561d5000a77cc914.png",icon_selected:"http://i0.hdslb.com/bfs/archive/1d37925562cd3e7d2e5f0868f966b5b9a8b86cde.png"},{pos:4,id:4183,name:t.me,tab_id:"\u6211\u7684Bottom",uri:"bilibili://ipad_user_center/",icon:"http://i0.hdslb.com/bfs/archive/4b0b2c49ffeb4f0c2e6a4cceebeef0aab1c53fe1.png",icon_selected:"http://i0.hdslb.com/bfs/archive/a54a8009116cb896e64ef14dcf50e5cade401e00.png"}]}),de=t=>({sections_v2:[{items:[{id:396,title:t.downloads,uri:"bilibili://user_center/download",icon:"http://i0.hdslb.com/bfs/archive/5fc84565ab73e716d20cd2f65e0e1de9495d56f8.png",common_op_item:{}},{id:397,title:t.history,uri:"bilibili://user_center/history",icon:"http://i0.hdslb.com/bfs/archive/8385323c6acde52e9cd52514ae13c8b9481c1a16.png",common_op_item:{}},{id:3072,title:t.my_favorites,uri:"bilibili://user_center/favourite?version=2",icon:"http://i0.hdslb.com/bfs/archive/d79b19d983067a1b91614e830a7100c05204a821.png",common_op_item:{}},{id:2830,title:t.watch_later,uri:"bilibili://user_center/watch_later_v2",icon:"http://i0.hdslb.com/bfs/archive/63bb768caa02a68cb566a838f6f2415f0d1d02d6.png",need_login:1,common_op_item:{}}],style:1,button:{}},{title:t.recommended_services,items:[{id:402,title:t.customization,uri:"https://www.bilibili.com/h5/mall/home?navhide=1&f_source=shop&from=myservice",icon:"http://i0.hdslb.com/bfs/archive/0bcad10661b50f583969b5a188c12e5f0731628c.png",common_op_item:{}},{id:622,title:t.mall,uri:"bilibili://mall/home",icon:"http://i0.hdslb.com/bfs/archive/19c794f01def1a267b894be84427d6a8f67081a9.png",common_op_item:{}},{id:404,title:t.my_wallet,uri:"bilibili://bilipay/mine_wallet",icon:"http://i0.hdslb.com/bfs/archive/f416634e361824e74a855332b6ff14e2e7c2e082.png",common_op_item:{}},{id:406,title:t.live_studio,uri:"bilibili://user_center/live_center",icon:"http://i0.hdslb.com/bfs/archive/1db5791746a0112890b77a0236baf263d71ecb27.png",common_op_item:{}}],style:1,button:{}},{title:t.more_services,items:[{id:407,title:t.help_center,uri:"bilibili://user_center/feedback",icon:"http://i0.hdslb.com/bfs/archive/7ca840cf1d887a45ee1ef441ab57845bf26ef5fa.png",common_op_item:{}},{id:410,title:t.settings,uri:"bilibili://user_center/setting",icon:"http://i0.hdslb.com/bfs/archive/e932404f2ee62e075a772920019e9fbdb4b5656a.png",common_op_item:{}}],style:2,button:{}}],ipad_sections:[{id:747,title:"\u79BB\u7EBF\u7F13\u5B58",uri:"bilibili://user_center/download",icon:"http://i0.hdslb.com/bfs/feed-admin/9bd72251f7366c491cfe78818d453455473a9678.png",mng_resource:{icon_id:0,icon:""}},{id:748,title:"\u5386\u53F2\u8BB0\u5F55",uri:"bilibili://user_center/history",icon:"http://i0.hdslb.com/bfs/feed-admin/83862e10685f34e16a10cfe1f89dbd7b2884d272.png",mng_resource:{icon_id:0,icon:""}},{id:749,title:"\u6211\u7684\u6536\u85CF",uri:"bilibili://user_center/favourite",icon:"http://i0.hdslb.com/bfs/feed-admin/6ae7eff6af627590fc4ed80c905e9e0a6f0e8188.png",mng_resource:{icon_id:0,icon:""}},{id:750,title:"\u7A0D\u540E\u518D\u770B",uri:"bilibili://user_center/watch_later",icon:"http://i0.hdslb.com/bfs/feed-admin/928ba9f559b02129e51993efc8afe95014edec94.png",mng_resource:{icon_id:0,icon:""}}],ipad_upper_sections:[{id:752,title:"\u521B\u4F5C\u9996\u9875",uri:"/uper/homevc",icon:"http://i0.hdslb.com/bfs/feed-admin/d20dfed3b403c895506b1c92ecd5874abb700c01.png",mng_resource:{icon_id:0,icon:""}}],ipad_recommend_sections:[{id:755,title:"\u6211\u7684\u5173\u6CE8",uri:"bilibili://user_center/myfollows",icon:"http://i0.hdslb.com/bfs/feed-admin/fdd7f676030c6996d36763a078442a210fc5a8c0.png",mng_resource:{icon_id:0,icon:""}},{id:756,title:"\u6211\u7684\u6D88\u606F",uri:"bilibili://link/im_home",icon:"http://i0.hdslb.com/bfs/feed-admin/e1471740130a08a48b02a4ab29ed9d5f2281e3bf.png",mng_resource:{icon_id:0,icon:""}}],ipad_more_sections:[{id:763,title:"\u6211\u7684\u5BA2\u670D",uri:"bilibili://user_center/feedback",icon:"http://i0.hdslb.com/bfs/feed-admin/7801a6180fb67cf5f8ee05a66a4668e49fb38788.png",mng_resource:{icon_id:0,icon:""}},{id:764,title:"\u8BBE\u7F6E",uri:"bilibili://user_center/setting",icon:"http://i0.hdslb.com/bfs/feed-admin/34e8faea00b3dd78977266b58d77398b0ac9410b.png",mng_resource:{icon_id:0,icon:""}}]}),le=t=>({title:t.creator_hub,items:[{id:171,title:t.creator_hub,uri:"bilibili://uper/homevc",icon:"http://i0.hdslb.com/bfs/archive/d3aad2d07538d2d43805f1fa14a412d7a45cc861.png",need_login:1,global_red_dot:0,display:1,is_up_anchor:!0},{id:533,title:t.data_center,uri:"https://member.bilibili.com/york/data-center?navhide=1&from=profile",icon:"http://i0.hdslb.com/bfs/feed-admin/367204ba56004b1a78211ba27eefbf5b4cc53a35.png",need_login:1,global_red_dot:0,display:1},{id:707,title:t.host_center,uri:"https://live.bilibili.com/p/html/live-app-anchor-center/index.html?is_live_webview=1#/",icon:"http://i0.hdslb.com/bfs/feed-admin/48e17ccd0ce0cfc9c7826422d5e47ce98f064c2a.png",need_login:1,display:1},{id:2647,title:t.live_data,uri:"https://live.bilibili.com/p/html/live-app-data/index.html?source_tag=0&foreground=pink&is_live_webview=1&hybrid_set_header=2#/",icon:"https://i0.hdslb.com/bfs/legacy/0566b128c51d85b7ec545f318e1fd437d172dfea.png",display:1}],style:1,button:{text:t.upload,url:"bilibili://uper/user_center/archive_selection",icon:"http://i0.hdslb.com/bfs/archive/205f47675eaaca7912111e0e9b1ac94cb985901f.png",style:1},type:1,up_title:t.creator_hub});function B(){let t=De();return{status:1,type:2,vip_pay_type:0,due_date:90052704e5,tv_vip_status:1,tv_vip_pay_type:0,tv_due_date:90052704e5,role:15,theme_type:0,nickname_color:"#FB7299",avatar_subscript:1,avatar_subscript_url:"",avatar_icon:{icon_resource:{}},label:{path:"",text:"\u767E\u5E74\u5927\u4F1A\u5458",label_theme:"hundred_annual_vip",text_color:"#FFFFFF",bg_style:1,bg_color:"#FB7299",border_color:"",use_img_label:!0,image:t,img_label_uri_hans:"",img_label_uri_hant:"",img_label_uri_hans_static:t,img_label_uri_hant_static:t}}}function De(){let t=new Date,e=t.getMonth()+1,i=t.getDate();return`${e}/${i}`==="6/1"?"https://i0.hdslb.com/bfs/bangumi/kt/d2d09af98bd5aaead93493df9a20a73b474672f7.png":"https://i0.hdslb.com/bfs/vip/52f60c8bdae8d4440edbb96dad72916022adf126.png"}var ue=(t,e)=>{let{data:i}=t.state.message,r=j().startsWith("iPad");return T(i,r?ce(t.state.i18n):ae(t.state.i18n)),e()},pe=(t,e)=>{let{data:i}=t.state.message;return T(i,{account:void 0,event_list:void 0,preload:void 0,show:void 0,max_time:0,min_interval:31536e3,pull_interval:31536e3}),Array.isArray(i.list)&&T(i.list,{duration:0,begin_time:2524579200,end_time:2524665599,enable_pre_download:!1}),e()},fe=(t,e)=>{let{optimizeCdn:i,cdnHost:r}=t.argument,{data:o}=t.state.message;if(Array.isArray(o.items)){let s=["small_cover_v2","large_cover_single_v9","large_cover_v1"];o.items=o.items.filter(a=>a.banner_item||a.ad_info||a.card_goto!=="av"||!s.includes(a.card_type)?!1:(i&&(a.uri=L(a.uri,r)),!0))}return e()},me=(t,e)=>{let{optimizeCdn:i,cdnHost:r}=t.argument,{data:o}=t.state.message;if(Array.isArray(o.items)){let s=["vertical_ad_av","vertical_ad_live","vertical_ad_picture"];o.items=o.items.filter(a=>a.ad_info||!a.card_goto||s.includes(a.card_goto)?!1:(i&&(a.uri=L(a.uri,r)),a.story_cart_icon=void 0,a.free_flow_toast=void 0,a.image_infos=void 0,a.course_info=void 0,a.game_info=void 0,!0),[])}return e()},he=(t,e)=>{let{showCreatorHub:i}=t.argument,{data:r}=t.state.message,{i18n:o}=t.state;return T(r,de(o)),i&&r.sections_v2&&r.sections_v2.splice(1,0,le(o)),r.vip=B(),r.vip_type=2,r.answer=void 0,r.live_tip=void 0,r.vip_section=void 0,r.vip_section_v2=void 0,r.modular_vip_section=void 0,e()},be=(t,e)=>{let{data:i}=t.state.message;return i.vip=B(),e()},ge=(t,e)=>{let{data:i}=t.state.message;if(Array.isArray(i.card_list)){let r=["banner_v2","activity_card_v1"];i.card_list=i.card_list.filter(o=>!r.includes(o.card_type))}return e()},_e=(t,e)=>{let{data:i}=t.state.message;if(i.big_card_info=null,i.show_reserve_status=!1,i.reserve_info&&(i.reserve_info.show_reserve_status=!1),i.shopping_info&&(i.shopping_info.is_show=0),i.activity_banner_info&&H(i.activity_banner_info),i.function_card&&H(i.function_card),i.new_tab_info){let r=i.new_tab_info;if(Array.isArray(r.outer_list)&&(r.outer_list=r.outer_list.filter(o=>o.biz_id!==33)),Array.isArray(r.candidate_list)&&Array.isArray(r.v2_outer_list)){let o=[33,36,162,186];r.candidate_list=r.candidate_list.filter(s=>!o.includes(s.biz_id)),r.v2_outer_list.forEach(s=>{s.indices=s.indices.filter(a=>!o.includes(a))})}}return i.room_info.short_id===255&&(i.room_info.background_render_type=0,i.room_info.app_background="https://i0.hdslb.com/bfs/new_dyn/2dd8a4aa9fde3587b1a716957a07337013999324.png"),e()},ye=(t,e)=>{let{data:i}=t.state.message;return i.play_together_info=void 0,i.play_together_info_v2=void 0,i.function_card&&H(i.function_card),e()};function T(t,e){let i=Object.keys(e);for(let r of Array.isArray(t)?t:[t])for(let o of i)Object.hasOwn(r,o)&&(r[o]=e[o])}function H(t){Object.keys(t).forEach(e=>t[e]=null)}var l=new N({matchPath:ne});l.get("/show/tab/v2",F,ue);l.get(["/splash/list","/splash/show","/splash/event/list2"],pe);l.get("/feed/index",D,fe);l.get("/feed/index/story",D,me);l.get(["/account/mine","/account/mine/ipad"],D,F,he);l.get("/account/myinfo",be);l.get("/index/feed",ge);l.get("/index/getInfoByRoom",_e);l.get("/index/getInfoByUser",ye);var $=new U;$.use(J).use(oe).use(W).use(l.routes()).use(l.notFound());$.run();

```
</details>
- 处理 res/parsed/kokoryh/js/sparkle.bilibili.json.js · 更新成功
<details>
<summary>展开差异</summary>

```diff
--- 旧版
+++ 新版
@@ -1,26 +1,26 @@
-// Built at: 2026/12/6 20:24:25
-var xe = Object.defineProperty;
-var S = (t, e, r) => () => {
-  if (r) throw r[0];
+// Built at: 2026/12/18 22:12:03
+var we = Object.defineProperty;
+var O = (t, e, i) => () => {
+  if (i) throw i[0];
   try {
     return t && (e = t(t = 0)), e
-  } catch (i) {
-    throw r = [i], i
+  } catch (r) {
+    throw i = [r], r
   }
 };
-var O = (t, e) => {
-  for (var r in e) xe(t, r, {
-    get: e[r],
+var I = (t, e) => {
+  for (var i in e) we(t, i, {
+    get: e[i],
     enumerable: !0
   })
 };
-var X = {};
-O(X, {
-  default: () => Ae
+var K = {};
+I(K, {
+  default: () => Oe
 });
-var Ae, K = S(() => {
+var Oe, G = O(() => {
   "use strict";
-  Ae = {
+  Oe = {
     live: "\u76F4\u64AD",
     for_you: "\u63A8\u8350",
     trending: "\u70ED\u95E8",
@@ -49,13 +49,13 @@
     settings: "\u8BBE\u7F6E"
   }
 });
-var G = {};
-O(G, {
-  default: () => Me
+var Q = {};
+I(Q, {
+  default: () => Ie
 });
-var Me, Q = S(() => {
+var Ie, Y = O(() => {
   "use strict";
-  Me = {
+  Ie = {
     live: "\u76F4\u64AD",
     for_you: "\u63A8\u85A6",
     trending: "\u71B1\u9580",
@@ -84,11 +84,11 @@
     settings: "\u8A2D\u5B9A"
   }
 });
-var Y = {};
-O(Y, {
+var Z = {};
+I(Z, {
   default: () => Se
 });
-var Se, Z = S(() => {
+var Se, ee = O(() => {
   "use strict";
   Se = {
     live: "Live",
@@ -119,13 +119,13 @@
     settings: "Settings"
   }
 });
-var ee = {};
-O(ee, {
-  default: () => Oe
+var te = {};
+I(te, {
+  default: () => Ce
 });
-var Oe, te = S(() => {
+var Ce, ie = O(() => {
   "use strict";
-  Oe = {
+  Ce = {
     live: "\u30E9\u30A4\u30D6",
     for_you: "\u304A\u3059\u3059\u3081",
     trending: "\u6025\u4E0A\u6607",
@@ -154,12 +154,12 @@
     settings: "\u8A2D\u5B9A"
   }
 });
-var C = t => async (e, r) => {
-  let i = o => async () => {
-    let s = o === t.length ? r : t[o];
-    if (s) return await s(e, i(o + 1))
+var S = t => async (e, i) => {
+  let r = o => async () => {
+    let s = o === t.length ? i : t[o];
+    if (s) return await s(e, r(o + 1))
   };
-  return i(0)()
+  return r(0)()
 };
 
 function k(t) {
@@ -172,15 +172,21 @@
     JSON.stringify(t) : typeof t.toString == "function" && t.toString !== Object
     .prototype.toString ? t.toString() : JSON.stringify(t)
 }
-var j = (s => (s[s.DEBUG = 1] = "DEBUG", s[s.INFO = 2] = "INFO", s[s.WARN = 3] =
-    "WARN", s[s.ERROR = 4] = "ERROR", s[s.OFF = 5] = "OFF", s))(j || {}),
+
+function j() {
+  let t = "";
+  return typeof $environment < "u" && $environment["device-model"] ? t =
+    $environment["device-model"] : typeof $loon < "u" && (t = $loon), t
+}
+var q = (s => (s[s.DEBUG = 1] = "DEBUG", s[s.INFO = 2] = "INFO", s[s.WARN = 3] =
+    "WARN", s[s.ERROR = 4] = "ERROR", s[s.OFF = 5] = "OFF", s))(q || {}),
   d = class {
     static level = 4;
     static setLevel(e) {
-      this.level = Number(e) || j[e.toUpperCase()] || 4
+      this.level = Number(e) || q[e.toUpperCase()] || 4
     }
     static log(...e) {
-      console.log(e.map(r => z(r)).join(" "))
+      console.log(e.map(i => z(i)).join(" "))
     }
     static debug(...e) {
       this.level > 1 || this.log("[DEBUG]", ...e)
@@ -196,9 +202,9 @@
     }
   };
 var w = class extends Error {
-    constructor(r, i = `Process exited with code ${r}`) {
-      super(i);
-      this.code = r
+    constructor(i, r = `Process exited with code ${i}`) {
+      super(r);
+      this.code = i
     }
     code;
     name = "Exit";
@@ -206,18 +212,18 @@
       return `[${this.name}] ${this.message}`
     }
   },
-  P = class extends Error {
+  C = class extends Error {
     name = "Abort"
   };
 
-function q(t = 0) {
+function V(t = 0) {
   throw new w(t)
 }
 var A = class {
     static createInstance() {
       if (typeof $loon < "u") return new E;
       if (typeof $task < "u") throw new Error("QuantumultX is not supported");
-      return new I
+      return new P
     }
     request;
     response;
@@ -239,17 +245,17 @@
         $response : null)
     }
     getJSON(e) {
-      let r = this.getVal(e);
-      return r ? JSON.parse(r) : null
+      let i = this.getVal(e);
+      return i ? JSON.parse(i) : null
     }
-    setJSON(e, r) {
-      this.setVal(e, JSON.stringify(r))
+    setJSON(e, i) {
+      this.setVal(e, JSON.stringify(i))
     }
     exit() {
       $done({})
     }
     onerror(e) {
-      if (e instanceof P) {
+      if (e instanceof C) {
         this.state.type = "abort";
         return
       }
@@ -270,28 +276,28 @@
     toString() {
       let {
         method: e,
-        url: r
+        url: i
       } = this.request, {
-        status: i,
+        status: r,
         body: o
       } = this.response;
       return JSON.stringify({
         method: e,
-        url: r,
-        status: i,
+        url: i,
+        status: r,
         body: o
       })
     }
   },
-  I = class extends A {
+  P = class extends A {
     createRequest(e) {
       return Object.create(e, {
         bodyBytes: {
           get() {
             return this.body
           },
-          set(r) {
-            this.body = r
+          set(i) {
+            this.body = i
           }
         }
       })
@@ -302,8 +308,8 @@
           get() {
             return this.body
           },
-          set(r) {
-            this.body = r
+          set(i) {
+            this.body = i
           }
         }
       })
@@ -311,54 +317,54 @@
     setupArgument(e) {
       if (Object.assign(this.argument, e), typeof $argument == "string") try {
         Object.assign(this.argument, JSON.parse($argument))
-      } catch (r) {
-        d.log(r)
+      } catch (i) {
+        d.log(i)
       }
     }
     getVal(e) {
       return $persistentStore.read(e)
     }
-    setVal(e, r) {
-      $persistentStore.write(r, e)
+    setVal(e, i) {
+      $persistentStore.write(i, e)
     }
     fetch(e) {
       let {
-        method: r,
-        body: i,
+        method: i,
+        body: r,
         timeout: o = 5,
         ...s
       } = e;
       return new Promise((a, g) => {
-        $httpClient[r.toLowerCase()]({
+        $httpClient[i.toLowerCase()]({
           ...s,
-          body: i,
-          "binary-mode": k(i),
+          body: r,
+          "binary-mode": k(r),
           timeout: o
-        }, (m, y, _) => {
+        }, (m, _, y) => {
           if (m) return g(m);
           a(this.createResponse({
-            ...y,
-            body: _
+            ..._,
+            body: y
           }))
         })
       })
     }
-    notify(e = "", r = "", i = "", o = {}) {
+    notify(e = "", i = "", r = "", o = {}) {
       let {
         openUrl: s,
         clipboard: a,
         mediaUrl: g,
         dismiss: m,
-        sound: y = !0
-      } = o, _ = {
+        sound: _ = !0
+      } = o, y = {
         url: s,
         text: a,
         "media-url": g,
         "auto-dismiss": m,
-        sound: y
+        sound: _
       };
-      s ? _.action = "open-url" : a && (_.action = "clipboard"), $notification
-        .post(e, r, i, _)
+      s ? y.action = "open-url" : a && (y.action = "clipboard"), $notification
+        .post(e, i, r, y)
     }
     done(e) {
       $done({
@@ -371,23 +377,23 @@
       })
     }
   },
-  E = class extends I {
+  E = class extends P {
     createResponse(e) {
       return Object.create(e, {
         bodyBytes: {
           get() {
             return this.body
           },
-          set(r) {
-            this.body = r
+          set(i) {
+            this.body = i
           }
         },
         trailers: {
           get() {
             return this.h2_trailers
           },
-          set(r) {
-            this.h2_trailers = r
+          set(i) {
+            this.h2_trailers = i
           }
         }
       })
@@ -400,18 +406,18 @@
       return e.timeout = (e.timeout ?? 5) * 1e3, e.alpn = "h2", e.policy && (e
         .node = e.policy), super.fetch(e)
     }
-    notify(e = "", r = "", i = "", o = {}) {
+    notify(e = "", i = "", r = "", o = {}) {
       let {
         openUrl: s,
         mediaUrl: a,
         clipboard: g,
         delay: m
-      } = o, y = {
+      } = o, _ = {
         openUrl: s,
         mediaUrl: a,
         clipboard: g
       };
-      $notification.post(e, r, i, y, m)
+      $notification.post(e, i, r, _, m)
     }
     abort() {
       $done()
@@ -424,32 +430,32 @@
   }
   run() {
     let e = A.createInstance();
-    C(this.middleware)(e).catch(r => e.onerror(r)).finally(() => e.end())
+    S(this.middleware)(e).catch(i => e.onerror(i)).finally(() => e.end())
   }
 };
-var V = (t, e) => e().then(() => {
+var J = (t, e) => e().then(() => {
   t.state.type = "response"
 });
-var J = async (t, e) => {
+var W = async (t, e) => {
   t.state.message = JSON.parse(t.response.body), await e(), t.response
     .body = JSON.stringify(t.state.message)
 };
-var W = (t, e) => (r, i) => (r.setupArgument(t), e?.switchKeys && e.switchKeys
+var X = (t, e) => (i, r) => (i.setupArgument(t), e?.switchKeys && e.switchKeys
   .forEach(o => {
-    r.argument[o] = !!(r.argument[o] && r.argument[o] !== "#")
-  }), d.setLevel(String(r.argument.logLevel)), d.debug("[Argument]", r
-    .argument), i());
+    i.argument[o] = !!(i.argument[o] && i.argument[o] !== "#")
+  }), d.setLevel(String(i.argument.logLevel)), d.debug("[Argument]", i
+    .argument), r());
 
 function re(t) {
   let e = {
-    "zh-Hans_CN": () => Promise.resolve().then(() => (K(), X)),
-    "zh-Hant_HK": () => Promise.resolve().then(() => (Q(), G)),
-    en: () => Promise.resolve().then(() => (Z(), Y)),
-    ja: () => Promise.resolve().then(() => (te(), ee))
+    "zh-Hans_CN": () => Promise.resolve().then(() => (G(), K)),
+    "zh-Hant_HK": () => Promise.resolve().then(() => (Y(), Q)),
+    en: () => Promise.resolve().then(() => (ee(), Z)),
+    ja: () => Promise.resolve().then(() => (ie(), te))
   };
-  return (e[t] || e["zh-Hans_CN"])().then(r => r.default)
+  return (e[t] || e["zh-Hans_CN"])().then(i => i.default)
 }
-var N = W({
+var D = X({
     showCreatorHub: !1,
     optimizeCdn: !1,
     cdnHost: ""
@@ -457,80 +463,80 @@
     switchKeys: ["optimizeCdn"]
   }),
   F = async (t, e) => {
-    let r = t.url.searchParams.get("s_locale") || "";
-    return t.state.i18n = await re(r), e()
-  }, ie = (t, e) => (t.response.headers["bili-status-code"] !== "0" && q(),
+    let i = t.url.searchParams.get("s_locale") || "";
+    return t.state.i18n = await re(i), e()
+  }, oe = (t, e) => (t.response.headers["bili-status-code"] !== "0" && V(),
   e());
 var M = class {
   path;
   methods;
   stack;
-  constructor(e, r, i) {
-    this.path = e, this.methods = r, this.stack = i
+  constructor(e, i, r) {
+    this.path = e, this.methods = i, this.stack = r
   }
 };
-var Ce = (t, e) => e.path === t.path;
-var oe = (t, e) => e.path.endsWith(t.path),
-  T = class {
+var Pe = (t, e) => e.path === t.path;
+var ne = (t, e) => e.path.endsWith(t.path),
+  N = class {
     stack = [];
     matchPath;
     constructor(e = {}) {
-      this.matchPath = e.matchPath || Ce
+      this.matchPath = e.matchPath || Pe
     }
     use(...e) {
       return this.register("", [], e)
     }
-    get(e, ...r) {
-      return this.register(e, ["GET"], r)
+    get(e, ...i) {
+      return this.register(e, ["GET"], i)
     }
-    post(e, ...r) {
-      return this.register(e, ["POST"], r)
+    post(e, ...i) {
+      return this.register(e, ["POST"], i)
     }
     routes() {
-      return (e, r) => {
-        let i = this.match(e);
-        if (!i.route) return r();
+      return (e, i) => {
+        let r = this.match(e);
+        if (!r.route) return i();
         e.state.route = !0;
-        let o = i.pathAndMethod.flatMap(s => s.stack);
-        return C(o)(e, r)
+        let o = r.pathAndMethod.flatMap(s => s.stack);
+        return S(o)(e, i)
       }
     }
     notFound() {
-      return (e, r) => r().then(() => {
+      return (e, i) => i().then(() => {
         if (!e.state.route) throw new Error("Unexpected request")
       })
     }
     match(e) {
-      let r = {
+      let i = {
         path: [],
         pathAndMethod: [],
         route: !1
       };
-      for (let i of this.stack)(i.path === "" || this.matchPath(i, e)) && (r
-        .path.push(i), (i.methods.length === 0 || i.methods.includes(e
-          .method)) && (r.pathAndMethod.push(i), i.methods.length > 0 && (r
+      for (let r of this.stack)(r.path === "" || this.matchPath(r, e)) && (i
+        .path.push(r), (r.methods.length === 0 || r.methods.includes(e
+          .method)) && (i.pathAndMethod.push(r), r.methods.length > 0 && (i
           .route = !0)));
-      return r
+      return i
     }
-    register(e, r, i) {
+    register(e, i, r) {
       if (Array.isArray(e))
-        for (let o of e) this.stack.push(new M(o, r, i));
-      else this.stack.push(new M(e, r, i));
+        for (let o of e) this.stack.push(new M(o, i, r));
+      else this.stack.push(new M(e, i, r));
       return this
     }
   };
-var ne;
+var se;
 
-function H(t, e) {
-  return ne ??= Pe(), ne.optimizeMediaUri(t, e ||
+function L(t, e) {
+  return se ??= Ue(), se.optimizeMediaUri(t, e ||
     "upos-sz-mirrorcos.bilivideo.com")
 }
 
-function Pe() {
+function Ue() {
   let t = ["upos-sz-mirror14b.bilivideo.com"],
     e = [".mountaintoys.cn"],
-    r = ["mcdn", "302ppio", "bcache"],
-    i =
+    i = ["mcdn", "302ppio", "bcache"],
+    r =
     /^https?:\/\/(?:upos-\w+-(?!302)[^/]+|(?:upos|proxy)-tf-[^/]+)\.(?:bilivideo|akamaized)\.(?:com|net)\/upgcxcode/,
     o =
     /^https?:\/\/(?:(?:\d{1,3}\.){3}\d{1,3}|[^/]+\.mcdn\.bilivideo\.(?:cn|com|net))(?::\d{1,5})?\/v\d\/resource/,
@@ -549,7 +555,7 @@
       h = n.href;
     if (u.startsWith("/upgcxcode/")) {
       let f = n.searchParams.get("os") || "";
-      return t.includes(c) || r.includes(f) ? "PCDN" : i.test(h) ? c.includes(
+      return t.includes(c) || i.includes(f) ? "PCDN" : r.test(h) ? c.includes(
         "mirror") ? "MIRROR" : "OS" : "PCDN"
     }
     return o.test(h) ? "MCDN" : e.some(f => c.endsWith(f)) && u.startsWith(
@@ -562,14 +568,14 @@
     return n.protocol = "http:", n.port = "", n.host = c, n.href
   }
 
-  function y(n) {
+  function _(n) {
     let c = new URL("http://proxy-tf-all-ws.bilivideo.com/");
     return c.searchParams.set("url", n.href), c.href
   }
 
-  function _(n, c, u) {
+  function y(n, c, u) {
     return c === "PCDN" || c === "MIRROR" && s.test(n.hostname) ? m(n, u) :
-      c === "MCDN" ? y(n) : n.href
+      c === "MCDN" ? _(n) : n.href
   }
 
   function x(n, c) {
@@ -579,7 +585,7 @@
         let v = new URL(b),
           p = g(v);
         return {
-          url: _(v, p, c),
+          url: y(v, p, c),
           priority: a[p]
         }
       }).sort((b, v) => b.priority - v.priority).map(({
@@ -588,7 +594,7 @@
     u ? (n.base_url = f, n.backup_url = R) : (n.baseUrl = f, n.backupUrl = R)
   }
 
-  function ye(n) {
+  function ve(n) {
     let c = n.searchParams.get("player_preload");
     if (!c) return null;
     try {
@@ -598,10 +604,10 @@
     }
   }
 
-  function _e(n, c) {
+  function xe(n, c) {
     if (!n?.startsWith("bilibili:")) return n;
     let u = new URL(n),
-      h = ye(u);
+      h = ve(u);
     if (!h?.dash) return n;
     let {
       video: f,
@@ -612,15 +618,15 @@
     return Array.isArray(f) && f.forEach(p => x(p, c)), Array.isArray(R) && R
       .forEach(p => x(p, c)), Array.isArray(b?.audio) && b.audio.forEach(p => x(
         p, c)), v && Object.values(v).forEach(p => {
-        Array.isArray(p?.video) && p.video.forEach(ve => x(ve, c))
+        Array.isArray(p?.video) && p.video.forEach(Re => x(Re, c))
       }), u.searchParams.set("player_preload", JSON.stringify(h)), u.href
   }
   return {
-    optimizeMediaUri: _e,
+    optimizeMediaUri: xe,
     optimizeMediaResource: x
   }
 }
-var se = t => ({
+var ae = t => ({
     tab: [{
       pos: 1,
       id: 731,
@@ -687,7 +693,74 @@
       icon_selected: "http://i0.hdslb.com/bfs/archive/a54a8009116cb896e64ef14dcf50e5cade401e00.png"
     }]
   }),
-  ae = t => ({
+  ce = t => ({
+    tab: [{
+      pos: 1,
+      id: 4175,
+      name: t.live,
+      tab_id: "\u76F4\u64ADtab",
+      uri: "bilibili://live/home"
+    }, {
+      pos: 2,
+      id: 4176,
+      name: t.for_you,
+      tab_id: "\u63A8\u8350tab",
+      uri: "bilibili://pegasus/promo",
+      default_selected: 1
+    }, {
+      pos: 3,
+      id: 4177,
+      name: t.trending,
+      tab_id: "hottopic",
+      uri: "bilibili://pegasus/hottopic"
+    }, {
+      pos: 4,
+      id: 4178,
+      name: "\u756A\u5267",
+      tab_id: "bangumi",
+      uri: "bilibili://pgc/home"
+    }, {
+      pos: 5,
+      id: 4179,
+      name: t.film,
+      tab_id: "bilibili://pgc/cinema-tab",
+      uri: "bilibili://pgc/cinema"
+    }],
+    bottom: [{
+      pos: 1,
+      id: 4180,
+      name: t.home,
+      tab_id: "home",
+      uri: "bilibili://main/home/",
+      icon: "http://i0.hdslb.com/bfs/archive/1ab5459ccb18c7a996315327257375be3da19886.png",
+      icon_selected: "http://i0.hdslb.com/bfs/archive/d6a45f06684562dd9cb6914007658c0cdb17bbff.png"
+    }, {
+      pos: 2,
+      id: 4181,
+      name: "\u5206\u533A",
+      tab_id: "region",
+      uri: "bilibili://pegasus/channel/",
+      icon: "http://i0.hdslb.com/bfs/archive/b4f621f268c1f9eda501805135f132aa9498b0ba.png",
+      icon_selected: "http://i0.hdslb.com/bfs/archive/94539249e59621214f7dc1226cf38a2b8fe4c64f.png"
+    }, {
+      pos: 3,
+      id: 4182,
+      name: t.following,
+      tab_id: "dynamic",
+      uri: "bilibili://following/home/",
+      icon: "http://i0.hdslb.com/bfs/archive/0f15d5f5be25af29eec6f002561d5000a77cc914.png",
+      icon_selected: "http://i0.hdslb.com/bfs/archive/1d37925562cd3e7d2e5f0868f966b5b9a8b86cde.png"
+    }, {
+      pos: 4,
+      id: 4183,
+      name: t.me,
+      tab_id: "\u6211\u7684Bottom",
+      uri: "bilibili://ipad_user_center/",
+      icon: "http://i0.hdslb.com/bfs/archive/4b0b2c49ffeb4f0c2e6a4cceebeef0aab1c53fe1.png",
+      icon_selected: "http://i0.hdslb.com/bfs/archive/a54a8009116cb896e64ef14dcf50e5cade401e00.png"
+    }]
+  }),
+  de = t => ({
     sections_v2: [{
       items: [{
         id: 396,
@@ -850,7 +923,7 @@
       }
     }]
   }),
-  ce = t => ({
+  le = t => ({
     title: t.creator_hub,
     items: [{
       id: 171,
@@ -894,8 +967,8 @@
     up_title: t.creator_hub
   });
 
-function L() {
-  let t = Ie();
+function B() {
+  let t = De();
   return {
     status: 1,
     type: 2,
@@ -930,25 +1003,25 @@
   }
 }
 
-function Ie() {
+function De() {
   let t = new Date,
     e = t.getMonth() + 1,
-    r = t.getDate();
-  return `${e}/${r}` === "6/1" ?
+    i = t.getDate();
+  return `${e}/${i}` === "6/1" ?
     "https://i0.hdslb.com/bfs/bangumi/kt/d2d09af98bd5aaead93493df9a20a73b474672f7.png" :
     "https://i0.hdslb.com/bfs/vip/52f60c8bdae8d4440edbb96dad72916022adf126.png"
 }
-var de = (t, e) => {
+var ue = (t, e) => {
     let {
-      data: r
-    } = t.state.message;
-    return D(r, se(t.state.i18n)), e()
+      data: i
+    } = t.state.message, r = j().startsWith("iPad");
+    return T(i, r ? ce(t.state.i18n) : ae(t.state.i18n)), e()
   },
-  le = (t, e) => {
+  pe = (t, e) => {
     let {
-      data: r
+      data: i
     } = t.state.message;
-    return D(r, {
+    return T(i, {
       account: void 0,
       event_list: void 0,
       preload: void 0,
@@ -956,127 +1029,127 @@
       max_time: 0,
       min_interval: 31536e3,
       pull_interval: 31536e3
-    }), Array.isArray(r.list) && D(r.list, {
+    }), Array.isArray(i.list) && T(i.list, {
       duration: 0,
       begin_time: 2524579200,
       end_time: 2524665599,
       enable_pre_download: !1
     }), e()
   },
-  ue = (t, e) => {
+  fe = (t, e) => {
     let {
-      optimizeCdn: r,
-      cdnHost: i
+      optimizeCdn: i,
+      cdnHost: r
     } = t.argument, {
       data: o
     } = t.state.message;
     if (Array.isArray(o.items)) {
       let s = ["small_cover_v2", "large_cover_single_v9", "large_cover_v1"];
       o.items = o.items.filter(a => a.banner_item || a.ad_info || a
-        .card_goto !== "av" || !s.includes(a.card_type) ? !1 : (r && (a.uri =
-          H(a.uri, i)), !0))
+        .card_goto !== "av" || !s.includes(a.card_type) ? !1 : (i && (a.uri =
+          L(a.uri, r)), !0))
     }
     return e()
   },
-  pe = (t, e) => {
+  me = (t, e) => {
     let {
-      optimizeCdn: r,
-      cdnHost: i
+      optimizeCdn: i,
+      cdnHost: r
     } = t.argument, {
       data: o
     } = t.state.message;
     if (Array.isArray(o.items)) {
       let s = ["vertical_ad_av", "vertical_ad_live", "vertical_ad_picture"];
       o.items = o.items.filter(a => a.ad_info || !a.card_goto || s.includes(a
-        .card_goto) ? !1 : (r && (a.uri = H(a.uri, i)), a.story_cart_icon =
+        .card_goto) ? !1 : (i && (a.uri = L(a.uri, r)), a.story_cart_icon =
         void 0, a.free_flow_toast = void 0, a.image_infos = void 0, a
         .course_info = void 0, a.game_info = void 0, !0), [])
     }
     return e()
   },
-  fe = (t, e) => {
+  he = (t, e) => {
     let {
-      showCreatorHub: r
+      showCreatorHub: i
     } = t.argument, {
-      data: i
+      data: r
     } = t.state.message, {
       i18n: o
     } = t.state;
-    return D(i, ae(o)), r && i.sections_v2 && i.sections_v2.splice(1, 0, ce(o)),
-      i.vip = L(), i.vip_type = 2, i.answer = void 0, i.live_tip = void 0, i
-      .vip_section = void 0, i.vip_section_v2 = void 0, i.modular_vip_section =
+    return T(r, de(o)), i && r.sections_v2 && r.sections_v2.splice(1, 0, le(o)),
+      r.vip = B(), r.vip_type = 2, r.answer = void 0, r.live_tip = void 0, r
+      .vip_section = void 0, r.vip_section_v2 = void 0, r.modular_vip_section =
       void 0, e()
   },
-  me = (t, e) => {
+  be = (t, e) => {
     let {
-      data: r
+      data: i
     } = t.state.message;
-    return r.vip = L(), e()
+    return i.vip = B(), e()
   },
-  he = (t, e) => {
+  ge = (t, e) => {
     let {
-      data: r
+      data: i
     } = t.state.message;
-    if (Array.isArray(r.card_list)) {
-      let i = ["banner_v2", "activity_card_v1"];
-      r.card_list = r.card_list.filter(o => !i.includes(o.card_type))
+    if (Array.isArray(i.card_list)) {
+      let r = ["banner_v2", "activity_card_v1"];
+      i.card_list = i.card_list.filter(o => !r.includes(o.card_type))
     }
     return e()
   },
-  be = (t, e) => {
+  _e = (t, e) => {
     let {
-      data: r
+      data: i
     } = t.state.message;
-    if (r.big_card_info = null, r.show_reserve_status = !1, r.reserve_info && (r
-        .reserve_info.show_reserve_status = !1), r.shopping_info && (r
-        .shopping_info.is_show = 0), r.activity_banner_info && $(r
-        .activity_banner_info), r.function_card && $(r.function_card), r
+    if (i.big_card_info = null, i.show_reserve_status = !1, i.reserve_info && (i
+        .reserve_info.show_reserve_status = !1), i.shopping_info && (i
+        .shopping_info.is_show = 0), i.activity_banner_info && H(i
+        .activity_banner_info), i.function_card && H(i.function_card), i
       .new_tab_info) {
-      let i = r.new_tab_info;
-      if (Array.isArray(i.outer_list) && (i.outer_list = i.outer_list.filter(
-          o => o.biz_id !== 33)), Array.isArray(i.candidate_list) && Array
-        .isArray(i.v2_outer_list)) {
+      let r = i.new_tab_info;
+      if (Array.isArray(r.outer_list) && (r.outer_list = r.outer_list.filter(
+          o => o.biz_id !== 33)), Array.isArray(r.candidate_list) && Array
+        .isArray(r.v2_outer_list)) {
         let o = [33, 36, 162, 186];
-        i.candidate_list = i.candidate_list.filter(s => !o.includes(s.biz_id)),
-          i.v2_outer_list.forEach(s => {
+        r.candidate_list = r.candidate_list.filter(s => !o.includes(s.biz_id)),
+          r.v2_outer_list.forEach(s => {
             s.indices = s.indices.filter(a => !o.includes(a))
           })
       }
     }
-    return r.room_info.short_id === 255 && (r.room_info.background_render_type =
-      0, r.room_info.app_background =
+    return i.room_info.short_id === 255 && (i.room_info.background_render_type =
+      0, i.room_info.app_background =
       "https://i0.hdslb.com/bfs/new_dyn/2dd8a4aa9fde3587b1a716957a07337013999324.png"
       ), e()
   },
-  ge = (t, e) => {
+  ye = (t, e) => {
     let {
-      data: r
+      data: i
     } = t.state.message;
-    return r.play_together_info = void 0, r.play_together_info_v2 = void 0, r
-      .function_card && $(r.function_card), e()
+    return i.play_together_info = void 0, i.play_together_info_v2 = void 0, i
+      .function_card && H(i.function_card), e()
   };
 
-function D(t, e) {
-  let r = Object.keys(e);
-  for (let i of Array.isArray(t) ? t : [t])
-    for (let o of r) Object.hasOwn(i, o) && (i[o] = e[o])
+function T(t, e) {
+  let i = Object.keys(e);
+  for (let r of Array.isArray(t) ? t : [t])
+    for (let o of i) Object.hasOwn(r, o) && (r[o] = e[o])
 }
 
-function $(t) {
+function H(t) {
   Object.keys(t).forEach(e => t[e] = null)
 }
-var l = new T({
-  matchPath: oe
+var l = new N({
+  matchPath: ne
 });
-l.get("/show/tab/v2", F, de);
-l.get(["/splash/list", "/splash/show", "/splash/event/list2"], le);
-l.get("/feed/index", N, ue);
-l.get("/feed/index/story", N, pe);
-l.get(["/account/mine", "/account/mine/ipad"], N, F, fe);
-l.get("/account/myinfo", me);
-l.get("/index/feed", he);
-l.get("/index/getInfoByRoom", be);
-l.get("/index/getInfoByUser", ge);
-var B = new U;
-B.use(V).use(ie).use(J).use(l.routes()).use(l.notFound());
-B.run();
+l.get("/show/tab/v2", F, ue);
+l.get(["/splash/list", "/splash/show", "/splash/event/list2"], pe);
+l.get("/feed/index", D, fe);
+l.get("/feed/index/story", D, me);
+l.get(["/account/mine", "/account/mine/ipad"], D, F, he);
+l.get("/account/myinfo", be);
+l.get("/index/feed", ge);
+l.get("/index/getInfoByRoom", _e);
+l.get("/index/getInfoByUser", ye);
+var $ = new U;
+$.use(J).use(oe).use(W).use(l.routes()).use(l.notFound());
+$.run();

```
</details>

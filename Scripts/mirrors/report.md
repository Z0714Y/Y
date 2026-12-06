## 更新

- Scripts/mirrors/RuCu6/bilibili.lpx · 更新成功 · +8 / -6

<details>
<summary>展开差异（+8 / -6）</summary>

```diff
@@ -2,21 +2,22 @@
 #!desc=没有广告的哔哩哔哩更值得干杯。
 #!author=RuCu6[https://github.com/RuCu6], kokoryh[https://github.com/kokoryh], 可莉🅥[https://gitlab.com/lodepuly/vpn_tool]
 #!icon=https://rucu6.pages.dev/Icons/app/bilibili.png
+#!date=2026-12-05 20:50
-#!date=2026-12-01 05:56
 #!loon_version=3.5.1(978)
 
 [Argument]
+optimizeCdn=switch, false, true, tag=开启「CDN」优化（BETA）, desc=true:开启 false:关闭
-displayUpList=select, "show", "hide", "auto", tag=配置「最常访问」, desc=show:始终显示 hide:始终隐藏 auto:仅当列表中存在直播状态时显示
 optimizeRequest=switch, true, false, tag=开启「评论区」加载优化, desc=true:开启 false:关闭
 purifyComment=switch, true, false, tag=过滤「评论区」置顶广告, desc=true:开启 false:关闭
 sponsorBlock=switch, true, false, tag=过滤「视频内」插播广告, desc=true:开启 false:关闭
+sponsorBlockHost=input, "bsb.prts.cc", tag=配置「空降助手」域名, desc=脚本拉取空降片段的域名，改域名须同步修改下方规则
+cdnHost=select, "upos-sz-mirrorcos.bilivideo.com", "upos-sz-mirrorali.bilivideo.com", "upos-sz-mirrorcosov.bilivideo.com", "upos-sz-mirroraliov.bilivideo.com", tag=配置「自定义CDN」, desc=cos:腾讯云 ali:阿里云 cosov:腾讯云海外 aliov:阿里云海外
+displayUpList=select, "show", "hide", "auto", tag=配置「最常访问」, desc=show:始终显示 hide:始终隐藏 auto:仅当列表中存在直播状态时显示
-optimizeCdn=switch, false, true, tag=开启「CDN」优化（BETA）, desc=true:开启 false:关闭
-cdnHost=select, "upos-sz-mirrorcos.bilivideo.com", "upos-sz-mirrorali.bilivideo.com", tag=配置「自定义CDN」, desc=cos:腾讯云 ali:阿里云
 logLevel=select, "error", "warn", "info", "debug", "off", tag=配置「日志等级」, desc=日志等级
 
 [Rule]
 # 空降助手
+DOMAIN, bsb.prts.cc, PROXY
-DOMAIN, bsbsb.top, PROXY
 
 # P2P端口
 DEST-PORT,4480,REJECT-NO-DROP
@@ -113,9 +114,10 @@
 response if ${url} ~= /^https:\/\/manga\.bilibili\.com\/twirp\/comic\.v1\.(?:Comic\/AppInit|Home\/HomeFeed)\?/i then response.json.jq(".data as $data | .data[(\"activity_tab\", \"flash\", \"operate\") | select($data[.])]=null | if .data.feeds then .data.feeds |= map(select(.type | IN(15, 30) | not)) end")
 
 [Script]
+request if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.view(unite)?\.v1\.View\/ViewProgress|community\.service\.dm\.v1\.DM\/DmSegMobile)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/request.js", {${sponsorBlockHost}, ${logLevel}}) with enable=${sponsorBlock}, tag="bilibili_airborne", requires_body=true, binary_body_mode=true
-request if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.view(unite)?\.v1\.View\/ViewProgress|community\.service\.dm\.v1\.DM\/DmSegMobile)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/request.js", {${logLevel}}) with enable=${sponsorBlock}, tag="bilibili_airborne", requires_body=true, binary_body_mode=true
 request if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.viewunite\.v1\.View\/View|main\.community\.reply\.v1\.Reply\/MainList)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/request.js", {${purifyComment}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with enable=${optimizeRequest}, tag="bilibili_request", requires_body=true, binary_body_mode=true
 response if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.(?:dynamic\.v2\.Dynamic\/DynAll|playerunite\.v1\.Player\/PlayViewUnite|playurl\.v1\.PlayURL\/PlayView|show\.v1\.Popular\/Index|view(unite)?\.v1\.View\/(?:AIRelateAsync|RelatesFeed|View|ViewProgress))|community\.service\.dm\.v1\.DM\/DmView|main\.community\.reply\.v1\.Reply\/MainList|pgc\.gateway\.player\.v2\.PlayURL\/PlayView|polymer\.app\.search\.v1\.Search\/SearchAll)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/response.js", {${displayUpList}, ${purifyComment}, ${sponsorBlock}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with tag="bilibili_protobuf", requires_body=true, binary_body_mode=true
+response if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.app\.(?:dynamic\.v2\.Dynamic\/Dyn(?:AllPersonal|Video(?:Personal))|interface\.v1\.History\/CursorV2)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/response.js", {${cdnHost}, ${logLevel}}) with enable=${optimizeCdn}, tag="bilibili_cdn", requires_body=true, binary_body_mode=true
 
 # 以上为 Proto 处理, 以下为 JSON 处理
 
```
</details>
- Scripts/mirrors/kokoryh/bilibili.lpx · 更新成功 · +16 / -15

<details>
<summary>展开差异（+16 / -15）</summary>

```diff
@@ -1,25 +1,25 @@
 #!name=哔哩哔哩增强
 #!desc=拜托，没有广告的哔哩哔哩真的超酷的
+#!openUrl=https://github.com/kokoryh/Sparkle/blob/master/src/script/bilibili/README.md
-#!openUrl=https://apps.apple.com/app/id736536022
 #!homepage=https://github.com/kokoryh/Sparkle/blob/master/src/script/bilibili/README.md
 #!tag=Enhancement
 #!system=iOS,iPadOS
 #!system_version=15
 #!loon_version=3.5.1(992)
 #!icon=https://raw.githubusercontent.com/luestr/IconResource/main/App_icon/120px/Bilibili.png
+#!date=2026-12-05
-#!date=2026-11-30
 
 [Argument]
 displayUpList=select,"show","hide","auto",tag=[动态]中[最常访问]的显示方式,desc=show: 始终显示；hide: 始终隐藏；auto: 仅当列表中存在直播状态时显示
 purifyComment=switch,true,tag=[评论区]过滤置顶评论广告
 optimizeRequest=switch,true,tag=优化评论区加载
 sponsorBlock=switch,true,tag=空降助手
+sponsorBlockHost=input,"bsb.prts.cc",tag=空降助手域名,desc=Loon用户需手动配置空降助手域名规则
+optimizeCdn=switch,false,tag=优化CDN
+cdnHost=select,"upos-sz-mirrorcos.bilivideo.com","upos-sz-mirrorali.bilivideo.com","upos-sz-mirrorcosov.bilivideo.com","upos-sz-mirroraliov.bilivideo.com",tag=自定义CDN,desc=cos: 腾讯云；ali: 阿里云；ov: 海外
-optimizeCdn=switch,false,tag=优化CDN (BETA)
-cdnHost=select,"upos-sz-mirrorcos.bilivideo.com","upos-sz-mirrorali.bilivideo.com",tag=自定义CDN
 logLevel=select,"error","warn","info","debug","off",tag=日志等级
 
 [Rule]
-DOMAIN,bsbsb.top,PROXY
 DOMAIN,dns.google,REJECT
 DOMAIN,api.biliapi.com,REJECT
 DOMAIN,app.biliapi.com,REJECT
@@ -35,14 +35,14 @@
 request if ${url} ~= /^https:\/\/line3-h5-mobile-api\.biligame\.com\/game\/live\/large_card_material\?/ then reject_dict(200)
 
 response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/splash\/list\?/ then response.body.mock("json", `{"code":0,"message":"OK","ttl":1,"data":{"max_time":0,"min_interval":31536000,"pull_interval":31536000,"keep_ids":[],"show":[],"list":[{}],"splash_request_id":""}}`, 200)
+response if ${url} ~= /^https:\/\/ap[ip]\.bilibili\.com\/x\/(?:resource\/(?:top\/activity|patch\/tab(?:\/v2)?)|v2\/search\/square|vip\/ads\/materials)\?/ then response.body.mock("json", `{"code":-404,"message":"-404","ttl":1,"data":null}`, 200)
-response if ${url} ~= /^https:\/\/ap[ip]\.bilibili\.com\/x\/(resource\/(top\/activity|patch\/tab(\/v2)?)|v2\/search\/square|vip\/ads\/materials)\?/ then response.body.mock("json", `{"code":-404,"message":"-404","ttl":1,"data":null}`, 200)
 response if ${url} ~= /^https:\/\/api\.bilibili\.com\/pgc\/activity\/deliver\/material\/receive\?/ then response.body.mock("json", `{"code":0,"data":{"closeType":"close_win","container":[],"showTime":""},"message":"success"}`, 200)
 
 response if ${url} == "https://grpc.biliapi.net/bilibili.app.interface.v1.Teenagers/ModeStatus" then response.body.mock("text", "AAAAABMKEQgCEgl0ZWVuYWdlcnMgAioA", 200, true) | response.header.set("grpc-status", "0")
 response if ${url} == "https://grpc.biliapi.net/bilibili.app.interface.v1.Search/DefaultWords" then response.body.mock("text", "AAAAACEaHeaQnOe0ouinhumikeOAgeeVquWJp+aIlnVw5Li7KAE=", 200, true) | response.header.set("grpc-status", "0")
+response if ${url} ~= /^https:\/\/grpc\.biliapi\.net\/bilibili\.app\.(?:view\.v1\.View\/TFInfo|viewunite\.v1\.View\/(?:PlayPause|ViewEndPage))$/ then response.body.mock("text", "AAAAAAA=", 200, true) | response.header.set("grpc-status", "0")
-response if ${url} ~= /^https:\/\/grpc\.biliapi\.net\/bilibili\.app\.(view\.v1\.View\/TFInfo|viewunite\.v1\.View\/(PlayPause|ViewEndPage))$/ then response.body.mock("text", "AAAAAAA=", 200, true) | response.header.set("grpc-status", "0")
 
+response if ${url} ~= /^http:\/\/[^?]+\/resolve\?host=(?:ap[ip]\.bilibili\.com|grpc\.biliapi\.net|api\.live\.bilibili\.com)/ then response.json.jq(`.dns[]? |= (.ips = [] | .ttl = 86400)`)
-response if ${url} ~= /^http:\/\/[^?]+\/resolve\?host=(ap[ip]\.bilibili\.com|grpc\.biliapi\.net|api\.live\.bilibili\.com)/ then response.json.jq(`.dns[]? |= (.ips = [] | .ttl = 86400)`)
 response if ${url} ~= /^https:\/\/api\.live\.bilibili\.com\/xlive\/open-interface\/v2\/tracker\/conf\?/ then response.json.jq(`.data.domains = ["wss://tracker.chat.bilibili.com"]`)
 response if ${url} ~= /^https:\/\/api\.bilibili\.com\/x\/pd-proxy\/tracker\?/ then response.json.jq(`.data[][]? = "stun.chat.bilibili.com:3478"`)
 response if ${url} ~= /^https:\/\/api\.bilibili\.com\/pgc\/view\/v2\/app\/season\?/ then response.json.jq(`del(.data.payment)`)
@@ -51,17 +51,18 @@
 response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/resource\/show\/skin\?/ then response.json.delete("data.common_equip")
 
 response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/resource\/show\/tab\/v2\?/ then response.json.jq_file("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/jq/bilibili.tab.jq")
+response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/splash\/(?:show|event\/list2)\?/ then response.json.jq(`.data |= with_entries(if .key | IN("show", "event_list") then .value = [] else . end)`)
+response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/account\/mine(?:\/ipad)?\?/ then response.json.jq_file("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/jq/bilibili.mine.jq")
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/splash\/(show|event\/list2)\?/ then response.json.jq(`.data |= with_entries(if .key | IN("show", "event_list") then .value = [] else . end)`)
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/account\/mine(\/ipad)?\?/ then response.json.jq_file("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/jq/bilibili.mine.jq")
 response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/account\/myinfo\?/ then response.json.jq(`.data.vip |= if . != null and .status == 0 then . + { status: 1, type: 2, due_date: 9005270400000, role: 15 } else . end`)
 
 [Script]
+request if ${url} ~= /^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:app\.viewunite\.v1\.View\/View|main\.community\.reply\.v1\.Reply\/MainList)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js", {${purifyComment}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, binary_body_mode=true, timeout=10, enable=${optimizeRequest}, tag="bilibili.request"
+request if ${url} ~= /^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:community\.service\.dm\.v1\.DM\/DmSegMobile|app\.view(?:unite)?\.v1\.View\/ViewProgress)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js", {${sponsorBlockHost}, ${logLevel}}) with requires_body=true, binary_body_mode=true, timeout=10, enable=${sponsorBlock}, tag="bilibili.airborne"
+response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/feed\/index(?:\/story)?\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js", {${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, tag="bilibili.json"
+response if ${url} ~= /^https:\/\/api\.live\.bilibili\.com\/xlive\/(?:app-interface\/v2\/index\/feed|app-room\/v1\/index\/getInfoBy(?:Room|User))\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js") with requires_body=true, tag="bilibili.live"
-request if ${url} ~= /^https:\/\/(grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(app\.viewunite\.v1\.View\/View|main\.community\.reply\.v1\.Reply\/MainList)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js", {${purifyComment}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, binary_body_mode=true, timeout=10, enable=${optimizeRequest}, tag="bilibili.request"
-request if ${url} ~= /^https:\/\/(grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(community\.service\.dm\.v1\.DM\/DmSegMobile|app\.view(unite)?\.v1\.View\/ViewProgress)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js", {${logLevel}}) with requires_body=true, binary_body_mode=true, timeout=10, enable=${sponsorBlock}, tag="bilibili.airborne"
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/feed\/index(\/story)?\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js", {${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, tag="bilibili.json"
-response if ${url} ~= /^https:\/\/api\.live\.bilibili\.com\/xlive\/(app-interface\/v2\/index\/feed|app-room\/v1\/index\/getInfoBy(Room|User))\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js") with requires_body=true, tag="bilibili.live"
 response if ${url} ~= /^https:\/\/www\.bilibili\.com\/blackboard\/era\/[^?]+\.html\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/webpage.bilibili.js") with requires_body=true, tag="bilibili.webpage"
+response if ${url} ~= /^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:app\.(?:show\.v1\.Popular\/Index|dynamic\.v2\.Dynamic\/DynAll|view(?:unite)?\.v1\.View\/(?:View|ViewProgress|RelatesFeed|AIRelateAsync)|playurl\.v1\.PlayURL\/PlayView|playerunite\.v1\.Player\/PlayViewUnite)|polymer\.app\.search\.v1\.Search\/SearchAll|community\.service\.dm\.v1\.DM\/DmView|main\.community\.reply\.v1\.Reply\/MainList|pgc\.gateway\.player\.v2\.PlayURL\/PlayView)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.response.js", {${displayUpList}, ${purifyComment}, ${sponsorBlock}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, binary_body_mode=true, tag="bilibili.protobuf"
+response if ${url} ~= /^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.app\.(?:dynamic\.v2\.Dynamic\/Dyn(?:AllPersonal|Video(?:Personal))|interface\.v1\.History\/CursorV2)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.response.js", {${cdnHost}, ${logLevel}}) with requires_body=true, binary_body_mode=true, enable=${optimizeCdn}, tag="bilibili.cdn"
-response if ${url} ~= /^https:\/\/(grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(app\.(show\.v1\.Popular\/Index|dynamic\.v2\.Dynamic\/DynAll|view(unite)?\.v1\.View\/(View|ViewProgress|RelatesFeed|AIRelateAsync)|playurl\.v1\.PlayURL\/PlayView|playerunite\.v1\.Player\/PlayViewUnite)|polymer\.app\.search\.v1\.Search\/SearchAll|community\.service\.dm\.v1\.DM\/DmView|main\.community\.reply\.v1\.Reply\/MainList|pgc\.gateway\.player\.v2\.PlayURL\/PlayView)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.response.js", {${displayUpList}, ${purifyComment}, ${sponsorBlock}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, binary_body_mode=true, tag="bilibili.protobuf"
 
 [MitM]
 hostname = grpc.biliapi.net, app.bilibili.com, api.bilibili.com, api.live.bilibili.com, www.bilibili.com, line3-h5-mobile-api.biligame.com
```
</details>
- Scripts/mirrors/kokoryh/bilibili.sgmodule · 更新成功 · +8 / -7

<details>
<summary>展开差异（+8 / -7）</summary>

```diff
@@ -1,11 +1,11 @@
 #!name=哔哩哔哩增强
 #!desc=拜托，没有广告的哔哩哔哩真的超酷的
 #!category=Enhancement
+#!arguments=动态最常访问:auto,创作中心:0,过滤置顶评论广告:1,优化评论区加载:bilibili.request,空降助手:bilibili.airborne,空降助手域名:bsb.prts.cc,空降助手策略:DIRECT,优化CDN:bilibili.cdn,自定义CDN:upos-sz-mirrorcos.bilivideo.com,屏蔽P2P:DEST-PORT,日志等级:4
+#!arguments-desc=动态最常访问\n- auto: 仅当列表中存在直播状态时显示\n- show: 始终显示\n- hide: 始终隐藏\n\n创作中心\n- 0: 隐藏\n- 1: 显示\n\n过滤置顶评论广告\n- 0: 关闭\n- 1: 开启\n\n优化评论区加载: 默认开启，配置为"#"时关闭\n\n空降助手: 默认开启，配置为"#"时关闭\n\n空降助手策略: 默认直连，建议配置为代理策略\n\n优化CDN: 默认开启，配置为"#"时关闭\n海外用户请手动修改自定义CDN或者关闭优化CDN功能\nupos-sz-mirrorcos.bilivideo.com (腾讯云)\nupos-sz-mirrorali.bilivideo.com (阿里云)\nupos-sz-mirrorcosov.bilivideo.com (腾讯云海外)\nupos-sz-mirroraliov.bilivideo.com (阿里云海外)\n\n屏蔽P2P: 默认开启，配置为"#"时关闭\n\n日志等级\n- 1: DEBUG\n- 2: INFO\n- 3: WARN\n- 4: ERROR\n- 5: OFF
-#!arguments=动态最常访问:auto,创作中心:0,过滤置顶评论广告:1,优化评论区加载:bilibili.request,空降助手:bilibili.airborne,空降助手策略:DIRECT,优化CDN:0,自定义CDN:upos-sz-mirrorcos.bilivideo.com,屏蔽P2P:DEST-PORT,日志等级:4
-#!arguments-desc=动态最常访问\n- auto: 仅当列表中存在直播状态时显示\n- show: 始终显示\n- hide: 始终隐藏\n\n创作中心\n- 0: 隐藏\n- 1: 显示\n\n过滤置顶评论广告\n- 0: 关闭\n- 1: 开启\n\n优化评论区加载: 默认开启，配置为"#"时关闭\n\n空降助手: 默认开启，配置为"#"时关闭\n\n空降助手策略: 默认直连，建议配置为代理策略\n\n优化CDN (BETA): 默认关闭，配置为"1"时开启\nupos-sz-mirrorcos.bilivideo.com (腾讯云)\nupos-sz-mirrorali.bilivideo.com (阿里云)\nupos-sz-mirrorcosov.bilivideo.com (腾讯云海外)\nupos-sz-mirroraliov.bilivideo.com (阿里云海外)\n\n屏蔽P2P: 默认开启，配置为"#"时关闭\n\n日志等级\n- 1: DEBUG\n- 2: INFO\n- 3: WARN\n- 4: ERROR\n- 5: OFF
 
 [Rule]
+DOMAIN,{{{空降助手域名}}},{{{空降助手策略}}}
-DOMAIN,bsbsb.top,{{{空降助手策略}}}
 DOMAIN,dns.google,REJECT,pre-matching
 DOMAIN,api.biliapi.com,REJECT,pre-matching,extended-matching
 DOMAIN,app.biliapi.com,REJECT,pre-matching,extended-matching
@@ -34,13 +34,14 @@
 http-response-jq ^https:\/\/api\.bilibili\.com\/pgc\/page\/channel\? '.data.modules |= map(select(.type != "TIP") | if .type == "BANNER" then .module_data.items |= map(select(.url | startswith("https://www.bilibili.com/blackboard/era/") | not)) else . end)'
 
 [Script]
+{{{优化评论区加载}}} = type=http-request,pattern=^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:app\.viewunite\.v1\.View\/View|main\.community\.reply\.v1\.Reply\/MainList)$,argument="{"purifyComment":{{{过滤置顶评论广告}}},"optimizeCdn":"{{{优化CDN}}}","cdnHost":"{{{自定义CDN}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,binary-body-mode=1,max-size=-1,engine=webview,timeout=10,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js
+{{{空降助手}}} = type=http-request,pattern=^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:community\.service\.dm\.v1\.DM\/DmSegMobile|app\.view(?:unite)?\.v1\.View\/ViewProgress)$,argument="{"sponsorBlockHost":"{{{空降助手域名}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,binary-body-mode=1,max-size=-1,engine=webview,timeout=10,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js
-{{{优化评论区加载}}} = type=http-request,pattern=^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:app\.viewunite\.v1\.View\/View|main\.community\.reply\.v1\.Reply\/MainList)$,argument="{"purifyComment":{{{过滤置顶评论广告}}},"optimizeCdn":{{{优化CDN}}},"cdnHost":"{{{自定义CDN}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,binary-body-mode=1,max-size=-1,engine=webview,timeout=10,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js
-{{{空降助手}}} = type=http-request,pattern=^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:community\.service\.dm\.v1\.DM\/DmSegMobile|app\.view(?:unite)?\.v1\.View\/ViewProgress)$,argument="{"logLevel":"{{{日志等级}}}"}",requires-body=1,binary-body-mode=1,max-size=-1,engine=webview,timeout=10,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js
 bilibili.skin = type=http-response,pattern=^https:\/\/app\.bilibili\.com\/x\/resource\/show\/skin\?,requires-body=1,max-size=-1,engine=webview,script-path=https://raw.githubusercontent.com/kokoryh/Script/master/js/bili-suit-diy.js
+bilibili.json = type=http-response,pattern=^https:\/\/app\.bilibili\.com\/x\/(?:resource\/show\/tab\/v2|v2\/(?:splash\/(?:show|event\/list2)|feed\/index(?:\/story)?|account\/(?:mine(?:\/ipad)?|myinfo)))\?,argument="{"showCreatorHub":{{{创作中心}}},"optimizeCdn":"{{{优化CDN}}}","cdnHost":"{{{自定义CDN}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,max-size=-1,engine=webview,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js
-bilibili.json = type=http-response,pattern=^https:\/\/app\.bilibili\.com\/x\/(?:resource\/show\/tab\/v2|v2\/(?:splash\/(?:show|event\/list2)|feed\/index(?:\/story)?|account\/(?:mine(?:\/ipad)?|myinfo)))\?,argument="{"showCreatorHub":{{{创作中心}}},"optimizeCdn":{{{优化CDN}}},"cdnHost":"{{{自定义CDN}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,max-size=-1,engine=webview,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js
 bilibili.live = type=http-response,pattern=^https:\/\/api\.live\.bilibili\.com\/xlive\/(?:app-interface\/v2\/index\/feed|app-room\/v1\/index\/getInfoBy(?:Room|User))\?,requires-body=1,max-size=-1,engine=webview,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js
 bilibili.webpage = type=http-response,pattern=^https:\/\/www\.bilibili\.com\/blackboard\/era\/[^?]+\.html\?,requires-body=1,max-size=-1,engine=webview,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/webpage.bilibili.js
+bilibili.protobuf = type=http-response,pattern=^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:app\.(?:show\.v1\.Popular\/Index|dynamic\.v2\.Dynamic\/DynAll|view(?:unite)?\.v1\.View\/(?:View|ViewProgress|RelatesFeed|AIRelateAsync)|playurl\.v1\.PlayURL\/PlayView|playerunite\.v1\.Player\/PlayViewUnite)|polymer\.app\.search\.v1\.Search\/SearchAll|community\.service\.dm\.v1\.DM\/DmView|main\.community\.reply\.v1\.Reply\/MainList|pgc\.gateway\.player\.v2\.PlayURL\/PlayView)$,argument="{"displayUpList":"{{{动态最常访问}}}","purifyComment":{{{过滤置顶评论广告}}},"sponsorBlock":"{{{空降助手}}}","optimizeCdn":"{{{优化CDN}}}","cdnHost":"{{{自定义CDN}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,binary-body-mode=1,max-size=-1,engine=webview,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.response.js
+{{{优化CDN}}} = type=http-response,pattern=^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.app\.(?:dynamic\.v2\.Dynamic\/Dyn(?:AllPersonal|Video(?:Personal))|interface\.v1\.History\/CursorV2)$,argument="{"cdnHost":"{{{自定义CDN}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,binary-body-mode=1,max-size=-1,engine=webview,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.response.js
-bilibili.protobuf = type=http-response,pattern=^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:app\.(?:show\.v1\.Popular\/Index|dynamic\.v2\.Dynamic\/DynAll|view(?:unite)?\.v1\.View\/(?:View|ViewProgress|RelatesFeed|AIRelateAsync)|playurl\.v1\.PlayURL\/PlayView|playerunite\.v1\.Player\/PlayViewUnite)|polymer\.app\.search\.v1\.Search\/SearchAll|community\.service\.dm\.v1\.DM\/DmView|main\.community\.reply\.v1\.Reply\/MainList|pgc\.gateway\.player\.v2\.PlayURL\/PlayView)$,argument="{"displayUpList":"{{{动态最常访问}}}","purifyComment":{{{过滤置顶评论广告}}},"sponsorBlock":"{{{空降助手}}}","optimizeCdn":{{{优化CDN}}},"cdnHost":"{{{自定义CDN}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,binary-body-mode=1,max-size=-1,engine=webview,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.response.js
 
 [MITM]
 hostname = %APPEND% grpc.biliapi.net, app.bilibili.com, api.bilibili.com, api.live.bilibili.com, www.bilibili.com, line3-h5-mobile-api.biligame.com
```
</details>
- Scripts/mirrors/kokoryh/bilibili.json.js · 更新成功 · +33 / -29

<details>
<summary>展开差异（+33 / -29）</summary>

```diff
@@ -1,4 +1,4 @@
+// Built at: 2026/12/4 22:47:47
-// Built at: 2026/12/3 19:32:34
 var xe = Object.defineProperty;
 var S = (t, e, r) => () => {
   if (r) throw r[0];
@@ -18,7 +18,7 @@
 O(X, {
   default: () => Ae
 });
+var Ae, K = S(() => {
-var Ae, G = S(() => {
   "use strict";
   Ae = {
     live: "\u76F4\u64AD",
@@ -49,8 +49,8 @@
     settings: "\u8BBE\u7F6E"
   }
 });
+var G = {};
+O(G, {
-var K = {};
-O(K, {
   default: () => Me
 });
 var Me, Q = S(() => {
@@ -166,7 +166,7 @@
   return t instanceof Uint8Array
 }
 
+function q(t) {
-function B(t) {
   return typeof t != "object" || t === null ? String(t) : t instanceof Error ? `${t.toString()} ${JSON.stringify({stack:t.stack})}` : Array.isArray(t) ? JSON.stringify(t) : typeof t.toString == "function" && t.toString !== Object.prototype.toString ? t.toString() : JSON.stringify(t)
 }
 var z = (s => (s[s.DEBUG = 1] = "DEBUG", s[s.INFO = 2] = "INFO", s[s.WARN = 3] = "WARN", s[s.ERROR = 4] = "ERROR", s[s.OFF = 5] = "OFF", s))(z || {}),
@@ -176,7 +176,7 @@
       this.level = Number(e) || z[e.toUpperCase()] || 4
     }
     static log(...e) {
+      console.log(e.map(r => q(r)).join(" "))
-      console.log(e.map(r => B(r)).join(" "))
     }
     static debug(...e) {
       this.level > 1 || this.log("[DEBUG]", ...e)
@@ -326,11 +326,11 @@
           body: i,
           "binary-mode": k(i),
           timeout: o
+        }, (m, y, _) => {
-        }, (m, _, y) => {
           if (m) return g(m);
           a(this.createResponse({
+            ...y,
+            body: _
-            ..._,
-            body: y
           }))
         })
       })
@@ -341,15 +341,15 @@
         clipboard: a,
         mediaUrl: g,
         dismiss: m,
+        sound: y = !0
+      } = o, _ = {
-        sound: _ = !0
-      } = o, y = {
         url: s,
         text: a,
         "media-url": g,
         "auto-dismiss": m,
+        sound: y
-        sound: _
       };
+      s ? _.action = "open-url" : a && (_.action = "clipboard"), $notification.post(e, r, i, _)
-      s ? y.action = "open-url" : a && (y.action = "clipboard"), $notification.post(e, r, i, y)
     }
     done(e) {
       $done({
@@ -395,12 +395,12 @@
         mediaUrl: a,
         clipboard: g,
         delay: m
+      } = o, y = {
-      } = o, _ = {
         openUrl: s,
         mediaUrl: a,
         clipboard: g
       };
+      $notification.post(e, r, i, y, m)
-      $notification.post(e, r, i, _, m)
     }
     abort() {
       $done()
@@ -422,12 +422,14 @@
 var J = async (t, e) => {
   t.state.message = JSON.parse(t.response.body), await e(), t.response.body = JSON.stringify(t.state.message)
 };
+var W = (t, e) => (r, i) => (r.setupArgument(t), e?.switchKeys && e.switchKeys.forEach(o => {
+  r.argument[o] = !!(r.argument[o] && r.argument[o] !== "#")
+}), d.setLevel(String(r.argument.logLevel)), d.debug("[Argument]", r.argument), i());
-var W = t => (e, r) => (e.setupArgument(t), d.setLevel(String(e.argument.logLevel)), d.debug("[Argument]", e.argument), r());
 
 function re(t) {
   let e = {
+    "zh-Hans_CN": () => Promise.resolve().then(() => (K(), X)),
+    "zh-Hant_HK": () => Promise.resolve().then(() => (Q(), G)),
-    "zh-Hans_CN": () => Promise.resolve().then(() => (G(), X)),
-    "zh-Hant_HK": () => Promise.resolve().then(() => (Q(), K)),
     en: () => Promise.resolve().then(() => (Z(), Y)),
     ja: () => Promise.resolve().then(() => (te(), ee))
   };
@@ -437,6 +439,8 @@
     showCreatorHub: !1,
     optimizeCdn: !1,
     cdnHost: ""
+  }, {
+    switchKeys: ["optimizeCdn"]
   }),
   F = async (t, e) => {
     let r = t.url.searchParams.get("s_locale") || "";
@@ -533,13 +537,13 @@
     return n.protocol = "http:", n.port = "", n.host = c, n.href
   }
 
+  function y(n) {
-  function _(n) {
     let c = new URL("http://proxy-tf-all-ws.bilivideo.com/");
     return c.searchParams.set("url", n.href), c.href
   }
 
+  function _(n, c, u) {
+    return c === "PCDN" || c === "MIRROR" && s.test(n.hostname) ? m(n, u) : c === "MCDN" ? y(n) : n.href
-  function y(n, c, u) {
-    return c === "PCDN" || c === "MIRROR" && s.test(n.hostname) ? m(n, u) : c === "MCDN" ? _(n) : n.href
   }
 
   function x(n, c) {
@@ -549,7 +553,7 @@
         let v = new URL(b),
           p = g(v);
         return {
+          url: _(v, p, c),
-          url: y(v, p, c),
           priority: a[p]
         }
       }).sort((b, v) => b.priority - v.priority).map(({
@@ -558,7 +562,7 @@
     u ? (n.base_url = f, n.backup_url = R) : (n.baseUrl = f, n.backupUrl = R)
   }
 
+  function ye(n) {
-  function _e(n) {
     let c = n.searchParams.get("player_preload");
     if (!c) return null;
     try {
@@ -568,10 +572,10 @@
     }
   }
 
+  function _e(n, c) {
-  function ye(n, c) {
     if (!n?.startsWith("bilibili:")) return n;
     let u = new URL(n),
+      h = ye(u);
-      h = _e(u);
     if (!h?.dash) return n;
     let {
       video: f,
@@ -584,7 +588,7 @@
     }), u.searchParams.set("player_preload", JSON.stringify(h)), u.href
   }
   return {
+    optimizeMediaUri: _e,
-    optimizeMediaUri: ye,
     optimizeMediaResource: x
   }
 }
@@ -1024,6 +1028,6 @@
 l.get("/index/feed", he);
 l.get("/index/getInfoByRoom", be);
 l.get("/index/getInfoByUser", ge);
+var B = new U;
+B.use(V).use(ie).use(J).use(l.routes()).use(l.notFound());
+B.run();
-var q = new U;
-q.use(V).use(ie).use(J).use(l.routes()).use(l.notFound());
-q.run();
```
</details>
- Scripts/mirrors/kokoryh/bilibili.protobuf.request.js · 更新成功 · +165 / -173

<details>
<summary>展开差异（+165 / -173）</summary>

```diff
@@ -1,5 +1,5 @@
+// Built at: 2026/12/5 16:57:53
+var z = o => async (e, t) => {
-// Built at: 2026/12/3 19:32:34
-var X = o => async (e, t) => {
   let n = i => async () => {
     let r = i === o.length ? t : o[i];
     if (r) return await r(e, n(i + 1))
@@ -51,7 +51,7 @@
       return `[${this.name}] ${this.message}`
     }
   },
+  X = class extends Error {
-  z = class extends Error {
     name = "Abort"
   };
 
@@ -92,7 +92,7 @@
       $done({})
     }
     onerror(e) {
+      if (e instanceof X) {
-      if (e instanceof z) {
         this.state.type = "abort";
         return
       }
@@ -262,7 +262,7 @@
   }
   run() {
     let e = K.createInstance();
+    z(this.middleware)(e).catch(t => e.onerror(t)).finally(() => e.end())
-    X(this.middleware)(e).catch(t => e.onerror(t)).finally(() => e.end())
   }
 };
 var Ut = (o, e) => e().then(() => {
@@ -275,20 +275,25 @@
     i = new Uint8Array(5 + n);
   i[0] = 0, i[1] = n >>> 24, i[2] = n >>> 16 & 255, i[3] = n >>> 8 & 255, i[4] = n & 255, i.set(t, 5), o.response.bodyBytes = i
 };
+var Pt = (o, e) => (t, n) => (t.setupArgument(o), e?.switchKeys && e.switchKeys.forEach(i => {
+  t.argument[i] = !!(t.argument[i] && t.argument[i] !== "#")
+}), N.setLevel(String(t.argument.logLevel)), N.debug("[Argument]", t.argument), n());
-var Pt = o => (e, t) => (e.setupArgument(o), N.setLevel(String(e.argument.logLevel)), N.debug("[Argument]", e.argument), t());
 var Vt = Pt({
     displayUpList: "show",
     purifyComment: !0,
     sponsorBlock: !0,
+    sponsorBlockHost: "bsb.prts.cc",
     optimizeCdn: !1,
     cdnHost: ""
+  }, {
+    switchKeys: ["sponsorBlock", "optimizeCdn"]
   }),
   ee = (o, e) => {
     o.state.biliVariant = "universal", o.state.biliVersion = 0, o.state.isDanmakuAirborneEffective = !1;
     let n = (o.request.headers["user-agent"] || "").match(/bili-(?<variant>[^/]+)\/(?<version>\d+)/);
     return n?.groups && (o.state.biliVariant = n.groups.variant, o.state.biliVersion = Number(n.groups.version)), o.state.biliVersion < 917e5 && (o.state.isDanmakuAirborneEffective = !0), e()
   },
+  Dt = (o, e) => e().then(() => {
-  Et = (o, e) => e().then(() => {
     if (o.response.trailers !== void 0 || o.request.headers.te !== "trailers") return;
     let t = o.response.headers;
     Object.hasOwn(t, "grpc-status") || (o.response.headers = {
@@ -304,13 +309,13 @@
     this.path = e, this.methods = t, this.stack = n
   }
 };
+var kn = (o, e) => e.path === o.path,
+  Et = (o, e) => e.request.url.endsWith(o.path);
-var Bn = (o, e) => e.path === o.path,
-  Dt = (o, e) => e.request.url.endsWith(o.path);
 var te = class {
   stack = [];
   matchPath;
   constructor(e = {}) {
+    this.matchPath = e.matchPath || kn
-    this.matchPath = e.matchPath || Bn
   }
   use(...e) {
     return this.register("", [], e)
@@ -327,7 +332,7 @@
       if (!n.route) return t();
       e.state.route = !0;
       let i = n.pathAndMethod.flatMap(r => r.stack);
+      return z(i)(e, t)
-      return X(i)(e, t)
     }
   }
   notFound() {
@@ -364,11 +369,11 @@
 function Mt(o) {
   return o !== null && typeof o == "object" && !Array.isArray(o)
 }
+var E = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/".split(""),
-var D = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/".split(""),
   ie = [];
+for (let o = 0; o < E.length; o++) ie[E[o].charCodeAt(0)] = o;
+ie[45] = E.indexOf("+");
+ie[95] = E.indexOf("/");
-for (let o = 0; o < D.length; o++) ie[D[o].charCodeAt(0)] = o;
-ie[45] = D.indexOf("+");
-ie[95] = D.indexOf("/");
 
 function Ft(o) {
   let e = o.length * 3 / 4;
@@ -415,16 +420,16 @@
     n, i = 0;
   for (let r = 0; r < o.length; r++) switch (n = o[r], t) {
     case 0:
+      e += E[n >> 2], i = (n & 3) << 4, t = 1;
-      e += D[n >> 2], i = (n & 3) << 4, t = 1;
       break;
     case 1:
+      e += E[i | n >> 4], i = (n & 15) << 2, t = 2;
-      e += D[i | n >> 4], i = (n & 15) << 2, t = 2;
       break;
     case 2:
+      e += E[i | n >> 6], e += E[n & 63], t = 0;
-      e += D[i | n >> 6], e += D[n & 63], t = 0;
       break
   }
+  return t && (e += E[i], e += "=", t == 1 && (e += "=")), e
-  return t && (e += D[i], e += "=", t == 1 && (e += "=")), e
 }
 var p;
 (function(o) {
@@ -549,7 +554,7 @@
 }
 var R;
 
+function Bn() {
-function In() {
   let o = new DataView(new ArrayBuffer(8));
   R = globalThis.BigInt !== void 0 && typeof o.getBigInt64 == "function" && typeof o.getBigUint64 == "function" && typeof o.setBigInt64 == "function" && typeof o.setBigUint64 == "function" ? {
     MIN: BigInt("-9223372036854775808"),
@@ -560,7 +565,7 @@
     V: o
   } : void 0
 }
+Bn();
-In();
 
 function Ct(o) {
   if (!o) throw new Error("BigInt unavailable, see https://github.com/timostamm/protobuf-ts/blob/v1.0.8/MANUAL.md#bigint-support")
@@ -771,28 +776,28 @@
   }
 };
 
+function g(o, e) {
-function b(o, e) {
   if (!o) throw new Error(e)
 }
+var In = 34028234663852886e22,
+  Nn = -34028234663852886e22,
+  Tn = 4294967295,
+  On = 2147483647,
+  xn = -2147483648;
-var Nn = 34028234663852886e22,
-  Tn = -34028234663852886e22,
-  On = 4294967295,
-  xn = 2147483647,
-  Un = -2147483648;
 
 function F(o) {
   if (typeof o != "number") throw new Error("invalid int 32: " + typeof o);
+  if (!Number.isInteger(o) || o > On || o < xn) throw new Error("invalid int 32: " + o)
-  if (!Number.isInteger(o) || o > xn || o < Un) throw new Error("invalid int 32: " + o)
 }
 
 function W(o) {
   if (typeof o != "number") throw new Error("invalid uint 32: " + typeof o);
+  if (!Number.isInteger(o) || o > Tn || o < 0) throw new Error("invalid uint 32: " + o)
-  if (!Number.isInteger(o) || o > On || o < 0) throw new Error("invalid uint 32: " + o)
 }
 
 function $(o) {
   if (typeof o != "number") throw new Error("invalid float 32: " + typeof o);
+  if (Number.isFinite(o) && (o > In || o < Nn)) throw new Error("invalid float 32: " + o)
-  if (Number.isFinite(o) && (o > Nn || o < Tn)) throw new Error("invalid float 32: " + o)
 }
 var jt = {
   writeUnknownFields: !0,
@@ -946,7 +951,7 @@
   return o.localName = (e = o.localName) !== null && e !== void 0 ? e : Te(o.name), o.jsonName = (t = o.jsonName) !== null && t !== void 0 ? t : Te(o.name), o.repeat = (n = o.repeat) !== null && n !== void 0 ? n : H.NO, o.opt = (i = o.opt) !== null && i !== void 0 ? i : o.repeat || o.oneof ? !1 : o.kind == "message", o
 }
 
+function zt(o) {
-function Xt(o) {
   if (typeof o != "object" || o === null || !o.hasOwnProperty("oneofKind")) return !1;
   switch (typeof o.oneofKind) {
     case "string":
@@ -997,7 +1002,7 @@
     if (t < 1) return !0;
     for (let l of r.oneofs) {
       let s = e[l];
+      if (!zt(s)) return !1;
-      if (!Xt(s)) return !1;
       if (s.oneofKind === void 0) continue;
       let a = this.fields.find(u => u.localName === s.oneofKind);
       if (!a || !this.field(s[s.oneofKind], a, n, t)) return !1
@@ -1210,17 +1215,17 @@
     }
   }
   enum(e, t, n, i) {
+    if (e[0] == "google.protobuf.NullValue" && g(t === null || t === "NULL_VALUE", `Unable to parse field ${this.info.typeName}#${n}, enum ${e[0]} only accepts null.`), t === null) return 0;
-    if (e[0] == "google.protobuf.NullValue" && b(t === null || t === "NULL_VALUE", `Unable to parse field ${this.info.typeName}#${n}, enum ${e[0]} only accepts null.`), t === null) return 0;
     switch (typeof t) {
       case "number":
+        return g(Number.isInteger(t), `Unable to parse field ${this.info.typeName}#${n}, enum can only be integral number, got ${t}.`), t;
-        return b(Number.isInteger(t), `Unable to parse field ${this.info.typeName}#${n}, enum can only be integral number, got ${t}.`), t;
       case "string":
         let r = t;
         e[2] && t.substring(0, e[2].length) === e[2] && (r = t.substring(e[2].length));
         let l = e[1][r];
+        return typeof l > "u" && i ? !1 : (g(typeof l == "number", `Unable to parse field ${this.info.typeName}#${n}, enum ${e[0]} has no value for "${t}".`), l)
-        return typeof l > "u" && i ? !1 : (b(typeof l == "number", `Unable to parse field ${this.info.typeName}#${n}, enum ${e[0]} has no value for "${t}".`), l)
     }
+    g(!1, `Unable to parse field ${this.info.typeName}#${n}, cannot parse enum value from ${typeof t}".`)
-    b(!1, `Unable to parse field ${this.info.typeName}#${n}, cannot parse enum value from ${typeof t}".`)
   }
   scalar(e, t, n, i) {
     let r;
@@ -1319,61 +1324,61 @@
           emitDefaultValues: !0
         }) : t,
         a = this.field(r, l[r.localName], s);
+      g(a !== void 0), n[t.useProtoFieldName ? r.name : r.jsonName] = a
-      b(a !== void 0), n[t.useProtoFieldName ? r.name : r.jsonName] = a
     }
     return n
   }
   field(e, t, n) {
     let i;
     if (e.kind == "map") {
+      g(typeof t == "object" && t !== null);
-      b(typeof t == "object" && t !== null);
       let r = {};
       switch (e.V.kind) {
         case "scalar":
           for (let [a, u] of Object.entries(t)) {
             let c = this.scalar(e.V.T, u, e.name, !1, !0);
+            g(c !== void 0), r[a.toString()] = c
-            b(c !== void 0), r[a.toString()] = c
           }
           break;
         case "message":
           let l = e.V.T();
           for (let [a, u] of Object.entries(t)) {
             let c = this.message(l, u, e.name, n);
+            g(c !== void 0), r[a.toString()] = c
-            b(c !== void 0), r[a.toString()] = c
           }
           break;
         case "enum":
           let s = e.V.T();
           for (let [a, u] of Object.entries(t)) {
+            g(u === void 0 || typeof u == "number");
-            b(u === void 0 || typeof u == "number");
             let c = this.enum(s, u, e.name, !1, !0, n.enumAsInteger);
+            g(c !== void 0), r[a.toString()] = c
-            b(c !== void 0), r[a.toString()] = c
           }
           break
       }(n.emitDefaultValues || Object.keys(r).length > 0) && (i = r)
     } else if (e.repeat) {
+      g(Array.isArray(t));
-      b(Array.isArray(t));
       let r = [];
       switch (e.kind) {
         case "scalar":
           for (let a = 0; a < t.length; a++) {
             let u = this.scalar(e.T, t[a], e.name, e.opt, !0);
+            g(u !== void 0), r.push(u)
-            b(u !== void 0), r.push(u)
           }
           break;
         case "enum":
           let l = e.T();
           for (let a = 0; a < t.length; a++) {
+            g(t[a] === void 0 || typeof t[a] == "number");
-            b(t[a] === void 0 || typeof t[a] == "number");
             let u = this.enum(l, t[a], e.name, e.opt, !0, n.enumAsInteger);
+            g(u !== void 0), r.push(u)
-            b(u !== void 0), r.push(u)
           }
           break;
         case "message":
           let s = e.T();
           for (let a = 0; a < t.length; a++) {
             let u = this.message(s, t[a], e.name, n);
+            g(u !== void 0), r.push(u)
-            b(u !== void 0), r.push(u)
           }
           break
       }(n.emitDefaultValues || r.length > 0 || n.emitDefaultValues) && (i = r)
@@ -1393,17 +1398,17 @@
   enum(e, t, n, i, r, l) {
     if (e[0] == "google.protobuf.NullValue") return !r && !i ? void 0 : null;
     if (t === void 0) {
+      g(i);
-      b(i);
       return
     }
+    if (!(t === 0 && !r && !i)) return g(typeof t == "number"), g(Number.isInteger(t)), l || !e[1].hasOwnProperty(t) ? t : e[2] ? e[2] + e[1][t] : e[1][t]
-    if (!(t === 0 && !r && !i)) return b(typeof t == "number"), b(Number.isInteger(t)), l || !e[1].hasOwnProperty(t) ? t : e[2] ? e[2] + e[1][t] : e[1][t]
   }
   message(e, t, n, i) {
     return t === void 0 ? i.emitDefaultValues ? null : void 0 : e.internalJsonWrite(t, i)
   }
   scalar(e, t, n, i, r) {
     if (t === void 0) {
+      g(i);
-      b(i);
       return
     }
     let l = r || i;
@@ -1418,24 +1423,24 @@
       case f.FLOAT:
         $(t);
       case f.DOUBLE:
+        return t === 0 ? l ? 0 : void 0 : (g(typeof t == "number"), Number.isNaN(t) ? "NaN" : t === Number.POSITIVE_INFINITY ? "Infinity" : t === Number.NEGATIVE_INFINITY ? "-Infinity" : t);
-        return t === 0 ? l ? 0 : void 0 : (b(typeof t == "number"), Number.isNaN(t) ? "NaN" : t === Number.POSITIVE_INFINITY ? "Infinity" : t === Number.NEGATIVE_INFINITY ? "-Infinity" : t);
       case f.STRING:
+        return t === "" ? l ? "" : void 0 : (g(typeof t == "string"), t);
-        return t === "" ? l ? "" : void 0 : (b(typeof t == "string"), t);
       case f.BOOL:
+        return t === !1 ? l ? !1 : void 0 : (g(typeof t == "boolean"), t);
-        return t === !1 ? l ? !1 : void 0 : (b(typeof t == "boolean"), t);
       case f.UINT64:
       case f.FIXED64:
+        g(typeof t == "number" || typeof t == "string" || typeof t == "bigint");
-        b(typeof t == "number" || typeof t == "string" || typeof t == "bigint");
         let s = I.from(t);
         return s.isZero() && !l ? void 0 : s.toString();
       case f.INT64:
       case f.SFIXED64:
       case f.SINT64:
+        g(typeof t == "number" || typeof t == "string" || typeof t == "bigint");
-        b(typeof t == "number" || typeof t == "string" || typeof t == "bigint");
         let a = B.from(t);
         return a.isZero() && !l ? void 0 : a.toString();
       case f.BYTES:
+        return g(t instanceof Uint8Array), t.byteLength ? St(t) : l ? "" : void 0
-        return b(t instanceof Uint8Array), t.byteLength ? St(t) : l ? "" : void 0
     }
   }
 };
@@ -1621,19 +1626,19 @@
         case "enum":
           let c = r.kind == "enum" ? f.INT32 : r.T;
           if (a)
+            if (g(Array.isArray(l)), a == H.PACKED) this.packed(t, c, r.no, l);
-            if (b(Array.isArray(l)), a == H.PACKED) this.packed(t, c, r.no, l);
             else
               for (let y of l) this.scalar(t, c, r.no, y, !0);
+          else l === void 0 ? g(r.opt) : this.scalar(t, c, r.no, l, s || r.opt);
-          else l === void 0 ? b(r.opt) : this.scalar(t, c, r.no, l, s || r.opt);
           break;
         case "message":
           if (a) {
+            g(Array.isArray(l));
-            b(Array.isArray(l));
             for (let y of l) this.message(t, n, r.T(), r.no, y)
           } else this.message(t, n, r.T(), r.no, l);
           break;
         case "map":
+          g(typeof l == "object" && l !== null);
-          b(typeof l == "object" && l !== null);
           for (let [y, h] of Object.entries(l)) this.mapEntry(t, n, r, y, h);
           break
       }
@@ -1653,7 +1658,7 @@
         l = Number.parseInt(i);
         break;
       case f.BOOL:
+        g(i == "true" || i == "false"), l = i == "true";
-        b(i == "true" || i == "false"), l = i == "true";
         break
     }
     switch (this.scalar(e, n.K, 1, l, !0), n.V.kind) {
@@ -1678,7 +1683,7 @@
   }
   packed(e, t, n, i) {
     if (!i.length) return;
+    g(t !== f.BYTES && t !== f.STRING), e.tag(n, d.LengthDelimited), e.fork();
-    b(t !== f.BYTES && t !== f.STRING), e.tag(n, d.LengthDelimited), e.fork();
     let [, r] = this.scalarInfo(t);
     for (let l = 0; l < i.length; l++) e[r](i[l]);
     e.join()
@@ -1738,7 +1743,7 @@
   }
 };
 
+function Xt(o) {
-function zt(o) {
   let e = o.messagePrototype ? Object.create(o.messagePrototype) : Object.defineProperty({}, fe, {
     value: o
   });
@@ -1764,7 +1769,7 @@
   return e
 }
 
+function b(o, e, t) {
-function g(o, e, t) {
   let n, i = t,
     r;
   for (let l of o.fields) {
@@ -1857,18 +1862,18 @@
   return !0
 }
 var tn = Object.getOwnPropertyDescriptors(Object.getPrototypeOf({})),
+  Un = tn[fe] = {},
-  Pn = tn[fe] = {},
   w = class {
     constructor(e, t, n) {
+      this.defaultCheckDepth = 16, this.typeName = e, this.fields = t.map(Jt), this.options = n ?? {}, Un.value = this, this.messagePrototype = Object.create(null, tn), this.refTypeCheck = new de(this), this.refJsonReader = new ce(this), this.refJsonWriter = new pe(this), this.refBinReader = new me(this), this.refBinWriter = new he(this)
-      this.defaultCheckDepth = 16, this.typeName = e, this.fields = t.map(Jt), this.options = n ?? {}, Pn.value = this, this.messagePrototype = Object.create(null, tn), this.refTypeCheck = new de(this), this.refJsonReader = new ce(this), this.refJsonWriter = new pe(this), this.refBinReader = new me(this), this.refBinWriter = new he(this)
     }
     create(e) {
+      let t = Xt(this);
+      return e !== void 0 && b(this, t, e), t
-      let t = zt(this);
-      return e !== void 0 && g(this, t, e), t
     }
     clone(e) {
       let t = this.create();
+      return b(this, t, e), t
-      return g(this, t, e), t
     }
     equals(e, t) {
       return Qt(this, e, t)
@@ -1880,7 +1885,7 @@
       return this.refTypeCheck.is(e, t, !0)
     }
     mergePartial(e, t) {
+      b(this, e, t)
-      g(this, e, t)
     }
     fromBinary(e, t) {
       let n = $t(t);
@@ -1948,7 +1953,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && b(this, t, e), t
-      return e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -1993,7 +1998,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && b(this, t, e), t
-      return e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2032,7 +2037,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.tabModule = [], e !== void 0 && b(this, t, e), t
-      return t.tabModule = [], e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2078,7 +2083,7 @@
       let t = globalThis.Object.create(this.messagePrototype);
       return t.tabType = 0, t.tab = {
         oneofKind: void 0
+      }, e !== void 0 && b(this, t, e), t
-      }, e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2123,7 +2128,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.modules = [], e !== void 0 && b(this, t, e), t
-      return t.modules = [], e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2162,20 +2167,20 @@
         name: "head_line",
         kind: "message",
         oneof: "data",
+        T: () => De
-        T: () => Ee
       }, {
         no: 22,
         name: "relates",
         kind: "message",
         oneof: "data",
+        T: () => Ee
-        T: () => De
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
       return t.type = 0, t.data = {
         oneofKind: void 0
+      }, e !== void 0 && b(this, t, e), t
-      }, e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2189,13 +2194,13 @@
           case 5:
             r.data = {
               oneofKind: "headLine",
+              headLine: De.internalBinaryRead(e, e.uint32(), n, r.data.headLine)
-              headLine: Ee.internalBinaryRead(e, e.uint32(), n, r.data.headLine)
             };
             break;
           case 22:
             r.data = {
               oneofKind: "relates",
+              relates: Ee.internalBinaryRead(e, e.uint32(), n, r.data.relates)
-              relates: De.internalBinaryRead(e, e.uint32(), n, r.data.relates)
             };
             break;
           default:
@@ -2208,7 +2213,7 @@
       return r
     }
     internalBinaryWrite(e, t, n) {
+      e.type !== 0 && t.tag(1, d.Varint).int32(e.type), e.data.oneofKind === "headLine" && De.internalBinaryWrite(e.data.headLine, t.tag(5, d.LengthDelimited).fork(), n).join(), e.data.oneofKind === "relates" && Ee.internalBinaryWrite(e.data.relates, t.tag(22, d.LengthDelimited).fork(), n).join();
-      e.type !== 0 && t.tag(1, d.Varint).int32(e.type), e.data.oneofKind === "headLine" && Ee.internalBinaryWrite(e.data.headLine, t.tag(5, d.LengthDelimited).fork(), n).join(), e.data.oneofKind === "relates" && De.internalBinaryWrite(e.data.relates, t.tag(22, d.LengthDelimited).fork(), n).join();
       let i = n.writeUnknownFields;
       return i !== !1 && (i == !0 ? p.onWrite : i)(this.typeName, e, t), t
     }
@@ -2226,7 +2231,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && b(this, t, e), t
-      return e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2252,7 +2257,7 @@
       return i !== !1 && (i == !0 ? p.onWrite : i)(this.typeName, e, t), t
     }
   },
+  De = new qe,
-  Ee = new qe,
   _e = class extends w {
     constructor() {
       super("bilibili.app.viewunite.v1.Relates", [{
@@ -2265,7 +2270,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.cards = [], e !== void 0 && b(this, t, e), t
-      return t.cards = [], e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2291,7 +2296,7 @@
       return i !== !1 && (i == !0 ? p.onWrite : i)(this.typeName, e, t), t
     }
   },
+  Ee = new _e,
-  De = new _e,
   Ke = class extends w {
     constructor() {
       super("bilibili.app.viewunite.v1.RelateCard", [{
@@ -2313,7 +2318,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.relateCardType = 0, t.cmStock = new Uint8Array(0), e !== void 0 && b(this, t, e), t
-      return t.relateCardType = 0, t.cmStock = new Uint8Array(0), e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2362,7 +2367,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.uri = "", t.uniqueId = "", e !== void 0 && b(this, t, e), t
-      return t.uri = "", t.uniqueId = "", e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2408,7 +2413,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.aid = "0", t.cid = "0", e !== void 0 && b(this, t, e), t
-      return t.aid = "0", t.cid = "0", e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2460,7 +2465,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && b(this, t, e), t
-      return e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2493,7 +2498,7 @@
     }
   },
   nt = new Je,
+  ze = class extends w {
-  Xe = class extends w {
     constructor() {
       super("bilibili.app.viewunite.v1.VideoGuide", [{
         no: 2,
@@ -2504,7 +2509,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && b(this, t, e), t
-      return e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2530,8 +2535,8 @@
       return i !== !1 && (i == !0 ? p.onWrite : i)(this.typeName, e, t), t
     }
   },
+  Se = new ze,
+  Xe = class extends w {
-  Se = new Xe,
-  ze = class extends w {
     constructor() {
       super("bilibili.app.viewunite.v1.VideoViewPoint", [{
         no: 1,
@@ -2548,7 +2553,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.points = [], t.pointPermanent = !1, e !== void 0 && b(this, t, e), t
-      return t.points = [], t.pointPermanent = !1, e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2578,7 +2583,7 @@
       return i !== !1 && (i == !0 ? p.onWrite : i)(this.typeName, e, t), t
     }
   },
+  Ae = new Xe,
-  Ae = new ze,
   Ye = class extends w {
     constructor() {
       super("bilibili.app.viewunite.v1.VideoPoint", [{
@@ -2610,7 +2615,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.type = 0, t.from = "0", t.to = "0", t.content = "", t.cover = "", e !== void 0 && b(this, t, e), t
-      return t.type = 0, t.from = "0", t.to = "0", t.content = "", t.cover = "", e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2671,7 +2676,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.md5 = "", t.file = "", e !== void 0 && b(this, t, e), t
-      return t.md5 = "", t.file = "", e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2732,7 +2737,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.points = [], t.pointPermanent = !1, e !== void 0 && b(this, t, e), t
-      return t.points = [], t.pointPermanent = !1, e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2807,7 +2812,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.pid = "0", t.oid = "0", t.type = 0, t.segmentIndex = "0", t.ps = "0", t.pe = "0", e !== void 0 && b(this, t, e), t
-      return t.pid = "0", t.oid = "0", t.type = 0, t.segmentIndex = "0", t.ps = "0", t.pe = "0", e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2861,7 +2866,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.elems = [], e !== void 0 && b(this, t, e), t
-      return t.elems = [], e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2989,7 +2994,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.id = "0", t.progress = 0, t.mode = 0, t.fontsize = 0, t.color = 0, t.midHash = "", t.content = "", t.ctime = "0", t.weight = 0, t.action = "", t.pool = 0, t.idStr = "", t.attr = 0, t.animation = "", t.extra = "", t.colorful = 0, t.type = 0, t.oid = "0", t.dmFrom = 0, e !== void 0 && b(this, t, e), t
-      return t.id = "0", t.progress = 0, t.mode = 0, t.fontsize = 0, t.color = 0, t.midHash = "", t.content = "", t.ctime = "0", t.weight = 0, t.action = "", t.pool = 0, t.idStr = "", t.attr = 0, t.animation = "", t.extra = "", t.colorful = 0, t.type = 0, t.oid = "0", t.dmFrom = 0, e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -3101,7 +3106,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.topReplies = [], t.mixedCards = [], t.subjectTopCards = [], e !== void 0 && b(this, t, e), t
-      return t.topReplies = [], t.mixedCards = [], t.subjectTopCards = [], e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -3151,7 +3156,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && b(this, t, e), t
-      return e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -3192,13 +3197,13 @@
         K: 9,
         V: {
           kind: "message",
+          T: () => ge
-          T: () => be
         }
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.message = "", t.urls = {}, e !== void 0 && b(this, t, e), t
-      return t.message = "", t.urls = {}, e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -3232,23 +3237,23 @@
             l = t.string();
             break;
           case 2:
+            s = ge.internalBinaryRead(t, t.uint32(), n);
-            s = be.internalBinaryRead(t, t.uint32(), n);
             break;
           default:
             throw new globalThis.Error("unknown map entry field for bilibili.main.community.reply.v1.Content.urls")
         }
       }
+      e[l ?? ""] = s ?? ge.create()
-      e[l ?? ""] = s ?? be.create()
     }
     internalBinaryWrite(e, t, n) {
       e.message !== "" && t.tag(1, d.LengthDelimited).string(e.message);
+      for (let r of globalThis.Object.keys(e.urls)) t.tag(5, d.LengthDelimited).fork().tag(1, d.LengthDelimited).string(r), t.tag(2, d.LengthDelimited).fork(), ge.internalBinaryWrite(e.urls[r], t, n), t.join().join();
-      for (let r of globalThis.Object.keys(e.urls)) t.tag(5, d.LengthDelimited).fork().tag(1, d.LengthDelimited).string(r), t.tag(2, d.LengthDelimited).fork(), be.internalBinaryWrite(e.urls[r], t, n), t.join().join();
       let i = n.writeUnknownFields;
       return i !== !1 && (i == !0 ? p.onWrite : i)(this.typeName, e, t), t
     }
   },
   ct = new yt,
+  gt = class extends w {
-  bt = class extends w {
     constructor() {
       super("bilibili.main.community.reply.v1.Url", [{
         no: 1,
@@ -3269,7 +3274,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.title = "", t.appName = "", t.appPackageName = "", e !== void 0 && b(this, t, e), t
-      return t.title = "", t.appName = "", t.appPackageName = "", e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -3301,8 +3306,8 @@
       return i !== !1 && (i == !0 ? p.onWrite : i)(this.typeName, e, t), t
     }
   },
+  ge = new gt,
+  bt = class extends w {
-  be = new bt,
-  gt = class extends w {
     constructor() {
       super("bilibili.main.community.reply.v1.SubjectTopCard", [{
         no: 1,
@@ -3313,7 +3318,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.type = 0, e !== void 0 && b(this, t, e), t
-      return t.type = 0, e !== void 0 && g(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -3339,12 +3344,12 @@
       return i !== !1 && (i == !0 ? p.onWrite : i)(this.typeName, e, t), t
     }
   },
+  pt = new bt;
-  pt = new gt;
 
 function sn(o, e, t = "") {
   return t = t !== "0" ? t : "", o.fetch({
     method: "get",
+    url: `https://${o.argument.sponsorBlockHost}/api/skipSegments?videoID=${e}&cid=${t}&category=sponsor`,
-    url: `https://bsbsb.top/api/skipSegments?videoID=${e}&cid=${t}&category=sponsor`,
     headers: {
       origin: "https://github.com/kokoryh/Sparkle/blob/master/release/surge/module/bilibili.sgmodule",
       "x-ext-version": "1.0.0"
@@ -3392,7 +3397,7 @@
 
 function Bt(o, e, t) {
   let n = [];
+  Pn(o) || (o = []);
-  Vn(o) || (o = []);
   let i = 0,
     r = 0,
     l = 0;
@@ -3451,7 +3456,7 @@
   }), n
 }
 
+function Pn(o) {
-function Vn(o) {
   if (o.length === 0) return !0;
   if (o[0].from !== "0") return !1;
   for (let e = 1; e < o.length; e++)
@@ -3461,10 +3466,10 @@
 var an;
 
 function un(o, e) {
+  return an ??= Vn(), an.optimizeMediaUri(o, e || "upos-sz-mirrorcos.bilivideo.com")
-  return an ??= En(), an.optimizeMediaUri(o, e || "upos-sz-mirrorcos.bilivideo.com")
 }
 
+function Vn() {
-function En() {
   let o = ["upos-sz-mirror14b.bilivideo.com"],
     e = [".mountaintoys.cn"],
     t = ["mcdn", "302ppio", "bcache"],
@@ -3484,10 +3489,10 @@
       T = m.pathname,
       P = m.href;
     if (T.startsWith("/upgcxcode/")) {
+      let D = m.searchParams.get("os") || "";
+      return o.includes(k) || t.includes(D) ? "PCDN" : n.test(P) ? k.includes("mirror") ? "MIRROR" : "OS" : "PCDN"
-      let E = m.searchParams.get("os") || "";
-      return o.includes(k) || t.includes(E) ? "PCDN" : n.test(P) ? k.includes("mirror") ? "MIRROR" : "OS" : "PCDN"
     }
+    return i.test(P) ? "MCDN" : e.some(D => k.endsWith(D)) && T.startsWith("/v1/resource/") ? (N.info(`[Bilibili] Forcing proxy for CDN url: ${m}`), "MCDN") : (N.info(`[Bilibili] Unknown CDN type, url: ${m}`), "UNKNOWN")
-    return i.test(P) ? "MCDN" : e.some(E => k.endsWith(E)) && T.startsWith("/v1/resource/") ? (N.info(`[Bilibili] Forcing proxy for CDN url: ${m}`), "MCDN") : (N.info(`[Bilibili] Unknown CDN type, url: ${m}`), "UNKNOWN")
   }
 
   function a(m, k) {
@@ -3506,7 +3511,7 @@
   function y(m, k) {
     let T = "base_url" in m,
       P = T ? [m.base_url, ...m.backup_url] : [m.baseUrl, ...m.backupUrl],
+      [D, ...j] = P.map(M => {
-      [E, ...j] = P.map(M => {
         let A = new URL(M),
           V = s(A);
         return {
@@ -3516,7 +3521,7 @@
       }).sort((M, A) => M.priority - A.priority).map(({
         url: M
       }) => M);
+    T ? (m.base_url = D, m.backup_url = j) : (m.baseUrl = D, m.backupUrl = j)
-    T ? (m.base_url = E, m.backup_url = j) : (m.baseUrl = E, m.backupUrl = j)
   }
 
   function h(m) {
@@ -3535,13 +3540,13 @@
       P = h(T);
     if (!P?.dash) return m;
     let {
+      video: D,
-      video: E,
       audio: j,
       dolby: M,
       solution: A
     } = P.dash;
+    return Array.isArray(D) && D.forEach(V => y(V, k)), Array.isArray(j) && j.forEach(V => y(V, k)), Array.isArray(M?.audio) && M.audio.forEach(V => y(V, k)), A && Object.values(A).forEach(V => {
+      Array.isArray(V?.video) && V.video.forEach(bn => y(bn, k))
-    return Array.isArray(E) && E.forEach(V => y(V, k)), Array.isArray(j) && j.forEach(V => y(V, k)), Array.isArray(M?.audio) && M.audio.forEach(V => y(V, k)), A && Object.values(A).forEach(V => {
-      Array.isArray(V?.video) && V.video.forEach(wn => y(wn, k))
     }), T.searchParams.set("player_preload", JSON.stringify(P)), T.href
   }
   return {
@@ -3550,26 +3555,23 @@
   }
 }
 var fn = (o, e) => {
+  let t = tt.fromBinary(o.response.bodyBytes);
+  return t.cm = void 0, t.reqUser && (t.reqUser.elecPlusBtn = void 0), t.tab?.tabModule.forEach(n => {
+    n.tab.oneofKind === "introduction" && (n.tab.introduction.modules = Dn(n.tab.introduction.modules, o.argument.optimizeCdn, o.argument.cdnHost))
+  }), o.response.bodyBytes = tt.toBinary(t), e()
-  let {
-    optimizeCdn: t,
-    cdnHost: n
-  } = o.argument, i = tt.fromBinary(o.response.bodyBytes);
-  return i.cm = void 0, i.reqUser && (i.reqUser.elecPlusBtn = void 0), i.tab?.tabModule.forEach(r => {
-    r.tab.oneofKind === "introduction" && (r.tab.introduction.modules = Dn(r.tab.introduction.modules, t, n))
-  }), o.response.bodyBytes = tt.toBinary(i), e()
 };
 
 function Dn(o, e, t) {
   let n = [18, 29, 37, 55, 63];
+  return o.filter(i => n.includes(i.type) ? !1 : (i.type === 3 && i.data.oneofKind === "headLine" ? i.data.headLine.label = void 0 : i.type === 28 && i.data.oneofKind === "relates" && (i.data.relates.cards = En(i.data.relates.cards, e, t)), !0))
-  return o.filter(i => n.includes(i.type) ? !1 : (i.type === 3 && i.data.oneofKind === "headLine" ? i.data.headLine.label = void 0 : i.type === 28 && i.data.oneofKind === "relates" && (i.data.relates.cards = Mn(i.data.relates.cards, e, t)), !0))
 }
 
+function En(o, e, t) {
-function Mn(o, e, t) {
   let n = [4, 5, 6, 7, 11];
   return o.filter(i => n.includes(i.relateCardType) || i.cmStock.length || i.basicInfo?.uniqueId ? !1 : (e && i.basicInfo && (i.basicInfo.uri = un(i.basicInfo.uri, t)), !0))
 }
 var It = async (o, e) => {
+  if (o.state.isDanmakuAirborneEffective) return await be(o, 1), e();
-  if (o.state.isDanmakuAirborneEffective) return await ge(o, 1), e();
   let t = o.request.bodyBytes,
     n = t[0] ? q(t.subarray(5)) : t.subarray(5),
     i = rn.fromBinary(n),
@@ -3578,21 +3580,17 @@
       cid: l
     } = i,
     s = kt(r);
+  return await Promise.all([be(o, 1), yn(o, s, l)]), e()
-  return await Promise.all([ge(o, 1), yn(o, s, l)]), e()
 }, dn = (o, e) => {
+  let t = nt.fromBinary(o.response.bodyBytes);
+  return t.dm = void 0, o.argument.sponsorBlock && (o.state.isDanmakuAirborneEffective && t.chronos && gn(t.chronos, o.state.biliVariant), o.state.segments && o.state.videoDuration && (t.videoGuide || (t.videoGuide = {}), t.videoGuide.videoPoint || (t.videoGuide.videoPoint = {
-  let {
-    sponsorBlock: t
-  } = o.argument, n = nt.fromBinary(o.response.bodyBytes);
-  return n.dm = void 0, bn(t) && (o.state.isDanmakuAirborneEffective && n.chronos && gn(n.chronos, o.state.biliVariant), o.state.segments && o.state.videoDuration && (n.videoGuide || (n.videoGuide = {}), n.videoGuide.videoPoint || (n.videoGuide.videoPoint = {
     points: [],
     pointPermanent: !0
+  }), t.videoGuide.videoPoint.points = Bt(t.videoGuide.videoPoint.points, o.state.segments, o.state.videoDuration), t.videoGuide.videoPoint.pointPermanent = !0)), o.response.bodyBytes = nt.toBinary(t), e()
-  }), n.videoGuide.videoPoint.points = Bt(n.videoGuide.videoPoint.points, o.state.segments, o.state.videoDuration), n.videoGuide.videoPoint.pointPermanent = !0)), o.response.bodyBytes = nt.toBinary(n), e()
 };
 var cn = (o, e) => {
+  let t = rt.fromBinary(o.response.bodyBytes);
+  return t.videoGuide = void 0, o.argument.sponsorBlock && (o.state.isDanmakuAirborneEffective && t.chronos && gn(t.chronos, o.state.biliVariant), o.state.segments && o.state.videoDuration && (t.points = Bt(t.points, o.state.segments, o.state.videoDuration), t.pointPermanent = !0)), o.response.bodyBytes = rt.toBinary(t), e()
-  let {
-    sponsorBlock: t
-  } = o.argument, n = rt.fromBinary(o.response.bodyBytes);
-  return n.videoGuide = void 0, bn(t) && (o.state.isDanmakuAirborneEffective && n.chronos && gn(n.chronos, o.state.biliVariant), o.state.segments && o.state.videoDuration && (n.points = Bt(n.points, o.state.segments, o.state.videoDuration), n.pointPermanent = !0)), o.response.bodyBytes = rt.toBinary(n), e()
 };
 var pn = async (o, e) => {
   o.state.isDanmakuAirborneEffective || Y();
@@ -3604,13 +3602,13 @@
     pid: r,
     oid: l
   } = i, s = kt(r);
+  if (await Promise.all([be(o, 1), yn(o, s, l)]), o.state.segments) return e()
-  if (await Promise.all([ge(o, 1), yn(o, s, l)]), o.state.segments) return e()
 }, mn = (o, e) => {
   let t = ft.fromBinary(o.response.bodyBytes);
+  return o.state.segments && t.elems.push(...Mn(o.state.segments)), o.response.bodyBytes = ft.toBinary(t), e()
-  return o.state.segments && t.elems.push(...Fn(o.state.segments)), o.response.bodyBytes = ft.toBinary(t), e()
 };
 
+function Mn(o) {
-function Fn(o) {
   return o.map((t, n) => {
     let i = String(n + 1),
       r = Math.floor(t[0] * 1e3) + 2e3,
@@ -3639,24 +3637,22 @@
   })
 }
 var hn = (o, e) => {
+  let t = Rt.fromBinary(o.response.bodyBytes);
+  t.cm = void 0, t.mixedCards.length = 0;
+  let n = [3, 5];
+  if (t.subjectTopCards = t.subjectTopCards.filter(i => !n.includes(i.type)), o.argument.purifyComment) {
+    let i = /https:\/\/b23\.tv\/(?:cm|mall)/,
+      r = /淘宝|某宝|天猫|京东|狗东|拼多多|饿了么|美团|转转|妙界|神气小鹿/;
+    t.topReplies = t.topReplies.filter(l => {
+      let s = l.content?.urls || {},
+        a = l.content?.message || "";
+      return !Object.keys(s).some(u => i.test(u)) && !i.test(a) && !r.test(a)
-  let {
-    purifyComment: t
-  } = o.argument, n = Rt.fromBinary(o.response.bodyBytes);
-  n.cm = void 0, n.mixedCards.length = 0;
-  let i = [3, 5];
-  if (n.subjectTopCards = n.subjectTopCards.filter(r => !i.includes(r.type)), t) {
-    let r = /https:\/\/b23\.tv\/(?:cm|mall)/,
-      l = /淘宝|某宝|天猫|京东|狗东|拼多多|饿了么|美团|转转|妙界|神气小鹿/;
-    n.topReplies = n.topReplies.filter(s => {
-      let a = s.content?.urls || {},
-        u = s.content?.message || "";
-      return !Object.keys(a).some(c => r.test(c)) && !r.test(u) && !l.test(u)
     })
   }
+  return o.response.bodyBytes = Rt.toBinary(t), e()
-  return o.response.bodyBytes = Rt.toBinary(n), e()
 };
+var Nt = async (o, e) => (await be(o), e());
+async function be(o, e = 2) {
-var Nt = async (o, e) => (await ge(o), e());
-async function ge(o, e = 2) {
   let {
     method: t,
     url: n,
@@ -3718,16 +3714,12 @@
   }
 }
 
-function bn(o) {
-  return !!(o && o !== "#")
-}
-
 function gn(o, e) {
   let t = {
+      universal: "d13207cab74487d06c6383c92f80f355",
-      universal: "106d21a147f49e9d4ef86e2e8523474f",
       hd2: "e5a968f1a5055bbe5c12e67b100a6dcb",
       inter: "8c3feda2e92bf60e8a7aeade1a231586",
+      ff79681ff70ee124279e642e9bf03e07: "d13207cab74487d06c6383c92f80f355",
-      "5bca6725b04c018358e69be749f0ee11": "106d21a147f49e9d4ef86e2e8523474f",
       "45b564f5ba1fdd3746406937059addd8": "e5a968f1a5055bbe5c12e67b100a6dcb",
       "325e7073ffc6fb5263682fecdcd1058f": "932002070dc1b51241198a074d2279fc",
       "3a14beddd23328eaddfe9f0eb048d713": "8c3feda2e92bf60e8a7aeade1a231586"
@@ -3736,7 +3728,7 @@
   n || (n = t[e] || t.universal, N.debug(`MD5 mismatch detected. Received: ${o.md5}; File: ${o.file}.`, "Please update the app or script to the latest version.", "If you are already using the latest version, please contact the author for adjustments.")), o.md5 = n, o.file = `https://raw.githubusercontent.com/kokoryh/chronos/refs/heads/master/${n}.zip`, o.sign = void 0
 }
 var S = new te({
+  matchPath: Et
-  matchPath: Dt
 });
 S.post("viewunite.v1.View/ViewProgress", ee, It, v, dn);
 S.post("view.v1.View/ViewProgress", ee, It, v, cn);
@@ -3744,5 +3736,5 @@
 S.post("viewunite.v1.View/View", Nt, v, fn);
 S.post("v1.Reply/MainList", Nt, v, hn);
 var Tt = new Q;
+Tt.use(Ut).use(Dt).use(Vt).use(S.routes()).use(S.notFound());
-Tt.use(Ut).use(Et).use(Vt).use(S.routes()).use(S.notFound());
 Tt.run();
```
</details>
- Scripts/mirrors/kokoryh/bilibili.protobuf.response.js · 更新成功 · +2369 / -2138

<details>
<summary>展开差异（+2369 / -2138）</summary>

```diff
@@ -1,36 +1,36 @@
+// Built at: 2026/12/5 16:57:53
+var ae = a => async (e, t) => {
+  let i = r => async () => {
+    let n = r === a.length ? t : a[r];
+    if (n) return await n(e, i(r + 1))
-// Built at: 2026/12/3 19:32:34
-var re = a => async (e, t) => {
-  let n = r => async () => {
-    let i = r === a.length ? t : a[r];
-    if (i) return await i(e, n(r + 1))
   };
+  return i(0)()
-  return n(0)()
 };
 
+function Ee(a) {
-function De(a) {
   return a instanceof Uint8Array
 }
 
+function bi(a) {
-function ri(a) {
   return typeof a != "object" || a === null ? String(a) : a instanceof Error ? `${a.toString()} ${JSON.stringify({stack:a.stack})}` : Array.isArray(a) ? JSON.stringify(a) : typeof a.toString == "function" && a.toString !== Object.prototype.toString ? a.toString() : JSON.stringify(a)
 }
 
+function gi() {
-function ai() {
   let a = "";
   return typeof $environment < "u" && $environment["device-model"] ? a = $environment["device-model"] : typeof $loon < "u" && (a = $loon), a
 }
 
+function Le(a) {
-function Ee(a) {
   return $utils.ungzip(a)
 }
+var wi = (n => (n[n.DEBUG = 1] = "DEBUG", n[n.INFO = 2] = "INFO", n[n.WARN = 3] = "WARN", n[n.ERROR = 4] = "ERROR", n[n.OFF = 5] = "OFF", n))(wi || {}),
+  V = class {
-var oi = (i => (i[i.DEBUG = 1] = "DEBUG", i[i.INFO = 2] = "INFO", i[i.WARN = 3] = "WARN", i[i.ERROR = 4] = "ERROR", i[i.OFF = 5] = "OFF", i))(oi || {}),
-  x = class {
     static level = 4;
     static setLevel(e) {
+      this.level = Number(e) || wi[e.toUpperCase()] || 4
-      this.level = Number(e) || oi[e.toUpperCase()] || 4
     }
     static log(...e) {
+      console.log(e.map(t => bi(t)).join(" "))
-      console.log(e.map(t => ri(t)).join(" "))
     }
     static debug(...e) {
       this.level > 1 || this.log("[DEBUG]", ...e)
@@ -45,9 +45,9 @@
       this.level > 4 || this.log("[ERROR]", ...e)
     }
   };
+var oe = class extends Error {
+    constructor(t, i = `Process exited with code ${t}`) {
+      super(i);
-var ae = class extends Error {
-    constructor(t, n = `Process exited with code ${t}`) {
-      super(n);
       this.code = t
     }
     code;
@@ -56,14 +56,14 @@
       return `[${this.name}] ${this.message}`
     }
   },
+  se = class extends Error {
-  oe = class extends Error {
     name = "Abort"
   };
+var te = class {
-var ee = class {
     static createInstance() {
+      if (typeof $loon < "u") return new Ae;
-      if (typeof $loon < "u") return new Ce;
       if (typeof $task < "u") throw new Error("QuantumultX is not supported");
+      return new le
-      return new se
     }
     request;
     response;
@@ -93,15 +93,15 @@
       $done({})
     }
     onerror(e) {
+      if (e instanceof se) {
-      if (e instanceof oe) {
         this.state.type = "abort";
         return
       }
+      if (this.state.type = "exit", e instanceof oe) {
+        e.code !== 0 && V.error(e.toString());
-      if (this.state.type = "exit", e instanceof ae) {
-        e.code !== 0 && x.error(e.toString());
         return
       }
+      V.error(e, this.toString())
-      x.error(e, this.toString())
     }
     end() {
       let e = this.state.type;
@@ -114,18 +114,18 @@
         method: e,
         url: t
       } = this.request, {
+        status: i,
-        status: n,
         body: r
       } = this.response;
       return JSON.stringify({
         method: e,
         url: t,
+        status: i,
-        status: n,
         body: r
       })
     }
   },
+  le = class extends te {
-  se = class extends ee {
     createRequest(e) {
       return Object.create(e, {
         bodyBytes: {
@@ -154,7 +154,7 @@
       if (Object.assign(this.argument, e), typeof $argument == "string") try {
         Object.assign(this.argument, JSON.parse($argument))
       } catch (t) {
+        V.log(t)
-        x.log(t)
       }
     }
     getVal(e) {
@@ -166,40 +166,40 @@
     fetch(e) {
       let {
         method: t,
+        body: i,
-        body: n,
         timeout: r = 5,
+        ...n
-        ...i
       } = e;
       return new Promise((d, o) => {
         $httpClient[t.toLowerCase()]({
+          ...n,
+          body: i,
+          "binary-mode": Ee(i),
-          ...i,
-          body: n,
-          "binary-mode": De(n),
           timeout: r
+        }, (l, s, u) => {
+          if (l) return o(l);
-        }, (s, l, u) => {
-          if (s) return o(s);
           d(this.createResponse({
+            ...s,
-            ...l,
             body: u
           }))
         })
       })
     }
+    notify(e = "", t = "", i = "", r = {}) {
-    notify(e = "", t = "", n = "", r = {}) {
       let {
+        openUrl: n,
-        openUrl: i,
         clipboard: d,
         mediaUrl: o,
+        dismiss: l,
+        sound: s = !0
-        dismiss: s,
-        sound: l = !0
       } = r, u = {
+        url: n,
-        url: i,
         text: d,
         "media-url": o,
+        "auto-dismiss": l,
+        sound: s
-        "auto-dismiss": s,
-        sound: l
       };
+      n ? u.action = "open-url" : d && (u.action = "clipboard"), $notification.post(e, t, i, u)
-      i ? u.action = "open-url" : d && (u.action = "clipboard"), $notification.post(e, t, n, u)
     }
     done(e) {
       $done({
@@ -212,7 +212,7 @@
       })
     }
   },
+  Ae = class extends le {
-  Ce = class extends se {
     createResponse(e) {
       return Object.create(e, {
         bodyBytes: {
@@ -239,57 +239,62 @@
     fetch(e) {
       return e.timeout = (e.timeout ?? 5) * 1e3, e.alpn = "h2", super.fetch(e)
     }
+    notify(e = "", t = "", i = "", r = {}) {
-    notify(e = "", t = "", n = "", r = {}) {
       let {
+        openUrl: n,
-        openUrl: i,
         mediaUrl: d,
         clipboard: o,
+        delay: l
+      } = r, s = {
+        openUrl: n,
-        delay: s
-      } = r, l = {
-        openUrl: i,
         mediaUrl: d,
         clipboard: o
       };
+      $notification.post(e, t, i, s, l)
-      $notification.post(e, t, n, l, s)
     }
     abort() {
       $done()
     }
   };
+var de = class {
-var le = class {
   middleware = [];
   use(e) {
     return this.middleware.push(e), this
   }
   run() {
+    let e = te.createInstance();
+    ae(this.middleware)(e).catch(t => e.onerror(t)).finally(() => e.end())
-    let e = ee.createInstance();
-    re(this.middleware)(e).catch(t => e.onerror(t)).finally(() => e.end())
   }
 };
+var ki = (a, e) => e().then(() => {
-var si = (a, e) => e().then(() => {
   a.state.type = "response"
 });
+var Bi = async (a, e) => {
-var li = async (a, e) => {
   let t = a.response.bodyBytes;
+  a.response.bodyBytes = t[0] ? Le(t.subarray(5)) : t.subarray(5), await e(), t = a.response.bodyBytes;
+  let i = t.length,
+    r = new Uint8Array(5 + i);
+  r[0] = 0, r[1] = i >>> 24, r[2] = i >>> 16 & 255, r[3] = i >>> 8 & 255, r[4] = i & 255, r.set(t, 5), a.response.bodyBytes = r
-  a.response.bodyBytes = t[0] ? Ee(t.subarray(5)) : t.subarray(5), await e(), t = a.response.bodyBytes;
-  let n = t.length,
-    r = new Uint8Array(5 + n);
-  r[0] = 0, r[1] = n >>> 24, r[2] = n >>> 16 & 255, r[3] = n >>> 8 & 255, r[4] = n & 255, r.set(t, 5), a.response.bodyBytes = r
 };
+var Ri = (a, e) => (t, i) => (t.setupArgument(a), e?.switchKeys && e.switchKeys.forEach(r => {
+  t.argument[r] = !!(t.argument[r] && t.argument[r] !== "#")
+}), V.setLevel(String(t.argument.logLevel)), V.debug("[Argument]", t.argument), i());
+var Ii = Ri({
-var di = a => (e, t) => (e.setupArgument(a), x.setLevel(String(e.argument.logLevel)), x.debug("[Argument]", e.argument), t());
-var fi = di({
     displayUpList: "show",
     purifyComment: !0,
     sponsorBlock: !0,
+    sponsorBlockHost: "bsb.prts.cc",
     optimizeCdn: !1,
     cdnHost: ""
+  }, {
+    switchKeys: ["sponsorBlock", "optimizeCdn"]
   }),
   Se = (a, e) => {
     a.state.biliVariant = "universal", a.state.biliVersion = 0, a.state.isDanmakuAirborneEffective = !1;
+    let i = (a.request.headers["user-agent"] || "").match(/bili-(?<variant>[^/]+)\/(?<version>\d+)/);
+    return i?.groups && (a.state.biliVariant = i.groups.variant, a.state.biliVersion = Number(i.groups.version)), a.state.biliVersion < 917e5 && (a.state.isDanmakuAirborneEffective = !0), e()
-    let n = (a.request.headers["user-agent"] || "").match(/bili-(?<variant>[^/]+)\/(?<version>\d+)/);
-    return n?.groups && (a.state.biliVariant = n.groups.variant, a.state.biliVersion = Number(n.groups.version)), a.state.biliVersion < 917e5 && (a.state.isDanmakuAirborneEffective = !0), e()
   },
+  Ni = (a, e) => e().then(() => {
-  ui = (a, e) => e().then(() => {
     if (a.response.trailers !== void 0 || a.request.headers.te !== "trailers") return;
     let t = a.response.headers;
     Object.hasOwn(t, "grpc-status") || (a.response.headers = {
@@ -297,21 +302,21 @@
       "grpc-status": "0"
     })
   });
+var ne = class {
-var te = class {
   path;
   methods;
   stack;
+  constructor(e, t, i) {
+    this.path = e, this.methods = t, this.stack = i
-  constructor(e, t, n) {
-    this.path = e, this.methods = t, this.stack = n
   }
 };
+var Pr = (a, e) => e.path === a.path,
+  Ti = (a, e) => e.request.url.endsWith(a.path);
+var fe = class {
-var ur = (a, e) => e.path === a.path,
-  ci = (a, e) => e.request.url.endsWith(a.path);
-var de = class {
   stack = [];
   matchPath;
   constructor(e = {}) {
+    this.matchPath = e.matchPath || Pr
-    this.matchPath = e.matchPath || ur
   }
   use(...e) {
     return this.register("", [], e)
@@ -324,11 +329,11 @@
   }
   routes() {
     return (e, t) => {
+      let i = this.match(e);
+      if (!i.route) return t();
-      let n = this.match(e);
-      if (!n.route) return t();
       e.state.route = !0;
+      let r = i.pathAndMethod.flatMap(n => n.stack);
+      return ae(r)(e, t)
-      let r = n.pathAndMethod.flatMap(i => i.stack);
-      return re(r)(e, t)
     }
   }
   notFound() {
@@ -342,18 +347,18 @@
       pathAndMethod: [],
       route: !1
     };
+    for (let i of this.stack)(i.path === "" || this.matchPath(i, e)) && (t.path.push(i), (i.methods.length === 0 || i.methods.includes(e.method)) && (t.pathAndMethod.push(i), i.methods.length > 0 && (t.route = !0)));
-    for (let n of this.stack)(n.path === "" || this.matchPath(n, e)) && (t.path.push(n), (n.methods.length === 0 || n.methods.includes(e.method)) && (t.pathAndMethod.push(n), n.methods.length > 0 && (t.route = !0)));
     return t
   }
+  register(e, t, i) {
-  register(e, t, n) {
     if (Array.isArray(e))
+      for (let r of e) this.stack.push(new ne(r, t, i));
+    else this.stack.push(new ne(e, t, i));
-      for (let r of e) this.stack.push(new te(r, t, n));
-    else this.stack.push(new te(e, t, n));
     return this
   }
 };
 
+function ue(a) {
-function fe(a) {
   let e = typeof a;
   if (e == "object") {
     if (Array.isArray(a)) return "array";
@@ -362,24 +367,24 @@
   return e
 }
 
+function Ui(a) {
-function pi(a) {
   return a !== null && typeof a == "object" && !Array.isArray(a)
 }
+var S = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/".split(""),
+  pe = [];
+for (let a = 0; a < S.length; a++) pe[S[a].charCodeAt(0)] = a;
+pe[45] = S.indexOf("+");
+pe[95] = S.indexOf("/");
-var A = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/".split(""),
-  ue = [];
-for (let a = 0; a < A.length; a++) ue[A[a].charCodeAt(0)] = a;
-ue[45] = A.indexOf("+");
-ue[95] = A.indexOf("/");
 
+function Pi(a) {
-function mi(a) {
   let e = a.length * 3 / 4;
   a[a.length - 2] == "=" ? e -= 2 : a[a.length - 1] == "=" && (e -= 1);
   let t = new Uint8Array(e),
+    i = 0,
-    n = 0,
     r = 0,
+    n, d = 0;
-    i, d = 0;
   for (let o = 0; o < a.length; o++) {
+    if (n = pe[a.charCodeAt(o)], n === void 0) switch (a[o]) {
-    if (i = ue[a.charCodeAt(o)], i === void 0) switch (a[o]) {
       case "=":
         r = 0;
       case `
@@ -393,139 +398,139 @@
     }
     switch (r) {
       case 0:
+        d = n, r = 1;
-        d = i, r = 1;
         break;
       case 1:
+        t[i++] = d << 2 | (n & 48) >> 4, d = n, r = 2;
-        t[n++] = d << 2 | (i & 48) >> 4, d = i, r = 2;
         break;
       case 2:
+        t[i++] = (d & 15) << 4 | (n & 60) >> 2, d = n, r = 3;
-        t[n++] = (d & 15) << 4 | (i & 60) >> 2, d = i, r = 3;
         break;
       case 3:
+        t[i++] = (d & 3) << 6 | n, r = 0;
-        t[n++] = (d & 3) << 6 | i, r = 0;
         break
     }
   }
   if (r == 1) throw Error("invalid base64 string.");
+  return t.subarray(0, i)
-  return t.subarray(0, n)
 }
 
+function Vi(a) {
-function yi(a) {
   let e = "",
     t = 0,
+    i, r = 0;
+  for (let n = 0; n < a.length; n++) switch (i = a[n], t) {
-    n, r = 0;
-  for (let i = 0; i < a.length; i++) switch (n = a[i], t) {
     case 0:
+      e += S[i >> 2], r = (i & 3) << 4, t = 1;
-      e += A[n >> 2], r = (n & 3) << 4, t = 1;
       break;
     case 1:
+      e += S[r | i >> 4], r = (i & 15) << 2, t = 2;
-      e += A[r | n >> 4], r = (n & 15) << 2, t = 2;
       break;
     case 2:
+      e += S[r | i >> 6], e += S[i & 63], t = 0;
-      e += A[r | n >> 6], e += A[n & 63], t = 0;
       break
   }
+  return t && (e += S[r], e += "=", t == 1 && (e += "=")), e
-  return t && (e += A[r], e += "=", t == 1 && (e += "=")), e
 }
+var p;
-var c;
 (function(a) {
+  a.symbol = Symbol.for("protobuf-ts/unknown"), a.onRead = (t, i, r, n, d) => {
+    (e(i) ? i[a.symbol] : i[a.symbol] = []).push({
-  a.symbol = Symbol.for("protobuf-ts/unknown"), a.onRead = (t, n, r, i, d) => {
-    (e(n) ? n[a.symbol] : n[a.symbol] = []).push({
       no: r,
+      wireType: n,
-      wireType: i,
       data: d
     })
+  }, a.onWrite = (t, i, r) => {
-  }, a.onWrite = (t, n, r) => {
     for (let {
+        no: n,
-        no: i,
         wireType: d,
         data: o
       }
+      of a.list(i)) r.tag(n, d).raw(o)
+  }, a.list = (t, i) => {
-      of a.list(n)) r.tag(i, d).raw(o)
-  }, a.list = (t, n) => {
     if (e(t)) {
       let r = t[a.symbol];
+      return i ? r.filter(n => n.no == i) : r
-      return n ? r.filter(i => i.no == n) : r
     }
     return []
+  }, a.last = (t, i) => a.list(t, i).slice(-1)[0];
-  }, a.last = (t, n) => a.list(t, n).slice(-1)[0];
   let e = t => t && Array.isArray(t[a.symbol])
+})(p || (p = {}));
-})(c || (c = {}));
 var f;
 (function(a) {
   a[a.Varint = 0] = "Varint", a[a.Bit64 = 1] = "Bit64", a[a.LengthDelimited = 2] = "LengthDelimited", a[a.StartGroup = 3] = "StartGroup", a[a.EndGroup = 4] = "EndGroup", a[a.Bit32 = 5] = "Bit32"
 })(f || (f = {}));
 
+function Wi() {
-function hi() {
   let a = 0,
     e = 0;
+  for (let i = 0; i < 28; i += 7) {
-  for (let n = 0; n < 28; n += 7) {
     let r = this.buf[this.pos++];
+    if (a |= (r & 127) << i, (r & 128) == 0) return this.assertBounds(), [a, e]
-    if (a |= (r & 127) << n, (r & 128) == 0) return this.assertBounds(), [a, e]
   }
   let t = this.buf[this.pos++];
   if (a |= (t & 15) << 28, e = (t & 112) >> 4, (t & 128) == 0) return this.assertBounds(), [a, e];
+  for (let i = 3; i <= 31; i += 7) {
-  for (let n = 3; n <= 31; n += 7) {
     let r = this.buf[this.pos++];
+    if (e |= (r & 127) << i, (r & 128) == 0) return this.assertBounds(), [a, e]
-    if (e |= (r & 127) << n, (r & 128) == 0) return this.assertBounds(), [a, e]
   }
   throw new Error("invalid varint")
 }
 
+function ye(a, e, t) {
+  for (let n = 0; n < 28; n = n + 7) {
+    let d = a >>> n,
-function pe(a, e, t) {
-  for (let i = 0; i < 28; i = i + 7) {
-    let d = a >>> i,
       o = !(!(d >>> 7) && e == 0),
+      l = (o ? d | 128 : d) & 255;
+    if (t.push(l), !o) return
-      s = (o ? d | 128 : d) & 255;
-    if (t.push(s), !o) return
   }
+  let i = a >>> 28 & 15 | (e & 7) << 4,
-  let n = a >>> 28 & 15 | (e & 7) << 4,
     r = e >> 3 != 0;
+  if (t.push((r ? i | 128 : i) & 255), !!r) {
+    for (let n = 3; n < 31; n = n + 7) {
+      let d = e >>> n,
-  if (t.push((r ? n | 128 : n) & 255), !!r) {
-    for (let i = 3; i < 31; i = i + 7) {
-      let d = e >>> i,
         o = !!(d >>> 7),
+        l = (o ? d | 128 : d) & 255;
+      if (t.push(l), !o) return
-        s = (o ? d | 128 : d) & 255;
-      if (t.push(s), !o) return
     }
     t.push(e >>> 31 & 1)
   }
 }
 var ce = 65536 * 65536;
 
+function Me(a) {
-function Ae(a) {
   let e = a[0] == "-";
   e && (a = a.slice(1));
   let t = 1e6,
+    i = 0,
-    n = 0,
     r = 0;
 
+  function n(d, o) {
+    let l = Number(a.slice(d, o));
+    r *= t, i = i * t + l, i >= ce && (r = r + (i / ce | 0), i = i % ce)
-  function i(d, o) {
-    let s = Number(a.slice(d, o));
-    r *= t, n = n * t + s, n >= ce && (r = r + (n / ce | 0), n = n % ce)
   }
+  return n(-24, -18), n(-18, -12), n(-12, -6), n(-6), [e, i, r]
-  return i(-24, -18), i(-18, -12), i(-12, -6), i(-6), [e, n, r]
 }
 
 function me(a, e) {
   if (e >>> 0 <= 2097151) return "" + (ce * e + (a >>> 0));
   let t = a & 16777215,
+    i = (a >>> 24 | e << 8) >>> 0 & 16777215,
-    n = (a >>> 24 | e << 8) >>> 0 & 16777215,
     r = e >> 16 & 65535,
+    n = t + i * 6777216 + r * 6710656,
+    d = i + r * 8147497,
-    i = t + n * 6777216 + r * 6710656,
-    d = n + r * 8147497,
     o = r * 2,
+    l = 1e7;
+  n >= l && (d += Math.floor(n / l), n %= l), d >= l && (o += Math.floor(d / l), d %= l);
-    s = 1e7;
-  i >= s && (d += Math.floor(i / s), i %= s), d >= s && (o += Math.floor(d / s), d %= s);
 
+  function s(u, w) {
-  function l(u, w) {
     let g = u ? String(u) : "";
     return w ? "0000000".slice(g.length) + g : g
   }
+  return s(o, 0) + s(d, o) + s(n, 1)
-  return l(o, 0) + l(d, o) + l(i, 1)
 }
 
+function Fe(a, e) {
-function Le(a, e) {
   if (a >= 0) {
     for (; a > 127;) e.push(a & 127 | 128), a = a >>> 7;
     e.push(a)
@@ -535,7 +540,7 @@
   }
 }
 
+function Oi() {
-function bi() {
   let a = this.buf[this.pos++],
     e = a & 127;
   if ((a & 128) == 0) return this.assertBounds(), e;
@@ -550,7 +555,7 @@
 }
 var k;
 
+function Vr() {
-function cr() {
   let a = new DataView(new ArrayBuffer(8));
   k = globalThis.BigInt !== void 0 && typeof a.getBigInt64 == "function" && typeof a.getBigUint64 == "function" && typeof a.setBigInt64 == "function" && typeof a.setBigUint64 == "function" ? {
     MIN: BigInt("-9223372036854775808"),
@@ -561,15 +566,15 @@
     V: a
   } : void 0
 }
+Vr();
-cr();
 
+function xi(a) {
-function gi(a) {
   if (!a) throw new Error("BigInt unavailable, see https://github.com/timostamm/protobuf-ts/blob/v1.0.8/MANUAL.md#bigint-support")
 }
+var Di = /^-?[0-9]+$/,
+  be = 4294967296,
+  he = 2147483648,
+  ge = class {
-var wi = /^-?[0-9]+$/,
-  he = 4294967296,
-  ye = 2147483648,
-  be = class {
     constructor(e, t) {
       this.lo = e | 0, this.hi = t | 0
     }
@@ -577,12 +582,12 @@
       return this.lo == 0 && this.hi == 0
     }
     toNumber() {
+      let e = this.hi * be + (this.lo >>> 0);
-      let e = this.hi * he + (this.lo >>> 0);
       if (!Number.isSafeInteger(e)) throw new Error("cannot convert to safe number");
       return e
     }
   },
+  N = class a extends ge {
-  I = class a extends be {
     static from(e) {
       if (k) switch (typeof e) {
         case "string":
@@ -600,15 +605,15 @@
       } else switch (typeof e) {
         case "string":
           if (e == "0") return this.ZERO;
+          if (e = e.trim(), !Di.test(e)) throw new Error("string is no integer");
+          let [t, i, r] = Me(e);
-          if (e = e.trim(), !wi.test(e)) throw new Error("string is no integer");
-          let [t, n, r] = Ae(e);
           if (t) throw new Error("signed value for ulong");
+          return new a(i, r);
-          return new a(n, r);
         case "number":
           if (e == 0) return this.ZERO;
           if (!Number.isSafeInteger(e)) throw new Error("number is no integer");
           if (e < 0) throw new Error("signed value for ulong");
+          return new a(e, e / be)
-          return new a(e, e / he)
       }
       throw new Error("unknown value " + typeof e)
     }
@@ -616,11 +621,11 @@
       return k ? this.toBigInt().toString() : me(this.lo, this.hi)
     }
     toBigInt() {
+      return xi(k), k.V.setInt32(0, this.lo, !0), k.V.setInt32(4, this.hi, !0), k.V.getBigUint64(0, !0)
-      return gi(k), k.V.setInt32(0, this.lo, !0), k.V.setInt32(4, this.hi, !0), k.V.getBigUint64(0, !0)
     }
   };
+N.ZERO = new N(0, 0);
+var R = class a extends ge {
-I.ZERO = new I(0, 0);
-var R = class a extends be {
   static from(e) {
     if (k) switch (typeof e) {
       case "string":
@@ -638,22 +643,22 @@
     } else switch (typeof e) {
       case "string":
         if (e == "0") return this.ZERO;
+        if (e = e.trim(), !Di.test(e)) throw new Error("string is no integer");
+        let [t, i, r] = Me(e);
-        if (e = e.trim(), !wi.test(e)) throw new Error("string is no integer");
-        let [t, n, r] = Ae(e);
         if (t) {
+          if (r > he || r == he && i != 0) throw new Error("signed long too small")
+        } else if (r >= he) throw new Error("signed long too large");
+        let n = new a(i, r);
+        return t ? n.negate() : n;
-          if (r > ye || r == ye && n != 0) throw new Error("signed long too small")
-        } else if (r >= ye) throw new Error("signed long too large");
-        let i = new a(n, r);
-        return t ? i.negate() : i;
       case "number":
         if (e == 0) return this.ZERO;
         if (!Number.isSafeInteger(e)) throw new Error("number is no integer");
+        return e > 0 ? new a(e, e / be) : new a(-e, -e / be).negate()
-        return e > 0 ? new a(e, e / he) : new a(-e, -e / he).negate()
     }
     throw new Error("unknown value " + typeof e)
   }
   isNegative() {
+    return (this.hi & he) !== 0
-    return (this.hi & ye) !== 0
   }
   negate() {
     let e = ~this.hi,
@@ -669,21 +674,21 @@
     return me(this.lo, this.hi)
   }
   toBigInt() {
+    return xi(k), k.V.setInt32(0, this.lo, !0), k.V.setInt32(4, this.hi, !0), k.V.getBigInt64(0, !0)
-    return gi(k), k.V.setInt32(0, this.lo, !0), k.V.setInt32(4, this.hi, !0), k.V.getBigInt64(0, !0)
   }
 };
 R.ZERO = new R(0, 0);
+var Ci = {
-var ki = {
   readUnknownField: !0,
+  readerFactory: a => new ve(a)
-  readerFactory: a => new Me(a)
 };
 
+function Ei(a) {
+  return a ? Object.assign(Object.assign({}, Ci), a) : Ci
-function Bi(a) {
-  return a ? Object.assign(Object.assign({}, ki), a) : ki
 }
+var ve = class {
-var Me = class {
   constructor(e, t) {
+    this.varint64 = Wi, this.uint32 = Oi, this.buf = e, this.len = e.length, this.pos = 0, this.view = new DataView(e.buffer, e.byteOffset, e.byteLength), this.textDecoder = t ?? new TextDecoder("utf-8", {
-    this.varint64 = hi, this.uint32 = bi, this.buf = e, this.len = e.length, this.pos = 0, this.view = new DataView(e.buffer, e.byteOffset, e.byteLength), this.textDecoder = t ?? new TextDecoder("utf-8", {
       fatal: !0,
       ignoreBOM: !0
     })
@@ -691,9 +696,9 @@
   tag() {
     let e = this.uint32(),
       t = e >>> 3,
+      i = e & 7;
+    if (t <= 0 || i < 0 || i > 5) throw new Error("illegal tag: field no " + t + " wire type " + i);
+    return [t, i]
-      n = e & 7;
-    if (t <= 0 || n < 0 || n > 5) throw new Error("illegal tag: field no " + t + " wire type " + n);
-    return [t, n]
   }
   skip(e) {
     let t = this.pos;
@@ -707,8 +712,8 @@
         this.pos += 4;
         break;
       case f.LengthDelimited:
+        let i = this.uint32();
+        this.pos += i;
-        let n = this.uint32();
-        this.pos += n;
         break;
       case f.StartGroup:
         let r;
@@ -734,11 +739,11 @@
     return new R(...this.varint64())
   }
   uint64() {
+    return new N(...this.varint64())
-    return new I(...this.varint64())
   }
   sint64() {
+    let [e, t] = this.varint64(), i = -(e & 1);
+    return e = (e >>> 1 | (t & 1) << 31) ^ i, t = t >>> 1 ^ i, new R(e, t)
-    let [e, t] = this.varint64(), n = -(e & 1);
-    return e = (e >>> 1 | (t & 1) << 31) ^ n, t = t >>> 1 ^ n, new R(e, t)
   }
   bool() {
     let [e, t] = this.varint64();
@@ -751,7 +756,7 @@
     return this.view.getInt32((this.pos += 4) - 4, !0)
   }
   fixed64() {
+    return new N(this.sfixed32(), this.sfixed32())
-    return new I(this.sfixed32(), this.sfixed32())
   }
   sfixed64() {
     return new R(this.sfixed32(), this.sfixed32())
@@ -775,35 +780,35 @@
 function b(a, e) {
   if (!a) throw new Error(e)
 }
+var Wr = 34028234663852886e22,
+  Or = -34028234663852886e22,
+  xr = 4294967295,
+  Dr = 2147483647,
+  Cr = -2147483648;
-var pr = 34028234663852886e22,
-  mr = -34028234663852886e22,
-  yr = 4294967295,
-  hr = 2147483647,
-  br = -2147483648;
 
+function v(a) {
-function M(a) {
   if (typeof a != "number") throw new Error("invalid int 32: " + typeof a);
+  if (!Number.isInteger(a) || a > Dr || a < Cr) throw new Error("invalid int 32: " + a)
-  if (!Number.isInteger(a) || a > hr || a < br) throw new Error("invalid int 32: " + a)
 }
 
+function j(a) {
-function $(a) {
   if (typeof a != "number") throw new Error("invalid uint 32: " + typeof a);
+  if (!Number.isInteger(a) || a > xr || a < 0) throw new Error("invalid uint 32: " + a)
-  if (!Number.isInteger(a) || a > yr || a < 0) throw new Error("invalid uint 32: " + a)
 }
 
+function J(a) {
-function H(a) {
   if (typeof a != "number") throw new Error("invalid float 32: " + typeof a);
+  if (Number.isFinite(a) && (a > Wr || a < Or)) throw new Error("invalid float 32: " + a)
-  if (Number.isFinite(a) && (a > pr || a < mr)) throw new Error("invalid float 32: " + a)
 }
+var Li = {
-var Ri = {
   writeUnknownFields: !0,
+  writerFactory: () => new $e
-  writerFactory: () => new Fe
 };
 
+function Ai(a) {
+  return a ? Object.assign(Object.assign({}, Li), a) : Li
-function Ii(a) {
-  return a ? Object.assign(Object.assign({}, Ri), a) : Ri
 }
+var $e = class {
-var Fe = class {
   constructor(e) {
     this.stack = [], this.textEncoder = e ?? new TextEncoder, this.chunks = [], this.buf = []
   }
@@ -812,8 +817,8 @@
     let e = 0;
     for (let r = 0; r < this.chunks.length; r++) e += this.chunks[r].length;
     let t = new Uint8Array(e),
+      i = 0;
+    for (let r = 0; r < this.chunks.length; r++) t.set(this.chunks[r], i), i += this.chunks[r].length;
-      n = 0;
-    for (let r = 0; r < this.chunks.length; r++) t.set(this.chunks[r], n), n += this.chunks[r].length;
     return this.chunks = [], t
   }
   fork() {
@@ -835,11 +840,11 @@
     return this.buf.length && (this.chunks.push(new Uint8Array(this.buf)), this.buf = []), this.chunks.push(e), this
   }
   uint32(e) {
+    for (j(e); e > 127;) this.buf.push(e & 127 | 128), e = e >>> 7;
-    for ($(e); e > 127;) this.buf.push(e & 127 | 128), e = e >>> 7;
     return this.buf.push(e), this
   }
   int32(e) {
+    return v(e), Fe(e, this.buf), this
-    return M(e), Le(e, this.buf), this
   }
   bool(e) {
     return this.buf.push(e ? 1 : 0), this
@@ -852,7 +857,7 @@
     return this.uint32(t.byteLength), this.raw(t)
   }
   float(e) {
+    J(e);
-    H(e);
     let t = new Uint8Array(4);
     return new DataView(t.buffer).setFloat32(0, e, !0), this.raw(t)
   }
@@ -861,93 +866,93 @@
     return new DataView(t.buffer).setFloat64(0, e, !0), this.raw(t)
   }
   fixed32(e) {
+    j(e);
-    $(e);
     let t = new Uint8Array(4);
     return new DataView(t.buffer).setUint32(0, e, !0), this.raw(t)
   }
   sfixed32(e) {
+    v(e);
-    M(e);
     let t = new Uint8Array(4);
     return new DataView(t.buffer).setInt32(0, e, !0), this.raw(t)
   }
   sint32(e) {
+    return v(e), e = (e << 1 ^ e >> 31) >>> 0, Fe(e, this.buf), this
-    return M(e), e = (e << 1 ^ e >> 31) >>> 0, Le(e, this.buf), this
   }
   sfixed64(e) {
     let t = new Uint8Array(8),
+      i = new DataView(t.buffer),
-      n = new DataView(t.buffer),
       r = R.from(e);
+    return i.setInt32(0, r.lo, !0), i.setInt32(4, r.hi, !0), this.raw(t)
-    return n.setInt32(0, r.lo, !0), n.setInt32(4, r.hi, !0), this.raw(t)
   }
   fixed64(e) {
     let t = new Uint8Array(8),
+      i = new DataView(t.buffer),
+      r = N.from(e);
+    return i.setInt32(0, r.lo, !0), i.setInt32(4, r.hi, !0), this.raw(t)
-      n = new DataView(t.buffer),
-      r = I.from(e);
-    return n.setInt32(0, r.lo, !0), n.setInt32(4, r.hi, !0), this.raw(t)
   }
   int64(e) {
     let t = R.from(e);
+    return ye(t.lo, t.hi, this.buf), this
-    return pe(t.lo, t.hi, this.buf), this
   }
   sint64(e) {
     let t = R.from(e),
+      i = t.hi >> 31,
+      r = t.lo << 1 ^ i,
+      n = (t.hi << 1 | t.lo >>> 31) ^ i;
+    return ye(r, n, this.buf), this
-      n = t.hi >> 31,
-      r = t.lo << 1 ^ n,
-      i = (t.hi << 1 | t.lo >>> 31) ^ n;
-    return pe(r, i, this.buf), this
   }
   uint64(e) {
+    let t = N.from(e);
+    return ye(t.lo, t.hi, this.buf), this
-    let t = I.from(e);
-    return pe(t.lo, t.hi, this.buf), this
   }
 };
+var Si = {
-var Ni = {
     emitDefaultValues: !1,
     enumAsInteger: !1,
     useProtoFieldName: !1,
     prettySpaces: 0
   },
+  Mi = {
-  Ti = {
     ignoreUnknownFields: !1
   };
 
+function Fi(a) {
+  return a ? Object.assign(Object.assign({}, Mi), a) : Mi
-function Ui(a) {
-  return a ? Object.assign(Object.assign({}, Ti), a) : Ti
 }
 
+function vi(a) {
+  return a ? Object.assign(Object.assign({}, Si), a) : Si
-function Pi(a) {
-  return a ? Object.assign(Object.assign({}, Ni), a) : Ni
 }
+var we = Symbol.for("protobuf-ts/message-type");
-var ge = Symbol.for("protobuf-ts/message-type");
 
+function je(a) {
-function ve(a) {
   let e = !1,
     t = [];
+  for (let i = 0; i < a.length; i++) {
+    let r = a.charAt(i);
+    r == "_" ? e = !0 : /\d/.test(r) ? (t.push(r), e = !0) : e ? (t.push(r.toUpperCase()), e = !1) : i == 0 ? t.push(r.toLowerCase()) : t.push(r)
-  for (let n = 0; n < a.length; n++) {
-    let r = a.charAt(n);
-    r == "_" ? e = !0 : /\d/.test(r) ? (t.push(r), e = !0) : e ? (t.push(r.toUpperCase()), e = !1) : n == 0 ? t.push(r.toLowerCase()) : t.push(r)
   }
   return t.join("")
 }
+var c;
-var p;
 (function(a) {
   a[a.DOUBLE = 1] = "DOUBLE", a[a.FLOAT = 2] = "FLOAT", a[a.INT64 = 3] = "INT64", a[a.UINT64 = 4] = "UINT64", a[a.INT32 = 5] = "INT32", a[a.FIXED64 = 6] = "FIXED64", a[a.FIXED32 = 7] = "FIXED32", a[a.BOOL = 8] = "BOOL", a[a.STRING = 9] = "STRING", a[a.BYTES = 12] = "BYTES", a[a.UINT32 = 13] = "UINT32", a[a.SFIXED32 = 15] = "SFIXED32", a[a.SFIXED64 = 16] = "SFIXED64", a[a.SINT32 = 17] = "SINT32", a[a.SINT64 = 18] = "SINT64"
+})(c || (c = {}));
-})(p || (p = {}));
 var U;
 (function(a) {
   a[a.BIGINT = 0] = "BIGINT", a[a.STRING = 1] = "STRING", a[a.NUMBER = 2] = "NUMBER"
 })(U || (U = {}));
+var ie;
-var ne;
 (function(a) {
   a[a.NO = 0] = "NO", a[a.PACKED = 1] = "PACKED", a[a.UNPACKED = 2] = "UNPACKED"
+})(ie || (ie = {}));
-})(ne || (ne = {}));
 
+function $i(a) {
+  var e, t, i, r;
+  return a.localName = (e = a.localName) !== null && e !== void 0 ? e : je(a.name), a.jsonName = (t = a.jsonName) !== null && t !== void 0 ? t : je(a.name), a.repeat = (i = a.repeat) !== null && i !== void 0 ? i : ie.NO, a.opt = (r = a.opt) !== null && r !== void 0 ? r : a.repeat || a.oneof ? !1 : a.kind == "message", a
-function xi(a) {
-  var e, t, n, r;
-  return a.localName = (e = a.localName) !== null && e !== void 0 ? e : ve(a.name), a.jsonName = (t = a.jsonName) !== null && t !== void 0 ? t : ve(a.name), a.repeat = (n = a.repeat) !== null && n !== void 0 ? n : ne.NO, a.opt = (r = a.opt) !== null && r !== void 0 ? r : a.repeat || a.oneof ? !1 : a.kind == "message", a
 }
 
+function ji(a) {
-function Wi(a) {
   if (typeof a != "object" || a === null || !a.hasOwnProperty("oneofKind")) return !1;
   switch (typeof a.oneofKind) {
     case "string":
@@ -958,7 +963,7 @@
       return !1
   }
 }
+var ke = class {
-var we = class {
   constructor(e) {
     var t;
     this.fields = (t = e.fields) !== null && t !== void 0 ? t : []
@@ -967,9 +972,9 @@
     if (this.data) return;
     let e = [],
       t = [],
+      i = [];
-      n = [];
     for (let r of this.fields)
+      if (r.oneof) i.includes(r.oneof) || (i.push(r.oneof), e.push(r.oneof), t.push(r.oneof));
-      if (r.oneof) n.includes(r.oneof) || (n.push(r.oneof), e.push(r.oneof), t.push(r.oneof));
       else switch (t.push(r.localName), r.kind) {
         case "scalar":
         case "enum":
@@ -985,37 +990,37 @@
     this.data = {
       req: e,
       known: t,
+      oneofs: Object.values(i)
-      oneofs: Object.values(n)
     }
   }
+  is(e, t, i = !1) {
-  is(e, t, n = !1) {
     if (t < 0) return !0;
     if (e == null || typeof e != "object") return !1;
     this.prepare();
     let r = Object.keys(e),
+      n = this.data;
+    if (r.length < n.req.length || n.req.some(d => !r.includes(d)) || !i && r.some(d => !n.known.includes(d))) return !1;
-      i = this.data;
-    if (r.length < i.req.length || i.req.some(d => !r.includes(d)) || !n && r.some(d => !i.known.includes(d))) return !1;
     if (t < 1) return !0;
+    for (let d of n.oneofs) {
-    for (let d of i.oneofs) {
       let o = e[d];
+      if (!ji(o)) return !1;
-      if (!Wi(o)) return !1;
       if (o.oneofKind === void 0) continue;
+      let l = this.fields.find(s => s.localName === o.oneofKind);
+      if (!l || !this.field(o[o.oneofKind], l, i, t)) return !1
-      let s = this.fields.find(l => l.localName === o.oneofKind);
-      if (!s || !this.field(o[o.oneofKind], s, n, t)) return !1
     }
     for (let d of this.fields)
+      if (d.oneof === void 0 && !this.field(e[d.localName], d, i, t)) return !1;
-      if (d.oneof === void 0 && !this.field(e[d.localName], d, n, t)) return !1;
     return !0
   }
+  field(e, t, i, r) {
+    let n = t.repeat;
-  field(e, t, n, r) {
-    let i = t.repeat;
     switch (t.kind) {
       case "scalar":
+        return e === void 0 ? t.opt : n ? this.scalars(e, t.T, r, t.L) : this.scalar(e, t.T, t.L);
-        return e === void 0 ? t.opt : i ? this.scalars(e, t.T, r, t.L) : this.scalar(e, t.T, t.L);
       case "enum":
+        return e === void 0 ? t.opt : n ? this.scalars(e, c.INT32, r) : this.scalar(e, c.INT32);
-        return e === void 0 ? t.opt : i ? this.scalars(e, p.INT32, r) : this.scalar(e, p.INT32);
       case "message":
+        return e === void 0 ? !0 : n ? this.messages(e, t.T(), i, r) : this.message(e, t.T(), i, r);
-        return e === void 0 ? !0 : i ? this.messages(e, t.T(), n, r) : this.message(e, t.T(), n, r);
       case "map":
         if (typeof e != "object" || e === null) return !1;
         if (r < 2) return !0;
@@ -1024,37 +1029,37 @@
           case "scalar":
             return this.scalars(Object.values(e), t.V.T, r, t.V.L);
           case "enum":
+            return this.scalars(Object.values(e), c.INT32, r);
-            return this.scalars(Object.values(e), p.INT32, r);
           case "message":
+            return this.messages(Object.values(e), t.V.T(), i, r)
-            return this.messages(Object.values(e), t.V.T(), n, r)
         }
         break
     }
     return !0
   }
+  message(e, t, i, r) {
+    return i ? t.isAssignable(e, r) : t.is(e, r)
-  message(e, t, n, r) {
-    return n ? t.isAssignable(e, r) : t.is(e, r)
   }
+  messages(e, t, i, r) {
-  messages(e, t, n, r) {
     if (!Array.isArray(e)) return !1;
     if (r < 2) return !0;
+    if (i) {
+      for (let n = 0; n < e.length && n < r; n++)
+        if (!t.isAssignable(e[n], r - 1)) return !1
-    if (n) {
-      for (let i = 0; i < e.length && i < r; i++)
-        if (!t.isAssignable(e[i], r - 1)) return !1
     } else
+      for (let n = 0; n < e.length && n < r; n++)
+        if (!t.is(e[n], r - 1)) return !1;
-      for (let i = 0; i < e.length && i < r; i++)
-        if (!t.is(e[i], r - 1)) return !1;
     return !0
   }
+  scalar(e, t, i) {
-  scalar(e, t, n) {
     let r = typeof e;
     switch (t) {
+      case c.UINT64:
+      case c.FIXED64:
+      case c.INT64:
+      case c.SFIXED64:
+      case c.SINT64:
+        switch (i) {
-      case p.UINT64:
-      case p.FIXED64:
-      case p.INT64:
-      case p.SFIXED64:
-      case p.SINT64:
-        switch (n) {
           case U.BIGINT:
             return r == "bigint";
           case U.NUMBER:
@@ -1062,41 +1067,41 @@
           default:
             return r == "string"
         }
+      case c.BOOL:
-      case p.BOOL:
         return r == "boolean";
+      case c.STRING:
-      case p.STRING:
         return r == "string";
+      case c.BYTES:
-      case p.BYTES:
         return e instanceof Uint8Array;
+      case c.DOUBLE:
+      case c.FLOAT:
-      case p.DOUBLE:
-      case p.FLOAT:
         return r == "number" && !isNaN(e);
       default:
         return r == "number" && Number.isInteger(e)
     }
   }
+  scalars(e, t, i, r) {
-  scalars(e, t, n, r) {
     if (!Array.isArray(e)) return !1;
+    if (i < 2) return !0;
-    if (n < 2) return !0;
     if (Array.isArray(e)) {
+      for (let n = 0; n < e.length && n < i; n++)
+        if (!this.scalar(e[n], t, r)) return !1
-      for (let i = 0; i < e.length && i < n; i++)
-        if (!this.scalar(e[i], t, r)) return !1
     }
     return !0
   }
+  mapKeys(e, t, i) {
-  mapKeys(e, t, n) {
     let r = Object.keys(e);
     switch (t) {
+      case c.INT32:
+      case c.FIXED32:
+      case c.SFIXED32:
+      case c.SINT32:
+      case c.UINT32:
+        return this.scalars(r.slice(0, i).map(n => parseInt(n)), t, i);
+      case c.BOOL:
+        return this.scalars(r.slice(0, i).map(n => n == "true" ? !0 : n == "false" ? !1 : n), t, i);
-      case p.INT32:
-      case p.FIXED32:
-      case p.SFIXED32:
-      case p.SINT32:
-      case p.UINT32:
-        return this.scalars(r.slice(0, n).map(i => parseInt(i)), t, n);
-      case p.BOOL:
-        return this.scalars(r.slice(0, n).map(i => i == "true" ? !0 : i == "false" ? !1 : i), t, n);
       default:
+        return this.scalars(r, t, i, U.STRING)
-        return this.scalars(r, t, n, U.STRING)
     }
   }
 };
@@ -1111,7 +1116,7 @@
       return a.toString()
   }
 }
+var Be = class {
-var ke = class {
   constructor(e) {
     this.info = e
   }
@@ -1120,46 +1125,46 @@
     if (this.fMap === void 0) {
       this.fMap = {};
       let t = (e = this.info.fields) !== null && e !== void 0 ? e : [];
+      for (let i of t) this.fMap[i.name] = i, this.fMap[i.jsonName] = i, this.fMap[i.localName] = i
-      for (let n of t) this.fMap[n.name] = n, this.fMap[n.jsonName] = n, this.fMap[n.localName] = n
     }
   }
+  assert(e, t, i) {
-  assert(e, t, n) {
     if (!e) {
+      let r = ue(i);
+      throw (r == "number" || r == "boolean") && (r = i.toString()), new Error(`Cannot parse JSON ${r} for ${this.info.typeName}#${t}`)
-      let r = fe(n);
-      throw (r == "number" || r == "boolean") && (r = n.toString()), new Error(`Cannot parse JSON ${r} for ${this.info.typeName}#${t}`)
     }
   }
+  read(e, t, i) {
-  read(e, t, n) {
     this.prepare();
     let r = [];
+    for (let [n, d] of Object.entries(e)) {
+      let o = this.fMap[n];
-    for (let [i, d] of Object.entries(e)) {
-      let o = this.fMap[i];
       if (!o) {
+        if (!i.ignoreUnknownFields) throw new Error(`Found unknown field while reading ${this.info.typeName} from JSON format. JSON key: ${n}`);
-        if (!n.ignoreUnknownFields) throw new Error(`Found unknown field while reading ${this.info.typeName} from JSON format. JSON key: ${i}`);
         continue
       }
+      let l = o.localName,
+        s;
-      let s = o.localName,
-        l;
       if (o.oneof) {
         if (d === null && (o.kind !== "enum" || o.T()[0] !== "google.protobuf.NullValue")) continue;
         if (r.includes(o.oneof)) throw new Error(`Multiple members of the oneof group "${o.oneof}" of ${this.info.typeName} are present in JSON.`);
+        r.push(o.oneof), s = t[o.oneof] = {
+          oneofKind: l
-        r.push(o.oneof), l = t[o.oneof] = {
-          oneofKind: s
         }
+      } else s = t;
-      } else l = t;
       if (o.kind == "map") {
         if (d === null) continue;
+        this.assert(Ui(d), o.name, d);
+        let u = s[l];
-        this.assert(pi(d), o.name, d);
-        let u = l[s];
         for (let [w, g] of Object.entries(d)) {
           this.assert(g !== null, o.name + " map value", null);
           let P;
           switch (o.V.kind) {
             case "message":
+              P = o.V.T().internalJsonRead(g, i);
-              P = o.V.T().internalJsonRead(g, n);
               break;
             case "enum":
+              if (P = this.enum(o.V.T(), g, o.name, i.ignoreUnknownFields), P === !1) continue;
-              if (P = this.enum(o.V.T(), g, o.name, n.ignoreUnknownFields), P === !1) continue;
               break;
             case "scalar":
               P = this.scalar(g, o.V.T, o.V.L, o.name);
@@ -1167,21 +1172,21 @@
           }
           this.assert(P !== void 0, o.name + " map value", g);
           let h = w;
+          o.K == c.BOOL && (h = h == "true" ? !0 : h == "false" ? !1 : h), h = this.scalar(h, o.K, U.STRING, o.name).toString(), u[h] = P
-          o.K == p.BOOL && (h = h == "true" ? !0 : h == "false" ? !1 : h), h = this.scalar(h, o.K, U.STRING, o.name).toString(), u[h] = P
         }
       } else if (o.repeat) {
         if (d === null) continue;
         this.assert(Array.isArray(d), o.name, d);
+        let u = s[l];
-        let u = l[s];
         for (let w of d) {
           this.assert(w !== null, o.name, null);
           let g;
           switch (o.kind) {
             case "message":
+              g = o.T().internalJsonRead(w, i);
-              g = o.T().internalJsonRead(w, n);
               break;
             case "enum":
+              if (g = this.enum(o.T(), w, o.name, i.ignoreUnknownFields), g === !1) continue;
-              if (g = this.enum(o.T(), w, o.name, n.ignoreUnknownFields), g === !1) continue;
               break;
             case "scalar":
               g = this.scalar(w, o.T, o.L, o.name);
@@ -1195,275 +1200,275 @@
             this.assert(o.oneof === void 0, o.name + " (oneof member)", null);
             continue
           }
+          s[l] = o.T().internalJsonRead(d, i, s[l]);
-          l[s] = o.T().internalJsonRead(d, n, l[s]);
           break;
         case "enum":
           if (d === null) continue;
+          let u = this.enum(o.T(), d, o.name, i.ignoreUnknownFields);
-          let u = this.enum(o.T(), d, o.name, n.ignoreUnknownFields);
           if (u === !1) continue;
+          s[l] = u;
-          l[s] = u;
           break;
         case "scalar":
           if (d === null) continue;
+          s[l] = this.scalar(d, o.T, o.L, o.name);
-          l[s] = this.scalar(d, o.T, o.L, o.name);
           break
       }
     }
   }
+  enum(e, t, i, r) {
+    if (e[0] == "google.protobuf.NullValue" && b(t === null || t === "NULL_VALUE", `Unable to parse field ${this.info.typeName}#${i}, enum ${e[0]} only accepts null.`), t === null) return 0;
-  enum(e, t, n, r) {
-    if (e[0] == "google.protobuf.NullValue" && b(t === null || t === "NULL_VALUE", `Unable to parse field ${this.info.typeName}#${n}, enum ${e[0]} only accepts null.`), t === null) return 0;
     switch (typeof t) {
       case "number":
+        return b(Number.isInteger(t), `Unable to parse field ${this.info.typeName}#${i}, enum can only be integral number, got ${t}.`), t;
-        return b(Number.isInteger(t), `Unable to parse field ${this.info.typeName}#${n}, enum can only be integral number, got ${t}.`), t;
       case "string":
+        let n = t;
+        e[2] && t.substring(0, e[2].length) === e[2] && (n = t.substring(e[2].length));
+        let d = e[1][n];
+        return typeof d > "u" && r ? !1 : (b(typeof d == "number", `Unable to parse field ${this.info.typeName}#${i}, enum ${e[0]} has no value for "${t}".`), d)
-        let i = t;
-        e[2] && t.substring(0, e[2].length) === e[2] && (i = t.substring(e[2].length));
-        let d = e[1][i];
-        return typeof d > "u" && r ? !1 : (b(typeof d == "number", `Unable to parse field ${this.info.typeName}#${n}, enum ${e[0]} has no value for "${t}".`), d)
     }
+    b(!1, `Unable to parse field ${this.info.typeName}#${i}, cannot parse enum value from ${typeof t}".`)
-    b(!1, `Unable to parse field ${this.info.typeName}#${n}, cannot parse enum value from ${typeof t}".`)
   }
+  scalar(e, t, i, r) {
+    let n;
-  scalar(e, t, n, r) {
-    let i;
     try {
       switch (t) {
+        case c.DOUBLE:
+        case c.FLOAT:
-        case p.DOUBLE:
-        case p.FLOAT:
           if (e === null) return 0;
           if (e === "NaN") return Number.NaN;
           if (e === "Infinity") return Number.POSITIVE_INFINITY;
           if (e === "-Infinity") return Number.NEGATIVE_INFINITY;
           if (e === "") {
+            n = "empty string";
-            i = "empty string";
             break
           }
           if (typeof e == "string" && e.trim().length !== e.length) {
+            n = "extra whitespace";
-            i = "extra whitespace";
             break
           }
           if (typeof e != "string" && typeof e != "number") break;
           let d = Number(e);
           if (Number.isNaN(d)) {
+            n = "not a number";
-            i = "not a number";
             break
           }
           if (!Number.isFinite(d)) {
+            n = "too large or small";
-            i = "too large or small";
             break
           }
+          return t == c.FLOAT && J(d), d;
+        case c.INT32:
+        case c.FIXED32:
+        case c.SFIXED32:
+        case c.SINT32:
+        case c.UINT32:
-          return t == p.FLOAT && H(d), d;
-        case p.INT32:
-        case p.FIXED32:
-        case p.SFIXED32:
-        case p.SINT32:
-        case p.UINT32:
           if (e === null) return 0;
           let o;
+          if (typeof e == "number" ? o = e : e === "" ? n = "empty string" : typeof e == "string" && (e.trim().length !== e.length ? n = "extra whitespace" : o = Number(e)), o === void 0) break;
+          return t == c.UINT32 ? j(o) : v(o), o;
+        case c.INT64:
+        case c.SFIXED64:
+        case c.SINT64:
+          if (e === null) return W(R.ZERO, i);
-          if (typeof e == "number" ? o = e : e === "" ? i = "empty string" : typeof e == "string" && (e.trim().length !== e.length ? i = "extra whitespace" : o = Number(e)), o === void 0) break;
-          return t == p.UINT32 ? $(o) : M(o), o;
-        case p.INT64:
-        case p.SFIXED64:
-        case p.SINT64:
-          if (e === null) return W(R.ZERO, n);
           if (typeof e != "number" && typeof e != "string") break;
+          return W(R.from(e), i);
+        case c.FIXED64:
+        case c.UINT64:
+          if (e === null) return W(N.ZERO, i);
-          return W(R.from(e), n);
-        case p.FIXED64:
-        case p.UINT64:
-          if (e === null) return W(I.ZERO, n);
           if (typeof e != "number" && typeof e != "string") break;
+          return W(N.from(e), i);
+        case c.BOOL:
-          return W(I.from(e), n);
-        case p.BOOL:
           if (e === null) return !1;
           if (typeof e != "boolean") break;
           return e;
+        case c.STRING:
-        case p.STRING:
           if (e === null) return "";
           if (typeof e != "string") {
+            n = "extra whitespace";
-            i = "extra whitespace";
             break
           }
           try {
             encodeURIComponent(e)
+          } catch (l) {
+            l = "invalid UTF8";
-          } catch (s) {
-            s = "invalid UTF8";
             break
           }
           return e;
+        case c.BYTES:
-        case p.BYTES:
           if (e === null || e === "") return new Uint8Array(0);
           if (typeof e != "string") break;
+          return Pi(e)
-          return mi(e)
       }
     } catch (d) {
+      n = d.message
-      i = d.message
     }
+    this.assert(!1, r + (n ? " - " + n : ""), e)
-    this.assert(!1, r + (i ? " - " + i : ""), e)
   }
 };
+var Re = class {
-var Be = class {
   constructor(e) {
     var t;
     this.fields = (t = e.fields) !== null && t !== void 0 ? t : []
   }
   write(e, t) {
+    let i = {},
-    let n = {},
       r = e;
+    for (let n of this.fields) {
+      if (!n.oneof) {
+        let s = this.field(n, r[n.localName], t);
+        s !== void 0 && (i[t.useProtoFieldName ? n.name : n.jsonName] = s);
-    for (let i of this.fields) {
-      if (!i.oneof) {
-        let l = this.field(i, r[i.localName], t);
-        l !== void 0 && (n[t.useProtoFieldName ? i.name : i.jsonName] = l);
         continue
       }
+      let d = r[n.oneof];
+      if (d.oneofKind !== n.localName) continue;
+      let o = n.kind == "scalar" || n.kind == "enum" ? Object.assign(Object.assign({}, t), {
-      let d = r[i.oneof];
-      if (d.oneofKind !== i.localName) continue;
-      let o = i.kind == "scalar" || i.kind == "enum" ? Object.assign(Object.assign({}, t), {
           emitDefaultValues: !0
         }) : t,
+        l = this.field(n, d[n.localName], o);
+      b(l !== void 0), i[t.useProtoFieldName ? n.name : n.jsonName] = l
-        s = this.field(i, d[i.localName], o);
-      b(s !== void 0), n[t.useProtoFieldName ? i.name : i.jsonName] = s
     }
+    return i
-    return n
   }
+  field(e, t, i) {
-  field(e, t, n) {
     let r;
     if (e.kind == "map") {
       b(typeof t == "object" && t !== null);
+      let n = {};
-      let i = {};
       switch (e.V.kind) {
         case "scalar":
+          for (let [l, s] of Object.entries(t)) {
+            let u = this.scalar(e.V.T, s, e.name, !1, !0);
+            b(u !== void 0), n[l.toString()] = u
-          for (let [s, l] of Object.entries(t)) {
-            let u = this.scalar(e.V.T, l, e.name, !1, !0);
-            b(u !== void 0), i[s.toString()] = u
           }
           break;
         case "message":
           let d = e.V.T();
+          for (let [l, s] of Object.entries(t)) {
+            let u = this.message(d, s, e.name, i);
+            b(u !== void 0), n[l.toString()] = u
-          for (let [s, l] of Object.entries(t)) {
-            let u = this.message(d, l, e.name, n);
-            b(u !== void 0), i[s.toString()] = u
           }
           break;
         case "enum":
           let o = e.V.T();
+          for (let [l, s] of Object.entries(t)) {
+            b(s === void 0 || typeof s == "number");
+            let u = this.enum(o, s, e.name, !1, !0, i.enumAsInteger);
+            b(u !== void 0), n[l.toString()] = u
-          for (let [s, l] of Object.entries(t)) {
-            b(l === void 0 || typeof l == "number");
-            let u = this.enum(o, l, e.name, !1, !0, n.enumAsInteger);
-            b(u !== void 0), i[s.toString()] = u
           }
           break
+      }(i.emitDefaultValues || Object.keys(n).length > 0) && (r = n)
-      }(n.emitDefaultValues || Object.keys(i).length > 0) && (r = i)
     } else if (e.repeat) {
       b(Array.isArray(t));
+      let n = [];
-      let i = [];
       switch (e.kind) {
         case "scalar":
+          for (let l = 0; l < t.length; l++) {
+            let s = this.scalar(e.T, t[l], e.name, e.opt, !0);
+            b(s !== void 0), n.push(s)
-          for (let s = 0; s < t.length; s++) {
-            let l = this.scalar(e.T, t[s], e.name, e.opt, !0);
-            b(l !== void 0), i.push(l)
           }
           break;
         case "enum":
           let d = e.T();
+          for (let l = 0; l < t.length; l++) {
+            b(t[l] === void 0 || typeof t[l] == "number");
+            let s = this.enum(d, t[l], e.name, e.opt, !0, i.enumAsInteger);
+            b(s !== void 0), n.push(s)
-          for (let s = 0; s < t.length; s++) {
-            b(t[s] === void 0 || typeof t[s] == "number");
-            let l = this.enum(d, t[s], e.name, e.opt, !0, n.enumAsInteger);
-            b(l !== void 0), i.push(l)
           }
           break;
         case "message":
           let o = e.T();
+          for (let l = 0; l < t.length; l++) {
+            let s = this.message(o, t[l], e.name, i);
+            b(s !== void 0), n.push(s)
-          for (let s = 0; s < t.length; s++) {
-            let l = this.message(o, t[s], e.name, n);
-            b(l !== void 0), i.push(l)
           }
           break
+      }(i.emitDefaultValues || n.length > 0 || i.emitDefaultValues) && (r = n)
-      }(n.emitDefaultValues || i.length > 0 || n.emitDefaultValues) && (r = i)
     } else switch (e.kind) {
       case "scalar":
+        r = this.scalar(e.T, t, e.name, e.opt, i.emitDefaultValues);
-        r = this.scalar(e.T, t, e.name, e.opt, n.emitDefaultValues);
         break;
       case "enum":
+        r = this.enum(e.T(), t, e.name, e.opt, i.emitDefaultValues, i.enumAsInteger);
-        r = this.enum(e.T(), t, e.name, e.opt, n.emitDefaultValues, n.enumAsInteger);
         break;
       case "message":
+        r = this.message(e.T(), t, e.name, i);
-        r = this.message(e.T(), t, e.name, n);
         break
     }
     return r
   }
+  enum(e, t, i, r, n, d) {
+    if (e[0] == "google.protobuf.NullValue") return !n && !r ? void 0 : null;
-  enum(e, t, n, r, i, d) {
-    if (e[0] == "google.protobuf.NullValue") return !i && !r ? void 0 : null;
     if (t === void 0) {
       b(r);
       return
     }
+    if (!(t === 0 && !n && !r)) return b(typeof t == "number"), b(Number.isInteger(t)), d || !e[1].hasOwnProperty(t) ? t : e[2] ? e[2] + e[1][t] : e[1][t]
-    if (!(t === 0 && !i && !r)) return b(typeof t == "number"), b(Number.isInteger(t)), d || !e[1].hasOwnProperty(t) ? t : e[2] ? e[2] + e[1][t] : e[1][t]
   }
+  message(e, t, i, r) {
-  message(e, t, n, r) {
     return t === void 0 ? r.emitDefaultValues ? null : void 0 : e.internalJsonWrite(t, r)
   }
+  scalar(e, t, i, r, n) {
-  scalar(e, t, n, r, i) {
     if (t === void 0) {
       b(r);
       return
     }
+    let d = n || r;
-    let d = i || r;
     switch (e) {
+      case c.INT32:
+      case c.SFIXED32:
+      case c.SINT32:
+        return t === 0 ? d ? 0 : void 0 : (v(t), t);
+      case c.FIXED32:
+      case c.UINT32:
+        return t === 0 ? d ? 0 : void 0 : (j(t), t);
+      case c.FLOAT:
+        J(t);
+      case c.DOUBLE:
-      case p.INT32:
-      case p.SFIXED32:
-      case p.SINT32:
-        return t === 0 ? d ? 0 : void 0 : (M(t), t);
-      case p.FIXED32:
-      case p.UINT32:
-        return t === 0 ? d ? 0 : void 0 : ($(t), t);
-      case p.FLOAT:
-        H(t);
-      case p.DOUBLE:
         return t === 0 ? d ? 0 : void 0 : (b(typeof t == "number"), Number.isNaN(t) ? "NaN" : t === Number.POSITIVE_INFINITY ? "Infinity" : t === Number.NEGATIVE_INFINITY ? "-Infinity" : t);
+      case c.STRING:
-      case p.STRING:
         return t === "" ? d ? "" : void 0 : (b(typeof t == "string"), t);
+      case c.BOOL:
-      case p.BOOL:
         return t === !1 ? d ? !1 : void 0 : (b(typeof t == "boolean"), t);
+      case c.UINT64:
+      case c.FIXED64:
-      case p.UINT64:
-      case p.FIXED64:
         b(typeof t == "number" || typeof t == "string" || typeof t == "bigint");
+        let o = N.from(t);
-        let o = I.from(t);
         return o.isZero() && !d ? void 0 : o.toString();
+      case c.INT64:
+      case c.SFIXED64:
+      case c.SINT64:
-      case p.INT64:
-      case p.SFIXED64:
-      case p.SINT64:
         b(typeof t == "number" || typeof t == "string" || typeof t == "bigint");
+        let l = R.from(t);
+        return l.isZero() && !d ? void 0 : l.toString();
+      case c.BYTES:
+        return b(t instanceof Uint8Array), t.byteLength ? Vi(t) : d ? "" : void 0
-        let s = R.from(t);
-        return s.isZero() && !d ? void 0 : s.toString();
-      case p.BYTES:
-        return b(t instanceof Uint8Array), t.byteLength ? yi(t) : d ? "" : void 0
     }
   }
 };
 
+function re(a, e = U.STRING) {
-function ie(a, e = U.STRING) {
   switch (a) {
+    case c.BOOL:
-    case p.BOOL:
       return !1;
+    case c.UINT64:
+    case c.FIXED64:
+      return W(N.ZERO, e);
+    case c.INT64:
+    case c.SFIXED64:
+    case c.SINT64:
-    case p.UINT64:
-    case p.FIXED64:
-      return W(I.ZERO, e);
-    case p.INT64:
-    case p.SFIXED64:
-    case p.SINT64:
       return W(R.ZERO, e);
+    case c.DOUBLE:
+    case c.FLOAT:
-    case p.DOUBLE:
-    case p.FLOAT:
       return 0;
+    case c.BYTES:
-    case p.BYTES:
       return new Uint8Array(0);
+    case c.STRING:
-    case p.STRING:
       return "";
     default:
       return 0
   }
 }
+var Ie = class {
-var Re = class {
   constructor(e) {
     this.info = e
   }
@@ -1471,62 +1476,62 @@
     var e;
     if (!this.fieldNoToField) {
       let t = (e = this.info.fields) !== null && e !== void 0 ? e : [];
+      this.fieldNoToField = new Map(t.map(i => [i.no, i]))
-      this.fieldNoToField = new Map(t.map(n => [n.no, n]))
     }
   }
+  read(e, t, i, r) {
-  read(e, t, n, r) {
     this.prepare();
+    let n = r === void 0 ? e.len : e.pos + r;
+    for (; e.pos < n;) {
+      let [d, o] = e.tag(), l = this.fieldNoToField.get(d);
+      if (!l) {
+        let g = i.readUnknownField;
-    let i = r === void 0 ? e.len : e.pos + r;
-    for (; e.pos < i;) {
-      let [d, o] = e.tag(), s = this.fieldNoToField.get(d);
-      if (!s) {
-        let g = n.readUnknownField;
         if (g == "throw") throw new Error(`Unknown field ${d} (wire type ${o}) for ${this.info.typeName}`);
         let P = e.skip(o);
+        g !== !1 && (g === !0 ? p.onRead : g)(this.info.typeName, t, d, o, P);
-        g !== !1 && (g === !0 ? c.onRead : g)(this.info.typeName, t, d, o, P);
         continue
       }
+      let s = t,
+        u = l.repeat,
+        w = l.localName;
+      switch (l.oneof && (s = s[l.oneof], s.oneofKind !== w && (s = t[l.oneof] = {
-      let l = t,
-        u = s.repeat,
-        w = s.localName;
-      switch (s.oneof && (l = l[s.oneof], l.oneofKind !== w && (l = t[s.oneof] = {
           oneofKind: w
+        })), l.kind) {
-        })), s.kind) {
         case "scalar":
         case "enum":
+          let g = l.kind == "enum" ? c.INT32 : l.T,
+            P = l.kind == "scalar" ? l.L : void 0;
-          let g = s.kind == "enum" ? p.INT32 : s.T,
-            P = s.kind == "scalar" ? s.L : void 0;
           if (u) {
+            let T = s[w];
+            if (o == f.LengthDelimited && g != c.STRING && g != c.BYTES) {
+              let x = e.uint32() + e.pos;
+              for (; e.pos < x;) T.push(this.scalar(e, g, P))
-            let T = l[w];
-            if (o == f.LengthDelimited && g != p.STRING && g != p.BYTES) {
-              let V = e.uint32() + e.pos;
-              for (; e.pos < V;) T.push(this.scalar(e, g, P))
             } else T.push(this.scalar(e, g, P))
+          } else s[w] = this.scalar(e, g, P);
-          } else l[w] = this.scalar(e, g, P);
           break;
         case "message":
           if (u) {
+            let T = s[w],
+              x = l.T().internalBinaryRead(e, e.uint32(), i);
+            T.push(x)
+          } else s[w] = l.T().internalBinaryRead(e, e.uint32(), i, s[w]);
-            let T = l[w],
-              V = s.T().internalBinaryRead(e, e.uint32(), n);
-            T.push(V)
-          } else l[w] = s.T().internalBinaryRead(e, e.uint32(), n, l[w]);
           break;
         case "map":
+          let [h, B] = this.mapEntry(l, e, i);
+          s[w][h] = B;
-          let [h, B] = this.mapEntry(s, e, n);
-          l[w][h] = B;
           break
       }
     }
   }
+  mapEntry(e, t, i) {
-  mapEntry(e, t, n) {
     let r = t.uint32(),
+      n = t.pos + r,
-      i = t.pos + r,
       d, o;
+    for (; t.pos < n;) {
+      let [l, s] = t.tag();
+      switch (l) {
-    for (; t.pos < i;) {
-      let [s, l] = t.tag();
-      switch (s) {
         case 1:
+          e.K == c.BOOL ? d = t.bool().toString() : d = this.scalar(t, e.K, U.STRING);
-          e.K == p.BOOL ? d = t.bool().toString() : d = this.scalar(t, e.K, U.STRING);
           break;
         case 2:
           switch (e.V.kind) {
@@ -1537,21 +1542,21 @@
               o = t.int32();
               break;
             case "message":
+              o = e.V.T().internalBinaryRead(t, t.uint32(), i);
-              o = e.V.T().internalBinaryRead(t, t.uint32(), n);
               break
           }
           break;
         default:
+          throw new Error(`Unknown field ${l} (wire type ${s}) in map entry for ${this.info.typeName}#${e.name}`)
-          throw new Error(`Unknown field ${s} (wire type ${l}) in map entry for ${this.info.typeName}#${e.name}`)
       }
     }
     if (d === void 0) {
+      let l = re(e.K);
+      d = e.K == c.BOOL ? l.toString() : l
-      let s = ie(e.K);
-      d = e.K == p.BOOL ? s.toString() : s
     }
     if (o === void 0) switch (e.V.kind) {
       case "scalar":
+        o = re(e.V.T, e.V.L);
-        o = ie(e.V.T, e.V.L);
         break;
       case "enum":
         o = 0;
@@ -1562,244 +1567,244 @@
     }
     return [d, o]
   }
+  scalar(e, t, i) {
-  scalar(e, t, n) {
     switch (t) {
+      case c.INT32:
-      case p.INT32:
         return e.int32();
+      case c.STRING:
-      case p.STRING:
         return e.string();
+      case c.BOOL:
-      case p.BOOL:
         return e.bool();
+      case c.DOUBLE:
-      case p.DOUBLE:
         return e.double();
+      case c.FLOAT:
-      case p.FLOAT:
         return e.float();
+      case c.INT64:
+        return W(e.int64(), i);
+      case c.UINT64:
+        return W(e.uint64(), i);
+      case c.FIXED64:
+        return W(e.fixed64(), i);
+      case c.FIXED32:
-      case p.INT64:
-        return W(e.int64(), n);
-      case p.UINT64:
-        return W(e.uint64(), n);
-      case p.FIXED64:
-        return W(e.fixed64(), n);
-      case p.FIXED32:
         return e.fixed32();
+      case c.BYTES:
-      case p.BYTES:
         return e.bytes();
+      case c.UINT32:
-      case p.UINT32:
         return e.uint32();
+      case c.SFIXED32:
-      case p.SFIXED32:
         return e.sfixed32();
+      case c.SFIXED64:
+        return W(e.sfixed64(), i);
+      case c.SINT32:
-      case p.SFIXED64:
-        return W(e.sfixed64(), n);
-      case p.SINT32:
         return e.sint32();
+      case c.SINT64:
+        return W(e.sint64(), i)
-      case p.SINT64:
-        return W(e.sint64(), n)
     }
   }
 };
+var Ne = class {
-var Ie = class {
   constructor(e) {
     this.info = e
   }
   prepare() {
     if (!this.fields) {
       let e = this.info.fields ? this.info.fields.concat() : [];
+      this.fields = e.sort((t, i) => t.no - i.no)
-      this.fields = e.sort((t, n) => t.no - n.no)
     }
   }
+  write(e, t, i) {
-  write(e, t, n) {
     this.prepare();
+    for (let n of this.fields) {
+      let d, o, l = n.repeat,
+        s = n.localName;
+      if (n.oneof) {
+        let u = e[n.oneof];
+        if (u.oneofKind !== s) continue;
+        d = u[s], o = !0
+      } else d = e[s], o = !1;
+      switch (n.kind) {
-    for (let i of this.fields) {
-      let d, o, s = i.repeat,
-        l = i.localName;
-      if (i.oneof) {
-        let u = e[i.oneof];
-        if (u.oneofKind !== l) continue;
-        d = u[l], o = !0
-      } else d = e[l], o = !1;
-      switch (i.kind) {
         case "scalar":
         case "enum":
+          let u = n.kind == "enum" ? c.INT32 : n.T;
+          if (l)
+            if (b(Array.isArray(d)), l == ie.PACKED) this.packed(t, u, n.no, d);
-          let u = i.kind == "enum" ? p.INT32 : i.T;
-          if (s)
-            if (b(Array.isArray(d)), s == ne.PACKED) this.packed(t, u, i.no, d);
             else
+              for (let w of d) this.scalar(t, u, n.no, w, !0);
+          else d === void 0 ? b(n.opt) : this.scalar(t, u, n.no, d, o || n.opt);
-              for (let w of d) this.scalar(t, u, i.no, w, !0);
-          else d === void 0 ? b(i.opt) : this.scalar(t, u, i.no, d, o || i.opt);
           break;
         case "message":
+          if (l) {
-          if (s) {
             b(Array.isArray(d));
+            for (let w of d) this.message(t, i, n.T(), n.no, w)
+          } else this.message(t, i, n.T(), n.no, d);
-            for (let w of d) this.message(t, n, i.T(), i.no, w)
-          } else this.message(t, n, i.T(), i.no, d);
           break;
         case "map":
           b(typeof d == "object" && d !== null);
+          for (let [w, g] of Object.entries(d)) this.mapEntry(t, i, n, w, g);
-          for (let [w, g] of Object.entries(d)) this.mapEntry(t, n, i, w, g);
           break
       }
     }
+    let r = i.writeUnknownFields;
+    r !== !1 && (r === !0 ? p.onWrite : r)(this.info.typeName, e, t)
-    let r = n.writeUnknownFields;
-    r !== !1 && (r === !0 ? c.onWrite : r)(this.info.typeName, e, t)
   }
+  mapEntry(e, t, i, r, n) {
+    e.tag(i.no, f.LengthDelimited), e.fork();
-  mapEntry(e, t, n, r, i) {
-    e.tag(n.no, f.LengthDelimited), e.fork();
     let d = r;
+    switch (i.K) {
+      case c.INT32:
+      case c.FIXED32:
+      case c.UINT32:
+      case c.SFIXED32:
+      case c.SINT32:
-    switch (n.K) {
-      case p.INT32:
-      case p.FIXED32:
-      case p.UINT32:
-      case p.SFIXED32:
-      case p.SINT32:
         d = Number.parseInt(r);
         break;
+      case c.BOOL:
-      case p.BOOL:
         b(r == "true" || r == "false"), d = r == "true";
         break
     }
+    switch (this.scalar(e, i.K, 1, d, !0), i.V.kind) {
-    switch (this.scalar(e, n.K, 1, d, !0), n.V.kind) {
       case "scalar":
+        this.scalar(e, i.V.T, 2, n, !0);
-        this.scalar(e, n.V.T, 2, i, !0);
         break;
       case "enum":
+        this.scalar(e, c.INT32, 2, n, !0);
-        this.scalar(e, p.INT32, 2, i, !0);
         break;
       case "message":
+        this.message(e, t, i.V.T(), 2, n);
-        this.message(e, t, n.V.T(), 2, i);
         break
     }
     e.join()
   }
+  message(e, t, i, r, n) {
+    n !== void 0 && (i.internalBinaryWrite(n, e.tag(r, f.LengthDelimited).fork(), t), e.join())
-  message(e, t, n, r, i) {
-    i !== void 0 && (n.internalBinaryWrite(i, e.tag(r, f.LengthDelimited).fork(), t), e.join())
   }
+  scalar(e, t, i, r, n) {
+    let [d, o, l] = this.scalarInfo(t, r);
+    (!l || n) && (e.tag(i, d), e[o](r))
-  scalar(e, t, n, r, i) {
-    let [d, o, s] = this.scalarInfo(t, r);
-    (!s || i) && (e.tag(n, d), e[o](r))
   }
+  packed(e, t, i, r) {
-  packed(e, t, n, r) {
     if (!r.length) return;
+    b(t !== c.BYTES && t !== c.STRING), e.tag(i, f.LengthDelimited), e.fork();
+    let [, n] = this.scalarInfo(t);
+    for (let d = 0; d < r.length; d++) e[n](r[d]);
-    b(t !== p.BYTES && t !== p.STRING), e.tag(n, f.LengthDelimited), e.fork();
-    let [, i] = this.scalarInfo(t);
-    for (let d = 0; d < r.length; d++) e[i](r[d]);
     e.join()
   }
   scalarInfo(e, t) {
+    let i = f.Varint,
+      r, n = t === void 0,
-    let n = f.Varint,
-      r, i = t === void 0,
       d = t === 0;
     switch (e) {
+      case c.INT32:
-      case p.INT32:
         r = "int32";
         break;
+      case c.STRING:
+        d = n || !t.length, i = f.LengthDelimited, r = "string";
-      case p.STRING:
-        d = i || !t.length, n = f.LengthDelimited, r = "string";
         break;
+      case c.BOOL:
-      case p.BOOL:
         d = t === !1, r = "bool";
         break;
+      case c.UINT32:
-      case p.UINT32:
         r = "uint32";
         break;
+      case c.DOUBLE:
+        i = f.Bit64, r = "double";
-      case p.DOUBLE:
-        n = f.Bit64, r = "double";
         break;
+      case c.FLOAT:
+        i = f.Bit32, r = "float";
-      case p.FLOAT:
-        n = f.Bit32, r = "float";
         break;
+      case c.INT64:
+        d = n || R.from(t).isZero(), r = "int64";
-      case p.INT64:
-        d = i || R.from(t).isZero(), r = "int64";
         break;
+      case c.UINT64:
+        d = n || N.from(t).isZero(), r = "uint64";
-      case p.UINT64:
-        d = i || I.from(t).isZero(), r = "uint64";
         break;
+      case c.FIXED64:
+        d = n || N.from(t).isZero(), i = f.Bit64, r = "fixed64";
-      case p.FIXED64:
-        d = i || I.from(t).isZero(), n = f.Bit64, r = "fixed64";
         break;
+      case c.BYTES:
+        d = n || !t.byteLength, i = f.LengthDelimited, r = "bytes";
-      case p.BYTES:
-        d = i || !t.byteLength, n = f.LengthDelimited, r = "bytes";
         break;
+      case c.FIXED32:
+        i = f.Bit32, r = "fixed32";
-      case p.FIXED32:
-        n = f.Bit32, r = "fixed32";
         break;
+      case c.SFIXED32:
+        i = f.Bit32, r = "sfixed32";
-      case p.SFIXED32:
-        n = f.Bit32, r = "sfixed32";
         break;
+      case c.SFIXED64:
+        d = n || R.from(t).isZero(), i = f.Bit64, r = "sfixed64";
-      case p.SFIXED64:
-        d = i || R.from(t).isZero(), n = f.Bit64, r = "sfixed64";
         break;
+      case c.SINT32:
-      case p.SINT32:
         r = "sint32";
         break;
+      case c.SINT64:
+        d = n || R.from(t).isZero(), r = "sint64";
-      case p.SINT64:
-        d = i || R.from(t).isZero(), r = "sint64";
         break
     }
+    return [i, r, n || d]
-    return [n, r, i || d]
   }
 };
 
+function _i(a) {
+  let e = a.messagePrototype ? Object.create(a.messagePrototype) : Object.defineProperty({}, we, {
-function Oi(a) {
-  let e = a.messagePrototype ? Object.create(a.messagePrototype) : Object.defineProperty({}, ge, {
     value: a
   });
   for (let t of a.fields) {
+    let i = t.localName;
-    let n = t.localName;
     if (!t.opt)
       if (t.oneof) e[t.oneof] = {
         oneofKind: void 0
       };
+      else if (t.repeat) e[i] = [];
-      else if (t.repeat) e[n] = [];
     else switch (t.kind) {
       case "scalar":
+        e[i] = re(t.T, t.L);
-        e[n] = ie(t.T, t.L);
         break;
       case "enum":
+        e[i] = 0;
-        e[n] = 0;
         break;
       case "map":
+        e[i] = {};
-        e[n] = {};
         break
     }
   }
   return e
 }
 
+function y(a, e, t) {
+  let i, r = t,
+    n;
-function m(a, e, t) {
-  let n, r = t,
-    i;
   for (let d of a.fields) {
     let o = d.localName;
     if (d.oneof) {
+      let l = r[d.oneof];
+      if (l?.oneofKind == null) continue;
+      if (i = l[o], n = e[d.oneof], n.oneofKind = l.oneofKind, i == null) {
+        delete n[o];
-      let s = r[d.oneof];
-      if (s?.oneofKind == null) continue;
-      if (n = s[o], i = e[d.oneof], i.oneofKind = s.oneofKind, n == null) {
-        delete i[o];
         continue
       }
+    } else if (i = r[o], n = e, i == null) continue;
+    switch (d.repeat && (n[o].length = i.length), d.kind) {
-    } else if (n = r[o], i = e, n == null) continue;
-    switch (d.repeat && (i[o].length = n.length), d.kind) {
       case "scalar":
       case "enum":
         if (d.repeat)
+          for (let s = 0; s < i.length; s++) n[o][s] = i[s];
+        else n[o] = i;
-          for (let l = 0; l < n.length; l++) i[o][l] = n[l];
-        else i[o] = n;
         break;
       case "message":
+        let l = d.T();
-        let s = d.T();
         if (d.repeat)
+          for (let s = 0; s < i.length; s++) n[o][s] = l.create(i[s]);
+        else n[o] === void 0 ? n[o] = l.create(i) : l.mergePartial(n[o], i);
-          for (let l = 0; l < n.length; l++) i[o][l] = s.create(n[l]);
-        else i[o] === void 0 ? i[o] = s.create(n) : s.mergePartial(i[o], n);
         break;
       case "map":
         switch (d.V.kind) {
           case "scalar":
           case "enum":
+            Object.assign(n[o], i);
-            Object.assign(i[o], n);
             break;
           case "message":
+            let s = d.V.T();
+            for (let u of Object.keys(i)) n[o][u] = s.create(i[u]);
-            let l = d.V.T();
-            for (let u of Object.keys(n)) i[o][u] = l.create(n[u]);
             break
         }
         break
@@ -1807,72 +1812,72 @@
   }
 }
 
+function Gi(a, e, t) {
-function Ei(a, e, t) {
   if (e === t) return !0;
   if (!e || !t) return !1;
+  for (let i of a.fields) {
+    let r = i.localName,
+      n = i.oneof ? e[i.oneof][r] : e[r],
+      d = i.oneof ? t[i.oneof][r] : t[r];
+    switch (i.kind) {
-  for (let n of a.fields) {
-    let r = n.localName,
-      i = n.oneof ? e[n.oneof][r] : e[r],
-      d = n.oneof ? t[n.oneof][r] : t[r];
-    switch (n.kind) {
       case "enum":
       case "scalar":
+        let o = i.kind == "enum" ? c.INT32 : i.T;
+        if (!(i.repeat ? qi(o, n, d) : Hi(o, n, d))) return !1;
-        let o = n.kind == "enum" ? p.INT32 : n.T;
-        if (!(n.repeat ? Vi(o, i, d) : Ci(o, i, d))) return !1;
         break;
       case "map":
+        if (!(i.V.kind == "message" ? Ki(i.V.T(), Te(n), Te(d)) : qi(i.V.kind == "enum" ? c.INT32 : i.V.T, Te(n), Te(d)))) return !1;
-        if (!(n.V.kind == "message" ? Di(n.V.T(), Ne(i), Ne(d)) : Vi(n.V.kind == "enum" ? p.INT32 : n.V.T, Ne(i), Ne(d)))) return !1;
         break;
       case "message":
+        let l = i.T();
+        if (!(i.repeat ? Ki(l, n, d) : l.equals(n, d))) return !1;
-        let s = n.T();
-        if (!(n.repeat ? Di(s, i, d) : s.equals(i, d))) return !1;
         break
     }
   }
   return !0
 }
+var Te = Object.values;
-var Ne = Object.values;
 
+function Hi(a, e, t) {
-function Ci(a, e, t) {
   if (e === t) return !0;
+  if (a !== c.BYTES) return !1;
+  let i = e,
-  if (a !== p.BYTES) return !1;
-  let n = e,
     r = t;
+  if (i.length !== r.length) return !1;
+  for (let n = 0; n < i.length; n++)
+    if (i[n] != r[n]) return !1;
-  if (n.length !== r.length) return !1;
-  for (let i = 0; i < n.length; i++)
-    if (n[i] != r[i]) return !1;
   return !0
 }
 
+function qi(a, e, t) {
-function Vi(a, e, t) {
   if (e.length !== t.length) return !1;
+  for (let i = 0; i < e.length; i++)
+    if (!Hi(a, e[i], t[i])) return !1;
-  for (let n = 0; n < e.length; n++)
-    if (!Ci(a, e[n], t[n])) return !1;
   return !0
 }
 
+function Ki(a, e, t) {
-function Di(a, e, t) {
   if (e.length !== t.length) return !1;
+  for (let i = 0; i < e.length; i++)
+    if (!a.equals(e[i], t[i])) return !1;
-  for (let n = 0; n < e.length; n++)
-    if (!a.equals(e[n], t[n])) return !1;
   return !0
 }
+var Ji = Object.getOwnPropertyDescriptors(Object.getPrototypeOf({})),
+  Er = Ji[we] = {},
+  m = class {
+    constructor(e, t, i) {
+      this.defaultCheckDepth = 16, this.typeName = e, this.fields = t.map($i), this.options = i ?? {}, Er.value = this, this.messagePrototype = Object.create(null, Ji), this.refTypeCheck = new ke(this), this.refJsonReader = new Be(this), this.refJsonWriter = new Re(this), this.refBinReader = new Ie(this), this.refBinWriter = new Ne(this)
-var Si = Object.getOwnPropertyDescriptors(Object.getPrototypeOf({})),
-  gr = Si[ge] = {},
-  y = class {
-    constructor(e, t, n) {
-      this.defaultCheckDepth = 16, this.typeName = e, this.fields = t.map(xi), this.options = n ?? {}, gr.value = this, this.messagePrototype = Object.create(null, Si), this.refTypeCheck = new we(this), this.refJsonReader = new ke(this), this.refJsonWriter = new Be(this), this.refBinReader = new Re(this), this.refBinWriter = new Ie(this)
     }
     create(e) {
+      let t = _i(this);
+      return e !== void 0 && y(this, t, e), t
-      let t = Oi(this);
-      return e !== void 0 && m(this, t, e), t
     }
     clone(e) {
       let t = this.create();
+      return y(this, t, e), t
-      return m(this, t, e), t
     }
     equals(e, t) {
+      return Gi(this, e, t)
-      return Ei(this, e, t)
     }
     is(e, t = this.defaultCheckDepth) {
       return this.refTypeCheck.is(e, t, !1)
@@ -1881,57 +1886,57 @@
       return this.refTypeCheck.is(e, t, !0)
     }
     mergePartial(e, t) {
+      y(this, e, t)
-      m(this, e, t)
     }
     fromBinary(e, t) {
+      let i = Ei(t);
+      return this.internalBinaryRead(i.readerFactory(e), e.byteLength, i)
-      let n = Bi(t);
-      return this.internalBinaryRead(n.readerFactory(e), e.byteLength, n)
     }
     fromJson(e, t) {
+      return this.internalJsonRead(e, Fi(t))
-      return this.internalJsonRead(e, Ui(t))
     }
     fromJsonString(e, t) {
+      let i = JSON.parse(e);
+      return this.fromJson(i, t)
-      let n = JSON.parse(e);
-      return this.fromJson(n, t)
     }
     toJson(e, t) {
+      return this.internalJsonWrite(e, vi(t))
-      return this.internalJsonWrite(e, Pi(t))
     }
     toJsonString(e, t) {
+      var i;
-      var n;
       let r = this.toJson(e, t);
+      return JSON.stringify(r, null, (i = t?.prettySpaces) !== null && i !== void 0 ? i : 0)
-      return JSON.stringify(r, null, (n = t?.prettySpaces) !== null && n !== void 0 ? n : 0)
     }
     toBinary(e, t) {
+      let i = Ai(t);
+      return this.internalBinaryWrite(e, i.writerFactory(), i).finish()
-      let n = Ii(t);
-      return this.internalBinaryWrite(e, n.writerFactory(), n).finish()
     }
+    internalJsonRead(e, t, i) {
-    internalJsonRead(e, t, n) {
       if (e !== null && typeof e == "object" && !Array.isArray(e)) {
+        let r = i ?? this.create();
-        let r = n ?? this.create();
         return this.refJsonReader.read(e, r, t), r
       }
+      throw new Error(`Unable to parse message ${this.typeName} from JSON ${ue(e)}.`)
-      throw new Error(`Unable to parse message ${this.typeName} from JSON ${fe(e)}.`)
     }
     internalJsonWrite(e, t) {
       return this.refJsonWriter.write(e, t)
     }
+    internalBinaryWrite(e, t, i) {
+      return this.refBinWriter.write(e, t, i), t
-    internalBinaryWrite(e, t, n) {
-      return this.refBinWriter.write(e, t, n), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create();
+      return this.refBinReader.read(e, n, i, t), n
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create();
-      return this.refBinReader.read(e, i, n, t), i
     }
   };
+var He = class extends m {
-var Ke = class extends y {
     constructor() {
       super("bilibili.playershared.VodInfo", [{
         no: 5,
         name: "stream_list",
         kind: "message",
         repeat: 2,
+        T: () => L
-        T: () => C
       }, {
         no: 6,
         name: "dash_audio",
@@ -1942,12 +1947,12 @@
         no: 7,
         name: "dolby",
         kind: "message",
+        T: () => _
-        T: () => j
       }, {
         no: 9,
         name: "loss_less_item",
         kind: "message",
+        T: () => q
-        T: () => _
       }, {
         no: 14,
         name: "solution",
@@ -1955,142 +1960,142 @@
         K: 9,
         V: {
           kind: "message",
+          T: () => Ue
-          T: () => Te
         }
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.streamList = [], t.dashAudio = [], t.solution = {}, e !== void 0 && y(this, t, e), t
-      return t.streamList = [], t.dashAudio = [], t.solution = {}, e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 5:
+            n.streamList.push(L.internalBinaryRead(e, e.uint32(), i));
-            i.streamList.push(C.internalBinaryRead(e, e.uint32(), n));
             break;
           case 6:
+            n.dashAudio.push(O.internalBinaryRead(e, e.uint32(), i));
-            i.dashAudio.push(O.internalBinaryRead(e, e.uint32(), n));
             break;
           case 7:
+            n.dolby = _.internalBinaryRead(e, e.uint32(), i, n.dolby);
-            i.dolby = j.internalBinaryRead(e, e.uint32(), n, i.dolby);
             break;
           case 9:
+            n.lossLessItem = q.internalBinaryRead(e, e.uint32(), i, n.lossLessItem);
-            i.lossLessItem = _.internalBinaryRead(e, e.uint32(), n, i.lossLessItem);
             break;
           case 14:
+            this.binaryReadMap14(n.solution, e, i);
-            this.binaryReadMap14(i.solution, e, n);
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    binaryReadMap14(e, t, i) {
-    binaryReadMap14(e, t, n) {
       let r = t.uint32(),
+        n = t.pos + r,
-        i = t.pos + r,
         d, o;
+      for (; t.pos < n;) {
+        let [l, s] = t.tag();
+        switch (l) {
-      for (; t.pos < i;) {
-        let [s, l] = t.tag();
-        switch (s) {
           case 1:
             d = t.string();
             break;
           case 2:
+            o = Ue.internalBinaryRead(t, t.uint32(), i);
-            o = Te.internalBinaryRead(t, t.uint32(), n);
             break;
           default:
             throw new globalThis.Error("unknown map entry field for bilibili.playershared.VodInfo.solution")
         }
       }
+      e[d ?? ""] = o ?? Ue.create()
-      e[d ?? ""] = o ?? Te.create()
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.streamList.length; n++) L.internalBinaryWrite(e.streamList[n], t.tag(5, f.LengthDelimited).fork(), i).join();
+      for (let n = 0; n < e.dashAudio.length; n++) O.internalBinaryWrite(e.dashAudio[n], t.tag(6, f.LengthDelimited).fork(), i).join();
+      e.dolby && _.internalBinaryWrite(e.dolby, t.tag(7, f.LengthDelimited).fork(), i).join(), e.lossLessItem && q.internalBinaryWrite(e.lossLessItem, t.tag(9, f.LengthDelimited).fork(), i).join();
+      for (let n of globalThis.Object.keys(e.solution)) t.tag(14, f.LengthDelimited).fork().tag(1, f.LengthDelimited).string(n), t.tag(2, f.LengthDelimited).fork(), Ue.internalBinaryWrite(e.solution[n], t, i), t.join().join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.streamList.length; i++) C.internalBinaryWrite(e.streamList[i], t.tag(5, f.LengthDelimited).fork(), n).join();
-      for (let i = 0; i < e.dashAudio.length; i++) O.internalBinaryWrite(e.dashAudio[i], t.tag(6, f.LengthDelimited).fork(), n).join();
-      e.dolby && j.internalBinaryWrite(e.dolby, t.tag(7, f.LengthDelimited).fork(), n).join(), e.lossLessItem && _.internalBinaryWrite(e.lossLessItem, t.tag(9, f.LengthDelimited).fork(), n).join();
-      for (let i of globalThis.Object.keys(e.solution)) t.tag(14, f.LengthDelimited).fork().tag(1, f.LengthDelimited).string(i), t.tag(2, f.LengthDelimited).fork(), Te.internalBinaryWrite(e.solution[i], t, n), t.join().join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Pe = new He,
+  Je = class extends m {
-  Ue = new Ke,
-  Ge = class extends y {
     constructor() {
       super("bilibili.playershared.Stream", [{
         no: 2,
         name: "dash_video",
         kind: "message",
         oneof: "content",
+        T: () => X
-        T: () => J
       }, {
         no: 3,
         name: "segment_video",
         kind: "message",
         oneof: "content",
+        T: () => _e
-        T: () => $e
       }, {
         no: 4,
         name: "multi_dash_video",
         kind: "message",
         oneof: "content",
+        T: () => Ke
-        T: () => _e
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
       return t.content = {
         oneofKind: void 0
+      }, e !== void 0 && y(this, t, e), t
-      }, e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 2:
+            n.content = {
-            i.content = {
               oneofKind: "dashVideo",
+              dashVideo: X.internalBinaryRead(e, e.uint32(), i, n.content.dashVideo)
-              dashVideo: J.internalBinaryRead(e, e.uint32(), n, i.content.dashVideo)
             };
             break;
           case 3:
+            n.content = {
-            i.content = {
               oneofKind: "segmentVideo",
+              segmentVideo: _e.internalBinaryRead(e, e.uint32(), i, n.content.segmentVideo)
-              segmentVideo: $e.internalBinaryRead(e, e.uint32(), n, i.content.segmentVideo)
             };
             break;
           case 4:
+            n.content = {
-            i.content = {
               oneofKind: "multiDashVideo",
+              multiDashVideo: Ke.internalBinaryRead(e, e.uint32(), i, n.content.multiDashVideo)
-              multiDashVideo: _e.internalBinaryRead(e, e.uint32(), n, i.content.multiDashVideo)
             };
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.content.oneofKind === "dashVideo" && X.internalBinaryWrite(e.content.dashVideo, t.tag(2, f.LengthDelimited).fork(), i).join(), e.content.oneofKind === "segmentVideo" && _e.internalBinaryWrite(e.content.segmentVideo, t.tag(3, f.LengthDelimited).fork(), i).join(), e.content.oneofKind === "multiDashVideo" && Ke.internalBinaryWrite(e.content.multiDashVideo, t.tag(4, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.content.oneofKind === "dashVideo" && J.internalBinaryWrite(e.content.dashVideo, t.tag(2, f.LengthDelimited).fork(), n).join(), e.content.oneofKind === "segmentVideo" && $e.internalBinaryWrite(e.content.segmentVideo, t.tag(3, f.LengthDelimited).fork(), n).join(), e.content.oneofKind === "multiDashVideo" && _e.internalBinaryWrite(e.content.multiDashVideo, t.tag(4, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  L = new Je;
+var Xe = class extends m {
-  C = new Ge;
-var He = class extends y {
     constructor() {
       super("bilibili.playershared.DashVideo", [{
         no: 1,
@@ -2107,77 +2112,77 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.baseUrl = "", t.backupUrl = [], e !== void 0 && y(this, t, e), t
-      return t.baseUrl = "", t.backupUrl = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.baseUrl = e.string();
-            i.baseUrl = e.string();
             break;
           case 2:
+            n.backupUrl.push(e.string());
-            i.backupUrl.push(e.string());
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.baseUrl !== "" && t.tag(1, f.LengthDelimited).string(e.baseUrl);
+      for (let n = 0; n < e.backupUrl.length; n++) t.tag(2, f.LengthDelimited).string(e.backupUrl[n]);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      for (let i = 0; i < e.backupUrl.length; i++) t.tag(2, f.LengthDelimited).string(e.backupUrl[i]);
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  X = new Xe,
+  ze = class extends m {
-  J = new He,
-  Je = class extends y {
     constructor() {
       super("bilibili.playershared.SegmentVideo", [{
         no: 1,
         name: "segment",
         kind: "message",
         repeat: 2,
+        T: () => qe
-        T: () => je
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.segment = [], e !== void 0 && y(this, t, e), t
-      return t.segment = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.segment.push(qe.internalBinaryRead(e, e.uint32(), i));
-            i.segment.push(je.internalBinaryRead(e, e.uint32(), n));
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.segment.length; n++) qe.internalBinaryWrite(e.segment[n], t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.segment.length; i++) je.internalBinaryWrite(e.segment[i], t.tag(1, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  _e = new ze,
+  Ye = class extends m {
-  $e = new Je,
-  Xe = class extends y {
     constructor() {
       super("bilibili.playershared.ResponseUrl", [{
         no: 4,
@@ -2194,77 +2199,77 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.baseUrl = "", t.backupUrl = [], e !== void 0 && y(this, t, e), t
-      return t.baseUrl = "", t.backupUrl = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 4:
+            n.baseUrl = e.string();
-            i.baseUrl = e.string();
             break;
           case 5:
+            n.backupUrl.push(e.string());
-            i.backupUrl.push(e.string());
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.baseUrl !== "" && t.tag(4, f.LengthDelimited).string(e.baseUrl);
+      for (let n = 0; n < e.backupUrl.length; n++) t.tag(5, f.LengthDelimited).string(e.backupUrl[n]);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      for (let i = 0; i < e.backupUrl.length; i++) t.tag(5, f.LengthDelimited).string(e.backupUrl[i]);
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  qe = new Ye,
+  Ze = class extends m {
-  je = new Xe,
-  ze = class extends y {
     constructor() {
       super("bilibili.playershared.MultiDashVideo", [{
         no: 1,
         name: "dash_videos",
         kind: "message",
         repeat: 2,
+        T: () => X
-        T: () => J
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.dashVideos = [], e !== void 0 && y(this, t, e), t
-      return t.dashVideos = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.dashVideos.push(X.internalBinaryRead(e, e.uint32(), i));
-            i.dashVideos.push(J.internalBinaryRead(e, e.uint32(), n));
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.dashVideos.length; n++) X.internalBinaryWrite(e.dashVideos[n], t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.dashVideos.length; i++) J.internalBinaryWrite(e.dashVideos[i], t.tag(1, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Ke = new Ze,
+  Qe = class extends m {
-  _e = new ze,
-  Ye = class extends y {
     constructor() {
       super("bilibili.playershared.DashItem", [{
         no: 2,
@@ -2281,38 +2286,38 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.baseUrl = "", t.backupUrl = [], e !== void 0 && y(this, t, e), t
-      return t.baseUrl = "", t.backupUrl = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 2:
+            n.baseUrl = e.string();
-            i.baseUrl = e.string();
             break;
           case 3:
+            n.backupUrl.push(e.string());
-            i.backupUrl.push(e.string());
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.baseUrl !== "" && t.tag(2, f.LengthDelimited).string(e.baseUrl);
+      for (let n = 0; n < e.backupUrl.length; n++) t.tag(3, f.LengthDelimited).string(e.backupUrl[n]);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      for (let i = 0; i < e.backupUrl.length; i++) t.tag(3, f.LengthDelimited).string(e.backupUrl[i]);
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  O = new Qe,
+  et = class extends m {
-  O = new Ye,
-  Ze = class extends y {
     constructor() {
       super("bilibili.playershared.DolbyItem", [{
         no: 2,
@@ -2324,34 +2329,34 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.audio = [], e !== void 0 && y(this, t, e), t
-      return t.audio = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 2:
+            n.audio.push(O.internalBinaryRead(e, e.uint32(), i));
-            i.audio.push(O.internalBinaryRead(e, e.uint32(), n));
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.audio.length; n++) O.internalBinaryWrite(e.audio[n], t.tag(2, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.audio.length; i++) O.internalBinaryWrite(e.audio[i], t.tag(2, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  _ = new et,
+  tt = class extends m {
-  j = new Ze,
-  Qe = class extends y {
     constructor() {
       super("bilibili.playershared.LossLessItem", [{
         no: 1,
@@ -2372,79 +2377,79 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.isLosslessAudio = !1, t.needVip = !1, e !== void 0 && y(this, t, e), t
-      return t.isLosslessAudio = !1, t.needVip = !1, e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.isLosslessAudio = e.bool();
-            i.isLosslessAudio = e.bool();
             break;
           case 2:
+            n.audio = O.internalBinaryRead(e, e.uint32(), i, n.audio);
-            i.audio = O.internalBinaryRead(e, e.uint32(), n, i.audio);
             break;
           case 3:
+            n.needVip = e.bool();
-            i.needVip = e.bool();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.isLosslessAudio !== !1 && t.tag(1, f.Varint).bool(e.isLosslessAudio), e.audio && O.internalBinaryWrite(e.audio, t.tag(2, f.LengthDelimited).fork(), i).join(), e.needVip !== !1 && t.tag(3, f.Varint).bool(e.needVip);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.isLosslessAudio !== !1 && t.tag(1, f.Varint).bool(e.isLosslessAudio), e.audio && O.internalBinaryWrite(e.audio, t.tag(2, f.LengthDelimited).fork(), n).join(), e.needVip !== !1 && t.tag(3, f.Varint).bool(e.needVip);
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  q = new tt,
+  nt = class extends m {
-  _ = new Qe,
-  et = class extends y {
     constructor() {
       super("bilibili.playershared.StreamSolution", [{
         no: 1,
         name: "stream_list",
         kind: "message",
         repeat: 2,
+        T: () => L
-        T: () => C
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.streamList = [], e !== void 0 && y(this, t, e), t
-      return t.streamList = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.streamList.push(L.internalBinaryRead(e, e.uint32(), i));
-            i.streamList.push(C.internalBinaryRead(e, e.uint32(), n));
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.streamList.length; n++) L.internalBinaryWrite(e.streamList[n], t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.streamList.length; i++) C.internalBinaryWrite(e.streamList[i], t.tag(1, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Ue = new nt,
+  it = class extends m {
-  Te = new et,
-  tt = class extends y {
     constructor() {
       super("bilibili.playershared.PlayArcConf", [{
         no: 1,
@@ -2459,38 +2464,38 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.arcConfs = {}, e !== void 0 && y(this, t, e), t
-      return t.arcConfs = {}, e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            this.binaryReadMap1(n.arcConfs, e, i);
-            this.binaryReadMap1(i.arcConfs, e, n);
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    binaryReadMap1(e, t, i) {
-    binaryReadMap1(e, t, n) {
       let r = t.uint32(),
+        n = t.pos + r,
-        i = t.pos + r,
         d, o;
+      for (; t.pos < n;) {
+        let [l, s] = t.tag();
+        switch (l) {
-      for (; t.pos < i;) {
-        let [s, l] = t.tag();
-        switch (s) {
           case 1:
             d = t.int32();
             break;
           case 2:
+            o = E.internalBinaryRead(t, t.uint32(), i);
-            o = E.internalBinaryRead(t, t.uint32(), n);
             break;
           default:
             throw new globalThis.Error("unknown map entry field for bilibili.playershared.PlayArcConf.arc_confs")
@@ -2498,14 +2503,14 @@
       }
       e[d ?? 0] = o ?? E.create()
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n of globalThis.Object.keys(e.arcConfs)) t.tag(1, f.LengthDelimited).fork().tag(1, f.Varint).int32(parseInt(n)), t.tag(2, f.LengthDelimited).fork(), E.internalBinaryWrite(e.arcConfs[n], t, i), t.join().join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i of globalThis.Object.keys(e.arcConfs)) t.tag(1, f.LengthDelimited).fork().tag(1, f.Varint).int32(parseInt(i)), t.tag(2, f.LengthDelimited).fork(), E.internalBinaryWrite(e.arcConfs[i], t, n), t.join().join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Ve = new it,
+  rt = class extends m {
-  Pe = new tt,
-  nt = class extends y {
     constructor() {
       super("bilibili.playershared.ArcConf", [{
         no: 1,
@@ -2521,7 +2526,7 @@
         no: 3,
         name: "extra_content",
         kind: "message",
+        T: () => Ge
-        T: () => qe
       }, {
         no: 4,
         name: "unsupport_scene",
@@ -2532,44 +2537,44 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.isSupport = !1, t.disabled = !1, t.unsupportScene = [], e !== void 0 && y(this, t, e), t
-      return t.isSupport = !1, t.disabled = !1, t.unsupportScene = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.isSupport = e.bool();
-            i.isSupport = e.bool();
             break;
           case 2:
+            n.disabled = e.bool();
-            i.disabled = e.bool();
             break;
           case 3:
+            n.extraContent = Ge.internalBinaryRead(e, e.uint32(), i, n.extraContent);
-            i.extraContent = qe.internalBinaryRead(e, e.uint32(), n, i.extraContent);
             break;
           case 4:
+            n.unsupportScene.push(e.bytes());
-            i.unsupportScene.push(e.bytes());
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.isSupport !== !1 && t.tag(1, f.Varint).bool(e.isSupport), e.disabled !== !1 && t.tag(2, f.Varint).bool(e.disabled), e.extraContent && Ge.internalBinaryWrite(e.extraContent, t.tag(3, f.LengthDelimited).fork(), i).join();
+      for (let n = 0; n < e.unsupportScene.length; n++) t.tag(4, f.LengthDelimited).bytes(e.unsupportScene[n]);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.isSupport !== !1 && t.tag(1, f.Varint).bool(e.isSupport), e.disabled !== !1 && t.tag(2, f.Varint).bool(e.disabled), e.extraContent && qe.internalBinaryWrite(e.extraContent, t.tag(3, f.LengthDelimited).fork(), n).join();
-      for (let i = 0; i < e.unsupportScene.length; i++) t.tag(4, f.LengthDelimited).bytes(e.unsupportScene[i]);
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  E = new rt,
+  at = class extends m {
-  E = new nt,
-  it = class extends y {
     constructor() {
       super("bilibili.playershared.ExtraContent", [{
         no: 1,
@@ -2585,37 +2590,37 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.disableReason = "", t.disableCode = "0", e !== void 0 && y(this, t, e), t
-      return t.disableReason = "", t.disableCode = "0", e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.disableReason = e.string();
-            i.disableReason = e.string();
             break;
           case 2:
+            n.disableCode = e.int64().toString();
-            i.disableCode = e.int64().toString();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.disableReason !== "" && t.tag(1, f.LengthDelimited).string(e.disableReason), e.disableCode !== "0" && t.tag(2, f.Varint).int64(e.disableCode);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Ge = new at;
+var ot = class extends m {
-  qe = new it;
-var rt = class extends y {
     constructor() {
       super("bilibili.playershared.ViewInfo", [{
         no: 2,
@@ -2627,141 +2632,141 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 2:
+            n.promptBar = e.bytes();
-            i.promptBar = e.bytes();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.promptBar !== void 0 && t.tag(2, f.LengthDelimited).bytes(e.promptBar);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  We = new ot;
+var st = class extends m {
-  xe = new rt;
-var at = class extends y {
     constructor() {
       super("bilibili.app.playerunite.v1.PlayViewUniteReply", [{
         no: 1,
         name: "vod_info",
         kind: "message",
+        T: () => Pe
-        T: () => Ue
       }, {
         no: 2,
         name: "play_arc_conf",
         kind: "message",
+        T: () => Ve
-        T: () => Pe
       }, {
         no: 9,
         name: "view_info",
         kind: "message",
+        T: () => We
-        T: () => xe
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.vodInfo = Pe.internalBinaryRead(e, e.uint32(), i, n.vodInfo);
-            i.vodInfo = Ue.internalBinaryRead(e, e.uint32(), n, i.vodInfo);
             break;
           case 2:
+            n.playArcConf = Ve.internalBinaryRead(e, e.uint32(), i, n.playArcConf);
-            i.playArcConf = Pe.internalBinaryRead(e, e.uint32(), n, i.playArcConf);
             break;
           case 9:
+            n.viewInfo = We.internalBinaryRead(e, e.uint32(), i, n.viewInfo);
-            i.viewInfo = xe.internalBinaryRead(e, e.uint32(), n, i.viewInfo);
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.vodInfo && Pe.internalBinaryWrite(e.vodInfo, t.tag(1, f.LengthDelimited).fork(), i).join(), e.playArcConf && Ve.internalBinaryWrite(e.playArcConf, t.tag(2, f.LengthDelimited).fork(), i).join(), e.viewInfo && We.internalBinaryWrite(e.viewInfo, t.tag(9, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.vodInfo && Ue.internalBinaryWrite(e.vodInfo, t.tag(1, f.LengthDelimited).fork(), n).join(), e.playArcConf && Pe.internalBinaryWrite(e.playArcConf, t.tag(2, f.LengthDelimited).fork(), n).join(), e.viewInfo && xe.internalBinaryWrite(e.viewInfo, t.tag(9, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  lt = new st;
+var ut = class extends m {
-  ot = new at;
-var dt = class extends y {
     constructor() {
       super("bilibili.app.playurl.v1.PlayViewReply", [{
         no: 1,
         name: "video_info",
         kind: "message",
+        T: () => dt
-        T: () => st
       }, {
         no: 5,
         name: "play_arc",
         kind: "message",
+        T: () => ft
-        T: () => lt
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.videoInfo = dt.internalBinaryRead(e, e.uint32(), i, n.videoInfo);
-            i.videoInfo = st.internalBinaryRead(e, e.uint32(), n, i.videoInfo);
             break;
           case 5:
+            n.playArc = ft.internalBinaryRead(e, e.uint32(), i, n.playArc);
-            i.playArc = lt.internalBinaryRead(e, e.uint32(), n, i.playArc);
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.videoInfo && dt.internalBinaryWrite(e.videoInfo, t.tag(1, f.LengthDelimited).fork(), i).join(), e.playArc && ft.internalBinaryWrite(e.playArc, t.tag(5, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.videoInfo && st.internalBinaryWrite(e.videoInfo, t.tag(1, f.LengthDelimited).fork(), n).join(), e.playArc && lt.internalBinaryWrite(e.playArc, t.tag(5, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  yt = new ut,
+  pt = class extends m {
-  ct = new dt,
-  ft = class extends y {
     constructor() {
       super("bilibili.app.playurl.v1.VideoInfo", [{
         no: 5,
         name: "stream_list",
         kind: "message",
         repeat: 2,
+        T: () => L
-        T: () => C
       }, {
         no: 6,
         name: "dash_audio",
@@ -2772,55 +2777,55 @@
         no: 7,
         name: "dolby",
         kind: "message",
+        T: () => _
-        T: () => j
       }, {
         no: 9,
         name: "loss_less_item",
         kind: "message",
+        T: () => q
-        T: () => _
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.streamList = [], t.dashAudio = [], e !== void 0 && y(this, t, e), t
-      return t.streamList = [], t.dashAudio = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 5:
+            n.streamList.push(L.internalBinaryRead(e, e.uint32(), i));
-            i.streamList.push(C.internalBinaryRead(e, e.uint32(), n));
             break;
           case 6:
+            n.dashAudio.push(O.internalBinaryRead(e, e.uint32(), i));
-            i.dashAudio.push(O.internalBinaryRead(e, e.uint32(), n));
             break;
           case 7:
+            n.dolby = _.internalBinaryRead(e, e.uint32(), i, n.dolby);
-            i.dolby = j.internalBinaryRead(e, e.uint32(), n, i.dolby);
             break;
           case 9:
+            n.lossLessItem = q.internalBinaryRead(e, e.uint32(), i, n.lossLessItem);
-            i.lossLessItem = _.internalBinaryRead(e, e.uint32(), n, i.lossLessItem);
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.streamList.length; n++) L.internalBinaryWrite(e.streamList[n], t.tag(5, f.LengthDelimited).fork(), i).join();
+      for (let n = 0; n < e.dashAudio.length; n++) O.internalBinaryWrite(e.dashAudio[n], t.tag(6, f.LengthDelimited).fork(), i).join();
+      e.dolby && _.internalBinaryWrite(e.dolby, t.tag(7, f.LengthDelimited).fork(), i).join(), e.lossLessItem && q.internalBinaryWrite(e.lossLessItem, t.tag(9, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.streamList.length; i++) C.internalBinaryWrite(e.streamList[i], t.tag(5, f.LengthDelimited).fork(), n).join();
-      for (let i = 0; i < e.dashAudio.length; i++) O.internalBinaryWrite(e.dashAudio[i], t.tag(6, f.LengthDelimited).fork(), n).join();
-      e.dolby && j.internalBinaryWrite(e.dolby, t.tag(7, f.LengthDelimited).fork(), n).join(), e.lossLessItem && _.internalBinaryWrite(e.lossLessItem, t.tag(9, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  dt = new pt,
+  ct = class extends m {
-  st = new ft,
-  ut = class extends y {
     constructor() {
       super("bilibili.app.playurl.v1.PlayArcConf", [{
         no: 1,
@@ -2836,83 +2841,83 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.backgroundPlayConf = E.internalBinaryRead(e, e.uint32(), i, n.backgroundPlayConf);
-            i.backgroundPlayConf = E.internalBinaryRead(e, e.uint32(), n, i.backgroundPlayConf);
             break;
           case 3:
+            n.castConf = E.internalBinaryRead(e, e.uint32(), i, n.castConf);
-            i.castConf = E.internalBinaryRead(e, e.uint32(), n, i.castConf);
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.backgroundPlayConf && E.internalBinaryWrite(e.backgroundPlayConf, t.tag(1, f.LengthDelimited).fork(), i).join(), e.castConf && E.internalBinaryWrite(e.castConf, t.tag(3, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.backgroundPlayConf && E.internalBinaryWrite(e.backgroundPlayConf, t.tag(1, f.LengthDelimited).fork(), n).join(), e.castConf && E.internalBinaryWrite(e.castConf, t.tag(3, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  ft = new ct;
+var gt = class extends m {
-  lt = new ut;
-var ht = class extends y {
     constructor() {
       super("bilibili.pgc.gateway.player.v2.PlayViewReply", [{
         no: 5,
         name: "view_info",
         kind: "message",
+        T: () => mt
-        T: () => pt
       }, {
         no: 6,
         name: "play_ext_conf",
         kind: "message",
+        T: () => ht
-        T: () => mt
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 5:
+            n.viewInfo = mt.internalBinaryRead(e, e.uint32(), i, n.viewInfo);
-            i.viewInfo = pt.internalBinaryRead(e, e.uint32(), n, i.viewInfo);
             break;
           case 6:
+            n.playExtConf = ht.internalBinaryRead(e, e.uint32(), i, n.playExtConf);
-            i.playExtConf = mt.internalBinaryRead(e, e.uint32(), n, i.playExtConf);
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.viewInfo && mt.internalBinaryWrite(e.viewInfo, t.tag(5, f.LengthDelimited).fork(), i).join(), e.playExtConf && ht.internalBinaryWrite(e.playExtConf, t.tag(6, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.viewInfo && pt.internalBinaryWrite(e.viewInfo, t.tag(5, f.LengthDelimited).fork(), n).join(), e.playExtConf && mt.internalBinaryWrite(e.playExtConf, t.tag(6, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Rt = new gt,
+  wt = class extends m {
-  kt = new ht,
-  bt = class extends y {
     constructor() {
       super("bilibili.pgc.gateway.player.v2.ViewInfo", [{
         no: 8,
@@ -2924,34 +2929,34 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 8:
+            n.tryWatchPromptBar = e.bytes();
-            i.tryWatchPromptBar = e.bytes();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.tryWatchPromptBar !== void 0 && t.tag(8, f.LengthDelimited).bytes(e.tryWatchPromptBar);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  mt = new wt,
+  kt = class extends m {
-  pt = new bt,
-  gt = class extends y {
     constructor() {
       super("bilibili.pgc.gateway.player.v2.PlayAbilityExtConf", [{
         no: 1,
@@ -2962,42 +2967,42 @@
         no: 3,
         name: "cast_tips",
         kind: "message",
+        T: () => bt
-        T: () => yt
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.allowCloseSubtitle = !1, e !== void 0 && y(this, t, e), t
-      return t.allowCloseSubtitle = !1, e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.allowCloseSubtitle = e.bool();
-            i.allowCloseSubtitle = e.bool();
             break;
           case 3:
+            n.castTips = bt.internalBinaryRead(e, e.uint32(), i, n.castTips);
-            i.castTips = yt.internalBinaryRead(e, e.uint32(), n, i.castTips);
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.allowCloseSubtitle !== !1 && t.tag(1, f.Varint).bool(e.allowCloseSubtitle), e.castTips && bt.internalBinaryWrite(e.castTips, t.tag(3, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.allowCloseSubtitle !== !1 && t.tag(1, f.Varint).bool(e.allowCloseSubtitle), e.castTips && yt.internalBinaryWrite(e.castTips, t.tag(3, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  ht = new kt,
+  Bt = class extends m {
-  mt = new gt,
-  wt = class extends y {
     constructor() {
       super("bilibili.pgc.gateway.player.v2.CastTips", [{
         no: 1,
@@ -3013,51 +3018,51 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.code = 0, t.message = "", e !== void 0 && y(this, t, e), t
-      return t.code = 0, t.message = "", e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.code = e.int32();
-            i.code = e.int32();
             break;
           case 2:
+            n.message = e.string();
-            i.message = e.string();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.code !== 0 && t.tag(1, f.Varint).int32(e.code), e.message !== "" && t.tag(2, f.LengthDelimited).string(e.message);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  bt = new Bt;
+var Xi = (t => (t[t.TAB_NONE = 0] = "TAB_NONE", t[t.TAB_INTRODUCTION = 1] = "TAB_INTRODUCTION", t))(Xi || {}),
+  Yt = (l => (l[l.UNKNOWN = 0] = "UNKNOWN", l[l.UGC_HEADLINE = 3] = "UGC_HEADLINE", l[l.ACTIVITY = 18] = "ACTIVITY", l[l.RELATED_RECOMMEND = 28] = "RELATED_RECOMMEND", l[l.PAY_BAR = 29] = "PAY_BAR", l[l.SPECIALTAG = 37] = "SPECIALTAG", l[l.MERCHANDISE = 55] = "MERCHANDISE", l[l.VIDEO_MENTIONS = 63] = "VIDEO_MENTIONS", l))(Yt || {}),
+  Zt = (o => (o[o.CARD_TYPE_UNKNOWN = 0] = "CARD_TYPE_UNKNOWN", o[o.AV = 1] = "AV", o[o.GAME = 4] = "GAME", o[o.CM_TYPE = 5] = "CM_TYPE", o[o.LIVE = 6] = "LIVE", o[o.AI_RECOMMEND = 7] = "AI_RECOMMEND", o[o.COURSE = 11] = "COURSE", o))(Zt || {}),
+  Ct = class extends m {
-  yt = new wt;
-var Ai = (t => (t[t.TAB_NONE = 0] = "TAB_NONE", t[t.TAB_INTRODUCTION = 1] = "TAB_INTRODUCTION", t))(Ai || {}),
-  Xt = (s => (s[s.UNKNOWN = 0] = "UNKNOWN", s[s.UGC_HEADLINE = 3] = "UGC_HEADLINE", s[s.ACTIVITY = 18] = "ACTIVITY", s[s.RELATED_RECOMMEND = 28] = "RELATED_RECOMMEND", s[s.PAY_BAR = 29] = "PAY_BAR", s[s.SPECIALTAG = 37] = "SPECIALTAG", s[s.MERCHANDISE = 55] = "MERCHANDISE", s[s.VIDEO_MENTIONS = 63] = "VIDEO_MENTIONS", s))(Xt || {}),
-  zt = (o => (o[o.CARD_TYPE_UNKNOWN = 0] = "CARD_TYPE_UNKNOWN", o[o.AV = 1] = "AV", o[o.GAME = 4] = "GAME", o[o.CM_TYPE = 5] = "CM_TYPE", o[o.LIVE = 6] = "LIVE", o[o.AI_RECOMMEND = 7] = "AI_RECOMMEND", o[o.COURSE = 11] = "COURSE", o))(zt || {}),
-  Vt = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.ViewReply", [{
         no: 3,
         name: "req_user",
         kind: "message",
+        T: () => It
-        T: () => Bt
       }, {
         no: 5,
         name: "tab",
         kind: "message",
+        T: () => Nt
-        T: () => Rt
       }, {
         no: 7,
         name: "cm",
@@ -3068,40 +3073,40 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 3:
+            n.reqUser = It.internalBinaryRead(e, e.uint32(), i, n.reqUser);
-            i.reqUser = Bt.internalBinaryRead(e, e.uint32(), n, i.reqUser);
             break;
           case 5:
+            n.tab = Nt.internalBinaryRead(e, e.uint32(), i, n.tab);
-            i.tab = Rt.internalBinaryRead(e, e.uint32(), n, i.tab);
             break;
           case 7:
+            n.cm = e.bytes();
-            i.cm = e.bytes();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.reqUser && It.internalBinaryWrite(e.reqUser, t.tag(3, f.LengthDelimited).fork(), i).join(), e.tab && Nt.internalBinaryWrite(e.tab, t.tag(5, f.LengthDelimited).fork(), i).join(), e.cm !== void 0 && t.tag(7, f.LengthDelimited).bytes(e.cm);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.reqUser && Bt.internalBinaryWrite(e.reqUser, t.tag(3, f.LengthDelimited).fork(), n).join(), e.tab && Rt.internalBinaryWrite(e.tab, t.tag(5, f.LengthDelimited).fork(), n).join(), e.cm !== void 0 && t.tag(7, f.LengthDelimited).bytes(e.cm);
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Qt = new Ct,
+  Et = class extends m {
-  Yt = new Vt,
-  Dt = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.ReqUser", [{
         no: 7,
@@ -3113,228 +3118,228 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 7:
+            n.elecPlusBtn = e.bytes();
-            i.elecPlusBtn = e.bytes();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.elecPlusBtn !== void 0 && t.tag(7, f.LengthDelimited).bytes(e.elecPlusBtn);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  It = new Et,
+  Lt = class extends m {
-  Bt = new Dt,
-  Et = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.Tab", [{
         no: 1,
         name: "tab_module",
         kind: "message",
         repeat: 2,
+        T: () => Tt
-        T: () => It
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.tabModule = [], e !== void 0 && y(this, t, e), t
-      return t.tabModule = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.tabModule.push(Tt.internalBinaryRead(e, e.uint32(), i));
-            i.tabModule.push(It.internalBinaryRead(e, e.uint32(), n));
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.tabModule.length; n++) Tt.internalBinaryWrite(e.tabModule[n], t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.tabModule.length; i++) It.internalBinaryWrite(e.tabModule[i], t.tag(1, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Nt = new Lt,
+  At = class extends m {
-  Rt = new Et,
-  Ct = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.TabModule", [{
         no: 1,
         name: "tab_type",
         kind: "enum",
+        T: () => ["bilibili.app.viewunite.v1.TabType", Xi]
-        T: () => ["bilibili.app.viewunite.v1.TabType", Ai]
       }, {
         no: 2,
         name: "introduction",
         kind: "message",
         oneof: "tab",
+        T: () => Ut
-        T: () => Nt
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
       return t.tabType = 0, t.tab = {
         oneofKind: void 0
+      }, e !== void 0 && y(this, t, e), t
-      }, e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.tabType = e.int32();
-            i.tabType = e.int32();
             break;
           case 2:
+            n.tab = {
-            i.tab = {
               oneofKind: "introduction",
+              introduction: Ut.internalBinaryRead(e, e.uint32(), i, n.tab.introduction)
-              introduction: Nt.internalBinaryRead(e, e.uint32(), n, i.tab.introduction)
             };
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.tabType !== 0 && t.tag(1, f.Varint).int32(e.tabType), e.tab.oneofKind === "introduction" && Ut.internalBinaryWrite(e.tab.introduction, t.tag(2, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.tabType !== 0 && t.tag(1, f.Varint).int32(e.tabType), e.tab.oneofKind === "introduction" && Nt.internalBinaryWrite(e.tab.introduction, t.tag(2, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Tt = new At,
+  St = class extends m {
-  It = new Ct,
-  St = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.IntroductionTab", [{
         no: 2,
         name: "modules",
         kind: "message",
         repeat: 2,
+        T: () => z
-        T: () => X
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.modules = [], e !== void 0 && y(this, t, e), t
-      return t.modules = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 2:
+            n.modules.push(z.internalBinaryRead(e, e.uint32(), i));
-            i.modules.push(X.internalBinaryRead(e, e.uint32(), n));
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.modules.length; n++) z.internalBinaryWrite(e.modules[n], t.tag(2, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.modules.length; i++) X.internalBinaryWrite(e.modules[i], t.tag(2, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Ut = new St,
+  Mt = class extends m {
-  Nt = new St,
-  At = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.Module", [{
         no: 1,
         name: "type",
         kind: "enum",
+        T: () => ["bilibili.app.viewunite.v1.ModuleType", Yt]
-        T: () => ["bilibili.app.viewunite.v1.ModuleType", Xt]
       }, {
         no: 5,
         name: "head_line",
         kind: "message",
         oneof: "data",
+        T: () => Pt
-        T: () => Tt
       }, {
         no: 22,
         name: "relates",
         kind: "message",
         oneof: "data",
+        T: () => Vt
-        T: () => Ut
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
       return t.type = 0, t.data = {
         oneofKind: void 0
+      }, e !== void 0 && y(this, t, e), t
-      }, e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.type = e.int32();
-            i.type = e.int32();
             break;
           case 5:
+            n.data = {
-            i.data = {
               oneofKind: "headLine",
+              headLine: Pt.internalBinaryRead(e, e.uint32(), i, n.data.headLine)
-              headLine: Tt.internalBinaryRead(e, e.uint32(), n, i.data.headLine)
             };
             break;
           case 22:
+            n.data = {
-            i.data = {
               oneofKind: "relates",
+              relates: Vt.internalBinaryRead(e, e.uint32(), i, n.data.relates)
-              relates: Ut.internalBinaryRead(e, e.uint32(), n, i.data.relates)
             };
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.type !== 0 && t.tag(1, f.Varint).int32(e.type), e.data.oneofKind === "headLine" && Pt.internalBinaryWrite(e.data.headLine, t.tag(5, f.LengthDelimited).fork(), i).join(), e.data.oneofKind === "relates" && Vt.internalBinaryWrite(e.data.relates, t.tag(22, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.type !== 0 && t.tag(1, f.Varint).int32(e.type), e.data.oneofKind === "headLine" && Tt.internalBinaryWrite(e.data.headLine, t.tag(5, f.LengthDelimited).fork(), n).join(), e.data.oneofKind === "relates" && Ut.internalBinaryWrite(e.data.relates, t.tag(22, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  z = new Mt,
+  Ft = class extends m {
-  X = new At,
-  Lt = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.Headline", [{
         no: 1,
@@ -3346,79 +3351,79 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.label = e.bytes();
-            i.label = e.bytes();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.label !== void 0 && t.tag(1, f.LengthDelimited).bytes(e.label);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Pt = new Ft,
+  vt = class extends m {
-  Tt = new Lt,
-  Mt = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.Relates", [{
         no: 1,
         name: "cards",
         kind: "message",
         repeat: 2,
+        T: () => Y
-        T: () => z
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.cards = [], e !== void 0 && y(this, t, e), t
-      return t.cards = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.cards.push(Y.internalBinaryRead(e, e.uint32(), i));
-            i.cards.push(z.internalBinaryRead(e, e.uint32(), n));
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.cards.length; n++) Y.internalBinaryWrite(e.cards[n], t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.cards.length; i++) z.internalBinaryWrite(e.cards[i], t.tag(1, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Vt = new vt,
+  $t = class extends m {
-  Ut = new Mt,
-  Ft = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.RelateCard", [{
         no: 1,
         name: "relate_card_type",
         kind: "enum",
+        T: () => ["bilibili.app.viewunite.v1.RelateCardType", Zt]
-        T: () => ["bilibili.app.viewunite.v1.RelateCardType", zt]
       }, {
         no: 11,
         name: "cm_stock",
@@ -3428,45 +3433,45 @@
         no: 12,
         name: "basic_info",
         kind: "message",
+        T: () => Wt
-        T: () => Pt
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.relateCardType = 0, t.cmStock = new Uint8Array(0), e !== void 0 && y(this, t, e), t
-      return t.relateCardType = 0, t.cmStock = new Uint8Array(0), e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.relateCardType = e.int32();
-            i.relateCardType = e.int32();
             break;
           case 11:
+            n.cmStock = e.bytes();
-            i.cmStock = e.bytes();
             break;
           case 12:
+            n.basicInfo = Wt.internalBinaryRead(e, e.uint32(), i, n.basicInfo);
-            i.basicInfo = Pt.internalBinaryRead(e, e.uint32(), n, i.basicInfo);
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.relateCardType !== 0 && t.tag(1, f.Varint).int32(e.relateCardType), e.cmStock.length && t.tag(11, f.LengthDelimited).bytes(e.cmStock), e.basicInfo && Wt.internalBinaryWrite(e.basicInfo, t.tag(12, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.relateCardType !== 0 && t.tag(1, f.Varint).int32(e.relateCardType), e.cmStock.length && t.tag(11, f.LengthDelimited).bytes(e.cmStock), e.basicInfo && Pt.internalBinaryWrite(e.basicInfo, t.tag(12, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Y = new $t,
+  jt = class extends m {
-  z = new Ft,
-  vt = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.CardBasicInfo", [{
         no: 4,
@@ -3482,37 +3487,37 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.uri = "", t.uniqueId = "", e !== void 0 && y(this, t, e), t
-      return t.uri = "", t.uniqueId = "", e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 4:
+            n.uri = e.string();
-            i.uri = e.string();
             break;
           case 6:
+            n.uniqueId = e.string();
-            i.uniqueId = e.string();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.uri !== "" && t.tag(4, f.LengthDelimited).string(e.uri), e.uniqueId !== "" && t.tag(6, f.LengthDelimited).string(e.uniqueId);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Wt = new jt,
+  _t = class extends m {
-  Pt = new vt,
-  $t = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.AIRelateAsyncReply", [{
         no: 1,
@@ -3524,131 +3529,131 @@
         no: 2,
         name: "module",
         kind: "message",
+        T: () => Ot
-        T: () => xt
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.cm = e.bytes();
-            i.cm = e.bytes();
             break;
           case 2:
+            n.module = Ot.internalBinaryRead(e, e.uint32(), i, n.module);
-            i.module = xt.internalBinaryRead(e, e.uint32(), n, i.module);
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.cm !== void 0 && t.tag(1, f.LengthDelimited).bytes(e.cm), e.module && Ot.internalBinaryWrite(e.module, t.tag(2, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.cm !== void 0 && t.tag(1, f.LengthDelimited).bytes(e.cm), e.module && xt.internalBinaryWrite(e.module, t.tag(2, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  en = new _t,
+  qt = class extends m {
-  Zt = new $t,
-  jt = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.AsyncModule", [{
         no: 1,
         name: "modules",
         kind: "message",
         repeat: 2,
+        T: () => z
-        T: () => X
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.modules = [], e !== void 0 && y(this, t, e), t
-      return t.modules = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.modules.push(z.internalBinaryRead(e, e.uint32(), i));
-            i.modules.push(X.internalBinaryRead(e, e.uint32(), n));
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.modules.length; n++) z.internalBinaryWrite(e.modules[n], t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.modules.length; i++) X.internalBinaryWrite(e.modules[i], t.tag(1, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Ot = new qt,
+  Kt = class extends m {
-  xt = new jt,
-  _t = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.RelatesFeedReply", [{
         no: 1,
         name: "relates",
         kind: "message",
         repeat: 2,
+        T: () => Y
-        T: () => z
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.relates = [], e !== void 0 && y(this, t, e), t
-      return t.relates = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.relates.push(Y.internalBinaryRead(e, e.uint32(), i));
-            i.relates.push(z.internalBinaryRead(e, e.uint32(), n));
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.relates.length; n++) Y.internalBinaryWrite(e.relates[n], t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.relates.length; i++) z.internalBinaryWrite(e.relates[i], t.tag(1, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  tn = new Kt;
+var Gt = class extends m {
-  Qt = new _t;
-var qt = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.ViewProgressReply", [{
         no: 1,
         name: "video_guide",
         kind: "message",
+        T: () => xt
-        T: () => Wt
       }, {
         no: 2,
         name: "chronos",
         kind: "message",
+        T: () => G
-        T: () => K
       }, {
         no: 4,
         name: "dm",
@@ -3659,85 +3664,85 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.videoGuide = xt.internalBinaryRead(e, e.uint32(), i, n.videoGuide);
-            i.videoGuide = Wt.internalBinaryRead(e, e.uint32(), n, i.videoGuide);
             break;
           case 2:
+            n.chronos = G.internalBinaryRead(e, e.uint32(), i, n.chronos);
-            i.chronos = K.internalBinaryRead(e, e.uint32(), n, i.chronos);
             break;
           case 4:
+            n.dm = e.bytes();
-            i.dm = e.bytes();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.videoGuide && xt.internalBinaryWrite(e.videoGuide, t.tag(1, f.LengthDelimited).fork(), i).join(), e.chronos && G.internalBinaryWrite(e.chronos, t.tag(2, f.LengthDelimited).fork(), i).join(), e.dm !== void 0 && t.tag(4, f.LengthDelimited).bytes(e.dm);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.videoGuide && Wt.internalBinaryWrite(e.videoGuide, t.tag(1, f.LengthDelimited).fork(), n).join(), e.chronos && K.internalBinaryWrite(e.chronos, t.tag(2, f.LengthDelimited).fork(), n).join(), e.dm !== void 0 && t.tag(4, f.LengthDelimited).bytes(e.dm);
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  nn = new Gt,
+  Ht = class extends m {
-  en = new qt,
-  Kt = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.VideoGuide", [{
         no: 2,
         name: "video_point",
         kind: "message",
+        T: () => Dt
-        T: () => Ot
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 2:
+            n.videoPoint = Dt.internalBinaryRead(e, e.uint32(), i, n.videoPoint);
-            i.videoPoint = Ot.internalBinaryRead(e, e.uint32(), n, i.videoPoint);
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.videoPoint && Dt.internalBinaryWrite(e.videoPoint, t.tag(2, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.videoPoint && Ot.internalBinaryWrite(e.videoPoint, t.tag(2, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  xt = new Ht,
+  Jt = class extends m {
-  Wt = new Kt,
-  Gt = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.VideoViewPoint", [{
         no: 1,
         name: "points",
         kind: "message",
         repeat: 2,
+        T: () => K
-        T: () => q
       }, {
         no: 3,
         name: "point_permanent",
@@ -3747,38 +3752,38 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.points = [], t.pointPermanent = !1, e !== void 0 && y(this, t, e), t
-      return t.points = [], t.pointPermanent = !1, e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.points.push(K.internalBinaryRead(e, e.uint32(), i));
-            i.points.push(q.internalBinaryRead(e, e.uint32(), n));
             break;
           case 3:
+            n.pointPermanent = e.bool();
-            i.pointPermanent = e.bool();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.points.length; n++) K.internalBinaryWrite(e.points[n], t.tag(1, f.LengthDelimited).fork(), i).join();
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.points.length; i++) q.internalBinaryWrite(e.points[i], t.tag(1, f.LengthDelimited).fork(), n).join();
       e.pointPermanent !== !1 && t.tag(3, f.Varint).bool(e.pointPermanent);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Dt = new Jt,
+  Xt = class extends m {
-  Ot = new Gt,
-  Ht = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.VideoPoint", [{
         no: 1,
@@ -3809,46 +3814,46 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.type = 0, t.from = "0", t.to = "0", t.content = "", t.cover = "", e !== void 0 && y(this, t, e), t
-      return t.type = 0, t.from = "0", t.to = "0", t.content = "", t.cover = "", e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.type = e.int32();
-            i.type = e.int32();
             break;
           case 2:
+            n.from = e.int64().toString();
-            i.from = e.int64().toString();
             break;
           case 3:
+            n.to = e.int64().toString();
-            i.to = e.int64().toString();
             break;
           case 4:
+            n.content = e.string();
-            i.content = e.string();
             break;
           case 5:
+            n.cover = e.string();
-            i.cover = e.string();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.type !== 0 && t.tag(1, f.Varint).int32(e.type), e.from !== "0" && t.tag(2, f.Varint).int64(e.from), e.to !== "0" && t.tag(3, f.Varint).int64(e.to), e.content !== "" && t.tag(4, f.LengthDelimited).string(e.content), e.cover !== "" && t.tag(5, f.LengthDelimited).string(e.cover);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  K = new Xt,
+  zt = class extends m {
-  q = new Ht,
-  Jt = class extends y {
     constructor() {
       super("bilibili.app.viewunite.v1.Chronos", [{
         no: 1,
@@ -3870,52 +3875,52 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.md5 = "", t.file = "", e !== void 0 && y(this, t, e), t
-      return t.md5 = "", t.file = "", e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.md5 = e.string();
-            i.md5 = e.string();
             break;
           case 2:
+            n.file = e.string();
-            i.file = e.string();
             break;
           case 3:
+            n.sign = e.string();
-            i.sign = e.string();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.md5 !== "" && t.tag(1, f.LengthDelimited).string(e.md5), e.file !== "" && t.tag(2, f.LengthDelimited).string(e.file), e.sign !== void 0 && t.tag(3, f.LengthDelimited).string(e.sign);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  G = new zt;
+var an = class extends m {
-  K = new Jt;
-var nn = class extends y {
     constructor() {
       super("bilibili.app.view.v1.ViewReply", [{
         no: 4,
         name: "req_user",
         kind: "message",
+        T: () => rn
-        T: () => tn
       }, {
         no: 10,
         name: "relates",
         kind: "message",
         repeat: 2,
+        T: () => Z
-        T: () => Y
       }, {
         no: 23,
         name: "label",
@@ -3950,57 +3955,57 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.relates = [], t.cms = [], t.specialCellNew = [], e !== void 0 && y(this, t, e), t
-      return t.relates = [], t.cms = [], t.specialCellNew = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 4:
+            n.reqUser = rn.internalBinaryRead(e, e.uint32(), i, n.reqUser);
-            i.reqUser = tn.internalBinaryRead(e, e.uint32(), n, i.reqUser);
             break;
           case 10:
+            n.relates.push(Z.internalBinaryRead(e, e.uint32(), i));
-            i.relates.push(Y.internalBinaryRead(e, e.uint32(), n));
             break;
           case 23:
+            n.label = e.bytes();
-            i.label = e.bytes();
             break;
           case 30:
+            n.cms.push(e.bytes());
-            i.cms.push(e.bytes());
             break;
           case 31:
+            n.cmConfig = e.bytes();
-            i.cmConfig = e.bytes();
             break;
           case 41:
+            n.cmIpad = e.bytes();
-            i.cmIpad = e.bytes();
             break;
           case 50:
+            n.specialCellNew.push(e.bytes());
-            i.specialCellNew.push(e.bytes());
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.reqUser && rn.internalBinaryWrite(e.reqUser, t.tag(4, f.LengthDelimited).fork(), i).join();
+      for (let n = 0; n < e.relates.length; n++) Z.internalBinaryWrite(e.relates[n], t.tag(10, f.LengthDelimited).fork(), i).join();
-    internalBinaryWrite(e, t, n) {
-      e.reqUser && tn.internalBinaryWrite(e.reqUser, t.tag(4, f.LengthDelimited).fork(), n).join();
-      for (let i = 0; i < e.relates.length; i++) Y.internalBinaryWrite(e.relates[i], t.tag(10, f.LengthDelimited).fork(), n).join();
       e.label !== void 0 && t.tag(23, f.LengthDelimited).bytes(e.label);
+      for (let n = 0; n < e.cms.length; n++) t.tag(30, f.LengthDelimited).bytes(e.cms[n]);
-      for (let i = 0; i < e.cms.length; i++) t.tag(30, f.LengthDelimited).bytes(e.cms[i]);
       e.cmConfig !== void 0 && t.tag(31, f.LengthDelimited).bytes(e.cmConfig), e.cmIpad !== void 0 && t.tag(41, f.LengthDelimited).bytes(e.cmIpad);
+      for (let n = 0; n < e.specialCellNew.length; n++) t.tag(50, f.LengthDelimited).bytes(e.specialCellNew[n]);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      for (let i = 0; i < e.specialCellNew.length; i++) t.tag(50, f.LengthDelimited).bytes(e.specialCellNew[i]);
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  fn = new an,
+  on = class extends m {
-  ln = new nn,
-  rn = class extends y {
     constructor() {
       super("bilibili.app.view.v1.ReqUser", [{
         no: 9,
@@ -4012,34 +4017,34 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 9:
+            n.elecPlusBtn = e.bytes();
-            i.elecPlusBtn = e.bytes();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.elecPlusBtn !== void 0 && t.tag(9, f.LengthDelimited).bytes(e.elecPlusBtn);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  rn = new on,
+  sn = class extends m {
-  tn = new rn,
-  an = class extends y {
     constructor() {
       super("bilibili.app.view.v1.Relate", [{
         no: 9,
@@ -4055,76 +4060,76 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.uri = "", t.cm = new Uint8Array(0), e !== void 0 && y(this, t, e), t
-      return t.uri = "", t.cm = new Uint8Array(0), e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 9:
+            n.uri = e.string();
-            i.uri = e.string();
             break;
           case 28:
+            n.cm = e.bytes();
-            i.cm = e.bytes();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.uri !== "" && t.tag(9, f.LengthDelimited).string(e.uri), e.cm.length && t.tag(28, f.LengthDelimited).bytes(e.cm);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Z = new sn,
+  ln = class extends m {
-  Y = new an,
-  on = class extends y {
     constructor() {
       super("bilibili.app.view.v1.RelatesFeedReply", [{
         no: 1,
         name: "list",
         kind: "message",
         repeat: 2,
+        T: () => Z
-        T: () => Y
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.list = [], e !== void 0 && y(this, t, e), t
-      return t.list = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.list.push(Z.internalBinaryRead(e, e.uint32(), i));
-            i.list.push(Y.internalBinaryRead(e, e.uint32(), n));
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.list.length; n++) Z.internalBinaryWrite(e.list[n], t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.list.length; i++) Y.internalBinaryWrite(e.list[i], t.tag(1, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  un = new ln;
+var dn = class extends m {
-  dn = new on;
-var sn = class extends y {
     constructor() {
       super("bilibili.app.view.v1.ViewProgressReply", [{
         no: 1,
@@ -4136,13 +4141,13 @@
         no: 2,
         name: "chronos",
         kind: "message",
+        T: () => G
-        T: () => K
       }, {
         no: 4,
         name: "points",
         kind: "message",
         repeat: 2,
+        T: () => K
-        T: () => q
       }, {
         no: 6,
         name: "point_permanent",
@@ -4152,59 +4157,59 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.points = [], t.pointPermanent = !1, e !== void 0 && y(this, t, e), t
-      return t.points = [], t.pointPermanent = !1, e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.videoGuide = e.bytes();
-            i.videoGuide = e.bytes();
             break;
           case 2:
+            n.chronos = G.internalBinaryRead(e, e.uint32(), i, n.chronos);
-            i.chronos = K.internalBinaryRead(e, e.uint32(), n, i.chronos);
             break;
           case 4:
+            n.points.push(K.internalBinaryRead(e, e.uint32(), i));
-            i.points.push(q.internalBinaryRead(e, e.uint32(), n));
             break;
           case 6:
+            n.pointPermanent = e.bool();
-            i.pointPermanent = e.bool();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.videoGuide !== void 0 && t.tag(1, f.LengthDelimited).bytes(e.videoGuide), e.chronos && G.internalBinaryWrite(e.chronos, t.tag(2, f.LengthDelimited).fork(), i).join();
+      for (let n = 0; n < e.points.length; n++) K.internalBinaryWrite(e.points[n], t.tag(4, f.LengthDelimited).fork(), i).join();
-    internalBinaryWrite(e, t, n) {
-      e.videoGuide !== void 0 && t.tag(1, f.LengthDelimited).bytes(e.videoGuide), e.chronos && K.internalBinaryWrite(e.chronos, t.tag(2, f.LengthDelimited).fork(), n).join();
-      for (let i = 0; i < e.points.length; i++) q.internalBinaryWrite(e.points[i], t.tag(4, f.LengthDelimited).fork(), n).join();
       e.pointPermanent !== !1 && t.tag(6, f.Varint).bool(e.pointPermanent);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  pn = new dn;
+var Ln = (n => (n[n.DYN_NONE = 0] = "DYN_NONE", n[n.AV = 2] = "AV", n[n.AD = 15] = "AD", n[n.LIVE_RCMD = 18] = "LIVE_RCMD", n[n.UGC_SEASON = 20] = "UGC_SEASON", n))(Ln || {}),
+  zi = (t => (t[t.MODULE_NONE = 0] = "MODULE_NONE", t[t.MODULE_DYNAMIC = 4] = "MODULE_DYNAMIC", t))(zi || {}),
+  Yi = (t => (t[t.MDL_DYN_ARCHIVE = 0] = "MDL_DYN_ARCHIVE", t[t.MDL_DYN_UGC_SEASON = 14] = "MDL_DYN_UGC_SEASON", t))(Yi || {}),
+  Bn = class extends m {
-  fn = new sn;
-var Wn = (i => (i[i.DYN_NONE = 0] = "DYN_NONE", i[i.AV = 2] = "AV", i[i.AD = 15] = "AD", i[i.LIVE_RCMD = 18] = "LIVE_RCMD", i[i.UGC_SEASON = 20] = "UGC_SEASON", i))(Wn || {}),
-  Li = (t => (t[t.MODULE_NONE = 0] = "MODULE_NONE", t[t.MODULE_DYNAMIC = 4] = "MODULE_DYNAMIC", t))(Li || {}),
-  Mi = (t => (t[t.MDL_DYN_ARCHIVE = 0] = "MDL_DYN_ARCHIVE", t[t.MDL_DYN_UGC_SEASON = 14] = "MDL_DYN_UGC_SEASON", t))(Mi || {}),
-  wn = class extends y {
     constructor() {
       super("bilibili.app.dynamic.v2.DynAllReply", [{
         no: 1,
         name: "dynamic_list",
         kind: "message",
+        T: () => cn
-        T: () => un
       }, {
         no: 2,
         name: "up_list",
         kind: "message",
+        T: () => wn
-        T: () => gn
       }, {
         no: 3,
         name: "topic_list",
@@ -4215,142 +4220,142 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.dynamicList = cn.internalBinaryRead(e, e.uint32(), i, n.dynamicList);
-            i.dynamicList = un.internalBinaryRead(e, e.uint32(), n, i.dynamicList);
             break;
           case 2:
+            n.upList = wn.internalBinaryRead(e, e.uint32(), i, n.upList);
-            i.upList = gn.internalBinaryRead(e, e.uint32(), n, i.upList);
             break;
           case 3:
+            n.topicList = e.bytes();
-            i.topicList = e.bytes();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.dynamicList && cn.internalBinaryWrite(e.dynamicList, t.tag(1, f.LengthDelimited).fork(), i).join(), e.upList && wn.internalBinaryWrite(e.upList, t.tag(2, f.LengthDelimited).fork(), i).join(), e.topicList !== void 0 && t.tag(3, f.LengthDelimited).bytes(e.topicList);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.dynamicList && un.internalBinaryWrite(e.dynamicList, t.tag(1, f.LengthDelimited).fork(), n).join(), e.upList && gn.internalBinaryWrite(e.upList, t.tag(2, f.LengthDelimited).fork(), n).join(), e.topicList !== void 0 && t.tag(3, f.LengthDelimited).bytes(e.topicList);
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  An = new Bn,
+  Rn = class extends m {
-  On = new wn,
-  kn = class extends y {
     constructor() {
       super("bilibili.app.dynamic.v2.DynamicList", [{
         no: 1,
         name: "list",
         kind: "message",
         repeat: 2,
+        T: () => D
-        T: () => cn
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.list = [], e !== void 0 && y(this, t, e), t
-      return t.list = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.list.push(D.internalBinaryRead(e, e.uint32(), i));
-            i.list.push(cn.internalBinaryRead(e, e.uint32(), n));
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.list.length; n++) D.internalBinaryWrite(e.list[n], t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.list.length; i++) cn.internalBinaryWrite(e.list[i], t.tag(1, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  cn = new Rn,
+  In = class extends m {
-  un = new kn,
-  Bn = class extends y {
     constructor() {
       super("bilibili.app.dynamic.v2.DynamicItem", [{
         no: 1,
         name: "card_type",
         kind: "enum",
+        T: () => ["bilibili.app.dynamic.v2.DynamicType", Ln]
-        T: () => ["bilibili.app.dynamic.v2.DynamicType", Wn]
       }, {
         no: 3,
         name: "modules",
         kind: "message",
         repeat: 2,
+        T: () => yn
-        T: () => pn
       }, {
         no: 4,
         name: "extend",
         kind: "message",
+        T: () => gn
-        T: () => bn
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.cardType = 0, t.modules = [], e !== void 0 && y(this, t, e), t
-      return t.cardType = 0, t.modules = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.cardType = e.int32();
-            i.cardType = e.int32();
             break;
           case 3:
+            n.modules.push(yn.internalBinaryRead(e, e.uint32(), i));
-            i.modules.push(pn.internalBinaryRead(e, e.uint32(), n));
             break;
           case 4:
+            n.extend = gn.internalBinaryRead(e, e.uint32(), i, n.extend);
-            i.extend = bn.internalBinaryRead(e, e.uint32(), n, i.extend);
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.cardType !== 0 && t.tag(1, f.Varint).int32(e.cardType);
+      for (let n = 0; n < e.modules.length; n++) yn.internalBinaryWrite(e.modules[n], t.tag(3, f.LengthDelimited).fork(), i).join();
+      e.extend && gn.internalBinaryWrite(e.extend, t.tag(4, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      for (let i = 0; i < e.modules.length; i++) pn.internalBinaryWrite(e.modules[i], t.tag(3, f.LengthDelimited).fork(), n).join();
-      e.extend && bn.internalBinaryWrite(e.extend, t.tag(4, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  D = new In,
+  Nn = class extends m {
-  cn = new Bn,
-  Rn = class extends y {
     constructor() {
       super("bilibili.app.dynamic.v2.Module", [{
         no: 1,
         name: "module_type",
         kind: "enum",
+        T: () => ["bilibili.app.dynamic.v2.DynModuleType", zi]
-        T: () => ["bilibili.app.dynamic.v2.DynModuleType", Li]
       }, {
         no: 5,
         name: "module_dynamic",
@@ -4363,104 +4368,104 @@
       let t = globalThis.Object.create(this.messagePrototype);
       return t.moduleType = 0, t.moduleItem = {
         oneofKind: void 0
+      }, e !== void 0 && y(this, t, e), t
-      }, e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.moduleType = e.int32();
-            i.moduleType = e.int32();
             break;
           case 5:
+            n.moduleItem = {
-            i.moduleItem = {
               oneofKind: "moduleDynamic",
+              moduleDynamic: mn.internalBinaryRead(e, e.uint32(), i, n.moduleItem.moduleDynamic)
-              moduleDynamic: mn.internalBinaryRead(e, e.uint32(), n, i.moduleItem.moduleDynamic)
             };
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
+    }
+    internalBinaryWrite(e, t, i) {
+      e.moduleType !== 0 && t.tag(1, f.Varint).int32(e.moduleType), e.moduleItem.oneofKind === "moduleDynamic" && mn.internalBinaryWrite(e.moduleItem.moduleDynamic, t.tag(5, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      return i
-    }
-    internalBinaryWrite(e, t, n) {
-      e.moduleType !== 0 && t.tag(1, f.Varint).int32(e.moduleType), e.moduleItem.oneofKind === "moduleDynamic" && mn.internalBinaryWrite(e.moduleItem.moduleDynamic, t.tag(5, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  yn = new Nn,
+  Tn = class extends m {
-  pn = new Rn,
-  In = class extends y {
     constructor() {
       super("bilibili.app.dynamic.v2.ModuleDynamic", [{
         no: 1,
         name: "type",
         kind: "enum",
+        T: () => ["bilibili.app.dynamic.v2.ModuleDynamicType", Yi]
-        T: () => ["bilibili.app.dynamic.v2.ModuleDynamicType", Mi]
       }, {
         no: 2,
         name: "dyn_archive",
         kind: "message",
         oneof: "moduleItem",
+        T: () => hn
-        T: () => yn
       }, {
         no: 16,
         name: "dyn_ugc_season",
         kind: "message",
         oneof: "moduleItem",
+        T: () => bn
-        T: () => hn
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
       return t.type = 0, t.moduleItem = {
         oneofKind: void 0
+      }, e !== void 0 && y(this, t, e), t
-      }, e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.type = e.int32();
-            i.type = e.int32();
             break;
           case 2:
+            n.moduleItem = {
-            i.moduleItem = {
               oneofKind: "dynArchive",
+              dynArchive: hn.internalBinaryRead(e, e.uint32(), i, n.moduleItem.dynArchive)
-              dynArchive: yn.internalBinaryRead(e, e.uint32(), n, i.moduleItem.dynArchive)
             };
             break;
           case 16:
+            n.moduleItem = {
-            i.moduleItem = {
               oneofKind: "dynUgcSeason",
+              dynUgcSeason: bn.internalBinaryRead(e, e.uint32(), i, n.moduleItem.dynUgcSeason)
-              dynUgcSeason: hn.internalBinaryRead(e, e.uint32(), n, i.moduleItem.dynUgcSeason)
             };
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.type !== 0 && t.tag(1, f.Varint).int32(e.type), e.moduleItem.oneofKind === "dynArchive" && hn.internalBinaryWrite(e.moduleItem.dynArchive, t.tag(2, f.LengthDelimited).fork(), i).join(), e.moduleItem.oneofKind === "dynUgcSeason" && bn.internalBinaryWrite(e.moduleItem.dynUgcSeason, t.tag(16, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.type !== 0 && t.tag(1, f.Varint).int32(e.type), e.moduleItem.oneofKind === "dynArchive" && yn.internalBinaryWrite(e.moduleItem.dynArchive, t.tag(2, f.LengthDelimited).fork(), n).join(), e.moduleItem.oneofKind === "dynUgcSeason" && hn.internalBinaryWrite(e.moduleItem.dynUgcSeason, t.tag(16, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  mn = new Tn,
+  Un = class extends m {
-  mn = new In,
-  Nn = class extends y {
     constructor() {
       super("bilibili.app.dynamic.v2.MdlDynArchive", [{
         no: 3,
@@ -4471,34 +4476,34 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.uri = "", e !== void 0 && y(this, t, e), t
-      return t.uri = "", e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 3:
+            n.uri = e.string();
-            i.uri = e.string();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.uri !== "" && t.tag(3, f.LengthDelimited).string(e.uri);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  hn = new Un,
+  Pn = class extends m {
-  yn = new Nn,
-  Tn = class extends y {
     constructor() {
       super("bilibili.app.dynamic.v2.MdlDynUGCSeason", [{
         no: 3,
@@ -4509,34 +4514,34 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.uri = "", e !== void 0 && y(this, t, e), t
-      return t.uri = "", e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 3:
+            n.uri = e.string();
-            i.uri = e.string();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.uri !== "" && t.tag(3, f.LengthDelimited).string(e.uri);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  bn = new Pn,
+  Vn = class extends m {
-  hn = new Tn,
-  Un = class extends y {
     constructor() {
       super("bilibili.app.dynamic.v2.Extend", [{
         no: 15,
@@ -4547,41 +4552,41 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.cardUrl = "", e !== void 0 && y(this, t, e), t
-      return t.cardUrl = "", e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 15:
+            n.cardUrl = e.string();
-            i.cardUrl = e.string();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.cardUrl !== "" && t.tag(15, f.LengthDelimited).string(e.cardUrl);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  gn = new Vn,
+  Wn = class extends m {
-  bn = new Un,
-  Pn = class extends y {
     constructor() {
       super("bilibili.app.dynamic.v2.CardVideoUpList", [{
         no: 2,
         name: "list",
         kind: "message",
         repeat: 2,
+        T: () => Q
-        T: () => Z
       }, {
         no: 4,
         name: "show_live_num",
@@ -4592,47 +4597,47 @@
         name: "list_second",
         kind: "message",
         repeat: 2,
+        T: () => Q
-        T: () => Z
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.list = [], t.showLiveNum = 0, t.listSecond = [], e !== void 0 && y(this, t, e), t
-      return t.list = [], t.showLiveNum = 0, t.listSecond = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 2:
+            n.list.push(Q.internalBinaryRead(e, e.uint32(), i));
-            i.list.push(Z.internalBinaryRead(e, e.uint32(), n));
             break;
           case 4:
+            n.showLiveNum = e.int32();
-            i.showLiveNum = e.int32();
             break;
           case 10:
+            n.listSecond.push(Q.internalBinaryRead(e, e.uint32(), i));
-            i.listSecond.push(Z.internalBinaryRead(e, e.uint32(), n));
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.list.length; n++) Q.internalBinaryWrite(e.list[n], t.tag(2, f.LengthDelimited).fork(), i).join();
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.list.length; i++) Z.internalBinaryWrite(e.list[i], t.tag(2, f.LengthDelimited).fork(), n).join();
       e.showLiveNum !== 0 && t.tag(4, f.Varint).int32(e.showLiveNum);
+      for (let n = 0; n < e.listSecond.length; n++) Q.internalBinaryWrite(e.listSecond[n], t.tag(10, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      for (let i = 0; i < e.listSecond.length; i++) Z.internalBinaryWrite(e.listSecond[i], t.tag(10, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  wn = new Wn,
+  On = class extends m {
-  gn = new Pn,
-  xn = class extends y {
     constructor() {
       super("bilibili.app.dynamic.v2.UpListItem", [{
         no: 11,
@@ -4643,41 +4648,196 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.separator = !1, e !== void 0 && y(this, t, e), t
-      return t.separator = !1, e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 11:
+            n.separator = e.bool();
-            i.separator = e.bool();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.separator !== !1 && t.tag(11, f.Varint).bool(e.separator);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
+    }
+  },
+  Q = new On,
+  xn = class extends m {
+    constructor() {
+      super("bilibili.app.dynamic.v2.DynAllPersonalReply", [{
+        no: 1,
+        name: "list",
+        kind: "message",
+        repeat: 2,
+        T: () => D
+      }])
+    }
+    create(e) {
+      let t = globalThis.Object.create(this.messagePrototype);
+      return t.list = [], e !== void 0 && y(this, t, e), t
+    }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
+        d = e.pos + t;
+      for (; e.pos < d;) {
+        let [o, l] = e.tag();
+        switch (o) {
+          case 1:
+            n.list.push(D.internalBinaryRead(e, e.uint32(), i));
+            break;
+          default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
+        }
+      }
+      return n
+    }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.list.length; n++) D.internalBinaryWrite(e.list[n], t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
+    }
+  },
+  Sn = new xn,
+  Dn = class extends m {
+    constructor() {
+      super("bilibili.app.dynamic.v2.DynVideoReply", [{
+        no: 1,
+        name: "dynamic_list",
+        kind: "message",
+        T: () => kn
+      }])
+    }
+    create(e) {
+      let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
+    }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
+        d = e.pos + t;
+      for (; e.pos < d;) {
+        let [o, l] = e.tag();
+        switch (o) {
+          case 1:
+            n.dynamicList = kn.internalBinaryRead(e, e.uint32(), i, n.dynamicList);
+            break;
+          default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
+        }
+      }
+      return n
+    }
+    internalBinaryWrite(e, t, i) {
+      e.dynamicList && kn.internalBinaryWrite(e.dynamicList, t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Mn = new Dn,
+  Cn = class extends m {
+    constructor() {
+      super("bilibili.app.dynamic.v2.CardVideoDynList", [{
+        no: 1,
+        name: "list",
+        kind: "message",
+        repeat: 2,
+        T: () => D
+      }])
+    }
+    create(e) {
+      let t = globalThis.Object.create(this.messagePrototype);
+      return t.list = [], e !== void 0 && y(this, t, e), t
+    }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
+        d = e.pos + t;
+      for (; e.pos < d;) {
+        let [o, l] = e.tag();
+        switch (o) {
+          case 1:
+            n.list.push(D.internalBinaryRead(e, e.uint32(), i));
+            break;
+          default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
+        }
+      }
+      return n
+    }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.list.length; n++) D.internalBinaryWrite(e.list[n], t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
+    }
+  },
+  kn = new Cn,
+  En = class extends m {
+    constructor() {
+      super("bilibili.app.dynamic.v2.DynVideoPersonalReply", [{
+        no: 1,
+        name: "list",
+        kind: "message",
+        repeat: 2,
+        T: () => D
+      }])
+    }
+    create(e) {
+      let t = globalThis.Object.create(this.messagePrototype);
+      return t.list = [], e !== void 0 && y(this, t, e), t
+    }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
+        d = e.pos + t;
+      for (; e.pos < d;) {
+        let [o, l] = e.tag();
+        switch (o) {
+          case 1:
+            n.list.push(D.internalBinaryRead(e, e.uint32(), i));
+            break;
+          default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
+        }
+      }
+      return n
+    }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.list.length; n++) D.internalBinaryWrite(e.list[n], t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
+    }
+  },
+  Fn = new En;
+var jn = class extends m {
-  Z = new xn;
-var En = class extends y {
     constructor() {
       super("bilibili.app.card.v1.Card", [{
         no: 1,
         name: "small_cover_v5",
         kind: "message",
         oneof: "item",
+        T: () => vn
-        T: () => Vn
       }, {
         no: 10,
         name: "rcmd_one_item",
@@ -4702,93 +4862,93 @@
       let t = globalThis.Object.create(this.messagePrototype);
       return t.item = {
         oneofKind: void 0
+      }, e !== void 0 && y(this, t, e), t
-      }, e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.item = {
-            i.item = {
               oneofKind: "smallCoverV5",
+              smallCoverV5: vn.internalBinaryRead(e, e.uint32(), i, n.item.smallCoverV5)
-              smallCoverV5: Vn.internalBinaryRead(e, e.uint32(), n, i.item.smallCoverV5)
             };
             break;
           case 10:
+            n.item = {
-            i.item = {
               oneofKind: "rcmdOneItem",
               rcmdOneItem: e.bytes()
             };
             break;
           case 11:
+            n.item = {
-            i.item = {
               oneofKind: "smallCoverV5Ad",
               smallCoverV5Ad: e.bytes()
             };
             break;
           case 12:
+            n.item = {
-            i.item = {
               oneofKind: "topicList",
               topicList: e.bytes()
             };
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.item.oneofKind === "smallCoverV5" && vn.internalBinaryWrite(e.item.smallCoverV5, t.tag(1, f.LengthDelimited).fork(), i).join(), e.item.oneofKind === "rcmdOneItem" && t.tag(10, f.LengthDelimited).bytes(e.item.rcmdOneItem), e.item.oneofKind === "smallCoverV5Ad" && t.tag(11, f.LengthDelimited).bytes(e.item.smallCoverV5Ad), e.item.oneofKind === "topicList" && t.tag(12, f.LengthDelimited).bytes(e.item.topicList);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.item.oneofKind === "smallCoverV5" && Vn.internalBinaryWrite(e.item.smallCoverV5, t.tag(1, f.LengthDelimited).fork(), n).join(), e.item.oneofKind === "rcmdOneItem" && t.tag(10, f.LengthDelimited).bytes(e.item.rcmdOneItem), e.item.oneofKind === "smallCoverV5Ad" && t.tag(11, f.LengthDelimited).bytes(e.item.smallCoverV5Ad), e.item.oneofKind === "topicList" && t.tag(12, f.LengthDelimited).bytes(e.item.topicList);
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Oe = new jn,
+  _n = class extends m {
-  We = new En,
-  Cn = class extends y {
     constructor() {
       super("bilibili.app.card.v1.SmallCoverV5", [{
         no: 1,
         name: "base",
         kind: "message",
+        T: () => $n
-        T: () => Dn
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.base = $n.internalBinaryRead(e, e.uint32(), i, n.base);
-            i.base = Dn.internalBinaryRead(e, e.uint32(), n, i.base);
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.base && $n.internalBinaryWrite(e.base, t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.base && Dn.internalBinaryWrite(e.base, t.tag(1, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  vn = new _n,
+  qn = class extends m {
-  Vn = new Cn,
-  Sn = class extends y {
     constructor() {
       super("bilibili.app.card.v1.Base", [{
         no: 7,
@@ -4809,79 +4969,79 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.uri = "", t.adInfo = new Uint8Array(0), t.fromType = "", e !== void 0 && y(this, t, e), t
-      return t.uri = "", t.adInfo = new Uint8Array(0), t.fromType = "", e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 7:
+            n.uri = e.string();
-            i.uri = e.string();
             break;
           case 12:
+            n.adInfo = e.bytes();
-            i.adInfo = e.bytes();
             break;
           case 14:
+            n.fromType = e.string();
-            i.fromType = e.string();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.uri !== "" && t.tag(7, f.LengthDelimited).string(e.uri), e.adInfo.length && t.tag(12, f.LengthDelimited).bytes(e.adInfo), e.fromType !== "" && t.tag(14, f.LengthDelimited).string(e.fromType);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  $n = new qn;
+var Kn = class extends m {
-  Dn = new Sn;
-var An = class extends y {
     constructor() {
       super("bilibili.app.show.popular.v1.PopularReply", [{
         no: 1,
         name: "items",
         kind: "message",
         repeat: 2,
+        T: () => Oe
-        T: () => We
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.items = [], e !== void 0 && y(this, t, e), t
-      return t.items = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.items.push(Oe.internalBinaryRead(e, e.uint32(), i));
-            i.items.push(We.internalBinaryRead(e, e.uint32(), n));
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.items.length; n++) Oe.internalBinaryWrite(e.items[n], t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.items.length; i++) We.internalBinaryWrite(e.items[i], t.tag(1, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Gn = new Kn;
+var Jn = class extends m {
-  Ln = new An;
-var Fn = class extends y {
     constructor() {
       super("bilibili.community.service.dm.v1.DmViewReply", [{
         no: 18,
@@ -4893,7 +5053,7 @@
         no: 22,
         name: "command",
         kind: "message",
+        T: () => Hn
-        T: () => Mn
       }, {
         no: 25,
         name: "qoe",
@@ -4904,41 +5064,41 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.activityMeta = [], e !== void 0 && y(this, t, e), t
-      return t.activityMeta = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 18:
+            n.activityMeta.push(e.string());
-            i.activityMeta.push(e.string());
             break;
           case 22:
+            n.command = Hn.internalBinaryRead(e, e.uint32(), i, n.command);
-            i.command = Mn.internalBinaryRead(e, e.uint32(), n, i.command);
             break;
           case 25:
+            n.qoe = e.bytes();
-            i.qoe = e.bytes();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.activityMeta.length; n++) t.tag(18, f.LengthDelimited).string(e.activityMeta[n]);
+      e.command && Hn.internalBinaryWrite(e.command, t.tag(22, f.LengthDelimited).fork(), i).join(), e.qoe !== void 0 && t.tag(25, f.LengthDelimited).bytes(e.qoe);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.activityMeta.length; i++) t.tag(18, f.LengthDelimited).string(e.activityMeta[i]);
-      e.command && Mn.internalBinaryWrite(e.command, t.tag(22, f.LengthDelimited).fork(), n).join(), e.qoe !== void 0 && t.tag(25, f.LengthDelimited).bytes(e.qoe);
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  zn = new Jn,
+  Xn = class extends m {
-  $n = new Fn,
-  vn = class extends y {
     constructor() {
       super("bilibili.community.service.dm.v1.Command", [{
         no: 1,
@@ -4950,35 +5110,35 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.commandDms = [], e !== void 0 && y(this, t, e), t
-      return t.commandDms = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.commandDms.push(e.bytes());
-            i.commandDms.push(e.bytes());
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.commandDms.length; n++) t.tag(1, f.LengthDelimited).bytes(e.commandDms[n]);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.commandDms.length; i++) t.tag(1, f.LengthDelimited).bytes(e.commandDms[i]);
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Hn = new Xn;
+var ai = (l => (l[l.UNKNOWN = 0] = "UNKNOWN", l[l.OGV_GRADE = 1] = "OGV_GRADE", l[l.UP_PROTECTION = 2] = "UP_PROTECTION", l[l.CM = 3] = "CM", l[l.UP_SELECTION = 4] = "UP_SELECTION", l[l.OPERATION = 5] = "OPERATION", l[l.VOTE = 6] = "VOTE", l[l.ESPORTS_GRADE = 7] = "ESPORTS_GRADE", l))(ai || {}),
+  ei = class extends m {
-  Mn = new vn;
-var zn = (s => (s[s.UNKNOWN = 0] = "UNKNOWN", s[s.OGV_GRADE = 1] = "OGV_GRADE", s[s.UP_PROTECTION = 2] = "UP_PROTECTION", s[s.CM = 3] = "CM", s[s.UP_SELECTION = 4] = "UP_SELECTION", s[s.OPERATION = 5] = "OPERATION", s[s.VOTE = 6] = "VOTE", s[s.ESPORTS_GRADE = 7] = "ESPORTS_GRADE", s))(zn || {}),
-  Kn = class extends y {
     constructor() {
       super("bilibili.main.community.reply.v1.MainListReply", [{
         no: 11,
@@ -4991,7 +5151,7 @@
         name: "top_replies",
         kind: "message",
         repeat: 2,
+        T: () => Yn
-        T: () => jn
       }, {
         no: 27,
         name: "mixed_cards",
@@ -5003,89 +5163,89 @@
         name: "subject_top_cards",
         kind: "message",
         repeat: 2,
+        T: () => Qn
-        T: () => qn
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.topReplies = [], t.mixedCards = [], t.subjectTopCards = [], e !== void 0 && y(this, t, e), t
-      return t.topReplies = [], t.mixedCards = [], t.subjectTopCards = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 11:
+            n.cm = e.bytes();
-            i.cm = e.bytes();
             break;
           case 14:
+            n.topReplies.push(Yn.internalBinaryRead(e, e.uint32(), i));
-            i.topReplies.push(jn.internalBinaryRead(e, e.uint32(), n));
             break;
           case 27:
+            n.mixedCards.push(e.bytes());
-            i.mixedCards.push(e.bytes());
             break;
           case 28:
+            n.subjectTopCards.push(Qn.internalBinaryRead(e, e.uint32(), i));
-            i.subjectTopCards.push(qn.internalBinaryRead(e, e.uint32(), n));
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.cm !== void 0 && t.tag(11, f.LengthDelimited).bytes(e.cm);
+      for (let n = 0; n < e.topReplies.length; n++) Yn.internalBinaryWrite(e.topReplies[n], t.tag(14, f.LengthDelimited).fork(), i).join();
+      for (let n = 0; n < e.mixedCards.length; n++) t.tag(27, f.LengthDelimited).bytes(e.mixedCards[n]);
+      for (let n = 0; n < e.subjectTopCards.length; n++) Qn.internalBinaryWrite(e.subjectTopCards[n], t.tag(28, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      for (let i = 0; i < e.topReplies.length; i++) jn.internalBinaryWrite(e.topReplies[i], t.tag(14, f.LengthDelimited).fork(), n).join();
-      for (let i = 0; i < e.mixedCards.length; i++) t.tag(27, f.LengthDelimited).bytes(e.mixedCards[i]);
-      for (let i = 0; i < e.subjectTopCards.length; i++) qn.internalBinaryWrite(e.subjectTopCards[i], t.tag(28, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  oi = new ei,
+  ti = class extends m {
-  Yn = new Kn,
-  Gn = class extends y {
     constructor() {
       super("bilibili.main.community.reply.v1.ReplyInfo", [{
         no: 12,
         name: "content",
         kind: "message",
+        T: () => Zn
-        T: () => _n
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && y(this, t, e), t
-      return e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 12:
+            n.content = Zn.internalBinaryRead(e, e.uint32(), i, n.content);
-            i.content = _n.internalBinaryRead(e, e.uint32(), n, i.content);
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      e.content && Zn.internalBinaryWrite(e.content, t.tag(12, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      e.content && _n.internalBinaryWrite(e.content, t.tag(12, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Yn = new ti,
+  ni = class extends m {
-  jn = new Gn,
-  Hn = class extends y {
     constructor() {
       super("bilibili.main.community.reply.v1.Content", [{
         no: 1,
@@ -5099,63 +5259,63 @@
         K: 9,
         V: {
           kind: "message",
+          T: () => xe
-          T: () => Oe
         }
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.message = "", t.urls = {}, e !== void 0 && y(this, t, e), t
-      return t.message = "", t.urls = {}, e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.message = e.string();
-            i.message = e.string();
             break;
           case 5:
+            this.binaryReadMap5(n.urls, e, i);
-            this.binaryReadMap5(i.urls, e, n);
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    binaryReadMap5(e, t, i) {
-    binaryReadMap5(e, t, n) {
       let r = t.uint32(),
+        n = t.pos + r,
-        i = t.pos + r,
         d, o;
+      for (; t.pos < n;) {
+        let [l, s] = t.tag();
+        switch (l) {
-      for (; t.pos < i;) {
-        let [s, l] = t.tag();
-        switch (s) {
           case 1:
             d = t.string();
             break;
           case 2:
+            o = xe.internalBinaryRead(t, t.uint32(), i);
-            o = Oe.internalBinaryRead(t, t.uint32(), n);
             break;
           default:
             throw new globalThis.Error("unknown map entry field for bilibili.main.community.reply.v1.Content.urls")
         }
       }
+      e[d ?? ""] = o ?? xe.create()
-      e[d ?? ""] = o ?? Oe.create()
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.message !== "" && t.tag(1, f.LengthDelimited).string(e.message);
+      for (let n of globalThis.Object.keys(e.urls)) t.tag(5, f.LengthDelimited).fork().tag(1, f.LengthDelimited).string(n), t.tag(2, f.LengthDelimited).fork(), xe.internalBinaryWrite(e.urls[n], t, i), t.join().join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      for (let i of globalThis.Object.keys(e.urls)) t.tag(5, f.LengthDelimited).fork().tag(1, f.LengthDelimited).string(i), t.tag(2, f.LengthDelimited).fork(), Oe.internalBinaryWrite(e.urls[i], t, n), t.join().join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Zn = new ni,
+  ii = class extends m {
-  _n = new Hn,
-  Jn = class extends y {
     constructor() {
       super("bilibili.main.community.reply.v1.Url", [{
         no: 1,
@@ -5176,117 +5336,117 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.title = "", t.appName = "", t.appPackageName = "", e !== void 0 && y(this, t, e), t
-      return t.title = "", t.appName = "", t.appPackageName = "", e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.title = e.string();
-            i.title = e.string();
             break;
           case 5:
+            n.appName = e.string();
-            i.appName = e.string();
             break;
           case 6:
+            n.appPackageName = e.string();
-            i.appPackageName = e.string();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.title !== "" && t.tag(1, f.LengthDelimited).string(e.title), e.appName !== "" && t.tag(5, f.LengthDelimited).string(e.appName), e.appPackageName !== "" && t.tag(6, f.LengthDelimited).string(e.appPackageName);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  xe = new ii,
+  ri = class extends m {
-  Oe = new Jn,
-  Xn = class extends y {
     constructor() {
       super("bilibili.main.community.reply.v1.SubjectTopCard", [{
         no: 1,
         name: "type",
         kind: "enum",
+        T: () => ["bilibili.main.community.reply.v1.Type", ai]
-        T: () => ["bilibili.main.community.reply.v1.Type", zn]
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.type = 0, e !== void 0 && y(this, t, e), t
-      return t.type = 0, e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.type = e.int32();
-            i.type = e.int32();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.type !== 0 && t.tag(1, f.Varint).int32(e.type);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Qn = new ri;
+var li = class extends m {
-  qn = new Xn;
-var Qn = class extends y {
     constructor() {
       super("bilibili.polymer.app.search.v1.SearchAllResponse", [{
         no: 4,
         name: "item",
         kind: "message",
         repeat: 2,
+        T: () => si
-        T: () => Zn
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.item = [], e !== void 0 && y(this, t, e), t
-      return t.item = [], e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 4:
+            n.item.push(si.internalBinaryRead(e, e.uint32(), i));
-            i.item.push(Zn.internalBinaryRead(e, e.uint32(), n));
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.item.length; n++) si.internalBinaryWrite(e.item[n], t.tag(4, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-    internalBinaryWrite(e, t, n) {
-      for (let i = 0; i < e.item.length; i++) Zn.internalBinaryWrite(e.item[i], t.tag(4, f.LengthDelimited).fork(), n).join();
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  fi = new li,
+  di = class extends m {
-  ti = new Qn,
-  ei = class extends y {
     constructor() {
       super("bilibili.polymer.app.search.v1.Item", [{
         no: 1,
@@ -5302,81 +5462,158 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.uri = "", t.linktype = "", e !== void 0 && y(this, t, e), t
-      return t.uri = "", t.linktype = "", e !== void 0 && m(this, t, e), t
     }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
-    internalBinaryRead(e, t, n, r) {
-      let i = r ?? this.create(),
         d = e.pos + t;
       for (; e.pos < d;) {
+        let [o, l] = e.tag();
-        let [o, s] = e.tag();
         switch (o) {
           case 1:
+            n.uri = e.string();
-            i.uri = e.string();
             break;
           case 4:
+            n.linktype = e.string();
-            i.linktype = e.string();
             break;
           default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
-            let l = n.readUnknownField;
-            if (l === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${s}) for ${this.typeName}`);
-            let u = e.skip(s);
-            l !== !1 && (l === !0 ? c.onRead : l)(this.typeName, i, o, s, u)
         }
       }
+      return n
-      return i
     }
+    internalBinaryWrite(e, t, i) {
-    internalBinaryWrite(e, t, n) {
       e.uri !== "" && t.tag(1, f.LengthDelimited).string(e.uri), e.linktype !== "" && t.tag(4, f.LengthDelimited).string(e.linktype);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
-      let r = n.writeUnknownFields;
-      return r !== !1 && (r == !0 ? c.onWrite : r)(this.typeName, e, t), t
     }
   },
+  si = new di;
+var pi = class extends m {
+    constructor() {
+      super("bilibili.app.interface.v1.CursorV2Reply", [{
+        no: 1,
+        name: "items",
+        kind: "message",
+        repeat: 2,
+        T: () => ui
+      }])
+    }
+    create(e) {
+      let t = globalThis.Object.create(this.messagePrototype);
+      return t.items = [], e !== void 0 && y(this, t, e), t
+    }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
+        d = e.pos + t;
+      for (; e.pos < d;) {
+        let [o, l] = e.tag();
+        switch (o) {
+          case 1:
+            n.items.push(ui.internalBinaryRead(e, e.uint32(), i));
+            break;
+          default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
+        }
+      }
+      return n
+    }
+    internalBinaryWrite(e, t, i) {
+      for (let n = 0; n < e.items.length; n++) ui.internalBinaryWrite(e.items[n], t.tag(1, f.LengthDelimited).fork(), i).join();
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
+    }
+  },
+  yi = new pi,
+  ci = class extends m {
+    constructor() {
+      super("bilibili.app.interface.v1.CursorItem", [{
+        no: 7,
+        name: "uri",
+        kind: "scalar",
+        T: 9
+      }])
+    }
+    create(e) {
+      let t = globalThis.Object.create(this.messagePrototype);
+      return t.uri = "", e !== void 0 && y(this, t, e), t
+    }
+    internalBinaryRead(e, t, i, r) {
+      let n = r ?? this.create(),
+        d = e.pos + t;
+      for (; e.pos < d;) {
+        let [o, l] = e.tag();
+        switch (o) {
+          case 7:
+            n.uri = e.string();
+            break;
+          default:
+            let s = i.readUnknownField;
+            if (s === "throw") throw new globalThis.Error(`Unknown field ${o} (wire type ${l}) for ${this.typeName}`);
+            let u = e.skip(l);
+            s !== !1 && (s === !0 ? p.onRead : s)(this.typeName, n, o, l, u)
+        }
+      }
+      return n
+    }
+    internalBinaryWrite(e, t, i) {
+      e.uri !== "" && t.tag(7, f.LengthDelimited).string(e.uri);
+      let r = i.writeUnknownFields;
+      return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
+    }
+  },
+  ui = new ci;
-  Zn = new ei;
 
+function mi(a, e, t) {
+  let i = [];
+  Lr(a) || (a = []);
-function ni(a, e, t) {
-  let n = [];
-  wr(a) || (a = []);
   let r = 0,
+    n = 0,
-    i = 0,
     d = 0;
+  for (; n < a.length || d < e.length;) {
-  for (; i < a.length || d < e.length;) {
     if (d < e.length && r >= e[d][0]) {
+      let [o, l] = e[d];
+      if (r >= l) {
-      let [o, s] = e[d];
-      if (r >= s) {
         d++;
         continue
       }
+      i.push({
-      n.push({
         type: 2,
         from: String(Math.max(r, o)),
+        to: String(l),
-        to: String(s),
         content: "\u5E7F\u544A",
         cover: ""
+      }), r = l, d++;
-      }), r = s, d++;
       continue
     }
+    if (n < a.length) {
+      let o = a[n],
+        l = Number(o.to);
+      if (r >= l) {
+        n++;
-    if (i < a.length) {
-      let o = a[i],
-        s = Number(o.to);
-      if (r >= s) {
-        i++;
         continue
       }
+      if (d < e.length && e[d][0] < l) {
+        let s = e[d][0];
+        s > r && (i.push({
-      if (d < e.length && e[d][0] < s) {
-        let l = e[d][0];
-        l > r && (n.push({
           ...o,
           from: String(r),
+          to: String(s)
+        }), r = s)
+      } else i.push({
-          to: String(l)
-        }), r = l)
-      } else n.push({
         ...o,
         from: String(r),
+        to: String(l)
+      }), r = l, n++
-        to: String(s)
-      }), r = s, i++
     } else {
       let o = e[d][0];
+      r < o && (i.push({
-      r < o && (n.push({
         type: 2,
         from: String(r),
         to: String(o),
@@ -5385,39 +5622,39 @@
       }), r = o)
     }
   }
+  return a.length === 0 && r < t && i.push({
-  return a.length === 0 && r < t && n.push({
     type: 2,
     from: String(r),
     to: String(t),
     content: "\u6B63\u7247",
     cover: ""
+  }), i
-  }), n
 }
 
+function Lr(a) {
-function wr(a) {
   if (a.length === 0) return !0;
   if (a[0].from !== "0") return !1;
   for (let e = 1; e < a.length; e++)
     if (a[e - 1].to !== a[e].from) return !1;
   return !0
 }
+var De;
-var Ve;
 
+function M(a, e) {
+  return De ??= Zi(), De.optimizeMediaUri(a, e || "upos-sz-mirrorcos.bilivideo.com")
-function F(a, e) {
-  return Ve ??= Fi(), Ve.optimizeMediaUri(a, e || "upos-sz-mirrorcos.bilivideo.com")
 }
 
+function H(a, e) {
+  De ??= Zi(), De.optimizeMediaResource(a, e || "upos-sz-mirrorcos.bilivideo.com")
-function G(a, e) {
-  Ve ??= Fi(), Ve.optimizeMediaResource(a, e || "upos-sz-mirrorcos.bilivideo.com")
 }
 
+function Zi() {
-function Fi() {
   let a = ["upos-sz-mirror14b.bilivideo.com"],
     e = [".mountaintoys.cn"],
     t = ["mcdn", "302ppio", "bcache"],
+    i = /^https?:\/\/(?:upos-\w+-(?!302)[^/]+|(?:upos|proxy)-tf-[^/]+)\.(?:bilivideo|akamaized)\.(?:com|net)\/upgcxcode/,
-    n = /^https?:\/\/(?:upos-\w+-(?!302)[^/]+|(?:upos|proxy)-tf-[^/]+)\.(?:bilivideo|akamaized)\.(?:com|net)\/upgcxcode/,
     r = /^https?:\/\/(?:(?:\d{1,3}\.){3}\d{1,3}|[^/]+\.mcdn\.bilivideo\.(?:cn|com|net))(?::\d{1,5})?\/v\d\/resource/,
+    n = /^upos-\w+-mirror(?!cos|ali)/,
-    i = /^upos-\w+-mirror(?!cos|ali)/,
     d = {
       MIRROR: 1,
       PCDN: 2,
@@ -5429,41 +5666,41 @@
   function o(h) {
     let B = h.hostname,
       T = h.pathname,
+      x = h.href;
-      V = h.href;
     if (T.startsWith("/upgcxcode/")) {
+      let A = h.searchParams.get("os") || "";
+      return a.includes(B) || t.includes(A) ? "PCDN" : i.test(x) ? B.includes("mirror") ? "MIRROR" : "OS" : "PCDN"
-      let S = h.searchParams.get("os") || "";
-      return a.includes(B) || t.includes(S) ? "PCDN" : n.test(V) ? B.includes("mirror") ? "MIRROR" : "OS" : "PCDN"
     }
+    return r.test(x) ? "MCDN" : e.some(A => B.endsWith(A)) && T.startsWith("/v1/resource/") ? (V.info(`[Bilibili] Forcing proxy for CDN url: ${h}`), "MCDN") : (V.info(`[Bilibili] Unknown CDN type, url: ${h}`), "UNKNOWN")
-    return r.test(V) ? "MCDN" : e.some(S => B.endsWith(S)) && T.startsWith("/v1/resource/") ? (x.info(`[Bilibili] Forcing proxy for CDN url: ${h}`), "MCDN") : (x.info(`[Bilibili] Unknown CDN type, url: ${h}`), "UNKNOWN")
   }
 
+  function l(h, B) {
-  function s(h, B) {
     return h.protocol = "http:", h.port = "", h.host = B, h.href
   }
 
+  function s(h) {
-  function l(h) {
     let B = new URL("http://proxy-tf-all-ws.bilivideo.com/");
     return B.searchParams.set("url", h.href), B.href
   }
 
   function u(h, B, T) {
+    return B === "PCDN" || B === "MIRROR" && n.test(h.hostname) ? l(h, T) : B === "MCDN" ? s(h) : h.href
-    return B === "PCDN" || B === "MIRROR" && i.test(h.hostname) ? s(h, T) : B === "MCDN" ? l(h) : h.href
   }
 
   function w(h, B) {
     let T = "base_url" in h,
+      x = T ? [h.base_url, ...h.backup_url] : [h.baseUrl, ...h.backupUrl],
+      [A, ...ee] = x.map(F => {
+        let $ = new URL(F),
+          C = o($);
-      V = T ? [h.base_url, ...h.backup_url] : [h.baseUrl, ...h.backupUrl],
-      [S, ...Q] = V.map(L => {
-        let v = new URL(L),
-          D = o(v);
         return {
+          url: u($, C, B),
+          priority: d[C]
-          url: u(v, D, B),
-          priority: d[D]
         }
+      }).sort((F, $) => F.priority - $.priority).map(({
+        url: F
+      }) => F);
+    T ? (h.base_url = A, h.backup_url = ee) : (h.baseUrl = A, h.backupUrl = ee)
-      }).sort((L, v) => L.priority - v.priority).map(({
-        url: L
-      }) => L);
-    T ? (h.base_url = S, h.backup_url = Q) : (h.baseUrl = S, h.backupUrl = Q)
   }
 
   function g(h) {
@@ -5479,243 +5716,237 @@
   function P(h, B) {
     if (!h?.startsWith("bilibili:")) return h;
     let T = new URL(h),
+      x = g(T);
+    if (!x?.dash) return h;
-      V = g(T);
-    if (!V?.dash) return h;
     let {
+      video: A,
+      audio: ee,
+      dolby: F,
+      solution: $
+    } = x.dash;
+    return Array.isArray(A) && A.forEach(C => w(C, B)), Array.isArray(ee) && ee.forEach(C => w(C, B)), Array.isArray(F?.audio) && F.audio.forEach(C => w(C, B)), $ && Object.values($).forEach(C => {
+      Array.isArray(C?.video) && C.video.forEach(Nr => w(Nr, B))
+    }), T.searchParams.set("player_preload", JSON.stringify(x)), T.href
-      video: S,
-      audio: Q,
-      dolby: L,
-      solution: v
-    } = V.dash;
-    return Array.isArray(S) && S.forEach(D => w(D, B)), Array.isArray(Q) && Q.forEach(D => w(D, B)), Array.isArray(L?.audio) && L.audio.forEach(D => w(D, B)), v && Object.values(v).forEach(D => {
-      Array.isArray(D?.video) && D.video.forEach(lr => w(lr, B))
-    }), T.searchParams.set("player_preload", JSON.stringify(V)), T.href
   }
   return {
     optimizeMediaUri: P,
     optimizeMediaResource: w
   }
 }
+var er = (a, e) => {
+    let t = lt.fromBinary(a.response.bodyBytes);
+    return t.viewInfo && (t.viewInfo.promptBar = void 0), t.playArcConf?.arcConfs && Object.values(t.playArcConf.arcConfs).forEach(i => {
-var $i = (a, e) => {
-    let {
-      optimizeCdn: t,
-      cdnHost: n
-    } = a.argument, r = ot.fromBinary(a.response.bodyBytes);
-    return r.viewInfo && (r.viewInfo.promptBar = void 0), r.playArcConf?.arcConfs && Object.values(r.playArcConf.arcConfs).forEach(i => {
       i.isSupport && i.disabled && (i.disabled = !1, i.extraContent = void 0, i.unsupportScene.length = 0)
+    }), a.argument.optimizeCdn && t.vodInfo && nr(t.vodInfo, a.argument.cdnHost), a.response.bodyBytes = lt.toBinary(t), e()
-    }), t && r.vodInfo && _i(r.vodInfo, n), a.response.bodyBytes = ot.toBinary(r), e()
   },
+  tr = (a, e) => {
+    let t = yt.fromBinary(a.response.bodyBytes),
+      {
+        backgroundPlayConf: i,
+        castConf: r
+      } = t.playArc || {};
+    return [i, r].forEach(n => {
+      n && (!n.isSupport || n.disabled) && (n.isSupport = !0, n.disabled = !1, n.extraContent = void 0, n.unsupportScene.length = 0)
+    }), a.argument.optimizeCdn && t.videoInfo && nr(t.videoInfo, a.argument.cdnHost), a.response.bodyBytes = yt.toBinary(t), e()
-  ji = (a, e) => {
-    let {
-      optimizeCdn: t,
-      cdnHost: n
-    } = a.argument, r = ct.fromBinary(a.response.bodyBytes), {
-      backgroundPlayConf: i,
-      castConf: d
-    } = r.playArc || {};
-    return [i, d].forEach(o => {
-      o && (!o.isSupport || o.disabled) && (o.isSupport = !0, o.disabled = !1, o.extraContent = void 0, o.unsupportScene.length = 0)
-    }), t && r.videoInfo && _i(r.videoInfo, n), a.response.bodyBytes = ct.toBinary(r), e()
   };
 
+function nr(a, e) {
+  a.dashAudio.forEach(t => H(t, e)), Qi(a.streamList, e), a.dolby && a.dolby.audio.forEach(t => H(t, e)), a.lossLessItem?.audio && H(a.lossLessItem.audio, e), "solution" in a && Object.values(a.solution).forEach(t => {
+    Qi(t.streamList, e)
-function _i(a, e) {
-  a.dashAudio.forEach(t => G(t, e)), vi(a.streamList, e), a.dolby && a.dolby.audio.forEach(t => G(t, e)), a.lossLessItem?.audio && G(a.lossLessItem.audio, e), "solution" in a && Object.values(a.solution).forEach(t => {
-    vi(t.streamList, e)
   })
 }
 
+function Qi(a, e) {
-function vi(a, e) {
   a.forEach(t => {
+    t.content.oneofKind === "dashVideo" && H(t.content.dashVideo, e), t.content.oneofKind === "segmentVideo" && t.content.segmentVideo.segment.forEach(i => H(i, e)), t.content.oneofKind === "multiDashVideo" && t.content.multiDashVideo.dashVideos.forEach(i => H(i, e))
-    t.content.oneofKind === "dashVideo" && G(t.content.dashVideo, e), t.content.oneofKind === "segmentVideo" && t.content.segmentVideo.segment.forEach(n => G(n, e)), t.content.oneofKind === "multiDashVideo" && t.content.multiDashVideo.dashVideos.forEach(n => G(n, e))
   })
 }
+var ir = (a, e) => {
+    let t = Rt.fromBinary(a.response.bodyBytes);
-var qi = (a, e) => {
-    let t = kt.fromBinary(a.response.bodyBytes);
     return t.viewInfo && (t.viewInfo.tryWatchPromptBar = void 0), t.playExtConf?.castTips && (t.playExtConf.castTips = {
       code: 0,
       message: ""
+    }), a.response.bodyBytes = Rt.toBinary(t), e()
-    }), a.response.bodyBytes = kt.toBinary(t), e()
   },
+  rr = (a, e) => {
+    let t = Qt.fromBinary(a.response.bodyBytes);
+    return t.cm = void 0, t.reqUser && (t.reqUser.elecPlusBtn = void 0), t.tab?.tabModule.forEach(i => {
+      i.tab.oneofKind === "introduction" && (i.tab.introduction.modules = sr(i.tab.introduction.modules, a.argument.optimizeCdn, a.argument.cdnHost))
+    }), a.response.bodyBytes = Qt.toBinary(t), e()
-  Ki = (a, e) => {
-    let {
-      optimizeCdn: t,
-      cdnHost: n
-    } = a.argument, r = Yt.fromBinary(a.response.bodyBytes);
-    return r.cm = void 0, r.reqUser && (r.reqUser.elecPlusBtn = void 0), r.tab?.tabModule.forEach(i => {
-      i.tab.oneofKind === "introduction" && (i.tab.introduction.modules = Ji(i.tab.introduction.modules, t, n))
-    }), a.response.bodyBytes = Yt.toBinary(r), e()
   },
+  ar = (a, e) => {
+    let t = en.fromBinary(a.response.bodyBytes);
+    return t.cm = void 0, t.module && (t.module.modules = sr(t.module.modules, a.argument.optimizeCdn, a.argument.cdnHost)), a.response.bodyBytes = en.toBinary(t), e()
-  Gi = (a, e) => {
-    let {
-      optimizeCdn: t,
-      cdnHost: n
-    } = a.argument, r = Zt.fromBinary(a.response.bodyBytes);
-    return r.cm = void 0, r.module && (r.module.modules = Ji(r.module.modules, t, n)), a.response.bodyBytes = Zt.toBinary(r), e()
   },
+  or = (a, e) => {
+    let t = tn.fromBinary(a.response.bodyBytes);
+    return t.relates = lr(t.relates, a.argument.optimizeCdn, a.argument.cdnHost), a.response.bodyBytes = tn.toBinary(t), e()
-  Hi = (a, e) => {
-    let {
-      optimizeCdn: t,
-      cdnHost: n
-    } = a.argument, r = Qt.fromBinary(a.response.bodyBytes);
-    return r.relates = Xi(r.relates, t, n), a.response.bodyBytes = Qt.toBinary(r), e()
   };
 
+function sr(a, e, t) {
+  let i = [18, 29, 37, 55, 63];
+  return a.filter(r => i.includes(r.type) ? !1 : (r.type === 3 && r.data.oneofKind === "headLine" ? r.data.headLine.label = void 0 : r.type === 28 && r.data.oneofKind === "relates" && (r.data.relates.cards = lr(r.data.relates.cards, e, t)), !0))
-function Ji(a, e, t) {
-  let n = [18, 29, 37, 55, 63];
-  return a.filter(r => n.includes(r.type) ? !1 : (r.type === 3 && r.data.oneofKind === "headLine" ? r.data.headLine.label = void 0 : r.type === 28 && r.data.oneofKind === "relates" && (r.data.relates.cards = Xi(r.data.relates.cards, e, t)), !0))
 }
 
+function lr(a, e, t) {
+  let i = [4, 5, 6, 7, 11];
+  return a.filter(r => i.includes(r.relateCardType) || r.cmStock.length || r.basicInfo?.uniqueId ? !1 : (e && r.basicInfo && (r.basicInfo.uri = M(r.basicInfo.uri, t)), !0))
+}
+var dr = (a, e) => {
+    let t = nn.fromBinary(a.response.bodyBytes);
+    return t.dm = void 0, a.argument.sponsorBlock && (a.state.isDanmakuAirborneEffective && t.chronos && Ir(t.chronos, a.state.biliVariant), a.state.segments && a.state.videoDuration && (t.videoGuide || (t.videoGuide = {}), t.videoGuide.videoPoint || (t.videoGuide.videoPoint = {
-function Xi(a, e, t) {
-  let n = [4, 5, 6, 7, 11];
-  return a.filter(r => n.includes(r.relateCardType) || r.cmStock.length || r.basicInfo?.uniqueId ? !1 : (e && r.basicInfo && (r.basicInfo.uri = F(r.basicInfo.uri, t)), !0))
-}
-var zi = (a, e) => {
-    let {
-      sponsorBlock: t
-    } = a.argument, n = en.fromBinary(a.response.bodyBytes);
-    return n.dm = void 0, or(t) && (a.state.isDanmakuAirborneEffective && n.chronos && sr(n.chronos, a.state.biliVariant), a.state.segments && a.state.videoDuration && (n.videoGuide || (n.videoGuide = {}), n.videoGuide.videoPoint || (n.videoGuide.videoPoint = {
       points: [],
       pointPermanent: !0
+    }), t.videoGuide.videoPoint.points = mi(t.videoGuide.videoPoint.points, a.state.segments, a.state.videoDuration), t.videoGuide.videoPoint.pointPermanent = !0)), a.response.bodyBytes = nn.toBinary(t), e()
-    }), n.videoGuide.videoPoint.points = ni(n.videoGuide.videoPoint.points, a.state.segments, a.state.videoDuration), n.videoGuide.videoPoint.pointPermanent = !0)), a.response.bodyBytes = en.toBinary(n), e()
   },
+  fr = (a, e) => {
+    let t = fn.fromBinary(a.response.bodyBytes);
+    return t.label = void 0, t.cmIpad = void 0, t.cmConfig = void 0, t.reqUser && (t.reqUser.elecPlusBtn = void 0), t.cms.length = 0, t.specialCellNew.length = 0, t.relates = pr(t.relates, a.argument.optimizeCdn, a.argument.cdnHost), a.response.bodyBytes = fn.toBinary(t), e()
+  },
+  ur = (a, e) => {
+    let t = un.fromBinary(a.response.bodyBytes);
+    return t.list = pr(t.list, a.argument.optimizeCdn, a.argument.cdnHost), a.response.bodyBytes = un.toBinary(t), e()
-  Yi = (a, e) => {
-    let {
-      optimizeCdn: t,
-      cdnHost: n
-    } = a.argument, r = ln.fromBinary(a.response.bodyBytes);
-    return r.label = void 0, r.cmIpad = void 0, r.cmConfig = void 0, r.reqUser && (r.reqUser.elecPlusBtn = void 0), r.cms.length = 0, r.specialCellNew.length = 0, r.relates = Qi(r.relates, t, n), a.response.bodyBytes = ln.toBinary(r), e()
-  },
-  Zi = (a, e) => {
-    let {
-      optimizeCdn: t,
-      cdnHost: n
-    } = a.argument, r = dn.fromBinary(a.response.bodyBytes);
-    return r.list = Qi(r.list, t, n), a.response.bodyBytes = dn.toBinary(r), e()
   };
 
+function pr(a, e, t) {
+  return a.filter(i => i.cm.length ? !1 : (e && (i.uri = M(i.uri, t)), !0))
-function Qi(a, e, t) {
-  return a.filter(n => n.cm.length ? !1 : (e && (n.uri = F(n.uri, t)), !0))
 }
+var cr = (a, e) => {
+    let t = pn.fromBinary(a.response.bodyBytes);
+    return t.videoGuide = void 0, a.argument.sponsorBlock && (a.state.isDanmakuAirborneEffective && t.chronos && Ir(t.chronos, a.state.biliVariant), a.state.segments && a.state.videoDuration && (t.points = mi(t.points, a.state.segments, a.state.videoDuration), t.pointPermanent = !0)), a.response.bodyBytes = pn.toBinary(t), e()
+  },
+  yr = (a, e) => {
+    let t = zn.fromBinary(a.response.bodyBytes);
+    return t.qoe = void 0, t.activityMeta.length = 0, t.command?.commandDms.length && (t.command.commandDms.length = 0), a.response.bodyBytes = zn.toBinary(t), e()
-var er = (a, e) => {
-    let {
-      sponsorBlock: t
-    } = a.argument, n = fn.fromBinary(a.response.bodyBytes);
-    return n.videoGuide = void 0, or(t) && (a.state.isDanmakuAirborneEffective && n.chronos && sr(n.chronos, a.state.biliVariant), a.state.segments && a.state.videoDuration && (n.points = ni(n.points, a.state.segments, a.state.videoDuration), n.pointPermanent = !0)), a.response.bodyBytes = fn.toBinary(n), e()
-  },
-  tr = (a, e) => {
-    let t = $n.fromBinary(a.response.bodyBytes);
-    return t.qoe = void 0, t.activityMeta.length = 0, t.command?.commandDms.length && (t.command.commandDms.length = 0), a.response.bodyBytes = $n.toBinary(t), e()
   };
+var mr = (a, e) => {
+    let t = oi.fromBinary(a.response.bodyBytes);
+    t.cm = void 0, t.mixedCards.length = 0;
+    let i = [3, 5];
+    if (t.subjectTopCards = t.subjectTopCards.filter(r => !i.includes(r.type)), a.argument.purifyComment) {
+      let r = /https:\/\/b23\.tv\/(?:cm|mall)/,
+        n = /淘宝|某宝|天猫|京东|狗东|拼多多|饿了么|美团|转转|妙界|神气小鹿/;
+      t.topReplies = t.topReplies.filter(d => {
+        let o = d.content?.urls || {},
+          l = d.content?.message || "";
+        return !Object.keys(o).some(s => r.test(s)) && !r.test(l) && !n.test(l)
-var nr = (a, e) => {
-    let {
-      purifyComment: t
-    } = a.argument, n = Yn.fromBinary(a.response.bodyBytes);
-    n.cm = void 0, n.mixedCards.length = 0;
-    let r = [3, 5];
-    if (n.subjectTopCards = n.subjectTopCards.filter(i => !r.includes(i.type)), t) {
-      let i = /https:\/\/b23\.tv\/(?:cm|mall)/,
-        d = /淘宝|某宝|天猫|京东|狗东|拼多多|饿了么|美团|转转|妙界|神气小鹿/;
-      n.topReplies = n.topReplies.filter(o => {
-        let s = o.content?.urls || {},
-          l = o.content?.message || "";
-        return !Object.keys(s).some(u => i.test(u)) && !i.test(l) && !d.test(l)
       })
     }
+    return a.response.bodyBytes = oi.toBinary(t), e()
-    return a.response.bodyBytes = Yn.toBinary(n), e()
   },
+  hr = (a, e) => {
-  ir = (a, e) => {
     let {
       displayUpList: t,
+      optimizeCdn: i,
-      optimizeCdn: n,
       cdnHost: r
+    } = a.argument, n = An.fromBinary(a.response.bodyBytes);
+    return n.topicList = void 0, n.dynamicList && (n.dynamicList.list = Ce(n.dynamicList.list, i, r)), Ar(n, t), a.response.bodyBytes = An.toBinary(n), e()
-    } = a.argument, i = On.fromBinary(a.response.bodyBytes);
-    return i.topicList = void 0, i.dynamicList && kr(i.dynamicList, n, r), Br(i, t), a.response.bodyBytes = On.toBinary(i), e()
   };
 
+function Ar(a, e) {
+  if (e === "show" || gi().startsWith("iPad")) return;
-function kr(a, e, t) {
-  let n = [15, 18];
-  a.list = a.list.filter(r => {
-    if (n.includes(r.cardType)) return !1;
-    if (e && (r.cardType === 2 || r.cardType === 20)) {
-      let i;
-      r.modules.forEach(d => {
-        d.moduleItem.oneofKind === "moduleDynamic" && (d.moduleItem.moduleDynamic.moduleItem.oneofKind === "dynArchive" ? (i = F(d.moduleItem.moduleDynamic.moduleItem.dynArchive.uri, t), d.moduleItem.moduleDynamic.moduleItem.dynArchive.uri = i) : d.moduleItem.moduleDynamic.moduleItem.oneofKind === "dynUgcSeason" && (i = F(d.moduleItem.moduleDynamic.moduleItem.dynUgcSeason.uri, t), d.moduleItem.moduleDynamic.moduleItem.dynUgcSeason.uri = i))
-      }), r.extend && (r.extend.cardUrl = i || F(r.extend.cardUrl, t))
-    }
-    return !0
-  })
-}
-
-function Br(a, e) {
-  if (e === "show" || ai().startsWith("iPad")) return;
   if (e === "hide" || !a.upList?.showLiveNum) {
     a.upList = void 0;
     return
   }
   let {
     list: t,
+    listSecond: i
+  } = a.upList, r = i[i.length - 1];
+  r && (r.separator = !0, a.upList.list = [...i, ...t], i.length = 0)
+}
+var br = (a, e) => {
+    let t = Sn.fromBinary(a.response.bodyBytes);
+    return t.list = Ce(t.list, !0, a.argument.cdnHost), a.response.bodyBytes = Sn.toBinary(t), e()
+  },
+  gr = (a, e) => {
+    let t = Mn.fromBinary(a.response.bodyBytes);
+    return t.dynamicList && (t.dynamicList.list = Ce(t.dynamicList.list, !0, a.argument.cdnHost)), a.response.bodyBytes = Mn.toBinary(t), e()
+  },
+  wr = (a, e) => {
+    let t = Fn.fromBinary(a.response.bodyBytes);
+    return t.list = Ce(t.list, !0, a.argument.cdnHost), a.response.bodyBytes = Fn.toBinary(t), e()
+  };
+
+function Ce(a, e, t) {
+  let i = [15, 18];
+  return a.filter(r => {
+    if (i.includes(r.cardType)) return !1;
+    if (e && (r.cardType === 2 || r.cardType === 20)) {
+      let n;
+      r.modules.forEach(d => {
+        d.moduleItem.oneofKind === "moduleDynamic" && (d.moduleItem.moduleDynamic.moduleItem.oneofKind === "dynArchive" ? (n = M(d.moduleItem.moduleDynamic.moduleItem.dynArchive.uri, t), d.moduleItem.moduleDynamic.moduleItem.dynArchive.uri = n) : d.moduleItem.moduleDynamic.moduleItem.oneofKind === "dynUgcSeason" && (n = M(d.moduleItem.moduleDynamic.moduleItem.dynUgcSeason.uri, t), d.moduleItem.moduleDynamic.moduleItem.dynUgcSeason.uri = n))
+      }), r.extend && (r.extend.cardUrl = n || M(r.extend.cardUrl, t))
+    }
+    return !0
+  })
-    listSecond: n
-  } = a.upList, r = n[n.length - 1];
-  r && (r.separator = !0, a.upList.list = [...n, ...t], n.length = 0)
 }
+var kr = (a, e) => {
-var rr = (a, e) => {
     let {
       optimizeCdn: t,
+      cdnHost: i
+    } = a.argument, r = Gn.fromBinary(a.response.bodyBytes), n = ["rcmdOneItem", "smallCoverV5Ad", "topicList"];
-      cdnHost: n
-    } = a.argument, r = Ln.fromBinary(a.response.bodyBytes), i = ["rcmdOneItem", "smallCoverV5Ad", "topicList"];
     return r.items = r.items.filter(d => {
+      if (n.includes(d.item.oneofKind)) return !1;
-      if (i.includes(d.item.oneofKind)) return !1;
       if (d.item.oneofKind === "smallCoverV5") {
         let o = d.item.smallCoverV5;
         if (!o.base || o.base.fromType !== "recommend" || o.base.adInfo.length) return !1;
+        t && (o.base.uri = M(o.base.uri, i))
-        t && (o.base.uri = F(o.base.uri, n))
       }
       return !0
+    }), a.response.bodyBytes = Gn.toBinary(r), e()
-    }), a.response.bodyBytes = Ln.toBinary(r), e()
   },
+  Br = (a, e) => {
-  ar = (a, e) => {
     let {
       optimizeCdn: t,
+      cdnHost: i
+    } = a.argument, r = fi.fromBinary(a.response.bodyBytes), n = /_ad_?/;
+    return r.item = r.item.filter(d => n.test(d.linktype) ? !1 : (t && (d.uri = M(d.uri, i)), !0)), a.response.bodyBytes = fi.toBinary(r), e()
+  },
+  Rr = (a, e) => {
+    let {
+      cdnHost: t
+    } = a.argument, i = yi.fromBinary(a.response.bodyBytes);
+    return i.items.forEach(r => {
+      r.uri = M(r.uri, t)
+    }), a.response.bodyBytes = yi.toBinary(i), e()
-      cdnHost: n
-    } = a.argument, r = ti.fromBinary(a.response.bodyBytes), i = /_ad_?/;
-    return r.item = r.item.filter(d => i.test(d.linktype) ? !1 : (t && (d.uri = F(d.uri, n)), !0)), a.response.bodyBytes = ti.toBinary(r), e()
   };
 
+function Ir(a, e) {
-function or(a) {
-  return !!(a && a !== "#")
-}
-
-function sr(a, e) {
   let t = {
+      universal: "d13207cab74487d06c6383c92f80f355",
-      universal: "106d21a147f49e9d4ef86e2e8523474f",
       hd2: "e5a968f1a5055bbe5c12e67b100a6dcb",
       inter: "8c3feda2e92bf60e8a7aeade1a231586",
+      ff79681ff70ee124279e642e9bf03e07: "d13207cab74487d06c6383c92f80f355",
-      "5bca6725b04c018358e69be749f0ee11": "106d21a147f49e9d4ef86e2e8523474f",
       "45b564f5ba1fdd3746406937059addd8": "e5a968f1a5055bbe5c12e67b100a6dcb",
       "325e7073ffc6fb5263682fecdcd1058f": "932002070dc1b51241198a074d2279fc",
       "3a14beddd23328eaddfe9f0eb048d713": "8c3feda2e92bf60e8a7aeade1a231586"
     },
+    i = t[a.md5];
+  i || (i = t[e] || t.universal, V.debug(`MD5 mismatch detected. Received: ${a.md5}; File: ${a.file}.`, "Please update the app or script to the latest version.", "If you are already using the latest version, please contact the author for adjustments.")), a.md5 = i, a.file = `https://raw.githubusercontent.com/kokoryh/chronos/refs/heads/master/${i}.zip`, a.sign = void 0
-    n = t[a.md5];
-  n || (n = t[e] || t.universal, x.debug(`MD5 mismatch detected. Received: ${a.md5}; File: ${a.file}.`, "Please update the app or script to the latest version.", "If you are already using the latest version, please contact the author for adjustments.")), a.md5 = n, a.file = `https://raw.githubusercontent.com/kokoryh/chronos/refs/heads/master/${n}.zip`, a.sign = void 0
 }
+var I = new fe({
+  matchPath: Ti
-var N = new de({
-  matchPath: ci
 });
+I.post("playerunite.v1.Player/PlayViewUnite", er);
+I.post("playurl.v1.PlayURL/PlayView", tr);
+I.post("player.v2.PlayURL/PlayView", ir);
+I.post("viewunite.v1.View/View", rr);
+I.post("viewunite.v1.View/AIRelateAsync", ar);
+I.post("viewunite.v1.View/RelatesFeed", or);
+I.post("viewunite.v1.View/ViewProgress", Se, dr);
+I.post("view.v1.View/View", fr);
+I.post("view.v1.View/RelatesFeed", ur);
+I.post("view.v1.View/ViewProgress", Se, cr);
+I.post("v1.DM/DmView", yr);
+I.post("v1.Reply/MainList", mr);
+I.post("v2.Dynamic/DynAll", hr);
+I.post("v2.Dynamic/DynAllPersonal", br);
+I.post("v2.Dynamic/DynVideo", gr);
+I.post("v2.Dynamic/DynVideoPersonal", wr);
+I.post("v1.Popular/Index", kr);
+I.post("v1.Search/SearchAll", Br);
+I.post("v1.History/CursorV2", Rr);
+var hi = new de;
+hi.use(ki).use(Ni).use(Ii).use(Bi).use(I.routes()).use(I.notFound());
+hi.run();
-N.post("playerunite.v1.Player/PlayViewUnite", $i);
-N.post("playurl.v1.PlayURL/PlayView", ji);
-N.post("player.v2.PlayURL/PlayView", qi);
-N.post("viewunite.v1.View/View", Ki);
-N.post("viewunite.v1.View/AIRelateAsync", Gi);
-N.post("viewunite.v1.View/RelatesFeed", Hi);
-N.post("viewunite.v1.View/ViewProgress", Se, zi);
-N.post("view.v1.View/View", Yi);
-N.post("view.v1.View/RelatesFeed", Zi);
-N.post("view.v1.View/ViewProgress", Se, er);
-N.post("v1.DM/DmView", tr);
-N.post("v1.Reply/MainList", nr);
-N.post("v2.Dynamic/DynAll", ir);
-N.post("v1.Popular/Index", rr);
-N.post("v1.Search/SearchAll", ar);
-var ii = new le;
-ii.use(si).use(ui).use(fi).use(li).use(N.routes()).use(N.notFound());
-ii.run();
```
</details>

## 失败

无

## 统计

目录 14 · 资源 188 · 插件 22 · 脚本 148 · 其他 18
成功 188 · 新增 0 · 更新 6 · 无变化 182
下载失败 0 · 写入失败 0 · 格式化失败 0

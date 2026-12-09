## 更新

- Scripts/sources/Hey-sayiwanna/PDDPure.sgmodule · 更新成功 · +3 / -2

<details>
<summary>展开差异（+3 / -2）</summary>

```diff
@@ -1,9 +1,9 @@
 #!name=拼多多去广告与界面极致精简
+#!desc=v10：补拦联通 Wi-Fi 下抓到的腾讯云长连接服务器 81.69.208.23（Egern 个人中心、消息页底部广告又出现）。v9：补拦 titan.pinduoduo.com 的腾讯云长连接服务器，以及电信、联通网络下的拼多多长连接网关，修复非移动网络用户首页广告去不掉、用一会儿又回来的问题（只拦不带域名的私有连接，正常 HTTPS 不受影响）。v8：补拦两段漏网的 Titan 私有长连接网段（114.110.98.0/23、49.235.102.0/24），修复用一会儿后首页又全是广告、过一阵又好了的问题。v7：修复 Egern 及日常非抓包状态下未解密 TLS 连接（meta.pinduoduo.com 动态组件网关、pinduoduo.com / yangkeduo.com 跳转入口与商品图）被 Titan 裸 TCP 规则误拦导致 Wi-Fi 下商品页显示不出、入口阻断的问题，放行 Volantis 页面组件 CDN（cdl-1 / cdl-p2）；同时继续 100% 封死老用户本地缓存的裸 IP Titan 私有通道（无域名 SNI 的裸 TCP）与新增 121.5.84.85 调度节点，补齐拼多多 8.34.0 首页横滑金刚区（slide_icon_set）、商品页 banner_popup 弹窗与 H5 代理接口净化（脚本 PDDPure.v4.js）。v6：去掉个人中心底部「优惠券即将过期」红包横幅；新增参数「隐藏商品页问一问」（默认保留）；商品页没有要删的内容时直接放行。
-#!desc=v9：补拦 titan.pinduoduo.com 的腾讯云长连接服务器，以及电信、联通网络下的拼多多长连接网关，修复非移动网络用户首页广告去不掉、用一会儿又回来的问题（只拦不带域名的私有连接，正常 HTTPS 不受影响）。v8：补拦两段漏网的 Titan 私有长连接网段（114.110.98.0/23、49.235.102.0/24），修复用一会儿后首页又全是广告、过一阵又好了的问题。v7：修复 Egern 及日常非抓包状态下未解密 TLS 连接（meta.pinduoduo.com 动态组件网关、pinduoduo.com / yangkeduo.com 跳转入口与商品图）被 Titan 裸 TCP 规则误拦导致 Wi-Fi 下商品页显示不出、入口阻断的问题，放行 Volantis 页面组件 CDN（cdl-1 / cdl-p2）；同时继续 100% 封死老用户本地缓存的裸 IP Titan 私有通道（无域名 SNI 的裸 TCP）与新增 121.5.84.85 调度节点，补齐拼多多 8.34.0 首页横滑金刚区（slide_icon_set）、商品页 banner_popup 弹窗与 H5 代理接口净化（脚本 PDDPure.v4.js）。v6：去掉个人中心底部「优惠券即将过期」红包横幅；新增参数「隐藏商品页问一问」（默认保留）；商品页没有要删的内容时直接放行。
 #!author=Hey-sayiwanna
 #!category=Surge去广告
 #!date=2026-12-08
+#!version=10
-#!version=9
 #!arguments=保留底栏聊天:1,保留底栏分类:0,精简首页顶栏:2,隐藏首页金刚区:1,隐藏大促横幅与补贴栏:1,保留百亿补贴入口:0,精简个人中心:1,去除信息流广告:1,隐藏商品页问一问:0,脚本引擎:jsc
 #!arguments-desc=1. 保留底栏聊天：1=底栏保留「首页·聊天·个人中心」3栏（默认），0=连「聊天」一并隐藏仅留「首页·个人中心」2栏（「多多视频」「点我领券」「多多买菜」一律去除）\n2. 保留底栏分类：0=不显示底栏「分类」（默认），1=恢复底栏「分类」入口\n3. 精简首页顶栏：2=保留「推荐·食品·水果·女装」等清爽文字分类并去除花哨促销图标（默认），1=去除全部子分类仅留「推荐」，0=保持原样\n4. 隐藏首页金刚区：1=隐藏首页「限时秒杀·多多买菜·9块9特卖·潮流好价·其他」一整排营销图标（默认），0=保留\n5. 隐藏大促横幅与补贴栏：1=去除首页「多多买菜」横卡、双12大促送券横幅、新人专区与搜索框预填广告词（默认），0=保留\n6. 保留百亿补贴入口：0=连同首页「百亿补贴」横卡一并隐藏让首屏直接出商品流（默认），1=保留首页「百亿补贴」卡片\n7. 精简个人中心：1=去除个人中心「省钱月卡」横幅、底部「优惠券即将过期」红包、多多果园/牧场/视频/消消乐/看短剧等娱乐栏、火车票营销条与底部推荐瀑布流（默认），0=仅去弹窗\n8. 去除信息流广告：1=仅剔除显式带广告角标与非商品活动横幅卡片、100%保留正常商品下拉刷新与翻页（默认），0=原样放行\n9. 隐藏商品页问一问：0=保留商品页右下角「问一问」AI 助手按钮（默认），1=去除\n10. 脚本引擎：jsc=极速低内存（默认推荐），webview=兼容备用
 
@@ -64,6 +64,7 @@
 AND,((IP-CIDR,111.231.95.17/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
 AND,((IP-CIDR,111.231.130.223/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
 AND,((IP-CIDR,212.129.232.162/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
+AND,((IP-CIDR,81.69.208.23/32,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
 # v9：电信网络下的拼多多接入网关（与 api / meta / m.pinduoduo 同一批机器）
 AND,((IP-CIDR,101.226.73.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
 AND,((IP-CIDR,101.226.147.0/24,no-resolve),(OR,((DEST-PORT,80),(DEST-PORT,443))),(NOT,((PROTOCOL,HTTP))),(NOT,((PROTOCOL,HTTPS))),(NOT,((DOMAIN-SUFFIX,com,extended-matching))),(NOT,((DOMAIN-SUFFIX,net,extended-matching))),(NOT,((DOMAIN-SUFFIX,cn,extended-matching)))),REJECT-NO-DROP
```
</details>
- Scripts/sources/Hey-sayiwanna/WeiboPure.qx.conf · 更新成功 · +15 / -15

<details>
<summary>展开差异（+15 / -15）</summary>

```diff
@@ -1,8 +1,8 @@
 #!name=微博去广告与极致精简（Quantumult X 版）
+#!desc=Surge 模块 WeiboPure v23 的 Quantumult X 版本（v23：去掉点赞、评论后弹出的「完成点赞任务 领取奖励」弹窗，删除「默认进关注」参数、按官方来；v22：修复轻享版极简模式关闭首页推荐后空白的问题），同时接管「微博」与「微博轻享版」，去广告内容与 Surge 版一样，只需添加这一个重写。QX 没有模块参数，默认值与 Surge 版相同；想改可在 QX 本地存储 WeiboPure_args 里写（例如 隐藏顶栏推荐=1）。
-#!desc=Surge 模块 WeiboPure v22 的 Quantumult X 版本（v22：修复轻享版极简模式关闭首页推荐后空白的问题，默认进关注仅对主版生效；v21：动态页删领红包通知、任务中心去弹窗），同时接管「微博」与「微博轻享版」，去广告内容与 Surge 版一样，只需添加这一个重写。QX 没有模块参数，默认值与 Surge 版相同；想改可在 QX 本地存储 WeiboPure_args 里写（例如 默认进关注=0）。
 #!author=Hey-sayiwanna
 #!homepage=https://github.com/Hey-sayiwanna/Surge-Modules
+#!date=2026-12-09
-#!date=2026-12-08
 
 hostname = api.weibo.cn, mapi.weibo.com, weibointl.api.weibo.cn, dp.im.weibo.cn, m.weibo.cn, *.uve.weibo.com, tqt.weibo.cn, new.vip.weibo.cn, ai.s.weibo.com, sdkmonitor.biz.weibo.com, dns.weibo.cn, spotlight.sinaimg.cn, huodong.weibo.cn, adstrategy.biz.weibo.com, kadmimage.biz.weibo.com, adimg.vue.weibo.com, zymo.mps.weibo.com, alitui.weibo.com, alitui.weibo.com.cn, wax.weibo.com, wax.weibo.com.cn, tui.weibo.com, adpinpai.video.weibocdn.com, game.weibo.com, game.weibo.cn, sbeacon.sina.com.cn, api.touch-moblie.com, *.api.touch-moblie.com
 
@@ -15,22 +15,22 @@
 
 # 三、开屏、AI 智搜预载、超话抽屉、直播横栏、任务红包、信息流广告与轻享版开屏 / 搜索推广：本地应答（内容与 Surge 版 Map Local 完全一致，放在脚本前面优先生效）
 ^https?:\/\/sdkmonitor\.biz\.weibo\.com\/common-resource(?:\?|$) url reject-dict
+^https?:\/\/ai\.s\.weibo\.com\/api\/chat\/pm\/preload\.json url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/direct_messages\/ai_may_be_ask_(?:show|generate)(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/statuses\/container_timeline_topic\?(?:.*&)?(?:fid|flowId|fromlog)=232590_-_left_discovery url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/)?live\/media_homelist(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/task\/[\w\/]*|checkin\/(?:add|show|list|stream|popup|task|reward|info)|ug\/(?:checkin|task|gold|coin|incentive|welfare)\/[\w\/]*)(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js
-^https?:\/\/ai\.s\.weibo\.com\/api\/chat\/pm\/preload\.json url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
-^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/direct_messages\/ai_may_be_ask_(?:show|generate)(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
-^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/statuses\/container_timeline_topic\?(?:.*&)?(?:fid|flowId|fromlog)=232590_-_left_discovery url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
-^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/)?live\/media_homelist(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
-^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/task\/[\w\/]*|checkin\/(?:add|show|list|stream|popup|task|reward|info)|ug\/(?:checkin|task|gold|coin|incentive|welfare)\/[\w\/]*)(?:\?|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
 ^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:ad\/[\w\/]*|comments\/bullet_screens|statuses\/(?:container_positive|push_info|friends\/bubble)|ug\/(?:checkin\/(?:list|stream)|read\/redpacket\/config)|push\/(?:daily|info)|!\/multimedia\/video\/red_package\/[\w\/]*|video\/(?:redpacket|tiny_video_info_show)|photo\/info|vote\/get_vote_detail|account\/recommend_interesttags|profile\/recommend_popuser)(?:\?|$) url reject-dict
 ^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:!\/chaohua\/discovery\/home_bottom\/switch|!\/huati\/(?:discovery_home_bottom_getdotinfo|mobile_discovery_searchchange)|!\/wbox\/\w+\/(?:home_bottom_modal|home_bottom_toast|interest_category)|!\/(?:search\/finder_nav_polling|sug\/list\/finderchange|was\/finder\/searchbarchange)|search\/finder_nav_polling|hot\/hours_spotlight)(?:\?|$) url reject-dict
+^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_coopen_ads(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js
+^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_searching_info(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js
+^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?:hot_search_users|treehole)(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js
-^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_coopen_ads(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
-^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=get_searching_info(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
-^https?:\/\/weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?:hot_search_users|treehole)(?:&|$) url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
 ^https?:\/\/tqt\.weibo\.cn\/(?:api\/fortune\/decisionMaker|data\/collect\.php|sdk\/v\d+\/conf) url reject-dict
+^https?:\/\/bootrealtime\.uve\.weibo\.com\/v\d+\/ad\/realtime url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js
-^https?:\/\/bootrealtime\.uve\.weibo\.com\/v\d+\/ad\/realtime url script-echo-response https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
 ^https?:\/\/sdkapp\.uve\.weibo\.com\/interface\/sdk\/(?:get-lbs-cell-info\.php|sdkconfig\.php) url reject-dict
 
 # 四、开屏预下载清理、轻享版 portal 与 VIP 图标、主版全部页面净化（和 Surge 版同一个脚本）
+^https?:\/\/(?:bootpreload\.uve\.weibo\.com\/v\d+\/ad\/preload|sdkapp\.uve\.weibo\.com\/interface\/sdk\/sdkad\.php|wbapp\.uve\.weibo\.com\/(?:preload\/get_ad|wbapplua\/wbpullad\.lua))(?:\?|$) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js
+^https?:\/\/m\.weibo\.cn\/c\/checkin\/ug\/v2\/signin\/signin url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js
+^https?:\/\/(?:weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?!(?:get_coopen_ads|get_searching_info|hot_search_users|treehole|get_feedback|show|user_footprint_new|forbid_footprint)(?:&|$))\w+|new\.vip\.weibo\.cn\/(?:aj\/(?:appicon|iconstyle)\/\w+|littleskin\/preview)|dp\.im\.weibo\.cn\/entrance(?:\?|$)) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js
+^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:push\/active|account\/login|device\/get|remind\/unread_count|client\/(?:publisher_list|abserver_list|get_grayfeature|interrupt)|!\/client\/light_skin|checkin\/[\w\/]*|groups\/(?:allgroups(?:\/v\d+)?|timeline)|cardlist|page|0?flowpage|flowlist|searchall|search\/(?:finder|container_discover|container_timeline)|!\/huati\/discovery_home_bottom_channels|container\/(?:asyn|get_item)|statuses\/(?:(?!.*[?&]c=weicoabroad)(?:container_detail(?=\?|$)|extend|show|longtext_show_batch)|container_detail_(?:comment|mix|forward)|container_timeline(?:_hot|_topic|_topicpage|_unread)?|unread_hot_timeline|unread_friends_timeline|unread_topic_timeline|friends\/timeline|friends_timeline|repost_timeline|video_mixtimeline)|\w{5}\/(?:statuses_unread_hot_timeline|timeline|cardlist)|comments\/(?:build_comments|mix_comments)|(?!.*[?&]c=weicoabroad)profile\/(?:me|userinfo|container_timeline|statuses\/tab|dealatt)|(?!.*[?&]c=weicoabroad)like\/set_like|friendships\/(?:create|destroy)|direct_messages\/user_list|messageflow\/notice|video\/(?:remind_info|home_channels|detail_frame|comment_half_screen|flow_video_list|flow_stream|flow_stream_cache|tiny_stream_video_list|full_screen_stream|tiny_stream_mid_detail|community_tab))(?:\?|$) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js
-^https?:\/\/(?:bootpreload\.uve\.weibo\.com\/v\d+\/ad\/preload|sdkapp\.uve\.weibo\.com\/interface\/sdk\/sdkad\.php|wbapp\.uve\.weibo\.com\/(?:preload\/get_ad|wbapplua\/wbpullad\.lua))(?:\?|$) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
-^https?:\/\/m\.weibo\.cn\/c\/checkin\/ug\/v2\/signin\/signin url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
-^https?:\/\/(?:weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?!(?:get_coopen_ads|get_searching_info|hot_search_users|treehole|get_feedback|show|user_footprint_new|forbid_footprint)(?:&|$))\w+|new\.vip\.weibo\.cn\/(?:aj\/(?:appicon|iconstyle)\/\w+|littleskin\/preview)|dp\.im\.weibo\.cn\/entrance(?:\?|$)) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
-^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:push\/active|account\/login|device\/get|remind\/unread_count|client\/(?:publisher_list|abserver_list|get_grayfeature|interrupt)|!\/client\/light_skin|checkin\/[\w\/]*|groups\/(?:allgroups(?:\/v\d+)?|timeline)|cardlist|page|0?flowpage|flowlist|searchall|search\/(?:finder|container_discover|container_timeline)|!\/huati\/discovery_home_bottom_channels|container\/(?:asyn|get_item)|statuses\/(?:(?!.*[?&]c=weicoabroad)(?:container_detail(?=\?|$)|extend|show|longtext_show_batch)|container_detail_(?:comment|mix|forward)|container_timeline(?:_hot|_topic|_topicpage|_unread)?|unread_hot_timeline|unread_friends_timeline|unread_topic_timeline|friends\/timeline|friends_timeline|repost_timeline|video_mixtimeline)|\w{5}\/(?:statuses_unread_hot_timeline|timeline|cardlist)|comments\/(?:build_comments|mix_comments)|(?!.*[?&]c=weicoabroad)profile\/(?:me|userinfo|container_timeline|statuses\/tab|dealatt)|(?!.*[?&]c=weicoabroad)like\/set_like|friendships\/(?:create|destroy)|direct_messages\/user_list|messageflow\/notice|video\/(?:remind_info|home_channels|detail_frame|comment_half_screen|flow_video_list|flow_stream|flow_stream_cache|tiny_stream_video_list|full_screen_stream|tiny_stream_mid_detail|community_tab))(?:\?|$) url script-response-body https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js
```
</details>
- Scripts/sources/Hey-sayiwanna/WeiboPure.sgmodule · 更新成功 · +9 / -9

<details>
<summary>展开差异（+9 / -9）</summary>

```diff
@@ -1,11 +1,11 @@
 #!name=微博去广告与极致精简
+#!desc=v23：去掉点赞、评论后弹出的「完成点赞任务 获得 x 元 · 领取奖励」弹窗；删除「默认进关注」参数，首页默认进哪页按官方来。v22：修复轻享版在「极简模式」关闭「首页推荐」后首页空白的问题。v21：消息页「动态」删掉「微博任务」的「你完成了一项任务，快去领取奖励」等领红包通知；任务中心去掉活动大弹窗、回归红包等弹窗（任务、积分、提现照常）。v20：脚本同时兼容 Quantumult X（另有 WeiboPure.qx.conf），Surge 下效果不变。单模块同时接管「微博」与「微博轻享版（原国际版）」，无需再挂其他微博去广告模块。内置开屏/信息流/评论区/视频流去广告与双端「微博投票」水帖屏蔽、阻断点赞与刷视频突发「领金币/现金红包/限时宝箱」任务弹窗及桌面图标/底栏皮肤解锁；双端将推荐频道自动刷新周期推迟至60年（防32位整数溢出）并精准剔除微博大赏·精选等官方强塞活动栏，自由增删新频道不受限；阻断首页左上角超话入口切换与抽屉内容，首次进入搜索页直接去除顶部「错过了什么热搜」，去除视频半屏评论区左下角 AI 智搜圆钮，「我」页面只去每日签到排与不可关推广并完整跟随「更多功能」自由显隐；轻享版完整解锁「极简模式」15项本地持久化开关、个性图标并清除全部会员皇冠角标。
-#!desc=v22：修复轻享版在「极简模式」关闭「首页推荐」后首页空白的问题；「默认进关注」参数仅对主版生效。v21：消息页「动态」删掉「微博任务」的「你完成了一项任务，快去领取奖励」等领红包通知；任务中心去掉活动大弹窗、回归红包等弹窗（任务、积分、提现照常）。v20：脚本同时兼容 Quantumult X（另有 WeiboPure.qx.conf），Surge 下效果不变。单模块同时接管「微博」与「微博轻享版（原国际版）」，无需再挂其他微博去广告模块。内置开屏/信息流/评论区/视频流去广告与双端「微博投票」水帖屏蔽、阻断点赞与刷视频突发「领金币/现金红包/限时宝箱」任务弹窗及桌面图标/底栏皮肤解锁；双端将推荐频道自动刷新周期推迟至60年（防32位整数溢出）并精准剔除微博大赏·精选等官方强塞活动栏，自由增删新频道不受限；阻断首页左上角超话入口切换与抽屉内容，首次进入搜索页直接去除顶部「错过了什么热搜」，去除视频半屏评论区左下角 AI 智搜圆钮，「我」页面只去每日签到排与不可关推广并完整跟随「更多功能」自由显隐；轻享版完整解锁「极简模式」15项本地持久化开关、个性图标并清除全部会员皇冠角标。
 #!author=Hey-sayiwanna
 #!category=Surge去广告
+#!date=2026-12-09
+#!version=23
+#!arguments=隐藏顶栏推荐:0,锁定推荐频道:0,屏蔽投票微博:1,热搜改单列:0,精简评论区:1,我的页宫格:8,精简我的页:1,精简消息页:1,去除AI智搜:1,轻享消息动态:1,脚本引擎:jsc
+#!arguments-desc=1. 隐藏顶栏推荐：0=保留顶栏「推荐」二字（默认），1=主版顶栏彻底隐藏「推荐」仅留「关注」\n2. 锁定推荐频道：0=不锁定个人频道，你在App内可随时自由添加/删除/排序新频道，同时将频道自动刷新推迟60年并自动剔除微博大赏·精选等官方活动栏（默认推荐）；也可填 热门/实时/同城 强制固定\n3. 屏蔽投票微博：1=在主版与轻享版关注、推荐/热门/实时/同城、探索发现、搜索、超话与视频流中自动过滤带「微博投票」卡片的水帖（含转发投票帖，不误伤带 AI 观点总结的普通微博，默认），0=保留\n4. 热搜改单列：0=保留原版双列热搜样式（默认），1=改为单列显示完整长标题\n5. 精简评论区：1=主版评论区对齐轻享版极简样式，去掉「首评」角标与全部会员皇冠/等级挂件（默认），0=保留原样\n6. 我的页宫格：8=保留主版「我」页面完整两排8个图标（默认），4=仅留第一排4个图标（相册·赞收藏·浏览记录·草稿箱）\n7. 精简我的页：1=去除VIP横幅与「每日签到/做任务」横排等不可关推广，默认底部只留「更多功能」栏，你在「更多功能」里开启的任何模块（如超话·钱包等）均原样显示（默认），0=仅去广告\n8. 精简消息页：1=去掉消息页左上角「发现群」并隐藏钱包·活动·微博小秘书等营销通知夹（不影响动态页，默认），0=仅去广告\n9. 去除AI智搜：1=移除帖子详情·视频半屏评论区左下角·搜索里的微博智搜/罗伯特AI图标及预载（默认），0=保留\n10. 轻享消息动态：1=轻享版初始默认开启消息动态模式（后续你在轻享版「我->极简模式设置->极简模式」里拨动任意一项开关均由 Surge 本地持久化接管并实时生效，默认），0=初始默认关闭\n11. 脚本引擎：jsc=极速高并发无排队（默认推荐），webview=兼容备用
-#!date=2026-12-08
-#!version=22
-#!arguments=默认进关注:1,隐藏顶栏推荐:0,锁定推荐频道:0,屏蔽投票微博:1,热搜改单列:0,精简评论区:1,我的页宫格:8,精简我的页:1,精简消息页:1,去除AI智搜:1,轻享消息动态:1,脚本引擎:jsc
-#!arguments-desc=1. 默认进关注：1=主版每次打开默认停在「关注」页且不自动跳回推荐（默认），0=保持官方默认\n2. 隐藏顶栏推荐：0=保留顶栏「推荐」二字（默认），1=主版顶栏彻底隐藏「推荐」仅留「关注」\n3. 锁定推荐频道：0=不锁定个人频道，你在App内可随时自由添加/删除/排序新频道，同时将频道自动刷新推迟60年并自动剔除微博大赏·精选等官方活动栏（默认推荐）；也可填 热门/实时/同城 强制固定\n4. 屏蔽投票微博：1=在主版与轻享版关注、推荐/热门/实时/同城、探索发现、搜索、超话与视频流中自动过滤带「微博投票」卡片的水帖（含转发投票帖，不误伤带 AI 观点总结的普通微博，默认），0=保留\n5. 热搜改单列：0=保留原版双列热搜样式（默认），1=改为单列显示完整长标题\n6. 精简评论区：1=主版评论区对齐轻享版极简样式，去掉「首评」角标与全部会员皇冠/等级挂件（默认），0=保留原样\n7. 我的页宫格：8=保留主版「我」页面完整两排8个图标（默认），4=仅留第一排4个图标（相册·赞收藏·浏览记录·草稿箱）\n8. 精简我的页：1=去除VIP横幅与「每日签到/做任务」横排等不可关推广，默认底部只留「更多功能」栏，你在「更多功能」里开启的任何模块（如超话·钱包等）均原样显示（默认），0=仅去广告\n9. 精简消息页：1=去掉消息页左上角「发现群」并隐藏钱包·活动·微博小秘书等营销通知夹（不影响动态页，默认），0=仅去广告\n10. 去除AI智搜：1=移除帖子详情·视频半屏评论区左下角·搜索里的微博智搜/罗伯特AI图标及预载（默认），0=保留\n11. 轻享消息动态：1=轻享版初始默认开启消息动态模式（后续你在轻享版「我->极简模式设置->极简模式」里拨动任意一项开关均由 Surge 本地持久化接管并实时生效，默认），0=初始默认关闭\n12. 脚本引擎：jsc=极速高并发无排队（默认推荐），webview=兼容备用
 
 [Rule]
 # 微博私有 HTTPDNS 与 Spotlight 词包秒拒：仅按域名与明文 HTTP appkey 路径精准秒断，严禁封禁共用网关 IP 以免误伤 m.weibo.cn / WBox 小程序
@@ -82,16 +82,16 @@
 
 [Script]
 # 极速接管「微博」主版与双端共用核心流（轻享版 c=weicoabroad 自动豁免长文展开/帖子详情/主页等透传接口，零缓冲直通提速）
+WeiboPure-Main = type=http-response,pattern=^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:push\/active|account\/login|device\/get|remind\/unread_count|client\/(?:publisher_list|abserver_list|get_grayfeature|interrupt)|!\/client\/light_skin|checkin\/[\w\/]*|groups\/(?:allgroups(?:\/v\d+)?|timeline)|cardlist|page|0?flowpage|flowlist|searchall|search\/(?:finder|container_discover|container_timeline)|!\/huati\/discovery_home_bottom_channels|container\/(?:asyn|get_item)|statuses\/(?:(?!.*[?&]c=weicoabroad)(?:container_detail(?=\?|$)|extend|show|longtext_show_batch)|container_detail_(?:comment|mix|forward)|container_timeline(?:_hot|_topic|_topicpage|_unread)?|unread_hot_timeline|unread_friends_timeline|unread_topic_timeline|friends\/timeline|friends_timeline|repost_timeline|video_mixtimeline)|\w{5}\/(?:statuses_unread_hot_timeline|timeline|cardlist)|comments\/(?:build_comments|mix_comments)|(?!.*[?&]c=weicoabroad)profile\/(?:me|userinfo|container_timeline|statuses\/tab|dealatt)|(?!.*[?&]c=weicoabroad)like\/set_like|friendships\/(?:create|destroy)|direct_messages\/user_list|messageflow\/notice|video\/(?:remind_info|home_channels|detail_frame|comment_half_screen|flow_video_list|flow_stream|flow_stream_cache|tiny_stream_video_list|full_screen_stream|tiny_stream_mid_detail|community_tab))(?:\?|$),requires-body=1,max-size=1572864,timeout=5,engine={{{脚本引擎}}},argument="隐藏顶栏推荐={{{隐藏顶栏推荐}}}&锁定推荐频道={{{锁定推荐频道}}}&屏蔽投票微博={{{屏蔽投票微博}}}&热搜改单列={{{热搜改单列}}}&精简评论区={{{精简评论区}}}&我的页宫格={{{我的页宫格}}}&精简我的页={{{精简我的页}}}&精简消息页={{{精简消息页}}}&去除AI智搜={{{去除AI智搜}}}&轻享消息动态={{{轻享消息动态}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js,script-update-interval=86400
-WeiboPure-Main = type=http-response,pattern=^https?:\/\/m?api\.weibo\.c(?:n|om)\/2\/(?:push\/active|account\/login|device\/get|remind\/unread_count|client\/(?:publisher_list|abserver_list|get_grayfeature|interrupt)|!\/client\/light_skin|checkin\/[\w\/]*|groups\/(?:allgroups(?:\/v\d+)?|timeline)|cardlist|page|0?flowpage|flowlist|searchall|search\/(?:finder|container_discover|container_timeline)|!\/huati\/discovery_home_bottom_channels|container\/(?:asyn|get_item)|statuses\/(?:(?!.*[?&]c=weicoabroad)(?:container_detail(?=\?|$)|extend|show|longtext_show_batch)|container_detail_(?:comment|mix|forward)|container_timeline(?:_hot|_topic|_topicpage|_unread)?|unread_hot_timeline|unread_friends_timeline|unread_topic_timeline|friends\/timeline|friends_timeline|repost_timeline|video_mixtimeline)|\w{5}\/(?:statuses_unread_hot_timeline|timeline|cardlist)|comments\/(?:build_comments|mix_comments)|(?!.*[?&]c=weicoabroad)profile\/(?:me|userinfo|container_timeline|statuses\/tab|dealatt)|(?!.*[?&]c=weicoabroad)like\/set_like|friendships\/(?:create|destroy)|direct_messages\/user_list|messageflow\/notice|video\/(?:remind_info|home_channels|detail_frame|comment_half_screen|flow_video_list|flow_stream|flow_stream_cache|tiny_stream_video_list|full_screen_stream|tiny_stream_mid_detail|community_tab))(?:\?|$),requires-body=1,max-size=1572864,timeout=5,engine={{{脚本引擎}}},argument="默认进关注={{{默认进关注}}}&隐藏顶栏推荐={{{隐藏顶栏推荐}}}&锁定推荐频道={{{锁定推荐频道}}}&屏蔽投票微博={{{屏蔽投票微博}}}&热搜改单列={{{热搜改单列}}}&精简评论区={{{精简评论区}}}&我的页宫格={{{我的页宫格}}}&精简我的页={{{精简我的页}}}&精简消息页={{{精简消息页}}}&去除AI智搜={{{去除AI智搜}}}&轻享消息动态={{{轻享消息动态}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js,script-update-interval=86400
 
 # 接管「微博轻享版」portal.php（含极简模式本地持久化、VIP专属设置去图标解锁、探索页/趋势页联动）、主版私信入口与桌面图标/皮肤解锁
+WeiboPure-IntlAndVip = type=http-response,pattern=^https?:\/\/(?:weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?!(?:get_coopen_ads|get_searching_info|hot_search_users|treehole|get_feedback|show|user_footprint_new|forbid_footprint)(?:&|$))\w+|new\.vip\.weibo\.cn\/(?:aj\/(?:appicon|iconstyle)\/\w+|littleskin\/preview)|dp\.im\.weibo\.cn\/entrance(?:\?|$)),requires-body=1,max-size=524288,timeout=5,engine={{{脚本引擎}}},argument="隐藏顶栏推荐={{{隐藏顶栏推荐}}}&锁定推荐频道={{{锁定推荐频道}}}&屏蔽投票微博={{{屏蔽投票微博}}}&热搜改单列={{{热搜改单列}}}&精简评论区={{{精简评论区}}}&我的页宫格={{{我的页宫格}}}&精简我的页={{{精简我的页}}}&精简消息页={{{精简消息页}}}&去除AI智搜={{{去除AI智搜}}}&轻享消息动态={{{轻享消息动态}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js,script-update-interval=86400
-WeiboPure-IntlAndVip = type=http-response,pattern=^https?:\/\/(?:weibointl\.api\.weibo\.c(?:n|om)\/portal\.php\?(?:.*&)?a=(?!(?:get_coopen_ads|get_searching_info|hot_search_users|treehole|get_feedback|show|user_footprint_new|forbid_footprint)(?:&|$))\w+|new\.vip\.weibo\.cn\/(?:aj\/(?:appicon|iconstyle)\/\w+|littleskin\/preview)|dp\.im\.weibo\.cn\/entrance(?:\?|$)),requires-body=1,max-size=524288,timeout=5,engine={{{脚本引擎}}},argument="默认进关注={{{默认进关注}}}&隐藏顶栏推荐={{{隐藏顶栏推荐}}}&锁定推荐频道={{{锁定推荐频道}}}&屏蔽投票微博={{{屏蔽投票微博}}}&热搜改单列={{{热搜改单列}}}&精简评论区={{{精简评论区}}}&我的页宫格={{{我的页宫格}}}&精简我的页={{{精简我的页}}}&精简消息页={{{精简消息页}}}&去除AI智搜={{{去除AI智搜}}}&轻享消息动态={{{轻享消息动态}}}",script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js,script-update-interval=86400
 
 # 接管双端开屏广告预下载清理（清空本地缓存开屏订单）
+WeiboPure-Splash = type=http-response,pattern=^https?:\/\/(?:bootpreload\.uve\.weibo\.com\/v\d+\/ad\/preload|sdkapp\.uve\.weibo\.com\/interface\/sdk\/sdkad\.php|wbapp\.uve\.weibo\.com\/(?:preload\/get_ad|wbapplua\/wbpullad\.lua))(?:\?|$),requires-body=1,max-size=524288,timeout=5,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js,script-update-interval=86400
-WeiboPure-Splash = type=http-response,pattern=^https?:\/\/(?:bootpreload\.uve\.weibo\.com\/v\d+\/ad\/preload|sdkapp\.uve\.weibo\.com\/interface\/sdk\/sdkad\.php|wbapp\.uve\.weibo\.com\/(?:preload\/get_ad|wbapplua\/wbpullad\.lua))(?:\?|$),requires-body=1,max-size=524288,timeout=5,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js,script-update-interval=86400
 
 # v21：任务中心（m.weibo.cn 签到页）去活动大弹窗、回归红包等弹窗，签到、任务、积分与提现照常
+WeiboPure-TaskCenter = type=http-response,pattern=^https?:\/\/m\.weibo\.cn\/c\/checkin\/ug\/v2\/signin\/signin,requires-body=1,max-size=524288,timeout=5,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v23.js,script-update-interval=86400
-WeiboPure-TaskCenter = type=http-response,pattern=^https?:\/\/m\.weibo\.cn\/c\/checkin\/ug\/v2\/signin\/signin,requires-body=1,max-size=524288,timeout=5,engine={{{脚本引擎}}},script-path=https://raw.githubusercontent.com/Hey-sayiwanna/Surge-Modules/main/Weibo/WeiboPure.v22.js,script-update-interval=86400
 
 [MITM]
 hostname = %APPEND% api.weibo.cn, mapi.weibo.com, weibointl.api.weibo.cn, dp.im.weibo.cn, m.weibo.cn, *.uve.weibo.com, tqt.weibo.cn, new.vip.weibo.cn, ai.s.weibo.com, sdkmonitor.biz.weibo.com
```
</details>
- Scripts/sources/KOP-XIAO/resource-parser.js · 更新成功 · +9 / -7

<details>
<summary>展开差异（+9 / -7）</summary>

```diff
@@ -1,5 +1,5 @@
 /** 
+☑️ 资源解析器 ©𝐒𝐡𝐚𝐰𝐧  ⟦2026-12-08 14:15⟧
-☑️ 资源解析器 ©𝐒𝐡𝐚𝐰𝐧  ⟦2026-12-08 13:36⟧
 ----------------------------------------------------------
 🛠 发现 𝐁𝐔𝐆 请反馈: https://t.me/ShawnKOP_Parser_Bot
 ⛳️ 关注 🆃🅶 相关频道: https://t.me/QuanX_API
@@ -4637,12 +4637,14 @@
     );
   if (!match || /^[a-z][\w-]*,/i.test(match[1])) return;
   var target = match[3] || match[4];
+  var action = (match[2] || match[5]).toLowerCase();
+  if (
+    /^(?:https?:\/\/[^/?#\s]+|\$\d|\/[^/\s])/i.test(target) ||
+    (action != "header" &&
+      /^tg:\/\/[a-z][\w-]*(?:[/?#][^\x00-\x20\x7f<>"\\]*)?$/i.test(target))
+  ) {
+    return { pattern: UnquoteRuleField(match[1]), target, action };
+  }
-  if (!/^(?:https?:\/\/[^/?#\s]+|\$\d|\/[^/\s])/i.test(target)) return;
-  return {
-    pattern: UnquoteRuleField(match[1]),
-    target,
-    action: (match[2] || match[5]).toLowerCase(),
-  };
 }
 
 function IsLoonPlugin() {
```
</details>
- Scripts/sources/RuCu6/bilibili.lpx · 更新成功 · +15 / -15

<details>
<summary>展开差异（+15 / -15）</summary>

```diff
@@ -2,7 +2,7 @@
 #!desc=没有广告的哔哩哔哩更值得干杯。
 #!author=RuCu6[https://github.com/RuCu6], kokoryh[https://github.com/kokoryh], 可莉🅥[https://gitlab.com/lodepuly/vpn_tool]
 #!icon=https://rucu6.pages.dev/Icons/app/bilibili.png
+#!date=2026-12-09 02:40
-#!date=2026-12-06 23:00
 #!loon_version=3.5.1(978)
 
 [Argument]
@@ -46,17 +46,17 @@
 response if ${url} ~= /^http:\/\/[^?]+\/resolve\?host=(ap[ip]\.bilibili\.com|grpc\.biliapi\.net|api\.live\.bilibili\.com)/i then response.json.jq(`.dns[]? |= (.ips = [] | .ttl = 86400)`)
 
 # 播放页开通会员的横幅
+response if ${url} ~= /^https:\/\/api\.bilibili\.com\/pgc\/activity\/deliver\/material\/receive\?/i then response.body.mock("text", `{"code":0,"data":{"closeType":"close_win","container":[],"showTime":""},"message":"success"}`, 200)
+response if ${url} ~= /^https:\/\/api\.bilibili\.com\/(?:pgc\/page\/channel|ogv\/page\/v2\/(?:bangumi|cinema))\?/ then response.json.jq(`.data.modules |= map(select(.type | IN("TIP", "TIP_V2") | not) | if .type == "BANNER" then .module_data.items |= map(select(.url | startswith("https://www.bilibili.com/blackboard/era/") | not)) else . end)`)
+response if ${url} ~= /^https:\/\/api\.bilibili\.com\/pgc\/view\/v2\/app\/season\?/i then response.json.jq(`del(.data.payment)`)
-response if ${url} ~= /^https:\/\/api\.bilibili\.com\/pgc\/activity\/deliver\/material\/receive\?/i then response.body.mock("text", "{\"code\":0,\"data\":{\"closeType\":\"close_win\",\"container\":[],\"showTime\":\"\"},\"message\":\"success\"}", 200)
-response if ${url} ~= /^https:\/\/api\.bilibili\.com\/pgc\/page\/channel\?/i then response.json.jq(".data.modules |= map(select(.type != \"TIP\") | if .type == \"BANNER\" then .module_data.items |= map(select(.url | startswith(\"https://www.bilibili.com/blackboard/era/\") | not)) else . end)")
-response if ${url} ~= /^https:\/\/api\.bilibili\.com\/pgc\/view\/v2\/app\/season\?/i then response.json.jq("del(.data.payment)")
 
 # 直播间
+response if ${url} ~= /^https:\/\/api\.live\.bilibili\.com\/xlive\/(?:app-interface\/v2\/index\/feed|app-room\/v1\/index\/getInfoBy(?:Room|User))\?/i then response.json.jq(`.data |= (del(.play_together_info, .play_together_info_v2, .activity_banner_info) | if .big_card_info then .big_card_info = null end | if .function_card then .function_card[] = null end | if .new_tab_info.outer_list then .new_tab_info.outer_list |= map(select(.biz_id != 33)) end | if .new_tab_info.candidate_list and .new_tab_info.v2_outer_list then .new_tab_info.candidate_list |= map(select(.biz_id | IN(33, 36, 162, 186) | not)) | .new_tab_info.v2_outer_list |= map(if .indices then .indices |= map(select(IN(33, 36, 162, 186) | not)) else . end) end | if .card_list then .card_list |= map(select(.card_type | IN("banner_v2", "activity_card_v1") | not)) end | reduce ([["show_reserve_status"], false], [["reserve_info", "show_reserve_status"], false], [["shopping_info", "is_show"], 0]) as [$path, $value] (.; if getpath($path) then setpath($path; $value) end))`)
-response if ${url} ~= /^https:\/\/api\.live\.bilibili\.com\/xlive\/(?:app-interface\/v2\/index\/feed|app-room\/v1\/index\/getInfoBy(?:Room|User))\?/i then response.json.jq(".data |= (del(.play_together_info, .play_together_info_v2, .activity_banner_info) | if .big_card_info then .big_card_info = null end | if .function_card then .function_card[] = null end | if .new_tab_info.outer_list then .new_tab_info.outer_list |= map(select(.biz_id != 33)) end | if .new_tab_info.candidate_list and .new_tab_info.v2_outer_list then .new_tab_info.candidate_list |= map(select(.biz_id | IN(33, 36, 162, 186) | not)) | .new_tab_info.v2_outer_list |= map(if .indices then .indices |= map(select(IN(33, 36, 162, 186) | not)) else . end) end | if .card_list then .card_list |= map(select(.card_type | IN(\"banner_v2\", \"activity_card_v1\") | not)) end | reduce ([[\"show_reserve_status\"], false], [[\"reserve_info\", \"show_reserve_status\"], false], [[\"shopping_info\", \"is_show\"], 0]) as [$path, $value] (.; if getpath($path) then setpath($path; $value) end))")
 
 # 开屏广告
 request if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/resource\/peak\/download/i then reject_dict(200)
+#response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/splash\/list\?/i then response.body.mock("text", `OK`, 200)
+#response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/splash\/(show|event\/list2)\?/i then response.json.jq(`.data |= with_entries(if .key | IN("show", "event_list") then .value = [] else . end)`)
-#response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/splash\/list\?/i then response.body.mock("text", "OK", 200)
-#response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/splash\/(show|event\/list2)\?/i then response.json.jq(".data |= with_entries(if .key | IN(\"show\", \"event_list\") then .value = [] else . end)")
 
 # 屏蔽STUN
 response if ${url} ~= /^https:\/\/api\.bilibili\.com\/x\/pd-proxy\/tracker\?/ then response.json.jq(`.data[][]? = "stun.chat.bilibili.com:3478"`)
@@ -79,22 +79,22 @@
 request if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/resource\/patch\/tab(\/v2)?\?/i then reject_dict(200)
 
 # 移除皮肤推送
+response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/resource\/show\/skin\?/i then response.json.delete(`data.common_equip`)
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/resource\/show\/skin\?/i then response.json.delete("data.common_equip")
 
 # 移除右上角活动入口
+response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/resource\/top\/activity\?/i then response.body.mock("text", `{"code":-404,"message":"啥都木有","ttl":1,"data":null}`, 200)
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/resource\/top\/activity\?/i then response.body.mock("text", "{\"code\":-404,\"message\":\"啥都木有\",\"ttl\":1,\"data\":null}", 200)
 
 # 搜索框填充词
+response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/search\/square\?/i then response.body.mock("text", `{"code":0,"message":"0","ttl":1,"data":{"type":"history","title":"搜索历史","search_hotword_revision":2}}`, 200)
-response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/search\/square\?/i then response.body.mock("text", "{\"code\":0,\"message\":\"0\",\"ttl\":1,\"data\":{\"type\":\"history\",\"title\":\"搜索历史\",\"search_hotword_revision\":2}}", 200)
 
 # 屏蔽默认搜索框关键词
+response if ${url} ~= /^https:\/\/grpc\.biliapi\.net\/bilibili\.app\.interface\.v1\.Search\/DefaultWords$/ then response.body.mock("text", `AAAAACEaHeaQnOe0ouinhumikeOAgeeVquWJp+aIlnVw5Li7KAE=`, 200, true) | response.header.set("grpc-status", "0")
-response if ${url} ~= /^https:\/\/grpc\.biliapi\.net\/bilibili\.app\.interface\.v1\.Search\/DefaultWords$/ then response.body.mock("text", "AAAAACEaHeaQnOe0ouinhumikeOAgeeVquWJp+aIlnVw5Li7KAE=", 200, true) | response.header.set("grpc-status", "0")
 
 # 青少年模式
+response if ${url} ~= /^https:\/\/grpc\.biliapi\.net\/bilibili\.app\.interface\.v1\.Teenagers\/ModeStatus$/ then response.body.mock("text", `AAAAABMKEQgCEgl0ZWVuYWdlcnMgAioA`, 200, true) | response.header.set("grpc-status", "0")
-response if ${url} ~= /^https:\/\/grpc\.biliapi\.net\/bilibili\.app\.interface\.v1\.Teenagers\/ModeStatus$/ then response.body.mock("text", "AAAAABMKEQgCEgl0ZWVuYWdlcnMgAioA", 200, true) | response.header.set("grpc-status", "0")
 
 # 视频暂停广告
+response if ${url} ~= /^https:\/\/grpc\.biliapi\.net\/bilibili\.app\.(?:view\.v1\.View\/TFInfo|viewunite\.v1\.View\/(?:PlayPause|ViewEndPage))$/ then response.body.mock("text", `AAAAAAA=`, 200, true) | response.header.set("grpc-status", "0")
-response if ${url} ~= /^https:\/\/grpc\.biliapi\.net\/bilibili\.app\.(?:view\.v1\.View\/TFInfo|viewunite\.v1\.View\/(?:PlayPause|ViewEndPage))$/ then response.body.mock("text", "AAAAAAA=", 200, true) | response.header.set("grpc-status", "0")
 
 # 移除直播间链接跟踪参数
 request if ${url} ~= /(^https:\/\/live\.bilibili\.com\/\d+)(?:\/?\?.*)/i as urlMatch then redirect(302, "${urlMatch.1}")
@@ -106,10 +106,10 @@
 request if ${url} ~= /(^https:\/\/(?:www|m)\.bilibili\.com\/video\/(?:BV\w{10}|av\d{9}))(?:\/?\?.*)/i as urlMatch then redirect(302, "${urlMatch.1}")
 
 # 哔哩哔哩漫画 开屏 && 底栏广告
+response if ${url} ~= /^https:\/\/manga\.bilibili\.com\/twirp\/comic\.v1\.Comic\/(?:Flash|ListFlash|GetActivityTab|GetBubbles)/i then response.body.mock("text", `{"code":0,"msg":"","data":null}`)
-response if ${url} ~= /^https:\/\/manga\.bilibili\.com\/twirp\/comic\.v1\.Comic\/(?:Flash|ListFlash|GetActivityTab|GetBubbles)/i then response.body.mock("text", "{\"code\":0,\"msg\":\"\",\"data\":null}")
 
 # 哔哩哔哩漫画 广告
+response if ${url} ~= /^https:\/\/manga\.bilibili\.com\/twirp\/comic\.v1\.(?:Comic\/AppInit|Home\/HomeFeed)\?/i then response.json.jq(`.data as $data | .data[("activity_tab", "flash", "operate") | select($data[.])]=null | if .data.feeds then .data.feeds |= map(select(.type | IN(15, 30) | not)) end`)
-response if ${url} ~= /^https:\/\/manga\.bilibili\.com\/twirp\/comic\.v1\.(?:Comic\/AppInit|Home\/HomeFeed)\?/i then response.json.jq(".data as $data | .data[(\"activity_tab\", \"flash\", \"operate\") | select($data[.])]=null | if .data.feeds then .data.feeds |= map(select(.type | IN(15, 30) | not)) end")
 
 [Script]
 request if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.view(unite)?\.v1\.View\/ViewProgress|community\.service\.dm\.v1\.DM\/DmSegMobile)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/request.js", {${bsbHost}, ${bsbPolicy}, ${logLevel}}) with enable=${bsb}, tag="bilibili_airborne", requires_body=true, binary_body_mode=true
```
</details>
- Scripts/sources/kokoryh/bilibili.lpx · 更新成功 · +1 / -1

<details>
<summary>展开差异（+1 / -1）</summary>

```diff
@@ -47,7 +47,7 @@
 response if ${url} ~= /^https:\/\/api\.live\.bilibili\.com\/xlive\/open-interface\/v2\/tracker\/conf\?/ then response.json.jq(`.data.domains = ["wss://tracker.chat.bilibili.com"]`)
 response if ${url} ~= /^https:\/\/api\.bilibili\.com\/x\/pd-proxy\/tracker\?/ then response.json.jq(`.data[][]? = "stun.chat.bilibili.com:3478"`)
 response if ${url} ~= /^https:\/\/api\.bilibili\.com\/pgc\/view\/v2\/app\/season\?/ then response.json.jq(`del(.data.payment)`)
+response if ${url} ~= /^https:\/\/api\.bilibili\.com\/(?:pgc\/page\/channel|ogv\/page\/v2\/(?:bangumi|cinema))\?/ then response.json.jq(`.data.modules |= map(select(.type | IN("TIP", "TIP_V2") | not) | if .type == "BANNER" then .module_data.items |= map(select(.url | startswith("https://www.bilibili.com/blackboard/era/") | not)) else . end)`)
-response if ${url} ~= /^https:\/\/api\.bilibili\.com\/pgc\/page\/channel\?/ then response.json.jq(`.data.modules |= map(select(.type != "TIP") | if .type == "BANNER" then .module_data.items |= map(select(.url | startswith("https://www.bilibili.com/blackboard/era/") | not)) else . end)`)
 
 response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/resource\/show\/skin\?/ then response.json.delete("data.common_equip")
 
```
</details>
- Scripts/sources/kokoryh/bilibili.sgmodule · 更新成功 · +1 / -1

<details>
<summary>展开差异（+1 / -1）</summary>

```diff
@@ -30,7 +30,7 @@
 http-response-jq ^https:\/\/api\.live\.bilibili\.com\/xlive\/open-interface\/v2\/tracker\/conf\? '.data.domains = ["wss://tracker.chat.bilibili.com"]'
 http-response-jq ^https:\/\/api\.bilibili\.com\/x\/pd-proxy\/tracker\? '.data[][]? = "stun.chat.bilibili.com:3478"'
 http-response-jq ^https:\/\/api\.bilibili\.com\/pgc\/view\/v2\/app\/season\? 'del(.data.payment)'
+http-response-jq ^https:\/\/api\.bilibili\.com\/(?:pgc\/page\/channel|ogv\/page\/v2\/(?:bangumi|cinema))\? '.data.modules |= map(select(.type | IN("TIP", "TIP_V2") | not) | if .type == "BANNER" then .module_data.items |= map(select(.url | startswith("https://www.bilibili.com/blackboard/era/") | not)) else . end)'
-http-response-jq ^https:\/\/api\.bilibili\.com\/pgc\/page\/channel\? '.data.modules |= map(select(.type != "TIP") | if .type == "BANNER" then .module_data.items |= map(select(.url | startswith("https://www.bilibili.com/blackboard/era/") | not)) else . end)'
 
 [Script]
 {{{优化评论区加载}}} = type=http-request,pattern=^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:app\.viewunite\.v1\.View\/View|main\.community\.reply\.v1\.Reply\/MainList)$,argument="{"purifyComment":{{{过滤置顶评论广告}}},"optimizeCdn":"{{{优化CDN}}}","cdnHost":"{{{自定义CDN}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,binary-body-mode=1,max-size=-1,engine=webview,timeout=10,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js
```
</details>

## 失败

- Scripts/sources/Hey-sayiwanna/PDDPure.v2.js · HTTP 404 / curl 22 · curl: (22) The requested URL returned error: 404 
- Scripts/sources/Hey-sayiwanna/SanlianPure.sgmodule · HTTP 404 / curl 22 · curl: (22) The requested URL returned error: 404 
- Scripts/sources/Hey-sayiwanna/SanlianPure.v10.js · HTTP 404 / curl 22 · curl: (22) The requested URL returned error: 404 
- Scripts/sources/Hey-sayiwanna/SanlianPure.v9.js · HTTP 404 / curl 22 · curl: (22) The requested URL returned error: 404 
- Scripts/sources/Hey-sayiwanna/TaobaoFlashPure.sgmodule · HTTP 404 / curl 22 · curl: (22) The requested URL returned error: 404 
- Scripts/sources/Hey-sayiwanna/TaobaoFlashPure.v9.js · HTTP 404 / curl 22 · curl: (22) The requested URL returned error: 404 
- Scripts/sources/ddgksf2013/Scripts/dongqiudi.js · 格式化失败，保留原始下载内容
- Scripts/sources/ddgksf2013/Scripts/nicegram_body.js · 格式化失败，保留原始下载内容
- Scripts/sources/test/testA.js · 格式化失败，保留原始下载内容
- Scripts/sources/test/testB.js · 格式化失败，保留原始下载内容

## 统计

目录 15 · 资源 210 · 插件 22 · 脚本 159 · 其他 29
成功 204 · 新增 0 · 更新 7 · 无变化 197
下载失败 6 · 写入失败 0 · 格式化失败 4

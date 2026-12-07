## 更新

- Scripts/mirrors/KOP-XIAO/resource-parser.js · 更新成功 · +1012 / -572

<details>
<summary>展开差异（+1012 / -572）</summary>

```diff
@@ -1,5 +1,5 @@
 /** 
+☑️ 资源解析器 ©𝐒𝐡𝐚𝐰𝐧  ⟦2026-12-07 09:53⟧
-☑️ 资源解析器 ©𝐒𝐡𝐚𝐰𝐧  ⟦2026-12-04 09:44⟧
 ----------------------------------------------------------
 🛠 发现 𝐁𝐔𝐆 请反馈: https://t.me/ShawnKOP_Parser_Bot
 ⛳️ 关注 🆃🅶 相关频道: https://t.me/QuanX_API
@@ -57,6 +57,9 @@
   ❖ $type0～$type8 用于插入节点类型标签，支持 HY2 和 MIERU。$type 与 $type8 同义
     ∎ rename=@|$type2
     ∎ 样式分别为 "𝐬𝐬","𝐒𝐒","🅢🅢","🆂🆂","ⓢⓢ","🅂🅂","𝕊𝕊","ˢˢ","SS"
+  ❖ $types 输出普通缩写，$type0s～$type8s 输出对应字形，$typeu 输出统一的上标缩写
+    ∎ 缩写：SS、SR、SK、VM、VL、TR、AT、HT、HY、MI
+    ∎ AnyTLS 示例：$types → AT，$type5s → 🄰🅃，$typeu → ᴬᵀ
   ❖ $index0/1/2/3/4/5/6/7/8 占位符，将节点的序号作为可操作参数，如
     ∎ rename=@「$index1」
     ∎ 样式分别为 1\①\❶\⓵\𝟙\¹\₁\𝟏\𝟷
@@ -1230,14 +1233,14 @@
   ssocks: "SOCKS"
 }
 const nodeSkipped = new Map()
+const hy2TLSAdjustments = []
-const hy2TLSAdjustments = new Map()
 const preparedNodeSources = []
 const noticeExampleLimit = 3
 const noticeDetailNumbers = ["1️⃣", "2️⃣", "3️⃣"]
 const noticeDetailLimit = noticeDetailNumbers.length
 const nodeIssues = []
 const clashProviderEntries = new Map()
+var loonProfile, loonRemote, loonConnections, rocketProfile
-var loonProfile, loonRemote
 if (nodeTarget && !useLinkParameters && (resourceParams.get("sfilter") || resourceParams.get("srename"))) {
   nodeIssues.push("脚本参数需在资源链接或路径的 #参数 中设置。")
 }
@@ -1272,7 +1275,7 @@
   return resources
 }
 
+function ReadProxyProfileSections(body) {
-function ReadLoonProfile(body) {
   if (!/^(?:[ \t]*(?:(?:[#;]|\/\/)[^\r\n]*)?\r?\n)*[ \t]*\[[a-z][a-z -]*\][ \t]*(?:\r?\n|$)/i.test(body)) return
   var parts = body.split(/^[ \t]*\[([a-z][a-z -]*)\][ \t]*\r?$/im)
   var sections = Object.create(null)
@@ -1280,13 +1283,48 @@
     var key = parts[i].toLowerCase()
     sections[key] = (sections[key] ?? "") + parts[i + 1]
   }
+  return sections
+}
+
+function ReadLoonProfile(body, sections = ReadProxyProfileSections(body)) {
+  if (!sections) return
+  var proxyRows = sections.proxy?.split("\n")
+  var loonURI = /^[ \t]*(?:ssr?|vmess|vless|trojan|hysteria2|hy2|anytls|mierus):\/\//i
   if (["remote proxy", "remote rule", "remote rewrite", "proxy chain"].some(key => key in sections) ||
     IsLoonPlugin() && sections.rule !== undefined ||
+    proxyRows && (sections.dns !== undefined || proxyRows.some(row => IsLoonNode(row)) ||
+      proxyRows.some(row => loonURI.test(row)) && proxyRows.every(row => IsRuleMetadata(row) || loonURI.test(row)))) {
-    sections.proxy !== undefined && (sections.dns !== undefined || sections.proxy.split("\n").some(row => IsLoonNode(row)))) {
     return sections
   }
 }
 
+function ReadShadowrocketProfile(sections) {
+  if (!sections || IsLoonPlugin() || ["remote proxy", "remote rule", "remote rewrite", "proxy chain", "rewrite"].some(key => key in sections)) return
+  var nodeRows = sections.proxy?.split("\n")
+  if (nodeRows?.some(ShadowrocketProxyKind) ||
+    (sections.proxy !== undefined || sections.rule !== undefined || sections["url rewrite"] !== undefined) &&
+    /^[ \t]*(?:always-reject-url-rewrite|dns-direct-system|udp-policy-not-supported-behaviour)[ \t]*=/im.test(sections.general ?? "")) {
+    return sections
+  }
+}
+
+function SelectShadowrocketProfile() {
+  var kind = Pdst === "filter" || Pdst === "rewrite" ? Pdst : nodeTarget ? "server" : typeQ
+  typec = kind + "-shadowrocket"
+  if (kind == "server") {
+    content0 = rocketProfile.proxy ?? ""
+    return "Subs"
+  }
+  if (kind == "filter") {
+    content0 = rocketProfile.rule ?? ""
+    return "Rule"
+  }
+  content0 = Object.keys(rocketProfile)
+    .filter(section => ["url rewrite", "header rewrite", "body rewrite", "map local", "script", "mitm"].includes(section))
+    .map(section => "[" + section + "]\n" + rocketProfile[section]).join("\n")
+  return "sgmodule"
+}
+
 function SelectLoonProfile() {
   var kind = Pdst === "filter" || Pdst === "rewrite" ? Pdst : nodeTarget ? "server" : typeQ
   if (kind == "server" && IsLoonPlugin() && loonProfile.proxy === undefined) {
@@ -1297,6 +1335,7 @@
   if (kind == "server") {
     typec = "server-loon"
     content0 = loonProfile.proxy ?? ""
+    loonConnections = ReadLoonConnections(loonProfile)
     nodeCounts.emptyList = content0.split("\n").every(IsRuleMetadata)
     return "Subs"
   }
@@ -1367,21 +1406,29 @@
         Object.prototype.hasOwnProperty.call(booleanParams, key))))) {
     NodeInvalid("Loon 远程资源含无法等价保留的选项")
   }
+  var parserEnabled = NodeBool(options["parser-enabled"], true)
+  if (options["parser-enable"] !== undefined) {
+    var alias = NodeBool(options["parser-enable"])
+    if (options["parser-enabled"] !== undefined && parserEnabled !== alias) NodeInvalid("Loon 远程解析开关冲突")
+    parserEnabled = alias
+  }
+  var blockQUIC = /^(?:default)?$/i.test(options["block-quic"] ?? "") ? false : NodeBool(options["block-quic"])
   if (NodeBool(options["flexible-sni"], false) ||
+    blockQUIC && !/^(?:false|0)$/i.test(options.udp ?? "")) NodeInvalid("Loon 远程资源含无法等价保留的连接选项")
-    NodeBool(options["block-quic"], false) && options.udp !== "false") NodeInvalid("Loon 远程资源含无法等价保留的连接选项")
   var parameters = []
   if (kind == "server") {
     for (var [key, parameter] of Object.entries(booleanParams)) {
       var value = options[key]
+      if (value !== undefined && !/^default$/i.test(value)) {
-      if (value !== undefined && value !== "default") {
         var enabled = NodeBool(value)
         parameters.push(parameter + "=" + ((key == "skip-cert-verify" ? !enabled : enabled) ? "1" : "-1"))
       }
     }
   }
+  if (!parserEnabled && parameters.length) NodeInvalid("关闭解析器时无法保留 Loon 订阅连接覆盖参数")
   name = options.tag || name || "Loon 远程资源"
   if (!ValidPolicy(name)) NodeInvalid("Loon 远程资源名称无效")
+  var entry = ResourceRemoteEntry(url + (parameters.length ? "#" + parameters.join("&") : ""), name, parserEnabled)
-  var entry = ResourceRemoteEntry(url + (parameters.length ? "#" + parameters.join("&") : ""), name)
   if (!entry) NodeInvalid("Loon 远程资源地址无效")
   var enabled = NodeBool(options.enabled ?? options.enable, undefined)
   if (enabled !== undefined) entry += ", enabled=" + enabled
@@ -1491,6 +1538,20 @@
   "mieru": ["𝐦𝐢𝐞𝐫𝐮", "𝐌𝐈𝐄𝐑𝐔", "🅜🅘🅔🅡🅤", "🅼🅸🅴🆁🆄", "ⓜⓘⓔⓡⓤ", "🄼🄸🄴🅁🅄", "𝕞𝕚𝕖𝕣𝕦", "ᴹⁱᵉʳᵘ", "MIERU"]
 }
 
+// 缩写沿用相同的字形顺序，$typeu 直接选用第 7 项。
+const shortNodeTypeStyles = {
+  "shadowsocks": ["𝐬𝐬", "𝐒𝐒", "🅢🅢", "🆂🆂", "ⓢⓢ", "🅂🅂", "𝕊𝕊", "ˢˢ", "SS"],
+  "shadowsocksr": ["𝐬𝐫", "𝐒𝐑", "🅢🅡", "🆂🆁", "ⓢⓡ", "🅂🅁", "𝕊ℝ", "ˢᴿ", "SR"],
+  "vmess": ["𝐯𝐦", "𝐕𝐌", "🅥🅜", "🆅🅼", "ⓥⓜ", "🅅🄼", "𝕍𝕄", "ⱽᴹ", "VM"],
+  "trojan": ["𝐭𝐫", "𝐓𝐑", "🅣🅡", "🆃🆁", "ⓣⓡ", "🅃🅁", "𝕋ℝ", "ᵀᴿ", "TR"],
+  "http": ["𝐡𝐭", "𝐇𝐓", "🅗🅣", "🅷🆃", "ⓗⓣ", "🄷🅃", "ℍ𝕋", "ᴴᵀ", "HT"],
+  "socks5": ["𝐬𝐤", "𝐒𝐊", "🅢🅚", "🆂🅺", "ⓢⓚ", "🅂🄺", "𝕊𝕂", "ˢᴷ", "SK"],
+  "vless": ["𝐯𝐥", "𝐕𝐋", "🅥🅛", "🆅🅻", "ⓥⓛ", "🅅🄻", "𝕍𝕃", "ⱽᴸ", "VL"],
+  "anytls": ["𝐚𝐭", "𝐀𝐓", "🅐🅣", "🅰🆃", "ⓐⓣ", "🄰🅃", "𝔸𝕋", "ᴬᵀ", "AT"],
+  "hysteria2": ["𝐡𝐲", "𝐇𝐘", "🅗🅨", "🅷🆈", "ⓗⓨ", "🄷🅈", "ℍ𝕐", "ᴴʸ", "HY"],
+  "mieru": ["𝐦𝐢", "𝐌𝐈", "🅜🅘", "🅼🅸", "ⓜⓘ", "🄼🄸", "𝕄𝕀", "ᴹᴵ", "MI"]
+}
+
 //避免json undefined错误的 函数
 const getValue = (fn, defaultVaule) => {
   try {
@@ -1504,7 +1565,9 @@
 // flag=1,2,3 分别为节点、重写、分流。
 var flag = 1
 var resourceError = ""
+var rocketSubscription = nodeTarget && /^shadowrocket:\/\/add\/sub:\/\//i.test(content0.trim())
+var rocketLink = rocketSubscription && /^shadowrocket:\/\/add\/(sub:\/\/[^?#\s]+)(?:\?([^#\r\n]*))?(?:#([^\r\n]*))?$/i.exec(content0.trim())
+var subscriptionURL = SubscriptionURL(rocketLink ? rocketLink[1] : content0)
-var subscriptionURL = SubscriptionURL(content0)
 const autoRetryEligible = remoteResource && version >= 921 && !inRetry && typeQ === "server" &&
   !PRelay && PProfile == 0 && Pdst !== "filter" && Pdst !== "rewrite" &&
   !resourceParams.get("UA") && !retryUserAgent
@@ -1516,6 +1579,11 @@
   $done({
     content: ResourceParse()
   })
+} else if (rocketSubscription) {
+  NotifyResource("❌ 订阅分享链接无效", ["请检查分享链接中封装的 HTTP(S) 订阅地址。"])
+  $done({
+    error: "订阅分享链接无效，请检查封装的 HTTP(S) 地址。"
+  })
 } else if (retryUserAgent && !invalidParameter && !invalidUserAgent && !assignmentError && Palpn !== null) {
   $done({
     retry: {
@@ -1578,7 +1646,13 @@
       /^(?:[ \t]*(?:[#;][^\r\n]*)?\r?\n)*[ \t]*\[[a-z][\w-]*\][ \t]*(?:\r?\n|$)/i.test(body)
     var profileResources = PProfile != 0 || detectProfile ? ProfileRemoteResources(body) : null
     if ((!profileResources || !Object.keys(profileResources).length) &&
+      (!typeU || ["X", "nodes", "list", "rule", "module"].includes(typeU))) {
+      var proxySections = ReadProxyProfileSections(body)
+      if (proxySections) {
+        rocketProfile = ReadShadowrocketProfile(proxySections)
+        if (!rocketProfile) loonProfile = ReadLoonProfile(body, proxySections)
+      }
+    }
-      (!typeU || ["X", "nodes", "list", "rule", "module"].includes(typeU))) loonProfile = ReadLoonProfile(body)
     if (PProfile != 0 && loonProfile) {
       var selection = ProfileSelection()
       profileResources = LoonRemoteResources(loonProfile,
@@ -1592,7 +1666,8 @@
       if (type0 == "Rule" && routingRules === null) {
         return FailInput("v2rayN 分流 JSON 无效", "请检查规则数组中的括号、引号和逗号。")
       }
+    } else type0 = isProfile ? "profile" : rocketProfile ? SelectShadowrocketProfile() :
+      loonProfile ? SelectLoonProfile() : Type_Check(content0)
-    } else type0 = isProfile ? "profile" : loonProfile ? SelectLoonProfile() : Type_Check(content0)
     if (type0 == "wrong-field") {
       var kind = typec.split("-")[0]
       var category = {
@@ -1657,6 +1732,11 @@
   try {
     var response = JSON.parse(body)
     if (Array.isArray(response.proxies) || Array.isArray(response.servers) || Array.isArray(response.payload)) return false
+    var providers = response["proxy-providers"]
+    var groups = response["proxy-groups"]
+    if (response.success !== false && !/^[45]\d\d$/.test(String(response.status ?? response.code)) &&
+      (providers && typeof providers == "object" && !Array.isArray(providers) && Object.keys(providers).length ||
+        Array.isArray(groups) && groups.some(group => Array.isArray(group?.["use-url"])))) return false
     return ["error", "errors", "message", "msg"].some(key => key in response) ||
       response.success === false || /^[45]\d\d$/.test(String(response.status ?? response.code))
   } catch (err) {
@@ -1720,9 +1800,9 @@
   })
 }
 
+function ResourceRemoteEntry(url, tag, parserEnabled = true) {
-function ResourceRemoteEntry(url, tag) {
   if (!/^https?:\/\/[^/?#]+(?:[/?#]|$)/i.test(url) || /[\s\x00-\x1f\x7f<>"\\]/.test(url)) return ""
+  return url.replace(/,/g, "%2C") + (parserEnabled ? ", opt-parser=true" : "") + ", tag=" + tag
-  return url.replace(/,/g, "%2C") + ", opt-parser=true, tag=" + tag
 }
 
 function AddResourceURL(resources) {
@@ -1758,7 +1838,7 @@
   } else if (type0 == "QuanX" || type0 == "Clash" || type0 == "Surge") {
     var normalizedSources = []
     var normalized = isQuanX(content0, preparedNodeSources, normalizedSources)
+    total = Subs2QX(normalized.join("\n"), Pudp0, Ptfo0, Pcert0, PTls13, normalizedSources, true);
-    total = Subs2QX(normalized.join("\n"), Pudp0, Ptfo0, Pcert0, PTls13, normalizedSources);
   } else if (type0 == "sgmodule" || type0 == "rewrite") {
     flag = 2
     ruleReport.surgeBodyRows = new Set()
@@ -1783,7 +1863,10 @@
   } else if (type0 == "Rule") {
     flag = 3
     var sourceRows = routingRules ? V2rayNRuleRows(routingRules, ruleReport) : content0.split("\n")
+    if (typec == "filter-shadowrocket") sourceRows = ShadowrocketRuleSets(sourceRows, ruleReport)
+    var sourceName = link0.split(/[?#]/, 1)[0].replace(/^https?:\/\/[^/]+/i, "").split("/").pop()
+    if (!routingRules && (typec == "filter-loon" || IsLoonPlugin() || /\.lsr(?:[?#]|$)/i.test(link0) ||
+        !/\.[a-z0-9]+$/i.test(sourceName) && /^[ \t]*(?:\{#[^\n]*?#\}[ \t]*)?OR[ \t]*,/im.test(content0))) {
-    if (typec == "filter-loon" || IsLoonPlugin() || /\.lsr(?:[?#]|$)/i.test(link0)) {
       sourceRows = sourceRows.flatMap(row => LoonDomainOR(row) || [row])
     }
     total = Rule_Handle(sourceRows, Pout0, Pin0, ruleReport)
@@ -1803,7 +1886,12 @@
     ruleReport.duplicates = total.length - unique.length
     total = unique.join("\n")
   } else if (type0 == "sub-http") {
+    var name = rocketLink ? getValue(() => {
+      var options = NodeQuery(rocketLink[2], false)
+      var title = (options.remark || decodeURIComponent(rocketLink[3] || "")).trim()
+      return ValidPolicy(title) && !/["'\\<>]/.test(title) ? title : ""
+    }, "") : ""
+    var action = ResourceAddAction(subscriptionURL, Field.server, name || "扫码订阅-" + Date.now())
-    var action = ResourceAddAction(subscriptionURL, Field.server, "扫码订阅-" + Date.now())
     NotifyResource("ℹ️ 疑似节点订阅链接", [
       action ? "点按通知，在节点资源添加页确认订阅地址。" : "请复制订阅地址并手动添加到节点资源。"
     ], "", action)
@@ -1822,22 +1910,35 @@
   }
 
   if (flag == 1) {
+    var keptSources = hy2TLSAdjustments.length ? [] : undefined
+    var nodes = isQuanX(total.join("\n"), keptSources ? hy2TLSAdjustments : undefined, keptSources)
+
+    function filterNodes(predicate) {
+      if (!keptSources) return nodes.filter(predicate)
+      var nextSources = []
+      var nextNodes = nodes.filter((node, index) => {
+        if (!predicate(node, index)) return false
+        nextSources.push(keptSources[index])
+        return true
+      })
+      keptSources = nextSources
+      return nextNodes
+    }
-    var nodes = isQuanX(total.filter(Boolean).join("\n")).filter(Boolean)
     if (Pinfo && !nodeFlow) nodeFlow = manualFlowSummary || FlowCheck(nodes)
     var converted = nodes.length
     if (!converted && !PNS && !nodeCounts.emptyList && !clashProviderEntries.size && !loonRemote?.count &&
       RequestNodeUARetry(body)) return ""
+    if (nodes.length && (Pin0 || Pout0)) nodes = filterNodes(node => Scheck(node, Pin0) != 0 && Scheck(node, Pout0) != 1)
-    if (nodes.length && (Pin0 || Pout0)) nodes = Filter(nodes, Pin0, Pout0)
     var filterParameter = "regex"
     try {
       if (nodes.length && Preg) {
         var include = new RegExp(Preg, "i")
+        nodes = filterNodes(node => include.test(node))
-        nodes = nodes.filter(node => include.test(node))
       }
       filterParameter = "regout"
       if (nodes.length && Pregout) {
         var exclude = new RegExp(Pregout, "i")
+        nodes = filterNodes(node => !exclude.test(node))
-        nodes = nodes.filter(node => !exclude.test(node))
       }
     } catch (err) {
       nodeCounts.filtered = converted - nodes.length
@@ -1845,16 +1946,13 @@
       NotifyNodeResult(0, "❌ 节点解析中断", reason)
       return FailResource(reason)
     }
+    if (nodes.length && Psfilter) {
+      var scriptMask = FilterScript(nodes, Psfilter)
+      if (scriptMask) nodes = filterNodes((_, index) => scriptMask[index])
+    }
-    if (nodes.length && Psfilter) nodes = FilterScript(nodes, Psfilter)
     nodeCounts.filtered = converted - nodes.length
     var adjustmentGroups = new Map()
+    var relayRules = []
-    if (hy2TLSAdjustments.size && !PRelay) {
-      for (var row of new Set(nodes)) {
-        for (var source of hy2TLSAdjustments.get(row) || []) {
-          RecordNodeReason(adjustmentGroups, "hysteria2", source.hy2TLSAdjustment, true, source)
-        }
-      }
-    }
 
     if (nodes.length) {
       if (Prrname) {
@@ -1866,24 +1964,32 @@
         nodes = nodes.map(DelReg)
       }
       if (Psrename) nodes = RenameScript(nodes, Psrename)
+      if (Preplace.length) {
+        nodes = ReplaceReg(nodes, Preplace)
+        nodes = filterNodes(node => {
+          if (node.trim()) return NodeTagStart(node) >= 0
+          nodeCounts.filtered++
+          return false
+        })
+      }
-      if (Preplace.length) nodes = ReplaceReg(nodes, Preplace)
       if (Prname) {
         Prn = Prname;
         nodes = nodes.map(Rename);
       }
+      if (Pemoji) {
+        if (keptSources) nodes = filterNodes(node => node.includes("tag="))
+        nodes = emoji_handle(nodes, Pemoji)
+      }
-      if (Pemoji) nodes = emoji_handle(nodes, Pemoji)
       if (Psuffix == 1 || Psuffix == -1) nodes = nodes.map(Psuffix == 1 ? type_suffix : type_prefix)
       nodes = nodes.map(type_handle).map(emoji_prefix_handle).map(tag_handle)
+      var finalized = FinalizeNodes(nodes, keptSources, adjustmentGroups)
+      nodes = finalized.nodes
+      relayRules = finalized.rules
-      if (Psort0) nodes = QXSort(nodes, Psort0)
-      if (para1.indexOf("node_index_prefix") != -1) nodes = index_handle(nodes)
-      nodes = TagCheck_QX(nodes)
       if (PUOT == 1) nodes = nodes.map(UOT)
     }
 
+    var nodeContent = !PRelay || Pcnt ? nodes.join("\n") : ""
+    var output = PRelay ? relayRules.join("\n") : nodes.length ? Base64.encode(nodeContent) : ""
-    var relay = PRelay ? ServerRelay(nodes, PRelay) : null
-    if (relay) nodes = relay.nodes
-    var nodeContent = !relay || Pcnt ? nodes.join("\n") : ""
-    var output = relay ? relay.rules : nodes.length ? Base64.encode(nodeContent) : ""
     if (Pflow == 1 && nodes.length) {
       Finfo = {
         bytes_used: 3073741824,
@@ -1894,8 +2000,8 @@
     NotifyNodeResult(nodes.length, "", "", nodeContent, [...adjustmentGroups.values()])
     var allFiltered = converted > 0 && nodeCounts.filtered == converted
     if (!output && !allFiltered) {
-      if (loonRemote?.count) return ""
       if (PNS) return FailResource("未能导入节点，共跳过 " + PNS + " 条。请查看解析通知。")
+      if (nodeCounts.emptyList && (clashProviderEntries.size || loonRemote?.count)) return ""
       if (type0 == "Clash" && (clashProviderEntries.size || nodeIssues.length)) {
         return FailResource("Clash 资源没有可直接导入的节点。请查看解析通知。")
       }
@@ -1918,7 +2024,7 @@
       return FailResource("未能导入规则，共跳过 " + ruleReport.failures.length + " 条。请查看解析通知。")
     }
     if (ruleReport.hostnameFailures.length) return FailResource("未能导入主机名。请查看解析通知。")
+    if (!emptyList && !loonRemote?.count && !ruleReport.ruleSets?.length) return FailResource("资源中没有可导入的规则。")
-    if (!emptyList && !loonRemote?.count) return FailResource("资源中没有可导入的规则。")
   }
   return rows.join("\n")
 }
@@ -2018,7 +2124,9 @@
   var details = []
   if (nextStep) details.push(nextStep)
   else if (filteredOut) details.push("请检查节点筛选参数。")
+  else if (!kept && !emptyList && !PNS && !providerCount && !nodeIssues.length && !loonRemote?.count && !loonRemote?.skipped) {
+    details.push("请检查订阅是否包含可转换的节点。")
+  }
-  else if (!kept && !emptyList && !PNS && !providerCount && !nodeIssues.length) details.push("请检查订阅是否包含可转换的节点。")
 
   if (providerCount) details.push(["发现 " + providerCount + " 个 Clash HTTP 子订阅。",
     action ? "点按通知，在节点资源中确认添加。" : "请从源配置复制子订阅地址，添加为节点资源。"
@@ -2039,7 +2147,8 @@
       Clash: "Clash",
       Surge: "Surge"
     }
+    if (formats[type0]) details.push("识别格式" + noticeSeparator +
+      (typec == "server-loon" ? "Loon" : typec == "server-shadowrocket" ? "Shadowrocket" : formats[type0]))
-    if (formats[type0]) details.push("识别格式" + noticeSeparator + (typec == "server-loon" ? "Loon" : formats[type0]))
   }
   details = details.slice(0, limit)
   if (nodeFlow) details.push(nodeFlow)
@@ -2230,10 +2339,11 @@
   var DomainK = ["domain-set,"]
   var QuanXK = ["shadowsocks=", "trojan=", "vmess=", "http=", "socks5=", "vless=", "anytls=", "wireguard=", "tuic="];
   var SurgeK = ["=ss,", "=vmess,", "=trojan,", "=http,", "=custom,", "=https,", "=shadowsocks", "=shadowsocksr", "=sock5", "=sock5-tls", "=anytls", "=wireguard,", "=tuic,"];
+  var flowClash = /^\s*\{/.test(subs) && /\b(?:proxies|proxy-providers|proxy-groups)\b/.test(subs) ? FlowMapKeys(subs.trimStart()) : undefined
+  var clashDocument = flowClash ? flowClash.has("proxies") || flowClash.has("proxy-providers") :
+    /^[ \t]*(?:proxy-providers|proxies|"(?:proxy-providers|proxies)"|'(?:proxy-providers|proxies)')[ \t]*:/m.test(subs)
+  var stashGroupURLs = (flowClash ? flowClash.has("proxy-groups") :
+      /^[ \t]*(?:proxy-groups|"proxy-groups"|'proxy-groups')[ \t]*:/m.test(subs)) &&
-  var clashDocument = /^[ \t]*(?:(?:proxy-providers|proxies)|"(?:proxy-providers|proxies)"|'(?:proxy-providers|proxies)')[ \t]*:/m.test(subs) ||
-    /^\s*\{/.test(subs) && /"(?:proxies|proxy-providers)"\s*:/.test(subs)
-  var stashGroupURLs = (/^[ \t]*(?:proxy-groups|"proxy-groups"|'proxy-groups')[ \t]*:/m.test(subs) ||
-      /^\s*\{/.test(subs) && /"proxy-groups"\s*:/.test(subs)) &&
     /(?:^[ \t]*(?:-[ \t]+)?|[,{][ \t]*)(?:use-url|"use-url"|'use-url')[ \t]*:/m.test(subs)
   var RewriteK = [" url 302", " url 307", " url reject", " url script", " url req", " url res", " url echo", " url-and-header 302", " url-and-header 307", " url-and-header reject", " url-and-header script", " url-and-header req", " url-and-header res", " url-and-header echo", " url jsonjq", " url-and-header jsonjq"] // quantumult X 类型 rewrite
   var JsonJQK = [" response-body-json-jq ", " request-body-json-jq ", " response-body-json-del ", " response-body-json-replace ", " http-response-jq ", " http-request-jq "] // 需要转换成 QuanX jsonjq 的 rewrite
@@ -2269,13 +2379,13 @@
   } else if ((vmessRecords = ReadVMessShareJSON(subs))) {
     typec = "server-v2rayn-json"
     type = allowNodeExtensions ? "Subs" : "wrong-field"
+    if (type == "Subs") content0 = VMessShareRecords(vmessRecords)
-    if (type == "Subs") content0 = VMessShareURLs(vmessRecords)
   } else if (extendedClash || clashDocument || stashGroupURLs || typeU == "clash") { // Clash / Stash 节点转换
     type = (extendedClash && allowNodeExtensions || typeQ == "unsupported" || typeQ == "server") ? "Clash" : "wrong-field";
     typec = "server"
     if (type == "Clash") {
       try {
+        content0 = Clash2QX(extendedClash || subs, subs, preparedNodeSources, flowClash)
-        content0 = Clash2QX(extendedClash || subs, subs, preparedNodeSources)
       } catch (err) {
         nodeIssues.push("无法读取 Clash 的 proxies 列表，请检查源配置。")
         throw err
@@ -2285,12 +2395,16 @@
     typec = "rewrite"
     type = (typeQ == "unsupported" || typeQ == "rewrite") ? "sgmodule" : "wrong-field"
   } else if ((/(?:^|\n)hostname\s*=/i.test(subi) || RewriteK.some(RewriteCheck) || JsonJQK.some(JsonJQCheck) ||
+      subsn.some(row => /^["']?\^?https?/i.test(row.trim()) && (ShadowrocketReject(row) || ShadowrocketRedirect(row)))) &&
-      subsn.some(row => /^["']?\^?https?/i.test(row.trim()) && ShadowrocketReject(row))) &&
     Pdst !== "filter" && subi.indexOf("securehostname") == -1 && !/module|nodes|rule/.test(typeU) &&
     !(RuleK.some(RuleCheck) && typeQ == "filter") && !(typeQ != "rewrite" && QXProfile.some(ProfileCheck))) {
     // 2022-07-20 remove constrain && !/\[(Proxy|filter_local)\]/.test(subs)
     typec = "rewrite"
     type = (typeQ == "unsupported" || typeQ == "rewrite") ? "rewrite" : "wrong-field" //Quantumult X 类型 rewrite/ Surge Script/
+  } else if (typeQ == "filter" && (!typeU || typeU == "rule" || typeU == "X") &&
+    subsn.some(IsShadowrocketRuleSet) && subsn.every(row => IsRuleMetadata(row) || IsShadowrocketRuleSet(row))) {
+    typec = "filter-shadowrocket"
+    type = "Rule"
   } else if ((((RuleK.some(RuleCheck) || standaloneFinal) && subs.indexOf(html) == -1) || (typeQ == "filter" && subsn.some(function(row) {
       return /^[a-z][\w-]*\s*,/i.test(row.trim())
     })) || typeU == "rule" || Pdst === "filter") && typeU != "nodes" && !(allowNodeExtensions && extendedLines) && !(typeQ == "server" && (QuanXK.some(NodeCheck) || SurgeK.some(NodeCheck)))) {
@@ -2331,8 +2445,14 @@
     typec = jsonNodes ? "server-v2rayn-json" : "server-b64"
     type = allowNodeExtensions ? "Subs" : "wrong-field"
     if (type == "Subs") {
+      if (!jsonNodes) {
+        var sections = ReadProxyProfileSections(decodedSubscription)
+        if (sections) {
+          if ((rocketProfile = ReadShadowrocketProfile(sections))) return SelectShadowrocketProfile()
+          if ((loonProfile = ReadLoonProfile(decodedSubscription, sections))) return SelectLoonProfile()
+        }
+      }
+      content0 = jsonNodes ? VMessShareRecords(decodedSubscription) : decodedSubscription
-      if (!jsonNodes && (loonProfile = ReadLoonProfile(decodedSubscription))) return SelectLoonProfile()
-      content0 = jsonNodes ? VMessShareURLs(decodedSubscription) : decodedSubscription
     }
   } else if (typeU == "nodes" && typeQ == "server") {
     type = "Subs"
@@ -2348,51 +2468,96 @@
   return type
 }
 
+function NodeTagStart(row) {
+  var offset = row.search(/,\s*tag=/)
+  if (offset < 0) {
+    NodeSkip(row.split("=")[0].trim(), "缺少节点名字段", false, {
+      format: "QuanX 结果",
+      raw: row
+    })
+  }
+  return offset
+}
+
+function FinalizeNodes(content, sources, adjustments) {
+  var entries = []
+  var useIndex = para1.includes("node_index_prefix")
+  for (var rowIndex = 0; rowIndex < content.length; rowIndex++) {
+    var row = content[rowIndex]
+    var tagAt = NodeTagStart(row)
+    if (tagAt < 0) continue
+    var item = row.trimEnd()
-// 检查节点名字(重复以及空名)等QuanX 不允许的情形，以及多个空格等“不规范”方式
-function TagCheck_QX(content) {
-  var nodes = []
-  var names = new Set()
-  for (var row of content) {
-    var item = row.trim()
-    var tagAt = item.search(/,\s*tag=/)
-    if (tagAt < 0) {
-      NodeSkip(item.split("=")[0].trim(), "缺少节点名字段", false, {
-        format: "QuanX 结果",
-        raw: row
-      })
-      continue
-    }
     var nl = item.slice(tagAt + 1).trim()
     var name = nl.slice(nl.indexOf("=") + 1)
+    var head = item.slice(0, -nl.length).trimStart()
-    var head = item.slice(0, -nl.length)
     if (!name) {
       var extended = HY2LineKind(item) == "quanx" || MieruLineKind(item) == "quanx"
       var endpoint = item.split("=")[1].split(",")[0]
       var host = extended ? endpoint.replace(/:\d+$/, "") : endpoint.split(":")[0]
       name = (getnode_type(item, 3) + " | " + host).replace("shadowsocks", "ss")
-      item = head + "tag=" + name
       nodeCounts.unnamed++
     }
+    entries.push({
+      row,
+      head,
+      name,
+      source: sources?.[rowIndex]
+    })
+  }
+  if (Psort0 && Psort0 != "0") entries = QXSort(entries, Psort0, useIndex)
+
+  var nodes = [],
+    rules = []
+  var names = new Set()
+  var nextSuffix = new Map()
+  for (var entry of entries) {
+    let {
+      head,
+      name
+    } = entry
+    var source = entry.source
+    var indexToken = useIndex && /node_index_prefix(\d?)/.exec(entry.row)
+    if (indexToken) {
+      var style = /^[0-8]$/.test(indexToken[1]) ? indexToken[1] : "0"
+      var number = PatternN(String(nodes.length + 1), "", style)
+      head = head.replace(/node_index_prefix\d?/g, number)
+      name = name.replace(/node_index_prefix\d?/g, number)
+    }
+    if (Pcap) name = Capitalize(name, Pcap)
+    if (Pptn || Pnptn) name = PatternN(name, Pptn, Pnptn)
+    var key = name.trim()
+    var duplicate = names.has(key)
+    var next
+    if (duplicate) {
-    if (names.has(name)) {
       if (Pdel == 1) {
         nodeCounts.duplicates++
         continue
       }
       var base = name
+      next = nextSuffix.get(key) ?? 1
-      var index = 1
       do {
+        name = base + NoReplace(next++)
+      } while (names.has(name.trim()))
+    }
+    var finalRow = head + "tag=" + name
+    if (PcheckU) finalRow = Add_URL(finalRow)
+    if (PRelay) {
+      var rule = NodeRelayRule(finalRow, PRelay)
+      if (!rule) continue
+      rules.push(rule)
+    }
+    if (duplicate) {
+      nextSuffix.set(key, next)
-        name = base + NoReplace(index++)
-      } while (names.has(name))
-      item = head + "tag=" + name
       nodeCounts.renamed++
     }
+    names.add(name.trim())
+    nodes.push(finalRow)
+    if (source?.hy2TLSAdjustment) RecordNodeReason(adjustments, "hysteria2", source.hy2TLSAdjustment, true, source)
+  }
+  return {
+    nodes,
+    rules
-    names.add(name)
-    if (Pcap) item = Capitalize(item, Pcap)
-    if (Pptn || Pnptn) item = Pattern(item, Pptn, Pnptn)
-    if (PcheckU) item = Add_URL(item)
-    nodes.push(item)
   }
-  return nodes
 }
 
 // 为节点添加 server-check-url参数
@@ -2433,24 +2598,12 @@
 }
 
 
+// 大小写样式仅作用于节点名。
+function Capitalize(name, style) {
+  if (style == 1) return name.toUpperCase()
+  if (style == -1) return name.toLowerCase()
+  if (style == 0) return titleCase(name)
+  return name
-function Pattern(cnt, para, npara) {
-  if (para != "" || npara != "") {
-    cnt = cnt.split("tag=")[0] + "tag=" + PatternN(cnt.split("tag=")[1], para, npara)
-  }
-  return cnt
-}
-
-
-//大小写
-function Capitalize(cnt, para) {
-  if (para == 1) {
-    cnt = cnt.split("tag=")[0] + "tag=" + cnt.split("tag=")[1].toUpperCase()
-  } else if (para == -1) {
-    cnt = cnt.split("tag=")[0] + "tag=" + cnt.split("tag=")[1].toLowerCase()
-  } else if (para == 0) {
-    cnt = cnt.split("tag=")[0] + "tag=" + titleCase(cnt.split("tag=")[1])
-  }
-  return cnt
 }
 
 function titleCase(str) {
@@ -2478,35 +2631,21 @@
   }
 }
 
+function getnode_type(item, index, short = false) {
-function getnode_type(item, index) {
   var type = item.split("=", 1)[0].trim().toLowerCase()
   if (type == "shadowsocks" && item.includes("ssr-protocol")) type = "shadowsocksr"
+  var styles = short ? shortNodeTypeStyles[type] : nodeTypeStyles[type]
-  var styles = nodeTypeStyles[type]
   return styles && styles[/^[0-7]$/.test(index) ? index : 8]
 }
 
+// 先识别完整缩写占位符，再兼容原有 $type 和 $type0～$type8。
-// 按各自的编号替换类型占位符。
 function type_handle(item) {
+  return item.replace(/node_type_para_prefix(?:([0-8]?s|u)(?=node_(?:type_para|emoji_flag|tag|index)_prefix|[^a-zA-Z0-9]|$)|(\d?))/g, (token, short, index) => {
+    if (short) return getnode_type(item, short == "u" ? 7 : short.slice(0, -1), true) || token
+    return getnode_type(item, index) || token
+  })
-  return item.replace(/node_type_para_prefix(\d?)/g, (token, index) => getnode_type(item, index) || token)
-}
-
-// 节点序号占位符处理
-function index_handle(item) {
-  items = item.map(item => item.trim()).filter(Boolean)
-  let b = Array.from(new Array(items.length), (val, index) => index + 1);
-  //console.log(b[0])
-  for (var i = 0; i < items.length; i++) {
-    //$notify("rename"+i,Prname,items[i])
-    if (items[i].indexOf("node_index_prefix") != -1) { // 以免占位符被错误地replace
-      ind = items[i].split("node_index_prefix")[1][0]
-      ind = !/^(0|1|2|3|4|5|6|7|8)$/.test(ind) ? 0 : ind
-      items[i] = items[i].replace(/node_index_prefix(\d{0,1})/g, PatternN((i + 1).toString(), "", ind))
-    }
-  }
-  return items
 }
 
-
 // 操作emoji占位符
 function emoji_prefix_handle(item) {
   if (item.indexOf("node_emoji_flag_prefix") != -1) {
@@ -2546,30 +2685,20 @@
   return cnt0
 }
 
+function NodeRelayRule(node, policy) {
+  var endpoint = /^([a-z][\w-]*)\s*=\s*([^,\s]+):(\d+)\s*(?=,|$)/i.exec(node)
+  try {
+    if (!endpoint) NodeInvalid("代理链节点缺少有效服务器地址或端口")
+    var address = NodeHost(endpoint[2])
+    NodePort(endpoint[3])
+    if (address.startsWith("[")) return "ip6-cidr," + address.slice(1, -1) + "/128," + policy
+    if (IsIPv4(address)) return "ip-cidr," + address + "/32," + policy
+    return "host-suffix," + address + "," + policy
+  } catch (err) {
+    return NodeSkip(endpoint ? endpoint[1] : node.split("=")[0], err.nodeReason || "代理链节点地址无效", false, {
+      format: "QuanX 结果",
+      raw: node
+    })
-// 方便代理链的实现
-function ServerRelay(nodes, policy) {
-  var rules = []
-  var kept = []
-  for (var node of nodes) {
-    var endpoint = /^([a-z][\w-]*)\s*=\s*([^,\s]+):(\d+)\s*(?=,|$)/i.exec(node)
-    try {
-      if (!endpoint) NodeInvalid("代理链节点缺少有效服务器地址或端口")
-      var address = NodeHost(endpoint[2])
-      NodePort(endpoint[3])
-      if (address.startsWith("[")) rules.push("ip6-cidr," + address.slice(1, -1) + "/128," + policy)
-      else if (IsIPv4(address)) rules.push("ip-cidr," + address + "/32," + policy)
-      else rules.push("host-suffix," + address + "," + policy)
-      kept.push(node)
-    } catch (err) {
-      NodeSkip(endpoint ? endpoint[1] : node.split("=")[0], err.nodeReason || "代理链节点地址无效", false, {
-        format: "QuanX 结果",
-        raw: node
-      })
-    }
-  }
-  return {
-    rules: rules.join("\n"),
-    nodes: kept
   }
 }
 
@@ -3194,6 +3323,18 @@
   return /^("(?:\\.|[^"\\])+"|'(?:\\.|[^'\\])+'|\S+)[ \t]+-[ \t]+(reject(?:-[\w-]+)?)(?:\s+(?:#|;|\/\/).*)?\s*$/i.exec(row.trim())
 }
 
+function ShadowrocketRedirect(row) {
+  var match = /^("(?:\\.|[^"\\])+"|'(?:\\.|[^'\\])+'|\S+)[ \t]+(?:-[ \t]+(30[27])[ \t]+(\S+)|(\S+)[ \t]+(30[27]|header))(?:[ \t]+(?:#|;|\/\/).*)?$/i.exec(row.trim())
+  if (!match || /^[a-z][\w-]*,/i.test(match[1])) return
+  var target = match[3] || match[4]
+  if (!/^(?:https?:\/\/[^/?#\s]+|\$\d|\/[^/\s])/i.test(target)) return
+  return {
+    pattern: UnquoteRuleField(match[1]),
+    target,
+    action: (match[2] || match[5]).toLowerCase()
+  }
+}
+
 function IsLoonPlugin() {
   return /\.(?:lpx|plugin)(?:[?#]|$)/i.test(link0)
 }
@@ -3306,7 +3447,7 @@
     !/[ \t,]script-path[ \t]*=/i.test(row)
 }
 
+function SurgeResponseBody2QX(row, note, report, original) {
-function SurgeResponseBody2QX(row) {
   // Surge 以空白分隔替换对，行内注释从引号外的字段边界开始。
   var fields = []
   var token = /[ \t]+(?:"((?:\\.|[^"\\])*)"(?=[ \t]|$)|([^ \t]+))/gy
@@ -3329,11 +3470,96 @@
     var expression = pairs[i]
     // Surge 的正文锚点默认按行匹配。
     if (/[$^]/.test(expression)) expression = "(?m)" + expression
+    var converted = RuleNoteJoin(note, pattern + " url response-body " + expression + " response-body " + pairs[i + 1])
+    if (/^(?:\(\?[ims-]+\))*?(?:\^\$|\\A\\[zZ])$/.test(pairs[i])) {
+      report.changes.set(converted, {
+        rule: original,
+        critical: true,
+        reason: "已导入正文重写，Quantumult X 在响应正文为空时会跳过此规则"
+      })
+    }
+    rewrites.push(converted)
-    rewrites.push(pattern + " url response-body " + expression + " response-body " + pairs[i + 1])
   }
   return rewrites
 }
 
+function SurgeScriptOptions(text) {
+  var options = Object.create(null)
+  var field = /[ \t]*([a-z][\w-]*)[ \t]*=[ \t]*/iy
+  var separator = /,[ \t]*[a-z][\w-]*[ \t]*=/iy
+  for (var cursor = 0; cursor < text.length;) {
+    field.lastIndex = cursor
+    var match = field.exec(text)
+    if (!match) NodeInvalid("Surge 脚本参数无效")
+    var key = match[1].toLowerCase()
+    if (key in options) NodeInvalid("Surge 脚本参数重复")
+    var start = field.lastIndex
+    var quoted = /^("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*')(?=[ \t]*(?:,|$))/.exec(text.slice(start))
+    if (quoted) {
+      options[key] = quoted[1].slice(1, -1)
+      cursor = start + quoted[1].length
+      while (cursor < text.length && /[ \t]/.test(text[cursor])) cursor++
+    } else {
+      var inClass = false,
+        groups = 0
+      cursor = start
+      for (; cursor < text.length; cursor++) {
+        var char = text[cursor]
+        if (char == "," && !inClass && !groups) {
+          separator.lastIndex = cursor
+          if (separator.test(text)) break
+        }
+        if (key != "pattern") continue
+        if (char == "\\") cursor++
+        else if (inClass && char == "]") inClass = false
+        else if (!inClass && char == "[") inClass = true
+        else if (!inClass && char == "(") groups++
+        else if (!inClass && char == ")") groups--
+      }
+      if (groups || inClass) NodeInvalid("Surge 脚本的 URL 正则括号未闭合")
+      options[key] = text.slice(start, cursor).trim()
+    }
+    cursor++
+  }
+  return options
+}
+
+function SurgeHTTPScript(row, original, note, report) {
+  if (!/script-path[ \t]*=/i.test(row)) return
+  var named = /^[^=\r\n]+=[ \t]*(?=[a-z][\w-]*[ \t]*=)(.*)$/i.exec(row)
+  var legacy = /^(http-(?:request|response))[ \t]+("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|\S+)[ \t]+(.+)$/i.exec(row)
+  if (!legacy && (!named || !/(?:^|,)[ \t]*type[ \t]*=[ \t]*["']?http-(?:request|response)\b/i.test(named[1]))) return
+  try {
+    var options = SurgeScriptOptions(legacy ? legacy[3] : named[1])
+    var phase = /^(?:http-)(request|response)$/i.exec(legacy ? legacy[1] : options.type)?.[1].toLowerCase()
+    var pattern = (legacy ? legacy[2] : options.pattern ?? "").replace(/^(["'])(.*)\1$/, "$2")
+    var path = options["script-path"] ?? ""
+    if (!phase || !pattern || !path || /[\s\x00-\x1f\x7f]|^["']|["']$/.test(pattern) ||
+      /[\s\x00-\x1f\x7f<>"']/.test(path)) NodeInvalid("Surge 脚本缺少可用的 URL 正则或脚本地址")
+    if (!NodeBool(options.enabled ?? options.enable, true)) return []
+    var body = NodeBool(options["requires-body"], false)
+    var converted = RuleNoteJoin(note, pattern + " url script-" + phase + "-" + (body ? "body" : "header") + " " + path)
+    var changes = Object.keys(options).filter(key => !/^(?:type|pattern|script-path|requires-body|enable|enabled|tag)$/.test(key) &&
+      options[key] !== "" && (!(key == "max-size" || key == "binary-body-mode") || body) &&
+      (!/^(?:binary-body-mode|full-header-mode|debug)$/.test(key) || NodeBool(options[key], false)))
+    if (changes.length) {
+      report.changes.set(converted, {
+        rule: original,
+        critical: true,
+        reason: "已导入脚本规则，需核对运行设置 " + changes.sort().join("、") +
+          (changes.includes("binary-body-mode") ? "。二进制正文使用 bodyBytes" : "")
+      })
+    }
+    return [converted]
+  } catch (err) {
+    report.failures.push({
+      rule: original,
+      reason: err.nodeReason || "无法读取 Surge 脚本参数"
+    })
+    return []
+  }
+}
+
 function SCP2QX(subs, failures, raw) {
   var nrw = []
   var rw = ""
@@ -3344,9 +3570,7 @@
   for (var i = 0; i < subs.length; i++) {
     try {
       //$notify(i,"",subs[i])
-      var SC = ["type=", ".js", "pattern=", "script-path="]
       var NoteK = ["//", "#", ";"]; //排除注释项
-      const sccheck = (item) => subs[i].indexOf(item) != -1
       const notecheck = (item) => subs[i].indexOf(item) == 0
       const RewriteCheck = (item) => subs[i].indexOf(item) != -1; // quanx 重写判定
       if (!NoteK.some(notecheck) && !RewriteK.some(RewriteCheck)) {
@@ -3355,43 +3579,6 @@
           if (rw != "") {
             nrw.push(rw)
           }
-        } else if (SC.every(sccheck)) { // surge js 新格式
-          //部分正则中含有,的问题
-          ptn = subs[i].replace(/\s/gi, "").split("pattern=")[1].split(/\,[a-zA-Z]/)[0]
-          js = subs[i].replace(/\s/gi, "").split("script-path=")[1].split(",")[0]
-          type = subs[i].replace(/\s/gi, "").split("type=")[1].split(",")[0].trim()
-          subsi = subs[i].replace(/ /g, "").replace(/\=true/g, "=1")
-          if (type == "http-response" && subsi.indexOf("requires-body=1") != -1) {
-            type = "script-response-body "
-          } else if (type == "http-response" && subsi.indexOf("requires-body=1") == -1) {
-            type = "script-response-header "
-          } else if (type == "http-request" && subsi.indexOf("requires-body=1") != -1) {
-            type = "script-request-body "
-          } else if (type == "http-request" && subsi.indexOf("requires-body=1") == -1) {
-            type = "script-request-header "
-          } else {
-            type = ""
-          }
-          if (type != "") {
-            rw = ptn + " url " + type + js
-            nrw.push(rw)
-          }
-        } else if (/\d\s30(7|2)$/.test(subs[i])) { //rewrite 302&307 复写(Surge)
-          //tpe = subs[i].indexOf(" 302") != -1? "302":"307"
-          //$notify("307/2",subs[i])
-          rw = subs[i].split(" ")[0] + " url " + subs[i].split(" ")[2] + " " + subs[i].split(" ")[1].trim()
-          //if(rw.indexOf("307")!=-1) {$notify("XX",subs[i],rw.split(" "))}
-          nrw.push(rw)
-        } else if (/\d\s\-\s30(2|7)\s/.test(subs[i])) { //rewrite 302&307 复写(Shadowrocket)
-          //xx - 302 $1$2$3
-          rw = subs[i].replace(" - ", " url ")
-          nrw.push(rw)
-        } else if (subs[i].split(" ")[2] == "header") { // rewrite header 类型
-          var pget = subs[i].split(" ")[0].split(".com")[1]
-          var pgetn = subs[i].split(" ")[1].split(".com")[1]
-          rw = subs[i].split(" ")[0] + " url 302 " + subs[i].split(" ")[1]
-          //rw = subs[i].split(" ")[0] + " url request-header ^GET " + pget +"(.+\\r\\n)Host:.+(\\r\\n) request-header GET " + pgetn + "$1Host: " + subs[i].split(" ")[1].split("://")[1].split(".com")[0] + ".com$2"
-          nrw.push(rw)
         } else if (subs[i].split(" ")[1] == "header-replace") { // rewrite header-replace 类型
           var pget = subs[i].split("header-replace")[1].split(":")[0].trim()
           var pgetn = subs[i].split("header-replace")[1].trim()
@@ -3403,26 +3590,6 @@
         } else if (subs[i].split(" ").length == 2 && (/\s(reject)$/.test(subs[i]) || /\s(reject\-)/.test(subs[i]))) { // loon 类型？ http://xxx/yyy reject
           rw = subs[i].replace(" reject", " url reject")
           nrw.push(rw)
-        } else if (subs[i].indexOf("script-path") != -1) { //surge js 旧写法
-          type = subs[i].replace(/\s+/g, " ").split(" ")[0]
-          js = subs[i].split("script-path")[1].split("=")[1].split(",")[0]
-          ptn = subs[i].replace(/\s+/g, " ").split(" ")[1]
-          subsi = subs[i].replace(/ /g, "").replace(/\=true/g, "=1")
-          if (type == "http-response" && subsi.indexOf("requires-body=1") != -1) {
-            type = "script-response-body "
-          } else if (type == "http-response" && subsi.indexOf("requires-body=1") == -1) {
-            type = "script-response-header "
-          } else if (type == "http-request" && subsi.indexOf("requires-body=1") != -1) {
-            type = "script-request-body "
-          } else if (type == "http-request" && subsi.indexOf("requires-body=1") == -1) {
-            type = "script-request-header "
-          } else {
-            type = ""
-          }
-          if (type != "") {
-            rw = ptn + " url " + type + js
-            nrw.push(rw)
-          }
         }
       } else if (RewriteK.some(RewriteCheck)) {
         nrw.push(subs[i])
@@ -3583,6 +3750,10 @@
   } //无参数
 }
 
+function IsV2rayNRuleGroup(item) {
+  return typeof item.enabled == "boolean" || typeof item.remarks == "string" || "ruleType" in item
+}
+
 function ReadV2rayNRules(body) {
   body = body.replace(/^(?:(?:#|;|\/\/)[^\n]*\n\s*)+/, "")
   // outboundTag 或与域名/IP 一起出现的 v2rayN 组字段区分于普通 JSON 数组。
@@ -3593,8 +3764,7 @@
   try {
     var rules = JSON.parse(body)
     if (Array.isArray(rules) && rules.some(item => item && typeof item == "object" &&
+        ("outboundTag" in item || (("domain" in item || "ip" in item) && IsV2rayNRuleGroup(item))))) return rules
-        ("outboundTag" in item || (("domain" in item || "ip" in item) &&
-          ("enabled" in item || "ruleType" in item || "remarks" in item))))) return rules
   } catch (err) {
     if (/^\[\s*\{/.test(body)) return null
   }
@@ -3643,6 +3813,14 @@
       skip(item, "v2rayN 域名、IP 和进程字段须为数组")
       continue
     }
+    if (!IsV2rayNRuleGroup(item) && ["domain", "ip", "process"].filter(key => item[key]?.length).length > 1) {
+      report.failures.push({
+        rule: JSON.stringify(item),
+        critical: true,
+        reason: "路由规则含多种匹配条件，缺少能确认 v2rayN 分组语义的字段"
+      })
+      continue
+    }
 
     // v2rayN 依次把 domain、ip、process 展开为独立的路由规则。
     for (var value of item.domain ?? []) {
@@ -3712,6 +3890,44 @@
   return CarryRuleChanges(nlist, converted, report)
 }
 
+function IsShadowrocketRuleSet(row) {
+  return /^rule-set[ \t]*,/i.test(RuleNoteBody(row.trim()))
+}
+
+function ShadowrocketRuleSets(rows, report) {
+  var refs = rows.filter(IsShadowrocketRuleSet)
+  if (!refs.length) return rows
+  var local = rows.filter(row => !IsShadowrocketRuleSet(row))
+  var reason = local.some(row => !IsRuleMetadata(row)) ? "RULE-SET 与本地规则混排，需按原顺序手动添加" :
+    (Pin0 || Pout0 || Preg || Pregout || Preplace.length || Ppolicyset.length || Pfcr || Pvia) ?
+    "RULE-SET 含需逐条应用的资源参数，请手动添加" : ""
+  if (!reason) {
+    var urls = new Set()
+    var entries = []
+    for (var row of refs) {
+      var fields = SplitRuleFields(RuleNoteBody(row.trim()))
+      var url = fields && fields.length == 3 ? UnquoteRuleField(fields[1]) : ""
+      var policy = fields && fields.length == 3 ? Ppolicy || UnquoteRuleField(fields[2]) : ""
+      var entry = ResourceRemoteEntry(url, "规则集-" + (entries.length + 1))
+      if (!entry || !policy || !ValidPolicy(policy) || /["'\\]/.test(policy) || urls.has(url)) {
+        reason = "RULE-SET 地址或策略无法安全保留，或引用重复，请按原顺序手动添加"
+        break
+      }
+      urls.add(url)
+      entries.push(entry + ", force-policy=" + policy)
+    }
+    if (!reason) report.ruleSets = entries
+  }
+  if (reason) {
+    for (var ref of refs) report.failures.push({
+      rule: ref,
+      reason,
+      critical: true
+    })
+  }
+  return local
+}
+
 // 同策略的域名 OR 可按原顺序展开。遇到附加条件时保留原规则交给现有拒转逻辑。
 function LoonDomainOR(row) {
   var parts = RuleNoteSplit(row.trim())
@@ -3949,8 +4165,9 @@
 
 
 //混合订阅类型，用于未整体进行 base64 encode 以及已经 decode 后的类型
+function Subs2QX(subs, Pudp, Ptfo, Pcert0, PTls13, sources = [], normalized = false) {
+  var structured = Array.isArray(subs)
+  var list0 = structured ? subs : subs.split("\n")
-function Subs2QX(subs, Pudp, Ptfo, Pcert0, PTls13, sources = []) {
-  var list0 = subs.split("\n");
   var QuanXK = ["shadowsocks=", "trojan=", "vmess=", "http=", "socks5=", "vless=", "anytls="];
   var SurgeK = ["=ss,", "=vmess,", "=trojan,", "=http,", "=https,", "=custom,", "=socks5", "=socks5-tls", "=anytls", "=wireguard,", "=tuic,"];
   var QXlist = [];
@@ -3958,71 +4175,67 @@
   var decoded = typec == "server-b64"
   for (var i = 0; i < list0.length; i++) {
     var node = ""
+    var record = structured ? list0[i] : null
+    var raw = record ? sources[i].raw : list0[i].replace(/\r$/, "")
-    var raw = list0[i].replace(/\r$/, "")
     if (decoded && !ExtendedNodeLine(raw)) {
       list0[i] = list0[i].replace(/&gt;/g, ">").replace(/&lt;/g, "<")
     }
+    var row = record ? "" : list0[i].trim()
+    if (!record && (row.length <= 3 || /^[;\/#\[]/.test(row))) continue
-    var row = list0[i].trim()
-    if (row.length <= 3 || /^[;\/#\[]/.test(row)) continue
     var uri = /^([a-z][\w+.-]*):\/\//i.exec(row)
     var hy2Kind = HY2LineKind(row)
+    var rocket = !uri && typec == "server-shadowrocket" && ShadowrocketProxyKind(row)
+    var loon = !uri && !rocket && IsLoonNode(row, typec == "server-loon")
+    var format = uri ? "URI" : convertedFormat || (rocket ? "Shadowrocket" : loon ? "Loon" : hy2Kind == "surge" ? "Surge" : "QuanX")
-    var loon = !uri && IsLoonNode(row, typec == "server-loon")
-    var format = uri ? "URI" : convertedFormat || (loon ? "Loon" : hy2Kind == "surge" ? "Surge" : "QuanX")
     var source = sources[i] || {
       format,
       raw
     }
     if (hy2Kind) {
+      node = LoonProfileEndpoint(HY2Convert(hy2Kind, list0[i], source), source)
-      node = HY2Convert(hy2Kind, list0[i], source)
       if (node) {
+        if (!PRelay && source.hy2TLSAdjustment) hy2TLSAdjustments[QXlist.length] = source
         QXlist.push(node)
-        if (source.hy2TLSAdjustment) {
-          var adjustedSources = hy2TLSAdjustments.get(node) || []
-          adjustedSources.push(source)
-          hy2TLSAdjustments.set(node, adjustedSources)
-        }
       }
       continue
     }
     var mieruKind = MieruLineKind(row)
     if (mieruKind) {
+      node = LoonProfileEndpoint(MieruConvert(mieruKind, list0[i], source), source)
-      node = MieruConvert(mieruKind, list0[i], source)
       if (node) QXlist.push(Palpn ? ALPN_Handle(node, Palpn) : node)
       continue
     }
+    if (record || list0[i].indexOf(" url ") == -1) {
+      var type = record ? "vmess" : list0[i].split("://")[0].trim()
+      var sourceType = record ? "vmess" : uri ? uri[1] : (list0[i].match(/^[^=]+=\s*([a-z][\w-]*)\s*,/i) || [])[1] || list0[i].split("=")[0].trim()
-    if (list0[i].indexOf(" url ") == -1) {
-      var type = list0[i].split("://")[0].trim()
-      var sourceType = uri ? uri[1] : (list0[i].match(/^[^=]+=\s*([a-z][\w-]*)\s*,/i) || [])[1] || list0[i].split("=")[0].trim()
       var skippedBefore = PNS
+      var listi = record ? "" : list0[i].replace(/ /g, "")
+      var tag0 = !record && list0[i].indexOf("tag=") != -1 ? list0[i].split(/\&*(emoji|udp|tfo|cert|rename|replace)\=/)[0].split("tag=")[1] : ""
-      var listi = list0[i].replace(/ /g, "")
-      var tag0 = list0[i].indexOf("tag=") != -1 ? list0[i].split(/\&*(emoji|udp|tfo|cert|rename|replace)\=/)[0].split("tag=")[1] : ""
       list0[i] = (type == "ssr") ? list0[i].split(/#|,|，/)[0] : list0[i] // 2023-04-18 remove type == "vmess" ||
       const NodeCheck = (item) => listi.toLowerCase().indexOf(item) != -1;
       const NodeCheck1 = (item) => listi.toLowerCase().indexOf(item) == 0;
       try {
+        if (record) {
+          node = V2QX(record, Ptfo, Pcert0, PTls13, source)
+        } else if (rocket) {
+          node = ShadowrocketProxyLine(row, rocket, source)
+        } else if (loon) {
-        if (loon) {
           node = Loon2QX(row, source)
           if (node && PTls13 == 1) node = QX_TLS(node, Pcert0, PTls13)
+        } else if (type == "vmess") {
+          var share = ReadShareURI(row)
+          var payload = share.address.trim()
+          if (share.encoded && /^\{/.test(payload)) {
+            node = V2QX(JSON.parse(payload.replace(/&gt;/g, ">").replace(/&lt;/g, "<")), Ptfo, Pcert0, PTls13, source)
+          } else if (share.encoded && payload.includes("over-tls=") && /^[^=]+=[^,]+,/.test(payload)) {
+            node = VQ2QX(row, Pudp, Ptfo, Pcert0, PTls13)
+          } else if (payload.includes("@")) {
+            node = ShadowrocketShareNode(type, row, share, source)
-        } else if (type == "vmess" && (list0[i].indexOf("remark=") == -1 && list0[i].indexOf("remarks=") == -1) && !/(obfs|alterId|type|\@)\=/.test(list0[i])) {
-          var bnode = Base64.decode(list0[i].split("vmess://")[1])
-          if (/^\s*\{/.test(bnode) || bnode.indexOf("over-tls=") == -1) { //v2rayN
-            node = V2QX(list0[i], Pudp, Ptfo, Pcert0, PTls13, source)
-          } else { //quantumult 类型
-            node = VQ2QX(list0[i], Pudp, Ptfo, Pcert0, PTls13)
           }
+          if (node && tag0) node = URI_TAG(node, tag0)
+        } else if (type == "socks" || type == "ssocks") {
+          node = ShadowrocketShareNode(type, row, ReadShareURI(row), source)
+          if (node && tag0) node = URI_TAG(node, tag0)
-          node = tag0 != "" ? URI_TAG(node, tag0) : node
-        } else if (type == "vmess" && (list0[i].indexOf("remark=") != -1 || list0[i].indexOf("remarks=") != -1 || /(obfs|alterId|type|\@)\=/.test(list0[i]))) { //shadowrocket 类型
-          node = VR2QX(list0[i], Pudp, Ptfo, Pcert0, PTls13, source)
-          node = tag0 != "" ? URI_TAG(node, tag0) : node
-        } else if (type == "socks" && list0[i].indexOf("remarks=") != -1) { //shadowrocket socks5 类型
-          node = S5R2QX(list0[i])
-          node = tag0 != "" ? URI_TAG(node, tag0) : node
-        } else if (type == "ssocks" && list0[i].indexOf("remarks=") != -1) { //shadowrocket socks5-tls 类型
-          node = S5R2QX(list0[i], tlsp = "over-tls")
-          node = tag0 != "" ? URI_TAG(node, tag0) : node
-        } else if (type == "socks" && list0[i].indexOf("remarks=") == -1) { // socks URI 2026-05-25
-          node = Socks2QX(list0[i])
-          node = tag0 != "" ? URI_TAG(node, tag0) : node
         } else if (type == "ssr") {
           node = SSR2QX(list0[i], Pudp, Ptfo)
           node = tag0 != "" ? URI_TAG(node, tag0) : node
@@ -4032,8 +4245,9 @@
         } else if (type == "ssd") {
           node = SSD2QX(list0[i], Pudp, Ptfo)
         } else if (type == "trojan") {
+          node = row.split(/[?#]/, 1)[0].includes("@") ? TJ2QX(list0[i], Pudp, Ptfo, Pcert0, PTls13) :
+            ShadowrocketShareNode(type, row, ReadShareURI(row), source)
+          if (node && tag0) node = URI_TAG(node, tag0)
-          node = TJ2QX(list0[i], Pudp, Ptfo, Pcert0, PTls13)
-          node = tag0 != "" ? URI_TAG(node, tag0) : node
         } else if (type == "https" || type == "http") {
           var proxy = HttpProxyParts(row)
           if (!proxy) {
@@ -4055,7 +4269,7 @@
             node = Anytls2QX(list0[i], Pcert0)
           }
         } else if (QuanXK.some(NodeCheck1)) { // QuanX type 
+          var native = normalized ? row : isQuanX(list0[i], source)[0]
-          var native = isQuanX(list0[i], source)[0]
           if (native) node = QX_TLS(native, Pcert0, PTls13, source.format == "QuanX")
         } else if (SurgeK.some(NodeCheck)) { // Surge type, 第2为端口号
           if (!uri) source.format = "Surge"
@@ -4090,7 +4304,8 @@
           candidate = TLS_Check(candidate)
           if (Pudp != 0) candidate = XUDP(candidate, Pudp)
           if (Ptfo != 0) candidate = XTFO(candidate, Ptfo)
+          candidate = LoonProfileEndpoint(candidate, source)
+          if (candidate) QXlist.push(candidate)
-          QXlist.push(candidate)
         } catch (err) {
           NodeSkip(sourceType, err.nodeReason || "无法处理节点参数", !!err.nodeReason, source)
         }
@@ -4283,134 +4498,213 @@
 }
 
 
+function ReadShareURI(row) {
+  var parts = /^[a-z][\w+.-]*:\/\/([^?#\r\n]+)(?:\?([^#\r\n]*))?(?:#([^\r\n]*))?$/i.exec(row)
+  if (!parts) NodeInvalid("节点分享链接格式无效")
+  var encoded = !parts[1].includes("@") && !/:\d+\/?$/.test(parts[1])
+  var address = encoded ? Base64.decode(parts[1], true).replace(/\u0000+$/, "") : parts[1]
+  return {
+    address,
+    encoded,
+    query: parts[2],
+    fragment: parts[3]
-//Shadowrocket 格式的 vmess URI 转换
-function VR2QX(subs, Pudp, Ptfo, Pcert0, PTls13, source) {
-  var server = String(Base64.decode(subs.replace("vmess://", "").split("?remark")[0].split("&remark")[0].split("?")[0]).trim()).split("\u0000")[0]
-  if (server.indexOf("@") == -1 && subs.indexOf("@") != -1) {
-    server = subs.replace("vmess://", "").split("?")[0]
-  }
-  var node = ""
-  var ip = "vmess=" + server.split("@")[1] + ", " + "method=aes-128-gcm, "
-  var pwd = server.split("@")[0].split(":")[1] ? "password=" + server.split("@")[0].split(":")[1] + ", " : "password=" + server.split("@")[0] + ", "
-  if (subs.indexOf("#") == -1) {
-    tag = /remarks*=/.test(subs) ? "tag=" + decodeURIComponent(subs.split(/remarks*=/)[1].split("&")[0]) : "tag=" + server.split("@")[1] //部分无节点名的情况
-  } else {
-    tag = "tag=" + subs.split("#")[1]
-  }
-  var tfo = subs.indexOf("tfo=1") != -1 ? "fast-open=true, " : "fast-open=false, "
-  var udp = Pudp == 1 ? "udp-relay=false, " : "udp-relay=false, ";
-  node = ip + pwd + tfo + udp
-  var obfs = subs.indexOf("obfs=") != -1 ? subs.split("obfs=")[1].split("&")[0].trim() : "none"
-  if (obfs == "none") { //
-    obfs = subs.indexOf("tls=1") != -1 ? "obfs=over-tls, " : "" //over-tls
-  } else if (obfs == "websocket" || obfs == "http") {
-    obfs = obfs == "http" ? "obfs=http, " : "obfs=ws, " // http 类型
-    obfs = subs.indexOf("tls=1") != -1 ? "obfs=wss, " : obfs //ws,wss 类型
-    var ouri = subs.indexOf("&path=") != -1 ? decodeURIComponent(subs.split("&path=")[1].split("&")[0]) : "/" //ws,wss 类型
-    obfs = obfs + "obfs-uri=" + ouri + ", "
-    var host = subs.indexOf("&obfsParam=") != -1 ? decodeURIComponent(subs.split("&obfsParam=")[1].split("&")[0].split("\n")[0]).split("\n")[0].trim() : ""
-    if (host.indexOf("\"Host\"") != -1 && host.indexOf("{") != -1) {
-      host = JSON.parse(host)["Host"]
-    }
-    host = host != "{}" && host ? "obfs-host=" + host + ", " : ""
-    obfs = obfs + host
-    // Shadowrocket VMess 传输修复说明 ⟦2026-08-09 08:42:50 +08⟧
-    // Quantumult X 不支持 mKCP/DTLS 等传输；统一提示并忽略未支持类型，避免生成 mkcptag 等无效字段。
-  } else {
-    return NodeTransportSkip("vmess", obfs, source)
-  }
-  if (obfs.indexOf("obfs=over-tls") != -1 || obfs.indexOf("obfs=wss") != -1) {
-    var cert = TLSCertParam(Pcert0, TLSFromURI(subs) || "true") + ", "
-    var tls13 = PTls13 == 1 ? "tls13=true, " : ""
-    obfs = obfs + cert + tls13
-  }
-  caead = "aead=false, "
-  if (subs.indexOf("alterId=") != -1) {
-    caead = Number(subs.split("alterId=")[1].split("&")[0]) != 0 ? "aead=false, " : ""
-  }
-  node = node + obfs + caead + tag
-  //$notify(node)
-  return node
-}
-
-//Shadowrocket 格式的 socks URI 转换
-function S5R2QX(cnt, tlsp = "false") {
-  var listh = Base64.decode(cnt.split("socks://")[1].split("#")[0].split("?")[0])
-  server = cnt.indexOf("#") != -1 ? listh + "#" + cnt.split("?")[1] : listh + "?" + cnt.split("?")[1]
-  var nss = []
-  if (server != "") {
-    var ipport = "socks5=" + server.split("@")[1].split("#")[0].split("/")[0];
-    var uname = "username=" + server.split(":")[0];
-    var pwd = "password=" + server.split("@")[0].split(":")[1];
-    var tag = "tag=" + decodeURIComponent(server.split("remarks=")[1].split("&")[0]);
-    var tls = tlsp == "false" ? "" : "over-tls=true"
-    var cert = TLSCertParam(Pcert0, TLSFromURI(cnt));
-    cert = tls == "" ? "" : cert
-    var tfo = Ptfo0 == 1 ? "fast-open=true" : "fast-open=false";
-    nss.push(ipport, uname, pwd, tls, cert, tfo, tag)
   }
-  var QX = nss.filter(Boolean).join(",");
-  return QX
 }
 
+function ShadowrocketShareNode(protocol, row, share, source) {
+  var socks = protocol == "socks" || protocol == "ssocks"
+  var {
+    address,
+    encoded
+  } = share
+  var at = address.lastIndexOf("@")
+  var endpoint = /^(\[[^\]]+\]|[^:/@\s]+):(\d+)\/?$/.exec(address.slice(at + 1))
+  if (!endpoint || at < 0 && !socks) NodeInvalid("分享链接缺少有效的服务器、端口或认证")
+  var userinfo = at < 0 ? "" : address.slice(0, at)
+  var separator = protocol == "trojan" && !/^(?:none|auto):/i.test(userinfo) ? -1 : userinfo.indexOf(":")
+  var user = separator < 0 ? "" : userinfo.slice(0, separator)
+  var secret = userinfo.slice(separator + 1)
+  if (!encoded) {
+    user = decodeURIComponent(user)
+    secret = decodeURIComponent(secret)
+  }
+  var options = NodeQuery(share.query, false)
+  var name = decodeURIComponent(share.fragment || "") || options.remarks || options.remark ||
+    (socks ? endpoint[1] : (protocol == "vless" ? " [vless]" : "") + endpoint[1] + ":" + endpoint[2])
+  return ShadowrocketNode({
+    protocol,
+    host: NodeHost(endpoint[1]),
+    port: NodePort(endpoint[2]),
+    name,
+    user,
+    secret,
+    options,
+    uri: row
+  }, source)
+}
+
+function ShadowrocketProxyKind(row) {
+  var match = /^(?![#;\/\[])[^=\r\n]+\s*=\s*(vmess|vless)\s*,[^,\r\n]+,[ \t]*\d+[ \t]*,/i.exec(row.trim())
+  return match && /,[ \t]*password[ \t]*=/i.test(row) && !/,[ \t]*username[ \t]*=/i.test(row) ? match[1].toLowerCase() : ""
+}
+
+function ShadowrocketProxyLine(row, protocol, source) {
+  if (protocol == "vless" && version < 821) return NodeSkip(protocol, "需要 Quantumult X build 821+", true, source)
+  var equal = row.indexOf("=")
+  var [, host, port, ...fields] = SplitLoonFields(row.slice(equal + 1), "Shadowrocket")
+  var options = ReadLoonOptions(fields, "Shadowrocket")
+  options.obfsparam ??= options["obfs-host"]
+  options.tls ??= options["over-tls"]
+  var verification = TLSFromSkipVerify(options.insecure ?? options.allowinsecure ?? options["skip-cert-verify"],
+    options.vcn ?? options["server-cert-verify-name"])
+  return ShadowrocketNode({
+    protocol,
+    host: NodeHost(host),
+    port: NodePort(port),
+    name: row.slice(0, equal).trim(),
+    user: options.method ?? "",
+    secret: options.password ?? "",
+    options,
+    verification
+  }, source)
-// socks URI  转换 2026-05-25, 无remarks命名部分
-function Socks2QX(cnt, tlsp = "false") {
-  var listh = Base64.decode(cnt.split("socks://")[1].split("#")[0].split("?")[0])
-  server = cnt.indexOf("#") != -1 ? listh + "#" + cnt.split("?")[1] : listh + "?" + cnt.split("?")[1]
-  var nss = []
-  if (server != "") {
-    var ipport = "socks5=" + server.split("@")[1].split("#")[0].split("/")[0];
-    var uname = "username=" + server.split(":")[0];
-    var pwd = "password=" + server.split("@")[0].split(":")[1];
-    name = server.indexOf("#") != -1 ? server.split("#")[1] : ipport.split("=")[1].split(":")[0]
-    var tag = "tag=" + decodeURIComponent(name.split("&")[0]);
-    var tls = tlsp == "false" ? "" : "over-tls=true"
-    var cert = TLSCertParam(Pcert0, TLSFromURI(cnt));
-    cert = tls == "" ? "" : cert
-    var tfo = Ptfo0 == 1 ? "fast-open=true" : "fast-open=false";
-    nss.push(ipport, uname, pwd, tls, cert, tfo, tag)
-  }
-  var QX = nss.filter(Boolean).join(",");
-  return QX
 }
 
+function ShadowrocketNode(node, source) {
+  var {
+    protocol,
+    host,
+    port,
+    name,
+    user,
+    secret,
+    options
+  } = node
+  var socks = protocol == "socks" || protocol == "ssocks"
+  if (/[\x00-\x1f\x7f\u0085\u2028\u2029]/.test(name) || [user, secret].some(value => value && (!LegacyNodeValue(value) || /tag\s*=/i.test(value)))) {
+    NodeInvalid("分享节点名称或认证字段无法安全表示")
+  }
+  var requiredTLS = protocol == "ssocks" || protocol == "trojan"
+  var security = (options.security || "").toLowerCase()
+  if (security && !/^(?:none|tls|reality)$/.test(security)) NodeInvalid("分享节点的安全层无法等价转换")
+  var tls = NodeBool(options.tls, requiredTLS || security == "tls" || security == "reality" || !!options.pbk)
+  if (requiredTLS && !tls) NodeInvalid("节点协议与关闭 TLS 的参数冲突")
+  var sni = tls ? TLSHostValue(options.peer || options.sni) : ""
+  if (sni.toLowerCase() == "off") NodeInvalid("当前目标格式无法保留禁用 SNI 的设置")
+  var fields = [(socks ? "socks5" : protocol) + "=" + host + ":" + port]
+  var reality
+  if (socks) {
+    if (secret && !user || user && !secret) NodeInvalid("SOCKS 认证字段不完整")
+    if (user) fields.push("username=" + user, "password=" + secret)
+    if (tls) fields.push("over-tls=true")
+    if (sni) fields.push("tls-host=" + sni)
+  } else {
+    if (!secret || !LegacyNodeValue(secret)) NodeInvalid("分享节点缺少认证字段")
+    if (protocol == "vmess") {
+      var cipher = user.toLowerCase()
+      if (!cipher || cipher == "auto") cipher = "aes-128-gcm"
+      if (!["none", "aes-128-gcm", "chacha20-poly1305", "chacha20-ietf-poly1305"].includes(cipher)) {
+        NodeInvalid("VMess 加密方式无法等价转换")
+      }
+      fields.push("method=" + cipher)
+      var aid = options.alterid ?? options.aid
+      if (aid !== undefined && !/^\d+$/.test(aid)) NodeInvalid("VMess Alter ID 无效")
+      if (aid === undefined || Number(aid) !== 0) fields.push("aead=false")
+    } else if (protocol == "vless") {
+      if (user && !/^(?:none|auto)$/i.test(user)) NodeInvalid("VLESS 加密方式无法等价转换")
+      fields.push("method=none")
-//V2RayN uri 转换成 QUANX 格式
-function V2QX(subs, Pudp, Ptfo, Pcert0, PTls13, source) {
-  //console.log("v2 type",subs)
-  var cert = Pcert0
-  var tls13 = PTls13
-  var server = String(Base64.decode(subs.replace("vmess://", "")).trim()).split("\u0000")[0];
-  var nss = [];
-  var QX = "";
-  if (server != "") {
-    ss = JSON.parse(server);
-    ip = "vmess=" + ss.add + ":" + ss.port;
-    pwd = "password=" + ss.id;
-    var cipher = ss.scy ?? ""
-    if (cipher === "" || cipher === "auto") cipher = "aes-128-gcm"
-    if (!["none", "aes-128-gcm", "chacha20-poly1305", "chacha20-ietf-poly1305"].includes(cipher)) {
-      NodeInvalid("v2rayN VMess 加密方式无法等价转换")
-    }
-    mtd = "method=" + cipher
-    try {
-      tag = "tag=" + decodeURIComponent(ss.ps);
-    } catch (e) {
-      tag = "tag=" + ss.ps;
-    }
-    udp = Pudp == 1 ? "udp-relay=false" : "udp-relay=false";
-    tfo = Ptfo == 1 ? "fast-open=true" : "fast-open=false";
-    obfs = Fobfs(ss, cert, tls13);
-    caead = ss.aid && ss.aid != "0" ? "aead=false" : "aead=true"; //aead 选项
-    if (obfs == "" || obfs == undefined) {
-      nss.push(ip, mtd, pwd, tfo, udp, caead, tag)
-    } else if (obfs != "NOT-SUPPORTTED") {
-      nss.push(ip, mtd, pwd, obfs, tfo, udp, caead, tag);
-    } else if (obfs == "NOT-SUPPORTTED") {
-      return NodeTransportSkip("vmess", ss.net, source)
     }
+    fields.push("password=" + secret)
+    var network = (options.obfs || options.network || options.type || "tcp").toLowerCase()
+    var ws = network == "websocket" || network == "ws"
+    var http = network == "http"
+    if (!ws && !http && !/^(?:tcp|raw|none)$/.test(network) || http && (tls || protocol == "trojan")) {
+      return NodeTransportSkip(protocol, network, source)
+    }
+    var wsHost = options.obfsparam || options.wshost || options.host
+    if (wsHost && wsHost.startsWith("{")) {
+      var headers = JSON.parse(wsHost)
+      if (!headers || Object.keys(headers).some(key => key.toLowerCase() != "host")) {
+        NodeInvalid("无法等价保留 WebSocket 的附加请求头")
+      }
+      wsHost = headers.Host ?? headers.host
+    }
+    if (options.pbk !== undefined || options.sid !== undefined || security == "reality") {
+      reality = ClashReality({
+        type: protocol,
+        tls,
+        server: host,
+        servername: sni,
+        sni,
+        network: ws ? "ws" : "tcp",
+        "reality-opts": {
+          "public-key": options.pbk,
+          "short-id": options.sid
+        }
+      }, "Shadowrocket", wsHost)
+      sni = reality.sni
+      fields.push(reality.fields)
+    }
+    if (protocol == "vless") {
+      if (options.flow && options.flow != "xtls-rprx-vision" ||
+        options.xtls && !/^[02]$/.test(options.xtls)) NodeInvalid("VLESS 流控模式无法等价转换")
+      if (options.flow || options.xtls == "2") fields.push("vless-flow=xtls-rprx-vision")
+    }
+    if (ws || http) {
+      fields.push("obfs=" + (http ? "http" : tls ? "wss" : "ws"))
+      var obfsHost = tls ? TLSWebSocketHost(sni, wsHost) : TLSHostValue(wsHost)
+      if (obfsHost) fields.push("obfs-host=" + obfsHost)
+      var path = options.path || options.wspath || options["obfs-uri"] || "/"
+      fields.push(SharePathField(path))
+    } else if (tls) {
+      var trojan = protocol == "trojan"
+      fields.push(trojan ? "over-tls=true" : "obfs=over-tls")
+      var tlsHost = sni || TLSHostValue(wsHost)
+      if (tlsHost) fields.push((trojan ? "tls-host=" : "obfs-host=") + tlsHost)
+    }
+    fields.push("udp-relay=" + (protocol != "vmess" && NodeBool(options.udp, false)))
+  }
+  if (tls && !reality) {
+    fields.push(TLSCertParam(Pcert0, node.uri ? TLSFromURI(node.uri) : node.verification))
+    if (PTls13 == 1) fields.push("tls13=true")
+  }
+  fields.push("fast-open=" + NodeBool(options.tfo, false), "tag=" + name)
+  return fields.join(", ")
+}
+
+function SharePathField(path) {
+  if (typeof path != "string" || !LegacyNodeValue(path) || /\s|tag\s*=/i.test(path)) {
+    NodeInvalid("WebSocket 或 HTTP 路径无法安全表示")
+  }
+  return "obfs-uri=" + (path.startsWith("/") ? path : "/" + path)
+}
+
+// v2rayN JSON 与 URI 使用同一个节点转换。
+function V2QX(record, Ptfo, Pcert0, PTls13, source) {
+  if (typeof record?.id != "string" || !LegacyNodeValue(record.id) ||
+    source.format == "v2rayN JSON" && !/^[\da-f]{8}(?:-[\da-f]{4}){3}-[\da-f]{12}$/i.test(record.id)) {
+    NodeInvalid("v2rayN VMess 节点字段或 UUID 无效")
+  }
+  var host = NodeHost(record.add)
+  var port = NodePort(record.port)
+  var label = record.ps ?? ""
+  var name = getValue(() => decodeURIComponent(label), label)
+  if (typeof label != "string" || /[\x00-\x1f\x7f\u0085\u2028\u2029]/.test(name)) {
+    NodeInvalid("v2rayN VMess 节点名无法安全表示")
+  }
+  if (["host", "path"].some(key => record[key] != null && record[key] !== "" && !NodeSafeValue(record[key]))) {
+    NodeInvalid("v2rayN VMess Host 或路径无法安全表示")
+  }
+  var cipher = record.scy ?? ""
+  if (cipher === "" || cipher === "auto") cipher = "aes-128-gcm"
+  if (!["none", "aes-128-gcm", "chacha20-poly1305", "chacha20-ietf-poly1305"].includes(cipher)) {
+    NodeInvalid("v2rayN VMess 加密方式无法等价转换")
+  }
+  var obfs = Fobfs(record, Pcert0, PTls13)
+  if (obfs == "NOT-SUPPORTTED") return NodeTransportSkip("vmess", record.net, source)
+  var fields = ["vmess=" + host + ":" + port, "method=" + cipher, "password=" + record.id]
+  if (obfs) fields.push(obfs)
+  fields.push("fast-open=" + (Ptfo == 1), "udp-relay=false", "aead=" + (!record.aid || record.aid == "0"), "tag=" + name)
+  return fields.join(", ")
-    QX = nss.join(", ");
-  }
-  return QX
 }
 
 // Vmess obfs 参数
@@ -4420,9 +4714,12 @@
   var tls = jsonl.tls == "tls"
   var network = jsonl.net === "raw" ? "tcp" : jsonl.net || "tcp"
   if (jsonl.tls && jsonl.tls != "none" && !tls) NodeInvalid("v2rayN VMess 安全层无法等价转换")
+  if (tls && jsonl.type == "http" && (network == "tcp" || network == "none")) {
+    NodeInvalid("当前目标格式无法同时保留 VMess HTTP 混淆和 TLS")
+  }
   if (tls && jsonl.pcs) NodeInvalid("v2rayN 证书链指纹无法等价转换为 Quantumult X 叶证书指纹")
   tcert = TLSCertParam(cert, TLSFromSkipVerify(jsonl.allowInsecure ?? jsonl.insecure, tls ? jsonl.vcn : undefined));
+  var alpn = tls ? TLSALPNList(jsonl.alpn) : ""
-  var alpn = tls ? VMessShareALPN(jsonl.alpn) : ""
   if (alpn) tcert += ", tls-alpn=" + alpn
   var sni = tls && jsonl.sni ? TLSHostValue(jsonl.sni) : ""
   if (sni && (!NodeHostname(sni) || sni.toLowerCase() == "off")) NodeInvalid("v2rayN VMess SNI 无效或无法等价转换")
@@ -4466,13 +4763,14 @@
   }
 }
 
+function TLSALPNList(value) {
+  if (value == null || value === "" || Array.isArray(value) && !value.length) return ""
-function VMessShareALPN(value) {
-  if (value === undefined || value === "") return ""
   if (version < 712) NodeInvalid("ALPN 需要 Quantumult X build 712+")
+  var parts = typeof value == "string" ? value.split(",") : value
+  if (!Array.isArray(parts) || parts.some(part => typeof part != "string")) NodeInvalid("ALPN 格式无效")
+  return parts.map(part => {
-  if (typeof value != "string") NodeInvalid("v2rayN VMess ALPN 格式无效")
-  return value.split(",").map(part => {
     var protocol = part.trim()
+    if (!/^[\x21-\x7e]{1,255}$/.test(protocol)) NodeInvalid("ALPN 格式无效")
-    if (!/^[\x21-\x7e]{1,255}$/.test(protocol)) NodeInvalid("v2rayN VMess ALPN 格式无效")
     return protocol.length.toString(16).padStart(2, "0") +
       Array.from(protocol, char => char.charCodeAt(0).toString(16)).join("")
   }).join("")
@@ -4525,11 +4823,6 @@
   }
 }
 
-//节点过滤，使用+连接多个关键词(逻辑"或"):in 为保留，out 为排除, "与"逻辑请用符号"."连接
-function Filter(servers, Pin, Pout) {
-  return servers.filter(node => Scheck(node, Pin) != 0 && Scheck(node, Pout) != 1)
-}
-
 function FilterScript(servers, script) {
   try {
     const tools = Tools();
@@ -4537,13 +4830,12 @@
     const include = load(tools)(tools.getNodeInfo(servers));
     if (Array.isArray(include) && include.length === servers.length &&
       Array.from(include).every(value => typeof value === "boolean" || value === 0 || value === 1)) {
+      return include;
-      return servers.filter((_, i) => include[i]);
     }
     nodeIssues.push("脚本筛选失败" + noticeSeparator + "sfilter 需为每个节点返回布尔值或 0/1。");
   } catch (err) {
     nodeIssues.push("脚本筛选失败，请检查 sfilter 参数。");
   }
-  return servers;
 }
 
 //a.c.com:0031:origin:aes-256-gcm:plain:pwdpwd/?obfsparam=&remarks=xxxx
@@ -4634,39 +4926,21 @@
   }
 }
 
+function VMessShareRecords(records) {
+  var nodes = []
-function VMessShareURLs(records) {
-  var urls = []
   for (var item of records) {
     var source = {
       format: "v2rayN JSON",
       raw: JSON.stringify(item)
     }
+    if (!IsVMessShareRecord(item)) {
+      NodeSkip("vmess", "v2rayN VMess 节点字段或 UUID 无效", true, source)
+      continue
-    try {
-      if (!IsVMessShareRecord(item) || typeof item.id != "string" || item.id.length != 36 ||
-        !/^[\da-f]{8}(?:-[\da-f]{4}){3}-[\da-f]{12}$/i.test(item.id)) NodeInvalid("v2rayN VMess 节点字段或 UUID 无效")
-      var ps = item.ps ?? ""
-      if (typeof ps != "string" || /[\x00-\x1f\x7f\u0085\u2028\u2029]/.test(getValue(() => decodeURIComponent(ps), ps))) {
-        NodeInvalid("v2rayN VMess 节点名无法安全表示")
-      }
-      if (["host", "path"].some(key => item[key] != null && item[key] !== "" && !NodeSafeValue(item[key]))) {
-        NodeInvalid("v2rayN VMess Host 或路径无法安全表示")
-      }
-      if (item.tls == "tls" && item.type == "http" && /^(?:tcp|raw|none)$/.test(item.net || "tcp")) {
-        NodeInvalid("当前目标格式无法同时保留 VMess HTTP 混淆和 TLS")
-      }
-      var node = {
-        ...item,
-        ps,
-        add: NodeHost(item.add),
-        port: NodePort(item.port)
-      }
-      urls.push("vmess://" + Base64.encode(JSON.stringify(node)))
-      preparedNodeSources.push(source)
-    } catch (err) {
-      NodeSkip("vmess", err.nodeReason || "无法读取 v2rayN VMess 节点", true, source)
     }
+    nodes.push(item)
+    preparedNodeSources.push(source)
   }
+  return nodes
-  return urls.join("\n")
 }
 
 function DecodeNodeSubscription(payload) {
@@ -4702,25 +4976,35 @@
     "proxies:\n" + text : ""
 }
 
+function FlowMapKeys(text) {
+  var tokens = /"(?:\\[\s\S]|[^"\\])*"|'(?:''|[^'])*'|[\[\]{},]|[a-z][\w-]*(?=\s*:)/gi
+  var separator = /\s*:\s*/y
+  var keys = new Map()
+  var depth = 0,
+    start = -1
+  for (var token of text.matchAll(tokens)) {
+    var part = token[0]
+    if (part == "{" || part == "[") {
+      depth++
+      if (depth == 1) start = token.index + 1
+    } else if (part == "}" || part == "]") depth--
+    else if (depth == 1 && part == ",") start = token.index + 1
+    else if (depth == 1 && start >= 0 && !text.slice(start, token.index).trim()) {
+      separator.lastIndex = token.index + part.length
+      if (separator.test(text)) keys.set(part.replace(/^(["'])(.*)\1$/, "$2"), separator.lastIndex)
+    }
+  }
+  return keys
+}
+
 // 取出流式列表中的原文片段，分隔符与引号内的内容各自处理。
+function FlowNodeRecords(text, key, flowKeys) {
-function FlowNodeRecords(text, key) {
   text = text.trimStart()
   var tokens = /"(?:\\[\s\S]|[^"\\])*"|'(?:''|[^'])*'|[\[\]{},]/g
   if (text.startsWith("{") && key) {
+    var offset = (flowKeys ?? FlowMapKeys(text)).get(key)
+    if (offset === undefined) return []
+    text = text.slice(offset)
-    var depth = 0,
-      arrayStart = -1
-    for (var token of text.matchAll(tokens)) {
-      var part = token[0]
-      if (part == "{" || part == "[") depth++
-      else if (part == "}" || part == "]") depth--
-      else if (depth == 1 && part == '"' + key + '"') {
-        var after = token.index + part.length
-        var array = /^\s*:\s*\[/.exec(text.slice(after))
-        if (array) arrayStart = after + array[0].length - 1
-      }
-    }
-    if (arrayStart < 0) return []
-    text = text.slice(arrayStart)
   }
   if (!text.startsWith("[")) return []
   var rows = [],
@@ -4741,10 +5025,10 @@
   return []
 }
 
+function ClashSourceRecords(text, wrappedSnippet, flowKeys) {
-function ClashSourceRecords(text, wrappedSnippet) {
   var trimmed = text.trim()
   if (/^[{\[]/.test(trimmed)) {
+    var rows = FlowNodeRecords(trimmed, "proxies", flowKeys)
-    var rows = FlowNodeRecords(trimmed, "proxies")
     return !rows.length && wrappedSnippet && trimmed.startsWith("{") ? [trimmed] : rows
   }
   var lines = text.split("\n")
@@ -4877,13 +5161,15 @@
   return fields
 }
 
+function NodeQuery(text, formEncoding = true) {
-function NodeQuery(text) {
   var params = Object.create(null)
   var query = (text || "").split("&").filter(Boolean)
   query.forEach(function(pair) {
     var pos = pair.indexOf("=")
+    var field = pos < 0 ? pair : pair.slice(0, pos)
+    var key = decodeURIComponent(formEncoding ? field.replace(/\+/g, " ") : field).toLowerCase()
+    var raw = pos < 0 ? "" : pair.slice(pos + 1)
+    var value = decodeURIComponent(formEncoding ? raw.replace(/\+/g, " ") : raw)
-    var key = decodeURIComponent((pos < 0 ? pair : pair.slice(0, pos)).replace(/\+/g, " ")).toLowerCase()
-    var value = pos < 0 ? "" : decodeURIComponent(pair.slice(pos + 1).replace(/\+/g, " "))
     if (key in params) NodeInvalid("URI 参数重复")
     params[key] = value
   })
@@ -4918,6 +5204,7 @@
     verification: insecure && !certPin ? "false" : "true",
     insecureConflict: allowInsecure !== undefined && insecure !== allowInsecure ? insecure : undefined,
     certPin,
+    chainAndPin: !insecure && !!certPin,
     udp: params.udp,
     obfs: params.obfs,
     key: params.obfs ? params["obfs-password"] || params[gecko ? "gecko-password" : "salamander-password"] : params["salamander-password"],
@@ -5115,6 +5402,9 @@
   var keyOverride = Ppsha256 && NodePin(decodeURIComponent(Ppsha256))
   var hasPinOverride = certOverride || keyOverride
   var sourceDisabled = verification == "false"
+  if (node.chainAndPin && !hasPinOverride && verifyOverride != "false" && !verifyByName) {
+    NodeInvalid("Quantumult X 无法同时保留 Hy2 的证书链校验与证书指纹")
+  }
   // 来源的指纹方式须能等价转换，或由明确指定的校验方式替代。
   if ((node.pinOnly || (!node.native && sourceDisabled && (certPin || keyPin))) &&
     !hasPinOverride && verifyOverride != "false" && !verifyByName) {
@@ -5136,7 +5426,7 @@
   if (hasPinOverride) {
     var conflict = keyOverride ? certOverride || certPin || (keyPin && keyPin != keyOverride) :
       keyPin || (certPin && certPin != certOverride)
+    if (conflict || node.pinOnly || node.chainAndPin || (verification && verification != "true")) {
-    if (conflict || node.pinOnly || (verification && verification != "true")) {
       adjustments.push("校验参数冲突，已采用资源参数 " +
         (keyOverride ? "psha 指定的公钥指纹" : "csha 指定的证书指纹"))
     }
@@ -5468,52 +5758,28 @@
 //vls = VLESS,1.1.1.1,443,"b0dd64e4-0fbd-4038-9139-d1f32a68a0dc",transport=ws,path=patha,host=host.com,udp=true,over-tls=true,tls-name=sni.co
 function VL2QX(subs, Pudp, Ptfo, Pcert0, PTls13, source) {
   var nvless = []
-  var uriKind
   var cnt = subs.split("vless://")[1]
+  var uri = cnt.split("#", 1)[0]
+  if (!uri.split("?", 1)[0].includes("@") ||
+    /[?&](?:obfs|obfsParam)=/i.test(uri) && !/[?&](?:type|security)=/i.test(uri)) {
+    return ShadowrocketShareNode("vless", subs, ReadShareURI(subs), source)
+  }
   type = "vless=";
   mtd = "method=none"
   obfs = ""
   thost = ""
+  ip = cnt.split("@")[1].split("encry")[0].split("?")[0];
+  pwd = cnt.split("@")[0] ? "password=" + cnt.split("@")[0] : "";
+  thost = cnt.indexOf("sni=") != -1 ? "tls-host=" + cnt.split("sni=")[1].split(/&|#/)[0] : ""
+  thost = cnt.indexOf("peer=") != -1 ? "tls-host=" + cnt.split("peer=")[1].split(/&|#/)[0] : thost
+  tag = cnt.indexOf("#") != -1 ? "tag=" + decodeURIComponent(cnt.split("#").slice(-1)[0]) : "tag= [vless]" + ip
-  if ((cnt.indexOf("remarks=") == -1 && cnt.indexOf("remark=") == -1) && cnt.indexOf("@") != -1) { // normal URI
-    uriKind = "URI"
-    ip = cnt.split("@")[1].split("encry")[0].split("?")[0];
-    pwd = cnt.split("@")[0] ? "password=" + cnt.split("@")[0] : "";
-    thost = cnt.indexOf("sni=") != -1 ? "tls-host=" + cnt.split("sni=")[1].split(/&|#/)[0] : ""
-    thost = cnt.indexOf("peer=") != -1 ? "tls-host=" + cnt.split("peer=")[1].split(/&|#/)[0] : thost
-    tag = cnt.indexOf("#") != -1 ? "tag=" + decodeURIComponent(cnt.split("#").slice(-1)[0]) : "tag= [vless]" + ip
-  } else { // shadowrocket style
-    uriKind = "SR-URI"
-    b64part = Base64.decode(cnt.split("?")[0])
-    ip = b64part.split("@")[1]
-    pwd = "password=" + b64part.split("@")[0].split(":")[1]
-    tag = cnt.indexOf("remarks=") != -1 ? "tag=" + decodeURIComponent(cnt.split("remarks=")[1].split("&")[0]) : "tag= [vless]" + ip
-    tag = cnt.indexOf("remark=") != -1 ? "tag=" + decodeURIComponent(cnt.split("remark=")[1].split("&")[0]) : tag
-  }
 
   puri = ""
 
   pudp = (Pudp == 1 || cnt.indexOf("udp=1") != -1) ? "udp-relay=true" : "udp-relay=false";
   ptfo = (Ptfo == 1 || cnt.indexOf("tfo=1") != -1) ? "fast-open=true" : "fast-open=false";
   //ptfo = cnt.indexOf("tfo=1") != -1? "fast-open=true" : ptfo
+  if (cnt.indexOf("&type=ws") != -1 || cnt.indexOf("?type=ws") != -1 || cnt.indexOf("type=http") != -1 || cnt.indexOf("security=tls") != -1 || cnt.indexOf("security=reality") != -1) { //v2rayN uri
-  if (uriKind == "SR-URI") { //小火箭内的websocket写法
-    if ((cnt.indexOf("obfs=none") != -1 || cnt.indexOf("obfs=") == -1) && cnt.indexOf("tls=1") == -1) {
-      // tcp
-      obfs = ""
-    } else if ((cnt.indexOf("obfs=none") != -1 || cnt.indexOf("obfs=") == -1) && cnt.indexOf("tls=1") != -1) {
-      obfs = "obfs=over-tls"
-    } else if (cnt.indexOf("obfs=http") != -1) {
-      obfs = "obfs=http"
-    } else if (cnt.indexOf("obfs=websocket") != -1) {
-      obfs = cnt.indexOf("tls=1") != -1 ? "obfs=wss" : "obfs=ws"
-    } else { //不支持类型
-      type = "NS"
-    }
-    thost = cnt.indexOf("obfsParam=") == -1 ? thost : "obfs-host=" + decodeURIComponent(cnt.split("obfsParam=")[1].split("&")[0].split("#")[0]).replace(/\"|(Host\":)|\{|\}/g, "")
-    thost = cnt.indexOf("sni=") == -1 ? thost : "obfs-host=" + decodeURIComponent(cnt.split("sni=")[1].split("&")[0].split("#")[0]).replace(/\"|(Host\":)|\{|\}/g, "")
-    thost = cnt.indexOf("peer=") == -1 ? thost : "obfs-host=" + decodeURIComponent(cnt.split("peer=")[1].split("&")[0].split("#")[0]).replace(/\"|(Host\":)|\{|\}/g, "")
-
-    puri = cnt.indexOf("path=") == -1 ? puri : "obfs-uri=" + decodeURIComponent(cnt.split("path=")[1].split("&")[0].split("#")[0])
-  } else if (cnt.indexOf("&type=ws") != -1 || cnt.indexOf("?type=ws") != -1 || cnt.indexOf("type=http") != -1 || cnt.indexOf("security=tls") != -1 || cnt.indexOf("security=reality") != -1) { //v2rayN uri
     if (cnt.indexOf("type=http") != -1) {
       obfs = "obfs=http"
     } else if (cnt.indexOf("type=ws") != -1) {
@@ -5523,10 +5789,17 @@
     } else if (cnt.indexOf("type=") != -1 && cnt.indexOf("type=tcp") == -1) { //暂不支持类型
       type = "NS"
     }
+    if (obfs == "obfs=wss") {
+      var options = NodeQuery(uri.slice(uri.indexOf("?") + 1), false)
+      var wssHost = TLSWebSocketHost(options.peer || options.sni, options.host)
+      thost = wssHost ? "obfs-host=" + wssHost : ""
+      if (options.path) puri = SharePathField(options.path)
+    } else {
+      thost1 = cnt.indexOf("&host=") == -1 ? thost : "obfs-host=" + decodeURIComponent(cnt.split("&host=")[1].split("&")[0].split("#")[0])
+      thost2 = cnt.indexOf("sni=") == -1 ? thost : "obfs-host=" + decodeURIComponent(cnt.split("sni=")[1].split("&")[0].split("#")[0]).replace(/\"|(Host\":)|\{|\}/g, "")
+      thost = thost1.length >= thost2.length ? thost1 : thost2;
+      puri = cnt.indexOf("&path=") == -1 ? puri : "obfs-uri=" + decodeURIComponent(cnt.split("&path=")[1].split("&")[0].split("#")[0])
+    }
-    thost1 = cnt.indexOf("&host=") == -1 ? thost : "obfs-host=" + decodeURIComponent(cnt.split("&host=")[1].split("&")[0].split("#")[0])
-    thost2 = cnt.indexOf("sni=") == -1 ? thost : "obfs-host=" + decodeURIComponent(cnt.split("sni=")[1].split("&")[0].split("#")[0]).replace(/\"|(Host\":)|\{|\}/g, "")
-    thost = thost1.length >= thost2.length ? thost1 : thost2;
-    puri = cnt.indexOf("&path=") == -1 ? puri : "obfs-uri=" + decodeURIComponent(cnt.split("&path=")[1].split("&")[0].split("#")[0])
   }
   if (obfs == "obfs=wss" || obfs == "obfs=over-tls") {
     ptls13 = PTls13 == 1 ? "tls13=true" : "tls13=false"
@@ -5595,6 +5868,7 @@
   var cnt = subs.split("ss://")[1]
   QX = ""
   var query = /^[^?#]*\?([^#]*)/.exec(cnt)?.[1]
+  var v2rayOptions
   if (query) {
     for (var option of query.split("&")) {
       // SIP002 的插件名位于第一个分号前，分号也可能经过 URL 编码。
@@ -5607,6 +5881,9 @@
       if (plugin && /^shadow-?tls$/i.test(plugin.trim())) {
         return NodeSkip("ss", "无法等价转换 ShadowTLS 插件", true, source)
       }
+      if (plugin && /^v2ray(?:-plugin)?$/i.test(plugin.trim())) {
+        v2rayOptions = decodeURIComponent(option.slice(option.indexOf("=") + 1)).split(";").slice(1)
+      }
     }
   }
   // 计数排除服务器 IPv6 地址中的冒号，避免误拒双密码的 SS 2022 链接。
@@ -5636,13 +5913,34 @@
     mtd = "method=" + pwdmtd[0];
     pwdmtd.splice(0, 1)
     pwd = "password=" + pwdmtd.reduce(joinx);
+    if (v2rayOptions) {
+      var options = Object.create(null)
+      for (var part of v2rayOptions.filter(Boolean)) {
+        var property = /^([a-z][\w-]*)(?:=(.*))?$/i.exec(part.trim())
+        if (!property || property[1].toLowerCase() in options) NodeInvalid("v2ray 插件参数无效或重复")
+        var key = property[1].toLowerCase()
+        options[key] = property[2] ?? (key == "tls" ? "1" : "")
+      }
+      if (options.mode && !/^(?:ws|websocket)$/i.test(options.mode)) {
+        return NodeTransportSkip("ss", options.mode, source)
+      }
+      var tls = NodeBool(options.tls, false)
+      obfs = tls ? ", obfs=wss" : ", obfs=ws"
+      var host = TLSHostValue(options.host)
+      obfshost = host ? ", obfs-host=" + host : ""
+      if (options.path) obfs += ", " + SharePathField(options.path)
+      if (tls) {
+        var cert = TLSCertDomainValue(Pcert0) || TLSFromURI(subs)
+        if (cert) obfs += ", tls-verification=" + cert
+      }
+    } else if (cntt.indexOf("v2ray-plugin") == -1 && cntt.indexOf("plugin=v2ray") == -1) { //Shadowrocket style v2-plugin
-    if (cntt.indexOf("v2ray-plugin") == -1 && cntt.indexOf("plugin=v2ray") == -1) { //Shadowrocket style v2-plugin
       obfs = cnt.split("obfs%3D")[1] != null ? ", obfs=" + cnt.split("obfs%3D")[1].split("%3B")[0].split("#")[0] : "";
       obfshost = cnt.split("obfs-host%3D")[1] != null ? ", obfs-host=" + decodeURIComponent(cnt.split("obfs-host%3D")[1].split("&")[0].split("#")[0]) : "";
     } else if (cnt1 != undefined) {
       cnt1 = JSON.parse(cnt1)
       obfs = cnt1.tls ? ", obfs=wss" : ", obfs=ws"
       obfshost = cnt1.host ? ", obfs-host=" + cnt1.host + ", " + TLSCertParam(Pcert0, TLSFromURI(subs)) : ""
+      if (cnt1.path) obfs += ", " + SharePathField(cnt1.path)
     } else if (cntt.indexOf("v2ray-plugin") != -1) {
       cnt1 = decodeURIComponent(cntt.split("v2ray-plugin")[1])
       obfs = cnt1.indexOf("tls") != -1 ? ", obfs=wss" : ", obfs=ws"
@@ -5775,8 +6073,11 @@
     if (cnti.indexOf("=") != -1 && cnti.indexOf("tag") != -1) {
       var cnt = cnti.split("=")[0].trim()
       if (cnt == "http" || cnt == "shadowsocks" || cnt == "trojan" || cnt == "vmess" || cnt == "socks5" || cnt == "vless" || cnt == "anytls") {
+        var node = QXFix(cnti, origin)
+        if (node) {
+          nlist.push(node)
+          if (keptSources) keptSources.push(origin)
+        }
-        nlist.push(QXFix(cnti, origin))
-        if (keptSources) keptSources.push(origin)
       }
     }
   }
@@ -5872,8 +6173,13 @@
   var hostnameFailures = report.hostnameFailures
   var hostnameIssues = hostnameFailures.length
   var hostnameFilteredOut = report.hostnameEmpty && (Pntf0 != 0 || Pcnt)
+  var ruleSets = report.ruleSets?.length || 0
+  var action = ruleSets ? (version && version < 670 ? undefined : AddResourceURL({
+    [Field.filter]: report.ruleSets
+  })) : LoonRemoteAction()
+  var remoteDetails = ruleSets ? ["发现 " + ruleSets + " 条 RULE-SET 引用。" +
+    (action ? "点按通知，按列出的顺序确认添加。" : "请按源配置的顺序手动添加。")
+  ] : LoonRemoteDetails(action)
-  var action = LoonRemoteAction()
-  var remoteDetails = LoonRemoteDetails(action)
   var critical = changed > 0 || hostnameIssues > 0 || hostnameFilteredOut || failures.some(item => item.critical) ||
     remoteDetails.length > 0
   if (!ShouldNotifyResult(hasResult, skipped, critical, showPreview || (Pcnt && filteredOut))) return
@@ -5896,7 +6202,7 @@
     changed + skipped + hostnameIssues + compatibility.length, noticeDetailLimit - Number(!!guidance) - remoteDetails.length))
   if (guidance) details.push(guidance)
   if (Pntf0 != 0 && (Pdbg || typeU == "X")) {
+    var format = typec == "filter-v2rayn" ? "v2rayN JSON" : typec.endsWith("-shadowrocket") ? "Shadowrocket" :
-    var format = typec == "filter-v2rayn" ? "v2rayN JSON" :
       type0 == "sgmodule" ? "Surge 模块" : type0 == "rewrite" ? "重写" : "分流"
     details.push("识别格式" + noticeSeparator + format)
   }
@@ -5904,6 +6210,7 @@
   if (preview.length && nonEmptyRows > preview.length) listing += "\n另 " + (nonEmptyRows - preview.length) + " 条未展开"
   var title
   if (filteredOut) title = "⚠️ 筛选后无" + kind + "规则"
+  else if (ruleSets) title = "ℹ️ 检测到远程规则集"
   else if (!skipped && !hostnameIssues && loonRemote?.count) title = "ℹ️ 检测到 Loon 远程资源"
   else if (emptyList) title = "ℹ️ " + kind + "列表为空"
   else if (!hasOutput) title = hostnameIssues && !skipped ? "❌ 未导入主机名" : "❌ 未导入" + kind + "规则"
@@ -5979,9 +6286,17 @@
         cnt0.push(originalRewrite)
         continue
       }
+      if (typec == "rewrite-shadowrocket" && section == "[header rewrite]") {
+        failures.push({
+          rule: originalRewrite,
+          reason: "Header Rewrite 的动作需手动转换",
+          critical: true
+        })
+        continue
+      }
       if ((section == "[body rewrite]" && /^http-response(?:[ \t]|$)/i.test(cnti)) ||
         (!section && !inComment && BeginsSurgeResponseBody(cnti))) {
+        var bodyRules = SurgeResponseBody2QX(cnti, noteParts.note, report, originalRewrite)
-        var bodyRules = SurgeResponseBody2QX(cnti)
         if (!bodyRules.length) {
           failures.push({
             rule: originalRewrite,
@@ -5989,9 +6304,8 @@
           })
         }
         for (var bodyRule of bodyRules) {
+          report.surgeBodyRows.add(bodyRule)
+          cnt0.push(bodyRule)
-          var annotated = RuleNoteJoin(noteParts.note, bodyRule)
-          report.surgeBodyRows.add(annotated)
-          cnt0.push(annotated)
         }
         continue
       }
@@ -6009,6 +6323,11 @@
         }
         continue
       }
+      var surgeScripts = SurgeHTTPScript(cnti, originalRewrite, noteParts.note, report)
+      if (surgeScripts) {
+        cnt0.push(...surgeScripts)
+        continue
+      }
       if (ruleRegexLine.test(cnti)) {
         var regexRule = Rule_Policy(noteParts.note + cnti, report, originalRewrite)
         if (!regexRule) continue
@@ -6030,6 +6349,20 @@
         /^(?:AND|OR|NOT)\s*,\s*\(/i.test(cnti)
       )
       var failureCount = failures.length
+      var redirect = !filterRule && ShadowrocketRedirect(cnti)
+      if (redirect) {
+        if (redirect.action == "header" || /\s/.test(redirect.pattern)) {
+          failures.push({
+            rule: originalRewrite,
+            reason: redirect.action == "header" ?
+              "HEADER 无法等价转换为 Quantumult X 的请求重写" : "重定向正则包含无法表示的空白",
+            critical: true
+          })
+        } else {
+          cnt0.push(RuleNoteJoin(noteParts.note, redirect.pattern + " url " + redirect.action + " " + redirect.target))
+        }
+        continue
+      }
       var rocket = !filterRule && ShadowrocketReject(cnti)
       if (rocket) {
         cnt0.push(RuleNoteJoin(noteParts.note, RewritePatternQuoteFix(rocket[1] + " url " + rocket[2].toLowerCase())))
@@ -6164,34 +6497,20 @@
 
 
 
+// 按节点名排序。关键词分组仍匹配整条配置。
+function QXSort(entries, para, useIndex) {
+  if (para == "x") return shuffle(entries)
+  for (var entry of entries) {
+    entry.sortName = (useIndex ? entry.name.replace(/node_index_prefix\d?/g, "") : entry.name).trim()
+  }
+  var ascending = (a, b) => a.sortName == b.sortName ? 0 : a.sortName > b.sortName ? 1 : -1
+  var descending = (a, b) => ascending(b, a)
-//根据节点名排序(不含emoji 部分)
-function QXSort(content, para) {
-  var nlist = content; //.split("\n");
   if (para == 1) {
+    return entries.sort(ascending)
-    return nlist.sort(ToTag)
   } else if (para == -1) {
+    return entries.sort(descending)
-    return nlist.sort(ToTagR)
-  } else if (para == "x") {
-    return shuffle(nlist)
-  } else if (para == "0") {
-    return nlist
-  } else {
-    return Sort_KWD(nlist, para) //关键词排序
   }
+  return Sort_KWD(entries, para, entry => entry.row, ascending, descending)
-}
-//正序
-function ToTag(elem1, elem2) {
-  var tag1 = elem1.split("tag")[1].split("=")[1].trim()
-  var tag2 = elem2.split("tag")[1].split("=")[1].trim()
-  res = tag1 > tag2 ? 1 : -1
-  return res
-}
-//逆序
-function ToTagR(elem1, elem2) {
-  var tag1 = elem1.split("tag")[1].split("=")[1].trim()
-  var tag2 = elem2.split("tag")[1].split("=")[1].trim()
-  res = tag1 > tag2 ? -1 : 1
-  return res
 }
 // 随机洗牌排序
 function shuffle(arr) {
@@ -6206,7 +6525,7 @@
 }
 
 //根据指定规则排序
+function Sort_KWD(cnt, strs, getRow, ascending, descending) {
-function Sort_KWD(cnt, strs) {
   strlist = strs.indexOf("<") != -1 ? strs.split("<") : strs.split(">")
   regj = strlist.map(item => RegExp(item, "i"))
   //dir = PsortX
@@ -6216,32 +6535,31 @@
     arr[i] = []; //每行有列
   }
   for (var i = 0; i < cnt.length; i++) {
+    var matched = false
-    flag = 0
     for (var j = 0; j < strlist.length; j++) {
+      if (regj[j].test(getRow(cnt[i]))) {
-      if (regj[j].test(cnt[i])) {
         arr[j].push(cnt[i])
+        matched = true
-        flag = 1
         break
       }
     }
+    if (!matched) {
-    if (flag != 1) {
       arr[strlist.length].push(cnt[i])
     } // 不匹配项
   }
   //console.log(arr)
+  if (PsortX == -1) arr.forEach(item => item.sort(descending))
+  if (PsortX == 1) arr.forEach(item => item.sort(ascending))
+  return MixArr(arr, dir, ascending, descending)
-  arr = PsortX == -1 ? arr.map(item => item.sort(ToTagR)) : arr
-  arr = PsortX == 1 ? arr.map(item => item.sort(ToTag)) : arr
-  newarr = MixArr(arr, dir)
-  return newarr
 }
 
+function MixArr(cnt, dir, ascending, descending) {
-function MixArr(cnt, dir) {
   var cnt0 = []
   for (i = 0; i < cnt.length - 1; i++) {
     //console.log(dir)
     cnt0 = dir == 1 ? cnt0.concat(cnt[i]) : cnt0.concat(cnt[cnt.length - 2 - i])
   }
+  cnt0 = dir == 1 ? cnt0.concat(cnt[cnt.length - 1].sort(ascending)) : (cnt[cnt.length - 1].sort(descending)).concat(cnt0)
-  cnt0 = dir == 1 ? cnt0.concat(cnt[cnt.length - 1].sort(ToTag)) : (cnt[cnt.length - 1].sort(ToTagR)).concat(cnt0)
   return cnt0
 }
 
@@ -6767,40 +7085,41 @@
   if (["vmess", "trojan", "anytls", "hysteria2"].includes(type)) return !!positional
   if (["http", "https", "socks5"].includes(type)) {
     return inProfile || !!positional || match[1] != type ||
+      /(?:^|,)\s*(?:tls-(?:cert|pubkey)-sha256|tls-profile|server-dns|ip-mode|always-use-connect)\s*[:=]/i.test(tail) ||
       type == "socks5" && (!tail || /(?:^|,)\s*over-tls\s*=/i.test(tail))
   }
   return false
 }
 
 // 引号内的逗号和 SSR 的旧式花括号参数属于原字段。
+function SplitLoonFields(text, format = "Loon") {
-function SplitLoonFields(text) {
   text = text.replace(/("(?:\\.|[^"\\])*"|\{[^{}]*\})|[ \t]+(?:#|;|\/\/).*$/g, (_, value) => value || "").trim()
   var result = []
   var field = /((?:"(?:\\.|[^"\\])*"|\{[^{}\r\n]*\}|[^",{}\r\n])*)(,|$)/gy
   do {
     var match = field.exec(text)
+    if (!match) NodeInvalid(format + " 字段引号或分隔符无效")
-    if (!match) NodeInvalid("Loon 字段引号或分隔符无效")
     result.push(match[1].trim())
   } while (match[2])
   return result
 }
 
+function LoonUnquote(value, format = "Loon") {
-function LoonUnquote(value) {
   if (!value.startsWith('"')) return value
   try {
     return JSON.parse(value)
   } catch (err) {
+    NodeInvalid(format + " 字段引号或转义无效")
-    NodeInvalid("Loon 字段引号或转义无效")
   }
 }
 
+function ReadLoonOptions(parts, format = "Loon") {
-function ReadLoonOptions(parts) {
   var options = Object.create(null)
   for (var part of parts) {
     if (!part) continue
     var pair = /^([a-z][\w-]*)\s*[:=]\s*(.*)$/i.exec(part)
+    if (!pair || pair[1].toLowerCase() in options) NodeInvalid(format + " 参数无效或重复")
+    options[pair[1].toLowerCase()] = LoonUnquote(pair[2], format)
-    if (!pair || pair[1].toLowerCase() in options) NodeInvalid("Loon 参数无效或重复")
-    options[pair[1].toLowerCase()] = LoonUnquote(pair[2])
   }
   return options
 }
@@ -6814,7 +7133,7 @@
   var optionPattern = /^[a-z][\w-]*\s*[:=]/i
   var optionalAuth = ["http", "https", "socks5"].includes(type)
   var authLength = optionalAuth ? parts.length && !optionPattern.test(parts[0]) ? 2 : 0 : ["shadowsocks", "shadowsocksr", "vmess", "mieru"].includes(type) ? 2 : 1
+  var auth = parts.splice(0, authLength).map(value => LoonUnquote(value))
-  var auth = parts.splice(0, authLength).map(LoonUnquote)
   if (auth.length != authLength || auth.some(value => !NodeSafeValue(value))) {
     NodeInvalid("Loon 认证字段缺失或无法安全表示")
   }
@@ -6835,25 +7154,81 @@
     }
     for (var i = 0; i < keys.length; i++) options[keys[i]] = LoonUnquote(legacy[i]).replace(/^\{(.*)\}$/, "$1")
   }
-  var host = NodeHost(server)
-  if (loonProfile && !host.startsWith("[") && !IsIPv4(host)) {
-    var dns = (loonProfile.dns ?? "").split("\n").some(row => !IsRuleMetadata(row))
-    var override = (loonProfile.host ?? "").split("\n").some(row => {
-      var name = /^[ \t]*([\w.*?-]+)[ \t]*=/.exec(row)?.[1]
-      return name && new RegExp("^" + escapeRegExp(name).replace(/\\\*/g, ".*").replace(/\\\?/g, ".") + "$", "i").test(host)
-    })
-    if (dns || override) NodeInvalid("无法在节点资源中保留此 Loon 配置的 Host 或 DNS")
-  }
   return {
     type,
     name,
+    host: NodeHost(server),
-    host,
     port: NodePort(port),
     auth,
     options
   }
 }
 
+function LoonHostKey(host) {
+  var text = host.toLowerCase().replace(/^\[([^\]]+)\]$/, "$1").replace(/\.$/, "")
+  if (!text.includes(":") || !IsBareIPv6(text)) return text
+  var tail = text.slice(text.lastIndexOf(":") + 1)
+  if (IsIPv4(tail)) {
+    var octets = tail.split(".").map(Number)
+    text = text.slice(0, -tail.length) + ((octets[0] << 8) | octets[1]).toString(16) + ":" +
+      ((octets[2] << 8) | octets[3]).toString(16)
+  }
+  var halves = text.split("::").map(half => half ? half.split(":") : [])
+  var groups = halves.length == 1 ? halves[0] : [...halves[0], ...Array(8 - halves[0].length - halves[1].length).fill("0"), ...halves[1]]
+  return groups.map(group => parseInt(group, 16).toString(16)).join(":")
+}
+
+function ReadLoonConnections(sections) {
+  var dns = /^[ \t]*(?:dns|doh|doq|doh3)-server[ \t]*=[ \t]*[^#;\r\n \t]/im.test(sections.general ?? "") ||
+    (sections.dns ?? "").split("\n").some(row => !IsRuleMetadata(row))
+  var exact = new Map()
+  var wildcards = []
+  for (var row of (sections.host ?? "").split("\n")) {
+    if (IsRuleMetadata(row)) continue
+    var match = /^([^=]+?)\s*=\s*(.+)$/.exec(row.trim())
+    if (!match) continue
+    var name = LoonHostKey(match[1].trim())
+    if (/^[\w.*?-]+$/.test(name) && /[*?]/.test(name)) {
+      wildcards.push(new RegExp("^" + escapeRegExp(name).replace(/\\\*/g, ".*").replace(/\\\?/g, ".") + "$"))
+    } else {
+      var value = match[2].replace(/[ \t]+(?:#|;|\/\/).*$/, "").trim()
+      var address = IsIPv4(value) || value.includes(":") && IsBareIPv6(value.replace(/^\[([^\]]+)\]$/, "$1")) ?
+        NodeHost(value) : ""
+      exact.set(name, exact.has(name) && exact.get(name) != address ? "" : address)
+    }
+  }
+  if (dns || exact.size || wildcards.length) return {
+    dns,
+    exact,
+    wildcards,
+    wildcardMatches: new Map()
+  }
+}
+
+function LoonProfileEndpoint(node, source) {
+  if (!loonConnections || !node) return node
+  var endpoint = /^([a-z][\w-]*\s*=\s*)([^,\s]+)(:\d+\s*,)/i.exec(node)
+  if (!endpoint) return node
+  var name = LoonHostKey(endpoint[2])
+  var {
+    dns,
+    exact,
+    wildcards,
+    wildcardMatches
+  } = loonConnections
+  if (wildcards.length && !wildcardMatches.has(name)) wildcardMatches.set(name, wildcards.some(pattern => pattern.test(name)))
+  var mapped = exact.get(name)
+  if (!wildcardMatches.get(name)) {
+    if (mapped && LoonHostKey(mapped) == name) return node
+    if (mapped && /^(?:shadowsocks|vmess|vless|http|socks5|mieru)\s*=/i.test(endpoint[1]) &&
+      !HasTLSTransport(node) && !QXNodeField(node, "obfs")) {
+      return endpoint[1] + mapped + endpoint[3] + node.slice(endpoint[0].length)
+    }
+    if (!exact.has(name) && !(dns && !IsIPv4(name) && !name.includes(":"))) return node
+  }
+  return NodeSkip(endpoint[1].split("=")[0].trim(), "无法在节点资源中保留此 Loon 配置的 Host 或 DNS", true, source)
+}
+
 function LoonConnectionOptions(options, udp) {
   if (Object.keys(options).some(key => key.startsWith("shadow-tls-")) ||
     options["script-path"] || options["underlying-proxy"] || options["udp-port"]) {
@@ -7074,6 +7449,13 @@
   }
 
   if (node.tls !== undefined) node.tls = NodeBool(node.tls)
+  if (["shadow-tls-opts", "restls-opts", "jls-opts", "tlsmirror-opts"].some(key =>
+      node[key] && Object.keys(node[key]).length) || NodeBool(node["ech-opts"]?.enable, false)) {
+    NodeInvalid("无法等价保留 Clash 节点的 ShadowTLS 或其他 TLS 扩展")
+  }
+  if (type == "vless" && node.encryption && node.encryption != "none") {
+    NodeInvalid("无法等价保留 Clash VLESS 的 Encryption 设置")
+  }
   if (type == "vmess" || type == "trojan" || type == "vless") {
     var network = node.network || "tcp"
     var supported = type == "vmess" ? ["tcp", "ws", "http"] : ["tcp", "ws"]
@@ -7102,7 +7484,7 @@
     return keys.some(key => settings[key] && (typeof settings[key] != "object" || Object.keys(settings[key]).length))
   }
 
+  function addRemote(address, parameters = "", interval) {
-  function addRemote(address, parameters = "") {
     // HTTP 请求不使用源 fragment，避免把它误当成 QuanX 解析参数。
     var url = typeof address == "string" ? address.split("#", 1)[0] : ""
     var endpoint = /^https?:\/\/(\[[a-f\d:.]+\]|[a-z\d.-]+)(?::(\d{1,5}))?(?=[/?]|$)/i.exec(url)
@@ -7115,7 +7497,7 @@
     var target = url + parameters
     if (clashProviderEntries.has(target)) return
     var entry = ResourceRemoteEntry(target, "Clash 子订阅 " + (clashProviderEntries.size + 1))
+    if (entry) clashProviderEntries.set(target, entry + (interval === undefined ? "" : ", update-interval=" + interval))
-    if (entry) clashProviderEntries.set(target, entry)
     else skipped("HTTP 地址无法用于添加资源")
   }
   for (var provider of Object.values(providers || {})) {
@@ -7126,12 +7508,20 @@
       skipped("需要手动导入 file 或未知类型")
       continue
     }
+    if (provider["age-secret-key"]) {
+      skipped("订阅需要解密，请在支持的客户端中处理")
+      continue
+    }
+    if (hasOptions(provider, ["filter", "exclude-filter", "exclude-type", "override", "dialer-proxy", "proxy"])) {
-    if (hasOptions(provider, ["filter", "exclude-filter", "exclude-type", "override", "dialer-proxy", "proxy", "header"])) {
       skipped("含需要手动保留的筛选、覆盖或请求设置")
       continue
     }
     var parameters = ""
+    if (hasOptions(provider, ["header"]) && hasOptions(provider, ["headers"])) {
+      skipped("同时设置了 header 和 headers，请检查请求头")
+      continue
+    }
+    var headers = hasOptions(provider, ["header"]) ? provider.header : provider.headers ?? provider.header
-    var headers = provider.headers
     if (headers != null) {
       var keys = typeof headers == "object" && !Array.isArray(headers) ? Object.keys(headers) : null
       if (!keys || keys.length && (type != "http" || keys.length != 1 || keys[0].toLowerCase() != "user-agent")) {
@@ -7161,7 +7551,14 @@
       if (Array.isArray(provider.payload)) {
         for (var node of provider.payload) nodes.push(node)
       } else skipped("inline 缺少有效的 payload 列表")
+    } else {
+      var interval = provider.interval
+      if (interval != null && (!/^[1-9]\d*$/.test(String(interval)) || !Number.isSafeInteger(Number(interval)))) {
+        skipped("无法保留显式的子订阅刷新间隔")
+        continue
+      }
+      addRemote(provider.url, parameters, interval == null ? undefined : Number(interval))
+    }
-    } else addRemote(provider.url, parameters)
   }
   for (var group of urlGroups) {
     if (!Array.isArray(group["use-url"])) skipped("use-url 必须是 URL 列表")
@@ -7173,7 +7570,7 @@
   return nodes
 }
 
+function Clash2QX(cnt, sourceText = cnt, sources = [], flowKeys) {
-function Clash2QX(cnt, sourceText = cnt, sources = []) {
   var config
   var records
   var text = cnt.trim()
@@ -7196,6 +7593,7 @@
   var groups = config && config["proxy-groups"]
   var urlGroups = Array.isArray(groups) ? groups.filter(group => group && group["use-url"] !== undefined) : []
   var bb = typeU == "clash" && Array.isArray(config) ? config : config && config.proxies
+  var invalidProxies = bb !== undefined && !Array.isArray(bb)
   if (!Array.isArray(bb)) {
     if (!providers && !urlGroups.length) throw new Error("Clash proxies must be a list")
     if (bb !== undefined) nodeIssues.push("Clash 的 proxies 必须是列表。")
@@ -7203,8 +7601,8 @@
   }
   var directCount = bb.length
   if (providers || urlGroups.length) bb = bb.concat(ClashProviderNodes(providers, urlGroups))
+  nodeCounts.emptyList = bb.length == 0 && !invalidProxies
+  records ||= ClashSourceRecords(sourceText, sourceText != cnt, flowKeys)
-  nodeCounts.emptyList = bb.length == 0
-  records ||= ClashSourceRecords(sourceText, sourceText != cnt)
   var nodelist = []
   for (var i = 0; i < bb.length; i++) {
     var typecc = ""
@@ -7317,13 +7715,13 @@
     });
 }
 
+function ClashReality(node, format = "Clash", wsHost) {
-function ClashReality(node, format = "Clash") {
   var reality = node["reality-opts"]
   if (reality === undefined || reality && typeof reality == "object" &&
     !Array.isArray(reality) && !Object.keys(reality).length) return null
   if (!Number.isInteger(version) || version < 887) NodeInvalid("REALITY 需要 Quantumult X build 887+")
   if (!reality || typeof reality != "object" || Array.isArray(reality)) NodeInvalid(format + " REALITY 参数无效")
+  if ((node.type == "vmess" || node.type == "vless") && !node.tls || node.type == "trojan" && node.tls === false) {
-  if (node.type == "vmess" && !node.tls || node.type == "trojan" && node.tls === false) {
     NodeInvalid("REALITY 需要启用 TLS 传输")
   }
   if (Object.keys(reality).some(key => !["public-key", "short-id", "support-x25519mlkem768"].includes(key)) ||
@@ -7338,7 +7736,7 @@
     NodeInvalid(format + " REALITY 公钥或 Short ID 格式无效")
   }
   var sni = node.type == "trojan" ? node.sni : node.servername
+  if (!sni && (node.type == "vmess" || node.type == "vless") && node.network == "ws") sni = wsHost
-  if (!sni && node.type == "vmess" && node.network == "ws") sni = ClashWebSocketHost(node)
   if (sni === undefined || sni === "") sni = node.server
   if (!NodeHostname(sni) || IsIPv4(sni)) NodeInvalid(format + " REALITY 需要有效的 SNI 域名")
   var fields = "reality-base64-pubkey=" + key
@@ -7351,21 +7749,64 @@
 
 function ClashTLSCert(node, options = node) {
   if (node["reality-opts"] && node["reality-opts"]["public-key"]) {
+    NodeInvalid("当前转换无法保留此 Clash 节点的 REALITY 设置")
-    if (node.type != "vless") NodeInvalid("当前转换无法保留此 Clash 节点的 REALITY 设置")
-    return ""
   }
   if (["fingerprint", "certificate", "private-key", "ca", "ca-str"].some(key => options[key] || node[key])) {
     NodeInvalid("当前目标格式无法等价保留 Clash 指纹、CA 或客户端证书")
   }
+  var verification = TLSCertParam(Pcert0, TLSFromSkipVerify(
-  return TLSCertParam(Pcert0, TLSFromSkipVerify(
     options["skip-cert-verify"] ?? node["skip-cert-verify"],
     options["name-cert-verify"] ?? node["name-cert-verify"]
   ))
+  var alpn = Palpn || TLSALPNList(options.alpn ?? node.alpn)
+  return verification + (alpn ? ", tls-alpn=" + alpn : "")
 }
 
+function ClashTransportHost(headers, network) {
+  if (headers == null) return ""
+  if (typeof headers != "object" || Array.isArray(headers)) NodeInvalid("Clash " + network + " 请求头无效")
+  var keys = Object.keys(headers)
+  if (!keys.length) return ""
+  if (keys.length != 1 || keys[0].toLowerCase() != "host") {
+    NodeInvalid("无法等价保留 Clash " + network + " 的自定义请求头")
+  }
+  var value = headers[keys[0]]
+  if (network == "HTTP" && Array.isArray(value) && value.length == 1) value = value[0]
+  return TLSHostValue(value)
+}
+
+function ClashWebSocket(node) {
+  var options = node["ws-opts"] ?? {}
+  if (typeof options != "object" || Array.isArray(options)) NodeInvalid("Clash WebSocket 参数无效")
+  if (options["max-early-data"] != null && !/^(?:0)?$/.test(String(options["max-early-data"]))) {
+    NodeInvalid("无法等价保留 Clash WebSocket Early Data")
+  }
+  var host = ClashTransportHost(options.headers, "WebSocket")
+  var legacyHost = ClashTransportHost(node["ws-headers"], "WebSocket")
+  var path = options.path || node["ws-path"]
+  if (host && legacyHost && host.toLowerCase() != legacyHost.toLowerCase() ||
+    options.path && node["ws-path"] && options.path != node["ws-path"]) {
+    NodeInvalid("Clash WebSocket 的现行与旧式设置冲突")
+  }
+  if (path && (!NodeSafeValue(path) || /\s/.test(path))) NodeInvalid("Clash WebSocket 路径无法安全表示")
+  return {
+    host: host || legacyHost,
+    path
+  }
+}
+
+function ClashHTTPTransport(node) {
+  var options = node["http-opts"] ?? {}
+  if (typeof options != "object" || Array.isArray(options)) NodeInvalid("Clash HTTP 传输参数无效")
+  if (options.method && options.method != "GET") NodeInvalid("无法等价保留 Clash HTTP 传输的请求方法")
+  var paths = options.path ?? []
+  if (!Array.isArray(paths) || paths.length > 1 || paths.length && (!NodeSafeValue(paths[0]) || !/^\/\S*$/.test(paths[0]))) {
+    NodeInvalid("无法等价保留 Clash HTTP 传输的路径设置")
+  }
+  return {
+    host: ClashTransportHost(options.headers, "HTTP"),
+    path: paths[0]
+  }
-function ClashWebSocketHost(node) {
-  var headers = getValue(() => node["ws-opts"].headers) || node["ws-headers"] || {}
-  return headers[Object.keys(headers).find(key => key.toLowerCase() == "host")]
 }
 
 function ClashUDP(node) {
@@ -7429,10 +7870,11 @@
 
 //Clash vmess type server
 function CV2QX(cnt) {
+  var transport = cnt.network == "ws" ? ClashWebSocket(cnt) : cnt.network == "http" ? ClashHTTPTransport(cnt) : {}
+  var reality = ClashReality(cnt, "Clash", transport.host)
+  var cipher = !cnt.cipher || cnt.cipher == "auto" ? "aes-128-gcm" : cnt.cipher
+  if (!["none", "aes-128-gcm", "chacha20-poly1305", "chacha20-ietf-poly1305"].includes(cipher)) {
+    NodeInvalid("当前目标格式无法等价保留此 Clash VMess 加密方式")
-  var reality = ClashReality(cnt)
-  var cipher = reality && cnt.cipher && cnt.cipher != "auto" ? cnt.cipher : "aes-128-gcm"
-  if (!["none", "aes-128-gcm", "chacha20-poly1305"].includes(cipher)) {
-    NodeInvalid("当前目标格式无法等价保留此 VMess REALITY 加密方式")
   }
   tag = "tag=" + ClashNameFix(cnt.name)
   ipt = cnt.server + ":" + cnt.port
@@ -7450,13 +7892,12 @@
   } else if (cnt.tls) {
     obfs = "obfs=over-tls"
   }
+  var host = transport.host
-  var host = ClashWebSocketHost(cnt)
   var sni = reality ? reality.sni : cnt.servername
   if (cnt.tls) host = cnt.network == "ws" ? TLSWebSocketHost(sni, host) : TLSHostValue(sni || host)
+  else if (cnt.network == "ws" && !host) host = TLSHostValue(cnt.servername)
-  else if (cnt.servername) host = cnt.servername
   ohost = host ? "obfs-host=" + host : ""
+  ouri = transport.path ? "obfs-uri=" + transport.path : ""
-  ouri = cnt["ws-path"] ? "obfs-uri=" + cnt["ws-path"] : ""
-  if (cnt["ws-opts"] && cnt["ws-opts"].path) ouri = "obfs-uri=" + cnt["ws-opts"].path
   cert = cnt.tls && !reality ? ClashTLSCert(cnt) : ""
   caead = cnt["alterId"] && cnt["alterId"] != 0 ? "aead=false" : "" // aead 选项
   //caead = cnt["alterId"] == 0? "aead=true" : caead // aead 选项
@@ -7484,12 +7925,10 @@
   tfo = cnt.tfo ? "fast-open=true" : "fast-open=false"
   if (cnt.network == "ws") { //wss类型
     otls = "obfs=wss"
+    var transport = ClashWebSocket(cnt)
+    opath = transport.path ? "obfs-uri=" + transport.path : ""
+    var wsHost = TLSWebSocketHost(sni, transport.host)
-    //$notify("trojan","WS",JSON.stringify(cnt))
-    var path = getValue(() => cnt["ws-opts"].path)
-    opath = path ? "obfs-uri=" + path : ""
-    var wsHost = TLSWebSocketHost(sni, ClashWebSocketHost(cnt))
     ohost = wsHost ? "obfs-host=" + wsHost : ""
-    //$notify("trojan","WS",opath+":"+ohost)
   }
   node = "trojan=" + [ipt, pwd, otls, opath, ohost, cert, reality && reality.fields, tls13, udp, tfo, tag].filter(Boolean).join(", ")
   //console.log(node)
@@ -7543,6 +7982,11 @@
 
 // clash vless type ,2026-01-07
 function CVL2QX(cnt) {
+  var transport = cnt.network == "ws" ? ClashWebSocket(cnt) : {}
+  var reality = ClashReality(cnt, "Clash", transport.host)
+  if (cnt.flow && (cnt.flow != "xtls-rprx-vision" || !cnt.tls || (cnt.network || "tcp") != "tcp")) {
+    NodeInvalid("无法等价保留 Clash VLESS 的 flow")
+  }
   tag = "tag=" + ClashNameFix(cnt.name).replace(/(\"|\')/gi, "")
   ipt = cnt.server + ":" + cnt.port
   pwd = "password=" + cnt.uuid
@@ -7558,21 +8002,17 @@
     obfs = "obfs=over-tls"
   }
   vfl = cnt.flow ? "vless-flow=xtls-rprx-vision" : ""
+  var host = transport.host
+  var sni = reality ? reality.sni : cnt.servername
+  if (cnt.tls) host = cnt.network == "ws" ? TLSWebSocketHost(sni, host) : TLSHostValue(sni)
+  else if (cnt.network == "ws" && !host) host = TLSHostValue(cnt.servername)
-  const ppbk = getValue(() => cnt["reality-opts"]["public-key"])
-  const psid = getValue(() => cnt["reality-opts"]["short-id"])
-  pbk = ppbk ? "reality-base64-pubkey=" + ppbk : ""
-  sid = typeof(psid) == 'string' ? "reality-hex-shortid=" + psid : ""
-  var host = ClashWebSocketHost(cnt)
-  if (cnt.tls) host = cnt.network == "ws" ? TLSWebSocketHost(cnt.servername, host) : TLSHostValue(cnt.servername || host)
-  else if (cnt.servername) host = cnt.servername
   ohost = host ? "obfs-host=" + host : ""
 
+  puri = transport.path ? "obfs-uri=" + transport.path : ""
-  const ppath = getValue(() => cnt["ws-opts"]["path"])
-  puri = ppath ? "obfs-uri=" + ppath : ""
 
+  cert = cnt.tls && !reality ? ClashTLSCert(cnt) : ""
-  cert = cnt.tls ? ClashTLSCert(cnt) : ""
   //$notify(cert)
+  node = "vless=" + [ipt, pwd, mtd, udp, tfo, obfs, ohost, puri, vfl, reality && reality.fields, cert, tag].filter(Boolean).join(", ")
-  node = "vless=" + [ipt, pwd, mtd, udp, tfo, obfs, ohost, puri, vfl, pbk, sid, cert, tag].filter(Boolean).join(", ")
   //console.log(node)
   return node
 }
```
</details>
- Scripts/mirrors/RuCu6/bilibili.lpx · 更新成功 · +7 / -9

<details>
<summary>展开差异（+7 / -9）</summary>

```diff
@@ -2,23 +2,21 @@
 #!desc=没有广告的哔哩哔哩更值得干杯。
 #!author=RuCu6[https://github.com/RuCu6], kokoryh[https://github.com/kokoryh], 可莉🅥[https://gitlab.com/lodepuly/vpn_tool]
 #!icon=https://rucu6.pages.dev/Icons/app/bilibili.png
+#!date=2026-12-06 23:00
-#!date=2026-12-05 20:50
 #!loon_version=3.5.1(978)
 
 [Argument]
+bsb=switch, true, false, tag=过滤「视频内」插播广告, desc=true:开启 false:关闭
+optimizeCdn=switch, true, false, tag=开启「CDN」优化（BETA）, desc=true:开启 false:关闭
-optimizeCdn=switch, false, true, tag=开启「CDN」优化（BETA）, desc=true:开启 false:关闭
 optimizeRequest=switch, true, false, tag=开启「评论区」加载优化, desc=true:开启 false:关闭
 purifyComment=switch, true, false, tag=过滤「评论区」置顶广告, desc=true:开启 false:关闭
+bsbHost=input, "bsb.prts.cc", tag=配置「空降助手」域名, desc=脚本拉取空降片段的域名
+bsbPolicy=input, "Bypass", tag=配置「空降助手」策略, desc=拉取空降片段走的策略组，DIRECT 为直连
-sponsorBlock=switch, true, false, tag=过滤「视频内」插播广告, desc=true:开启 false:关闭
-sponsorBlockHost=input, "bsb.prts.cc", tag=配置「空降助手」域名, desc=脚本拉取空降片段的域名，改域名须同步修改下方规则
 cdnHost=select, "upos-sz-mirrorcos.bilivideo.com", "upos-sz-mirrorali.bilivideo.com", "upos-sz-mirrorcosov.bilivideo.com", "upos-sz-mirroraliov.bilivideo.com", tag=配置「自定义CDN」, desc=cos:腾讯云 ali:阿里云 cosov:腾讯云海外 aliov:阿里云海外
 displayUpList=select, "show", "hide", "auto", tag=配置「最常访问」, desc=show:始终显示 hide:始终隐藏 auto:仅当列表中存在直播状态时显示
 logLevel=select, "error", "warn", "info", "debug", "off", tag=配置「日志等级」, desc=日志等级
 
 [Rule]
-# 空降助手
-DOMAIN, bsb.prts.cc, PROXY
-
 # P2P端口
 DEST-PORT,4480,REJECT-NO-DROP
 DEST-PORT,4483,REJECT-NO-DROP
@@ -114,9 +112,9 @@
 response if ${url} ~= /^https:\/\/manga\.bilibili\.com\/twirp\/comic\.v1\.(?:Comic\/AppInit|Home\/HomeFeed)\?/i then response.json.jq(".data as $data | .data[(\"activity_tab\", \"flash\", \"operate\") | select($data[.])]=null | if .data.feeds then .data.feeds |= map(select(.type | IN(15, 30) | not)) end")
 
 [Script]
+request if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.view(unite)?\.v1\.View\/ViewProgress|community\.service\.dm\.v1\.DM\/DmSegMobile)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/request.js", {${bsbHost}, ${bsbPolicy}, ${logLevel}}) with enable=${bsb}, tag="bilibili_airborne", requires_body=true, binary_body_mode=true
-request if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.view(unite)?\.v1\.View\/ViewProgress|community\.service\.dm\.v1\.DM\/DmSegMobile)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/request.js", {${sponsorBlockHost}, ${logLevel}}) with enable=${sponsorBlock}, tag="bilibili_airborne", requires_body=true, binary_body_mode=true
 request if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.viewunite\.v1\.View\/View|main\.community\.reply\.v1\.Reply\/MainList)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/request.js", {${purifyComment}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with enable=${optimizeRequest}, tag="bilibili_request", requires_body=true, binary_body_mode=true
+response if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.(?:dynamic\.v2\.Dynamic\/DynAll|playerunite\.v1\.Player\/PlayViewUnite|playurl\.v1\.PlayURL\/PlayView|show\.v1\.Popular\/Index|view(unite)?\.v1\.View\/(?:AIRelateAsync|RelatesFeed|View|ViewProgress))|community\.service\.dm\.v1\.DM\/DmView|main\.community\.reply\.v1\.Reply\/MainList|pgc\.gateway\.player\.v2\.PlayURL\/PlayView|polymer\.app\.search\.v1\.Search\/SearchAll)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/response.js", {${displayUpList}, ${purifyComment}, ${bsb}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with tag="bilibili_protobuf", requires_body=true, binary_body_mode=true
-response if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.(?:app\.(?:dynamic\.v2\.Dynamic\/DynAll|playerunite\.v1\.Player\/PlayViewUnite|playurl\.v1\.PlayURL\/PlayView|show\.v1\.Popular\/Index|view(unite)?\.v1\.View\/(?:AIRelateAsync|RelatesFeed|View|ViewProgress))|community\.service\.dm\.v1\.DM\/DmView|main\.community\.reply\.v1\.Reply\/MainList|pgc\.gateway\.player\.v2\.PlayURL\/PlayView|polymer\.app\.search\.v1\.Search\/SearchAll)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/response.js", {${displayUpList}, ${purifyComment}, ${sponsorBlock}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with tag="bilibili_protobuf", requires_body=true, binary_body_mode=true
 response if ${url} ~= /^https:\/\/(?:app\.bilibili\.com|grpc\.biliapi\.net)\/bilibili\.app\.(?:dynamic\.v2\.Dynamic\/Dyn(?:AllPersonal|Video(?:Personal))|interface\.v1\.History\/CursorV2)$/ then script("https://rucu6.pages.dev/Scripts/bilibili/response.js", {${cdnHost}, ${logLevel}}) with enable=${optimizeCdn}, tag="bilibili_cdn", requires_body=true, binary_body_mode=true
 
 # 以上为 Proto 处理, 以下为 JSON 处理
```
</details>
- Scripts/mirrors/kokoryh/bilibili.lpx · 更新成功 · +5 / -4

<details>
<summary>展开差异（+5 / -4）</summary>

```diff
@@ -13,8 +13,9 @@
 displayUpList=select,"show","hide","auto",tag=[动态]中[最常访问]的显示方式,desc=show: 始终显示；hide: 始终隐藏；auto: 仅当列表中存在直播状态时显示
 purifyComment=switch,true,tag=[评论区]过滤置顶评论广告
 optimizeRequest=switch,true,tag=优化评论区加载
+bsb=switch,true,tag=空降助手
+bsbHost=input,"bsb.prts.cc",tag=空降助手域名
+bsbPolicy=input,"DIRECT",tag=空降助手策略,desc=默认直连，建议配置为代理策略
-sponsorBlock=switch,true,tag=空降助手
-sponsorBlockHost=input,"bsb.prts.cc",tag=空降助手域名,desc=Loon用户需手动配置空降助手域名规则
 optimizeCdn=switch,false,tag=优化CDN
 cdnHost=select,"upos-sz-mirrorcos.bilivideo.com","upos-sz-mirrorali.bilivideo.com","upos-sz-mirrorcosov.bilivideo.com","upos-sz-mirroraliov.bilivideo.com",tag=自定义CDN,desc=cos: 腾讯云；ali: 阿里云；ov: 海外
 logLevel=select,"error","warn","info","debug","off",tag=日志等级
@@ -57,11 +58,11 @@
 
 [Script]
 request if ${url} ~= /^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:app\.viewunite\.v1\.View\/View|main\.community\.reply\.v1\.Reply\/MainList)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js", {${purifyComment}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, binary_body_mode=true, timeout=10, enable=${optimizeRequest}, tag="bilibili.request"
+request if ${url} ~= /^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:community\.service\.dm\.v1\.DM\/DmSegMobile|app\.view(?:unite)?\.v1\.View\/ViewProgress)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js", {${bsbHost}, ${bsbPolicy}, ${logLevel}}) with requires_body=true, binary_body_mode=true, timeout=10, enable=${bsb}, tag="bilibili.airborne"
-request if ${url} ~= /^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:community\.service\.dm\.v1\.DM\/DmSegMobile|app\.view(?:unite)?\.v1\.View\/ViewProgress)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js", {${sponsorBlockHost}, ${logLevel}}) with requires_body=true, binary_body_mode=true, timeout=10, enable=${sponsorBlock}, tag="bilibili.airborne"
 response if ${url} ~= /^https:\/\/app\.bilibili\.com\/x\/v2\/feed\/index(?:\/story)?\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js", {${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, tag="bilibili.json"
 response if ${url} ~= /^https:\/\/api\.live\.bilibili\.com\/xlive\/(?:app-interface\/v2\/index\/feed|app-room\/v1\/index\/getInfoBy(?:Room|User))\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js") with requires_body=true, tag="bilibili.live"
 response if ${url} ~= /^https:\/\/www\.bilibili\.com\/blackboard\/era\/[^?]+\.html\?/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/webpage.bilibili.js") with requires_body=true, tag="bilibili.webpage"
+response if ${url} ~= /^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:app\.(?:show\.v1\.Popular\/Index|dynamic\.v2\.Dynamic\/DynAll|view(?:unite)?\.v1\.View\/(?:View|ViewProgress|RelatesFeed|AIRelateAsync)|playurl\.v1\.PlayURL\/PlayView|playerunite\.v1\.Player\/PlayViewUnite)|polymer\.app\.search\.v1\.Search\/SearchAll|community\.service\.dm\.v1\.DM\/DmView|main\.community\.reply\.v1\.Reply\/MainList|pgc\.gateway\.player\.v2\.PlayURL\/PlayView)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.response.js", {${displayUpList}, ${purifyComment}, ${bsb}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, binary_body_mode=true, tag="bilibili.protobuf"
-response if ${url} ~= /^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:app\.(?:show\.v1\.Popular\/Index|dynamic\.v2\.Dynamic\/DynAll|view(?:unite)?\.v1\.View\/(?:View|ViewProgress|RelatesFeed|AIRelateAsync)|playurl\.v1\.PlayURL\/PlayView|playerunite\.v1\.Player\/PlayViewUnite)|polymer\.app\.search\.v1\.Search\/SearchAll|community\.service\.dm\.v1\.DM\/DmView|main\.community\.reply\.v1\.Reply\/MainList|pgc\.gateway\.player\.v2\.PlayURL\/PlayView)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.response.js", {${displayUpList}, ${purifyComment}, ${sponsorBlock}, ${optimizeCdn}, ${cdnHost}, ${logLevel}}) with requires_body=true, binary_body_mode=true, tag="bilibili.protobuf"
 response if ${url} ~= /^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.app\.(?:dynamic\.v2\.Dynamic\/Dyn(?:AllPersonal|Video(?:Personal))|interface\.v1\.History\/CursorV2)$/ then script("https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.response.js", {${cdnHost}, ${logLevel}}) with requires_body=true, binary_body_mode=true, enable=${optimizeCdn}, tag="bilibili.cdn"
 
 [MitM]
```
</details>
- Scripts/mirrors/kokoryh/bilibili.sgmodule · 更新成功 · +2 / -3

<details>
<summary>展开差异（+2 / -3）</summary>

```diff
@@ -5,7 +5,6 @@
 #!arguments-desc=动态最常访问\n- auto: 仅当列表中存在直播状态时显示\n- show: 始终显示\n- hide: 始终隐藏\n\n创作中心\n- 0: 隐藏\n- 1: 显示\n\n过滤置顶评论广告\n- 0: 关闭\n- 1: 开启\n\n优化评论区加载: 默认开启，配置为"#"时关闭\n\n空降助手: 默认开启，配置为"#"时关闭\n\n空降助手策略: 默认直连，建议配置为代理策略\n\n优化CDN: 默认开启，配置为"#"时关闭\n海外用户请手动修改自定义CDN或者关闭优化CDN功能\nupos-sz-mirrorcos.bilivideo.com (腾讯云)\nupos-sz-mirrorali.bilivideo.com (阿里云)\nupos-sz-mirrorcosov.bilivideo.com (腾讯云海外)\nupos-sz-mirroraliov.bilivideo.com (阿里云海外)\n\n屏蔽P2P: 默认开启，配置为"#"时关闭\n\n日志等级\n- 1: DEBUG\n- 2: INFO\n- 3: WARN\n- 4: ERROR\n- 5: OFF
 
 [Rule]
-DOMAIN,{{{空降助手域名}}},{{{空降助手策略}}}
 DOMAIN,dns.google,REJECT,pre-matching
 DOMAIN,api.biliapi.com,REJECT,pre-matching,extended-matching
 DOMAIN,app.biliapi.com,REJECT,pre-matching,extended-matching
@@ -35,12 +34,12 @@
 
 [Script]
 {{{优化评论区加载}}} = type=http-request,pattern=^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:app\.viewunite\.v1\.View\/View|main\.community\.reply\.v1\.Reply\/MainList)$,argument="{"purifyComment":{{{过滤置顶评论广告}}},"optimizeCdn":"{{{优化CDN}}}","cdnHost":"{{{自定义CDN}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,binary-body-mode=1,max-size=-1,engine=webview,timeout=10,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js
+{{{空降助手}}} = type=http-request,pattern=^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:community\.service\.dm\.v1\.DM\/DmSegMobile|app\.view(?:unite)?\.v1\.View\/ViewProgress)$,argument="{"bsbHost":"{{{空降助手域名}}}","bsbPolicy":"{{{空降助手策略}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,binary-body-mode=1,max-size=-1,engine=webview,timeout=10,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js
-{{{空降助手}}} = type=http-request,pattern=^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:community\.service\.dm\.v1\.DM\/DmSegMobile|app\.view(?:unite)?\.v1\.View\/ViewProgress)$,argument="{"sponsorBlockHost":"{{{空降助手域名}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,binary-body-mode=1,max-size=-1,engine=webview,timeout=10,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.request.js
 bilibili.skin = type=http-response,pattern=^https:\/\/app\.bilibili\.com\/x\/resource\/show\/skin\?,requires-body=1,max-size=-1,engine=webview,script-path=https://raw.githubusercontent.com/kokoryh/Script/master/js/bili-suit-diy.js
 bilibili.json = type=http-response,pattern=^https:\/\/app\.bilibili\.com\/x\/(?:resource\/show\/tab\/v2|v2\/(?:splash\/(?:show|event\/list2)|feed\/index(?:\/story)?|account\/(?:mine(?:\/ipad)?|myinfo)))\?,argument="{"showCreatorHub":{{{创作中心}}},"optimizeCdn":"{{{优化CDN}}}","cdnHost":"{{{自定义CDN}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,max-size=-1,engine=webview,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js
 bilibili.live = type=http-response,pattern=^https:\/\/api\.live\.bilibili\.com\/xlive\/(?:app-interface\/v2\/index\/feed|app-room\/v1\/index\/getInfoBy(?:Room|User))\?,requires-body=1,max-size=-1,engine=webview,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.json.js
 bilibili.webpage = type=http-response,pattern=^https:\/\/www\.bilibili\.com\/blackboard\/era\/[^?]+\.html\?,requires-body=1,max-size=-1,engine=webview,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/webpage.bilibili.js
+bilibili.protobuf = type=http-response,pattern=^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:app\.(?:show\.v1\.Popular\/Index|dynamic\.v2\.Dynamic\/DynAll|view(?:unite)?\.v1\.View\/(?:View|ViewProgress|RelatesFeed|AIRelateAsync)|playurl\.v1\.PlayURL\/PlayView|playerunite\.v1\.Player\/PlayViewUnite)|polymer\.app\.search\.v1\.Search\/SearchAll|community\.service\.dm\.v1\.DM\/DmView|main\.community\.reply\.v1\.Reply\/MainList|pgc\.gateway\.player\.v2\.PlayURL\/PlayView)$,argument="{"displayUpList":"{{{动态最常访问}}}","purifyComment":{{{过滤置顶评论广告}}},"bsb":"{{{空降助手}}}","optimizeCdn":"{{{优化CDN}}}","cdnHost":"{{{自定义CDN}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,binary-body-mode=1,max-size=-1,engine=webview,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.response.js
-bilibili.protobuf = type=http-response,pattern=^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.(?:app\.(?:show\.v1\.Popular\/Index|dynamic\.v2\.Dynamic\/DynAll|view(?:unite)?\.v1\.View\/(?:View|ViewProgress|RelatesFeed|AIRelateAsync)|playurl\.v1\.PlayURL\/PlayView|playerunite\.v1\.Player\/PlayViewUnite)|polymer\.app\.search\.v1\.Search\/SearchAll|community\.service\.dm\.v1\.DM\/DmView|main\.community\.reply\.v1\.Reply\/MainList|pgc\.gateway\.player\.v2\.PlayURL\/PlayView)$,argument="{"displayUpList":"{{{动态最常访问}}}","purifyComment":{{{过滤置顶评论广告}}},"sponsorBlock":"{{{空降助手}}}","optimizeCdn":"{{{优化CDN}}}","cdnHost":"{{{自定义CDN}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,binary-body-mode=1,max-size=-1,engine=webview,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.response.js
 {{{优化CDN}}} = type=http-response,pattern=^https:\/\/(?:grpc\.biliapi\.net|app\.bilibili\.com)\/bilibili\.app\.(?:dynamic\.v2\.Dynamic\/Dyn(?:AllPersonal|Video(?:Personal))|interface\.v1\.History\/CursorV2)$,argument="{"cdnHost":"{{{自定义CDN}}}","logLevel":"{{{日志等级}}}"}",requires-body=1,binary-body-mode=1,max-size=-1,engine=webview,script-path=https://raw.githubusercontent.com/kokoryh/Sparkle/refs/heads/master/dist/bilibili.protobuf.response.js
 
 [MITM]
```
</details>
- Scripts/mirrors/kokoryh/bilibili.json.js · 更新成功 · +8 / -8

<details>
<summary>展开差异（+8 / -8）</summary>

```diff
@@ -1,4 +1,4 @@
+// Built at: 2026/12/6 20:24:25
-// Built at: 2026/12/4 22:47:47
 var xe = Object.defineProperty;
 var S = (t, e, r) => () => {
   if (r) throw r[0];
@@ -166,17 +166,17 @@
   return t instanceof Uint8Array
 }
 
+function z(t) {
-function q(t) {
   return typeof t != "object" || t === null ? String(t) : t instanceof Error ? `${t.toString()} ${JSON.stringify({stack:t.stack})}` : Array.isArray(t) ? JSON.stringify(t) : typeof t.toString == "function" && t.toString !== Object.prototype.toString ? t.toString() : JSON.stringify(t)
 }
+var j = (s => (s[s.DEBUG = 1] = "DEBUG", s[s.INFO = 2] = "INFO", s[s.WARN = 3] = "WARN", s[s.ERROR = 4] = "ERROR", s[s.OFF = 5] = "OFF", s))(j || {}),
-var z = (s => (s[s.DEBUG = 1] = "DEBUG", s[s.INFO = 2] = "INFO", s[s.WARN = 3] = "WARN", s[s.ERROR = 4] = "ERROR", s[s.OFF = 5] = "OFF", s))(z || {}),
   d = class {
     static level = 4;
     static setLevel(e) {
+      this.level = Number(e) || j[e.toUpperCase()] || 4
-      this.level = Number(e) || z[e.toUpperCase()] || 4
     }
     static log(...e) {
+      console.log(e.map(r => z(r)).join(" "))
-      console.log(e.map(r => q(r)).join(" "))
     }
     static debug(...e) {
       this.level > 1 || this.log("[DEBUG]", ...e)
@@ -206,7 +206,7 @@
     name = "Abort"
   };
 
+function q(t = 0) {
-function j(t = 0) {
   throw new w(t)
 }
 var A = class {
@@ -387,7 +387,7 @@
       super.setupArgument(e), typeof $argument == "object" && Object.assign(this.argument, $argument)
     }
     fetch(e) {
+      return e.timeout = (e.timeout ?? 5) * 1e3, e.alpn = "h2", e.policy && (e.node = e.policy), super.fetch(e)
-      return e.timeout = (e.timeout ?? 5) * 1e3, e.alpn = "h2", super.fetch(e)
     }
     notify(e = "", r = "", i = "", o = {}) {
       let {
@@ -445,7 +445,7 @@
   F = async (t, e) => {
     let r = t.url.searchParams.get("s_locale") || "";
     return t.state.i18n = await re(r), e()
+  }, ie = (t, e) => (t.response.headers["bili-status-code"] !== "0" && q(), e());
-  }, ie = (t, e) => (t.response.headers["bili-status-code"] !== "0" && j(), e());
 var M = class {
   path;
   methods;
```
</details>
- Scripts/mirrors/kokoryh/bilibili.protobuf.request.js · 更新成功 · +102 / -99

<details>
<summary>展开差异（+102 / -99）</summary>

```diff
@@ -1,5 +1,5 @@
+// Built at: 2026/12/6 20:31:46
+var J = o => async (e, t) => {
-// Built at: 2026/12/5 16:57:53
-var z = o => async (e, t) => {
   let n = i => async () => {
     let r = i === o.length ? t : o[i];
     if (r) return await r(e, n(i + 1))
@@ -236,7 +236,7 @@
       super.setupArgument(e), typeof $argument == "object" && Object.assign(this.argument, $argument)
     }
     fetch(e) {
+      return e.timeout = (e.timeout ?? 5) * 1e3, e.alpn = "h2", e.policy && (e.node = e.policy), super.fetch(e)
-      return e.timeout = (e.timeout ?? 5) * 1e3, e.alpn = "h2", super.fetch(e)
     }
     notify(e = "", t = "", n = "", i = {}) {
       let {
@@ -262,7 +262,7 @@
   }
   run() {
     let e = K.createInstance();
+    J(this.middleware)(e).catch(t => e.onerror(t)).finally(() => e.end())
-    z(this.middleware)(e).catch(t => e.onerror(t)).finally(() => e.end())
   }
 };
 var Ut = (o, e) => e().then(() => {
@@ -281,12 +281,13 @@
 var Vt = Pt({
     displayUpList: "show",
     purifyComment: !0,
+    bsb: !0,
+    bsbHost: "bsb.prts.cc",
+    bsbPolicy: "DIRECT",
-    sponsorBlock: !0,
-    sponsorBlockHost: "bsb.prts.cc",
     optimizeCdn: !1,
     cdnHost: ""
   }, {
+    switchKeys: ["bsb", "optimizeCdn"]
-    switchKeys: ["sponsorBlock", "optimizeCdn"]
   }),
   ee = (o, e) => {
     o.state.biliVariant = "universal", o.state.biliVersion = 0, o.state.isDanmakuAirborneEffective = !1;
@@ -332,7 +333,7 @@
       if (!n.route) return t();
       e.state.route = !0;
       let i = n.pathAndMethod.flatMap(r => r.stack);
+      return J(i)(e, t)
-      return z(i)(e, t)
     }
   }
   notFound() {
@@ -776,7 +777,7 @@
   }
 };
 
+function b(o, e) {
-function g(o, e) {
   if (!o) throw new Error(e)
 }
 var In = 34028234663852886e22,
@@ -946,12 +947,12 @@
   o[o.NO = 0] = "NO", o[o.PACKED = 1] = "PACKED", o[o.UNPACKED = 2] = "UNPACKED"
 })(H || (H = {}));
 
+function zt(o) {
-function Jt(o) {
   var e, t, n, i;
   return o.localName = (e = o.localName) !== null && e !== void 0 ? e : Te(o.name), o.jsonName = (t = o.jsonName) !== null && t !== void 0 ? t : Te(o.name), o.repeat = (n = o.repeat) !== null && n !== void 0 ? n : H.NO, o.opt = (i = o.opt) !== null && i !== void 0 ? i : o.repeat || o.oneof ? !1 : o.kind == "message", o
 }
 
+function Jt(o) {
-function zt(o) {
   if (typeof o != "object" || o === null || !o.hasOwnProperty("oneofKind")) return !1;
   switch (typeof o.oneofKind) {
     case "string":
@@ -1002,7 +1003,7 @@
     if (t < 1) return !0;
     for (let l of r.oneofs) {
       let s = e[l];
+      if (!Jt(s)) return !1;
-      if (!zt(s)) return !1;
       if (s.oneofKind === void 0) continue;
       let a = this.fields.find(u => u.localName === s.oneofKind);
       if (!a || !this.field(s[s.oneofKind], a, n, t)) return !1
@@ -1215,17 +1216,17 @@
     }
   }
   enum(e, t, n, i) {
+    if (e[0] == "google.protobuf.NullValue" && b(t === null || t === "NULL_VALUE", `Unable to parse field ${this.info.typeName}#${n}, enum ${e[0]} only accepts null.`), t === null) return 0;
-    if (e[0] == "google.protobuf.NullValue" && g(t === null || t === "NULL_VALUE", `Unable to parse field ${this.info.typeName}#${n}, enum ${e[0]} only accepts null.`), t === null) return 0;
     switch (typeof t) {
       case "number":
+        return b(Number.isInteger(t), `Unable to parse field ${this.info.typeName}#${n}, enum can only be integral number, got ${t}.`), t;
-        return g(Number.isInteger(t), `Unable to parse field ${this.info.typeName}#${n}, enum can only be integral number, got ${t}.`), t;
       case "string":
         let r = t;
         e[2] && t.substring(0, e[2].length) === e[2] && (r = t.substring(e[2].length));
         let l = e[1][r];
+        return typeof l > "u" && i ? !1 : (b(typeof l == "number", `Unable to parse field ${this.info.typeName}#${n}, enum ${e[0]} has no value for "${t}".`), l)
-        return typeof l > "u" && i ? !1 : (g(typeof l == "number", `Unable to parse field ${this.info.typeName}#${n}, enum ${e[0]} has no value for "${t}".`), l)
     }
+    b(!1, `Unable to parse field ${this.info.typeName}#${n}, cannot parse enum value from ${typeof t}".`)
-    g(!1, `Unable to parse field ${this.info.typeName}#${n}, cannot parse enum value from ${typeof t}".`)
   }
   scalar(e, t, n, i) {
     let r;
@@ -1324,61 +1325,61 @@
           emitDefaultValues: !0
         }) : t,
         a = this.field(r, l[r.localName], s);
+      b(a !== void 0), n[t.useProtoFieldName ? r.name : r.jsonName] = a
-      g(a !== void 0), n[t.useProtoFieldName ? r.name : r.jsonName] = a
     }
     return n
   }
   field(e, t, n) {
     let i;
     if (e.kind == "map") {
+      b(typeof t == "object" && t !== null);
-      g(typeof t == "object" && t !== null);
       let r = {};
       switch (e.V.kind) {
         case "scalar":
           for (let [a, u] of Object.entries(t)) {
             let c = this.scalar(e.V.T, u, e.name, !1, !0);
+            b(c !== void 0), r[a.toString()] = c
-            g(c !== void 0), r[a.toString()] = c
           }
           break;
         case "message":
           let l = e.V.T();
           for (let [a, u] of Object.entries(t)) {
             let c = this.message(l, u, e.name, n);
+            b(c !== void 0), r[a.toString()] = c
-            g(c !== void 0), r[a.toString()] = c
           }
           break;
         case "enum":
           let s = e.V.T();
           for (let [a, u] of Object.entries(t)) {
+            b(u === void 0 || typeof u == "number");
-            g(u === void 0 || typeof u == "number");
             let c = this.enum(s, u, e.name, !1, !0, n.enumAsInteger);
+            b(c !== void 0), r[a.toString()] = c
-            g(c !== void 0), r[a.toString()] = c
           }
           break
       }(n.emitDefaultValues || Object.keys(r).length > 0) && (i = r)
     } else if (e.repeat) {
+      b(Array.isArray(t));
-      g(Array.isArray(t));
       let r = [];
       switch (e.kind) {
         case "scalar":
           for (let a = 0; a < t.length; a++) {
             let u = this.scalar(e.T, t[a], e.name, e.opt, !0);
+            b(u !== void 0), r.push(u)
-            g(u !== void 0), r.push(u)
           }
           break;
         case "enum":
           let l = e.T();
           for (let a = 0; a < t.length; a++) {
+            b(t[a] === void 0 || typeof t[a] == "number");
-            g(t[a] === void 0 || typeof t[a] == "number");
             let u = this.enum(l, t[a], e.name, e.opt, !0, n.enumAsInteger);
+            b(u !== void 0), r.push(u)
-            g(u !== void 0), r.push(u)
           }
           break;
         case "message":
           let s = e.T();
           for (let a = 0; a < t.length; a++) {
             let u = this.message(s, t[a], e.name, n);
+            b(u !== void 0), r.push(u)
-            g(u !== void 0), r.push(u)
           }
           break
       }(n.emitDefaultValues || r.length > 0 || n.emitDefaultValues) && (i = r)
@@ -1398,17 +1399,17 @@
   enum(e, t, n, i, r, l) {
     if (e[0] == "google.protobuf.NullValue") return !r && !i ? void 0 : null;
     if (t === void 0) {
+      b(i);
-      g(i);
       return
     }
+    if (!(t === 0 && !r && !i)) return b(typeof t == "number"), b(Number.isInteger(t)), l || !e[1].hasOwnProperty(t) ? t : e[2] ? e[2] + e[1][t] : e[1][t]
-    if (!(t === 0 && !r && !i)) return g(typeof t == "number"), g(Number.isInteger(t)), l || !e[1].hasOwnProperty(t) ? t : e[2] ? e[2] + e[1][t] : e[1][t]
   }
   message(e, t, n, i) {
     return t === void 0 ? i.emitDefaultValues ? null : void 0 : e.internalJsonWrite(t, i)
   }
   scalar(e, t, n, i, r) {
     if (t === void 0) {
+      b(i);
-      g(i);
       return
     }
     let l = r || i;
@@ -1423,29 +1424,29 @@
       case f.FLOAT:
         $(t);
       case f.DOUBLE:
+        return t === 0 ? l ? 0 : void 0 : (b(typeof t == "number"), Number.isNaN(t) ? "NaN" : t === Number.POSITIVE_INFINITY ? "Infinity" : t === Number.NEGATIVE_INFINITY ? "-Infinity" : t);
-        return t === 0 ? l ? 0 : void 0 : (g(typeof t == "number"), Number.isNaN(t) ? "NaN" : t === Number.POSITIVE_INFINITY ? "Infinity" : t === Number.NEGATIVE_INFINITY ? "-Infinity" : t);
       case f.STRING:
+        return t === "" ? l ? "" : void 0 : (b(typeof t == "string"), t);
-        return t === "" ? l ? "" : void 0 : (g(typeof t == "string"), t);
       case f.BOOL:
+        return t === !1 ? l ? !1 : void 0 : (b(typeof t == "boolean"), t);
-        return t === !1 ? l ? !1 : void 0 : (g(typeof t == "boolean"), t);
       case f.UINT64:
       case f.FIXED64:
+        b(typeof t == "number" || typeof t == "string" || typeof t == "bigint");
-        g(typeof t == "number" || typeof t == "string" || typeof t == "bigint");
         let s = I.from(t);
         return s.isZero() && !l ? void 0 : s.toString();
       case f.INT64:
       case f.SFIXED64:
       case f.SINT64:
+        b(typeof t == "number" || typeof t == "string" || typeof t == "bigint");
-        g(typeof t == "number" || typeof t == "string" || typeof t == "bigint");
         let a = B.from(t);
         return a.isZero() && !l ? void 0 : a.toString();
       case f.BYTES:
+        return b(t instanceof Uint8Array), t.byteLength ? St(t) : l ? "" : void 0
-        return g(t instanceof Uint8Array), t.byteLength ? St(t) : l ? "" : void 0
     }
   }
 };
 
+function z(o, e = O.STRING) {
-function J(o, e = O.STRING) {
   switch (o) {
     case f.BOOL:
       return !1;
@@ -1550,12 +1551,12 @@
       }
     }
     if (l === void 0) {
+      let a = z(e.K);
-      let a = J(e.K);
       l = e.K == f.BOOL ? a.toString() : a
     }
     if (s === void 0) switch (e.V.kind) {
       case "scalar":
+        s = z(e.V.T, e.V.L);
-        s = J(e.V.T, e.V.L);
         break;
       case "enum":
         s = 0;
@@ -1626,19 +1627,19 @@
         case "enum":
           let c = r.kind == "enum" ? f.INT32 : r.T;
           if (a)
+            if (b(Array.isArray(l)), a == H.PACKED) this.packed(t, c, r.no, l);
-            if (g(Array.isArray(l)), a == H.PACKED) this.packed(t, c, r.no, l);
             else
               for (let y of l) this.scalar(t, c, r.no, y, !0);
+          else l === void 0 ? b(r.opt) : this.scalar(t, c, r.no, l, s || r.opt);
-          else l === void 0 ? g(r.opt) : this.scalar(t, c, r.no, l, s || r.opt);
           break;
         case "message":
           if (a) {
+            b(Array.isArray(l));
-            g(Array.isArray(l));
             for (let y of l) this.message(t, n, r.T(), r.no, y)
           } else this.message(t, n, r.T(), r.no, l);
           break;
         case "map":
+          b(typeof l == "object" && l !== null);
-          g(typeof l == "object" && l !== null);
           for (let [y, h] of Object.entries(l)) this.mapEntry(t, n, r, y, h);
           break
       }
@@ -1658,7 +1659,7 @@
         l = Number.parseInt(i);
         break;
       case f.BOOL:
+        b(i == "true" || i == "false"), l = i == "true";
-        g(i == "true" || i == "false"), l = i == "true";
         break
     }
     switch (this.scalar(e, n.K, 1, l, !0), n.V.kind) {
@@ -1683,7 +1684,7 @@
   }
   packed(e, t, n, i) {
     if (!i.length) return;
+    b(t !== f.BYTES && t !== f.STRING), e.tag(n, d.LengthDelimited), e.fork();
-    g(t !== f.BYTES && t !== f.STRING), e.tag(n, d.LengthDelimited), e.fork();
     let [, r] = this.scalarInfo(t);
     for (let l = 0; l < i.length; l++) e[r](i[l]);
     e.join()
@@ -1756,7 +1757,7 @@
       else if (t.repeat) e[n] = [];
     else switch (t.kind) {
       case "scalar":
+        e[n] = z(t.T, t.L);
-        e[n] = J(t.T, t.L);
         break;
       case "enum":
         e[n] = 0;
@@ -1769,7 +1770,7 @@
   return e
 }
 
+function g(o, e, t) {
-function b(o, e, t) {
   let n, i = t,
     r;
   for (let l of o.fields) {
@@ -1865,15 +1866,15 @@
   Un = tn[fe] = {},
   w = class {
     constructor(e, t, n) {
+      this.defaultCheckDepth = 16, this.typeName = e, this.fields = t.map(zt), this.options = n ?? {}, Un.value = this, this.messagePrototype = Object.create(null, tn), this.refTypeCheck = new de(this), this.refJsonReader = new ce(this), this.refJsonWriter = new pe(this), this.refBinReader = new me(this), this.refBinWriter = new he(this)
-      this.defaultCheckDepth = 16, this.typeName = e, this.fields = t.map(Jt), this.options = n ?? {}, Un.value = this, this.messagePrototype = Object.create(null, tn), this.refTypeCheck = new de(this), this.refJsonReader = new ce(this), this.refJsonWriter = new pe(this), this.refBinReader = new me(this), this.refBinWriter = new he(this)
     }
     create(e) {
       let t = Xt(this);
+      return e !== void 0 && g(this, t, e), t
-      return e !== void 0 && b(this, t, e), t
     }
     clone(e) {
       let t = this.create();
+      return g(this, t, e), t
-      return b(this, t, e), t
     }
     equals(e, t) {
       return Qt(this, e, t)
@@ -1885,7 +1886,7 @@
       return this.refTypeCheck.is(e, t, !0)
     }
     mergePartial(e, t) {
+      g(this, e, t)
-      b(this, e, t)
     }
     fromBinary(e, t) {
       let n = $t(t);
@@ -1953,7 +1954,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && g(this, t, e), t
-      return e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -1998,7 +1999,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && g(this, t, e), t
-      return e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2037,7 +2038,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.tabModule = [], e !== void 0 && g(this, t, e), t
-      return t.tabModule = [], e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2083,7 +2084,7 @@
       let t = globalThis.Object.create(this.messagePrototype);
       return t.tabType = 0, t.tab = {
         oneofKind: void 0
+      }, e !== void 0 && g(this, t, e), t
-      }, e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2128,7 +2129,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.modules = [], e !== void 0 && g(this, t, e), t
-      return t.modules = [], e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2180,7 +2181,7 @@
       let t = globalThis.Object.create(this.messagePrototype);
       return t.type = 0, t.data = {
         oneofKind: void 0
+      }, e !== void 0 && g(this, t, e), t
-      }, e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2231,7 +2232,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && g(this, t, e), t
-      return e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2270,7 +2271,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.cards = [], e !== void 0 && g(this, t, e), t
-      return t.cards = [], e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2318,7 +2319,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.relateCardType = 0, t.cmStock = new Uint8Array(0), e !== void 0 && g(this, t, e), t
-      return t.relateCardType = 0, t.cmStock = new Uint8Array(0), e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2367,7 +2368,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.uri = "", t.uniqueId = "", e !== void 0 && g(this, t, e), t
-      return t.uri = "", t.uniqueId = "", e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2413,7 +2414,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.aid = "0", t.cid = "0", e !== void 0 && g(this, t, e), t
-      return t.aid = "0", t.cid = "0", e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2443,7 +2444,7 @@
     }
   },
   rn = new He,
+  ze = class extends w {
-  Je = class extends w {
     constructor() {
       super("bilibili.app.viewunite.v1.ViewProgressReply", [{
         no: 1,
@@ -2465,7 +2466,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && g(this, t, e), t
-      return e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2497,8 +2498,8 @@
       return i !== !1 && (i == !0 ? p.onWrite : i)(this.typeName, e, t), t
     }
   },
+  nt = new ze,
+  Je = class extends w {
-  nt = new Je,
-  ze = class extends w {
     constructor() {
       super("bilibili.app.viewunite.v1.VideoGuide", [{
         no: 2,
@@ -2509,7 +2510,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && g(this, t, e), t
-      return e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2535,7 +2536,7 @@
       return i !== !1 && (i == !0 ? p.onWrite : i)(this.typeName, e, t), t
     }
   },
+  Se = new Je,
-  Se = new ze,
   Xe = class extends w {
     constructor() {
       super("bilibili.app.viewunite.v1.VideoViewPoint", [{
@@ -2553,7 +2554,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.points = [], t.pointPermanent = !1, e !== void 0 && g(this, t, e), t
-      return t.points = [], t.pointPermanent = !1, e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2615,7 +2616,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.type = 0, t.from = "0", t.to = "0", t.content = "", t.cover = "", e !== void 0 && g(this, t, e), t
-      return t.type = 0, t.from = "0", t.to = "0", t.content = "", t.cover = "", e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2676,7 +2677,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.md5 = "", t.file = "", e !== void 0 && g(this, t, e), t
-      return t.md5 = "", t.file = "", e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2737,7 +2738,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.points = [], t.pointPermanent = !1, e !== void 0 && g(this, t, e), t
-      return t.points = [], t.pointPermanent = !1, e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2812,7 +2813,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.pid = "0", t.oid = "0", t.type = 0, t.segmentIndex = "0", t.ps = "0", t.pe = "0", e !== void 0 && g(this, t, e), t
-      return t.pid = "0", t.oid = "0", t.type = 0, t.segmentIndex = "0", t.ps = "0", t.pe = "0", e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2866,7 +2867,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.elems = [], e !== void 0 && g(this, t, e), t
-      return t.elems = [], e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -2994,7 +2995,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.id = "0", t.progress = 0, t.mode = 0, t.fontsize = 0, t.color = 0, t.midHash = "", t.content = "", t.ctime = "0", t.weight = 0, t.action = "", t.pool = 0, t.idStr = "", t.attr = 0, t.animation = "", t.extra = "", t.colorful = 0, t.type = 0, t.oid = "0", t.dmFrom = 0, e !== void 0 && g(this, t, e), t
-      return t.id = "0", t.progress = 0, t.mode = 0, t.fontsize = 0, t.color = 0, t.midHash = "", t.content = "", t.ctime = "0", t.weight = 0, t.action = "", t.pool = 0, t.idStr = "", t.attr = 0, t.animation = "", t.extra = "", t.colorful = 0, t.type = 0, t.oid = "0", t.dmFrom = 0, e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -3106,7 +3107,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.topReplies = [], t.mixedCards = [], t.subjectTopCards = [], e !== void 0 && g(this, t, e), t
-      return t.topReplies = [], t.mixedCards = [], t.subjectTopCards = [], e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -3156,7 +3157,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return e !== void 0 && g(this, t, e), t
-      return e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -3197,13 +3198,13 @@
         K: 9,
         V: {
           kind: "message",
+          T: () => be
-          T: () => ge
         }
       }])
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.message = "", t.urls = {}, e !== void 0 && g(this, t, e), t
-      return t.message = "", t.urls = {}, e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -3237,23 +3238,23 @@
             l = t.string();
             break;
           case 2:
+            s = be.internalBinaryRead(t, t.uint32(), n);
-            s = ge.internalBinaryRead(t, t.uint32(), n);
             break;
           default:
             throw new globalThis.Error("unknown map entry field for bilibili.main.community.reply.v1.Content.urls")
         }
       }
+      e[l ?? ""] = s ?? be.create()
-      e[l ?? ""] = s ?? ge.create()
     }
     internalBinaryWrite(e, t, n) {
       e.message !== "" && t.tag(1, d.LengthDelimited).string(e.message);
+      for (let r of globalThis.Object.keys(e.urls)) t.tag(5, d.LengthDelimited).fork().tag(1, d.LengthDelimited).string(r), t.tag(2, d.LengthDelimited).fork(), be.internalBinaryWrite(e.urls[r], t, n), t.join().join();
-      for (let r of globalThis.Object.keys(e.urls)) t.tag(5, d.LengthDelimited).fork().tag(1, d.LengthDelimited).string(r), t.tag(2, d.LengthDelimited).fork(), ge.internalBinaryWrite(e.urls[r], t, n), t.join().join();
       let i = n.writeUnknownFields;
       return i !== !1 && (i == !0 ? p.onWrite : i)(this.typeName, e, t), t
     }
   },
   ct = new yt,
+  bt = class extends w {
-  gt = class extends w {
     constructor() {
       super("bilibili.main.community.reply.v1.Url", [{
         no: 1,
@@ -3274,7 +3275,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.title = "", t.appName = "", t.appPackageName = "", e !== void 0 && g(this, t, e), t
-      return t.title = "", t.appName = "", t.appPackageName = "", e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -3306,8 +3307,8 @@
       return i !== !1 && (i == !0 ? p.onWrite : i)(this.typeName, e, t), t
     }
   },
+  be = new bt,
+  gt = class extends w {
-  ge = new gt,
-  bt = class extends w {
     constructor() {
       super("bilibili.main.community.reply.v1.SubjectTopCard", [{
         no: 1,
@@ -3318,7 +3319,7 @@
     }
     create(e) {
       let t = globalThis.Object.create(this.messagePrototype);
+      return t.type = 0, e !== void 0 && g(this, t, e), t
-      return t.type = 0, e !== void 0 && b(this, t, e), t
     }
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
@@ -3344,17 +3345,19 @@
       return i !== !1 && (i == !0 ? p.onWrite : i)(this.typeName, e, t), t
     }
   },
+  pt = new gt;
-  pt = new bt;
 
 function sn(o, e, t = "") {
   return t = t !== "0" ? t : "", o.fetch({
     method: "get",
+    url: `https://${o.argument.bsbHost}/api/skipSegments?videoID=${e}&cid=${t}&category=sponsor`,
-    url: `https://${o.argument.sponsorBlockHost}/api/skipSegments?videoID=${e}&cid=${t}&category=sponsor`,
     headers: {
+      "accept-encoding": "gzip, deflate, br",
       origin: "https://github.com/kokoryh/Sparkle/blob/master/release/surge/module/bilibili.sgmodule",
       "x-ext-version": "1.0.0"
     },
+    timeout: 3,
+    policy: o.argument.bsbPolicy
-    timeout: 3
   })
 }
 
@@ -3546,7 +3549,7 @@
       solution: A
     } = P.dash;
     return Array.isArray(D) && D.forEach(V => y(V, k)), Array.isArray(j) && j.forEach(V => y(V, k)), Array.isArray(M?.audio) && M.audio.forEach(V => y(V, k)), A && Object.values(A).forEach(V => {
+      Array.isArray(V?.video) && V.video.forEach(gn => y(gn, k))
-      Array.isArray(V?.video) && V.video.forEach(bn => y(bn, k))
     }), T.searchParams.set("player_preload", JSON.stringify(P)), T.href
   }
   return {
@@ -3571,7 +3574,7 @@
   return o.filter(i => n.includes(i.relateCardType) || i.cmStock.length || i.basicInfo?.uniqueId ? !1 : (e && i.basicInfo && (i.basicInfo.uri = un(i.basicInfo.uri, t)), !0))
 }
 var It = async (o, e) => {
+  if (o.state.isDanmakuAirborneEffective) return await ge(o, 1), e();
-  if (o.state.isDanmakuAirborneEffective) return await be(o, 1), e();
   let t = o.request.bodyBytes,
     n = t[0] ? q(t.subarray(5)) : t.subarray(5),
     i = rn.fromBinary(n),
@@ -3580,17 +3583,17 @@
       cid: l
     } = i,
     s = kt(r);
+  return await Promise.all([ge(o, 1), yn(o, s, l)]), e()
-  return await Promise.all([be(o, 1), yn(o, s, l)]), e()
 }, dn = (o, e) => {
   let t = nt.fromBinary(o.response.bodyBytes);
+  return t.dm = void 0, o.argument.bsb && (o.state.isDanmakuAirborneEffective && t.chronos && bn(t.chronos, o.state.biliVariant), o.state.segments && o.state.videoDuration && (t.videoGuide || (t.videoGuide = {}), t.videoGuide.videoPoint || (t.videoGuide.videoPoint = {
-  return t.dm = void 0, o.argument.sponsorBlock && (o.state.isDanmakuAirborneEffective && t.chronos && gn(t.chronos, o.state.biliVariant), o.state.segments && o.state.videoDuration && (t.videoGuide || (t.videoGuide = {}), t.videoGuide.videoPoint || (t.videoGuide.videoPoint = {
     points: [],
     pointPermanent: !0
   }), t.videoGuide.videoPoint.points = Bt(t.videoGuide.videoPoint.points, o.state.segments, o.state.videoDuration), t.videoGuide.videoPoint.pointPermanent = !0)), o.response.bodyBytes = nt.toBinary(t), e()
 };
 var cn = (o, e) => {
   let t = rt.fromBinary(o.response.bodyBytes);
+  return t.videoGuide = void 0, o.argument.bsb && (o.state.isDanmakuAirborneEffective && t.chronos && bn(t.chronos, o.state.biliVariant), o.state.segments && o.state.videoDuration && (t.points = Bt(t.points, o.state.segments, o.state.videoDuration), t.pointPermanent = !0)), o.response.bodyBytes = rt.toBinary(t), e()
-  return t.videoGuide = void 0, o.argument.sponsorBlock && (o.state.isDanmakuAirborneEffective && t.chronos && gn(t.chronos, o.state.biliVariant), o.state.segments && o.state.videoDuration && (t.points = Bt(t.points, o.state.segments, o.state.videoDuration), t.pointPermanent = !0)), o.response.bodyBytes = rt.toBinary(t), e()
 };
 var pn = async (o, e) => {
   o.state.isDanmakuAirborneEffective || Y();
@@ -3602,7 +3605,7 @@
     pid: r,
     oid: l
   } = i, s = kt(r);
+  if (await Promise.all([ge(o, 1), yn(o, s, l)]), o.state.segments) return e()
-  if (await Promise.all([be(o, 1), yn(o, s, l)]), o.state.segments) return e()
 }, mn = (o, e) => {
   let t = ft.fromBinary(o.response.bodyBytes);
   return o.state.segments && t.elems.push(...Mn(o.state.segments)), o.response.bodyBytes = ft.toBinary(t), e()
@@ -3651,8 +3654,8 @@
   }
   return o.response.bodyBytes = Rt.toBinary(t), e()
 };
+var Nt = async (o, e) => (await ge(o), e());
+async function ge(o, e = 2) {
-var Nt = async (o, e) => (await be(o), e());
-async function be(o, e = 2) {
   let {
     method: t,
     url: n,
@@ -3714,7 +3717,7 @@
   }
 }
 
+function bn(o, e) {
-function gn(o, e) {
   let t = {
       universal: "d13207cab74487d06c6383c92f80f355",
       hd2: "e5a968f1a5055bbe5c12e67b100a6dcb",
```
</details>
- Scripts/mirrors/kokoryh/bilibili.protobuf.response.js · 更新成功 · +62 / -61

<details>
<summary>展开差异（+62 / -61）</summary>

```diff
@@ -1,4 +1,4 @@
+// Built at: 2026/12/6 20:31:46
-// Built at: 2026/12/5 16:57:53
 var ae = a => async (e, t) => {
   let i = r => async () => {
     let n = r === a.length ? t : a[r];
@@ -237,7 +237,7 @@
       super.setupArgument(e), typeof $argument == "object" && Object.assign(this.argument, $argument)
     }
     fetch(e) {
+      return e.timeout = (e.timeout ?? 5) * 1e3, e.alpn = "h2", e.policy && (e.node = e.policy), super.fetch(e)
-      return e.timeout = (e.timeout ?? 5) * 1e3, e.alpn = "h2", super.fetch(e)
     }
     notify(e = "", t = "", i = "", r = {}) {
       let {
@@ -269,25 +269,26 @@
 var ki = (a, e) => e().then(() => {
   a.state.type = "response"
 });
+var Ri = async (a, e) => {
-var Bi = async (a, e) => {
   let t = a.response.bodyBytes;
   a.response.bodyBytes = t[0] ? Le(t.subarray(5)) : t.subarray(5), await e(), t = a.response.bodyBytes;
   let i = t.length,
     r = new Uint8Array(5 + i);
   r[0] = 0, r[1] = i >>> 24, r[2] = i >>> 16 & 255, r[3] = i >>> 8 & 255, r[4] = i & 255, r.set(t, 5), a.response.bodyBytes = r
 };
+var Bi = (a, e) => (t, i) => (t.setupArgument(a), e?.switchKeys && e.switchKeys.forEach(r => {
-var Ri = (a, e) => (t, i) => (t.setupArgument(a), e?.switchKeys && e.switchKeys.forEach(r => {
   t.argument[r] = !!(t.argument[r] && t.argument[r] !== "#")
 }), V.setLevel(String(t.argument.logLevel)), V.debug("[Argument]", t.argument), i());
+var Ii = Bi({
-var Ii = Ri({
     displayUpList: "show",
     purifyComment: !0,
+    bsb: !0,
+    bsbHost: "bsb.prts.cc",
+    bsbPolicy: "DIRECT",
-    sponsorBlock: !0,
-    sponsorBlockHost: "bsb.prts.cc",
     optimizeCdn: !1,
     cdnHost: ""
   }, {
+    switchKeys: ["bsb", "optimizeCdn"]
-    switchKeys: ["sponsorBlock", "optimizeCdn"]
   }),
   Se = (a, e) => {
     a.state.biliVariant = "universal", a.state.biliVersion = 0, a.state.isDanmakuAirborneEffective = !1;
@@ -625,7 +626,7 @@
     }
   };
 N.ZERO = new N(0, 0);
+var B = class a extends ge {
-var R = class a extends ge {
   static from(e) {
     if (k) switch (typeof e) {
       case "string":
@@ -677,7 +678,7 @@
     return xi(k), k.V.setInt32(0, this.lo, !0), k.V.setInt32(4, this.hi, !0), k.V.getBigInt64(0, !0)
   }
 };
+B.ZERO = new B(0, 0);
-R.ZERO = new R(0, 0);
 var Ci = {
   readUnknownField: !0,
   readerFactory: a => new ve(a)
@@ -736,14 +737,14 @@
     return e >>> 1 ^ -(e & 1)
   }
   int64() {
+    return new B(...this.varint64())
-    return new R(...this.varint64())
   }
   uint64() {
     return new N(...this.varint64())
   }
   sint64() {
     let [e, t] = this.varint64(), i = -(e & 1);
+    return e = (e >>> 1 | (t & 1) << 31) ^ i, t = t >>> 1 ^ i, new B(e, t)
-    return e = (e >>> 1 | (t & 1) << 31) ^ i, t = t >>> 1 ^ i, new R(e, t)
   }
   bool() {
     let [e, t] = this.varint64();
@@ -759,7 +760,7 @@
     return new N(this.sfixed32(), this.sfixed32())
   }
   sfixed64() {
+    return new B(this.sfixed32(), this.sfixed32())
-    return new R(this.sfixed32(), this.sfixed32())
   }
   float() {
     return this.view.getFloat32((this.pos += 4) - 4, !0)
@@ -881,7 +882,7 @@
   sfixed64(e) {
     let t = new Uint8Array(8),
       i = new DataView(t.buffer),
+      r = B.from(e);
-      r = R.from(e);
     return i.setInt32(0, r.lo, !0), i.setInt32(4, r.hi, !0), this.raw(t)
   }
   fixed64(e) {
@@ -891,11 +892,11 @@
     return i.setInt32(0, r.lo, !0), i.setInt32(4, r.hi, !0), this.raw(t)
   }
   int64(e) {
+    let t = B.from(e);
-    let t = R.from(e);
     return ye(t.lo, t.hi, this.buf), this
   }
   sint64(e) {
+    let t = B.from(e),
-    let t = R.from(e),
       i = t.hi >> 31,
       r = t.lo << 1 ^ i,
       n = (t.hi << 1 | t.lo >>> 31) ^ i;
@@ -1116,7 +1117,7 @@
       return a.toString()
   }
 }
+var Re = class {
-var Be = class {
   constructor(e) {
     this.info = e
   }
@@ -1269,9 +1270,9 @@
         case c.INT64:
         case c.SFIXED64:
         case c.SINT64:
+          if (e === null) return W(B.ZERO, i);
-          if (e === null) return W(R.ZERO, i);
           if (typeof e != "number" && typeof e != "string") break;
+          return W(B.from(e), i);
-          return W(R.from(e), i);
         case c.FIXED64:
         case c.UINT64:
           if (e === null) return W(N.ZERO, i);
@@ -1305,7 +1306,7 @@
     this.assert(!1, r + (n ? " - " + n : ""), e)
   }
 };
+var Be = class {
-var Re = class {
   constructor(e) {
     var t;
     this.fields = (t = e.fields) !== null && t !== void 0 ? t : []
@@ -1438,7 +1439,7 @@
       case c.SFIXED64:
       case c.SINT64:
         b(typeof t == "number" || typeof t == "string" || typeof t == "bigint");
+        let l = B.from(t);
-        let l = R.from(t);
         return l.isZero() && !d ? void 0 : l.toString();
       case c.BYTES:
         return b(t instanceof Uint8Array), t.byteLength ? Vi(t) : d ? "" : void 0
@@ -1456,7 +1457,7 @@
     case c.INT64:
     case c.SFIXED64:
     case c.SINT64:
+      return W(B.ZERO, e);
-      return W(R.ZERO, e);
     case c.DOUBLE:
     case c.FLOAT:
       return 0;
@@ -1517,8 +1518,8 @@
           } else s[w] = l.T().internalBinaryRead(e, e.uint32(), i, s[w]);
           break;
         case "map":
+          let [h, R] = this.mapEntry(l, e, i);
+          s[w][h] = R;
-          let [h, B] = this.mapEntry(l, e, i);
-          s[w][h] = B;
           break
       }
     }
@@ -1713,7 +1714,7 @@
         i = f.Bit32, r = "float";
         break;
       case c.INT64:
+        d = n || B.from(t).isZero(), r = "int64";
-        d = n || R.from(t).isZero(), r = "int64";
         break;
       case c.UINT64:
         d = n || N.from(t).isZero(), r = "uint64";
@@ -1731,13 +1732,13 @@
         i = f.Bit32, r = "sfixed32";
         break;
       case c.SFIXED64:
+        d = n || B.from(t).isZero(), i = f.Bit64, r = "sfixed64";
-        d = n || R.from(t).isZero(), i = f.Bit64, r = "sfixed64";
         break;
       case c.SINT32:
         r = "sint32";
         break;
       case c.SINT64:
+        d = n || B.from(t).isZero(), r = "sint64";
-        d = n || R.from(t).isZero(), r = "sint64";
         break
     }
     return [i, r, n || d]
@@ -1866,7 +1867,7 @@
   Er = Ji[we] = {},
   m = class {
     constructor(e, t, i) {
+      this.defaultCheckDepth = 16, this.typeName = e, this.fields = t.map($i), this.options = i ?? {}, Er.value = this, this.messagePrototype = Object.create(null, Ji), this.refTypeCheck = new ke(this), this.refJsonReader = new Re(this), this.refJsonWriter = new Be(this), this.refBinReader = new Ie(this), this.refBinWriter = new Ne(this)
-      this.defaultCheckDepth = 16, this.typeName = e, this.fields = t.map($i), this.options = i ?? {}, Er.value = this, this.messagePrototype = Object.create(null, Ji), this.refTypeCheck = new ke(this), this.refJsonReader = new Be(this), this.refJsonWriter = new Re(this), this.refBinReader = new Ie(this), this.refBinWriter = new Ne(this)
     }
     create(e) {
       let t = _i(this);
@@ -2916,7 +2917,7 @@
       return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
     }
   },
+  Bt = new gt,
-  Rt = new gt,
   wt = class extends m {
     constructor() {
       super("bilibili.pgc.gateway.player.v2.ViewInfo", [{
@@ -3002,7 +3003,7 @@
     }
   },
   ht = new kt,
+  Rt = class extends m {
-  Bt = class extends m {
     constructor() {
       super("bilibili.pgc.gateway.player.v2.CastTips", [{
         no: 1,
@@ -3047,7 +3048,7 @@
       return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
     }
   },
+  bt = new Rt;
-  bt = new Bt;
 var Xi = (t => (t[t.TAB_NONE = 0] = "TAB_NONE", t[t.TAB_INTRODUCTION = 1] = "TAB_INTRODUCTION", t))(Xi || {}),
   Yt = (l => (l[l.UNKNOWN = 0] = "UNKNOWN", l[l.UGC_HEADLINE = 3] = "UGC_HEADLINE", l[l.ACTIVITY = 18] = "ACTIVITY", l[l.RELATED_RECOMMEND = 28] = "RELATED_RECOMMEND", l[l.PAY_BAR = 29] = "PAY_BAR", l[l.SPECIALTAG = 37] = "SPECIALTAG", l[l.MERCHANDISE = 55] = "MERCHANDISE", l[l.VIDEO_MENTIONS = 63] = "VIDEO_MENTIONS", l))(Yt || {}),
   Zt = (o => (o[o.CARD_TYPE_UNKNOWN = 0] = "CARD_TYPE_UNKNOWN", o[o.AV = 1] = "AV", o[o.GAME = 4] = "GAME", o[o.CM_TYPE = 5] = "CM_TYPE", o[o.LIVE = 6] = "LIVE", o[o.AI_RECOMMEND = 7] = "AI_RECOMMEND", o[o.COURSE = 11] = "COURSE", o))(Zt || {}),
@@ -4198,7 +4199,7 @@
 var Ln = (n => (n[n.DYN_NONE = 0] = "DYN_NONE", n[n.AV = 2] = "AV", n[n.AD = 15] = "AD", n[n.LIVE_RCMD = 18] = "LIVE_RCMD", n[n.UGC_SEASON = 20] = "UGC_SEASON", n))(Ln || {}),
   zi = (t => (t[t.MODULE_NONE = 0] = "MODULE_NONE", t[t.MODULE_DYNAMIC = 4] = "MODULE_DYNAMIC", t))(zi || {}),
   Yi = (t => (t[t.MDL_DYN_ARCHIVE = 0] = "MDL_DYN_ARCHIVE", t[t.MDL_DYN_UGC_SEASON = 14] = "MDL_DYN_UGC_SEASON", t))(Yi || {}),
+  Rn = class extends m {
-  Bn = class extends m {
     constructor() {
       super("bilibili.app.dynamic.v2.DynAllReply", [{
         no: 1,
@@ -4252,8 +4253,8 @@
       return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
     }
   },
+  An = new Rn,
+  Bn = class extends m {
-  An = new Bn,
-  Rn = class extends m {
     constructor() {
       super("bilibili.app.dynamic.v2.DynamicList", [{
         no: 1,
@@ -4291,7 +4292,7 @@
       return r !== !1 && (r == !0 ? p.onWrite : r)(this.typeName, e, t), t
     }
   },
+  cn = new Bn,
-  cn = new Rn,
   In = class extends m {
     constructor() {
       super("bilibili.app.dynamic.v2.DynamicItem", [{
@@ -5664,37 +5665,37 @@
     };
 
   function o(h) {
+    let R = h.hostname,
-    let B = h.hostname,
       T = h.pathname,
       x = h.href;
     if (T.startsWith("/upgcxcode/")) {
       let A = h.searchParams.get("os") || "";
+      return a.includes(R) || t.includes(A) ? "PCDN" : i.test(x) ? R.includes("mirror") ? "MIRROR" : "OS" : "PCDN"
-      return a.includes(B) || t.includes(A) ? "PCDN" : i.test(x) ? B.includes("mirror") ? "MIRROR" : "OS" : "PCDN"
     }
+    return r.test(x) ? "MCDN" : e.some(A => R.endsWith(A)) && T.startsWith("/v1/resource/") ? (V.info(`[Bilibili] Forcing proxy for CDN url: ${h}`), "MCDN") : (V.info(`[Bilibili] Unknown CDN type, url: ${h}`), "UNKNOWN")
-    return r.test(x) ? "MCDN" : e.some(A => B.endsWith(A)) && T.startsWith("/v1/resource/") ? (V.info(`[Bilibili] Forcing proxy for CDN url: ${h}`), "MCDN") : (V.info(`[Bilibili] Unknown CDN type, url: ${h}`), "UNKNOWN")
   }
 
+  function l(h, R) {
+    return h.protocol = "http:", h.port = "", h.host = R, h.href
-  function l(h, B) {
-    return h.protocol = "http:", h.port = "", h.host = B, h.href
   }
 
   function s(h) {
+    let R = new URL("http://proxy-tf-all-ws.bilivideo.com/");
+    return R.searchParams.set("url", h.href), R.href
-    let B = new URL("http://proxy-tf-all-ws.bilivideo.com/");
-    return B.searchParams.set("url", h.href), B.href
   }
 
+  function u(h, R, T) {
+    return R === "PCDN" || R === "MIRROR" && n.test(h.hostname) ? l(h, T) : R === "MCDN" ? s(h) : h.href
-  function u(h, B, T) {
-    return B === "PCDN" || B === "MIRROR" && n.test(h.hostname) ? l(h, T) : B === "MCDN" ? s(h) : h.href
   }
 
+  function w(h, R) {
-  function w(h, B) {
     let T = "base_url" in h,
       x = T ? [h.base_url, ...h.backup_url] : [h.baseUrl, ...h.backupUrl],
       [A, ...ee] = x.map(F => {
         let $ = new URL(F),
           C = o($);
         return {
+          url: u($, C, R),
-          url: u($, C, B),
           priority: d[C]
         }
       }).sort((F, $) => F.priority - $.priority).map(({
@@ -5704,16 +5705,16 @@
   }
 
   function g(h) {
+    let R = h.searchParams.get("player_preload");
+    if (!R) return null;
-    let B = h.searchParams.get("player_preload");
-    if (!B) return null;
     try {
+      return JSON.parse(R)
-      return JSON.parse(B)
     } catch {
       return null
     }
   }
 
+  function P(h, R) {
-  function P(h, B) {
     if (!h?.startsWith("bilibili:")) return h;
     let T = new URL(h),
       x = g(T);
@@ -5724,8 +5725,8 @@
       dolby: F,
       solution: $
     } = x.dash;
+    return Array.isArray(A) && A.forEach(C => w(C, R)), Array.isArray(ee) && ee.forEach(C => w(C, R)), Array.isArray(F?.audio) && F.audio.forEach(C => w(C, R)), $ && Object.values($).forEach(C => {
+      Array.isArray(C?.video) && C.video.forEach(Nr => w(Nr, R))
-    return Array.isArray(A) && A.forEach(C => w(C, B)), Array.isArray(ee) && ee.forEach(C => w(C, B)), Array.isArray(F?.audio) && F.audio.forEach(C => w(C, B)), $ && Object.values($).forEach(C => {
-      Array.isArray(C?.video) && C.video.forEach(Nr => w(Nr, B))
     }), T.searchParams.set("player_preload", JSON.stringify(x)), T.href
   }
   return {
@@ -5762,11 +5763,11 @@
   })
 }
 var ir = (a, e) => {
+    let t = Bt.fromBinary(a.response.bodyBytes);
-    let t = Rt.fromBinary(a.response.bodyBytes);
     return t.viewInfo && (t.viewInfo.tryWatchPromptBar = void 0), t.playExtConf?.castTips && (t.playExtConf.castTips = {
       code: 0,
       message: ""
+    }), a.response.bodyBytes = Bt.toBinary(t), e()
-    }), a.response.bodyBytes = Rt.toBinary(t), e()
   },
   rr = (a, e) => {
     let t = Qt.fromBinary(a.response.bodyBytes);
@@ -5794,7 +5795,7 @@
 }
 var dr = (a, e) => {
     let t = nn.fromBinary(a.response.bodyBytes);
+    return t.dm = void 0, a.argument.bsb && (a.state.isDanmakuAirborneEffective && t.chronos && Ir(t.chronos, a.state.biliVariant), a.state.segments && a.state.videoDuration && (t.videoGuide || (t.videoGuide = {}), t.videoGuide.videoPoint || (t.videoGuide.videoPoint = {
-    return t.dm = void 0, a.argument.sponsorBlock && (a.state.isDanmakuAirborneEffective && t.chronos && Ir(t.chronos, a.state.biliVariant), a.state.segments && a.state.videoDuration && (t.videoGuide || (t.videoGuide = {}), t.videoGuide.videoPoint || (t.videoGuide.videoPoint = {
       points: [],
       pointPermanent: !0
     }), t.videoGuide.videoPoint.points = mi(t.videoGuide.videoPoint.points, a.state.segments, a.state.videoDuration), t.videoGuide.videoPoint.pointPermanent = !0)), a.response.bodyBytes = nn.toBinary(t), e()
@@ -5813,7 +5814,7 @@
 }
 var cr = (a, e) => {
     let t = pn.fromBinary(a.response.bodyBytes);
+    return t.videoGuide = void 0, a.argument.bsb && (a.state.isDanmakuAirborneEffective && t.chronos && Ir(t.chronos, a.state.biliVariant), a.state.segments && a.state.videoDuration && (t.points = mi(t.points, a.state.segments, a.state.videoDuration), t.pointPermanent = !0)), a.response.bodyBytes = pn.toBinary(t), e()
-    return t.videoGuide = void 0, a.argument.sponsorBlock && (a.state.isDanmakuAirborneEffective && t.chronos && Ir(t.chronos, a.state.biliVariant), a.state.segments && a.state.videoDuration && (t.points = mi(t.points, a.state.segments, a.state.videoDuration), t.pointPermanent = !0)), a.response.bodyBytes = pn.toBinary(t), e()
   },
   yr = (a, e) => {
     let t = zn.fromBinary(a.response.bodyBytes);
@@ -5896,14 +5897,14 @@
       return !0
     }), a.response.bodyBytes = Gn.toBinary(r), e()
   },
+  Rr = (a, e) => {
-  Br = (a, e) => {
     let {
       optimizeCdn: t,
       cdnHost: i
     } = a.argument, r = fi.fromBinary(a.response.bodyBytes), n = /_ad_?/;
     return r.item = r.item.filter(d => n.test(d.linktype) ? !1 : (t && (d.uri = M(d.uri, i)), !0)), a.response.bodyBytes = fi.toBinary(r), e()
   },
+  Br = (a, e) => {
-  Rr = (a, e) => {
     let {
       cdnHost: t
     } = a.argument, i = yi.fromBinary(a.response.bodyBytes);
@@ -5945,8 +5946,8 @@
 I.post("v2.Dynamic/DynVideo", gr);
 I.post("v2.Dynamic/DynVideoPersonal", wr);
 I.post("v1.Popular/Index", kr);
+I.post("v1.Search/SearchAll", Rr);
+I.post("v1.History/CursorV2", Br);
-I.post("v1.Search/SearchAll", Br);
-I.post("v1.History/CursorV2", Rr);
 var hi = new de;
+hi.use(ki).use(Ni).use(Ii).use(Ri).use(I.routes()).use(I.notFound());
-hi.use(ki).use(Ni).use(Ii).use(Bi).use(I.routes()).use(I.notFound());
 hi.run();
```
</details>

## 失败

无

## 统计

目录 14 · 资源 188 · 插件 22 · 脚本 148 · 其他 18
成功 188 · 新增 0 · 更新 7 · 无变化 181
下载失败 0 · 写入失败 0 · 格式化失败 0

生成时间：2026-12-10 19:42:39（北京时间 UTC+8）

## 更新

- 原始 Res/vendor/source/Peng-YM/github-private-repo.js · 新增成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -0,0 +1,35 @@
+/**
+允许引用Github私有仓库/gist中的订阅分流，重写，脚本等配置文件。❗️仅Loon & Surge可用
+@author: Peng-YM
+🛎[配置说明]
+0️⃣ 
+1. 使用Surge模块:
+https://raw.githubusercontent.com/Peng-YM/QuanX/master/Rewrites/GithubPrivate/github-private-repo.sgmodule
+2. 使用Loon插件:
+https://raw.githubusercontent.com/Peng-YM/QuanX/master/Rewrites/GithubPrivate/github-private-repo.plugin
+1️⃣ 登陆Github > 点击头像下拉菜单 > 选择Settings > 左边菜单栏选择最后一个Developer settings > 选择Personal access tokens > Generate new token > Note里面填写token名字 > ☑️下面的勾选框选择第一项repo打钩（所有子项目自动勾选）> 点击Generate token按钮保存并返回。
+2️⃣ 在BoxJS里面填入用户名（打开Github，浏览器地址栏应该会显示https://github.com/这里是你的用户名/）和上面的token。
+🔘[QX无法使用的说明]
+QX下载配置文件的请求不会触发脚本MITM重写。故无法使用。
+*/
+
+// 如果不使用BoxJS配置，可以在这里修改
+let config = {
+  username: "Peng-YM", // 用户名
+  token: "Your token", // token
+};
+
+// load user prefs from box
+const boxConfig = $persistentStore.read("github_private_repo");
+if (boxConfig) {
+  config = JSON.parse(boxConfig);
+}
+
+const username = $request.url.match(
+  /https:\/\/(?:raw|gist)\.githubusercontent\.com\/([^\/]+)\//
+)[1];
+// rewrite headers for specific user
+if (username == config.username) {
+  console.log(`ACCESSING PRIVATE REPO: ${$request.url}`);
+  $done({ headers: {...$request.headers, Authorization: `token ${config.token}`} });
+} else $done({});

  ```
  </details>
- 处理 Res/vendor/parsed/Peng-YM/github-private-repo.js · 新增成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -0,0 +1,37 @@
+/**
+允许引用Github私有仓库/gist中的订阅分流，重写，脚本等配置文件。❗️仅Loon & Surge可用
+@author: Peng-YM
+🛎[配置说明]
+0️⃣ 
+1. 使用Surge模块:
+https://raw.githubusercontent.com/Peng-YM/QuanX/master/Rewrites/GithubPrivate/github-private-repo.sgmodule
+2. 使用Loon插件:
+https://raw.githubusercontent.com/Peng-YM/QuanX/master/Rewrites/GithubPrivate/github-private-repo.plugin
+1️⃣ 登陆Github > 点击头像下拉菜单 > 选择Settings > 左边菜单栏选择最后一个Developer settings > 选择Personal access tokens > Generate new token > Note里面填写token名字 > ☑️下面的勾选框选择第一项repo打钩（所有子项目自动勾选）> 点击Generate token按钮保存并返回。
+2️⃣ 在BoxJS里面填入用户名（打开Github，浏览器地址栏应该会显示https://github.com/这里是你的用户名/）和上面的token。
+🔘[QX无法使用的说明]
+QX下载配置文件的请求不会触发脚本MITM重写。故无法使用。
+*/
+
+// 如果不使用BoxJS配置，可以在这里修改
+let config = {
+  username: "Peng-YM", // 用户名
+  token: "Your token" // token
+};
+
+// load user prefs from box
+const boxConfig = $persistentStore.read("github_private_repo");
+if (boxConfig) {
+  config = JSON.parse(boxConfig);
+}
+
+const username = $request.url.match(
+  /https:\/\/(?:raw|gist)\.githubusercontent\.com\/([^\/]+)\//
+)[1];
+// rewrite headers for specific user
+if (username == config.username) {
+  console.log(`ACCESSING PRIVATE REPO: ${$request.url}`);
+  $done({
+    headers: { ...$request.headers, Authorization: `token ${config.token}` }
+  });
+} else $done({});

  ```
  </details>
- 原始 Res/vendor/source/Peng-YM/github-private-repo.plugin · 新增成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -0,0 +1,11 @@
+#!name=GitHub Private Access
+#!desc=GitHub 访问私有仓库
+#!author=Peng-YM
+#!icon=https://raw.githubusercontent.com/Koolson/Qure/master/IconSet/Color/GitHub.png
+#!homepage=https://t.me/cool_scripts/147
+
+[MITM]
+hostname = raw.githubusercontent.com, gist.githubusercontent.com
+
+[Script]
+http-request ^https?:\/\/(raw|gist)\.githubusercontent.com, requires-body=0, script-path=https://raw.githubusercontent.com/Peng-YM/QuanX/master/Rewrites/GithubPrivate/github-private-repo.js, tag=Github Private

  ```
  </details>
- 处理 Res/vendor/parsed/Peng-YM/github-private-repo.plugin · 新增成功
  <details>
  <summary>展开差异</summary>

  ```diff
--- 旧版
+++ 新版
@@ -0,0 +1,11 @@
+#!name=GitHub Private Access
+#!desc=GitHub 访问私有仓库
+#!author=Peng-YM
+#!icon=https://raw.githubusercontent.com/Koolson/Qure/master/IconSet/Color/GitHub.png
+#!homepage=https://t.me/cool_scripts/147
+
+[MITM]
+hostname = raw.githubusercontent.com, gist.githubusercontent.com
+
+[Script]
+http-request ^https?:\/\/(raw|gist)\.githubusercontent.com, requires-body=0, script-path=https://raw.githubusercontent.com/Peng-YM/QuanX/master/Rewrites/GithubPrivate/github-private-repo.js, tag=Github Private

  ```
  </details>

## 失败

- Res/vendor/source/test/testA.js · 格式化失败，处理目录保留原始下载内容
- Res/vendor/source/test/testB.js · 格式化失败，处理目录保留原始下载内容

## 统计

目录 16 · 资源 204 · 插件 33 · 脚本 154 · 其他 17
新增 2 · 更新 0 · 删除 0 · 无变化 202
下载失败 0 · 写入失败 0 · 格式化失败 2

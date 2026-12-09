## 更新

- Scripts/sources/Hey-sayiwanna/Txvideoad.ipad.v1.21.js · 更新成功 · +5 / -5

<details>
<summary>展开差异（+5 / -5）</summary>

```diff
@@ -358,7 +358,7 @@
     function enc(v) {
       const a = [];
       while (v >= 128) {
+        a.push(v % 128 | 128);
-        a.push((v % 128) | 128);
         v = Math.floor(v / 128);
       }
       a.push(v);
@@ -728,7 +728,7 @@
           for (let i = 0; i < nc; i++) cl[CLO[i]] = bits(3);
           const ch = huff(cl, 19),
             ls = new Uint8Array(nl + nd);
+          for (let i = 0; i < nl + nd; ) {
-          for (let i = 0; i < nl + nd;) {
             const s = dec(ch);
             if (s < 16) ls[i++] = s;
             else {
@@ -846,7 +846,7 @@
   function ev(v) {
     const a = [];
     while (v >= 128) {
+      a.push(v % 128 | 128);
-      a.push((v % 128) | 128);
       v = Math.floor(v / 128);
     }
     a.push(v);
@@ -1548,8 +1548,8 @@
     if (typeof $argument === "object" && $argument !== null) {
       return Boolean(
         $argument.own_splash &&
+          $argument.own_splash !== "0" &&
+          $argument.own_splash !== "false",
-        $argument.own_splash !== "0" &&
-        $argument.own_splash !== "false",
       );
     }
     return !/(?:^|&)own_splash=(?:0|false)(?:&|$)/.test(
```
</details>
- Scripts/sources/Hey-sayiwanna/Txvideoad.surge.v1.21.js · 更新成功 · +3 / -3

<details>
<summary>展开差异（+3 / -3）</summary>

```diff
@@ -251,7 +251,7 @@
           for (let i = 0; i < nc; i++) cl[CLO[i]] = bits(3);
           const ch = huff(cl, 19),
             ls = new Uint8Array(nl + nd);
+          for (let i = 0; i < nl + nd; ) {
-          for (let i = 0; i < nl + nd;) {
             const s = dec(ch);
             if (s < 16) ls[i++] = s;
             else {
@@ -380,7 +380,7 @@
   function ev(v) {
     const a = [];
     while (v >= 128) {
+      a.push(v % 128 | 128);
-      a.push((v % 128) | 128);
       v = Math.floor(v / 128);
     }
     a.push(v);
@@ -740,7 +740,7 @@
     function enc(v) {
       const a = [];
       while (v >= 128) {
+        a.push(v % 128 | 128);
-        a.push((v % 128) | 128);
         v = Math.floor(v / 128);
       }
       a.push(v);
```
</details>
- Scripts/sources/Hey-sayiwanna/WeiboPure.v19.js · 更新成功 · +5 / -5

<details>
<summary>展开差异（+5 / -5）</summary>

```diff
@@ -2272,9 +2272,9 @@
   function shouldKeepComment(d) {
     return Boolean(
       d &&
+        typeof d === "object" &&
+        !isAd(d) &&
+        !isCommentBotOrOfficialJunk(d.user),
-      typeof d === "object" &&
-      !isAd(d) &&
-      !isCommentBotOrOfficialJunk(d.user),
     );
   }
 
@@ -2284,8 +2284,8 @@
     if (/^(?:超话社区|微博视频|微博开新年|微博热搜)$/.test(nm)) return true;
     return Boolean(
       args.clean_ai &&
+        (/(?:微博智搜|罗伯特)/.test(nm) ||
+          (user.extend && user.extend.ai_type === 1)),
-      (/(?:微博智搜|罗伯特)/.test(nm) ||
-        (user.extend && user.extend.ai_type === 1)),
     );
   }
 
```
</details>
- Scripts/sources/Hey-sayiwanna/WeiboPure.v20.js · 更新成功 · +5 / -5

<details>
<summary>展开差异（+5 / -5）</summary>

```diff
@@ -2398,9 +2398,9 @@
   function shouldKeepComment(d) {
     return Boolean(
       d &&
+        typeof d === "object" &&
+        !isAd(d) &&
+        !isCommentBotOrOfficialJunk(d.user),
-      typeof d === "object" &&
-      !isAd(d) &&
-      !isCommentBotOrOfficialJunk(d.user),
     );
   }
 
@@ -2410,8 +2410,8 @@
     if (/^(?:超话社区|微博视频|微博开新年|微博热搜)$/.test(nm)) return true;
     return Boolean(
       args.clean_ai &&
+        (/(?:微博智搜|罗伯特)/.test(nm) ||
+          (user.extend && user.extend.ai_type === 1)),
-      (/(?:微博智搜|罗伯特)/.test(nm) ||
-        (user.extend && user.extend.ai_type === 1)),
     );
   }
 
```
</details>
- Scripts/sources/KOP-XIAO/resource-parser.js · 更新成功 · +3 / -3

<details>
<summary>展开差异（+3 / -3）</summary>

```diff
@@ -3984,7 +3984,7 @@
   if (!/^(?:(?:[0-9a-f]{2})+|[0-9a-f]{2}(?::[0-9a-f]{2})+)$/i.test(value))
     return null;
   var hex = value.replace(/:/g, "").toLowerCase();
+  for (var i = 0; i < hex.length; ) {
-  for (var i = 0; i < hex.length;) {
     var bytes = parseInt(hex.slice(i, i + 2), 16);
     i += 2 * (1 + bytes);
     if (!bytes || i > hex.length) return null;
@@ -4908,7 +4908,7 @@
   var options = Object.create(null);
   var field = /[ \t]*([a-z][\w-]*)[ \t]*=[ \t]*/iy;
   var separator = /,[ \t]*[a-z][\w-]*[ \t]*=/iy;
+  for (var cursor = 0; cursor < text.length; ) {
-  for (var cursor = 0; cursor < text.length;) {
     field.lastIndex = cursor;
     var match = field.exec(text);
     if (!match) NodeInvalid("Surge 脚本参数无效");
@@ -7155,7 +7155,7 @@
     depth = 0,
     start = 1;
   tokens.lastIndex = start;
+  for (var token; (token = tokens.exec(text)); ) {
-  for (var token; (token = tokens.exec(text));) {
     var part = token[0];
     if (depth == 0 && (part == "," || part == "]")) {
       var record = text.slice(start, token.index).trim();
```
</details>
- Scripts/sources/Maasea/youtube.response.js · 更新成功 · +92 / -91

<details>
<summary>展开差异（+92 / -91）</summary>

```diff
@@ -78,6 +78,7 @@
             j = 0,
             M = -1;
           k < C;
+
         ) {
           for (
             U = k <= de ? 32 : (C - k) | 0;
@@ -414,7 +415,7 @@
   }
   function Ge(l, e) {
     if (l >= 0) {
+      for (; l > 127; ) (e.push((l & 127) | 128), (l = l >>> 7));
-      for (; l > 127;) (e.push((l & 127) | 128), (l = l >>> 7));
       e.push(l);
     } else {
       for (let t = 0; t < 9; t++) (e.push((l & 127) | 128), (l = l >> 7));
@@ -624,7 +625,7 @@
       let t = this.pos;
       switch (e) {
         case f.Varint:
+          for (; this.buf[this.pos++] & 128; );
-          for (; this.buf[this.pos++] & 128;);
           break;
         case f.Bit64:
           this.pos += 4;
@@ -637,7 +638,7 @@
           break;
         case f.StartGroup:
           let i;
+          for (; (i = this.tag()[1]) !== f.EndGroup; ) this.skip(i);
-          for (; (i = this.tag()[1]) !== f.EndGroup;) this.skip(i);
           break;
         default:
           throw new Error("cant skip wire type " + e);
@@ -781,7 +782,7 @@
       );
     }
     uint32(e) {
+      for (X(e); e > 127; ) (this.buf.push((e & 127) | 128), (e = e >>> 7));
-      for (X(e); e > 127;) (this.buf.push((e & 127) | 128), (e = e >>> 7));
       return (this.buf.push(e), this);
     }
     int32(e) {
@@ -1597,7 +1598,7 @@
     read(e, t, n, i) {
       this.prepare();
       let r = i === void 0 ? e.len : e.pos + i;
+      for (; e.pos < r; ) {
-      for (; e.pos < r;) {
         let [c, o] = e.tag(),
           s = this.fieldNoToField.get(c);
         if (!s) {
@@ -1627,7 +1628,7 @@
               let N = a[B];
               if (o == f.LengthDelimited && w != p.STRING && w != p.BYTES) {
                 let k = e.uint32() + e.pos;
+                for (; e.pos < k; ) N.push(this.scalar(e, w, b));
-                for (; e.pos < k;) N.push(this.scalar(e, w, b));
               } else N.push(this.scalar(e, w, b));
             } else a[B] = this.scalar(e, w, b);
             break;
@@ -1650,7 +1651,7 @@
         r = t.pos + i,
         c,
         o;
+      for (; t.pos < r; ) {
-      for (; t.pos < r;) {
         let [s, a] = t.tag();
         switch (s) {
           case 1:
@@ -2098,7 +2099,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2141,7 +2142,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2190,7 +2191,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 6:
@@ -2241,7 +2242,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2289,7 +2290,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2338,7 +2339,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2428,7 +2429,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 58173949:
@@ -2508,7 +2509,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2551,7 +2552,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 58174010:
@@ -2601,7 +2602,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 4:
@@ -2654,7 +2655,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2711,7 +2712,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 50195462:
@@ -2799,7 +2800,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2847,7 +2848,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 153515154:
@@ -2902,7 +2903,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 172660663:
@@ -2953,7 +2954,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -3019,7 +3020,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 168777401:
@@ -3069,7 +3070,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 5:
@@ -3124,7 +3125,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 465160965:
@@ -3174,7 +3175,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 4:
@@ -3230,7 +3231,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -3278,7 +3279,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 183314536:
@@ -3328,7 +3329,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -3366,7 +3367,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 5:
@@ -3421,7 +3422,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 51431404:
@@ -3477,7 +3478,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -3521,7 +3522,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 3:
@@ -3585,7 +3586,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 7:
@@ -3644,7 +3645,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 51779735:
@@ -3694,7 +3695,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -3744,7 +3745,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 4:
@@ -3812,7 +3813,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 50195462:
@@ -3877,7 +3878,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 2:
@@ -3920,7 +3921,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -3968,7 +3969,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 139608561:
@@ -4017,7 +4018,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 8:
@@ -4076,7 +4077,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -4119,7 +4120,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 139970731:
@@ -4169,7 +4170,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 12:
@@ -4220,7 +4221,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 4:
@@ -4277,7 +4278,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 117866661:
@@ -4333,7 +4334,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -4377,7 +4378,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 318370163:
@@ -4443,7 +4444,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -4497,7 +4498,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 7:
@@ -4597,7 +4598,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 84813246:
@@ -4647,7 +4648,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 4:
@@ -4696,7 +4697,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 21:
@@ -4767,7 +4768,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 151635310:
@@ -4822,7 +4823,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 64657230:
@@ -4882,7 +4883,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -4932,7 +4933,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -4992,7 +4993,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -5128,7 +5129,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -5172,7 +5173,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 51621377:
@@ -5260,7 +5261,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -5346,7 +5347,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -5445,12 +5446,12 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 2:
               if (s === f.LengthDelimited)
+                for (let B = e.int32() + e.pos; e.pos < B; )
-                for (let B = e.int32() + e.pos; e.pos < B;)
                   r.captionTrackIndices.push(e.int32());
               else r.captionTrackIndices.push(e.int32());
               break;
@@ -5522,7 +5523,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -5575,7 +5576,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 424701016:
@@ -5655,7 +5656,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 6:
@@ -5718,7 +5719,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 88478200:
@@ -5796,7 +5797,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -5887,7 +5888,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 2:
@@ -5954,7 +5955,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -5997,7 +5998,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 61331416:
@@ -6059,7 +6060,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 2:
@@ -6157,7 +6158,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 81212182:
@@ -6205,7 +6206,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -6254,7 +6255,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -6308,7 +6309,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -6347,7 +6348,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -6391,7 +6392,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 2:
@@ -6448,7 +6449,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -6498,7 +6499,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 16:
@@ -6551,7 +6552,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 6:
@@ -6649,7 +6650,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 138536474:
@@ -6704,7 +6705,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 146311580:
@@ -6769,7 +6770,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -6847,7 +6848,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -6900,7 +6901,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 4:
@@ -6946,7 +6947,7 @@
   }
   function ce(l, e, t) {
     let n = l != null && typeof l == "object" ? [l] : [];
+    for (; n.length; ) {
-    for (; n.length;) {
       let i = n.pop();
       for (let r of Object.keys(i)) {
         if (r === e && t(i)) return;
@@ -7021,7 +7022,7 @@
       i = new Int32Array(256).fill(n + 1);
     for (let c = 0; c < n; c++) i[e[c]] = n - c;
     let r = 0;
+    for (; r <= t - n; ) {
-    for (; r <= t - n;) {
       if (
         l[r] === e[0] &&
         l[r + 1] === e[1] &&
```
</details>
- Scripts/sources/RuCu6/request_gholts.js · 更新成功 · +1 / -1

<details>
<summary>展开差异（+1 / -1）</summary>

```diff
@@ -37,7 +37,7 @@
   function varint(value) {
     const bytes = [];
     do {
+      bytes.push(value % 128 | (value > 127 ? 128 : 0));
-      bytes.push((value % 128) | (value > 127 ? 128 : 0));
       value = Math.floor(value / 128);
     } while (value);
     return new Uint8Array(bytes);
```
</details>
- Scripts/sources/RuCu6/response_gholts.js · 更新成功 · +1 / -1

<details>
<summary>展开差异（+1 / -1）</summary>

```diff
@@ -298,7 +298,7 @@
   function varint(value) {
     const bytes = [];
     do {
+      bytes.push(value % 128 | (value > 127 ? 128 : 0));
-      bytes.push((value % 128) | (value > 127 ? 128 : 0));
       value = Math.floor(value / 128);
     } while (value);
     return new Uint8Array(bytes);
```
</details>
- Scripts/sources/RuCu6/ump_gholts.js · 更新成功 · +8 / -6

<details>
<summary>展开差异（+8 / -6）</summary>

```diff
@@ -220,7 +220,7 @@
   function varint(value) {
     const bytes = [];
     do {
+      bytes.push(value % 128 | (value > 127 ? 128 : 0));
-      bytes.push((value % 128) | (value > 127 ? 128 : 0));
       value = Math.floor(value / 128);
     } while (value);
     return new Uint8Array(bytes);
@@ -2377,10 +2377,12 @@
     */
   function createUmpPrimitives() {
     function abytes(value, ...lengths) {
+      if (
+        !(
+          value instanceof Uint8Array ||
+          (ArrayBuffer.isView(value) && value.constructor.name === "Uint8Array")
+        )
+      )
-      if (!(
-        value instanceof Uint8Array ||
-        (ArrayBuffer.isView(value) && value.constructor.name === "Uint8Array")
-      ))
         throw new Error("Uint8Array expected");
       if (lengths.length && !lengths.includes(value.length))
         throw new Error("Invalid byte length: " + value.length);
@@ -2601,7 +2603,7 @@
         update(data) {
           const { view, buffer } = this;
           const len = data.length;
+          for (let pos = 0; pos < len; ) {
-          for (let pos = 0; pos < len;) {
             const take = Math.min(64 - this.pos, len - pos);
             if (take === 64) {
               const dataView = createView2(data);
```
</details>
- Scripts/sources/RuCu6/music163.js · 更新成功 · +66 / -48

<details>
<summary>展开差异（+66 / -48）</summary>

```diff
@@ -1082,7 +1082,7 @@
                   )
                     n.push(i.charAt((s >>> (6 * (3 - o))) & 63));
                 var c = i.charAt(64);
+                if (c) for (; n.length % 4; ) n.push(c);
-                if (c) for (; n.length % 4;) n.push(c);
                 return n.join("");
               },
               parse: function (t) {
@@ -1151,7 +1151,7 @@
                   )
                     a.push(n.charAt((o >>> (6 * (3 - c))) & 63));
                 var l = n.charAt(64);
+                if (l) for (; a.length % 4; ) a.push(l);
-                if (l) for (; a.length % 4;) a.push(l);
                 return a.join("");
               },
               parse: function (t, e) {
@@ -1492,7 +1492,7 @@
               function r(t) {
                 return (4294967296 * (t - (0 | t))) | 0;
               }
+              for (var i = 2, n = 0; n < 64; )
-              for (var i = 2, n = 0; n < 64;)
                 (t(i) &&
                   (n < 8 && (o[n] = r(e.pow(i, 0.5))),
                   (c[n] = r(e.pow(i, 1 / 3))),
@@ -2157,6 +2157,7 @@
                     c = i.keySize,
                     l = i.iterations;
                   o.length < c;
+
                 ) {
                   (r && a.update(r), (r = a.update(t).finalize(e)), a.reset());
                   for (var h = 1; h < l; h++) ((r = a.finalize(r)), a.reset());
@@ -3902,6 +3903,7 @@
                   h = r.keySize,
                   d = r.iterations;
                 c.length < h;
+
               ) {
                 var u = i.update(e).finalize(s);
                 i.reset();
@@ -4585,7 +4587,7 @@
 var Gt = l(h.exports);
 function Xt(t) {
   let e = t.length;
+  for (; --e >= 0; ) t[e] = 0;
-  for (; --e >= 0;) t[e] = 0;
 }
 const Kt = 256,
   Vt = 286,
@@ -4692,6 +4694,7 @@
       n <= t.heap_len &&
       (n < t.heap_len && ke(e, t.heap[n + 1], t.heap[n], t.depth) && n++,
       !ke(e, i, t.heap[n], t.depth));
+
     )
       ((t.heap[r] = t.heap[n]), (r = n), (n <<= 1));
     t.heap[r] = i;
@@ -4734,7 +4737,7 @@
       0 !== r[2 * s]
         ? ((t.heap[++t.heap_len] = l = s), (t.depth[s] = 0))
         : (r[2 * s + 1] = 0);
+    for (; t.heap_len < 2; )
-    for (; t.heap_len < 2;)
       ((c = t.heap[++t.heap_len] = l < 2 ? ++l : 0),
         (r[2 * c] = 1),
         (t.depth[c] = 0),
@@ -4790,14 +4793,14 @@
               a && (t.static_len += _ * (n[2 * h + 1] + f))));
         if (0 !== p) {
           do {
+            for (u = c - 1; 0 === t.bl_count[u]; ) u--;
-            for (u = c - 1; 0 === t.bl_count[u];) u--;
             (t.bl_count[u]--,
               (t.bl_count[u + 1] += 2),
               t.bl_count[c]--,
               (p -= 2));
           } while (p > 0);
           for (u = c; 0 !== u; u--)
+            for (h = t.bl_count[u]; 0 !== h; )
-            for (h = t.bl_count[u]; 0 !== h;)
               ((d = t.heap[--l]),
                 d > i ||
                   (r[2 * d + 1] !== u &&
@@ -4950,10 +4953,10 @@
             for (ce[i] = n << 7, t = 0; t < 1 << (te[i] - 7); t++)
               ae[256 + n++] = i;
           for (e = 0; e <= Jt; e++) a[e] = 0;
+          for (t = 0; t <= 143; ) ((ie[2 * t + 1] = 8), t++, a[8]++);
+          for (; t <= 255; ) ((ie[2 * t + 1] = 9), t++, a[9]++);
+          for (; t <= 279; ) ((ie[2 * t + 1] = 7), t++, a[7]++);
+          for (; t <= 287; ) ((ie[2 * t + 1] = 8), t++, a[8]++);
-          for (t = 0; t <= 143;) ((ie[2 * t + 1] = 8), t++, a[8]++);
-          for (; t <= 255;) ((ie[2 * t + 1] = 9), t++, a[9]++);
-          for (; t <= 279;) ((ie[2 * t + 1] = 7), t++, a[7]++);
-          for (; t <= 287;) ((ie[2 * t + 1] = 8), t++, a[8]++);
           for (be(ie, 287, a), t = 0; t < qt; t++)
             ((ne[2 * t + 1] = 5), (ne[2 * t] = me(t, 5)));
           ((he = new le(ie, Qt, 257, Vt, Jt)),
@@ -4999,7 +5002,7 @@
   let n = 65535 & t,
     a = (t >>> 16) & 65535,
     s = 0;
+  for (; 0 !== r; ) {
-  for (; 0 !== r;) {
     ((s = r > 2e3 ? 2e3 : r), (r -= s));
     do {
       ((n = (n + e[i++]) | 0), (a = (a + n) | 0));
@@ -5104,7 +5107,7 @@
   ur = (t) => 2 * t - (t > 4 ? 9 : 0),
   fr = (t) => {
     let e = t.length;
+    for (; --e >= 0; ) t[e] = 0;
-    for (; --e >= 0;) t[e] = 0;
   },
   _r = (t) => {
     let e,
@@ -5247,6 +5250,7 @@
           n++,
           t.insert--,
           !(t.lookahead + t.insert < 3));
+
         );
     } while (t.lookahead < or && 0 !== t.strm.avail_in);
   },
@@ -5744,7 +5748,7 @@
       if (r.gzhead.extra) {
         let e = r.pending,
           i = (65535 & r.gzhead.extra.length) - r.gzindex;
+        for (; r.pending + i > r.pending_buf_size; ) {
-        for (; r.pending + i > r.pending_buf_size;) {
           let n = r.pending_buf_size - r.pending;
           if (
             (r.pending_buf.set(
@@ -5985,7 +5989,11 @@
     const a = t.avail_in,
       s = t.next_in,
       o = t.input;
+    for (
+      t.avail_in = r, t.next_in = 0, t.input = e, kr(i);
+      i.lookahead >= 3;
+
+    ) {
-    for (t.avail_in = r, t.next_in = 0, t.input = e, kr(i); i.lookahead >= 3;) {
       let t = i.strstart,
         e = i.lookahead - 2;
       do {
@@ -6015,7 +6023,7 @@
 const Nr = (t, e) => Object.prototype.hasOwnProperty.call(t, e);
 var Tr = function (t) {
     const e = Array.prototype.slice.call(arguments, 1);
+    for (; e.length; ) {
-    for (; e.length;) {
       const r = e.shift();
       if (r) {
         if ("object" != typeof r) throw new TypeError(r + "must be non-object");
@@ -6100,7 +6108,7 @@
       return new TextDecoder().decode(t.subarray(0, e));
     let i, n;
     const a = new Array(2 * r);
+    for (n = 0, i = 0; i < r; ) {
-    for (n = 0, i = 0; i < r;) {
       let e = t[i++];
       if (e < 128) {
         a[n++] = e;
@@ -6109,7 +6117,7 @@
       let s = Hr[e];
       if (s > 4) ((a[n++] = 65533), (i += s - 1));
       else {
+        for (e &= 2 === s ? 31 : 3 === s ? 15 : 7; s > 1 && i < r; )
-        for (e &= 2 === s ? 31 : 3 === s ? 15 : 7; s > 1 && i < r;)
           ((e = (e << 6) | (63 & t[i++])), s--);
         s > 1
           ? (a[n++] = 65533)
@@ -6134,7 +6142,7 @@
   Ir = (t, e) => {
     (e = e || t.length) > t.length && (e = t.length);
     let r = e - 1;
+    for (; r >= 0 && 128 == (192 & t[r]); ) r--;
-    for (; r >= 0 && 128 == (192 & t[r]);) r--;
     return r < 0 || 0 === r ? e : r + Hr[t[r]] > e ? r : e;
   };
 var $r = function () {
@@ -6230,6 +6238,7 @@
       r.next_in = 0,
       r.avail_in = r.input.length;
     ;
+
   )
     if (
       (0 === r.avail_out &&
@@ -6328,6 +6337,7 @@
               ((u += A[r++] << f), (f += 8), (u += A[r++] << f), (f += 8)),
             m = p[u & w];
           ;
+
         ) {
           if (
             ((b = m >>> 24),
@@ -6383,7 +6393,7 @@
                 } while (--b);
                 ((k = n - y), (x = S));
               }
+              for (; v > 2; )
-              for (; v > 2;)
                 ((S[n++] = x[k++]),
                   (S[n++] = x[k++]),
                   (S[n++] = x[k++]),
@@ -6506,7 +6516,7 @@
     do {
       ((h -= l), (n[f + (A >> y) + h] = (z << 24) | (R << 16) | D));
     } while (0 !== h);
+    for (l = 1 << (p - 1); A & l; ) l >>= 1;
-    for (l = 1 << (p - 1); A & l;) l >>= 1;
     if ((0 !== l ? ((A &= l - 1), (A += l)) : (A = 0), g++, 0 === --E[p])) {
       if (p === m) break;
       p = e[r + s[g]];
@@ -6515,6 +6525,7 @@
       for (
         0 === y && (y = b), f += w, v = p - y, k = 1 << v;
         v + y < m && ((k -= E[v + y]), !(k <= 0));
+
       )
         (v++, (k <<= 1));
       if (((x += 1 << v), (1 === t && x > 852) || (2 === t && x > 592)))
@@ -6653,11 +6664,11 @@
     if (Ui) {
       ((Pi = new Int32Array(512)), (Hi = new Int32Array(32)));
       let e = 0;
+      for (; e < 144; ) t.lens[e++] = 8;
+      for (; e < 256; ) t.lens[e++] = 9;
+      for (; e < 280; ) t.lens[e++] = 7;
+      for (; e < 288; ) t.lens[e++] = 8;
+      for (li(1, t.lens, 0, 288, Pi, 0, t.work, { bits: 9 }), e = 0; e < 32; )
-      for (; e < 144;) t.lens[e++] = 8;
-      for (; e < 256;) t.lens[e++] = 9;
-      for (; e < 280;) t.lens[e++] = 7;
-      for (; e < 288;) t.lens[e++] = 8;
-      for (li(1, t.lens, 0, 288, Pi, 0, t.work, { bits: 9 }), e = 0; e < 32;)
         t.lens[e++] = 5;
       (li(2, t.lens, 0, 32, Hi, 0, t.work, { bits: 5 }), (Ui = !1));
     }
@@ -6745,7 +6756,7 @@
             r.mode = Ai;
             break;
           }
+          for (; h < 16; ) {
-          for (; h < 16;) {
             if (0 === o) break t;
             (o--, (l += i[a++] << h), (h += 8));
           }
@@ -6789,7 +6800,7 @@
             (h = 0));
           break;
         case 16181:
+          for (; h < 16; ) {
-          for (; h < 16;) {
             if (0 === o) break t;
             (o--, (l += i[a++] << h), (h += 8));
           }
@@ -6811,7 +6822,7 @@
             (h = 0),
             (r.mode = 16182));
         case 16182:
+          for (; h < 32; ) {
-          for (; h < 32;) {
             if (0 === o) break t;
             (o--, (l += i[a++] << h), (h += 8));
           }
@@ -6827,7 +6838,7 @@
             (h = 0),
             (r.mode = 16183));
         case 16183:
+          for (; h < 16; ) {
-          for (; h < 16;) {
             if (0 === o) break t;
             (o--, (l += i[a++] << h), (h += 8));
           }
@@ -6842,7 +6853,7 @@
             (r.mode = 16184));
         case 16184:
           if (1024 & r.flags) {
+            for (; h < 16; ) {
-            for (; h < 16;) {
               if (0 === o) break t;
               (o--, (l += i[a++] << h), (h += 8));
             }
@@ -6918,7 +6929,7 @@
           r.mode = 16188;
         case 16188:
           if (512 & r.flags) {
+            for (; h < 16; ) {
-            for (; h < 16;) {
               if (0 === o) break t;
               (o--, (l += i[a++] << h), (h += 8));
             }
@@ -6933,7 +6944,7 @@
             (r.mode = xi));
           break;
         case 16189:
+          for (; h < 32; ) {
-          for (; h < 32;) {
             if (0 === o) break t;
             (o--, (l += i[a++] << h), (h += 8));
           }
@@ -6957,7 +6968,7 @@
             ((l >>>= 7 & h), (h -= 7 & h), (r.mode = zi));
             break;
           }
+          for (; h < 3; ) {
-          for (; h < 3;) {
             if (0 === o) break t;
             (o--, (l += i[a++] << h), (h += 8));
           }
@@ -6980,7 +6991,7 @@
           ((l >>>= 2), (h -= 2));
           break;
         case 16193:
+          for (l >>>= 7 & h, h -= 7 & h; h < 32; ) {
-          for (l >>>= 7 & h, h -= 7 & h; h < 32;) {
             if (0 === o) break t;
             (o--, (l += i[a++] << h), (h += 8));
           }
@@ -7008,7 +7019,7 @@
           r.mode = xi;
           break;
         case 16196:
+          for (; h < 14; ) {
-          for (; h < 14;) {
             if (0 === o) break t;
             (o--, (l += i[a++] << h), (h += 8));
           }
@@ -7029,14 +7040,14 @@
           }
           ((r.have = 0), (r.mode = 16197));
         case 16197:
+          for (; r.have < r.ncode; ) {
+            for (; h < 3; ) {
-          for (; r.have < r.ncode;) {
-            for (; h < 3;) {
               if (0 === o) break t;
               (o--, (l += i[a++] << h), (h += 8));
             }
             ((r.lens[z[r.have++]] = 7 & l), (l >>>= 3), (h -= 3));
           }
+          for (; r.have < 19; ) r.lens[z[r.have++]] = 0;
-          for (; r.have < 19;) r.lens[z[r.have++]] = 0;
           if (
             ((r.lencode = r.lendyn),
             (r.lenbits = 7),
@@ -7050,7 +7061,7 @@
           }
           ((r.have = 0), (r.mode = 16198));
         case 16198:
+          for (; r.have < r.nlen + r.ndist; ) {
-          for (; r.have < r.nlen + r.ndist;) {
             for (
               ;
               (A = r.lencode[l & ((1 << r.lenbits) - 1)]),
@@ -7058,6 +7069,7 @@
                 (w = (A >>> 16) & 255),
                 (m = 65535 & A),
                 !(g <= h);
+
             ) {
               if (0 === o) break t;
               (o--, (l += i[a++] << h), (h += 8));
@@ -7065,7 +7077,7 @@
             if (m < 16) ((l >>>= g), (h -= g), (r.lens[r.have++] = m));
             else {
               if (16 === m) {
+                for (B = g + 2; h < B; ) {
-                for (B = g + 2; h < B;) {
                   if (0 === o) break t;
                   (o--, (l += i[a++] << h), (h += 8));
                 }
@@ -7078,7 +7090,7 @@
                   (l >>>= 2),
                   (h -= 2));
               } else if (17 === m) {
+                for (B = g + 3; h < B; ) {
-                for (B = g + 3; h < B;) {
                   if (0 === o) break t;
                   (o--, (l += i[a++] << h), (h += 8));
                 }
@@ -7089,7 +7101,7 @@
                   (l >>>= 3),
                   (h -= 3));
               } else {
+                for (B = g + 7; h < B; ) {
-                for (B = g + 7; h < B;) {
                   if (0 === o) break t;
                   (o--, (l += i[a++] << h), (h += 8));
                 }
@@ -7104,7 +7116,7 @@
                 ((t.msg = "invalid bit length repeat"), (r.mode = Ri));
                 break;
               }
+              for (; f--; ) r.lens[r.have++] = k;
-              for (; f--;) r.lens[r.have++] = k;
             }
           }
           if (r.mode === Ri) break;
@@ -7163,6 +7175,7 @@
               (w = (A >>> 16) & 255),
               (m = 65535 & A),
               !(g <= h);
+
           ) {
             if (0 === o) break t;
             (o--, (l += i[a++] << h), (h += 8));
@@ -7175,6 +7188,7 @@
                 (w = (A >>> 16) & 255),
                 (m = 65535 & A),
                 !(b + g <= h);
+
             ) {
               if (0 === o) break t;
               (o--, (l += i[a++] << h), (h += 8));
@@ -7196,7 +7210,7 @@
           ((r.extra = 15 & w), (r.mode = 16201));
         case 16201:
           if (r.extra) {
+            for (B = r.extra; h < B; ) {
-            for (B = r.extra; h < B;) {
               if (0 === o) break t;
               (o--, (l += i[a++] << h), (h += 8));
             }
@@ -7214,6 +7228,7 @@
               (w = (A >>> 16) & 255),
               (m = 65535 & A),
               !(g <= h);
+
           ) {
             if (0 === o) break t;
             (o--, (l += i[a++] << h), (h += 8));
@@ -7226,6 +7241,7 @@
                 (w = (A >>> 16) & 255),
                 (m = 65535 & A),
                 !(b + g <= h);
+
             ) {
               if (0 === o) break t;
               (o--, (l += i[a++] << h), (h += 8));
@@ -7239,7 +7255,7 @@
           ((r.offset = m), (r.extra = 15 & w), (r.mode = 16203));
         case 16203:
           if (r.extra) {
+            for (B = r.extra; h < B; ) {
-            for (B = r.extra; h < B;) {
               if (0 === o) break t;
               (o--, (l += i[a++] << h), (h += 8));
             }
@@ -7278,7 +7294,7 @@
           break;
         case zi:
           if (r.wrap) {
+            for (; h < 32; ) {
-            for (; h < 32;) {
               if (0 === o) break t;
               (o--, (l |= i[a++] << h), (h += 8));
             }
@@ -7303,7 +7319,7 @@
           r.mode = 16207;
         case 16207:
           if (r.wrap && r.flags) {
+            for (; h < 32; ) {
-            for (; h < 32;) {
               if (0 === o) break t;
               (o--, (l += i[a++] << h), (h += 8));
             }
@@ -7457,6 +7473,7 @@
       r.next_in = 0,
       r.avail_in = r.input.length;
     ;
+
   ) {
     for (
       0 === r.avail_out &&
@@ -7467,6 +7484,7 @@
           ((a = $i.inflateSetDictionary(r, n)),
           a === Gi ? (a = $i.inflate(r, s)) : a === qi && (a = Ki));
       r.avail_in > 0 && a === Xi && r.state.wrap > 0 && 0 !== t[r.next_in];
+
     )
       ($i.inflateReset(r), (a = $i.inflate(r, s)));
     switch (a) {
```
</details>
- Scripts/sources/VirgilClyne/BiliUniverse.request.bundle.js · 更新成功 · +145 / -129

<details>
<summary>展开差异（+145 / -129）</summary>

```diff
@@ -642,7 +642,7 @@
   e,
 ) {
   let t = e.length;
+  for (; --t >= 0; ) e[t] = 0;
-  for (; --t >= 0;) e[t] = 0;
 }
 const l = 256,
   c = 286,
@@ -747,6 +747,7 @@
       i <= e.heap_len &&
       (i < e.heap_len && P(t, e.heap[i + 1], e.heap[i], e.depth) && i++,
       !P(t, a, e.heap[i], e.depth));
+
     )
       ((e.heap[n] = e.heap[i]), (n = i), (i <<= 1));
     e.heap[n] = a;
@@ -789,7 +790,7 @@
       0 !== n[2 * s]
         ? ((e.heap[++e.heap_len] = c = s), (e.depth[s] = 0))
         : (n[2 * s + 1] = 0);
+    for (; e.heap_len < 2; )
-    for (; e.heap_len < 2;)
       ((l = e.heap[++e.heap_len] = c < 2 ? ++c : 0),
         (n[2 * l] = 1),
         (e.depth[l] = 0),
@@ -845,14 +846,14 @@
               r && (e.static_len += g * (i[2 * d + 1] + p))));
         if (0 !== f) {
           do {
+            for (m = l - 1; 0 === e.bl_count[m]; ) m--;
-            for (m = l - 1; 0 === e.bl_count[m];) m--;
             (e.bl_count[m]--,
               (e.bl_count[m + 1] += 2),
               e.bl_count[l]--,
               (f -= 2));
           } while (f > 0);
           for (m = l; 0 !== m; m--)
+            for (d = e.bl_count[m]; 0 !== d; )
-            for (d = e.bl_count[m]; 0 !== d;)
               ((h = e.heap[--c]),
                 h > a ||
                   (n[2 * h + 1] !== m &&
@@ -1005,10 +1006,10 @@
             for (_[a] = i << 7, e = 0; e < 1 << (m[a] - 7); e++)
               b[256 + i++] = a;
           for (t = 0; t <= u; t++) r[t] = 0;
+          for (e = 0; e <= 143; ) ((f[2 * e + 1] = 8), e++, r[8]++);
+          for (; e <= 255; ) ((f[2 * e + 1] = 9), e++, r[9]++);
+          for (; e <= 279; ) ((f[2 * e + 1] = 7), e++, r[7]++);
+          for (; e <= 287; ) ((f[2 * e + 1] = 8), e++, r[8]++);
-          for (e = 0; e <= 143;) ((f[2 * e + 1] = 8), e++, r[8]++);
-          for (; e <= 255;) ((f[2 * e + 1] = 9), e++, r[9]++);
-          for (; e <= 279;) ((f[2 * e + 1] = 7), e++, r[7]++);
-          for (; e <= 287;) ((f[2 * e + 1] = 8), e++, r[8]++);
           for (L(f, 287, r), e = 0; e < d; e++)
             ((k[2 * e + 1] = 5), (k[2 * e] = E(e, 5)));
           ((T = new v(f, h, 257, c, u)),
@@ -1054,7 +1055,7 @@
   let i = 65535 & e,
     r = (e >>> 16) & 65535,
     s = 0;
+  for (; 0 !== n; ) {
-  for (; 0 !== n;) {
     ((s = n > 2e3 ? 2e3 : n), (n -= s));
     do {
       ((i = (i + t[a++]) | 0), (r = (r + i) | 0));
@@ -1159,7 +1160,7 @@
   De = (e) => 2 * e - (e > 4 ? 9 : 0),
   xe = (e) => {
     let t = e.length;
+    for (; --t >= 0; ) e[t] = 0;
-    for (; --t >= 0;) e[t] = 0;
   },
   Se = (e) => {
     let t,
@@ -1302,6 +1303,7 @@
           i++,
           e.insert--,
           !(e.lookahead + e.insert < 3));
+
         );
     } while (e.lookahead < we && 0 !== e.strm.avail_in);
   },
@@ -1799,7 +1801,7 @@
       if (n.gzhead.extra) {
         let t = n.pending,
           a = (65535 & n.gzhead.extra.length) - n.gzindex;
+        for (; n.pending + a > n.pending_buf_size; ) {
-        for (; n.pending + a > n.pending_buf_size;) {
           let i = n.pending_buf_size - n.pending;
           if (
             (n.pending_buf.set(
@@ -2040,7 +2042,11 @@
     const r = e.avail_in,
       s = e.next_in,
       o = e.input;
+    for (
+      e.avail_in = n, e.next_in = 0, e.input = t, Pe(a);
+      a.lookahead >= 3;
+
+    ) {
-    for (e.avail_in = n, e.next_in = 0, e.input = t, Pe(a); a.lookahead >= 3;) {
       let e = a.strstart,
         t = a.lookahead - 2;
       do {
@@ -2070,7 +2076,7 @@
 const Ke = (e, t) => Object.prototype.hasOwnProperty.call(e, t);
 var Xe = function (e) {
     const t = Array.prototype.slice.call(arguments, 1);
+    for (; t.length; ) {
-    for (; t.length;) {
       const n = t.shift();
       if (n) {
         if ("object" != typeof n) throw new TypeError(n + "must be non-object");
@@ -2155,7 +2161,7 @@
       return new TextDecoder().decode(e.subarray(0, t));
     let a, i;
     const r = new Array(2 * n);
+    for (i = 0, a = 0; a < n; ) {
-    for (i = 0, a = 0; a < n;) {
       let t = e[a++];
       if (t < 128) {
         r[i++] = t;
@@ -2164,7 +2170,7 @@
       let s = qe[t];
       if (s > 4) ((r[i++] = 65533), (a += s - 1));
       else {
+        for (t &= 2 === s ? 31 : 3 === s ? 15 : 7; s > 1 && a < n; )
-        for (t &= 2 === s ? 31 : 3 === s ? 15 : 7; s > 1 && a < n;)
           ((t = (t << 6) | (63 & e[a++])), s--);
         s > 1
           ? (r[i++] = 65533)
@@ -2189,7 +2195,7 @@
   et = (e, t) => {
     (t = t || e.length) > e.length && (t = e.length);
     let n = t - 1;
+    for (; n >= 0 && 128 == (192 & e[n]); ) n--;
-    for (; n >= 0 && 128 == (192 & e[n]);) n--;
     return n < 0 || 0 === n ? t : n + qe[e[n]] > t ? n : t;
   };
 var tt = function () {
@@ -2285,6 +2291,7 @@
       n.next_in = 0,
       n.avail_in = n.input.length;
     ;
+
   )
     if (
       (0 === n.avail_out &&
@@ -2383,6 +2390,7 @@
               ((h += B[n++] << m), (m += 8), (h += B[n++] << m), (m += 8)),
             b = g[h & k];
           ;
+
         ) {
           if (
             ((y = b >>> 24),
@@ -2438,7 +2446,7 @@
                 } while (--y);
                 ((v = i - _), (T = D));
               }
+              for (; w > 2; )
-              for (; w > 2;)
                 ((D[i++] = T[v++]),
                   (D[i++] = T[v++]),
                   (D[i++] = T[v++]),
@@ -2561,7 +2569,7 @@
     do {
       ((d -= c), (i[m + (B >> _) + d] = (N << 24) | (R << 16) | U));
     } while (0 !== d);
+    for (c = 1 << (g - 1); B & c; ) c >>= 1;
-    for (c = 1 << (g - 1); B & c;) c >>= 1;
     if ((0 !== c ? ((B &= c - 1), (B += c)) : (B = 0), f++, 0 === --x[g])) {
       if (g === b) break;
       g = t[n + s[f]];
@@ -2570,6 +2578,7 @@
       for (
         0 === _ && (_ = y), m += k, w = g - _, v = 1 << w;
         w + _ < b && ((v -= x[w + _]), !(v <= 0));
+
       )
         (w++, (v <<= 1));
       if (((T += 1 << w), (1 === e && T > 852) || (2 === e && T > 592)))
@@ -2708,11 +2717,11 @@
     if (Yt) {
       ((Gt = new Int32Array(512)), (qt = new Int32Array(32)));
       let t = 0;
+      for (; t < 144; ) e.lens[t++] = 8;
+      for (; t < 256; ) e.lens[t++] = 9;
+      for (; t < 280; ) e.lens[t++] = 7;
+      for (; t < 288; ) e.lens[t++] = 8;
+      for (vt(1, e.lens, 0, 288, Gt, 0, e.work, { bits: 9 }), t = 0; t < 32; )
-      for (; t < 144;) e.lens[t++] = 8;
-      for (; t < 256;) e.lens[t++] = 9;
-      for (; t < 280;) e.lens[t++] = 7;
-      for (; t < 288;) e.lens[t++] = 8;
-      for (vt(1, e.lens, 0, 288, Gt, 0, e.work, { bits: 9 }), t = 0; t < 32;)
         e.lens[t++] = 5;
       (vt(2, e.lens, 0, 32, qt, 0, e.work, { bits: 5 }), (Yt = !1));
     }
@@ -2800,7 +2809,7 @@
             n.mode = It;
             break;
           }
+          for (; d < 16; ) {
-          for (; d < 16;) {
             if (0 === o) break e;
             (o--, (c += a[r++] << d), (d += 8));
           }
@@ -2844,7 +2853,7 @@
             (d = 0));
           break;
         case 16181:
+          for (; d < 16; ) {
-          for (; d < 16;) {
             if (0 === o) break e;
             (o--, (c += a[r++] << d), (d += 8));
           }
@@ -2866,7 +2875,7 @@
             (d = 0),
             (n.mode = 16182));
         case 16182:
+          for (; d < 32; ) {
-          for (; d < 32;) {
             if (0 === o) break e;
             (o--, (c += a[r++] << d), (d += 8));
           }
@@ -2882,7 +2891,7 @@
             (d = 0),
             (n.mode = 16183));
         case 16183:
+          for (; d < 16; ) {
-          for (; d < 16;) {
             if (0 === o) break e;
             (o--, (c += a[r++] << d), (d += 8));
           }
@@ -2897,7 +2906,7 @@
             (n.mode = 16184));
         case 16184:
           if (1024 & n.flags) {
+            for (; d < 16; ) {
-            for (; d < 16;) {
               if (0 === o) break e;
               (o--, (c += a[r++] << d), (d += 8));
             }
@@ -2973,7 +2982,7 @@
           n.mode = 16188;
         case 16188:
           if (512 & n.flags) {
+            for (; d < 16; ) {
-            for (; d < 16;) {
               if (0 === o) break e;
               (o--, (c += a[r++] << d), (d += 8));
             }
@@ -2988,7 +2997,7 @@
             (n.mode = Vt));
           break;
         case 16189:
+          for (; d < 32; ) {
-          for (; d < 32;) {
             if (0 === o) break e;
             (o--, (c += a[r++] << d), (d += 8));
           }
@@ -3012,7 +3021,7 @@
             ((c >>>= 7 & d), (d -= 7 & d), (n.mode = Wt));
             break;
           }
+          for (; d < 3; ) {
-          for (; d < 3;) {
             if (0 === o) break e;
             (o--, (c += a[r++] << d), (d += 8));
           }
@@ -3035,7 +3044,7 @@
           ((c >>>= 2), (d -= 2));
           break;
         case 16193:
+          for (c >>>= 7 & d, d -= 7 & d; d < 32; ) {
-          for (c >>>= 7 & d, d -= 7 & d; d < 32;) {
             if (0 === o) break e;
             (o--, (c += a[r++] << d), (d += 8));
           }
@@ -3063,7 +3072,7 @@
           n.mode = Vt;
           break;
         case 16196:
+          for (; d < 14; ) {
-          for (; d < 14;) {
             if (0 === o) break e;
             (o--, (c += a[r++] << d), (d += 8));
           }
@@ -3084,14 +3093,14 @@
           }
           ((n.have = 0), (n.mode = 16197));
         case 16197:
+          for (; n.have < n.ncode; ) {
+            for (; d < 3; ) {
-          for (; n.have < n.ncode;) {
-            for (; d < 3;) {
               if (0 === o) break e;
               (o--, (c += a[r++] << d), (d += 8));
             }
             ((n.lens[N[n.have++]] = 7 & c), (c >>>= 3), (d -= 3));
           }
+          for (; n.have < 19; ) n.lens[N[n.have++]] = 0;
-          for (; n.have < 19;) n.lens[N[n.have++]] = 0;
           if (
             ((n.lencode = n.lendyn),
             (n.lenbits = 7),
@@ -3105,7 +3114,7 @@
           }
           ((n.have = 0), (n.mode = 16198));
         case 16198:
+          for (; n.have < n.nlen + n.ndist; ) {
-          for (; n.have < n.nlen + n.ndist;) {
             for (
               ;
               (B = n.lencode[c & ((1 << n.lenbits) - 1)]),
@@ -3113,6 +3122,7 @@
                 (k = (B >>> 16) & 255),
                 (b = 65535 & B),
                 !(f <= d);
+
             ) {
               if (0 === o) break e;
               (o--, (c += a[r++] << d), (d += 8));
@@ -3120,7 +3130,7 @@
             if (b < 16) ((c >>>= f), (d -= f), (n.lens[n.have++] = b));
             else {
               if (16 === b) {
+                for (S = f + 2; d < S; ) {
-                for (S = f + 2; d < S;) {
                   if (0 === o) break e;
                   (o--, (c += a[r++] << d), (d += 8));
                 }
@@ -3133,7 +3143,7 @@
                   (c >>>= 2),
                   (d -= 2));
               } else if (17 === b) {
+                for (S = f + 3; d < S; ) {
-                for (S = f + 3; d < S;) {
                   if (0 === o) break e;
                   (o--, (c += a[r++] << d), (d += 8));
                 }
@@ -3144,7 +3154,7 @@
                   (c >>>= 3),
                   (d -= 3));
               } else {
+                for (S = f + 7; d < S; ) {
-                for (S = f + 7; d < S;) {
                   if (0 === o) break e;
                   (o--, (c += a[r++] << d), (d += 8));
                 }
@@ -3159,7 +3169,7 @@
                 ((e.msg = "invalid bit length repeat"), (n.mode = zt));
                 break;
               }
+              for (; m--; ) n.lens[n.have++] = v;
-              for (; m--;) n.lens[n.have++] = v;
             }
           }
           if (n.mode === zt) break;
@@ -3218,6 +3228,7 @@
               (k = (B >>> 16) & 255),
               (b = 65535 & B),
               !(f <= d);
+
           ) {
             if (0 === o) break e;
             (o--, (c += a[r++] << d), (d += 8));
@@ -3230,6 +3241,7 @@
                 (k = (B >>> 16) & 255),
                 (b = 65535 & B),
                 !(y + f <= d);
+
             ) {
               if (0 === o) break e;
               (o--, (c += a[r++] << d), (d += 8));
@@ -3251,7 +3263,7 @@
           ((n.extra = 15 & k), (n.mode = 16201));
         case 16201:
           if (n.extra) {
+            for (S = n.extra; d < S; ) {
-            for (S = n.extra; d < S;) {
               if (0 === o) break e;
               (o--, (c += a[r++] << d), (d += 8));
             }
@@ -3269,6 +3281,7 @@
               (k = (B >>> 16) & 255),
               (b = 65535 & B),
               !(f <= d);
+
           ) {
             if (0 === o) break e;
             (o--, (c += a[r++] << d), (d += 8));
@@ -3281,6 +3294,7 @@
                 (k = (B >>> 16) & 255),
                 (b = 65535 & B),
                 !(y + f <= d);
+
             ) {
               if (0 === o) break e;
               (o--, (c += a[r++] << d), (d += 8));
@@ -3294,7 +3308,7 @@
           ((n.offset = b), (n.extra = 15 & k), (n.mode = 16203));
         case 16203:
           if (n.extra) {
+            for (S = n.extra; d < S; ) {
-            for (S = n.extra; d < S;) {
               if (0 === o) break e;
               (o--, (c += a[r++] << d), (d += 8));
             }
@@ -3333,7 +3347,7 @@
           break;
         case Wt:
           if (n.wrap) {
+            for (; d < 32; ) {
-            for (; d < 32;) {
               if (0 === o) break e;
               (o--, (c |= a[r++] << d), (d += 8));
             }
@@ -3356,7 +3370,7 @@
           n.mode = 16207;
         case 16207:
           if (n.wrap && n.flags) {
+            for (; d < 32; ) {
-            for (; d < 32;) {
               if (0 === o) break e;
               (o--, (c += a[r++] << d), (d += 8));
             }
@@ -3510,6 +3524,7 @@
       n.next_in = 0,
       n.avail_in = n.input.length;
     ;
+
   ) {
     for (
       0 === n.avail_out &&
@@ -3520,6 +3535,7 @@
           ((r = tn.inflateSetDictionary(n, i)),
           r === on ? (r = tn.inflate(n, s)) : r === un && (r = cn));
       n.avail_in > 0 && r === ln && n.state.wrap > 0 && 0 !== e[n.next_in];
+
     )
       (tn.inflateReset(n), (r = tn.inflate(n, s)));
     switch (r) {
@@ -3611,7 +3627,7 @@
     let a = new Uint8Array([]),
       i = 0,
       r = 0;
+    for (; r < e.length; ) {
-    for (; r < e.length;) {
       if (r + 5 > e.length) throw new Error("Invalid gRPC-Web frame header");
       const t = e[r],
         s = xn.#u(e, r + 1);
@@ -4250,7 +4266,7 @@
 }
 function Xn(e, t) {
   if (e >= 0) {
+    for (; e > 127; ) (t.push((127 & e) | 128), (e >>>= 7));
-    for (; e > 127;) (t.push((127 & e) | 128), (e >>>= 7));
     t.push(e);
   } else {
     for (let n = 0; n < 9; n++) (t.push((127 & e) | 128), (e >>= 7));
@@ -4457,7 +4473,7 @@
     let t = this.pos;
     switch (e) {
       case zn.Varint:
+        for (; 128 & this.buf[this.pos++]; );
-        for (; 128 & this.buf[this.pos++];);
         break;
       case zn.Bit64:
         this.pos += 4;
@@ -4470,7 +4486,7 @@
         break;
       case zn.StartGroup:
         let n;
+        for (; (n = this.tag()[1]) !== zn.EndGroup; ) this.skip(n);
-        for (; (n = this.tag()[1]) !== zn.EndGroup;) this.skip(n);
         break;
       default:
         throw new Error("cant skip wire type " + e);
@@ -4603,7 +4619,7 @@
     );
   }
   uint32(e) {
+    for (la(e); e > 127; ) (this.buf.push((127 & e) | 128), (e >>>= 7));
-    for (la(e); e > 127;) (this.buf.push((127 & e) | 128), (e >>>= 7));
     return (this.buf.push(e), this);
   }
   int32(e) {
@@ -5438,7 +5454,7 @@
   read(e, t, n, a) {
     this.prepare();
     const i = void 0 === a ? e.len : e.pos + a;
+    for (; e.pos < i; ) {
-    for (; e.pos < i;) {
       const [a, i] = e.tag(),
         r = this.fieldNoToField.get(a);
       if (!r) {
@@ -5468,7 +5484,7 @@
             let n = s[l];
             if (i == zn.LengthDelimited && t != fa.STRING && t != fa.BYTES) {
               let i = e.uint32() + e.pos;
+              for (; e.pos < i; ) n.push(this.scalar(e, t, a));
-              for (; e.pos < i;) n.push(this.scalar(e, t, a));
             } else n.push(this.scalar(e, t, a));
           } else s[l] = this.scalar(e, t, a);
           break;
@@ -5490,7 +5506,7 @@
       i,
       r = t.uint32(),
       s = t.pos + r;
+    for (; t.pos < s; ) {
-    for (; t.pos < s;) {
       let [r, s] = t.tag();
       switch (r) {
         case 1:
@@ -6009,7 +6025,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -6055,7 +6071,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -6118,7 +6134,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -6172,7 +6188,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -6213,7 +6229,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.keywords.push(ei.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -6266,7 +6282,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -6338,7 +6354,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -6395,7 +6411,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -6460,7 +6476,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -6548,7 +6564,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -6639,7 +6655,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -6712,7 +6728,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.dmFlags.push(li.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -6794,7 +6810,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -6900,7 +6916,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -6949,7 +6965,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -7061,7 +7077,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -7132,7 +7148,7 @@
       i,
       r = t.uint32(),
       s = t.pos + r;
+    for (; t.pos < s; ) {
-    for (; t.pos < s;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -7286,7 +7302,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -7372,7 +7388,7 @@
       i,
       r = t.uint32(),
       s = t.pos + r;
+    for (; t.pos < s; ) {
-    for (; t.pos < s;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -7459,7 +7475,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.selectionText = e.string();
       else {
@@ -7500,7 +7516,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -7565,7 +7581,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -7711,7 +7727,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -7800,7 +7816,7 @@
       i,
       r = t.uint32(),
       s = t.pos + r;
+    for (; t.pos < s; ) {
-    for (; t.pos < s;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -7872,7 +7888,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -7921,7 +7937,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -7964,7 +7980,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       {
         let r = n.readUnknownField;
@@ -8020,7 +8036,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -8305,7 +8321,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -8355,7 +8371,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -8437,7 +8453,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -8507,7 +8523,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -8563,7 +8579,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -8613,7 +8629,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -8669,7 +8685,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -8718,7 +8734,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.data.push(ri.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -8799,7 +8815,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -8990,7 +9006,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -9076,7 +9092,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -9201,7 +9217,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.shouldReportAtEnd = e.bool();
       else {
@@ -9243,7 +9259,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -9294,7 +9310,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.data.push(Ei.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -9333,7 +9349,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.bool();
       else {
@@ -9373,7 +9389,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -9425,7 +9441,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -9476,7 +9492,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -9517,7 +9533,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.bool();
       else {
@@ -9552,7 +9568,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.int32();
       else {
@@ -9586,7 +9602,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.bool();
       else {
@@ -9620,7 +9636,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.bool();
       else {
@@ -9654,7 +9670,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.bool();
       else {
@@ -9688,7 +9704,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.bool();
       else {
@@ -9722,7 +9738,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.bool();
       else {
@@ -9756,7 +9772,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.bool();
       else {
@@ -9790,7 +9806,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.bool();
       else {
@@ -9824,7 +9840,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.float();
       else {
@@ -9858,7 +9874,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.bool();
       else {
@@ -9892,7 +9908,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.float();
       else {
@@ -9926,7 +9942,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.float();
       else {
@@ -9960,7 +9976,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.int32();
       else {
@@ -9994,7 +10010,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.int32();
       else {
@@ -10034,7 +10050,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -10075,7 +10091,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.bool();
       else {
@@ -10109,7 +10125,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       if (1 === t) i.value = e.bool();
       else {
@@ -10164,7 +10180,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -10278,7 +10294,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -10389,7 +10405,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -10466,7 +10482,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -10571,7 +10587,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -10667,7 +10683,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -10740,7 +10756,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -10795,7 +10811,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -10838,7 +10854,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -10909,7 +10925,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -10978,7 +10994,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
@@ -11039,7 +11055,7 @@
   internalBinaryRead(e, t, n, a) {
     let i = a ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, a] = e.tag();
       switch (t) {
         case 1:
```
</details>
- Scripts/sources/VirgilClyne/BiliUniverse.response.bundle.js · 更新成功 · +711 / -695

<details>
<summary>展开差异（+711 / -695）</summary>

```diff
@@ -773,7 +773,7 @@
   e,
 ) {
   let t = e.length;
+  for (; --t >= 0; ) e[t] = 0;
-  for (; --t >= 0;) e[t] = 0;
 }
 const l = 256,
   c = 286,
@@ -878,6 +878,7 @@
       a <= e.heap_len &&
       (a < e.heap_len && E(t, e.heap[a + 1], e.heap[a], e.depth) && a++,
       !E(t, i, e.heap[a], e.depth));
+
     )
       ((e.heap[n] = e.heap[a]), (n = a), (a <<= 1));
     e.heap[n] = i;
@@ -920,7 +921,7 @@
       0 !== n[2 * o]
         ? ((e.heap[++e.heap_len] = c = o), (e.depth[o] = 0))
         : (n[2 * o + 1] = 0);
+    for (; e.heap_len < 2; )
-    for (; e.heap_len < 2;)
       ((l = e.heap[++e.heap_len] = c < 2 ? ++c : 0),
         (n[2 * l] = 1),
         (e.depth[l] = 0),
@@ -976,14 +977,14 @@
               r && (e.static_len += k * (a[2 * d + 1] + h))));
         if (0 !== u) {
           do {
+            for (p = l - 1; 0 === e.bl_count[p]; ) p--;
-            for (p = l - 1; 0 === e.bl_count[p];) p--;
             (e.bl_count[p]--,
               (e.bl_count[p + 1] += 2),
               e.bl_count[l]--,
               (u -= 2));
           } while (u > 0);
           for (p = l; 0 !== p; p--)
+            for (d = e.bl_count[p]; 0 !== d; )
-            for (d = e.bl_count[p]; 0 !== d;)
               ((m = e.heap[--c]),
                 m > i ||
                   (n[2 * m + 1] !== p &&
@@ -1136,10 +1137,10 @@
             for (T[i] = a << 7, e = 0; e < 1 << (p[i] - 7); e++)
               y[256 + a++] = i;
           for (t = 0; t <= g; t++) r[t] = 0;
+          for (e = 0; e <= 143; ) ((u[2 * e + 1] = 8), e++, r[8]++);
+          for (; e <= 255; ) ((u[2 * e + 1] = 9), e++, r[9]++);
+          for (; e <= 279; ) ((u[2 * e + 1] = 7), e++, r[7]++);
+          for (; e <= 287; ) ((u[2 * e + 1] = 8), e++, r[8]++);
-          for (e = 0; e <= 143;) ((u[2 * e + 1] = 8), e++, r[8]++);
-          for (; e <= 255;) ((u[2 * e + 1] = 9), e++, r[9]++);
-          for (; e <= 279;) ((u[2 * e + 1] = 7), e++, r[7]++);
-          for (; e <= 287;) ((u[2 * e + 1] = 8), e++, r[8]++);
           for (S(u, 287, r), e = 0; e < d; e++)
             ((b[2 * e + 1] = 5), (b[2 * e] = x(e, 5)));
           ((B = new v(u, m, 257, c, g)),
@@ -1185,7 +1186,7 @@
   let a = 65535 & e,
     r = (e >>> 16) & 65535,
     o = 0;
+  for (; 0 !== n; ) {
-  for (; 0 !== n;) {
     ((o = n > 2e3 ? 2e3 : n), (n -= o));
     do {
       ((a = (a + t[i++]) | 0), (r = (r + a) | 0));
@@ -1290,7 +1291,7 @@
   De = (e) => 2 * e - (e > 4 ? 9 : 0),
   Le = (e) => {
     let t = e.length;
+    for (; --t >= 0; ) e[t] = 0;
-    for (; --t >= 0;) e[t] = 0;
   },
   Ne = (e) => {
     let t,
@@ -1433,6 +1434,7 @@
           a++,
           e.insert--,
           !(e.lookahead + e.insert < 3));
+
         );
     } while (e.lookahead < we && 0 !== e.strm.avail_in);
   },
@@ -1930,7 +1932,7 @@
       if (n.gzhead.extra) {
         let t = n.pending,
           i = (65535 & n.gzhead.extra.length) - n.gzindex;
+        for (; n.pending + i > n.pending_buf_size; ) {
-        for (; n.pending + i > n.pending_buf_size;) {
           let a = n.pending_buf_size - n.pending;
           if (
             (n.pending_buf.set(
@@ -2171,7 +2173,11 @@
     const r = e.avail_in,
       o = e.next_in,
       s = e.input;
+    for (
+      e.avail_in = n, e.next_in = 0, e.input = t, Ee(i);
+      i.lookahead >= 3;
+
+    ) {
-    for (e.avail_in = n, e.next_in = 0, e.input = t, Ee(i); i.lookahead >= 3;) {
       let e = i.strstart,
         t = i.lookahead - 2;
       do {
@@ -2201,7 +2207,7 @@
 const Ge = (e, t) => Object.prototype.hasOwnProperty.call(e, t);
 var qe = function (e) {
     const t = Array.prototype.slice.call(arguments, 1);
+    for (; t.length; ) {
-    for (; t.length;) {
       const n = t.shift();
       if (n) {
         if ("object" != typeof n) throw new TypeError(n + "must be non-object");
@@ -2286,7 +2292,7 @@
       return new TextDecoder().decode(e.subarray(0, t));
     let i, a;
     const r = new Array(2 * n);
+    for (a = 0, i = 0; i < n; ) {
-    for (a = 0, i = 0; i < n;) {
       let t = e[i++];
       if (t < 128) {
         r[a++] = t;
@@ -2295,7 +2301,7 @@
       let o = Je[t];
       if (o > 4) ((r[a++] = 65533), (i += o - 1));
       else {
+        for (t &= 2 === o ? 31 : 3 === o ? 15 : 7; o > 1 && i < n; )
-        for (t &= 2 === o ? 31 : 3 === o ? 15 : 7; o > 1 && i < n;)
           ((t = (t << 6) | (63 & e[i++])), o--);
         o > 1
           ? (r[a++] = 65533)
@@ -2320,7 +2326,7 @@
   et = (e, t) => {
     (t = t || e.length) > e.length && (t = e.length);
     let n = t - 1;
+    for (; n >= 0 && 128 == (192 & e[n]); ) n--;
-    for (; n >= 0 && 128 == (192 & e[n]);) n--;
     return n < 0 || 0 === n ? t : n + Je[e[n]] > t ? n : t;
   };
 var tt = function () {
@@ -2416,6 +2422,7 @@
       n.next_in = 0,
       n.avail_in = n.input.length;
     ;
+
   )
     if (
       (0 === n.avail_out &&
@@ -2514,6 +2521,7 @@
               ((m += _[n++] << p), (p += 8), (m += _[n++] << p), (p += 8)),
             y = k[m & b];
           ;
+
         ) {
           if (
             ((f = y >>> 24),
@@ -2569,7 +2577,7 @@
                 } while (--f);
                 ((v = a - T), (B = D));
               }
+              for (; w > 2; )
-              for (; w > 2;)
                 ((D[a++] = B[v++]),
                   (D[a++] = B[v++]),
                   (D[a++] = B[v++]),
@@ -2692,7 +2700,7 @@
     do {
       ((d -= c), (a[p + (_ >> T) + d] = (R << 24) | (U << 16) | W));
     } while (0 !== d);
+    for (c = 1 << (k - 1); _ & c; ) c >>= 1;
-    for (c = 1 << (k - 1); _ & c;) c >>= 1;
     if ((0 !== c ? ((_ &= c - 1), (_ += c)) : (_ = 0), u++, 0 === --L[k])) {
       if (k === y) break;
       k = t[n + o[u]];
@@ -2701,6 +2709,7 @@
       for (
         0 === T && (T = f), p += b, w = k - T, v = 1 << w;
         w + T < y && ((v -= L[w + T]), !(v <= 0));
+
       )
         (w++, (v <<= 1));
       if (((B += 1 << w), (1 === e && B > 852) || (2 === e && B > 592)))
@@ -2839,11 +2848,11 @@
     if (Xt) {
       ((Yt = new Int32Array(512)), (Jt = new Int32Array(32)));
       let t = 0;
+      for (; t < 144; ) e.lens[t++] = 8;
+      for (; t < 256; ) e.lens[t++] = 9;
+      for (; t < 280; ) e.lens[t++] = 7;
+      for (; t < 288; ) e.lens[t++] = 8;
+      for (vt(1, e.lens, 0, 288, Yt, 0, e.work, { bits: 9 }), t = 0; t < 32; )
-      for (; t < 144;) e.lens[t++] = 8;
-      for (; t < 256;) e.lens[t++] = 9;
-      for (; t < 280;) e.lens[t++] = 7;
-      for (; t < 288;) e.lens[t++] = 8;
-      for (vt(1, e.lens, 0, 288, Yt, 0, e.work, { bits: 9 }), t = 0; t < 32;)
         e.lens[t++] = 5;
       (vt(2, e.lens, 0, 32, Jt, 0, e.work, { bits: 5 }), (Xt = !1));
     }
@@ -2931,7 +2940,7 @@
             n.mode = jt;
             break;
           }
+          for (; d < 16; ) {
-          for (; d < 16;) {
             if (0 === s) break e;
             (s--, (c += i[r++] << d), (d += 8));
           }
@@ -2975,7 +2984,7 @@
             (d = 0));
           break;
         case 16181:
+          for (; d < 16; ) {
-          for (; d < 16;) {
             if (0 === s) break e;
             (s--, (c += i[r++] << d), (d += 8));
           }
@@ -2997,7 +3006,7 @@
             (d = 0),
             (n.mode = 16182));
         case 16182:
+          for (; d < 32; ) {
-          for (; d < 32;) {
             if (0 === s) break e;
             (s--, (c += i[r++] << d), (d += 8));
           }
@@ -3013,7 +3022,7 @@
             (d = 0),
             (n.mode = 16183));
         case 16183:
+          for (; d < 16; ) {
-          for (; d < 16;) {
             if (0 === s) break e;
             (s--, (c += i[r++] << d), (d += 8));
           }
@@ -3028,7 +3037,7 @@
             (n.mode = 16184));
         case 16184:
           if (1024 & n.flags) {
+            for (; d < 16; ) {
-            for (; d < 16;) {
               if (0 === s) break e;
               (s--, (c += i[r++] << d), (d += 8));
             }
@@ -3104,7 +3113,7 @@
           n.mode = 16188;
         case 16188:
           if (512 & n.flags) {
+            for (; d < 16; ) {
-            for (; d < 16;) {
               if (0 === s) break e;
               (s--, (c += i[r++] << d), (d += 8));
             }
@@ -3119,7 +3128,7 @@
             (n.mode = Vt));
           break;
         case 16189:
+          for (; d < 32; ) {
-          for (; d < 32;) {
             if (0 === s) break e;
             (s--, (c += i[r++] << d), (d += 8));
           }
@@ -3143,7 +3152,7 @@
             ((c >>>= 7 & d), (d -= 7 & d), (n.mode = Ot));
             break;
           }
+          for (; d < 3; ) {
-          for (; d < 3;) {
             if (0 === s) break e;
             (s--, (c += i[r++] << d), (d += 8));
           }
@@ -3166,7 +3175,7 @@
           ((c >>>= 2), (d -= 2));
           break;
         case 16193:
+          for (c >>>= 7 & d, d -= 7 & d; d < 32; ) {
-          for (c >>>= 7 & d, d -= 7 & d; d < 32;) {
             if (0 === s) break e;
             (s--, (c += i[r++] << d), (d += 8));
           }
@@ -3194,7 +3203,7 @@
           n.mode = Vt;
           break;
         case 16196:
+          for (; d < 14; ) {
-          for (; d < 14;) {
             if (0 === s) break e;
             (s--, (c += i[r++] << d), (d += 8));
           }
@@ -3215,14 +3224,14 @@
           }
           ((n.have = 0), (n.mode = 16197));
         case 16197:
+          for (; n.have < n.ncode; ) {
+            for (; d < 3; ) {
-          for (; n.have < n.ncode;) {
-            for (; d < 3;) {
               if (0 === s) break e;
               (s--, (c += i[r++] << d), (d += 8));
             }
             ((n.lens[R[n.have++]] = 7 & c), (c >>>= 3), (d -= 3));
           }
+          for (; n.have < 19; ) n.lens[R[n.have++]] = 0;
-          for (; n.have < 19;) n.lens[R[n.have++]] = 0;
           if (
             ((n.lencode = n.lendyn),
             (n.lenbits = 7),
@@ -3236,7 +3245,7 @@
           }
           ((n.have = 0), (n.mode = 16198));
         case 16198:
+          for (; n.have < n.nlen + n.ndist; ) {
-          for (; n.have < n.nlen + n.ndist;) {
             for (
               ;
               (_ = n.lencode[c & ((1 << n.lenbits) - 1)]),
@@ -3244,6 +3253,7 @@
                 (b = (_ >>> 16) & 255),
                 (y = 65535 & _),
                 !(u <= d);
+
             ) {
               if (0 === s) break e;
               (s--, (c += i[r++] << d), (d += 8));
@@ -3251,7 +3261,7 @@
             if (y < 16) ((c >>>= u), (d -= u), (n.lens[n.have++] = y));
             else {
               if (16 === y) {
+                for (N = u + 2; d < N; ) {
-                for (N = u + 2; d < N;) {
                   if (0 === s) break e;
                   (s--, (c += i[r++] << d), (d += 8));
                 }
@@ -3264,7 +3274,7 @@
                   (c >>>= 2),
                   (d -= 2));
               } else if (17 === y) {
+                for (N = u + 3; d < N; ) {
-                for (N = u + 3; d < N;) {
                   if (0 === s) break e;
                   (s--, (c += i[r++] << d), (d += 8));
                 }
@@ -3275,7 +3285,7 @@
                   (c >>>= 3),
                   (d -= 3));
               } else {
+                for (N = u + 7; d < N; ) {
-                for (N = u + 7; d < N;) {
                   if (0 === s) break e;
                   (s--, (c += i[r++] << d), (d += 8));
                 }
@@ -3290,7 +3300,7 @@
                 ((e.msg = "invalid bit length repeat"), (n.mode = At));
                 break;
               }
+              for (; p--; ) n.lens[n.have++] = v;
-              for (; p--;) n.lens[n.have++] = v;
             }
           }
           if (n.mode === At) break;
@@ -3349,6 +3359,7 @@
               (b = (_ >>> 16) & 255),
               (y = 65535 & _),
               !(u <= d);
+
           ) {
             if (0 === s) break e;
             (s--, (c += i[r++] << d), (d += 8));
@@ -3361,6 +3372,7 @@
                 (b = (_ >>> 16) & 255),
                 (y = 65535 & _),
                 !(f + u <= d);
+
             ) {
               if (0 === s) break e;
               (s--, (c += i[r++] << d), (d += 8));
@@ -3382,7 +3394,7 @@
           ((n.extra = 15 & b), (n.mode = 16201));
         case 16201:
           if (n.extra) {
+            for (N = n.extra; d < N; ) {
-            for (N = n.extra; d < N;) {
               if (0 === s) break e;
               (s--, (c += i[r++] << d), (d += 8));
             }
@@ -3400,6 +3412,7 @@
               (b = (_ >>> 16) & 255),
               (y = 65535 & _),
               !(u <= d);
+
           ) {
             if (0 === s) break e;
             (s--, (c += i[r++] << d), (d += 8));
@@ -3412,6 +3425,7 @@
                 (b = (_ >>> 16) & 255),
                 (y = 65535 & _),
                 !(f + u <= d);
+
             ) {
               if (0 === s) break e;
               (s--, (c += i[r++] << d), (d += 8));
@@ -3425,7 +3439,7 @@
           ((n.offset = y), (n.extra = 15 & b), (n.mode = 16203));
         case 16203:
           if (n.extra) {
+            for (N = n.extra; d < N; ) {
-            for (N = n.extra; d < N;) {
               if (0 === s) break e;
               (s--, (c += i[r++] << d), (d += 8));
             }
@@ -3464,7 +3478,7 @@
           break;
         case Ot:
           if (n.wrap) {
+            for (; d < 32; ) {
-            for (; d < 32;) {
               if (0 === s) break e;
               (s--, (c |= i[r++] << d), (d += 8));
             }
@@ -3487,7 +3501,7 @@
           n.mode = 16207;
         case 16207:
           if (n.wrap && n.flags) {
+            for (; d < 32; ) {
-            for (; d < 32;) {
               if (0 === s) break e;
               (s--, (c += i[r++] << d), (d += 8));
             }
@@ -3641,6 +3655,7 @@
       n.next_in = 0,
       n.avail_in = n.input.length;
     ;
+
   ) {
     for (
       0 === n.avail_out &&
@@ -3651,6 +3666,7 @@
           ((r = tn.inflateSetDictionary(n, a)),
           r === sn ? (r = tn.inflate(n, o)) : r === gn && (r = cn));
       n.avail_in > 0 && r === ln && n.state.wrap > 0 && 0 !== e[n.next_in];
+
     )
       (tn.inflateReset(n), (r = tn.inflate(n, o)));
     switch (r) {
@@ -3742,7 +3758,7 @@
     let i = new Uint8Array([]),
       a = 0,
       r = 0;
+    for (; r < e.length; ) {
-    for (; r < e.length;) {
       if (r + 5 > e.length) throw new Error("Invalid gRPC-Web frame header");
       const t = e[r],
         o = Ln.#g(e, r + 1);
@@ -4216,7 +4232,7 @@
 }
 function Fn(e, t) {
   if (e >= 0) {
+    for (; e > 127; ) (t.push((127 & e) | 128), (e >>>= 7));
-    for (; e > 127;) (t.push((127 & e) | 128), (e >>>= 7));
     t.push(e);
   } else {
     for (let n = 0; n < 9; n++) (t.push((127 & e) | 128), (e >>= 7));
@@ -4423,7 +4439,7 @@
     let t = this.pos;
     switch (e) {
       case In.Varint:
+        for (; 128 & this.buf[this.pos++]; );
-        for (; 128 & this.buf[this.pos++];);
         break;
       case In.Bit64:
         this.pos += 4;
@@ -4436,7 +4452,7 @@
         break;
       case In.StartGroup:
         let n;
+        for (; (n = this.tag()[1]) !== In.EndGroup; ) this.skip(n);
-        for (; (n = this.tag()[1]) !== In.EndGroup;) this.skip(n);
         break;
       default:
         throw new Error("cant skip wire type " + e);
@@ -4569,7 +4585,7 @@
     );
   }
   uint32(e) {
+    for (Qn(e); e > 127; ) (this.buf.push((127 & e) | 128), (e >>>= 7));
-    for (Qn(e); e > 127;) (this.buf.push((127 & e) | 128), (e >>>= 7));
     return (this.buf.push(e), this);
   }
   int32(e) {
@@ -5407,7 +5423,7 @@
   read(e, t, n, i) {
     this.prepare();
     const a = void 0 === i ? e.len : e.pos + i;
+    for (; e.pos < a; ) {
-    for (; e.pos < a;) {
       const [i, a] = e.tag(),
         r = this.fieldNoToField.get(i);
       if (!r) {
@@ -5437,7 +5453,7 @@
             let n = o[l];
             if (a == In.LengthDelimited && t != li.STRING && t != li.BYTES) {
               let a = e.uint32() + e.pos;
+              for (; e.pos < a; ) n.push(this.scalar(e, t, i));
-              for (; e.pos < a;) n.push(this.scalar(e, t, i));
             } else n.push(this.scalar(e, t, i));
           } else o[l] = this.scalar(e, t, i);
           break;
@@ -5459,7 +5475,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [r, o] = t.tag();
       switch (r) {
         case 1:
@@ -5996,7 +6012,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -6042,7 +6058,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -6105,7 +6121,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -6159,7 +6175,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -6200,7 +6216,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.keywords.push(Gi.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -6253,7 +6269,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -6325,7 +6341,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -6382,7 +6398,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -6447,7 +6463,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -6535,7 +6551,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -6626,7 +6642,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -6699,7 +6715,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.dmFlags.push(ta.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -6781,7 +6797,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -6887,7 +6903,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -6936,7 +6952,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -7048,7 +7064,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -7119,7 +7135,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -7273,7 +7289,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -7359,7 +7375,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -7446,7 +7462,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.selectionText = e.string();
       else {
@@ -7487,7 +7503,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -7552,7 +7568,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -7698,7 +7714,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -7787,7 +7803,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -7859,7 +7875,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -7908,7 +7924,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -7951,7 +7967,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       {
         let r = n.readUnknownField;
@@ -8007,7 +8023,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -8290,7 +8306,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -8340,7 +8356,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -8424,7 +8440,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -8494,7 +8510,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -8550,7 +8566,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -8600,7 +8616,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -8656,7 +8672,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -8705,7 +8721,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.data.push(Xi.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -8786,7 +8802,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -8977,7 +8993,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -9063,7 +9079,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -9188,7 +9204,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.shouldReportAtEnd = e.bool();
       else {
@@ -9230,7 +9246,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -9281,7 +9297,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.data.push(_a.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -9320,7 +9336,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.bool();
       else {
@@ -9360,7 +9376,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -9412,7 +9428,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -9463,7 +9479,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -9504,7 +9520,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.bool();
       else {
@@ -9539,7 +9555,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.int32();
       else {
@@ -9573,7 +9589,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.bool();
       else {
@@ -9607,7 +9623,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.bool();
       else {
@@ -9641,7 +9657,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.bool();
       else {
@@ -9675,7 +9691,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.bool();
       else {
@@ -9709,7 +9725,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.bool();
       else {
@@ -9743,7 +9759,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.bool();
       else {
@@ -9777,7 +9793,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.bool();
       else {
@@ -9811,7 +9827,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.float();
       else {
@@ -9845,7 +9861,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.bool();
       else {
@@ -9879,7 +9895,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.float();
       else {
@@ -9913,7 +9929,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.float();
       else {
@@ -9947,7 +9963,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.int32();
       else {
@@ -9981,7 +9997,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.int32();
       else {
@@ -10021,7 +10037,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -10062,7 +10078,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.bool();
       else {
@@ -10096,7 +10112,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.value = e.bool();
       else {
@@ -10151,7 +10167,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -10261,7 +10277,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -10368,7 +10384,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -10445,7 +10461,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -10550,7 +10566,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -10646,7 +10662,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -10719,7 +10735,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -10772,7 +10788,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -10815,7 +10831,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -10886,7 +10902,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -10955,7 +10971,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -11016,7 +11032,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -11157,7 +11173,7 @@
           r = ["B", "V", "1", "0", "0", "0", "0", "0", "0", "0", "0", "0"];
         let o = r.length - 1,
           s = (n | BigInt(e)) ^ t;
+        for (; s > 0; ) ((r[o] = a[Number(s % i)]), (s /= i), (o -= 1));
-        for (; s > 0;) ((r[o] = a[Number(s % i)]), (s /= i), (o -= 1));
         return (
           ([r[3], r[9]] = [r[9], r[3]]),
           ([r[4], r[7]] = [r[7], r[4]]),
@@ -11388,7 +11404,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -11469,7 +11485,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -11532,7 +11548,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -11595,7 +11611,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.list.push(_r.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -11648,7 +11664,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -11722,7 +11738,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -11790,7 +11806,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -11845,7 +11861,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (10 === t) a.liveState = e.int32();
       else {
@@ -11877,7 +11893,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.title = e.string();
       else {
@@ -11921,7 +11937,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -11970,7 +11986,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.modes.push(Lr.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -12010,7 +12026,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 2:
@@ -12054,7 +12070,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.f1 = e.int32();
       else {
@@ -12174,7 +12190,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -12395,7 +12411,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -12414,7 +12430,7 @@
           break;
         case 4:
           if (i === In.LengthDelimited)
+            for (let t = e.int32() + e.pos; e.pos < t; )
-            for (let t = e.int32() + e.pos; e.pos < t;)
               a.unsupportScene.push(e.int32());
           else a.unsupportScene.push(e.int32());
           break;
@@ -12474,7 +12490,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -12534,7 +12550,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -12613,7 +12629,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -12669,7 +12685,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -12711,7 +12727,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -12771,7 +12787,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -12800,7 +12816,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -12889,7 +12905,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -12973,7 +12989,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -13084,7 +13100,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -13125,7 +13141,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -13192,7 +13208,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -13255,7 +13271,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -13352,7 +13368,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -13435,7 +13451,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t)
         a.confValue = io.internalBinaryRead(e, e.uint32(), n, a.confValue);
@@ -13515,7 +13531,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -13670,7 +13686,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -13721,7 +13737,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -13775,7 +13791,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -13826,7 +13842,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t)
         a.epInlineVideo.push(go.internalBinaryRead(e, e.uint32(), n));
@@ -13866,7 +13882,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.shake = jo.internalBinaryRead(e, e.uint32(), n, a.shake);
       else {
@@ -13920,7 +13936,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -13980,7 +13996,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -14022,7 +14038,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.infos.push(uo.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -14086,7 +14102,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -14152,7 +14168,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.videos.push(yo.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -14208,7 +14224,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -14309,7 +14325,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -14351,7 +14367,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -14422,7 +14438,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -14490,7 +14506,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.url = e.string();
       else {
@@ -14533,7 +14549,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -14599,7 +14615,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -14655,7 +14671,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -14737,7 +14753,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -14838,7 +14854,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) this.binaryReadMap1(a.arcConfs, e, n);
       else {
@@ -14858,7 +14874,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, r] = t.tag();
       switch (e) {
         case 1:
@@ -14904,7 +14920,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) this.binaryReadMap1(a.deviceConfs, e, n);
       else {
@@ -14924,7 +14940,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, r] = t.tag();
       switch (e) {
         case 1:
@@ -14975,7 +14991,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -15033,7 +15049,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (2 === t) a.playList.push(Uo.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -15116,7 +15132,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -15265,7 +15281,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -15356,7 +15372,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -15403,7 +15419,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -15468,7 +15484,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -15537,7 +15553,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -15578,7 +15594,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.segment.push($o.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -15617,7 +15633,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.file = e.string();
       else {
@@ -15669,7 +15685,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -15781,7 +15797,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -15904,7 +15920,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -15957,7 +15973,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -16010,7 +16026,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -16057,7 +16073,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -16128,7 +16144,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -16214,7 +16230,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -16243,7 +16259,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, r] = t.tag();
       switch (e) {
         case 1:
@@ -16316,7 +16332,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -16435,7 +16451,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -16506,7 +16522,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -16679,7 +16695,7 @@
       internalBinaryRead(e, t, n, i) {
         let a = i ?? this.create(),
           r = e.pos + t;
+        for (; e.pos < r; ) {
-        for (; e.pos < r;) {
           let [t, i] = e.tag();
           switch (t) {
             case 1:
@@ -16723,7 +16739,7 @@
           a,
           r = t.uint32(),
           o = t.pos + r;
+        for (; t.pos < o; ) {
-        for (; t.pos < o;) {
           let [e, n] = t.tag();
           switch (e) {
             case 1:
@@ -16790,7 +16806,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (5 === t)
         a.playArc = Yo.internalBinaryRead(e, e.uint32(), n, a.playArc);
@@ -16830,7 +16846,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t)
         a.backgroundPlayConf = Jo.internalBinaryRead(
@@ -16882,7 +16898,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -16943,7 +16959,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -16992,7 +17008,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (13 === t)
         a.tfPanelCustomized = ps.internalBinaryRead(
@@ -17055,7 +17071,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -17116,7 +17132,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t)
         a.sourceContent = Rr.internalBinaryRead(
@@ -17161,7 +17177,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t)
         a.adsControl = Rr.internalBinaryRead(e, e.uint32(), n, a.adsControl);
@@ -17201,7 +17217,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (5 === t) a.aid = e.int64().toString();
       else {
@@ -17244,7 +17260,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 3:
@@ -17296,7 +17312,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.list.push(rs.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -17335,7 +17351,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.list.push(rs.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -17372,7 +17388,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       {
         let r = n.readUnknownField;
@@ -17404,7 +17420,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t)
         a.videoGuide = ls.internalBinaryRead(e, e.uint32(), n, a.videoGuide);
@@ -17452,7 +17468,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 2:
@@ -17506,7 +17522,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -17584,7 +17600,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -17634,7 +17650,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (2 === t) a.rightBtnText = e.string();
       else {
@@ -17669,7 +17685,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.icon = e.string();
       else {
@@ -17722,7 +17738,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 6:
@@ -17776,7 +17792,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, r] = t.tag();
       switch (e) {
         case 1:
@@ -17912,7 +17928,7 @@
       internalBinaryRead(e, t, n, i) {
         let a = i ?? this.create(),
           r = e.pos + t;
+        for (; e.pos < r; ) {
-        for (; e.pos < r;) {
           let [t, i] = e.tag();
           switch (t) {
             case 1:
@@ -18052,7 +18068,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -18113,7 +18129,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -18166,7 +18182,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -18213,7 +18229,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -18255,7 +18271,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -18437,7 +18453,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -18552,7 +18568,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -18602,7 +18618,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -18669,7 +18685,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t)
         a.activityEntrance.push(xs.internalBinaryRead(e, e.uint32(), n));
@@ -18712,7 +18728,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -18782,7 +18798,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -18858,7 +18874,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -18917,7 +18933,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -18985,7 +19001,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -19044,7 +19060,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -19088,7 +19104,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       {
         let r = n.readUnknownField;
@@ -19126,7 +19142,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) this.binaryReadMap1(a.audioInfo, e, n);
       else {
@@ -19146,7 +19162,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, r] = t.tag();
       switch (e) {
         case 1:
@@ -19204,7 +19220,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -19291,7 +19307,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -19374,7 +19390,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -19420,7 +19436,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.seasonId = e.int64().toString();
       else {
@@ -19466,7 +19482,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -19532,7 +19548,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -19626,7 +19642,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -19728,7 +19744,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -19807,7 +19823,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -19872,7 +19888,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -19938,7 +19954,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -19984,7 +20000,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.groups.push(Gs.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -20035,7 +20051,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -20121,7 +20137,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -20141,7 +20157,7 @@
           break;
         case 6:
           if (i === In.LengthDelimited)
+            for (let t = e.int32() + e.pos; e.pos < t; )
-            for (let t = e.int32() + e.pos; e.pos < t;)
               a.episodeIds.push(e.int32());
           else a.episodeIds.push(e.int32());
           break;
@@ -20239,7 +20255,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       {
         let r = n.readUnknownField;
@@ -20271,7 +20287,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (2 === t) a.refresh = e.bool();
       else {
@@ -20311,7 +20327,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 2:
@@ -20353,7 +20369,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.title = e.string();
       else {
@@ -20415,7 +20431,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -20489,7 +20505,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -20572,7 +20588,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -20623,7 +20639,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -20680,7 +20696,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -20737,7 +20753,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -20792,7 +20808,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -20821,7 +20837,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -20873,7 +20889,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -20925,7 +20941,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -21014,7 +21030,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -21073,7 +21089,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -21131,7 +21147,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -21183,7 +21199,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -21249,7 +21265,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -21310,7 +21326,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -21397,7 +21413,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -21466,7 +21482,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -21533,7 +21549,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -21577,7 +21593,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -21661,7 +21677,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -21722,7 +21738,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -21784,7 +21800,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -21988,7 +22004,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -22505,7 +22521,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.epId = e.int64().toString();
       else {
@@ -22555,7 +22571,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -22617,7 +22633,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -22665,7 +22681,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -22765,7 +22781,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -22845,7 +22861,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -22929,7 +22945,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -22991,7 +23007,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -23093,7 +23109,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 2:
@@ -23131,7 +23147,7 @@
           break;
         case 16:
           if (i === In.LengthDelimited)
+            for (let t = e.int32() + e.pos; e.pos < t; )
-            for (let t = e.int32() + e.pos; e.pos < t;)
               a.assists.push(e.int64().toString());
           else a.assists.push(e.int64().toString());
           break;
@@ -23200,7 +23216,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -23276,7 +23292,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -23327,7 +23343,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -23377,7 +23393,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -23432,7 +23448,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -23490,7 +23506,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -23553,7 +23569,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -23625,7 +23641,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -23679,7 +23695,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -23757,7 +23773,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -23831,7 +23847,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -23878,7 +23894,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -23979,7 +23995,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -24035,7 +24051,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -24091,7 +24107,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -24184,7 +24200,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -24392,7 +24408,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -24463,7 +24479,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -24531,7 +24547,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -24569,7 +24585,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -24647,7 +24663,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -24740,7 +24756,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -24868,7 +24884,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -24924,7 +24940,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -24974,7 +24990,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -25026,7 +25042,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -25085,7 +25101,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -25169,7 +25185,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -25264,7 +25280,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -25328,7 +25344,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -25399,7 +25415,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -25488,7 +25504,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -25508,7 +25524,7 @@
           break;
         case 6:
           if (i === In.LengthDelimited)
+            for (let t = e.int32() + e.pos; e.pos < t; )
-            for (let t = e.int32() + e.pos; e.pos < t;)
               a.episodeIds.push(e.int32());
           else a.episodeIds.push(e.int32());
           break;
@@ -25558,7 +25574,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -25665,7 +25681,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -25754,7 +25770,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -25809,7 +25825,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -25911,7 +25927,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -25987,7 +26003,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -26069,7 +26085,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -26131,7 +26147,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -26216,7 +26232,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -26273,7 +26289,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -26329,7 +26345,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -26408,7 +26424,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -26461,7 +26477,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -26526,7 +26542,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -26581,7 +26597,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -26613,7 +26629,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -26676,7 +26692,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -26777,7 +26793,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -26903,7 +26919,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -27032,7 +27048,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -27140,7 +27156,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -27204,7 +27220,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -27263,7 +27279,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -27326,7 +27342,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -27384,7 +27400,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -27431,7 +27447,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -27564,7 +27580,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -27720,7 +27736,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -27861,7 +27877,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -27925,7 +27941,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -27991,7 +28007,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -28042,7 +28058,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -28115,7 +28131,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -28196,7 +28212,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -28270,7 +28286,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t)
         a.content1 = $c.internalBinaryRead(e, e.uint32(), n, a.content1);
@@ -28308,7 +28324,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (2 === t)
         a.content2 = Ec.internalBinaryRead(e, e.uint32(), n, a.content2);
@@ -28348,7 +28364,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (9 === t)
         a.content9 = Vc.internalBinaryRead(e, e.uint32(), n, a.content9);
@@ -28386,7 +28402,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       {
         let r = n.readUnknownField;
@@ -28418,7 +28434,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.limit = e.bool();
       else {
@@ -28452,7 +28468,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.redirectUrl = e.string();
       else {
@@ -28492,7 +28508,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -28540,7 +28556,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -28608,7 +28624,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -28680,7 +28696,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -28765,7 +28781,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -28812,7 +28828,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -28875,7 +28891,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -28929,7 +28945,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -29001,7 +29017,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -29065,7 +29081,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -29131,7 +29147,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (3 === t)
         a.control = Pc.internalBinaryRead(e, e.uint32(), n, a.control);
@@ -29190,7 +29206,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -29242,7 +29258,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -29353,7 +29369,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -29412,7 +29428,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -29479,7 +29495,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.modules.push(fl.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -29519,7 +29535,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -29573,7 +29589,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -29654,7 +29670,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -29723,7 +29739,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -29822,7 +29838,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -29912,7 +29928,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -29975,7 +29991,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -30023,7 +30039,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -30087,7 +30103,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -30170,7 +30186,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -30242,7 +30258,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -30301,7 +30317,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.url = e.string();
       else {
@@ -30349,7 +30365,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -30420,7 +30436,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (3 === t) a.cards.push(gd.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -30524,7 +30540,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -30578,7 +30594,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -30632,7 +30648,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -30694,7 +30710,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -30748,7 +30764,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.groups.push(Ld.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -30788,7 +30804,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -30829,7 +30845,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t)
         a.sourceContent = Rr.internalBinaryRead(
@@ -30922,7 +30938,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -30969,7 +30985,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, r] = t.tag();
       switch (e) {
         case 1:
@@ -30991,7 +31007,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, r] = t.tag();
       switch (e) {
         case 1:
@@ -31013,7 +31029,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, r] = t.tag();
       switch (e) {
         case 1:
@@ -31035,7 +31051,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, r] = t.tag();
       switch (e) {
         case 1:
@@ -31057,7 +31073,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -31147,7 +31163,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -31215,7 +31231,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -31285,7 +31301,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -31334,7 +31350,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -31435,7 +31451,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -31498,7 +31514,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -31581,7 +31597,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -31637,7 +31653,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.preloading = e.string();
       else {
@@ -31689,7 +31705,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -31768,7 +31784,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -31826,7 +31842,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -31872,7 +31888,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.member = qd.internalBinaryRead(e, e.uint32(), n, a.member);
       else {
@@ -31928,7 +31944,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -32058,7 +32074,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -32139,7 +32155,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -32285,7 +32301,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.type = e.int32();
       else {
@@ -32336,7 +32352,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -32476,7 +32492,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -32696,7 +32712,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -32750,7 +32766,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -32812,7 +32828,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -32921,7 +32937,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -32974,7 +32990,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.verifyType = e.int64().toString();
       else {
@@ -33026,7 +33042,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -33109,7 +33125,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -33196,7 +33212,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -33287,7 +33303,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -33341,7 +33357,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -33395,7 +33411,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -33448,7 +33464,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.isSeniorMember = e.int32();
       else {
@@ -33488,7 +33504,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -33538,7 +33554,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -33597,7 +33613,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -33675,7 +33691,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -33724,7 +33740,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -33774,7 +33790,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -33870,7 +33886,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -33934,7 +33950,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -34009,7 +34025,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -34082,7 +34098,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -34225,7 +34241,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -34376,7 +34392,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -34453,7 +34469,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -34582,7 +34598,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.reply = yg.internalBinaryRead(e, e.uint32(), n, a.reply);
       else {
@@ -34620,7 +34636,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -34665,7 +34681,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t)
         a.item = {
@@ -34720,7 +34736,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -34779,7 +34795,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -34858,7 +34874,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -34910,7 +34926,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -34965,7 +34981,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -34976,7 +34992,7 @@
           break;
         case 3:
           if (i === In.LengthDelimited)
+            for (let t = e.int32() + e.pos; e.pos < t; )
-            for (let t = e.int32() + e.pos; e.pos < t;)
               a.orderedType.push(e.int32());
           else a.orderedType.push(e.int32());
           break;
@@ -35022,7 +35038,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -35065,7 +35081,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -35123,7 +35139,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.eventId = e.string();
       else {
@@ -35166,7 +35182,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -35228,12 +35244,12 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
           if (i === In.LengthDelimited)
+            for (let t = e.int32() + e.pos; e.pos < t; )
-            for (let t = e.int32() + e.pos; e.pos < t;)
               a.rpids.push(e.int64().toString());
           else a.rpids.push(e.int64().toString());
           break;
@@ -35298,7 +35314,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -35382,7 +35398,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.isPgc = e.bool();
       else {
@@ -35428,7 +35444,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -35497,7 +35513,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -35599,7 +35615,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -35739,7 +35755,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -35781,7 +35797,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -35822,7 +35838,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.emotes.push(Pd.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -35862,7 +35878,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -35913,7 +35929,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -35968,7 +35984,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -36038,7 +36054,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -36148,7 +36164,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -36200,7 +36216,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       {
         let r = n.readUnknownField;
@@ -36254,7 +36270,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -36322,7 +36338,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -36393,7 +36409,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -36469,7 +36485,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (2 === t) a.input = Xg.internalBinaryRead(e, e.uint32(), n, a.input);
       else {
@@ -36508,7 +36524,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (7 === t)
         a.funcButtons = Qg.internalBinaryRead(e, e.uint32(), n, a.funcButtons);
@@ -36548,7 +36564,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.buttons.push(em.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -36615,7 +36631,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -36758,7 +36774,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -36868,7 +36884,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) this.binaryReadMap1(a.qnSvgaAnimationMap, e, n);
       else {
@@ -36888,7 +36904,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -36947,7 +36963,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -37027,7 +37043,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -37096,7 +37112,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -37177,7 +37193,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -37258,7 +37274,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -37354,7 +37370,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -37413,7 +37429,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -37475,7 +37491,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.continuePlayEpId = e.int64().toString();
       else {
@@ -37534,7 +37550,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -37625,7 +37641,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -37682,7 +37698,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -37725,7 +37741,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -37792,7 +37808,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -37889,7 +37905,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -37972,7 +37988,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.needWatchProgress = e.bool();
       else {
@@ -38037,7 +38053,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -38201,7 +38217,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -38266,7 +38282,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -38317,7 +38333,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -38362,7 +38378,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -38416,7 +38432,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -38481,7 +38497,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -38571,7 +38587,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -38658,7 +38674,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -38723,7 +38739,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -38798,7 +38814,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.shake = ap.internalBinaryRead(e, e.uint32(), n, a.shake);
       else {
@@ -38849,7 +38865,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -38913,7 +38929,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -38969,7 +38985,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -39089,7 +39105,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -39134,7 +39150,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.url = e.string();
       else {
@@ -39177,7 +39193,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -39248,7 +39264,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -39345,7 +39361,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -39425,7 +39441,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -39570,7 +39586,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -39752,7 +39768,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -39828,7 +39844,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -39890,7 +39906,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t)
         a.playDubbingInfo = Am.internalBinaryRead(
@@ -39946,7 +39962,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -40069,7 +40085,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -40164,7 +40180,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, r] = t.tag();
       switch (e) {
         case 1:
@@ -40186,7 +40202,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -40298,7 +40314,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 5:
@@ -40390,7 +40406,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -40548,7 +40564,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -40668,7 +40684,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -40779,7 +40795,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.trialSupport = e.bool();
       else {
@@ -40819,7 +40835,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -40868,7 +40884,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -40928,7 +40944,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -40986,7 +41002,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.canWatch = e.int32();
       else {
@@ -41036,7 +41052,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -41102,7 +41118,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -41166,7 +41182,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -41222,7 +41238,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -41288,7 +41304,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.segment.push(Jm.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -41327,7 +41343,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.file = e.string();
       else {
@@ -41379,7 +41395,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -41487,7 +41503,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -41606,7 +41622,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -41659,7 +41675,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -41712,7 +41728,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -41777,7 +41793,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -41818,7 +41834,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -41890,7 +41906,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -41978,7 +41994,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -42054,7 +42070,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (8 === t)
         a.tryWatchPromptBar = Gm.internalBinaryRead(
@@ -42113,7 +42129,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -42261,7 +42277,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -42347,7 +42363,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -42450,7 +42466,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -42540,7 +42556,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -42586,7 +42602,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -42628,7 +42644,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -42670,7 +42686,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -42738,7 +42754,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -42873,7 +42889,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -42963,7 +42979,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43045,7 +43061,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43096,7 +43112,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43150,7 +43166,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43210,7 +43226,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43286,7 +43302,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43333,7 +43349,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43396,7 +43412,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43500,7 +43516,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43547,7 +43563,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43590,7 +43606,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43657,7 +43673,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43750,7 +43766,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43828,7 +43844,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43903,7 +43919,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43952,7 +43968,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -43981,7 +43997,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -44037,7 +44053,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -44097,7 +44113,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -44157,7 +44173,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -44224,7 +44240,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -44495,7 +44511,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -45093,7 +45109,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -45153,7 +45169,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -45223,7 +45239,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -45285,7 +45301,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -45395,7 +45411,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -45470,7 +45486,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -45529,7 +45545,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -45597,7 +45613,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -45675,7 +45691,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -45728,7 +45744,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -45797,7 +45813,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -45877,7 +45893,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -45926,7 +45942,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -45980,7 +45996,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -46031,7 +46047,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -46092,7 +46108,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -46181,7 +46197,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -46281,7 +46297,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -46340,7 +46356,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -46412,7 +46428,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.content = e.string();
       else {
@@ -46464,7 +46480,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -46543,7 +46559,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -46592,7 +46608,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.status = e.int32();
       else {
@@ -46633,7 +46649,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -46684,7 +46700,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.jsonStr = e.string();
       else {
@@ -46735,7 +46751,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -46858,7 +46874,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -46922,7 +46938,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -47035,7 +47051,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -47172,7 +47188,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -47456,7 +47472,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -47676,7 +47692,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -47753,7 +47769,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -47855,7 +47871,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -47899,7 +47915,7 @@
       a,
       r = t.uint32(),
       o = t.pos + r;
+    for (; t.pos < o; ) {
-    for (; t.pos < o;) {
       let [e, n] = t.tag();
       switch (e) {
         case 1:
@@ -47979,7 +47995,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -48076,7 +48092,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -48135,7 +48151,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -48185,7 +48201,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.idList = e.string();
       else {
@@ -48219,7 +48235,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       if (1 === t) a.items.push(Rh.internalBinaryRead(e, e.uint32(), n));
       else {
@@ -48272,7 +48288,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -48375,7 +48391,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -48555,7 +48571,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -48899,7 +48915,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -49034,7 +49050,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -49148,7 +49164,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -49252,7 +49268,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -49364,7 +49380,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -49425,7 +49441,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -49512,7 +49528,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -49637,7 +49653,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -49772,7 +49788,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -49844,7 +49860,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -49939,7 +49955,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -50074,7 +50090,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -50200,7 +50216,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -50313,7 +50329,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -50396,7 +50412,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -50445,7 +50461,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -50516,7 +50532,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -50607,7 +50623,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -50672,7 +50688,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -50781,7 +50797,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -50900,7 +50916,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -50987,7 +51003,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -51141,7 +51157,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -51259,7 +51275,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -51458,7 +51474,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -51620,7 +51636,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -51670,7 +51686,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -51755,7 +51771,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -51903,7 +51919,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52004,7 +52020,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52076,7 +52092,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52152,7 +52168,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52205,7 +52221,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52251,7 +52267,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52293,7 +52309,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52340,7 +52356,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52390,7 +52406,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52449,7 +52465,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52516,7 +52532,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52598,7 +52614,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52683,7 +52699,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52750,7 +52766,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52821,7 +52837,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52872,7 +52888,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52923,7 +52939,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -52982,7 +52998,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -53047,7 +53063,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -53134,7 +53150,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -53246,7 +53262,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -53333,7 +53349,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -53390,7 +53406,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
@@ -53453,7 +53469,7 @@
   internalBinaryRead(e, t, n, i) {
     let a = i ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, i] = e.tag();
       switch (t) {
         case 1:
```
</details>
- Scripts/sources/VirgilClyne/WeatherKit.request.bundle.js · 更新成功 · +1 / -1

<details>
<summary>展开差异（+1 / -1）</summary>

```diff
@@ -1906,7 +1906,7 @@
   static mergeForecast(e = [], t = []) {
     let a = 0,
       n = 0;
+    for (; a < e.length; ) {
-    for (; a < e.length;) {
       const r = e[a].forecastStart,
         i = n < t.length ? t[n].forecastStart : Number.POSITIVE_INFINITY;
       r === i
```
</details>
- Scripts/sources/VirgilClyne/WeatherKit.response.bundle.js · 更新成功 · +2 / -2

<details>
<summary>展开差异（+2 / -2）</summary>

```diff
@@ -994,7 +994,7 @@
   prep(t, e) {
     t > this.minalign && (this.minalign = t);
     const i = (1 + ~(this.bb.capacity() - this.space + e)) & (t - 1);
+    for (; this.space < i + t + e; ) {
-    for (; this.space < i + t + e;) {
       const t = this.bb.capacity();
       ((this.bb = h.growByteBuffer(this.bb)),
         (this.space += this.bb.capacity() - t));
@@ -3486,7 +3486,7 @@
   static mergeForecast(t = [], e = []) {
     let i = 0,
       a = 0;
+    for (; i < t.length; ) {
-    for (; i < t.length;) {
       const s = t[i].forecastStart,
         n = a < e.length ? e[a].forecastStart : Number.POSITIVE_INFINITY;
       s === n
```
</details>
- Scripts/sources/VirgilClyne/DualSubs.request.bundle.js · 更新成功 · +20 / -14

<details>
<summary>展开差异（+20 / -14）</summary>

```diff
@@ -802,7 +802,10 @@
             languageCode: "fr",
             languageName: { simpleText: "français - 法语" },
           },
+          {
+            languageCode: "sa",
+            languageName: { simpleText: "संस्कृतम् - 梵语" },
+          },
-          { languageCode: "sa", languageName: { simpleText: "संस्कृतम् - 梵语" } },
           {
             languageCode: "fil",
             languageName: { simpleText: "Filipino - 菲律宾语" },
@@ -836,7 +839,10 @@
             languageName: { simpleText: "Kreyòl ayisyen - 海地克里奥尔语" },
           },
           { languageCode: "ko", languageName: { simpleText: "한국어 - 韩语" } },
+          {
+            languageCode: "ha",
+            languageName: { simpleText: "هَوُسَ - 豪萨语" },
+          },
-          { languageCode: "ha", languageName: { simpleText: "هَوُسَ - 豪萨语" } },
           {
             languageCode: "nl",
             languageName: { simpleText: "Nederlands - 荷兰语" },
@@ -2245,7 +2251,7 @@
 }
 function C(e, t) {
   if (e >= 0) {
+    for (; e > 127; ) (t.push((127 & e) | 128), (e >>>= 7));
-    for (; e > 127;) (t.push((127 & e) | 128), (e >>>= 7));
     t.push(e);
   } else {
     for (let a = 0; a < 9; a++) (t.push((127 & e) | 128), (e >>= 7));
@@ -2452,7 +2458,7 @@
     let t = this.pos;
     switch (e) {
       case b.Varint:
+        for (; 128 & this.buf[this.pos++]; );
-        for (; 128 & this.buf[this.pos++];);
         break;
       case b.Bit64:
         this.pos += 4;
@@ -2465,7 +2471,7 @@
         break;
       case b.StartGroup:
         let a;
+        for (; (a = this.tag()[1]) !== b.EndGroup; ) this.skip(a);
-        for (; (a = this.tag()[1]) !== b.EndGroup;) this.skip(a);
         break;
       default:
         throw new Error("cant skip wire type " + e);
@@ -2598,7 +2604,7 @@
     );
   }
   uint32(e) {
+    for (j(e); e > 127; ) (this.buf.push((127 & e) | 128), (e >>>= 7));
-    for (j(e); e > 127;) (this.buf.push((127 & e) | 128), (e >>>= 7));
     return (this.buf.push(e), this);
   }
   int32(e) {
@@ -3429,7 +3435,7 @@
   read(e, t, a, n) {
     this.prepare();
     const s = void 0 === n ? e.len : e.pos + n;
+    for (; e.pos < s; ) {
-    for (; e.pos < s;) {
       const [n, s] = e.tag(),
         r = this.fieldNoToField.get(n);
       if (!r) {
@@ -3459,7 +3465,7 @@
             let a = i[l];
             if (s == b.LengthDelimited && t != G.STRING && t != G.BYTES) {
               let s = e.uint32() + e.pos;
+              for (; e.pos < s; ) a.push(this.scalar(e, t, n));
-              for (; e.pos < s;) a.push(this.scalar(e, t, n));
             } else a.push(this.scalar(e, t, n));
           } else i[l] = this.scalar(e, t, n);
           break;
@@ -3481,7 +3487,7 @@
       s,
       r = t.uint32(),
       i = t.pos + r;
+    for (; t.pos < i; ) {
-    for (; t.pos < i;) {
       let [r, i] = t.tag();
       switch (r) {
         case 1:
@@ -3981,7 +3987,7 @@
   internalBinaryRead(e, t, a, n) {
     let s = n ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, n] = e.tag();
       switch (t) {
         case 1:
@@ -4026,7 +4032,7 @@
   internalBinaryRead(e, t, a, n) {
     let s = n ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, n] = e.tag();
       switch (t) {
         case 1:
@@ -4102,7 +4108,7 @@
   internalBinaryRead(e, t, a, n) {
     let s = n ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, n] = e.tag();
       switch (t) {
         case 1:
@@ -4173,7 +4179,7 @@
   internalBinaryRead(e, t, a, n) {
     let s = n ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, n] = e.tag();
       if (1 === t) this.binaryReadMap1(s.params, e, a);
       else {
@@ -4193,7 +4199,7 @@
       s,
       r = t.uint32(),
       i = t.pos + r;
+    for (; t.pos < i; ) {
-    for (; t.pos < i;) {
       let [e, a] = t.tag();
       switch (e) {
         case 1:
```
</details>
- Scripts/sources/VirgilClyne/DualSubs.response.bundle.js · 更新成功 · +15 / -9

<details>
<summary>展开差异（+15 / -9）</summary>

```diff
@@ -729,7 +729,10 @@
             languageCode: "fr",
             languageName: { simpleText: "français - 法语" },
           },
+          {
+            languageCode: "sa",
+            languageName: { simpleText: "संस्कृतम् - 梵语" },
+          },
-          { languageCode: "sa", languageName: { simpleText: "संस्कृतम् - 梵语" } },
           {
             languageCode: "fil",
             languageName: { simpleText: "Filipino - 菲律宾语" },
@@ -763,7 +766,10 @@
             languageName: { simpleText: "Kreyòl ayisyen - 海地克里奥尔语" },
           },
           { languageCode: "ko", languageName: { simpleText: "한국어 - 韩语" } },
+          {
+            languageCode: "ha",
+            languageName: { simpleText: "هَوُسَ - 豪萨语" },
+          },
-          { languageCode: "ha", languageName: { simpleText: "هَوُسَ - 豪萨语" } },
           {
             languageCode: "nl",
             languageName: { simpleText: "Nederlands - 荷兰语" },
@@ -1908,7 +1914,7 @@
 }
 function C(e, a) {
   if (e >= 0) {
+    for (; e > 127; ) (a.push((127 & e) | 128), (e >>>= 7));
-    for (; e > 127;) (a.push((127 & e) | 128), (e >>>= 7));
     a.push(e);
   } else {
     for (let t = 0; t < 9; t++) (a.push((127 & e) | 128), (e >>= 7));
@@ -2115,7 +2121,7 @@
     let a = this.pos;
     switch (e) {
       case h.Varint:
+        for (; 128 & this.buf[this.pos++]; );
-        for (; 128 & this.buf[this.pos++];);
         break;
       case h.Bit64:
         this.pos += 4;
@@ -2128,7 +2134,7 @@
         break;
       case h.StartGroup:
         let t;
+        for (; (t = this.tag()[1]) !== h.EndGroup; ) this.skip(t);
-        for (; (t = this.tag()[1]) !== h.EndGroup;) this.skip(t);
         break;
       default:
         throw new Error("cant skip wire type " + e);
@@ -2261,7 +2267,7 @@
     );
   }
   uint32(e) {
+    for (D(e); e > 127; ) (this.buf.push((127 & e) | 128), (e >>>= 7));
-    for (D(e); e > 127;) (this.buf.push((127 & e) | 128), (e >>>= 7));
     return (this.buf.push(e), this);
   }
   int32(e) {
@@ -3092,7 +3098,7 @@
   read(e, a, t, n) {
     this.prepare();
     const s = void 0 === n ? e.len : e.pos + n;
+    for (; e.pos < s; ) {
-    for (; e.pos < s;) {
       const [n, s] = e.tag(),
         r = this.fieldNoToField.get(n);
       if (!r) {
@@ -3122,7 +3128,7 @@
             let t = i[l];
             if (s == h.LengthDelimited && a != X.STRING && a != X.BYTES) {
               let s = e.uint32() + e.pos;
+              for (; e.pos < s; ) t.push(this.scalar(e, a, n));
-              for (; e.pos < s;) t.push(this.scalar(e, a, n));
             } else t.push(this.scalar(e, a, n));
           } else i[l] = this.scalar(e, a, n);
           break;
@@ -3144,7 +3150,7 @@
       s,
       r = a.uint32(),
       i = a.pos + r;
+    for (; a.pos < i; ) {
-    for (; a.pos < i;) {
       let [r, i] = a.tag();
       switch (r) {
         case 1:
```
</details>
- Scripts/sources/VirgilClyne/Subtitles.response.bundle.js · 更新成功 · +16 / -8

<details>
<summary>展开差异（+16 / -8）</summary>

```diff
@@ -832,7 +832,7 @@
     (this.#u.push(e), this.#d.push(a), this.#m(this.#u, this.#d));
   }
   delete(e, a) {
+    for (; this.#u.indexOf(e) > -1; )
-    for (; this.#u.indexOf(e) > -1;)
       (this.#d.splice(this.#u.indexOf(e), 1),
         this.#u.splice(this.#u.indexOf(e), 1));
     this.#m(this.#u, this.#d);
@@ -1160,7 +1160,7 @@
             s = { children: [] };
           let n = s;
           const o = [];
+          for (let e = 0; e < t; ) {
-          for (let e = 0; e < t;) {
             const t = a[e++];
             t && l(t);
             const s = a[e++];
@@ -1175,7 +1175,7 @@
             switch (t[0]) {
               case "/": {
                 const a = e.replace(/^\/|[\s/].*$/g, "").toLowerCase();
+                for (; o.length; ) {
-                for (; o.length;) {
                   const e = n?.name?.toLowerCase?.();
                   if (((n = o.pop()), e === a)) break;
                 }
@@ -1247,7 +1247,7 @@
               ((e = (function (e, a) {
                 var t = 0,
                   s = [];
+                for (; t < e.length; ) s.push(e.slice(t, (t += a)));
-                for (; t < e.length;) s.push(e.slice(t, (t += a)));
                 return s;
               })(e, 2)),
                 (t = Object.fromEntries(e)));
@@ -1758,7 +1758,10 @@
             languageCode: "fr",
             languageName: { simpleText: "français - 法语" },
           },
+          {
+            languageCode: "sa",
+            languageName: { simpleText: "संस्कृतम् - 梵语" },
+          },
-          { languageCode: "sa", languageName: { simpleText: "संस्कृतम् - 梵语" } },
           {
             languageCode: "fil",
             languageName: { simpleText: "Filipino - 菲律宾语" },
@@ -1792,7 +1795,10 @@
             languageName: { simpleText: "Kreyòl ayisyen - 海地克里奥尔语" },
           },
           { languageCode: "ko", languageName: { simpleText: "한국어 - 韩语" } },
+          {
+            languageCode: "ha",
+            languageName: { simpleText: "هَوُسَ - 豪萨语" },
+          },
-          { languageCode: "ha", languageName: { simpleText: "هَوُسَ - 豪萨语" } },
           {
             languageCode: "nl",
             languageName: { simpleText: "Nederlands - 荷兰语" },
@@ -2919,6 +2925,7 @@
         ),
       )));
       g < c && u < d;
+
     ) {
       const a = e.events[g].tStartMs,
         s = t.events[u].tStartMs,
@@ -2981,6 +2988,7 @@
         ),
       )));
       g < c && u < d;
+
     ) {
       const a = parseInt(e.timedtext.body.p[g]["@t"], 10),
         s = parseInt(t.timedtext.body.p[u]["@t"], 10),
@@ -3017,7 +3025,7 @@
       g = 0;
     const u = e?.body?.length,
       c = t?.body?.length;
+    for (; l < u && g < c; ) {
-    for (; l < u && g < c;) {
       const a = e.body[l].timeStamp,
         s = t.body[g].timeStamp,
         u = e.body[l + 1]?.timeStamp ?? a,
@@ -3052,7 +3060,7 @@
       g = 0;
     const u = e?.length,
       c = t?.length;
+    for (; l < u && g < c; ) {
-    for (; l < u && g < c;) {
       const a = e[l].startTimeMs,
         u = t[g].startTimeMs + s,
         c = e[l + 1]?.startTimeMs ?? a,
```
</details>
- Scripts/sources/VirgilClyne/Translate.response.bundle.js · 更新成功 · +27 / -21

<details>
<summary>展开差异（+27 / -21）</summary>

```diff
@@ -832,7 +832,7 @@
     (this.#c.push(e), this.#d.push(t), this.#h(this.#c, this.#d));
   }
   delete(e, t) {
+    for (; this.#c.indexOf(e) > -1; )
-    for (; this.#c.indexOf(e) > -1;)
       (this.#d.splice(this.#c.indexOf(e), 1),
         this.#c.splice(this.#c.indexOf(e), 1));
     this.#h(this.#c, this.#d);
@@ -1160,7 +1160,7 @@
             n = { children: [] };
           let s = n;
           const r = [];
+          for (let e = 0; e < a; ) {
-          for (let e = 0; e < a;) {
             const a = t[e++];
             a && l(a);
             const n = t[e++];
@@ -1175,7 +1175,7 @@
             switch (a[0]) {
               case "/": {
                 const t = e.replace(/^\/|[\s/].*$/g, "").toLowerCase();
+                for (; r.length; ) {
-                for (; r.length;) {
                   const e = s?.name?.toLowerCase?.();
                   if (((s = r.pop()), e === t)) break;
                 }
@@ -1247,7 +1247,7 @@
               ((e = (function (e, t) {
                 var a = 0,
                   n = [];
+                for (; a < e.length; ) n.push(e.slice(a, (a += t)));
-                for (; a < e.length;) n.push(e.slice(a, (a += t)));
                 return n;
               })(e, 2)),
                 (a = Object.fromEntries(e)));
@@ -1758,7 +1758,10 @@
             languageCode: "fr",
             languageName: { simpleText: "français - 法语" },
           },
+          {
+            languageCode: "sa",
+            languageName: { simpleText: "संस्कृतम् - 梵语" },
+          },
-          { languageCode: "sa", languageName: { simpleText: "संस्कृतम् - 梵语" } },
           {
             languageCode: "fil",
             languageName: { simpleText: "Filipino - 菲律宾语" },
@@ -1792,7 +1795,10 @@
             languageName: { simpleText: "Kreyòl ayisyen - 海地克里奥尔语" },
           },
           { languageCode: "ko", languageName: { simpleText: "한국어 - 韩语" } },
+          {
+            languageCode: "ha",
+            languageName: { simpleText: "هَوُسَ - 豪萨语" },
+          },
-          { languageCode: "ha", languageName: { simpleText: "هَوُسَ - 豪萨语" } },
           {
             languageCode: "nl",
             languageName: { simpleText: "Nederlands - 荷兰语" },
@@ -3924,7 +3930,7 @@
 }
 function F(e, t) {
   if (e >= 0) {
+    for (; e > 127; ) (t.push((127 & e) | 128), (e >>>= 7));
-    for (; e > 127;) (t.push((127 & e) | 128), (e >>>= 7));
     t.push(e);
   } else {
     for (let a = 0; a < 9; a++) (t.push((127 & e) | 128), (e >>= 7));
@@ -4131,7 +4137,7 @@
     let t = this.pos;
     switch (e) {
       case $.Varint:
+        for (; 128 & this.buf[this.pos++]; );
-        for (; 128 & this.buf[this.pos++];);
         break;
       case $.Bit64:
         this.pos += 4;
@@ -4144,7 +4150,7 @@
         break;
       case $.StartGroup:
         let a;
+        for (; (a = this.tag()[1]) !== $.EndGroup; ) this.skip(a);
-        for (; (a = this.tag()[1]) !== $.EndGroup;) this.skip(a);
         break;
       default:
         throw new Error("cant skip wire type " + e);
@@ -4277,7 +4283,7 @@
     );
   }
   uint32(e) {
+    for (q(e); e > 127; ) (this.buf.push((127 & e) | 128), (e >>>= 7));
-    for (q(e); e > 127;) (this.buf.push((127 & e) | 128), (e >>>= 7));
     return (this.buf.push(e), this);
   }
   int32(e) {
@@ -5108,7 +5114,7 @@
   read(e, t, a, n) {
     this.prepare();
     const s = void 0 === n ? e.len : e.pos + n;
+    for (; e.pos < s; ) {
-    for (; e.pos < s;) {
       const [n, s] = e.tag(),
         r = this.fieldNoToField.get(n);
       if (!r) {
@@ -5138,7 +5144,7 @@
             let a = i[l];
             if (s == $.LengthDelimited && t != ie.STRING && t != ie.BYTES) {
               let s = e.uint32() + e.pos;
+              for (; e.pos < s; ) a.push(this.scalar(e, t, n));
-              for (; e.pos < s;) a.push(this.scalar(e, t, n));
             } else a.push(this.scalar(e, t, n));
           } else i[l] = this.scalar(e, t, n);
           break;
@@ -5160,7 +5166,7 @@
       s,
       r = t.uint32(),
       i = t.pos + r;
+    for (; t.pos < i; ) {
-    for (; t.pos < i;) {
       let [r, i] = t.tag();
       switch (r) {
         case 1:
@@ -5805,7 +5811,7 @@
   internalBinaryRead(e, t, a, n) {
     let s = n ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, n] = e.tag();
       switch (t) {
         case 1:
@@ -5862,7 +5868,7 @@
   internalBinaryRead(e, t, a, n) {
     let s = n ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, n] = e.tag();
       switch (t) {
         case 1:
@@ -5924,7 +5930,7 @@
   internalBinaryRead(e, t, a, n) {
     let s = n ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, n] = e.tag();
       switch (t) {
         case 1:
@@ -5977,7 +5983,7 @@
   internalBinaryRead(e, t, a, n) {
     let s = n ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, n] = e.tag();
       switch (t) {
         case 1:
@@ -6033,7 +6039,7 @@
   internalBinaryRead(e, t, a, n) {
     let s = n ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, n] = e.tag();
       switch (t) {
         case 1:
@@ -6077,7 +6083,7 @@
   internalBinaryRead(e, t, a, n) {
     let s = n ?? this.create(),
       r = e.pos + t;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [t, n] = e.tag();
       switch (t) {
         case 1:
@@ -6186,7 +6192,7 @@
     internalBinaryRead(e, t, a, n) {
       let s = n ?? this.create(),
         r = e.pos + t;
+      for (; e.pos < r; ) {
-      for (; e.pos < r;) {
         let [t, n] = e.tag();
         switch (t) {
           case 1:
@@ -6331,7 +6337,7 @@
         t.log("☑️ Chunk Array");
         let n = 0,
           s = [];
+        for (; n < e.length; ) s.push(e.slice(n, (n += a)));
-        for (; n < e.length;) s.push(e.slice(n, (n += a)));
         return s;
       })(n, c);
       g = await Promise.all(
```
</details>
- Scripts/sources/ZenmoFeiShi/youtube.response.ZenmoFeiShi.js · 更新成功 · +94 / -91

<details>
<summary>展开差异（+94 / -91）</summary>

```diff
@@ -47,6 +47,7 @@
           A = 0,
           j = -1;
         k < T;
+
       ) {
         for (
           C = k <= le ? 32 : (T - k) | 0;
@@ -365,7 +366,7 @@
   }
   function Ke(l, e) {
     if (l >= 0) {
+      for (; l > 127; ) (e.push((l & 127) | 128), (l = l >>> 7));
-      for (; l > 127;) (e.push((l & 127) | 128), (l = l >>> 7));
       e.push(l);
     } else {
       for (let t = 0; t < 9; t++) (e.push((l & 127) | 128), (l = l >> 7));
@@ -575,7 +576,7 @@
       let t = this.pos;
       switch (e) {
         case d.Varint:
+          for (; this.buf[this.pos++] & 128; );
-          for (; this.buf[this.pos++] & 128;);
           break;
         case d.Bit64:
           this.pos += 4;
@@ -588,7 +589,7 @@
           break;
         case d.StartGroup:
           let i;
+          for (; (i = this.tag()[1]) !== d.EndGroup; ) this.skip(i);
-          for (; (i = this.tag()[1]) !== d.EndGroup;) this.skip(i);
           break;
         default:
           throw new Error("cant skip wire type " + e);
@@ -730,7 +731,7 @@
       );
     }
     uint32(e) {
+      for (X(e); e > 127; ) (this.buf.push((e & 127) | 128), (e = e >>> 7));
-      for (X(e); e > 127;) (this.buf.push((e & 127) | 128), (e = e >>> 7));
       return (this.buf.push(e), this);
     }
     int32(e) {
@@ -1534,7 +1535,7 @@
     read(e, t, n, i) {
       this.prepare();
       let r = i === void 0 ? e.len : e.pos + i;
+      for (; e.pos < r; ) {
-      for (; e.pos < r;) {
         let [c, a] = e.tag(),
           o = this.fieldNoToField.get(c);
         if (!o) {
@@ -1564,7 +1565,7 @@
               let W = s[g];
               if (a == d.LengthDelimited && b != p.STRING && b != p.BYTES) {
                 let k = e.uint32() + e.pos;
+                for (; e.pos < k; ) W.push(this.scalar(e, b, m));
-                for (; e.pos < k;) W.push(this.scalar(e, b, m));
               } else W.push(this.scalar(e, b, m));
             } else s[g] = this.scalar(e, b, m);
             break;
@@ -1587,7 +1588,7 @@
         r = t.pos + i,
         c,
         a;
+      for (; t.pos < r; ) {
-      for (; t.pos < r;) {
         let [o, s] = t.tag();
         switch (o) {
           case 1:
@@ -2029,7 +2030,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -2072,7 +2073,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -2120,7 +2121,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 6:
@@ -2171,7 +2172,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -2219,7 +2220,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -2268,7 +2269,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -2356,7 +2357,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 58173949:
@@ -2436,7 +2437,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -2479,7 +2480,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 58174010:
@@ -2529,7 +2530,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 4:
@@ -2582,7 +2583,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -2639,7 +2640,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 50195462:
@@ -2725,7 +2726,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -2773,7 +2774,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 153515154:
@@ -2826,7 +2827,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 172660663:
@@ -2877,7 +2878,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -2943,7 +2944,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 168777401:
@@ -2993,7 +2994,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 5:
@@ -3048,7 +3049,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 465160965:
@@ -3098,7 +3099,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 4:
@@ -3154,7 +3155,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -3202,7 +3203,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 183314536:
@@ -3252,7 +3253,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -3290,7 +3291,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 5:
@@ -3345,7 +3346,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 51431404:
@@ -3401,7 +3402,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -3445,7 +3446,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 3:
@@ -3508,7 +3509,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 7:
@@ -3567,7 +3568,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 51779735:
@@ -3615,7 +3616,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -3664,7 +3665,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 4:
@@ -3732,7 +3733,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 50195462:
@@ -3796,7 +3797,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 2:
@@ -3839,7 +3840,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -3887,7 +3888,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 139608561:
@@ -3937,7 +3938,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 8:
@@ -3985,7 +3986,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 139970731:
@@ -4035,7 +4036,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 12:
@@ -4085,7 +4086,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 4:
@@ -4142,7 +4143,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 117866661:
@@ -4198,7 +4199,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -4242,7 +4243,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 318370163:
@@ -4308,7 +4309,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -4361,7 +4362,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 7:
@@ -4461,7 +4462,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 84813246:
@@ -4511,7 +4512,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 4:
@@ -4560,7 +4561,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 21:
@@ -4631,7 +4632,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 151635310:
@@ -4686,7 +4687,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 64657230:
@@ -4746,7 +4747,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -4796,7 +4797,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -4856,7 +4857,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -4992,7 +4993,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -5036,7 +5037,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 51621377:
@@ -5126,7 +5127,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -5212,7 +5213,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -5311,12 +5312,12 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 2:
               if (o === d.LengthDelimited)
+                for (let g = e.int32() + e.pos; e.pos < g; )
-                for (let g = e.int32() + e.pos; e.pos < g;)
                   r.captionTrackIndices.push(e.int32());
               else r.captionTrackIndices.push(e.int32());
               break;
@@ -5388,7 +5389,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -5441,7 +5442,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 424701016:
@@ -5520,7 +5521,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 6:
@@ -5583,7 +5584,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 88478200:
@@ -5659,7 +5660,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -5750,7 +5751,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 2:
@@ -5817,7 +5818,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -5860,7 +5861,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 61331416:
@@ -5924,7 +5925,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 2:
@@ -6022,7 +6023,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 81212182:
@@ -6070,7 +6071,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -6119,7 +6120,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -6171,7 +6172,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -6209,7 +6210,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 1:
@@ -6253,7 +6254,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [a, o] = e.tag();
           switch (a) {
             case 2:
@@ -6722,12 +6723,14 @@
           if (idx < 0) break;
           let end = p + idx + NEEDLES[i].length;
           while (end < b.length && isIdChar(b[end])) end++;
+          if (
+            !(
+              b[end] === 46 &&
+              b[end + 1] === 101 &&
+              b[end + 2] === 109 &&
+              b[end + 3] === 108
+            )
+          )
-          if (!(
-            b[end] === 46 &&
-            b[end + 1] === 101 &&
-            b[end + 2] === 109 &&
-            b[end + 3] === 108
-          ))
             return true;
           p = p + idx + 1;
         }
@@ -6923,7 +6926,7 @@
           c = i.pos + r,
           a = new _e(),
           o = !1;
+        for (; i.pos < c; ) {
-        for (; i.pos < c;) {
           let [s, u] = i.tag();
           if (s === 1 && u === 2) {
             let g = i.uint32(),
@@ -6934,7 +6937,7 @@
               let S = new Je(m),
                 Z = new _e(),
                 ae = !1;
+              for (; S.pos < S.len; ) {
-              for (; S.pos < S.len;) {
                 let [pe, qe] = S.tag();
                 if (pe === 1 && qe === 2) {
                   let he = S.uint32(),
@@ -7009,7 +7012,7 @@
             o = c.pos + a,
             s = new _e(),
             u = !1;
+          for (; c.pos < o; ) {
-          for (; c.pos < o;) {
             let [g, b] = c.tag();
             if (g === 1 && b === 2) {
               let m = c.uint32(),
@@ -7259,7 +7262,7 @@
     }
     iterate(e = {}, t, n) {
       let i = typeof e == "object" ? [e] : [];
+      for (; i.length; ) {
-      for (; i.length;) {
         let r = i.pop(),
           c = Object.keys(r);
         for (let a of c) {
@@ -7432,7 +7435,7 @@
           c = new Int32Array(256).fill(r + 1);
         for (let o = 0; o < r; o++) c[n[o]] = r - o;
         let a = 0;
+        for (; a <= i - r; ) {
-        for (; a <= i - r;) {
           if (
             t[a] === n[0] &&
             t[a + 1] === n[1] &&
```
</details>
- Scripts/sources/app2smile/tieba-proto.js · 更新成功 · +48 / -46

<details>
<summary>展开差异（+48 / -46）</summary>

```diff
@@ -34,12 +34,12 @@
     },
     prepend: function (n) {
       if (Array.isArray(n))
+        for (var e = n; e.length; ) this.tokens.push(e.pop());
-        for (var e = n; e.length;) this.tokens.push(e.pop());
       else this.tokens.push(n);
     },
     push: function (n) {
       if (Array.isArray(n))
+        for (var e = n; e.length; ) this.tokens.unshift(e.shift());
-        for (var e = n; e.length;) this.tokens.unshift(e.shift());
       else this.tokens.unshift(n);
     },
   };
@@ -527,7 +527,7 @@
         : _(e, 2048, 65535)
           ? ((i = 2), (r = 224))
           : _(e, 65536, 1114111) && ((i = 3), (r = 240));
+      for (var i, r, t = [(e >> (6 * i)) + r]; 0 < i; )
-      for (var i, r, t = [(e >> (6 * i)) + r]; 0 < i;)
         (t.push(128 | (63 & (e >> (6 * (i - 1))))), --i);
       return t;
     };
@@ -1064,7 +1064,7 @@
           })),
           (this._BOMseen = !1)),
         (this._do_not_flush = Boolean(e.stream)));
+      for (var i, r = new c(n), t = []; ; ) {
-      for (var i, r = new c(n), t = []; ;) {
         var o = r.read();
         if (o === b) break;
         if ((i = this._decoder.handler(r, o)) === w) break;
@@ -1076,6 +1076,7 @@
           (i = this._decoder.handler(r, r.read())) !== w &&
           (null !== i && (Array.isArray(i) ? t.push.apply(t, i) : t.push(i)),
           !r.endOfStream());
+
         );
         this._decoder = null;
       }
@@ -1119,7 +1120,7 @@
         var i,
           r = new c(
             (function (n) {
+              for (var e = String(n), i = e.length, r = 0, t = []; r < i; ) {
-              for (var e = String(n), i = e.length, r = 0, t = []; r < i;) {
                 var o,
                   s = e.charCodeAt(r);
                 (s < 55296 || 57343 < s
@@ -1141,6 +1142,7 @@
           ),
           t = [];
         ;
+
       ) {
         var o = r.read();
         if (o === b) break;
@@ -1655,7 +1657,7 @@
 }
 function varint32write(r, t) {
   if (0 <= r) {
+    for (; 127 < r; ) (t.push((127 & r) | 128), (r >>>= 7));
-    for (; 127 < r;) (t.push((127 & r) | 128), (r >>>= 7));
     t.push(r);
   } else {
     for (let e = 0; e < 9; e++) (t.push((127 & r) | 128), (r >>= 7));
@@ -2342,7 +2344,7 @@
   }
   read(a, n, i, e) {
     this.prepare();
+    for (var r = void 0 === e ? a.len : a.pos + e; a.pos < r; ) {
-    for (var r = void 0 === e ? a.len : a.pos + e; a.pos < r;) {
       var [t, s] = a.tag(),
         o = this.fieldNoToField.get(t);
       if (o) {
@@ -2366,7 +2368,7 @@
                 l != ScalarType.STRING &&
                 l != ScalarType.BYTES
               )
+                for (var f = a.uint32() + a.pos; a.pos < f; )
-                for (var f = a.uint32() + a.pos; a.pos < f;)
                   u.push(this.scalar(a, l, c));
               else u.push(this.scalar(a, l, c));
             } else e[t] = this.scalar(a, l, c);
@@ -2405,7 +2407,7 @@
       n = r.pos + a;
     let i = void 0,
       s = void 0;
+    for (; r.pos < n; ) {
-    for (; r.pos < n;) {
       var [o, l] = r.tag();
       switch (o) {
         case 1:
@@ -2829,7 +2831,7 @@
     );
   }
   uint32(e) {
+    for (assertUInt32(e); 127 < e; )
-    for (assertUInt32(e); 127 < e;)
       (this.buf.push((127 & e) | 128), (e >>>= 7));
     return (this.buf.push(e), this);
   }
@@ -2938,7 +2940,7 @@
       t = this.pos;
     switch (e) {
       case WireType.Varint:
+        for (; 128 & this.buf[this.pos++]; );
-        for (; 128 & this.buf[this.pos++];);
         break;
       case WireType.Bit64:
         this.pos += 4;
@@ -2950,7 +2952,7 @@
         this.pos += a;
         break;
       case WireType.StartGroup:
+        for (; (r = this.tag()[1]) !== WireType.EndGroup; ) this.skip(r);
-        for (; (r = this.tag()[1]) !== WireType.EndGroup;) this.skip(r);
         break;
       default:
         throw new Error("cant skip wire type " + e);
@@ -3110,7 +3112,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (2 === s)
         t.data = FrsPageDataRes.internalBinaryRead(e, e.uint32(), r, t.data);
@@ -3181,7 +3183,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       switch (s) {
         case 2:
@@ -3291,7 +3293,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (2 === s)
         t.feedList.push(LayoutFactory.internalBinaryRead(e, e.uint32(), r));
@@ -3341,7 +3343,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (33 === s)
         t.bannerList = BannerList.internalBinaryRead(
@@ -3398,7 +3400,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (13 === s) t.isAd = e.bool();
       else {
@@ -3446,7 +3448,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (1 === s) t.onlineUsers = e.string();
       else {
@@ -3491,7 +3493,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (2 === s)
         t.data = PbPageDataRes.internalBinaryRead(e, e.uint32(), r, t.data);
@@ -3547,7 +3549,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       switch (s) {
         case 12:
@@ -3627,7 +3629,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (2 === s)
         t.data = PbListDataRes.internalBinaryRead(e, e.uint32(), r, t.data);
@@ -3677,7 +3679,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (6 === s)
         t.firstFloor = Post.internalBinaryRead(e, e.uint32(), r, t.firstFloor);
@@ -3727,7 +3729,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (2 === s)
         t.data = GetFeedAdDataRes.internalBinaryRead(e, e.uint32(), r, t.data);
@@ -3787,7 +3789,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       switch (s) {
         case 1:
@@ -3866,7 +3868,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (2 === s)
         t.data = AdBidDataRes.internalBinaryRead(e, e.uint32(), r, t.data);
@@ -3916,7 +3918,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (1 === s)
         t.bannerList = BannerList.internalBinaryRead(
@@ -3971,7 +3973,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (2 === s)
         t.data = PersonalizedDataRes.internalBinaryRead(
@@ -4038,7 +4040,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       switch (s) {
         case 9:
@@ -4120,7 +4122,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (1 === s) t.bannerUrl = e.string();
       else {
@@ -4165,7 +4167,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (2 === s)
         t.data = ThreadListDataRes.internalBinaryRead(e, e.uint32(), r, t.data);
@@ -4215,7 +4217,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (3 === s)
         t.bannerList = BannerList.internalBinaryRead(
@@ -4270,7 +4272,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (2 === s)
         t.data = GeneralTabListDataRes.internalBinaryRead(
@@ -4329,7 +4331,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (10 === s) t.appList.push(App.internalBinaryRead(e, e.uint32(), r));
       else {
@@ -4383,7 +4385,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       switch (s) {
         case 1:
@@ -4455,7 +4457,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       switch (s) {
         case 30:
@@ -4516,7 +4518,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (1 === s)
         t.recomAlaInfo = AlaLiveInfo.internalBinaryRead(
@@ -4569,7 +4571,7 @@
     return (void (n.id = 0) !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (1 === s) t.id = e.int32();
       else {
@@ -4614,7 +4616,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       switch (s) {
         case 79:
@@ -4689,7 +4691,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (1 === s) t.liveId = e.uint64().toBigInt();
       else {
@@ -4739,7 +4741,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       switch (s) {
         case 54:
@@ -4807,7 +4809,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (1 === s) t.itemId = e.int64().toBigInt();
       else {
@@ -4855,7 +4857,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (1 === s) t.iconUrl = e.string();
       else {
@@ -4901,7 +4903,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (1 === s) t.videoMd5 = e.string();
       else {
@@ -4945,7 +4947,7 @@
     return (void 0 !== e && reflectionMergePartial(this, n, e), n);
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (2 === s)
         t.feed = FeedLayout.internalBinaryRead(e, e.uint32(), r, t.feed);
@@ -5005,7 +5007,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       if (5 === s)
         t.businessInfo.push(FeedKV.internalBinaryRead(e, e.uint32(), r));
@@ -5061,7 +5063,7 @@
     );
   }
   internalBinaryRead(e, n, r, a) {
+    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i; ) {
-    for (var t = null != a ? a : this.create(), i = e.pos + n; e.pos < i;) {
       var [s, o] = e.tag();
       switch (s) {
         case 1:
```
</details>
- Scripts/sources/ddgksf2013/Scripts/60a.js · 更新成功 · +6 / -6

<details>
<summary>展开差异（+6 / -6）</summary>

```diff
@@ -2617,9 +2617,9 @@
                     _0x2c75fc(0x45a, 0x4fe, 0x4fa, 0x420, 0x515) +
                     "r"
                 ](ttqwtx[_0x35844c(0x120, 0xa8, 0x100, 0x10b, 0x74)])
+                [
+                  _0x2c75fc(0x577, 0x4ae, 0x621, 0x538, 0x4f8)
+                ](ttqwtx[_0x2c75fc(0x5ab, 0x62e, 0x59b, 0x514, 0x559)]);
-                [_0x2c75fc(0x577, 0x4ae, 0x621, 0x538, 0x4f8)](
-                  ttqwtx[_0x2c75fc(0x5ab, 0x62e, 0x59b, 0x514, 0x559)],
-                );
             else {
               let _0x2cbc95;
               try {
@@ -3528,9 +3528,9 @@
               _0x40828e(0x334, 0x404, 0x3a3, 0x495, 0x405) +
               "r"
           ](_0x107770[_0x479201(0x3c0, 0x3e3, 0x3e3, 0x3b1, 0x448)])
+          [
+            _0x3532f7(0x72, 0x73, 0x12a, 0x1c, 0xe6)
+          ](_0x107770[_0xa325d8(-0xd3, -0x102, -0x177, -0x150, -0xa2)]);
-          [_0x3532f7(0x72, 0x73, 0x12a, 0x1c, 0xe6)](
-            _0x107770[_0xa325d8(-0xd3, -0x102, -0x177, -0x150, -0xa2)],
-          );
     } else {
       if (
         _0x107770[_0x40828e(0x340, 0x3ea, 0x4bd, 0x3b9, 0x361)](
```
</details>
- Scripts/sources/ddgksf2013/Scripts/60s.js · 更新成功 · +6 / -6

<details>
<summary>展开差异（+6 / -6）</summary>

```diff
@@ -1919,9 +1919,9 @@
                       _0x3d7d20(-0x191, -0x1c2, -0xa7, -0x41, -0xfd) +
                       "r"
                   ](SlrReQ[_0x3d7d20(-0x17c, -0x113, -0x1fc, -0x22e, -0x17f)])
+                  [
+                    _0x17e358(0x5fb, 0x5df, 0x5dc, 0x56c, 0x547)
+                  ](SlrReQ[_0x5e9223(-0x12a, -0x8a, -0x127, 0x3b, 0x32)]);
-                  [_0x17e358(0x5fb, 0x5df, 0x5dc, 0x56c, 0x547)](
-                    SlrReQ[_0x5e9223(-0x12a, -0x8a, -0x127, 0x3b, 0x32)],
-                  );
               else
                 _0x4740bf[_0x3d7d20(-0x13e, -0x290, -0x220, -0x23b, -0x1e7)](
                   _0x10d502,
@@ -3638,9 +3638,9 @@
                   _0x3f68e7(0x1ec, 0x130, 0x2b3, 0x1df, 0x121) +
                   "r"
               ](_0x48c4c9[_0x2855c5(0x2de, 0x28e, 0x2a4, 0x219, 0x355)])
+              [
+                _0x478a80(0x51, 0x57, -0x35, -0x1f, -0x4a)
+              ](_0x48c4c9[_0x1db0d5(0x547, 0x50f, 0x5cd, 0x580, 0x5c2)]);
-              [_0x478a80(0x51, 0x57, -0x35, -0x1f, -0x4a)](
-                _0x48c4c9[_0x1db0d5(0x547, 0x50f, 0x5cd, 0x580, 0x5c2)],
-              );
       else {
         if (
           _0x48c4c9[_0x1db0d5(0x431, 0x416, 0x4a1, 0x410, 0x4d4)](
```
</details>
- Scripts/sources/ddgksf2013/Scripts/abchina.js · 更新成功 · +6 / -7

<details>
<summary>展开差异（+6 / -7）</summary>

```diff
@@ -358,9 +358,9 @@
                     _0xec8cdf("\x30\x78\x35\x64\x34") +
                     _0x4133bd("\x30\x78\x35\x63\x30")
                 ](_0xdf6f0c[_0x179a3c("\x30\x78\x35\x64\x36") + "\x68"])
+                [
+                  _0x4133bd("\x30\x78\x35\x61\x37") + "\x79"
+                ](_0xdf6f0c[_0x4133bd("\x30\x78\x35\x36\x34") + "\x71"]);
-                [_0x4133bd("\x30\x78\x35\x61\x37") + "\x79"](
-                  _0xdf6f0c[_0x4133bd("\x30\x78\x35\x36\x34") + "\x71"],
-                );
             } else {
               if (_0x118e30) {
                 if (
@@ -894,10 +894,9 @@
               _0x504aa7("\x30\x78\x34\x62\x37") +
               _0x23a1c0("\x30\x78\x34\x61\x33")
           ](_0x1cefa2[_0x23a1c0("\x30\x78\x34\x38\x65") + "\x56"])
+          [
+            _0x504aa7("\x30\x78\x34\x38\x61") + "\x79"
+          ](_0x521ebc("\x30\x78\x34\x39\x32") + _0x23a1c0("\x30\x78\x34\x39\x61"));
-          [_0x504aa7("\x30\x78\x34\x38\x61") + "\x79"](
-            _0x521ebc("\x30\x78\x34\x39\x32") +
-              _0x23a1c0("\x30\x78\x34\x39\x61"),
-          );
       } else {
         const _0x4c0ea0 = function (_0x353cd7, _0x350897) {
           return usuuu_0x52e3(_0x353cd7 - "\x30\x78\x37\x39\x31", _0x350897);
```
</details>
- Scripts/sources/ddgksf2013/Scripts/bilibili_tmp.js · 更新成功 · +6 / -8

<details>
<summary>展开差异（+6 / -8）</summary>

```diff
@@ -1669,11 +1669,9 @@
                       _0x50373b(0x406, 0x349, 0x44a, 0x494, "89IE") +
                       "r"
                   ](_0x1b53b2[_0x50373b(0x37f, 0x457, 0x460, 0x3c6, "7$kl")])
+                  [
+                    _0x46ae4b(-0x332, "89IE", -0x1f4, -0x313, -0x28f)
+                  ](_0x1b53b2[_0x46ae4b(-0x19c, "9]S4", -0x15a, -0x2ab, -0x23a)]);
-                  [_0x46ae4b(-0x332, "89IE", -0x1f4, -0x313, -0x28f)](
-                    _0x1b53b2[
-                      _0x46ae4b(-0x19c, "9]S4", -0x15a, -0x2ab, -0x23a)
-                    ],
-                  );
               else {
                 if (_0x4a79b1) {
                   if (
@@ -2886,9 +2884,9 @@
                 _0x5ce573(-0x7e, -0x62, "#tRj", -0xfa, -0x99) +
                 "r"
             ](_0x5ebf85[_0x5ce573(-0xff, 0x1a, "zQYK", -0x63, -0xbe)])
+            [
+              _0xe56d22(-0x198, "aoXf", -0xae, -0x270, -0x199)
+            ](_0x5ebf85[_0xe56d22(-0x179, "4Bc5", -0x1ab, -0xa0, -0x15a)]);
-            [_0xe56d22(-0x198, "aoXf", -0xae, -0x270, -0x199)](
-              _0x5ebf85[_0xe56d22(-0x179, "4Bc5", -0x1ab, -0xa0, -0x15a)],
-            );
         else
           _0x4403c8 = _0x13a3fb[
             _0x4f30cc(-0x1be, "aoXf", -0x18d, -0x154, -0x219)
```
</details>
- Scripts/sources/ddgksf2013/Scripts/douban.js · 更新成功 · +7 / -13

<details>
<summary>展开差异（+7 / -13）</summary>

```diff
@@ -606,16 +606,10 @@
           _0x5cb5cc(-"\x30\x78\x33\x64\x33") +
             _0x5cb5cc(-"\x30\x78\x33\x64\x63") +
             _0x5cb5cc(-"\x30\x78\x33\x38\x30")
+        ](_0x5cb5cc(-"\x30\x78\x33\x37\x63") + _0x9af363(-"\x30\x78\x33\x30\x66") + _0x5cb5cc(-"\x30\x78\x34\x30\x30") + _0x203289(-"\x30\x78\x33\x38\x35"))
+        [
+          _0x5cb5cc(-"\x30\x78\x33\x35\x35") + "\x79"
+        ](_0x203289(-"\x30\x78\x33\x33\x33") + _0x5cb5cc(-"\x30\x78\x33\x34\x36"));
-        ](
-          _0x5cb5cc(-"\x30\x78\x33\x37\x63") +
-            _0x9af363(-"\x30\x78\x33\x30\x66") +
-            _0x5cb5cc(-"\x30\x78\x34\x30\x30") +
-            _0x203289(-"\x30\x78\x33\x38\x35"),
-        )
-        [_0x5cb5cc(-"\x30\x78\x33\x35\x35") + "\x79"](
-          _0x203289(-"\x30\x78\x33\x33\x33") +
-            _0x5cb5cc(-"\x30\x78\x33\x34\x36"),
-        );
     } else {
       const _0x384a3d = _0x1680c7
         ? function () {
@@ -1538,9 +1532,9 @@
                 _0x426684(-"\x30\x78\x63\x62") +
                 _0x57a4ba(-"\x30\x78\x36\x66")
             ](_0xf0b817[_0x57a4ba(-"\x30\x78\x38\x35") + "\x64"])
+            [
+              _0x426684(-"\x30\x78\x34\x34") + "\x79"
+            ](_0x57a4ba(-"\x30\x78\x32\x32") + _0x57a4ba(-"\x30\x78\x33\x35"));
-            [_0x426684(-"\x30\x78\x34\x34") + "\x79"](
-              _0x57a4ba(-"\x30\x78\x32\x32") + _0x57a4ba(-"\x30\x78\x33\x35"),
-            );
         } else {
           return !![];
         }
```
</details>
- Scripts/sources/ddgksf2013/Scripts/spotify-proto.js · 更新成功 · +22 / -19

<details>
<summary>展开差异（+22 / -19）</summary>

```diff
@@ -78,7 +78,7 @@
           };
           var b64 = new Array(64);
           var s64 = new Array(123);
+          for (var i = 0; i < 64; )
-          for (var i = 0; i < 64;)
             s64[
               (b64[i] =
                 i < 26
@@ -140,7 +140,7 @@
             var start = offset;
             var j = 0,
               t;
+            for (var i = 0; i < string.length; ) {
-            for (var i = 0; i < string.length;) {
               var c = string.charCodeAt(i++);
               if (c === 61 && j > 1) break;
               if ((c = s64[c]) === undefined) throw Error(invalidEncoding);
@@ -275,7 +275,7 @@
               if (fn === undefined) this._listeners[evt] = [];
               else {
                 var listeners = this._listeners[evt];
+                for (var i = 0; i < listeners.length; )
-                for (var i = 0; i < listeners.length;)
                   if (listeners[i].fn === fn) listeners.splice(i, 1);
                   else ++i;
               }
@@ -287,8 +287,8 @@
             if (listeners) {
               var args = [],
                 i = 1;
+              for (; i < arguments.length; ) args.push(arguments[i++]);
+              for (i = 0; i < listeners.length; )
-              for (; i < arguments.length;) args.push(arguments[i++]);
-              for (i = 0; i < listeners.length;)
                 listeners[i].fn.apply(listeners[i++].ctx, args);
             }
             return this;
@@ -686,7 +686,7 @@
               absolute = isAbsolute(path),
               prefix = "";
             if (absolute) prefix = parts.shift() + "/";
+            for (var i = 0; i < parts.length; ) {
-            for (var i = 0; i < parts.length;) {
               if (parts[i] === "..") {
                 if (i > 0 && parts[i - 1] !== "..") parts.splice(--i, 2);
                 else if (absolute) parts.splice(i, 1);
@@ -2050,13 +2050,15 @@
             throw Error("no such enum: " + name);
           };
           Namespace.prototype.add = function add(object) {
+            if (
+              !(
+                (object instanceof Field && object.extend !== undefined) ||
+                object instanceof Type ||
+                object instanceof Enum ||
+                object instanceof Service ||
+                object instanceof Namespace
+              )
+            )
-            if (!(
-              (object instanceof Field && object.extend !== undefined) ||
-              object instanceof Type ||
-              object instanceof Enum ||
-              object instanceof Service ||
-              object instanceof Namespace
-            ))
               throw TypeError("object must be a valid nested object");
             if (!this.nested) this.nested = {};
             else {
@@ -2852,7 +2854,7 @@
                 object.parent[object.name] = object.values;
             } else if (!(object instanceof OneOf)) {
               if (object instanceof Type)
+                for (var i = 0; i < this.deferred.length; )
-                for (var i = 0; i < this.deferred.length;)
                   if (tryHandleExtension(this, this.deferred[i]))
                     this.deferred.splice(i, 1);
                   else ++i;
@@ -3791,10 +3793,10 @@
           util.LongBits = require(34);
           util.isNode = Boolean(
             typeof global !== "undefined" &&
+              global &&
+              global.process &&
+              global.process.versions &&
+              global.process.versions.node,
-            global &&
-            global.process &&
-            global.process.versions &&
-            global.process.versions.node,
           );
           util.global =
             (util.isNode && global) ||
@@ -4449,7 +4451,8 @@
                   }
                 : function writeBytesBuffer_copy(val, buf, pos) {
                     if (val.copy) val.copy(buf, pos, 0, val.length);
+                    else
+                      for (var i = 0; i < val.length; ) buf[pos++] = val[i++];
-                    else for (var i = 0; i < val.length;) buf[pos++] = val[i++];
                   };
           };
           BufferWriter.prototype.bytes = function write_bytes_buffer(value) {
```
</details>
- Scripts/sources/kelee/Bilibili_proto_response_kokoryh.js · 更新成功 · +63 / -63

<details>
<summary>展开差异（+63 / -63）</summary>

```diff
@@ -523,7 +523,7 @@
 }
 function ke(a, e) {
   if (a >= 0) {
+    for (; a > 127; ) (e.push((a & 127) | 128), (a = a >>> 7));
-    for (; a > 127;) (e.push((a & 127) | 128), (a = a >>> 7));
     e.push(a);
   } else {
     for (let t = 0; t < 9; t++) (e.push((a & 127) | 128), (a = a >> 7));
@@ -732,7 +732,7 @@
     let t = this.pos;
     switch (e) {
       case p.Varint:
+        for (; this.buf[this.pos++] & 128; );
-        for (; this.buf[this.pos++] & 128;);
         break;
       case p.Bit64:
         this.pos += 4;
@@ -745,7 +745,7 @@
         break;
       case p.StartGroup:
         let r;
+        for (; (r = this.tag()[1]) !== p.EndGroup; ) this.skip(r);
-        for (; (r = this.tag()[1]) !== p.EndGroup;) this.skip(r);
         break;
       default:
         throw new Error("cant skip wire type " + e);
@@ -883,7 +883,7 @@
     );
   }
   uint32(e) {
+    for (W(e); e > 127; ) (this.buf.push((e & 127) | 128), (e = e >>> 7));
-    for (W(e); e > 127;) (this.buf.push((e & 127) | 128), (e = e >>> 7));
     return (this.buf.push(e), this);
   }
   int32(e) {
@@ -1673,7 +1673,7 @@
   read(e, t, n, r) {
     this.prepare();
     let i = r === void 0 ? e.len : e.pos + r;
+    for (; e.pos < i; ) {
-    for (; e.pos < i;) {
       let [f, s] = e.tag(),
         o = this.fieldNoToField.get(f);
       if (!o) {
@@ -1703,7 +1703,7 @@
             let v = l[g];
             if (s == p.LengthDelimited && b != c.STRING && b != c.BYTES) {
               let me = e.uint32() + e.pos;
+              for (; e.pos < me; ) v.push(this.scalar(e, b, x));
-              for (; e.pos < me;) v.push(this.scalar(e, b, x));
             } else v.push(this.scalar(e, b, x));
           } else l[g] = this.scalar(e, b, x);
           break;
@@ -1726,7 +1726,7 @@
       i = t.pos + r,
       f,
       s;
+    for (; t.pos < i; ) {
-    for (; t.pos < i;) {
       let [o, l] = t.tag();
       switch (o) {
         case 1:
@@ -2172,7 +2172,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -2236,7 +2236,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -2284,7 +2284,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -2330,7 +2330,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 2:
@@ -2386,7 +2386,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 11:
@@ -2430,7 +2430,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -2453,7 +2453,7 @@
         i = t.pos + r,
         f,
         s;
+      for (; t.pos < i; ) {
-      for (; t.pos < i;) {
         let [o, l] = t.tag();
         switch (o) {
           case 1:
@@ -2503,7 +2503,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -2522,7 +2522,7 @@
             break;
           case 4:
             if (o === p.LengthDelimited)
+              for (let g = e.int32() + e.pos; e.pos < g; )
-              for (let g = e.int32() + e.pos; e.pos < g;)
                 i.unsupportScene.push(e.int32());
             else i.unsupportScene.push(e.int32());
             break;
@@ -2579,7 +2579,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -2622,7 +2622,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 2:
@@ -2661,7 +2661,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 2:
@@ -2722,7 +2722,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 5:
@@ -2764,7 +2764,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -2830,7 +2830,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -2849,7 +2849,7 @@
             break;
           case 4:
             if (o === p.LengthDelimited)
+              for (let g = e.int32() + e.pos; e.pos < g; )
-              for (let g = e.int32() + e.pos; e.pos < g;)
                 i.unsupportScene.push(e.int64().toString());
             else i.unsupportScene.push(e.int64().toString());
             break;
@@ -2908,7 +2908,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -2970,7 +2970,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -3036,7 +3036,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -3085,7 +3085,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 12:
@@ -3127,7 +3127,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -3182,7 +3182,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 4:
@@ -3254,7 +3254,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 9:
@@ -3293,7 +3293,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 28:
@@ -3332,7 +3332,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -3384,7 +3384,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -3430,7 +3430,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -3501,7 +3501,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 3:
@@ -3553,7 +3553,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 7:
@@ -3592,7 +3592,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -3652,7 +3652,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -3709,7 +3709,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 2:
@@ -3776,7 +3776,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -3847,7 +3847,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -3885,7 +3885,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -3940,7 +3940,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -3993,7 +3993,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 6:
@@ -4032,7 +4032,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 2:
@@ -4079,7 +4079,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -4125,7 +4125,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -4168,7 +4168,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -4212,7 +4212,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -4263,7 +4263,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 18:
@@ -4317,7 +4317,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -4388,7 +4388,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 11:
@@ -4449,7 +4449,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 12:
@@ -4504,7 +4504,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -4530,7 +4530,7 @@
         i = t.pos + r,
         f,
         s;
+      for (; t.pos < i; ) {
-      for (; t.pos < i;) {
         let [o, l] = t.tag();
         switch (o) {
           case 1:
@@ -4580,7 +4580,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -4632,7 +4632,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -4671,7 +4671,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 5:
@@ -4732,7 +4732,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 8:
@@ -4772,7 +4772,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -4823,7 +4823,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 1:
@@ -4865,7 +4865,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 4:
@@ -4908,7 +4908,7 @@
     internalBinaryRead(e, t, n, r) {
       let i = r ?? this.create(),
         f = e.pos + t;
+      for (; e.pos < f; ) {
-      for (; e.pos < f;) {
         let [s, o] = e.tag();
         switch (s) {
           case 4:
```
</details>
- Scripts/sources/kelee/Bilibili_proto_request_kokoryh.js · 更新成功 · +27 / -27

<details>
<summary>展开差异（+27 / -27）</summary>

```diff
@@ -15,7 +15,7 @@
     r = ["B", "V", "1", "0", "0", "0", "0", "0", "0", "0", "0", "0"],
     l = r.length - 1,
     o = (t | BigInt(s)) ^ e;
+  for (; o > 0; ) ((r[l] = i[Number(o % BigInt(n))]), (o = o / n), (l -= 1));
-  for (; o > 0;) ((r[l] = i[Number(o % BigInt(n))]), (o = o / n), (l -= 1));
   return (
     ([r[3], r[9]] = [r[9], r[3]]),
     ([r[4], r[7]] = [r[7], r[4]]),
@@ -532,7 +532,7 @@
 }
 function pe(s, e) {
   if (s >= 0) {
+    for (; s > 127; ) (e.push((s & 127) | 128), (s = s >>> 7));
-    for (; s > 127;) (e.push((s & 127) | 128), (s = s >>> 7));
     e.push(s);
   } else {
     for (let t = 0; t < 9; t++) (e.push((s & 127) | 128), (s = s >> 7));
@@ -741,7 +741,7 @@
     let t = this.pos;
     switch (e) {
       case c.Varint:
+        for (; this.buf[this.pos++] & 128; );
-        for (; this.buf[this.pos++] & 128;);
         break;
       case c.Bit64:
         this.pos += 4;
@@ -754,7 +754,7 @@
         break;
       case c.StartGroup:
         let i;
+        for (; (i = this.tag()[1]) !== c.EndGroup; ) this.skip(i);
-        for (; (i = this.tag()[1]) !== c.EndGroup;) this.skip(i);
         break;
       default:
         throw new Error("cant skip wire type " + e);
@@ -892,7 +892,7 @@
     );
   }
   uint32(e) {
+    for (U(e); e > 127; ) (this.buf.push((e & 127) | 128), (e = e >>> 7));
-    for (U(e); e > 127;) (this.buf.push((e & 127) | 128), (e = e >>> 7));
     return (this.buf.push(e), this);
   }
   int32(e) {
@@ -1682,7 +1682,7 @@
   read(e, t, n, i) {
     this.prepare();
     let r = i === void 0 ? e.len : e.pos + i;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [l, o] = e.tag(),
         a = this.fieldNoToField.get(l);
       if (!a) {
@@ -1712,7 +1712,7 @@
             let L = f[y];
             if (o == c.LengthDelimited && m != u.STRING && m != u.BYTES) {
               let ae = e.uint32() + e.pos;
+              for (; e.pos < ae; ) L.push(this.scalar(e, m, x));
-              for (; e.pos < ae;) L.push(this.scalar(e, m, x));
             } else L.push(this.scalar(e, m, x));
           } else f[y] = this.scalar(e, m, x);
           break;
@@ -1735,7 +1735,7 @@
       r = t.pos + i,
       l,
       o;
+    for (; t.pos < r; ) {
-    for (; t.pos < r;) {
       let [a, f] = t.tag();
       switch (a) {
         case 1:
@@ -2201,7 +2201,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 3:
@@ -2253,7 +2253,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 7:
@@ -2292,7 +2292,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 1:
@@ -2352,7 +2352,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 1:
@@ -2409,7 +2409,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 2:
@@ -2476,7 +2476,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 1:
@@ -2543,7 +2543,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 1:
@@ -2581,7 +2581,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 1:
@@ -2636,7 +2636,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 1:
@@ -2689,7 +2689,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 6:
@@ -2746,7 +2746,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 1:
@@ -2804,7 +2804,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 1:
@@ -2892,7 +2892,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 1:
@@ -3034,7 +3034,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 11:
@@ -3095,7 +3095,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 12:
@@ -3150,7 +3150,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 1:
@@ -3176,7 +3176,7 @@
         r = t.pos + i,
         l,
         o;
+      for (; t.pos < r; ) {
-      for (; t.pos < r;) {
         let [a, f] = t.tag();
         switch (a) {
           case 1:
@@ -3226,7 +3226,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 1:
@@ -3278,7 +3278,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [o, a] = e.tag();
         switch (o) {
           case 1:
```
</details>
- Scripts/sources/kelee/YouTube_remove_ads_response.js · 更新成功 · +92 / -91

<details>
<summary>展开差异（+92 / -91）</summary>

```diff
@@ -82,6 +82,7 @@
             j = 0,
             M = -1;
           k < C;
+
         ) {
           for (
             U = k <= de ? 32 : (C - k) | 0;
@@ -418,7 +419,7 @@
   }
   function Ge(l, e) {
     if (l >= 0) {
+      for (; l > 127; ) (e.push((l & 127) | 128), (l = l >>> 7));
-      for (; l > 127;) (e.push((l & 127) | 128), (l = l >>> 7));
       e.push(l);
     } else {
       for (let t = 0; t < 9; t++) (e.push((l & 127) | 128), (l = l >> 7));
@@ -628,7 +629,7 @@
       let t = this.pos;
       switch (e) {
         case f.Varint:
+          for (; this.buf[this.pos++] & 128; );
-          for (; this.buf[this.pos++] & 128;);
           break;
         case f.Bit64:
           this.pos += 4;
@@ -641,7 +642,7 @@
           break;
         case f.StartGroup:
           let i;
+          for (; (i = this.tag()[1]) !== f.EndGroup; ) this.skip(i);
-          for (; (i = this.tag()[1]) !== f.EndGroup;) this.skip(i);
           break;
         default:
           throw new Error("cant skip wire type " + e);
@@ -785,7 +786,7 @@
       );
     }
     uint32(e) {
+      for (X(e); e > 127; ) (this.buf.push((e & 127) | 128), (e = e >>> 7));
-      for (X(e); e > 127;) (this.buf.push((e & 127) | 128), (e = e >>> 7));
       return (this.buf.push(e), this);
     }
     int32(e) {
@@ -1601,7 +1602,7 @@
     read(e, t, n, i) {
       this.prepare();
       let r = i === void 0 ? e.len : e.pos + i;
+      for (; e.pos < r; ) {
-      for (; e.pos < r;) {
         let [c, o] = e.tag(),
           s = this.fieldNoToField.get(c);
         if (!s) {
@@ -1631,7 +1632,7 @@
               let N = a[B];
               if (o == f.LengthDelimited && w != p.STRING && w != p.BYTES) {
                 let k = e.uint32() + e.pos;
+                for (; e.pos < k; ) N.push(this.scalar(e, w, b));
-                for (; e.pos < k;) N.push(this.scalar(e, w, b));
               } else N.push(this.scalar(e, w, b));
             } else a[B] = this.scalar(e, w, b);
             break;
@@ -1654,7 +1655,7 @@
         r = t.pos + i,
         c,
         o;
+      for (; t.pos < r; ) {
-      for (; t.pos < r;) {
         let [s, a] = t.tag();
         switch (s) {
           case 1:
@@ -2102,7 +2103,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2145,7 +2146,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2194,7 +2195,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 6:
@@ -2245,7 +2246,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2293,7 +2294,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2342,7 +2343,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2432,7 +2433,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 58173949:
@@ -2512,7 +2513,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2555,7 +2556,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 58174010:
@@ -2605,7 +2606,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 4:
@@ -2658,7 +2659,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2715,7 +2716,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 50195462:
@@ -2803,7 +2804,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -2851,7 +2852,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 153515154:
@@ -2906,7 +2907,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 172660663:
@@ -2957,7 +2958,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -3023,7 +3024,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 168777401:
@@ -3073,7 +3074,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 5:
@@ -3128,7 +3129,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 465160965:
@@ -3178,7 +3179,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 4:
@@ -3234,7 +3235,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -3282,7 +3283,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 183314536:
@@ -3332,7 +3333,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -3370,7 +3371,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 5:
@@ -3425,7 +3426,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 51431404:
@@ -3481,7 +3482,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -3525,7 +3526,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 3:
@@ -3589,7 +3590,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 7:
@@ -3648,7 +3649,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 51779735:
@@ -3698,7 +3699,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -3748,7 +3749,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 4:
@@ -3816,7 +3817,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 50195462:
@@ -3881,7 +3882,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 2:
@@ -3924,7 +3925,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -3972,7 +3973,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 139608561:
@@ -4021,7 +4022,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 8:
@@ -4080,7 +4081,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -4123,7 +4124,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 139970731:
@@ -4173,7 +4174,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 12:
@@ -4224,7 +4225,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 4:
@@ -4281,7 +4282,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 117866661:
@@ -4337,7 +4338,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -4381,7 +4382,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 318370163:
@@ -4447,7 +4448,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -4501,7 +4502,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 7:
@@ -4601,7 +4602,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 84813246:
@@ -4651,7 +4652,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 4:
@@ -4700,7 +4701,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 21:
@@ -4771,7 +4772,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 151635310:
@@ -4826,7 +4827,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 64657230:
@@ -4886,7 +4887,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -4936,7 +4937,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -4996,7 +4997,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -5132,7 +5133,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -5176,7 +5177,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 51621377:
@@ -5264,7 +5265,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -5350,7 +5351,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -5449,12 +5450,12 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 2:
               if (s === f.LengthDelimited)
+                for (let B = e.int32() + e.pos; e.pos < B; )
-                for (let B = e.int32() + e.pos; e.pos < B;)
                   r.captionTrackIndices.push(e.int32());
               else r.captionTrackIndices.push(e.int32());
               break;
@@ -5526,7 +5527,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -5579,7 +5580,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 424701016:
@@ -5659,7 +5660,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 6:
@@ -5722,7 +5723,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 88478200:
@@ -5800,7 +5801,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -5891,7 +5892,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 2:
@@ -5958,7 +5959,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -6001,7 +6002,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 61331416:
@@ -6063,7 +6064,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 2:
@@ -6161,7 +6162,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 81212182:
@@ -6209,7 +6210,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -6258,7 +6259,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -6312,7 +6313,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -6351,7 +6352,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -6395,7 +6396,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 2:
@@ -6452,7 +6453,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -6502,7 +6503,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 16:
@@ -6555,7 +6556,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 6:
@@ -6653,7 +6654,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 138536474:
@@ -6708,7 +6709,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 146311580:
@@ -6773,7 +6774,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -6851,7 +6852,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 1:
@@ -6904,7 +6905,7 @@
       internalBinaryRead(e, t, n, i) {
         let r = i ?? this.create(),
           c = e.pos + t;
+        for (; e.pos < c; ) {
-        for (; e.pos < c;) {
           let [o, s] = e.tag();
           switch (o) {
             case 4:
@@ -6950,7 +6951,7 @@
   }
   function ce(l, e, t) {
     let n = l != null && typeof l == "object" ? [l] : [];
+    for (; n.length; ) {
-    for (; n.length;) {
       let i = n.pop();
       for (let r of Object.keys(i)) {
         if (r === e && t(i)) return;
@@ -7025,7 +7026,7 @@
       i = new Int32Array(256).fill(n + 1);
     for (let c = 0; c < n; c++) i[e[c]] = n - c;
     let r = 0;
+    for (; r <= t - n; ) {
-    for (; r <= t - n;) {
       if (
         l[r] === e[0] &&
         l[r + 1] === e[1] &&
```
</details>
- Scripts/sources/kokoryh/bilibili.protobuf.request.js · 更新成功 · +35 / -35

<details>
<summary>展开差异（+35 / -35）</summary>

```diff
@@ -562,7 +562,7 @@
 }
 function Be(o, e) {
   if (o >= 0) {
+    for (; o > 127; ) (e.push((o & 127) | 128), (o = o >>> 7));
-    for (; o > 127;) (e.push((o & 127) | 128), (o = o >>> 7));
     e.push(o);
   } else {
     for (let t = 0; t < 9; t++) (e.push((o & 127) | 128), (o = o >> 7));
@@ -771,7 +771,7 @@
     let t = this.pos;
     switch (e) {
       case d.Varint:
+        for (; this.buf[this.pos++] & 128; );
-        for (; this.buf[this.pos++] & 128;);
         break;
       case d.Bit64:
         this.pos += 4;
@@ -784,7 +784,7 @@
         break;
       case d.StartGroup:
         let i;
+        for (; (i = this.tag()[1]) !== d.EndGroup; ) this.skip(i);
-        for (; (i = this.tag()[1]) !== d.EndGroup;) this.skip(i);
         break;
       default:
         throw new Error("cant skip wire type " + e);
@@ -922,7 +922,7 @@
     );
   }
   uint32(e) {
+    for (W(e); e > 127; ) (this.buf.push((e & 127) | 128), (e = e >>> 7));
-    for (W(e); e > 127;) (this.buf.push((e & 127) | 128), (e = e >>> 7));
     return (this.buf.push(e), this);
   }
   int32(e) {
@@ -1712,7 +1712,7 @@
   read(e, t, n, i) {
     this.prepare();
     let r = i === void 0 ? e.len : e.pos + i;
+    for (; e.pos < r; ) {
-    for (; e.pos < r;) {
       let [l, s] = e.tag(),
         a = this.fieldNoToField.get(l);
       if (!a) {
@@ -1742,7 +1742,7 @@
             let T = u[y];
             if (s == d.LengthDelimited && h != f.STRING && h != f.BYTES) {
               let P = e.uint32() + e.pos;
+              for (; e.pos < P; ) T.push(this.scalar(e, h, x));
-              for (; e.pos < P;) T.push(this.scalar(e, h, x));
             } else T.push(this.scalar(e, h, x));
           } else u[y] = this.scalar(e, h, x);
           break;
@@ -1765,7 +1765,7 @@
       r = t.pos + i,
       l,
       s;
+    for (; t.pos < r; ) {
-    for (; t.pos < r;) {
       let [a, u] = t.tag();
       switch (a) {
         case 1:
@@ -2231,7 +2231,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 3:
@@ -2285,7 +2285,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 7:
@@ -2324,7 +2324,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -2384,7 +2384,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -2439,7 +2439,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 2:
@@ -2506,7 +2506,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -2573,7 +2573,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -2611,7 +2611,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -2666,7 +2666,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -2723,7 +2723,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 4:
@@ -2766,7 +2766,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -2810,7 +2810,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -2871,7 +2871,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 2:
@@ -2925,7 +2925,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -2984,7 +2984,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -3040,7 +3040,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -3094,7 +3094,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -3174,7 +3174,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -3232,7 +3232,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -3320,7 +3320,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -3462,7 +3462,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 11:
@@ -3523,7 +3523,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 12:
@@ -3580,7 +3580,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -3606,7 +3606,7 @@
         r = t.pos + i,
         l,
         s;
+      for (; t.pos < r; ) {
-      for (; t.pos < r;) {
         let [a, u] = t.tag();
         switch (a) {
           case 1:
@@ -3656,7 +3656,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -3708,7 +3708,7 @@
     internalBinaryRead(e, t, n, i) {
       let r = i ?? this.create(),
         l = e.pos + t;
+      for (; e.pos < l; ) {
-      for (; e.pos < l;) {
         let [s, a] = e.tag();
         switch (s) {
           case 1:
@@ -3758,7 +3758,7 @@
     r = ["B", "V", "1", "0", "0", "0", "0", "0", "0", "0", "0", "0"],
     l = r.length - 1,
     s = (t | BigInt(o)) ^ e;
+  for (; s > 0; ) ((r[l] = i[Number(s % BigInt(n))]), (s = s / n), (l -= 1));
-  for (; s > 0;) ((r[l] = i[Number(s % BigInt(n))]), (s = s / n), (l -= 1));
   return (
     ([r[3], r[9]] = [r[9], r[3]]),
     ([r[4], r[7]] = [r[7], r[4]]),
@@ -3790,7 +3790,7 @@
   let i = 0,
     r = 0,
     l = 0;
+  for (; r < o.length || l < e.length; ) {
-  for (; r < o.length || l < e.length;) {
     if (l < e.length && i >= e[l][0]) {
       let [s, a] = e[l];
       if (i >= a) {
```
</details>
- Scripts/sources/kokoryh/bilibili.protobuf.response.js · 更新成功 · +85 / -85

<details>
<summary>展开差异（+85 / -85）</summary>

```diff
@@ -568,7 +568,7 @@
 }
 function Fe(a, e) {
   if (a >= 0) {
+    for (; a > 127; ) (e.push((a & 127) | 128), (a = a >>> 7));
-    for (; a > 127;) (e.push((a & 127) | 128), (a = a >>> 7));
     e.push(a);
   } else {
     for (let t = 0; t < 9; t++) (e.push((a & 127) | 128), (a = a >> 7));
@@ -777,7 +777,7 @@
     let t = this.pos;
     switch (e) {
       case f.Varint:
+        for (; this.buf[this.pos++] & 128; );
-        for (; this.buf[this.pos++] & 128;);
         break;
       case f.Bit64:
         this.pos += 4;
@@ -790,7 +790,7 @@
         break;
       case f.StartGroup:
         let r;
+        for (; (r = this.tag()[1]) !== f.EndGroup; ) this.skip(r);
-        for (; (r = this.tag()[1]) !== f.EndGroup;) this.skip(r);
         break;
       default:
         throw new Error("cant skip wire type " + e);
@@ -928,7 +928,7 @@
     );
   }
   uint32(e) {
+    for (j(e); e > 127; ) (this.buf.push((e & 127) | 128), (e = e >>> 7));
-    for (j(e); e > 127;) (this.buf.push((e & 127) | 128), (e = e >>> 7));
     return (this.buf.push(e), this);
   }
   int32(e) {
@@ -1718,7 +1718,7 @@
   read(e, t, i, r) {
     this.prepare();
     let n = r === void 0 ? e.len : e.pos + r;
+    for (; e.pos < n; ) {
-    for (; e.pos < n;) {
       let [d, o] = e.tag(),
         l = this.fieldNoToField.get(d);
       if (!l) {
@@ -1748,7 +1748,7 @@
             let T = s[w];
             if (o == f.LengthDelimited && g != c.STRING && g != c.BYTES) {
               let x = e.uint32() + e.pos;
+              for (; e.pos < x; ) T.push(this.scalar(e, g, P));
-              for (; e.pos < x;) T.push(this.scalar(e, g, P));
             } else T.push(this.scalar(e, g, P));
           } else s[w] = this.scalar(e, g, P);
           break;
@@ -1771,7 +1771,7 @@
       n = t.pos + r,
       d,
       o;
+    for (; t.pos < n; ) {
-    for (; t.pos < n;) {
       let [l, s] = t.tag();
       switch (l) {
         case 1:
@@ -2225,7 +2225,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 5:
@@ -2265,7 +2265,7 @@
         n = t.pos + r,
         d,
         o;
+      for (; t.pos < n; ) {
-      for (; t.pos < n;) {
         let [l, s] = t.tag();
         switch (l) {
           case 1:
@@ -2360,7 +2360,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 2:
@@ -2453,7 +2453,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -2496,7 +2496,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -2545,7 +2545,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 4:
@@ -2588,7 +2588,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -2637,7 +2637,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 2:
@@ -2680,7 +2680,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 2:
@@ -2730,7 +2730,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -2781,7 +2781,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -2830,7 +2830,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -2853,7 +2853,7 @@
         n = t.pos + r,
         d,
         o;
+      for (; t.pos < n; ) {
-      for (; t.pos < n;) {
         let [l, s] = t.tag();
         switch (l) {
           case 1:
@@ -2903,7 +2903,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -2970,7 +2970,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -3013,7 +3013,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 2:
@@ -3053,7 +3053,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -3120,7 +3120,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -3184,7 +3184,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 5:
@@ -3262,7 +3262,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -3320,7 +3320,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 5:
@@ -3381,7 +3381,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 8:
@@ -3421,7 +3421,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -3472,7 +3472,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -3542,7 +3542,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 3:
@@ -3598,7 +3598,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 7:
@@ -3637,7 +3637,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -3697,7 +3697,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -3752,7 +3752,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 2:
@@ -3819,7 +3819,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -3886,7 +3886,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -3924,7 +3924,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -3979,7 +3979,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -4036,7 +4036,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 4:
@@ -4079,7 +4079,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -4126,7 +4126,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -4169,7 +4169,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -4214,7 +4214,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -4277,7 +4277,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 2:
@@ -4331,7 +4331,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -4390,7 +4390,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -4446,7 +4446,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -4504,7 +4504,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 4:
@@ -4576,7 +4576,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 9:
@@ -4621,7 +4621,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 9:
@@ -4663,7 +4663,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -4714,7 +4714,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -4795,7 +4795,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -4861,7 +4861,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -4916,7 +4916,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -4987,7 +4987,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -5068,7 +5068,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -5144,7 +5144,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 3:
@@ -5182,7 +5182,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 3:
@@ -5220,7 +5220,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 15:
@@ -5266,7 +5266,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 2:
@@ -5322,7 +5322,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 11:
@@ -5360,7 +5360,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -5403,7 +5403,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -5453,7 +5453,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -5496,7 +5496,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -5558,7 +5558,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -5626,7 +5626,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -5675,7 +5675,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 7:
@@ -5721,7 +5721,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -5766,7 +5766,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 18:
@@ -5818,7 +5818,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -5889,7 +5889,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 11:
@@ -5950,7 +5950,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 12:
@@ -6005,7 +6005,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -6031,7 +6031,7 @@
         n = t.pos + r,
         d,
         o;
+      for (; t.pos < n; ) {
-      for (; t.pos < n;) {
         let [l, s] = t.tag();
         switch (l) {
           case 1:
@@ -6081,7 +6081,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -6133,7 +6133,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -6171,7 +6171,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 4:
@@ -6220,7 +6220,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -6262,7 +6262,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 1:
@@ -6305,7 +6305,7 @@
     internalBinaryRead(e, t, i, r) {
       let n = r ?? this.create(),
         d = e.pos + t;
+      for (; e.pos < d; ) {
-      for (; e.pos < d;) {
         let [o, l] = e.tag();
         switch (o) {
           case 7:
@@ -6336,7 +6336,7 @@
   let r = 0,
     n = 0,
     d = 0;
+  for (; n < a.length || d < e.length; ) {
-  for (; n < a.length || d < e.length;) {
     if (d < e.length && r >= e[d][0]) {
       let [o, l] = e[d];
       if (r >= l) {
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
成功 204 · 新增 0 · 更新 31 · 无变化 173
下载失败 6 · 写入失败 0 · 格式化失败 4

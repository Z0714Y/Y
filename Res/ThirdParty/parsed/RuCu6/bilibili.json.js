// 2026-12-03 20:41

const url = $request.url;
let optimizeCdn = false;
let cdnHost = "";
if (typeof $argument !== "undefined") {
  try {
    const arg =
      typeof $argument === "string"
        ? JSON.parse($argument)
        : $argument;
    optimizeCdn =
      arg?.optimizeCdn === true ||
      arg?.optimizeCdn === "true";
    if (typeof arg?.cdnHost === "string") {
      cdnHost = arg.cdnHost;
    }
  } catch (e) {}
}
if (!$response.body) $done({});
let obj = JSON.parse($response.body);

if (url.includes("/x/resource/show/tab/v2")) {
  // 底部选项卡
  if (obj?.data?.bottom?.length > 0) {
    const sortLists = ["首页", "动态", "关注", "我的"];
    obj.data.bottom = obj.data.bottom
      .filter((i) => sortLists?.includes(i?.name))
      .sort(
        (a, b) =>
          sortLists.indexOf(a?.name) -
          sortLists.indexOf(b?.name)
      );
  }
  // 首页导航栏
  if (obj?.data?.tab?.length > 0) {
    const sortLists = ["推荐", "热门", "影视", "动画"];
    obj.data.tab = obj.data.tab
      .filter((i) => sortLists?.includes(i?.name))
      .sort(
        (a, b) =>
          sortLists.indexOf(a?.name) -
          sortLists.indexOf(b?.name)
      );
  }
  // 右上角按钮
  if (obj?.data?.top?.length > 0) {
    obj.data.top = obj.data.top.filter(
      (i) => i?.name === "消息"
    );
    if (obj?.data?.top?.[0]?.pos) {
      obj.data.top[0].pos = 1;
    }
  }
} else if (url.includes("/x/v2/account/mine")) {
  // 我的页面
  const del = [
    "answer",
    "ipad_upper_sections",
    "live_tip",
    "modular_vip_section",
    "rework_v1",
    "vip_section",
    "vip_section_v2"
  ];
  for (let i of del) {
    delete obj.data[i]; // 不必要项目
  }
  // iPad 我的页面
  if (obj?.data?.ipad_recommend_sections?.length > 0) {
    const itemList = [789, 790]; // 789我的关注 790我的消息 791我的钱包 792直播中心 793大会员 794我的课程 2542我的游戏
    obj.data.ipad_recommend_sections =
      obj.data.ipad_recommend_sections.filter((i) =>
        itemList?.includes(i.id)
      );
  }
  if (obj?.data?.ipad_more_sections?.length > 0) {
    const itemList = [797, 798]; // 797我的客服 798设置 1070青少年守护
    obj.data.ipad_more_sections =
      obj.data.ipad_more_sections.filter((i) =>
        itemList?.includes(i.id)
      );
  }
  // iPhone 我的页面
  if (obj?.data?.sections_v2?.length > 0) {
    let newSects = [];
    for (let item of obj.data.sections_v2) {
      if (item?.button) {
        delete item.button;
      }
      if (item?.style) {
        if (item?.style === 1 || item?.style === 2) {
          if (item?.title) {
            if (
              ["创作中心", "推荐服务", "我的服务"].includes(
                item?.title
              )
            ) {
              continue;
            } else if (item?.title === "更多服务") {
              if (item?.title) {
                delete item.title;
              }
              if (item?.items?.length > 0) {
                let newItems = [];
                for (let i of item.items) {
                  if (
                    /user_center\/feedback/g.test(i?.uri)
                  ) {
                    newItems.push(i); // 联系客服
                  } else if (
                    /user_center\/setting/g.test(i?.uri)
                  ) {
                    newItems.push(i); // 设置
                  } else {
                    continue;
                  }
                }
                item.items = newItems;
              }
            }
          }
        } else {
          continue; // 其他style
        }
      }
      newSects.push(item);
    }
    obj.data.sections_v2 = newSects;
  }
  // 非会员开启本地会员标识
  if (obj?.data?.vip) {
    if (obj?.data?.vip?.status === 0) {
      obj.data.vip_type = 2;
      obj.data.vip.type = 2;
      obj.data.vip.status = 1;
      obj.data.vip.due_date = 3818419199; // Unix 时间戳 2090-12-31 23:59:59
      obj.data.vip.label = {
        path: "",
        text: "年度大会员",
        label_theme: "annual_vip",
        text_color: "#FFFFFF",
        bg_style: 1,
        bg_color: "#FB7299",
        border_color: "",
        image:
          "https://i0.hdslb.com/bfs/vip/8d4f8bfc713826a5412a0a27eaaac4d6b9ede1d9.png"
      };
      obj.data.vip.nickname_color = "#FB7299";
      obj.data.vip.role = 3;
    }
  }
} else if (url.includes("/x/v2/account/myinfo")) {
  // 非会员开启会员专属清晰度
  if (obj?.data?.vip) {
    if (obj?.data?.vip?.status === 0) {
      obj.data.vip.type = 2;
      obj.data.vip.status = 1;
      obj.data.vip.due_date = 3818419199; // Unix 时间戳 2090-12-31 23:59:59
      obj.data.vip.role = 3;
    }
  }
} else if (url.includes("/x/v2/feed/index")) {
  // 首页推荐信息流
  if (obj?.data?.config?.toast?.has_toast) {
    obj.data.config.toast.has_toast = false; // 首页刷新通知
  }
  if (obj?.data?.items?.length > 0) {
    // 白名单
    const isStory = url.includes("/feed/index/story");
    const cardTypes = [
      "small_cover_v2",
      "large_cover_single_v9",
      "large_cover_v1"
    ];
    let newItems = [];
    for (let item of obj.data.items) {
      if (item?.ad_info) {
        continue; // 广告卡
      }
      if (item?.goto === "av") {
        // 常规模式
        if (item?.card_goto === "av") {
          if (
            !isStory &&
            (item?.banner_item ||
              !cardTypes.includes(item?.card_type))
          ) {
            continue;
          }
          if (optimizeCdn && item?.uri) {
            item.uri = optimizeMediaUri(item.uri, cdnHost);
          }
          newItems.push(item);
        } else {
          continue;
        }
      } else if (item?.goto === "vertical_av") {
        // 竖屏模式
        if (
          item?.card_goto === "av" ||
          item?.card_goto === "vertical_av"
        ) {
          if (item?.creative_entrance) {
            delete item.creative_entrance; // 话题推荐
          }
          if (item?.course_info) {
            delete item.course_info;
          }
          if (item?.free_flow_toast) {
            delete item.free_flow_toast; // 流量卡推荐
          }
          if (item?.game_info) {
            delete item.game_info;
          }
          if (item?.image_infos) {
            delete item.image_infos;
          }
          if (item?.scroll_guide) {
            delete item.scroll_guide; // 上滑观看提示
          }
          if (item?.story_cart_icon) {
            delete item.story_cart_icon; // 相关话题图标
          }
          if (optimizeCdn && item?.uri) {
            item.uri = optimizeMediaUri(item.uri, cdnHost);
          }
          newItems.push(item);
        } else {
          continue;
        }
      } else {
        continue;
      }
    }
    obj.data.items = newItems;
  }
} else if (url.includes("/x/v2/splash")) {
  // 开屏广告
  if (obj?.data) {
    const item = [
      "account",
      "event_list",
      "preload",
      "show"
    ];
    item.forEach((i) => {
      delete obj.data[i];
    });
    if (obj?.data?.force_show_times) {
      obj.data.force_show_times = 0;
    }
    if (obj?.data?.max_time) {
      obj.data.max_time = 0;
    }
    if (obj?.data?.min_interval) {
      obj.data.min_interval = 31536000;
    }
    if (obj?.data?.pull_interval) {
      obj.data.pull_interval = 31536000;
    }
    if (obj?.data?.list?.length > 0) {
      for (let i of obj.data.list) {
        i.duration = 0;
        i.enable_pre_download = false;
        i.begin_time = 3818332800; // Unix 时间戳 2090-12-31 00:00:00
        i.end_time = 3818419199; // Unix 时间戳 2090-12-31 23:59:59
      }
    }
  }
} else if (
  url.includes("/pgc/page/bangumi") ||
  url.includes("/pgc/page/cinema/tab")
) {
  // 观影页
  if (obj.result?.modules?.length > 0) {
    obj.result.modules.forEach((i) => {
      if (i?.style?.startsWith("banner")) {
        if (i?.items?.length > 0) {
          i.items = i.items.filter((ii) =>
            ii?.link?.includes("play")
          );
        }
      } else if (i?.style?.startsWith("function")) {
        if (i?.items?.length > 0) {
          i.items = i.items.filter((ii) =>
            ii?.blink?.startsWith("bilibili")
          );
        }
      } else if (
        [241, 1283, 1284, 1441].includes(i?.module_id)
      ) {
        if (i?.items?.length > 0) {
          i.items = [];
        }
      } else if (i?.style?.startsWith("tip")) {
        if (i?.items?.length > 0) {
          i.items = [];
        }
      }
    });
  }
} else {
  $done({});
}

// CDN优化: 改写 bilibili: 链接内 player_preload 的流地址 (移植自 kokoryh/Sparkle src/utils/bilibili.ts)
function optimizeMediaUri(uri, host) {
  if (!uri?.startsWith("bilibili:")) return uri;
  const target = host || "upos-sz-mirrorcos.bilivideo.com";
  let urlObj;
  try {
    urlObj = new URL(uri);
  } catch (e) {
    return uri;
  }
  const raw = urlObj.searchParams.get("player_preload");
  if (!raw) return uri;
  let preload;
  try {
    preload = JSON.parse(raw);
  } catch (e) {
    return uri;
  }
  if (!preload?.dash) return uri;
  const P2P_HOSTS = ["upos-sz-mirror14b.bilivideo.com"];
  const P2P_HOST_SUFFIXES = [".mountaintoys.cn"];
  const PCDN_OS = ["mcdn", "302ppio", "bcache"];
  const MIRROR_REGEX =
    /^https?:\/\/(?:upos-\w+-(?!302)[^/]+|(?:upos|proxy)-tf-[^/]+)\.(?:bilivideo|akamaized)\.(?:com|net)\/upgcxcode/;
  const MCDN_REGEX =
    /^https?:\/\/(?:(?:\d{1,3}\.){3}\d{1,3}|[^/]+\.mcdn\.bilivideo\.(?:cn|com|net))(?::\d{1,5})?\/v\d\/resource/;
  const MIRROR_HOST_TO_REWRITE_REGEX =
    /^upos-\w+-mirror(?!cos|ali)/;
  const PRIORITY = {
    MIRROR: 1,
    PCDN: 2,
    OS: 3,
    MCDN: 4,
    UNKNOWN: 5
  };
  function classify(u) {
    if (u.pathname.startsWith("/upgcxcode/")) {
      const os = u.searchParams.get("os") || "";
      if (
        P2P_HOSTS.includes(u.hostname) ||
        PCDN_OS.includes(os)
      )
        return "PCDN";
      if (MIRROR_REGEX.test(u.href))
        return u.hostname.includes("mirror")
          ? "MIRROR"
          : "OS";
      return "PCDN";
    }
    if (MCDN_REGEX.test(u.href)) return "MCDN";
    if (
      P2P_HOST_SUFFIXES.some((suffix) =>
        u.hostname.endsWith(suffix)
      ) &&
      u.pathname.startsWith("/v1/resource/")
    )
      return "MCDN";
    return "UNKNOWN";
  }
  function rewrite(u, type) {
    if (
      type === "PCDN" ||
      (type === "MIRROR" &&
        MIRROR_HOST_TO_REWRITE_REGEX.test(u.hostname))
    ) {
      u.protocol = "http:";
      u.port = "";
      u.host = target;
      return u.href;
    }
    if (type === "MCDN") {
      const next = new URL(
        "http://proxy-tf-all-ws.bilivideo.com/"
      );
      next.searchParams.set("url", u.href);
      return next.href;
    }
    return u.href;
  }
  function optimizeResource(resource) {
    const isSnake = "base_url" in resource;
    const urls = isSnake
      ? [resource.base_url, ...(resource.backup_url || [])]
      : [resource.baseUrl, ...(resource.backupUrl || [])];
    const sorted = urls
      .map((original) => {
        const u = new URL(original);
        const type = classify(u);
        return {
          url: rewrite(u, type),
          priority: PRIORITY[type]
        };
      })
      .sort((a, b) => a.priority - b.priority)
      .map(({ url }) => url);
    if (isSnake) {
      resource.base_url = sorted[0];
      resource.backup_url = sorted.slice(1);
    } else {
      resource.baseUrl = sorted[0];
      resource.backupUrl = sorted.slice(1);
    }
  }
  const { video, audio, dolby, solution } = preload.dash;
  if (Array.isArray(video)) video.forEach(optimizeResource);
  if (Array.isArray(audio)) audio.forEach(optimizeResource);
  if (Array.isArray(dolby?.audio))
    dolby.audio.forEach(optimizeResource);
  if (solution) {
    Object.values(solution).forEach((value) => {
      if (Array.isArray(value?.video))
        value.video.forEach(optimizeResource);
    });
  }
  urlObj.searchParams.set(
    "player_preload",
    JSON.stringify(preload)
  );
  return urlObj.href;
}

$done({ body: JSON.stringify(obj) });

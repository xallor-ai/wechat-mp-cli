# 微信公众号视频上传与图文插视频限制

面向 `wechat-mp-cli` 使用者与 Agent 的通用技术参考。结论依据微信开放文档、微信开放社区官方回复和腾讯客服帮助页；社区帖与客服页中的数字以页面当时表述为准。

## 目录

- [核心结论（TL;DR）](#核心结论tldr)
- [三种方式完整对比](#三种方式完整对比)
- [常见变通方案实测与判定](#常见变通方案实测与判定)
- [Agent / CLI 推荐工作流](#agent--cli-推荐工作流)
- [官方参考来源](#官方参考来源)

## 核心结论（TL;DR）

- 微信公众号官方 API（`material/add_material?type=video` 与 `media/upload?type=video`）允许上传视频素材，但硬上限为 **10 MB、仅支持 MP4**。接口只返回 `media_id`，用于独立视频消息（群发视频、客服视频消息等），**不能**通过 `draft/add` 或 `draft/update` 插入图文草稿正文。
- 图文草稿箱 API（`draft/add` / `draft/update`）官方明确不支持正文插视频。微信开放社区技术运营在 **2025-01-07** 和 **2025-11-11** 两次直接回复「不支持」。
- **网页后台手动上传（`mp.weixin.qq.com`）并插入图文正文**是官方支持的路径，走公众号自身素材库，**不需要视频号**。

`wechat-mp-cli` 的 `asset upload --type video` / `asset temp upload --type video` 对应上述素材 API，只适合 10 MB 以内的独立视频素材；`draft create` / `draft update` 对应草稿箱 API，没有图文正文插视频能力。

## 三种方式完整对比

| 维度 | API 永久/临时视频素材（`material/add_material?type=video` / `media/upload?type=video`） | API 图文草稿箱（`draft/add` / `draft/update`） | 网页后台手动上传（`mp.weixin.qq.com`） |
| --- | --- | --- | --- |
| 能否上传视频文件 | 能 | 正文是 HTML，不能作为视频文件上传通道 | 能，走公众号素材库「视频」 |
| 大小上限 | **10 MB** | 正文须少于 2 万字符且小于 1 MB | 官方帮助页未写明上限；上传后系统会自动压缩 |
| 格式 | **仅 MP4** | HTML | mp4、mov、avi、mkv、webm 等二十余种 |
| 时长与清晰度 | 文档未写 | 不适用 | 最高 1080p。客服页一处写「小于 1 小时」，另一处写「大于 1 秒、小于 30 分钟」 |
| 返回值与取回方式 | 返回 `media_id`；永久视频可用 `get_material` 取回 `title` / `description` / `down_url`。临时素材保存 3 天 | 返回草稿 `media_id` | 素材库转码并审核通过后可用 |
| 能否放进图文正文 | **不能** | **官方明确不支持** | **能**：编辑页点【视频】，选素材库视频或插链接 |
| 是否需要视频号 | 不需要 | 不需要 | 不需要 |

补充说明：

- 永久视频素材上传时需要 `description.title` / `description.introduction`。`wechat-mp-cli asset upload --type video` 要求 `--title` 与 `--introduction`。
- 草稿 `content` 官方写明会去除 JS；图片 URL 必须来自「上传图文消息内的图片」接口。文档没有提供把视频 `media_id` 写入正文的字段。
- 网页后台插视频链接时，客服页写明只支持视频详情页链接、含视频的图文链接和腾讯视频链接。
- 两份客服页对时长上限表述不一致，以当前后台实际上传校验为准。

## 常见变通方案实测与判定

| 方案 | 判定 | 依据 |
| --- | --- | --- |
| API 上传永久视频素材，再把 `media_id` 或视频写入草稿正文 | **不可用**。官方确认不支持，且素材 API 受 10 MB 限制 | 2025-01-07、2025-11-11 官方回复「不支持」 |
| `<video>` 标签 + 外部 URL，或 `get_material` 返回的 `down_url` | **基本确认被屏蔽**，无官方支持 | 2023-08-28 开发者实测 `mpvideo.qpic.cn` 下载地址被屏蔽 |
| 公众号原生视频 `iframe`（`data-mpvid='wxv_...'`） | **不可靠** | 2024-01-08 官方回复 API 拿不到 `mpvid`；2023-09 有 `draft/add` 提交后编辑页 `iframe` `src` 丢失的反馈；2025 年官方两次回复不支持 |
| 视频号卡片 | **API 未兼容**。用 API 重存含视频号卡片的草稿，会导致卡片一直加载中 | 2024-01-26 官方回复「API 的接口没有做视频号卡片的兼容」 |
| 腾讯视频 `v.qq.com` `iframe` | **历史成功案例，现状未核实**。仍需先人工上传腾讯视频并过审 | 2021-12 社区有成功案例；2024–2026 年是否仍可用未核实 |
| 第三方排版编辑器（秀米、135 等）与 `wechat-mp-cli` | **底层均走同一套微信官方 API**，不能绕过草稿箱限制 | `wechat-mp-cli` 的 `asset upload --type video` / `asset temp upload --type video` 仅用于 10 MB 以内的独立视频素材，无图文正文插视频能力 |

不要把「群发独立视频消息」和「图文正文插视频」混为一谈。前者可以用素材 `media_id`；后者只能走网页后台素材库。

## Agent / CLI 推荐工作流

当文章需要展示原视频时：

1. 不要用 API 强塞 `<video>`，也不要强转低清 GIF 替代原片。
2. 用 `wechat-mp-cli draft create` / `draft update` 创建或更新草稿（写操作仍走 `--dry-run` → `--confirm`）。
3. 在正文对应位置留清晰的插入占位符，例如 `【此处插入原视频：xxx.mp4】`。
4. 把高清 MP4 原片交给用户：在 `mp.weixin.qq.com` 网页后台素材库上传，等待转码和审核通过后，再在图文编辑页点【视频】插入正文。
5. 若只需发独立视频消息（群发视频、客服视频），才使用 `asset upload --type video` 或 `asset temp upload --type video`，并遵守 10 MB、仅 MP4 的限制。

网络注意：海外出口环境访问公众号后台 `videoupload` 上传接口可能触发超时或「创建文件失败」。建议用户在本机常规网络环境完成网页后台上传。

## 官方参考来源

- 上传永久素材：https://developers.weixin.qq.com/doc/subscription/api/material/permanent/api_addmaterial.html
- 新增临时素材：https://developers.weixin.qq.com/doc/service/api/material/temporary/api_uploadtempmedia.html
- 获取永久素材：https://developers.weixin.qq.com/doc/subscription/api/material/permanent/api_getmaterial.html
- 上传图文消息内的图片：https://developers.weixin.qq.com/doc/subscription/api/material/permanent/api_uploadimage.html
- 新增草稿：https://developers.weixin.qq.com/doc/subscription/api/draftbox/draftmanage/api_draft_add.html
- 更新草稿：https://developers.weixin.qq.com/doc/subscription/api/draftbox/draftmanage/api_draft_update.html
- 群发消息指南：https://developers.weixin.qq.com/doc/subscription/guide/product/message/Batch_Sends.html
- 微信开放社区（2025-01-07 官方回复 `draft/add` content 不支持传视频）：https://developers.weixin.qq.com/community/minihome/doc/0008aeaeae4a28222f92822d867800
- 微信开放社区（2025-11-11 官方回复不支持将永久视频素材添加到草稿）：https://developers.weixin.qq.com/community/minihome/doc/00084c947f43f0ab3c3495cac66000
- 微信开放社区（2024-01-08 官方回复 API 无法获取 `mpvid`）：https://developers.weixin.qq.com/community/minihome/doc/00048299fa0740f563e0a586a61000
- 微信开放社区（2024-01-26 官方回复 API 未兼容视频号卡片）：https://developers.weixin.qq.com/community/minihome/doc/000e0237ec065015cdf013cff6b000
- 微信开放社区（2023-08-28 `down_url` 被屏蔽实测）：https://developers.weixin.qq.com/community/minihome/doc/00004e6e40c718f1f830c49df61800
- 微信开放社区（2023-09 `iframe` `src` 丢失反馈）：https://developers.weixin.qq.com/community/minihome/doc/000c08104003a0bad650dedf066000
- 微信开放社区（2021-12 腾讯视频 `iframe` 案例）：https://developers.weixin.qq.com/community/minihome/doc/000c8e4588436856503dbd7dc5d800
- 腾讯客服（如何上传本地视频）：https://kf.qq.com/touch/faq/150722MVRrAj150722ZZniuE.html
- 腾讯客服（视频上传相关问题）：https://kf.qq.com/faq/1612213uum2I161221aU3yeq.html
- 腾讯客服（发布视频相关问题）：https://kf.qq.com/faq/120911VrYVrA150804IjEfyu.html

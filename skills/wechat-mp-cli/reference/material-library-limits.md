# 微信公众号素材库数量上限与删除影响

面向 `wechat-mp-cli` 使用者与 Agent 的通用技术参考。结论依据微信开放文档和微信开放社区官方回复。

## 核心结论

- 临时素材不能列出，也不能删除。它们由微信在 3 天后自动清除，不占永久素材库。
- 永久素材有数量上限：图片和图文消息素材合计上限 **100000** 个；视频、语音等其他类型上限 **1000** 个。
- 删除素材库视频无法恢复，所有使用该视频的页面里，对应视频都会被删除。已发布文章里嵌着的视频不能删。
- 官方社区说明，删除素材库图片不会影响已群发文章里的图片。图片和视频不能按同一种方式清理。
- 官方没有扩容，也没有「删掉素材库视频、已发布文章仍能播放」的办法。

## 官方参考来源

- 获取永久素材总数：https://developers.weixin.qq.com/doc/subscription/api/material/permanent/api_getmaterialcount.html
- 上传永久素材：https://developers.weixin.qq.com/doc/subscription/api/material/permanent/api_addmaterial.html
- 删除永久素材：https://developers.weixin.qq.com/doc/subscription/api/material/permanent/api_delmaterial.html
- 微信开放社区（公众号视频：素材库视频删除后的影响）：https://developers.weixin.qq.com/community/develop/doc/000848109b02a87e367ad900e56c09?page=2
- 微信开放社区（删除素材库图片的官方社区回复）：https://developers.weixin.qq.com/community/develop/doc/000c48a032c328960d40df31a6ec00

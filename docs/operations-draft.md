# 草稿文件模式

先运行 `wechat-mp-cli reference --compact` 核对本机版本。以下均以已配置的账号为前提；多账号请明确传 `--account`。权限按实际账号核实，特别是服务号模板、订阅消息和短码。命令存在不代表账号获授权。

## 草稿

[新增草稿](https://developers.weixin.qq.com/doc/subscription/api/draftbox/draftmanage/api_draft_add.html) 接受文章数组；[更新](https://developers.weixin.qq.com/doc/subscription/api/draftbox/draftmanage/api_draft_update.html) 按索引替换单篇。文件模式使用已上传的永久素材 ID，不渲染 Markdown，也不与原单篇内容参数混用。

```json
[
  {"title":"日报","content":"<p>正文</p>","thumb_media_id":"COVER",
   "cover_info":{"crop_percent_list":[{"ratio":"2.35_1","x1":"0","y1":"0.1","x2":"1","y2":"0.9"}]}},
  {"article_type":"newspic","title":"图集","content":"说明",
   "image_info":{"image_list":[{"image_media_id":"PHOTO"}]},
   "product_info":{"footer_product_info":{"product_key":"KEY"}}}
]
```

保存为 `articles.json`，将第二个对象单独保存为 `photo.json`。普通图文支持 2.35_1、1_1；贴图还支持 16_9。商品信息可选；先通过[商品卡片](https://developers.weixin.qq.com/doc/subscription/api/draftbox/shop/api_ecsgetproductcardinfo.html)查询相应的 key 或 DOM，按返回类型使用。

```sh
wechat-mp-cli draft product-card --product-id 123 --article-type newspic --card-type 2
wechat-mp-cli draft create --articles-file articles.json --dangerous --dry-run
wechat-mp-cli draft update --media-id DRAFT --index 1 --article-file photo.json --dangerous --dry-run
```

文件模式限制每批 1–8 篇，更新索引 0–7。新稿优先使用 cover_info。pic_crop_235_1 / pic_crop_1_1 仅兼容旧图文输入（x1_y1_x2_y2），请勿与同一比例的新裁切参数混用。

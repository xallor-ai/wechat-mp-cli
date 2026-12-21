# 补齐消息和接口统计

使用 --begin-date 和 --end-date（YYYY-MM-DD）；只读，日期范围按接口限制填写。

## 命令与接口

- `analytics message daily`：`/datacube/getupstreammsg`
- `analytics message hour`：`/datacube/getupstreammsghour`
- `analytics message week`：`/datacube/getupstreammsgweek`
- `analytics message month`：`/datacube/getupstreammsgmonth`
- `analytics message dist`：`/datacube/getupstreammsgdist`
- `analytics message dist-week`：`/datacube/getupstreammsgdistweek`
- `analytics message dist-month`：`/datacube/getupstreammsgdistmonth`
- `analytics interface summary`：`/datacube/getinterfacesummary`
- `analytics interface summary-hour`：`/datacube/getinterfacesummaryhour`

含首尾日期：消息 daily 7 天，hour/week/month 同一天，三项分布 15 天；接口 summary 30 天，summary-hour 同一天。

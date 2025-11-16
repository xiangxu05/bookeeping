## 菜篮记项目概述

菜篮记是一个面向社区的「菜篮子日记」小程序，鼓励用户共享本地菜市场、超市、社区团购等渠道的食材价格，帮助大家实现价格透明、以真实行情为砍价依据，降低采购成本。

## 可能的使用场景

- **早市比价**：清晨去菜市场前，先在小程序查看他人最新上传的菜价，规划购买路线。
- **社区团购核价**：团长发布报价后，用户通过菜篮记核对同城平均价，判断是否值得下单。
- **批量采购**：餐饮商家或食堂在大宗采购前参考历史价格曲线，预测波动并设定预算。
- **异地探亲**：外地用户临时在本地买菜前了解「陌生市场」的价位，避免被宰。

## 用途与用户价值

1. **价格透明**：提供实时、历史价格查询，减少信息不对称。
2. **砍价依据**：生成均价/最高/最低报价，用户在现场可直接出示佐证。
3. **消费决策**：通过评分与评论了解渠道可信度、菜品质量，选择性价比更高的商家。
4. **市场监测**：向政府/研究机构输出数据接口，分析通胀与波动。
5. **社群互动**：鼓励用户贡献价格数据、照片与笔记，形成口碑社区。

## 后端 API 设计（RESTful）

### 1. 餐品/商品
- `POST /api/v1/items`：创建菜品（名称、品类、单位、别名）。需管理员或可信用户权限。
- `GET /api/v1/items`：分页查询菜品，可按品类、关键词模糊搜索。
- `GET /api/v1/items/{item_id}`：获取菜品详情、近期价格概览。

### 2. 菜价记录
- `POST /api/v1/prices`：上报价格，字段：item_id、market_id、price、unit、quantity、source、拍照附件、备注。支持定位与时间戳。
- `GET /api/v1/prices`：多条件查询（item_id、market_id、时间范围、用户、排序=最新/价格高低）。
- `GET /api/v1/prices/{price_id}`：单条记录详情、点赞/评论。
- `POST /api/v1/prices/{price_id}/vote`：可信度投票（可信/不可信），提升数据质量。
- `POST /api/v1/prices/{price_id}/comments`：发表评论、可 @ 用户。
- `GET /api/v1/prices/suspects`：拉取需要人工确认的异常记录，支持按市场、菜品、时间段筛选。
- （后台任务）当投票或时间阈值满足后，自动将记录标记为有效或作废并纳入统计，无需额外接口。

### 3. 市场/渠道
- `POST /api/v1/markets`：创建菜市场/超市/团购渠道，包含地理位置、营业时间、描述。
- `GET /api/v1/markets`：按城市、距离、评分筛选。
- `GET /api/v1/markets/{market_id}`：市场详情、热门菜价、用户点评。
- `GET /api/v1/markets/{market_id}/prices/summary?range=7d`：返回指定时间粒度的时价、均价、最高、最低、季度峰值/谷值、样本量、可信度。
- `GET /api/v1/markets/nearby?lat=..&lng=..&radius=..`：地图模式下根据定位搜索附近市场并附带价格摘要。

### 4. 统计与洞察
- `GET /api/v1/stats/items/{item_id}`：返回近 7/30 天均价、最高、最低、趋势折线数据。
- `GET /api/v1/stats/markets/{market_id}`：该市场热门菜品、价格分布、季度高低价。
- `GET /api/v1/stats/compare?items=xxx&city=xxx`：多菜品横向对比。
- `GET /api/v1/stats/heatmap?item_id=xxx&city=xxx`：输出给地图渲染的价格热力网格。
- `GET /api/v1/stats/alerts`：返回触发高低价阈值的市场，供通知中心使用。

### 5. 用户与认证
- `POST /api/v1/auth/login/wechat`：小程序端通过 `wx.login` 获取 `code` 后调用，服务端再对接微信 `code2Session`，换取 `openid`、`session_key` 并下发自有会话。
- `POST /api/v1/auth/session/verify`：代理微信 `checkSessionKey`，在客户端无状态刷新或敏感操作前校验登录态。
- `POST /api/v1/auth/session/reset`：当检测到 `session_key` 过期或异常时，触发微信 `ResetUserSessionKey` 并刷新自有会话。
- `GET /api/v1/users/me`：获取当前用户资料、贡献值、信用分。
- `GET /api/v1/users/{user_id}`：公开资料与贡献统计。

## 数据库设计（建议采用 MySQL）

## 小程序登录与会话流程

1. **换取登录态**：小程序前端调用 `wx.login` 获取 `code`，后端使用 `code2Session`（`appid+secret+js_code+grant_type`）请求微信服务器，得到 `openid` 与 `session_key`，并用 `session_key` 推导/加密出自有 `server_session` 返还客户端，`wechat_openid` 写入 `users`，`session_key_hash` & `session_expires_at` 或 `user_sessions` 记录本次会话。[参考文档](https://developers.weixin.qq.com/miniprogram/dev/OpenApiDoc/user-login/code2Session.html)
2. **校验会话**：客户端需要敏感接口前调用 `POST /api/v1/auth/session/verify`，服务端代理 `checkSessionKey` 判断 `session_key` 是否仍然有效，并同步更新 `user_sessions` 的状态。当微信返回有效且自有 session 未过期时继续；若失效则进入步骤 3。[参考文档](https://developers.weixin.qq.com/miniprogram/dev/OpenApiDoc/user-login/checkSessionKey.html)
3. **重置登录态**：检测到会话失效或风控异常时，调用 `ResetUserSessionKey` 重置微信 `session_key`，并要求前端重新发起 `wx.login`，后端刷新 `session_key_hash`、`session_expires_at` 以及 `server_session`，以保证账号安全。[参考文档](https://developers.weixin.qq.com/miniprogram/dev/OpenApiDoc/user-login/ResetUserSessionKey.html)

### 1. `users`
| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint pk | 用户 ID |
| phone | varchar(32) | 手机号（可为空） |
| wechat_openid | varchar(64) | 小程序 openid，唯一 |
| wechat_unionid | varchar(64) | 绑定开放平台后的 unionid（可空） |
| session_key_hash | char(64) | 微信 session_key 哈希 |
| session_expires_at | datetime | session_key 失效时间 |
| nickname | varchar(64) | 昵称 |
| avatar_url | varchar(255) | 头像 |
| role | tinyint | 0=普通 1=可信贡献者 2=管理员 |
| score | int | 贡献积分 |
| created_at/updated_at | datetime | 创建/更新时间 |

### 2. `markets`
| 字段 | 类型 | 说明 |
| id | bigint pk |
| name | varchar(128) |
| type | tinyint | 0=菜市场 1=超市 2=社区团购等 |
| city | varchar(64) |
| address | varchar(255) |
| location | point/geometry | 经纬度 |
| open_hours | varchar(128) |
| description | text |
| created_at/updated_at | datetime |

### 3. `items`
| 字段 | 类型 | 说明 |
| id | bigint pk |
| name | varchar(128) |
| category | varchar(64) | 叶菜、根茎、肉类等 |
| unit | varchar(16) | 斤/公斤/袋 |
| alias | json | 别名数组 |
| created_at/updated_at | datetime |

### 4. `price_records`
| 字段 | 类型 | 说明 |
| id | bigint pk |
| item_id | bigint fk items |
| market_id | bigint fk markets |
| user_id | bigint fk users |
| price | decimal(10,2) |
| unit | varchar(16) |
| quantity | decimal(10,2) | 对应数量（可空） |
| currency | varchar(8) | 默认 CNY，可扩展 |
| source | tinyint | 0=现场 1=团购截图等 |
| note | text |
| image_urls | json |
| report_time | datetime | 用户上报时间 |
| is_suspect | tinyint | 0=正常 1=待裁决 |
| confidence_score | decimal(5,2) | 用户信用+投票计算 |
| created_at/updated_at | datetime |

### 5. `price_votes`
| 字段 | 类型 | 说明 |
| id | bigint pk |
| price_id | bigint fk price_records |
| user_id | bigint fk users |
| decision | tinyint | 1=保留 0=作废 |
| weight | decimal(5,2) | 票权，按贡献度加权 |
| created_at | datetime |

### 6. `comments`
| 字段 | 类型 | 说明 |
| id | bigint pk |
| price_id | bigint fk |
| user_id | bigint |
| content | text |
| created_at/updated_at | datetime |

### 7. `market_ratings`（可选）
| 字段 | 类型 | 说明 |
| id | bigint pk |
| market_id | bigint |
| user_id | bigint |
| score | tinyint | 1-5 星 |
| tags | json | 如「卫生」「摊贩热情」 |
| created_at | datetime |

### 8. `price_flags`
| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint pk |
| price_id | bigint fk price_records |
| reason | varchar(255) | 触发异常规则或用户举报 |
| status | tinyint | 0=pending 1=confirmed 2=discarded |
| expire_at | datetime | 投票截止时间 |
| created_by | bigint | 触发者（任务/用户） |
| created_at/updated_at | datetime |

### 9. `market_item_stats`
| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint pk |
| market_id | bigint fk markets |
| item_id | bigint fk items |
| period | varchar(16) | day/week/quarter |
| latest_price | decimal(10,2) |
| avg_price | decimal(10,2) |
| max_price | decimal(10,2) |
| min_price | decimal(10,2) |
| quarter_high | decimal(10,2) |
| quarter_low | decimal(10,2) |
| sample_size | int |
| trend | json | 历史趋势（折线/火花线） |
| updated_at | datetime |

### 10. `user_sessions`
| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint pk |
| user_id | bigint fk users |
| server_session | char(64) | 自有服务端 session token（可存哈希） |
| wechat_session_key_hash | char(64) | 对应微信 session_key 哈希 |
| expires_at | datetime | 自有 session 过期时间 |
| wechat_session_expires_at | datetime | 微信 session_key 过期时间 |
| client_ip | varchar(64) | 最近一次访问 IP |
| user_agent | varchar(255) | 最近一次访问 UA |
| status | tinyint | 0=active 1=expired 2=revoked |
| created_at/updated_at | datetime |

## 市场价格呈现与异常治理

- **指标输出**：以「市场 + 菜品」为维度，实时展示最新时价（最近一条有效记录）、指定区间均价/最高/最低、季度峰谷值、样本量与 `confidence_score`。
- **统计路径**：价格上报写入 `price_records` 后推送到消息队列，由异步聚合任务更新 `market_item_stats` 并回填缓存；热点市场在 Redis 中缓存 5-10 分钟。
- **异常检测**：批处理或流式任务依据均值±3σ、IQR、滚动中位数偏差等规则将可疑记录写入 `price_flags`，同时把 `price_records.is_suspect` 置 1。
- **众裁投票**：`price_votes` 存储用户/管理员裁决，按 `weight` 计算票数；达到阈值后更新 `price_flags.status`，决定是否参与统计。
- **流程联动**：`GET /api/v1/prices/suspects` 供用户在限定时间窗口内参与投票，后台定时任务监控投票数量与截止时间，达到阈值后自动将记录标记为有效或作废并纳入统计。

## 地图模块设计

- **地理数据**：`markets` 存储 WGS84 经纬度，建立空间索引；可选地在 `price_records` 中记录采集点位，用于绘制热力图。
- **附近搜索**：`GET /api/v1/markets/nearby?lat=..&lng=..&radius=..` 调用 MySQL GIS 或 Redis Geo 搜索最近市场，并聚合最近一次价格与均价。
- **热力渲染**：`GET /api/v1/stats/heatmap?item_id=..&city=..` 将城市网格化（如 500m × 500m）输出每格均价、样本量，供前端在腾讯/高德/Mapbox SDK 中渲染。
- **异常提醒**：地图点标可显示「可疑记录数」「异常警告」等信息，引导用户参与投票或核验。
- **订阅与通知**：对关注市场设置价格阈值，若 `avg_price` 跌至阈值以下，通过小程序订阅消息提醒，并在地图上高亮。

## 数据库建表 SQL 示例（MySQL 8 + InnoDB）

```sql
CREATE TABLE users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    phone VARCHAR(32) UNIQUE,
    wechat_openid VARCHAR(64) NOT NULL UNIQUE,
    wechat_unionid VARCHAR(64),
    session_key_hash CHAR(64),
    session_expires_at DATETIME,
    nickname VARCHAR(64) NOT NULL,
    avatar_url VARCHAR(255),
    role TINYINT NOT NULL DEFAULT 0,
    score INT NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE markets (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(128) NOT NULL,
    type TINYINT NOT NULL DEFAULT 0,
    city VARCHAR(64) NOT NULL,
    address VARCHAR(255),
    location POINT NOT NULL SRID 4326,
    open_hours VARCHAR(128),
    description TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    SPATIAL INDEX idx_location (location)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE items (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(128) NOT NULL,
    category VARCHAR(64),
    unit VARCHAR(16) NOT NULL,
    alias JSON,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE price_records (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    item_id BIGINT NOT NULL,
    market_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    price DECIMAL(10,2) NOT NULL,
    unit VARCHAR(16) NOT NULL,
    quantity DECIMAL(10,2),
    currency VARCHAR(8) NOT NULL DEFAULT 'CNY',
    source TINYINT NOT NULL DEFAULT 0,
    note TEXT,
    image_urls JSON,
    report_time DATETIME NOT NULL,
    is_suspect TINYINT NOT NULL DEFAULT 0,
    confidence_score DECIMAL(5,2) NOT NULL DEFAULT 0.00,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY idx_item_market (item_id, market_id),
    KEY idx_market_time (market_id, report_time),
    CONSTRAINT fk_price_item FOREIGN KEY (item_id) REFERENCES items(id),
    CONSTRAINT fk_price_market FOREIGN KEY (market_id) REFERENCES markets(id),
    CONSTRAINT fk_price_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE price_flags (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    price_id BIGINT NOT NULL,
    reason VARCHAR(255),
    status TINYINT NOT NULL DEFAULT 0,
    expire_at DATETIME,
    created_by BIGINT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_flag_price FOREIGN KEY (price_id) REFERENCES price_records(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE price_votes (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    price_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    decision TINYINT NOT NULL,
    weight DECIMAL(5,2) NOT NULL DEFAULT 1.00,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_vote_price FOREIGN KEY (price_id) REFERENCES price_records(id),
    CONSTRAINT fk_vote_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE comments (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    price_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    content TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_comment_price FOREIGN KEY (price_id) REFERENCES price_records(id),
    CONSTRAINT fk_comment_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE market_ratings (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    market_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    score TINYINT NOT NULL,
    tags JSON,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_rating_market FOREIGN KEY (market_id) REFERENCES markets(id),
    CONSTRAINT fk_rating_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE market_item_stats (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    market_id BIGINT NOT NULL,
    item_id BIGINT NOT NULL,
    period VARCHAR(16) NOT NULL,
    latest_price DECIMAL(10,2),
    avg_price DECIMAL(10,2),
    max_price DECIMAL(10,2),
    min_price DECIMAL(10,2),
    quarter_high DECIMAL(10,2),
    quarter_low DECIMAL(10,2),
    sample_size INT NOT NULL DEFAULT 0,
    trend JSON,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uniq_market_item_period (market_id, item_id, period),
    CONSTRAINT fk_stats_market FOREIGN KEY (market_id) REFERENCES markets(id),
    CONSTRAINT fk_stats_item FOREIGN KEY (item_id) REFERENCES items(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE user_sessions (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL,
    server_session CHAR(64) NOT NULL,
    wechat_session_key_hash CHAR(64),
    expires_at DATETIME NOT NULL,
    wechat_session_expires_at DATETIME,
    client_ip VARCHAR(64),
    user_agent VARCHAR(255),
    status TINYINT NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uniq_server_session (server_session),
    KEY idx_user_status (user_id, status),
    CONSTRAINT fk_session_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## 扩展考虑

- **数据清洗**：对价格异常值做箱线图/均值±3σ过滤，低质量数据降权。
- **地理扩展**：结合地图 SDK 展示附近记录；可缓存热门城市数据到 Redis。
- **通知**：当关注的菜品价格低于预设阈值，通过小程序模板消息推送。
- **隐私与合规**：脱敏用户手机号，支持注销与数据导出。

以上设计为初版，可在原型验证后逐步迭代优化。


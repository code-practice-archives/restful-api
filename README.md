# Bookstore REST API（练习骨架）

用 Golang + Gin 搭的在线书店 REST 练习项目：**只定义路由与占位 handler，不含真实业务**。适合对照 Swagger，体会「资源怎么切、动作怎么挂、哪些事不该硬塞进 CRUD」。

- 入口：`main.go`
- 路由：`router/router.go`
- 占位实现：`handler/`
- 文档：Swagger UI

## 快速开始

```bash
go run .
```

打开文档页：[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

修改 handler 上的 `// @Summary` 等注释后，重新生成文档：

```bash
swag init
```

> [!NOTE]
> 所有接口当前都返回统一的 TODO JSON，方便先把「路径语义」练清楚，再回头补实现。

## 项目在练什么

不只是 `GET/POST/PUT/DELETE /books`。路由里刻意混进了一批「真实业务里很常见、但教科书 CRUD 讲不到」的形态：

| 形态 | 示例 | 在练什么 |
|------|------|----------|
| 标准 CRUD | `/books`、`/books/:id` | 资源集合与单体 |
| 状态流转 | `POST /books/:id/publish`、`POST /orders/:id/pay` | 动作不是字段更新 |
| 批量 | `POST/DELETE /books/batch`、`POST /books/bulk-price` | 一次处理多条 |
| 复杂查询 | `GET /books/search`、`GET /search` | 筛选/排序/跨资源 |
| 聚合 | `GET /stats/overview`、`GET /authors/:id/stats` | 读模型，不是实体本身 |
| 关联维护 | `/categories/:id/books/:bookId` | 关系的增删与全量替换 |
| 会话资源 | `/cart`、`/cart/checkout` | 没有稳定「主键 CRUD」 |
| 当前用户视角 | `/me/orders`、`/me/favorites` | 隐式主体，不靠路径传 userId |
| 怪但真实 | `POST /authors/:id/merge`、`POST /books/:id/clone` | 合并、克隆这类领域操作 |

## 路由定义心得

下面这些是写 `router/router.go` 时最值得记住的点。

### 1. 先想「资源」，再想「动词」

REST 的核心不是把所有业务都塞进 5 个 HTTP method，而是：

1. 先找出稳定名词（Book、Order、Category、Cart）
2. 再决定操作是「改资源字段」还是「触发领域动作」

例如「上架」不该写成：

```http
PATCH /books/:id
{ "status": "published" }
```

练习里更倾向：

```http
POST /books/:id/publish
```

前者像改字段，后者把「上架」当成显式业务事件，后续也好接校验、审计、通知。

### 2. CRUD 只是底座，复杂操作用「子路径动作」表达

当一件事满足下面任一条件时，通常别硬塞进普通 Update：

- 有前置条件（未支付不能发货）
- 会触发副作用（扣库存、发邮件、写时间线）
- 名字本身就是业务语言（pay / refund / merge / checkout）

本项目对应例子：

```text
POST   /orders/:id/pay
POST   /orders/:id/ship
POST   /orders/:id/refund
POST   /authors/:id/merge
POST   /cart/checkout
```

> [!TIP]
> 动作路径尽量用名词或稳定动宾短语，并固定 method 语义：  
> **触发副作用用 POST**；**幂等开关可用 PUT/DELETE**（如 favorite）；**局部字段调整用 PATCH**。

### 3. 静态路径必须写在 `/:id` 前面

Gin（以及多数路由器）会按注册顺序匹配。如果先写了：

```go
books.GET("/:id", handler.GetBook)
books.GET("/search", handler.SearchBooks)
```

那请求 `/books/search` 会把 `search` 当成 `id`。

正确顺序：

```go
books.GET("/search", handler.SearchBooks) // 静态优先
books.GET("/:id", handler.GetBook)
```

同类还有：`/recommendations`、`/export`、`/batch`、`/categories/reorder`。

### 4. 列表 ≠ 搜索 ≠ 推荐

三个接口看起来都在「拿一堆书」，语义完全不同：

| 接口 | 语义 |
|------|------|
| `GET /books` | 资源集合的标准列表（可带基础分页） |
| `GET /books/search` | 面向检索的复杂查询（多条件、排序、过滤） |
| `GET /books/recommendations` | 面向用户的算法结果，不是完整资源目录 |

把它们拆开，比在一个 List 上堆二十个 query 参数更清晰，也更好做缓存与权限。

### 5. 关联有两种改法：增量 vs 全量覆盖

分类和图书的关系：

```text
POST   /categories/:id/books/:bookId   # 加一条关联
DELETE /categories/:id/books/:bookId   # 删一条关联
PUT    /categories/:id/books           # 用完整 id 列表替换整集
```

- **增量**：适合 UI「点一下加入/移出」
- **全量替换**：适合后台「勾选保存」，避免前端发一串 diff

设计时先问：调用方手里有的是「变更」还是「最终全集」？

### 6. 会话型资源别硬套主键 CRUD

购物车往往是「当前用户的一份临时状态」，不一定有对外暴露的 cartId：

```text
GET    /cart
POST   /cart/items
POST   /cart/checkout
DELETE /cart
```

主体由登录态决定，路径表达的是「我的车」，不是「编号 42 的车」。  
`/me/*` 同理：把当前用户从路径参数里拿掉，减少越权误用。

### 7. 批量接口要单独建模

批量不是「循环调单条 API」的语法糖，它通常需要：

- 部分成功 / 全部失败策略
- 统一事务边界
- 不同的限流与超时

所以练习里显式写成：

```text
POST   /books/batch
DELETE /books/batch
POST   /books/bulk-price
```

而不是假装客户端自己 for 循环就等于服务端批量。

### 8. 聚合与时间线是「读模型」

```text
GET /stats/overview
GET /authors/:id/stats
GET /orders/:id/timeline
```

这些接口返回的不是可直接 PUT 回去的实体，而是投影/事件视图。  
读写分离想清楚后，就不会再纠结「stats 要不要支持 Update」。

### 9. HTTP method 选择可以很实用

本项目里刻意对照了几种：

| Method | 典型用途 | 例子 |
|--------|----------|------|
| `GET` | 安全只读 | 列表、搜索、统计 |
| `POST` | 创建，或触发有副作用的动作 | 创建订单、支付、克隆 |
| `PUT` | 全量替换某个表示 | 替换封面、替换分类下图书全集 |
| `PATCH` | 部分更新 / 增量调整 | 改资料、库存 `delta`、取消订单 |
| `DELETE` | 删除资源或解除关系 | 删书、取消收藏、移出分类 |
| `HEAD` | 只要是否存在 | 探测图书是否存在 |

没有绝对教条。关键是：**团队内语义一致**，并在文档里写清楚幂等性与副作用。

### 10. 版本前缀尽早加上

统一挂在 `/api/v1` 下，比日后全网替换路径便宜得多。  
Swagger 的 `@BasePath` 也与此对齐，文档和真实路由不会各说各话。

## 目录结构

```text
.
├── main.go            # 启动 + Swagger 总注解
├── router/router.go   # 全部路由（建议从这里读起）
├── handler/
│   ├── stub.go        # 基础 CRUD 占位
│   └── advanced.go    # 非 CRUD / 复杂操作占位
└── docs/              # swag 生成物
```

## 建议的阅读顺序

1. 打开 `router/router.go`，按 group 扫一遍路径命名
2. 对照 Swagger，点几个「动作型」接口看文档描述
3. 自己改一两个路径，想清楚：它是资源、关系、动作，还是读模型？
4. 再决定以后补实现时，handler / service / repository 怎么切

> [!WARNING]
> 这是学习骨架，不是生产规范模板。真实项目还要补鉴权、错误码约定、幂等键、分页标准、限流与可观测性；那些问题比「再多加几条路由」更重要。

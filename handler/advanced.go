package handler

import "github.com/gin-gonic/gin"

// --- auth extras ---

// RefreshToken 刷新访问令牌
// @Summary      刷新访问令牌
// @Tags         auth
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /auth/refresh [post]
func RefreshToken(c *gin.Context) { stub(c, "RefreshToken") }

// ForgotPassword 忘记密码（发重置邮件）
// @Summary      忘记密码
// @Tags         auth
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /auth/password/forgot [post]
func ForgotPassword(c *gin.Context) { stub(c, "ForgotPassword") }

// ResetPassword 重置密码
// @Summary      重置密码
// @Tags         auth
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /auth/password/reset [post]
func ResetPassword(c *gin.Context) { stub(c, "ResetPassword") }

// --- cross-resource ---

// GlobalSearch 全局搜索
// @Summary      全局搜索（跨资源）
// @Description  同时搜书名、作者、分类等，不是某一资源的标准列表接口
// @Tags         search
// @Produce      json
// @Param        q     query     string  true   "关键词"
// @Param        type  query     string  false  "限定类型：book|author|category"
// @Success      200   {object}  StubResponse
// @Router       /search [get]
func GlobalSearch(c *gin.Context) { stub(c, "GlobalSearch") }

// StatsOverview 运营看板聚合
// @Summary      运营看板聚合数据
// @Tags         stats
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /stats/overview [get]
func StatsOverview(c *gin.Context) { stub(c, "StatsOverview") }

// --- books: non-CRUD ---

// SearchBooks 图书复杂搜索
// @Summary      图书复杂搜索
// @Description  多条件筛选、排序、分页；语义上不同于普通 List
// @Tags         books
// @Produce      json
// @Param        q          query  string  false  "关键词"
// @Param        author_id  query  string  false  "作者 ID"
// @Param        min_price  query  number  false  "最低价"
// @Param        max_price  query  number  false  "最高价"
// @Param        sort       query  string  false  "排序：price|-price|sales|newest"
// @Param        page       query  int     false  "页码"
// @Param        page_size  query  int     false  "每页数量"
// @Success      200        {object}  StubResponse
// @Router       /books/search [get]
func SearchBooks(c *gin.Context) { stub(c, "SearchBooks") }

// RecommendBooks 个性化推荐
// @Summary      个性化图书推荐
// @Tags         books
// @Produce      json
// @Param        limit  query  int  false  "返回条数"
// @Success      200    {object}  StubResponse
// @Router       /books/recommendations [get]
func RecommendBooks(c *gin.Context) { stub(c, "RecommendBooks") }

// ExportBooks 导出图书
// @Summary      导出图书（CSV/JSON 文件流）
// @Tags         books
// @Produce      application/octet-stream
// @Param        format  query  string  false  "导出格式：csv|json"
// @Success      200     {object}  StubResponse
// @Router       /books/export [get]
func ExportBooks(c *gin.Context) { stub(c, "ExportBooks") }

// ImportBooks 批量导入图书
// @Summary      批量导入图书
// @Tags         books
// @Accept       mpfd
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /books/import [post]
func ImportBooks(c *gin.Context) { stub(c, "ImportBooks") }

// BatchCreateBooks 批量创建图书
// @Summary      批量创建图书
// @Tags         books
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /books/batch [post]
func BatchCreateBooks(c *gin.Context) { stub(c, "BatchCreateBooks") }

// BatchDeleteBooks 批量删除图书
// @Summary      批量删除图书
// @Tags         books
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /books/batch [delete]
func BatchDeleteBooks(c *gin.Context) { stub(c, "BatchDeleteBooks") }

// BulkUpdateBookPrices 批量改价
// @Summary      批量改价
// @Description  按规则批量调整价格，例如全场 9 折
// @Tags         books
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /books/bulk-price [post]
func BulkUpdateBookPrices(c *gin.Context) { stub(c, "BulkUpdateBookPrices") }

// HeadBook 探测图书是否存在
// @Summary      探测图书是否存在（HEAD）
// @Tags         books
// @Param        id  path  string  true  "图书 ID"
// @Success      200  {object}  StubResponse
// @Router       /books/{id} [head]
func HeadBook(c *gin.Context) { stub(c, "HeadBook") }

// PublishBook 上架图书
// @Summary      上架图书（状态流转）
// @Tags         books
// @Produce      json
// @Param        id  path  string  true  "图书 ID"
// @Success      200  {object}  StubResponse
// @Router       /books/{id}/publish [post]
func PublishBook(c *gin.Context) { stub(c, "PublishBook") }

// UnpublishBook 下架图书
// @Summary      下架图书（状态流转）
// @Tags         books
// @Produce      json
// @Param        id  path  string  true  "图书 ID"
// @Success      200  {object}  StubResponse
// @Router       /books/{id}/unpublish [post]
func UnpublishBook(c *gin.Context) { stub(c, "UnpublishBook") }

// CloneBook 克隆图书
// @Summary      克隆图书副本
// @Tags         books
// @Produce      json
// @Param        id  path  string  true  "图书 ID"
// @Success      200  {object}  StubResponse
// @Router       /books/{id}/clone [post]
func CloneBook(c *gin.Context) { stub(c, "CloneBook") }

// AdjustBookStock 调整库存
// @Summary      调整库存（增减量）
// @Description  body 通常是 { "delta": +5 } 或 { "delta": -2 }，不是全量替换库存字段
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id  path  string  true  "图书 ID"
// @Success      200  {object}  StubResponse
// @Router       /books/{id}/stock [patch]
func AdjustBookStock(c *gin.Context) { stub(c, "AdjustBookStock") }

// ReplaceBookCover 替换封面
// @Summary      替换图书封面
// @Tags         books
// @Accept       mpfd
// @Produce      json
// @Param        id  path  string  true  "图书 ID"
// @Success      200  {object}  StubResponse
// @Router       /books/{id}/cover [put]
func ReplaceBookCover(c *gin.Context) { stub(c, "ReplaceBookCover") }

// ListSimilarBooks 相似图书
// @Summary      相似图书推荐
// @Tags         books
// @Produce      json
// @Param        id  path  string  true  "图书 ID"
// @Success      200  {object}  StubResponse
// @Router       /books/{id}/similar [get]
func ListSimilarBooks(c *gin.Context) { stub(c, "ListSimilarBooks") }

// MarkReviewHelpful 标记评论有用
// @Summary      标记评论有用
// @Tags         books
// @Produce      json
// @Param        id        path  string  true  "图书 ID"
// @Param        reviewId  path  string  true  "评论 ID"
// @Success      200       {object}  StubResponse
// @Router       /books/{id}/reviews/{reviewId}/helpful [post]
func MarkReviewHelpful(c *gin.Context) { stub(c, "MarkReviewHelpful") }

// FavoriteBook 收藏图书
// @Summary      收藏图书
// @Tags         books
// @Produce      json
// @Param        id  path  string  true  "图书 ID"
// @Success      200  {object}  StubResponse
// @Router       /books/{id}/favorite [post]
func FavoriteBook(c *gin.Context) { stub(c, "FavoriteBook") }

// UnfavoriteBook 取消收藏
// @Summary      取消收藏
// @Tags         books
// @Produce      json
// @Param        id  path  string  true  "图书 ID"
// @Success      200  {object}  StubResponse
// @Router       /books/{id}/favorite [delete]
func UnfavoriteBook(c *gin.Context) { stub(c, "UnfavoriteBook") }

// --- authors: non-CRUD ---

// GetAuthorStats 作者聚合统计
// @Summary      作者销售/评分聚合统计
// @Tags         authors
// @Produce      json
// @Param        id  path  string  true  "作者 ID"
// @Success      200  {object}  StubResponse
// @Router       /authors/{id}/stats [get]
func GetAuthorStats(c *gin.Context) { stub(c, "GetAuthorStats") }

// MergeAuthor 合并作者
// @Summary      合并重复作者
// @Description  将当前作者合并进目标作者，并迁移其图书关联
// @Tags         authors
// @Accept       json
// @Produce      json
// @Param        id  path  string  true  "被合并的作者 ID"
// @Success      200  {object}  StubResponse
// @Router       /authors/{id}/merge [post]
func MergeAuthor(c *gin.Context) { stub(c, "MergeAuthor") }

// --- categories: relation ops ---

// ReorderCategories 重排分类顺序
// @Summary      重排分类顺序
// @Tags         categories
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /categories/reorder [put]
func ReorderCategories(c *gin.Context) { stub(c, "ReorderCategories") }

// ReplaceCategoryBooks 全量替换分类下图书
// @Summary      全量替换某分类下的图书集合
// @Tags         categories
// @Accept       json
// @Produce      json
// @Param        id  path  string  true  "分类 ID"
// @Success      200  {object}  StubResponse
// @Router       /categories/{id}/books [put]
func ReplaceCategoryBooks(c *gin.Context) { stub(c, "ReplaceCategoryBooks") }

// AddBookToCategory 将图书加入分类
// @Summary      将图书加入分类
// @Tags         categories
// @Produce      json
// @Param        id      path  string  true  "分类 ID"
// @Param        bookId  path  string  true  "图书 ID"
// @Success      200     {object}  StubResponse
// @Router       /categories/{id}/books/{bookId} [post]
func AddBookToCategory(c *gin.Context) { stub(c, "AddBookToCategory") }

// RemoveBookFromCategory 将图书移出分类
// @Summary      将图书移出分类
// @Tags         categories
// @Produce      json
// @Param        id      path  string  true  "分类 ID"
// @Param        bookId  path  string  true  "图书 ID"
// @Success      200     {object}  StubResponse
// @Router       /categories/{id}/books/{bookId} [delete]
func RemoveBookFromCategory(c *gin.Context) { stub(c, "RemoveBookFromCategory") }

// --- cart ---

// GetCart 获取购物车
// @Summary      获取当前购物车
// @Tags         cart
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /cart [get]
func GetCart(c *gin.Context) { stub(c, "GetCart") }

// ClearCart 清空购物车
// @Summary      清空购物车
// @Tags         cart
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /cart [delete]
func ClearCart(c *gin.Context) { stub(c, "ClearCart") }

// AddCartItem 加入购物车
// @Summary      加入购物车
// @Tags         cart
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /cart/items [post]
func AddCartItem(c *gin.Context) { stub(c, "AddCartItem") }

// UpdateCartItem 更新购物车条目数量
// @Summary      更新购物车条目数量
// @Tags         cart
// @Accept       json
// @Produce      json
// @Param        bookId  path  string  true  "图书 ID"
// @Success      200     {object}  StubResponse
// @Router       /cart/items/{bookId} [patch]
func UpdateCartItem(c *gin.Context) { stub(c, "UpdateCartItem") }

// RemoveCartItem 移除购物车条目
// @Summary      移除购物车条目
// @Tags         cart
// @Produce      json
// @Param        bookId  path  string  true  "图书 ID"
// @Success      200     {object}  StubResponse
// @Router       /cart/items/{bookId} [delete]
func RemoveCartItem(c *gin.Context) { stub(c, "RemoveCartItem") }

// CheckoutCart 结算购物车
// @Summary      结算购物车并生成订单
// @Tags         cart
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /cart/checkout [post]
func CheckoutCart(c *gin.Context) { stub(c, "CheckoutCart") }

// --- orders: workflow ---

// GetOrderTimeline 订单时间线
// @Summary      订单事件时间线
// @Tags         orders
// @Produce      json
// @Param        id  path  string  true  "订单 ID"
// @Success      200  {object}  StubResponse
// @Router       /orders/{id}/timeline [get]
func GetOrderTimeline(c *gin.Context) { stub(c, "GetOrderTimeline") }

// PayOrder 支付订单
// @Summary      支付订单
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        id  path  string  true  "订单 ID"
// @Success      200  {object}  StubResponse
// @Router       /orders/{id}/pay [post]
func PayOrder(c *gin.Context) { stub(c, "PayOrder") }

// ShipOrder 发货
// @Summary      订单发货
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        id  path  string  true  "订单 ID"
// @Success      200  {object}  StubResponse
// @Router       /orders/{id}/ship [post]
func ShipOrder(c *gin.Context) { stub(c, "ShipOrder") }

// RefundOrder 退款
// @Summary      订单退款
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        id  path  string  true  "订单 ID"
// @Success      200  {object}  StubResponse
// @Router       /orders/{id}/refund [post]
func RefundOrder(c *gin.Context) { stub(c, "RefundOrder") }

// AddOrderItem 订单加商品
// @Summary      订单加商品（改单）
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        id  path  string  true  "订单 ID"
// @Success      200  {object}  StubResponse
// @Router       /orders/{id}/items [post]
func AddOrderItem(c *gin.Context) { stub(c, "AddOrderItem") }

// UpdateOrderItem 修改订单行
// @Summary      修改订单行数量
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        id      path  string  true  "订单 ID"
// @Param        itemId  path  string  true  "订单行 ID"
// @Success      200     {object}  StubResponse
// @Router       /orders/{id}/items/{itemId} [patch]
func UpdateOrderItem(c *gin.Context) { stub(c, "UpdateOrderItem") }

// RemoveOrderItem 删除订单行
// @Summary      删除订单行
// @Tags         orders
// @Produce      json
// @Param        id      path  string  true  "订单 ID"
// @Param        itemId  path  string  true  "订单行 ID"
// @Success      200     {object}  StubResponse
// @Router       /orders/{id}/items/{itemId} [delete]
func RemoveOrderItem(c *gin.Context) { stub(c, "RemoveOrderItem") }

// --- me ---

// GetMyProfile 当前用户资料
// @Summary      获取当前用户资料
// @Tags         me
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /me/profile [get]
func GetMyProfile(c *gin.Context) { stub(c, "GetMyProfile") }

// PatchMyProfile 更新当前用户资料
// @Summary      更新当前用户资料
// @Tags         me
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /me/profile [patch]
func PatchMyProfile(c *gin.Context) { stub(c, "PatchMyProfile") }

// ListMyOrders 我的订单
// @Summary      我的订单列表
// @Tags         me
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /me/orders [get]
func ListMyOrders(c *gin.Context) { stub(c, "ListMyOrders") }

// ListMyFavorites 我的收藏
// @Summary      我的收藏列表
// @Tags         me
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /me/favorites [get]
func ListMyFavorites(c *gin.Context) { stub(c, "ListMyFavorites") }

// ListMyReadingHistory 阅读历史
// @Summary      我的阅读历史
// @Tags         me
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /me/reading-history [get]
func ListMyReadingHistory(c *gin.Context) { stub(c, "ListMyReadingHistory") }

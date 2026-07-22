package router

import (
	"github.com/gin-gonic/gin"
	"github.com/lllllan/restful/handler"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Setup 注册在线书店 API 的全部路由（仅骨架，无真实业务）。
//
// 约定：同一 group 内，静态路径（如 /search）必须写在 /:id 之前，
// 否则 Gin 会把 "search" 当成 id。
func Setup() *gin.Engine {
	r := gin.Default()

	// Swagger UI：http://localhost:8080/swagger/index.html
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	{
		// 认证
		auth := api.Group("/auth")
		{
			auth.POST("/register", handler.Register)
			auth.POST("/login", handler.Login)
			auth.POST("/logout", handler.Logout)
			auth.POST("/refresh", handler.RefreshToken)     // 刷新令牌
			auth.POST("/password/forgot", handler.ForgotPassword)
			auth.POST("/password/reset", handler.ResetPassword)
		}

		// 跨资源搜索 / 聚合（不属于单一资源的 CRUD）
		api.GET("/search", handler.GlobalSearch)           // 跨 books/authors/categories 搜索
		api.GET("/stats/overview", handler.StatsOverview)  // 看板聚合数据

		// 图书
		books := api.Group("/books")
		{
			// --- 静态路径优先 ---
			books.GET("", handler.ListBooks)
			books.POST("", handler.CreateBook)
			books.GET("/search", handler.SearchBooks)                 // 复杂查询：多条件筛选/排序/分页
			books.GET("/recommendations", handler.RecommendBooks)     // 个性化推荐（非资源 CRUD）
			books.GET("/export", handler.ExportBooks)                 // 导出（返回文件流语义）
			books.POST("/import", handler.ImportBooks)                // 批量导入
			books.POST("/batch", handler.BatchCreateBooks)            // 批量创建
			books.DELETE("/batch", handler.BatchDeleteBooks)          // 批量删除（body 传 ids）
			books.POST("/bulk-price", handler.BulkUpdateBookPrices)   // 批量改价

			// --- 单资源 + 动作 / 子资源 ---
			books.HEAD("/:id", handler.HeadBook)                      // 仅探活/存在性（无 body）
			books.GET("/:id", handler.GetBook)
			books.PUT("/:id", handler.UpdateBook)
			books.PATCH("/:id", handler.PatchBook)
			books.DELETE("/:id", handler.DeleteBook)
			books.POST("/:id/publish", handler.PublishBook)           // 状态流转：上架
			books.POST("/:id/unpublish", handler.UnpublishBook)       // 状态流转：下架
			books.POST("/:id/clone", handler.CloneBook)               // 克隆副本
			books.PATCH("/:id/stock", handler.AdjustBookStock)        // 库存增减（delta）
			books.PUT("/:id/cover", handler.ReplaceBookCover)         // 替换封面（文件上传语义）
			books.GET("/:id/similar", handler.ListSimilarBooks)       // 相似推荐
			books.GET("/:id/reviews", handler.ListBookReviews)
			books.POST("/:id/reviews", handler.CreateBookReview)
			books.POST("/:id/reviews/:reviewId/helpful", handler.MarkReviewHelpful) // 对评论投票
			books.POST("/:id/favorite", handler.FavoriteBook)         // 收藏（幂等动作）
			books.DELETE("/:id/favorite", handler.UnfavoriteBook)
		}

		// 作者
		authors := api.Group("/authors")
		{
			authors.GET("", handler.ListAuthors)
			authors.POST("", handler.CreateAuthor)
			authors.GET("/:id", handler.GetAuthor)
			authors.PUT("/:id", handler.UpdateAuthor)
			authors.DELETE("/:id", handler.DeleteAuthor)
			authors.GET("/:id/books", handler.ListAuthorBooks)
			authors.GET("/:id/stats", handler.GetAuthorStats)         // 聚合统计
			authors.POST("/:id/merge", handler.MergeAuthor)           // 合并重复作者（怪操作，但真实常见）
		}

		// 分类
		categories := api.Group("/categories")
		{
			categories.GET("", handler.ListCategories)
			categories.POST("", handler.CreateCategory)
			categories.PUT("/reorder", handler.ReorderCategories)     // 整体重排顺序
			categories.GET("/:id", handler.GetCategory)
			categories.PUT("/:id", handler.UpdateCategory)
			categories.DELETE("/:id", handler.DeleteCategory)
			categories.GET("/:id/books", handler.ListCategoryBooks)
			categories.PUT("/:id/books", handler.ReplaceCategoryBooks) // 替换关联集合（全量覆盖）
			categories.POST("/:id/books/:bookId", handler.AddBookToCategory)
			categories.DELETE("/:id/books/:bookId", handler.RemoveBookFromCategory)
		}

		// 购物车（会话型资源，常没有稳定“主键 CRUD”）
		cart := api.Group("/cart")
		{
			cart.GET("", handler.GetCart)
			cart.DELETE("", handler.ClearCart)                       // 清空
			cart.POST("/items", handler.AddCartItem)
			cart.PATCH("/items/:bookId", handler.UpdateCartItem)
			cart.DELETE("/items/:bookId", handler.RemoveCartItem)
			cart.POST("/checkout", handler.CheckoutCart)             // 结算 -> 生成订单
		}

		// 订单
		orders := api.Group("/orders")
		{
			orders.GET("", handler.ListOrders)
			orders.POST("", handler.CreateOrder)
			orders.GET("/:id", handler.GetOrder)
			orders.GET("/:id/timeline", handler.GetOrderTimeline)     // 事件时间线
			orders.POST("/:id/pay", handler.PayOrder)                 // 支付
			orders.POST("/:id/ship", handler.ShipOrder)               // 发货
			orders.POST("/:id/refund", handler.RefundOrder)           // 退款
			orders.PATCH("/:id/cancel", handler.CancelOrder)
			orders.POST("/:id/items", handler.AddOrderItem)           // 改单：加商品
			orders.PATCH("/:id/items/:itemId", handler.UpdateOrderItem)
			orders.DELETE("/:id/items/:itemId", handler.RemoveOrderItem)
		}

		// 当前用户视角（/me 前缀，常见非 CRUD 形态）
		me := api.Group("/me")
		{
			me.GET("/profile", handler.GetMyProfile)
			me.PATCH("/profile", handler.PatchMyProfile)
			me.GET("/orders", handler.ListMyOrders)
			me.GET("/favorites", handler.ListMyFavorites)
			me.GET("/reading-history", handler.ListMyReadingHistory)
		}
	}

	return r
}

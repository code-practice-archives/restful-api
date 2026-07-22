package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// StubResponse 占位响应，后续可替换为真实业务模型。
type StubResponse struct {
	OK      bool   `json:"ok" example:"true"`
	Handler string `json:"handler" example:"ListBooks"`
	Message string `json:"message" example:"TODO: implement ListBooks"`
	Path    string `json:"path" example:"/api/v1/books"`
	Method  string `json:"method" example:"GET"`
}

// stub 统一返回占位响应，便于后续替换为真实实现。
func stub(c *gin.Context, name string) {
	c.JSON(http.StatusOK, StubResponse{
		OK:      true,
		Handler: name,
		Message: "TODO: implement " + name,
		Path:    c.FullPath(),
		Method:  c.Request.Method,
	})
}

// --- auth ---

// Register 用户注册
// @Summary      用户注册
// @Tags         auth
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /auth/register [post]
func Register(c *gin.Context) { stub(c, "Register") }

// Login 用户登录
// @Summary      用户登录
// @Tags         auth
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /auth/login [post]
func Login(c *gin.Context) { stub(c, "Login") }

// Logout 用户登出
// @Summary      用户登出
// @Tags         auth
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /auth/logout [post]
func Logout(c *gin.Context) { stub(c, "Logout") }

// --- books ---

// ListBooks 图书列表
// @Summary      图书列表
// @Tags         books
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /books [get]
func ListBooks(c *gin.Context) { stub(c, "ListBooks") }

// CreateBook 创建图书
// @Summary      创建图书
// @Tags         books
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /books [post]
func CreateBook(c *gin.Context) { stub(c, "CreateBook") }

// GetBook 图书详情
// @Summary      图书详情
// @Tags         books
// @Produce      json
// @Param        id   path      string  true  "图书 ID"
// @Success      200  {object}  StubResponse
// @Router       /books/{id} [get]
func GetBook(c *gin.Context) { stub(c, "GetBook") }

// UpdateBook 全量更新图书
// @Summary      全量更新图书
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "图书 ID"
// @Success      200  {object}  StubResponse
// @Router       /books/{id} [put]
func UpdateBook(c *gin.Context) { stub(c, "UpdateBook") }

// PatchBook 部分更新图书
// @Summary      部分更新图书
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "图书 ID"
// @Success      200  {object}  StubResponse
// @Router       /books/{id} [patch]
func PatchBook(c *gin.Context) { stub(c, "PatchBook") }

// DeleteBook 删除图书
// @Summary      删除图书
// @Tags         books
// @Produce      json
// @Param        id   path      string  true  "图书 ID"
// @Success      200  {object}  StubResponse
// @Router       /books/{id} [delete]
func DeleteBook(c *gin.Context) { stub(c, "DeleteBook") }

// ListBookReviews 图书评论列表
// @Summary      图书评论列表
// @Tags         books
// @Produce      json
// @Param        id   path      string  true  "图书 ID"
// @Success      200  {object}  StubResponse
// @Router       /books/{id}/reviews [get]
func ListBookReviews(c *gin.Context) { stub(c, "ListBookReviews") }

// CreateBookReview 创建图书评论
// @Summary      创建图书评论
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "图书 ID"
// @Success      200  {object}  StubResponse
// @Router       /books/{id}/reviews [post]
func CreateBookReview(c *gin.Context) { stub(c, "CreateBookReview") }

// --- authors ---

// ListAuthors 作者列表
// @Summary      作者列表
// @Tags         authors
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /authors [get]
func ListAuthors(c *gin.Context) { stub(c, "ListAuthors") }

// CreateAuthor 创建作者
// @Summary      创建作者
// @Tags         authors
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /authors [post]
func CreateAuthor(c *gin.Context) { stub(c, "CreateAuthor") }

// GetAuthor 作者详情
// @Summary      作者详情
// @Tags         authors
// @Produce      json
// @Param        id   path      string  true  "作者 ID"
// @Success      200  {object}  StubResponse
// @Router       /authors/{id} [get]
func GetAuthor(c *gin.Context) { stub(c, "GetAuthor") }

// UpdateAuthor 更新作者
// @Summary      更新作者
// @Tags         authors
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "作者 ID"
// @Success      200  {object}  StubResponse
// @Router       /authors/{id} [put]
func UpdateAuthor(c *gin.Context) { stub(c, "UpdateAuthor") }

// DeleteAuthor 删除作者
// @Summary      删除作者
// @Tags         authors
// @Produce      json
// @Param        id   path      string  true  "作者 ID"
// @Success      200  {object}  StubResponse
// @Router       /authors/{id} [delete]
func DeleteAuthor(c *gin.Context) { stub(c, "DeleteAuthor") }

// ListAuthorBooks 某作者的图书列表
// @Summary      某作者的图书列表
// @Tags         authors
// @Produce      json
// @Param        id   path      string  true  "作者 ID"
// @Success      200  {object}  StubResponse
// @Router       /authors/{id}/books [get]
func ListAuthorBooks(c *gin.Context) { stub(c, "ListAuthorBooks") }

// --- categories ---

// ListCategories 分类列表
// @Summary      分类列表
// @Tags         categories
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /categories [get]
func ListCategories(c *gin.Context) { stub(c, "ListCategories") }

// CreateCategory 创建分类
// @Summary      创建分类
// @Tags         categories
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /categories [post]
func CreateCategory(c *gin.Context) { stub(c, "CreateCategory") }

// GetCategory 分类详情
// @Summary      分类详情
// @Tags         categories
// @Produce      json
// @Param        id   path      string  true  "分类 ID"
// @Success      200  {object}  StubResponse
// @Router       /categories/{id} [get]
func GetCategory(c *gin.Context) { stub(c, "GetCategory") }

// UpdateCategory 更新分类
// @Summary      更新分类
// @Tags         categories
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "分类 ID"
// @Success      200  {object}  StubResponse
// @Router       /categories/{id} [put]
func UpdateCategory(c *gin.Context) { stub(c, "UpdateCategory") }

// DeleteCategory 删除分类
// @Summary      删除分类
// @Tags         categories
// @Produce      json
// @Param        id   path      string  true  "分类 ID"
// @Success      200  {object}  StubResponse
// @Router       /categories/{id} [delete]
func DeleteCategory(c *gin.Context) { stub(c, "DeleteCategory") }

// ListCategoryBooks 某分类下的图书列表
// @Summary      某分类下的图书列表
// @Tags         categories
// @Produce      json
// @Param        id   path      string  true  "分类 ID"
// @Success      200  {object}  StubResponse
// @Router       /categories/{id}/books [get]
func ListCategoryBooks(c *gin.Context) { stub(c, "ListCategoryBooks") }

// --- orders ---

// ListOrders 订单列表
// @Summary      订单列表
// @Tags         orders
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /orders [get]
func ListOrders(c *gin.Context) { stub(c, "ListOrders") }

// CreateOrder 创建订单
// @Summary      创建订单
// @Tags         orders
// @Accept       json
// @Produce      json
// @Success      200  {object}  StubResponse
// @Router       /orders [post]
func CreateOrder(c *gin.Context) { stub(c, "CreateOrder") }

// GetOrder 订单详情
// @Summary      订单详情
// @Tags         orders
// @Produce      json
// @Param        id   path      string  true  "订单 ID"
// @Success      200  {object}  StubResponse
// @Router       /orders/{id} [get]
func GetOrder(c *gin.Context) { stub(c, "GetOrder") }

// CancelOrder 取消订单
// @Summary      取消订单
// @Tags         orders
// @Produce      json
// @Param        id   path      string  true  "订单 ID"
// @Success      200  {object}  StubResponse
// @Router       /orders/{id}/cancel [patch]
func CancelOrder(c *gin.Context) { stub(c, "CancelOrder") }

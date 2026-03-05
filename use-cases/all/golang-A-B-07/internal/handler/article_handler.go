package handler

import (
	"fmt"
	"net/http"

	"cmstag07/internal/model"
	"cmstag07/internal/service"
	"cmstag07/internal/util"

	"github.com/gin-gonic/gin"
)

type ArticleHandler struct {
	svc *service.ArticleService
}

func NewArticleHandler(svc *service.ArticleService) *ArticleHandler {
	return &ArticleHandler{svc: svc}
}

func (h *ArticleHandler) QueryArticles(c *gin.Context) {
	var req model.TagQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrBadRequest(err.Error()))
		return
	}

	resp, err := h.svc.Dispatch(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrInternal(err.Error()))
		return
	}

	c.JSON(http.StatusOK, util.SuccessResp(resp))
}

func (h *ArticleHandler) GetArticle(c *gin.Context) {
	var id int64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &id); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrBadRequest("invalid article id"))
		return
	}

	article, err := h.svc.GetArticleDetail(id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ErrNotFound(err.Error()))
		return
	}

	c.JSON(http.StatusOK, util.SuccessResp(article))
}

func (h *ArticleHandler) CreateArticle(c *gin.Context) {
	var req model.ArticleCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrBadRequest(err.Error()))
		return
	}

	id, err := h.svc.CreateArticle(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrInternal(err.Error()))
		return
	}

	c.JSON(http.StatusOK, util.SuccessResp(gin.H{"id": id}))
}

func (h *ArticleHandler) PublishArticle(c *gin.Context) {
	var id int64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &id); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrBadRequest("invalid article id"))
		return
	}

	if err := h.svc.PublishArticle(id); err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrInternal(err.Error()))
		return
	}

	c.JSON(http.StatusOK, util.SuccessResp(gin.H{"message": "article published"}))
}

package service

import (
	"errors"
	"fmt"

	"cmstag07/internal/model"
	"cmstag07/internal/repository"
	"cmstag07/internal/util"
)

type queryHandler func(req *model.TagQueryRequest) (*model.TagQueryResponse, error)

type ArticleService struct {
	repo            *repository.ArticleRepository
	handlerRegistry map[string]queryHandler
}

func NewArticleService(repo *repository.ArticleRepository) *ArticleService {
	svc := &ArticleService{repo: repo}

	svc.handlerRegistry = map[string]queryHandler{
		"tags":   svc.handleTagQuery,
		"search": svc.handleSearch,
		"recent": svc.handleRecent,
		"author": svc.handleAuthorQuery,
		"stats":  svc.handleStats,
	}
	return svc
}

func (s *ArticleService) Dispatch(req *model.TagQueryRequest) (*model.TagQueryResponse, error) {
	fn, ok := s.handlerRegistry[req.OpType]
	if !ok {
		return nil, fmt.Errorf("unknown op_type: %s", req.OpType)
	}
	return fn(req)
}

func (s *ArticleService) handleTagQuery(req *model.TagQueryRequest) (*model.TagQueryResponse, error) {
	if req.TagIDs == "" {
		return nil, errors.New("tag_ids is required for op_type=tags")
	}

	if !util.ValidateTagIDsPartial(req.TagIDs) {
		return nil, errors.New("invalid tag_ids format")
	}

	articles, err := s.repo.FindByTagIDs(req.TagIDs)
	if err != nil {
		return nil, err
	}
	return &model.TagQueryResponse{
		OpType:   "tags",
		Articles: articles,
		Total:    len(articles),
	}, nil
}

func (s *ArticleService) handleSearch(req *model.TagQueryRequest) (*model.TagQueryResponse, error) {
	keyword := util.SanitizeKeyword(req.TagName)
	articles, err := s.repo.SearchByTitle(keyword)
	if err != nil {
		return nil, err
	}
	return &model.TagQueryResponse{
		OpType:   "search",
		Articles: articles,
		Total:    len(articles),
	}, nil
}

func (s *ArticleService) handleRecent(_ *model.TagQueryRequest) (*model.TagQueryResponse, error) {
	articles, err := s.repo.SearchByTitle("")
	if err != nil {
		return nil, err
	}
	return &model.TagQueryResponse{
		OpType:   "recent",
		Articles: articles,
		Total:    len(articles),
	}, nil
}

func (s *ArticleService) handleAuthorQuery(req *model.TagQueryRequest) (*model.TagQueryResponse, error) {
	if req.AuthorID <= 0 {
		return nil, errors.New("invalid author_id")
	}
	page, pageSize := util.ValidatePageParams(req.Page, req.PageSize)
	articles, err := s.repo.FindByAuthor(req.AuthorID, page, pageSize)
	if err != nil {
		return nil, err
	}
	return &model.TagQueryResponse{
		OpType:   "author",
		Articles: articles,
		Total:    len(articles),
	}, nil
}

func (s *ArticleService) handleStats(req *model.TagQueryRequest) (*model.TagQueryResponse, error) {

	ids, ok := util.ParseTagIDList(req.TagIDs)
	if !ok {
		return nil, errors.New("invalid tag_ids for stats")
	}

	articles, err := s.repo.FindByTagIDsSafe(ids)
	if err != nil {
		return nil, err
	}
	return &model.TagQueryResponse{
		OpType:   "stats",
		Articles: articles,
		Total:    len(articles),
	}, nil
}

func (s *ArticleService) GetArticleDetail(id int64) (*model.Article, error) {
	if id <= 0 {
		return nil, errors.New("invalid article id")
	}
	article, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	executeAsync(func() {
		_ = s.repo.IncrViewCount(id)
	})
	return article, nil
}

func (s *ArticleService) CreateArticle(req *model.ArticleCreateRequest) (int64, error) {
	if req.Title == "" || req.Content == "" || req.Author == "" {
		return 0, errors.New("title, content and author are required")
	}
	return s.repo.Create(req)
}

func (s *ArticleService) PublishArticle(id int64) error {
	if id <= 0 {
		return errors.New("invalid article id")
	}
	return s.repo.UpdateStatus(id, "published")
}

func executeAsync(fn func()) {
	go fn()
}

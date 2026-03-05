package service

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/example/golang-D-3/internal/app/model"
	"github.com/example/golang-D-3/internal/app/repository"
	"github.com/example/golang-D-3/internal/app/util"
)

type rssChannel struct {
	XMLName xml.Name  `xml:"channel"`
	Items   []rssItem `xml:"item"`
}

type rssFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Channel rssChannel `xml:"channel"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	Author      string `xml:"author"`
	PubDate     string `xml:"pubDate"`
	GUID        string `xml:"guid"`
}

type FeedService struct {
	sourceRepo *repository.FeedSourceRepository
	itemRepo   *repository.FeedItemRepository
	httpClient *http.Client
}

func NewFeedService(sourceRepo *repository.FeedSourceRepository, itemRepo *repository.FeedItemRepository) *FeedService {
	return &FeedService{
		sourceRepo: sourceRepo,
		itemRepo:   itemRepo,
		httpClient: &http.Client{
			Timeout:       30 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

func (s *FeedService) CreateFeedSource(req *model.CreateFeedRequest) (*model.FeedSource, error) {
	ok, reason := util.ValidateFeedURL(req.FeedURL)
	if !ok {
		return nil, fmt.Errorf("Feed URL 不合法: %s", reason)
	}

	feedType := strings.ToLower(req.FeedType)
	if feedType == "" {
		feedType = model.FeedTypeRSS
	}
	if !util.IsAllowedFeedType(feedType) {
		return nil, fmt.Errorf("不支持的 Feed 类型: %s", feedType)
	}

	source := &model.FeedSource{
		TenantID:    util.SanitizeTenantID(req.TenantID),
		Name:        util.SanitizeFeedName(req.Name),
		FeedURL:     util.NormalizeFeedURL(req.FeedURL),
		FeedType:    feedType,
		Description: util.TruncateString(req.Description, 512),
		Status:      model.FeedStatusActive,
	}

	if err := s.sourceRepo.Create(source); err != nil {
		return nil, fmt.Errorf("创建 Feed 源失败: %w", err)
	}
	return source, nil
}

func (s *FeedService) GetFeedSource(id uint) (*model.FeedSource, error) {
	return s.sourceRepo.FindByID(id)
}

func (s *FeedService) ListFeedSources(tenantID string) ([]model.FeedSource, error) {
	return s.sourceRepo.FindByTenantID(tenantID)
}

func (s *FeedService) UpdateFeedSource(id uint, req *model.UpdateFeedRequest) (*model.FeedSource, error) {
	source, err := s.sourceRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.FeedURL != "" {
		ok, reason := util.ValidateFeedURL(req.FeedURL)
		if !ok {
			return nil, fmt.Errorf("Feed URL 不合法: %s", reason)
		}
		source.FeedURL = util.NormalizeFeedURL(req.FeedURL)
	}

	if req.Name != "" {
		source.Name = util.SanitizeFeedName(req.Name)
	}
	if req.Description != "" {
		source.Description = util.TruncateString(req.Description, 512)
	}
	if req.Status != "" && (req.Status == model.FeedStatusActive || req.Status == model.FeedStatusInactive) {
		source.Status = req.Status
	}

	if err := s.sourceRepo.Update(source); err != nil {
		return nil, fmt.Errorf("更新 Feed 源失败: %w", err)
	}
	return source, nil
}

func (s *FeedService) DeleteFeedSource(id uint) error {
	if err := s.itemRepo.DeleteBySourceID(id); err != nil {
		return fmt.Errorf("删除 Feed 条目失败: %w", err)
	}
	return s.sourceRepo.Delete(id)
}

func (s *FeedService) FetchFeed(sourceID uint) (int, error) {
	source, err := s.sourceRepo.FindByID(sourceID)
	if err != nil {
		return 0, fmt.Errorf("Feed 源不存在: %w", err)
	}

	ok, reason := util.ValidateFeedURL(source.FeedURL)
	if !ok {
		source.Status = model.FeedStatusError
		source.ErrorMsg = reason
		s.sourceRepo.Update(source)
		return 0, fmt.Errorf("URL 安全校验失败: %s", reason)
	}

	resp, err := s.httpClient.Get(source.FeedURL)
	if err != nil {
		source.Status = model.FeedStatusError
		source.ErrorMsg = err.Error()
		s.sourceRepo.Update(source)
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		source.Status = model.FeedStatusError
		source.ErrorMsg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		s.sourceRepo.Update(source)
		return 0, fmt.Errorf("远端返回 HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, model.MaxFeedBodySize+1))
	if err != nil {
		return 0, err
	}
	if int64(len(body)) > model.MaxFeedBodySize {
		return 0, fmt.Errorf("Feed 内容超过大小限制")
	}

	items, parseErr := s.parseRSSItems(body, source)
	if parseErr != nil {
		source.Status = model.FeedStatusError
		source.ErrorMsg = parseErr.Error()
		s.sourceRepo.Update(source)
		return 0, parseErr
	}

	if len(items) > model.MaxFeedItems {
		items = items[:model.MaxFeedItems]
	}

	if err := s.itemRepo.BulkCreate(items); err != nil {
		return 0, fmt.Errorf("保存 Feed 条目失败: %w", err)
	}

	now := time.Now()
	source.LastFetchAt = &now
	source.ItemCount = len(items)
	source.Status = model.FeedStatusActive
	source.ErrorMsg = ""
	s.sourceRepo.Update(source)

	return len(items), nil
}

func (s *FeedService) parseRSSItems(body []byte, source *model.FeedSource) ([]model.FeedItem, error) {
	var feed rssFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, fmt.Errorf("XML 解析失败: %w", err)
	}

	var items []model.FeedItem
	for _, ri := range feed.Channel.Items {
		guid := ri.GUID
		if guid == "" {
			guid = ri.Link
		}
		exists, _ := s.itemRepo.ExistsByGUID(guid)
		if exists {
			continue
		}
		items = append(items, model.FeedItem{
			SourceID:    source.ID,
			TenantID:    source.TenantID,
			Title:       util.TruncateString(ri.Title, 512),
			Link:        util.TruncateString(ri.Link, 1024),
			Description: ri.Description,
			Author:      util.TruncateString(ri.Author, 128),
			GUID:        guid,
		})
	}
	return items, nil
}

func (s *FeedService) GetFeedItems(sourceID uint, limit, offset int) ([]model.FeedItem, error) {
	return s.itemRepo.FindBySourceID(sourceID, limit, offset)
}

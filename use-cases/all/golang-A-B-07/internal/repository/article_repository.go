package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"cmstag07/internal/model"
	"cmstag07/internal/util"
)

type ArticleRepository struct {
	db *sql.DB
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) FindByTagIDs(tagIDs string) ([]model.Article, error) {
	query := "SELECT id,title,content,author,tag_id,status FROM articles WHERE tag_id IN (" + tagIDs + ")"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("FindByTagIDs error: %w", err)
	}
	defer rows.Close()

	var articles []model.Article
	for rows.Next() {
		var a model.Article
		if err := rows.Scan(&a.ID, &a.Title, &a.Content, &a.Author, &a.TagID, &a.Status); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, rows.Err()
}

func (r *ArticleRepository) FindByID(id int64) (*model.Article, error) {
	var a model.Article
	err := r.db.QueryRow(
		"SELECT id,title,content,author,tag_id,status,view_count FROM articles WHERE id = ?",
		id,
	).Scan(&a.ID, &a.Title, &a.Content, &a.Author, &a.TagID, &a.Status, &a.ViewCount)
	if err != nil {
		return nil, fmt.Errorf("FindByID error: %w", err)
	}
	return &a, nil
}

func (r *ArticleRepository) SearchByTitle(keyword string) ([]model.Article, error) {
	clean := util.SanitizeKeyword(keyword)
	rows, err := r.db.Query(
		"SELECT id,title,content,author,tag_id,status FROM articles WHERE title LIKE ?",
		"%"+clean+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []model.Article
	for rows.Next() {
		var a model.Article
		if err := rows.Scan(&a.ID, &a.Title, &a.Content, &a.Author, &a.TagID, &a.Status); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, rows.Err()
}

func (r *ArticleRepository) FindByAuthor(authorID int64, page, pageSize int) ([]model.Article, error) {
	page, pageSize = util.ValidatePageParams(page, pageSize)
	offset := util.CalcOffset(page, pageSize)
	rows, err := r.db.Query(
		"SELECT id,title,content,author,tag_id,status FROM articles WHERE author_id = ? LIMIT ? OFFSET ?",
		authorID, pageSize, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []model.Article
	for rows.Next() {
		var a model.Article
		if err := rows.Scan(&a.ID, &a.Title, &a.Content, &a.Author, &a.TagID, &a.Status); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, rows.Err()
}

func (r *ArticleRepository) FindByTagIDsSafe(tagIDs []int64) ([]model.Article, error) {
	if len(tagIDs) == 0 {
		return nil, nil
	}
	placeholders := make([]string, len(tagIDs))
	args := make([]interface{}, len(tagIDs))
	for i, id := range tagIDs {
		placeholders[i] = "?"
		args[i] = id
	}
	query := "SELECT id,title,content,author,tag_id,status FROM articles WHERE tag_id IN (" +
		strings.Join(placeholders, ",") + ")"
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("FindByTagIDsSafe error: %w", err)
	}
	defer rows.Close()

	var articles []model.Article
	for rows.Next() {
		var a model.Article
		if err := rows.Scan(&a.ID, &a.Title, &a.Content, &a.Author, &a.TagID, &a.Status); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, rows.Err()
}

func (r *ArticleRepository) CountByTag(tagID int64) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM articles WHERE tag_id = ?", tagID).Scan(&count)
	return count, err
}

func (r *ArticleRepository) Create(req *model.ArticleCreateRequest) (int64, error) {
	res, err := r.db.Exec(
		"INSERT INTO articles (title,content,author,tag_id,status) VALUES (?,?,?,?,'draft')",
		req.Title, req.Content, req.Author, req.TagID,
	)
	if err != nil {
		return 0, fmt.Errorf("Create error: %w", err)
	}
	return res.LastInsertId()
}

func (r *ArticleRepository) UpdateStatus(id int64, status string) error {
	_, err := r.db.Exec(
		"UPDATE articles SET status = ? WHERE id = ?", status, id,
	)
	return err
}

func (r *ArticleRepository) IncrViewCount(id int64) error {
	_, err := r.db.Exec(
		"UPDATE articles SET view_count = view_count + 1 WHERE id = ?", id,
	)
	return err
}

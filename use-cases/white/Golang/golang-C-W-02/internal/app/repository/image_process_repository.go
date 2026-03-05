package repository

import (
	"github.com/example/golang-path-traversal-2/internal/app/model"
	"gorm.io/gorm"
)

type ImageProcessRepository struct {
	db *gorm.DB
}

func NewImageProcessRepository(db *gorm.DB) *ImageProcessRepository {
	return &ImageProcessRepository{db: db}
}

func (r *ImageProcessRepository) Create(task *model.ImageProcessTask) error {
	return r.db.Create(task).Error
}

func (r *ImageProcessRepository) FindByID(id uint) (*model.ImageProcessTask, error) {
	var task model.ImageProcessTask
	err := r.db.First(&task, id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *ImageProcessRepository) FindByFileID(fileID uint) ([]model.ImageProcessTask, error) {
	var tasks []model.ImageProcessTask
	err := r.db.Where("file_id = ?", fileID).Order("created_at DESC").Find(&tasks).Error
	return tasks, err
}

func (r *ImageProcessRepository) Update(task *model.ImageProcessTask) error {
	return r.db.Save(task).Error
}

func (r *ImageProcessRepository) Delete(id uint) error {
	return r.db.Delete(&model.ImageProcessTask{}, id).Error
}

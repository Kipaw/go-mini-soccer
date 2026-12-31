package repositories

import (
	"context"
	"errors"
	errWrap "field-service/common/error"
	"field-service/common/util"
	"field-service/constants"
	errConstant "field-service/constants/error"
	errFieldSchedule "field-service/constants/error/fieldschedule"
	"field-service/domain/dto"
	"field-service/domain/models"

	"gorm.io/gorm"
)

type FieldScheduleRepository struct {
	db *gorm.DB
}

type IFieldScheduleRepository interface {
	FindAllWithPagination(context.Context, *dto.FieldScheduleRequestParam) ([]models.FieldSchedule, int64, error)
	FindAllByFieldIDAndDate(context.Context, int, string) ([]models.FieldSchedule, error)
	FindByUUID(context.Context, string) (*models.FieldSchedule, error)
	FindByDateAndTimeID(context.Context, string, int, int) (*models.FieldSchedule, error)
	Create(context.Context, []models.FieldSchedule) error
	Update(context.Context, string, *models.FieldSchedule) (*models.FieldSchedule, error)
	UpdateStatus(context.Context, constants.FieldScheduleStatus, string) error
	Delete(context.Context, string) error
}

func NewFieldScheduleRepository(db *gorm.DB) IFieldScheduleRepository {
	return &FieldScheduleRepository{db: db}
}

func (f *FieldScheduleRepository) FindAllWithPagination(
	ctx context.Context,
	param *dto.FieldScheduleRequestParam,
) ([]models.FieldSchedule, int64, error) {
	var (
		fieldSchedules []models.FieldSchedule
		total          int64
	)

	sort := util.BuildSort(param.SortColumn, param.SortOrder, "created_at", "date", "status")
	limit := param.Limit
	offset := (param.Page - 1) * limit

	err := f.db.
		WithContext(ctx).
		Preload("Field").
		Preload("Time").
		Limit(limit).
		Offset(offset).
		Order(sort).
		Find(&fieldSchedules).
		Error
	if err != nil {
		return nil, 0, errWrap.WrapError(errConstant.ErrSQLError)
	}

	err = f.db.
		WithContext(ctx).
		Model(&models.FieldSchedule{}).
		Count(&total).
		Error
	if err != nil {
		return nil, 0, errWrap.WrapError(errConstant.ErrSQLError)
	}

	return fieldSchedules, total, nil
}

func (f *FieldScheduleRepository) FindAllByFieldIDAndDate(
	ctx context.Context,
	fieldID int,
	date string,
) ([]models.FieldSchedule, error) {
	var fieldSchedules []models.FieldSchedule
	err := f.db.
		WithContext(ctx).
		Preload("Field").
		Preload("Time").
		Joins("LEFT JOIN times ON field_schedules.time_id = times.id").
		Where("field_schedules.field_id = ?", fieldID).
		Where("field_schedules.date = ?", date).
		Order("times.start_time asc").
		Find(&fieldSchedules).
		Error
	if err != nil {
		return nil, errWrap.WrapError(errConstant.ErrSQLError)
	}
	return fieldSchedules, nil
}

func (f *FieldScheduleRepository) FindByUUID(ctx context.Context, uuid string) (*models.FieldSchedule, error) {
	var fieldSchedule models.FieldSchedule
	err := f.db.
		WithContext(ctx).
		Preload("Field").
		Preload("Time").
		Where("uuid = ?", uuid).
		First(&fieldSchedule).
		Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errWrap.WrapError(errFieldSchedule.ErrFieldScheduleNotFound)
		}
		return nil, errWrap.WrapError(errConstant.ErrSQLError)
	}
	return &fieldSchedule, nil
}

func (f *FieldScheduleRepository) FindByDateAndTimeID(
	ctx context.Context,
	date string,
	timeID int,
	fieldID int,
) (*models.FieldSchedule, error) {
	var fieldSchedule models.FieldSchedule
	err := f.db.
		WithContext(ctx).
		Where("date = ?", date).
		Where("time_id = ?", timeID).
		Where("field_id = ?", fieldID).
		First(&fieldSchedule).
		Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errWrap.WrapError(errConstant.ErrSQLError)
	}
	return &fieldSchedule, nil
}

func (f *FieldScheduleRepository) Create(ctx context.Context, req []models.FieldSchedule) error {
	err := f.db.WithContext(ctx).Create(&req).Error
	if err != nil {
		return errWrap.WrapError(errConstant.ErrSQLError)
	}
	return nil
}

func (f *FieldScheduleRepository) Update(
	ctx context.Context,
	uuid string,
	req *models.FieldSchedule,
) (*models.FieldSchedule, error) {
	changes := models.FieldSchedule{Date: req.Date, TimeID: req.TimeID}
	result := f.db.WithContext(ctx).Where("uuid = ?", uuid).Updates(&changes)
	if result.Error != nil {
		return nil, errWrap.WrapError(errConstant.ErrSQLError)
	}
	if result.RowsAffected == 0 {
		return nil, errWrap.WrapError(errFieldSchedule.ErrFieldScheduleNotFound)
	}
	return f.FindByUUID(ctx, uuid)
}

func (f *FieldScheduleRepository) UpdateStatus(
	ctx context.Context,
	status constants.FieldScheduleStatus,
	uuid string,
) error {
	result := f.db.WithContext(ctx).
		Model(&models.FieldSchedule{}).
		Where("uuid = ?", uuid).
		Update("status", status)
	if result.Error != nil {
		return errWrap.WrapError(errConstant.ErrSQLError)
	}
	if result.RowsAffected == 0 {
		return errWrap.WrapError(errFieldSchedule.ErrFieldScheduleNotFound)
	}
	return nil
}

func (f *FieldScheduleRepository) Delete(ctx context.Context, uuid string) error {
	err := f.db.WithContext(ctx).Where("uuid = ?", uuid).Delete(&models.FieldSchedule{}).Error
	if err != nil {
		return errWrap.WrapError(errConstant.ErrSQLError)
	}
	return nil
}

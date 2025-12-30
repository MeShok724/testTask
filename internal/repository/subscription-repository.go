package repository

import (
	"subsribe-project/internal/dto"
	"subsribe-project/internal/model"

	"gorm.io/gorm"
)

type SubscriptionRepository struct {
	db *gorm.DB
}

func NewSubscriptionRepository(db *gorm.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(subscriptionRequest *dto.SubscriptionRequest) (*model.Subscription, error) {
	subscription := &model.Subscription{
		ServiceName: subscriptionRequest.ServiceName,
		Price:       subscriptionRequest.Price,
		UserId:      subscriptionRequest.UserID,
		StartDate:   subscriptionRequest.StartDate,
		EndDate:     subscriptionRequest.EndDate,
	}

	result := r.db.Create(subscription)
	if result.Error != nil {
		return nil, result.Error
	}

	return subscription, nil
}

func (r *SubscriptionRepository) GetByID(id uint) (*model.Subscription, error) {
	var subscription model.Subscription
	result := r.db.First(&subscription, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &subscription, nil
}

func (r *SubscriptionRepository) Delete(id uint) error {
	result := r.db.Delete(&model.Subscription{}, id)
	return result.Error
}

func (r *SubscriptionRepository) Update(id uint, subscriptionRequest *dto.SubscriptionRequest) (*model.Subscription, error) {
	var subscription model.Subscription
	result := r.db.First(&subscription, id)
	if result.Error != nil {
		return nil, result.Error
	}
	subscription.ServiceName = subscriptionRequest.ServiceName
	subscription.Price = subscriptionRequest.Price
	subscription.UserId = subscriptionRequest.UserID
	subscription.StartDate = subscriptionRequest.StartDate
	subscription.EndDate = subscriptionRequest.EndDate
	result = r.db.Save(&subscription)
	if result.Error != nil {
		return nil, result.Error
	}
	return &subscription, nil
}

func (r *SubscriptionRepository) GetAll() ([]model.Subscription, error) {
	var subscriptions []model.Subscription
	result := r.db.Find(&subscriptions)
	if result.Error != nil {
		return nil, result.Error
	}
	return subscriptions, nil
}
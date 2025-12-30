package handler

import (
	"subsribe-project/internal/dto"
	"subsribe-project/internal/model"
	"subsribe-project/internal/repository"
)

type SubscriptionHandler struct {
	repo *repository.SubscriptionRepository
}

func NewSubscriptionHandler(repo *repository.SubscriptionRepository) *SubscriptionHandler {
	return &SubscriptionHandler{repo: repo}
}

func (h *SubscriptionHandler) CreateSubscription(request *dto.SubscriptionRequest) (*model.Subscription, error) {
	return h.repo.Create(request)
}

func (h *SubscriptionHandler) GetSubscriptionByID(id uint) (*model.Subscription, error) {
	return h.repo.GetByID(id)
}

func (h *SubscriptionHandler) DeleteSubscription(id uint) error {
	return h.repo.Delete(id)
}

func (h *SubscriptionHandler) UpdateSubscription(id uint, request *dto.SubscriptionRequest) (*model.Subscription, error) {
	return h.repo.Update(id, request)
}

func (h *SubscriptionHandler) GetAllSubscriptions() ([]model.Subscription, error) {
	return h.repo.GetAll()
}	

func (h *SubscriptionHandler) GetTotalCost(totalCostRequest dto.TotalCostQuery) (int, error) {
	allSubscriptions, err := h.repo.GetAll()
	if err != nil {
		return 0, err
	}

	var totalCost int = 0

	for _, sub := range allSubscriptions {
		if totalCostRequest.UserID != "" && sub.UserId != totalCostRequest.UserID {
			continue
		}

		if totalCostRequest.ServiceName != "" && sub.ServiceName != totalCostRequest.ServiceName {
			continue
		}

		if sub.StartDate.After(totalCostRequest.EndDate) {
			continue
		}

		if sub.EndDate != nil && sub.EndDate.Before(totalCostRequest.StartDate) {
			continue
		}

		totalCost += sub.Price
	}

	return totalCost, nil
}
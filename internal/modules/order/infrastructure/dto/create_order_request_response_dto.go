package dto

type CreateOrderRequestDTO struct {
	ProductID int `json:"product_id" validate:"required,gt=0"`
	Quantity  int `json:"quantity"   validate:"required,gte=1,lte=1000"`
}

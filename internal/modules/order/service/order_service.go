package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"order-flow/internal/config/request"
	"order-flow/internal/config/response"
	"order-flow/internal/config/type_error"
	orderDTO "order-flow/internal/modules/order/infrastructure/dto"
	productDTO "order-flow/internal/modules/product/infrastructure/dto"
	userDTO "order-flow/internal/modules/user/infrastructure/dto"
	"slices"
)

type OrderRepository interface {
	GetHistory(context.Context, int) ([]orderDTO.Order, error)
	CreateOrder(context.Context, orderDTO.Order) (orderDTO.Order, error)
	CreateOrderItem(context.Context, orderDTO.OrderItem) (orderDTO.OrderItem, error)
	UpdateOrder(context.Context, orderDTO.Order) error
	GetListToFulfill(context.Context) ([]orderDTO.Order, error)
	WithInTx(context.Context, func(context.Context) error) error
	GetOrderItems(context.Context, string) ([]orderDTO.OrderItem, error)
	GetById(context.Context, string) (*orderDTO.Order, error)
}

type ProductRepository interface {
	GetById(context.Context, int) (productDTO.ProductWithInventory, error)
	DecreaseInventory(context.Context, int, int) (bool, error)
}

type IdempotencyRecordRepository interface {
	Update(context.Context, orderDTO.IdempotencyRecord) error
}

type OrderService struct {
	orderRepo       OrderRepository
	productRepo     ProductRepository
	idempotencyRepo IdempotencyRecordRepository
}

func NewOrderService(orderRepo OrderRepository, productRepo ProductRepository, idempotencyRepo IdempotencyRecordRepository) *OrderService {
	return &OrderService{orderRepo: orderRepo, productRepo: productRepo, idempotencyRepo: idempotencyRepo}
}

func (s *OrderService) GetHistory(ctx context.Context, r *http.Request) response.Response {
	u, _ := request.User(r)
	orders, err := s.orderRepo.GetHistory(ctx, u.ID)
	if err != nil {
		return response.PgErrResponse(type_error.PgErr(err), err)
	}

	return response.SuccessAPIResponse(
		"GET_HISTORY",
		[]response.Message{
			{Lang: "RU", Message: "История заказов успешно получена"},
			{Lang: "EN", Message: "History orders received successfully"},
		},
		orders,
	)
}

func (s *OrderService) CreateOrder(ctx context.Context, r *http.Request, data []orderDTO.CreateOrderRequestDTO) response.Response {
	user, _ := request.User(r)

	var resultOrder orderDTO.OrderWithItems
	var ErrInsufficientStock = errors.New("недостаточно товара")
	payload, err := json.Marshal(data)
	if err != nil {
		return response.ErrorResponse(
			"UNDEFIEND_ERROR",
			[]response.Message{
				{Lang: "RU", Message: "Неизвестная ошибка"},
				{Lang: "EN", Message: "Undefiend error"},
			},
			nil,
			err,
		)
	}
	sum := sha256.Sum256(payload)
	fingerprint := hex.EncodeToString(sum[:])
	key := r.Header.Get("Idempotency-key")

	err = s.orderRepo.WithInTx(ctx, func(ctx context.Context) error {
		order := orderDTO.Order{
			UserID:      user.ID,
			Status:      orderDTO.PENDING,
			TotalAmount: 0,
			Currency:    productDTO.KZTCurrency,
		}
		order, err := s.orderRepo.CreateOrder(ctx, order)
		if err != nil {
			return err
		}

		var orderItems []orderDTO.OrderItem
		for _, item := range data {
			product, err := s.productRepo.GetById(ctx, item.ProductID)
			if err != nil {
				return err
			}
			updated, err := s.productRepo.DecreaseInventory(ctx, product.ID, item.Quantity)
			if err != nil {
				return err
			}
			if !updated {
				return ErrInsufficientStock
			}
			orderItem := orderDTO.OrderItem{
				OrderId:   order.ID,
				ProductId: product.ID,
				Quantity:  item.Quantity,
				UnitPrice: product.Price,
			}

			orderItem, err = s.orderRepo.CreateOrderItem(ctx, orderItem)
			if err != nil {
				return err
			}
			orderItems = append(orderItems, orderItem)
			order.TotalAmount += item.Quantity * product.Price
		}

		if err := s.orderRepo.UpdateOrder(ctx, order); err != nil {
			return err
		}
		resultOrder.Order = order
		resultOrder.Items = orderItems
		resp := response.SuccessAPIResponse(
			"ORDER_CREATED",
			[]response.Message{
				{Lang: "RU", Message: "Заказ успешно создан"},
				{Lang: "RU", Message: "Order is successfully created"},
			},
			resultOrder,
		)

		respRow, err := json.Marshal(resp)
		if err != nil {
			return err
		}

		recordDTO := orderDTO.IdempotencyRecord{
			IdempotencyKey:     key,
			RequestFingerprint: fingerprint,
			UserID:             user.ID,
			ResponseBody:       respRow,
			Status:             orderDTO.COMPLETED,
		}
		err = s.idempotencyRepo.Update(ctx, recordDTO)
		if err != nil {
			return err
		}

		return nil
	})

	if errors.Is(err, ErrInsufficientStock) {
		return response.ErrorResponse(
			"INSUFFICIENT_STOCK",
			[]response.Message{
				{Lang: "RU", Message: "В магазине недостаточно товара"},
				{Lang: "EN", Message: "Insufficient stock"},
			},
			nil,
			nil,
		)
	}

	if err != nil {
		return response.PgErrResponse(type_error.PgErr(err), err)
	}

	return response.SuccessAPIResponse(
		"ORDER_CREATED",
		[]response.Message{
			{Lang: "RU", Message: "Заказ успешно создан"},
			{Lang: "RU", Message: "Order is successfully created"},
		},
		resultOrder,
	)
}

func (s *OrderService) RejectionOrder(ctx context.Context, r *http.Request, order_uuid string) response.Response {
	order, err := s.orderRepo.GetById(ctx, order_uuid)
	if err != nil {
		return response.PgErrResponse(type_error.PgErr(err), err)
	}

	u, _ := request.User(r)
	if !(order.UserID == u.ID || u.Role == userDTO.AdminRole || u.Role == userDTO.SellerRole) {
		return response.ErrorResponse(
			"PERMISSION_DENIED",
			[]response.Message{
				{Lang: "RU", Message: "Доступ запрещен"},
				{Lang: "EN", Message: "Permission denied"},
			},
			nil,
			nil,
		)
	}

	order.ID = order_uuid
	order.Status = orderDTO.REJECTED
	// This endpoint has no reason parameter; record the API cancellation explicitly.
	if order.RejectionReason == nil {
		reason := "Cancelled via API"
		order.RejectionReason = &reason
	}

	if err := s.orderRepo.UpdateOrder(ctx, *order); err != nil {
		return response.PgErrResponse(type_error.PgErr(err), err)
	}

	return response.SuccessAPIResponse(
		"ORDER_REJECTED",
		[]response.Message{
			{Lang: "RU", Message: "Заказ успешно отменен"},
			{Lang: "EN", Message: "Order is successfully rejected"},
		},
		nil,
	)
}

func (s *OrderService) GetListToFulfill(ctx context.Context) response.Response {
	orders, err := s.orderRepo.GetListToFulfill(ctx)
	if err != nil {
		return response.PgErrResponse(type_error.PgErr(err), err)
	}

	return response.SuccessAPIResponse(
		"ORDER_RECIVED",
		[]response.Message{
			{Lang: "RU", Message: "Заказы успешно получены"},
			{Lang: "EN", Message: "Orders are successfully recived"},
		},
		orders,
	)
}

func (s *OrderService) GetOrderItems(ctx context.Context, r *http.Request, order_uuid string) response.Response {
	order, err := s.orderRepo.GetById(ctx, order_uuid)
	if err != nil && type_error.PgErr(err) != type_error.NOT_FOUND {
		return response.PgErrResponse(type_error.PgErr(err), err)
	}
	if err != nil {
		return response.ErrorResponse(
			"ORDER_ITEMS_NOT_EXISTS",
			[]response.Message{
				{Lang: "RU", Message: "Заказ не найден"},
				{Lang: "EN", Message: "Order is not exists"},
			},
			nil,
			nil,
		)
	}

	u, _ := request.User(r)
	allowed := append([]userDTO.Role{}, userDTO.AdminRole, userDTO.SellerRole)
	if !slices.Contains(allowed, u.Role) {
		if u.ID != order.UserID {
			return response.ErrorResponse(
				"ORDER_ITEMS_NOT_EXISTS",
				[]response.Message{
					{Lang: "RU", Message: "Заказ не найден"},
					{Lang: "EN", Message: "Order is not exists"},
				},
				nil,
				nil,
			)
		}
	}

	order_items, err := s.orderRepo.GetOrderItems(ctx, order_uuid)
	if err != nil {
		return response.PgErrResponse(type_error.PgErr(err), err)
	}

	return response.SuccessAPIResponse(
		"ORDER_ITEMS_RECIVED",
		[]response.Message{
			{Lang: "RU", Message: "Заказы успешно получены"},
			{Lang: "EN", Message: "Orders are successfully recived"},
		},
		order_items,
	)
}

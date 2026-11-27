package order_v1

import (
	"context"
	"net/http"
	"order-flow/internal/config/request"
	"order-flow/internal/config/response"
	orderDTO "order-flow/internal/modules/order/infrastructure/dto"
	userDTO "order-flow/internal/modules/user/infrastructure/dto"
)

type OrderService interface {
	GetHistory(context.Context, *http.Request) response.Response
	CreateOrder(context.Context, *http.Request, []orderDTO.CreateOrderRequestDTO) response.Response
	RejectionOrder(context.Context, *http.Request, string) response.Response
	GetListToFulfill(context.Context) response.Response
	GetOrderItems(context.Context, *http.Request, string) response.Response
}

type OrderHandler struct {
	service OrderService
}

func NewOrderHandler(service OrderService) *OrderHandler {
	return &OrderHandler{service: service}
}

func (h *OrderHandler) Register(mux *http.ServeMux, AuthMiddleware, IdempotencyMiddleware func(http.Handler) http.Handler, PolicyMiddleware func(http.Handler, ...userDTO.Role) http.Handler) {
	mux.Handle("GET /order/history", AuthMiddleware(http.HandlerFunc(h.GetHistory)))
	mux.Handle("POST /order", AuthMiddleware(PolicyMiddleware(IdempotencyMiddleware(http.HandlerFunc(h.CreateOrder)), userDTO.ClientRole)))
	mux.Handle("DELETE /order/{order_uuid}/rejected", AuthMiddleware(http.HandlerFunc(h.RejectionOrder)))
	mux.Handle("GET /order/pending", AuthMiddleware(PolicyMiddleware(http.HandlerFunc(h.GetListToFulfill), userDTO.SellerRole)))
	mux.Handle("GET /order/{order_uuid}/detail", AuthMiddleware(http.HandlerFunc(h.GetOrderItems)))
}

// GetHistory godoc
// @Summary История заказов
// @Description Возвращает заказы текущего пользователя. Ошибки сервиса возвращаются с HTTP 200 и status=false.
// @Tags Order
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=[]dto.Order} "История заказов; при ошибке status=false"
// @Failure 401 {object} response.Response "Необходима авторизация"
// @Router /order/history [get]
func (h *OrderHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	resp := h.service.GetHistory(r.Context(), r)
	response.WriteJSON(w, 200, resp)
}

// CreateOrder godoc
// @Summary Создание заказа
// @Description Создаёт заказ со статусом PENDING и его позиции. Доступно CLIENT и ADMIN. Цена позиции берётся из товара. Ошибки сервиса возвращаются с HTTP 200 и status=false. Требуется заголовок Idempotency-Key: повторный запрос с тем же ключом не создаёт новый заказ.
// @Tags Order
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Idempotency-Key header string true "Ключ идемпотентности (UUID)" format(uuid)
// @Param request body []dto.CreateOrderRequestDTO true "Позиции заказа: ID товара и количество"
// @Success 200 {object} response.Response{data=dto.OrderWithItems} "Заказ с позициями; при ошибке status=false"
// @Failure 400 {object} response.Response "Некорректное тело запроса или отсутствует Idempotency-Key"
// @Failure 401 {object} response.Response "Необходима авторизация"
// @Failure 409 {object} response.Response "Запрос с этим ключом уже обрабатывается"
// @Failure 422 {object} response.Response "Недостаточно прав"
// @Router /order [post]
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	dto, err := request.Parse[[]orderDTO.CreateOrderRequestDTO](r)
	if err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	resp := h.service.CreateOrder(r.Context(), r, dto)
	response.WriteJSON(w, 200, resp)

}

// RejectionOrder godoc
// @Summary Отмена заказа
// @Description Устанавливает статус rejected. Доступно владельцу заказа, SELLER и ADMIN. Ошибки сервиса, включая отказ в доступе, возвращаются с HTTP 200 и status=false.
// @Tags Order
// @Produce json
// @Security BearerAuth
// @Param order_uuid path string true "UUID заказа" format(uuid)
// @Success 200 {object} response.Response "Результат отмены заказа; при ошибке status=false"
// @Failure 401 {object} response.Response "Необходима авторизация"
// @Router /order/{order_uuid}/rejected [delete]
func (h *OrderHandler) RejectionOrder(w http.ResponseWriter, r *http.Request) {
	order_uuid := r.PathValue("order_uuid")
	resp := h.service.RejectionOrder(r.Context(), r, order_uuid)
	response.WriteJSON(w, 200, resp)
}

// GetListToFulfill godoc
// @Summary Заказы к выполнению
// @Description Возвращает заказы со статусом PENDING в порядке даты создания. Доступно SELLER и ADMIN. Ошибки сервиса возвращаются с HTTP 200 и status=false.
// @Tags Order
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=[]dto.Order} "Заказы к выполнению; при ошибке status=false"
// @Failure 401 {object} response.Response "Необходима авторизация"
// @Failure 422 {object} response.Response "Недостаточно прав"
// @Router /order/pending [get]
func (h *OrderHandler) GetListToFulfill(w http.ResponseWriter, r *http.Request) {
	resp := h.service.GetListToFulfill(r.Context())
	response.WriteJSON(w, 200, resp)
}

// GetOrderItems godoc
// @Summary Позиции заказа
// @Description Возвращает позиции заказа. Доступно владельцу заказа, SELLER и ADMIN. Ошибки сервиса возвращаются с HTTP 200 и status=false.
// @Tags Order
// @Produce json
// @Security BearerAuth
// @Param order_uuid path string true "UUID заказа" format(uuid)
// @Success 200 {object} response.Response{data=[]dto.OrderItem} "Позиции заказа; при ошибке status=false"
// @Failure 401 {object} response.Response "Необходима авторизация"
// @Router /order/{order_uuid}/detail [get]
func (h *OrderHandler) GetOrderItems(w http.ResponseWriter, r *http.Request) {
	order_uuid := r.PathValue("order_uuid")
	resp := h.service.GetOrderItems(r.Context(), r, order_uuid)
	response.WriteJSON(w, 200, resp)
}

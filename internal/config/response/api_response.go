package response

import (
	"encoding/json"
	"net/http"
)

type Message struct {
	Lang    string `json:"lang"`
	Message string `json:"message"`
}

type Response struct {
	Status   bool      `json:"status"`
	Code     string    `json:"code"`
	Messages []Message `json:"messages"`
	Data     any       `json:"data,omitempty"`
	Errors   any       `json:"errors,omitempty"`
}

func SuccessAPIResponse(code string, messages []Message, data any) Response {
	return Response{
		Status:   true,
		Code:     code,
		Messages: messages,
		Data:     data,
	}
}

func ErrorResponse(code string, messages []Message, data any, errors any) Response {
	return Response{
		Status:   false,
		Code:     code,
		Messages: messages,
		Data:     data,
		Errors:   errors,
	}
}

func WriteJSON(w http.ResponseWriter, httpStatus int, resp Response) {
	w.Header().Set("Content-type", "application/json; charset=utf-8")
	w.WriteHeader(httpStatus)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func UndefiendError(w http.ResponseWriter, msg string) {
	messages := []Message{
		{Lang: "RU", Message: "Неизвестная ошибка"},
		{Lang: "EN", Message: "Undefiend error"},
	}
	WriteJSON(w, 400, Response{
		Code:     "UNDEFIEND_ERROR",
		Messages: messages,
		Data:     nil,
		Errors:   msg,
	})
}

func UnAuthResponse(w http.ResponseWriter) {
	WriteJSON(
		w,
		401,
		ErrorResponse(
			"UNAUTHORIZATION",
			[]Message{
				{Lang: "RU", Message: "Неавторизованный пользователь"},
				{Lang: "EN", Message: "Unauthorization user"},
			},
			nil,
			nil,
		),
	)
}

package responses

import "github.com/gofiber/fiber/v2"

type Meta struct {
	Code        int    `json:"code"`
	Status      string `json:"status"`
	Message     string `json:"message"`
	IsPaginated bool   `json:"is_paginated"`
}

type Response struct {
	Meta       Meta        `json:"meta"`
	Data       interface{} `json:"data,omitempty"`
	Pagination interface{} `json:"pagination,omitempty"`
}

const (
	StatusSuccess = "Success"
	StatusError   = "Error"
)

func SuccessResponse(c *fiber.Ctx, httpCode int, message string, data interface{}) error {
	return c.Status(httpCode).JSON(Response{
		Meta: Meta{
			Code:        httpCode,
			Status:      StatusSuccess,
			Message:     message,
			IsPaginated: false,
		},
		Data: data,
	})
}

func ErrorResponse(c *fiber.Ctx, httpCode int, message string, errDetail interface{}) error {
	return c.Status(httpCode).JSON(Response{
		Meta: Meta{
			Code:        httpCode,
			Status:      StatusError,
			Message:     message,
			IsPaginated: false,
		},
		Data: errDetail,
	})
}

func SuccessResponseWithPagination(c *fiber.Ctx, httpCode int, message string, data interface{}, pagination interface{}) error {
	return c.Status(httpCode).JSON(Response{
		Meta: Meta{
			Code:        httpCode,
			Status:      StatusSuccess,
			Message:     message,
			IsPaginated: true,
		},
		Data:       data,
		Pagination: pagination,
	})
}

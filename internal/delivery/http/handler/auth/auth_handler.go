package auth

import (
	"net/http"

	"BE-FINANCE/internal/delivery/http/responses"
	"BE-FINANCE/internal/domain"
	"BE-FINANCE/internal/infrastructure/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AuthHandler struct {
	authUC domain.AuthUsecase
}

func NewAuthHandler(auc domain.AuthUsecase) *AuthHandler {
	return &AuthHandler{authUC: auc}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req RegisterReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Format input tidak valid", nil)
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	input := domain.RegisterInput{
		FullName:    req.FullName,
		Username:    req.Username,
		Email:       req.Email,
		Password:    req.Password,
		CompanyName: req.CompanyName,
		Phone:       req.Phone,
		Address:     req.Address,
		Division:    req.Division,
		Department:  req.Department,
	}

	if err := h.authUC.Register(c.UserContext(), input); err != nil {
		if err == domain.ErrConflict {
			return responses.ErrorResponse(c, http.StatusConflict, "Email atau nama perusahaan sudah digunakan", nil)
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal melakukan registrasi", nil)
	}

	return responses.SuccessResponse(c, http.StatusCreated, "Registrasi berhasil", nil)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req LoginReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Format input tidak valid", nil)
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	token, err := h.authUC.Login(c.UserContext(), req.Email, req.Password)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Login gagal", "Email atau password salah")
	}

	return responses.SuccessResponse(c, http.StatusOK, "Login berhasil", LoginRes{Token: token})
}

func (h *AuthHandler) GetProfile(c *fiber.Ctx) error {
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok || userIDStr == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "User ID tidak ditemukan di dalam token")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Bad Request", "User ID bukan UUID yang valid")
	}

	user, company, cu, err := h.authUC.GetProfile(c.UserContext(), userID)
	if err != nil {
		if err == domain.ErrNotFound {
			return responses.ErrorResponse(c, http.StatusNotFound, "Not Found", "Data profil tidak ditemukan")
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data profil", nil)
	}

	res := ProfileRes{
		User:        user,
		CompanyName: company.Name,
		Role:        cu.Role,
		Status:      cu.Status,
	}

	return responses.SuccessResponse(c, http.StatusOK, "Berhasil mengambil data profil", res)
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	authUUID, ok := c.Locals("auth_uuid").(string)
	if !ok || authUUID == "" {
		return responses.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", "Auth UUID tidak valid")
	}

	if err := h.authUC.Logout(c.UserContext(), authUUID); err != nil {
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal logout", nil)
	}

	return responses.SuccessResponse(c, http.StatusOK, "Logout berhasil", nil)
}

func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	var req RefreshTokenReq
	if err := c.BodyParser(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, "Format input tidak valid", nil)
	}

	if err := helper.ValidateStruct(&req); err != nil {
		return responses.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
	}

	token, err := h.authUC.RefreshToken(c.UserContext(), req.Token)
	if err != nil {
		if err == domain.ErrUnauthorized {
			return responses.ErrorResponse(c, http.StatusUnauthorized, "Token tidak valid", nil)
		}
		return responses.ErrorResponse(c, http.StatusInternalServerError, "Gagal refresh token", nil)
	}

	return responses.SuccessResponse(c, http.StatusOK, "Refresh token berhasil", RefreshTokenRes{Token: token})
}

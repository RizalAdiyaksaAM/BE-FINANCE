package domain

import "errors"

var (
	ErrInternalServer  = errors.New("internal server error")
	ErrNotFound        = errors.New("data tidak ditemukan")
	ErrConflict        = errors.New("data sudah terdaftar")
	ErrInvalidAuth     = errors.New("email atau password salah")
	ErrInvalidEmail    = errors.New("email tidak terdaftar")
	ErrInvalidPassword = errors.New("password salah")
	ErrUnauthorized    = errors.New("tidak memiliki akses")
	ErrBadRequest      = errors.New("request tidak valid")
	ErrLocked          = errors.New("data terkunci")
)

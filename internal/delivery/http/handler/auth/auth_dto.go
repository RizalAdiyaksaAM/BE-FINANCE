package auth

type RegisterReq struct {
	FullName    string `json:"full_name" form:"full_name" validate:"required"`
	Username    string `json:"username" form:"username" validate:"required"`
	Email       string `json:"email" form:"email" validate:"required,email"`
	Password    string `json:"password" form:"password" validate:"required,min=6"`
	CompanyName string `json:"company_name" form:"company_name" validate:"required"`
	Phone       string `json:"phone" form:"phone"`
	Address     string `json:"address" form:"address"`
	Division    string `json:"division" form:"division"`
	Department  string `json:"department" form:"department"`
}

type LoginReq struct {
	Email    string `json:"email" form:"email" validate:"required,email"`
	Password string `json:"password" form:"password" validate:"required"`
}

type LoginRes struct {
	Token string `json:"token"`
}

type RefreshTokenReq struct {
	Token string `json:"token" validate:"required"`
}

type RefreshTokenRes struct {
	Token string `json:"token"`
}

type ProfileRes struct {
	User        interface{} `json:"user"`
	CompanyName string      `json:"company_name"`
	Role        string      `json:"role"`
	Status      string      `json:"status"`
}

package dto

type RegisterRequest struct {
	Nama     string `json:"nama" validate:"required,min=3,max=100"`
	Email    string `json:"email" validate:"required,email,max=150"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UpdateProfilRequest struct {
	Nama     string `json:"nama" validate:"omitempty,min=3,max=100"`
	Password string `json:"password" validate:"omitempty,min=8,max=72"`
}
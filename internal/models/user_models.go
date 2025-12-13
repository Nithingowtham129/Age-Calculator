package models

type RegisterUserRequest struct {
	Email	string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=5,max=30"`
	Name    string `json:"name" validate:"required,min=3"`
	Role    string `json:"role" validate:"required"`
	Dob     string `json:"dob" validate:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,min=5,max=30,email"`
	Password string `json:"password" validate:"required,min=3,max=30"`
}

type UpdateUserRequest struct {
	Id	uint64	`json:"id"`
	Name string `json:"name" validate:"required,alpha"`
	Dob  string `json:"dob" validate:"required"`
}

type UpdateUserByIdRequest struct {
	Id int64 `json:"id" validate:"required"`
	Name string `json:"Name" validate:"min=3,max=50,alpha"`
	Dob string `json:"dob" validate:"required"`
}

type AddressRequest struct {
	Line1      string `json:"line1" validate:"required,min=5"`
	Line2      string `json:"line2"`
	City       string `json:"city" validate:"required"`
	State      string `json:"state" validate:"required"`
	PostalCode string `json:"postal_code" validate:"required"`
	Country    string `json:"country" validate:"required"`
}

type UpdateProfileRequest struct {
	Name    string `json:"name" validate:"required,alpha"`
	Dob     string `json:"dob" validate:"required"`
	Address AddressRequest `json:"address" validate:"required"`
}

type GetAllUsersResponse struct {
	Id        uint64 `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Dob       string `json:"dob"`
}

type GetUserByEmailResponse struct{

	Id		int		`json:"id"`
 	Email	string `json:"email"`
	Password string `json:"password"`
	Name    string `json:"name"`
	Role    string `json:"role"`

}

type GetUserByIdResponse struct {
	Id		int		`json:"id"`
	Name	string	`json:"name"`
	Email	string	`json:"email"`
	Role	string	`json:"role"`
	Dob		string	`json:"dob"`
	Age		int64	`json:"age"`
}
package domain

type Note struct {
	Id    int    `json:"id"`
	UserId int `json:"user_id"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

type User struct{
	Id int `json:"id"`
	Email string `json:"email"`
	PasswordHash string `json:"-"`
}
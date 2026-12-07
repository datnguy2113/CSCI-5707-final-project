package user

type Service interface {
	getUserById(id int64) 
	getUserByName(name string)
	createUser(req CreateUserRequest) error
}
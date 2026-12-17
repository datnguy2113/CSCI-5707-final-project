package user

type User struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	IsAdmin  bool   `json:"is_admin"`
}

type UserBuilder struct {
	user User
}

func NewUserBuilder() *UserBuilder {
	return &UserBuilder{
		user: User{},
	}
}

func (builder *UserBuilder) Id(id int) *UserBuilder {
	builder.user.Id = id
	return builder
}

func (builder *UserBuilder) Name(name string) *UserBuilder {
	builder.user.Name = name
	return builder
}

func (builder *UserBuilder) Email(email string) *UserBuilder {
	builder.user.Email = email
	return builder
}

func (builder *UserBuilder) Password(password string) *UserBuilder {
	builder.user.Password = password
	return builder
}

func (builder *UserBuilder) IsAdmin(isAdmin bool) *UserBuilder {
	builder.user.IsAdmin = isAdmin
	return builder
}

func (builder *UserBuilder) Build() *User {
	return &builder.user
}

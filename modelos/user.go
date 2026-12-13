package modelos

import "time"

type User struct {
	Id        int
	Name      string
	Status    bool
	CreatedAt time.Time
}

func (u *User) AddUser(id int, name string, status bool, createdAt time.Time) {
	u.Id = id
	u.Name = name
	u.Status = status
	u.CreatedAt = createdAt
}

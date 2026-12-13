package users

import (
	"fmt"
	"time"

	"github.com/bmtreecoffe/godesde0/modelos"
)

func AltaUser() {
	u := new(modelos.User)
	u.AddUser(10, "Borre", true, time.Now())
	fmt.Println(u)
}

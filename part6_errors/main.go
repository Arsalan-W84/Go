package main

import (
	"errors"
	"fmt"
)

type user struct{
	name string
	email string
	age int
}
type UserError struct{
	Field string
	Message string
	Code string
}

func (e UserError) Error() string{
	return fmt.Sprintf("Field:%v \n Message:%v \n Code:%v\n " , 
		e.Field,
		e.Message,
		e.Code,
	)
}

func VerifyUser (u user) (bool , error) {
	if u.age < 18 {
        return false, UserError{
            Field:   "age",
            Message: "Age must be more than 18",
            Code:    "USER_AGE_INVALID",
        }

    }  
	if u.age > 80 {
        return false, UserError{
            Field:   "age",
            Message: "Age must be less than 80",
            Code:    "USER_AGE_INVALID",
        }

    } 
	if len(u.email) < 5 {
        return false, UserError{
            Field:   "email",
            Message: "Email is too short",
            Code:    "EMAIL_TOO_SHORT",
        }

    }
	if len(u.email) > 20 {
        return false, UserError{
            Field:   "email",
            Message: "Email is too long",
            Code:    "EMAIL_TOO_LONG",
        }
    }

    return true, nil
}
func divide(a , b float64) (float64,error) {
	if b==0 {
		return 0.0, errors.New("Cannot divide by zero")
	}
	return a/b ,nil
}

func main() {

}
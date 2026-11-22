package main

import (
	"errors"
	"testing"
)

func TestDivide(t *testing.T) {
	t.Run("Passing 2 float values" , func(t *testing.T) {
		got,_ := divide(14.2,8)
		want := 1.775

		if got != want {
			t.Errorf("got : %v \nwant:%v \n",got,want)
		}
	} ) 
	
	t.Run("Passing a float value and 0" , func(t *testing.T) {
		val,err:= divide(14.2,0)
		want := 0.0

		if val != want || err == nil {
			t.Errorf("got :\n %v,%v \nwant:\n%v \n" ,val,err,want)
		}
	} ) 
}

func checkError(t *testing.T, u user, field, message, code string) {
		t.Helper()

		valid, err := VerifyUser(u)

		if valid {
			t.Fatal("Expected user to be invalid, got valid")
		}

		if err == nil {
			t.Fatal("Expected an error, got nil")
		}

		var userErr UserError

		if !errors.As(err, &userErr) {
			t.Fatalf("Expected UserError, got %T", err)
		}

		if userErr.Field != field {
			t.Errorf("Expected field %q, got %q", field, userErr.Field)
		}

		if userErr.Message != message {
			t.Errorf("Expected message %q, got %q", message, userErr.Message)
		}

		if userErr.Code != code {
			t.Errorf("Expected code %q, got %q", code, userErr.Code)
		}
}

func TestVerifyUser(t *testing.T) {
	

	t.Run("user email length too long", func(t *testing.T) {
		u := user{age: 25, email: "abcdefghijklmnopqrstu"}
		checkError(t, u, "email", "Email is too long", "EMAIL_TOO_LONG")
	})

	t.Run("user email length too short", func(t *testing.T) {
		u := user{age: 25, email: "abcd"}
		checkError(t, u, "email", "Email is too short", "EMAIL_TOO_SHORT")
	})

	t.Run("user age less than 18", func(t *testing.T) {
		u := user{age: 17, email: "test@gmail.com"}
		checkError(t, u, "age", "Age must be more than 18", "USER_AGE_INVALID")
	})

	t.Run("user age greater than 80", func(t *testing.T) {
		u := user{age: 81, email: "test@gmail.com"}
		checkError(t, u, "age", "Age must be less than 80", "USER_AGE_INVALID")
	})

	t.Run("valid user", func(t *testing.T) {
		u := user{age: 25, email: "test@gmail.com"}

		valid, err := VerifyUser(u)

		if !valid {
			t.Error("Expected valid user, got invalid")
		}

		if err != nil {
			t.Errorf("Expected nil error, got %v", err)
		}
	})
}
package main

import (
	"errors"
	"fmt"

	"github.com/alekseyshavrak/errx"
)

func main() {
	fmt.Println("Error with wrap errx")
	customError()
	fmt.Println("------------")

	fmt.Println("Base error")
	baseError()
}

func baseError() {
	err := errors.New("some error")

	// Публичное сообщение которое можем показать клиенту
	fmt.Println(fmt.Sprintf("public message: %s", errx.PublicMessage(err)))
	fmt.Println(fmt.Sprintf("operation: %s", errx.Op(err)))

	// Приватное сообщение которое пишем в лог
	fmt.Println(fmt.Errorf("error: %w", err))
	return
}

func customError() {
	err := errx.Internal(errors.New("some error"),
		// Все опционально
		errx.WithOp("usecase.create-user"),
		errx.WithPublicMessage("Не удалось создать пользователя"),

		// Или по одному filed
		errx.WithField("name", "Alex"),
		errx.WithField("email", "alex@mosdev.pro"),
	)

	if errors.Is(err, errx.ErrInternal) {
		// Публичное сообщение которое можем показать клиенту
		fmt.Println(fmt.Sprintf("public message: %s", errx.PublicMessage(err)))
		fmt.Println(fmt.Sprintf("operation: %s", errx.Op(err)))

		// Приватное сообщение которое пишем в лог
		fmt.Println(fmt.Errorf("error: %w", err))
	}
}

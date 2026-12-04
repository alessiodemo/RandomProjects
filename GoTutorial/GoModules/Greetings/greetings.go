package greetings

import (
	"errors"
	"fmt"
	"math/rand"
)

//Function that handles errors
func Hello(name string) (string, error) {
	if name == "" {
		return "", errors.New("empty name")
	}
	//message := fmt.Sprintf("Hello, %v. Welcome!", name)
	message := fmt.Sprint(RandomFormat())
	return message, nil
}

// randomFormat returns one of a set of greeting messages. The returned
// message is selected at random.
func RandomFormat(name string) (string,error) {

	if name == "" {
		return "", errors.New("empty name")
	}
	// A slice of message formats.
	formats  := []string {
		"Hi, %v. Welcome!",
        "Great to see you, %v!",
        "Hail, %v! Well met!",
	}
	// Return a randomly selected message format by specifying
    // a random index for the slice of formats.
	format := formats[rand.Intn(len(formats))]

	return fmt.Sprintf(format, name), nil
}


func Hellos(names []string) (map[string]string, error) {
	messages := make(map[string]string)

	for _, name := range names {
		message, err := Hello(name)
		if err != nil {
			return nil, err
		}
		messages[name] = message
	}

	return messages, nil
}
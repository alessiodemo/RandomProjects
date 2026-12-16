package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

type Message struct {
	Name string
	Body string
	Time time.Time
}

type FamilyMember struct {
	Name    string
	Age     int
	Parents []string
}

func main() {
	message := Message{"Alice", "Hello", time.Date(2011, 1, 25, 23, 0, 0, 0, time.UTC)}
	b, err := json.Marshal(message)
	if err != nil {
		fmt.Println("error in Marshal process:", err)
		return
	}
	fmt.Println(string(b))
	fmt.Println("matches:", bytes.Equal(b, []byte(`{"Name":"Alice","Body":"Hello","Time":"2011-01-25T23:00:00Z"}`)))

	err = json.Unmarshal(b, &message)
	if err != nil {
		fmt.Println("error in Unmarshal process:", err)
	}

	var a any
	if r, ok := a.(float64); ok {
		fmt.Println("The circle area is:", r)
	}

	switch v := a.(type) {
	case int:
		fmt.Println("twice a is", v*2)
	case float64:
		fmt.Println("the reciprocal of a is", 1/v)
	case string:
		h := len(v) / 2
		fmt.Println("a swapped by halves is", v[h:]+v[:h])
	default:
		fmt.Println("a is not one of the expected types")
	}

	b = []byte(`{"Name":"Wednesday","Age":6,"Parents":["Gomez","Morticia"]}`)

	var f any
	err = json.Unmarshal(b, &f)
	if err != nil {
		fmt.Println("error in Unmarshal process:", err)
		return
	}

	values, ok := f.(map[string]any)
	if !ok {
		fmt.Println("unexpected JSON object")
		return
	}
	for k, v := range values {
		switch vv := v.(type) {
		case string:
			fmt.Println(k, "is string", vv)
		case float64:
			fmt.Println(k, "is float64", vv)
		case []any:
			fmt.Println(k, "is an array:")
			for i, u := range vv {
				fmt.Println(i, u)
			}
		default:
			fmt.Println(k, "is of a type I don't know how to handle")
		}
	}

	var familyMember FamilyMember
	err = json.Unmarshal(b, &familyMember)
	if err != nil {
		fmt.Println("error in Unmarshal process:", err)
		return
	}
	fmt.Printf("Family member: %+v\n", familyMember)
}

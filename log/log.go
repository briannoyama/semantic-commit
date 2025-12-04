package log

import "fmt"

func PanicOn(err error, msg string, v ...any) {
	if err != nil {
		panic(fmt.Sprintf(msg, v...))
	}
}

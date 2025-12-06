package log

import (
	"fmt"
	"io"
	"os"
)

func PanicOn(err error, msg string, v ...any) {
	if err != nil {
		panic(fmt.Sprintf(msg, v...))
	}
}

func WriteOrPanic(f *os.File, line string, v ...any) {
	_, err := io.WriteString(f, fmt.Sprintf(line, v...))
	PanicOn(err, "unable to write to change log file: %v", err)
}

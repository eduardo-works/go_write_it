package terminal

import (
	"fmt"
	"os"
	"strings"

	"github.com/k0kubun/pp/v3"
)

var Verbose bool

// Fatal prints an error message and terminates the application.
func Fatal(message string, args ...any) {
	Error(message, args...)
	os.Exit(1)
}

// Error prints an error message.
func Error(message string, args ...any) {
	Line("{Bold}{Red}  ✖ :{Reset} {CyanBright}"+message, args...)
}

// Warning prints a warning message.
func Warning(message string, args ...any) {
	Line("{Bold}{Yellow}  ▲ :{Reset} {YellowBright}"+message, args...)
}

// Success prints a success message.
func Success(message string, args ...any) {
	Line("{Bold}{Green}  ✔ :{Reset} {GreenBright}"+message, args...)
}

// Info prints an informational message.
func Info(message string, args ...any) {
	if !Verbose {
		return
	}

	Line("{Bold}{Cyan}  ℹ :{Reset} {BlackBright}"+message, args...)
}

// Debug prints a diagnostic message.
func Debug(message string, args ...any) {
	if !Verbose {
		return
	}

	Line("{Bold}{Magenta}  ◆ :{Reset} "+message, args...)
}

// Note prints a supplementary message.
func Note(message string, args ...any) {
	Line("{Bold}{BlackBright}  ● NOTE:{Reset} {BlackBright}"+message, args...)
}

// Blank prints an empty line.
func Blank() {
	fmt.Println()
}

// Separator prints a horizontal separator surrounded by empty lines.
func Separator() {
	Blank()
	Line("{GrayDark}--------------------")
	Blank()
}

// Line prints a formatted message followed by a newline.
func Line(message string, args ...any) {
	if len(args) > 0 {
		message = fmt.Sprintf(message, normalizeArgs(args)...)
	}

	fmt.Println(replace(message) + Reset)
}

// Dump prints a formatted representation of the given values.
func Dump(values ...any) {
	for _, value := range values {
		fmt.Println(pp.Sprint(value))
	}
}

// normalizeArgs converts error arguments into their message strings.
func normalizeArgs(args []any) []any {
	values := make([]any, len(args))

	for i, arg := range args {
		if err, ok := arg.(error); ok {
			values[i] = err.Error()
			continue
		}

		values[i] = arg
	}

	return values
}

func replace(message string) string {
	for name, code := range colors {
		message = strings.ReplaceAll(message, "{"+name+"}", code)
	}

	return message
}

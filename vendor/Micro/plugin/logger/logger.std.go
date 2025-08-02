package logger

import (
	"fmt"
	"os"
	"strings"

	"Micro/plugin/header"

	"github.com/codegangsta/cli"
	"github.com/fatih/color"
	"github.com/sirupsen/logrus"
)

// std represents the logger which outputs to the stdout.
var std = logrus.New()

// formatter formats the output format.
type formatter struct {
	isStdout    bool
	serviceName string
}

// Format the input log.
func (f *formatter) Format(e *logrus.Entry) ([]byte, error) {
	// Implode the data to string with `k=v` format.
	dataString := ""
	if len(e.Data) != 0 {
		for k, v := range e.Data {
			dataString += fmt.Sprintf("%s=%+v ", k, v)
		}
		// Trim the trailing whitespace.
		dataString = dataString[0 : len(dataString)-1]
	}
	// Get service name.
	name := f.serviceName
	// Level like: DEBUG, INFO, WARN, ERROR, FATAL.
	level := strings.ToUpper(e.Level.String())
	// Get the time with YYYY-mm-dd H:i:s format.
	time := e.Time.Format("2006-01-02 15:04:05")
	// Get the message.
	msg := e.Message

	// Set the color of the level with STDOUT.
	stdLevel := ""
	switch level {
	case "DEBUG":
		stdLevel = color.New(color.FgWhite).Sprint(level)
	case "INFO":
		stdLevel = color.New(color.FgCyan).Sprint(" " + level)
	case "WARN":
		stdLevel = color.New(color.FgYellow).Sprint(" " + level)
	case "ERROR":
		stdLevel = color.New(color.FgRed).Sprint(level)
	case "FATAL":
		stdLevel = color.New(color.FgHiRed).Sprint(level)
	}

	body := fmt.Sprintf("[%s] %5s %s %s %s", name, stdLevel, time, header.REQUEST_ID, msg)
	data := fmt.Sprintf(" (%s)", dataString)

	// Hide the data if there's no data.
	if len(e.Data) == 0 {
		data = ""
	}

	// Mix the body and the data.
	output := fmt.Sprintf("%s%s\n", body, data)

	return []byte(output), nil
}

// Init initializes the global logger.
func Init(c *cli.Context) {
	var stdFmt logrus.Formatter

	// Create the formatter for stdout output.
	stdFmt = &formatter{
		isStdout:    false,
		serviceName: strings.ToUpper(c.String("name")),
	}

	// Std logger.
	std.Out = os.Stdout
	std.Formatter = stdFmt

	switch strings.ToUpper(c.String("log-level")) {
	case "FATAL":
		std.Level = logrus.FatalLevel
	case "ERROR":
		std.Level = logrus.ErrorLevel
	case "WARN":
		std.Level = logrus.WarnLevel
	case "INFO":
		std.Level = logrus.InfoLevel
	case "DEBUG":
		std.Level = logrus.DebugLevel
	default:
		std.Level = logrus.WarnLevel
	}

	/* // File logger, create the log file when the file doesn't exist.
	var log = c.String("log")
	if _, err := os.Stat(log); os.IsNotExist(err) {
		_, err := os.Create(log)
		if err != nil {
			panic(err)
		}
	}
	// Open the log file so we can write the text to it.
	f, err := os.OpenFile(log, os.O_APPEND|os.O_WRONLY, 0666)
	if err != nil {
		panic(err)
	}
	file.Out = f
	file.Formatter = fileFmt
	switch strings.ToUpper(c.String("log-level")) {
	case "FATAL":
		file.Level = logrus.FatalLevel
	case "ERROR":
		file.Level = logrus.ErrorLevel
	case "WARN":
		file.Level = logrus.WarnLevel
	case "INFO":
		file.Level = logrus.InfoLevel
	case "DEBUG":
		file.Level = logrus.DebugLevel
	default:
		file.Level = logrus.WarnLevel
	} */
}

func Debug(msg interface{}) {
	message("Debug", msg)
}
func Info(msg interface{}) {
	message("Info", msg)
}
func Warn(msg interface{}) {
	message("Warn", msg)
}
func Error(msg interface{}) {
	message("Error", msg)
}
func Fatal(msg interface{}) {
	message("Fatal", msg)
}

func Debugf(msg string, fds logrus.Fields) {
	fields("Debug", msg, fds)
}
func Infof(msg string, fds logrus.Fields) {
	fields("Info", msg, fds)
}
func Warnf(msg string, fds logrus.Fields) {
	fields("Warn", msg, fds)
}
func Errorf(msg string, fds logrus.Fields) {
	fields("Error", msg, fds)
}
func Fatalf(msg string, fds logrus.Fields) {
	fields("Fatal", msg, fds)
}

func fields(lvl string, msg string, fds logrus.Fields) {
	s := std.WithFields(fds)

	switch lvl {
	case "Debug":
		s.Debug(msg)
	case "Info":
		s.Info(msg)
	case "Warn":
		s.Warn(msg)
	case "Error":
		s.Error(msg)
	case "Fatal":
		s.Fatal(msg)
	}
}

func message(lvl string, msg interface{}) {
	switch lvl {
	case "Debug":
		std.Debug(msg)
	case "Info":
		std.Info(msg)
	case "Warn":
		std.Warn(msg)
	case "Error":
		std.Error(msg)
	case "Fatal":
		std.Fatal(msg)
	}
}

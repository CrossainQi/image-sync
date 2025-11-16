package logging

import (
    "io"
    "log"
    "os"
)

type Level int

const (
    Info Level = iota
    Warn
    Error
)

type Logger struct {
    level Level
    l     *log.Logger
}

func New(levelStr string, filePath string) (*Logger, error) {
    lvl := Info
    if levelStr == "warn" {
        lvl = Warn
    }
    if levelStr == "error" {
        lvl = Error
    }
    var w io.Writer = os.Stdout
    if filePath != "" {
        f, err := os.OpenFile(filePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
        if err != nil {
            return nil, err
        }
        w = io.MultiWriter(os.Stdout, f)
    }
    return &Logger{level: lvl, l: log.New(w, "", log.LstdFlags)}, nil
}

func (lg *Logger) Info(msg string) {
    if lg.level <= Info {
        lg.l.Printf("INFO %s", msg)
    }
}

func (lg *Logger) Warn(msg string) {
    if lg.level <= Warn {
        lg.l.Printf("WARN %s", msg)
    }
}

func (lg *Logger) Error(msg string) {
    if lg.level <= Error {
        lg.l.Printf("ERROR %s", msg)
    }
}
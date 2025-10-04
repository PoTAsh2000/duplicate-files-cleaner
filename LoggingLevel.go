package main

type LoggingLevel string

const (
	Info    string = "\033[32m[INFO]\033[97m"
	Error   string = "\033[31m[ERROR]\033[97m"
	Warning string = "\033[33m[WARNING]\033[97m"
)

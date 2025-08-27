package utils

import (
	"strconv"
	"strings"
)

type StringUtils interface {
	TextBetweenDelimiters(text, startDelimiter, endDelimiter string) string
	TextAfterDelimiter(text, delimiter string) string
	ExpectsFloat(text string, defaultValue float32) float32
	ExpectsInt(text string, defaultValue int) int
}

type StringUtilsImpl struct{}

func (s *StringUtilsImpl) TextBetweenDelimiters(text, startDelimiter, endDelimiter string) string {
	start := strings.Index(text, startDelimiter)
	if start == -1 {
		return ""
	}
	start += len(startDelimiter)
	end := strings.Index(text[start:], endDelimiter)
	if end == -1 {
		return ""
	}
	return text[start : start+end]
}

func (s *StringUtilsImpl) TextAfterDelimiter(text, delimiter string) string {
	index := strings.Index(text, delimiter)
	if index == -1 {
		return ""
	}
	return text[index+len(delimiter):]
}

func (s *StringUtilsImpl) ExpectsFloat(text string, defaultValue float32) float32 {
	value, err := strconv.ParseFloat(text, 32)
	if err != nil {
		return defaultValue
	}
	return float32(value)
}

func (s *StringUtilsImpl) ExpectsInt(text string, defaultValue int) int {
	value, err := strconv.Atoi(text)
	if err != nil {
		return defaultValue
	}
	return value
}

var String StringUtils = &StringUtilsImpl{}

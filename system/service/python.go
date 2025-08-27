package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

func Lemmatize(text string) (string, error) {
	// Safely JSON-encode the argument so embedded quotes / newlines are escaped.
	arg, err := json.Marshal(text)
	if err != nil {
		return "", fmt.Errorf("marshal argument: %w", err)
	}

	pythonSnippet := fmt.Sprintf("from lemmatizer import lemmatize_to_text; import sys; argument=%s; print(lemmatize_to_text(argument))", arg)

	cmd := exec.Command("python3", "-c", pythonSnippet)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		// Include any stderr/stdout content to aid debugging.
		return "nil", fmt.Errorf("python run error: %w | output: %s", err, out.String())
	}

	raw := strings.TrimSpace(out.String())
	if raw == "" {
		return "", errors.New("lemmatizer produced empty output (ensure lemmatize_text prints a string)")
	}

	return raw, nil
}

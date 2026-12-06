package file

import (
	"bufio"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"strings"
)

// ReadKVFile read a KV formatted file into a map of strings.
// return the parsed KV as a map of strings, or error if something went wrong when handling the file.
// will return error os.ErrNotExist if the file in the given path doesn't exist
func ReadKVFile(path string) (map[string]string, error) {
	slog.Debug("Reading KV File", slog.String("Path", path))

	err := validateFileExist(path)
	if err != nil {
		return nil, err
	}

	fileRead, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	data := make(map[string]string)
	scanner := bufio.NewScanner(fileRead)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		slog.Debug("Reading line", slog.String("line", line))

		parsedKey, parsedValue, isValid := strings.Cut(line, "=")
		slog.Debug("Parsed result", slog.String("key", parsedKey), slog.String("value", parsedValue), slog.Bool("isValid", isValid))

		if isValid {
			data[strings.TrimSpace(parsedKey)] = strings.TrimSpace(parsedValue)

			slog.Debug("Current data", slog.Any("data", data))
		}
	}

	return data, nil
}

// WriteKVFile write key=value into strings with proper formatting and sorted keys
// can only return error if the writes somehow fails
func WriteKVFile(path string, data map[string]string) error {
	slog.Debug("Writing KV File", slog.String("Path", path), slog.Any("data", data))

	// Sort keys for deterministic file output
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	for _, k := range keys {
		_, err := fmt.Fprintf(&sb, "%s=%s\n", k, data[k])
		if err != nil {
			slog.Warn("Error writing KV File", slog.String("error", err.Error()))

			continue
		}
	}

	return os.WriteFile(path, []byte(sb.String()), 0644)
}

func validateFileExist(path string) error {
	info, err := os.Stat(path)

	if errors.Is(err, os.ErrNotExist) {
		return err
	}

	if info.IsDir() {
		return os.ErrNotExist
	}

	return nil
}

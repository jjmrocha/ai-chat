package chat

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jjmrocha/ai-chat/internal/format"
	"github.com/jjmrocha/go-algo/fn"
)

const (
	maxToolArgLen    = 200
	maxToolResultLen = 400
)

func formatToolCall(name string, args map[string]any) string {
	argNames := slices.Sorted(maps.Keys(args))

	parts := fn.Map(argNames, func(argName string) string {
		return formatToolArg(argName, args[argName])
	})

	return name + "(" + strings.Join(parts, ", ") + ")"
}

func formatToolArg(name string, value any) string {
	return name + "=" + formatValue(value)
}

func formatValue(value any) string {
	switch v := value.(type) {
	case string:
		if len(v) > maxToolArgLen {
			return formatBytes(len(v))
		}

		return strconv.Quote(v)
	case map[string]any:
		return encodeOrShape(v, "{"+plural(len(v), "key")+"}")
	case []any:
		return encodeOrShape(v, "["+strconv.Itoa(len(v))+"]")
	default:
		return encodeOrShape(v, "<?>")
	}
}

func encodeOrShape(value any, shape string) string {
	var out strings.Builder
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return shape
	}

	encoded := strings.TrimSuffix(out.String(), "\n")
	if len(encoded) > maxToolArgLen {
		return shape
	}

	return encoded
}

func formatToolResult(result string, err error, elapsed time.Duration) string {
	line := toolOutcome(result, err)
	if elapsed > 0 {
		line += " · " + format.Duration(elapsed)
	}

	return line
}

func toolOutcome(result string, err error) string {
	switch {
	case err != nil:
		return "✗ " + truncate(firstLine(err.Error()), maxToolResultLen)
	case result != "":
		return formatOutput(result)
	default:
		return "(empty)"
	}
}

func formatOutput(result string) string {
	if len(result) > maxToolResultLen || strings.ContainsFunc(result, isControl) {
		return formatBytes(len(result))
	}

	return result
}

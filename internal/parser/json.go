package parser

import "encoding/json"

func decodeJSONLine(line string, target any) error {
	return json.Unmarshal([]byte(line), target)
}

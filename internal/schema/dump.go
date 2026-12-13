package schema

import (
	"encoding/json"
	"fmt"
)

// A number where legacy generators require a column list stops them
// before they can emit positional models from a reordered dump.
const versionKey = "$tram"
const versionJSON = "2"

func Encode(tables map[string][]Column) ([]byte, error) {
	dump := make(map[string]any, len(tables)+1)
	if len(tables) > 0 {
		dump[versionKey] = json.RawMessage(versionJSON)
	}
	for name, columns := range tables {
		if name == versionKey {
			return nil, fmt.Errorf("table %q conflicts with the schema version", name)
		}
		dump[name] = columns
	}
	return json.MarshalIndent(dump, "", "  ")
}

// RawTables also reads the original table map and the empty starter {}.
func RawTables(data []byte) (map[string]json.RawMessage, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, fmt.Errorf("expected a schema object")
	}
	if version, ok := raw[versionKey]; ok {
		if string(version) != versionJSON {
			return nil, fmt.Errorf("unsupported schema version, use the Tram version pinned by this app")
		}
		delete(raw, versionKey)
	}
	return raw, nil
}

func Decode(data []byte) (map[string][]Column, error) {
	raw, err := RawTables(data)
	if err != nil {
		return nil, err
	}
	tables := make(map[string][]Column, len(raw))
	for name, data := range raw {
		var columns []Column
		if err := json.Unmarshal(data, &columns); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		tables[name] = columns
	}
	return tables, nil
}

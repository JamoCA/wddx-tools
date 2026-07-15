package export

import (
	"fmt"

	"wddx-tools/internal/wddx"
)

// JS wraps the JSON rendering in a variable assignment.
func JS(v wddx.Value, varName string, o JSONOptions) ([]byte, error) {
	if varName == "" {
		varName = "data"
	}
	j, err := JSON(v, o)
	if err != nil {
		return nil, err
	}
	return []byte(fmt.Sprintf("var %s = %s;\n", varName, j)), nil
}

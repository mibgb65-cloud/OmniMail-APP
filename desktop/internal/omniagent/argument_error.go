package omniagent

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
)

// 校验失败后只解释目录内的字段和约束。验证器原始错误可能包含参数值。
func schemaArgumentError(declaration *jsonschema.Schema, args map[string]any) error {
	if declaration == nil {
		return errArguments
	}
	for _, name := range declaration.Required {
		if _, exists := args[name]; !exists {
			return fmt.Errorf("缺少必填参数 %s。", name)
		}
	}
	names := slices.Sorted(maps.Keys(declaration.Properties))
	for name := range args {
		if declaration.Properties[name] == nil {
			return fmt.Errorf("包含未声明字段。可用参数为 %s。", strings.Join(names, ", "))
		}
	}
	for _, name := range names {
		value, exists := args[name]
		if !exists {
			continue
		}
		property := declaration.Properties[name]
		resolved, err := property.Resolve(nil)
		if err != nil || resolved.Validate(value) == nil {
			continue
		}
		raw, _ := json.Marshal(property)
		var fields map[string]json.RawMessage
		_ = json.Unmarshal(raw, &fields)
		var rules []string
		for _, key := range []string{"type", "enum", "minimum", "maximum", "minLength", "maxLength", "minItems", "maxItems"} {
			if fields[key] != nil {
				rules = append(rules, key+"="+string(fields[key]))
			}
		}
		return fmt.Errorf("参数 %s 不符合要求（%s）。", name, strings.Join(rules, ", "))
	}
	return errArguments
}

package scenario

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

func LoadAssertionFile(path string) (Assertion, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Assertion{}, err
	}
	if err := validate.BodySize(len(raw)); err != nil {
		return Assertion{}, err
	}
	var a Assertion
	if err := json.Unmarshal(raw, &a); err != nil {
		return Assertion{}, fmt.Errorf("parse assertion json: %w", err)
	}
	a.Normalize()
	if err := a.Validate(); err != nil {
		return Assertion{}, err
	}
	return a, nil
}

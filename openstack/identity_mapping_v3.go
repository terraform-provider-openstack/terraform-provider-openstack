package openstack

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"

	"github.com/gophercloud/gophercloud/v2/openstack/identity/v3/federation"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// decodeIdentityMappingV3Rules strictly decodes federation mapping rules:
// unknown fields and trailing data are rejected, so typos fail at plan time
// instead of being silently dropped.
func decodeIdentityMappingV3Rules(raw string) ([]federation.MappingRule, error) {
	var rules []federation.MappingRule

	dec := json.NewDecoder(bytes.NewReader([]byte(raw)))
	dec.DisallowUnknownFields()

	if err := dec.Decode(&rules); err != nil {
		return nil, err
	}

	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("unexpected data after the rules array")
	}

	return rules, nil
}

func validateIdentityMappingV3Rules(v any, k string) ([]string, []error) {
	rules, err := decodeIdentityMappingV3Rules(v.(string))
	if err != nil {
		return nil, []error{fmt.Errorf("%q must be a JSON array of federation mapping rules: %w", k, err)}
	}

	if rules == nil {
		return nil, []error{fmt.Errorf("%q must be a JSON array of federation mapping rules, not null", k)}
	}

	return nil, nil
}

// suppressIdentityMappingV3RulesDiff compares rules semantically.
// structure.SuppressJsonDiff only handles JSON objects, not arrays.
func suppressIdentityMappingV3RulesDiff(_, o, n string, _ *schema.ResourceData) bool {
	var oldRules, newRules any

	if json.Unmarshal([]byte(o), &oldRules) != nil || json.Unmarshal([]byte(n), &newRules) != nil {
		return false
	}

	return reflect.DeepEqual(oldRules, newRules)
}

func expandIdentityMappingV3Rules(raw string) ([]federation.MappingRule, error) {
	rules, err := decodeIdentityMappingV3Rules(raw)
	if err != nil {
		return nil, fmt.Errorf("unable to parse federation mapping rules: %w", err)
	}

	return rules, nil
}

func flattenIdentityMappingV3Rules(rules []federation.MappingRule) (string, error) {
	raw, err := json.Marshal(rules)
	if err != nil {
		return "", fmt.Errorf("unable to serialize federation mapping rules: %w", err)
	}

	return string(raw), nil
}

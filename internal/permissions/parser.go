package permissions

import (
	"fmt"
	"net/url"
	"strings"
)

// PermissionExplanation is the result of parsing a scope string.
type PermissionExplanation struct {
	Scope                 string                  `json:"scope"`
	Resource              string                  `json:"resource"`
	ResourceDescription   string                  `json:"resourceDescription"`
	Parameters            map[string]ParamDetail  `json:"parameters"`
	Summary               string                  `json:"summary"`
	RiskLevel             string                  `json:"riskLevel"`
	RiskExplanation       string                  `json:"riskExplanation"`
}

// ParamDetail describes a parameter in a permission scope.
type ParamDetail struct {
	Value       string   `json:"value"`
	Values      []string `json:"values,omitempty"`
	Description string   `json:"description"`
	IsWildcard  bool     `json:"isWildcard"`
}

// ExplainScope parses a permission scope string and returns a human-readable explanation.
func ExplainScope(scope string) (*PermissionExplanation, error) {
	parts := strings.SplitN(scope, "?", 2)
	resourcePart := parts[0]
	params := map[string][]string{}

	if len(parts) > 1 {
		vals, err := url.ParseQuery(parts[1])
		if err != nil {
			return nil, fmt.Errorf("invalid scope parameters: %w", err)
		}
		for k, v := range vals {
			params[k] = v
		}
	}

	// Split resource:positional
	segments := strings.SplitN(resourcePart, ":", 2)
	resource := segments[0]
	positional := ""
	if len(segments) > 1 {
		positional = segments[1]
	}

	switch resource {
	case "repo":
		return explainRepo(positional, params)
	case "rpc":
		return explainRPC(positional, params)
	case "blob":
		return explainBlob(positional, params)
	case "identity":
		return explainIdentity(positional, params)
	case "account":
		return explainAccount(positional, params)
	case "include":
		return explainInclude(positional, params)
	default:
		return nil, fmt.Errorf("unknown resource type: %s", resource)
	}
}

func explainRepo(positional string, params map[string][]string) (*PermissionExplanation, error) {
	result := &PermissionExplanation{
		Scope:               "repo:" + positional,
		Resource:            "repo",
		ResourceDescription: "Write access to records in the account's public repository",
		Parameters:          map[string]ParamDetail{},
	}

	collection := positional
	if collection == "" {
		if v, ok := params["collection"]; ok {
			collection = v[0]
		}
	}

	if collection == "*" {
		result.Parameters["collection"] = ParamDetail{
			Value:       "*",
			Description: "All record types (wildcard)",
			IsWildcard:  true,
		}
		result.Summary = "Full write access to all records in the repository"
		result.RiskLevel = "high"
		result.RiskExplanation = "Can create, update, and delete any record type — equivalent to full repository control"
	} else if collection != "" {
		result.Parameters["collection"] = ParamDetail{
			Value:       collection,
			Description: "The record type (NSID) this permission applies to",
			IsWildcard:  false,
		}
		if actions, ok := params["action"]; ok {
			result.Parameters["action"] = ParamDetail{
				Values:      actions,
				Description: "Operations allowed on these records",
				IsWildcard:  false,
			}
			result.Summary = fmt.Sprintf("%s records in the user's repository", formatActions(actions, collection))
			result.RiskLevel = riskForActions(actions)
			result.RiskExplanation = riskExplanationForActions(actions, collection)
		} else {
			result.Summary = fmt.Sprintf("Full access to %s records (create, update, delete)", collection)
			result.RiskLevel = "medium"
			result.RiskExplanation = fmt.Sprintf("Can create, update, and delete %s records", collection)
		}
	}

	return result, nil
}

func explainRPC(positional string, params map[string][]string) (*PermissionExplanation, error) {
	result := &PermissionExplanation{
		Scope:               "rpc",
		Resource:            "rpc",
		ResourceDescription: "Authenticated API calls to remote services",
		Parameters:          map[string]ParamDetail{},
	}

	if positional != "" {
		result.Parameters["lxm"] = ParamDetail{
			Value:       positional,
			Description: "The API endpoint (NSID) this permission applies to",
			IsWildcard:  positional == "*",
		}
	} else if v, ok := params["lxm"]; ok {
		result.Parameters["lxm"] = ParamDetail{
			Values:      v,
			Description: "API endpoints (NSIDs) this permission applies to",
			IsWildcard:  len(v) == 1 && v[0] == "*",
		}
	}

	if v, ok := params["aud"]; ok {
		result.Parameters["aud"] = ParamDetail{
			Value:       v[0],
			Description: "The audience (service DID) for these API calls",
			IsWildcard:  v[0] == "*",
		}
	}

	if lxm, ok := result.Parameters["lxm"]; ok {
		if lxm.IsWildcard {
			result.Summary = "Call any API endpoint on the specified service"
			result.RiskLevel = "high"
		} else {
			result.Summary = fmt.Sprintf("Call %s on the specified service", lxm.Value)
			result.RiskLevel = "low"
		}
	}

	return result, nil
}

func explainBlob(positional string, params map[string][]string) (*PermissionExplanation, error) {
	result := &PermissionExplanation{
		Scope:               "blob",
		Resource:            "blob",
		ResourceDescription: "Upload media files (blobs) to the PDS",
		Parameters:          map[string]ParamDetail{},
	}

	accept := positional
	if accept == "" {
		if v, ok := params["accept"]; ok {
			accept = v[0]
			result.Parameters["accept"] = ParamDetail{
				Values:      v,
				Description: "MIME types allowed for upload",
				IsWildcard:  len(v) == 1 && (v[0] == "*/*" || v[0] == "*"),
			}
		}
	} else {
		result.Parameters["accept"] = ParamDetail{
			Value:       accept,
			Description: "MIME type or glob pattern allowed for upload",
			IsWildcard:  accept == "*/*" || accept == "*",
		}
	}

	if accept == "*/*" || accept == "*" {
		result.Summary = "Upload any type of media file"
		result.RiskLevel = "medium"
		result.RiskExplanation = "Can upload any file type, which could include executable or malicious content"
	} else {
		result.Summary = fmt.Sprintf("Upload %s files", accept)
		result.RiskLevel = "low"
	}

	return result, nil
}

func explainIdentity(positional string, params map[string][]string) (*PermissionExplanation, error) {
	result := &PermissionExplanation{
		Scope:               "identity:" + positional,
		Resource:            "identity",
		ResourceDescription: "Control over the account's DID document and handle",
		Parameters:          map[string]ParamDetail{},
	}

	attr := positional
	if attr == "" {
		if v, ok := params["attr"]; ok {
			attr = v[0]
		}
	}

	result.Parameters["attr"] = ParamDetail{
		Value:       attr,
		Description: identityAttrDescription(attr),
		IsWildcard:  attr == "*",
	}

	if attr == "*" {
		result.Summary = "Full control over DID document and handle"
		result.RiskLevel = "critical"
		result.RiskExplanation = "Can change the account's DID document and handle — effectively full identity control"
	} else if attr == "handle" {
		result.Summary = "Update the account's handle"
		result.RiskLevel = "high"
		result.RiskExplanation = "Can change the handle, which affects how the account is identified"
	}

	return result, nil
}

func explainAccount(positional string, params map[string][]string) (*PermissionExplanation, error) {
	result := &PermissionExplanation{
		Scope:               "account:" + positional,
		Resource:            "account",
		ResourceDescription: "Control of PDS account hosting details",
		Parameters:          map[string]ParamDetail{},
	}

	attr := positional
	if attr == "" {
		if v, ok := params["attr"]; ok {
			attr = v[0]
		}
	}

	result.Parameters["attr"] = ParamDetail{
		Value:       attr,
		Description: accountAttrDescription(attr),
		IsWildcard:  false,
	}

	if action, ok := params["action"]; ok {
		result.Parameters["action"] = ParamDetail{
			Value:       action[0],
			Description: "Degree of control: 'read' or 'manage'",
			IsWildcard:  false,
		}
	}

	switch attr {
	case "email":
		result.Summary = "Read account email address"
		result.RiskLevel = "low"
	case "repo":
		if len(params["action"]) > 0 && params["action"][0] == "manage" {
			result.Summary = "Import entire repository (account migration)"
			result.RiskLevel = "critical"
			result.RiskExplanation = "Can overwrite the entire repository — used for account migration but extremely dangerous"
		} else {
			result.Summary = "Read repository metadata"
			result.RiskLevel = "low"
		}
	}

	return result, nil
}

func explainInclude(positional string, params map[string][]string) (*PermissionExplanation, error) {
	result := &PermissionExplanation{
		Scope:               "include:" + positional,
		Resource:            "include",
		ResourceDescription: "Reference a permission set (bundle of permissions)",
		Parameters:          map[string]ParamDetail{},
	}

	result.Parameters["nsid"] = ParamDetail{
		Value:       positional,
		Description: "The NSID of the permission set to include",
		IsWildcard:  false,
	}

	if v, ok := params["aud"]; ok {
		result.Parameters["aud"] = ParamDetail{
			Value:       v[0],
			Description: "The audience (service DID) for bundled RPC permissions",
			IsWildcard:  v[0] == "*",
		}
	}

	result.Summary = fmt.Sprintf("Include permission set %s", positional)
	result.RiskLevel = "varies"
	result.RiskExplanation = "Risk depends on the contents of the permission set, which must be resolved from the Lexicon schema"

	return result, nil
}

func identityAttrDescription(attr string) string {
	switch attr {
	case "handle":
		return "Ability to update the account's handle"
	case "*":
		return "Full control over DID document and handle"
	default:
		return "Unknown identity attribute: " + attr
	}
}

func accountAttrDescription(attr string) string {
	switch attr {
	case "email":
		return "Account email address"
	case "repo":
		return "Ability to update entire repository using a CAR file"
	default:
		return "Unknown account attribute: " + attr
	}
}

func formatActions(actions []string, collection string) string {
	if len(actions) == 3 {
		return fmt.Sprintf("Full access to %s (create, update, delete)", collection)
	}
	return fmt.Sprintf("%s for %s", strings.Join(actions, "/"), collection)
}

func riskForActions(actions []string) string {
	hasCreate := contains(actions, "create")
	hasUpdate := contains(actions, "update")
	hasDelete := contains(actions, "delete")

	if hasDelete {
		return "medium"
	}
	if hasCreate || hasUpdate {
		return "low"
	}
	return "low"
}

func riskExplanationForActions(actions []string, collection string) string {
	hasCreate := contains(actions, "create")
	hasUpdate := contains(actions, "update")
	hasDelete := contains(actions, "delete")

	parts := []string{}
	if hasCreate {
		parts = append(parts, "create new")
	}
	if hasUpdate {
		parts = append(parts, "edit existing")
	}
	if hasDelete {
		parts = append(parts, "delete existing")
	}

	return fmt.Sprintf("Can %s %s records", strings.Join(parts, " and "), collection)
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// Package esfilter provides shared Elasticsearch query clauses.
package esfilter

// Environment includes legacy records without an environment only in default.
// Older indexes use a text field with a keyword subfield for the full UUID.
func Environment(id string) map[string]any {
	term := func(field, value string) map[string]any { return map[string]any{"term": map[string]any{field: value}} }
	var choices []map[string]any
	if id == "" || id == "default" {
		choices = []map[string]any{
			term("environment_id", "default"), term("environment_id", ""),
			{"bool": map[string]any{"must_not": []map[string]any{{"exists": map[string]any{"field": "environment_id"}}}}},
			term("environment_id.keyword", ""),
		}
	} else {
		choices = []map[string]any{term("environment_id", id), term("environment_id.keyword", id)}
	}
	return map[string]any{"bool": map[string]any{"minimum_should_match": 1, "should": choices}}
}

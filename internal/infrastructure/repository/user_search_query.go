package repository

import "strings"

// buildUserSearchClause matches partial text across common user identifier fields.
func buildUserSearchClause(search string) map[string]interface{} {
	pattern := "*" + escapeElasticsearchWildcard(search) + "*"
	searchFields := []string{"email", "full_name", "full_name.keyword", "user_id", "external_id", "phone"}
	should := make([]map[string]interface{}, 0, len(searchFields))
	for _, field := range searchFields {
		should = append(should, map[string]interface{}{
			"wildcard": map[string]interface{}{
				field: map[string]interface{}{"value": pattern, "case_insensitive": true},
			},
		})
	}
	// Older indices may have only the analyzed name field. Keep those readable
	// without reindexing, while retaining literal wildcard handling for IDs.
	if len(strings.Fields(search)) > 1 && !strings.ContainsAny(search, `*?\`) {
		should = append(should, map[string]interface{}{"match_phrase_prefix": map[string]interface{}{
			"full_name": map[string]interface{}{"query": search, "max_expansions": 50},
		}})
	}
	return map[string]interface{}{"bool": map[string]interface{}{"should": should, "minimum_should_match": 1}}
}

func escapeElasticsearchWildcard(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `*`, `\*`)
	return strings.ReplaceAll(s, `?`, `\?`)
}

package explain

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/akshaymundra/ai-text-to-nosql/internal/constants"
	"github.com/akshaymundra/ai-text-to-nosql/internal/dynamoschema"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/ir"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/planner"
)

var operatorPhrases = map[ir.Operator]string{
	ir.OpEq:         "=",
	ir.OpLt:         "<",
	ir.OpLte:        "<=",
	ir.OpGt:         ">",
	ir.OpGte:        ">=",
	ir.OpBeginsWith: "begins with",
	ir.OpNe:         "is not",
	ir.OpContains:   "contains",
}

var formatHints = map[string]string{
	dynamoschema.FormatDate:      "a date such as 2026-10-01",
	dynamoschema.FormatTimestamp: "a date, or a timestamp such as 2026-10-01T09:30:00Z",
}

// Accepted says which table or index a valid query reads, by which keys, and what its warnings cost.
func Accepted(path planner.AccessPath) string {
	source := path.Table
	if path.Index != "" {
		source = fmt.Sprintf("%s through index %s", path.Table, path.Index)
	}
	keys := []string{describe(path.PartitionKey)}
	if path.SortKey != nil {
		keys = append(keys, describe(*path.SortKey))
	}
	sentences := []string{fmt.Sprintf("Reads %s where %s.", source, strings.Join(keys, " and "))}

	if path.Sort != nil {
		direction := "ascending"
		if path.Sort.Direction == ir.SortDesc {
			direction = "descending"
		}
		sentences = append(sentences, fmt.Sprintf("Orders results by %s, %s.", path.Sort.Field, direction))
	}
	if len(path.Filters) > 0 {
		filters := make([]string, len(path.Filters))
		for i, f := range path.Filters {
			filters[i] = describe(f)
		}
		sentences = append(sentences, fmt.Sprintf(
			"Then keeps only items where %s; every item read before this filter still uses read capacity.",
			strings.Join(filters, " and "),
		))
	}
	if path.Limit > 0 {
		sentences = append(sentences, limitSentence(path))
	}
	if path.Index != "" {
		sentences = append(sentences, "Index reads are eventually consistent, so very recent writes may be missing.")
	}
	return strings.Join(sentences, " ")
}

func limitSentence(path planner.AccessPath) string {
	if len(path.Filters) > 0 {
		return fmt.Sprintf("Stops once %d items pass the filter.", path.Limit)
	}
	return fmt.Sprintf("Returns at most %d items.", path.Limit)
}

// Rejected explains each rejection on its own line. table is the request's table, or the zero Table when the
// request named none (no schemas, failed extraction, unknown table).
func Rejected(rejections []ir.Rejection, table dynamoschema.Table) string {
	lines := make([]string, len(rejections))
	for i, r := range rejections {
		lines[i] = rejectionSentence(r, table)
	}
	return strings.Join(lines, "\n")
}

func rejectionSentence(r ir.Rejection, table dynamoschema.Table) string {
	switch r.Code {
	case constants.RejectCodeNoSchemas:
		return "This workspace has no table schemas yet. Register a schema, then ask again."
	case constants.RejectCodeExtractionFailed:
		return "The request could not be turned into a query. Try rephrasing it with the table and the exact values to match."
	case constants.RejectCodeUnknownTable:
		return fmt.Sprintf("No table named %q is registered.", r.Field)
	case constants.RejectCodeUnknownField:
		sentence := fmt.Sprintf("%s has no field %q.", tableLabel(table), r.Field)
		if r.Suggestion != "" {
			sentence += fmt.Sprintf(" Did you mean %q?", r.Suggestion)
		}
		return sentence
	case constants.RejectCodeUnknownOperator:
		return fmt.Sprintf("The comparison used on %q is not supported.", r.Field)
	case constants.RejectCodeOperatorTypeMismatch:
		return fmt.Sprintf("%q is not text, so it cannot be matched with begins with or contains.", r.Field)
	case constants.RejectCodeInvalidValue:
		return fmt.Sprintf("The value given for %q does not fit its comparison.", r.Field)
	case constants.RejectCodeTooManyValues:
		return fmt.Sprintf("Too many values are listed for %q.", r.Field)
	case constants.RejectCodeValueTypeMismatch:
		attr, _ := table.Attribute(r.Field)
		return fmt.Sprintf("A value for %q is not a %s.", r.Field, attr.Type)
	case constants.RejectCodeInvalidRange:
		return fmt.Sprintf("The range for %q starts after it ends.", r.Field)
	case constants.RejectCodeInvalidLimit:
		return fmt.Sprintf("A request can ask for 1 to %d items.", ir.MaxLimit)
	case constants.RejectCodeInvalidDateFormat:
		attr, _ := table.Attribute(r.Field)
		return fmt.Sprintf("The value for %q must be %s.", r.Field, formatHints[attr.Format])
	case constants.RejectCodeScanRequired:
		return "This needs a full table scan, which is not allowed: no condition matches a partition key exactly. " +
			keyOptions(table)
	case constants.RejectCodeInvalidKeyCondition:
		return fmt.Sprintf("%q is a key and cannot be compared that way: a partition key needs =, and a sort key "+
			"needs =, <, <=, >, >=, between or begins with. ", r.Field) + keyOptions(table)
	case constants.RejectCodeSortNotSupported:
		return fmt.Sprintf("Results cannot be sorted by %q: DynamoDB orders items only by a sort key, and only "+
			"together with an exact match on its partition key. ", r.Field) + sortOptions(table)
	case constants.RejectCodeMultipleKeyConditions:
		return fmt.Sprintf("%q is a key and takes a single condition; use one range (between) instead.", r.Field)
	case constants.RejectCodeEmptyKeyValue:
		return fmt.Sprintf("%q is a key and cannot be matched against an empty value.", r.Field)
	default:
		return fmt.Sprintf("Rejected: %s.", r.Code)
	}
}

// keyOptions lists every key a request can match exactly, so the user knows how to rephrase.
func keyOptions(table dynamoschema.Table) string {
	if table.Name == "" {
		return ""
	}
	options := []string{keyOption(table.PartitionKey, table.SortKey, "")}
	for _, idx := range table.Indexes {
		options = append(options, keyOption(idx.PartitionKey, idx.SortKey, idx.Name))
	}
	return fmt.Sprintf("%s can be queried by %s.", table.Name, strings.Join(options, ", or by "))
}

// sortOptions lists every sort key and the partition key it needs, so the user knows what can be sorted.
func sortOptions(table dynamoschema.Table) string {
	if table.Name == "" {
		return ""
	}
	var options []string
	if table.SortKey != "" {
		options = append(options, fmt.Sprintf("%s (with %s)", table.SortKey, table.PartitionKey))
	}
	for _, idx := range table.Indexes {
		if idx.SortKey != "" {
			options = append(options, fmt.Sprintf("%s (with %s, index %s)", idx.SortKey, idx.PartitionKey, idx.Name))
		}
	}
	if len(options) == 0 {
		return table.Name + " has no sort keys, so its results cannot be sorted."
	}
	return fmt.Sprintf("%s can be sorted by %s.", table.Name, strings.Join(options, ", or by "))
}

func keyOption(partitionKey, sortKey, index string) string {
	option := partitionKey
	if sortKey != "" {
		option += " with an optional condition on " + sortKey
	}
	if index != "" {
		option += fmt.Sprintf(" (index %s)", index)
	}
	return option
}

func tableLabel(table dynamoschema.Table) string {
	if table.Name == "" {
		return "The table"
	}
	return table.Name
}

func describe(c ir.Condition) string {
	values := c.Values()
	formatted := make([]string, len(values))
	for i, v := range values {
		formatted[i] = formatValue(v)
	}

	switch c.Operator {
	case ir.OpExists:
		return c.Field + " is set"
	case ir.OpNotExists:
		return c.Field + " is not set"
	case ir.OpBetween:
		return fmt.Sprintf("%s is between %s and %s", c.Field, formatted[0], formatted[1])
	case ir.OpIn:
		return fmt.Sprintf("%s is one of %s", c.Field, strings.Join(formatted, ", "))
	default:
		return fmt.Sprintf("%s %s %s", c.Field, operatorPhrases[c.Operator], formatted[0])
	}
}

func formatValue(v any) string {
	switch value := v.(type) {
	case string:
		return strconv.Quote(value)
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	default:
		return fmt.Sprint(value)
	}
}

package evals

import (
	"fmt"
	"slices"
	"strings"

	"github.com/google/go-cmp/cmp"

	"github.com/akshaymundra/ai-text-to-nosql/internal/model"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service"
)

// Rows are the items each side's query returned on DynamoDB Local, all pages. A rejected side has none.
type Rows struct {
	Expected []map[string]any
	Got      []map[string]any
}

type CaseResult struct {
	Case        Case
	Run         service.Run
	Got         Outcome
	Rows        Rows
	ExactPassed bool
	RowsPassed  bool
	Diff        string
	IRDiff      string
}

type TagScore struct {
	Tag         string
	ExactPassed int
	RowsPassed  int
	Total       int
}

// Evaluate scores one run twice. Exact compares outcomes; rows compares what the user would see: the same rows
// for a valid case, the same rejection code for a rejected one. IRDiff says whether a failure started in
// extraction (the model's IR differs from the reference) or later in the pipeline.
func Evaluate(c Case, run service.Run, rows Rows) (CaseResult, error) {
	got, err := OutcomeOf(run.Result)
	if err != nil {
		return CaseResult{}, err
	}
	diff := cmp.Diff(c.Expect, got)

	reference := Extraction{IR: c.IR, UnmappedTerms: c.UnmappedTerms}
	extracted := Extraction{IR: run.Extraction.Query, UnmappedTerms: run.Extraction.UnmappedTerms}

	result := CaseResult{
		Case:        c,
		Run:         run,
		Got:         got,
		Rows:        rows,
		ExactPassed: diff == "",
		Diff:        diff,
		IRDiff:      cmp.Diff(reference, extracted, cmp.Comparer(sameTerms)),
	}
	result.RowsPassed = result.rowsPassed()
	return result, nil
}

// EmptyReference reports a valid case whose reference query returns no rows. Any wrong query returning nothing
// would match it, so its rows score falls back to the exact one.
func (r CaseResult) EmptyReference() bool {
	return r.Case.Expect.Status == model.QueryStatusValid && len(r.Rows.Expected) == 0
}

func (r CaseResult) rowsPassed() bool {
	if r.Case.Expect.Status == model.QueryStatusRejected {
		return r.Got.Status == model.QueryStatusRejected && r.Got.Code == r.Case.Expect.Code
	}
	if r.Got.Status != model.QueryStatusValid {
		return false
	}
	if r.EmptyReference() {
		return r.ExactPassed
	}
	return sameRows(r.Rows.Expected, r.Rows.Got, r.Case.IR.Sort != nil)
}

// ScoreByTag counts passes per tag, sorted by tag name.
func ScoreByTag(results []CaseResult) []TagScore {
	byTag := map[string]*TagScore{}
	for _, r := range results {
		for _, tag := range r.Case.Tags {
			score, ok := byTag[tag]
			if !ok {
				score = &TagScore{Tag: tag}
				byTag[tag] = score
			}
			score.Total++
			if r.ExactPassed {
				score.ExactPassed++
			}
			if r.RowsPassed {
				score.RowsPassed++
			}
		}
	}

	scores := make([]TagScore, 0, len(byTag))
	for _, s := range byTag {
		scores = append(scores, *s)
	}
	slices.SortFunc(scores, func(a, b TagScore) int { return strings.Compare(a.Tag, b.Tag) })
	return scores
}

// sameRows ignores order unless the request asked for one: two indexes can return the same items in a different
// order.
func sameRows(expected, got []map[string]any, ordered bool) bool {
	return slices.Equal(printItems(expected, ordered), printItems(got, ordered))
}

// printItems prints each item with fmt, which sorts map keys, so equal items print the same.
func printItems(items []map[string]any, ordered bool) []string {
	printed := make([]string, len(items))
	for i, item := range items {
		printed[i] = fmt.Sprint(item)
	}
	if !ordered {
		slices.Sort(printed)
	}
	return printed
}

// sameTerms treats a missing list and an empty one as equal: the model returns [] where cases omit the key.
func sameTerms(a, b []string) bool {
	return len(a) == 0 && len(b) == 0 || slices.Equal(a, b)
}

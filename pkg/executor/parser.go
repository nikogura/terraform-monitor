package executor

import (
	"regexp"
	"strconv"
)

// PlanCounts holds the parsed resource counts from terraform plan output.
type PlanCounts struct {
	Add     int
	Change  int
	Destroy int
}

var planCountsRegex = regexp.MustCompile(`Plan: (\d+) to add, (\d+) to change, (\d+) to destroy\.`)

// ParsePlanOutput extracts resource add/change/destroy counts from terraform plan output.
func ParsePlanOutput(output string) (counts PlanCounts, err error) {
	matches := planCountsRegex.FindStringSubmatch(output)
	if matches == nil {
		// No changes line means clean plan.
		return counts, err
	}

	counts.Add, err = strconv.Atoi(matches[1])
	if err != nil {
		return counts, err
	}

	counts.Change, err = strconv.Atoi(matches[2])
	if err != nil {
		return counts, err
	}

	counts.Destroy, err = strconv.Atoi(matches[3])
	if err != nil {
		return counts, err
	}

	return counts, err
}

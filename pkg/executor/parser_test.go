package executor

import "testing"

func TestParsePlanOutput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		output          string
		expectedAdd     int
		expectedChange  int
		expectedDestroy int
	}{
		{
			name: "standard drift output",
			output: `Terraform will perform the following actions:

  # aws_instance.example will be updated in-place
  ~ resource "aws_instance" "example" {
      ~ tags = {
          ~ "Name" = "old" -> "new"
        }
    }

Plan: 1 to add, 2 to change, 3 to destroy.`,
			expectedAdd:     1,
			expectedChange:  2,
			expectedDestroy: 3,
		},
		{
			name:            "no changes",
			output:          "No changes. Your infrastructure matches the configuration.",
			expectedAdd:     0,
			expectedChange:  0,
			expectedDestroy: 0,
		},
		{
			name:            "empty output",
			output:          "",
			expectedAdd:     0,
			expectedChange:  0,
			expectedDestroy: 0,
		},
		{
			name:            "adds only",
			output:          "Plan: 5 to add, 0 to change, 0 to destroy.",
			expectedAdd:     5,
			expectedChange:  0,
			expectedDestroy: 0,
		},
		{
			name:            "destroys only",
			output:          "Plan: 0 to add, 0 to change, 10 to destroy.",
			expectedAdd:     0,
			expectedChange:  0,
			expectedDestroy: 10,
		},
		{
			name: "large numbers",
			output: `Plan: 100 to add, 200 to change, 300 to destroy.

Changes to Outputs:`,
			expectedAdd:     100,
			expectedChange:  200,
			expectedDestroy: 300,
		},
		{
			name: "terraform 1.x output with refresh",
			output: `aws_instance.example: Refreshing state... [id=i-1234567890]

Terraform used the selected providers to generate the following execution plan.
Resource actions are indicated with the following symbols:
  ~ update in-place

Terraform will perform the following actions:

Plan: 0 to add, 1 to change, 0 to destroy.`,
			expectedAdd:     0,
			expectedChange:  1,
			expectedDestroy: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			counts, err := ParsePlanOutput(tt.output)
			if err != nil {
				t.Fatalf("ParsePlanOutput() error = %v", err)
			}

			if counts.Add != tt.expectedAdd {
				t.Errorf("Add = %d, want %d", counts.Add, tt.expectedAdd)
			}

			if counts.Change != tt.expectedChange {
				t.Errorf("Change = %d, want %d", counts.Change, tt.expectedChange)
			}

			if counts.Destroy != tt.expectedDestroy {
				t.Errorf("Destroy = %d, want %d", counts.Destroy, tt.expectedDestroy)
			}
		})
	}
}

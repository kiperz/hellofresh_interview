package main

import "testing"

func Test_acceptPositions(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		commands string
		want     string
		wantErr  bool
	}{
		{"test example", "RMMLM", "2:1:N", false},
		{"test failure example", "RMMLMN", "", true},
		{"test OOB example", "MMMMMM", "0:0:N", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := acceptPositions(tt.commands)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want || (err != nil && !tt.wantErr) {
				t.Errorf("acceptPositions() = %v, want %v", got, tt.want)
			}
		})
	}
}

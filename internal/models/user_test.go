package models

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name     string
		dob      time.Time
		expected int
	}{
		{
			name:     "Person born 30 years ago",
			dob:      time.Now().AddDate(-30, 0, 0),
			expected: 30,
		},
		{
			name:     "Person born 25 years ago",
			dob:      time.Now().AddDate(-25, 0, 0),
			expected: 25,
		},
		{
			name:     "Birthday not yet happened this year",
			dob:      time.Now().AddDate(-20, 0, 1), // Born 20 years ago but birthday is tomorrow
			expected: 19,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateAge(tt.dob)
			if result != tt.expected {
				t.Errorf("CalculateAge() = %d, want %d", result, tt.expected)
			}
		})
	}
}

func TestPaginationQuery_GetDefaults(t *testing.T) {
	tests := []struct {
		name          string
		pagination    PaginationQuery
		expectedLimit int32
		expectedOffset int32
	}{
		{
			name:          "Default values",
			pagination:    PaginationQuery{},
			expectedLimit: 10,
			expectedOffset: 0,
		},
		{
			name:          "Custom page and limit",
			pagination:    PaginationQuery{Page: 2, Limit: 20},
			expectedLimit: 20,
			expectedOffset: 20,
		},
		{
			name:          "Exceeds max limit",
			pagination:    PaginationQuery{Page: 1, Limit: 200},
			expectedLimit: 100,
			expectedOffset: 0,
		},
		{
			name:          "Page 3 with limit 15",
			pagination:    PaginationQuery{Page: 3, Limit: 15},
			expectedLimit: 15,
			expectedOffset: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limit, offset := tt.pagination.GetDefaults()
			if limit != tt.expectedLimit {
				t.Errorf("GetDefaults() limit = %d, want %d", limit, tt.expectedLimit)
			}
			if offset != tt.expectedOffset {
				t.Errorf("GetDefaults() offset = %d, want %d", offset, tt.expectedOffset)
			}
		})
	}
}

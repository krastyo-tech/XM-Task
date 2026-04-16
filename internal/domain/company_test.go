package domain

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateCompanyInput_Validate(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateCompanyInput
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid input",
			input: CreateCompanyInput{
				Name:              "ValidName",
				Description:       "desc",
				AmountOfEmployees: 10,
				Registered:        true,
				Type:              Corporations,
			},
			wantErr: false,
		},
		{
			name: "empty name",
			input: CreateCompanyInput{
				AmountOfEmployees: 1,
				Registered:        true,
				Type:              NonProfit,
			},
			wantErr: true,
			errMsg:  "name is required",
		},
		{
			name: "name too long",
			input: CreateCompanyInput{
				Name:              "ThisNameIsTooLong",
				AmountOfEmployees: 1,
				Registered:        true,
				Type:              Cooperative,
			},
			wantErr: true,
			errMsg:  "at most 15 characters",
		},
		{
			name: "description too long",
			input: CreateCompanyInput{
				Name:              "Corp",
				Description:       strings.Repeat("a", 3001),
				AmountOfEmployees: 1,
				Registered:        true,
				Type:              SoleProprietorship,
			},
			wantErr: true,
			errMsg:  "at most 3000 characters",
		},
		{
			name: "negative employees",
			input: CreateCompanyInput{
				Name:              "Corp",
				AmountOfEmployees: -1,
				Registered:        true,
				Type:              Corporations,
			},
			wantErr: true,
			errMsg:  "non-negative",
		},
		{
			name: "invalid type",
			input: CreateCompanyInput{
				Name:              "Corp",
				AmountOfEmployees: 1,
				Registered:        true,
				Type:              "InvalidType",
			},
			wantErr: true,
			errMsg:  "invalid company type",
		},
		{
			name: "max length name is valid",
			input: CreateCompanyInput{
				Name:              "123456789012345",
				AmountOfEmployees: 0,
				Registered:        false,
				Type:              NonProfit,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestPatchCompanyInput_Validate(t *testing.T) {
	longName := strings.Repeat("a", 16)
	emptyName := ""
	validName := "ValidName"
	longDesc := strings.Repeat("x", 3001)
	negativeEmployees := -5
	invalidType := CompanyType("Bad")
	validType := Corporations

	tests := []struct {
		name    string
		input   PatchCompanyInput
		wantErr bool
	}{
		{name: "empty patch is valid", input: PatchCompanyInput{}, wantErr: false},
		{name: "valid name patch", input: PatchCompanyInput{Name: &validName}, wantErr: false},
		{name: "empty name", input: PatchCompanyInput{Name: &emptyName}, wantErr: true},
		{name: "name too long", input: PatchCompanyInput{Name: &longName}, wantErr: true},
		{name: "description too long", input: PatchCompanyInput{Description: &longDesc}, wantErr: true},
		{name: "negative employees", input: PatchCompanyInput{AmountOfEmployees: &negativeEmployees}, wantErr: true},
		{name: "invalid type", input: PatchCompanyInput{Type: &invalidType}, wantErr: true},
		{name: "valid type", input: PatchCompanyInput{Type: &validType}, wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestParseCompanyType(t *testing.T) {
	tests := []struct {
		input   string
		want    CompanyType
		wantErr bool
	}{
		{"Corporations", Corporations, false},
		{"NonProfit", NonProfit, false},
		{"Cooperative", Cooperative, false},
		{"Sole Proprietorship", SoleProprietorship, false},
		{"Invalid", "", true},
		{"", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseCompanyType(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

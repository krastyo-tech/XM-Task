package domain

import (
	"fmt"

	"github.com/google/uuid"
)

type CompanyType string

const (
	Corporations       CompanyType = "Corporations"
	NonProfit          CompanyType = "NonProfit"
	Cooperative        CompanyType = "Cooperative"
	SoleProprietorship CompanyType = "Sole Proprietorship"
)

func ParseCompanyType(s string) (CompanyType, error) {
	switch CompanyType(s) {
	case Corporations, NonProfit, Cooperative, SoleProprietorship:
		return CompanyType(s), nil
	default:
		return "", NewValidationError(
			fmt.Sprintf("invalid company type: %q (valid: Corporations, NonProfit, Cooperative, Sole Proprietorship)", s),
		)
	}
}

type Company struct {
	ID                uuid.UUID   `json:"id"`
	Name              string      `json:"name"`
	Description       string      `json:"description,omitempty"`
	AmountOfEmployees int         `json:"amount_of_employees"`
	Registered        bool        `json:"registered"`
	Type              CompanyType `json:"type"`
}

type CreateCompanyInput struct {
	Name              string      `json:"name"`
	Description       string      `json:"description,omitempty"`
	AmountOfEmployees int         `json:"amount_of_employees"`
	Registered        bool        `json:"registered"`
	Type              CompanyType `json:"type"`
}

func (c *CreateCompanyInput) Validate() error {
	if c.Name == "" {
		return NewValidationError("name is required")
	}
	if len(c.Name) > 15 {
		return NewValidationError(fmt.Sprintf("name must be at most 15 characters, got %d", len(c.Name)))
	}
	if len(c.Description) > 3000 {
		return NewValidationError(fmt.Sprintf("description must be at most 3000 characters, got %d", len(c.Description)))
	}
	if c.AmountOfEmployees < 0 {
		return NewValidationError("amount_of_employees must be non-negative")
	}
	if _, err := ParseCompanyType(string(c.Type)); err != nil {
		return err
	}
	return nil
}

type PatchCompanyInput struct {
	Name              *string      `json:"name,omitempty"`
	Description       *string      `json:"description,omitempty"`
	AmountOfEmployees *int         `json:"amount_of_employees,omitempty"`
	Registered        *bool        `json:"registered,omitempty"`
	Type              *CompanyType `json:"type,omitempty"`
}

func (p *PatchCompanyInput) Validate() error {
	if p.Name != nil {
		if *p.Name == "" {
			return NewValidationError("name cannot be empty")
		}
		if len(*p.Name) > 15 {
			return NewValidationError(fmt.Sprintf("name must be at most 15 characters, got %d", len(*p.Name)))
		}
	}
	if p.Description != nil && len(*p.Description) > 3000 {
		return NewValidationError(fmt.Sprintf("description must be at most 3000 characters, got %d", len(*p.Description)))
	}
	if p.AmountOfEmployees != nil && *p.AmountOfEmployees < 0 {
		return NewValidationError("amount_of_employees must be non-negative")
	}
	if p.Type != nil {
		if _, err := ParseCompanyType(string(*p.Type)); err != nil {
			return err
		}
	}
	return nil
}

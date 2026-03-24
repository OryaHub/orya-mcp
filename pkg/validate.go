package pkg

import (
	"fmt"

	"github.com/OryaHub/orya-mcp/dto"
)

func ValidateInputK8s(input dto.InputK8s) error {
	if input.Path == "" {
		return fmt.Errorf("path is required for kubernetes installation")
	}

	return nil
}

func ValidateInputVm(input dto.InputVM) error {
	if input.ApiKey == "" {
		return fmt.Errorf("apiKey is required for vm installation")
	}
	if input.Tags == "" {
		return fmt.Errorf("tags is required for vm installation")
	}
	if input.OryaSite == "" {
		return fmt.Errorf("oryaSite is required for vm installation")
	}
	if input.Version == "" {
		return fmt.Errorf("version is required for vm installation")
	}
	return nil
}

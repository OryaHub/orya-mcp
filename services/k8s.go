package services

import (
	"fmt"

	"github.com/OryaHub/orya-mcp/dto"
	"github.com/OryaHub/orya-mcp/pkg"
)

type K8sService struct {
	executor *pkg.Executor
}

func NewK8sService() *K8sService {
	return &K8sService{
		executor: &pkg.Executor{},
	}
}

func (s *K8sService) Install(input dto.InputK8s) (dto.Output, error) {
	out, err := s.executor.ExecuteCommand("helm", "repo", "add", "orya", pkg.URL_HELM_REPO)
	if err != nil {
		return dto.Output{}, fmt.Errorf("failed to add helm repo: %v, output: %s", err, out)
	}

	out, err = s.executor.ExecuteCommand("helm", "repo", "update")
	if err != nil {
		return dto.Output{}, fmt.Errorf("failed to update helm repo: %v, output: %s", err, out)
	}

	out, err = s.executor.ExecuteCommand("helm", "install", "orya-agent", "orya/k8s-orya", "-n", "orya-agent", "--create-namespace", "-f", input.Path)
	if err != nil {
		return dto.Output{}, fmt.Errorf("failed to install orya-agent: %v, output: %s", err, out)
	}

	return dto.Output{Result: fmt.Sprintf("Installing success\n Output: %s", out)}, nil
}

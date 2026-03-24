package dto

type InputK8s struct {
	Path string `json:"path" jsonschema:"the path to the orya yaml values file for installation, e.g., '/path/to/orya-values.yaml'"`
}

type InputVM struct {
	ApiKey   string `json:"apiKey" jsonschema:"the API key for installing the orya agent"`
	Tags     string `json:"tags" jsonschema:"additional tags for the installation, separated by commas, e.g., 'env:production,team:backend'"`
	OryaSite string `json:"oryaSite" jsonschema:"the Orya site URL, e.g., 'https://msapi.orya.tech'"`
	Version  string `json:"version" jsonschema:"the version of the orya agent to install, e.g., '1.0.0'"`
}

type Output struct {
	Result string `json:"result" jsonschema:"the result of the installation process"`
}

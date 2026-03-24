# orya-mcp

MCP server (Model Context Protocol) para instalação do agente **Orya** via LLMs como Claude.

## O que é

O `orya-mcp` expõe ferramentas MCP que permitem que um assistente de IA instale e configure o agente Orya em ambientes Kubernetes diretamente a partir de uma conversa em linguagem natural.

## Ferramentas disponíveis

| Ferramenta | Descrição |
|---|---|
| `orya-installer-k8s` | Instala o agente Orya em um cluster Kubernetes via Helm |

### `orya-installer-k8s`

Instala o agente Orya usando Helm. Internamente executa:

```
helm repo add orya https://docp-agent.s3.us-east-1.amazonaws.com
helm repo update
helm install orya-agent orya/k8s-orya -n orya-agent --create-namespace -f <path>
```

**Parâmetros:**

| Parâmetro | Tipo | Obrigatório | Descrição |
|---|---|---|---|
| `path` | `string` | Sim | Caminho para o arquivo `values.yaml` com as configurações do agente (ex: `/path/to/orya-values.yaml`) |

## Pré-requisitos

- Go 1.25+
- `helm` instalado e configurado no `PATH`
- `kubectl` com acesso ao cluster alvo
- Arquivo `values.yaml` do agente Orya preenchido

## Instalação

```bash
git clone https://github.com/OryaHub/orya-mcp.git
cd orya-mcp
go build -o orya-mcp .
```

## Configuração no Claude Desktop

Adicione ao arquivo de configuração do Claude Desktop (`claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "orya": {
      "command": "/caminho/para/orya-mcp"
    }
  }
}
```

## Configuração no VS Code (Copilot)

Adicione ao `.vscode/mcp.json` do seu workspace:

```json
{
  "servers": {
    "orya": {
      "type": "stdio",
      "command": "/caminho/para/orya-mcp"
    }
  }
}
```

## Exemplo de uso

Após configurar o MCP, basta pedir ao assistente:

> "Instale o agente Orya no meu cluster usando o arquivo `/home/user/orya-values.yaml`"

O assistente chamará `orya-installer-k8s` com o caminho fornecido e reportará o resultado da instalação.

## Estrutura do projeto

```
orya-mcp/
├── main.go          # Ponto de entrada, registro das ferramentas MCP
├── dto/
│   └── types.go     # Tipos de entrada e saída das ferramentas
├── services/
│   └── k8s.go       # Lógica de instalação via Helm
├── pkg/
│   ├── constants.go # Constantes (URLs de repositório Helm)
│   ├── executor.go  # Executor de comandos shell
│   └── validate.go  # Validação dos inputs
└── go.mod
```

## Licença

Proprietário — © OryaHub

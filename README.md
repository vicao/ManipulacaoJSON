# Manipulação JSON em Go

Um projeto simples e educacional para aprender como trabalhar com arquivos JSON em Go, realizando leitura, parsing e exibição de dados estruturados.

## 📋 Descrição

Este projeto demonstra como:
- Abrir e ler arquivos JSON
- Fazer unmarshaling de dados JSON para structs Go
- Trabalhar com estruturas aninhadas
- Iterar sobre coleções de dados

O programa lê um arquivo `usuarios.json` contendo dados de usuários e exibe as informações de forma formatada no console.

## 🛠️ Requisitos

- [Go](https://golang.org/dl/) 1.13 ou superior

## 📁 Estrutura do Projeto

```
├── criandoumjson.go      # Arquivo principal do programa
├── usuarios.json         # Arquivo de dados com informações de usuários
└── README.md            # Este arquivo
```

## 🚀 Como Usar

### 1. Clonar ou baixar o projeto
```bash
git clone <url-do-repositorio>
cd ManipulacaoJSON
```

### 2. Executar o programa
```bash
go run criandoumjson.go
```

### 3. Saída esperada
```
Arquivo JSON aberto com sucesso!
Nome: Juan Pérez
Tipo: Leitora
Idade: 30
Facebook: https://www.facebook.com/juan.perez
Twitter: https://twitter.com/juanperez

Nome: Maria Pérez
Tipo: Autora
Idade: 22
Facebook: https://www.facebook.com/maria.perez
Twitter: https://twitter.com/mariaperez
```

## 📊 Estrutura dos Dados

### Arquivo `usuarios.json`

O arquivo JSON contém uma lista de usuários com a seguinte estrutura:

```json
{
    "usuarios": [
        {
            "Id": 1,
            "Nome": "Juan Pérez",
            "Email": "juan.perez@example.com",
            "Tipo": "Leitora",
            "Idade": 30,
            "RedesSociais": {
                "Facebook": "https://www.facebook.com/juan.perez",
                "Twitter": "https://twitter.com/juanperez"
            }
        }
    ]
}
```

### Structs Go

O programa utiliza as seguintes structs para fazer o mapping dos dados:

```go
type usuarios struct {
    Usuarios []Usuario `json:"Usuarios"`
}

type Usuario struct {
    Nome   string `json:"Nome"`
    Tipo   string `json:"Tipo"`
    Idade  int    `json:"Idade"`
    Social Social `json:"Social"`
}

type Social struct {
    Facebook string `json:"Facebook"`
    Twitter  string `json:"Twitter"`
}
```

## 💡 Conceitos Abordados

- **Leitura de arquivos**: Uso de `os.Open()` e `io.ReadAll()`
- **JSON Unmarshaling**: Conversão de JSON para structs Go
- **Structs aninhadas**: Estruturas que contêm outras estruturas
- **Tags de JSON**: Mapeamento entre campos JSON e Go
- **Iteração sobre slices**: Loop para processar múltiplos usuários

## 📝 Licença

Este projeto é um projeto educacional e está disponível para fins de aprendizado.

## 👤 Autor

Criado como parte do treinamento em Go.

---

**Última atualização**: Março de 2026

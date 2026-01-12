# LRU Cache Implementation in Go

Uma implementação eficiente de **Least Recently Used (LRU) Cache** em Go, utilizando uma combinação de lista duplamente ligada e hash map para operações O(1).

## 📋 Visão Geral

Este projeto implementa um cache LRU que remove automaticamente os elementos menos recentemente utilizados quando a capacidade máxima é atingida. A implementação utiliza:

- **Hash Map**: Para acesso O(1) aos elementos
- **Lista Duplamente Ligada**: Para manter a ordem de uso dos elementos
- **Capacidade Fixa**: Remove automaticamente elementos antigos quando o limite é atingido

## 🚀 Funcionalidades

- ✅ **Set(key, value)**: Adiciona ou atualiza um elemento no cache
- ✅ **Get(key)**: Recupera um elemento do cache e o marca como recentemente usado
- ✅ **Capacidade Limitada**: Remove automaticamente elementos menos usados
- ✅ **Operações O(1)**: Todas as operações são executadas em tempo constante
- ✅ **Thread-Safe Ready**: Estrutura preparada para implementações concorrentes

## 📁 Estrutura do Projeto

```
CacheLRU/
├── lrucache.go      # Implementação principal do LRU Cache
├── lrucache_test.go # Testes unitários
├── go.mod          # Dependências do módulo Go
└── README.md       # Este arquivo
```

## 🔧 Instalação e Uso

### Pré-requisitos

- Go 1.18+ (requer suporte para `any`)

### Instalação

```bash
git clone https://github.com/seu-usuario/CacheLRU.git
cd CacheLRU
go mod tidy
```

### Exemplo de Uso

```go
package main

import (
    "fmt"
    // Importe o pacote do seu projeto
)

func main() {
    // Criar um cache com capacidade para 3 elementos
    cache := NewLRUCache(3)
    
    // Adicionar elementos
    cache.Set("a", 1)
    cache.Set("b", 2)
    cache.Set("c", 3)
    
    // Acessar elementos
    value := cache.Get("a") // Retorna 1
    fmt.Println("Valor de 'a':", value)
    
    // Adicionar mais um elemento (vai remover o menos usado)
    cache.Set("d", 4)
    
    // Tentar acessar elemento removido
    value = cache.Get("b") // Retorna -1 (não encontrado)
    fmt.Println("Valor de 'b':", value)
}
```

## 🧪 Executando os Testes

Para executar todos os testes:

```bash
go test
```

Para executar os testes em modo verbose:

```bash
go test -v
```

Para executar um teste específico:

```bash
go test -run TestGetCorrectValues
```

## 📊 API Reference

### `NewLRUCache(capacity int) *LRUCache`

Cria uma nova instância do LRU Cache com a capacidade especificada.

**Parâmetros:**
- `capacity`: Número máximo de elementos que o cache pode armazenar

**Retorna:**
- Ponteiro para uma nova instância de `LRUCache`

### `Set(key string, value any)`

Adiciona ou atualiza um elemento no cache.

**Parâmetros:**
- `key`: Chave string para identificar o elemento
- `value`: Valor a ser armazenado (qualquer tipo)

**Comportamento:**
- Se o cache estiver cheio, remove o elemento menos recentemente usado
- Se a chave já existir, atualiza o valor e marca como recentemente usada

### `Get(key string) any`

Recupera um elemento do cache e o marca como recentemente usado.

**Parâmetros:**
- `key`: Chave do elemento a ser recuperado

**Retorna:**
- O valor associado à chave, ou `-1` se a chave não for encontrada

## 🏗️ Estrutura de Dados

### Item
```go
type Item struct {
    key   string  // Chave do elemento
    value any     // Valor armazenado
    next  *Item   // Próximo item na lista
    prev  *Item   // Item anterior na lista
}
```

### LRUCache
```go
type LRUCache struct {
    capacity int              // Capacidade máxima do cache
    dict     map[string]*Item // Hash map para acesso O(1)
    items    *Item           // Início da lista (menos recentemente usado)
    head     *Item           // Fim da lista (mais recentemente usado)
}
```

## ⚡ Complexidade

| Operação | Complexidade de Tempo | Complexidade de Espaço |
|----------|----------------------|------------------------|
| Get      | O(1)                 | O(1)                   |
| Set      | O(1)                 | O(1)                   |

## 🤝 Contribuições

Contribuições são bem-vindas! Por favor:

1. Faça um fork do projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## 📝 TODO

- [ ] Implementar thread-safety com mutexes
- [ ] Adicionar mais testes de cobertura
- [ ] Implementar TTL (Time To Live) para elementos
- [ ] Adicionar métricas de hit/miss rate
- [ ] Implementar serialização/deserialização

## 📄 Licença

Este projeto está sob a licença MIT. Veja o arquivo [LICENSE](LICENSE) para mais detalhes.

## 👨‍💻 Autor

Desenvolvido por [Henrique Martins](https://github.com/seu-usuario)

---

⭐ Se este projeto te ajudou, considere dar uma estrela no repositório!

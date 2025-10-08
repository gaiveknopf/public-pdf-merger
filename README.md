# PDF Merger 📄

Uma ferramenta web moderna e fácil de usar para juntar múltiplos arquivos PDF em um único documento.

## 🚀 Características

- ✨ Interface web moderna e intuitiva
- 📤 Upload de múltiplos arquivos PDF via drag & drop ou seleção
- 🔄 Reordenação de arquivos com botões de movimentação
- 🗑️ Remoção de arquivos individuais da lista
- 💾 Download direto do PDF mesclado
- 🎨 Design responsivo e atraente

## 📋 Requisitos

- Go 1.25 ou superior

## 🔧 Instalação

1. Clone ou baixe este repositório
2. Instale as dependências:
   ```bash
   go mod tidy
   ```

## 🎯 Como Usar

### Opção 1: Executar o executável compilado

Se você já tem o arquivo `pdf-merger.exe` compilado:

```bash
./pdf-merger.exe
```

O navegador abrirá automaticamente com a interface da aplicação.

### Opção 2: Executar com Go

```bash
go run main.go
```

### Opção 3: Compilar e executar

```bash
go build -o pdf-merger.exe
./pdf-merger.exe
```

## 📖 Instruções de Uso

1. **Adicionar arquivos:**
   - Clique na área de upload ou
   - Arraste e solte arquivos PDF na área designada

2. **Reordenar arquivos:**
   - Use os botões ↑ e ↓ para mover arquivos para cima ou para baixo
   - A ordem dos arquivos na lista será a ordem no PDF final

3. **Remover arquivos:**
   - Clique no botão ✕ ao lado do arquivo que deseja remover

4. **Juntar PDFs:**
   - Clique no botão "Juntar PDFs"
   - O download do arquivo mesclado começará automaticamente

5. **Limpar lista:**
   - Clique em "Limpar Lista" para remover todos os arquivos

## 🌐 Acesso

A aplicação estará disponível em: `http://localhost:8080/static/index.html`

## 🛠️ Tecnologias Utilizadas

- **Backend:** Go (Golang)
- **PDF Processing:** pdfcpu
- **Frontend:** HTML5, CSS3, JavaScript (Vanilla)
- **Server:** net/http (Go standard library)

## 📝 Notas

- Os arquivos são temporariamente armazenados em uma pasta temporária do sistema
- Os arquivos temporários são automaticamente limpos quando você clica em "Limpar Lista"
- A aplicação abre automaticamente no navegador padrão do sistema

## 🐛 Solução de Problemas

**Erro: porta 8080 já em uso**
- Feche outras aplicações que possam estar usando a porta 8080
- Ou modifique a variável `port` no arquivo `main.go`

**Navegador não abre automaticamente**
- Abra manualmente o endereço: `http://localhost:8080/static/index.html`

## 📄 Licença

Este projeto é de código aberto e está disponível para uso livre.


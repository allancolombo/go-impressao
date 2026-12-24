# go-impressao (Windows)

Serviço HTTP em Go para receber uma comanda em JSON, exibir a pré-visualização em uma página web e imprimir fisicamente em uma impressora do Windows.

## Requisitos

- Windows com PowerShell disponível
- Go instalado
- Impressora 80mm cadastrada no Windows (com nome exatamente igual ao campo `driver`)

## Como executar

```bash
go run .\cmd\go-impressao
```

O serviço inicia automaticamente em uma porta disponível e imprime no log a URL, por exemplo:

```
servidor iniciado em http://127.0.0.1:53142
```

## API

### POST /impressao/cozinha

Recebe o payload, valida, formata a comanda e retorna um `job_id` + `preview_url` para pré-visualização/impressão.

**Exemplo de requisição**

```json
{
  "tipo": "mesa",
  "numero": 0,
  "usuario": "Carlos",
  "driver": "COZINHA (Windows)",
  "modelo": "80mm",
  "impressora": "Bar (ERP)",
  "imprimir_agora": false,
  "produtos": [
    {
      "categoria": "Lanches",
      "nome": "X-Burger",
      "quantidade": 2,
      "observacoes": "sem cebola",
      "extras": [
        { "categoria": "Adicionais", "nome": "Bacon", "quantidade": 1 }
      ]
    }
  ]
}
```

**Exemplo com curl (PowerShell)**

```powershell
$body = @'
{
  "tipo": "mesa",
  "numero": 0,
  "usuario": "Carlos",
  "driver": "COZINHA (Windows)",
  "modelo": "80mm",
  "impressora": "Bar (ERP)",
  "imprimir_agora": false,
  "produtos": [
    {
      "categoria": "Lanches",
      "nome": "X-Burger",
      "quantidade": 2,
      "observacoes": "sem cebola",
      "extras": [
        { "categoria": "Adicionais", "nome": "Bacon", "quantidade": 1 }
      ]
    }
  ]
}
'@

Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:PORTA/impressao/cozinha" -ContentType "application/json" -Body $body
```

**Resposta (201)**

```json
{
  "job_id": "c2a6c3f88c2a4b0bb7c0d2f0a0f2f5a0",
  "status": "pendente",
  "preview_url": "/impressao/cozinha/preview/c2a6c3f88c2a4b0bb7c0d2f0a0f2f5a0",
  "comanda": "mesa 1\n2 - X-Burger\n  1 - Bacon\nsem cebola\n\nCarlos (COZINHA)\n04/05/2026 10:11:12\n"
}
```

### GET /impressao/cozinha/preview/{job_id}

Abre a interface web simples com a comanda formatada e um botão **Imprimir**.

### POST /impressao/cozinha/imprimir/{job_id}

Dispara a impressão de forma assíncrona (goroutine) e retorna status.

### GET /impressao/cozinha/status/{job_id}

Consulta o status do job (`pendente`, `imprimindo`, `impresso`, `erro`).

## Mensagens de erro

O serviço retorna mensagens claras em português (ex.: impressora não encontrada, impressora offline, JSON inválido, validação de campos).

Para `POST /impressao/cozinha`, o campo `modelo` agora pode ser enviado como `56mm`, `58mm` ou `80mm`. Quando omitido, o serviço mantém o comportamento atual e assume largura de `80mm`.

## Cupom na conferência (POST /impressao/conferencia)

O payload da conferência aceita o objeto opcional `cupom`. Ele é impresso no fim da comanda, depois da data/hora, dentro de uma área tracejada. Só é impresso quando `codigo` vem preenchido.

```json
"cupom": {
  "titulo": "10% OFF NA ENTREGA",
  "descricao": "no seu próximo pedido",
  "codigo": "UUCG",
  "site": "hamburgueria.goopedir.com",
  "qrcode": "https://hamburgueria.goopedir.com/cupom/UUCG",
  "validade": "2026-11-30",
  "mensagem": "Volte sempre, Carlos!"
}
```

| Campo | Obrigatório | Impressão |
|---|---|---|
| `titulo` | não | Negrito, altura dupla, em maiúsculas |
| `descricao` | não | Negrito, logo abaixo do título |
| `codigo` | **sim** | "Use o codigo no site[ `site`]:" e o código em negrito: tamanho duplo quando cabe na linha, senão só altura dupla (não quebra no meio) |
| `site` | não | Entra na frase acima do código |
| `qrcode` | não | "Aponte a camera para o QR Code:" (em 56/58mm, uma frase mais curta) + QR Code com o link |
| `validade` | não | "Oferta valida no seu proximo pedido / ate DD/MM/AAAA" (em 56/58mm, "Valida no proximo pedido"); aceita `dd/mm/aaaa` ou `aaaa-mm-dd` |
| `mensagem` | não | Mensagem personalizada em negrito, no fim do cupom (aceita `\n`) |

A linha "Confira as regras no site." é sempre impressa. Na pré-visualização em texto, o QR Code aparece como o link.

### Cupom junto ou separado

Na tela de configuração (card **Conferência**), o campo **Cupom de desconto** define onde o cupom sai (`cupom_separado` em `config.json`):

- **Junto da conferência** (padrão): o cupom sai no fim da conferência, em cada via.
- **Separado (ticket próprio)**: as vias da conferência saem sem o cupom e, depois delas, sai um ticket só do cupom, com o cabeçalho da empresa e corte próprio. Esse ticket sai uma vez, independente de `vias`.

## Cupons avulsos (POST /impressao/cupons)

Imprime cupons em quantidade (tela de cupons do sistema, via servidor Delphi). Cada cupom sai `quantidade` vezes; cada cópia é um ticket próprio (cabeçalho da empresa + quadro do cupom + corte). Usa as colunas e a fonte da conferência da impressora, então em 56mm e em 80mm sai igual ao cupom da comanda. Limite de 200 tickets por chamada.

```json
{
  "driver": "CAIXA (Windows)",
  "modelo": "56mm",
  "imprimir_agora": true,
  "quantidade": 10,
  "usuario": "Carlos",
  "cupons": [
    { "titulo": "10% OFF", "descricao": "no seu próximo pedido", "codigo": "BEMVINDO",
      "site": "hamburgueria.goopedir.com", "qrcode": "https://hamburgueria.goopedir.com/cupom/BEMVINDO",
      "validade": "2026-11-30" }
  ]
}
```

Resposta: `{ "status": "ok", "impressos": 10, "impresso_em": "..." }`. Os campos de cada cupom são os da tabela acima. A impressão fica no histórico com canal `cupom`.

## Acesso do garçom (POST /impressao/acesso-garcom)

Comandinha impressa ao cadastrar o garçom (via servidor Delphi, `POST /v2/funcionario/acesso/imprimir`). De cima para baixo: nome da empresa, nome do garçom grande, bloco **WI-FI** (QR Code + rede e senha em texto) e bloco **ACESSO AO SISTEMA** (QR Code que abre o `/login` já logado + endereço, usuário e senha em texto). Os QR Codes saem como imagem (GS v 0) centralizada; o módulo diminui até caber na bobina. Sem `wifi_qrcode` o bloco da Wi-Fi não sai.

```json
{
  "driver": "CAIXA (Windows)",
  "modelo": "80mm",
  "imprimir_agora": true,
  "operador": "Carlos",
  "nome": "João",
  "usuario": "JOAO",
  "senha": "4821",
  "wifi_nome": "Lanchonete Clientes",
  "wifi_senha": "senha123",
  "wifi_qrcode": "WIFI:T:WPA;S:Lanchonete Clientes;P:senha123;;",
  "login_url": "http://192.168.0.10/login",
  "login_qrcode": "http://192.168.0.10/login?acesso=eyJ1Ijoi..."
}
```

Resposta: `{ "status": "ok", "impresso_em": "..." }`. O histórico (canal `acesso_garcom`) não guarda a senha nem o link de login.

## Documento avulso (POST /impressao/documento)

Cupom montado pela tela, linha a linha (via servidor Delphi, `POST /v2/impressao/documento`), como o canhoto da comissão. Sai uma vez por via, cada uma com corte próprio, e no rodapé vão o nome da via, o operador e a data/hora.

```json
{
  "driver": "CAIXA (Windows)",
  "modelo": "80mm",
  "imprimir_agora": true,
  "uuid": "5b0f6a52-6a0e-4b57-9d0c-1f2f3c0c9a11",
  "operador": "Carlos",
  "titulo": "Comissão João",
  "vias": ["VIA DA EMPRESA", "VIA DO FUNCIONÁRIO"],
  "sem_cabecalho": false,
  "linhas": [
    { "tipo": "titulo", "texto": "COMISSÃO" },
    { "tipo": "valor", "texto": "Vendas", "valor": "R$ 600,00" },
    { "tipo": "destaque", "texto": "Total pago", "valor": "R$ 60,00" },
    { "tipo": "assinatura", "texto": "João" }
  ]
}
```

| Campo | Obrigatório | Uso |
|---|---|---|
| `driver` | **sim** | Impressora do Windows |
| `modelo` | não | `56mm`, `58mm` ou `80mm` (padrão) |
| `linhas` | **sim** | Conteúdo, na ordem em que sai; no máximo 400 linhas |
| `imprimir_agora` | não | Sem `true`, só valida e responde `{ "status": "pendente" }` |
| `uuid` | não | Identifica o pedido de impressão, para não sair repetido |
| `titulo` | **sim** | Identifica o documento no histórico; não é impresso |
| `vias` | não | Nome de cada via, no máximo 5; vazio imprime uma via sem nome |
| `operador` | não | Sai no rodapé |
| `sem_cabecalho` | não | `true` tira os dados da empresa do topo |

| `tipo` da linha | Impressão |
|---|---|
| `titulo` | Centralizado, em negrito |
| `subtitulo` | Centralizado |
| `texto` (padrão) | À esquerda; os espaços do começo viram recuo |
| `negrito` | Como `texto`, em negrito |
| `valor` | `texto` à esquerda e `valor` à direita |
| `destaque` | Como `valor`, em negrito e altura dupla |
| `campo` | `texto` e um traço para preencher à mão |
| `separador` | Linha tracejada |
| `branco` | Linha em branco |
| `assinatura` | Espaço, traço e o `texto` centralizado embaixo |

Resposta: `{ "status": "ok", "impresso_em": "..." }`. A impressão fica no histórico com canal `documento`.

Repetir um `uuid` já impresso, ou que ainda está saindo, responde 200 com `"status": "ja_impresso"` e não imprime de novo, mesmo depois de reiniciar o serviço, enquanto a impressão estiver no histórico. Se a impressão falhar (500), o mesmo `uuid` pode ser enviado outra vez. Dados inválidos respondem 400 ou 422, com o motivo em `erro`.

## Layout (80mm)

- Cabeçalho (tipo + número): tarja (reverse), negrito e preenchida até 48 colunas.
- Categorias, extras, usuário e data/hora: fonte padrão.
- `numero = 0`: permitido (não bloqueia a impressão).

## Testes

```bash
go test ./...
```
